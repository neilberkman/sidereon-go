package sidereon

import "sidereon.dev/go/v4/internal/native"

// PPPKinematicMotionModelKind selects the deterministic receiver motion model.
type PPPKinematicMotionModelKind uint32

const (
	// PPPKinematicMotionHold keeps the predicted position at the previous estimate.
	PPPKinematicMotionHold PPPKinematicMotionModelKind = PPPKinematicMotionModelKind(native.PppKinematicMotionHoldValue)
	// PPPKinematicMotionConstantVelocity advances the position by a fixed velocity.
	PPPKinematicMotionConstantVelocity PPPKinematicMotionModelKind = PPPKinematicMotionModelKind(native.PppKinematicMotionConstantVelocityValue)
)

// PPPKinematicPositionProcessNoiseKind selects the position process-noise model.
type PPPKinematicPositionProcessNoiseKind uint32

const (
	// PPPKinematicPositionRandomWalk treats position as a random walk.
	PPPKinematicPositionRandomWalk PPPKinematicPositionProcessNoiseKind = PPPKinematicPositionProcessNoiseKind(native.PppKinematicPositionRandomWalkValue)
	// PPPKinematicPositionWhiteNoiseAcceleration drives position with white-noise acceleration.
	PPPKinematicPositionWhiteNoiseAcceleration PPPKinematicPositionProcessNoiseKind = PPPKinematicPositionProcessNoiseKind(native.PppKinematicPositionWhiteNoiseAccelerationValue)
)

// PPPKinematicEpochStatus reports how one epoch of a kinematic solve was handled.
type PPPKinematicEpochStatus uint32

const (
	// PPPKinematicEpochUpdated means the epoch's measurements corrected the state.
	PPPKinematicEpochUpdated PPPKinematicEpochStatus = PPPKinematicEpochStatus(native.PppKinematicEpochUpdatedValue)
	// PPPKinematicEpochPredictedOnly means the epoch had no usable measurement and kept the prediction.
	PPPKinematicEpochPredictedOnly PPPKinematicEpochStatus = PPPKinematicEpochStatus(native.PppKinematicEpochPredictedOnlyValue)
)

// PPPKinematicSolveErrorKind identifies a kinematic PPP refusal.
type PPPKinematicSolveErrorKind uint32

const (
	// PPPKinematicSolveErrorNoEphemeris marks a satellite without ephemeris.
	PPPKinematicSolveErrorNoEphemeris PPPKinematicSolveErrorKind = PPPKinematicSolveErrorKind(native.PppKinematicSolveErrorNoEphemerisValue)
	// PPPKinematicSolveErrorSingularGeometry marks singular geometry.
	PPPKinematicSolveErrorSingularGeometry PPPKinematicSolveErrorKind = PPPKinematicSolveErrorKind(native.PppKinematicSolveErrorSingularGeometryValue)
	// PPPKinematicSolveErrorInvalidSolveOption marks a refused solve option.
	PPPKinematicSolveErrorInvalidSolveOption PPPKinematicSolveErrorKind = PPPKinematicSolveErrorKind(native.PppKinematicSolveErrorInvalidSolveOptionValue)
	// PPPKinematicSolveErrorInvalidInput marks a refused input field.
	PPPKinematicSolveErrorInvalidInput PPPKinematicSolveErrorKind = PPPKinematicSolveErrorKind(native.PppKinematicSolveErrorInvalidInputValue)
	// PPPKinematicSolveErrorMissingCorrection marks a required correction that is absent.
	PPPKinematicSolveErrorMissingCorrection PPPKinematicSolveErrorKind = PPPKinematicSolveErrorKind(native.PppKinematicSolveErrorMissingCorrectionValue)
	// PPPKinematicSolveErrorUT1OutsideCoverage marks an epoch outside UT1 coverage.
	PPPKinematicSolveErrorUT1OutsideCoverage PPPKinematicSolveErrorKind = PPPKinematicSolveErrorKind(native.PppKinematicSolveErrorUT1OutsideCoverageValue)
)

// PPPKinematicMotionModel is the deterministic receiver motion model. Values
// are comparable with Go's == operator.
type PPPKinematicMotionModel struct {
	// Kind selects hold or constant-velocity motion.
	Kind PPPKinematicMotionModelKind
	// VelocityMS is the ECEF velocity in metres per second for constant-velocity motion.
	VelocityMS [3]float64
}

// PPPKinematicPositionProcessNoise is the position process-noise model.
// Values are comparable with Go's == operator.
type PPPKinematicPositionProcessNoise struct {
	// Kind selects random-walk or white-noise-acceleration process noise.
	Kind PPPKinematicPositionProcessNoiseKind
	// SpectralDensity is in m²/s for a random walk and m²/s³ for white-noise acceleration.
	SpectralDensity float64
}

// PPPKinematicProcessNoise holds the filter's process-noise controls. Values
// are comparable with Go's == operator.
type PPPKinematicProcessNoise struct {
	// Position is the position process-noise model.
	Position PPPKinematicPositionProcessNoise
	// ClockWhiteM2S is the receiver-clock white process noise in m²/s.
	ClockWhiteM2S float64
	// ZTDRandomWalkM2S is the zenith-delay random-walk density in m²/s.
	ZTDRandomWalkM2S float64
	// AmbiguityHoldM2S is the process noise of held ambiguities in m²/s.
	AmbiguityHoldM2S float64
}

// PPPKinematicDynamics groups the motion and noise settings applied by
// PPPKinematicConfig.SetDynamics. Set fields by name.
type PPPKinematicDynamics struct {
	_ struct{}

	// Motion is the deterministic receiver motion model.
	Motion PPPKinematicMotionModel
	// ProcessNoise holds the process-noise controls.
	ProcessNoise PPPKinematicProcessNoise
	// NewAmbiguityVarianceM2 is the variance in m² given to an ambiguity that enters the state.
	NewAmbiguityVarianceM2 float64
}

// PPPKinematicConfigInfo is a snapshot of a kinematic configuration.
type PPPKinematicConfigInfo struct {
	// Motion is the deterministic receiver motion model.
	Motion PPPKinematicMotionModel
	// ProcessNoise holds the process-noise controls.
	ProcessNoise PPPKinematicProcessNoise
	// NewAmbiguityVarianceM2 is the variance in m² given to an ambiguity that enters the state.
	NewAmbiguityVarianceM2 float64
	// Weights holds the code and phase measurement weights.
	Weights PPPMeasurementWeights
	// TropoEnabled reports whether the troposphere model is applied.
	TropoEnabled bool
	// EstimateZTD reports whether a residual zenith delay is estimated.
	EstimateZTD bool
	// EstimateTropoGradients reports whether troposphere gradients are estimated.
	EstimateTropoGradients bool
	// InitialCovarianceElementCount is the number of entries in the initial covariance.
	InitialCovarianceElementCount int
}

// PPPKinematicStateValues carries a kinematic state and its covariance. The
// state order is position (3), receiver clock, residual zenith delay, then
// one entry per ambiguity in the order of Ambiguities. Row and column
// 5 + i of CovarianceM2 belong to Ambiguities[i]. Set fields by name.
//
// The engine keeps ambiguities in ascending identifier order. Values read
// from a state are in that order. Values passed to NewPPPKinematicState may
// list the ambiguities in any order.
type PPPKinematicStateValues struct {
	_ struct{}

	// PositionM is the receiver ECEF position in metres.
	PositionM [3]float64
	// ClockM is the receiver clock offset in metres.
	ClockM float64
	// ZTDResidualM is the residual zenith troposphere delay in metres.
	ZTDResidualM float64
	// Ambiguities lists the float ambiguities in metres. Their order defines
	// the ambiguity part of the state order.
	Ambiguities []PPPFloatMapEntry
	// CovarianceM2 is the row-major state covariance in m², with
	// (5 + len(Ambiguities))² entries, in the state order of this value.
	CovarianceM2 []float64
}

// PPPKinematicUpdateSummaryValues is a detached copy of one measurement update.
type PPPKinematicUpdateSummaryValues struct {
	// InnovationRMSM is the root-mean-square innovation in metres.
	InnovationRMSM float64
	// UsedSatellites lists the satellites that contributed to the update.
	UsedSatellites []string
	// SSRBiasExclusions lists observations left out for an unresolved SSR bias; ErrorText is empty.
	SSRBiasExclusions []PPPSSRExclusion
	// UnplacedObservations lists observations with no usable transmission epoch.
	UnplacedObservations []PPPUnplacedObservationV2
}

// PPPKinematicEpochSolution is one epoch of a kinematic solve.
type PPPKinematicEpochSolution struct {
	// PositionM is the receiver ECEF position in metres.
	PositionM [3]float64
	// ClockM is the receiver clock offset in metres.
	ClockM float64
	// ZTDResidualM is the residual zenith troposphere delay in metres.
	ZTDResidualM float64
	// PositionCovarianceM2 is the ECEF position covariance in m², indexed [row][column].
	PositionCovarianceM2 [3][3]float64
	// InnovationRMSM is the root-mean-square innovation in metres.
	InnovationRMSM float64
	// Status reports whether the epoch was updated or only predicted.
	Status PPPKinematicEpochStatus
	// Ambiguities lists the float ambiguities in metres in state order.
	Ambiguities []PPPFloatMapEntry
	// UsedSatellites lists the satellites that contributed to the update.
	UsedSatellites []string
	// SSRBiasExclusions lists observations left out for an unresolved SSR bias; ErrorText is empty.
	SSRBiasExclusions []PPPSSRExclusion
	// UnplacedObservations lists observations with no usable transmission epoch.
	UnplacedObservations []PPPUnplacedObservationV2
}

// PPPKinematicConfig owns a kinematic PPP filter configuration.
type PPPKinematicConfig struct {
	_      noCopy
	handle *native.PppKinematicConfig
}

// PPPKinematicState owns a mutable kinematic state and covariance.
type PPPKinematicState struct {
	_      noCopy
	handle *native.PppKinematicState
}

// PPPKinematicUpdateSummary owns the summary of one measurement update.
type PPPKinematicUpdateSummary struct {
	_      noCopy
	handle *native.PppKinematicUpdateSummary
}

// PPPKinematicResult owns the ordered epoch solutions of a kinematic solve.
type PPPKinematicResult struct {
	_      noCopy
	handle *native.PppKinematicResult
}

func publicPPPKinematicMotion(value native.PppKinematicMotionModel) PPPKinematicMotionModel {
	return PPPKinematicMotionModel{Kind: PPPKinematicMotionModelKind(value.Kind), VelocityMS: value.VelocityMS}
}

func publicPPPKinematicNoise(value native.PppKinematicProcessNoise) PPPKinematicProcessNoise {
	return PPPKinematicProcessNoise{Position: PPPKinematicPositionProcessNoise{Kind: PPPKinematicPositionProcessNoiseKind(value.Position.Kind), SpectralDensity: value.Position.SpectralDensity}, ClockWhiteM2S: value.ClockWhiteM2S, ZTDRandomWalkM2S: value.ZTDRandomWalkM2S, AmbiguityHoldM2S: value.AmbiguityHoldM2S}
}

// Text returns the engine's representative display text for the refusal kind.
func (kind PPPKinematicSolveErrorKind) Text() (string, error) {
	text, err := native.PppKinematicSolveErrorText(uint32(kind))
	return text, publicError(err)
}

// DefaultPPPKinematicConfig returns the engine's default kinematic
// configuration. Close it after use.
func DefaultPPPKinematicConfig() (*PPPKinematicConfig, error) {
	handle, err := native.PppKinematicConfigDefault()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPKinematicConfig{handle: handle}, nil
}

// Close releases the configuration and is safe to call repeatedly.
func (config *PPPKinematicConfig) Close() error {
	if config == nil || config.handle == nil {
		return nil
	}
	return publicError(config.handle.Close())
}

// Equal compares two configurations by their complete engine values.
func (config *PPPKinematicConfig) Equal(other *PPPKinematicConfig) (bool, error) {
	if config == nil || config.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := config.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Info returns a snapshot of the configuration's fixed fields.
func (config *PPPKinematicConfig) Info() (PPPKinematicConfigInfo, error) {
	if config == nil || config.handle == nil {
		return PPPKinematicConfigInfo{}, ErrClosed
	}
	value, err := config.handle.Info()
	return PPPKinematicConfigInfo{
		Motion: publicPPPKinematicMotion(value.Motion), ProcessNoise: publicPPPKinematicNoise(value.ProcessNoise), NewAmbiguityVarianceM2: value.NewAmbiguityVarianceM2,
		Weights:      PPPMeasurementWeights{Code: value.Weights.Code, Phase: value.Weights.Phase, ElevationWeighting: value.Weights.ElevationWeighting},
		TropoEnabled: value.TropoEnabled, EstimateZTD: value.EstimateZTD, EstimateTropoGradients: value.EstimateTropoGradients,
		InitialCovarianceElementCount: value.InitialCovarianceElementCount,
	}, publicError(err)
}

// InitialState returns a new handle to the configured initial state and
// covariance. Close it after use.
func (config *PPPKinematicConfig) InitialState() (*PPPKinematicState, error) {
	if config == nil || config.handle == nil {
		return nil, ErrClosed
	}
	handle, err := config.handle.InitialState()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPKinematicState{handle: handle}, nil
}

// SetDynamics replaces the motion model, process noise and new-ambiguity
// variance. It must not run concurrently with other calls on the configuration.
func (config *PPPKinematicConfig) SetDynamics(dynamics PPPKinematicDynamics) error {
	if config == nil || config.handle == nil {
		return ErrClosed
	}
	if err := checkModes(anyUse, dynamics); err != nil {
		return err
	}
	motion := native.PppKinematicMotionModel{Kind: uint32(dynamics.Motion.Kind), VelocityMS: dynamics.Motion.VelocityMS}
	noise := native.PppKinematicProcessNoise{Position: native.PppKinematicPositionProcessNoise{Kind: uint32(dynamics.ProcessNoise.Position.Kind), SpectralDensity: dynamics.ProcessNoise.Position.SpectralDensity}, ClockWhiteM2S: dynamics.ProcessNoise.ClockWhiteM2S, ZTDRandomWalkM2S: dynamics.ProcessNoise.ZTDRandomWalkM2S, AmbiguityHoldM2S: dynamics.ProcessNoise.AmbiguityHoldM2S}
	return publicError(config.handle.SetDynamics(motion, noise, dynamics.NewAmbiguityVarianceM2))
}

// SetInitialState copies a state and its covariance into the configuration's
// initial condition. The state stays owned by the caller.
func (config *PPPKinematicConfig) SetInitialState(state *PPPKinematicState) error {
	if config == nil || config.handle == nil || state == nil || state.handle == nil {
		return ErrClosed
	}
	return publicError(config.handle.SetInitialState(state.handle))
}

// SetMeasurementConfig copies the measurement weights, troposphere controls
// and range corrections of a float configuration, and its correction tables if
// it has any; without them the tables of the configuration stay. Its epochs,
// initial state and solve options are not used.
func (config *PPPKinematicConfig) SetMeasurementConfig(measurement PPPFloatConfig) error {
	if config == nil || config.handle == nil {
		return ErrClosed
	}
	if err := checkModes(kinematicMeasurement, measurement); err != nil {
		return err
	}
	return publicError(config.handle.SetMeasurementConfig(nativePPPFloatConfig(measurement)))
}

// SetCorrectionLookup copies correction tables into the configuration. The
// solve applies them to its epochs, by their index. Nil removes them.
func (config *PPPKinematicConfig) SetCorrectionLookup(lookup *PPPCorrectionLookup) error {
	if config == nil || config.handle == nil {
		return ErrClosed
	}
	return publicError(config.handle.SetCorrectionLookup(nativePPPLookup(lookup)))
}

// DefaultPPPKinematicState returns the engine's default state with its
// default covariance. Close it after use.
func DefaultPPPKinematicState() (*PPPKinematicState, error) {
	handle, err := native.PppKinematicStateDefault()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPKinematicState{handle: handle}, nil
}

// NewPPPKinematicState builds a state from every state field and a row-major
// covariance. The ambiguities may be listed in any order: the covariance is
// read in the order of values.Ambiguities, and each ambiguity keeps its own
// variance and correlations when the engine arranges the state in ascending
// identifier order. Close it after use.
func NewPPPKinematicState(values PPPKinematicStateValues) (*PPPKinematicState, error) {
	ambiguities := nativePPPMapEntries(values.Ambiguities)
	handle, err := native.NewPppKinematicState(values.PositionM, values.ClockM, values.ZTDResidualM, ambiguities, values.CovarianceM2)
	if err != nil {
		return nil, publicError(err)
	}
	dimension := pppKinematicFixedStates + len(ambiguities)
	if len(ambiguities) < 2 || len(values.CovarianceM2) != dimension*dimension {
		return &PPPKinematicState{handle: handle}, nil
	}
	stored, err := handle.Values()
	if err != nil {
		_ = handle.Close()
		return nil, publicError(err)
	}
	source, reordered := pppKinematicStateOrder(ambiguities, stored.Ambiguities)
	if !reordered {
		return &PPPKinematicState{handle: handle}, nil
	}
	if err := handle.Close(); err != nil {
		return nil, publicError(err)
	}
	ordered := make([]native.PppFloatMapEntry, len(ambiguities))
	for index := range ordered {
		ordered[index] = ambiguities[source[pppKinematicFixedStates+index]-pppKinematicFixedStates]
	}
	covariance := make([]float64, len(values.CovarianceM2))
	for row := range dimension {
		for column := range dimension {
			covariance[row*dimension+column] = values.CovarianceM2[source[row]*dimension+source[column]]
		}
	}
	handle, err = native.NewPppKinematicState(values.PositionM, values.ClockM, values.ZTDResidualM, ordered, covariance)
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPKinematicState{handle: handle}, nil
}

// pppKinematicFixedStates is the number of states ahead of the ambiguities:
// position (3), receiver clock and residual zenith delay.
const pppKinematicFixedStates = 5

// pppKinematicStateOrder maps each state index of the engine's arrangement to
// the caller's state index. stored lists the ambiguities as the engine
// arranged them. reordered is false when the two arrangements agree, or when
// the identifiers do not pair one to one, which leaves the caller's
// arrangement as given.
func pppKinematicStateOrder(given, stored []native.PppFloatMapEntry) (source []int, reordered bool) {
	if len(given) != len(stored) {
		return nil, false
	}
	position := make(map[string]int, len(given))
	for index, ambiguity := range given {
		if _, duplicate := position[ambiguity.ID]; duplicate {
			return nil, false
		}
		position[ambiguity.ID] = index
	}
	source = make([]int, pppKinematicFixedStates+len(stored))
	for index := range pppKinematicFixedStates {
		source[index] = index
	}
	for index, ambiguity := range stored {
		from, known := position[ambiguity.ID]
		if !known {
			return nil, false
		}
		reordered = reordered || from != index
		source[pppKinematicFixedStates+index] = pppKinematicFixedStates + from
	}
	return source, reordered
}

// Close releases the state and is safe to call repeatedly.
func (state *PPPKinematicState) Close() error {
	if state == nil || state.handle == nil {
		return nil
	}
	return publicError(state.handle.Close())
}

// Equal compares two states and their covariances through the engine.
func (state *PPPKinematicState) Equal(other *PPPKinematicState) (bool, error) {
	if state == nil || state.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := state.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Dimension returns the number of estimated states: five plus one per ambiguity.
func (state *PPPKinematicState) Dimension() (int, error) {
	if state == nil || state.handle == nil {
		return 0, ErrClosed
	}
	value, err := state.handle.Values()
	return value.Dimension, publicError(err)
}

// Values returns a detached copy of the state and its row-major covariance.
// The ambiguities are in ascending identifier order, and the covariance rows
// and columns follow that order.
func (state *PPPKinematicState) Values() (PPPKinematicStateValues, error) {
	if state == nil || state.handle == nil {
		return PPPKinematicStateValues{}, ErrClosed
	}
	value, err := state.handle.Values()
	if err != nil {
		return PPPKinematicStateValues{}, publicError(err)
	}
	return PPPKinematicStateValues{PositionM: value.PositionM, ClockM: value.ClockM, ZTDResidualM: value.ZTDResidualM, Ambiguities: publicPPPMapEntries(value.Ambiguities), CovarianceM2: value.CovarianceM2}, nil
}

// PredictPPPKinematicState advances state and its covariance by dtS seconds
// in place. activeAmbiguityIDs names the ambiguities of the coming epoch: new
// ones enter the state and absent ones leave it.
func PredictPPPKinematicState(state *PPPKinematicState, dtS float64, activeAmbiguityIDs []string, config *PPPKinematicConfig) error {
	if state == nil || state.handle == nil || config == nil || config.handle == nil {
		return ErrClosed
	}
	return publicError(native.PppPredictKinematicState(state.handle, dtS, activeAmbiguityIDs, config.handle))
}

// CorrectPPPKinematicState applies one epoch of measurements to state in
// place. epochIndex is the epoch's zero-based index in the arc, used to label
// diagnostics. Close the returned summary after use.
func CorrectPPPKinematicState(source EphemerisSource, epochIndex int, epoch PPPEpoch, state *PPPKinematicState, config *PPPKinematicConfig) (*PPPKinematicUpdateSummary, error) {
	if state == nil || state.handle == nil || config == nil || config.handle == nil {
		return nil, ErrClosed
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	handle, err := native.PppCorrectKinematicState(src, epochIndex, nativePPPEpoch(epoch), state.handle, config.handle)
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPKinematicUpdateSummary{handle: handle}, nil
}

// Close releases the summary and is safe to call repeatedly.
func (summary *PPPKinematicUpdateSummary) Close() error {
	if summary == nil || summary.handle == nil {
		return nil
	}
	return publicError(summary.handle.Close())
}

// Equal compares two summaries by their complete engine values.
func (summary *PPPKinematicUpdateSummary) Equal(other *PPPKinematicUpdateSummary) (bool, error) {
	if summary == nil || summary.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := summary.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Values returns a detached copy of the summary.
func (summary *PPPKinematicUpdateSummary) Values() (PPPKinematicUpdateSummaryValues, error) {
	if summary == nil || summary.handle == nil {
		return PPPKinematicUpdateSummaryValues{}, ErrClosed
	}
	value, err := summary.handle.Values()
	if err != nil {
		return PPPKinematicUpdateSummaryValues{}, publicError(err)
	}
	return PPPKinematicUpdateSummaryValues{InnovationRMSM: value.InnovationRMSM, UsedSatellites: value.UsedSatellites, SSRBiasExclusions: publicPPPSSRExclusions(value.SSRBiasExclusions), UnplacedObservations: pppUnplacedV2FromNative(value.UnplacedObservations)}, nil
}

// SolvePPPKinematic runs the kinematic PPP filter over time-ordered epochs,
// starting from the configuration's initial state. Close the returned result
// after use.
func SolvePPPKinematic(source EphemerisSource, epochs []PPPEpoch, config *PPPKinematicConfig) (*PPPKinematicResult, error) {
	if config == nil || config.handle == nil {
		return nil, ErrClosed
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	values := make([]native.PppEpoch, len(epochs))
	for index, epoch := range epochs {
		values[index] = nativePPPEpoch(epoch)
	}
	handle, err := native.PppSolveKinematic(src, values, config.handle)
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPKinematicResult{handle: handle}, nil
}

// Close releases the result and is safe to call repeatedly.
func (result *PPPKinematicResult) Close() error {
	if result == nil || result.handle == nil {
		return nil
	}
	return publicError(result.handle.Close())
}

// Equal compares two results by their complete engine values.
func (result *PPPKinematicResult) Equal(other *PPPKinematicResult) (bool, error) {
	if result == nil || result.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := result.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Epochs returns a detached copy of the epoch solutions in input order.
func (result *PPPKinematicResult) Epochs() ([]PPPKinematicEpochSolution, error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	values, err := result.handle.Epochs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PPPKinematicEpochSolution, len(values))
	for index, value := range values {
		out[index] = PPPKinematicEpochSolution{
			PositionM: value.PositionM, ClockM: value.ClockM, ZTDResidualM: value.ZTDResidualM, PositionCovarianceM2: value.PositionCovarianceM2,
			InnovationRMSM: value.InnovationRMSM, Status: PPPKinematicEpochStatus(value.Status), Ambiguities: publicPPPMapEntries(value.Ambiguities),
			UsedSatellites: value.UsedSatellites, SSRBiasExclusions: publicPPPSSRExclusions(value.SSRBiasExclusions), UnplacedObservations: pppUnplacedV2FromNative(value.UnplacedObservations),
		}
	}
	return out, nil
}
