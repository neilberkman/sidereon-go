//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*RinexObs) EpochDetails(int) (RINEXObsEpochDetails, error) {
	return RINEXObsEpochDetails{}, unavailable()
}

func (*RinexObs) ValuesWithFilter(int, []RINEXObsCodeSelection) ([]NativeRinexObsValue, error) {
	return nil, unavailable()
}

func (*RinexObs) PseudorangesWithPolicy(int, []RINEXObsCodeSelection, bool) ([]NativeRinexObsPseudorange, error) {
	return nil, unavailable()
}

func (*RinexObs) EditHeader(RINEXObsHeaderEdit) ([]RINEXObsHeaderChange, error) {
	return nil, unavailable()
}

func RinexBandFrequency(uint32, string, bool, int8) (float64, error) {
	return 0, unavailable()
}

func RinexBandWavelength(uint32, string, bool, int8) (float64, error) {
	return 0, unavailable()
}

func MultipathCombination(float64, float64, float64, float64, float64) (float64, error) {
	return 0, unavailable()
}

func MultipathArcRMS([]float64) (float64, error) {
	return 0, unavailable()
}

func ParseCRINEXStream([]byte) (*CRINEXStream, error) {
	return nil, unavailable()
}

func NewCRINEXStream(uint32, []byte) (*CRINEXStream, error) {
	return nil, unavailable()
}

func (*CRINEXStream) Close() error {
	return nil
}

func (*CRINEXStream) Version() (uint32, error) {
	return 0, unavailable()
}

func (*CRINEXStream) EpochCount() (int, error) {
	return 0, unavailable()
}

func (*CRINEXStream) HeaderLines() ([]string, error) {
	return nil, unavailable()
}

func (*CRINEXStream) Epoch(int) (CRINEXEpoch, error) {
	return CRINEXEpoch{}, unavailable()
}

func (*CRINEXStream) Epochs() ([]CRINEXEpoch, error) {
	return nil, unavailable()
}

func (*CRINEXStream) Append(CRINEXEpoch) error {
	return unavailable()
}

func (*CRINEXStream) Encode() ([]byte, error) {
	return nil, unavailable()
}

func TecGridSlantOptionsInit() (TecGridSlantOptions, error) {
	return TecGridSlantOptions{}, unavailable()
}

func (*TecGrid) SlantTEC(int64, [3]float64, [3]float64, *TecGridSlantOptions) (TecGridSlantTEC, error) {
	return TecGridSlantTEC{}, unavailable()
}

func (*TecGrid) SlantDelay(int64, float64, [3]float64, [3]float64, *TecGridSlantOptions) (TecGridSlantDelay, error) {
	return TecGridSlantDelay{}, unavailable()
}

type CRINEXStream struct{}
