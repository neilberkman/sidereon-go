//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func FindSatelliteTCACandidates(*Sgp4Satellite, *Sgp4Satellite, TCAWindow, *TCAFinderOptions) ([]TCACandidate, error) {
	return nil, unavailable()
}

func FindSatelliteTCAConjunctions(*Sgp4Satellite, *Sgp4Satellite, TCAWindow, *TCAFinderOptions, TCAPCOptionsV2) ([]TCAConjunction, error) {
	return nil, unavailable()
}

func FindSatelliteTCAConjunctionsWithPropagatedCovariance(*Sgp4Satellite, *Sgp4Satellite, TCAWindow, *TCAFinderOptions, TCAPropagatedCovariancePCOptions) ([]TCAConjunction, error) {
	return nil, unavailable()
}

func TCACollisionProbabilityWithPropagatedCovariance(*Sgp4Satellite, *Sgp4Satellite, TCACandidate, TCAPropagatedCovariancePCOptions) (TCAConjunction, error) {
	return TCAConjunction{}, unavailable()
}

func ScreenSatelliteTCACandidates(*Sgp4Satellite, []*Sgp4Satellite, TCAWindow, float64, *TCAFinderOptions, bool) ([]TCAScreeningHit, error) {
	return nil, unavailable()
}

func ScreenSatelliteTCAConjunctions(*Sgp4Satellite, []*Sgp4Satellite, TCAWindow, float64, *TCAFinderOptions, TCAPCOptionsV2, bool) ([]TCAScreeningConjunctionHit, error) {
	return nil, unavailable()
}

func ScreenSatelliteTCAConjunctionsWithPropagatedCovariance([]*Sgp4Satellite, [][6][6]float64, TCAWindow, float64, *TCAFinderOptions, TCAPropagatedCovariancePCOptions, bool) ([]TCAScreeningConjunctionHit, error) {
	return nil, unavailable()
}

func ScreenTCASatelliteCatalog([]TCACatalogSatellite, TCAWindow, float64, *TCACatalogScreeningOptions) (*TCACatalogScreeningReport, error) {
	return nil, unavailable()
}

func DefaultCatalogScreeningOptions() (CatalogScreeningOptions, error) {
	return CatalogScreeningOptions{}, unavailable()
}

func ScreenCatalogPairs([][3]float64, float64) ([]CatalogPair, error) {
	return nil, unavailable()
}

func ScreenStateVectorCatalog([]CatalogStateVector, *CatalogScreeningOptions) ([]CatalogScreeningRow, error) {
	return nil, unavailable()
}
