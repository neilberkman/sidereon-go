//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeSp3EpochPrediction struct {
	EpochJ2000S                  float64
	Observed                     bool
	OrbitPredictedSatelliteCount int
	ClockPredictedSatelliteCount int
}

type NativeSp3ClockReferenceOffset struct {
	EpochJ2000S float64
	OffsetS     float64
	Satellites  int
}

type NativeSp3Continuity struct {
	Defects          int
	ResidualsChecked int
	ResidualsSkipped int
}

func (*SP3) AlignClockReference(*SP3, int) (*SP3, error) {
	return nil, unavailable()
}
func (*SP3) ArtifactBytes() ([]byte, uint32, error) {
	return nil, 0, unavailable()
}
func (*SP3) ClockReferenceOffsets(*SP3, int) ([]NativeSp3ClockReferenceOffset, error) {
	return nil, unavailable()
}
func (*SP3) Continuity(int, float64) (NativeSp3Continuity, error) {
	return NativeSp3Continuity{}, unavailable()
}
func (*SP3) ContinuityVerdictJSON(int, float64, float64, float64) ([]byte, error) {
	return nil, unavailable()
}
func (*SP3) ContinuityVerdictJSONWithGapThresholdFactor(int, float64, float64, float64, float64) ([]byte, error) {
	return nil, unavailable()
}
func (*SP3) ContinuityWithGapThresholdFactor(int, float64, float64) (NativeSp3Continuity, error) {
	return NativeSp3Continuity{}, unavailable()
}
func (*SP3) DeclaredEpochCount() (uint64, error) {
	return 0, unavailable()
}
func (*SP3) DeclaredStart() (bool, float64, error) {
	return false, 0, unavailable()
}
func (*SP3) EphemerisSample([]string, float64, float64, float64) ([]NativeEphemerisSampleRow, error) {
	return nil, unavailable()
}
func (*SP3) EpochPrediction(int) (NativeSp3EpochPrediction, error) {
	return NativeSp3EpochPrediction{}, unavailable()
}
func (*SP3) Interpolate(string, []float64) ([][3]float64, []float64, int, error) {
	return nil, nil, 0, unavailable()
}
func (*SP3) PreciseSamples() ([]PreciseEphemerisSample, error) {
	return nil, unavailable()
}
func (*SP3) Text() ([]byte, error) {
	return nil, unavailable()
}
