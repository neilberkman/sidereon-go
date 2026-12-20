//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func GeoidGridFromPROJGTX([]byte, uint32) (*GeoidGrid, error)           { return nil, unavailable() }
func GeoidGridFromNGSBin([]byte, *GeoidReference) (*GeoidGrid, error)   { return nil, unavailable() }
func GeoidGridFromISG([]byte) (*GeoidGrid, error)                       { return nil, unavailable() }
func GeoidGridFromSamples(GeoidGridSpec, []float64) (*GeoidGrid, error) { return nil, unavailable() }
func (*GeoidGrid) SetReference(*GeoidReference) error                   { return unavailable() }
func (*GeoidGrid) CheckFrameCompatibility(string) error                 { return unavailable() }
func (*GeoidGrid) Reference() (GeoidReference, error)                   { return GeoidReference{}, unavailable() }
func (*GeoidGrid) ReferenceText(uint32) (string, error)                 { return "", unavailable() }
func (*GeoidGrid) PrescribedInterpolation() (uint32, bool, error)       { return 0, false, unavailable() }
func (*GeoidGrid) Query(GeoidQuery) (GeoidQueryResult, error) {
	return GeoidQueryResult{}, unavailable()
}
