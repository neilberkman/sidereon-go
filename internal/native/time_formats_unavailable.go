//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func TimeScalesFromTTSplit(float64, float64) (TimeScales, error) {
	return TimeScales{}, unavailable()
}
func TimeScalesFromTTSplitValidated(float64, float64, bool) (TimeScales, uint32, error) {
	return TimeScales{}, 0, unavailable()
}
func DefaultISO8601ParseOptions() (ISO8601ParseOptions, error) {
	return ISO8601ParseOptions{}, unavailable()
}
func RFC3339ParseOptions() (ISO8601ParseOptions, error) {
	return ISO8601ParseOptions{}, unavailable()
}
func FullPrecisionISO8601FormatOptions() (ISO8601FormatOptions, error) {
	return ISO8601FormatOptions{}, unavailable()
}
func FixedPrecisionISO8601FormatOptions(uint8) (ISO8601FormatOptions, error) {
	return ISO8601FormatOptions{}, unavailable()
}
func ParseISO8601DateTime([]byte, uint32, *ISO8601ParseOptions) (ISO8601DateTime, error) {
	return ISO8601DateTime{}, unavailable()
}
func ParseISO8601TimeScales([]byte, uint32, *ISO8601ParseOptions) (TimeScales, error) {
	return TimeScales{}, unavailable()
}
func InstantParseISO8601([]byte, uint32, *ISO8601ParseOptions) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantToISO8601(NativeClockEpoch, uint8) (string, error) { return "", unavailable() }
func InstantToISO8601FullPrecision(NativeClockEpoch) (string, error) {
	return "", unavailable()
}
func InstantToISO8601WithOptions(NativeClockEpoch, *ISO8601FormatOptions) (string, error) {
	return "", unavailable()
}
func NewGPSCoordSeconds(uint32, int64, float64) (GPSCoordSeconds, error) {
	return GPSCoordSeconds{}, unavailable()
}
func GPSCoordSecondsFromSeconds(uint32, float64) (GPSCoordSeconds, error) {
	return GPSCoordSeconds{}, unavailable()
}
func GPSCoordSecondsToSeconds(GPSCoordSeconds) (float64, error) { return 0, unavailable() }
func InstantFromGPSCoordSeconds(uint32, float64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantGPSCoordSeconds(NativeClockEpoch) (float64, error) { return 0, unavailable() }
func InstantFromGPSCoordSecondsSplit(GPSCoordSeconds) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantGPSCoordSecondsSplit(NativeClockEpoch) (GPSCoordSeconds, error) {
	return GPSCoordSeconds{}, unavailable()
}
func NewGPSCoordDays(uint32, int64, float64) (GPSCoordDays, error) {
	return GPSCoordDays{}, unavailable()
}
func GPSCoordDaysToDays(GPSCoordDays) (float64, error) { return 0, unavailable() }
func InstantFromGPSCoordDays(GPSCoordDays) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantGPSCoordDays(NativeClockEpoch) (GPSCoordDays, error) {
	return GPSCoordDays{}, unavailable()
}
func NewModifiedJulianDateSplit(uint32, float64, float64) (ModifiedJulianDateSplit, error) {
	return ModifiedJulianDateSplit{}, unavailable()
}
func ModifiedJulianDateSplitToMJD(ModifiedJulianDateSplit) (float64, error) {
	return 0, unavailable()
}
func InstantFromModifiedJulianDateSplit(ModifiedJulianDateSplit) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantModifiedJulianDateSplit(NativeClockEpoch) (ModifiedJulianDateSplit, error) {
	return ModifiedJulianDateSplit{}, unavailable()
}
func DefaultCCSDSCDSDecodeOptions() (CCSDSCDSDecodeOptions, error) {
	return CCSDSCDSDecodeOptions{}, unavailable()
}
func CCSDSCDSPFieldFromByte(uint8) (CCSDSCDSPField, error) {
	return CCSDSCDSPField{}, unavailable()
}
func CCSDSCDSPFieldToByte(CCSDSCDSPField) (uint8, error) { return 0, unavailable() }
func DecodeCCSDSCDS([]byte, *CCSDSCDSDecodeOptions) (CCSDSCDSTime, error) {
	return CCSDSCDSTime{}, unavailable()
}
func EncodeCCSDSCDS(CCSDSCDSTime, bool) ([]byte, error) { return nil, unavailable() }
func InstantFromCCSDSCDS(CCSDSCDSTime) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantToCCSDSCDS(NativeClockEpoch, CCSDSCDSEpoch, uint32, uint32) (CCSDSCDSTime, error) {
	return CCSDSCDSTime{}, unavailable()
}
func DefaultCCSDSCUCDecodeOptions() (CCSDSCUCDecodeOptions, error) {
	return CCSDSCUCDecodeOptions{}, unavailable()
}
func CCSDSCUCPFieldFromBytes([]byte) (CCSDSCUCPField, int, error) {
	return CCSDSCUCPField{}, 0, unavailable()
}
func CCSDSCUCPFieldToBytes(CCSDSCUCPField) ([]byte, error) { return nil, unavailable() }
func DecodeCCSDSCUC([]byte, *CCSDSCUCDecodeOptions) (CCSDSCUCTime, error) {
	return CCSDSCUCTime{}, unavailable()
}
func EncodeCCSDSCUC(CCSDSCUCTime, bool) ([]byte, error) { return nil, unavailable() }
func InstantFromCCSDSCUC(CCSDSCUCTime) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantToCCSDSCUC(NativeClockEpoch, CCSDSCUCEpoch, uint8, uint8) (CCSDSCUCTime, error) {
	return CCSDSCUCTime{}, unavailable()
}
