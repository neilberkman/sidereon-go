//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func DefaultBroadcastOptions() (BroadcastOptions, error) { return BroadcastOptions{}, unavailable() }
func (*BroadcastEphemeris) SetOptions(BroadcastOptions) error {
	return unavailable()
}
func BroadcastBeiDouGroupDelays(NativeBroadcastGroupDelays, uint32, uint32) (BeiDouGroupDelay, error) {
	return BeiDouGroupDelay{}, unavailable()
}
func (*BroadcastEphemeris) BeiDouIonosphereFreeCodeAt(string, int64, float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func (*BroadcastEphemeris) TransmissionTimes() ([]BroadcastTransmissionTime, error) {
	return nil, unavailable()
}
func RINEXNavFrameTransmissionTimes([]byte) ([]BroadcastTransmissionTime, error) {
	return nil, unavailable()
}
func SolveSPPWithPlacementPseudoranges(EphemerisSourceRef, SppInputsV3, SPPPlacementOptions, uint32) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func SolveSPPWithDopplerV2(*SP3, SppInputsV2, []NativeSppDopplerObservation, *DopplerVelocityOptions) (NativeSppDopplerResult, error) {
	return NativeSppDopplerResult{}, unavailable()
}
func SolveBroadcastWithDopplerV2(*BroadcastEphemeris, SppInputsV2, []NativeSppDopplerObservation, *DopplerVelocityOptions) (NativeSppDopplerResult, error) {
	return NativeSppDopplerResult{}, unavailable()
}
func (*SBASIonoGrid) SetVarianceModel(uint32) error { return unavailable() }
func (*SBASIonoGrid) SlantVarianceM2WithModel(Geodetic, float64, float64, float64, float64, uint32) (float64, bool, error) {
	return 0, false, unavailable()
}
