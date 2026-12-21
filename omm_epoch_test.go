//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"testing"
)

// handJ2000Seconds is the expression SGP4Satellite used before it took the
// J2000 seconds of its states from the engine.
func handJ2000Seconds(whole, fraction float64) float64 {
	return (whole-2451545.0)*86400.0 + fraction*86400.0
}

// TestSGP4StateEpochsUseEngineJ2000Seconds pins that the engine conversion of a
// split Julian date to J2000 seconds gives the same bits as the former Go
// expression for every second of one day, every second of a January 1, and the
// seconds around the 2016-12-31 leap second, and that both propagation routes
// label their states with the engine value.
func TestSGP4StateEpochsUseEngineJ2000Seconds(t *testing.T) {
	check := func(label string, date JulianDate) {
		t.Helper()
		got, err := SplitJulianDateToJ2000Seconds(date)
		if err != nil {
			t.Fatal(err)
		}
		if want := handJ2000Seconds(date.Whole, date.Fraction); math.Float64bits(got) != math.Float64bits(want) {
			t.Fatalf("%s %+v: engine %.17g, expression %.17g", label, date, got, want)
		}
	}
	for s := 0; s < 86400; s++ {
		check("2026-08-03", JulianDate{Whole: 2461255.5, Fraction: float64(s) / 86400.0})
		check("2026-01-01", JulianDate{Whole: 2461041.5, Fraction: float64(s) / 86400.0})
	}
	for _, s := range []float64{86398.5, 86399.0, 86399.25, 86399.5, 86399.999, 86400.0, 86400.5} {
		check("2016-12-31 leap second", JulianDate{Whole: 2457753.5, Fraction: s / 86400.0})
	}

	omm, err := ParseOMM(readOMMFixture(t, "25544.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer closeAfterTest(t, omm)
	satellite, err := NewSGP4SatelliteFromOMM(omm)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAfterTest(t, satellite)
	epoch, err := satellite.Epoch()
	if err != nil {
		t.Fatal(err)
	}
	epochS, err := SplitJulianDateToJ2000Seconds(epoch)
	if err != nil {
		t.Fatal(err)
	}
	for minute := -720; minute <= 720; minute++ {
		state, err := satellite.PropagateMinutesSinceEpoch(float64(minute))
		if err != nil {
			t.Fatal(err)
		}
		if want := epochS + float64(minute)*60.0; math.Float64bits(state.EpochJ2000S) != math.Float64bits(want) {
			t.Fatalf("minute %d: epoch %.17g, want %.17g", minute, state.EpochJ2000S, want)
		}
	}
	for s := 0; s < 86400; s += 7 {
		date := JulianDate{Whole: epoch.Whole, Fraction: float64(s) / 86400.0}
		state, err := satellite.PropagateJulianDate(date)
		if err != nil {
			t.Fatal(err)
		}
		want, err := SplitJulianDateToJ2000Seconds(date)
		if err != nil {
			t.Fatal(err)
		}
		if math.Float64bits(state.EpochJ2000S) != math.Float64bits(want) {
			t.Fatalf("%+v: epoch %.17g, want %.17g", date, state.EpochJ2000S, want)
		}
	}
}
