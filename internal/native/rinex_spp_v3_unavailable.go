//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func RINEXSPPOptionsV3Init() (NativeRinexSPPOptionsV3, error) {
	return NativeRinexSPPOptionsV3{}, unavailable()
}
func SPPInputsFromRINEXObsV3(*RinexObs, *BroadcastEphemeris, *NativeRinexSPPOptionsV3) (*RinexSPPInputs, error) {
	return nil, unavailable()
}
func SolveSPPFromRINEXObsV3(*BroadcastEphemeris, *RinexObs, *NativeRinexSPPOptionsV3, bool, *NativeSPPSolvePolicy, uint32) (*RinexSPPSolutions, error) {
	return nil, unavailable()
}
func SPPInputsFromRINEXObsWithSourceV3(*RinexObs, EphemerisSourceRef, *NativeRinexSPPOptionsV3) (*RinexSPPInputs, error) {
	return nil, unavailable()
}
func SolveSPPFromRINEXObsWithSourceV3(EphemerisSourceRef, *RinexObs, *NativeRinexSPPOptionsV3, bool, *NativeSPPSolvePolicy, uint32) (*RinexSPPSolutions, error) {
	return nil, unavailable()
}
func SPPInputsFromRTCMMSMV2(*RtcmMessages, *BroadcastEphemeris, *NativeRinexSPPOptionsV3, []RTCMSPPEpochTime) (*RinexSPPInputs, error) {
	return nil, unavailable()
}
