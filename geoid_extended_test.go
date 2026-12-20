//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"sync"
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

	// Radian query (Degrees: false) matches engine bit-for-bit.
	radRes, err := gtx.Query(GeoidQuery{
		Kind:      GeoidQueryUndulation,
		Method:    GeoidInterpolationBilinear,
		Latitude:  18.25 * math.Pi / 180.0,
		Longitude: -66.5 * math.Pi / 180.0,
		Degrees:   false,
	})
	if err != nil || !radRes.HasValue || math.Float64bits(radRes.ValueM) != 0xc043a009dffff937 {
		t.Fatalf("GTX radian query = (%+v, %v), want 0xc043a009dffff937", radRes, err)
	}

	// Non-meter PROJ GTX unit conversions match engine bit-for-bit.
	for _, uc := range []struct {
		name string
		unit GeoidLengthUnit
		want uint64
	}{
		{"mm", GeoidLengthUnitMillimeters, 0xbfa4189d91686bbd},
		{"cm", GeoidLengthUnitCentimeters, 0xbfd91ec4f5c286ad},
		{"ft", GeoidLengthUnitFeet, 0xc027ed4ecded2048},
		{"usft", GeoidLengthUnitUSSurveyFeet, 0xc027ed51f0c8c320},
	} {
		ug, err := GeoidGridFromPROJGTX(gtxBytes, uc.unit)
		if err != nil {
			t.Fatalf("GeoidGridFromPROJGTX(%s): %v", uc.name, err)
		}
		ures, err := ug.Query(GeoidQuery{
			Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
			Latitude: 18.25, Longitude: -66.5, Degrees: true,
		})
		_ = ug.Close()
		if err != nil || !ures.HasValue || math.Float64bits(ures.ValueM) != uc.want {
			t.Fatalf("GTX unit=%s bits = 0x%016x (has=%v, err=%v), want 0x%016x", uc.name, math.Float64bits(ures.ValueM), ures.HasValue, err, uc.want)
		}
	}

	// Non-empty CoordinateFrame on GeoidQueryUndulation is refused with StatusInvalidArgument.
	if _, err := gtx.Query(GeoidQuery{
		Kind:            GeoidQueryUndulation,
		Method:          GeoidInterpolationBilinear,
		Latitude:        18.25,
		Longitude:       -66.5,
		CoordinateFrame: "NAD83(2011)",
		Degrees:         true,
	}); err == nil {
		t.Fatal("expected refusal when CoordinateFrame is supplied on GeoidQueryUndulation")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("undulation CoordinateFrame err = %v, want StatusInvalidArgument", err)
		}
	}

	// GTX starts with an unspecified reference frame; CheckFrameCompatibility reports
	// GeoidLookupError unspecified_grid_frame until SetReference attaches one.
	if err := gtx.CheckFrameCompatibility("NAD83(2011)"); err == nil {
		t.Fatal("expected unspecified_grid_frame on raw GTX grid")
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "unspecified_grid_frame" {
			t.Fatalf("raw GTX CheckFrameCompatibility err = %v (gErr=%+v)", err, gErr)
		}
		var fields struct {
			CoordinateFrame string `json:"coordinate_frame"`
		}
		if err := gErr.UnmarshalFields(&fields); err != nil || fields.CoordinateFrame != "NAD 83(2011)" {
			t.Fatalf("unspecified_grid_frame fields = (%+v, %v)", fields, err)
		}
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
	if err := gtx.SetReference(binRef); err != nil {
		t.Fatalf("gtx.SetReference failed: %v", err)
	}
	gtxGotRef, err := gtx.Reference()
	if err != nil {
		t.Fatal(err)
	}
	if gtxGotRef.ReferenceFrame != "NAD 83(2011)" || gtxGotRef.VerticalDatum != "NAVD 88" ||
		gtxGotRef.ModelName != "GEOID18" || gtxGotRef.ModelYear != "2019" ||
		gtxGotRef.ReferenceEllipsoid != "GRS80" || gtxGotRef.TideSystem != "tide-free" ||
		gtxGotRef.EPSGCode != "9229" || gtxGotRef.PrescribedInterpolation == nil ||
		*gtxGotRef.PrescribedInterpolation != GeoidInterpolationNGSBiquadratic {
		t.Fatalf("gtx.Reference() after SetReference mismatch: %+v", gtxGotRef)
	}
	if err := gtx.CheckFrameCompatibility("NAD83(2011)"); err != nil {
		t.Fatalf("gtx.CheckFrameCompatibility(NAD83(2011)) after SetReference failed: %v", err)
	}
	gtxOrtho, err := gtx.Query(GeoidQuery{
		Kind: GeoidQueryOrthometricHeight, Method: GeoidInterpolationNGSBiquadratic,
		Latitude: 18.25, Longitude: -66.5, HeightM: 100.0, CoordinateFrame: "NAD83(2011)", Degrees: true,
	})
	if err != nil || !gtxOrtho.HasValue || math.Float64bits(gtxOrtho.ValueM) != 0x4061680277fffe1e {
		t.Fatalf("gtx frame-checked ortho = (%+v, %v), want 0x4061680277fffe1e", gtxOrtho, err)
	}
	if err := gtx.CheckFrameCompatibility("WGS84"); err == nil {
		t.Fatal("expected reference_frame_mismatch from CheckFrameCompatibility(WGS84)")
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "reference_frame_mismatch" {
			t.Fatalf("CheckFrameCompatibility(WGS84) err = %v (gErr=%+v)", err, gErr)
		}
		var fields struct {
			GridFrame       string `json:"grid_frame"`
			CoordinateFrame string `json:"coordinate_frame"`
		}
		if err := gErr.UnmarshalFields(&fields); err != nil || fields.GridFrame != "NAD 83(2011)" || fields.CoordinateFrame != "WGS 84" {
			t.Fatalf("reference_frame_mismatch fields = (%+v, %v)", fields, err)
		}
	}
	// SetReference(nil) clears metadata back to unspecified.
	if err := gtx.SetReference(nil); err != nil {
		t.Fatalf("gtx.SetReference(nil) failed: %v", err)
	}
	clearedRef, err := gtx.Reference()
	if err != nil {
		t.Fatal(err)
	}
	if clearedRef.ReferenceFrame != "" || clearedRef.ModelName != "" || clearedRef.PrescribedInterpolation != nil {
		t.Fatalf("gtx.Reference() after SetReference(nil) = %+v, want empty", clearedRef)
	}
	if err := gtx.CheckFrameCompatibility("NAD83(2011)"); err == nil {
		t.Fatal("expected unspecified_grid_frame after SetReference(nil)")
	}

	// Concurrent SetReference and Reference must never produce a torn mix of fields.
	interpA := GeoidInterpolationBilinear
	interpB := GeoidInterpolationNGSBiquadratic
	refA := &GeoidReference{
		ReferenceFrame: "WGS84", VerticalDatum: "EGM96", ModelName: "MODEL_A", ModelYear: "2000",
		ReferenceEllipsoid: "WGS84", TideSystem: "tide-free", EPSGCode: "5773", PrescribedInterpolation: &interpA,
	}
	refB := &GeoidReference{
		ReferenceFrame: "NAD83(2011)", VerticalDatum: "NAVD88", ModelName: "MODEL_B", ModelYear: "2019",
		ReferenceEllipsoid: "GRS80", TideSystem: "zero-tide", EPSGCode: "9229", PrescribedInterpolation: &interpB,
	}
	if err := gtx.SetReference(refA); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 16)
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				target := refA
				if (i+id)%2 == 1 {
					target = refB
				}
				if err := gtx.SetReference(target); err != nil {
					errCh <- err
					return
				}
			}
		}(w)
	}
	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 60; i++ {
				snap, err := gtx.Reference()
				if err != nil {
					errCh <- err
					return
				}
				matchesA := snap.ReferenceFrame == "WGS 84" && snap.VerticalDatum == "EGM96" &&
					snap.ModelName == "MODEL_A" && snap.ModelYear == "2000" &&
					snap.ReferenceEllipsoid == "WGS84" && snap.TideSystem == "tide-free" &&
					snap.EPSGCode == "5773" && snap.PrescribedInterpolation != nil && *snap.PrescribedInterpolation == interpA
				matchesB := snap.ReferenceFrame == "NAD 83(2011)" && snap.VerticalDatum == "NAVD 88" &&
					snap.ModelName == "MODEL_B" && snap.ModelYear == "2019" &&
					snap.ReferenceEllipsoid == "GRS80" && snap.TideSystem == "zero-tide" &&
					snap.EPSGCode == "9229" && snap.PrescribedInterpolation != nil && *snap.PrescribedInterpolation == interpB
				if !matchesA && !matchesB {
					errCh <- errors.New("torn GeoidGrid.Reference() snapshot detected")
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for cerr := range errCh {
		t.Fatal(cerr)
	}

	// NRCan HT2 GTX with real nodata cells: valid cell bits + GeoidLookupError no_data.
	ht2Bytes, err := os.ReadFile(filepath.Join("testdata", "geoid", "nrcan_ht2_nodata_window.gtx"))
	if err != nil {
		t.Fatal(err)
	}
	ht2, err := GeoidGridFromPROJGTX(ht2Bytes, GeoidLengthUnitMeters)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ht2.Close() })
	ht2Valid, err := ht2.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 41.028999999999996, Longitude: -87.96299999999998, Degrees: true,
	})
	if err != nil || !ht2Valid.HasValue || math.Float64bits(ht2Valid.ValueM) != 0xc040023e7a61e4f6 {
		t.Fatalf("HT2 valid cell = (%+v, %v), want 0xc040023e7a61e4f6", ht2Valid, err)
	}
	if _, err := ht2.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 41.028999999999996, Longitude: -87.99633333333331, Degrees: true, AllowGap: false,
	}); err == nil {
		t.Fatal("expected no_data error on HT2 nodata cell")
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "no_data" {
			t.Fatalf("HT2 nodata err = %v (gErr=%+v), want GeoidLookupError no_data", err, gErr)
		}
	}
	ht2Gap, err := ht2.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 41.028999999999996, Longitude: -87.99633333333331, Degrees: true, AllowGap: true,
	})
	if err != nil || ht2Gap.HasValue {
		t.Fatalf("HT2 AllowGap = (%+v, %v), want HasValue=false", ht2Gap, err)
	}

	// Out-of-bounds and non-finite coordinates return typed GeoidLookupError with field detail.
	if _, err := ht2.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 0.0, Longitude: -87.96, Degrees: true,
	}); err == nil {
		t.Fatal("expected coordinate_outside_grid error")
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "coordinate_outside_grid" {
			t.Fatalf("outside grid err = %v (gErr=%+v)", err, gErr)
		}
		var fields struct {
			Field string `json:"field"`
		}
		if err := gErr.UnmarshalFields(&fields); err != nil || fields.Field == "" {
			t.Fatalf("coordinate_outside_grid fields = (%+v, %v)", fields, err)
		}
	}
	if _, err := ht2.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: math.NaN(), Longitude: -87.96, Degrees: true,
	}); err == nil {
		t.Fatal("expected non_finite_coordinate error")
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "non_finite_coordinate" {
			t.Fatalf("non_finite_coordinate err = %v (gErr=%+v)", err, gErr)
		}
		var fields struct {
			Field string `json:"field"`
		}
		if err := gErr.UnmarshalFields(&fields); err != nil || fields.Field == "" {
			t.Fatalf("non_finite_coordinate fields = (%+v, %v)", fields, err)
		}
	}

	binBytes, err := os.ReadFile(filepath.Join("testdata", "geoid", "geoid18_prvi_window_le.bin"))
	if err != nil {
		t.Fatal(err)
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

	// Frame-checked orthometric and ellipsoidal heights match engine bits for matching frame and fail with GeoidLookupError on mismatch.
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
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "reference_frame_mismatch" {
			t.Fatalf("NGS bin frame mismatch err = %v (gErr=%+v)", err, gErr)
		}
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
	if _, err := sampGrid.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 13.0, Longitude: 23.0, Degrees: true, AllowGap: false,
	}); err == nil {
		t.Fatal("expected error when touching masked no-data node with AllowGap=false")
	} else {
		var gErr *GeoidLookupError
		if !errors.As(err, &gErr) || gErr.Family != EngineErrorFamilyGeoidLookup || gErr.Kind != "no_data" {
			t.Fatalf("masked node err = %v (gErr=%+v), want GeoidLookupError no_data", err, gErr)
		}
	}
	gapRes, err := sampGrid.Query(GeoidQuery{
		Kind: GeoidQueryUndulation, Method: GeoidInterpolationBilinear,
		Latitude: 13.0, Longitude: 23.0, Degrees: true, AllowGap: true,
	})
	if err != nil || gapRes.HasValue {
		t.Fatalf("AllowGap query = (%+v, %v), want HasValue=false", gapRes, err)
	}

	// Oversized invalid PrescribedInterpolation value must return StatusInvalidArgument without wrapping to -1.
	badInterp := GeoidInterpolation(0xffffffff)
	if _, err := GeoidGridFromNGSBin(binBytes, &GeoidReference{PrescribedInterpolation: &badInterp}); err == nil {
		t.Fatal("expected invalid PrescribedInterpolation(0xffffffff) to be rejected")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("bad PrescribedInterpolation(NGSBin) err = %v, want StatusInvalidArgument", err)
		}
	}
	if err := sampGrid.SetReference(&GeoidReference{PrescribedInterpolation: &badInterp}); err == nil {
		t.Fatal("expected invalid PrescribedInterpolation(0xffffffff) to be rejected by SetReference")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("bad PrescribedInterpolation(SetReference) err = %v, want StatusInvalidArgument", err)
		}
	}

	// Closed handle returns ErrClosed.
	if err := sampGrid.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := sampGrid.ReferenceText(GeoidReferenceFieldModelName); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed ReferenceText err = %v, want ErrClosed", err)
	}
	if _, err := sampGrid.Reference(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Reference err = %v, want ErrClosed", err)
	}
	if err := sampGrid.SetReference(nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SetReference err = %v, want ErrClosed", err)
	}
	if err := sampGrid.CheckFrameCompatibility("WGS84"); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed CheckFrameCompatibility err = %v, want ErrClosed", err)
	}
	if _, _, err := sampGrid.PrescribedInterpolation(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed PrescribedInterpolation err = %v, want ErrClosed", err)
	}
	if _, err := sampGrid.Query(GeoidQuery{Degrees: true}); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Query err = %v, want ErrClosed", err)
	}
}
