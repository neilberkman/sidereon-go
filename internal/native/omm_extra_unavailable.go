//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func ParseOMMJSON([]byte) (*OMM, error) {
	return nil, unavailable()
}
func ParseOMMKVN([]byte) (*OMM, error) {
	return nil, unavailable()
}
func ParseOMMXML([]byte) (*OMM, error) {
	return nil, unavailable()
}
func (*OMM) JSON() ([]byte, error) {
	return nil, unavailable()
}
func (*OMM) KVN() ([]byte, error) {
	return nil, unavailable()
}
func (*OMM) XML() ([]byte, error) {
	return nil, unavailable()
}
