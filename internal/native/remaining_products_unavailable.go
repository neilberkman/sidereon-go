//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeRangePrediction struct {
	GeometricRangeM       float64
	HasSatelliteClock     bool
	SatelliteClockS       float64
	TransmitTimeJ2000S    float64
	SatellitePositionECEF [3]float64
}

const (
	PreciseInterpolantArtifactErrorNoneValue                       = uint32(0)
	PreciseInterpolantArtifactErrorTruncatedValue                  = uint32(1)
	PreciseInterpolantArtifactErrorCorruptValue                    = uint32(2)
	PreciseInterpolantArtifactErrorParseValue                      = uint32(3)
	PreciseInterpolantArtifactErrorUnsupportedVersionValue         = uint32(4)
	PreciseInterpolantArtifactErrorUnsupportedTimeScaleValue       = uint32(5)
	PreciseInterpolantArtifactErrorUnsupportedSatelliteSystemValue = uint32(6)
	PreciseInterpolantArtifactErrorDuplicateSatelliteValue         = uint32(7)
	PreciseInterpolantArtifactErrorIOValue                         = uint32(8)
	PreciseInterpolantArtifactErrorAttestedChecksumMismatchValue   = uint32(9)
)

func PreciseEphemerisSamplesFromSamples([]PreciseEphemerisSample) (*PreciseEphemerisSamples, error) {
	return nil, unavailable()
}
func PreciseEphemerisSamplesFromSamplesWithGapThresholdFactor([]PreciseEphemerisSample, float64) (*PreciseEphemerisSamples, error) {
	return nil, unavailable()
}
func PreciseInterpolantFromSamples([]PreciseEphemerisSample) (*PreciseEphemerisInterpolant, error) {
	return nil, unavailable()
}
func PreciseInterpolantFromSamplesWithGapThresholdFactor([]PreciseEphemerisSample, float64) (*PreciseEphemerisInterpolant, error) {
	return nil, unavailable()
}
func PreciseInterpolantFromSP3(*SP3) (*PreciseEphemerisInterpolant, error) {
	return nil, unavailable()
}
func OpenPreciseInterpolantArtifact([]byte) (*PreciseInterpolantArtifact, uint32, error) {
	return nil, 0, unavailable()
}
func PreciseArtifactChecksum64([]byte) (uint64, error) {
	return 0, unavailable()
}
func StalenessPolicyDays(float64) StalenessPolicy {
	return StalenessPolicy{}
}
func StalenessPolicySeconds(float64) StalenessPolicy {
	return StalenessPolicy{}
}
func StalenessPolicyDefault() StalenessPolicy {
	return StalenessPolicy{}
}
func (*PreciseEphemerisInterpolant) GapThresholdFactor() (float64, error) {
	return 0, unavailable()
}
func (*PreciseEphemerisInterpolant) ObservableStates([]string, []float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*PreciseEphemerisInterpolant) ObservableStatesShared([]string, float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*PreciseEphemerisSamples) GapThresholdFactor() (float64, error) {
	return 0, unavailable()
}
func (*PreciseEphemerisSamples) Interpolant() (*PreciseEphemerisInterpolant, error) {
	return nil, unavailable()
}
func (*PreciseEphemerisSamples) ObservableStates([]string, []float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*PreciseEphemerisSamples) ObservableStatesShared([]string, float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*PreciseEphemerisSamples) PredictRanges([]NativePredictRequest, *NativeObservablesOptions) ([]NativeRangePrediction, error) {
	return nil, unavailable()
}
func (*PreciseEphemerisSamples) Sample([]string, float64, float64, float64) ([]NativeEphemerisSampleRow, error) {
	return nil, unavailable()
}
func (*PreciseInterpolantArtifact) Checksum64() (uint64, error) {
	return 0, unavailable()
}
func (*PreciseInterpolantArtifact) DigestProvenance() (uint32, error) {
	return 0, unavailable()
}
func (*PreciseInterpolantArtifact) GapThresholdFactor() (float64, error) {
	return 0, unavailable()
}
func (*PreciseInterpolantArtifact) Satellites() ([]string, error) {
	return nil, unavailable()
}
func (*PreciseInterpolantArtifact) State(string, float64) (SP3State, error) {
	return SP3State{}, unavailable()
}
func (*PreciseInterpolantArtifact) Verify() (uint32, error) {
	return 0, unavailable()
}
