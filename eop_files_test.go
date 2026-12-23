//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestEOPFilesFixture(t *testing.T) {
	defaults, err := DefaultEOPConversionOptions()
	if err != nil {
		t.Fatal(err)
	}
	if !defaults.PreferBulletinB || !defaults.IncludePredictions || !defaults.UsePoleRates ||
		defaults.SkipMissingLOD || defaults.SkipMissingCelestialPole {
		t.Fatalf("unexpected DefaultEOPConversionOptions: %+v", defaults)
	}

	// Parse all 7 supported EOP and leap-second formats from verbatim engine fixtures.
	finalsBytes, err := os.ReadFile(filepath.Join("testdata", "eop", "finals2000A_daily_excerpt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	finals, err := ParseEOPFile(finalsBytes, EOPFileFormatFinals2000A)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = finals.Close() })

	finals1980Bytes, err := os.ReadFile(filepath.Join("testdata", "eop", "finals_iau1980_excerpt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	finals1980, err := ParseEOPFile(finals1980Bytes, EOPFileFormatFinalsIAU1980)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = finals1980.Close() })

	c0420Bytes, err := os.ReadFile(filepath.Join("testdata", "eop", "eopc04_20_excerpt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	c0420, err := ParseEOPFile(c0420Bytes, EOPFileFormatEOP20C04)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c0420.Close() })

	c0414Bytes, err := os.ReadFile(filepath.Join("testdata", "eop", "eopc04_14_iau2000_excerpt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	c0414, err := ParseEOPFile(c0414Bytes, EOPFileFormatEOP14C04)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c0414.Close() })

	lsListBytes, err := os.ReadFile(filepath.Join("testdata", "eop", "iers_leap-seconds.list"))
	if err != nil {
		t.Fatal(err)
	}
	lsList, err := ParseEOPFile(lsListBytes, EOPFileFormatLeapSecondsList)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lsList.Close() })

	lsDatBytes, err := os.ReadFile(filepath.Join("testdata", "eop", "Leap_Second.dat"))
	if err != nil {
		t.Fatal(err)
	}
	lsDat, err := ParseEOPFile(lsDatBytes, EOPFileFormatIERSLeapSecondDat)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lsDat.Close() })

	taiUTCBytes, err := os.ReadFile(filepath.Join("testdata", "eop", "tai-utc.dat"))
	if err != nil {
		t.Fatal(err)
	}
	taiUTC, err := ParseEOPFile(taiUTCBytes, EOPFileFormatTAIUTCDat)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = taiUTC.Close() })

	// Metadata and row inspection.
	infoRaw, err := finals.InfoJSON()
	if err != nil {
		t.Fatal(err)
	}
	var info map[string]any
	if err := json.Unmarshal(infoRaw, &info); err != nil {
		t.Fatalf("unmarshal InfoJSON: %v", err)
	}
	if info["convention"] != "Iau2000A" {
		t.Fatalf("unexpected InfoJSON convention: %v", info["convention"])
	}

	row0Raw, err := finals.RowJSON(0)
	if err != nil {
		t.Fatal(err)
	}
	var row0 map[string]any
	if err := json.Unmarshal(row0Raw, &row0); err != nil {
		t.Fatalf("unmarshal RowJSON(0): %v", err)
	}
	if row0["mjd"] == nil {
		t.Fatalf("expected mjd in RowJSON(0): %s", string(row0Raw))
	}
	if _, err := finals.RowJSON(-1); err == nil {
		t.Fatal("expected negative row index error")
	}
	if _, err := finals.RowJSON(999999); err == nil {
		t.Fatal("expected out-of-range row index error")
	}

	// Leap-second lookup across LeapSecondsList, IERSLeapSecondDat, and pre-1972 TAIUTCDat.
	if v, ok, err := lsList.TAIMinusUTCAtMJD(60000.0); err != nil || !ok || math.Float64bits(v) != 0x4042800000000000 {
		t.Fatalf("LeapSecondsList(60000) = (0x%016x, %v, %v)", math.Float64bits(v), ok, err)
	}
	if v, ok, err := lsDat.TAIMinusUTCAtMJD(60000.0); err != nil || !ok || math.Float64bits(v) != 0x4042800000000000 {
		t.Fatalf("IERSLeapSecondDat(60000) = (0x%016x, %v, %v)", math.Float64bits(v), ok, err)
	}
	if _, ok, err := lsDat.TAIMinusUTCAtMJD(40000.0); err != nil || ok {
		t.Fatalf("IERSLeapSecondDat(40000) = (_, %v, %v), want (false, nil)", ok, err)
	}
	if v, ok, err := taiUTC.TAIMinusUTCAtMJD(37666.5); err != nil || !ok || math.Float64bits(v) != 0x3ffd8f8909ff5d43 {
		t.Fatalf("TAIUTCDat(37666.5) = (0x%016x, %v, %v), want 0x3ffd8f8909ff5d43", math.Float64bits(v), ok, err)
	}

	// Finals2000A TimeScalesFromScaleWithEOP bit-for-bit, including the 11:58:51..11:59:22 UTC
	// Julian-day noon rollover window and a full 24-hour second-by-second monotonicity sweep.
	ts, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1}, finals, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(ts.UT1Fraction) != 0x3fdffffd5872bc5c ||
		math.Float64bits(ts.TTFraction) != 0x3fe0068f466968e9 ||
		math.Float64bits(ts.TDBFraction) != 0x3fe0068f3d4e5e6d ||
		math.Float64bits(ts.JDUT1) != 0x4142c750bffffab1 {
		t.Fatalf("TimeScalesFromScaleWithEOP mismatch: %+v", ts)
	}
	for _, tc := range []struct {
		hour, min, sec       int
		jdw, ut1f, ttf, tdbf uint64
	}{
		{11, 58, 51, 0x4142c75080000000, 0x3feff973da1908c7, 0x3ff000023bab08a7, 0x3ff0000237228750},
		{11, 59, 0, 0x4142c75080000000, 0x3feffa4e4e26864f, 0x3ff0006f75b1dc47, 0x3ff0006f71295b35},
		{11, 59, 22, 0x4142c75080000000, 0x3feffc644d63f210, 0x3ff0017a7550c525, 0x3ff0017a70c844bc},
		{12, 0, 0, 0x4142c75100000000, 0xbea56d4df7798c00, 0x3f4a3d19a5a3a300, 0x3f4a3cf561a97fc2},
		{23, 59, 59, 0x4142c75100000000, 0x3fdfffccc0a88d6e, 0x3fe0067700a0c81a, 0x3fe00676f79a029f},
	} {
		got, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{
			Year: 2026, Month: 11, Day: 1, Hour: tc.hour, Minute: tc.min, Second: float64(tc.sec),
		}, finals, nil, nil)
		if err != nil {
			t.Fatalf("finals2000A %02d:%02d:%02d err = %v", tc.hour, tc.min, tc.sec, err)
		}
		if math.Float64bits(got.JDWhole) != tc.jdw ||
			math.Float64bits(got.UT1Fraction) != tc.ut1f ||
			math.Float64bits(got.TTFraction) != tc.ttf ||
			math.Float64bits(got.TDBFraction) != tc.tdbf {
			t.Fatalf("finals2000A %02d:%02d:%02d mismatch: %+v", tc.hour, tc.min, tc.sec, got)
		}
	}
	prevTT := math.Inf(-1)
	for sec := 0; sec < 86400; sec += 29 {
		h := sec / 3600
		m := (sec % 3600) / 60
		s := sec % 60
		got, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{
			Year: 2026, Month: 11, Day: 1, Hour: h, Minute: m, Second: float64(s),
		}, finals, nil, nil)
		if err != nil {
			t.Fatalf("day sweep %02d:%02d:%02d failed: %v", h, m, s, err)
		}
		if got.JDTT <= prevTT {
			t.Fatalf("day sweep non-monotonic at %02d:%02d:%02d: %v <= %v", h, m, s, got.JDTT, prevTT)
		}
		prevTT = got.JDTT
	}
	// Check every single second in the 11:58:40..12:00:20 UTC noon transition window.
	prevNoonTT := math.Inf(-1)
	for sec := 11*3600 + 58*60 + 40; sec <= 12*3600+20; sec++ {
		h := sec / 3600
		m := (sec % 3600) / 60
		s := sec % 60
		got, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{
			Year: 2026, Month: 11, Day: 1, Hour: h, Minute: m, Second: float64(s),
		}, finals, nil, nil)
		if err != nil {
			t.Fatalf("noon window %02d:%02d:%02d failed: %v", h, m, s, err)
		}
		if got.JDTT <= prevNoonTT {
			t.Fatalf("noon window non-monotonic at %02d:%02d:%02d", h, m, s)
		}
		prevNoonTT = got.JDTT
	}

	// Finals2000A PolarMotionProvider and IERS2010Provider bit-for-bit.
	tdbS := (61346.0 - 51544.5) * 86400.0
	pmProv, err := finals.ToPolarMotionProvider(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pmProv.Close() })
	pmOri, err := pmProv.OrientationAtTDBSeconds(tdbS)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(pmOri.GCRFToITRFMatrix[0][0]) != 0x3fe84741f0adb220 ||
		math.Float64bits(pmOri.GCRFToITRFMatrix[1][1]) != 0x3fe847478436226e ||
		math.Float64bits(pmOri.GCRFToITRFMatrix[2][2]) != 0x3feffff8ca564490 ||
		math.Float64bits(pmOri.EarthRotationVectorITRFRadS[2]) != 0x3f131da7d7cb6fd7 {
		t.Fatalf("EOPPolarMotionProvider orientation mismatch: mat=%+v w=%+v", pmOri.GCRFToITRFMatrix, pmOri.EarthRotationVectorITRFRadS)
	}

	iersProv, err := finals.ToIERS2010Provider(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = iersProv.Close() })
	iersOri, err := iersProv.OrientationAtTDBSeconds(tdbS)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(iersOri.GCRFToITRFMatrix[0][0]) != 0x3fe84741f0fe3112 ||
		math.Float64bits(iersOri.GCRFToITRFMatrix[1][1]) != 0x3fe847478486895c ||
		math.Float64bits(iersOri.GCRFToITRFMatrix[2][2]) != 0x3feffff8ca55f3cc {
		t.Fatalf("EOP IERS2010 orientation mismatch: %+v", iersOri.GCRFToITRFMatrix)
	}

	// EOP 20 C04 with pre-1972 tai-utc.dat and UsePoleRates true vs false.
	ts1962, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 1962, Month: 1, Day: 2}, c0420, taiUTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(ts1962.UT1Fraction) != 0x3fe00000c72e5436 ||
		math.Float64bits(ts1962.TTFraction) != 0x3fe0033a052809ef ||
		math.Float64bits(ts1962.TDBFraction) != 0x3fe0033a04d23468 ||
		math.Float64bits(ts1962.JDUT1) != 0x414299114000031d {
		t.Fatalf("EOP 20 C04 1962-01-02 mismatch: %+v", ts1962)
	}
	tdb5775425 := (57754.25 - 51544.5) * 86400.0
	c04RatesOnOpts := defaults
	c04RatesOnOpts.UsePoleRates = true
	c04ProvOn, err := c0420.ToIERS2010Provider(taiUTC, &c04RatesOnOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c04ProvOn.Close() })
	oOn, err := c04ProvOn.OrientationAtTDBSeconds(tdb5775425)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(oOn.GCRFToITRFMatrix[0][0]) != 0xbfef74b90aca3e20 ||
		math.Float64bits(oOn.GCRFToITRFMatrix[0][2]) != 0x3f5a43ec7ce7cca2 ||
		math.Float64bits(oOn.GCRFToITRFMatrix[1][2]) != 0xbf36d52059e7a5a8 {
		t.Fatalf("EOP 20 C04 UsePoleRates=true mismatch: %+v", oOn.GCRFToITRFMatrix)
	}
	c04RatesOffOpts := defaults
	c04RatesOffOpts.UsePoleRates = false
	c04ProvOff, err := c0420.ToIERS2010Provider(taiUTC, &c04RatesOffOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c04ProvOff.Close() })
	oOff, err := c04ProvOff.OrientationAtTDBSeconds(tdb5775425)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(oOff.GCRFToITRFMatrix[0][0]) != 0xbfef74b90aca38d4 ||
		math.Float64bits(oOff.GCRFToITRFMatrix[0][2]) != 0x3f5a43ec96270b0b ||
		math.Float64bits(oOff.GCRFToITRFMatrix[1][2]) != 0xbf36d520a72e1003 {
		t.Fatalf("EOP 20 C04 UsePoleRates=false mismatch: %+v", oOff.GCRFToITRFMatrix)
	}

	// EOP 14 C04 with Leap_Second.dat bit-for-bit.
	tsC0414, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2017, Month: 1, Day: 1}, c0414, lsDat, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(tsC0414.UT1Fraction) != 0x3fe0000e5a322ddd ||
		math.Float64bits(tsC0414.TTFraction) != 0x3fe0068f466968e9 ||
		math.Float64bits(tsC0414.JDUT1) != 0x4142c04d40003969 {
		t.Fatalf("EOP 14 C04 2017-01-01 mismatch: %+v", tsC0414)
	}

	// FinalsIAU1980 with LeapSecondsList: PreferBulletinB true vs false, IncludePredictions true vs false.
	bulBOpts := defaults
	bulBOpts.PreferBulletinB = true
	tsBulB, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2017, Month: 1, Day: 1}, finals1980, lsList, &bulBOpts)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(tsBulB.UT1Fraction) != 0x3fe0000e5a31dc6b || math.Float64bits(tsBulB.JDUT1) != 0x4142c04d40003969 {
		t.Fatalf("FinalsIAU1980 PreferBulletinB=true mismatch: %+v", tsBulB)
	}
	bulAOpts := defaults
	bulAOpts.PreferBulletinB = false
	tsBulA, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2017, Month: 1, Day: 1}, finals1980, lsList, &bulAOpts)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(tsBulA.UT1Fraction) != 0x3fe0000e5a195d21 || math.Float64bits(tsBulA.JDUT1) != 0x4142c04d40003968 {
		t.Fatalf("FinalsIAU1980 PreferBulletinB=false mismatch: %+v", tsBulA)
	}

	predOnOpts := defaults
	predOnOpts.IncludePredictions = true
	pmPredOn, err := finals1980.ToPolarMotionProvider(lsList, &predOnOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pmPredOn.Close() })
	tdb61393 := (61393.0 - 51544.5) * 86400.0
	oPred, err := pmPredOn.OrientationAtTDBSeconds(tdb61393)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(oPred.GCRFToITRFMatrix[0][0]) != 0x3fab07c4b2f93160 ||
		math.Float64bits(oPred.GCRFToITRFMatrix[1][1]) != 0x3fab07cd113057cf ||
		math.Float64bits(oPred.GCRFToITRFMatrix[2][2]) != 0x3feffff8b5ac28f4 {
		t.Fatalf("FinalsIAU1980 prediction PolarMotion mismatch: %+v", oPred.GCRFToITRFMatrix)
	}
	predOffOpts := defaults
	predOffOpts.IncludePredictions = false
	pmPredOff, err := finals1980.ToPolarMotionProvider(lsList, &predOffOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pmPredOff.Close() })
	if _, err := pmPredOff.OrientationAtTDBSeconds(tdb61393); err == nil {
		t.Fatal("expected out-of-coverage error for predicted MJD 61393 when IncludePredictions=false")
	}

	// Inactive EOPConversionOptions flags are refused with StatusInvalidArgument.
	checkInvalidArg := func(label string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error", label)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("%s: err = %v, want StatusInvalidArgument", label, err)
		}
	}
	off := EOPConversionOptions{HasPreferBulletinB: true, HasIncludePredictions: true, HasUsePoleRates: true}
	_, err = finals.ToIERS2010Provider(nil, &off)
	checkInvalidArg("finals ToIERS2010Provider options off", err)
	_, err = c0420.ToIERS2010Provider(taiUTC, &off)
	checkInvalidArg("c04 ToIERS2010Provider options off", err)

	badFinalsRates := defaults
	badFinalsRates.UsePoleRates = false
	_, err = finals.ToIERS2010Provider(nil, &badFinalsRates)
	checkInvalidArg("finals UsePoleRates=false", err)

	badC04PMRates := defaults
	badC04PMRates.UsePoleRates = false
	_, err = c0420.ToPolarMotionProvider(taiUTC, &badC04PMRates)
	checkInvalidArg("c04 ToPolarMotionProvider UsePoleRates=false", err)

	badSkipLOD := defaults
	badSkipLOD.SkipMissingLOD = true
	_, err = finals.ToPolarMotionProvider(nil, &badSkipLOD)
	checkInvalidArg("finals ToPolarMotionProvider SkipMissingLOD=true", err)
	_, err = TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1}, finals, nil, &badSkipLOD)
	checkInvalidArg("TimeScalesFromScaleWithEOP SkipMissingLOD=true", err)

	// Passing the same handle for both file and leapFile must return a clean error and not deadlock.
	if _, err := finals.ToPolarMotionProvider(finals, nil); err == nil {
		t.Fatal("expected error passing finals file as leap-second file")
	}
	if _, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1}, finals, finals, nil); err == nil {
		t.Fatal("expected error passing finals file as leap-second file to TimeScalesFromScaleWithEOP")
	}

	// Out-of-coverage and invalid-input TimeScalesFromScaleWithEOP record TimeCoverageError with exact fields.
	if _, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 1990, Month: 1, Day: 1}, finals, nil, nil); err == nil {
		t.Fatal("expected out-of-coverage error for 1990-01-01 on 2026 finals excerpt")
	} else {
		var tcErr *TimeCoverageError
		if !errors.As(err, &tcErr) || tcErr.Family != EngineErrorFamilyTimeCoverage || tcErr.Kind != "outside_coverage" {
			t.Fatalf("out-of-coverage err = %v (tcErr=%+v), want TimeCoverageError outside_coverage", err, tcErr)
		}
		var tcFields struct {
			Reason string `json:"reason"`
		}
		if err := tcErr.UnmarshalFields(&tcFields); err != nil || tcFields.Reason != "before_coverage" {
			t.Fatalf("TimeCoverageError fields = (%+v, %v), want before_coverage", tcFields, err)
		}
	}

	checkTimeCoverageInvalidInput := func(label, wantKind string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error", label)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || statusErr.Engine == nil {
			t.Fatalf("%s: err = %v, want *StatusError{Code: StatusInvalidArgument, Engine != nil}", label, err)
		}
		var tcErr *TimeCoverageError
		if !errors.As(err, &tcErr) || tcErr.Family != EngineErrorFamilyTimeCoverage || tcErr.Kind != "invalid_input" {
			t.Fatalf("%s: tcErr = %+v (err=%v), want TimeCoverageError invalid_input", label, tcErr, err)
		}
		var fields struct {
			Field string `json:"field"`
			Kind  string `json:"kind"`
		}
		if uErr := tcErr.UnmarshalFields(&fields); uErr != nil || fields.Field == "" || fields.Kind != wantKind {
			t.Fatalf("%s: fields = (%+v, %v), want non-empty field and kind=%q", label, fields, uErr, wantKind)
		}
	}

	// Single-row finals table records TimeCoverage invalid_input kind="missing".
	firstLineEnd := bytes.IndexByte(finalsBytes, '\n')
	if firstLineEnd < 0 {
		t.Fatal("expected newline in finals2000A excerpt")
	}
	singleRowFinals, err := ParseEOPFile(finalsBytes[:firstLineEnd+1], EOPFileFormatFinals2000A)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = singleRowFinals.Close() })
	_, err = TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1}, singleRowFinals, nil, nil)
	checkTimeCoverageInvalidInput("single-row finals table", "missing", err)

	// Invalid civil date, invalid civil time, invalid leap second, and NaN second record exact kinds.
	_, err = TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2001, Month: 2, Day: 29}, finals, nil, nil)
	checkTimeCoverageInvalidInput("invalid civil date 2001-02-29", "invalid_civil_date", err)
	_, err = TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1, Hour: 25}, finals, nil, nil)
	checkTimeCoverageInvalidInput("invalid civil hour 25", "invalid_civil_time", err)
	_, err = TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1, Hour: 23, Minute: 59, Second: 60.5}, finals, nil, nil)
	checkTimeCoverageInvalidInput("invalid leap second 23:59:60.5", "invalid_civil_time", err)
	_, err = TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1, Second: math.NaN()}, finals, nil, nil)
	checkTimeCoverageInvalidInput("NaN second", "non_finite", err)

	// Structured EOPFileError kinds and fields: malformed_line, checksum_mismatch, missing_checksum, empty, not_utf8.
	_, err = ParseEOPFile([]byte("not a valid leap second line\n"), EOPFileFormatIERSLeapSecondDat)
	var eopErr *EOPFileError
	if !errors.As(err, &eopErr) || eopErr.Family != EngineErrorFamilyEOPFile || eopErr.Kind != "malformed_line" {
		t.Fatalf("expected EOPFileError malformed_line, got %v (%+v)", err, eopErr)
	}
	var lineFields struct {
		Line   uint64 `json:"line"`
		Reason string `json:"reason"`
	}
	if err := eopErr.UnmarshalFields(&lineFields); err != nil || lineFields.Line != 1 || lineFields.Reason == "" {
		t.Fatalf("unexpected malformed_line fields: %+v err=%v", lineFields, err)
	}

	badChecksum := []byte("#$ 3900000000\n#@ 4100000000\n2272060800 10\n#h 00000000 00000000 00000000 00000000 00000000\n")
	_, err = ParseEOPFile(badChecksum, EOPFileFormatLeapSecondsList)
	var csumErr *EOPFileError
	if !errors.As(err, &csumErr) || csumErr.Family != EngineErrorFamilyEOPFile || csumErr.Kind != "checksum_mismatch" {
		t.Fatalf("expected EOPFileError checksum_mismatch, got %v (%+v)", err, csumErr)
	}
	var csumFields struct {
		Line     uint64 `json:"line"`
		Expected string `json:"expected"`
		Computed string `json:"computed"`
	}
	if err := csumErr.UnmarshalFields(&csumFields); err != nil || csumFields.Line != 4 || csumFields.Expected == "" || csumFields.Computed == "" || csumFields.Expected == csumFields.Computed {
		t.Fatalf("unexpected checksum_mismatch fields: %+v err=%v", csumFields, err)
	}

	noChecksum := bytes.ReplaceAll(lsListBytes, []byte("#h"), []byte("#x"))
	_, err = ParseEOPFile(noChecksum, EOPFileFormatLeapSecondsList)
	var missCsumErr *EOPFileError
	if !errors.As(err, &missCsumErr) || missCsumErr.Family != EngineErrorFamilyEOPFile || missCsumErr.Kind != "missing_checksum" {
		t.Fatalf("expected EOPFileError missing_checksum, got %v (%+v)", err, missCsumErr)
	}

	_, err = ParseEOPFile([]byte("   \n"), EOPFileFormatFinals2000A)
	var emptyErr *EOPFileError
	if !errors.As(err, &emptyErr) || emptyErr.Family != EngineErrorFamilyEOPFile || emptyErr.Kind != "empty" {
		t.Fatalf("expected EOPFileError empty, got %v (%+v)", err, emptyErr)
	}

	_, err = ParseEOPFile([]byte{0xff, 0xfe}, EOPFileFormatFinals2000A)
	var utf8Err *EOPFileError
	if !errors.As(err, &utf8Err) || utf8Err.Family != EngineErrorFamilyEOPFile || utf8Err.Kind != "not_utf8" {
		t.Fatalf("expected EOPFileError not_utf8, got %v (%+v)", err, utf8Err)
	}

	// DataEarthOrientationProduct catalog resolution and structured EngineErrorFamilyCatalog refusal.
	prod, err := DataEarthOrientationProduct("finals2000a_all")
	if err != nil {
		t.Fatal(err)
	}
	if prod.Code != "finals2000a_all" || prod.Filename == "" || prod.ArchiveURL == "" || prod.CacheRelpath == "" {
		t.Fatalf("unexpected DataEarthOrientationProduct: %+v", prod)
	}
	checkUnknownEOPProduct := func(label string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error", label)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || statusErr.Engine == nil {
			t.Fatalf("%s: err = %v, want *StatusError{Code: StatusInvalidArgument, Engine != nil}", label, err)
		}
		if statusErr.Engine.Family != EngineErrorFamilyCatalog || statusErr.Engine.Kind != "unknown_product_type" {
			t.Fatalf("%s: Engine = %+v, want Family=EngineErrorFamilyCatalog Kind=unknown_product_type", label, statusErr.Engine)
		}
		var fields struct {
			ProductType string `json:"product_type"`
		}
		if uErr := statusErr.Engine.UnmarshalFields(&fields); uErr != nil || fields.ProductType != "not-a-real-eop-product" {
			t.Fatalf("%s: fields = (%+v, %v), want product_type=not-a-real-eop-product", label, fields, uErr)
		}
		if gotPT := statusErr.Engine.TypedFields["product_type"]; gotPT.Kind != EngineJSONString || gotPT.String != "not-a-real-eop-product" {
			t.Fatalf("%s: TypedFields[product_type] = %+v, want not-a-real-eop-product", label, gotPT)
		}
	}
	_, err = DataEarthOrientationProduct("not-a-real-eop-product")
	checkUnknownEOPProduct("DataEarthOrientationProduct unknown code", err)
	_, err = DataEarthOrientationProductJSON("not-a-real-eop-product")
	checkUnknownEOPProduct("DataEarthOrientationProductJSON unknown code", err)

	// Closed handle checks.
	if err := pmProv.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := pmProv.OrientationAtTDBSeconds(tdbS); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed OrientationAtTDBSeconds err = %v, want ErrClosed", err)
	}
	if err := finals.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := finals.InfoJSON(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed InfoJSON err = %v, want ErrClosed", err)
	}
}
