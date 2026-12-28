//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type SsrPhaseContinuityToken struct{}

func (*SsrPhaseContinuityToken) Close() error {
	return nil
}

type PppSsrBiasReport struct{}

func (*PppSsrBiasReport) Close() error {
	return nil
}

func PppSsrBiasOptionsInit() (PppSsrBiasOptions, error) {
	return PppSsrBiasOptions{}, unavailable()
}

func PppLookupWithSsrBiases(*PppCorrectionLookup, EphemerisSourceRef, []PppEpoch, PppSsrBiasOptions) (*PppCorrectionLookup, *PppSsrBiasReport, error) {
	return nil, nil, unavailable()
}

func PppLookupWithStatedBiases(*PppCorrectionLookup, []PppStatedBias) (*PppCorrectionLookup, error) {
	return nil, unavailable()
}

func (*PppCorrectionLookup) SSRBiases() ([]PppSsrBias, error) {
	return nil, unavailable()
}

func (*PppSsrBiasReport) Summary() (PppSsrBiasSummary, error) {
	return PppSsrBiasSummary{}, unavailable()
}

func (*PppSsrBiasReport) Observations() ([]PppSsrBiasObservation, error) {
	return nil, unavailable()
}

func (*PppSsrBiasReport) PhaseContinuity(int, uint32) (*SsrPhaseContinuityToken, error) {
	return nil, unavailable()
}
