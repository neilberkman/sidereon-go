//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func FrameCatalogPlateMotionPoles(uint32) ([]PlateRotationPole, error) { return nil, unavailable() }
func FrameCatalogPlateVelocity(TerrestrialPosition, string, uint32, bool) (TerrestrialVelocity, error) {
	return TerrestrialVelocity{}, unavailable()
}
func FrameCatalogPlateDisplacement(TerrestrialPosition, string, uint32, float64, float64) (TerrestrialPosition, error) {
	return TerrestrialPosition{}, unavailable()
}
func FrameCatalogPropagatePositionOnPlate(TerrestrialPosition, string, uint32, float64, float64) (TerrestrialPosition, error) {
	return TerrestrialPosition{}, unavailable()
}
func FrameCatalogTransformBetweenEpochs(TerrestrialPosition, TerrestrialFrame, float64, TerrestrialFrame, float64, string, uint32) (TerrestrialState, error) {
	return TerrestrialState{}, unavailable()
}
