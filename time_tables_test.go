//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"
)

var (
	timeStart   = time.Unix(1_530_662_400, 0).UTC() // 2018-07-04
	timeLate    = time.Unix(2_524_608_000, 0).UTC() // after the UT1 table
	timeOfC04   = time.Unix(1_795_003_200, 0).UTC() // 2026-11-18T12:00:00Z
	civilStart  = CivilDateTime{Year: 2018, Month: 7, Day: 4}
	civilOfC04  = CivilDateTime{Year: 2026, Month: 11, Day: 18, Hour: 12}
	halfSeconds = []UT1Entry{{58300, 0.5}, {58301, 0.5}, {58302, 0.5}, {58303, 0.5}, {58304, 0.5}, {58305, 0.5}, {58306, 0.5}}
)

func eopFixture(t *testing.T, name string, format EOPFileFormat) *EOPFile {
	t.Helper()
	return orbitalResource[*EOPFile](t)(ParseEOPFile(readSpaceFixture(t, "eop/"+name), format))
}

func c04File(t *testing.T) *EOPFile {
	t.Helper()
	return eopFixture(t, "eopc04_20_excerpt.txt", EOPFileFormatEOP20C04)
}

func TestBuiltInTimeTablesGiveTheSameTimeScales(t *testing.T) {
	tables := orbitalResource[*TimeTables](t)(NewTimeTables(nil, nil))
	want := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeStart))
	instant := orbitalResult[ClockEpoch](t)(InstantFromUTCUnixSeconds(UTC, timeStart.Unix()))
	for name, call := range map[string]func(*TimeTables) (TimeScales, UT1DegradeReason, error){
		"civil": func(own *TimeTables) (TimeScales, UT1DegradeReason, error) {
			return TimeScalesFromScaleWithTables(UTC, civilStart, own, false)
		},
		"instant": func(own *TimeTables) (TimeScales, UT1DegradeReason, error) {
			return TimeScalesFromInstantWithTables(instant, own, false)
		},
		"time": func(own *TimeTables) (TimeScales, UT1DegradeReason, error) {
			return TimeScalesFromTimeWithTables(timeStart, own, false)
		},
	} {
		for _, own := range []*TimeTables{nil, tables} {
			if got, reason, err := call(own); err != nil || reason != UT1NotDegraded || got != want {
				t.Errorf("%s: %+v, %v, %v, want %+v", name, got, reason, err, want)
			}
		}
	}
	info := orbitalResult[LeapSecondTableMetadata](t)(tables.LeapSecondInfo())
	leaps := orbitalResult[[]LeapSecondEntry](t)(tables.LeapSeconds())
	if last := leaps[len(leaps)-1]; last != (LeapSecondEntry{57754, 37}) || info.LastMJD != 57754 || info.Entries != len(leaps) || info.SourceLen == 0 {
		t.Errorf("leap seconds %+v, last %+v", info, last)
	}
	coverage := orbitalResult[UT1CoverageMetadata](t)(tables.UT1Coverage())
	ut1 := orbitalResult[[]UT1Entry](t)(tables.UT1Entries())
	if len(ut1) != coverage.Entries || ut1[0].MJDUTC != coverage.FirstMJD || ut1[len(ut1)-1].MJDUTC != coverage.LastMJD {
		t.Errorf("coverage %+v of %d entries", coverage, len(ut1))
	}
}

func TestOwnTimeTablesReplaceTheBuiltInOnes(t *testing.T) {
	tables := orbitalResource[*TimeTables](t)(NewTimeTables(nil, halfSeconds))
	want := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeStart))
	got, _, err := TimeScalesFromTimeWithTables(timeStart, tables, false)
	if err != nil {
		t.Fatal(err)
	}
	if ut1 := 69.184 - (got.TTFraction-got.UT1Fraction)*86400; got.JDTT != want.JDTT || math.Abs(ut1-0.5) > 1e-6 {
		t.Errorf("TT %v, UT1-UTC %v", got.JDTT, ut1)
	}
	coverage := orbitalResult[UT1CoverageMetadata](t)(tables.UT1Coverage())
	if coverage.FirstMJD != 58300 || coverage.LastMJD != 58306 || coverage.Entries != 7 || coverage.SourceLen != 0 {
		t.Errorf("coverage %+v", coverage)
	}
	if entries := orbitalResult[[]UT1Entry](t)(tables.UT1Entries()); !reflect.DeepEqual(entries, halfSeconds) {
		t.Errorf("entries %+v", entries)
	}
	ut1Modes(t, "own table", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		_, reason, err := TimeScalesFromTimeWithTables(timeStart.Add(1_000_000*time.Second), tables, permissive)
		return reason, err
	})
	reversed := slices.Clone(halfSeconds)
	slices.Reverse(reversed)
	for name, call := range map[string]func() (*TimeTables, error){
		"reversed":         func() (*TimeTables, error) { return NewTimeTables(nil, reversed) },
		"empty UT1":        func() (*TimeTables, error) { return NewTimeTables(nil, []UT1Entry{}) },
		"empty leaps":      func() (*TimeTables, error) { return NewTimeTables([]LeapSecondEntry{}, nil) },
		"value not finite": func() (*TimeTables, error) { return NewTimeTables(nil, []UT1Entry{{58300, math.NaN()}, {58301, 0}}) },
	} {
		if made, err := call(); err == nil || made != nil {
			t.Errorf("%s: %v, %v", name, made, err)
		}
	}
	if err := tables.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := TimeScalesFromTimeWithTables(timeStart, tables, false); err == nil {
		t.Error("closed tables accepted")
	}
}

func TestTimeTablesOfAnEarthOrientationFile(t *testing.T) {
	file := c04File(t)
	tables := orbitalResource[*TimeTables](t)(file.TimeTables(nil, nil))
	want := orbitalResult[TimeScales](t)(TimeScalesFromScaleWithEOP(UTC, civilOfC04, file, nil, nil))
	instant := orbitalResult[ClockEpoch](t)(InstantFromUTCUnixSeconds(UTC, timeOfC04.Unix()))
	civil, _, err := TimeScalesFromScaleWithTables(UTC, civilOfC04, tables, false)
	ofInstant, _, err2 := TimeScalesFromInstantWithTables(instant, tables, false)
	ofTime, _, err3 := TimeScalesFromTimeWithTables(timeOfC04, tables, false)
	if err := errors.Join(err, err2, err3); err != nil {
		t.Fatal(err)
	}
	if civil != want || ofInstant != want || ofTime != want {
		t.Errorf("civil %+v, instant %+v, time %+v, want %+v", civil, ofInstant, ofTime, want)
	}
	if _, _, err := TimeScalesFromScaleWithTables(TimeScale(999), civilOfC04, tables, false); err == nil {
		t.Error("unknown time scale accepted")
	}
	if _, err := file.TimeTables(file, nil); err == nil {
		t.Error("a file without leap seconds accepted for them")
	}
}

func TestCoordinateTimes(t *testing.T) {
	scales := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeStart))
	times := orbitalResult[CoordinateTimes](t)(scales.CoordinateTimes())
	if tcg, tcb := (times.TCGFraction-scales.TTFraction)*86400, (times.TCBFraction-scales.TDBFraction)*86400; math.Abs(tcg-0.9128) > 1e-3 || math.Abs(tcb-20.31) > 1e-2 {
		t.Errorf("TCG-TT %v s, TCB-TDB %v s", tcg, tcb)
	}
	for name, pair := range map[string][2]func(float64) (float64, error){
		"TCG": {TCGFromTTJulianDate, TTFromTCGJulianDate},
		"TCB": {TCBFromTDBJulianDate, TDBFromTCBJulianDate},
	} {
		coordinate := orbitalResult[float64](t)(pair[0](scales.JDTT))
		back := orbitalResult[float64](t)(pair[1](coordinate))
		if coordinate <= scales.JDTT || math.Abs(back-scales.JDTT) > 1e-9 {
			t.Errorf("%s: %v and back %v from %v", name, coordinate, back, scales.JDTT)
		}
		for _, call := range pair {
			if _, err := call(math.NaN()); err == nil {
				t.Errorf("%s: a date that is not a number accepted", name)
			}
		}
	}
}

func TestComputationWithUT1Validity(t *testing.T) {
	late, reason, err := TimeScalesFromTimeWithTables(timeLate, nil, true)
	if err != nil || reason != UT1DegradedAfterCoverage {
		t.Fatalf("%v, %v", reason, err)
	}
	if _, err := GCRSToITRSMatrix(late); err == nil {
		t.Error("scales without UT1 accepted")
	}
	calls := 0
	ut1Modes(t, "matrix", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		return WithUT1Validity(late, permissive, func(scales TimeScales) error {
			calls++
			_, err := GCRSToITRSMatrix(scales)
			return err
		})
	})
	if calls != 1 {
		t.Errorf("%d calls", calls)
	}
	own := errors.New("own error")
	if _, err := WithUT1Validity(late, true, func(TimeScales) error { return own }); !errors.Is(err, own) {
		t.Errorf("error %v", err)
	}
	func() {
		defer func() {
			if value := recover(); value != "own panic" {
				t.Errorf("panic %v", value)
			}
		}()
		_, _ = WithUT1Validity(late, true, func(TimeScales) error { panic("own panic") })
	}()
	if _, err := WithUT1Validity(late, true, nil); err == nil {
		t.Error("no function accepted")
	}
}

func TestLabelStatesTime(t *testing.T) {
	const label = 583_935_198.0
	terrestrial := TT
	for _, row := range []struct {
		time  float64
		scale *TimeScale
		want  bool
	}{
		{label, nil, true},
		{label + 5, nil, false},
		{label + 51.184, &terrestrial, true},
		{label + 52.184, &terrestrial, false},
		{label + 51.18405, &terrestrial, true},
		{label + 51.1845, &terrestrial, false},
	} {
		if got := orbitalResult[bool](t)(LabelStatesTime(label, row.time, row.scale)); got != row.want {
			t.Errorf("%v in %v: %v", row.time-label, row.scale, got)
		}
	}
}
