package sidereon

import (
	"math"

	"sidereon.dev/go/v4/internal/native"
)

// SolarRadiationPressure contains the coefficient and area-to-mass ratio used
// by the C solar-radiation-pressure model. Use Equal to compare values.
type SolarRadiationPressure struct {
	// CR is the coefficient of reflectivity.
	CR float64
	// AreaToMassM2PerKg is the area to mass m2 per kg in square metres per kilogram.
	AreaToMassM2PerKg float64
	// HasShadow enables the explicit Shadow settings.
	HasShadow bool
	// Shadow overrides the default apparent-disc, WGS84 and lunar occultation settings.
	Shadow RadiationShadowOptions
}

// Equal compares the coefficient, area-to-mass ratio and explicit shadow options when supplied.
func (value SolarRadiationPressure) Equal(other SolarRadiationPressure) bool {
	value, other = stated(value), stated(other)
	return value.CR == other.CR && value.AreaToMassM2PerKg == other.AreaToMassM2PerKg &&
		equalOptionalValue(value.HasShadow, value.Shadow, other.HasShadow, other.Shadow)
}

// ForceModelComponents selects additive perturbations for composite
// propagation. Degree and order values are the native model's limits.
// Use Equal to compare values.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type ForceModelComponents struct {
	// HasTwoBody reports whether the has two body field is present.
	HasTwoBody bool
	// TwoBodyMuKm3PerS2Enabled reports whether MuKm3PerS2 overrides the native gravitational parameter.
	TwoBodyMuKm3PerS2Enabled bool
	// TwoBodyMuKm3PerS2 is the two body mu in km^3/s^2; it needs HasTwoBody.
	TwoBodyMuKm3PerS2 float64
	// HasZonal reports whether the has zonal field is present.
	HasZonal bool
	// ZonalMaxDegree is the maximum zonal-harmonic degree. A
	// degree that is not zero selects the force also without HasZonal.
	ZonalMaxDegree uint32
	// HasSphericalHarmonic reports whether the has spherical harmonic field is present.
	HasSphericalHarmonic bool
	// SphericalHarmonicMaxDegree is the maximum spherical-harmonic
	// degree. One that is not zero selects the force also without HasSphericalHarmonic.
	SphericalHarmonicMaxDegree uint32
	// SphericalHarmonicMaxOrder is the maximum spherical-harmonic order.
	// One that is not zero selects the force also without HasSphericalHarmonic.
	SphericalHarmonicMaxOrder uint32
	// HasSolidEarthTide reports whether the has solid earth tide field is present.
	HasSolidEarthTide bool
	// HasSolidEarthPoleTide reports whether the has solid earth pole tide field is present.
	HasSolidEarthPoleTide bool
	// HasThirdBody reports whether the has third body field is present.
	HasThirdBody bool
	// ThirdBodySun reports the status of this record.
	ThirdBodySun bool
	// ThirdBodyMoon reports the status of this record.
	ThirdBodyMoon bool
	// HasSolarRadiationPressure reports whether the has solar radiation pressure field is present.
	HasSolarRadiationPressure bool
	// SolarRadiationPressure contains the coefficient and area-to-mass ratio.
	// Values that are not zero select the force also without HasSolarRadiationPressure.
	SolarRadiationPressure SolarRadiationPressure
	// HasRelativity reports whether the has relativity field is present.
	HasRelativity bool
	// HasEarthRadiationPressure enables Earth albedo and infrared radiation pressure.
	HasEarthRadiationPressure bool
	// EarthRadiationPressure configures Earth radiation pressure when enabled.
	EarthRadiationPressure EarthRadiationPressureOptions
}

// Equal compares the enabled components and their supplied settings.
func (value ForceModelComponents) Equal(other ForceModelComponents) bool {
	value, other = stated(value), stated(other)
	if !value.HasTwoBody {
		value.TwoBodyMuKm3PerS2Enabled, value.TwoBodyMuKm3PerS2 = false, 0
	}
	if !other.HasTwoBody {
		other.TwoBodyMuKm3PerS2Enabled, other.TwoBodyMuKm3PerS2 = false, 0
	}
	if !equalOptionalValue(value.TwoBodyMuKm3PerS2Enabled, value.TwoBodyMuKm3PerS2, other.TwoBodyMuKm3PerS2Enabled, other.TwoBodyMuKm3PerS2) ||
		!equalOptionalValue(value.HasZonal, value.ZonalMaxDegree, other.HasZonal, other.ZonalMaxDegree) ||
		!equalOptionalValue(value.HasSphericalHarmonic, [2]uint32{value.SphericalHarmonicMaxDegree, value.SphericalHarmonicMaxOrder},
			other.HasSphericalHarmonic, [2]uint32{other.SphericalHarmonicMaxDegree, other.SphericalHarmonicMaxOrder}) ||
		!equalOptionalValue(value.HasThirdBody, [2]bool{value.ThirdBodySun, value.ThirdBodyMoon},
			other.HasThirdBody, [2]bool{other.ThirdBodySun, other.ThirdBodyMoon}) ||
		!equalOptionalValue(value.HasEarthRadiationPressure, value.EarthRadiationPressure, other.HasEarthRadiationPressure, other.EarthRadiationPressure) {
		return false
	}
	return value.HasTwoBody == other.HasTwoBody &&
		value.HasSolidEarthTide == other.HasSolidEarthTide && value.HasSolidEarthPoleTide == other.HasSolidEarthPoleTide &&
		value.HasRelativity == other.HasRelativity && value.HasSolarRadiationPressure == other.HasSolarRadiationPressure &&
		(!value.HasSolarRadiationPressure || value.SolarRadiationPressure.Equal(other.SolarRadiationPressure))
}

// DragParameters contains validated atmospheric-drag parameters. The
// ballistic factor is C_D*A/m in m²/kg and cutoff altitude is km.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type DragParameters struct {
	// BCFactorM2PerKg is the bc factor m2 per kg in square metres per kilogram.
	BCFactorM2PerKg float64
	// Weather holds the space-weather indices, which have to be stated; all three
	// zero state none. A call that takes a space-weather table reads them there
	// instead. DefaultSpaceWeather gives those of a quiet Sun.
	Weather SpaceWeather
	// CutoffAltitudeKm is the cutoff altitude km in kilometres.
	CutoffAltitudeKm float64
	// HasCutoffAltitudeKm reports that CutoffAltitudeKm is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero CutoffAltitudeKm.
	HasCutoffAltitudeKm bool
}

// nativeSpaceWeather gives NaN for indices that are not stated, which the engine
// refuses: the drag depends on them by factors.
func nativeSpaceWeather(value SpaceWeather) native.SpaceWeather {
	if value == (SpaceWeather{}) {
		return native.SpaceWeather{F107: math.NaN(), F107A: math.NaN(), Ap: math.NaN()}
	}
	return native.SpaceWeather{F107: value.F107, F107A: value.F107A, Ap: value.Ap}
}

// besideTable returns the drag for a call with a space-weather table, which reads
// the indices of the table. The engine checks those of the drag all the same.
func (drag DragParameters) besideTable(table *SpaceWeatherTable) DragParameters {
	if table != nil && drag.Weather == (SpaceWeather{}) {
		if usual, ok := spaceWeatherDefaults(); ok {
			drag.Weather = usual
		}
	}
	return drag
}

func (config DecayConfig) besideTable(table *SpaceWeatherTable) DecayConfig {
	config.Drag = config.Drag.besideTable(table)
	return config
}

func (config PropagationConfig) besideTable(table *SpaceWeatherTable) PropagationConfig {
	if config.HasDrag || config.Drag != (DragParameters{}) {
		config.Drag = config.Drag.besideTable(table)
	}
	return config
}

func nativeForceComponents(value ForceModelComponents) native.ForceModelComponents {
	value = forceModelComponentsDefaults.complete(value)
	return native.ForceModelComponents{
		HasTwoBody: value.HasTwoBody, TwoBodyMuKm3PerS2Enabled: value.TwoBodyMuKm3PerS2Enabled, TwoBodyMuKm3PerS2: value.TwoBodyMuKm3PerS2,
		HasZonal: value.HasZonal, ZonalMaxDegree: value.ZonalMaxDegree,
		HasSphericalHarmonic: value.HasSphericalHarmonic, SphericalHarmonicMaxDegree: value.SphericalHarmonicMaxDegree, SphericalHarmonicMaxOrder: value.SphericalHarmonicMaxOrder,
		HasSolidEarthTide: value.HasSolidEarthTide, HasSolidEarthPoleTide: value.HasSolidEarthPoleTide,
		HasThirdBody: value.HasThirdBody, ThirdBodySun: value.ThirdBodySun, ThirdBodyMoon: value.ThirdBodyMoon,
		HasSolarRadiationPressure: value.HasSolarRadiationPressure, SolarRadiationPressure: native.SolarRadiationPressure{CR: value.SolarRadiationPressure.CR, AreaToMassM2PerKg: value.SolarRadiationPressure.AreaToMassM2PerKg}, HasRelativity: value.HasRelativity,
	}
}

func publicForceComponents(value native.ForceModelComponents) ForceModelComponents {
	return ForceModelComponents{
		HasTwoBody: value.HasTwoBody, TwoBodyMuKm3PerS2Enabled: value.TwoBodyMuKm3PerS2Enabled, TwoBodyMuKm3PerS2: value.TwoBodyMuKm3PerS2,
		HasZonal: value.HasZonal, ZonalMaxDegree: value.ZonalMaxDegree,
		HasSphericalHarmonic: value.HasSphericalHarmonic, SphericalHarmonicMaxDegree: value.SphericalHarmonicMaxDegree, SphericalHarmonicMaxOrder: value.SphericalHarmonicMaxOrder,
		HasSolidEarthTide: value.HasSolidEarthTide, HasSolidEarthPoleTide: value.HasSolidEarthPoleTide,
		HasThirdBody: value.HasThirdBody, ThirdBodySun: value.ThirdBodySun, ThirdBodyMoon: value.ThirdBodyMoon,
		HasSolarRadiationPressure: value.HasSolarRadiationPressure, SolarRadiationPressure: SolarRadiationPressure{CR: value.SolarRadiationPressure.CR, AreaToMassM2PerKg: value.SolarRadiationPressure.AreaToMassM2PerKg}, HasRelativity: value.HasRelativity,
	}
}

func publicDragParameters(value native.DragParameters) DragParameters {
	return DragParameters{BCFactorM2PerKg: value.BCFactorM2PerKg, Weather: SpaceWeather{F107: value.Weather.F107, F107A: value.Weather.F107A, Ap: value.Weather.Ap}, HasCutoffAltitudeKm: true, CutoffAltitudeKm: value.CutoffAltitudeKm}
}

// DragParametersFromAreaMass derives C_D*A/m from coefficient, area (m²),
// and mass (kg), entirely through the C validation and model.
func DragParametersFromAreaMass(cd, areaM2, massKg float64, weather SpaceWeather, cutoffAltitudeKm float64) (DragParameters, error) {
	value, err := native.DragParametersFromAreaMass(cd, areaM2, massKg, nativeSpaceWeather(weather), cutoffAltitudeKm)
	return publicDragParameters(value), publicError(err)
}

// DragParametersFromBCFactor validates a directly supplied C_D*A/m factor.
func DragParametersFromBCFactor(factorM2PerKg float64, weather SpaceWeather, cutoffAltitudeKm float64) (DragParameters, error) {
	value, err := native.DragParametersFromBCFactor(factorM2PerKg, nativeSpaceWeather(weather), cutoffAltitudeKm)
	return publicDragParameters(value), publicError(err)
}

// DragParametersFromBallisticCoefficient validates the reciprocal ballistic
// coefficient in kg/m².
func DragParametersFromBallisticCoefficient(bcKgPerM2 float64, weather SpaceWeather, cutoffAltitudeKm float64) (DragParameters, error) {
	value, err := native.DragParametersFromBallisticCoefficient(bcKgPerM2, nativeSpaceWeather(weather), cutoffAltitudeKm)
	return publicDragParameters(value), publicError(err)
}

// DragForceAcceleration returns atmospheric drag acceleration in km/s² for an
// ECI Cartesian state.
func DragForceAcceleration(drag DragParameters, state CartesianState) ([3]float64, error) {
	drag = dragParametersDefaults.complete(drag)
	value, err := native.DragForceAcceleration(native.DragParameters{BCFactorM2PerKg: drag.BCFactorM2PerKg, Weather: nativeSpaceWeather(drag.Weather), CutoffAltitudeKm: drag.CutoffAltitudeKm}, nativeCartesian(state))
	return value, publicError(err)
}

// ForceTwoBodyAcceleration returns central-gravity acceleration in km/s².
func ForceTwoBodyAcceleration(positionKm, velocityKmPerS [3]float64) ([3]float64, error) {
	value, err := native.ForceTwoBodyAcceleration(positionKm, velocityKmPerS)
	return value, publicError(err)
}

// ForceJ2Acceleration returns the J2 perturbation in km/s².
func ForceJ2Acceleration(positionKm, velocityKmPerS [3]float64) ([3]float64, error) {
	value, err := native.ForceJ2Acceleration(positionKm, velocityKmPerS)
	return value, publicError(err)
}

// DecayConfig controls the C drag-perturbed reentry estimate.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type DecayConfig struct {
	// ForceModel is the propagation force model.
	ForceModel PropagationForceModel
	// Integrator is the propagation integrator.
	Integrator PropagationIntegrator
	// AbsTol is the absolute solver tolerance.
	// RK4 refuses a value that is not the default.
	AbsTol float64
	// RelTol is the relative solver tolerance.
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
	// MaxSteps is the maximum solver step count.
	MaxSteps uint32
	// MuKm3PerS2Enabled reports whether MuKm3PerS2 overrides the default gravitational parameter.
	MuKm3PerS2Enabled bool
	// MuKm3PerS2 is the mu km3 per s2 in cubic kilometres per second squared.
	MuKm3PerS2 float64
	// Drag is the drag model.
	Drag DragParameters
	// ReentryAltitudeKm is the reentry altitude km in kilometres.
	ReentryAltitudeKm float64
	// HasReentryAltitudeKm reports that ReentryAltitudeKm is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero ReentryAltitudeKm.
	HasReentryAltitudeKm bool
	// ScanStepS is the interval between re-entry crossing samples in seconds.
	ScanStepS float64
	// CrossingToleranceS is the crossing tolerance s in seconds.
	CrossingToleranceS float64
	// MaxDurationS is the max duration s in seconds.
	MaxDurationS float64
	// MaxScanSamples is the maximum number of samples used to bracket a re-entry crossing.
	MaxScanSamples uint32
}

// DecayEstimate contains the C-computed reentry duration and state.
type DecayEstimate struct {
	// TimeToDecayS is the estimated time to re-entry in seconds.
	TimeToDecayS float64
	// ReentryState is the re-entry state classification.
	ReentryState CartesianState
	// ReentryAltitudeKm is the reentry altitude km in kilometres.
	ReentryAltitudeKm float64
}

func publicDecayConfig(value native.DecayConfig) DecayConfig {
	return DecayConfig{ForceModel: publicPropagationForceModel(value.ForceModel), Integrator: publicPropagationIntegrator(value.Integrator), AbsTol: value.AbsTol, RelTol: value.RelTol, InitialStepS: value.InitialStepS, HasMinStepS: true, MinStepS: value.MinStepS, MaxStepS: value.MaxStepS, MaxSteps: value.MaxSteps, MuKm3PerS2Enabled: value.MuKm3PerS2Enabled, MuKm3PerS2: value.MuKm3PerS2, Drag: publicDragParameters(value.Drag), HasReentryAltitudeKm: true, ReentryAltitudeKm: value.ReentryAltitudeKm, ScanStepS: value.ScanStepS, CrossingToleranceS: value.CrossingToleranceS, MaxDurationS: value.MaxDurationS, MaxScanSamples: value.MaxScanSamples}
}

func nativeDecayConfig(value DecayConfig) native.DecayConfig {
	value = decayConfigDefaults.complete(value)
	return native.DecayConfig{ForceModel: nativePropagationForceModel(value.ForceModel), Integrator: nativePropagationIntegrator(value.Integrator), AbsTol: value.AbsTol, RelTol: value.RelTol, InitialStepS: value.InitialStepS, MinStepS: value.MinStepS, MaxStepS: value.MaxStepS, MaxSteps: value.MaxSteps, MuKm3PerS2Enabled: value.MuKm3PerS2Enabled, MuKm3PerS2: value.MuKm3PerS2, Drag: native.DragParameters{BCFactorM2PerKg: value.Drag.BCFactorM2PerKg, Weather: nativeSpaceWeather(value.Drag.Weather), CutoffAltitudeKm: value.Drag.CutoffAltitudeKm}, ReentryAltitudeKm: value.ReentryAltitudeKm, ScanStepS: value.ScanStepS, CrossingToleranceS: value.CrossingToleranceS, MaxDurationS: value.MaxDurationS, MaxScanSamples: value.MaxScanSamples}
}

// DefaultDecayConfig returns the C engine defaults.
func DefaultDecayConfig() (DecayConfig, error) {
	value, err := native.DecayConfigDefaults()
	return publicDecayConfig(value), publicError(err)
}

// EstimateDecay finds the first C-defined reentry crossing.
func EstimateDecay(initial CartesianState, config DecayConfig) (DecayEstimate, error) {
	value, err := native.EstimateDecay(nativeCartesian(initial), nativeDecayConfig(config))
	return DecayEstimate{TimeToDecayS: value.TimeToDecayS, ReentryState: publicCartesian(value.ReentryState), ReentryAltitudeKm: value.ReentryAltitudeKm}, publicError(err)
}

// EstimateDecayWithSpaceWeatherTable uses a parsed native space-weather table
// for the atmospheric model.
func EstimateDecayWithSpaceWeatherTable(initial CartesianState, config DecayConfig, table *SpaceWeatherTable) (DecayEstimate, error) {
	if table == nil || table.native == nil {
		return DecayEstimate{}, ErrClosed
	}
	value, err := native.EstimateDecayWithSpaceWeatherTable(nativeCartesian(initial), nativeDecayConfig(config.besideTable(table)), table.native)
	return DecayEstimate{TimeToDecayS: value.TimeToDecayS, ReentryState: publicCartesian(value.ReentryState), ReentryAltitudeKm: value.ReentryAltitudeKm}, publicError(err)
}

// EarthRadiationPressureOptions configures albedo and infrared radiation pressure.
type EarthRadiationPressureOptions struct {
	// CR is the radiation pressure coefficient.
	CR float64
	// AreaToMassM2PerKg gives the area per unit mass in square metres per kilogram.
	AreaToMassM2PerKg float64
	// MoonEclipseEnabled enables lunar occultation.
	MoonEclipseEnabled bool
}

func nativeEarthRadiationPressureOptions(value EarthRadiationPressureOptions) native.EarthRadiationPressureOptions {
	return native.EarthRadiationPressureOptions(value)
}

// WithEarthRadiationPressure returns a force configuration with Earth radiation pressure enabled.
func (components ForceModelComponents) WithEarthRadiationPressure(options EarthRadiationPressureOptions) ForceModelComponents {
	components.HasEarthRadiationPressure = true
	components.EarthRadiationPressure = options
	return components
}
