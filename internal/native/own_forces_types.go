package native

// SphericalHarmonicGravityInfo has the constants of a gravity field.
type SphericalHarmonicGravityInfo struct {
	MuKm3S2, ReferenceRadiusKm float64
	MaxDegree, MaxOrder        uint16
	TideSystem                 uint32
}

// SolidEarthTideOptions has the constants of the solid Earth tides.
type SolidEarthTideOptions struct {
	MuEarthKm3S2, ReferenceRadiusKm, GMSunKm3S2, GMMoonKm3S2 float64
	FrequencyDependent                                       bool
	TideSystem                                               uint32
}

// SolidEarthTideCoefficientCount is the number of corrected coefficients.
const SolidEarthTideCoefficientCount = 10
