package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestSP3RebuiltInterpolationFixture(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	const satellite = "G08"
	const epoch = 646272123.5
	position, clock, hasClock, err := product.ObservableState(satellite, epoch)
	if err != nil || !hasClock {
		t.Fatalf("parsed product state at %g has clock %t: %v", epoch, hasClock, err)
	}
	check := func(route string, gotPosition [3]float64, gotClock float64, gotHasClock bool) {
		t.Helper()
		if !gotHasClock {
			t.Errorf("%s dropped the clock", route)
		}
		for axis, want := range position {
			if math.Float64bits(gotPosition[axis]) != math.Float64bits(want) {
				t.Errorf("%s position[%d] = %.17g, want %.17g", route, axis, gotPosition[axis], want)
			}
		}
		if math.Float64bits(gotClock) != math.Float64bits(clock) {
			t.Errorf("%s clock = %.17g, want %.17g", route, gotClock, clock)
		}
	}
	values := orbitalResult[[]PreciseEphemerisSampleV2](t)(product.PreciseSamplesV2())
	samples := orbitalResource[*PreciseEphemerisSamples](t)(BuildPreciseEphemerisSamplesV2(values))
	interpolant := orbitalResource[*PreciseEphemerisInterpolant](t)(BuildPreciseEphemerisInterpolantV2(values))
	for _, route := range []struct {
		name  string
		query func([]string, []float64) ([]ObservableStateRow, error)
	}{{"rebuilt samples", samples.ObservableStates}, {"cached interpolant", interpolant.ObservableStates}} {
		rows := orbitalResult[[]ObservableStateRow](t)(route.query([]string{satellite}, []float64{epoch}))
		if len(rows) != 1 || rows[0].ElementStatus != ObservableStateValid {
			t.Fatalf("%s returned %+v", route.name, rows)
		}
		check(route.name, rows[0].PositionECEFM, rows[0].ClockS, rows[0].HasClock)
	}
	data, _, err := product.ArtifactBytes()
	if err != nil {
		t.Fatal(err)
	}
	artifact, _, err := OpenPreciseInterpolantArtifact(data)
	state := orbitalResource[*PreciseInterpolantArtifact](t)(artifact, err)
	reopened := orbitalResult[SP3State](t)(state.State(satellite, epoch))
	check("reopened store", reopened.PositionM, reopened.ClockS, reopened.HasClock)
}

func TestSP3ScalarInterpolationFixture(t *testing.T) {
	fixture := readPositioningFixture(t, "GAP_G01_20201760000_15M.sp3")
	product := orbitalResource[*SP3](t)(LoadSP3(fixture))
	values := orbitalResult[[]PreciseEphemerisSample](t)(product.PreciseSamples())
	samples := orbitalResource[*PreciseEphemerisSamples](t)(BuildPreciseEphemerisSamples(values))
	interpolant := orbitalResource[*PreciseEphemerisInterpolant](t)(BuildPreciseEphemerisInterpolant(values))
	for _, route := range []struct {
		name  string
		query func([]string, []float64) ([]ObservableStateRow, error)
	}{{"samples", samples.ObservableStates}, {"interpolant", interpolant.ObservableStates}} {
		t.Run(route.name, func(t *testing.T) {
			rows := orbitalResult[[]ObservableStateRow](t)(route.query([]string{"G01"}, []float64{646260300}))
			if len(rows) != 1 || rows[0].ElementStatus != ObservableStateValid {
				t.Fatalf("gap query returned %+v", rows)
			}
			// Regression lock for the default interpolation after scalar epoch conversion.
			want := [3]uint64{0xc17027d8deb41a4e, 0xc16b3800ea3baa94, 0xc16cdd464f736caa}
			for axis, position := range rows[0].PositionECEFM {
				if got := math.Float64bits(position); got != want[axis] {
					t.Errorf("position[%d] bits = %#016x, want %#016x", axis, got, want[axis])
				}
			}
		})
	}
}

func TestSP3InterpolationPolicyFixture(t *testing.T) {
	fixture := readPositioningFixture(t, "GAP_G01_20201760000_15M.sp3")
	const holeMidpointJ2000S = 646260300.0
	var gap []referenceFloat
	if core44 {
		sp3 := referenceField[referenceFields](t, readReferenceFields(t, "rtklib"), "sp3")
		gap = referenceField[[]referenceFloat](t, sp3, "gap_m")
	}
	checkGap := func(route string, position [3]float64) {
		t.Helper()
		if core44 {
			checkReferenceFloats(t, route, position[:], gap)
		}
	}

	// 1. Invalid gap threshold factor (1.0) must return error.
	if _, err := LoadSP3(fixture, WithGapThresholdFactor(1.0)); err == nil {
		t.Fatal("LoadSP3 with factor 1.0 unexpectedly succeeded")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("expected StatusInvalidArgument, got %v", err)
		}
	}
	if _, err := LoadSP3WithOptions(fixture, SP3LoadOptions{GapThresholdFactor: 0.5}); err == nil {
		t.Fatal("LoadSP3 with factor 0.5 unexpectedly succeeded")
	}
	if _, err := LoadSP3(fixture, WithGapThresholdFactor(math.NaN())); err == nil {
		t.Fatal("LoadSP3 with NaN factor unexpectedly succeeded")
	}
	if _, err := LoadSP3(fixture, WithGapThresholdFactor(math.Inf(1))); err == nil {
		t.Fatal("LoadSP3 with Inf factor unexpectedly succeeded")
	}

	// 2. The default factor is also used for continuity diagnostics.
	sp3Default, err := LoadSP3(fixture)
	if err != nil {
		t.Fatalf("LoadSP3 with default factor: %v", err)
	}
	t.Cleanup(func() { _ = sp3Default.Close() })

	defFactor, err := sp3Default.GapThresholdFactor()
	if err != nil {
		t.Fatalf("sp3Default.GapThresholdFactor: %v", err)
	}
	if math.Abs(defFactor-1.5) > 1e-9 {
		t.Fatalf("expected default factor 1.5, got %f", defFactor)
	}

	// The eleven-node RTKLIB stencil spans the missing product epochs.
	midpoint, _, _, stateErr := sp3Default.ObservableState("G01", holeMidpointJ2000S)
	points, _, count, interpErr := sp3Default.Interpolate("G01", []float64{holeMidpointJ2000S})
	wantStatus := ObservableStateGap
	if core44 {
		wantStatus = ObservableStateValid
		rtk := orbitalResult[SP3State](t)(sp3Default.PositionRTKLIB("G01", RTKLIBEpoch{WholeJ2000S: holeMidpointJ2000S}))
		checkGap("RTKLIB", rtk.PositionM)
		checkGap("parsed", orbitalResult[[3]float64](t)(midpoint, stateErr))
		orbitalEqual(t, 1)(count, interpErr)
		checkGap("interpolated", points[0])
	} else if stateErr == nil || interpErr == nil {
		t.Fatal("expected a gap at the missing epoch")
	}

	// 3. Wide factor (13.0) serves hole midpoint with finite position.
	sp3Wide, err := LoadSP3(fixture, WithGapThresholdFactor(13.0))
	if err != nil {
		t.Fatalf("LoadSP3 with factor 13.0: %v", err)
	}
	t.Cleanup(func() { _ = sp3Wide.Close() })

	wideFactor, err := sp3Wide.GapThresholdFactor()
	if err != nil {
		t.Fatalf("sp3Wide.GapThresholdFactor: %v", err)
	}
	if math.Abs(wideFactor-13.0) > 1e-9 {
		t.Fatalf("expected factor 13.0, got %f", wideFactor)
	}

	pos, clk, hasClk, err := sp3Wide.ObservableState("G01", holeMidpointJ2000S)
	if err != nil {
		t.Fatalf("wide factor failed to serve hole midpoint: %v", err)
	}
	if math.IsNaN(pos[0]) || math.IsInf(pos[0], 0) || pos[0] == 0 {
		t.Fatalf("expected finite non-zero position X, got %f", pos[0])
	}
	checkGap("wide parsed", pos)
	_ = clk
	_ = hasClk

	interpolatedPos, interpolatedClk, written, err := sp3Wide.Interpolate("G01", []float64{holeMidpointJ2000S})
	if err != nil {
		t.Fatalf("sp3Wide.Interpolate: %v", err)
	}
	if written != 1 || len(interpolatedPos) != 1 || math.IsNaN(interpolatedPos[0][0]) || interpolatedPos[0][0] == 0 {
		t.Fatalf("expected finite position from interpolate, got %v", interpolatedPos)
	}
	checkGap("wide interpolated", interpolatedPos[0])
	_ = interpolatedClk

	// 4. Physical continuity and residual check options.
	// Factor 1.0 must fail.
	if _, err := sp3Default.ContinuityWithOptions(1, 1.0, SP3ContinuityOptions{GapThresholdFactor: 1.0}); err == nil {
		t.Fatal("ContinuityWithOptions with factor 1.0 unexpectedly succeeded")
	}
	if _, err := sp3Default.CheckContinuityWithOptions(1, 1.0, SP3ContinuityOptions{GapThresholdFactor: 1.0}); err == nil {
		t.Fatal("CheckContinuityWithOptions with factor 1.0 unexpectedly succeeded")
	}

	// Default continuity vs factor 13.0 continuity:
	contDef, err := sp3Default.Continuity(1, 1.0)
	if err != nil {
		t.Fatalf("sp3Default.Continuity default: %v", err)
	}
	contWide, err := sp3Default.ContinuityWithOptions(1, 1.0, SP3ContinuityOptions{GapThresholdFactor: 13.0})
	if err != nil {
		t.Fatalf("sp3Default.ContinuityWithOptions factor 13.0: %v", err)
	}
	if contWide.Defects >= contDef.Defects {
		t.Fatalf("expected factor 13.0 defects (%d) < default defects (%d)", contWide.Defects, contDef.Defects)
	}
	// Check that functional option variant behaves identically.
	contWideFunc, err := sp3Default.Continuity(1, 1.0, WithGapThresholdFactor(13.0))
	if err != nil {
		t.Fatalf("sp3Default.Continuity functional opt 13.0: %v", err)
	}
	if contWideFunc.Defects != contWide.Defects {
		t.Fatalf("defects mismatch between functional and struct options: %d != %d", contWideFunc.Defects, contWide.Defects)
	}

	// 5. Continuity verdict JSON with options.
	if _, err := sp3Default.ContinuityVerdictJSONWithOptions(1, 1.0, holeMidpointJ2000S-100, holeMidpointJ2000S+100, SP3ContinuityOptions{GapThresholdFactor: 1.0}); err == nil {
		t.Fatal("ContinuityVerdictJSONWithOptions with factor 1.0 unexpectedly succeeded")
	}
	jsonBytes, err := sp3Default.ContinuityVerdictJSONWithOptions(1, 1.0, holeMidpointJ2000S-100, holeMidpointJ2000S+100, SP3ContinuityOptions{GapThresholdFactor: 13.0})
	if err != nil {
		t.Fatalf("ContinuityVerdictJSONWithOptions factor 13.0: %v", err)
	}
	var verdictParsed map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &verdictParsed); err != nil {
		t.Fatalf("invalid json from verdict: %v (raw: %s)", err, string(jsonBytes))
	}
	// Also test functional option form.
	jsonBytesFunc, err := sp3Default.ContinuityVerdictJSON(1, 1.0, holeMidpointJ2000S-100, holeMidpointJ2000S+100, WithGapThresholdFactor(13.0))
	if err != nil {
		t.Fatalf("ContinuityVerdictJSON functional opt 13.0: %v", err)
	}
	if len(jsonBytesFunc) == 0 {
		t.Fatal("empty json bytes from functional ContinuityVerdictJSON")
	}

	// 6. PreciseEphemerisSamples with options and GapThresholdFactor getter.
	// Tagged samples preserve the product's epochs for bitwise comparisons.
	canonicalSamples, err := sp3Default.PreciseSamplesV2()
	if err != nil {
		t.Fatalf("sp3Default.PreciseSamplesV2: %v", err)
	}
	if len(canonicalSamples) == 0 {
		t.Fatal("no canonical samples extracted")
	}

	if _, err := BuildPreciseEphemerisSamplesV2(canonicalSamples, WithGapThresholdFactor(1.0)); err == nil {
		t.Fatal("BuildPreciseEphemerisSamplesV2 with factor 1.0 unexpectedly succeeded")
	}

	samplesDef, err := BuildPreciseEphemerisSamplesV2(canonicalSamples)
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisSamplesV2 default: %v", err)
	}
	t.Cleanup(func() { _ = samplesDef.Close() })
	sDefFactor, err := samplesDef.GapThresholdFactor()
	if err != nil {
		t.Fatalf("samplesDef.GapThresholdFactor: %v", err)
	}
	if math.Abs(sDefFactor-1.5) > 1e-9 {
		t.Fatalf("expected samples default factor 1.5, got %f", sDefFactor)
	}
	statesDef, err := samplesDef.ObservableStatesShared([]string{"G01"}, holeMidpointJ2000S)
	if err != nil {
		t.Fatalf("samplesDef.ObservableStatesShared: %v", err)
	}
	orbitalEqual(t, 1)(len(statesDef), nil)
	orbitalEqual(t, wantStatus)(statesDef[0].ElementStatus, nil)
	checkGap("samples", statesDef[0].PositionECEFM)

	// Build samples with factor 13.0.
	samplesWide, err := BuildPreciseEphemerisSamplesV2(canonicalSamples, WithGapThresholdFactor(13.0))
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisSamplesV2 factor 13.0: %v", err)
	}
	t.Cleanup(func() { _ = samplesWide.Close() })
	sWideFactor, err := samplesWide.GapThresholdFactor()
	if err != nil {
		t.Fatalf("samplesWide.GapThresholdFactor: %v", err)
	}
	if math.Abs(sWideFactor-13.0) > 1e-9 {
		t.Fatalf("expected samples factor 13.0, got %f", sWideFactor)
	}
	// At hole midpoint, wide samples query should report Valid.
	statesWide, err := samplesWide.ObservableStatesShared([]string{"G01"}, holeMidpointJ2000S)
	if err != nil {
		t.Fatalf("samplesWide.ObservableStatesShared: %v", err)
	}
	if len(statesWide) != 1 || statesWide[0].ElementStatus != ObservableStateValid || math.IsNaN(statesWide[0].PositionECEFM[0]) {
		t.Fatalf("expected ObservableStateValid for wide samples, got status %v", statesWide[0].ElementStatus)
	}

	checkGap("wide samples", statesWide[0].PositionECEFM)

	// 7. PreciseEphemerisInterpolant with options and GapThresholdFactor getter.
	if _, err := BuildPreciseEphemerisInterpolantV2(canonicalSamples, WithGapThresholdFactor(1.0)); err == nil {
		t.Fatal("BuildPreciseEphemerisInterpolantV2 factor 1.0 unexpectedly succeeded")
	}

	interpDef, err := BuildPreciseEphemerisInterpolantV2(canonicalSamples)
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisInterpolantV2 default: %v", err)
	}
	t.Cleanup(func() { _ = interpDef.Close() })
	iDefFactor, err := interpDef.GapThresholdFactor()
	if err != nil {
		t.Fatalf("interpDef.GapThresholdFactor: %v", err)
	}
	if math.Abs(iDefFactor-1.5) > 1e-9 {
		t.Fatalf("expected interpolant default factor 1.5, got %f", iDefFactor)
	}
	interpStatesDef, err := interpDef.ObservableStates([]string{"G01"}, []float64{holeMidpointJ2000S})
	if err != nil {
		t.Fatalf("interpDef.ObservableStates: %v", err)
	}
	orbitalEqual(t, 1)(len(interpStatesDef), nil)
	orbitalEqual(t, wantStatus)(interpStatesDef[0].ElementStatus, nil)
	checkGap("interpolant", interpStatesDef[0].PositionECEFM)

	interpWide, err := BuildPreciseEphemerisInterpolantV2(canonicalSamples, WithGapThresholdFactor(13.0))
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisInterpolantV2 factor 13.0: %v", err)
	}
	t.Cleanup(func() { _ = interpWide.Close() })
	iWideFactor, err := interpWide.GapThresholdFactor()
	if err != nil {
		t.Fatalf("interpWide.GapThresholdFactor: %v", err)
	}
	if math.Abs(iWideFactor-13.0) > 1e-9 {
		t.Fatalf("expected interpolant factor 13.0, got %f", iWideFactor)
	}
	interpStatesWide, err := interpWide.ObservableStates([]string{"G01"}, []float64{holeMidpointJ2000S})
	if err != nil {
		t.Fatalf("interpWide.ObservableStates: %v", err)
	}
	if len(interpStatesWide) != 1 || interpStatesWide[0].ElementStatus != ObservableStateValid || math.IsNaN(interpStatesWide[0].PositionECEFM[0]) {
		t.Fatalf("expected ObservableStateValid for wide interpolant, got status %v", interpStatesWide[0].ElementStatus)
	}

	checkGap("wide interpolant", interpStatesWide[0].PositionECEFM)

	// 8. PreciseInterpolantArtifact GapThresholdFactor getter.
	artWideBytes, _, err := sp3Wide.ArtifactBytes()
	if err != nil {
		t.Fatalf("sp3Wide.ArtifactBytes: %v", err)
	}
	artWide, _, err := OpenPreciseInterpolantArtifact(artWideBytes)
	if err != nil {
		t.Fatalf("OpenPreciseInterpolantArtifact wide: %v", err)
	}
	t.Cleanup(func() { _ = artWide.Close() })
	artWideFactor, err := artWide.GapThresholdFactor()
	if err != nil {
		t.Fatalf("artWide.GapThresholdFactor: %v", err)
	}
	if math.Abs(artWideFactor-13.0) > 1e-9 {
		t.Fatalf("expected artifact factor 13.0, got %f", artWideFactor)
	}

	artDefBytes, _, err := sp3Default.ArtifactBytes()
	if err != nil {
		t.Fatalf("sp3Default.ArtifactBytes: %v", err)
	}
	artDef, _, err := OpenPreciseInterpolantArtifact(artDefBytes)
	if err != nil {
		t.Fatalf("OpenPreciseInterpolantArtifact default: %v", err)
	}
	t.Cleanup(func() { _ = artDef.Close() })
	artDefFactor, err := artDef.GapThresholdFactor()
	if err != nil {
		t.Fatalf("artDef.GapThresholdFactor: %v", err)
	}
	if math.Abs(artDefFactor-1.5) > 1e-9 {
		t.Fatalf("expected default artifact factor 1.5, got %f", artDefFactor)
	}

	if core44 {
		state := orbitalResult[SP3State](t)
		checkGap("artifact", state(artDef.State("G01", holeMidpointJ2000S)).PositionM)
		checkGap("wide artifact", state(artWide.State("G01", holeMidpointJ2000S)).PositionM)
	}

	// 9. LoadExactSP3WithOptions with invalid factor vs valid factor.
	request, err := NewExactSP3Request(2020, 6, 24, "", "01D", "15M", "GRGS")
	if err != nil {
		t.Fatalf("NewExactSP3Request: %v", err)
	}
	t.Cleanup(func() { _ = request.Close() })

	if _, _, err := LoadExactSP3WithOptions(fixture, request, SP3LoadOptions{GapThresholdFactor: 1.0}); err == nil {
		t.Fatal("LoadExactSP3WithOptions factor 1.0 unexpectedly succeeded")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("expected StatusInvalidArgument for factor 1.0, got %v", err)
		}
	}

	// With factor 13.0, factor check passes and exact validation is evaluated.
	// Since the fixture contains a gap, exact validation correctly detects the gap/sequence mismatch.
	if _, _, err := LoadExactSP3WithOptions(fixture, request, SP3LoadOptions{GapThresholdFactor: 13.0}); err == nil {
		t.Fatal("LoadExactSP3WithOptions on gapped fixture unexpectedly passed exact validation")
	} else {
		var statusErr *StatusError
		if errors.As(err, &statusErr) && statusErr.Code == StatusInvalidArgument && statusErr.Detail == "invalid input: gap_threshold_factor must be finite and greater than 1.0" {
			t.Fatalf("factor 13.0 unexpectedly failed gap threshold factor validation: %v", err)
		}
	}

	// Functional option form of LoadExactSP3.
	if _, _, err := LoadExactSP3(fixture, request, WithGapThresholdFactor(1.0)); err == nil {
		t.Fatal("LoadExactSP3 with functional opt factor 1.0 unexpectedly succeeded")
	}

	// 10. Nil and closed handle safety for all new getters.
	if _, err := (*SP3)(nil).GapThresholdFactor(); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed on nil SP3, got %v", err)
	}
	if _, err := (*PreciseEphemerisSamples)(nil).GapThresholdFactor(); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed on nil PreciseEphemerisSamples, got %v", err)
	}
	if _, err := (*PreciseEphemerisInterpolant)(nil).GapThresholdFactor(); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed on nil PreciseEphemerisInterpolant, got %v", err)
	}
	if _, err := (*PreciseInterpolantArtifact)(nil).GapThresholdFactor(); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed on nil PreciseInterpolantArtifact, got %v", err)
	}

	sp3Temp, err := LoadSP3(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if err := sp3Temp.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := sp3Temp.GapThresholdFactor(); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed on closed SP3, got %v", err)
	}
}
