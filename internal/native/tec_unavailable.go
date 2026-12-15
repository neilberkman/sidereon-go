//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func TecErrorText(uint32) (string, error)  { return "", protocolUnavailable() }
func TecConfigDefault() (TecConfig, error) { return TecConfig{}, protocolUnavailable() }
func TecConfigValidate(TecConfig) error    { return protocolUnavailable() }
func TecCodeGeometryFreeM(PppDualFrequencyObservation) (float64, error) {
	return 0, protocolUnavailable()
}
func TecPhaseGeometryFreeM(PppDualFrequencyObservation) (float64, error) {
	return 0, protocolUnavailable()
}
func TecSlantFromCodeGeometryFreeM(float64, float64, float64) (float64, error) {
	return 0, protocolUnavailable()
}
func TecSlantFromPhaseGeometryFreeM(float64, float64, float64) (float64, error) {
	return 0, protocolUnavailable()
}
func TecThinShellMappingFunction(float64, TecConfig) (float64, error) {
	return 0, protocolUnavailable()
}
func TecVerticalFromSlant(float64, float64, TecConfig) (float64, error) {
	return 0, protocolUnavailable()
}
func TecIonosphericPiercePoint(float64, float64, float64, float64, TecConfig) (TecPiercePoint, error) {
	return TecPiercePoint{}, protocolUnavailable()
}
func TecObservationEqual(TecObservation, TecObservation) (bool, error) {
	return false, protocolUnavailable()
}
func TecEpochEqual(TecEpoch, TecEpoch) (bool, error) { return false, protocolUnavailable() }

type TecCodeSlantEstimate struct{}

func EstimateTecCodeSlant(PppDualFrequencyObservation) (*TecCodeSlantEstimate, error) {
	return nil, protocolUnavailable()
}
func (*TecCodeSlantEstimate) Close() error { return nil }
func (*TecCodeSlantEstimate) Info() (TecSlantInfo, error) {
	return TecSlantInfo{}, protocolUnavailable()
}
func (*TecCodeSlantEstimate) SatelliteID() (string, error) {
	return "", protocolUnavailable()
}
func (*TecCodeSlantEstimate) AmbiguityID() (string, error) {
	return "", protocolUnavailable()
}
func (*TecCodeSlantEstimate) Equal(*TecCodeSlantEstimate) (bool, error) {
	return false, protocolUnavailable()
}

type TecPhaseSlantEstimate struct{}

func EstimateTecPhaseSlant(PppDualFrequencyObservation) (*TecPhaseSlantEstimate, error) {
	return nil, protocolUnavailable()
}
func (*TecPhaseSlantEstimate) Close() error { return nil }
func (*TecPhaseSlantEstimate) Info() (TecSlantInfo, error) {
	return TecSlantInfo{}, protocolUnavailable()
}
func (*TecPhaseSlantEstimate) SatelliteID() (string, error) {
	return "", protocolUnavailable()
}
func (*TecPhaseSlantEstimate) AmbiguityID() (string, error) {
	return "", protocolUnavailable()
}
func (*TecPhaseSlantEstimate) Equal(*TecPhaseSlantEstimate) (bool, error) {
	return false, protocolUnavailable()
}

type TecLevelingResult struct{}

func LevelTecSlantArc([]TecLevelingSample, TecConfig) (*TecLevelingResult, error) {
	return nil, protocolUnavailable()
}
func (*TecLevelingResult) Close() error                { return nil }
func (*TecLevelingResult) Info() (float64, int, error) { return 0, 0, protocolUnavailable() }
func (*TecLevelingResult) Samples() ([]TecLeveledSample, error) {
	return nil, protocolUnavailable()
}
func (*TecLevelingResult) Equal(*TecLevelingResult) (bool, error) {
	return false, protocolUnavailable()
}

type TecEstimate struct{}

func EstimateTec([]TecEpoch, TecConfig) (*TecEstimate, error) { return nil, protocolUnavailable() }
func (*TecEstimate) Close() error                             { return nil }
func (*TecEstimate) ArcCount() (int, error)                   { return 0, protocolUnavailable() }
func (*TecEstimate) ArcInfo(int) (float64, int, error)        { return 0, 0, protocolUnavailable() }
func (*TecEstimate) ArcSatelliteID(int) (string, error)       { return "", protocolUnavailable() }
func (*TecEstimate) ArcAmbiguityID(int) (string, error)       { return "", protocolUnavailable() }
func (*TecEstimate) Sample(int, int) (TecEstimateSample, error) {
	return TecEstimateSample{}, protocolUnavailable()
}
func (*TecEstimate) Equal(*TecEstimate) (bool, error) { return false, protocolUnavailable() }
