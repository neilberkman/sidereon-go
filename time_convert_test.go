//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"math/rand"
	"testing"
	"time"
)

func mustInstant(t *testing.T) func(ClockEpoch, error) ClockEpoch {
	return func(value ClockEpoch, err error) ClockEpoch {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func wantConversionKind(t *testing.T, err error, kind string) {
	t.Helper()
	var refused *TimeConversionError
	if !errors.As(err, &refused) || refused.Family != EngineErrorFamilyTimeConversion || refused.Kind != kind {
		t.Fatalf("error = %v, want a TimeConversionError of kind %q", err, kind)
	}
}

func TestInstantFromTimeKeepsEveryNanosecond(t *testing.T) {
	random := rand.New(rand.NewSource(480))
	for i := 0; i < 2000; i++ {
		value := time.Unix(random.Int63n(6_000_000_000)-1_000_000_000, random.Int63n(1_000_000_000)).UTC()
		instant, err := InstantFromTime(value, UTC)
		if err != nil {
			t.Fatal(err)
		}
		high, low, err := instant.UnixNanoseconds()
		if err != nil || high != value.UnixNano()>>63 || int64(low) != value.UnixNano() {
			t.Fatalf("%v: (%d, %d), %v; want %d", value, high, low, err, value.UnixNano())
		}
		micro, err := instant.RoundedUnixMicroseconds(TimeRoundingFloor, LeapSecondRefuse)
		if err != nil || micro != value.UnixMicro() {
			t.Fatalf("%v: %d, %v; want %d", value, micro, err, value.UnixMicro())
		}
		if got, err := metadataUnixMicroseconds(value); err != nil || got != value.UnixMicro() {
			t.Fatalf("%v: %d, %v; want %d", value, got, err, value.UnixMicro())
		}
		seconds, err := instant.RoundedUTCUnixSeconds(TimeRoundingFloor, LeapSecondRefuse)
		if err != nil || seconds != value.Unix() {
			t.Fatalf("%v: %d, %v; want %d", value, seconds, err, value.Unix())
		}
	}
}

func TestInstantUnixRoutesAgree(t *testing.T) {
	must := mustInstant(t)
	value := time.Date(2020, 6, 25, 12, 30, 15, 0, time.UTC)
	seconds := value.Unix()
	want := must(InstantFromUnixSeconds(UTC, seconds))
	for name, got := range map[string]ClockEpoch{
		"microseconds":     must(InstantFromUnixMicroseconds(UTC, value.UnixMicro())),
		"nanoseconds":      must(InstantFromUnixNanoseconds(UTC, 0, uint64(value.UnixNano()))),
		"time":             must(InstantFromUnixTime(UTC, seconds, 0)),
		"UTC seconds":      must(InstantFromUTCUnixSeconds(UTC, seconds)),
		"UTC microseconds": must(InstantFromUTCUnixMicroseconds(UTC, value.UnixMicro())),
		"UTC nanoseconds":  must(InstantFromUTCUnixNanoseconds(UTC, 0, uint64(value.UnixNano()))),
		"UTC time":         must(InstantFromUTCUnixTime(UTC, seconds, 0)),
		"calendar":         must(InstantFromCalendar(CalendarDateTime{Scale: UTC, Year: 2020, Month: 6, Day: 25, Hour: 12, Minute: 30, Second: 15})),
	} {
		if got, err := got.UnixSeconds(); err != nil || got != seconds {
			t.Fatalf("%s: %d, %v; want %d", name, got, err, seconds)
		}
	}

	// GPST is 18 s ahead of UTC on this day.
	gps := must(InstantFromUTCUnixSeconds(GPST, seconds))
	if got, err := gps.UnixSeconds(); err != nil || got != seconds+18 {
		t.Fatalf("GPST label = %d, %v", got, err)
	}
	if got, err := gps.UTCUnixSeconds(); err != nil || got != seconds {
		t.Fatalf("UTC count = %d, %v", got, err)
	}
	if got, err := gps.UTCUnixMicroseconds(); err != nil || got != value.UnixMicro() {
		t.Fatalf("UTC microseconds = %d, %v", got, err)
	}
	if high, low, err := gps.UTCUnixNanoseconds(); err != nil || high != 0 || low != uint64(value.UnixNano()) {
		t.Fatalf("UTC nanoseconds = (%d, %d), %v", high, low, err)
	}
	if got, err := gps.UnixMicroseconds(); err != nil || got != value.UnixMicro()+18_000_000 {
		t.Fatalf("GPST microseconds = %d, %v", got, err)
	}
	if got, err := want.RoundedUTCUnixMicroseconds(TimeRoundingNearest, LeapSecondRefuse); err != nil || got != value.UnixMicro() {
		t.Fatalf("rounded UTC microseconds = %d, %v", got, err)
	}

	week, err := gps.GNSSWeekTow()
	if err != nil || week != (GNSSWeekTow{System: GPST, Week: 2111, TOWSeconds: 390633}) {
		t.Fatalf("week = %+v, %v", week, err)
	}
	if got, err := must(InstantFromGNSSWeekTow(week)).UTCUnixSeconds(); err != nil || got != seconds {
		t.Fatalf("from week = %d, %v", got, err)
	}
	_, err = want.GNSSWeekTow()
	wantConversionKind(t, err, "unsupported_scale")
}

func TestLeapSecondLabel(t *testing.T) {
	label := CalendarDateTime{Scale: UTC, Year: 2016, Month: 12, Day: 31, Hour: 23, Minute: 59, Second: 60.25}
	instant := mustInstant(t)(InstantFromCalendar(label))
	if got, err := instant.Calendar(); err != nil || got != label {
		t.Fatalf("calendar = %+v, %v", got, err)
	}
	if got, err := instant.RoundedUnixMicroseconds(TimeRoundingNearest, LeapSecondFollowingSecond); err != nil || got != 1483228800250000 {
		t.Fatalf("following second = %d, %v", got, err)
	}
	if got, err := instant.RoundedUnixSeconds(TimeRoundingFloor, LeapSecondFollowingSecond); err != nil || got != 1483228800 {
		t.Fatalf("following second = %d, %v", got, err)
	}
	if got, err := instant.RoundedWholeJ2000Seconds(TimeRoundingFloor, LeapSecondFollowingSecond); err != nil || got != 536500800 {
		t.Fatalf("whole J2000 = %d, %v", got, err)
	}
	_, err := instant.RoundedUnixMicroseconds(TimeRoundingNearest, LeapSecondRefuse)
	wantConversionKind(t, err, "invalid_leap_second")
	_, err = instant.J2000Seconds()
	wantConversionKind(t, err, "invalid_leap_second")
	_, err = instant.JulianDate()
	wantConversionKind(t, err, "invalid_leap_second")

	label.Year = 2017
	_, err = InstantFromCalendar(label)
	wantConversionKind(t, err, "invalid_leap_second")
}

func TestJ2000AndJulianDateConversions(t *testing.T) {
	must := mustInstant(t)
	instant := must(InstantFromJ2000Seconds(TT, 43200.5))
	if got, err := instant.J2000Seconds(); err != nil || got != 43200.5 {
		t.Fatalf("J2000 seconds = %v, %v", got, err)
	}
	_, err := instant.WholeJ2000Seconds()
	wantConversionKind(t, err, "not_whole_unit")
	if got, err := must(InstantFromWholeJ2000Seconds(TT, 43200)).WholeJ2000Seconds(); err != nil || got != 43200 {
		t.Fatalf("whole J2000 seconds = %d, %v", got, err)
	}
	midnight := JulianDate{Whole: 2451545.5}
	for name, date := range map[string]func() (JulianDate, error){
		"normalize": func() (JulianDate, error) { return NormalizeJulianDate(JulianDate{Whole: 2451544.5, Fraction: 1}) },
		"J2000":     func() (JulianDate, error) { return J2000SecondsToJulianDate(43200) },
		"instant": func() (JulianDate, error) {
			// The instant keeps its noon anchor.
			date, err := must(InstantFromWholeJ2000Seconds(TT, 43200)).JulianDate()
			if err != nil || date != (JulianDate{Whole: 2451545, Fraction: 0.5}) {
				t.Fatalf("instant: %+v, %v", date, err)
			}
			mjd, err := JulianDateToModified(TT, date)
			if err != nil {
				return JulianDate{}, err
			}
			return mjd.JulianDate()
		},
		"split": func() (JulianDate, error) { return must(InstantFromJulianDate(TT, midnight)).JulianDate() },
		"MJD":   func() (JulianDate, error) { return must(InstantFromModifiedJulianDate(TT, 51546, -1)).JulianDate() },
		"MJD split": func() (JulianDate, error) {
			return ModifiedJulianDateSplit{Scale: TT, MJDWhole: 51545}.JulianDate()
		},
	} {
		if got, err := date(); err != nil || got != midnight {
			t.Fatalf("%s: %+v, %v", name, got, err)
		}
	}
	mjd := ModifiedJulianDateSplit{Scale: TT, MJDWhole: 51545}
	for name, date := range map[string]func() (ModifiedJulianDateSplit, error){
		"normalize": func() (ModifiedJulianDateSplit, error) { return NormalizeModifiedJulianDate(TT, 51544, 1) },
		"julian":    func() (ModifiedJulianDateSplit, error) { return JulianDateToModified(TT, midnight) },
		"instant": func() (ModifiedJulianDateSplit, error) {
			return must(InstantFromJulianDate(TT, midnight)).ModifiedJulianDate()
		},
	} {
		if got, err := date(); err != nil || got != mjd {
			t.Fatalf("%s: %+v, %v", name, got, err)
		}
	}
	year, day, err := must(InstantFromDayOfYear(UTC, 2020, 177.5)).DayOfYear()
	if err != nil || year != 2020 || day != 177.5 {
		t.Fatalf("day of year = %d %v, %v", year, day, err)
	}
	_, err = InstantFromJ2000Seconds(TT, math.NaN())
	wantConversionKind(t, err, "not_finite")
	_, err = InstantFromTime(time.Date(1959, 1, 1, 0, 0, 0, 0, time.UTC), TAI)
	wantConversionKind(t, err, "before_leap_second_table")
}

func TestTimeScalesFromTimeMatchesCivil(t *testing.T) {
	value := time.Date(2020, 6, 25, 12, 30, 15, 0, time.FixedZone("", 3600))
	want, err := TimeScalesFromUTC(CivilDateTime{Year: 2020, Month: 6, Day: 25, Hour: 11, Minute: 30, Second: 15})
	if err != nil {
		t.Fatal(err)
	}
	for name, scales := range map[string]func() (TimeScales, error){
		"time":         func() (TimeScales, error) { return TimeScalesFromTime(value) },
		"seconds":      func() (TimeScales, error) { return TimeScalesFromUTCUnixSeconds(value.Unix()) },
		"microseconds": func() (TimeScales, error) { return TimeScalesFromUTCUnixMicroseconds(value.UnixMicro()) },
	} {
		if got, err := scales(); err != nil || got != want {
			t.Fatalf("%s: %+v, %v; want %+v", name, got, err, want)
		}
	}
	_, err = TimeScalesFromTime(time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC))
	var coverage *TimeCoverageError
	if !errors.As(err, &coverage) {
		t.Fatalf("1950: %v, want a TimeCoverageError", err)
	}
}
