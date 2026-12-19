//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestOrbitDeterminationValidityInitialStateAndStateSamples(t *testing.T) {
	sp3Bytes, err := os.ReadFile(filepath.Join("testdata", "trimmed.sp3"))
	if err != nil {
		t.Fatalf("read trimmed.sp3: %v", err)
	}
	sp3, err := LoadSP3(sp3Bytes)
	if err != nil {
		t.Fatalf("LoadSP3: %v", err)
	}
	defer func() { _ = sp3.Close() }()

	opts, err := OrbitFitOptionsV2Defaults()
	if err != nil {
		t.Fatalf("OrbitFitOptionsV2Defaults: %v", err)
	}
	opts.Base.ForceModel = PropagationForceModelTwoBody
	env := PropagationEnvironment{}

	// 1. FitSP3PreciseOrbitWithValidity
	rep1, deg1, err := FitSP3PreciseOrbitWithValidity(sp3, "G08", &opts, env, false)
	if err != nil {
		t.Fatalf("FitSP3PreciseOrbitWithValidity: %v", err)
	}
	defer func() { _ = rep1.Close() }()
	if deg1 {
		t.Fatal("expected strict UT1 fit on 2020-06-24 not degraded")
	}
	fits1, err := rep1.Fits()
	if err != nil || len(fits1) != 1 {
		t.Fatalf("rep1.Fits len=%d err=%v", len(fits1), err)
	}
	if math.Float64bits(fits1[0].FitRMS3DM) != 0x406be5654064292e ||
		math.Float64bits(fits1[0].InitialState.PositionKm[0]) != 0x40d998945fd5e2ca ||
		math.Float64bits(fits1[0].InitialState.PositionKm[1]) != 0xc0a78c3796e80144 ||
		math.Float64bits(fits1[0].InitialState.PositionKm[2]) != 0xc0957b29a5150579 {
		t.Fatalf("rep1.Fits[0] bits mismatch: rms=0x%016x pos=(0x%016x,0x%016x,0x%016x)",
			math.Float64bits(fits1[0].FitRMS3DM),
			math.Float64bits(fits1[0].InitialState.PositionKm[0]),
			math.Float64bits(fits1[0].InitialState.PositionKm[1]),
			math.Float64bits(fits1[0].InitialState.PositionKm[2]))
	}
	seed := fits1[0].InitialState

	// 2. FitSP3PreciseOrbitWithInitialState & WithValidity
	rep2, err := FitSP3PreciseOrbitWithInitialState(sp3, "G08", seed, &opts, env)
	if err != nil {
		t.Fatalf("FitSP3PreciseOrbitWithInitialState: %v", err)
	}
	defer func() { _ = rep2.Close() }()
	rep3, deg3, err := FitSP3PreciseOrbitWithInitialStateWithValidity(sp3, "G08", seed, &opts, env, false)
	if err != nil {
		t.Fatalf("FitSP3PreciseOrbitWithInitialStateWithValidity: %v", err)
	}
	defer func() { _ = rep3.Close() }()
	fits2, _ := rep2.Fits()
	fits3, _ := rep3.Fits()
	if deg3 || math.Float64bits(fits2[0].FitRMS3DM) != math.Float64bits(fits3[0].FitRMS3DM) {
		t.Fatalf("seeded strict vs default mismatch: %+v vs %+v (deg=%v)", fits2[0], fits3[0], deg3)
	}

	// 3. FitSP3PreciseOrbits & WithValidity
	rep4, err := FitSP3PreciseOrbits(sp3, []string{"G08", "G10"}, &opts, env)
	if err != nil {
		t.Fatalf("FitSP3PreciseOrbits: %v", err)
	}
	defer func() { _ = rep4.Close() }()
	rep5, deg5, err := FitSP3PreciseOrbitsWithValidity(sp3, []string{"G08", "G10"}, &opts, env, false)
	if err != nil {
		t.Fatalf("FitSP3PreciseOrbitsWithValidity: %v", err)
	}
	defer func() { _ = rep5.Close() }()
	fits4, _ := rep4.Fits()
	fits5, _ := rep5.Fits()
	if deg5 || len(fits4) != 2 || len(fits5) != 2 || math.Float64bits(fits4[0].FitRMS3DM) != math.Float64bits(fits5[0].FitRMS3DM) {
		t.Fatalf("multi SP3 mismatch: deg=%v len=(%d,%d)", deg5, len(fits4), len(fits5))
	}

	// 4. FitAllSP3PreciseOrbits & WithValidity
	rep6, err := FitAllSP3PreciseOrbits(sp3, &opts, env)
	if err != nil {
		t.Fatalf("FitAllSP3PreciseOrbits: %v", err)
	}
	defer func() { _ = rep6.Close() }()
	rep7, deg7, err := FitAllSP3PreciseOrbitsWithValidity(sp3, &opts, env, false)
	if err != nil {
		t.Fatalf("FitAllSP3PreciseOrbitsWithValidity: %v", err)
	}
	defer func() { _ = rep7.Close() }()
	fits6, _ := rep6.Fits()
	fits7, _ := rep7.Fits()
	if deg7 || len(fits6) != 8 || len(fits7) != 8 {
		t.Fatalf("all SP3 count mismatch: deg=%v len=(%d,%d)", deg7, len(fits6), len(fits7))
	}

	// 5. ECEF SP3 fits with validity (nil orientation provider uses embedded TDB provider)
	rep8, deg8, err := FitSP3ECEFPreciseOrbitWithValidity(sp3, "G08", nil, &opts, env, false)
	if err != nil {
		t.Fatalf("FitSP3ECEFPreciseOrbitWithValidity: %v", err)
	}
	defer func() { _ = rep8.Close() }()
	if deg8 {
		t.Fatal("expected ECEF strict fit not degraded")
	}

	rep9, _, err := FitSP3ECEFPreciseOrbitsWithValidity(sp3, []string{"G08", "G10"}, nil, &opts, env, false)
	if err != nil {
		t.Fatalf("FitSP3ECEFPreciseOrbitsWithValidity: %v", err)
	}
	defer func() { _ = rep9.Close() }()
	if f9, _ := rep9.Fits(); len(f9) != 2 {
		t.Fatalf("FitSP3ECEFPreciseOrbitsWithValidity len=%d, want 2", len(f9))
	}

	rep10, _, err := FitAllSP3ECEFPreciseOrbitsWithValidity(sp3, nil, &opts, env, false)
	if err != nil {
		t.Fatalf("FitAllSP3ECEFPreciseOrbitsWithValidity: %v", err)
	}
	defer func() { _ = rep10.Close() }()
	if f10, _ := rep10.Fits(); len(f10) != 8 {
		t.Fatalf("FitAllSP3ECEFPreciseOrbitsWithValidity len=%d, want 8", len(f10))
	}

	// 6. Canonical precise-ephemeris sample fits
	samples, err := sp3.PreciseSamples()
	if err != nil || len(samples) == 0 {
		t.Fatalf("sp3.PreciseSamples len=%d err=%v", len(samples), err)
	}
	rep11, deg11, err := FitPreciseEphemerisSampleOrbitWithValidity(samples, "G08", &opts, env, false)
	if err != nil || deg11 {
		t.Fatalf("FitPreciseEphemerisSampleOrbitWithValidity: deg=%v err=%v", deg11, err)
	}
	defer func() { _ = rep11.Close() }()

	rep12, err := FitPreciseEphemerisSampleOrbitWithInitialState(samples, "G08", seed, &opts, env)
	if err != nil {
		t.Fatalf("FitPreciseEphemerisSampleOrbitWithInitialState: %v", err)
	}
	defer func() { _ = rep12.Close() }()

	rep13, deg13, err := FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity(samples, "G08", seed, &opts, env, false)
	if err != nil || deg13 {
		t.Fatalf("FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity: deg=%v err=%v", deg13, err)
	}
	defer func() { _ = rep13.Close() }()

	rep14, err := FitPreciseEphemerisSampleOrbits(samples, []string{"G08", "G10"}, &opts, env)
	if err != nil {
		t.Fatalf("FitPreciseEphemerisSampleOrbits: %v", err)
	}
	defer func() { _ = rep14.Close() }()

	rep15, deg15, err := FitPreciseEphemerisSampleOrbitsWithValidity(samples, []string{"G08", "G10"}, &opts, env, false)
	if err != nil || deg15 {
		t.Fatalf("FitPreciseEphemerisSampleOrbitsWithValidity: deg=%v err=%v", deg15, err)
	}
	defer func() { _ = rep15.Close() }()

	// 7. Oriented ECEF state-sample fits (build state samples with finite-difference ECEF velocity from trimmed.sp3)
	bySat := make(map[string][]PreciseEphemerisSample)
	for _, s := range samples {
		if s.Satellite == "G08" || s.Satellite == "G10" {
			bySat[s.Satellite] = append(bySat[s.Satellite], s)
		}
	}
	var stateSamples []OrientedPreciseEphemerisStateSample
	for _, sat := range []string{"G08", "G10"} {
		rows := bySat[sat]
		for i := 1; i+1 < len(rows); i++ {
			dt := rows[i+1].EpochJ2000S - rows[i-1].EpochJ2000S
			vel := [3]float64{
				(rows[i+1].PositionECEFM[0] - rows[i-1].PositionECEFM[0]) / dt,
				(rows[i+1].PositionECEFM[1] - rows[i-1].PositionECEFM[1]) / dt,
				(rows[i+1].PositionECEFM[2] - rows[i-1].PositionECEFM[2]) / dt,
			}
			// Convert GPST J2000 seconds to UTC civil date for TimeScalesFromUTC
			// 2020-06-24 10:30:00 GPST + i*900 s (leap seconds GPST-UTC = 18 s on 2020-06-24)
			utcSec := rows[i].EpochJ2000S - 18.0
			// Civil date from J2000 seconds (2020-06-24 10:30:00 GPST is 646266600 s since J2000)
			civil, err := J2000SecondsToCivil(int64(math.Round(utcSec)))
			if err != nil {
				t.Fatalf("J2000SecondsToCivil: %v", err)
			}
			ts, err := TimeScalesFromUTC(civil)
			if err != nil {
				t.Fatalf("TimeScalesFromUTC: %v", err)
			}
			stateSamples = append(stateSamples, OrientedPreciseEphemerisStateSample{
				Sample: PreciseEphemerisStateSample{
					Satellite:      sat,
					TimeScale:      rows[i].TimeScale,
					EpochJ2000S:    rows[i].EpochJ2000S,
					PositionECEFM:  rows[i].PositionECEFM,
					VelocityECEFMS: vel,
					HasClock:       rows[i].HasClock,
					ClockS:         rows[i].ClockS,
					ClockEvent:     rows[i].ClockEvent,
				},
				TimeScales:               ts,
				PolarMotionRad:           [2]float64{0, 0},
				PermissiveOrientationUT1: false,
			})
		}
	}

	rep16, err := FitPreciseEphemerisStateSampleOrbit(stateSamples, "G08", &opts, env)
	if err != nil {
		t.Fatalf("FitPreciseEphemerisStateSampleOrbit: %v", err)
	}
	defer func() { _ = rep16.Close() }()

	rep17, deg17, err := FitPreciseEphemerisStateSampleOrbitWithValidity(stateSamples, "G08", &opts, env, false)
	if err != nil || deg17 {
		t.Fatalf("FitPreciseEphemerisStateSampleOrbitWithValidity: deg=%v err=%v", deg17, err)
	}
	defer func() { _ = rep17.Close() }()

	rep18, err := FitPreciseEphemerisStateSampleOrbits(stateSamples, []string{"G08", "G10"}, &opts, env)
	if err != nil {
		t.Fatalf("FitPreciseEphemerisStateSampleOrbits: %v", err)
	}
	defer func() { _ = rep18.Close() }()

	rep19, deg19, err := FitPreciseEphemerisStateSampleOrbitsWithValidity(stateSamples, []string{"G08", "G10"}, &opts, env, false)
	if err != nil || deg19 {
		t.Fatalf("FitPreciseEphemerisStateSampleOrbitsWithValidity: deg=%v err=%v", deg19, err)
	}
	defer func() { _ = rep19.Close() }()
	if f19, _ := rep19.Fits(); len(f19) != 2 {
		t.Fatalf("FitPreciseEphemerisStateSampleOrbitsWithValidity len=%d, want 2", len(f19))
	}
}

func TestOrbitDeterminationEmptyInputsPreserveTypedOrbitFitError(t *testing.T) {
	sp3Bytes, err := os.ReadFile(filepath.Join("testdata", "trimmed.sp3"))
	if err != nil {
		t.Fatalf("read trimmed.sp3: %v", err)
	}
	sp3, err := LoadSP3(sp3Bytes)
	if err != nil {
		t.Fatalf("LoadSP3: %v", err)
	}
	defer func() { _ = sp3.Close() }()

	samples, err := sp3.PreciseSamples()
	if err != nil {
		t.Fatalf("PreciseSamples: %v", err)
	}

	opts, err := OrbitFitOptionsV2Defaults()
	if err != nil {
		t.Fatalf("OrbitFitOptionsV2Defaults: %v", err)
	}
	opts.Base.ForceModel = PropagationForceModelTwoBody
	env := PropagationEnvironment{}

	assertOrbitFitKind := func(label string, err error, wantKind string) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error, got nil", label)
		}
		var ofErr *OrbitFitError
		if !errors.As(err, &ofErr) {
			t.Fatalf("%s: expected *OrbitFitError, got %T (%v)", label, err, err)
		}
		if ofErr.Family != EngineErrorFamilyOrbitFit || ofErr.Kind != wantKind || ofErr.CaptureError != nil {
			t.Fatalf("%s: got family=%v kind=%q capture=%v, want OrbitFit/%q", label, ofErr.Family, ofErr.Kind, ofErr.CaptureError, wantKind)
		}
	}

	// Empty satellite selections propagate C's typed OrbitFitError(empty_selection).
	_, err = FitSP3PreciseOrbits(sp3, nil, &opts, env)
	assertOrbitFitKind("FitSP3PreciseOrbits(empty sats)", err, "empty_selection")

	_, _, err = FitSP3PreciseOrbitsWithValidity(sp3, nil, &opts, env, false)
	assertOrbitFitKind("FitSP3PreciseOrbitsWithValidity(empty sats)", err, "empty_selection")

	_, _, err = FitSP3ECEFPreciseOrbitsWithValidity(sp3, nil, nil, &opts, env, false)
	assertOrbitFitKind("FitSP3ECEFPreciseOrbitsWithValidity(empty sats)", err, "empty_selection")

	_, err = FitPreciseEphemerisSampleOrbits(samples, nil, &opts, env)
	assertOrbitFitKind("FitPreciseEphemerisSampleOrbits(empty sats)", err, "empty_selection")

	_, err = FitPreciseEphemerisStateSampleOrbits(nil, nil, &opts, env)
	assertOrbitFitKind("FitPreciseEphemerisStateSampleOrbits(empty sats)", err, "empty_selection")

	// Empty sample slices on single-satellite fits propagate typed OrbitFitError(too_few_samples).
	_, _, err = FitPreciseEphemerisSampleOrbitWithValidity(nil, "G08", &opts, env, false)
	assertOrbitFitKind("FitPreciseEphemerisSampleOrbitWithValidity(empty samples)", err, "too_few_samples")

	_, err = FitPreciseEphemerisStateSampleOrbit(nil, "G08", &opts, env)
	assertOrbitFitKind("FitPreciseEphemerisStateSampleOrbit(empty samples)", err, "too_few_samples")

	// Empty sample slices on multi-satellite fits propagate through to C (either
	// returning a typed OrbitFitError or an empty-fits report, never an untyped Go invalidArgument).
	emptySampleRep, err := FitPreciseEphemerisSampleOrbits(nil, []string{"G08"}, &opts, env)
	if err != nil {
		assertOrbitFitKind("FitPreciseEphemerisSampleOrbits(empty samples, [G08])", err, "too_few_samples")
	} else {
		defer func() { _ = emptySampleRep.Close() }()
		if fits, err := emptySampleRep.Fits(); err != nil || len(fits) != 0 {
			t.Fatalf("expected 0 fits, got len=%d err=%v", len(fits), err)
		}
	}

	emptyStateRep, err := FitPreciseEphemerisStateSampleOrbits(nil, []string{"G08"}, &opts, env)
	if err != nil {
		assertOrbitFitKind("FitPreciseEphemerisStateSampleOrbits(empty samples, [G08])", err, "too_few_samples")
	} else {
		defer func() { _ = emptyStateRep.Close() }()
		if fits, err := emptyStateRep.Fits(); err != nil || len(fits) != 0 {
			t.Fatalf("expected 0 state fits, got len=%d err=%v", len(fits), err)
		}
	}
}
