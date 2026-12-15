//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppFloatAmbiguityCycles struct {
	ID          string
	ValueCycles float64
}

type PppAmbiguitySearch struct{}

func (*PppAmbiguitySearch) Close() error {
	return nil
}
func (*PppAmbiguitySearch) CovarianceCycles() ([]float64, error) {
	return nil, unavailable()
}
func (*PppAmbiguitySearch) CovarianceInverseCycles() ([]float64, error) {
	return nil, unavailable()
}
func (*PppAmbiguitySearch) Equal(*PppAmbiguitySearch) (bool, error) {
	return false, unavailable()
}
func (*PppAmbiguitySearch) FloatCycles() ([]PppFloatAmbiguityCycles, error) {
	return nil, unavailable()
}
func (*PppFixedSolution) AmbiguitySearch() (*PppAmbiguitySearch, error) {
	return nil, unavailable()
}
