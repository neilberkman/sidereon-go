//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

const (
	NTRIPRecordStreamValue  uint32 = 0
	NTRIPRecordCasterValue  uint32 = 1
	NTRIPRecordNetworkValue uint32 = 2
	NTRIPRecordOtherValue   uint32 = 3
)

func WriteNMEAGGAFields(string, NMEAFix, *uint32) (string, error) {
	return "", unavailable()
}

func WriteNMEAGNS(string, NMEAFix, string, byte) (string, error) {
	return "", unavailable()
}

func WriteNMEAHDT(string, *float64) (string, error) {
	return "", unavailable()
}

func WriteNMEATHS(string, *float64, byte) (string, error) {
	return "", unavailable()
}

func WriteNMEAROT(string, *float64, byte) (string, error) {
	return "", unavailable()
}

func WriteNMEAProprietary(string, []string, bool) (string, error) {
	return "", unavailable()
}

func NMEAAccumulatorOptionsDefault() (NMEAAccumulatorOptions, error) {
	return NMEAAccumulatorOptions{}, unavailable()
}

func NewNMEAAccumulatorWithOptions(NMEAAccumulatorOptions) (*NMEAAccumulator, error) {
	return nil, unavailable()
}

func FormatNTRIPGGA(NTRIPGGAPosition, float64) ([]byte, error) {
	return nil, unavailable()
}

func (*NTRIPSourcetable) Casters() ([]NTRIPCasterInfo, error) {
	return nil, unavailable()
}

func (*NTRIPSourcetable) Networks() ([]NTRIPNetworkInfo, error) {
	return nil, unavailable()
}

func (*NTRIPSourcetable) Records() ([]NTRIPRecord, error) {
	return nil, unavailable()
}
