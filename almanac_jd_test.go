//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/binary"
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
		{"StepZero", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, HasStepSeconds: true, TimeToleranceSeconds: 1}},
		{"StepNegative", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, StepSeconds: -60, TimeToleranceSeconds: 1}},
		{"TolZero", AlmanacJDWindow{Start: JulianDate{Whole: 2460300}, End: JulianDate{Whole: 2460400}, Scale: AlmanacTimeScaleTT, StepSeconds: 86400, HasTimeToleranceSeconds: true}},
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

// circularOrbitsSPK returns a kernel of type 2 segments from day start to day end
// (TDB Julian dates). The Sun rests, the Earth goes round it and the Moon round
// the Earth on circles in one plane, with a new moon two days after start and
// synodicDays from one new moon to the next.
func circularOrbitsSPK(t *testing.T, start, end, synodicDays float64) *SPK {
	t.Helper()
	const terms, recordDays, first = 12, 4.0, 513
	const au, moonKm = 149597870.7, 365000.0
	tilt := 23.4392911 * math.Pi / 180
	records := int((end - start) / recordDays)
	size := records*(2+3*terms) + 4
	onCircle := func(radius, angle float64) [3]float64 {
		y := radius * math.Sin(angle)
		return [3]float64{radius * math.Cos(angle), y * math.Cos(tilt), y * math.Sin(tilt)}
	}
	earth := func(day float64) float64 { return 0.5 + 2*math.Pi*day/365.25 }
	segments := []struct {
		target, center int32
		position       func(day float64) [3]float64
	}{
		{3, 0, func(day float64) [3]float64 { return onCircle(au, earth(day)) }},
		{399, 3, func(float64) [3]float64 { return [3]float64{} }},
		{301, 3, func(day float64) [3]float64 {
			return onCircle(moonKm, earth(day)+math.Pi+2*math.Pi*(day-2)/synodicDays)
		}},
		{10, 0, func(float64) [3]float64 { return [3]float64{} }},
	}
	order := binary.LittleEndian
	kernel := make([]byte, 8*(first-1+len(segments)*size))
	number := func(offset int, value float64) { order.PutUint64(kernel[offset:], math.Float64bits(value)) }
	integer := func(offset int, value int32) { order.PutUint32(kernel[offset:], uint32(value)) }
	for i := 16; i < 76; i++ {
		kernel[i] = ' '
	}
	copy(kernel, "DAF/SPK ")
	copy(kernel[88:], "LTL-IEEE")
	for offset, value := range map[int]int32{8: 2, 12: 6, 76: 3, 80: 3, 84: int32(len(kernel)/8 + 1)} {
		integer(offset, value)
	}
	number(2048+16, float64(len(segments)))
	seconds := func(day float64) float64 { return (start + day - 2451545) * 86400 }
	for i, segment := range segments {
		address := first + i*size
		summary := 2048 + 24 + 40*i
		number(summary, seconds(0))
		number(summary+8, seconds(end-start))
		for j, value := range []int32{segment.target, segment.center, 1, 2, int32(address), int32(address + size - 1)} {
			integer(summary+16+4*j, value)
		}
		offset := 8 * (address - 1)
		put := func(value float64) { number(offset, value); offset += 8 }
		for record := range records {
			middle := (float64(record) + 0.5) * recordDays
			put(seconds(middle))
			put(recordDays / 2 * 86400)
			for axis := range 3 {
				for j := range terms {
					sum := 0.0
					for k := range terms {
						node := math.Pi * (float64(k) + 0.5) / terms
						sum += segment.position(middle + recordDays/2*math.Cos(node))[axis] * math.Cos(float64(j)*node)
					}
					if j == 0 {
						sum /= 2
					}
					put(2 * sum / terms)
				}
			}
		}
		for _, value := range []float64{seconds(0), recordDays * 86400, 2 + 3*terms, float64(records)} {
			put(value)
		}
	}
	spk, err := LoadSPK(kernel)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = spk.Close() })
	return spk
}

func TestAlmanacWithSPKAtNegativeJulianDates(t *testing.T) {
	const kernelStart, synodicDays = -1040.0, 29.5
	spk := circularOrbitsSPK(t, kernelStart, kernelStart+100, synodicDays)
	days := func(at JulianDate) float64 { return at.Whole - kernelStart + at.Fraction }
	negative := func(at JulianDate) {
		t.Helper()
		if at.Whole >= 0 || at.Fraction < 0 || at.Fraction >= 1 {
			t.Fatalf("split date %+v", at)
		}
	}
	for _, scale := range []AlmanacTimeScale{AlmanacTimeScaleTT, AlmanacTimeScaleTDB} {
		window := AlmanacJDWindow{
			Start: JulianDate{Whole: kernelStart + 5, Fraction: 0.25}, End: JulianDate{Whole: kernelStart + 45},
			Scale: scale, StepSeconds: 21600, TimeToleranceSeconds: 1,
		}
		phases, err := AlmanacMoonPhasesJD(spk, window)
		if err != nil {
			t.Fatal(err)
		}
		// Quarters follow the new moon of day 2 at 7.375 days each. The first one
		// in the window is the first quarter of day 9.375.
		if len(phases) != 5 {
			t.Fatalf("%d phases: %+v", len(phases), phases)
		}
		for i, phase := range phases {
			negative(phase.Time)
			want := 2 + float64(i+1)*synodicDays/4
			if phase.Kind != MoonPhaseKind((i+1)%4) || math.Abs(days(phase.Time)-want) > 0.01 {
				t.Fatalf("phase %d: kind %v on day %v, want day %v", i, phase.Kind, days(phase.Time), want)
			}
		}
		eclipses, err := AlmanacLunarSolarEclipsesJD(spk, window)
		if err != nil {
			t.Fatal(err)
		}
		// The orbits lie in one plane, so each full and each new moon is an eclipse.
		if len(eclipses) != 2 {
			t.Fatalf("%d eclipses: %+v", len(eclipses), eclipses)
		}
		for i, eclipse := range eclipses {
			negative(eclipse.TimeMaximum)
			if want := 2 + float64(i+1)*synodicDays/2; math.Abs(days(eclipse.TimeMaximum)-want) > 0.01 {
				t.Fatalf("eclipse %d on day %v, want day %v", i, days(eclipse.TimeMaximum), want)
			}
		}
		degrees, err := AlmanacMoonPhaseDegJD(spk, JulianDate{Whole: kernelStart + 9, Fraction: 0.375}, scale)
		if err != nil || math.Abs(degrees-90) > 0.1 {
			t.Fatalf("phase angle at the first quarter: %v (%v)", degrees, err)
		}
		window.Start = JulianDate{Whole: kernelStart - 10}
		_, err = AlmanacMoonPhasesJD(spk, window)
		requireStatusCode(t, "before the kernel", err, StatusSolve)
	}

	// The Sun moves 360 degrees in 365.25 days, so a year of the kernel has each
	// season once, a quarter of a year apart.
	year := circularOrbitsSPK(t, kernelStart, kernelStart+400, synodicDays)
	seasons, err := AlmanacSeasonsJD(year, AlmanacJDWindow{
		Start: JulianDate{Whole: kernelStart + 1}, End: JulianDate{Whole: kernelStart + 366, Fraction: 0.25},
		Scale: AlmanacTimeScaleTT, StepSeconds: 86400, TimeToleranceSeconds: 1,
	})
	if err != nil || len(seasons) != 4 {
		t.Fatalf("seasons: %+v (%v)", seasons, err)
	}
	for i, season := range seasons {
		negative(season.Time)
		if i > 0 && math.Abs(days(season.Time)-days(seasons[i-1].Time)-365.25/4) > 0.3 {
			t.Fatalf("seasons: %+v", seasons)
		}
	}
}
