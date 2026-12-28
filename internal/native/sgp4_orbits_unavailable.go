//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "time"

func Sgp4SatelliteFromElements(OMMElementSet, uint32) (*Sgp4Satellite, error) {
	return nil, unavailable()
}

func (*TLE) Sgp4Satellite() (*Sgp4Satellite, error) {
	return nil, unavailable()
}

func (*Sgp4Satellite) Elements() (OMMElementSet, error) {
	return OMMElementSet{}, unavailable()
}

func (*Sgp4Satellite) TLE(string) (*TLE, error) {
	return nil, unavailable()
}

func EncodeTLECatalogNumber(uint32) (string, error) {
	return "", unavailable()
}

func DecodeTLECatalogNumber(string) (uint32, error) {
	return 0, unavailable()
}

func TLELineChecksum(string) (int, error) {
	return 0, unavailable()
}

func EncodeTLE(TLEMetadata) (TLELines, error) {
	return TLELines{}, unavailable()
}

func (*TLE) FindPassesWithValidity(GroundStation, int64, int64, *ExactPassOptions) (*PassList, uint32, error) {
	return nil, 0, unavailable()
}

func (*TLE) GroundTrackWithValidity([]time.Time, *LookAngleOptions) (*GroundTrack, uint32, error) {
	return nil, 0, unavailable()
}

func GroundTracksWithValidity([]*TLE, []time.Time, *LookAngleOptions, bool) (*TLEBatchGroundTracks, []uint32, error) {
	return nil, nil, unavailable()
}

func VisibilityOutcomes([]*TLE, []string, GroundStation, int64, float64, *LookAngleOptions) ([]VisibilityOutcome, uint32, error) {
	return nil, 0, unavailable()
}

func (*SatelliteConstellation) VisibleWithValidity(GroundStation, int64, float64, *LookAngleOptions) (*VisibleList, uint32, error) {
	return nil, 0, unavailable()
}

func (*SatelliteConstellation) GroundTracksWithValidity([]time.Time, *LookAngleOptions) (*ConstellationGroundTracks, error) {
	return nil, unavailable()
}

func (*ConstellationGroundTracks) UT1Degraded(int) (uint32, error) {
	return 0, unavailable()
}

func (*SatelliteConstellation) PassesWithValidity(GroundStation, int64, int64, *ExactPassOptions) (*ConstellationPasses, error) {
	return nil, unavailable()
}

func (*ConstellationPasses) UT1Degraded(int) (uint32, error) {
	return 0, unavailable()
}

func CoverageLookAnglesWithValidity([]*TLE, []GroundStation, int64, *LookAngleOptions) (*CoverageGrid, uint32, error) {
	return nil, 0, unavailable()
}

func (*CoverageGrid) VisibleOutcomes(float64) ([]uint32, error) {
	return nil, unavailable()
}

func (*CoverageGrid) StationCoverage(float64) ([]StationCoverage, error) {
	return nil, unavailable()
}

const (
	VisibilityHiddenValue  uint32 = 0
	VisibilityVisibleValue uint32 = 1
	VisibilityFailedValue  uint32 = 2
)
