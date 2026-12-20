//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"testing"
)

func assertBitsEqual(t *testing.T, label string, got float64, wantBits uint64) {
	t.Helper()
	if gotBits := math.Float64bits(got); gotBits != wantBits {
		t.Fatalf("%s = %.17g (0x%016x), want 0x%016x", label, got, gotBits, wantBits)
	}
}

func assertClockEpochJD(t *testing.T, label string, got ClockEpoch, wantScale TimeScale, wantWholeBits, wantFracBits uint64) {
	t.Helper()
	if got.Representation != RINEXClockInstantJulianDate || got.Scale != wantScale {
		t.Fatalf("%s repr/scale = (%v, %v), want (RINEXClockInstantJulianDate, %v)", label, got.Representation, got.Scale, wantScale)
	}
	assertBitsEqual(t, label+".JulianWhole", got.JulianWhole, wantWholeBits)
	assertBitsEqual(t, label+".JulianFraction", got.JulianFraction, wantFracBits)
}

func TestTimeScalesFromTTSplitBitExact(t *testing.T) {
	ts, err := TimeScalesFromTTSplit(2459033.0, 0.228604375)
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "JDWhole", ts.JDWhole, 0x4142c2cc80000000)
	assertBitsEqual(t, "UT1Fraction", ts.UT1Fraction, 0x3fcd2894331ba304)
	assertBitsEqual(t, "TTFraction", ts.TTFraction, 0x3fcd42e87d2c7b89)
	assertBitsEqual(t, "TDBFraction", ts.TDBFraction, 0x3fcd42e87eae35fa)
	assertBitsEqual(t, "JDUT1", ts.JDUT1, 0x4142c2cc9d289433)
	assertBitsEqual(t, "JDTT", ts.JDTT, 0x4142c2cc9d42e87d)
	assertBitsEqual(t, "JDTDB", ts.JDTDB, 0x4142c2cc9d42e87f)

	tsVal, deg, err := TimeScalesFromTTSplitValidated(2459033.0, 0.228604375, false)
	if err != nil || deg != UT1NotDegraded || tsVal != ts {
		t.Fatalf("TimeScalesFromTTSplitValidated(in coverage) = (%+v, %v, %v)", tsVal, deg, err)
	}

	// Out-of-coverage 2040 split TT: strict fails with StatusUT1OutsideCoverage, permissive degrades with AfterCoverage.
	if _, _, err := TimeScalesFromTTSplitValidated(2466155.0, 0.5, false); err == nil {
		t.Fatal("strict TimeScalesFromTTSplitValidated accepted 2040 date")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusUT1OutsideCoverage {
			t.Fatalf("strict 2040 error = %v, want StatusUT1OutsideCoverage", err)
		}
	}
	ts2040, deg2040, err := TimeScalesFromTTSplitValidated(2466155.0, 0.5, true)
	if err != nil {
		t.Fatal(err)
	}
	if deg2040 != UT1DegradedAfterCoverage {
		t.Fatalf("permissive 2040 degraded = %v, want UT1DegradedAfterCoverage", deg2040)
	}
	assertBitsEqual(t, "ts2040.JDUT1", ts2040.JDUT1, 0x4142d0b5bfe53eda)
	assertBitsEqual(t, "ts2040.JDTT", ts2040.JDTT, 0x4142d0b5c0000000)
	assertBitsEqual(t, "ts2040.JDTDB", ts2040.JDTDB, 0x4142d0b5bfffffff)

	// Non-finite inputs return StatusInvalidArgument.
	if _, err := TimeScalesFromTTSplit(math.NaN(), 0.0); err == nil {
		t.Fatal("TimeScalesFromTTSplit accepted NaN")
	}
	if _, _, err := TimeScalesFromTTSplitValidated(2459033.0, math.Inf(1), true); err == nil {
		t.Fatal("TimeScalesFromTTSplitValidated accepted Inf")
	}
}

func TestISO8601BitExactAndErrors(t *testing.T) {
	defParse, err := DefaultISO8601ParseOptions()
	if err != nil {
		t.Fatal(err)
	}
	if !defParse.AllowOrdinalDate || defParse.RequireUTCDesignator {
		t.Fatalf("unexpected DefaultISO8601ParseOptions: %+v", defParse)
	}
	rfc3339, err := RFC3339ParseOptions()
	if err != nil {
		t.Fatal(err)
	}
	if !rfc3339.RequireUTCDesignator || !rfc3339.AllowSpaceSeparator || !rfc3339.AllowLowercase || rfc3339.AllowOrdinalDate {
		t.Fatalf("unexpected RFC3339ParseOptions: %+v", rfc3339)
	}
	fullFmt, err := FullPrecisionISO8601FormatOptions()
	if err != nil || fullFmt.PrecisionMode != ISO8601PrecisionModeFull {
		t.Fatalf("FullPrecisionISO8601FormatOptions = (%+v, %v)", fullFmt, err)
	}
	fixedFmt, err := FixedPrecisionISO8601FormatOptions(6)
	if err != nil || fixedFmt.PrecisionMode != ISO8601PrecisionModeFixed || fixedFmt.FractionalDigits != 6 {
		t.Fatalf("FixedPrecisionISO8601FormatOptions(6) = (%+v, %v)", fixedFmt, err)
	}

	// Ordinal date with negative UTC offset on leap day (2024-060 == 2024-02-29).
	dt, err := ParseISO8601DateTime("2024-060T12:34:56.125-05:00", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	if dt.Scale != UTC || dt.Year != 2024 || dt.Month != 2 || dt.Day != 29 ||
		dt.Hour != 17 || dt.Minute != 34 || dt.Second != 56 ||
		dt.Attosecond != 125_000_000_000_000_000 || !dt.HasOffset || dt.OffsetMinutes != -300 ||
		!dt.WasOrdinal || dt.WasEndOfDay || dt.DayOfYear != 60 {
		t.Fatalf("unexpected ISO8601DateTime: %+v", dt)
	}
	assertClockEpochJD(t, "dt.Instant", dt.Instant, UTC, 0x4142c568c0000000, 0x3fe771690e0857fd)

	inst, err := ParseISO8601Instant("2024-060T12:34:56.125-05:00", UTC, nil)
	if err != nil || inst != dt.Instant {
		t.Fatalf("ParseISO8601Instant = (%+v, %v), want %+v", inst, err, dt.Instant)
	}
	ts, err := ParseISO8601TimeScales("2024-060T12:34:56.125-05:00", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	tsWant, err := TimeScalesFromUTC(CivilDateTime{Year: 2024, Month: 2, Day: 29, Hour: 17, Minute: 34, Second: 56.125})
	if err != nil {
		t.Fatal(err)
	}
	if ts != tsWant {
		t.Fatalf("ParseISO8601TimeScales = %+v, want %+v", ts, tsWant)
	}

	// Formatting in fixed, full-precision, and ordinal/space/no-Z modes.
	s6, err := inst.ToISO8601(6)
	if err != nil || s6 != "2024-02-29T17:34:56.125000Z" {
		t.Fatalf("ToISO8601(6) = (%q, %v)", s6, err)
	}
	sFull, err := inst.ToISO8601FullPrecision()
	if err != nil || sFull != "2024-02-29T17:34:56.125Z" {
		t.Fatalf("ToISO8601FullPrecision() = (%q, %v)", sFull, err)
	}
	ordFmt := ISO8601FormatOptions{
		DateFormat:       ISO8601DateFormatOrdinal,
		Separator:        ISO8601SeparatorSpace,
		PrecisionMode:    ISO8601PrecisionModeFixed,
		FractionalDigits: 3,
		UTCSuffix:        ISO8601UTCSuffixNone,
	}
	sOrd, err := inst.ToISO8601WithOptions(&ordFmt)
	if err != nil || sOrd != "2024-060 17:34:56.125" {
		t.Fatalf("ToISO8601WithOptions(ordinal) = (%q, %v)", sOrd, err)
	}

	// RFC 3339 lowercase 't' and 'z' and space separator.
	if _, err := ParseISO8601Instant("2024-02-29t17:34:56.125z", UTC, &rfc3339); err != nil {
		t.Fatalf("RFC3339 lowercase parse failed: %v", err)
	}
	if _, err := ParseISO8601Instant("2024-02-29 17:34:56.125Z", UTC, &rfc3339); err != nil {
		t.Fatalf("RFC3339 space separator parse failed: %v", err)
	}
	// 24:00:00 end-of-day notation.
	eodOpts := defParse
	eodOpts.Allow24Hour = true
	eod, err := ParseISO8601DateTime("2024-01-01T24:00:00Z", UTC, &eodOpts)
	if err != nil || !eod.WasEndOfDay || eod.Year != 2024 || eod.Month != 1 || eod.Day != 2 || eod.Hour != 0 {
		t.Fatalf("24:00:00 parse = (%+v, %v)", eod, err)
	}

	// Error paths carry EngineErrorFamilyISO8601, ISO8601Error, and byte position.
	_, badErr := ParseISO8601Instant("2024-13-01T00:00:00Z", UTC, nil)
	if badErr == nil {
		t.Fatal("invalid month 13 was accepted")
	}
	var isoErr *ISO8601Error
	if !errors.As(badErr, &isoErr) {
		t.Fatalf("invalid month error = %T (%v), want *ISO8601Error", badErr, badErr)
	}
	if isoErr.Family != EngineErrorFamilyISO8601 || isoErr.Kind == "" {
		t.Fatalf("ISO8601Error = %+v, want EngineErrorFamilyISO8601", isoErr)
	}
	if pos, ok := isoErr.TypedFields["position"]; !ok || pos.Kind != EngineJSONNumber || pos.Number != "5" {
		t.Fatalf("ISO8601Error position = (%+v, %v), want byte position 5", pos, ok)
	}

	// Missing UTC designator under RFC 3339 options.
	if _, err := ParseISO8601Instant("2024-02-29T17:34:56", UTC, &rfc3339); err == nil {
		t.Fatal("RFC3339 accepted timestamp without UTC designator")
	} else if !errors.As(err, &isoErr) || isoErr.Family != EngineErrorFamilyISO8601 {
		t.Fatalf("missing designator error = %T (%v), want *ISO8601Error", err, err)
	}

	// UTC designator on non-UTC scale (TT) is refused with ISO8601Error.
	if _, err := ParseISO8601Instant("2024-02-29T17:34:56Z", TT, nil); err == nil {
		t.Fatal("Z suffix on TT scale was accepted")
	} else if !errors.As(err, &isoErr) || isoErr.Family != EngineErrorFamilyISO8601 {
		t.Fatalf("Z on TT error = %T (%v), want *ISO8601Error", err, err)
	}

	// Fractional digits > 18 is refused with ISO8601Error.
	if _, err := inst.ToISO8601(ISO8601MaxFixedFractionalDigits + 1); err == nil {
		t.Fatal("ToISO8601(19) was accepted")
	} else if !errors.As(err, &isoErr) || isoErr.Family != EngineErrorFamilyISO8601 {
		t.Fatalf("ToISO8601(19) error = %T (%v), want *ISO8601Error", err, err)
	}
}

func TestGPSCoordAndMJDSplitBitExact(t *testing.T) {
	// GPS coordinate seconds (from scalar, split -> instant -> split -> scalar).
	gcs, err := GPSCoordSecondsFromSeconds(GPST, 1_400_000_000.375)
	if err != nil {
		t.Fatal(err)
	}
	if gcs.Scale != GPST || gcs.WholeS != 1_400_000_000 {
		t.Fatalf("GPSCoordSecondsFromSeconds = %+v", gcs)
	}
	assertBitsEqual(t, "gcs.FracS", gcs.FracS, 0x3fd8000000000000)

	gcsNew, err := NewGPSCoordSeconds(GPST, 1_400_000_000, 0.375)
	if err != nil || gcsNew != gcs {
		t.Fatalf("NewGPSCoordSeconds = (%+v, %v), want %+v", gcsNew, err, gcs)
	}
	gcsScalar, err := gcs.ToSeconds()
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "gcs.ToSeconds", gcsScalar, 0x41d4dc9380180000)

	gcsInst, err := InstantFromGPSCoordSecondsSplit(gcs)
	if err != nil {
		t.Fatal(err)
	}
	assertClockEpochJD(t, "gcsInst", gcsInst, GPST, 0x4142c58fc0000000, 0x3fe684c6bb5aa499)

	gcsInstScalar, err := InstantFromGPSCoordSeconds(GPST, 1_400_000_000.375)
	if err != nil || gcsInstScalar != gcsInst {
		t.Fatalf("InstantFromGPSCoordSeconds = (%+v, %v), want %+v", gcsInstScalar, err, gcsInst)
	}
	gcsBack, err := gcsInst.GPSCoordSecondsSplit()
	if err != nil || gcsBack.WholeS != 1_400_000_000 {
		t.Fatalf("GPSCoordSecondsSplit = (%+v, %v)", gcsBack, err)
	}
	assertBitsEqual(t, "gcsBack.FracS", gcsBack.FracS, 0x3fd7ffffffff6b00)
	gotScalar, err := gcsInst.GPSCoordSeconds()
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "gcsInst.GPSCoordSeconds", gotScalar, 0x41d4dc9380180000)

	// Error paths for GPS coordinate seconds.
	if _, err := NewGPSCoordSeconds(GPST, 0, 1.0); err == nil {
		t.Fatal("NewGPSCoordSeconds accepted fracS=1.0")
	}
	if _, err := GPSCoordSecondsFromSeconds(GPST, math.NaN()); err == nil {
		t.Fatal("GPSCoordSecondsFromSeconds accepted NaN")
	}

	// GPS coordinate days (negative pre-1980 days in TT).
	gcd, err := NewGPSCoordDays(TT, -12, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "gcd.Fraction", gcd.Fraction, 0x3fd0000000000000)
	toDays, err := gcd.ToDays()
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "gcd.ToDays", toDays, 0xc027800000000000)
	gcdInst, err := InstantFromGPSCoordDays(gcd)
	if err != nil {
		t.Fatal(err)
	}
	assertClockEpochJD(t, "gcdInst", gcdInst, TT, 0x4142a5e440000000, 0x3fd0000000000000)
	gcdBack, err := gcdInst.GPSCoordDays()
	if err != nil || gcdBack != gcd {
		t.Fatalf("gcdInst.GPSCoordDays = (%+v, %v), want %+v", gcdBack, err, gcd)
	}
	if _, err := NewGPSCoordDays(TT, 0, -0.1); err == nil {
		t.Fatal("NewGPSCoordDays accepted negative fraction")
	}

	// ModifiedJulianDateSplit.
	mjd, err := NewModifiedJulianDateSplit(TAI, 60400.0, 0.375)
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "mjd.MJDWhole", mjd.MJDWhole, 0x40ed7e0000000000)
	assertBitsEqual(t, "mjd.Fraction", mjd.Fraction, 0x3fd8000000000000)
	toMJD, err := mjd.ToMJD()
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "mjd.ToMJD", toMJD, 0x40ed7e0c00000000)
	mjdInst, err := InstantFromModifiedJulianDateSplit(mjd)
	if err != nil {
		t.Fatal(err)
	}
	assertClockEpochJD(t, "mjdInst", mjdInst, TAI, 0x4142c57840000000, 0x3fd8000000000000)
	mjdBack, err := mjdInst.ModifiedJulianDateSplit()
	if err != nil || mjdBack != mjd {
		t.Fatalf("mjdInst.ModifiedJulianDateSplit = (%+v, %v), want %+v", mjdBack, err, mjd)
	}
	if _, err := NewModifiedJulianDateSplit(TAI, math.NaN(), 0.0); err == nil {
		t.Fatal("NewModifiedJulianDateSplit accepted NaN")
	}
}

func TestCCSDSCDSAndCUCBitExactAndErrors(t *testing.T) {
	// CDS defaults & P-field byte round-trip.
	cdsDef, err := DefaultCCSDSCDSDecodeOptions()
	if err != nil || cdsDef.HasImplicitPField || cdsDef.HasAgencyEpochMJD {
		t.Fatalf("DefaultCCSDSCDSDecodeOptions = (%+v, %v)", cdsDef, err)
	}
	cdsPF, err := CCSDSCDSPFieldFromByte(0x41)
	if err != nil || cdsPF.AgencyEpoch || cdsPF.DayWidth != CCSDSCDSDayWidthBits16 || cdsPF.SubmillisResolution != CCSDSCDSSubmillisMicroseconds {
		t.Fatalf("CCSDSCDSPFieldFromByte(0x41) = (%+v, %v)", cdsPF, err)
	}
	pfByte, err := cdsPF.ToByte()
	if err != nil || pfByte != 0x41 {
		t.Fatalf("CCSDSCDSPField.ToByte() = (0x%02x, %v), want 0x41", pfByte, err)
	}

	// Standard 1958 16-bit microsecond CDS encode/decode/instant bit-exact.
	cds := CCSDSCDSTime{
		Epoch:               CCSDSCDSEpoch{Kind: CCSDSCDSEpochStandard1958},
		DayWidth:            CCSDSCDSDayWidthBits16,
		Days:                24_200,
		MillisOfDay:         45_296_123,
		SubmillisResolution: CCSDSCDSSubmillisMicroseconds,
		Microseconds:        456,
	}
	cdsBytes, err := EncodeCCSDSCDS(cds, true)
	if err != nil {
		t.Fatal(err)
	}
	wantCDSBytes := []byte{0x41, 0x5e, 0x88, 0x02, 0xb3, 0x29, 0xfb, 0x01, 0xc8}
	if !bytes.Equal(cdsBytes, wantCDSBytes) {
		t.Fatalf("EncodeCCSDSCDS = %x, want %x", cdsBytes, wantCDSBytes)
	}
	cdsDecoded, err := DecodeCCSDSCDS(cdsBytes, nil)
	if err != nil || cdsDecoded != cds {
		t.Fatalf("DecodeCCSDSCDS = (%+v, %v), want %+v", cdsDecoded, err, cds)
	}
	// Implicit P-field decode of T-field bytes only.
	cdsTField, err := EncodeCCSDSCDS(cds, false)
	if err != nil || !bytes.Equal(cdsTField, wantCDSBytes[1:]) {
		t.Fatalf("EncodeCCSDSCDS(no P-field) = (%x, %v)", cdsTField, err)
	}
	impOpts := CCSDSCDSDecodeOptions{HasImplicitPField: true, ImplicitPField: 0x41}
	cdsImp, err := DecodeCCSDSCDS(cdsTField, &impOpts)
	if err != nil || cdsImp != cds {
		t.Fatalf("DecodeCCSDSCDS(implicit) = (%+v, %v), want %+v", cdsImp, err, cds)
	}
	cdsInst, err := InstantFromCCSDSCDS(cds)
	if err != nil {
		t.Fatal(err)
	}
	assertClockEpochJD(t, "cdsInst", cdsInst, UTC, 0x4142c57a40000000, 0x3fe0c6be59c59790)
	cdsBack, err := cdsInst.ToCCSDSCDS(CCSDSCDSEpoch{Kind: CCSDSCDSEpochStandard1958}, CCSDSCDSDayWidthBits16, CCSDSCDSSubmillisMicroseconds)
	if err != nil || cdsBack != cds {
		t.Fatalf("ToCCSDSCDS = (%+v, %v), want %+v", cdsBack, err, cds)
	}

	// Agency 1950 24-bit picosecond leap-second CDS (2016-12-31T23:59:60.500000123456789).
	cdsLeap := CCSDSCDSTime{
		Epoch:               CCSDSCDSEpoch{Kind: CCSDSCDSEpochAgency, AgencyMJD: CCSDSAgency1950EpochMJD},
		DayWidth:            CCSDSCDSDayWidthBits24,
		Days:                24_471,
		MillisOfDay:         86_400_500,
		SubmillisResolution: CCSDSCDSSubmillisPicoseconds,
		Picoseconds:         123_456_789,
	}
	cdsLeapBytes, err := EncodeCCSDSCDS(cdsLeap, true)
	if err != nil {
		t.Fatal(err)
	}
	wantLeapBytes := []byte{0x4e, 0x00, 0x5f, 0x97, 0x05, 0x26, 0x5d, 0xf4, 0x07, 0x5b, 0xcd, 0x15}
	if !bytes.Equal(cdsLeapBytes, wantLeapBytes) {
		t.Fatalf("EncodeCCSDSCDS(leap) = %x, want %x", cdsLeapBytes, wantLeapBytes)
	}
	agOpts := CCSDSCDSDecodeOptions{HasAgencyEpochMJD: true, AgencyEpochMJD: CCSDSAgency1950EpochMJD}
	cdsLeapDec, err := DecodeCCSDSCDS(cdsLeapBytes, &agOpts)
	if err != nil || cdsLeapDec != cdsLeap {
		t.Fatalf("DecodeCCSDSCDS(agency leap) = (%+v, %v), want %+v", cdsLeapDec, err, cdsLeap)
	}
	cdsLeapInst, err := InstantFromCCSDSCDS(cdsLeap)
	if err != nil {
		t.Fatal(err)
	}
	assertClockEpochJD(t, "cdsLeapInst", cdsLeapInst, UTC, 0x4142c04d40000001, 0x3ed846d16690b17e)

	// CUC defaults, 1-octet & 2-octet P-field, encode/decode/instant bit-exact.
	cucDef, err := DefaultCCSDSCUCDecodeOptions()
	if err != nil || cucDef.HasImplicitPField || cucDef.HasAgencyEpoch {
		t.Fatalf("DefaultCCSDSCUCDecodeOptions = (%+v, %v)", cucDef, err)
	}
	extPF := CCSDSCUCPField{AgencyEpoch: true, CoarseOctets: 5, FineOctets: 4, AgencyReservedBits: 2}
	extPFBytes, err := extPF.ToBytes()
	if err != nil || !bytes.Equal(extPFBytes, []byte{0xaf, 0x26}) {
		t.Fatalf("extPF.ToBytes() = (%x, %v), want af26", extPFBytes, err)
	}
	decPF, consumed, err := CCSDSCUCPFieldFromBytes(extPFBytes)
	if err != nil || consumed != 2 || decPF != extPF {
		t.Fatalf("CCSDSCUCPFieldFromBytes = (%+v, %d, %v), want (%+v, 2, nil)", decPF, consumed, err, extPF)
	}

	cuc := CCSDSCUCTime{
		Epoch:            CCSDSCUCEpoch{Kind: CCSDSCUCEpochStandard1958TAI},
		CoarseOctets:     4,
		FineOctets:       3,
		CoarseSeconds:    2_100_000_000,
		FineFractionHigh: 0,
		FineFractionLow:  0x0012_3456,
	}
	cucBytes, err := EncodeCCSDSCUC(cuc, true)
	if err != nil {
		t.Fatal(err)
	}
	wantCUCBytes := []byte{0x1f, 0x7d, 0x2b, 0x75, 0x00, 0x12, 0x34, 0x56}
	if !bytes.Equal(cucBytes, wantCUCBytes) {
		t.Fatalf("EncodeCCSDSCUC = %x, want %x", cucBytes, wantCUCBytes)
	}
	cucDec, err := DecodeCCSDSCUC(cucBytes, nil)
	if err != nil || cucDec != cuc {
		t.Fatalf("DecodeCCSDSCUC = (%+v, %v), want %+v", cucDec, err, cuc)
	}
	cucInst, err := InstantFromCCSDSCUC(cuc)
	if err != nil {
		t.Fatal(err)
	}
	assertClockEpochJD(t, "cucInst", cucInst, TAI, 0x4142c5aec0000000, 0x3fe1c71e2ba58bf2)
	cucBack, err := cucInst.ToCCSDSCUC(CCSDSCUCEpoch{Kind: CCSDSCUCEpochStandard1958TAI}, 4, 3)
	if err != nil || cucBack != cuc {
		t.Fatalf("ToCCSDSCUC = (%+v, %v), want %+v", cucBack, err, cuc)
	}

	// CCSDS error paths carry EngineErrorFamilyCCSDSTime and CCSDSTimeError.
	var ccsdsErr *CCSDSTimeError
	if _, err := DecodeCCSDSCDS(nil, nil); err == nil || !errors.As(err, &ccsdsErr) || ccsdsErr.Family != EngineErrorFamilyCCSDSTime {
		t.Fatalf("DecodeCCSDSCDS(empty) err = %T (%v), want *CCSDSTimeError", err, err)
	}
	if _, err := DecodeCCSDSCDS(cdsLeapBytes, nil); err == nil || !errors.As(err, &ccsdsErr) || ccsdsErr.Family != EngineErrorFamilyCCSDSTime {
		t.Fatalf("DecodeCCSDSCDS(missing agency epoch) err = %T (%v), want *CCSDSTimeError", err, err)
	}
	if _, err := DecodeCCSDSCUC(cucBytes[:3], nil); err == nil || !errors.As(err, &ccsdsErr) || ccsdsErr.Family != EngineErrorFamilyCCSDSTime {
		t.Fatalf("DecodeCCSDSCUC(truncated) err = %T (%v), want *CCSDSTimeError", err, err)
	}
	// UTC is refused by ToCCSDSCUC; TAI is refused by ToCCSDSCDS.
	if _, err := cdsInst.ToCCSDSCUC(CCSDSCUCEpoch{Kind: CCSDSCUCEpochStandard1958TAI}, 4, 3); err == nil || !errors.As(err, &ccsdsErr) || ccsdsErr.Family != EngineErrorFamilyCCSDSTime {
		t.Fatalf("UTC.ToCCSDSCUC err = %T (%v), want *CCSDSTimeError", err, err)
	}
	if _, err := cucInst.ToCCSDSCDS(CCSDSCDSEpoch{Kind: CCSDSCDSEpochStandard1958}, CCSDSCDSDayWidthBits16, CCSDSCDSSubmillisNone); err == nil || !errors.As(err, &ccsdsErr) || ccsdsErr.Family != EngineErrorFamilyCCSDSTime {
		t.Fatalf("TAI.ToCCSDSCDS err = %T (%v), want *CCSDSTimeError", err, err)
	}
}

// TestWholeDayJan1AndLeapSecondTimeConversions verifies every second of a full
// 86,400-second UTC day, January 1, and a UTC leap second across ISO 8601,
// MJD split, GPS coordinate days, and CCSDS CDS conversions without any
// split-JD wrap discontinuity around noon.
func TestWholeDayJan1AndLeapSecondTimeConversions(t *testing.T) {
	// Every single second of 2024-06-15 (86,400 seconds, including 11:58:51..11:59:22 UTC).
	for s := 0; s < 86_400; s++ {
		hh := s / 3600
		mm := (s % 3600) / 60
		ss := s % 60
		text := fmt.Sprintf("2024-06-15T%02d:%02d:%02dZ", hh, mm, ss)
		inst, err := ParseISO8601Instant(text, UTC, nil)
		if err != nil {
			t.Fatalf("second %d (%s): ParseISO8601Instant: %v", s, text, err)
		}
		formatted, err := inst.ToISO8601(0)
		if err != nil || formatted != text {
			t.Fatalf("second %d (%s): ToISO8601(0) = (%q, %v)", s, text, formatted, err)
		}
		// Check MJD split and GPS coordinate days round-trip every 60 seconds and across 11:58..12:01 UTC.
		if s%60 == 0 || (s >= 43_080 && s <= 43_260) {
			mjd, err := inst.ModifiedJulianDateSplit()
			if err != nil {
				t.Fatalf("second %d: ModifiedJulianDateSplit: %v", s, err)
			}
			back, err := InstantFromModifiedJulianDateSplit(mjd)
			if err != nil || back != inst {
				t.Fatalf("second %d: MJD round-trip = (%+v, %v), want %+v", s, back, err, inst)
			}
			days, err := inst.GPSCoordDays()
			if err != nil {
				t.Fatalf("second %d: GPSCoordDays: %v", s, err)
			}
			backDays, err := InstantFromGPSCoordDays(days)
			if err != nil || backDays != inst {
				t.Fatalf("second %d: GPSCoordDays round-trip = (%+v, %v), want %+v", s, backDays, err, inst)
			}
		}
	}

	// January 1 (start, noon, and end of day).
	for _, text := range []string{
		"2024-01-01T00:00:00Z",
		"2024-01-01T11:59:10Z",
		"2024-01-01T12:00:00Z",
		"2024-01-01T23:59:59.5Z",
	} {
		inst, err := ParseISO8601Instant(text, UTC, nil)
		if err != nil {
			t.Fatalf("Jan 1 %s: ParseISO8601Instant: %v", text, err)
		}
		back, err := inst.ToISO8601FullPrecision()
		if err != nil || back != text {
			t.Fatalf("Jan 1 %s: ToISO8601FullPrecision = (%q, %v)", text, back, err)
		}
	}

	// Positive leap second 2016-12-31T23:59:60.25Z round-trips through ISO 8601 and CCSDS CDS.
	leapText := "2016-12-31T23:59:60.25Z"
	leapInst, err := ParseISO8601Instant(leapText, UTC, nil)
	if err != nil {
		t.Fatalf("leap second ParseISO8601Instant: %v", err)
	}
	leapFmt, err := leapInst.ToISO8601FullPrecision()
	if err != nil || leapFmt != leapText {
		t.Fatalf("leap second ToISO8601FullPrecision = (%q, %v), want %q", leapFmt, err, leapText)
	}
	cdsLeap, err := leapInst.ToCCSDSCDS(CCSDSCDSEpoch{Kind: CCSDSCDSEpochStandard1958}, CCSDSCDSDayWidthBits16, CCSDSCDSSubmillisMicroseconds)
	if err != nil || cdsLeap.MillisOfDay != 86_400_250 {
		t.Fatalf("leap second ToCCSDSCDS = (%+v, %v), want MillisOfDay=86400250", cdsLeap, err)
	}
	cdsLeapBack, err := InstantFromCCSDSCDS(cdsLeap)
	if err != nil {
		t.Fatalf("leap second InstantFromCCSDSCDS: %v", err)
	}
	cdsLeapText, err := cdsLeapBack.ToISO8601(2)
	if err != nil || cdsLeapText != leapText {
		t.Fatalf("leap second CDS round-trip ISO8601 = (%q, %v), want %q", cdsLeapText, err, leapText)
	}
}
