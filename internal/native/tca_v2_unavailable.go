//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func DefaultTCAPCOptionsV2() (TCAPCOptionsV2, error) { return TCAPCOptionsV2{}, unavailable() }
func DefaultTCAPropagatedCovariancePCOptionsV2() (TCAPropagatedCovariancePCOptions, error) {
	return TCAPropagatedCovariancePCOptions{}, unavailable()
}
func TCACollisionProbabilityV2(TCACandidate, TCAPCOptionsV2) (TCAConjunction, error) {
	return TCAConjunction{}, unavailable()
}
func FindTCAConjunctionsV2([4]string, float64, float64, float64, float64, *TCAFinderOptions, TCAPCOptionsV2) ([]TCAConjunction, error) {
	return nil, unavailable()
}
func ScreenTCAConjunctionsFromTLECatalogV2(string, string, []TCATLEPair, float64, float64, float64, float64, float64, *TCAFinderOptions, TCAPCOptionsV2) ([]TCAScreeningConjunctionHit, error) {
	return nil, unavailable()
}
