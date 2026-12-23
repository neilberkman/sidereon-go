//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import "time"

// unixMicrosecondsLocked returns the Unix microsecond at or before value, on
// the caller's locked C thread.
func unixMicrosecondsLocked(value time.Time) (int64, error) {
	var instant C.SidereonClockEpoch
	if err := statusErrorLocked(uint32(C.sidereon_instant_from_unix_time(
		C.SIDEREON_TIME_SCALE_UTC, C.int64_t(value.Unix()), C.uint32_t(value.Nanosecond()), &instant,
	))); err != nil {
		return 0, err
	}
	var out C.int64_t
	err := statusErrorLocked(uint32(C.sidereon_instant_to_rounded_unix_microseconds(
		&instant, C.SIDEREON_TIME_ROUNDING_FLOOR, C.SIDEREON_LEAP_SECOND_HANDLING_REFUSE, &out,
	)))
	return int64(out), err
}

// UnixMicroseconds returns the Unix microsecond at or before value.
func UnixMicroseconds(value time.Time) (result int64, err error) {
	withCThread(func() { result, err = unixMicrosecondsLocked(value) })
	return result, err
}

// UnixMicrosecondsSlice converts every value as UnixMicroseconds does and ends
// at the first error.
func UnixMicrosecondsSlice(values []time.Time) ([]int64, error) {
	out := make([]int64, len(values))
	var err error
	withCThread(func() {
		for i, value := range values {
			if out[i], err = unixMicrosecondsLocked(value); err != nil {
				return
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// j2000SecondsLocked returns the seconds since J2000 of a count of Unix
// microseconds in UTC, on the caller's locked C thread.
func j2000SecondsLocked(unixMicroseconds int64) (float64, error) {
	var instant C.SidereonClockEpoch
	if err := statusErrorLocked(uint32(C.sidereon_instant_from_unix_microseconds(
		C.SIDEREON_TIME_SCALE_UTC, C.int64_t(unixMicroseconds), &instant,
	))); err != nil {
		return 0, err
	}
	var out C.double
	err := statusErrorLocked(uint32(C.sidereon_instant_to_j2000_seconds(&instant, &out)))
	return float64(out), err
}

func InstantFromUnixSeconds(scale uint32, count int64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_unix_seconds(C.uint32_t(scale), C.int64_t(count), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUTCUnixSeconds(scale uint32, count int64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_utc_unix_seconds(C.uint32_t(scale), C.int64_t(count), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUnixMicroseconds(scale uint32, count int64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_unix_microseconds(C.uint32_t(scale), C.int64_t(count), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUTCUnixMicroseconds(scale uint32, count int64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_utc_unix_microseconds(C.uint32_t(scale), C.int64_t(count), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUnixNanoseconds(scale uint32, high int64, low uint64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_unix_nanoseconds(C.uint32_t(scale), C.int64_t(high), C.uint64_t(low), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUnixTime(scale uint32, seconds int64, nanoseconds uint32) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_unix_time(C.uint32_t(scale), C.int64_t(seconds), C.uint32_t(nanoseconds), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUTCUnixNanoseconds(scale uint32, high int64, low uint64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_utc_unix_nanoseconds(C.uint32_t(scale), C.int64_t(high), C.uint64_t(low), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromUTCUnixTime(scale uint32, seconds int64, nanoseconds uint32) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_utc_unix_time(C.uint32_t(scale), C.int64_t(seconds), C.uint32_t(nanoseconds), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromCalendar(value CalendarDateTime) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_calendar(
			C.uint32_t(value.Scale), C.int32_t(value.Year), C.uint8_t(value.Month), C.uint8_t(value.Day),
			C.uint8_t(value.Hour), C.uint8_t(value.Minute), C.double(value.Second), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromDayOfYear(scale uint32, year int32, dayOfYear float64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_day_of_year(C.uint32_t(scale), C.int32_t(year), C.double(dayOfYear), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromJulianDateSplit(scale uint32, date JulianDate) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_julian_date_split(C.uint32_t(scale), C.double(date.Whole), C.double(date.Fraction), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromNormalizedMJDSplit(scale uint32, mjdWhole, fraction float64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_normalized_mjd_split(C.uint32_t(scale), C.double(mjdWhole), C.double(fraction), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromJ2000Seconds(scale uint32, seconds float64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_j2000_seconds(C.uint32_t(scale), C.double(seconds), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromWholeJ2000Seconds(scale uint32, seconds int64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_whole_j2000_seconds(C.uint32_t(scale), C.int64_t(seconds), &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantFromGNSSWeekTOW(value NativeGnssWeekTow) (NativeClockEpoch, error) {
	input := weekTowToC(value)
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_gnss_week_tow(&input, &out))
	})
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantToUnixSeconds(instant NativeClockEpoch) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_unix_seconds(&input, &out))
	})
	return int64(out), err
}

func InstantToRoundedUnixSeconds(instant NativeClockEpoch, rounding, leapSecond uint32) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_rounded_unix_seconds(&input, C.uint32_t(rounding), C.uint32_t(leapSecond), &out))
	})
	return int64(out), err
}

func InstantToUnixMicroseconds(instant NativeClockEpoch) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_unix_microseconds(&input, &out))
	})
	return int64(out), err
}

func InstantToRoundedUnixMicroseconds(instant NativeClockEpoch, rounding, leapSecond uint32) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_rounded_unix_microseconds(&input, C.uint32_t(rounding), C.uint32_t(leapSecond), &out))
	})
	return int64(out), err
}

func InstantToUnixNanoseconds(instant NativeClockEpoch) (int64, uint64, error) {
	input := clockEpochToC(instant)
	var high C.int64_t
	var low C.uint64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_unix_nanoseconds(&input, &high, &low))
	})
	return int64(high), uint64(low), err
}

func InstantToUTCUnixSeconds(instant NativeClockEpoch) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_utc_unix_seconds(&input, &out))
	})
	return int64(out), err
}

func InstantToRoundedUTCUnixSeconds(instant NativeClockEpoch, rounding, leapSecond uint32) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_rounded_utc_unix_seconds(&input, C.uint32_t(rounding), C.uint32_t(leapSecond), &out))
	})
	return int64(out), err
}

func InstantToUTCUnixMicroseconds(instant NativeClockEpoch) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_utc_unix_microseconds(&input, &out))
	})
	return int64(out), err
}

func InstantToRoundedUTCUnixMicroseconds(instant NativeClockEpoch, rounding, leapSecond uint32) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_rounded_utc_unix_microseconds(&input, C.uint32_t(rounding), C.uint32_t(leapSecond), &out))
	})
	return int64(out), err
}

func InstantToUTCUnixNanoseconds(instant NativeClockEpoch) (int64, uint64, error) {
	input := clockEpochToC(instant)
	var high C.int64_t
	var low C.uint64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_utc_unix_nanoseconds(&input, &high, &low))
	})
	return int64(high), uint64(low), err
}

func InstantToRoundedWholeJ2000Seconds(instant NativeClockEpoch, rounding, leapSecond uint32) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_rounded_whole_j2000_seconds(&input, C.uint32_t(rounding), C.uint32_t(leapSecond), &out))
	})
	return int64(out), err
}

func InstantToWholeJ2000Seconds(instant NativeClockEpoch) (int64, error) {
	input := clockEpochToC(instant)
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_whole_j2000_seconds(&input, &out))
	})
	return int64(out), err
}

func InstantToJ2000Seconds(instant NativeClockEpoch) (float64, error) {
	input := clockEpochToC(instant)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_j2000_seconds(&input, &out))
	})
	return float64(out), err
}

func InstantToJulianDateSplit(instant NativeClockEpoch) (JulianDate, error) {
	input := clockEpochToC(instant)
	var whole C.double
	var fraction C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_julian_date_split(&input, &whole, &fraction))
	})
	return JulianDate{Whole: float64(whole), Fraction: float64(fraction)}, err
}

func InstantToNormalizedMJDSplit(instant NativeClockEpoch) (ModifiedJulianDateSplit, error) {
	input := clockEpochToC(instant)
	var out C.SidereonModifiedJulianDateSplit
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_normalized_mjd_split(&input, &out))
	})
	return mjdSplitFromC(out), err
}

func InstantToGNSSWeekTOW(instant NativeClockEpoch) (NativeGnssWeekTow, error) {
	input := clockEpochToC(instant)
	var out C.SidereonGnssWeekTow
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_gnss_week_tow(&input, &out))
	})
	return weekTowFromC(out), err
}

func InstantToDayOfYear(instant NativeClockEpoch) (int32, float64, error) {
	input := clockEpochToC(instant)
	var year C.int32_t
	var day C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_day_of_year(&input, &year, &day))
	})
	return int32(year), float64(day), err
}

func InstantToCalendar(instant NativeClockEpoch) (CalendarDateTime, error) {
	input := clockEpochToC(instant)
	var out C.SidereonCalendarDateTime
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_calendar(&input, &out))
	})
	return calendarDateTimeFromC(out), err
}

func calendarDateTimeFromC(value C.SidereonCalendarDateTime) CalendarDateTime {
	return CalendarDateTime{
		Scale: uint32(value.scale), Year: int32(value.year), Month: uint8(value.month), Day: uint8(value.day),
		Hour: uint8(value.hour), Minute: uint8(value.minute), Second: float64(value.second),
	}
}

func NormalizeJulianDateSplit(date JulianDate) (JulianDate, error) {
	var whole, fraction C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_normalize_julian_date_split(C.double(date.Whole), C.double(date.Fraction), &whole, &fraction))
	})
	return JulianDate{Whole: float64(whole), Fraction: float64(fraction)}, err
}

func J2000SecondsToJulianDateSplit(seconds float64) (JulianDate, error) {
	var whole, fraction C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_j2000_seconds_to_julian_date_split(C.double(seconds), &whole, &fraction))
	})
	return JulianDate{Whole: float64(whole), Fraction: float64(fraction)}, err
}

func JulianDateSplitFromMJDSplit(value ModifiedJulianDateSplit) (JulianDate, error) {
	input := mjdSplitToC(value)
	var whole, fraction C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_julian_date_split_from_mjd_split(&input, &whole, &fraction))
	})
	return JulianDate{Whole: float64(whole), Fraction: float64(fraction)}, err
}

func NormalizeMJDSplit(scale uint32, mjdWhole, fraction float64) (ModifiedJulianDateSplit, error) {
	var out C.SidereonModifiedJulianDateSplit
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_normalize_mjd_split(C.uint32_t(scale), C.double(mjdWhole), C.double(fraction), &out))
	})
	return mjdSplitFromC(out), err
}

func MJDSplitFromJulianDateSplit(scale uint32, date JulianDate) (ModifiedJulianDateSplit, error) {
	var out C.SidereonModifiedJulianDateSplit
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_mjd_split_from_julian_date_split(C.uint32_t(scale), C.double(date.Whole), C.double(date.Fraction), &out))
	})
	return mjdSplitFromC(out), err
}

func TimeScalesFromUTCUnixSeconds(count int64) (TimeScales, error) {
	var out C.SidereonTimeScales
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_timescales_from_utc_unix_seconds(C.int64_t(count), &out))
	})
	return cTimeScalesToGo(out), err
}

func TimeScalesFromUTCUnixMicroseconds(count int64) (TimeScales, error) {
	var out C.SidereonTimeScales
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_timescales_from_utc_unix_microseconds(C.int64_t(count), &out))
	})
	return cTimeScalesToGo(out), err
}

func TimeScalesFromUTCUnixTime(seconds int64, nanoseconds uint32) (TimeScales, error) {
	var out C.SidereonTimeScales
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_timescales_from_utc_unix_time(C.int64_t(seconds), C.uint32_t(nanoseconds), &out))
	})
	return cTimeScalesToGo(out), err
}
