//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

// pppEngineRefusal asserts that err carries a typed engine error of the given
// family and kind and returns it.
func pppEngineRefusal(t *testing.T, err error, family EngineErrorFamily, kind string) *EngineError {
	t.Helper()
	var status *StatusError
	if !errors.As(err, &status) {
		t.Fatalf("error = %v, want a StatusError", err)
	}
	if status.Code != StatusInvalidArgument {
		t.Fatalf("status code = %d, want invalid argument", status.Code)
	}
	engine := status.EngineError()
	if engine == nil {
		t.Fatalf("status %v has no engine error", status)
	}
	if engine.Family != family || engine.Kind != kind {
		t.Fatalf("engine error = %s/%s, want family %d kind %s", engine.FamilyName, engine.Kind, family, kind)
	}
	return engine
}

// pppFieldRefusal checks the field and reason of a field-level refusal.
func pppFieldRefusal(t *testing.T, err error, family EngineErrorFamily, kind, field, reason string) {
	t.Helper()
	engine := pppEngineRefusal(t, err, family, kind)
	var fields struct {
		Field  string `json:"field"`
		Reason string `json:"reason"`
	}
	if decodeErr := engine.UnmarshalFields(&fields); decodeErr != nil {
		t.Fatal(decodeErr)
	}
	if fields.Field != field || (reason != "" && fields.Reason != reason) {
		t.Fatalf("refusal field = %q reason = %q, want %q / %q", fields.Field, fields.Reason, field, reason)
	}
}

func pppZeroDual() PPPDualFrequencyObservation {
	return PPPDualFrequencyObservation{SatelliteID: "G01", AmbiguityID: "G01", F1Hz: 1575420000, F2Hz: 1227600000}
}

func pppSampleDual() PPPDualFrequencyObservation {
	return PPPDualFrequencyObservation{SatelliteID: "G01", AmbiguityID: "G01", P1M: 20000002, P2M: 20000000, Phi1Cycles: 110000000, Phi2Cycles: 85000000, F1Hz: 1575420000, F2Hz: 1227600000}
}

func TestPPPAdvancedOptionsRequireFieldNames(t *testing.T) {
	for _, options := range []any{PPPCycleSlipConfig{}, PPPGeometryFreeUpdateOptions{}, PPPWideLanePrepOptions{}, PPPRAIMConfig{}, PPPKinematicDynamics{}, PPPKinematicStateValues{}} {
		typ := reflect.TypeOf(options)
		if field, exists := typ.FieldByName("_"); !exists || field.IsExported() {
			t.Errorf("%s permits positional literals", typ)
		}
	}
}

func TestPPPCycleSlipDefaultsCombinationsAndTexts(t *testing.T) {
	config, err := DefaultPPPCycleSlipConfig()
	if err != nil {
		t.Fatal(err)
	}
	if config != (PPPCycleSlipConfig{MelbourneWubbenaThresholdCycles: 4, GeometryFreeThresholdM: 0.05, MinimumArcLength: 2, RunningStatisticKFactor: 4, MaximumGapS: 300}) {
		t.Fatalf("cycle-slip defaults = %+v", config)
	}
	if err := config.Validate(); err != nil {
		t.Fatalf("default validation = %v", err)
	}
	for _, combination := range []func(PPPDualFrequencyObservation) (float64, error){PPPGeometryFreeM, PPPMelbourneWubbenaCycles} {
		value, err := combination(pppZeroDual())
		if err != nil || math.Float64bits(value) != 0 {
			t.Fatalf("zero-observation combination = %v, %v", value, err)
		}
	}
	bad := pppZeroDual()
	bad.F1Hz = 0
	_, err = PPPGeometryFreeM(bad)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPCycleSlip, "invalid_frequency")
	config.MinimumArcLength = 0
	refusal := pppEngineRefusal(t, config.Validate(), EngineErrorFamilyPPPCycleSlip, "invalid_config")
	var cause struct {
		Cause struct {
			Kind string `json:"kind"`
		} `json:"cause"`
	}
	if err := refusal.UnmarshalFields(&cause); err != nil || cause.Cause.Kind != "invalid_minimum_arc_length" {
		t.Fatalf("configuration cause = %+v, %v", cause, err)
	}

	wantConfigTexts := []string{
		"Melbourne-Wubbena threshold must be positive and finite",
		"geometry-free threshold must be positive and finite",
		"minimum arc length must be nonzero",
		"running-statistic k-factor must be positive and finite",
		"maximum gap must be positive and finite",
	}
	for index, want := range wantConfigTexts {
		kind := PPPCycleSlipConfigErrorKind(index)
		text, err := kind.Text()
		if err != nil || text != want {
			t.Fatalf("configuration text %d = %q, %v", index, text, err)
		}
		converted, err := PPPCycleSlipErrorFromConfig(kind)
		if err != nil || converted != (PPPCycleSlipConvertedError{Kind: PPPCycleSlipErrorInvalidConfig, HasConfigCause: true, ConfigCause: kind}) {
			t.Fatalf("configuration conversion %d = %+v, %v", index, converted, err)
		}
	}
	if text, err := PPPCycleSlipErrorInvalidConfig.Text(); err != nil || text != "invalid cycle-slip config: minimum arc length must be nonzero" {
		t.Fatalf("cycle-slip text = %q, %v", text, err)
	}
	if text, err := PPPCycleSlipErrorEpochsNotOrdered.Text(); err != nil || text != "cycle-slip epochs must be time ordered" {
		t.Fatalf("cycle-slip text = %q, %v", text, err)
	}
	wantCarrier := map[PPPCycleSlipCarrierPhaseErrorKind]PPPCycleSlipErrorKind{
		PPPCycleSlipCarrierPhaseErrorEqualFrequencies:   PPPCycleSlipErrorEqualFrequencies,
		PPPCycleSlipCarrierPhaseErrorInvalidFrequency:   PPPCycleSlipErrorInvalidFrequency,
		PPPCycleSlipCarrierPhaseErrorInvalidObservation: PPPCycleSlipErrorNonFiniteObservation,
		PPPCycleSlipCarrierPhaseErrorInvalidThreshold:   PPPCycleSlipErrorInvalidConfig,
	}
	for kind, want := range wantCarrier {
		converted, err := PPPCycleSlipErrorFromCarrierPhase(kind)
		if err != nil || converted.Kind != want {
			t.Fatalf("carrier conversion %d = %+v, %v", kind, converted, err)
		}
	}
	for _, unknown := range []func() error{
		func() error { _, err := PPPCycleSlipConfigErrorKind(5).Text(); return err },
		func() error { _, err := PPPCycleSlipErrorKind(6).Text(); return err },
		func() error { _, err := PPPCycleSlipErrorFromConfig(5); return err },
		func() error { _, err := PPPCycleSlipErrorFromCarrierPhase(4); return err },
	} {
		var status *StatusError
		if err := unknown(); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
			t.Fatalf("unknown kind error = %v", err)
		}
	}
}

func TestPPPRunningStatisticAndSatelliteState(t *testing.T) {
	statistic, err := NewPPPRunningMeanVariance()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, statistic)
	empty, err := NewPPPRunningMeanVariance()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, empty)
	for _, value := range []float64{1, 3} {
		if err := statistic.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	info, err := statistic.Info()
	if err != nil {
		t.Fatal(err)
	}
	if info != (PPPRunningMeanVarianceInfo{SampleCount: 2, Mean: 2, Variance: 2, HasStandardDeviation: true, StandardDeviation: math.Sqrt2}) {
		t.Fatalf("running statistic = %+v", info)
	}
	if equal, err := statistic.Equal(statistic); err != nil || !equal {
		t.Fatalf("running statistic self equality = %v, %v", equal, err)
	}
	if equal, err := statistic.Equal(empty); err != nil || equal {
		t.Fatalf("running statistic inequality = %v, %v", equal, err)
	}

	config, err := DefaultPPPCycleSlipConfig()
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewPPPSatelliteCycleSlipState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	fresh, err := NewPPPSatelliteCycleSlipState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, fresh)
	if previous, err := state.PreviousEpoch(); err != nil || previous != nil {
		t.Fatalf("empty state previous epoch = %v, %v", previous, err)
	}
	wide, err := UpdatePPPMelbourneWubbena(state, pppZeroDual(), config)
	if err != nil || wide != (PPPMelbourneWubbenaUpdate{}) {
		t.Fatalf("Melbourne-Wubbena update = %+v, %v", wide, err)
	}
	snapshot, err := state.Info()
	if err != nil || snapshot.MelbourneWubbena.SampleCount != 1 || !snapshot.HasPreviousMelbourneWubbenaCycles {
		t.Fatalf("state after Melbourne-Wubbena update = %+v, %v", snapshot, err)
	}
	exact, err := NewExactEpoch(10, 25)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, exact)
	free, err := UpdatePPPGeometryFree(state, pppZeroDual(), PPPGeometryFreeUpdateOptions{HasEpochTimeS: true, EpochTimeS: 10, Epoch: exact}, config)
	if err != nil || free != (PPPGeometryFreeUpdate{}) {
		t.Fatalf("geometry-free update = %+v, %v", free, err)
	}
	snapshot, err = state.Info()
	if err != nil || !snapshot.HasPreviousEpochTimeS || snapshot.PreviousEpochTimeS != 10 || !snapshot.HasPreviousEpoch || !snapshot.HasPreviousGeometryFreeM {
		t.Fatalf("state after geometry-free update = %+v, %v", snapshot, err)
	}
	previous, err := state.PreviousEpoch()
	if err != nil || previous == nil {
		t.Fatalf("previous epoch = %v, %v", previous, err)
	}
	closeAfterTest(t, previous)
	if equal, err := previous.Equal(exact); err != nil || !equal {
		t.Fatalf("previous epoch equality = %v, %v", equal, err)
	}
	if equal, err := state.Equal(fresh); err != nil || equal {
		t.Fatalf("advanced state equals a fresh state: %v, %v", equal, err)
	}
	_, err = UpdatePPPGeometryFree(state, pppZeroDual(), PPPGeometryFreeUpdateOptions{HasEpochTimeS: true, EpochTimeS: 5}, config)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPCycleSlip, "epochs_not_ordered")
	invalid := config
	invalid.MinimumArcLength = 0
	_, err = UpdatePPPMelbourneWubbena(state, pppZeroDual(), invalid)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPCycleSlip, "invalid_config")
	if err := state.ResetArc(); err != nil {
		t.Fatal(err)
	}
	snapshot, err = state.Info()
	if err != nil || snapshot.MelbourneWubbena.SampleCount != 0 || snapshot.HasPreviousGeometryFreeM {
		t.Fatalf("state after reset = %+v, %v", snapshot, err)
	}

	// A second arc with only a seconds coordinate, as the time-only form.
	timed, err := NewPPPSatelliteCycleSlipState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, timed)
	first, err := UpdatePPPGeometryFree(timed, pppSampleDual(), PPPGeometryFreeUpdateOptions{HasEpochTimeS: true, EpochTimeS: 30}, config)
	if err != nil || first.Slip || first.Reset {
		t.Fatalf("first geometry-free update = %+v, %v", first, err)
	}
	direct, err := PPPGeometryFreeM(pppSampleDual())
	if err != nil || math.Float64bits(direct) != math.Float64bits(first.GeometryFreeM) {
		t.Fatalf("geometry-free value = %.17g, update reported %.17g (%v)", direct, first.GeometryFreeM, err)
	}
	_, err = UpdatePPPGeometryFree(timed, pppSampleDual(), PPPGeometryFreeUpdateOptions{HasEpochTimeS: true, EpochTimeS: 20}, config)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPCycleSlip, "epochs_not_ordered")
}

func TestPPPCycleSlipDetectionAndValueEquality(t *testing.T) {
	config, err := DefaultPPPCycleSlipConfig()
	if err != nil {
		t.Fatal(err)
	}
	exact, err := NewExactEpoch(10, 25)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, exact)
	epoch := PPPDualFrequencyEpoch{HasGapTimeS: true, GapTimeS: 10, GapEpoch: exact, Observations: []PPPDualFrequencyObservation{pppZeroDual()}}
	detection, err := DetectPPPCycleSlips([]PPPDualFrequencyEpoch{epoch}, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, detection)
	flags, err := detection.Epochs()
	if err != nil {
		t.Fatal(err)
	}
	want := []PPPCycleSlipFlagEpoch{{HasGapTimeS: true, GapTimeS: 10, HasGapEpoch: true, Observations: []PPPCycleSlipFlagObservation{{SatelliteID: "G01", Reasons: []PPPCycleSlipReason{}}}}}
	if !reflect.DeepEqual(flags, want) {
		t.Fatalf("detection = %+v", flags)
	}
	returned, err := detection.GapEpoch(0)
	if err != nil || returned == nil {
		t.Fatalf("gap epoch = %v, %v", returned, err)
	}
	closeAfterTest(t, returned)
	if equal, err := returned.Equal(exact); err != nil || !equal {
		t.Fatalf("gap epoch equality = %v, %v", equal, err)
	}
	if _, err := detection.GapEpoch(1); err == nil {
		t.Fatal("out-of-range gap epoch was accepted")
	}

	// A loss-of-lock bit and a large phase step on the second epoch.
	stepped := pppZeroDual()
	stepped.HasLLI1, stepped.LLI1, stepped.Phi1Cycles = true, 1, 100
	slipped, err := DetectPPPCycleSlips([]PPPDualFrequencyEpoch{
		{HasGapTimeS: true, GapTimeS: 0, Observations: []PPPDualFrequencyObservation{pppZeroDual()}},
		{HasGapTimeS: true, GapTimeS: 30, Observations: []PPPDualFrequencyObservation{stepped}},
	}, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, slipped)
	slippedFlags, err := slipped.Epochs()
	if err != nil || len(slippedFlags) != 2 || slippedFlags[0].Observations[0].Slip || !slippedFlags[1].Observations[0].Slip {
		t.Fatalf("slipped detection = %+v, %v", slippedFlags, err)
	}
	reasons := slippedFlags[1].Observations[0].Reasons
	if len(reasons) == 0 || reasons[0] != PPPCycleSlipReasonLLI {
		t.Fatalf("slip reasons = %v", reasons)
	}
	if missing, err := slipped.GapEpoch(0); err != nil || missing != nil || slippedFlags[0].HasGapEpoch {
		t.Fatalf("absent gap epoch = %v, %v", missing, err)
	}
	if equal, err := detection.Equal(detection); err != nil || !equal {
		t.Fatalf("detection self equality = %v, %v", equal, err)
	}
	if equal, err := detection.Equal(slipped); err != nil || equal {
		t.Fatalf("detection inequality = %v, %v", equal, err)
	}

	_, err = DetectPPPCycleSlips([]PPPDualFrequencyEpoch{
		{HasGapTimeS: true, GapTimeS: 30, Observations: []PPPDualFrequencyObservation{pppZeroDual()}},
		{HasGapTimeS: true, GapTimeS: 0, Observations: []PPPDualFrequencyObservation{pppZeroDual()}},
	}, config)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPCycleSlip, "epochs_not_ordered")

	if equal, err := pppZeroDual().Equal(pppZeroDual()); err != nil || !equal {
		t.Fatalf("observation equality = %v, %v", equal, err)
	}
	if equal, err := pppZeroDual().Equal(stepped); err != nil || equal {
		t.Fatalf("observation inequality = %v, %v", equal, err)
	}
	if equal, err := epoch.Equal(epoch); err != nil || !equal {
		t.Fatalf("epoch equality = %v, %v", equal, err)
	}
	withoutExact := epoch
	withoutExact.GapEpoch = nil
	if equal, err := epoch.Equal(withoutExact); err != nil || equal {
		t.Fatalf("epoch inequality = %v, %v", equal, err)
	}

	closed, err := NewExactEpoch(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := DetectPPPCycleSlips([]PPPDualFrequencyEpoch{{GapEpoch: closed}}, config); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed exact epoch error = %v", err)
	}
	embedded := pppZeroDual()
	embedded.SatelliteID = "G\x0001"
	if _, err := PPPGeometryFreeM(embedded); err == nil {
		t.Fatal("embedded NUL in a satellite ID was accepted")
	}
}

func TestPPPFloatTaggingAndWideLanePreparation(t *testing.T) {
	slip, err := CycleSlipOptionsDefault()
	if err != nil {
		t.Fatal(err)
	}
	if slip != (CycleSlipOptions{GFThresholdM: 0.05, MWThresholdCycles: 4, MinArcGapS: 300}) {
		t.Fatalf("cycle-slip options = %+v", slip)
	}
	untested := PPPFloatCycleSlipObservation{SatelliteID: "G01", AmbiguityID: "arc"}
	floatEpoch := PPPFloatCycleSlipEpoch{HasGapTimeS: true, Observations: []PPPFloatCycleSlipObservation{untested}}
	tags, err := SplitPPPFloatCycleSlipEpochs([]PPPFloatCycleSlipEpoch{floatEpoch}, slip)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, tags)
	rows, err := tags.Epochs()
	if err != nil || !reflect.DeepEqual(rows, [][]PPPFloatCycleSlipTag{{{SatelliteID: "G01", AmbiguityID: "arc"}}}) {
		t.Fatalf("tags = %+v, %v", rows, err)
	}
	raw := pppZeroDual()
	tested := PPPFloatCycleSlipObservation{SatelliteID: "G01", AmbiguityID: "G01", Raw: &raw}
	testedTags, err := SplitPPPFloatCycleSlipEpochs([]PPPFloatCycleSlipEpoch{{HasGapTimeS: true, Observations: []PPPFloatCycleSlipObservation{tested}}}, slip)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, testedTags)
	testedRows, err := testedTags.Epochs()
	if err != nil || !reflect.DeepEqual(testedRows, [][]PPPFloatCycleSlipTag{{{SatelliteID: "G01", AmbiguityID: "G01"}}}) {
		t.Fatalf("tested tags = %+v, %v", testedRows, err)
	}
	if equal, err := tags.Equal(tags); err != nil || !equal {
		t.Fatalf("tag self equality = %v, %v", equal, err)
	}
	if equal, err := tags.Equal(testedTags); err != nil || equal {
		t.Fatalf("tag inequality = %v, %v", equal, err)
	}
	if equal, err := untested.Equal(untested); err != nil || !equal {
		t.Fatalf("float observation equality = %v, %v", equal, err)
	}
	if equal, err := untested.Equal(tested); err != nil || equal {
		t.Fatalf("float observation inequality = %v, %v", equal, err)
	}
	if equal, err := floatEpoch.Equal(floatEpoch); err != nil || !equal {
		t.Fatalf("float epoch equality = %v, %v", equal, err)
	}
	if equal, err := floatEpoch.Equal(PPPFloatCycleSlipEpoch{}); err != nil || equal {
		t.Fatalf("float epoch inequality = %v, %v", equal, err)
	}

	wideLane, err := NewPPPWideLanePrepOptions(2, 0.25)
	if err != nil || wideLane != (PPPWideLanePrepOptions{MinEpochs: 2, ToleranceCycles: 0.25}) {
		t.Fatalf("wide-lane options = %+v, %v", wideLane, err)
	}
	dual := []PPPDualFrequencyEpoch{
		{HasGapTimeS: true, GapTimeS: 0, Observations: []PPPDualFrequencyObservation{pppZeroDual()}},
		{HasGapTimeS: true, GapTimeS: 1, Observations: []PPPDualFrequencyObservation{pppZeroDual()}},
	}
	prepared, err := PreparePPPWideLaneFixedEpochs(dual, wideLane, PPPPrepCycleSlipPolicyError, slip)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, prepared)
	values, err := prepared.Values()
	if err != nil {
		t.Fatal(err)
	}
	observation := PPPPreparedFloatObservation{SatelliteID: "G01", AmbiguityID: "G01"}
	want := PPPWideLanePrepValues{
		Epochs: []PPPPreparedFloatEpoch{
			{EpochIndex: 0, Observations: []PPPPreparedFloatObservation{observation}},
			{EpochIndex: 1, Observations: []PPPPreparedFloatObservation{observation}},
		},
		WavelengthsM:      []PPPFloatMapEntry{{ID: "G01", Value: 0.10695337814214669}},
		OffsetsM:          []PPPFloatMapEntry{{ID: "G01", Value: 0}},
		WideLaneCycles:    []PPPWideLaneInteger{{ID: "G01", Cycles: 0}},
		DroppedSatellites: []string{},
		SplitArcs:         []PPPSplitArc{},
	}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("wide-lane preparation = %+v", values)
	}
	if equal, err := prepared.Equal(prepared); err != nil || !equal {
		t.Fatalf("preparation self equality = %v, %v", equal, err)
	}
	split, err := PreparePPPWideLaneFixedEpochs(dual, wideLane, PPPPrepCycleSlipPolicySplitArc, slip)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, split)
	if equal, err := prepared.Equal(split); err != nil || !equal {
		t.Fatalf("slip-free preparation depends on the policy: %v, %v", equal, err)
	}

	_, err = PreparePPPWideLaneFixedEpochs(dual[:1], wideLane, PPPPrepCycleSlipPolicyError, slip)
	refusal := pppEngineRefusal(t, err, EngineErrorFamilyPPPPrep, "too_few_wide_lane_epochs")
	var fields struct {
		AmbiguityID string `json:"ambiguity_id"`
		Count       int    `json:"count"`
		Minimum     int    `json:"minimum"`
	}
	if err := refusal.UnmarshalFields(&fields); err != nil || fields.AmbiguityID != "G01" || fields.Count != 1 || fields.Minimum != 2 {
		t.Fatalf("wide-lane refusal fields = %+v, %v", fields, err)
	}
	var status *StatusError
	if _, err := PreparePPPWideLaneFixedEpochs(dual, wideLane, PPPPrepCycleSlipPolicy(3), slip); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("unknown policy error = %v", err)
	}
}

func TestPPPCycleSlipHandlesCloseCleanly(t *testing.T) {
	config, err := DefaultPPPCycleSlipConfig()
	if err != nil {
		t.Fatal(err)
	}
	statistic, err := NewPPPRunningMeanVariance()
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewPPPSatelliteCycleSlipState()
	if err != nil {
		t.Fatal(err)
	}
	detection, err := DetectPPPCycleSlips(nil, config)
	if err != nil {
		t.Fatal(err)
	}
	if flags, err := detection.Epochs(); err != nil || len(flags) != 0 {
		t.Fatalf("empty detection = %v, %v", flags, err)
	}
	slip, err := CycleSlipOptionsDefault()
	if err != nil {
		t.Fatal(err)
	}
	tags, err := SplitPPPFloatCycleSlipEpochs(nil, slip)
	if err != nil {
		t.Fatal(err)
	}
	for _, handle := range []testCloseable{statistic, state, detection, tags} {
		for range 2 {
			if err := handle.Close(); err != nil {
				t.Fatalf("close %T = %v", handle, err)
			}
		}
	}
	closedCalls := map[string]func() error{
		"statistic push":  func() error { return statistic.Push(1) },
		"statistic info":  func() error { _, err := statistic.Info(); return err },
		"statistic equal": func() error { _, err := statistic.Equal(statistic); return err },
		"state info":      func() error { _, err := state.Info(); return err },
		"state previous":  func() error { _, err := state.PreviousEpoch(); return err },
		"state reset":     func() error { return state.ResetArc() },
		"state equal":     func() error { _, err := state.Equal(state); return err },
		"geometry-free": func() error {
			_, err := UpdatePPPGeometryFree(state, pppZeroDual(), PPPGeometryFreeUpdateOptions{}, config)
			return err
		},
		"melbourne-wubbena": func() error { _, err := UpdatePPPMelbourneWubbena(state, pppZeroDual(), config); return err },
		"detection epochs":  func() error { _, err := detection.Epochs(); return err },
		"detection gap":     func() error { _, err := detection.GapEpoch(0); return err },
		"detection equal":   func() error { _, err := detection.Equal(detection); return err },
		"tags epochs":       func() error { _, err := tags.Epochs(); return err },
		"tags equal":        func() error { _, err := tags.Equal(tags); return err },
		"nil preparation":   func() error { _, err := (*PPPWideLanePrep)(nil).Values(); return err },
		"nil prep equal":    func() error { _, err := (*PPPWideLanePrep)(nil).Equal(nil); return err },
	}
	for name, call := range closedCalls {
		if err := call(); !errors.Is(err, ErrClosed) {
			t.Errorf("%s after close = %v, want ErrClosed", name, err)
		}
	}
	if err := (*PPPWideLanePrep)(nil).Close(); err != nil {
		t.Fatalf("nil preparation close = %v", err)
	}
}
