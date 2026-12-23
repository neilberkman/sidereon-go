//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "time"

func UnixMicroseconds(time.Time) (int64, error)          { return 0, unavailable() }
func UnixMicrosecondsSlice([]time.Time) ([]int64, error) { return nil, unavailable() }
func InstantFromUnixSeconds(uint32, int64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUTCUnixSeconds(uint32, int64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUnixMicroseconds(uint32, int64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUTCUnixMicroseconds(uint32, int64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUnixNanoseconds(uint32, int64, uint64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUnixTime(uint32, int64, uint32) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUTCUnixNanoseconds(uint32, int64, uint64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromUTCUnixTime(uint32, int64, uint32) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromCalendar(CalendarDateTime) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromDayOfYear(uint32, int32, float64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromJulianDateSplit(uint32, JulianDate) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromNormalizedMJDSplit(uint32, float64, float64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromJ2000Seconds(uint32, float64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromWholeJ2000Seconds(uint32, int64) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantFromGNSSWeekTOW(NativeGnssWeekTow) (NativeClockEpoch, error) {
	return NativeClockEpoch{}, unavailable()
}
func InstantToUnixSeconds(NativeClockEpoch) (int64, error) { return 0, unavailable() }
func InstantToRoundedUnixSeconds(NativeClockEpoch, uint32, uint32) (int64, error) {
	return 0, unavailable()
}
func InstantToUnixMicroseconds(NativeClockEpoch) (int64, error) { return 0, unavailable() }
func InstantToRoundedUnixMicroseconds(NativeClockEpoch, uint32, uint32) (int64, error) {
	return 0, unavailable()
}
func InstantToUnixNanoseconds(NativeClockEpoch) (int64, uint64, error) { return 0, 0, unavailable() }
func InstantToUTCUnixSeconds(NativeClockEpoch) (int64, error)          { return 0, unavailable() }
func InstantToRoundedUTCUnixSeconds(NativeClockEpoch, uint32, uint32) (int64, error) {
	return 0, unavailable()
}
func InstantToUTCUnixMicroseconds(NativeClockEpoch) (int64, error) { return 0, unavailable() }
func InstantToRoundedUTCUnixMicroseconds(NativeClockEpoch, uint32, uint32) (int64, error) {
	return 0, unavailable()
}
func InstantToUTCUnixNanoseconds(NativeClockEpoch) (int64, uint64, error) { return 0, 0, unavailable() }
func InstantToRoundedWholeJ2000Seconds(NativeClockEpoch, uint32, uint32) (int64, error) {
	return 0, unavailable()
}
func InstantToWholeJ2000Seconds(NativeClockEpoch) (int64, error) { return 0, unavailable() }
func InstantToJ2000Seconds(NativeClockEpoch) (float64, error)    { return 0, unavailable() }
func InstantToJulianDateSplit(NativeClockEpoch) (JulianDate, error) {
	return JulianDate{}, unavailable()
}
func InstantToNormalizedMJDSplit(NativeClockEpoch) (ModifiedJulianDateSplit, error) {
	return ModifiedJulianDateSplit{}, unavailable()
}
func InstantToGNSSWeekTOW(NativeClockEpoch) (NativeGnssWeekTow, error) {
	return NativeGnssWeekTow{}, unavailable()
}
func InstantToDayOfYear(NativeClockEpoch) (int32, float64, error) { return 0, 0, unavailable() }
func InstantToCalendar(NativeClockEpoch) (CalendarDateTime, error) {
	return CalendarDateTime{}, unavailable()
}
func NormalizeJulianDateSplit(JulianDate) (JulianDate, error)   { return JulianDate{}, unavailable() }
func J2000SecondsToJulianDateSplit(float64) (JulianDate, error) { return JulianDate{}, unavailable() }
func JulianDateSplitFromMJDSplit(ModifiedJulianDateSplit) (JulianDate, error) {
	return JulianDate{}, unavailable()
}
func NormalizeMJDSplit(uint32, float64, float64) (ModifiedJulianDateSplit, error) {
	return ModifiedJulianDateSplit{}, unavailable()
}
func MJDSplitFromJulianDateSplit(uint32, JulianDate) (ModifiedJulianDateSplit, error) {
	return ModifiedJulianDateSplit{}, unavailable()
}
func TimeScalesFromUTCUnixSeconds(int64) (TimeScales, error)      { return TimeScales{}, unavailable() }
func TimeScalesFromUTCUnixMicroseconds(int64) (TimeScales, error) { return TimeScales{}, unavailable() }
func TimeScalesFromUTCUnixTime(int64, uint32) (TimeScales, error) { return TimeScales{}, unavailable() }
