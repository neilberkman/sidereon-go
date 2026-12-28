package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// The steps of the inertial filter on values of the caller. Matrices are row by row. The
// order of the error state is position, velocity, attitude, accelerometer bias and
// gyroscope bias, and for FusionTwentyOneState the two scale factors after them.

// FusionFilterState is a navigation state with the covariance of its errors, from which a
// filter can start and which a measurement can correct.
type FusionFilterState struct {
	Nav FusionNavState
	// Layout says which errors the covariance has: 15 or 21 rows.
	Layout     FusionErrorStateLayout
	Covariance []float64
}

func (s FusionFilterState) native() native.FusionFilterState {
	return native.FusionFilterState{Nav: nativeFusionNav(s.Nav), Layout: uint32(s.Layout), Covariance: s.Covariance}
}

func publicFusionNav(v native.NativeFusionNavState) FusionNavState {
	return FusionNavState{EpochJ2000S: v.Epoch, PositionECEFM: v.Position, VelocityECEFMPerS: v.Velocity, AttitudeBodyToECEF: v.Attitude,
		AccelBiasMPerS2: v.AccelBias, GyroBiasRadPerS: v.GyroBias, AccelScaleFactor: v.AccelScale, GyroScaleFactor: v.GyroScale}
}

// FilterState returns the state of the filter with its full covariance.
func (f *FusionFilter) FilterState() (FusionFilterState, error) {
	if f == nil || f.handle == nil {
		return FusionFilterState{}, ErrClosed
	}
	v, err := f.handle.FilterState()
	if err != nil {
		return FusionFilterState{}, publicError(err)
	}
	state := FusionFilterState{Nav: publicFusionNav(v.Nav), Covariance: v.Covariance}
	for _, layout := range []FusionErrorStateLayout{FusionFifteenState, FusionTwentyOneState} {
		if dimension, _ := fusionCovarianceDimension(layout); dimension*dimension == len(v.Covariance) {
			state.Layout = layout
			return state, nil
		}
	}
	return FusionFilterState{}, errors.New("sidereon: the filter has an unknown error-state layout")
}

// NewFusionFilterFromState makes a filter that starts from a state with its full
// covariance, whose layout has to be that of the configuration.
func NewFusionFilterFromState(state FusionFilterState, config FusionFilterConfig) (*FusionFilter, error) {
	config = fusionFilterConfigDefaults.complete(config)
	if config.TimeSyncIMUCapacity < 0 || config.TimeSyncCheckpointCapacity < 0 {
		return nil, refusedArgument("fusion capacities must not be negative")
	}
	nativeConfig, err := nativeFusionConfig(config)
	if err != nil {
		return nil, err
	}
	handle, err := native.NewFusionFilterFromState(state.native(), nativeConfig)
	if err != nil {
		return nil, publicError(err)
	}
	return &FusionFilter{handle: handle}, nil
}

// FusionCorrection is a linear measurement of the error state.
type FusionCorrection struct {
	// Innovation holds measured minus predicted values, one for each row.
	Innovation []float64
	// Design holds the derivatives of the rows by the error state.
	Design []float64
	// MeasurementCovariance has as many rows and columns as Innovation has values.
	MeasurementCovariance []float64
}

// FusionCorrectionOptions are the tests of the innovation before a correction, of which at
// most one can be stated. The zero value tests nothing.
type FusionCorrectionOptions struct {
	// InnovationGate leaves out single rows.
	InnovationGate *FusionInnovationGate
	// JointInnovationGateProbability is the probability, between 0 and 1, that a good
	// measurement fails the test of all rows together.
	HasJointInnovationGateProbability bool
	JointInnovationGateProbability    float64
	// UKFTransform scales the sigma points of CorrectUKF; nil takes the engine's defaults.
	// CorrectEKF refuses other values.
	UKFTransform *FusionUKFTransform
}

// FusionGateDetails is what the test of single rows found.
type FusionGateDetails struct {
	Gate FusionInnovationGate
	InnovationGateReport
	// The largest normalized innovations, of all rows and of the rows that were left out.
	HasMaxAbsNormalizedInnovation, HasMaxRejectedAbsNormalizedInnovation bool
	MaxAbsNormalizedInnovation, MaxRejectedAbsNormalizedInnovation       float64
}

// FusionCorrectionReport is the report of a correction with its matrices.
type FusionCorrectionReport struct {
	// Applied says whether the state and the covariance were changed.
	Applied bool
	// NIS is the normalized innovation squared.
	NIS                        float64
	AcceptedRows, RejectedRows int
	// InnovationGate and JointInnovationGate are nil when the test did not run.
	InnovationGate      *FusionGateDetails
	JointInnovationGate *JointInnovationGateReport
	// UT1Departure says whether a satellite position used the Earth rotation from outside
	// the UT1 table.
	UT1Departure UT1DegradeReason
	// StateDimension is that of the error state, with the two receiver clock states for an
	// update with raw observations. InnovationDimension is the number of rows used.
	StateDimension, InnovationDimension int
	// InnovationCovariance has InnovationDimension rows and columns, KalmanGain has
	// StateDimension rows and InnovationDimension columns, and ErrorState holds the
	// estimated errors.
	InnovationCovariance, KalmanGain, ErrorState []float64
}

func publicCorrectionReport(v native.FusionCorrectionReport) FusionCorrectionReport {
	report := FusionCorrectionReport{Applied: v.Applied, NIS: v.NIS, AcceptedRows: v.AcceptedRows, RejectedRows: v.RejectedRows, UT1Departure: UT1DegradeReason(v.UT1Departure),
		StateDimension: v.StateDimension, InnovationDimension: v.InnovationDimension, InnovationCovariance: v.InnovationCovariance, KalmanGain: v.KalmanGain, ErrorState: v.ErrorStates}
	if v.HasGate {
		report.InnovationGate = &FusionGateDetails{
			Gate:                                  FusionInnovationGate{ThresholdSigma: v.GateThresholdSigma, MinRows: v.GateMinRows},
			InnovationGateReport:                  InnovationGateReport{Coasted: v.Coasted, InputRows: v.GateInputRows, AcceptedRows: v.AcceptedRows, RejectedRows: v.RejectedRows},
			HasMaxAbsNormalizedInnovation:         v.HasMaxInnovation,
			MaxAbsNormalizedInnovation:            v.MaxInnovation,
			HasMaxRejectedAbsNormalizedInnovation: v.HasMaxRejectedInnovation,
			MaxRejectedAbsNormalizedInnovation:    v.MaxRejectedInnovation,
		}
	}
	if v.HasJointGate {
		report.JointInnovationGate = &JointInnovationGateReport{Statistic: v.JointStatistic, DOF: v.JointDOF, Threshold: v.JointThreshold, Probability: v.JointProbability, Accepted: v.JointAccepted}
	}
	return report
}

// CorrectEKF corrects the state with one measurement, as the extended Kalman filter does,
// and returns the corrected state. A measurement that fails a test is reported, and the
// state returned is the one before.
func (s FusionFilterState) CorrectEKF(correction FusionCorrection, options FusionCorrectionOptions) (FusionFilterState, FusionCorrectionReport, error) {
	return s.correct(correction, options, false)
}

// CorrectUKF is CorrectEKF with the sigma points of the unscented Kalman filter.
func (s FusionFilterState) CorrectUKF(correction FusionCorrection, options FusionCorrectionOptions) (FusionFilterState, FusionCorrectionReport, error) {
	return s.correct(correction, options, true)
}

func (s FusionFilterState) correct(correction FusionCorrection, options FusionCorrectionOptions, ukf bool) (FusionFilterState, FusionCorrectionReport, error) {
	fail := func(err error) (FusionFilterState, FusionCorrectionReport, error) {
		return FusionFilterState{}, FusionCorrectionReport{}, err
	}
	if !options.HasJointInnovationGateProbability && options.JointInnovationGateProbability != 0 {
		return fail(refusedArgument("JointInnovationGateProbability is stated without HasJointInnovationGateProbability"))
	}
	rows := len(correction.Innovation)
	if err := sizedMatrix("FusionCorrection.MeasurementCovariance", correction.MeasurementCovariance, rows, rows); err != nil {
		return fail(err)
	}
	if dimension, ok := fusionCovarianceDimension(s.Layout); ok {
		if err := sizedMatrix("FusionCorrection.Design", correction.Design, rows, dimension); err != nil {
			return fail(err)
		}
	}
	tests := native.FusionCorrectionOptions{HasJointProbability: options.HasJointInnovationGateProbability, JointProbability: options.JointInnovationGateProbability}
	if gate := options.InnovationGate; gate != nil {
		tests.Gate = &native.NativeFusionInnovationGate{ThresholdSigma: gate.ThresholdSigma, MinRows: gate.MinRows}
	}
	if transform := options.UKFTransform; transform != nil {
		tests.UKF = &native.NativeFusionUKFTransform{Alpha: transform.Alpha, Beta: transform.Beta, Kappa: transform.Kappa}
	}
	corrected, report, err := native.CorrectFusionState(s.native(), native.FusionCorrection(correction), tests, ukf)
	if err != nil {
		return fail(publicError(err))
	}
	return FusionFilterState{Nav: publicFusionNav(corrected.Nav), Layout: s.Layout, Covariance: corrected.Covariance}, publicCorrectionReport(report), nil
}

// LastCorrection returns the report of the last update of the filter that succeeded, of any
// kind. A filter without an update, or whose state was restored after it, is refused.
func (f *FusionFilter) LastCorrection() (FusionCorrectionReport, error) {
	if f == nil || f.handle == nil {
		return FusionCorrectionReport{}, ErrClosed
	}
	v, err := f.handle.LastCorrection()
	if err != nil {
		return FusionCorrectionReport{}, publicError(err)
	}
	return publicCorrectionReport(v), nil
}

// StateJSON returns the state of the filter with its retained history as JSON. Every
// number is there as the integer of its 64 bits, so that nothing is lost.
func (f *FusionFilter) StateJSON() ([]byte, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	v, err := f.handle.StateJSON()
	return v, publicError(err)
}

// RestoreStateJSON sets the filter to a state from StateJSON. A text that is not such a
// state is refused, and the filter stays as it was.
func (f *FusionFilter) RestoreStateJSON(text []byte) error {
	if f == nil || f.handle == nil {
		return ErrClosed
	}
	return publicError(f.handle.RestoreJSON(text))
}

// PredictedState returns the whole state of a recorded epoch before its update.
func (h *FusionRTSHistory) PredictedState(index int) (FusionState, error) {
	return h.state(index, false)
}

// UpdatedState returns the whole state of a recorded epoch after its update.
func (h *FusionRTSHistory) UpdatedState(index int) (FusionState, error) { return h.state(index, true) }

func (h *FusionRTSHistory) state(index int, updated bool) (FusionState, error) {
	if h == nil || h.handle == nil {
		return FusionState{}, ErrClosed
	}
	v, err := h.handle.State(index, updated)
	if err != nil {
		return FusionState{}, publicError(err)
	}
	return checkedFusionState(v)
}

// PredictedCovariance returns the covariance of a recorded epoch before its update, over
// the error state and the two receiver clock states: AugmentedDimension rows.
func (h *FusionRTSHistory) PredictedCovariance(index int) ([]float64, error) {
	return h.covariance(index, false)
}

// UpdatedCovariance is PredictedCovariance after the update.
func (h *FusionRTSHistory) UpdatedCovariance(index int) ([]float64, error) {
	return h.covariance(index, true)
}

func (h *FusionRTSHistory) covariance(index int, updated bool) ([]float64, error) {
	if h == nil || h.handle == nil {
		return nil, ErrClosed
	}
	v, err := h.handle.Covariance(index, updated)
	return v, publicError(err)
}

// State returns the whole smoothed state of an epoch.
func (s *SmoothedFusionTrajectory) State(index int) (FusionState, error) {
	if s == nil || s.handle == nil {
		return FusionState{}, ErrClosed
	}
	v, err := s.handle.State(index)
	if err != nil {
		return FusionState{}, publicError(err)
	}
	return checkedFusionState(v)
}

// sizedMatrix refuses a matrix with another number of values than rows times columns, and
// one without a value.
func sizedMatrix(name string, values []float64, rows, columns int) error {
	if rows == 0 || columns == 0 {
		return refusedArgument(name + " must not be empty")
	}
	if rows < 0 || columns < 0 || len(values)/rows != columns || len(values)%rows != 0 {
		return refusedArgument(name + " has another size than its rows and columns")
	}
	return nil
}

// layoutMatrix refuses a matrix with another size than the layout, and returns its rows.
func layoutMatrix(layout FusionErrorStateLayout, name string, values []float64) (int, error) {
	dimension, ok := fusionCovarianceDimension(layout)
	if !ok {
		return 0, refusedArgument("unknown FusionErrorStateLayout")
	}
	return dimension, sizedMatrix(name, values, dimension, dimension)
}

// FusionCovarianceIsPSD tells whether a covariance with a number of rows is symmetric and
// positive semidefinite up to rounding errors, as the filter requires it.
func FusionCovarianceIsPSD(covariance []float64, rows int) (bool, error) {
	if err := sizedMatrix("covariance", covariance, rows, rows); err != nil {
		return false, err
	}
	v, err := native.FusionCovarianceIsPSD(covariance, rows)
	return v, publicError(err)
}

// ReprojectFusionCovariance makes a covariance exactly symmetric and takes out negative
// eigenvalues of the size of a rounding error. One with a larger negative eigenvalue is
// refused.
func ReprojectFusionCovariance(covariance []float64, rows int) ([]float64, error) {
	if err := sizedMatrix("covariance", covariance, rows, rows); err != nil {
		return nil, err
	}
	v, err := native.FusionCovarianceReprojectPSD(covariance, rows)
	return v, publicError(err)
}

// FusionSystemMatrix returns the system matrix of the error state in Earth-fixed axes, per
// second. The specific force and the angular rate are in the axes of the body. A nil
// imuToBodyDCM stands for sensor axes along those of the body. The scale factors of the
// state have no influence.
func FusionSystemMatrix(state FusionNavState, layout FusionErrorStateLayout, specificForceMPerS2, angularRateRadPerS [3]float64, spec FusionIMUSpec, imuToBodyDCM *[9]float64) ([]float64, error) {
	v, err := native.FusionSystemMatrix(nativeFusionNav(state), uint32(layout), specificForceMPerS2, angularRateRadPerS, nativeFusionSpec(spec), imuToBodyDCM)
	return v, publicError(err)
}

// FusionTransitionMatrix returns the transition matrix of the error state over a step, to
// the second order, from a system matrix.
func FusionTransitionMatrix(layout FusionErrorStateLayout, systemMatrix []float64, dtS float64) ([]float64, error) {
	dimension, err := layoutMatrix(layout, "systemMatrix", systemMatrix)
	if err != nil {
		return nil, err
	}
	v, err := native.FusionTransitionMatrix(systemMatrix, dimension, dtS)
	return v, publicError(err)
}

// FusionProcessNoise returns the covariance that the noise of the sensors adds to the error
// state over a step.
func FusionProcessNoise(layout FusionErrorStateLayout, spec FusionIMUSpec, dtS float64) ([]float64, error) {
	v, err := native.FusionProcessNoise(nativeFusionSpec(spec), uint32(layout), dtS)
	return v, publicError(err)
}

// PredictFusionCovariance returns the covariance after a step with a transition matrix and
// a process noise.
func PredictFusionCovariance(layout FusionErrorStateLayout, covariance, transitionMatrix, processNoise []float64) ([]float64, error) {
	dimension, err := layoutMatrix(layout, "covariance", covariance)
	if err != nil {
		return nil, err
	}
	for name, matrix := range map[string][]float64{"transitionMatrix": transitionMatrix, "processNoise": processNoise} {
		if err := sizedMatrix(name, matrix, dimension, dimension); err != nil {
			return nil, err
		}
	}
	v, err := native.FusionPredictCovariance(covariance, transitionMatrix, processNoise, dimension)
	return v, publicError(err)
}

// JosephCovarianceUpdate returns the covariance after a correction with any gain, in the
// form of Joseph. The covariance has states rows, the design measurements rows, the gain
// states rows and measurements columns, and the measurement covariance measurements rows.
func JosephCovarianceUpdate(states, measurements int, covariance, design, kalmanGain, measurementCovariance []float64) ([]float64, error) {
	if err := errors.Join(
		sizedMatrix("covariance", covariance, states, states), sizedMatrix("design", design, measurements, states),
		sizedMatrix("kalmanGain", kalmanGain, states, measurements), sizedMatrix("measurementCovariance", measurementCovariance, measurements, measurements),
	); err != nil {
		return nil, err
	}
	v, err := native.FusionJosephUpdate(covariance, states, design, measurements, kalmanGain, measurementCovariance)
	return v, publicError(err)
}

// ApplyFusionErrorState returns the state with estimated errors taken out, as a correction
// does it. The scale factors stay as they are.
func ApplyFusionErrorState(state FusionNavState, errorState [15]float64) (FusionNavState, error) {
	v, err := native.FusionApplyErrorState(nativeFusionNav(state), errorState[:])
	if err != nil {
		return FusionNavState{}, publicError(err)
	}
	return publicFusionNav(v), nil
}
