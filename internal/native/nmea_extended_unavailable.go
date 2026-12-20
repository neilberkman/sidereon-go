//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func NMEAParseMessage([]byte, *NMEAParseOptions) ([]byte, error)   { return nil, unavailable() }
func NMEARewriteMessage([]byte, *NMEAParseOptions) ([]byte, error) { return nil, unavailable() }
func WriteNMEAVTG(NMEAVTGWriteOptions) ([]byte, error)             { return nil, unavailable() }
func WriteNMEAGST(NMEAGSTWriteOptions) ([]byte, error)             { return nil, unavailable() }
