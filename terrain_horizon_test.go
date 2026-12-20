//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"path/filepath"
	"testing"
)

func TestTerrainHorizonFixture(t *testing.T) {
	defaults, err := DefaultHorizonMaskOptions()
	if err != nil {
		t.Fatal(err)
	}
	if defaults.AzimuthStepDeg <= 0 || defaults.MaxRangeM <= defaults.MinRangeM || defaults.RangeStepM <= 0 {
		t.Fatalf("unexpected default horizon options: %+v", defaults)
	}

	dtedDir := filepath.Join("testdata", "dted", "tiles")
	dted, err := NewDTEDTerrain(dtedDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dted.Close() })

	opts := HorizonMaskOptions{
		AzimuthStepDeg: 30.0,
		MinRangeM:      100.0,
		MaxRangeM:      3000.0,
		RangeStepM:     100.0,
		AntennaHeightM: 2.0,
		Interpolation:  DTEDBilinear,
		Coverage:       HorizonCoverageAllowPartial,
	}
	station := HorizonStationFromTerrainSurfaceDeg(36.5, -105.5)

	mask, err := TerrainHorizonFromDTED(dted, station, &opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mask.Close() })

	sectors, err := mask.Sectors()
	if err != nil {
		t.Fatal(err)
	}
	wantSectors := []struct {
		az, el, rng, hrng uint64
	}{
		{0x0000000000000000, 0xbf4278c01d684e97, 0x40a76fffd5e28142, 0x40a7700000000000},
		{0x3fe0c152382d7365, 0xbf434bee80166794, 0x40a76fffd709a1f6, 0x40a7700000000000},
		{0x3ff0c152382d7365, 0xbf46d07da8743a17, 0x40a76fffde8c3ee4, 0x40a7700000000000},
		{0x3ff921fb54442d18, 0xbf4c181871a8ca03, 0x40a76ffff2240874, 0x40a7700000000000},
		{0x4000c152382d7365, 0xbf50e39dcb1e934a, 0x40a770001249a250, 0x40a7700000000000},
		{0x4004f1a6c638d03f, 0xbf5331d56f7426b5, 0x40a7700034b9f548, 0x40a7700000000000},
		{0x400921fb54442d18, 0xbf545710d152adbd, 0x40a7700048b0116a, 0x40a7700000000000},
		{0x400d524fe24f89f2, 0xbf53fd6d110ae566, 0x40a77000428e0bb3, 0x40a7700000000000},
		{0x4010c152382d7365, 0xbf52371993f8dac8, 0x40a77000256a54a3, 0x40a7700000000000},
		{0x4012d97c7f3321d2, 0xbf4efe99aa9c5a5d, 0x40a77000012bb2f2, 0x40a7700000000000},
		{0x4014f1a6c638d03f, 0xbf492f8fa3a05bda, 0x40a76fffe601c63d, 0x40a7700000000000},
		{0x401709d10d3e7eab, 0xbf449b382c2d8d6d, 0x40a76fffd9330d5d, 0x40a7700000000000},
	}
	if len(sectors) != len(wantSectors) {
		t.Fatalf("len(sectors) = %d, want %d", len(sectors), len(wantSectors))
	}
	for i, want := range wantSectors {
		got := sectors[i]
		if got.Status != HorizonSectorKnown {
			t.Fatalf("sector[%d].Status = %v, want Known", i, got.Status)
		}
		if math.Float64bits(got.AzimuthRad) != want.az {
			t.Fatalf("sector[%d].AzimuthRad bits = 0x%016x, want 0x%016x", i, math.Float64bits(got.AzimuthRad), want.az)
		}
		if math.Float64bits(got.ElevationRad) != want.el {
			t.Fatalf("sector[%d].ElevationRad bits = 0x%016x, want 0x%016x", i, math.Float64bits(got.ElevationRad), want.el)
		}
		if math.Float64bits(got.RangeM) != want.rng {
			t.Fatalf("sector[%d].RangeM bits = 0x%016x, want 0x%016x", i, math.Float64bits(got.RangeM), want.rng)
		}
		if math.Float64bits(got.HorizontalRangeM) != want.hrng {
			t.Fatalf("sector[%d].HorizontalRangeM bits = 0x%016x, want 0x%016x", i, math.Float64bits(got.HorizontalRangeM), want.hrng)
		}
	}

	s45Deg, err := mask.SectorAtAzimuthDeg(45.0)
	if err != nil {
		t.Fatal(err)
	}
	s45Rad, err := mask.SectorAtAzimuthRad(45.0 * math.Pi / 180.0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(s45Deg.ElevationRad) != wantSectors[2].el || math.Float64bits(s45Rad.ElevationRad) != wantSectors[2].el {
		t.Fatalf("SectorAtAzimuth mismatch: deg=0x%016x rad=0x%016x want=0x%016x",
			math.Float64bits(s45Deg.ElevationRad), math.Float64bits(s45Rad.ElevationRad), wantSectors[2].el)
	}

	if v, err := mask.VerdictDeg(45.0, 0.0); err != nil || v != HorizonVerdictClear {
		t.Fatalf("VerdictDeg(45, 0) = (%v, %v), want Clear", v, err)
	}
	if v, err := mask.VerdictDeg(45.0, -5.0); err != nil || v != HorizonVerdictBlocked {
		t.Fatalf("VerdictDeg(45, -5) = (%v, %v), want Blocked", v, err)
	}
	if v, err := mask.VerdictRad(45.0*math.Pi/180.0, 10.0*math.Pi/180.0); err != nil || v != HorizonVerdictClear {
		t.Fatalf("VerdictRad(45deg, 10deg) = (%v, %v), want Clear", v, err)
	}

	// Non-finite query arguments report typed HorizonMaskError invalid_input with field and reason.
	checkInvalidInput := func(label string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected invalid_input error", label)
		}
		var hErr *HorizonMaskError
		if !errors.As(err, &hErr) || hErr.Family != EngineErrorFamilyHorizonMask || hErr.Kind != "invalid_input" {
			t.Fatalf("%s: err = %v (hErr=%+v), want HorizonMaskError invalid_input", label, err, hErr)
		}
		var fields struct {
			Field  string `json:"field"`
			Reason string `json:"reason"`
		}
		if err := hErr.UnmarshalFields(&fields); err != nil || fields.Field == "" || fields.Reason == "" {
			t.Fatalf("%s: invalid_input fields = (%+v, %v)", label, fields, err)
		}
	}
	_, err = mask.SectorAtAzimuthDeg(math.NaN())
	checkInvalidInput("SectorAtAzimuthDeg(NaN)", err)
	_, err = mask.SectorAtAzimuthRad(math.Inf(1))
	checkInvalidInput("SectorAtAzimuthRad(+Inf)", err)
	_, err = mask.VerdictDeg(math.NaN(), 0.0)
	checkInvalidInput("VerdictDeg(NaN, 0)", err)
	_, err = mask.VerdictRad(0.0, math.NaN())
	checkInvalidInput("VerdictRad(0, NaN)", err)
	if _, err := mask.VerdictForTarget([3]float64{math.NaN(), 0, 0}); err == nil {
		t.Fatal("expected invalid ITRF target error")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("VerdictForTarget(NaN) err = %v, want StatusInvalidArgument", err)
		}
	}
	badOpts := opts
	badOpts.AzimuthStepDeg = math.NaN()
	_, err = TerrainHorizonFromDTED(dted, station, &badOpts)
	checkInvalidInput("AzimuthStepDeg(NaN)", err)

	// Build an MMapTerrain store from the same DTED tree and verify bit-identical sectors.
	storePath := filepath.Join(t.TempDir(), "terrain.mmap")
	if err := WriteDTEDTreeToMMapStore(dtedDir, storePath); err != nil {
		t.Fatal(err)
	}
	mmap, err := MMapTerrainFromPath(storePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mmap.Close() })

	mmapMask, err := mmap.HorizonMask(station, &opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mmapMask.Close() })
	mmapSectors, err := mmapMask.Sectors()
	if err != nil {
		t.Fatal(err)
	}
	for i := range wantSectors {
		if math.Float64bits(mmapSectors[i].ElevationRad) != wantSectors[i].el {
			t.Fatalf("mmap sector[%d].ElevationRad = 0x%016x, want 0x%016x", i, math.Float64bits(mmapSectors[i].ElevationRad), wantSectors[i].el)
		}
	}

	// Verify VerdictForTarget with a high zenith target directly above the station.
	ecef, err := GeodeticToECEF(Geodetic{LatitudeRad: 36.5 * math.Pi / 180.0, LongitudeRad: -105.5 * math.Pi / 180.0, HeightM: 50000.0})
	if err != nil {
		t.Fatal(err)
	}
	itrf := [3]float64{ecef.X, ecef.Y, ecef.Z}
	if v, err := mask.VerdictForTarget(itrf); err != nil || v != HorizonVerdictClear {
		t.Fatalf("VerdictForTarget(zenith) = (%v, %v), want Clear", v, err)
	}

	// Verify ITRF, Geodetic, and TerrainSurfaceRad station constructors work.
	stGeo := HorizonStationFromGeodetic(36.5*math.Pi/180.0, -105.5*math.Pi/180.0, 2500.0)
	geoMask, err := dted.HorizonMask(stGeo, &opts)
	if err != nil {
		t.Fatal(err)
	}
	_ = geoMask.Close()

	stITRF := HorizonStationFromITRF(itrf[0], itrf[1], itrf[2])
	itrfMask, err := dted.HorizonMask(stITRF, &opts)
	if err != nil {
		t.Fatal(err)
	}
	_ = itrfMask.Close()

	stRad := HorizonStationFromTerrainSurfaceRad(36.5*math.Pi/180.0, -105.5*math.Pi/180.0)
	radMask, err := dted.HorizonMask(stRad, &opts)
	if err != nil {
		t.Fatal(err)
	}
	radSectors, err := radMask.Sectors()
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(radSectors[0].ElevationRad) != wantSectors[0].el {
		t.Fatalf("TerrainSurfaceRad sector[0] = 0x%016x, want 0x%016x", math.Float64bits(radSectors[0].ElevationRad), wantSectors[0].el)
	}
	_ = radMask.Close()

	// EGM96FifteenMinute earth model with a constant -20.0 m DAC matches engine bit-for-bit.
	dac := make([]byte, 721*1440*2)
	const neg20mCM = uint16(0xf830) // int16(-2000) big-endian
	for i := 0; i < len(dac); i += 2 {
		dac[i] = byte(neg20mCM >> 8)
		dac[i+1] = byte(neg20mCM & 0xff)
	}
	egm15, err := EGM96FifteenMinuteGeoidFromBytes(dac)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = egm15.Close() })
	egm15Opts := opts
	egm15Opts.EGM96FifteenMinute = egm15
	egm15Mask, err := TerrainHorizonFromDTED(dted, station, &egm15Opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = egm15Mask.Close() })
	egm15Sectors, err := egm15Mask.Sectors()
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(egm15Sectors[0].AzimuthRad) != 0x0000000000000000 ||
		math.Float64bits(egm15Sectors[0].ElevationRad) != 0xbf42f213c81ddb2f ||
		math.Float64bits(egm15Sectors[0].RangeM) != 0x40a76fffd672ca44 ||
		math.Float64bits(egm15Sectors[6].AzimuthRad) != 0x400921fb54442d18 ||
		math.Float64bits(egm15Sectors[6].ElevationRad) != 0xbf541a6715ea10ec ||
		math.Float64bits(egm15Sectors[6].RangeM) != 0x40a77000445a0ed8 {
		t.Fatalf("EGM96FifteenMinute sectors mismatch: s0=%+v s6=%+v", egm15Sectors[0], egm15Sectors[6])
	}

	// Verify GeoidGrid no-data handling, passing both geoids refusal, station_elevation_unavailable,
	// and missing_tile structured HorizonMaskError fields.
	nodataSamples := make([]float64, 16)
	for i := range nodataSamples {
		nodataSamples[i] = -20.0
	}
	nodataSamples[10] = -999.0 // Masked posting north-east of station.
	geoidSpec := GeoidGridSpec{
		LatMinDeg:    36.0,
		LonMinDeg:    -106.0,
		DLatDeg:      0.5,
		DLonDeg:      0.5,
		NLat:         4,
		NLon:         4,
		Registration: GeoidGridNodeCentered,
		RowOrder:     GeoidGridSouthToNorth,
		Unit:         GeoidLengthUnitMeters,
		HasNoData:    true,
		NoData:       -999.0,
	}
	gapGrid, err := GeoidGridFromSamples(geoidSpec, nodataSamples)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gapGrid.Close() })

	// Supplying both GeoidGrid and EGM96FifteenMinute is refused with StatusInvalidArgument.
	bothGeoidOpts := opts
	bothGeoidOpts.GeoidGrid = gapGrid
	bothGeoidOpts.EGM96FifteenMinute = egm15
	if _, err := TerrainHorizonFromDTED(dted, station, &bothGeoidOpts); err == nil {
		t.Fatal("expected error when both GeoidGrid and EGM96FifteenMinute are supplied")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("both geoids err = %v, want StatusInvalidArgument", err)
		}
	}

	strictOpts := opts
	strictOpts.Coverage = HorizonCoverageRequireComplete
	strictOpts.GeoidGrid = gapGrid
	_, err = TerrainHorizonFromDTED(dted, HorizonStationFromGeodetic(36.5*math.Pi/180.0, -105.5*math.Pi/180.0, 2500.0), &strictOpts)
	if err == nil {
		t.Fatal("expected geoid_no_data error under RequireComplete")
	}
	var hErr *HorizonMaskError
	if !errors.As(err, &hErr) || hErr.Family != EngineErrorFamilyHorizonMask || hErr.Kind != "geoid_no_data" {
		t.Fatalf("expected HorizonMaskError geoid_no_data, got %v (hErr=%+v)", err, hErr)
	}
	var geoidNoDataFields struct {
		LatDeg           EngineFloat `json:"lat_deg"`
		LonDeg           EngineFloat `json:"lon_deg"`
		AzimuthDeg       EngineFloat `json:"azimuth_deg"`
		HorizontalRangeM EngineFloat `json:"horizontal_range_m"`
	}
	if err := hErr.UnmarshalFields(&geoidNoDataFields); err != nil {
		t.Fatalf("unmarshal geoid_no_data fields: %v", err)
	}
	gLat, err1 := geoidNoDataFields.LatDeg.Float64()
	gLon, err2 := geoidNoDataFields.LonDeg.Float64()
	gHRange, err3 := geoidNoDataFields.HorizontalRangeM.Float64()
	if err1 != nil || err2 != nil || err3 != nil ||
		math.IsNaN(gLat) || math.IsNaN(gLon) || gHRange <= 0 {
		t.Fatalf("geoid_no_data fields = (lat=%v, lon=%v, hrange=%v; errs=%v,%v,%v)", gLat, gLon, gHRange, err1, err2, err3)
	}

	// Station outside covered DTED tiles reports station_elevation_unavailable with cause and StatusError.TerrainLookup.
	_, err = TerrainHorizonFromDTED(dted, HorizonStationFromTerrainSurfaceDeg(10.0, 10.0), &opts)
	if err == nil {
		t.Fatal("expected station_elevation_unavailable error outside DTED coverage")
	}
	var stUnavailErr *HorizonMaskError
	var stStatusErr *StatusError
	if !errors.As(err, &stUnavailErr) || stUnavailErr.Family != EngineErrorFamilyHorizonMask || stUnavailErr.Kind != "station_elevation_unavailable" {
		t.Fatalf("expected HorizonMaskError station_elevation_unavailable, got %v (err=%+v)", err, stUnavailErr)
	}
	if !errors.As(err, &stStatusErr) || stStatusErr.TerrainLookup == nil {
		t.Fatalf("expected StatusError.TerrainLookup to be populated for station_elevation_unavailable, got %+v", stStatusErr)
	}
	var causeFields struct {
		Cause json.RawMessage `json:"cause"`
	}
	if err := stUnavailErr.UnmarshalFields(&causeFields); err != nil || len(causeFields.Cause) == 0 {
		t.Fatalf("expected nested cause on station_elevation_unavailable, got %s (%v)", string(stUnavailErr.Fields), err)
	}

	// Long-range RequireComplete scan running past the 1x1-degree tile reports missing_tile with tile indices,
	// azimuth, horizontal range, and nil StatusError.TerrainLookup (no stale lookup diagnostic).
	missingTileOpts := opts
	missingTileOpts.Coverage = HorizonCoverageRequireComplete
	missingTileOpts.MaxRangeM = 120_000.0
	missingTileOpts.RangeStepM = 10_000.0
	_, err = TerrainHorizonFromDTED(dted, station, &missingTileOpts)
	if err == nil {
		t.Fatal("expected missing_tile error when scanning past DTED tile boundary under RequireComplete")
	}
	var missTileErr *HorizonMaskError
	var missStatusErr *StatusError
	if !errors.As(err, &missTileErr) || missTileErr.Family != EngineErrorFamilyHorizonMask || missTileErr.Kind != "missing_tile" {
		t.Fatalf("expected HorizonMaskError missing_tile, got %v (err=%+v)", err, missTileErr)
	}
	if !errors.As(err, &missStatusErr) || missStatusErr.TerrainLookup != nil {
		t.Fatalf("expected StatusError.TerrainLookup == nil for missing_tile, got %+v", missStatusErr.TerrainLookup)
	}
	var missFields struct {
		LatIndex         int32       `json:"lat_index"`
		LonIndex         int32       `json:"lon_index"`
		AzimuthDeg       EngineFloat `json:"azimuth_deg"`
		HorizontalRangeM EngineFloat `json:"horizontal_range_m"`
	}
	if err := missTileErr.UnmarshalFields(&missFields); err != nil {
		t.Fatalf("unmarshal missing_tile fields: %v", err)
	}
	missHRange, hrErr := missFields.HorizontalRangeM.Float64()
	if hrErr != nil || missHRange <= 0 ||
		(missFields.LatIndex == 36 && missFields.LonIndex == -106) {
		t.Fatalf("unexpected missing_tile fields: %+v hrange=%v err=%v", missFields, missHRange, hrErr)
	}

	partialOpts := strictOpts
	partialOpts.Coverage = HorizonCoverageAllowPartial
	partialMask, err := TerrainHorizonFromDTED(dted, HorizonStationFromGeodetic(36.5*math.Pi/180.0, -105.5*math.Pi/180.0, 2500.0), &partialOpts)
	if err != nil {
		t.Fatal(err)
	}
	pSectors, err := partialMask.Sectors()
	if err != nil {
		t.Fatal(err)
	}
	sawGeoidGap := false
	for _, s := range pSectors {
		if s.Status == HorizonSectorGeoidNoData {
			sawGeoidGap = true
			if v, err := partialMask.VerdictRad(s.AzimuthRad, 0.5); err != nil || v != HorizonVerdictUnknown {
				t.Fatalf("verdict on GeoidNoData sector = (%v, %v), want Unknown", v, err)
			}
		}
	}
	if !sawGeoidGap {
		t.Fatal("expected at least one HorizonSectorGeoidNoData sector under AllowPartial")
	}
	_ = partialMask.Close()

	// Closed handle returns ErrClosed on every read method and Close is idempotent.
	if err := mask.Close(); err != nil {
		t.Fatal(err)
	}
	if err := mask.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := mask.Sectors(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Sectors err = %v, want ErrClosed", err)
	}
	if _, err := mask.SectorAtAzimuthDeg(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SectorAtAzimuthDeg err = %v, want ErrClosed", err)
	}
	if _, err := mask.VerdictDeg(0, 0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed VerdictDeg err = %v, want ErrClosed", err)
	}
	if _, err := mask.VerdictForTarget([3]float64{1, 2, 3}); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed VerdictForTarget err = %v, want ErrClosed", err)
	}
}
