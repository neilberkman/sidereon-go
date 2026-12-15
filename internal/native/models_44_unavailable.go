//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

const (
	PropagationIntegratorAutomaticValue = uint32(2)
)

func GeodesicDirectDetailed(float64, float64, float64, float64) ([8]float64, error) {
	return [8]float64{}, unavailable()
}
func GeodesicInverseDetailed(float64, float64, float64, float64) ([7]float64, error) {
	return [7]float64{}, unavailable()
}
func TryFindLeapSeconds(float64) (float64, error) {
	return 0, unavailable()
}
func UTCToTAIJD(JulianDate) (JulianDate, error) {
	return JulianDate{}, unavailable()
}
func TAIToUTCJD(JulianDate) (JulianDate, error) {
	return JulianDate{}, unavailable()
}
func TryDOPRTKLIB([]AzimuthElevationRad, float64) (Dop, error) {
	return Dop{}, unavailable()
}
func OceanTideLoadingARG2([3]float64, int32, int32, int32, float64, OceanLoadingBLQ) ([3]float64, NativeStationTideError, error) {
	return [3]float64{}, NativeStationTideError{}, unavailable()
}
func PPPFilterUpdate([]float64, []float64, []float64, []float64, []float64) error {
	return unavailable()
}
