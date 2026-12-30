//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"runtime"
	"strings"
	"testing"

	"sidereon.dev/go/v4/internal/nativeheap"
)

// TestCallsReleaseTheirNativeInput repeats calls that copy their input to C
// memory. Each call copies at least perCall bytes, so a copy that is not
// released shows as repeats*perCall bytes in use.
func TestCallsReleaseTheirNativeInput(t *testing.T) {
	if _, ok := nativeheap.InUse(); !ok {
		t.Skip("the C library does not report its memory in use")
	}
	const repeats, textBytes = 200, 32 << 10
	text := strings.Repeat("x", textBytes)
	const nul = "bad\x00text"

	ring := make([][2]float64, 2000)
	for i := range ring {
		ring[i] = [2]float64{10 + float64(i%2)*1e-3, float64(i) * 1e-4}
	}
	spec := GeoidGridSpec{
		LatMinDeg: 10, LonMinDeg: 20, DLatDeg: 1, DLonDeg: 1, NLat: 2, NLon: 2,
		Registration: GeoidGridCellCentered, RowOrder: GeoidGridSouthToNorth, Unit: GeoidLengthUnitMeters,
		Reference: &GeoidReference{ReferenceFrame: "WGS84", VerticalDatum: "EGM96", ModelName: text},
	}
	samples := []float64{1, 2, 3, 4}
	grid := orbitalResource[*GeoidGrid](t)(GeoidGridFromSamples(spec, samples))

	catalog := make([]TCACatalogEntry, 200)
	for i := range catalog {
		catalog[i] = TCACatalogEntry{Name: "bad", Line1: "1 00000U", Line2: "2 00000", OpsMode: OpsModeImproved}
	}
	catalog[0].Name = text
	badCatalog := append(append([]TCACatalogEntry(nil), catalog...), TCACatalogEntry{Name: "bad", Line1: "1 00000U", Line2: nul})
	start, end := JulianDate{Whole: 2458303.5, Fraction: 0.8}, JulianDate{Whole: 2458303.5, Fraction: 0.81}

	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	options := orbitalResult[RINEXSPPOptions](t)(RINEXSPPOptionsInit()).WithGalileoIonosphere(GalileoGPSKlobuchar)
	assembled := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, nav, &options))
	input := orbitalResult[SPPInputsV3](t)(assembled.EpochInputsV3(0))
	source := EphemerisSourceFromBroadcast(nav)
	var placement SPPPlacementOptions
	for _, row := range input.Base.Base.Observations {
		placement.Pseudoranges = append(placement.Pseudoranges, SPPPlacementPseudorange{Satellite: row.SatelliteID, PseudorangeM: row.PseudorangeM})
	}
	// A repeated row is refused by the call or replaces the one before it. The
	// count alone makes the copy large.
	for len(placement.Pseudoranges) < 2000 {
		placement.Pseudoranges = append(placement.Pseudoranges, placement.Pseudoranges[0])
	}
	badPlacement := placement
	badPlacement.Pseudoranges = append(append([]SPPPlacementPseudorange(nil), placement.Pseudoranges...), SPPPlacementPseudorange{Satellite: nul})
	solve := func(arithmetic NequickGArithmetic, placement SPPPlacementOptions) error {
		handle, err := SolveSPPWithPlacementPseudorangesWithNequickGArithmetic(source, input, placement, arithmetic)
		if handle != nil {
			_ = handle.Close()
		}
		return err
	}

	arrivalsS := [][]float64{make([]float64, 4000)}
	locate := func(options *SourceLocateOptions) error {
		batch, err := LocateSourceBatch(batchSensors(), arrivalsS, 343, options, true, false)
		if err != nil {
			return err
		}
		return batch.Close()
	}
	locateMany := func(sensors []SourceSensor, arrivalsS [][]float64) error {
		batch, err := LocateSourceBatch(sensors, arrivalsS, 343, nil, true, false)
		if err != nil {
			return err
		}
		return batch.Close()
	}
	// 300 sensors on a spiral hear one event, so its solution has 300 residuals and as
	// many influences.
	spiral := make([]SourceSensor, 300)
	heard := make([]float64, len(spiral))
	for i := range spiral {
		sine, cosine := math.Sincos(float64(i) * 0.7)
		spiral[i] = SourceSensor{Dimension: 2, PositionM: [3]float64{(50 + float64(i)) * cosine, (50 + float64(i)) * sine}}
		heard[i] = math.Hypot(spiral[i].PositionM[0]-20, spiral[i].PositionM[1]-30) / 343
	}
	located := orbitalResource[*SourceBatch](t)(LocateSourceBatch(spiral, [][]float64{heard}, 343, nil, true, false))
	manySensors := make([]SourceSensor, 1000)
	for i := range manySensors {
		manySensors[i] = SourceSensor{Dimension: 2, PositionM: [3]float64{float64(i), float64(i % 7)}}
	}

	const either = -1
	for _, tc := range []struct {
		name    string
		perCall uint64
		fails   int // 0 no, 1 yes, either: the result does not matter here
		call    func() error
	}{
		{"GeodesicPolygonWithHolesAreaPerimeter", 32000, 0, func() error {
			_, err := GeodesicPolygonWithHolesAreaPerimeter(nil, ring, nil, nil)
			return err
		}},
		{"GeodesicPolygonWithHolesAreaPerimeter with holes", 64000, either, func() error {
			_, err := GeodesicPolygonWithHolesAreaPerimeter(nil, ring, [][][2]float64{ring}, nil)
			return err
		}},
		{"GeoidGridFromNGSBin refused", textBytes, 1, func() error {
			_, err := GeoidGridFromNGSBin([]byte("not a grid"), spec.Reference)
			return err
		}},
		{"GeoidGridFromSamples", textBytes, 0, func() error {
			made, err := GeoidGridFromSamples(spec, samples)
			if err != nil {
				return err
			}
			return made.Close()
		}},
		{"GeoidGridFromSamples refused", textBytes, 1, func() error {
			_, err := GeoidGridFromSamples(spec, samples[:3])
			return err
		}},
		{"SetReference", textBytes, 0, func() error { return grid.SetReference(spec.Reference) }},
		{"SetReference refused", textBytes, 1, func() error {
			return grid.SetReference(&GeoidReference{ReferenceFrame: text, VerticalDatum: nul})
		}},
		{"CheckFrameCompatibility", textBytes, either, func() error { return grid.CheckFrameCompatibility(text) }},
		{"Query", textBytes, either, func() error {
			_, err := grid.Query(GeoidQuery{Latitude: 10.5, Longitude: 20.5, Degrees: true, CoordinateFrame: text})
			return err
		}},
		{"ScreenTCACatalog", textBytes, either, func() error {
			report, err := ScreenTCACatalog(catalog, start, end, 1, nil)
			if report != nil {
				_ = report.Close()
			}
			return err
		}},
		{"ScreenTCACatalog refused", textBytes, 1, func() error {
			_, err := ScreenTCACatalog(badCatalog, start, end, 1, nil)
			return err
		}},
		{"SolveSPPWithPlacementPseudoranges", 32000, either, func() error { return solve(NequickGArithmeticExact, placement) }},
		{"SolveSPPWithPlacementPseudorangesWithNequickGArithmetic", 32000, either, func() error { return solve(NequickGArithmeticFast, placement) }},
		{"SolveSPPWithPlacementPseudoranges refused", 32000, 1, func() error { return solve(NequickGArithmeticExact, badPlacement) }},
		{"LocateSourceBatch", 32000, 0, func() error { return locate(nil) }},
		{"LocateSourceBatch with many events", 32000, 0, func() error { return locateMany(batchSensors(), make([][]float64, 4000)) }},
		{"LocateSourceBatch with many sensors", 40000, 0, func() error { return locateMany(manySensors, nil) }},
		{"SourceBatch.Solution", 20000, 0, func() error {
			solution, err := located.Solution(0)
			if err != nil {
				return err
			}
			return solution.Close()
		}},
		{"LocateSourceBatch refused", 32000, 1, func() error { return locate(&SourceLocateOptions{Mode: SourceSolveTDOA, ReferenceSensor: -1}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := func(count int) uint64 {
				for range count {
					if err := tc.call(); tc.fails != either && (err != nil) != (tc.fails == 1) {
						t.Fatalf("error = %v, want an error: %v", err, tc.fails == 1)
					}
				}
				runtime.GC()
				inUse, _ := nativeheap.InUse()
				return inUse
			}
			before := run(5)
			after := run(repeats)
			if limit := repeats * tc.perCall / 4; after > before && after-before > limit {
				t.Errorf("%d calls left %d bytes of C memory in use, limit %d", repeats, after-before, limit)
			}
		})
	}
}
