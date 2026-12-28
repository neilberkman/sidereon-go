//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtcmStreamAssembler struct{}

func NewRtcmStreamAssembler(uint32) (*RtcmStreamAssembler, error) {
	return nil, unavailable()
}

func (*RtcmStreamAssembler) Close() error {
	return nil
}

func (*RtcmStreamAssembler) Push([]byte) (*RtcmMessages, int, error) {
	return nil, 0, unavailable()
}

func (*RtcmStreamAssembler) Finish() (*RtcmMessages, int, error) {
	return nil, 0, unavailable()
}

func (*RtcmStreamAssembler) RetainedLength() (int, error) {
	return 0, unavailable()
}

func (*RtcmStreamAssembler) Diagnostics() (*RtcmDiagnostics, error) {
	return nil, unavailable()
}

func EncodeRTCMFrameWithReserved([]byte, uint8) ([]byte, error) {
	return nil, unavailable()
}

func (*RtcmFrames) Reserved(int) (uint8, error) {
	return 0, unavailable()
}

func (*RtcmMessages) BroadcastRecord(int, *uint32) (NativeBroadcastRecord, error) {
	return NativeBroadcastRecord{}, unavailable()
}

func RTCMGLONASSBiasesM(NativeRTCMGLONASSCodePhaseBiases) (RTCMGLONASSCodePhaseBiasesM, error) {
	return RTCMGLONASSCodePhaseBiasesM{}, unavailable()
}

func (*RtcmMessages) EvaluateSSRVTEC(int, [3]float64, [3]float64, float64, float64) (RTCMSSRVTECEvaluation, error) {
	return RTCMSSRVTECEvaluation{}, unavailable()
}
