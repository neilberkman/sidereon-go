//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeLeapSecondTableInfo struct {
	FirstMJD  int32
	LastMJD   int32
	Entries   int
	SourceLen int
}

type NativeUT1CoverageInfo struct {
	FirstMJD  int32
	LastMJD   int32
	FirstJDTT float64
	LastJDTT  float64
	Entries   int
	SourceLen int
}

type LnavDecoded struct {
	WeekNumber, L2Code, URAIndex, SVHealth, IODC int64
	TGD                                          float64
	TOC                                          int64
	AF0, AF1, AF2                                float64
	IODE                                         int64
	CRS, DeltaN, M0, CUC                         float64
	Eccentricity                                 float64
	CUS, SqrtA                                   float64
	TOE, FitIntervalFlag, AODO                   int64
	CIC, Omega0, CIS, I0, CRC, Omega             float64
	OmegaDot, IDot                               float64
}

type LnavParams struct {
	WeekNumber, L2Code, L2PDataFlag, URAIndex, SVHealth, IODC int64
	TGD                                                       float64
	TOC                                                       int64
	AF0, AF1, AF2                                             float64
	IODE                                                      int64
	CRS, DeltaN, M0, CUC                                      float64
	Eccentricity                                              float64
	CUS, SqrtA                                                float64
	TOE, FitIntervalFlag, AODO                                int64
	CIC, Omega0, CIS, I0, CRC, Omega                          float64
	OmegaDot, IDot                                            float64
}

type LnavOptions struct {
	TOW, Alert, AntiSpoof, Integrity, TLMMessage int64
}

type NequickGRay struct {
	Month                                        uint8
	UTCHours                                     float64
	StationLonDeg, StationLatDeg, StationHeightM float64
	SatelliteLonDeg, SatelliteLatDeg             float64
	SatelliteHeightM                             float64
}

type Ephemeris struct{}

func PropagateState(NativePropagationConfig, []float64) (*Ephemeris, error) {
	return nil, unavailable()
}
func PropagateStateWithTideSystem(NativePropagationConfig, []float64, uint32) (*Ephemeris, error) {
	return nil, unavailable()
}
func GNSSWeekEpochJulianDayNumber(uint32) (int64, bool, error) {
	return 0, false, unavailable()
}
func GNSSWeekFromCalendar(uint32, int64, int64, int64) (uint32, bool, error) {
	return 0, false, unavailable()
}
func GNSSWeekTowNew(uint32, uint32, float64) (NativeGnssWeekTow, error) {
	return NativeGnssWeekTow{}, unavailable()
}
func GNSSWeekTowNormalized(NativeGnssWeekTow) (NativeGnssWeekTow, error) {
	return NativeGnssWeekTow{}, unavailable()
}
func GNSSWeekTowUnrolledWeek(NativeGnssWeekTow, uint32) (uint32, error) {
	return 0, unavailable()
}
func LeapSecondTableInfo() (NativeLeapSecondTableInfo, error) {
	return NativeLeapSecondTableInfo{}, unavailable()
}
func LeapSecondTableSource() ([]byte, error) {
	return nil, unavailable()
}
func UT1CoverageCoversJDTT(float64) (bool, error) {
	return false, unavailable()
}
func UT1CoverageInfo() (NativeUT1CoverageInfo, error) {
	return NativeUT1CoverageInfo{}, unavailable()
}
func UT1CoverageSource() ([]byte, error) {
	return nil, unavailable()
}
func LnavDecode([]byte, []byte, []byte) (LnavDecoded, error) {
	return LnavDecoded{}, unavailable()
}
func LnavEncode(LnavParams, LnavOptions) ([]byte, []byte, []byte, error) {
	return nil, nil, nil, unavailable()
}
func LnavParity([]byte, byte, byte) ([]byte, error) {
	return nil, unavailable()
}
func LnavParityValid([]byte, byte, byte) (bool, error) {
	return false, unavailable()
}
func LnavSubframeID([]byte) (uint64, error) {
	return 0, unavailable()
}
func LnavTOW([]byte) (uint64, error) {
	return 0, unavailable()
}
func GalileoNequickGNative(float64, float64, float64, float64, float64, float64, float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func NequickGDelayM(float64, float64, float64, NequickGRay, float64, uint32) (float64, error) {
	return 0, unavailable()
}
func NequickGStecTecu(float64, float64, float64, NequickGRay, uint32) (float64, error) {
	return 0, unavailable()
}
func KlobucharNative([4]float64, [4]float64, float64, float64, float64, float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func (*Ephemeris) Close() error {
	return nil
}
func (*Ephemeris) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*Ephemeris) States() ([]CartesianState, error) {
	return nil, unavailable()
}
func (*Ephemeris) TimesS() ([]float64, error) {
	return nil, unavailable()
}
