//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type TCACatalogScreeningReport struct{}

func DefaultTCACatalogScreeningOptions() (TCACatalogScreeningOptions, error) {
	return TCACatalogScreeningOptions{}, unavailable()
}
func ScreenTCACatalog([]TCACatalogEntry, float64, float64, float64, float64, float64, *TCACatalogScreeningOptions) (*TCACatalogScreeningReport, error) {
	return nil, unavailable()
}
func (*TCACatalogScreeningReport) Close() error                      { return nil }
func (*TCACatalogScreeningReport) Hits() ([]TCACatalogHit, error)    { return nil, unavailable() }
func (*TCACatalogScreeningReport) HitName(int, bool) (string, error) { return "", unavailable() }
func (*TCACatalogScreeningReport) ErrorsJSON() ([]byte, error)       { return nil, unavailable() }
func (*TCACatalogScreeningReport) StageCounts() (TCACatalogStageCounts, error) {
	return TCACatalogStageCounts{}, unavailable()
}
