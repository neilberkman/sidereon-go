//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func Chi2InvAccurate(_ float64, _ uint64) (float64, error) { return 0, ErrUnavailable }

func Chi2IsfAccurate(_ float64, _ uint64) (float64, error) { return 0, ErrUnavailable }

func Chi2InvCephes(_ float64, _ uint64) (float64, error) { return 0, ErrUnavailable }

func Chi2IsfCephes(_ float64, _ uint64) (float64, error) { return 0, ErrUnavailable }

func OrekitEarthLightingRatioM(_, _ [3]float64, _ uint32) (float64, error) { return 0, ErrUnavailable }

func OrekitMoonLightingRatioM(_, _, _ [3]float64) (float64, error) { return 0, ErrUnavailable }

func OrekitEarthMoonLightingRatioM(_, _, _ [3]float64, _ uint32) (float64, error) {
	return 0, ErrUnavailable
}

func OrekitEarthMoonShadowFractionM(_, _, _ [3]float64, _ uint32) (float64, error) {
	return 0, ErrUnavailable
}

func GCRSToMeanOfDateVector(_ [3]float64, _ TimeScales) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

func MeanOfDateToGCRSVector(_ [3]float64, _ TimeScales) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

func ITRSToTopocentricSkyfield(_ [3]float64, _, _, _ float64) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

func SolarRadiationPressureWithPressureAndSpacecraft(_, _, _, _, _ float64, _ RadiationShadowOptions) (*ForceModel, error) {
	return nil, ErrUnavailable
}

func SolarRadiationPressureAccelerationWithOrekitEclipseM(_ *ForceModel, _, _, _ [3]float64) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

func SphericalHarmonicGravityBodyFixedPerturbationAtSI(_ *SphericalHarmonicGravity, _ [3]float64, _ float64) (float64, [3]float64, error) {
	return 0, [3]float64{}, ErrUnavailable
}

func OceanTideLoadingRTKLIB(_ [3]float64, _, _, _ int32, _ float64, _ OceanLoadingBLQ) ([3]float64, NativeStationTideError, error) {
	return [3]float64{}, NativeStationTideError{}, ErrUnavailable
}
