//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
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

	// Out-of-range query is refused under strict defaults and allowed when Extrapolate=true.
	if _, err := erp.EvaluateAtUTCMJD(61000.0, nil); err == nil {
		t.Fatal("expected out-of-range error under strict options")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || statusErr.Detail == "" {
			t.Fatalf("expected StatusInvalidArgument with detail, got %v", err)
		}
	}
	ext, err := erp.EvaluateAtUTCMJD(61000.0, &IGSERPEvalOptions{Extrapolate: true})
	if err != nil || !ext.Extrapolated {
		t.Fatalf("extrapolated ERP = (%+v, %v), want Extrapolated=true", ext, err)
	}

	// Conversion to IERS2010EarthOrientationProvider matches engine orientation bit-for-bit.
	prov, err := erp.ToIERS2010Provider(false)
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
