package sidereon

import "sidereon.dev/go/v4/internal/native"

// OrbitFitOptions controls precise-ephemeris initial-state fitting. Lengths
// in residual diagnostics are metres; the fitted state uses km and km/s.
// OrbitFitOptions configures force model, integrator, tolerances, and residual-ledger limits.
// Use Equal to compare values.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type OrbitFitOptions struct {
	ForceModel      PropagationForceModel
	ForceComponents ForceModelComponents
	// MuKm3PerS2Enabled reports whether MuKm3PerS2 is supplied.
	MuKm3PerS2Enabled bool
	// MuKm3PerS2 is the gravitational parameter in km³/s² used when
	// MuKm3PerS2Enabled is true. PropagationForceModelEarthPhaseA and
	// PropagationForceModelEarthPhaseB have their own gravitational parameter;
	// a value given here is refused with them. In a
	// PropagationForceModelComposite it applies to two-body and zonal gravity;
	// the other components keep their own values.
	MuKm3PerS2 float64
	Integrator PropagationIntegrator
	// AbsTol is the absolute integration tolerance.
	// RK4 refuses a value that is not the default.
	AbsTol float64
	// RelTol is the relative integration tolerance.
	// Only Dormand-Prince 5(4) reads it. The other methods refuse a value that
	// is not the default; the automatic choice runs 8(5,3).
	RelTol float64
	// InitialStepS is the initial integration step in seconds.
	// Dormand-Prince 8(5,3), which the automatic choice runs, refuses a value
	// that is not the default.
	InitialStepS float64
	// MinStepS is the minimum integration step in seconds.
	MinStepS float64
	// HasMinStepS reports that MinStepS is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinStepS.
	HasMinStepS bool
	// MaxStepS is the maximum integration step in seconds.
	// RK4 refuses a value that is not the default.
	MaxStepS float64
	// MaxSteps is the maximum integration step count.
	MaxSteps uint32
	// SolverGTol is the gradient stopping tolerance.
	SolverGTol float64
	// SolverFTol is the cost stopping tolerance.
	SolverFTol float64
	// SolverXTol is the step stopping tolerance.
	SolverXTol float64
	// SolverMaxNFEV is the solver function-evaluation limit.
	SolverMaxNFEV    int
	MinLedgerSamples int
	// HasDrag reports whether drag parameters are supplied.
	HasDrag bool
	Drag    DragParameters
}

// Equal compares fit settings and the settings of enabled forces.
func (value OrbitFitOptions) Equal(other OrbitFitOptions) bool {
	value, other = stated(value), stated(other)
	if !value.ForceComponents.Equal(other.ForceComponents) ||
		!equalOptionalValue(value.MuKm3PerS2Enabled, value.MuKm3PerS2, other.MuKm3PerS2Enabled, other.MuKm3PerS2) ||
		!equalOptionalValue(value.HasDrag, value.Drag, other.HasDrag, other.Drag) {
		return false
	}
	value.ForceComponents, other.ForceComponents = ForceModelComponents{}, ForceModelComponents{}
	value.MuKm3PerS2, other.MuKm3PerS2 = 0, 0
	value.Drag, other.Drag = DragParameters{}, DragParameters{}
	return value == other
}

// PreciseEphemerisSample is one precise-orbit sample with epoch, ECEF position, and clock value.
type PreciseEphemerisSample struct {
	// Satellite identifies the GNSS satellite associated with this record.
	Satellite string
	TimeScale TimeScale
	// EpochJ2000S is the sample epoch in seconds from J2000.
	EpochJ2000S float64
	// PositionECEFM contains metres.
	PositionECEFM [3]float64
	// HasClock reports whether a clock value is supplied.
	HasClock bool
	// ClockS is the optional satellite-clock value in seconds;
	// HasClock states it when it is zero.
	ClockS float64
	// ClockEvent reports whether the sample marks a clock event.
	ClockEvent bool
}

// OrbitFitCovarianceKind identifies whether the orbit-fit covariance is estimated or unbounded.
type OrbitFitCovarianceKind uint32

const (
	// OrbitFitCovarianceEstimated marks a covariance matrix estimated by the orbit fit.
	OrbitFitCovarianceEstimated OrbitFitCovarianceKind = 0
	// OrbitFitCovarianceUnbounded marks an unbounded covariance returned when estimation is unavailable.
	OrbitFitCovarianceUnbounded OrbitFitCovarianceKind = 1
)

// OrbitFitCovariance contains the row-major 6x6 orbit-fit covariance and its mixed position/velocity units.
type OrbitFitCovariance struct {
	Kind OrbitFitCovarianceKind
	// Matrix is the row-major 6x6 covariance for [x, y, z, vx, vy, vz], with position and velocity units.
	Matrix [36]float64
}

// GeometryQuality reports orbit-fit observability tier and redundancy.
type GeometryQuality struct {
	Tier       ObservabilityTier
	Redundancy int32
	// Rank is the fitted design-matrix rank.
	Rank int
	// ConditionNumber is the design-matrix condition number.
	ConditionNumber float64
	// GDOP is the geometric dilution of precision.
	GDOP float64
	// RAIMCheckable reports whether RAIM can test the solution.
	RAIMCheckable bool
	// CovarianceValidated reports whether the covariance passed validation.
	CovarianceValidated bool
}

// OrbitFitSolution contains the fitted orbit initial state, covariance, geometry quality, and iteration count.
type OrbitFitSolution struct {
	// Satellite identifies the GNSS satellite associated with this record.
	Satellite       string
	InitialState    CartesianState
	Covariance      OrbitFitCovariance
	GeometryQuality GeometryQuality
	// SeedRMS3DM contains metres.
	SeedRMS3DM float64
	// FitRMS3DM contains metres.
	FitRMS3DM  float64
	Iterations int
}

// OrbitResidualStats contains position residual statistics in metres for an orbit-fit ledger.
type OrbitResidualStats struct {
	// RadialRMSM contains metres.
	RadialRMSM float64
	// AlongRMSM contains metres.
	AlongRMSM float64
	// CrossRMSM contains metres.
	CrossRMSM float64
	// RMS3DM contains metres.
	RMS3DM float64
	// N is the number of residual samples contributing to the statistics.
	N int
	// LowSampleCount reports whether too few samples were available.
	LowSampleCount bool
}

// OrbitSatelliteResidualEntry associates one satellite with its orbit-fit residual statistics.
type OrbitSatelliteResidualEntry struct {
	// Satellite identifies the GNSS satellite associated with this record.
	Satellite string
	Stats     OrbitResidualStats
}

// OrbitConstellationResidualEntry associates one GNSS constellation with its orbit-fit residual statistics.
type OrbitConstellationResidualEntry struct {
	// System identifies the GNSS constellation or constellation set.
	System uint32
	Stats  OrbitResidualStats
}

// OrbitArcSpan contains the start/end epochs and duration of an orbit-fit arc.
type OrbitArcSpan struct {
	TimeScale TimeScale
	// StartJ2000S is the arc start in seconds from J2000.
	StartJ2000S float64
	// EndJ2000S is the arc end in seconds from J2000.
	EndJ2000S float64
	// DurationS is the arc duration in seconds.
	DurationS float64
}

// OrbitFitReport owns a C fit report and may not be copied after use.
type OrbitFitReport struct {
	_      noCopy
	handle *native.OrbitFitReport
}

func nativeOrbitFitOptions(value OrbitFitOptions) native.OrbitFitOptions {
	value = orbitFitOptionsDefaults.complete(value)
	return native.OrbitFitOptions{
		ForceModel: nativePropagationForceModel(value.ForceModel), ForceComponents: nativeForceComponents(value.ForceComponents),
		MuKm3PerS2Enabled: value.MuKm3PerS2Enabled, MuKm3PerS2: value.MuKm3PerS2,
		Integrator: nativePropagationIntegrator(value.Integrator), AbsTol: value.AbsTol, RelTol: value.RelTol, InitialStepS: value.InitialStepS, MinStepS: value.MinStepS, MaxStepS: value.MaxStepS, MaxSteps: value.MaxSteps,
		SolverGTol: value.SolverGTol, SolverFTol: value.SolverFTol, SolverXTol: value.SolverXTol, SolverMaxNFEV: value.SolverMaxNFEV, MinLedgerSamples: value.MinLedgerSamples,
		HasDrag: value.HasDrag, Drag: native.DragParameters{BCFactorM2PerKg: value.Drag.BCFactorM2PerKg, Weather: nativeSpaceWeather(value.Drag.Weather), CutoffAltitudeKm: value.Drag.CutoffAltitudeKm},
	}
}

func publicOrbitFitOptions(value native.OrbitFitOptions) OrbitFitOptions {
	return OrbitFitOptions{
		ForceModel: publicPropagationForceModel(value.ForceModel), ForceComponents: publicForceComponents(value.ForceComponents),
		MuKm3PerS2Enabled: value.MuKm3PerS2Enabled, MuKm3PerS2: value.MuKm3PerS2, Integrator: publicPropagationIntegrator(value.Integrator),
		AbsTol: value.AbsTol, RelTol: value.RelTol, InitialStepS: value.InitialStepS, HasMinStepS: true, MinStepS: value.MinStepS, MaxStepS: value.MaxStepS, MaxSteps: value.MaxSteps,
		SolverGTol: value.SolverGTol, SolverFTol: value.SolverFTol, SolverXTol: value.SolverXTol, SolverMaxNFEV: value.SolverMaxNFEV, MinLedgerSamples: value.MinLedgerSamples,
		HasDrag: value.HasDrag, Drag: publicDragParameters(value.Drag),
	}
}

func nativePreciseSample(value PreciseEphemerisSample) native.PreciseEphemerisSample {
	value = stated(value)
	return native.PreciseEphemerisSample{Satellite: value.Satellite, TimeScale: uint32(value.TimeScale), EpochJ2000S: value.EpochJ2000S, PositionECEFM: value.PositionECEFM, HasClock: value.HasClock, ClockS: value.ClockS, ClockEvent: value.ClockEvent}
}

func publicOrbitFit(value *native.OrbitFitReport) *OrbitFitReport {
	if value == nil {
		return nil
	}
	return &OrbitFitReport{handle: value}
}

// OrbitFitOptionsDefaults returns native default force-model, integrator, and tolerance settings.
func OrbitFitOptionsDefaults() (OrbitFitOptions, error) {
	value, err := native.OrbitFitOptionsDefaults()
	return publicOrbitFitOptions(value), publicError(err)
}

// FitSP3PreciseOrbit fits a propagated Cartesian orbit to the supplied SP3 samples.
func FitSP3PreciseOrbit(sp3 *SP3, satellite string, options *OrbitFitOptions) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if options != nil && hasRadiationOptions(options.ForceComponents) {
		return FitSP3PreciseOrbitWithContext(sp3, satellite, options, PropagationEnvironment{})
	}
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	var nativeOptions *native.OrbitFitOptions
	if options != nil {
		value := nativeOrbitFitOptions(*options)
		nativeOptions = &value
	}
	value, err := native.FitSP3PreciseOrbit(sp3.handle, satellite, nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errNilNativeHandle
	}
	return publicOrbitFit(value), nil
}

// FitSP3ECEFPreciseOrbit fits a precise ECEF orbit to one SP3 satellite.
func FitSP3ECEFPreciseOrbit(sp3 *SP3, satellite string, options *OrbitFitOptions) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if options != nil && hasRadiationOptions(options.ForceComponents) {
		return FitSP3ECEFPreciseOrbitWithContext(sp3, satellite, options, PropagationEnvironment{})
	}
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	var nativeOptions *native.OrbitFitOptions
	if options != nil {
		value := nativeOrbitFitOptions(*options)
		nativeOptions = &value
	}
	value, err := native.FitSP3ECEFPreciseOrbit(sp3.handle, satellite, nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errNilNativeHandle
	}
	return publicOrbitFit(value), nil
}

// FitSP3ECEFPreciseOrbits fits propagated Cartesian orbits to the supplied SP3 samples for all selected satellites.
func FitSP3ECEFPreciseOrbits(sp3 *SP3, satellites []string, options *OrbitFitOptions) (*OrbitFitReport, error) {
	return fitSP3ECEFPreciseOrbits(sp3, satellites, options, false)
}

// FitAllSP3ECEFPreciseOrbits fits propagated Cartesian orbits to every satellite in the supplied SP3 product.
func FitAllSP3ECEFPreciseOrbits(sp3 *SP3, options *OrbitFitOptions) (*OrbitFitReport, error) {
	return fitSP3ECEFPreciseOrbits(sp3, nil, options, true)
}

func fitSP3ECEFPreciseOrbits(sp3 *SP3, satellites []string, options *OrbitFitOptions, all bool) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if options != nil && hasRadiationOptions(options.ForceComponents) {
		return fitSP3ECEFPreciseOrbitsWithContext(sp3, satellites, options, all, PropagationEnvironment{})
	}
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	var nativeOptions *native.OrbitFitOptions
	if options != nil {
		value := nativeOrbitFitOptions(*options)
		nativeOptions = &value
	}
	value, err := native.FitSP3ECEFPreciseOrbits(sp3.handle, append([]string(nil), satellites...), nativeOptions, all)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errNilNativeHandle
	}
	return publicOrbitFit(value), nil
}

// FitPreciseEphemerisSamples fits a propagated Cartesian orbit to precise ephemeris samples.
func FitPreciseEphemerisSamples(samples []PreciseEphemerisSample, satellite string, options *OrbitFitOptions) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if options != nil && hasRadiationOptions(options.ForceComponents) {
		return FitPreciseEphemerisSamplesWithContext(samples, satellite, options, PropagationEnvironment{})
	}
	values := make([]native.PreciseEphemerisSample, len(samples))
	for i := range samples {
		values[i] = nativePreciseSample(samples[i])
	}
	var nativeOptions *native.OrbitFitOptions
	if options != nil {
		value := nativeOrbitFitOptions(*options)
		nativeOptions = &value
	}
	value, err := native.FitPreciseEphemerisSamples(values, satellite, nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errNilNativeHandle
	}
	return publicOrbitFit(value), nil
}

// Close releases the native orbit-fit report; repeated calls are safe.
func (r *OrbitFitReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Fits returns detached fitted-orbit solutions from the report.
func (r *OrbitFitReport) Fits() ([]OrbitFitSolution, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	values, err := r.handle.Fits()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]OrbitFitSolution, len(values))
	for i, value := range values {
		out[i] = OrbitFitSolution{Satellite: value.Satellite, InitialState: publicCartesian(value.InitialState), Covariance: OrbitFitCovariance{Kind: OrbitFitCovarianceKind(value.Covariance.Kind), Matrix: value.Covariance.Matrix}, GeometryQuality: GeometryQuality{Tier: ObservabilityTier(value.GeometryQuality.Tier), Redundancy: value.GeometryQuality.Redundancy, Rank: value.GeometryQuality.Rank, ConditionNumber: value.GeometryQuality.ConditionNumber, GDOP: value.GeometryQuality.GDOP, RAIMCheckable: value.GeometryQuality.RAIMCheckable, CovarianceValidated: value.GeometryQuality.CovarianceValidated}, SeedRMS3DM: value.SeedRMS3DM, FitRMS3DM: value.FitRMS3DM, Iterations: value.Iterations}
	}
	return out, nil
}

// SatelliteLedger returns detached residual statistics grouped by satellite.
func (r *OrbitFitReport) SatelliteLedger() ([]OrbitSatelliteResidualEntry, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	values, err := r.handle.SatelliteLedger()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]OrbitSatelliteResidualEntry, len(values))
	for i, value := range values {
		out[i] = OrbitSatelliteResidualEntry{Satellite: value.Satellite, Stats: publicOrbitResidualStats(value.Stats)}
	}
	return out, nil
}

// ConstellationLedger returns detached residual statistics grouped by GNSS constellation.
func (r *OrbitFitReport) ConstellationLedger() ([]OrbitConstellationResidualEntry, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	values, err := r.handle.ConstellationLedger()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]OrbitConstellationResidualEntry, len(values))
	for i, value := range values {
		out[i] = OrbitConstellationResidualEntry{System: value.System, Stats: publicOrbitResidualStats(value.Stats)}
	}
	return out, nil
}

func publicOrbitResidualStats(value native.OrbitResidualStats) OrbitResidualStats {
	return OrbitResidualStats{RadialRMSM: value.RadialRMSM, AlongRMSM: value.AlongRMSM, CrossRMSM: value.CrossRMSM, RMS3DM: value.RMS3DM, N: value.N, LowSampleCount: value.LowSampleCount}
}

// ArcSpan returns the fitted orbit arc time span.
func (r *OrbitFitReport) ArcSpan() (OrbitArcSpan, error) {
	if r == nil || r.handle == nil {
		return OrbitArcSpan{}, ErrClosed
	}
	value, err := r.handle.ArcSpan()
	return OrbitArcSpan{TimeScale: TimeScale(value.TimeScale), StartJ2000S: value.StartJ2000S, EndJ2000S: value.EndJ2000S, DurationS: value.DurationS}, publicError(err)
}

func orbitFitEnvironment(options *OrbitFitOptions, environment PropagationEnvironment) (*native.OrbitFitOptions, native.PropagationEnvironment) {
	if options == nil {
		return nil, nativePropagationEnvironment(ForceModelComponents{}, environment)
	}
	value := nativeOrbitFitOptions(*options)
	return &value, nativePropagationEnvironment(options.ForceComponents, environment)
}

// FitSP3PreciseOrbitWithContext fits a propagated Cartesian orbit with an explicit force environment.
func FitSP3PreciseOrbitWithContext(sp3 *SP3, satellite string, options *OrbitFitOptions, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironment(options, environment)
	value, err := native.FitSP3PreciseOrbitWithContext(nativeSP3Handle(sp3), satellite, input, false, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitSP3ECEFPreciseOrbitWithContext fits an orbit from Earth-fixed SP3 positions with an explicit force environment.
func FitSP3ECEFPreciseOrbitWithContext(sp3 *SP3, satellite string, options *OrbitFitOptions, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironment(options, environment)
	value, err := native.FitSP3PreciseOrbitWithContext(nativeSP3Handle(sp3), satellite, input, true, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitSP3ECEFPreciseOrbitsWithContext fits selected satellites with an explicit force environment.
func FitSP3ECEFPreciseOrbitsWithContext(sp3 *SP3, satellites []string, options *OrbitFitOptions, environment PropagationEnvironment) (*OrbitFitReport, error) {
	return fitSP3ECEFPreciseOrbitsWithContext(sp3, satellites, options, false, environment)
}

// FitAllSP3ECEFPreciseOrbitsWithContext fits every satellite with an explicit force environment.
func FitAllSP3ECEFPreciseOrbitsWithContext(sp3 *SP3, options *OrbitFitOptions, environment PropagationEnvironment) (*OrbitFitReport, error) {
	return fitSP3ECEFPreciseOrbitsWithContext(sp3, nil, options, true, environment)
}

func fitSP3ECEFPreciseOrbitsWithContext(sp3 *SP3, satellites []string, options *OrbitFitOptions, all bool, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironment(options, environment)
	value, err := native.FitSP3ECEFPreciseOrbitsWithContext(nativeSP3Handle(sp3), satellites, input, all, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitPreciseEphemerisSamplesWithContext fits an orbit to sampled positions with an explicit force environment.
func FitPreciseEphemerisSamplesWithContext(samples []PreciseEphemerisSample, satellite string, options *OrbitFitOptions, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironment(options, environment)
	value, err := native.FitPreciseEphemerisSamplesWithContext(orbitMap(samples, nativePreciseSample), satellite, input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// OrbitFitEstimator selects the least-squares estimator for a state-only precise-orbit fit.
type OrbitFitEstimator uint32

const (
	// OrbitFitEstimatorAuto tries normalized QR and falls back to trust region
	// when needed, or selects trust region directly when non-default trust-region
	// stopping tolerances or linear solver are configured.
	OrbitFitEstimatorAuto OrbitFitEstimator = iota
	// OrbitFitEstimatorNormalizedQR uses normalized Gauss-Newton iteration with
	// six Cartesian drivers and returns an error if that fit fails.
	OrbitFitEstimatorNormalizedQR
	// OrbitFitEstimatorTrustRegion uses the Levenberg-damped solver with a
	// finite-difference Jacobian.
	OrbitFitEstimatorTrustRegion
)

// DefaultOrbitFitEstimator returns the engine's default state-only orbit-fit estimator.
func DefaultOrbitFitEstimator() OrbitFitEstimator {
	return OrbitFitEstimator(native.DefaultOrbitFitEstimator())
}

// TrustRegionSolve selects the dense subproblem solver used by trust-region least squares.
type TrustRegionSolve uint32

const (
	// TrustRegionSolveOwnedGaussianFirstTie selects deterministic fixed-order
	// Gaussian elimination with partial pivoting. It is the default.
	TrustRegionSolveOwnedGaussianFirstTie TrustRegionSolve = iota
	// TrustRegionSolveNalgebraLU selects dense LU factorization.
	TrustRegionSolveNalgebraLU
)

// DefaultTrustRegionSolve returns the engine's default trust-region linear solver.
func DefaultTrustRegionSolve() TrustRegionSolve {
	return publicTrustRegionSolve(native.DefaultTrustRegionSolve())
}

// OrbitFitOptionsV2 extends OrbitFitOptions with estimator selection,
// trust-region linear solver selection, an optional explicit integration method,
// and optional geometry-quality classification thresholds.
// Use Equal to compare values.
type OrbitFitOptionsV2 struct {
	// Base holds force-model, integrator, tolerance, and residual-ledger settings.
	Base OrbitFitOptions
	// Estimator selects the state-only orbit-fit estimator.
	Estimator OrbitFitEstimator
	// LinearSolve selects the linear solver of the trust-region estimator. With
	// OrbitFitEstimatorNormalizedQR another value than the default is refused.
	LinearSolve TrustRegionSolve
	// HasLinearSolve reports that LinearSolve is stated. The zero value is the
	// default, so it is not needed.
	HasLinearSolve bool
	// HasExplicitMethod reports whether ExplicitMethod overrides Base.Integrator.
	HasExplicitMethod bool
	// ExplicitMethod selects the numerical integration method;
	// HasExplicitMethod states it when it is zero.
	ExplicitMethod IntegrationMethod
	// GeometryThresholds optionally overrides the engine's geometry-quality
	// classification thresholds (CondCutoff and GDOPCutoff). Nil uses engine defaults.
	GeometryThresholds *GeometryQualityThresholds
}

// Equal compares extended orbit-fit settings.
func (value OrbitFitOptionsV2) Equal(other OrbitFitOptionsV2) bool {
	value, other = stated(value), stated(other)
	return value.Base.Equal(other.Base) &&
		value.Estimator == other.Estimator &&
		value.LinearSolve == other.LinearSolve && value.HasLinearSolve == other.HasLinearSolve &&
		equalOptionalValue(value.HasExplicitMethod, value.ExplicitMethod, other.HasExplicitMethod, other.ExplicitMethod) &&
		equalPointerValue(value.GeometryThresholds, other.GeometryThresholds)
}

func nativeOrbitFitOptionsV2(value OrbitFitOptionsV2) native.OrbitFitOptionsV2 {
	value = orbitFitOptionsV2Defaults.complete(value)
	var thresholds *native.GeometryQualityThresholds
	value.GeometryThresholds = geometryQualityThresholdsDefaults.completePointer(value.GeometryThresholds)
	if value.GeometryThresholds != nil {
		t := native.GeometryQualityThresholds{
			CondCutoff: value.GeometryThresholds.CondCutoff,
			GDOPCutoff: value.GeometryThresholds.GDOPCutoff,
		}
		thresholds = &t
	}
	return native.OrbitFitOptionsV2{
		Base:               nativeOrbitFitOptions(value.Base),
		Estimator:          uint32(value.Estimator),
		LinearSolve:        nativeTrustRegionSolve(value.LinearSolve),
		HasExplicitMethod:  value.HasExplicitMethod,
		ExplicitMethod:     uint32(value.ExplicitMethod),
		GeometryThresholds: thresholds,
	}
}

func publicOrbitFitOptionsV2(value native.OrbitFitOptionsV2) OrbitFitOptionsV2 {
	var thresholds *GeometryQualityThresholds
	if value.GeometryThresholds != nil {
		t := GeometryQualityThresholds{
			CondCutoff: value.GeometryThresholds.CondCutoff,
			GDOPCutoff: value.GeometryThresholds.GDOPCutoff,
		}
		thresholds = &t
	}
	return OrbitFitOptionsV2{
		Base:               publicOrbitFitOptions(value.Base),
		Estimator:          OrbitFitEstimator(value.Estimator),
		LinearSolve:        publicTrustRegionSolve(value.LinearSolve),
		HasLinearSolve:     true,
		HasExplicitMethod:  value.HasExplicitMethod,
		ExplicitMethod:     IntegrationMethod(value.ExplicitMethod),
		GeometryThresholds: thresholds,
	}
}

// OrbitFitOptionsV2Defaults returns extended orbit-fit options initialized with
// core defaults (OrbitFitEstimatorAuto).
func OrbitFitOptionsV2Defaults() (OrbitFitOptionsV2, error) {
	value, err := native.OrbitFitOptionsV2Defaults()
	return publicOrbitFitOptionsV2(value), publicError(err)
}

// OrbitFitOptionsV2TrustRegion returns extended orbit-fit options configured for
// the damped finite-difference trust-region estimator with the selected linear solver.
func OrbitFitOptionsV2TrustRegion(linearSolve TrustRegionSolve) (OrbitFitOptionsV2, error) {
	value, err := native.OrbitFitOptionsV2TrustRegion(nativeTrustRegionSolve(linearSolve))
	return publicOrbitFitOptionsV2(value), publicError(err)
}

// OrbitFitOptionsV3Defaults returns extended orbit-fit options initialized with
// core defaults (OrbitFitEstimatorAuto) and populated default GeometryThresholds.
func OrbitFitOptionsV3Defaults() (OrbitFitOptionsV2, error) {
	value, err := native.OrbitFitOptionsV3Defaults()
	return publicOrbitFitOptionsV2(value), publicError(err)
}

// OrbitFitOptionsV3TrustRegion returns extended orbit-fit options configured for
// the damped finite-difference trust-region estimator with the selected linear
// solver and populated default GeometryThresholds.
func OrbitFitOptionsV3TrustRegion(linearSolve TrustRegionSolve) (OrbitFitOptionsV2, error) {
	value, err := native.OrbitFitOptionsV3TrustRegion(nativeTrustRegionSolve(linearSolve))
	return publicOrbitFitOptionsV2(value), publicError(err)
}

func orbitFitEnvironmentV2(options *OrbitFitOptionsV2, environment PropagationEnvironment) (*native.OrbitFitOptionsV2, native.PropagationEnvironment) {
	if options == nil {
		return nil, nativePropagationEnvironment(ForceModelComponents{}, environment)
	}
	value := nativeOrbitFitOptionsV2(*options)
	return &value, nativePropagationEnvironment(options.Base.ForceComponents, environment)
}

// FitSP3PreciseOrbitV2 fits one satellite from a parsed SP3 product using
// extended orbit-fit options and an optional force environment.
func FitSP3PreciseOrbitV2(sp3 *SP3, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitSP3PreciseOrbitV2(nativeSP3Handle(sp3), satellite, input, false, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitSP3ECEFPreciseOrbitV2 fits one satellite from a parsed ECEF SP3 product
// using extended orbit-fit options and an optional force environment.
func FitSP3ECEFPreciseOrbitV2(sp3 *SP3, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitSP3PreciseOrbitV2(nativeSP3Handle(sp3), satellite, input, true, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitSP3ECEFPreciseOrbitsV2 fits selected satellites from a parsed ECEF SP3
// product using extended orbit-fit options and an optional force environment.
func FitSP3ECEFPreciseOrbitsV2(sp3 *SP3, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	return fitSP3ECEFPreciseOrbitsV2(sp3, satellites, options, false, environment)
}

// FitAllSP3ECEFPreciseOrbitsV2 fits every satellite from a parsed ECEF SP3
// product using extended orbit-fit options and an optional force environment.
func FitAllSP3ECEFPreciseOrbitsV2(sp3 *SP3, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	return fitSP3ECEFPreciseOrbitsV2(sp3, nil, options, true, environment)
}

func fitSP3ECEFPreciseOrbitsV2(sp3 *SP3, satellites []string, options *OrbitFitOptionsV2, all bool, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitSP3ECEFPreciseOrbitsV2(nativeSP3Handle(sp3), satellites, input, all, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitPreciseEphemerisSamplesV2 fits one satellite from canonical precise-ephemeris
// samples using extended orbit-fit options and an optional force environment.
func FitPreciseEphemerisSamplesV2(samples []PreciseEphemerisSample, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitPreciseEphemerisSamplesV2(orbitMap(samples, nativePreciseSample), satellite, input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}
