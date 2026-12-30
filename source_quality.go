package sidereon

import (
	"encoding/json"
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// SourceSolveMode selects time-of-arrival or time-difference-of-arrival
// source localization.
type SourceSolveMode uint32

const (
	// SourceSolveTOA estimates source position and origin time.
	SourceSolveTOA SourceSolveMode = SourceSolveMode(native.SourceSolveTOAValue)
	// SourceSolveTDOA estimates source position relative to a reference sensor.
	SourceSolveTDOA SourceSolveMode = SourceSolveMode(native.SourceSolveTDOAValue)
)

// SourceLoss selects the robust loss applied by the native source solver.
type SourceLoss uint32

const (
	// SourceLossLinear selects the ordinary least-squares loss without robust downweighting.
	SourceLossLinear SourceLoss = SourceLoss(native.SourceLossLinearValue)
	// SourceLossSoftL1 selects the smooth Soft-L1 robust loss.
	SourceLossSoftL1 SourceLoss = SourceLoss(native.SourceLossSoftL1Value)
	// SourceLossHuber selects the Huber robust loss.
	SourceLossHuber SourceLoss = SourceLoss(native.SourceLossHuberValue)
	// SourceLossCauchy selects the Cauchy robust loss.
	SourceLossCauchy SourceLoss = SourceLoss(native.SourceLossCauchyValue)
	// SourceLossArctan selects the arctangent robust loss.
	SourceLossArctan SourceLoss = SourceLoss(native.SourceLossArctanValue)
)

// SourceSensor describes one Cartesian source-localization sensor.
type SourceSensor struct {
	// Dimension is the state dimension.
	Dimension int
	// PositionM is the position m in metres.
	PositionM [3]float64
	// HasPropagationSpeed reports whether PropagationSpeedMS supplies a sensor-specific speed.
	HasPropagationSpeed bool
	// PropagationSpeedMS is the per-sensor signal propagation speed in metres per second when present.
	PropagationSpeedMS float64
}

func nativeSourceSensors(values []SourceSensor) []native.NativeSourceSensor {
	result := make([]native.NativeSourceSensor, len(values))
	for i, value := range values {
		value = stated(value)
		result[i] = native.NativeSourceSensor{Dimension: value.Dimension, PositionM: value.PositionM, HasPropagationSpeed: value.HasPropagationSpeed, PropagationSpeedMS: value.PropagationSpeedMS}
	}
	return result
}

// SourceInitialGuess is a detached C-computed source-localization seed.
type SourceInitialGuess struct {
	// Dimension is the state dimension.
	Dimension int
	// PositionM is the position m in metres.
	PositionM [3]float64
	// HasOriginTime reports whether OriginTimeS is valid for this seed.
	HasOriginTime bool
	// OriginTimeS is the origin time s in seconds.
	OriginTimeS float64
	// ResidualRMSS is the seed root-mean-square timing residual in seconds.
	ResidualRMSS float64
}

func sourceInitialGuess(value native.NativeSourceInitialGuess) SourceInitialGuess {
	return SourceInitialGuess{Dimension: value.Dimension, PositionM: value.PositionM, HasOriginTime: value.HasOriginTime, OriginTimeS: value.OriginTimeS, ResidualRMSS: value.ResidualRMSS}
}

// SourceLocateOptions controls the native nonlinear source-localization solve.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type SourceLocateOptions struct {
	// Mode is the selected mode.
	Mode SourceSolveMode
	// ReferenceSensor is the zero-based reference-sensor index used by TDOA mode.
	ReferenceSensor int
	// TimingSigmaS is the timing sigma s in seconds; FScaleS is the f scale s in seconds.
	TimingSigmaS, FScaleS float64
	// Loss selects the robust loss applied to timing residuals.
	Loss SourceLoss
	// HasFTOL and HasXTOL report whether the corresponding solver tolerances are supplied.
	HasFTOL, HasXTOL bool
	// FTOL and XTOL are optional solver cost and step tolerances when their Has* flags are true.
	FTOL, XTOL float64
	// HasGTOL reports whether GTOL supplies a gradient tolerance.
	HasGTOL bool
	// GTOL is the optional solver gradient tolerance;
	// HasGTOL states it when it is zero.
	GTOL float64
	// HasMaxNFEV reports whether MaxNFEV supplies an evaluation limit.
	HasMaxNFEV bool
	// MaxNFEV is the optional maximum number of nonlinear function evaluations.
	MaxNFEV int
	// Subproblem selects the step of the trust-region solver.
	Subproblem TrustRegionSubproblem
}

func nativeSourceLocateOptions(value SourceLocateOptions) native.NativeSourceLocateOptions {
	value = sourceLocateOptionsDefaults.complete(value)
	return native.NativeSourceLocateOptions{Subproblem: nativeTrustRegionSubproblem(value.Subproblem), Mode: int(value.Mode), ReferenceSensor: value.ReferenceSensor, TimingSigmaS: value.TimingSigmaS, FScaleS: value.FScaleS, Loss: uint32(value.Loss), HasFTOL: value.HasFTOL, FTOL: value.FTOL, HasXTOL: value.HasXTOL, XTOL: value.XTOL, HasGTOL: value.HasGTOL, GTOL: value.GTOL, HasMaxNFEV: value.HasMaxNFEV, MaxNFEV: value.MaxNFEV}
}

// statedSourceLocateOptions checks the options of a solve; nil stays nil.
func statedSourceLocateOptions(options *SourceLocateOptions) (*native.NativeSourceLocateOptions, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if options == nil {
		return nil, nil
	}
	value := nativeSourceLocateOptions(*options)
	return &value, nil
}

func sourceLocateOptions(value native.NativeSourceLocateOptions) SourceLocateOptions {
	return SourceLocateOptions{Mode: SourceSolveMode(value.Mode), ReferenceSensor: value.ReferenceSensor, TimingSigmaS: value.TimingSigmaS, FScaleS: value.FScaleS, Loss: SourceLoss(value.Loss), HasFTOL: value.HasFTOL, FTOL: value.FTOL, HasXTOL: value.HasXTOL, XTOL: value.XTOL, HasGTOL: value.HasGTOL, GTOL: value.GTOL, HasMaxNFEV: value.HasMaxNFEV, MaxNFEV: value.MaxNFEV}
}

// SourceLocateOptionsInit returns the native source-solver defaults.
func SourceLocateOptionsInit() (SourceLocateOptions, error) {
	value, err := native.SourceLocateOptionsInit()
	return sourceLocateOptions(value), publicError(err)
}

// ChanHOInitialGuess computes the deprecated Chan-Ho seed through C.
func ChanHOInitialGuess(sensors []SourceSensor, arrivalsS []float64, speedMS float64, mode SourceSolveMode, referenceSensor int) (SourceInitialGuess, error) {
	value, err := native.ChanHOInitialGuess(nativeSourceSensors(sensors), append([]float64(nil), arrivalsS...), speedMS, uint32(mode), referenceSensor)
	return sourceInitialGuess(value), publicError(err)
}

// ChanHoInitialGuess is the conventional mixed-case alias for
// ChanHOInitialGuess.
func ChanHoInitialGuess(sensors []SourceSensor, arrivalsS []float64, speedMS float64, mode SourceSolveMode, referenceSensor int) (SourceInitialGuess, error) {
	return ChanHOInitialGuess(sensors, arrivalsS, speedMS, mode, referenceSensor)
}

// ClosedFormInitialGuess computes the closed-form native source seed.
func ClosedFormInitialGuess(sensors []SourceSensor, arrivalsS []float64, speedMS float64, mode SourceSolveMode, referenceSensor int) (SourceInitialGuess, error) {
	value, err := native.ClosedFormInitialGuess(nativeSourceSensors(sensors), append([]float64(nil), arrivalsS...), speedMS, uint32(mode), referenceSensor)
	return sourceInitialGuess(value), publicError(err)
}

// SourceCovariance is a detached source-state covariance returned by C.
type SourceCovariance struct {
	// Dimension is the state dimension; StateDimension is the state dimension.
	Dimension, StateDimension int
	// State is the row-major full-state covariance, with at most 4 by 4 entries.
	State [16]float64
	// PositionM2 is the row-major position covariance block, at most 3 by 3, in square metres.
	PositionM2 [9]float64
	// HasOriginTimeS2 reports whether OriginTimeS2 contains a valid origin-time variance.
	HasOriginTimeS2 bool
	// OriginTimeS2 is the origin-time variance in seconds squared; TimingSigmaS is the timing sigma in seconds.
	OriginTimeS2, TimingSigmaS float64
}

// SourceCRLBResult contains source-geometry timing dilution values and the
// associated state covariance returned by the native solver.
type SourceCRLBResult struct {
	// DOP contains timing dilution-of-precision values for the source geometry.
	DOP DOP
	// Covariance contains the row-major state and position covariance blocks.
	Covariance SourceCovariance
}

// SourceSensorInfluence is a detached leave-one-out sensor diagnostic.
type SourceSensorInfluence struct {
	// SensorIndex is the zero-based index of the sensor in the input array.
	SensorIndex int
	// ResidualS is the full-solution time-of-arrival residual in seconds.
	ResidualS float64
	// HasLeaveOneOutResidual reports whether LeaveOneOutResidualS is available.
	HasLeaveOneOutResidual bool
	// LeaveOneOutResidualS is the held-out residual in seconds when HasLeaveOneOutResidual is true.
	LeaveOneOutResidualS float64
	// HasPositionDelta reports whether PositionDeltaM is available.
	HasPositionDelta bool
	// PositionDeltaM is the position delta m in metres.
	PositionDeltaM float64
	// HasOriginTimeDelta reports whether OriginTimeDeltaS is available.
	HasOriginTimeDelta bool
	// OriginTimeDeltaS is the leave-one-out origin-time change in seconds when HasOriginTimeDelta is true.
	OriginTimeDeltaS float64
	// LossWeight is the dimensionless robust weight; Score is the native influence diagnostic score.
	LossWeight, Score float64
}

// SourceResidual is one detached source-solve residual row.
type SourceResidual struct {
	// SensorIndex and ReferenceSensorIndex are zero-based indices into the sensor input and its TDOA reference.
	SensorIndex, ReferenceSensorIndex int
	// HasReferenceSensor reports whether ReferenceSensorIndex is valid for this residual.
	HasReferenceSensor bool
	// ResidualS is the time-of-arrival residual in seconds.
	ResidualS float64
}

// SourceSolutionSummary contains detached native solve diagnostics.
type SourceSolutionSummary struct {
	// Dimension is the solved coordinate dimension; ResidualCount and InfluenceCount are the residual and influence-row counts.
	Dimension, ResidualCount, InfluenceCount int
	// PositionM is the position m in metres.
	PositionM [3]float64
	// HasOriginTime reports whether OriginTimeS2 is valid.
	HasOriginTime bool
	// OriginTimeS is the origin time s in seconds.
	OriginTimeS float64
	// HasCovariance reports whether the covariance matrices contain valid values.
	HasCovariance bool
	// GeometryQuality is the geometry-quality diagnostics.
	GeometryQuality GeometryQuality
	// InitialGuess is the initial state guess.
	InitialGuess SourceInitialGuess
	// Status is the native status code.
	Status int32
	// NFEV and NJEV are the nonlinear function and Jacobian evaluation counts.
	NFEV, NJEV int
	// Cost is the native least-squares objective; Optimality is its solver optimality measure.
	Cost, Optimality float64
}

func sourceCovariance(value native.NativeSourceCovariance) SourceCovariance {
	return SourceCovariance{Dimension: value.Dimension, StateDimension: value.StateDimension, State: value.State, PositionM2: value.PositionM2, HasOriginTimeS2: value.HasOriginTimeS2, OriginTimeS2: value.OriginTimeS2, TimingSigmaS: value.TimingSigmaS}
}

func sourceCRLB(value native.NativeSourceCrlb) SourceCRLBResult {
	return SourceCRLBResult{DOP: DOP{GDOP: value.DOP.GDOP, PDOP: value.DOP.PDOP, HDOP: value.DOP.HDOP, VDOP: value.DOP.VDOP, TDOP: value.DOP.TDOP}, Covariance: sourceCovariance(value.Covariance)}
}

func sourceSummary(value native.NativeSourceSolutionSummary) SourceSolutionSummary {
	return SourceSolutionSummary{Dimension: value.Dimension, ResidualCount: value.ResidualCount, InfluenceCount: value.InfluenceCount, PositionM: value.PositionM, HasOriginTime: value.HasOriginTime, OriginTimeS: value.OriginTimeS, HasCovariance: value.HasCovariance, GeometryQuality: GeometryQuality{Tier: ObservabilityTier(value.GeometryQuality.Tier), Redundancy: value.GeometryQuality.Redundancy, Rank: value.GeometryQuality.Rank, ConditionNumber: value.GeometryQuality.ConditionNumber, GDOP: value.GeometryQuality.GDOP, RAIMCheckable: value.GeometryQuality.RAIMCheckable, CovarianceValidated: value.GeometryQuality.CovarianceValidated}, InitialGuess: sourceInitialGuess(value.InitialGuess), Status: value.Status, NFEV: value.NFEV, NJEV: value.NJEV, Cost: value.Cost, Optimality: value.Optimality}
}

// SourceSolution is a synchronized, non-copyable native source solve handle.
type SourceSolution struct {
	_      noCopy
	handle *native.SourceSolution
}

// LocateSource solves a source position with the native default influence
// behavior. Inputs are copied before entering C. A solution whose cost,
// optimality, condition number or GDOP is beyond the range of binary64 returns
// StatusInvalidArgument. Residuals above about 1e154 s have squares beyond that
// range; the solver itself mostly refuses them, with StatusSolve.
func LocateSource(sensors []SourceSensor, arrivalsS []float64, speedMS float64, options *SourceLocateOptions) (*SourceSolution, error) {
	nativeOptions, err := statedSourceLocateOptions(options)
	if err != nil {
		return nil, err
	}
	value, err := native.LocateSource(nativeSourceSensors(sensors), append([]float64(nil), arrivalsS...), speedMS, nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return &SourceSolution{handle: value}, nil
}

// LocateSourceWith solves a source position and controls influence diagnostics.
// It refuses the same solutions as LocateSource.
func LocateSourceWith(sensors []SourceSensor, arrivalsS []float64, speedMS float64, options *SourceLocateOptions, includeInfluence bool) (*SourceSolution, error) {
	nativeOptions, err := statedSourceLocateOptions(options)
	if err != nil {
		return nil, err
	}
	value, err := native.LocateSourceWith(nativeSourceSensors(sensors), append([]float64(nil), arrivalsS...), speedMS, nativeOptions, includeInfluence)
	if err != nil {
		return nil, publicError(err)
	}
	return &SourceSolution{handle: value}, nil
}

// SourceBatch owns the rows of LocateSourceBatch, one for each event in input order.
type SourceBatch struct {
	_      noCopy
	handle *native.SourceBatch
}

// LocateSourceBatch locates one source for each event with one array of sensors.
// arrivalsS[i] holds the arrival times of event i in seconds, one for each sensor in
// the order of sensors. The other arguments are those of LocateSourceWith and apply
// to every event. With parallel the events are solved on several threads; the rows
// are the same.
//
// Row i is what LocateSourceWith gives for arrivalsS[i], bit for bit. An event that
// cannot be solved fails in its own row and leaves the others as they are; Solution
// says how its error compares with that of LocateSourceWith. A fault that the solver
// finds in the sensors, the speed or the options is the error of every row. A mode,
// loss or step that does not exist, an option that the mode or loss does not use, a
// negative ReferenceSensor or MaxNFEV and a sensor dimension other than 2 or 3 fail
// the call. Without events the batch is empty; without sensors every event fails in
// its row. Do not change arrivalsS during the call: a row whose length changes while
// the times are copied fails the call.
func LocateSourceBatch(sensors []SourceSensor, arrivalsS [][]float64, speedMS float64, options *SourceLocateOptions, includeInfluence, parallel bool) (*SourceBatch, error) {
	nativeOptions, err := statedSourceLocateOptions(options)
	if err != nil {
		return nil, err
	}
	value, err := native.LocateSourceBatch(nativeSourceSensors(sensors), arrivalsS, speedMS, nativeOptions, includeInfluence, parallel)
	if err != nil {
		return nil, publicError(err)
	}
	return &SourceBatch{handle: value}, nil
}

// Close releases the rows and is idempotent. Solutions taken from the batch stay open.
func (b *SourceBatch) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return publicError(b.handle.Close())
}

// Count returns the number of rows, equal to the number of events.
func (b *SourceBatch) Count() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	value, err := b.handle.Count()
	return value, publicError(err)
}

// Solution returns an owning handle for the solution of event i. For an event that
// was not solved it returns the error of LocateSourceWith, a *StatusError with its
// *EngineError; only the C function that the text names differs. An event with
// another number of arrival times than sensors, and every event of a batch without
// sensors, has StatusInvalidArgument in both calls. The batch adds the text and the
// *EngineError of the engine. An index out of range is refused.
func (b *SourceBatch) Solution(i int) (*SourceSolution, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	value, err := b.handle.Solution(i)
	if err != nil {
		return nil, publicError(err)
	}
	return &SourceSolution{handle: value}, nil
}

// Close releases the native source solution and is idempotent.
func (s *SourceSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Covariance returns the detached covariance and its native availability bit.
func (s *SourceSolution) Covariance() (SourceCovariance, bool, error) {
	if s == nil || s.handle == nil {
		return SourceCovariance{}, false, ErrClosed
	}
	value, present, err := s.handle.Covariance()
	return sourceCovariance(value), present, publicError(err)
}

// Influences returns detached per-sensor diagnostics.
func (s *SourceSolution) Influences() ([]SourceSensorInfluence, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.Influences()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]SourceSensorInfluence, len(values))
	for i, value := range values {
		result[i] = SourceSensorInfluence{SensorIndex: value.SensorIndex, ResidualS: value.ResidualS, HasLeaveOneOutResidual: value.HasLeaveOneOutResidual, LeaveOneOutResidualS: value.LeaveOneOutResidualS, HasPositionDelta: value.HasPositionDelta, PositionDeltaM: value.PositionDeltaM, HasOriginTimeDelta: value.HasOriginTimeDelta, OriginTimeDeltaS: value.OriginTimeDeltaS, LossWeight: value.LossWeight, Score: value.Score}
	}
	return result, nil
}

// Residuals returns detached source-solve residual rows.
func (s *SourceSolution) Residuals() ([]SourceResidual, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.Residuals()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]SourceResidual, len(values))
	for i, value := range values {
		result[i] = SourceResidual{SensorIndex: value.SensorIndex, ReferenceSensorIndex: value.ReferenceSensorIndex, HasReferenceSensor: value.HasReferenceSensor, ResidualS: value.ResidualS}
	}
	return result, nil
}

// Summary returns detached native source-solve diagnostics.
func (s *SourceSolution) Summary() (SourceSolutionSummary, error) {
	if s == nil || s.handle == nil {
		return SourceSolutionSummary{}, ErrClosed
	}
	value, err := s.handle.Summary()
	return sourceSummary(value), publicError(err)
}

// SourceCRLB computes the native timing Cramér–Rao bound and DOP.
func SourceCRLB(sensors []SourceSensor, sourcePositionM []float64, speedMS, timingSigmaS float64) (SourceCRLBResult, error) {
	value, err := native.SourceCRLB(nativeSourceSensors(sensors), append([]float64(nil), sourcePositionM...), speedMS, timingSigmaS)
	return sourceCRLB(value), publicError(err)
}

// SourceCrlb is the mixed-case alias for SourceCRLB.
func SourceCrlb(sensors []SourceSensor, sourcePositionM []float64, speedMS, timingSigmaS float64) (SourceCRLBResult, error) {
	return SourceCRLB(sensors, sourcePositionM, speedMS, timingSigmaS)
}

// SourceDOP computes the native timing dilution of precision.
func SourceDOP(sensors []SourceSensor, sourcePositionM []float64, speedMS float64) (DOP, error) {
	value, err := native.SourceDOP(nativeSourceSensors(sensors), append([]float64(nil), sourcePositionM...), speedMS)
	return DOP{GDOP: value.GDOP, PDOP: value.PDOP, HDOP: value.HDOP, VDOP: value.VDOP, TDOP: value.TDOP}, publicError(err)
}

// BroadcastReasonKind explains why a fallback used broadcast ephemeris.
type BroadcastReasonKind uint32

const (
	// BroadcastReasonPreciseUnavailable identifies the broadcast reason precise unavailable case.
	BroadcastReasonPreciseUnavailable BroadcastReasonKind = BroadcastReasonKind(native.BroadcastReasonPreciseUnavailableValue)
	// BroadcastReasonPreciseDegradedUnusable identifies the broadcast reason precise degraded unusable case.
	BroadcastReasonPreciseDegradedUnusable BroadcastReasonKind = BroadcastReasonKind(native.BroadcastReasonPreciseDegradedUnusableValue)
)

// FixSourceKind identifies the ephemeris source of a fallback result.
type FixSourceKind uint32

const (
	// FixSourcePrecise identifies the fix source precise case.
	FixSourcePrecise FixSourceKind = FixSourceKind(native.FixSourcePreciseValue)
	// FixSourceBroadcast identifies the fix source broadcast case.
	FixSourceBroadcast FixSourceKind = FixSourceKind(native.FixSourceBroadcastValue)
)

// DegradationKind describes native product staleness degradation.
type DegradationKind uint32

const (
	// DegradationExact identifies the degradation exact case.
	DegradationExact DegradationKind = DegradationKind(native.DegradationExactValue)
	// DegradationNearestPrior identifies the degradation nearest prior case.
	DegradationNearestPrior DegradationKind = DegradationKind(native.DegradationNearestPriorValue)
	// DegradationDiurnalShift identifies the degradation diurnal shift case.
	DegradationDiurnalShift DegradationKind = DegradationKind(native.DegradationDiurnalShiftValue)
)

// SelectionStatus is the native precise-product selection record.
type SelectionStatus uint32

const (
	// SelectionOK identifies the selection ok case.
	SelectionOK SelectionStatus = 0
	// SelectionNullPointer identifies the selection null pointer case.
	SelectionNullPointer SelectionStatus = 1
	// SelectionInvalidArgument identifies the selection invalid argument case.
	SelectionInvalidArgument SelectionStatus = 2
	// SelectionInvalidToken identifies the selection invalid token case.
	SelectionInvalidToken SelectionStatus = 3
	// SelectionPanic identifies the selection panic case.
	SelectionPanic SelectionStatus = 4
	// SelectionEmptyProductSet identifies the selection empty product set case.
	SelectionEmptyProductSet SelectionStatus = 5
	// SelectionInvalidRange identifies the selection invalid range case.
	SelectionInvalidRange SelectionStatus = 6
	// SelectionNoPriorProduct identifies the selection no prior product case.
	SelectionNoPriorProduct SelectionStatus = 7
	// SelectionBeyondStalenessCap identifies the selection beyond staleness cap case.
	SelectionBeyondStalenessCap SelectionStatus = 8
	// SelectionInvalidProduct identifies the selection invalid product case.
	SelectionInvalidProduct SelectionStatus = 9
	// SelectionInvalidPolicy identifies the selection invalid policy case.
	SelectionInvalidPolicy SelectionStatus = 10
	// SelectionOverflow identifies the selection overflow case.
	SelectionOverflow SelectionStatus = 11
)

// StalenessMetadata is detached fallback provenance.
type StalenessMetadata struct {
	// Kind is the event or record kind.
	Kind DegradationKind
	// RequestedEpochJ2000S and SourceEpochJ2000S are UTC epochs in seconds from J2000; StalenessS and StalenessDays are their separation in seconds and days.
	RequestedEpochJ2000S, SourceEpochJ2000S, StalenessS, StalenessDays float64
}

// SourcedSolution is a synchronized native fallback result handle.
type SourcedSolution struct {
	_      noCopy
	handle *native.SourcedSolution
}

// Close releases the native sourced solution and is idempotent.
func (s *SourcedSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// BroadcastReason returns C's fallback reason, selection status, metadata and presence.
func (s *SourcedSolution) BroadcastReason() (BroadcastReasonKind, SelectionStatus, StalenessMetadata, bool, error) {
	if s == nil || s.handle == nil {
		return 0, 0, StalenessMetadata{}, false, ErrClosed
	}
	reason, selection, metadata, present, err := s.handle.BroadcastReason()
	return BroadcastReasonKind(reason), SelectionStatus(selection), stalenessMetadata(metadata), present, publicError(err)
}

// BroadcastReasonDetail returns C's complete typed fallback-reason payload as
// detached JSON bytes. It includes the nested selection or precise SPP error
// fields that the compact BroadcastReason accessor intentionally omits.
func (s *SourcedSolution) BroadcastReasonDetail() ([]byte, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.BroadcastReasonDetail()
	return value, publicError(err)
}

// BroadcastReasonDetailValue decodes the complete fallback detail into a
// variant-aware envelope. Nested native diagnostics remain available as raw
// JSON so fields added by newer core versions are not discarded.
func (s *SourcedSolution) BroadcastReasonDetailValue() (BroadcastReasonDetail, error) {
	data, err := s.BroadcastReasonDetail()
	if err != nil {
		return BroadcastReasonDetail{}, err
	}
	return decodeBroadcastReasonDetail(data)
}

func decodeBroadcastReasonDetail(data []byte) (BroadcastReasonDetail, error) {
	var value BroadcastReasonDetail
	if err := json.Unmarshal(data, &value); err != nil {
		return BroadcastReasonDetail{}, err
	}
	value.Raw = append(json.RawMessage(nil), data...)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return BroadcastReasonDetail{}, err
	}
	if value.SelectionError != nil {
		value.SelectionError.Raw = append(json.RawMessage(nil), raw["selection_error"]...)
	}
	if value.Error != nil {
		value.Error.Raw = append(json.RawMessage(nil), raw["error"]...)
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal(raw["error"], &envelope); err != nil {
			return BroadcastReasonDetail{}, err
		}
		fieldsRaw := envelope["fields"]
		value.Error.Fields.Raw = append(json.RawMessage(nil), fieldsRaw...)
		var rawFields map[string]json.RawMessage
		if err := json.Unmarshal(fieldsRaw, &rawFields); err != nil {
			return BroadcastReasonDetail{}, err
		}
		typed, err := native.DecodeEngineJSONFields(fieldsRaw)
		if err != nil {
			return BroadcastReasonDetail{}, err
		}
		value.Error.Fields.TypedFields = typed
		if value.Error.Fields.Cause != nil {
			if err := retainBroadcastLeastSquaresError(value.Error.Fields.Cause, rawFields["cause"]); err != nil {
				return BroadcastReasonDetail{}, err
			}
		}
	}
	if value.SelectionError != nil && value.SelectionError.Cause != nil {
		var selectionFields map[string]json.RawMessage
		if err := json.Unmarshal(raw["selection_error"], &selectionFields); err != nil {
			return BroadcastReasonDetail{}, err
		}
		causeRaw := selectionFields["cause"]
		if len(causeRaw) == 0 {
			return BroadcastReasonDetail{}, errors.New("sidereon: selection cause missing from raw payload")
		}
		if err := retainBroadcastCoreError(value.SelectionError.Cause, causeRaw); err != nil {
			return BroadcastReasonDetail{}, err
		}
	}
	return value, nil
}

func retainBroadcastCoreError(value *BroadcastCoreErrorDetail, rawNode []byte) error {
	value.Raw = append(json.RawMessage(nil), rawNode...)
	fields, err := retainBroadcastCoreFields(&value.Fields, rawNode)
	if err != nil {
		return err
	}
	if nested := value.Fields.Cause; nested != nil {
		return retainBroadcastCoreError(nested, fields["cause"])
	}
	return nil
}

func retainBroadcastLeastSquaresError(value *BroadcastLeastSquaresErrorDetail, rawNode json.RawMessage) error {
	value.Raw = append(json.RawMessage(nil), rawNode...)
	fields, err := retainBroadcastCoreFields(&value.Fields, rawNode)
	if err != nil {
		return err
	}
	if nested := value.Fields.Cause; nested != nil {
		return retainBroadcastCoreError(nested, fields["cause"])
	}
	return nil
}

func retainBroadcastCoreFields(value *BroadcastCoreErrorFields, rawNode []byte) (map[string]json.RawMessage, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(rawNode, &envelope); err != nil {
		return nil, err
	}
	fieldsRaw := envelope["fields"]
	if len(fieldsRaw) == 0 {
		return nil, errors.New("sidereon: typed core error node has no fields object")
	}
	value.Raw = append(json.RawMessage(nil), fieldsRaw...)
	var rawFields map[string]json.RawMessage
	if err := json.Unmarshal(fieldsRaw, &rawFields); err != nil {
		return nil, err
	}
	typedFields, err := native.DecodeEngineJSONFields(fieldsRaw)
	if err != nil {
		return nil, err
	}
	value.TypedFields = typedFields
	return rawFields, nil
}

// BroadcastReasonDetail is the copied complete fallback reason envelope.
// Exactly one variant payload is populated for a valid C result.
type BroadcastReasonDetail struct {
	Family         string                          `json:"family"`
	Kind           string                          `json:"kind"`
	Message        string                          `json:"message"`
	SelectionError *BroadcastSelectionErrorDetail  `json:"selection_error,omitempty"`
	Staleness      *BroadcastReasonDetailStaleness `json:"staleness,omitempty"`
	Error          *BroadcastSppErrorDetail        `json:"error,omitempty"`
	Raw            json.RawMessage                 `json:"-"`
}

// BroadcastReasonDetailStaleness preserves each exact binary64 source value.
type BroadcastReasonDetailStaleness struct {
	Kind                 string      `json:"kind"`
	RequestedEpochJ2000S EngineFloat `json:"requested_epoch_j2000_s"`
	SourceEpochJ2000S    EngineFloat `json:"source_epoch_j2000_s"`
	StalenessS           EngineFloat `json:"staleness_s"`
	StalenessDays        EngineFloat `json:"staleness_days"`
}

// BroadcastSelectionErrorDetail preserves all current selection-error fields.
// Optional exact numeric values use EngineFloat to retain their original bits.
type BroadcastSelectionErrorDetail struct {
	Family               string                    `json:"family"`
	Kind                 string                    `json:"kind"`
	Message              string                    `json:"message"`
	StartEpochJ2000S     *EngineFloat              `json:"start_epoch_j2000_s,omitempty"`
	EndEpochJ2000S       *EngineFloat              `json:"end_epoch_j2000_s,omitempty"`
	RequestedEpochJ2000S *EngineFloat              `json:"requested_epoch_j2000_s,omitempty"`
	SourceEpochJ2000S    *EngineFloat              `json:"source_epoch_j2000_s,omitempty"`
	StalenessS           *EngineFloat              `json:"staleness_s,omitempty"`
	MaxStalenessS        *EngineFloat              `json:"max_staleness_s,omitempty"`
	MessageDetail        string                    `json:"message_detail,omitempty"`
	Context              string                    `json:"context,omitempty"`
	Cause                *BroadcastCoreErrorDetail `json:"cause,omitempty"`
	Raw                  json.RawMessage           `json:"-"`
}

// BroadcastSppErrorDetail retains the complete tagged SPP refusal payload.
type BroadcastSppErrorDetail struct {
	Kind   string                  `json:"kind"`
	Fields BroadcastSppErrorFields `json:"fields"`
	Raw    json.RawMessage         `json:"-"`
}

// BroadcastSppErrorFields contains fields used by every current SPP variant.
type BroadcastSppErrorFields struct {
	Field       string                            `json:"field,omitempty"`
	InputKind   string                            `json:"kind,omitempty"`
	Used        *uint64                           `json:"used,omitempty"`
	Required    *uint64                           `json:"required,omitempty"`
	Cause       *BroadcastLeastSquaresErrorDetail `json:"cause,omitempty"`
	SatelliteID string                            `json:"satellite_id,omitempty"`
	Passes      *uint64                           `json:"passes,omitempty"`
	Reason      string                            `json:"reason,omitempty"`
	Raw         json.RawMessage                   `json:"-"`
	TypedFields map[string]EngineJSONValue        `json:"-"`
}

// BroadcastLeastSquaresErrorDetail is the nested cause of an SPP singular solve.
type BroadcastLeastSquaresErrorDetail struct {
	Kind   string                   `json:"kind"`
	Fields BroadcastCoreErrorFields `json:"fields"`
	Raw    json.RawMessage          `json:"-"`
}

// BroadcastCoreErrorDetail retains a nested core error used by selection.
type BroadcastCoreErrorDetail struct {
	Kind   string                   `json:"kind"`
	Fields BroadcastCoreErrorFields `json:"fields"`
	Raw    json.RawMessage          `json:"-"`
}

// BroadcastCoreErrorFields contains known nested core cause fields and all
// future fields in Raw.
type BroadcastCoreErrorFields struct {
	Message     string                     `json:"message,omitempty"`
	SatelliteID string                     `json:"satellite_id,omitempty"`
	Reason      string                     `json:"reason,omitempty"`
	Field       string                     `json:"field,omitempty"`
	LatIndex    *int64                     `json:"lat_index,omitempty"`
	LonIndex    *int64                     `json:"lon_index,omitempty"`
	Cause       *BroadcastCoreErrorDetail  `json:"cause,omitempty"`
	Raw         json.RawMessage            `json:"-"`
	TypedFields map[string]EngineJSONValue `json:"-"`
}

// IsPreciseExact reports whether C used an exact precise product.
func (s *SourcedSolution) IsPreciseExact() (bool, error) {
	if s == nil || s.handle == nil {
		return false, ErrClosed
	}
	value, err := s.handle.IsPreciseExact()
	return value, publicError(err)
}

// SourceKind reports which ephemeris source produced the fix.
func (s *SourcedSolution) SourceKind() (FixSourceKind, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	value, err := s.handle.SourceKind()
	return FixSourceKind(value), publicError(err)
}

// Staleness returns C's detached source staleness metadata.
func (s *SourcedSolution) Staleness() (StalenessMetadata, bool, error) {
	if s == nil || s.handle == nil {
		return StalenessMetadata{}, false, ErrClosed
	}
	value, present, err := s.handle.Staleness()
	return stalenessMetadata(value), present, publicError(err)
}

// Solution returns a detached receiver solution produced by C.
func (s *SourcedSolution) Solution() (SPPSolution, error) {
	if s == nil || s.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	value, err := s.handle.Solution()
	return publicSPPSolution(value), publicError(err)
}

func stalenessMetadata(value native.NativeStalenessMetadata) StalenessMetadata {
	return StalenessMetadata{Kind: DegradationKind(value.Kind), RequestedEpochJ2000S: value.RequestedEpochJ2000S, SourceEpochJ2000S: value.SourceEpochJ2000S, StalenessS: value.StalenessS, StalenessDays: value.StalenessDays}
}

// CNAVURANEDM evaluates the native CNAV time-dependent NED URA value. Week and
// seconds of the query count in GPST, as params.Top does; a Top in another scale
// than GPST or QZSST returns StatusInvalidArgument.
func CNAVURANEDM(params BroadcastCNAV, queryWeek uint32, queryTOW float64) (float64, bool, error) {
	if system := params.Top.System; system != 0 && system != GPST && system != QZSST {
		return 0, false, refusedArgument("BroadcastCNAV.Top.System is neither GPST nor QZSST")
	}
	value, present, err := native.CNAVURANEDM(native.NativeCnavParameters{Present: params.Present, ADOTMS: params.ADOTMPerS, DeltaN0DotRadS2: params.DeltaN0DotRadPerS2, TopWeek: params.Top.Week, TopTOWS: params.Top.TOWSeconds, URAEDIndex: params.URAEDIndex, URANED0Index: params.URANED0Index, URANED1Index: params.URANED1Index, URANED2Index: params.URANED2Index, TransmissionTimeSOW: params.TransmissionTimeSOW, HasFlags: params.HasFlags, Flags: params.Flags}, queryWeek, queryTOW)
	return value, present, publicError(err)
}

// CNAVUraNedM is the conventional mixed-case alias for CNAVURANEDM.
func CNAVUraNedM(params BroadcastCNAV, queryWeek uint32, queryTOW float64) (float64, bool, error) {
	return CNAVURANEDM(params, queryWeek, queryTOW)
}

// CNAVURANominalM returns the native nominal CNAV URA for an index.
func CNAVURANominalM(index int8) (float64, bool, error) {
	value, present, err := native.CNAVURANominalM(index)
	return value, present, publicError(err)
}

// CNAVUraNominalM is the conventional mixed-case alias for CNAVURANominalM.
func CNAVUraNominalM(index int8) (float64, bool, error) {
	return CNAVURANominalM(index)
}

// PseudorangeVarianceOptionsInit returns native pseudorange-variance defaults.
func PseudorangeVarianceOptionsInit() (PseudorangeVarianceOptions, error) {
	value, err := native.PseudorangeVarianceOptionsInit()
	return PseudorangeVarianceOptions{HasAM: true, AM: value.AM, HasBM: true, BM: value.BM, Model: PseudorangeVarianceModel(value.Model), HasCN0: value.HasCN0, CN0DBHz: value.CN0DBHz, HasCN0ScaleM2: true, CN0ScaleM2: value.CN0ScaleM2}, publicError(err)
}

// PseudorangeVariance evaluates the selected native pseudorange model.
func PseudorangeVariance(elevationDeg float64, options PseudorangeVarianceOptions) (float64, error) {
	if err := checkModes(anyUse, options); err != nil {
		return 0, err
	}
	value, err := native.PseudorangeVariance(elevationDeg, nativeVarianceOptions(options))
	return value, publicError(err)
}

// SolutionValidationOptions configures native receiver plausibility gates.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type SolutionValidationOptions struct {
	// HasMaxGDOP states MaxGDOP when it is zero.
	HasMaxGDOP bool
	// MaxGDOP is the dimensionless GDOP ceiling. DGNSS position, Doppler, and
	// static-position solves refuse a stated ceiling.
	MaxGDOP float64
	// HasMaxPDOP states MaxPDOP when it is zero.
	HasMaxPDOP bool
	// MaxPDOP is the optional dimensionless PDOP limit; the radius and residual limits are metres.
	MaxPDOP, MinPlausibleRadiusM, MaxPlausibleRadiusM, MaxConvergedResidualRMSM float64
}

// SolutionValidationOptionsInit returns the limits that each receiver solve has
// by default: a radius between the smallest and the largest of the Earth's
// surface with a margin, and an RMS of the residuals up to 10 km.
func SolutionValidationOptionsInit() (SolutionValidationOptions, error) {
	return publicValidationOptions(native.SolutionValidationOptionsInit())
}

// SolutionValidationOptionsNone returns limits that accept every solution with a
// finite position, finite residuals and full-rank geometry. Given to a solve
// they switch its default limits off.
func SolutionValidationOptionsNone() (SolutionValidationOptions, error) {
	return publicValidationOptions(native.SolutionValidationOptionsNone())
}

func publicValidationOptions(value native.NativeSolutionValidationOptions, err error) (SolutionValidationOptions, error) {
	return SolutionValidationOptions{HasMaxGDOP: value.HasMaxGDOP, MaxGDOP: value.MaxGDOP, HasMaxPDOP: value.HasMaxPDOP, MaxPDOP: value.MaxPDOP, MinPlausibleRadiusM: value.MinPlausibleRadiusM, MaxPlausibleRadiusM: value.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: value.MaxConvergedResidualRMSM}, publicError(err)
}
