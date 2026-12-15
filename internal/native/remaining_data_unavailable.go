//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func CatalogIdentityCacheKey(ProductIdentity) ([]byte, error) {
	return nil, unavailable()
}
func CatalogSP3ContentStartConvention(string, int, uint8, uint8, string) (uint32, int64, error) {
	return 0, 0, unavailable()
}
func CatalogValidateExactProductSet([]ProductIdentity, []ProductIdentity) error {
	return unavailable()
}
