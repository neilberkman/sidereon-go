//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*SSRCorrectionStore) QueryCodeBias(string, PppSsrSignalKey, float64) (SSRBiasQueryResult, error) {
	return SSRBiasQueryResult{}, unavailable()
}

func (*SSRCorrectionStore) QueryPhaseBias(string, PppSsrSignalKey, float64, *SsrPhaseContinuityToken) (SSRBiasQueryResult, *SsrPhaseContinuityToken, error) {
	return SSRBiasQueryResult{}, nil, unavailable()
}

func (*SsrPhaseContinuityToken) Info() (SSRPhaseContinuityInfo, error) {
	return SSRPhaseContinuityInfo{}, unavailable()
}

func SSRSignalPhysical(uint32, uint32, uint8) (PppSsrSignalKey, error) {
	return PppSsrSignalKey{}, unavailable()
}

func EphemerisSourceGroupDelayS(EphemerisSourceRef, string, float64) (float64, bool, error) {
	return 0, false, unavailable()
}
