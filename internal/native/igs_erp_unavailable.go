//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type IGSERP struct{}

func ParseIGSERP([]byte) (*IGSERP, error) { return nil, unavailable() }
func (*IGSERP) Close() error              { return nil }
func (*IGSERP) EvaluateAtUTCMJD(float64, *IGSERPEvalOptions) (IGSERPValue, error) {
	return IGSERPValue{}, unavailable()
}
func (*IGSERP) RecordsJSON() ([]byte, error) { return nil, unavailable() }
func (*IGSERP) ToIERS2010Provider(bool, uint32) (*IERS2010EarthOrientationProvider, error) {
	return nil, unavailable()
}
