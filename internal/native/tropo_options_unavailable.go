//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func DefaultZwdProfile() (ZwdProfile, error) { return ZwdProfile{}, unavailable() }
func DefaultTropoZenithOptions() (TropoZenithOptions, error) {
	return TropoZenithOptions{}, unavailable()
}
func DefaultZwdSlantOptions() (ZwdSlantOptions, error) { return ZwdSlantOptions{}, unavailable() }
func TropoZenithDelayWithOptions(Geodetic, Met, *TropoZenithOptions) (ZenithDelay, error) {
	return ZenithDelay{}, unavailable()
}
func TropoZwdZenithWetDelay(*ZwdProfile, float64) (float64, error) { return 0, unavailable() }
func TropoZwdDelayXYZ(ZwdSlantOptions, [3]float64, [3]float64, *[3]float64) (float64, error) {
	return 0, unavailable()
}
func TropoMappingFactorsWithOptions(float64, Geodetic, uint32, float64, float64, *TropoMappingOptions) (MappingFactors, error) {
	return MappingFactors{}, unavailable()
}
func TropoMappingFactorsCheckedWithOptions(float64, Geodetic, uint32, float64, float64, *TropoMappingOptions) (MappingFactors, TropoMappingError, error) {
	return MappingFactors{}, TropoMappingError{}, unavailable()
}
