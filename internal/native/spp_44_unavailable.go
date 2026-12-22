//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RTCMSPPEpochTime struct {
	System, EpochTime uint32
	TRxJ2000S         float64
	Epoch             NativeCalendarEpoch
}

func SPPInputsFromRTCMMSM(*RtcmMessages, *BroadcastEphemeris, *NativeRinexSPPOptions, uint32, []RTCMSPPEpochTime) (*RinexSPPInputs, error) {
	return nil, unavailable()
}
func (*RinexSPPInputs) GalileoNeQuick(int) ([3]float64, bool, error) {
	return [3]float64{}, false, unavailable()
}
func (*RinexSPPInputs) Solve(*BroadcastEphemeris, bool, *NativeSPPSolvePolicy, uint32) (*RinexSPPSolutions, error) {
	return nil, unavailable()
}
