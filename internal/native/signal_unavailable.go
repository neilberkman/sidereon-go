//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func SignalAnalysisCN0(NativeSignalModulation, float64, float64, []NativeSignalInterference) (NativeCN0Degradation, error) {
	return NativeCN0Degradation{}, unavailable()
}
func SignalAnalysisFractionPowerInBand(NativeSignalModulation, float64) (float64, error) {
	return 0, unavailable()
}
func SignalAnalysisMultipath(NativeSignalModulation, NativeMultipathOptions, []float64) ([]NativeMultipathPoint, error) {
	return nil, unavailable()
}
