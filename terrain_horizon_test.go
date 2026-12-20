//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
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

	// Verify GeoidGrid no-data handling under RequireComplete vs AllowPartial.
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

	strictOpts := opts
	strictOpts.Coverage = HorizonCoverageRequireComplete
	strictOpts.GeoidGrid = gapGrid
	_, err = TerrainHorizonFromDTED(dted, HorizonStationFromGeodetic(36.5*math.Pi/180.0, -105.5*math.Pi/180.0, 2500.0), &strictOpts)
	if err == nil {
		t.Fatal("expected GeoidNoData error under RequireComplete")
	}
	var hErr *HorizonMaskError
	if !errors.As(err, &hErr) || hErr.Family != EngineErrorFamilyHorizonMask || hErr.Kind != "geoid_no_data" {
		t.Fatalf("expected HorizonMaskError geoid_no_data, got %v (hErr=%+v)", err, hErr)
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
