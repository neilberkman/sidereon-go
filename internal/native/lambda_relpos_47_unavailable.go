//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func DefaultLambdaSearchOptions() (LambdaSearchOptions, error) {
	return LambdaSearchOptions{}, unavailable()
}
func LambdaILSWithOptions([]float64, []float64, int, float64, *LambdaSearchOptions) ([]int64, NativeIlsResult, error) {
	return nil, NativeIlsResult{}, unavailable()
}
func DefaultRelposOptionsV2() (RelposOptionsV2, error) { return RelposOptionsV2{}, unavailable() }
func NewRTKLIBRelposV2(RelposOptionsV2) (*RTKLIBRelpos, error) {
	return nil, unavailable()
}
