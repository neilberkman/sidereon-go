//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIGSERPFixture(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "igs_erp", "IGS0OPSFIN_20240350000_07D_01D_ERP.ERP"))
	if err != nil {
		t.Fatal(err)
	}
	erp, err := ParseIGSERP(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = erp.Close() })

	doc, err := erp.Records()
	if err != nil {
		t.Fatal(err)
	}
	if doc.Version != 2 || len(doc.Records) != 7 {
		t.Fatalf("ERP doc version=%d record count=%d, want version 2 and 7 records", doc.Version, len(doc.Records))
	}

	ev, err := erp.EvaluateAtUTCMJD(60345.75, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		got  float64
		want uint64
	}{
		{"XpRad", ev.XpRad, 0x3e91ad0f99ba2d02},
		{"YpRad", ev.YpRad, 0x3eb27e4ea0848d85},
		{"UT1MinusUTCS", ev.UT1MinusUTCS, 0x3f6b0d29b42e7056},
		{"UT1MinusTAIS", ev.UT1MinusTAIS, 0xc0427f93cb592f46},
		{"LODSD", ev.LODSD, 0xbf2476af89c5e6ff},
		{"XprRadD", ev.XprRadD, 0xbe42f02a40f62338},
		{"YprRadD", ev.YprRadD, 0x3e416a5dbe699881},
	} {
		if bits := math.Float64bits(tc.got); bits != tc.want {
			t.Fatalf("ERP %s bits = 0x%016x, want 0x%016x", tc.name, bits, tc.want)
		}
	}
	if !ev.HasXpr || !ev.HasYpr || ev.Extrapolated || ev.ZonalTidesRestored {
		t.Fatalf("unexpected ERP evaluation flags: %+v", ev)
	}

	// Out-of-range query returns typed IGSERPError out_of_coverage with requested/first/last MJD fields.
	if _, err := erp.EvaluateAtUTCMJD(61000.0, nil); err == nil {
		t.Fatal("expected out-of-range error under strict options")
	} else {
		var erpErr *IGSERPError
		if !errors.As(err, &erpErr) || erpErr.Family != EngineErrorFamilyIGSERP || erpErr.Kind != "out_of_coverage" {
			t.Fatalf("expected IGSERPError out_of_coverage, got %v (erpErr=%+v)", err, erpErr)
		}
		var fields struct {
			RequestedMJD EngineFloat `json:"requested_mjd"`
			FirstMJD     EngineFloat `json:"first_mjd"`
			LastMJD      EngineFloat `json:"last_mjd"`
		}
		if err := erpErr.UnmarshalFields(&fields); err != nil {
			t.Fatalf("unmarshal out_of_coverage fields: %v", err)
		}
		reqMJD, err1 := fields.RequestedMJD.Float64()
		firstMJD, err2 := fields.FirstMJD.Float64()
		lastMJD, err3 := fields.LastMJD.Float64()
		if err1 != nil || err2 != nil || err3 != nil ||
			reqMJD != 61000.0 || firstMJD != 60344.5 || lastMJD != 60350.5 {
			t.Fatalf("out_of_coverage fields = (%v, %v, %v; errs=%v,%v,%v)", reqMJD, firstMJD, lastMJD, err1, err2, err3)
		}
	}
	ext, err := erp.EvaluateAtUTCMJD(61000.0, &IGSERPEvalOptions{Extrapolate: true})
	if err != nil || !ext.Extrapolated {
		t.Fatalf("extrapolated ERP = (%+v, %v), want Extrapolated=true", ext, err)
	}

	// Conversion to IERS2010EarthOrientationProvider matches engine orientation bit-for-bit.
	prov, err := erp.ToIERS2010ProviderWithPolicy(false, EOPMissingFieldZero)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prov.Close() })
	tdbS := (60345.75 - 51544.5) * 86400.0
	ori, err := prov.OrientationAtTDBSeconds(tdbS)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(ori.GCRFToITRFMatrix[0][0]) != 0x3fe6b59ef6691ddc ||
		math.Float64bits(ori.GCRFToITRFMatrix[1][1]) != 0x3fe6b5a321dd7f68 ||
		math.Float64bits(ori.GCRFToITRFMatrix[2][2]) != 0x3feffffa4b976ec0 ||
		math.Float64bits(ori.EarthRotationVectorITRFRadS[2]) != 0x3f131da7d9021a4c {
		t.Fatalf("ERP IERS2010 orientation mismatch: mat=%+v w=%+v", ori.GCRFToITRFMatrix, ori.EarthRotationVectorITRFRadS)
	}

	// Regularized UT1R/LODR fixture (jpl10007.erp): refused when RestoreZonalTides=false
	// with IGSERPError zonal_tides_removed, and matches engine bit-for-bit when RestoreZonalTides=true.
	jplData, err := os.ReadFile(filepath.Join("testdata", "igs_erp", "jpl10007.erp"))
	if err != nil {
		t.Fatal(err)
	}
	jpl, err := ParseIGSERP(jplData)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = jpl.Close() })

	checkZonalTidesErr := func(label string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected zonal_tides_removed error", label)
		}
		var erpErr *IGSERPError
		if !errors.As(err, &erpErr) || erpErr.Family != EngineErrorFamilyIGSERP || erpErr.Kind != "zonal_tides_removed" {
			t.Fatalf("%s: got %v (erpErr=%+v), want IGSERPError zonal_tides_removed", label, err, erpErr)
		}
		var fields struct {
			UT1 string `json:"ut1"`
			LOD string `json:"lod"`
		}
		if err := erpErr.UnmarshalFields(&fields); err != nil || fields.UT1 == "" || fields.LOD == "" {
			t.Fatalf("%s: zonal_tides_removed fields = (%+v, %v)", label, fields, err)
		}
	}
	_, err = jpl.EvaluateAtUTCMJD(51247.0, nil)
	checkZonalTidesErr("EvaluateAtUTCMJD(nil)", err)
	_, err = jpl.EvaluateAtUTCMJD(51247.0, &IGSERPEvalOptions{RestoreZonalTides: false})
	checkZonalTidesErr("EvaluateAtUTCMJD(false)", err)
	_, err = jpl.ToIERS2010Provider(false)
	checkZonalTidesErr("ToIERS2010Provider(false)", err)

	jplEv, err := jpl.EvaluateAtUTCMJD(51247.0, &IGSERPEvalOptions{RestoreZonalTides: true})
	if err != nil {
		t.Fatal(err)
	}
	if !jplEv.ZonalTidesRestored || jplEv.Extrapolated || !jplEv.HasXpr || !jplEv.HasYpr {
		t.Fatalf("unexpected jpl evaluation flags: %+v", jplEv)
	}
	for _, tc := range []struct {
		name string
		got  float64
		want uint64
	}{
		{"XpRad", jplEv.XpRad, 0x3e93ec3e4a02174a},
		{"YpRad", jplEv.YpRad, 0x3eb3afa3a0bbb4f2},
		{"UT1MinusUTCS", jplEv.UT1MinusUTCS, 0x3fe42ab9b1d1c0fe},
		{"UT1MinusTAIS", jplEv.UT1MinusTAIS, 0xc03f5eaa327171f8},
		{"LODSD", jplEv.LODSD, 0x3f47e415357893a3},
		{"XprRadD", jplEv.XprRadD, 0xbe3d3979139a8258},
		{"YprRadD", jplEv.YprRadD, 0xbe224d951032fc2d},
	} {
		if bits := math.Float64bits(tc.got); bits != tc.want {
			t.Fatalf("jpl ERP %s bits = 0x%016x, want 0x%016x", tc.name, bits, tc.want)
		}
	}

	jplProv, err := jpl.ToIERS2010ProviderWithPolicy(true, EOPMissingFieldZero)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = jplProv.Close() })
	jplOri, err := jplProv.OrientationAtTDBSeconds((51247.0 - 51544.5) * 86400.0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(jplOri.GCRFToITRFMatrix[0][0]) != 0xbfef2d3f9620d1dc ||
		math.Float64bits(jplOri.GCRFToITRFMatrix[1][1]) != 0xbfef2d3f980611f6 ||
		math.Float64bits(jplOri.GCRFToITRFMatrix[2][2]) != 0x3feffffffd08740e ||
		math.Float64bits(jplOri.EarthRotationVectorITRFRadS[2]) != 0x3f131da7d4dfb4af {
		t.Fatalf("jpl IERS2010 orientation mismatch: mat=%+v w=%+v", jplOri.GCRFToITRFMatrix, jplOri.EarthRotationVectorITRFRadS)
	}

	// Structured parse errors: empty_input and malformed_line.
	if _, err := ParseIGSERP(nil); err == nil {
		t.Fatal("expected empty_input error")
	} else {
		var erpErr *IGSERPError
		if !errors.As(err, &erpErr) || erpErr.Family != EngineErrorFamilyIGSERP || erpErr.Kind != "empty_input" {
			t.Fatalf("empty_input err = %v (erpErr=%+v)", err, erpErr)
		}
	}
	if _, err := ParseIGSERP([]byte("version 2\n     MJD   XPole   Ypole  UT1-UTC   LOD\n         10**-6\" 10**-6\"     .1us .1us/d\n51244.50 bad\n")); err == nil {
		t.Fatal("expected malformed_line error")
	} else {
		var erpErr *IGSERPError
		if !errors.As(err, &erpErr) || erpErr.Family != EngineErrorFamilyIGSERP || erpErr.Kind != "malformed_line" {
			t.Fatalf("malformed_line err = %v (erpErr=%+v)", err, erpErr)
		}
		var fields struct {
			Line   uint64 `json:"line"`
			Reason string `json:"reason"`
		}
		if err := erpErr.UnmarshalFields(&fields); err != nil || fields.Line != 4 || fields.Reason == "" {
			t.Fatalf("malformed_line fields = (%+v, %v)", fields, err)
		}
	}

	// Closed handle returns ErrClosed.
	if err := erp.Close(); err != nil {
		t.Fatal(err)
	}
	if err := erp.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := erp.EvaluateAtUTCMJD(60345.75, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed EvaluateAtUTCMJD err = %v, want ErrClosed", err)
	}
	if _, err := erp.RecordsJSON(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed RecordsJSON err = %v, want ErrClosed", err)
	}
	if _, err := erp.ToIERS2010Provider(false); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed ToIERS2010Provider err = %v, want ErrClosed", err)
	}
}

func TestIGSERPProviderRefusesWideGaps(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "igs_erp", "IGS0OPSFIN_20240350000_07D_01D_ERP.ERP"))
	if err != nil {
		t.Fatal(err)
	}
	// The table has a record for each day from 60344.50 to 60350.50.
	if strings.Count(string(data), "\n60350.50") != 1 {
		t.Fatal("the fixture has no record for 60350.50")
	}
	for _, tc := range []struct {
		last string
		ok   bool
	}{{"60386.50", true}, {"60386.51", false}} {
		erp, err := ParseIGSERP([]byte(strings.Replace(string(data), "\n60350.50", "\n"+tc.last, 1)))
		if err != nil {
			t.Fatal(err)
		}
		provider, err := erp.ToIERS2010Provider(false)
		if tc.ok {
			if err != nil {
				t.Fatalf("records 37 days apart: %v", err)
			}
			_ = provider.Close()
		} else {
			requireStatusCode(t, "records more than 37 days apart", err, StatusInvalidArgument)
		}
		_ = erp.Close()
	}
}
