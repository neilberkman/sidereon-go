//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func AccelerationDifferenceQuotientPartials(func(CartesianState, []float64) ([3]float64, error), CartesianState, []float64) (AccelerationPartials, error) {
	return AccelerationPartials{}, unavailable()
}

func ForceModelDifferenceQuotientPartials(*ForceModel, CartesianState, []float64, *PropagationContext) (AccelerationPartials, error) {
	return AccelerationPartials{}, unavailable()
}

func SphericalHarmonicGravityFromCoefficients(SphericalHarmonicGravityInfo, []SphericalHarmonicCoefficient) (*SphericalHarmonicGravity, error) {
	return nil, unavailable()
}

func (*SphericalHarmonicGravity) Info() (SphericalHarmonicGravityInfo, error) {
	return SphericalHarmonicGravityInfo{}, unavailable()
}

func SolidEarthTideOptionsDefault() (SolidEarthTideOptions, error) {
	return SolidEarthTideOptions{}, unavailable()
}

func (*SphericalHarmonicGravity) SolidEarthTideOptions() (SolidEarthTideOptions, error) {
	return SolidEarthTideOptions{}, unavailable()
}

func SolidEarthTideGravityNewWithOptions(*SolidEarthTideOptions) (*ForceModel, error) {
	return nil, unavailable()
}

func SolidEarthTideCoefficientCorrections(*SolidEarthTideOptions, float64, *PropagationContext) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
	return [SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient{}, unavailable()
}

func SolidEarthTideCoefficientCorrectionsForBodies(*SolidEarthTideOptions, [3]float64, [3]float64) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
	return [SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient{}, unavailable()
}

func SolidEarthPoleTideGravityNewWithConstants(float64, float64) (*ForceModel, error) {
	return nil, unavailable()
}

func SolidEarthPoleTideCoefficientCorrection(TimeScales, float64, float64) (SphericalHarmonicCoefficient, error) {
	return SphericalHarmonicCoefficient{}, unavailable()
}
