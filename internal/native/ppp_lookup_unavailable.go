//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppCorrectionLookup struct{}

type PppCorrectionLookupInfo struct {
	DegradedReason          uint32
	TideEnabled             bool
	PoleTideEnabled         bool
	OceanLoadingEnabled     bool
	WindupEnabled           bool
	SatelliteAntennaEnabled bool
	CodeBiasEnabled         bool
}

func PppCorrectionLookupDefault() (*PppCorrectionLookup, error) {
	return nil, unavailable()
}
func PppCorrectionLookupFromCorrections(*PppCorrections) (*PppCorrectionLookup, error) {
	return nil, unavailable()
}
func PppBuildLookup(*SP3, []PppEpoch, [3]float64, PppCorrectionsOptions, *uint32) (*PppCorrectionLookup, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) Close() error {
	return nil
}
func (*PppCorrectionLookup) CodeBias() ([]PppSatScalarCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) Equal(*PppCorrectionLookup) (bool, error) {
	return false, unavailable()
}
func (*PppCorrectionLookup) Info() (PppCorrectionLookupInfo, error) {
	return PppCorrectionLookupInfo{}, unavailable()
}
func (*PppCorrectionLookup) OceanLoading() ([]PppEpochVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) PoleTide() ([]PppEpochVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) SatellitePCOECEF() ([]PppSatVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) SatellitePCV() ([]PppSatScalarCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) Tide() ([]PppEpochVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrectionLookup) Windup() ([]PppSatScalarCorrection, error) {
	return nil, unavailable()
}
