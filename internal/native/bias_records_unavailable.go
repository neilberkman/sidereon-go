//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*BiasSet) ClockReferences() ([]BiasClockReference, error) {
	return nil, unavailable()
}

func BiasIonosphereFreeCoefficients(float64, float64) (float64, float64, error) {
	return 0, 0, unavailable()
}

func (*BiasSet) CodeBiasModelM(BiasCodeModelQuery) (NativeBiasLookup, error) {
	return NativeBiasLookup{}, unavailable()
}

func (*BiasSet) ReceiverCodeBiasSeconds(ReceiverBiasQuery, string, *string) (NativeBiasLookup, error) {
	return NativeBiasLookup{}, unavailable()
}

func (*BiasSet) RecordSlopeReference(int) (BiasSlopeReference, error) {
	return BiasSlopeReference{}, unavailable()
}

func (*BiasSet) Header() (BiasHeader, error) {
	return BiasHeader{}, unavailable()
}

func (*BiasSet) DCBMeta() (BiasDCBMeta, error) {
	return BiasDCBMeta{}, unavailable()
}

func (*BiasSet) SetSINEXHeader(BiasSINEXHeader) error {
	return unavailable()
}

func (*BiasSet) SetDCBMeta(CodeDCBOptions) error {
	return unavailable()
}

func (*BiasSet) LineCounts() (BiasLineCounts, error) {
	return BiasLineCounts{}, unavailable()
}

func (*BiasSet) SourceLines() ([]BiasSourceLine, error) {
	return nil, unavailable()
}

func (*BiasSet) SkippedLines() ([]BiasSkippedLine, error) {
	return nil, unavailable()
}
