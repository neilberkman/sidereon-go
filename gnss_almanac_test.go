//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestGNSSAlmanacFixture(t *testing.T) {
	semBytes, err := os.ReadFile(filepath.Join("testdata", "gnss_almanac", "navcen_2026_w402.al3"))
	if err != nil {
		t.Fatal(err)
	}
	sem, err := ParseGNSSAlmanac(semBytes, GNSSAlmanacFormatSEM, 2450, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sem.Close() })

	semRecs, err := sem.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(semRecs) != 32 {
		t.Fatalf("SEM record count = %d, want 32", len(semRecs))
	}
	r0 := semRecs[0]
	if r0.SatellitePRN != 1 || r0.Week != 2450 ||
		math.Float64bits(r0.TOAS) != 0x4102000000000000 ||
		math.Float64bits(r0.SqrtAMSqrt) != 0x40b421ab80000000 ||
		math.Float64bits(r0.MeanAnomalyRad) != 0xbff69f55f9d32b26 ||
		math.Float64bits(r0.Eccentricity) != 0x3f63ddfffffffff7 ||
		math.Float64bits(r0.InclinationRad) != 0x3fee93979e118b23 ||
		math.Float64bits(r0.Af0S) != 0x3f1b000000000000 ||
		math.Float64bits(r0.Af1SS) != 0xbda0000000000003 {
		t.Fatalf("SEM record[0] mismatch: %+v", r0)
	}

	// Evaluate satellite state bit-for-bit at r0.TOAS + 3600s.
	const gpsJ2000S = 851147856
	epoch := ClockEpoch{
		Scale:          GPST,
		Representation: RINEXClockInstantNanos,
		NanosLow:       uint64(gpsJ2000S) * 1_000_000_000,
	}
	st, err := sem.SatelliteStateAt(0, epoch)
	if err != nil {
		t.Fatal(err)
	}
	wantPos := [3]uint64{0x4164b07b0fffa2ed, 0xc1727215ac52eff4, 0xc16bbdbe99866f31}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(st.PositionECEFM[i]); bits != wantPos[i] {
			t.Fatalf("SEM state pos[%d] = 0x%016x, want 0x%016x", i, bits, wantPos[i])
		}
	}
	if bits := math.Float64bits(st.ClockBiasS); bits != 0x3f1afe3e00000000 {
		t.Fatalf("SEM state clock = 0x%016x, want 0x3f1afe3e00000000", bits)
	}

	// Parse YUMA fixture and compare bit-for-bit.
	yumaBytes, err := os.ReadFile(filepath.Join("testdata", "gnss_almanac", "navcen_2026_w402.alm"))
	if err != nil {
		t.Fatal(err)
	}
	yuma, err := ParseGNSSAlmanac(yumaBytes, GNSSAlmanacFormatYUMA, 2450, &GNSSAlmanacParseOptions{
		DefaultSystem:      GNSSSystemGPS,
		AutoDetectQZSSPRNs: true,
		RolloverModulus:    1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = yuma.Close() })
	yumaRecs, err := yuma.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(yumaRecs) != 32 || yumaRecs[0].SatellitePRN != 1 || yumaRecs[0].Week != 2450 ||
		math.Float64bits(yumaRecs[0].SqrtAMSqrt) != 0x40b421ab800218df ||
		math.Float64bits(yumaRecs[0].MeanAnomalyRad) != 0xbff69f55f9ba4945 {
		t.Fatalf("YUMA record[0] mismatch: len=%d r0=%+v", len(yumaRecs), yumaRecs[0])
	}

	// Programmatic construction preserves non-zero optional metadata (SVN, URA, SatelliteConfig, FilePRN)
	// and serializes byte-for-byte matching the engine for both SEM and YUMA.
	builtRec := r0
	builtRec.FilePRN = 1
	builtRec.SVN = 63
	builtRec.URA = 2
	builtRec.SatelliteConfig = 11
	rebuilt, err := NewGNSSAlmanac(GNSSAlmanacFormatSEM, []GNSSAlmanacRecord{builtRec})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rebuilt.Close() })
	gotBuilt, err := rebuilt.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(gotBuilt) != 1 || gotBuilt[0].SVN != 63 || gotBuilt[0].URA != 2 || gotBuilt[0].SatelliteConfig != 11 || gotBuilt[0].FilePRN != 1 {
		t.Fatalf("rebuilt record lost metadata: %+v", gotBuilt)
	}
	title := "TEST.AL3"
	semWritten, err := rebuilt.Write(GNSSAlmanacFormatSEM, true, &title)
	if err != nil {
		t.Fatal(err)
	}
	const wantSEM = "1  TEST.AL3\n 402 147456\n\n1\n63\n2\n  2.4251937866210898E-3   4.1503906250000000E-3  -2.6593625079840401E-9\n   5.1536699218750000E3  -6.7762541770935103E-1   4.9731254577636698E-2\n -4.5005846023559604E-1   1.0299682617187500E-4 -7.2759576141834308E-12\n0\n11\n"
	if string(semWritten) != wantSEM {
		t.Fatalf("SEM serialized mismatch:\ngot:  %q\nwant: %q", string(semWritten), wantSEM)
	}
	reparsedSEM, err := ParseGNSSAlmanac(semWritten, GNSSAlmanacFormatSEM, 2450, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reparsedSEM.Close() })
	reparsedRecs, err := reparsedSEM.Records()
	if err != nil || len(reparsedRecs) != 1 || reparsedRecs[0].SVN != 63 || reparsedRecs[0].URA != 2 || reparsedRecs[0].SatelliteConfig != 11 {
		t.Fatalf("re-parsed SEM mismatch: recs=%+v err=%v", reparsedRecs, err)
	}

	yumaWritten, err := rebuilt.Write(GNSSAlmanacFormatYUMA, false, nil)
	if err != nil {
		t.Fatalf("Write YUMA failed: %v", err)
	}
	const wantYUMA = "******** Week 2450 almanac for PRN-01 ********\nID:                         01\nHealth:                     000\nEccentricity:                 2.4251937866210898E-3\nTime of Applicability(s):   147456.0000\nOrbital Inclination(rad):     9.5551663277396803E-1\nRate of Right Ascen(r/s):    -8.3546337183148062E-9\nSQRT(A)  (m 1/2):              5.1536699218750000E3\nRight Ascen at Week(rad):     -2.1288230341614169E0\nArgument of Perigee(rad):     1.5623534403490758E-1\nMean Anom(rad):               -1.4139003523620857E0\nAf0(s):                       1.0299682617187500E-4\nAf1(s/s):                   -7.2759576141834308E-12\nweek:                       2450\n"
	if string(yumaWritten) != wantYUMA {
		t.Fatalf("YUMA serialized mismatch:\ngot:  %q\nwant: %q", string(yumaWritten), wantYUMA)
	}

	// Non-nil title is refused for YUMA output.
	if _, err := rebuilt.Write(GNSSAlmanacFormatYUMA, false, &title); err == nil {
		t.Fatal("expected refusal when non-nil title is passed for YUMA write")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("YUMA non-nil title err = %v, want StatusInvalidArgument", err)
		}
	}

	// Structured GNSSAlmanacError kinds and fields.
	if _, err := ParseGNSSAlmanac([]byte("   \n"), GNSSAlmanacFormatSEM, 2450, nil); err == nil {
		t.Fatal("expected empty_input error")
	} else {
		var almErr *GNSSAlmanacError
		if !errors.As(err, &almErr) || almErr.Family != EngineErrorFamilyGNSSAlmanac || almErr.Kind != "empty_input" {
			t.Fatalf("empty_input err = %v (almErr=%+v)", err, almErr)
		}
	}
	if _, err := ParseGNSSAlmanac([]byte{0xff, 0xfe}, GNSSAlmanacFormatSEM, 2450, nil); err == nil {
		t.Fatal("expected invalid_utf8 error")
	} else {
		var almErr *GNSSAlmanacError
		if !errors.As(err, &almErr) || almErr.Family != EngineErrorFamilyGNSSAlmanac || almErr.Kind != "invalid_utf8" {
			t.Fatalf("invalid_utf8 err = %v (almErr=%+v)", err, almErr)
		}
	}
	if _, err := ParseGNSSAlmanac([]byte("bad header line\n"), GNSSAlmanacFormatSEM, 2450, nil); err == nil {
		t.Fatal("expected malformed_field error")
	} else {
		var almErr *GNSSAlmanacError
		if !errors.As(err, &almErr) || almErr.Family != EngineErrorFamilyGNSSAlmanac || almErr.Kind != "malformed_field" {
			t.Fatalf("malformed_field err = %v (almErr=%+v)", err, almErr)
		}
		var fields struct {
			Line  uint64 `json:"line"`
			Cause struct {
				Kind string `json:"kind"`
			} `json:"cause"`
		}
		if err := almErr.UnmarshalFields(&fields); err != nil || fields.Line != 1 || fields.Cause.Kind == "" {
			t.Fatalf("malformed_field fields = (%+v, %v)", fields, err)
		}
	}
	if _, err := ParseGNSSAlmanac([]byte("1 TEST.AL3\n402 147456\n\n1\n63\n2\n0.001 0.002\n"), GNSSAlmanacFormatSEM, 2450, nil); err == nil {
		t.Fatal("expected malformed_line error")
	} else {
		var almErr *GNSSAlmanacError
		if !errors.As(err, &almErr) || almErr.Family != EngineErrorFamilyGNSSAlmanac || almErr.Kind != "malformed_line" {
			t.Fatalf("malformed_line err = %v (almErr=%+v)", err, almErr)
		}
		var fields struct {
			Line   uint64 `json:"line"`
			Reason string `json:"reason"`
		}
		if err := almErr.UnmarshalFields(&fields); err != nil || fields.Line != 7 || fields.Reason == "" {
			t.Fatalf("malformed_line fields = (%+v, %v)", fields, err)
		}
	}
	badOrbitRec := r0
	badOrbitRec.Eccentricity = -0.5
	badOrbitAlm, err := NewGNSSAlmanac(GNSSAlmanacFormatSEM, []GNSSAlmanacRecord{badOrbitRec})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = badOrbitAlm.Close() })
	if _, err := badOrbitAlm.SatelliteStateAt(0, epoch); err == nil {
		t.Fatal("expected invalid_orbit error for negative eccentricity")
	} else {
		var almErr *GNSSAlmanacError
		if !errors.As(err, &almErr) || almErr.Family != EngineErrorFamilyGNSSAlmanac || almErr.Kind != "invalid_orbit" {
			t.Fatalf("invalid_orbit err = %v (almErr=%+v)", err, almErr)
		}
		var fields struct {
			Field  string `json:"field"`
			Reason string `json:"reason"`
		}
		if err := almErr.UnmarshalFields(&fields); err != nil || fields.Field == "" || fields.Reason == "" {
			t.Fatalf("invalid_orbit fields = (%+v, %v)", fields, err)
		}
	}

	// Out-of-range index and closed handle return errors without panicking.
	if _, err := sem.SatelliteStateAt(-1, epoch); err == nil {
		t.Fatal("expected error for negative index")
	}
	if _, err := sem.SatelliteStateAt(999, epoch); err == nil {
		t.Fatal("expected error for out-of-range index")
	}
	if err := sem.Close(); err != nil {
		t.Fatal(err)
	}
	if err := sem.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := sem.Records(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Records err = %v, want ErrClosed", err)
	}
	if _, err := sem.Write(GNSSAlmanacFormatSEM, true, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Write err = %v, want ErrClosed", err)
	}
	if _, err := sem.SatelliteStateAt(0, epoch); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SatelliteStateAt err = %v, want ErrClosed", err)
	}
}
