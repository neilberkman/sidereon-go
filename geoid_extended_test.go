//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestGeoidExtendedFixture(t *testing.T) {
	gtxBytes, err := os.ReadFile(filepath.Join("testdata", "geoid", "geoid18_prvi_window.gtx"))
	if err != nil {
		t.Fatal(err)
	}
	gtx, err := GeoidGridFromPROJGTX(gtxBytes, GeoidLengthUnitMeters)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gtx.Close() })

	gtxCases := []struct {
		method GeoidInterpolation
		want   uint64
	}{
		{GeoidInterpolationBilinear, 0xc043a009dffff937},
		{GeoidInterpolationBilinearPROJFused, 0xc043a009dffff937},
		{GeoidInterpolationNGSBiquadratic, 0xc043a009dffff876},
		{GeoidInterpolationNGSINTGSpline, 0xc043a009dffffd8b},
	}
	for _, tc := range gtxCases {
		res, err := gtx.Query(GeoidQuery{
			Kind:      GeoidQueryUndulation,
			Method:    tc.method,
			Latitude:  18.25,
			Longitude: -66.5,
			Degrees:   true,
		})
		if err != nil || !res.HasValue {
			t.Fatalf("GTX query method=%d failed: res=%+v err=%v", tc.method, res, err)
		}
		if got := math.Float64bits(res.ValueM); got != tc.want {
			t.Fatalf("GTX method=%d bits = 0x%016x, want 0x%016x", tc.method, got, tc.want)
		}
	}

	binBytes, err := os.ReadFile(filepath.Join("testdata", "geoid", "geoid18_prvi_window_le.bin"))
	if err != nil {
		t.Fatal(err)
	}
	prescribed := GeoidInterpolationNGSBiquadratic
	binRef := &GeoidReference{
		ReferenceFrame:          "NAD83(2011)",
		VerticalDatum:           "NAVD88",
		ModelName:               "GEOID18",
		ModelYear:               "2019",
		ReferenceEllipsoid:      "GRS80",
		TideSystem:              "tide-free",
		EPSGCode:                "9229",
		PrescribedInterpolation: &prescribed,
	}
	bin, err := GeoidGridFromNGSBin(binBytes, binRef)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bin.Close() })

	gotRef, err := bin.Reference()
	if err != nil {
		t.Fatal(err)
	}
	if gotRef.ModelName != "GEOID18" || gotRef.ModelYear != "2019" || gotRef.EPSGCode != "9229" {
		t.Fatalf("unexpected NGS bin reference: %+v", gotRef)
	}
	if gotRef.PrescribedInterpolation == nil || *gotRef.PrescribedInterpolation != GeoidInterpolationNGSBiquadratic {
		t.Fatalf("PrescribedInterpolation = %v, want NGSBiquadratic", gotRef.PrescribedInterpolation)
	}

	biquadRes, err := bin.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationNGSBiquadratic,
		Latitude: 18.25, Longitude: -66.5, Degrees: true,
	})
	if err != nil || !biquadRes.HasValue || math.Float64bits(biquadRes.ValueM) != 0xc043a009dffff876 {
		t.Fatalf("NGS bin biquad = (%+v, %v), want 0xc043a009dffff876", biquadRes, err)
	}
	intgRes, err := bin.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationNGSINTGSpline,
		Latitude: 18.25, Longitude: -66.5, Degrees: true,
	})
	if err != nil || !intgRes.HasValue || math.Float64bits(intgRes.ValueM) != 0xc043a009dffffd8b {
		t.Fatalf("NGS bin intg = (%+v, %v), want 0xc043a009dffffd8b", intgRes, err)
	}

	// Frame-checked orthometric and ellipsoidal heights match engine bits for matching frame and fail on mismatch.
	orthoRes, err := bin.Query(GeoidQuery{
		Kind: GeoidQueryOrthometricHeight, Method: GeoidInterpolationNGSBiquadratic,
		Latitude: 18.25, Longitude: -66.5, HeightM: 100.0, CoordinateFrame: "NAD83(2011)", Degrees: true,
	})
	if err != nil || !orthoRes.HasValue || math.Float64bits(orthoRes.ValueM) != 0x4061680277fffe1e {
		t.Fatalf("NGS bin ortho = (%+v, %v), want 0x4061680277fffe1e", orthoRes, err)
	}
	ellipRes, err := bin.Query(GeoidQuery{
		Kind: GeoidQueryEllipsoidalHeight, Method: GeoidInterpolationNGSBiquadratic,
		Latitude: 18.25, Longitude: -66.5, HeightM: 100.0, CoordinateFrame: "NAD83(2011)", Degrees: true,
	})
	if err != nil || !ellipRes.HasValue || math.Float64bits(ellipRes.ValueM) != 0x404e5ff62000078a {
		t.Fatalf("NGS bin ellip = (%+v, %v), want 0x404e5ff62000078a", ellipRes, err)
	}
	if _, err := bin.Query(GeoidQuery{
		Kind: GeoidQueryOrthometricHeight, Method: GeoidInterpolationNGSBiquadratic,
		Latitude: 18.25, Longitude: -66.5, HeightM: 100.0, CoordinateFrame: "WGS84", Degrees: true,
	}); err == nil {
		t.Fatal("expected frame mismatch error applying NAD83(2011) grid to WGS84 coordinates")
	}

	// ISG 2.0 text grid and header metadata.
	isgBytes, err := os.ReadFile(filepath.Join("testdata", "geoid", "qgeoidcol2023_deg_window.isg"))
	if err != nil {
		t.Fatal(err)
	}
	isg, err := GeoidGridFromISG(isgBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = isg.Close() })

	isgRef, err := isg.Reference()
	if err != nil {
		t.Fatal(err)
	}
	if isgRef.ReferenceFrame != "MAGNA-SIRGAS" || isgRef.ModelName != "QGeoidCOL2023" || isgRef.ModelYear != "2023" ||
		isgRef.ReferenceEllipsoid != "GRS80" || isgRef.TideSystem != "zero-tide" || isgRef.EPSGCode != "4997" {
		t.Fatalf("unexpected ISG metadata: %+v", isgRef)
	}
	if _, ok, err := isg.PrescribedInterpolation(); err != nil || ok {
		t.Fatalf("ISG PrescribedInterpolation = (_, %v, %v), want false", ok, err)
	}
	isgBil, err := isg.Query(GeoidQuery{Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear, Latitude: 10.92, Longitude: -76.60, Degrees: true})
	if err != nil || !isgBil.HasValue || math.Float64bits(isgBil.ValueM) != 0xc019ede93b4a11ac {
		t.Fatalf("ISG bilinear = (%+v, %v), want 0xc019ede93b4a11ac", isgBil, err)
	}
	isgBiq, err := isg.Query(GeoidQuery{Kind: GeoidQueryUndulation, Method: GeoidInterpolationNGSBiquadratic, Latitude: 10.92, Longitude: -76.60, Degrees: true})
	if err != nil || !isgBiq.HasValue || math.Float64bits(isgBiq.ValueM) != 0xc019f171b34bcf79 {
		t.Fatalf("ISG biquad = (%+v, %v), want 0xc019f171b34bcf79", isgBiq, err)
	}

	// Cell-centered grid constructed from samples with no-data masking.
	samples := make([]float64, 16)
	for k := range samples {
		samples[k] = 10.0 + float64(k)*0.5
	}
	samples[15] = -999.0
	sampGrid, err := GeoidGridFromSamples(GeoidGridSpec{
		LatMinDeg:    10.0,
		LonMinDeg:    20.0,
		DLatDeg:      1.0,
		DLonDeg:      1.0,
		NLat:         4,
		NLon:         4,
		Registration: GeoidGridCellCentered,
		RowOrder:     GeoidGridSouthToNorth,
		Unit:         GeoidLengthUnitMeters,
		HasNoData:    true,
		NoData:       -999.0,
		Reference:    &GeoidReference{ReferenceFrame: "WGS84", VerticalDatum: "EGM96"},
	}, samples)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sampGrid.Close() })

	sampRes, err := sampGrid.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 11.5, Longitude: 21.5, Degrees: true,
	})
	if err != nil || !sampRes.HasValue || math.Float64bits(sampRes.ValueM) != 0x4029000000000000 {
		t.Fatalf("samples(11.5,21.5) = (%+v, %v), want 0x4029000000000000", sampRes, err)
	}
	// Stencil touching masked corner (3,3) reports error when AllowGap=false and HasValue=false when AllowGap=true.
	if _, err := sampGrid.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 13.0, Longitude: 23.0, Degrees: true, AllowGap: false,
	}); err == nil {
		t.Fatal("expected error when touching masked no-data node with AllowGap=false")
	}
	gapRes, err := sampGrid.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 13.0, Longitude: 23.0, Degrees: true, AllowGap: true,
	})
	if err != nil || gapRes.HasValue {
		t.Fatalf("AllowGap query = (%+v, %v), want HasValue=false", gapRes, err)
	}

	// Oversized invalid PrescribedInterpolation value must not wrap to -1.
	badInterp := GeoidInterpolation(0xffffffff)
	if _, err := GeoidGridFromNGSBin(binBytes, &GeoidReference{PrescribedInterpolation: &badInterp}); err == nil {
		t.Fatal("expected invalid PrescribedInterpolation(0xffffffff) to be rejected")
	}

	// Closed handle returns ErrClosed.
	if err := sampGrid.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := sampGrid.ReferenceText(GeoidReferenceFieldModelName); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed ReferenceText err = %v, want ErrClosed", err)
	}
	if _, _, err := sampGrid.PrescribedInterpolation(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed PrescribedInterpolation err = %v, want ErrClosed", err)
	}
	if _, err := sampGrid.Query(GeoidQuery{Degrees: true}); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Query err = %v, want ErrClosed", err)
	}
}
