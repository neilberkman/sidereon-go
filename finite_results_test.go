//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestLocateSourceRefusesCostBeyondBinary64(t *testing.T) {
	var sensors []SourceSensor
	for _, position := range [][2]float64{{0, 0}, {1000, 0}, {0, 800}, {900, 900}} {
		sensors = append(sensors, SourceSensor{Dimension: 2, PositionM: [3]float64{position[0], position[1]}})
	}
	arrivals := []float64{5.167613720075248, 180, 1e155, 6.580201435230742}
	options, err := SourceLocateOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	options.Mode, options.TimingSigmaS = SourceSolveTDOA, 0.001
	for name, locate := range map[string]func() (*SourceSolution, error){
		"LocateSource":     func() (*SourceSolution, error) { return LocateSource(sensors, arrivals, 1e-160, &options) },
		"LocateSourceWith": func() (*SourceSolution, error) { return LocateSourceWith(sensors, arrivals, 1e-160, &options, true) },
	} {
		solution, err := locate()
		if solution != nil {
			_ = solution.Close()
		}
		status := requireStatusEngineError(t, name, err, StatusInvalidArgument, EngineErrorFamilySourceLocalization, "invalid_input")
		if field := status.Engine.TypedFields["field"].String; field != "cost" {
			t.Fatalf("%s: field %q", name, field)
		}
	}
}

func TestSiderealPeriodsOfManySampleIntervals(t *testing.T) {
	series := []float64{0.5, -1, 2, 0.25, 1}
	scores, err := SiderealPeriodicityStrength(series, []float64{1e9})
	if err != nil || len(scores) != 1 || scores[0] != (SiderealPeriodicityScore{PeriodS: 1e9}) {
		t.Fatalf("scores = %+v (%v)", scores, err)
	}
	options, err := DefaultSiderealFilterOptions()
	if err != nil {
		t.Fatal(err)
	}
	options.SampleIntervalS = 1e-9
	output, err := FilterSidereal(series, 1e9, &options)
	if output != nil {
		_ = output.Close()
	}
	status := requireStatusEngineError(t, "FilterSidereal", err, StatusInvalidArgument, EngineErrorFamilySidereal, "invalid_input")
	if field := status.Engine.TypedFields["field"].String; field != "period" {
		t.Fatalf("FilterSidereal: field %q", field)
	}
}

func TestSBASIonoGridLongitudesOfManyTurnsAndDelayRange(t *testing.T) {
	grid := func(west, east float64) *SBASIonoGrid {
		var points []SBASIGPV2
		for i, position := range [][2]float64{{0, west}, {0, east}, {5, west}, {5, east}} {
			points = append(points, SBASIGPV2{Base: SBASIGP{LatitudeDeg: position[0], LongitudeDeg: position[1], VerticalDelayM: float64(i + 1)}})
		}
		return orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(0, points))
	}
	delay := func(g *SBASIonoGrid, receiver Geodetic, frequencyHz float64) (float64, bool) {
		value, ok, err := g.SlantDelayM(receiver, 1, 0, frequencyHz)
		if err != nil {
			t.Fatal(err)
		}
		return value, ok
	}
	receiver := Geodetic{LatitudeRad: 2.5 * math.Pi / 180, LongitudeRad: 42.5 * math.Pi / 180}
	want, ok := delay(grid(40, 45), receiver, 1575.42e6)
	if !ok {
		t.Fatal("receiver not covered")
	}
	// 2^600 leaves the remainder 1 on division by 9, so 40 * 2^600 degrees is
	// the meridian of 40.
	for _, west := range []float64{400, 3640, -3560, math.Ldexp(40, 600)} {
		if got, ok := delay(grid(west, 45), receiver, 1575.42e6); !ok || got != want {
			t.Fatalf("grid longitude %g: %v, %v, want %v", west, got, ok, want)
		}
	}
	near := grid(0, 5)
	receiver = Geodetic{LatitudeRad: 0.04, LongitudeRad: 0.04}
	if value, ok := delay(near, receiver, 1e-140); !ok || math.IsInf(value, 0) || math.IsNaN(value) {
		t.Fatalf("representable delay: %v, %v", value, ok)
	}
	if value, ok := delay(near, receiver, 1e-150); ok {
		t.Fatalf("delay beyond binary64: %v", value)
	}
	var points []SBASIGPV2
	for _, position := range [][2]float64{{0, 0}, {0, 5}, {5, 0}, {5, 5}} {
		points = append(points, SBASIGPV2{Base: SBASIGP{LatitudeDeg: position[0], LongitudeDeg: position[1]}})
	}
	zero := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(0, points))
	if value, ok := delay(zero, receiver, 4e-148); !ok || value != 0 {
		t.Fatalf("zero delay at a low frequency: %v, %v", value, ok)
	}
}

func TestSpreadsAndUpdatesNearTheLargestBinary64Value(t *testing.T) {
	// The sum of the two central samples is beyond binary64. Their mean is
	// 6 * 2^1021 and every deviation 2^1021.
	unit := math.Ldexp(1, 1021)
	if got, err := MADSpread([]float64{5 * unit, 5 * unit, 7 * unit, 7 * unit}, 0); err != nil || got != unit/0.6744897501960817 {
		t.Fatalf("MADSpread: %v (%v)", got, err)
	}
	_, err := MADSpread([]float64{-1.5e308, 0, 1.5e308}, 0)
	var status *StatusError
	if !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("MADSpread beyond binary64: %v", err)
	}
	if got, err := EWMA(-1.5e308, 1.5e308, 0.5); err != nil || got != 0 {
		t.Fatalf("EWMA: %v (%v)", got, err)
	}
	if got, err := EWMAPowerOfTwo(-1.5e308, 1.5e308, 1); err != nil || got != 0 {
		t.Fatalf("EWMAPowerOfTwo: %v (%v)", got, err)
	}

	options, err := DefaultSiderealFilterOptions()
	if err != nil {
		t.Fatal(err)
	}
	options.SampleIntervalS = 1
	// The first sample has no earlier period and stays. The template of the third
	// is the mean of the first two.
	output, err := FilterSidereal([]float64{1.5e308, 1.5e308, 1.5e308}, 1, &options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = output.Close() }()
	filtered, err := output.Filtered()
	if err != nil || len(filtered) != 3 || filtered[0] != 1.5e308 || filtered[1] != 0 || filtered[2] != 0 {
		t.Fatalf("FilterSidereal: %v (%v)", filtered, err)
	}
}
