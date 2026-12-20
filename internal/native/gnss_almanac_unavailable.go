//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type GNSSAlmanac struct{}

func ParseGNSSAlmanac([]byte, uint32, uint32, *GNSSAlmanacParseOptions) (*GNSSAlmanac, error) {
	return nil, unavailable()
}
func NewGNSSAlmanac(uint32, []GNSSAlmanacRecord) (*GNSSAlmanac, error) { return nil, unavailable() }
func (*GNSSAlmanac) Close() error                                      { return nil }
func (*GNSSAlmanac) Records() ([]GNSSAlmanacRecord, error)             { return nil, unavailable() }
func (*GNSSAlmanac) Write(uint32, bool, *string) ([]byte, error)       { return nil, unavailable() }
func (*GNSSAlmanac) SatelliteStateAt(int, NativeClockEpoch) (GNSSAlmanacState, error) {
	return GNSSAlmanacState{}, unavailable()
}
