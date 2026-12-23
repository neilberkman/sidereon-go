package sidereon

import "sidereon.dev/go/v4/internal/native"

// Covariance6 is a value-owned row-major six-by-six covariance matrix.
// Methods delegate validation and transformations to the C library.
type Covariance6 struct {
	// Values is a row-major covariance in caller-selected units.
	Values [6][6]float64
}

// CovarianceValidation contains the C library's matrix validation results.
type CovarianceValidation struct {
	// Symmetric reports C's symmetry check.
	Symmetric bool
	// PositiveSemidefinite reports C's PSD check.
	PositiveSemidefinite bool
}

// CovarianceFrame identifies inertial or radial/transverse/normal covariance
// coordinates. The C header carries these as the repr(C) discriminants.
type CovarianceFrame uint32

const (
	// CovarianceInertial selects ECI coordinates.
	CovarianceInertial CovarianceFrame = 0
	// CovarianceRTN selects radial/transverse/normal coordinates.
	CovarianceRTN CovarianceFrame = 1
)

// ProcessNoiseKind selects the C process-noise interpretation. Values are
// variances in km²/s³ for the RTN acceleration-PSD form.
type ProcessNoiseKind uint32

const (
	// ProcessNoiseNone disables process noise.
	ProcessNoiseNone ProcessNoiseKind = 0
	// ProcessNoiseRTNAccelerationPSD selects RTN acceleration power spectral density.
	ProcessNoiseRTNAccelerationPSD ProcessNoiseKind = 1
)

// GravityTideSystem selects the tide convention used by Earth gravity.
type GravityTideSystem uint32

const (
	// GravityTideSystemTideFree applies the tide-free convention.
	GravityTideSystemTideFree GravityTideSystem = 0
	// GravityTideSystemZeroTide applies the zero-tide convention.
	GravityTideSystemZeroTide GravityTideSystem = 1
	// GravityTideSystemMeanTide applies the mean-tide convention.
	GravityTideSystemMeanTide GravityTideSystem = 2
)

func nativePropagationConfig(config PropagationConfig) native.NativePropagationConfig {
	config = propagationConfigDefaults.complete(config)
	return native.NativePropagationConfig{
		Epoch: config.EpochTDBSeconds, Position: config.PositionKm, Velocity: config.VelocityKmPerS,
		ForceModel: nativePropagationForceModel(config.ForceModel), Integrator: nativePropagationIntegrator(config.Integrator),
		AbsTol: config.AbsTol, RelTol: config.RelTol, InitialStep: config.InitialStepS,
		MinStep: config.MinStepS, MaxStep: config.MaxStepS, MaxSteps: config.MaxSteps,
		MuEnabled: config.MuEnabled, Mu: config.MuKm3S2, HasDrag: config.HasDrag,
		Drag:            native.DragParameters{BCFactorM2PerKg: config.Drag.BCFactorM2PerKg, Weather: nativeSpaceWeather(config.Drag.Weather), CutoffAltitudeKm: config.Drag.CutoffAltitudeKm},
		ForceComponents: nativeForceComponents(config.ForceComponents),
	}
}

func nativeProcessNoise(noise ProcessNoise) native.NativeProcessNoise {
	return native.NativeProcessNoise{Kind: uint32(noise.Kind), RadialKm2S3: noise.RadialKm2S3, TransverseKm2S3: noise.TransverseKm2S3, NormalKm2S3: noise.NormalKm2S3}
}

// CovarianceFromDiagonal builds a covariance from exactly six diagonal
// variances. The input is copied before crossing the cgo boundary.
func CovarianceFromDiagonal(diagonal []float64) (Covariance6, error) {
	values, err := native.CovarianceFromDiagonal(diagonal)
	return Covariance6{Values: values}, publicError(err)
}

// Validate checks symmetry and positive semidefiniteness.
func (c Covariance6) Validate() (CovarianceValidation, error) {
	validation, err := native.CovarianceValidate(c.Values)
	return CovarianceValidation{
		Symmetric:            validation.Symmetric,
		PositiveSemidefinite: validation.PositiveSemidefinite,
	}, publicError(err)
}

// ToMeters converts a kilometre-based covariance to metre units.
func (c Covariance6) ToMeters() (Covariance6, error) {
	values, err := native.CovarianceKmToM(c.Values)
	return Covariance6{Values: values}, publicError(err)
}

// ToKilometers converts a metre-based covariance to kilometre units.
func (c Covariance6) ToKilometers() (Covariance6, error) {
	values, err := native.CovarianceMToKm(c.Values)
	return Covariance6{Values: values}, publicError(err)
}

// Interpolate returns the C library's PSD-safe interpolation between c and
// other at parameter u.
func (c Covariance6) Interpolate(other Covariance6, u float64) (Covariance6, error) {
	values, err := native.CovarianceInterpolate(c.Values, other.Values, u)
	return Covariance6{Values: values}, publicError(err)
}

// ECIToRTN rotates this covariance from ECI to RTN using state position and velocity.
func (c Covariance6) ECIToRTN(state CartesianState) (Covariance6, error) {
	v, err := native.CovarianceECIToRTN(c.Values, native.NativeCartesianState{EpochS: state.EpochTDBSeconds, PositionKm: state.PositionKm, VelocityKmS: state.VelocityKmPerS})
	return Covariance6{Values: v}, publicError(err)
}

// RTNToECI rotates this covariance from RTN to ECI using state position and velocity.
func (c Covariance6) RTNToECI(state CartesianState) (Covariance6, error) {
	v, err := native.CovarianceRTNToECI(c.Values, native.NativeCartesianState{EpochS: state.EpochTDBSeconds, PositionKm: state.PositionKm, VelocityKmS: state.VelocityKmPerS})
	return Covariance6{Values: v}, publicError(err)
}

// CovarianceTransportSegment contains one C-provided state transition matrix
// and the ECI state used to rotate radial/transverse/normal process noise.
type CovarianceTransportSegment struct {
	// STM is the row-major six-state transition matrix.
	STM [6][6]float64
	// DTSeconds is the segment duration in seconds.
	DTSeconds float64
	// QRotationState supplies the ECI state used for RTN noise rotation.
	QRotationState CartesianState
}

// ProcessNoise describes C's optional RTN acceleration power spectral density
// in km²/s³. It is applied during covariance transport in the inertial frame.
type ProcessNoise struct {
	// Kind selects whether the PSD fields are used.
	Kind ProcessNoiseKind
	// RadialKm2S3, TransverseKm2S3, and NormalKm2S3 are acceleration PSDs in km²/s³.
	RadialKm2S3, TransverseKm2S3, NormalKm2S3 float64
}

// PropagationConfig describes an ECI/TDB propagation request. Position is km,
// velocity is km/s, EpochTDBSeconds is seconds since J2000 TDB, tolerances are
// dimensionless, and step limits are seconds. Use Equal to compare values.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type PropagationConfig struct {
	// EpochTDBSeconds is seconds since J2000 TDB.
	EpochTDBSeconds float64
	// PositionKm and VelocityKmPerS are ECI state vectors in km and km/s.
	PositionKm, VelocityKmPerS [3]float64
	// ForceModel and Integrator select the native propagation models.
	ForceModel PropagationForceModel
	Integrator PropagationIntegrator
	// AbsTol sets the position tolerance in kilometres for Dormand–Prince
	// 8(5,3). RelTol is dimensionless. Step fields are in seconds.
	AbsTol, RelTol, InitialStepS, MinStepS, MaxStepS float64
	// HasMinStepS reports that MinStepS is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinStepS.
	HasMinStepS bool
	// MaxSteps bounds native integration steps.
	MaxSteps uint32
	// MuEnabled controls use of MuKm3S2.
	MuEnabled bool
	// MuKm3S2 is the gravitational parameter in km³/s².
	// PropagationForceModelEarthPhaseA and PropagationForceModelEarthPhaseB
	// have their own gravitational parameter; a value given here is refused
	// with them. In a PropagationForceModelComposite it applies to two-body
	// and zonal gravity; the other components keep their own values.
	MuKm3S2 float64
	// HasDrag controls use of Drag.
	HasDrag bool
	// Drag contains optional atmospheric-drag parameters.
	Drag DragParameters
	// ForceComponents selects enabled force terms.
	ForceComponents ForceModelComponents
}

// Equal compares propagation settings and the settings of enabled forces.
func (value PropagationConfig) Equal(other PropagationConfig) bool {
	value, other = stated(value), stated(other)
	if !value.ForceComponents.Equal(other.ForceComponents) ||
		!equalOptionalValue(value.MuEnabled, value.MuKm3S2, other.MuEnabled, other.MuKm3S2) ||
		!equalOptionalValue(value.HasDrag, value.Drag, other.HasDrag, other.Drag) {
		return false
	}
	value.ForceComponents, other.ForceComponents = ForceModelComponents{}, ForceModelComponents{}
	value.MuKm3S2, other.MuKm3S2 = 0, 0
	value.Drag, other.Drag = DragParameters{}, DragParameters{}
	return value == other
}

// CovarianceNode is one propagated state and covariance sample.
type CovarianceNode struct {
	// State is the detached propagated state.
	State CartesianState
	// Covariance is the covariance at State.
	Covariance Covariance6
	// Frame identifies Covariance's coordinates.
	Frame CovarianceFrame
}

// CovarianceEphemeris owns a native propagated covariance ephemeris.
type CovarianceEphemeris struct {
	_      noCopy
	handle *native.CovarianceEphemeris
}

// DefaultPropagationConfig returns native propagation defaults, including SI-independent km units.
func DefaultPropagationConfig() (PropagationConfig, error) {
	v, e := native.PropagationConfigDefault()
	return PropagationConfig{EpochTDBSeconds: v.Epoch, PositionKm: v.Position, VelocityKmPerS: v.Velocity,
		ForceModel: publicPropagationForceModel(v.ForceModel), Integrator: publicPropagationIntegrator(v.Integrator),
		AbsTol: v.AbsTol, RelTol: v.RelTol, InitialStepS: v.InitialStep, HasMinStepS: true, MinStepS: v.MinStep, MaxStepS: v.MaxStep,
		MaxSteps: v.MaxSteps, MuEnabled: v.MuEnabled, MuKm3S2: v.Mu, HasDrag: v.HasDrag,
		Drag:            DragParameters{BCFactorM2PerKg: v.Drag.BCFactorM2PerKg, Weather: SpaceWeather{F107: v.Drag.Weather.F107, F107A: v.Drag.Weather.F107A, Ap: v.Drag.Weather.Ap}, HasCutoffAltitudeKm: true, CutoffAltitudeKm: v.Drag.CutoffAltitudeKm},
		ForceComponents: publicForceComponents(v.ForceComponents)}, publicError(e)
}

// PropagateCovariance propagates covariance samples at TDB seconds since J2000.
func PropagateCovariance(config PropagationConfig, covariance Covariance6, epochs []float64, inputFrame, outputFrame CovarianceFrame, noise ProcessNoise) (*CovarianceEphemeris, error) {
	if err := checkModes(anyUse, config, noise); err != nil {
		return nil, err
	}
	if hasRadiationOptions(config.ForceComponents) {
		return PropagateCovarianceWithContext(config, covariance, epochs, inputFrame, outputFrame, noise, PropagationEnvironment{})
	}
	v, e := native.PropagateCovariance(nativePropagationConfig(config), covariance.Values, append([]float64(nil), epochs...), uint32(inputFrame), uint32(outputFrame), nativeProcessNoise(noise))
	if e != nil {
		return nil, publicError(e)
	}
	return &CovarianceEphemeris{handle: v}, nil
}

// PropagateCovarianceWithTideSystem propagates covariance with an explicit
// Earth gravity tide convention. PropagateCovariance retains the legacy default.
func PropagateCovarianceWithTideSystem(config PropagationConfig, covariance Covariance6, epochs []float64, inputFrame, outputFrame CovarianceFrame, noise ProcessNoise, tideSystem GravityTideSystem) (*CovarianceEphemeris, error) {
	if err := checkModes(anyUse, config, noise); err != nil {
		return nil, err
	}
	if hasRadiationOptions(config.ForceComponents) {
		return PropagateCovarianceWithContext(config, covariance, epochs, inputFrame, outputFrame, noise, PropagationEnvironment{GravityTideSystem: tideSystem})
	}
	v, err := native.PropagateCovarianceWithTideSystem(nativePropagationConfig(config), covariance.Values, append([]float64(nil), epochs...), uint32(inputFrame), uint32(outputFrame), nativeProcessNoise(noise), uint32(tideSystem))
	if err != nil {
		return nil, publicError(err)
	}
	return &CovarianceEphemeris{handle: v}, nil
}

// Close releases the covariance ephemeris and is idempotent.
func (e *CovarianceEphemeris) Close() error {
	if e == nil || e.handle == nil {
		return nil
	}
	return publicError(e.handle.Close())
}

// Count returns the number of propagated covariance nodes.
func (e *CovarianceEphemeris) Count() (int, error) {
	if e == nil || e.handle == nil {
		return 0, ErrClosed
	}
	v, x := e.handle.Count()
	return v, publicError(x)
}

// CovarianceAt returns the covariance interpolated at a TDB epoch.
func (e *CovarianceEphemeris) CovarianceAt(epoch float64) (Covariance6, error) {
	if e == nil || e.handle == nil {
		return Covariance6{}, ErrClosed
	}
	v, x := e.handle.CovarianceAt(epoch)
	return Covariance6{v}, publicError(x)
}

// Nodes returns detached propagated states and covariances.
func (e *CovarianceEphemeris) Nodes() ([]CovarianceNode, error) {
	if e == nil || e.handle == nil {
		return nil, ErrClosed
	}
	v, x := e.handle.Nodes()
	if x != nil {
		return nil, publicError(x)
	}
	out := make([]CovarianceNode, len(v))
	for i, n := range v {
		out[i] = CovarianceNode{CartesianState{EpochTDBSeconds: n.State.EpochS, PositionKm: n.State.PositionKm, VelocityKmPerS: n.State.VelocityKmS}, Covariance6{n.Covariance}, CovarianceFrame(n.Frame)}
	}
	return out, nil
}

// CovarianceTransport applies state-transition segments and optional process noise.
func CovarianceTransport(c Covariance6, segments []CovarianceTransportSegment, noise ProcessNoise) ([][6][6]float64, error) {
	if err := checkModes(anyUse, noise); err != nil {
		return nil, err
	}
	s := make([]native.NativeCovarianceTransportSegment, len(segments))
	for i, x := range segments {
		s[i] = native.NativeCovarianceTransportSegment{STM: x.STM, DTSeconds: x.DTSeconds, QRotationState: native.NativeCartesianState{EpochS: x.QRotationState.EpochTDBSeconds, PositionKm: x.QRotationState.PositionKm, VelocityKmS: x.QRotationState.VelocityKmPerS}}
	}
	v, e := native.CovarianceTransport(c.Values, s, native.NativeProcessNoise{Kind: uint32(noise.Kind), RadialKm2S3: noise.RadialKm2S3, TransverseKm2S3: noise.TransverseKm2S3, NormalKm2S3: noise.NormalKm2S3})
	return v, publicError(e)
}
