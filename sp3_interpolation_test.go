package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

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
	canonicalSamples, err := sp3Default.PreciseSamples()
	if err != nil {
		t.Fatalf("sp3Default.PreciseSamples: %v", err)
	}
	if len(canonicalSamples) == 0 {
		t.Fatal("no canonical samples extracted")
	}

	if _, err := BuildPreciseEphemerisSamplesWithOptions(canonicalSamples, SP3InterpolationOptions{GapThresholdFactor: 1.0}); err == nil {
		t.Fatal("BuildPreciseEphemerisSamplesWithOptions with factor 1.0 unexpectedly succeeded")
	}

	samplesDef, err := BuildPreciseEphemerisSamples(canonicalSamples)
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisSamples default: %v", err)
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
	samplesWide, err := BuildPreciseEphemerisSamplesWithOptions(canonicalSamples, SP3InterpolationOptions{GapThresholdFactor: 13.0})
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisSamplesWithOptions factor 13.0: %v", err)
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
	if _, err := BuildPreciseEphemerisInterpolantWithOptions(canonicalSamples, SP3InterpolationOptions{GapThresholdFactor: 1.0}); err == nil {
		t.Fatal("BuildPreciseEphemerisInterpolantWithOptions factor 1.0 unexpectedly succeeded")
	}

	interpDef, err := BuildPreciseEphemerisInterpolant(canonicalSamples)
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisInterpolant default: %v", err)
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

	interpWide, err := BuildPreciseEphemerisInterpolantWithOptions(canonicalSamples, SP3InterpolationOptions{GapThresholdFactor: 13.0})
	if err != nil {
		t.Fatalf("BuildPreciseEphemerisInterpolantWithOptions factor 13.0: %v", err)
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
