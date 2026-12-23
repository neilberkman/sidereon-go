package sidereon

import (
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// TimeRounding selects how an instant becomes a whole number of units. The
// exact value of the instant is rounded once.
type TimeRounding uint32

const (
	// TimeRoundingNearest takes the nearest whole unit; a value halfway between
	// two units goes to the later one, before and after the epoch alike.
	TimeRoundingNearest TimeRounding = TimeRounding(native.TimeRoundingNearestValue)
	// TimeRoundingFloor takes the last whole unit at or before the instant.
	TimeRoundingFloor TimeRounding = TimeRounding(native.TimeRoundingFloorValue)
)

// LeapSecondHandling selects what a :60 label becomes in a count of units that
// has no place for it.
type LeapSecondHandling uint32

const (
	// LeapSecondRefuse returns a TimeConversionError of kind
	// "invalid_leap_second".
	LeapSecondRefuse LeapSecondHandling = LeapSecondHandling(native.LeapSecondRefuseValue)
	// LeapSecondFollowingSecond counts the label as the same fraction of the
	// second that follows, as Unix time does: 23:59:60.25 UTC becomes the count
	// of 00:00:00.25 of the next day.
	LeapSecondFollowingSecond LeapSecondHandling = LeapSecondHandling(native.LeapSecondFollowingSecondValue)
)

// CalendarDateTime holds the calendar fields of an instant in Scale. Second is
// 60 or more only inside a leap second of UTC or GLONASST.
type CalendarDateTime struct {
	Scale  TimeScale
	Year   int32
	Month  uint8
	Day    uint8
	Hour   uint8
	Minute uint8
	Second float64
}

func nativeJulianDate(value JulianDate) native.JulianDate {
	return native.JulianDate{Whole: value.Whole, Fraction: value.Fraction}
}

func publicJulianDate(value native.JulianDate) JulianDate {
	return JulianDate{Whole: value.Whole, Fraction: value.Fraction}
}

// InstantFromTime returns the instant of a Go time in target, with the leap
// seconds applied and no digit of the nanoseconds lost. A time before 1960 is
// refused for every scale but UTC and GLONASST.
func InstantFromTime(value time.Time, target TimeScale) (ClockEpoch, error) {
	v, err := native.InstantFromUTCUnixTime(uint32(target), value.Unix(), uint32(value.Nanosecond()))
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUnixSeconds returns the instant of a count of Unix seconds in the
// same scale: days of 86,400 s from 1970-01-01T00:00:00 in scale, without leap
// seconds.
func InstantFromUnixSeconds(scale TimeScale, count int64) (ClockEpoch, error) {
	v, err := native.InstantFromUnixSeconds(uint32(scale), count)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUnixMicroseconds returns the instant of a count of Unix microseconds in the
// same scale: days of 86,400 s from 1970-01-01T00:00:00 in scale, without leap
// seconds.
func InstantFromUnixMicroseconds(scale TimeScale, count int64) (ClockEpoch, error) {
	v, err := native.InstantFromUnixMicroseconds(uint32(scale), count)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUnixNanoseconds returns the instant of a count of Unix nanoseconds
// in the same scale. The signed 128-bit count is given as its two words, as in
// ClockEpoch.
func InstantFromUnixNanoseconds(scale TimeScale, high int64, low uint64) (ClockEpoch, error) {
	v, err := native.InstantFromUnixNanoseconds(uint32(scale), high, low)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUnixTime returns the instant of Unix seconds and nanoseconds in the
// same scale. The nanoseconds count forward from seconds, also before 1970.
func InstantFromUnixTime(scale TimeScale, seconds int64, nanoseconds uint32) (ClockEpoch, error) {
	v, err := native.InstantFromUnixTime(uint32(scale), seconds, nanoseconds)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUTCUnixSeconds returns the instant in target of a UTC count of
// Unix seconds, with the leap seconds applied. A time before 1960 is refused
// for every scale but UTC and GLONASST.
func InstantFromUTCUnixSeconds(target TimeScale, count int64) (ClockEpoch, error) {
	v, err := native.InstantFromUTCUnixSeconds(uint32(target), count)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUTCUnixMicroseconds returns the instant in target of a UTC count of
// Unix microseconds, with the leap seconds applied. A time before 1960 is refused
// for every scale but UTC and GLONASST.
func InstantFromUTCUnixMicroseconds(target TimeScale, count int64) (ClockEpoch, error) {
	v, err := native.InstantFromUTCUnixMicroseconds(uint32(target), count)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUTCUnixNanoseconds returns the instant in target of a UTC count of
// Unix nanoseconds, given as the two words of a signed 128-bit count, with the
// leap seconds applied.
func InstantFromUTCUnixNanoseconds(target TimeScale, high int64, low uint64) (ClockEpoch, error) {
	v, err := native.InstantFromUTCUnixNanoseconds(uint32(target), high, low)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromUTCUnixTime returns the instant in target of UTC Unix seconds and
// nanoseconds, with the leap seconds applied. The nanoseconds count forward from
// seconds, also before 1970.
func InstantFromUTCUnixTime(target TimeScale, seconds int64, nanoseconds uint32) (ClockEpoch, error) {
	v, err := native.InstantFromUTCUnixTime(uint32(target), seconds, nanoseconds)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromCalendar returns the instant of calendar fields. The second is read
// as its shortest decimal. A second of 60 is accepted only where UTC or GLONASST
// inserted one.
func InstantFromCalendar(value CalendarDateTime) (ClockEpoch, error) {
	v, err := native.InstantFromCalendar(native.CalendarDateTime{
		Scale: uint32(value.Scale), Year: value.Year, Month: value.Month, Day: value.Day,
		Hour: value.Hour, Minute: value.Minute, Second: value.Second,
	})
	return publicClockEpoch(v), publicError(err)
}

// InstantFromDayOfYear returns the instant of a year and a one-based fractional
// day of the year, as a TLE epoch states them in UTC. The day is read as its
// shortest decimal.
func InstantFromDayOfYear(scale TimeScale, year int32, dayOfYear float64) (ClockEpoch, error) {
	v, err := native.InstantFromDayOfYear(uint32(scale), year, dayOfYear)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromJulianDate returns the instant of a two-part Julian date. Whole days
// are carried exactly. A UTC or GLONASST pair that stores a :60 label, as SP3 and
// RINEX clock epochs do, is kept as it is; pass a pair that is a date and no such
// label through NormalizeJulianDate first.
func InstantFromJulianDate(scale TimeScale, date JulianDate) (ClockEpoch, error) {
	v, err := native.InstantFromJulianDateSplit(uint32(scale), nativeJulianDate(date))
	return publicClockEpoch(v), publicError(err)
}

// InstantFromModifiedJulianDate returns the instant of a two-part Modified Julian
// Date with whole days carried. A negative fraction is a date here, never a :60
// label; InstantFromModifiedJulianDateSplit keeps the pair as it is.
func InstantFromModifiedJulianDate(scale TimeScale, mjdWhole, fraction float64) (ClockEpoch, error) {
	v, err := native.InstantFromNormalizedMJDSplit(uint32(scale), mjdWhole, fraction)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromGNSSWeekTow returns the instant of a GNSS week and seconds of week.
// The scale is value.System: GPST, GST, QZSST or BDT. The Galileo week is the
// continuous RINEX week.
func InstantFromGNSSWeekTow(value GNSSWeekTow) (ClockEpoch, error) {
	v, err := native.InstantFromGNSSWeekTOW(native.NativeGnssWeekTow{System: uint32(value.System), Week: value.Week, TOWSeconds: value.TOWSeconds})
	return publicClockEpoch(v), publicError(err)
}

// InstantFromJ2000Seconds returns the instant of seconds since J2000, from the
// exact binary value of seconds.
func InstantFromJ2000Seconds(scale TimeScale, seconds float64) (ClockEpoch, error) {
	v, err := native.InstantFromJ2000Seconds(uint32(scale), seconds)
	return publicClockEpoch(v), publicError(err)
}

// InstantFromWholeJ2000Seconds returns the instant of a whole count of seconds
// since J2000.
func InstantFromWholeJ2000Seconds(scale TimeScale, seconds int64) (ClockEpoch, error) {
	v, err := native.InstantFromWholeJ2000Seconds(uint32(scale), seconds)
	return publicClockEpoch(v), publicError(err)
}

// UnixSeconds returns the whole Unix seconds of the instant in its own scale.
// A remainder is refused with the kind "not_whole_unit" and a :60 label with
// "invalid_leap_second".
func (e ClockEpoch) UnixSeconds() (int64, error) {
	v, err := native.InstantToUnixSeconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// RoundedUnixSeconds returns the rounded Unix seconds of the instant
// in its own scale.
func (e ClockEpoch) RoundedUnixSeconds(rounding TimeRounding, leapSecond LeapSecondHandling) (int64, error) {
	v, err := native.InstantToRoundedUnixSeconds(nativeClockEpoch(e), uint32(rounding), uint32(leapSecond))
	return v, publicError(err)
}

// UnixMicroseconds returns the whole Unix microseconds of the instant in its own scale.
// A remainder is refused with the kind "not_whole_unit" and a :60 label with
// "invalid_leap_second".
func (e ClockEpoch) UnixMicroseconds() (int64, error) {
	v, err := native.InstantToUnixMicroseconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// RoundedUnixMicroseconds returns the rounded Unix microseconds of the instant
// in its own scale.
func (e ClockEpoch) RoundedUnixMicroseconds(rounding TimeRounding, leapSecond LeapSecondHandling) (int64, error) {
	v, err := native.InstantToRoundedUnixMicroseconds(nativeClockEpoch(e), uint32(rounding), uint32(leapSecond))
	return v, publicError(err)
}

// UnixNanoseconds returns the whole Unix nanoseconds of the instant
// in its own scale, as the two words of a signed 128-bit count.
func (e ClockEpoch) UnixNanoseconds() (high int64, low uint64, err error) {
	high, low, err = native.InstantToUnixNanoseconds(nativeClockEpoch(e))
	return high, low, publicError(err)
}

// UTCUnixSeconds returns the whole Unix seconds of the instant as UTC, with the leap
// seconds applied.
// A remainder is refused with the kind "not_whole_unit" and a :60 label with
// "invalid_leap_second".
func (e ClockEpoch) UTCUnixSeconds() (int64, error) {
	v, err := native.InstantToUTCUnixSeconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// RoundedUTCUnixSeconds returns the rounded Unix seconds of the instant
// as UTC, with the leap
// seconds applied.
func (e ClockEpoch) RoundedUTCUnixSeconds(rounding TimeRounding, leapSecond LeapSecondHandling) (int64, error) {
	v, err := native.InstantToRoundedUTCUnixSeconds(nativeClockEpoch(e), uint32(rounding), uint32(leapSecond))
	return v, publicError(err)
}

// UTCUnixMicroseconds returns the whole Unix microseconds of the instant as UTC, with the leap
// seconds applied.
// A remainder is refused with the kind "not_whole_unit" and a :60 label with
// "invalid_leap_second".
func (e ClockEpoch) UTCUnixMicroseconds() (int64, error) {
	v, err := native.InstantToUTCUnixMicroseconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// RoundedUTCUnixMicroseconds returns the rounded Unix microseconds of the instant
// as UTC, with the leap
// seconds applied.
func (e ClockEpoch) RoundedUTCUnixMicroseconds(rounding TimeRounding, leapSecond LeapSecondHandling) (int64, error) {
	v, err := native.InstantToRoundedUTCUnixMicroseconds(nativeClockEpoch(e), uint32(rounding), uint32(leapSecond))
	return v, publicError(err)
}

// UTCUnixNanoseconds returns the whole Unix nanoseconds of the instant
// as UTC, with the leap
// seconds applied, as the two words of a signed 128-bit count.
func (e ClockEpoch) UTCUnixNanoseconds() (high int64, low uint64, err error) {
	high, low, err = native.InstantToUTCUnixNanoseconds(nativeClockEpoch(e))
	return high, low, publicError(err)
}

// RoundedWholeJ2000Seconds returns the rounded whole seconds since J2000 of the
// instant in its own scale.
func (e ClockEpoch) RoundedWholeJ2000Seconds(rounding TimeRounding, leapSecond LeapSecondHandling) (int64, error) {
	v, err := native.InstantToRoundedWholeJ2000Seconds(nativeClockEpoch(e), uint32(rounding), uint32(leapSecond))
	return v, publicError(err)
}

// WholeJ2000Seconds returns the whole seconds since J2000 of the instant in its
// own scale. A fraction is refused with the kind "not_whole_unit".
func (e ClockEpoch) WholeJ2000Seconds() (int64, error) {
	v, err := native.InstantToWholeJ2000Seconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// J2000Seconds returns the seconds since J2000 of the instant in its own scale,
// rounded once to the nearest float64. A :60 label is refused.
func (e ClockEpoch) J2000Seconds() (float64, error) {
	v, err := native.InstantToJ2000Seconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// JulianDate returns the two-part Julian date of the instant in its own scale,
// with the fraction in [0, 1). A :60 label is refused, because it has no
// continuous date.
func (e ClockEpoch) JulianDate() (JulianDate, error) {
	v, err := native.InstantToJulianDateSplit(nativeClockEpoch(e))
	return publicJulianDate(v), publicError(err)
}

// ModifiedJulianDate returns the two-part Modified Julian Date of the instant in
// its own scale, with an integer whole part and the fraction in [0, 1). A :60
// label is refused.
func (e ClockEpoch) ModifiedJulianDate() (ModifiedJulianDateSplit, error) {
	v, err := native.InstantToNormalizedMJDSplit(nativeClockEpoch(e))
	return publicMJDSplit(v), publicError(err)
}

// GNSSWeekTow returns the GNSS week and seconds of week of an instant in GPST,
// GST, QZSST or BDT. Another scale is refused with the kind "unsupported_scale".
func (e ClockEpoch) GNSSWeekTow() (GNSSWeekTow, error) {
	v, err := native.InstantToGNSSWeekTOW(nativeClockEpoch(e))
	return GNSSWeekTow{System: TimeScale(v.System), Week: v.Week, TOWSeconds: v.TOWSeconds}, publicError(err)
}

// DayOfYear returns the year and the one-based fractional day of the year of the
// instant in its own scale.
func (e ClockEpoch) DayOfYear() (year int32, dayOfYear float64, err error) {
	year, dayOfYear, err = native.InstantToDayOfYear(nativeClockEpoch(e))
	return year, dayOfYear, publicError(err)
}

// Calendar returns the calendar fields of the instant in its own scale. A stored
// :60 label comes back as second 60.
func (e ClockEpoch) Calendar() (CalendarDateTime, error) {
	v, err := native.InstantToCalendar(nativeClockEpoch(e))
	return CalendarDateTime{
		Scale: TimeScale(v.Scale), Year: v.Year, Month: v.Month, Day: v.Day,
		Hour: v.Hour, Minute: v.Minute, Second: v.Second,
	}, publicError(err)
}

// NormalizeJulianDate carries the whole days of a two-part Julian date exactly,
// so that the fraction lies in [0, 1). Do not pass a stored :60 label.
func NormalizeJulianDate(date JulianDate) (JulianDate, error) {
	v, err := native.NormalizeJulianDateSplit(nativeJulianDate(date))
	return publicJulianDate(v), publicError(err)
}

// J2000SecondsToJulianDate returns the two-part Julian date of seconds since
// J2000: the midnight that opens the day and the nearest fraction of the day.
func J2000SecondsToJulianDate(seconds float64) (JulianDate, error) {
	v, err := native.J2000SecondsToJulianDateSplit(seconds)
	return publicJulianDate(v), publicError(err)
}

// NormalizeModifiedJulianDate carries the whole days of a two-part Modified
// Julian Date exactly, so that the whole part is an integer and the fraction lies
// in [0, 1).
func NormalizeModifiedJulianDate(scale TimeScale, mjdWhole, fraction float64) (ModifiedJulianDateSplit, error) {
	v, err := native.NormalizeMJDSplit(uint32(scale), mjdWhole, fraction)
	return publicMJDSplit(v), publicError(err)
}

// JulianDateToModified returns the two-part Modified Julian Date of a two-part
// Julian date.
func JulianDateToModified(scale TimeScale, date JulianDate) (ModifiedJulianDateSplit, error) {
	v, err := native.MJDSplitFromJulianDateSplit(uint32(scale), nativeJulianDate(date))
	return publicMJDSplit(v), publicError(err)
}

// JulianDate returns the two-part Julian date of a Modified Julian Date.
func (m ModifiedJulianDateSplit) JulianDate() (JulianDate, error) {
	v, err := native.JulianDateSplitFromMJDSplit(nativeMJDSplit(m))
	return publicJulianDate(v), publicError(err)
}

// TimeScalesFromTime returns the time scales of a Go time. A time before 1960, or
// in a label that UTC skipped in 1961 or 1968, is refused with a
// TimeCoverageError.
func TimeScalesFromTime(value time.Time) (TimeScales, error) {
	v, err := native.TimeScalesFromUTCUnixTime(value.Unix(), uint32(value.Nanosecond()))
	return publicTimeScales(v), publicError(err)
}

// TimeScalesFromUTCUnixSeconds returns the time scales of a UTC count of Unix
// seconds, with the refusals of TimeScalesFromTime.
func TimeScalesFromUTCUnixSeconds(count int64) (TimeScales, error) {
	v, err := native.TimeScalesFromUTCUnixSeconds(count)
	return publicTimeScales(v), publicError(err)
}

// TimeScalesFromUTCUnixMicroseconds returns the time scales of a UTC count of Unix
// microseconds, with the refusals of TimeScalesFromTime.
func TimeScalesFromUTCUnixMicroseconds(count int64) (TimeScales, error) {
	v, err := native.TimeScalesFromUTCUnixMicroseconds(count)
	return publicTimeScales(v), publicError(err)
}
