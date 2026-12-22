//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestAlmanacJDFixture(t *testing.T) {
	at := JulianDate{Whole: 2460409.0, Fraction: 0.254667}
	phaseTT, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScaleTT)
	if err != nil {
		t.Fatal(err)
	}
	if bits := math.Float64bits(phaseTT); bits != 0x3fa767d05870f400 {
		t.Fatalf("AlmanacMoonPhaseDegJD(TT) = 0x%016x, want 0x3fa767d05870f400", bits)
	}
	phaseTDB, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScaleTDB)
	if err != nil {
		t.Fatal(err)
	}
	if bits := math.Float64bits(phaseTDB); bits != 0x3fa767c761cffc00 {
		t.Fatalf("AlmanacMoonPhaseDegJD(TDB) = 0x%016x, want 0x3fa767c761cffc00", bits)
	}

	seasons, err := AlmanacSeasonsJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460310.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460676.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          86400.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 4 ||
		seasons[0].Kind != MarchEquinox ||
		math.Float64bits(seasons[0].Time.Whole) != 0x4142c57280000000 ||
		math.Float64bits(seasons[0].Time.Fraction) != 0x3fe411b762000000 {
		t.Fatalf("AlmanacSeasonsJD mismatch: len=%d s0=%+v", len(seasons), seasons[0])
	}

	phases, err := AlmanacMoonPhasesJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460310.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460350.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTDB,
		StepSeconds:          21600.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(phases) != 5 ||
		phases[0].Kind != LastQuarterMoon ||
		math.Float64bits(phases[0].Time.Whole) != 0x4142c54c80000000 ||
		math.Float64bits(phases[0].Time.Fraction) != 0x3fe4e49deea768b0 {
		t.Fatalf("AlmanacMoonPhasesJD mismatch: len=%d m0=%+v", len(phases), phases[0])
	}

	eclipses, err := AlmanacLunarSolarEclipsesJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460310.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460676.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          3600.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(eclipses) != 4 ||
		math.Float64bits(eclipses[0].TimeMaximum.Whole) != 0x4142c57500000000 ||
		math.Float64bits(eclipses[0].TimeMaximum.Fraction) != 0x3fe9bece4c9c2ba1 ||
		math.Float64bits(eclipses[0].Magnitude) != 0x3fee4872b65e8e58 ||
		math.Float64bits(eclipses[0].Gamma) != 0x0000000000000000 {
		t.Fatalf("AlmanacLunarSolarEclipsesJD mismatch: len=%d e0=%+v", len(eclipses), eclipses[0])
	}

	// Non-nil SPK kernel (DE421 excerpt observe_de.bsp) pinned bit-for-bit on December 2023 solstice,
	// plus out-of-coverage and missing-body error paths.
	spkBytes, err := os.ReadFile(filepath.Join("testdata", "spk", "observe_de.bsp"))
	if err != nil {
		t.Fatal(err)
	}
	spk, err := LoadSPK(spkBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = spk.Close() })

	decWin := AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460280.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460320.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          86400.0,
		TimeToleranceSeconds: 1e-3,
	}
	spkSeasons, err := AlmanacSeasonsJD(spk, decWin)
	if err != nil {
		t.Fatal(err)
	}
	if len(spkSeasons) != 1 ||
		spkSeasons[0].Kind != DecemberSolstice ||
		math.Float64bits(spkSeasons[0].Time.Whole) != 0x4142c54600000000 ||
		math.Float64bits(spkSeasons[0].Time.Fraction) != 0x3fe4a23c16000000 {
		t.Fatalf("AlmanacSeasonsJD(SPK) mismatch: len=%d s0=%+v", len(spkSeasons), spkSeasons)
	}
	analyticDec, err := AlmanacSeasonsJD(nil, decWin)
	if err != nil || len(analyticDec) != 1 {
		t.Fatalf("AlmanacSeasonsJD(nil, decWin) = (%+v, %v)", analyticDec, err)
	}
	if math.Float64bits(spkSeasons[0].Time.Fraction) == math.Float64bits(analyticDec[0].Time.Fraction) {
		t.Fatal("expected SPK December solstice to differ from analytic model")
	}
	if _, err := AlmanacSeasonsJD(spk, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460370.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460410.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          86400.0,
		TimeToleranceSeconds: 1e-3,
	}); err == nil {
		t.Fatal("expected coverage error when SPK window extends past observe_de.bsp")
	}
	if _, err := AlmanacMoonPhaseDegJD(spk, JulianDate{Whole: 2460300.0, Fraction: 0.5}, AlmanacTimeScaleTT); err == nil {
		t.Fatal("expected missing Moon body error for observe_de.bsp")
	}

	// Dates at the start of the analytic series, the year 1800, pinned bit-for-bit across all four split-JD entry points.
	earlyPhase, err := AlmanacMoonPhaseDegJD(nil, JulianDate{Whole: 2378500.0, Fraction: 0.25}, AlmanacTimeScaleTT)
	if err != nil || math.Float64bits(earlyPhase) != 0x405b5f516c74bd60 {
		t.Fatalf("1800 AlmanacMoonPhaseDegJD = (0x%016x, %v), want 0x405b5f516c74bd60", math.Float64bits(earlyPhase), err)
	}
	earlySeasons, err := AlmanacSeasonsJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2378500.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2378870.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          86400.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil || len(earlySeasons) != 4 ||
		earlySeasons[0].Kind != MarchEquinox ||
		math.Float64bits(earlySeasons[0].Time.Whole) != 0x414225a780000000 ||
		math.Float64bits(earlySeasons[0].Time.Fraction) != 0x3fd67082f4000000 {
		t.Fatalf("1800 AlmanacSeasonsJD mismatch: len=%d s0=%+v err=%v", len(earlySeasons), earlySeasons, err)
	}
	earlyPhases, err := AlmanacMoonPhasesJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2378500.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2378540.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTDB,
		StepSeconds:          21600.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil || len(earlyPhases) != 5 ||
		earlyPhases[2].Kind != NewMoon ||
		math.Float64bits(earlyPhases[2].Time.Whole) != 0x4142258c00000000 ||
		math.Float64bits(earlyPhases[2].Time.Fraction) != 0x3fe448ac358ae3f1 {
		t.Fatalf("1800 AlmanacMoonPhasesJD mismatch: len=%d phases=%+v err=%v", len(earlyPhases), earlyPhases, err)
	}
	earlyEclipses, err := AlmanacLunarSolarEclipsesJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2378500.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2378870.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          3600.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil || len(earlyEclipses) != 4 ||
		math.Float64bits(earlyEclipses[1].TimeMaximum.Whole) != 0x414225b880000000 ||
		math.Float64bits(earlyEclipses[1].TimeMaximum.Fraction) != 0x3fe0e62590d8e6f6 ||
		math.Float64bits(earlyEclipses[1].Magnitude) != 0x3fef104cf9609c8c ||
		math.Float64bits(earlyEclipses[1].Gamma) != 0x3fe6403e8b8f4937 {
		t.Fatalf("1800 AlmanacLunarSolarEclipsesJD mismatch: len=%d eclipses=%+v err=%v", len(earlyEclipses), earlyEclipses, err)
	}

	// Invalid scale, invalid windows (Start > End, non-positive step/tolerance, NaN), and closed SPK handle errors.
	if _, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScale(99)); err == nil {
		t.Fatal("expected invalid time scale error")
	}
	if _, err := AlmanacMoonPhaseDegJD(nil, JulianDate{Whole: math.NaN(), Fraction: 0.0}, AlmanacTimeScaleTT); err == nil {
		t.Fatal("expected error for NaN JulianDate")
	}
	for _, tc := range []struct {
		name string
		win  AlmanacJDWindow
	}{
		{"Start>End", AlmanacJDWindow{Start: JulianDate{Whole: 2460400}, End: JulianDate{Whole: 2460300}, Scale: AlmanacTimeScaleTT, StepSeconds: 86400, TimeToleranceSeconds: 1}},
		{"StepZero", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, StepSeconds: 0, TimeToleranceSeconds: 1}},
		{"StepNegative", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, StepSeconds: -60, TimeToleranceSeconds: 1}},
		{"TolZero", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, StepSeconds: 86400, TimeToleranceSeconds: 0}},
		{"NaNStep", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, StepSeconds: math.NaN(), TimeToleranceSeconds: 1}},
	} {
		if _, err := AlmanacSeasonsJD(nil, tc.win); err == nil {
			t.Fatalf("AlmanacSeasonsJD(%s): expected error", tc.name)
		}
		if _, err := AlmanacMoonPhasesJD(nil, tc.win); err == nil {
			t.Fatalf("AlmanacMoonPhasesJD(%s): expected error", tc.name)
		}
		if _, err := AlmanacLunarSolarEclipsesJD(nil, tc.win); err == nil {
			t.Fatalf("AlmanacLunarSolarEclipsesJD(%s): expected error", tc.name)
		}
	}
	closedSPK := &SPK{}
	if _, err := AlmanacMoonPhaseDegJD(closedSPK, at, AlmanacTimeScaleTT); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SPK err = %v, want ErrClosed", err)
	}
}

func TestAnalyticAlmanacRefusesDatesOutsideItsSeries(t *testing.T) {
	const first, last = 2378495.0, 2524595.0
	window := AlmanacJDWindow{Scale: AlmanacTimeScaleTT, StepSeconds: 21600, TimeToleranceSeconds: 1}
	calls := map[string]func(AlmanacJDWindow) error{
		"seasons":  func(w AlmanacJDWindow) error { _, err := AlmanacSeasonsJD(nil, w); return err },
		"phases":   func(w AlmanacJDWindow) error { _, err := AlmanacMoonPhasesJD(nil, w); return err },
		"eclipses": func(w AlmanacJDWindow) error { _, err := AlmanacLunarSolarEclipsesJD(nil, w); return err },
	}
	for name, call := range calls {
		for _, w := range [][2]JulianDate{
			{{Whole: first}, {Whole: first + 30}}, {{Whole: last - 30}, {Whole: last}},
		} {
			window.Start, window.End = w[0], w[1]
			if err := call(window); err != nil {
				t.Fatalf("%s from %v to %v: %v", name, w[0], w[1], err)
			}
		}
		for _, w := range [][2]JulianDate{
			{{Whole: first - 1, Fraction: 0.99}, {Whole: first + 30}},
			{{Whole: last - 30}, {Whole: last, Fraction: 0.01}},
			{{Whole: -1000}, {Whole: -960}},
		} {
			window.Start, window.End = w[0], w[1]
			st := requireStatusCode(t, name, call(window), StatusInvalidArgument)
			if st.Engine == nil || st.Engine.Family != EngineErrorFamilyAlmanac || st.Engine.Kind != "invalid_input" {
				t.Fatalf("%s from %v to %v: engine error %+v", name, w[0], w[1], st.Engine)
			}
		}
	}
	for _, at := range []float64{first, last} {
		if _, err := AlmanacMoonPhaseDegJD(nil, JulianDate{Whole: at}, AlmanacTimeScaleTT); err != nil {
			t.Fatalf("phase at %v: %v", at, err)
		}
	}
	for _, at := range []JulianDate{{Whole: first - 1, Fraction: 0.99}, {Whole: last, Fraction: 0.01}} {
		_, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScaleTT)
		requireStatusCode(t, "phase", err, StatusInvalidArgument)
	}
}
