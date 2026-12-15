//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*SBASCorrectionStore) SolveBroadcast(*BroadcastEphemeris, string, uint32, SPPConfig) (SPPSolution, error) {
	return SPPSolution{}, unavailable()
}
func (*SSRCorrectionStore) SolveBroadcast(*BroadcastEphemeris, SPPConfig, float64, uint32, bool, uint16) (SPPSolution, error) {
	return SPPSolution{}, unavailable()
}
