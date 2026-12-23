package sidereon

import "sidereon.dev/go/v4/internal/native"

// PreciseEphemerisStateSample holds one ECEF SP3 position and velocity sample
// with optional clock offset, clock rate, and clock-event flag.
type PreciseEphemerisStateSample struct {
	Satellite      string
	TimeScale      TimeScale
	EpochJ2000S    float64
	PositionECEFM  [3]float64
	VelocityECEFMS [3]float64
	HasClock       bool
	ClockS         float64
	HasClockRate   bool
	ClockRateSS    float64
	ClockEvent     bool
}

// OrientedPreciseEphemerisStateSample pairs one ECEF SP3 state sample with the
// time scales, polar motion, and UT1 validity mode used to build Earth
// orientation.
type OrientedPreciseEphemerisStateSample struct {
	Sample                   PreciseEphemerisStateSample
	TimeScales               TimeScales
	PolarMotionRad           [2]float64
	PermissiveOrientationUT1 bool
}

func nativeOrientedStateSample(value OrientedPreciseEphemerisStateSample) native.OrientedPreciseEphemerisStateSample {
	value = stated(value)
	return native.OrientedPreciseEphemerisStateSample{
		Sample: native.PreciseEphemerisStateSample{
			Satellite:      value.Sample.Satellite,
			TimeScale:      uint32(value.Sample.TimeScale),
			EpochJ2000S:    value.Sample.EpochJ2000S,
			PositionECEFM:  value.Sample.PositionECEFM,
			VelocityECEFMS: value.Sample.VelocityECEFMS,
			HasClock:       value.Sample.HasClock,
			ClockS:         value.Sample.ClockS,
			HasClockRate:   value.Sample.HasClockRate,
			ClockRateSS:    value.Sample.ClockRateSS,
			ClockEvent:     value.Sample.ClockEvent,
		},
		TimeScales:               nativeTimeScales(value.TimeScales),
		PolarMotionRad:           value.PolarMotionRad,
		PermissiveOrientationUT1: value.PermissiveOrientationUT1,
	}
}

// FitSP3PreciseOrbitWithValidity fits one satellite from a parsed SP3 product
// under an explicit UT1 validity mode, also reporting whether the result
// degraded.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitSP3PreciseOrbitWithValidity(sp3 *SP3, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitSP3PreciseOrbitWithValidity(nativeSP3Handle(sp3), satellite, input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitSP3PreciseOrbitWithInitialState fits one satellite from a parsed SP3
// product starting from an explicit arc-start Cartesian initial state.
func FitSP3PreciseOrbitWithInitialState(sp3 *SP3, satellite string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitSP3PreciseOrbitWithInitialState(nativeSP3Handle(sp3), satellite, nativeCartesian(initialState), input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitSP3PreciseOrbitWithInitialStateWithValidity fits one satellite from a
// parsed SP3 product starting from an explicit initial state under an explicit
// UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitSP3PreciseOrbitWithInitialStateWithValidity(sp3 *SP3, satellite string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitSP3PreciseOrbitWithInitialStateWithValidity(nativeSP3Handle(sp3), satellite, nativeCartesian(initialState), input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitSP3PreciseOrbits fits selected satellites from a parsed SP3 product.
func FitSP3PreciseOrbits(sp3 *SP3, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitSP3PreciseOrbits(nativeSP3Handle(sp3), satellites, input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitSP3PreciseOrbitsWithValidity fits selected satellites from a parsed SP3
// product under an explicit UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitSP3PreciseOrbitsWithValidity(sp3 *SP3, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitSP3PreciseOrbitsWithValidity(nativeSP3Handle(sp3), satellites, input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitAllSP3PreciseOrbits fits every satellite declared in a parsed SP3 product.
func FitAllSP3PreciseOrbits(sp3 *SP3, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitAllSP3PreciseOrbits(nativeSP3Handle(sp3), input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitAllSP3PreciseOrbitsWithValidity fits every satellite declared in a parsed
// SP3 product under an explicit UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitAllSP3PreciseOrbitsWithValidity(sp3 *SP3, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitAllSP3PreciseOrbitsWithValidity(nativeSP3Handle(sp3), input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitSP3ECEFPreciseOrbitWithValidity fits one satellite from an ECEF SP3
// product under an explicit UT1 validity mode. Passing nil for orientation
// uses the embedded TDB orientation provider.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitSP3ECEFPreciseOrbitWithValidity(sp3 *SP3, satellite string, orientation *IERS2010EarthOrientationProvider, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitSP3ECEFPreciseOrbitWithValidity(nativeSP3Handle(sp3), satellite, nativeIERS2010EarthOrientationProviderHandle(orientation), input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitSP3ECEFPreciseOrbitsWithValidity fits selected satellites from an ECEF SP3
// product under an explicit UT1 validity mode. Passing nil for orientation
// uses the embedded TDB orientation provider.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitSP3ECEFPreciseOrbitsWithValidity(sp3 *SP3, satellites []string, orientation *IERS2010EarthOrientationProvider, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitSP3ECEFPreciseOrbitsWithValidity(nativeSP3Handle(sp3), satellites, nativeIERS2010EarthOrientationProviderHandle(orientation), input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitAllSP3ECEFPreciseOrbitsWithValidity fits every satellite from an ECEF SP3
// product under an explicit UT1 validity mode. Passing nil for orientation
// uses the embedded TDB orientation provider.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitAllSP3ECEFPreciseOrbitsWithValidity(sp3 *SP3, orientation *IERS2010EarthOrientationProvider, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitAllSP3ECEFPreciseOrbitsWithValidity(nativeSP3Handle(sp3), nativeIERS2010EarthOrientationProviderHandle(orientation), input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitPreciseEphemerisSampleOrbitWithValidity fits one satellite from canonical
// precise-ephemeris samples under an explicit UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitPreciseEphemerisSampleOrbitWithValidity(samples []PreciseEphemerisSample, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitPreciseEphemerisSampleOrbitWithValidity(orbitMap(samples, nativePreciseSample), satellite, input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitPreciseEphemerisSampleOrbitWithInitialState fits one satellite from
// canonical precise-ephemeris samples with a caller-supplied initial state.
func FitPreciseEphemerisSampleOrbitWithInitialState(samples []PreciseEphemerisSample, satellite string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitPreciseEphemerisSampleOrbitWithInitialState(orbitMap(samples, nativePreciseSample), satellite, nativeCartesian(initialState), input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity fits one satellite
// from canonical precise-ephemeris samples with an initial state and explicit
// UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity(samples []PreciseEphemerisSample, satellite string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity(orbitMap(samples, nativePreciseSample), satellite, nativeCartesian(initialState), input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitPreciseEphemerisSampleOrbits fits selected satellites from canonical
// precise-ephemeris samples.
func FitPreciseEphemerisSampleOrbits(samples []PreciseEphemerisSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitPreciseEphemerisSampleOrbits(orbitMap(samples, nativePreciseSample), satellites, input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitPreciseEphemerisSampleOrbitsWithValidity fits selected satellites from
// canonical precise-ephemeris samples under an explicit UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitPreciseEphemerisSampleOrbitsWithValidity(samples []PreciseEphemerisSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitPreciseEphemerisSampleOrbitsWithValidity(orbitMap(samples, nativePreciseSample), satellites, input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitPreciseEphemerisStateSampleOrbit fits one satellite from oriented ECEF SP3
// position and velocity state samples.
func FitPreciseEphemerisStateSampleOrbit(samples []OrientedPreciseEphemerisStateSample, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitPreciseEphemerisStateSampleOrbit(orbitMap(samples, nativeOrientedStateSample), satellite, input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitPreciseEphemerisStateSampleOrbitWithValidity fits one satellite from
// oriented ECEF SP3 position and velocity state samples under an explicit UT1
// validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitPreciseEphemerisStateSampleOrbitWithValidity(samples []OrientedPreciseEphemerisStateSample, satellite string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitPreciseEphemerisStateSampleOrbitWithValidity(orbitMap(samples, nativeOrientedStateSample), satellite, input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}

// FitPreciseEphemerisStateSampleOrbits fits selected satellites from oriented
// ECEF SP3 position and velocity state samples.
func FitPreciseEphemerisStateSampleOrbits(samples []OrientedPreciseEphemerisStateSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, err := native.FitPreciseEphemerisStateSampleOrbits(orbitMap(samples, nativeOrientedStateSample), satellites, input, forceEnvironment)
	return publicOrbitFit(value), publicError(err)
}

// FitPreciseEphemerisStateSampleOrbitsWithValidity fits selected satellites
// from oriented ECEF SP3 position and velocity state samples under an explicit
// UT1 validity mode.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when the environment gives
// none. A provider given by the caller keeps its own policy; one that differs
// from the call is refused with the error kind "ut1_validity_mismatch".
func FitPreciseEphemerisStateSampleOrbitsWithValidity(samples []OrientedPreciseEphemerisStateSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, false, err
	}
	input, forceEnvironment := orbitFitEnvironmentV2(options, environment)
	value, degraded, err := native.FitPreciseEphemerisStateSampleOrbitsWithValidity(orbitMap(samples, nativeOrientedStateSample), satellites, input, forceEnvironment, permissiveUT1)
	return publicOrbitFit(value), degraded, publicError(err)
}
