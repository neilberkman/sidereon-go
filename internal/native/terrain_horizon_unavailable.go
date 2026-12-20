//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type HorizonMask struct{}

func DefaultHorizonMaskOptions() (HorizonMaskOptions, error) {
	return HorizonMaskOptions{}, unavailable()
}

func TerrainHorizonFromDTED(*DtedTerrain, HorizonStation, *HorizonMaskOptions) (*HorizonMask, error) {
	return nil, unavailable()
}

func TerrainHorizonFromMmap(*MmapTerrain, HorizonStation, *HorizonMaskOptions) (*HorizonMask, error) {
	return nil, unavailable()
}

func (*HorizonMask) Close() error                      { return nil }
func (*HorizonMask) Sectors() ([]HorizonSector, error) { return nil, unavailable() }
func (*HorizonMask) SectorAtAzimuth(float64, bool) (HorizonSector, error) {
	return HorizonSector{}, unavailable()
}
func (*HorizonMask) Verdict(float64, float64, bool) (uint32, error) { return 0, unavailable() }
func (*HorizonMask) VerdictForTarget([3]float64) (uint32, error)    { return 0, unavailable() }
