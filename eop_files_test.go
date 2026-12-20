//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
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
	if !defaults.IncludePredictions {
		t.Fatalf("unexpected DefaultEOPConversionOptions: %+v", defaults)
	}

	finalsBytes, err := os.ReadFile(filepath.Join("testdata", "eop", "finals2000A_daily_excerpt.txt"))
	if err != nil {
		t.Fatal(err)
	}
	finals, err := ParseEOPFile(finalsBytes, EOPFileFormatFinals2000A)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = finals.Close() })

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

	// TimeScalesFromScaleWithEOP matches engine bit-for-bit on row 2026-11-01.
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

	// PolarMotionProvider and IERS2010Provider match engine bits at covered TDB epoch.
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

	// Passing the same handle for both file and leapFile must return a clean error and not deadlock.
	if _, err := finals.ToPolarMotionProvider(finals, nil); err == nil {
		t.Fatal("expected error passing finals file as leap-second file")
	}
	if _, err := TimeScalesFromScaleWithEOP(UTC, CivilDateTime{Year: 2026, Month: 11, Day: 1}, finals, finals, nil); err == nil {
		t.Fatal("expected error passing finals file as leap-second file to TimeScalesFromScaleWithEOP")
	}

	// Leap-second file parsing (IERS Leap_Second.dat) and TAIMinusUTCAtMJD lookup.
	leapDat := []byte("# MJD  Day Month Year  TAI-UTC\n41317.0  1  1 1972    10\n57754.0  1  1 2017    37\n")
	leapFile, err := ParseEOPFile(leapDat, EOPFileFormatIERSLeapSecondDat)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = leapFile.Close() })
	taiUTC, ok, err := leapFile.TAIMinusUTCAtMJD(60000.0)
	if err != nil || !ok || taiUTC != 37.0 {
		t.Fatalf("TAIMinusUTCAtMJD(60000) = (%v, %v, %v), want (37, true, nil)", taiUTC, ok, err)
	}
	if _, ok, err := leapFile.TAIMinusUTCAtMJD(40000.0); err != nil || ok {
		t.Fatalf("TAIMinusUTCAtMJD(40000) = (_, %v, %v), want (false, nil)", ok, err)
	}

	// Malformed input returns typed EOPFileError with kind and 1-based line number.
	_, err = ParseEOPFile([]byte("not a valid leap second line\n"), EOPFileFormatIERSLeapSecondDat)
	if err == nil {
		t.Fatal("expected malformed leap-second file error")
	}
	var eopErr *EOPFileError
	if !errors.As(err, &eopErr) || eopErr.Family != EngineErrorFamilyEOPFile || eopErr.Kind != "malformed_line" {
		t.Fatalf("expected EOPFileError malformed_line, got %v (%+v)", err, eopErr)
	}
	var eopFields struct {
		Line   uint64 `json:"line"`
		Reason string `json:"reason"`
	}
	if err := eopErr.UnmarshalFields(&eopFields); err != nil || eopFields.Line != 1 || eopFields.Reason == "" {
		t.Fatalf("unexpected EOPFileError fields: %+v err=%v", eopFields, err)
	}

	// DataEarthOrientationProduct catalog resolution.
	prod, err := DataEarthOrientationProduct("finals2000a_all")
	if err != nil {
		t.Fatal(err)
	}
	if prod.Code != "finals2000a_all" || prod.Filename == "" || prod.ArchiveURL == "" || prod.CacheRelpath == "" {
		t.Fatalf("unexpected DataEarthOrientationProduct: %+v", prod)
	}
	if _, err := DataEarthOrientationProduct("not-a-real-eop-product"); err == nil {
		t.Fatal("expected error for unknown EOP product code")
	}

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
