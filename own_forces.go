package sidereon

import "sidereon.dev/go/v4/internal/native"

var errNoFunction = refusedArgument("function must be stated")

// AccelerationDifferenceQuotientPartials returns the derivatives of an acceleration of the
// caller, in km/s^2, by central difference quotients: a step of one millionth of the
// position or velocity, at least 1 mm and 1 um/s. The function gets the state with its
// epoch in TDB seconds since J2000 and the parameters. It runs twelve times during the
// call, and once more for a position of zero. Its error is returned as it is.
//
// The call holds no handle while the function runs: the function may use every handle, also
// from a goroutine that it starts.
func AccelerationDifferenceQuotientPartials(function func(state CartesianState, parameters []float64) ([3]float64, error), state CartesianState, parameters []float64) (AccelerationPartials, error) {
	if function == nil {
		return AccelerationPartials{}, errNoFunction
	}
	value, err := native.AccelerationDifferenceQuotientPartials(func(state native.CartesianState, parameters []float64) ([3]float64, error) {
		return function(publicCartesian(state), parameters)
	}, nativeCartesian(state), parameters)
	return publicAccelerationPartials(value), publicError(err)
}

// DifferenceQuotientPartials returns the derivatives of the acceleration of the model by
// the difference quotients of AccelerationDifferenceQuotientPartials, such as to check
// those of AccelerationPartials.
func (model *ForceModel) DifferenceQuotientPartials(state CartesianState, parameters []float64, context *PropagationContext) (AccelerationPartials, error) {
	value, err := native.ForceModelDifferenceQuotientPartials(nativeForceModelValue(model), nativeCartesian(state), parameters, nativePropagationContext(context))
	return publicAccelerationPartials(value), publicError(err)
}

// SphericalHarmonicGravityInfo has the constants of a gravity field.
type SphericalHarmonicGravityInfo struct {
	// MuKm3S2 is the gravitational parameter in km^3/s^2.
	MuKm3S2 float64
	// ReferenceRadiusKm is the reference radius in kilometres.
	ReferenceRadiusKm float64
	// MaxDegree and MaxOrder are the highest degree and order in use.
	MaxDegree, MaxOrder uint16
	// TideSystem is the tide system of the coefficients.
	TideSystem GravityTideSystem
}

// SphericalHarmonicGravityFromCoefficients makes a gravity field from fully normalized
// coefficients. Those above the highest degree or order, or below degree 2, are left out;
// one that is absent is zero, and one that is there twice is refused.
func SphericalHarmonicGravityFromCoefficients(info SphericalHarmonicGravityInfo, coefficients []SphericalHarmonicCoefficient) (*SphericalHarmonicGravity, error) {
	value, err := native.SphericalHarmonicGravityFromCoefficients(native.SphericalHarmonicGravityInfo{
		MuKm3S2: info.MuKm3S2, ReferenceRadiusKm: info.ReferenceRadiusKm, MaxDegree: info.MaxDegree, MaxOrder: info.MaxOrder, TideSystem: uint32(info.TideSystem),
	}, orbitMap(coefficients, func(value SphericalHarmonicCoefficient) native.SphericalHarmonicCoefficient {
		return native.SphericalHarmonicCoefficient(value)
	}))
	if err != nil {
		return nil, publicError(err)
	}
	return publicSphericalHarmonicGravity(value)
}

// Info returns the constants of the field.
func (gravity *SphericalHarmonicGravity) Info() (SphericalHarmonicGravityInfo, error) {
	value, err := nativeSphericalHarmonicGravityHandle(gravity).Info()
	return SphericalHarmonicGravityInfo{
		MuKm3S2: value.MuKm3S2, ReferenceRadiusKm: value.ReferenceRadiusKm, MaxDegree: value.MaxDegree, MaxOrder: value.MaxOrder, TideSystem: GravityTideSystem(value.TideSystem),
	}, publicError(err)
}

// SolidEarthTideOptions has the constants of the solid Earth tides.
//
// A zero in a field without a flag counts as not stated: the engine's default applies.
type SolidEarthTideOptions struct {
	// MuEarthKm3S2 is the gravitational parameter of the Earth in km^3/s^2.
	MuEarthKm3S2 float64
	// ReferenceRadiusKm is the reference radius of the corrected field in kilometres.
	ReferenceRadiusKm float64
	// GMSunKm3S2 and GMMoonKm3S2 are the gravitational parameters of the Sun and the Moon.
	GMSunKm3S2, GMMoonKm3S2 float64
	// FrequencyDependent adds the corrections by tidal frequency at an epoch, step 2 of
	// section 6.2 of the IERS Conventions 2010.
	FrequencyDependent bool
	// HasFrequencyDependent reports that FrequencyDependent is stated, also when it is
	// false. Otherwise the engine's default applies.
	HasFrequencyDependent bool
	// TideSystem is the tide system of the corrected field: a field that has the
	// permanent tide gets it only once.
	TideSystem GravityTideSystem
}

func publicSolidEarthTideOptions(value native.SolidEarthTideOptions, err error) (SolidEarthTideOptions, error) {
	if err != nil {
		return SolidEarthTideOptions{}, publicError(err)
	}
	return SolidEarthTideOptions{
		MuEarthKm3S2: value.MuEarthKm3S2, ReferenceRadiusKm: value.ReferenceRadiusKm, GMSunKm3S2: value.GMSunKm3S2, GMMoonKm3S2: value.GMMoonKm3S2,
		FrequencyDependent: value.FrequencyDependent, HasFrequencyDependent: true, TideSystem: GravityTideSystem(value.TideSystem),
	}, nil
}

func nativeSolidEarthTideOptions(options *SolidEarthTideOptions) *native.SolidEarthTideOptions {
	options = solidEarthTideOptionsDefaults.completePointer(options)
	if options == nil {
		return nil
	}
	return &native.SolidEarthTideOptions{
		MuEarthKm3S2: options.MuEarthKm3S2, ReferenceRadiusKm: options.ReferenceRadiusKm, GMSunKm3S2: options.GMSunKm3S2, GMMoonKm3S2: options.GMMoonKm3S2,
		FrequencyDependent: options.FrequencyDependent, TideSystem: uint32(options.TideSystem),
	}
}

// DefaultSolidEarthTideOptions returns the constants of the EGM96 field, a tide-free field
// and the corrections by frequency.
func DefaultSolidEarthTideOptions() (SolidEarthTideOptions, error) {
	return publicSolidEarthTideOptions(native.SolidEarthTideOptionsDefault())
}

// SolidEarthTideOptions returns the options of the tides that go with the field: the
// defaults with its gravitational parameter, reference radius and tide system.
func (gravity *SphericalHarmonicGravity) SolidEarthTideOptions() (SolidEarthTideOptions, error) {
	return publicSolidEarthTideOptions(nativeSphericalHarmonicGravityHandle(gravity).SolidEarthTideOptions())
}

// NewSolidEarthTideGravityWithOptions is NewSolidEarthTideGravity with own constants. Nil
// options are the defaults.
func NewSolidEarthTideGravityWithOptions(options *SolidEarthTideOptions) (*SolidEarthTideGravity, error) {
	value, err := native.SolidEarthTideGravityNewWithOptions(nativeSolidEarthTideOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return publicSolidEarthTideGravity(value), nil
}

// SolidEarthTideCoefficientCount is the number of coefficients that the solid Earth tides
// change.
const SolidEarthTideCoefficientCount = native.SolidEarthTideCoefficientCount

func publicTideCorrections(rows [SolidEarthTideCoefficientCount]native.SphericalHarmonicCoefficient) (out [SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient) {
	for i, row := range rows {
		out[i] = publicSphericalHarmonicCoefficient(row)
	}
	return out
}

// SolidEarthTideCoefficientCorrections returns what the solid Earth tides add to the fully
// normalized coefficients of the gravity field at TDB seconds since J2000, with the Sun,
// the Moon and the Earth orientation of context. A context without an Earth orientation is
// refused. Nil options are the defaults.
func SolidEarthTideCoefficientCorrections(options *SolidEarthTideOptions, epochTDBSeconds float64, context *PropagationContext) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
	rows, err := native.SolidEarthTideCoefficientCorrections(nativeSolidEarthTideOptions(options), epochTDBSeconds, nativePropagationContext(context))
	return publicTideCorrections(rows), publicError(err)
}

// SolidEarthTideCoefficientCorrectionsForBodies is SolidEarthTideCoefficientCorrections
// for stated Earth-fixed positions of the Sun and the Moon in kilometres. The corrections
// by frequency depend on the epoch and are not in the result.
func SolidEarthTideCoefficientCorrectionsForBodies(options *SolidEarthTideOptions, sunITRFKm, moonITRFKm [3]float64) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
	rows, err := native.SolidEarthTideCoefficientCorrectionsForBodies(nativeSolidEarthTideOptions(options), sunITRFKm, moonITRFKm)
	return publicTideCorrections(rows), publicError(err)
}

// NewSolidEarthPoleTideGravityWithConstants is NewSolidEarthPoleTideGravity with the
// gravitational parameter of the Earth in km^3/s^2 and the reference radius in kilometres
// of the caller's gravity field.
func NewSolidEarthPoleTideGravityWithConstants(muEarthKm3S2, referenceRadiusKm float64) (*SolidEarthPoleTideGravity, error) {
	value, err := native.SolidEarthPoleTideGravityNewWithConstants(muEarthKm3S2, referenceRadiusKm)
	if err != nil {
		return nil, publicError(err)
	}
	return publicSolidEarthPoleTideGravity(value), nil
}

// SolidEarthPoleTideCoefficientCorrection returns what the solid Earth pole tide adds to
// the fully normalized coefficients of degree 2 and order 1 of the gravity field, from the
// time scales of an instant and the polar motion in arcseconds. It does not depend on the
// constants of the field.
func SolidEarthPoleTideCoefficientCorrection(scales TimeScales, xpArcsec, ypArcsec float64) (SphericalHarmonicCoefficient, error) {
	value, err := native.SolidEarthPoleTideCoefficientCorrection(nativeTimeScales(scales), xpArcsec, ypArcsec)
	return publicSphericalHarmonicCoefficient(value), publicError(err)
}
