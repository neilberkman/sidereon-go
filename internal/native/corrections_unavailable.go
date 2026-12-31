//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeAirborneModel struct {
	SigmaNoiseDivergenceM float64
}

type NativeDegradationParams struct {
	DeltaUDRE, EpsFCM, EpsRRCM, EpsLTCM, EpsERM, EpsIonoM float64
	RSSUDRE                                               bool
}

type NativeSbasKMultipliers struct {
	KH, KV float64
}

type NativeSbasProtectionRow struct {
	SatelliteID  string
	LineOfSight  [3]float64
	System       uint32
	ElevationRad float64
}

type NativeSbasSISError struct {
	SatelliteID                                   string
	SigmaFLTM, SigmaUIREM, SigmaAirM, SigmaTropoM float64
}

type NativeSbasProtection struct {
	HPLM, VPLM, DMajorM, SigmaUM, DEastM, DNorthM, DENM2 float64
}

type NativeSBASUnassignedMaskCorrection struct {
	MaskNumber uint8
	Count      uint64
}

type SSRIngestRefusals struct{}

type NativeSSRIngestRefusal struct {
	MessageNumber uint16
	Text          string
}

type NativeSSRVtecQueryKind uint32

type NativeSSRVtecQueryResult struct {
	Kind                                  NativeSSRVtecQueryKind
	AgeS, SecondsBeforeModel, MaxAgeS     float64
	LayerCount                            int
	STEC                                  float64
	PseudorangeDelayM, PhaseRangeAdvanceM float64
}

type NativeSSRVtecLayerEvaluation struct {
	PierceLatitudeRad, PierceLongitudeRad, SunFixedLongitudeRad float64
	VTECTECU, MappingFactor, STECTECU                           float64
}

func SbasAirborneModelAADA() (NativeAirborneModel, error) {
	return NativeAirborneModel{}, unavailable()
}
func SbasAirborneSigma(NativeAirborneModel, float64) (float64, error) {
	return 0, unavailable()
}
func SbasDegradationParamsDefault() (NativeDegradationParams, error) {
	return NativeDegradationParams{}, unavailable()
}
func SbasDegradationParamsNone() (NativeDegradationParams, error) {
	return NativeDegradationParams{}, unavailable()
}
func SbasKMultipliersEnRouteNPA() (NativeSbasKMultipliers, error) {
	return NativeSbasKMultipliers{}, unavailable()
}
func SbasKMultipliersPrecisionApproach() (NativeSbasKMultipliers, error) {
	return NativeSbasKMultipliers{}, unavailable()
}
func SbasSigmaFLTM(uint8, NativeDegradationParams) (float64, error) {
	return 0, unavailable()
}
func SbasSigmaTropo(float64) (float64, error) {
	return 0, unavailable()
}
func SbasSISErrorSigma(NativeSbasSISError) (float64, error) {
	return 0, unavailable()
}
func SbasProtectionLevels([]NativeSbasProtectionRow, [3]float64, []uint32, []NativeSbasSISError, NativeSbasKMultipliers) (NativeSbasProtection, uint32, error) {
	return NativeSbasProtection{}, 0, unavailable()
}
func NewSSRStoreFromRTCMReading([]byte, NativeGnssWeekTow) (*SSRCorrectionStore, *RtcmDiagnostics, int, *SSRIngestRefusals, error) {
	return nil, nil, 0, nil, unavailable()
}
func (*SBASCorrectionStore) UnassignedMaskCorrections(string) ([]NativeSBASUnassignedMaskCorrection, bool, error) {
	return nil, false, unavailable()
}
func (*SSRCorrectionStore) EphemerisSample(*BroadcastEphemeris, []string, float64, uint32, bool, uint16, float64, float64, float64) ([]NativeEphemerisSampleRow, error) {
	return nil, unavailable()
}
func (*SSRCorrectionStore) EvaluateVTEC([3]float64, [3]float64, NativeGnssWeekTow, float64) (NativeSSRVtecQueryResult, []NativeSSRVtecLayerEvaluation, error) {
	return NativeSSRVtecQueryResult{}, nil, unavailable()
}
func (*SSRCorrectionStore) SetVTECMaxAge(float64) error {
	return unavailable()
}
func (*SSRIngestRefusals) Close() error {
	return nil
}
func (*SSRIngestRefusals) Count() (int, error) {
	return 0, unavailable()
}
func (*SSRIngestRefusals) Refusal(int) (NativeSSRIngestRefusal, error) {
	return NativeSSRIngestRefusal{}, unavailable()
}
