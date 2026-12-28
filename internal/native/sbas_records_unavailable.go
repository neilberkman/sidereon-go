//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func DecodeSbasBlockWithPolicy([]byte, uint32, uint32) (*SbasBlock, error) {
	return nil, unavailable()
}

func (*SbasBlock) Departures() ([]SBASDeparture, error) {
	return nil, unavailable()
}

func (*SbasBlock) EncodeWithPolicy(uint32) ([]byte, error) {
	return nil, unavailable()
}

func SbasGeoStateAt(NativeSBASGeoState, float64) ([3]float64, float64, error) {
	return [3]float64{}, 0, unavailable()
}

func ReadSbasLog([]byte, bool, SBASLogOptions) (*SbasLogBlocks, error) {
	return nil, unavailable()
}

func (*SbasLogBlocks) SkippedLines() ([]SBASSkippedLine, error) {
	return nil, unavailable()
}

func (*SbasLogBlocks) RefusedLines() ([]SBASRefusedLine, error) {
	return nil, unavailable()
}

func (*SbasLogBlocks) Departures() ([]SBASDeparture, error) {
	return nil, unavailable()
}

func NewSBASStoreWithOptions(SBASStoreOptions) (*SBASCorrectionStore, error) {
	return nil, unavailable()
}

func SbasUDREVarianceM2(uint8) (float64, bool, error) {
	return 0, false, unavailable()
}

func SbasGIVEVarianceM2(uint8) (float64, bool, error) {
	return 0, false, unavailable()
}

func SbasSigmaAirMultipathM(float64) (float64, error) {
	return 0, unavailable()
}

func SbasObliquityFactor(float64) (float64, error) {
	return 0, unavailable()
}

func SbasSISErrorVarianceM2(NativeSbasSISError) (float64, error) {
	return 0, unavailable()
}

func (*SBASIonoGrid) UnavailableIGPs() ([]SBASUnavailableIGP, error) {
	return nil, unavailable()
}

func (*SBASIonoGrid) VarianceAtIPPM2(float64, float64) (float64, bool, error) {
	return 0, false, unavailable()
}

func (*SBASCorrectionStore) ErrorModel(string, []NativeSbasProtectionRow, [3]float64, []uint32, NativeAirborneModel, float64, NativeDegradationParams) ([]NativeSbasSISError, uint32, error) {
	return nil, 0, unavailable()
}
