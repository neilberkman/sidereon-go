//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"reflect"
	"testing"
)

// The expected values in precise_positioning.json come from the engine crate
// run on the same inputs, which the file also records.

type pppReferenceEntry struct {
	ID    string         `json:"id"`
	Value referenceFloat `json:"value"`
}

type pppReferenceDual struct {
	SatelliteID string         `json:"satellite_id"`
	AmbiguityID string         `json:"ambiguity_id"`
	P1M         referenceFloat `json:"p1_m"`
	P2M         referenceFloat `json:"p2_m"`
	Phi1Cycles  referenceFloat `json:"phi1_cycles"`
	Phi2Cycles  referenceFloat `json:"phi2_cycles"`
	F1Hz        referenceFloat `json:"f1_hz"`
	F2Hz        referenceFloat `json:"f2_hz"`
	LLI1        *int64         `json:"lli1"`
	LLI2        *int64         `json:"lli2"`
}

type pppReferenceDualEpoch struct {
	GapTimeS     *referenceFloat    `json:"gap_time_s"`
	Observations []pppReferenceDual `json:"observations"`
}

type pppReferencePrepared struct {
	Epochs []struct {
		EpochIndex   int `json:"epoch_index"`
		Observations []struct {
			SatelliteID string         `json:"satellite_id"`
			AmbiguityID string         `json:"ambiguity_id"`
			CodeM       referenceFloat `json:"code_m"`
			PhaseM      referenceFloat `json:"phase_m"`
		} `json:"observations"`
	} `json:"epochs"`
	WavelengthsM   []pppReferenceEntry `json:"wavelengths_m"`
	OffsetsM       []pppReferenceEntry `json:"offsets_m"`
	WideLaneCycles []struct {
		ID     string `json:"id"`
		Cycles int64  `json:"cycles"`
	} `json:"wide_lane_cycles"`
	DroppedSatellites []string `json:"dropped_satellites"`
	SplitArcs         []struct {
		SatelliteID     string `json:"satellite_id"`
		AmbiguityID     string `json:"ambiguity_id"`
		StartEpochIndex int    `json:"start_epoch_index"`
		EndEpochIndex   int    `json:"end_epoch_index"`
		EpochCount      int    `json:"epoch_count"`
	} `json:"split_arcs"`
}

type pppReferenceCycleSlip struct {
	Epochs                  []pppReferenceDualEpoch `json:"epochs"`
	SteppedObservationIndex int                     `json:"stepped_observation_index"`
	Updates                 []struct {
		GeometryFreeM                  referenceFloat  `json:"geometry_free_m"`
		MelbourneWubbenaCycles         referenceFloat  `json:"melbourne_wubbena_cycles"`
		UpdateMelbourneWubbenaCycles   referenceFloat  `json:"update_melbourne_wubbena_cycles"`
		MelbourneWubbenaSlip           bool            `json:"melbourne_wubbena_slip"`
		UpdateGeometryFreeM            referenceFloat  `json:"update_geometry_free_m"`
		GeometryFreeSlip               bool            `json:"geometry_free_slip"`
		Reset                          bool            `json:"reset"`
		SampleCount                    int             `json:"sample_count"`
		Mean                           referenceFloat  `json:"mean"`
		Variance                       referenceFloat  `json:"variance"`
		StandardDeviation              *referenceFloat `json:"standard_deviation"`
		PreviousEpochTimeS             *referenceFloat `json:"previous_epoch_time_s"`
		PreviousMelbourneWubbenaCycles *referenceFloat `json:"previous_melbourne_wubbena_cycles"`
		PreviousGeometryFreeM          *referenceFloat `json:"previous_geometry_free_m"`
	} `json:"updates"`
	Flags []struct {
		GapTimeS     *referenceFloat `json:"gap_time_s"`
		Observations []struct {
			SatelliteID string   `json:"satellite_id"`
			Slip        bool     `json:"slip"`
			Reasons     []string `json:"reasons"`
		} `json:"observations"`
	} `json:"flags"`
	Tags [][]struct {
		SatelliteID string `json:"satellite_id"`
		AmbiguityID string `json:"ambiguity_id"`
	} `json:"tags"`
	PreparedEpochs          []pppReferenceDualEpoch `json:"prepared_epochs"`
	WideLaneMinEpochs       int                     `json:"wide_lane_min_epochs"`
	WideLaneToleranceCycles referenceFloat          `json:"wide_lane_tolerance_cycles"`
	DropSatellite           pppReferencePrepared    `json:"drop_satellite"`
	SplitArc                pppReferencePrepared    `json:"split_arc"`
}

// pppSameBits reports whether two floats have the same bit pattern.
func pppSameBits(got float64, want referenceFloat) bool {
	return math.Float64bits(got) == math.Float64bits(float64(want))
}

// pppOptionalBits reports whether an optional float matches its reference.
func pppOptionalBits(has bool, got float64, want *referenceFloat) bool {
	if want == nil {
		return !has && got == 0
	}
	return has && pppSameBits(got, *want)
}

func pppReferenceFloats(values []referenceFloat) []float64 {
	out := make([]float64, len(values))
	for index, value := range values {
		out[index] = float64(value)
	}
	return out
}

func pppReferenceEntries(values []pppReferenceEntry) []PPPFloatMapEntry {
	out := make([]PPPFloatMapEntry, len(values))
	for index, value := range values {
		out[index] = PPPFloatMapEntry{ID: value.ID, Value: float64(value.Value)}
	}
	return out
}

func checkPPPReferenceEntries(t *testing.T, name string, got []PPPFloatMapEntry, want []pppReferenceEntry) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d entries, want %d", name, len(got), len(want))
	}
	for index, entry := range want {
		if got[index].ID != entry.ID || !pppSameBits(got[index].Value, entry.Value) {
			t.Errorf("%s[%d] = %s %.17g, want %s %.17g", name, index, got[index].ID, got[index].Value, entry.ID, float64(entry.Value))
		}
	}
}

func pppReferenceDualObservation(value pppReferenceDual) PPPDualFrequencyObservation {
	out := PPPDualFrequencyObservation{
		SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID,
		P1M: float64(value.P1M), P2M: float64(value.P2M),
		Phi1Cycles: float64(value.Phi1Cycles), Phi2Cycles: float64(value.Phi2Cycles),
		F1Hz: float64(value.F1Hz), F2Hz: float64(value.F2Hz),
	}
	if value.LLI1 != nil {
		out.HasLLI1, out.LLI1 = true, *value.LLI1
	}
	if value.LLI2 != nil {
		out.HasLLI2, out.LLI2 = true, *value.LLI2
	}
	return out
}

func pppReferenceDualEpochs(t *testing.T, values []pppReferenceDualEpoch) []PPPDualFrequencyEpoch {
	t.Helper()
	out := make([]PPPDualFrequencyEpoch, len(values))
	for index, value := range values {
		if value.GapTimeS == nil || len(value.Observations) == 0 {
			t.Fatalf("reference epoch %d has no time or no observations", index)
		}
		out[index] = PPPDualFrequencyEpoch{HasGapTimeS: true, GapTimeS: float64(*value.GapTimeS)}
		for _, observation := range value.Observations {
			out[index].Observations = append(out[index].Observations, pppReferenceDualObservation(observation))
		}
	}
	return out
}

func checkPPPReferencePreparation(t *testing.T, name string, got PPPWideLanePrepValues, want pppReferencePrepared) {
	t.Helper()
	if len(got.Epochs) != len(want.Epochs) {
		t.Fatalf("%s: %d epochs, want %d", name, len(got.Epochs), len(want.Epochs))
	}
	nonZero := false
	for index, epoch := range want.Epochs {
		if got.Epochs[index].EpochIndex != epoch.EpochIndex || len(got.Epochs[index].Observations) != len(epoch.Observations) {
			t.Fatalf("%s epoch %d = %+v, want %+v", name, index, got.Epochs[index], epoch)
		}
		for row, observation := range epoch.Observations {
			actual := got.Epochs[index].Observations[row]
			if actual.SatelliteID != observation.SatelliteID || actual.AmbiguityID != observation.AmbiguityID || !pppSameBits(actual.CodeM, observation.CodeM) || !pppSameBits(actual.PhaseM, observation.PhaseM) {
				t.Errorf("%s epoch %d row %d = %+v, want %+v", name, index, row, actual, observation)
			}
			nonZero = nonZero || (observation.CodeM != 0 && observation.PhaseM != 0 && observation.CodeM != observation.PhaseM)
		}
	}
	if !nonZero {
		t.Fatalf("%s: the reference has no distinct code and phase", name)
	}
	checkPPPReferenceEntries(t, name+" wavelengths", got.WavelengthsM, want.WavelengthsM)
	checkPPPReferenceEntries(t, name+" offsets", got.OffsetsM, want.OffsetsM)
	wideLane := make([]PPPWideLaneInteger, len(want.WideLaneCycles))
	for index, entry := range want.WideLaneCycles {
		wideLane[index] = PPPWideLaneInteger{ID: entry.ID, Cycles: entry.Cycles}
	}
	if !reflect.DeepEqual(got.WideLaneCycles, wideLane) {
		t.Errorf("%s wide-lane integers = %+v, want %+v", name, got.WideLaneCycles, wideLane)
	}
	if len(got.DroppedSatellites) != len(want.DroppedSatellites) || (len(want.DroppedSatellites) != 0 && !reflect.DeepEqual(got.DroppedSatellites, want.DroppedSatellites)) {
		t.Errorf("%s dropped satellites = %v, want %v", name, got.DroppedSatellites, want.DroppedSatellites)
	}
	if len(got.SplitArcs) != len(want.SplitArcs) {
		t.Fatalf("%s: %d split arcs, want %d", name, len(got.SplitArcs), len(want.SplitArcs))
	}
	for index, arc := range want.SplitArcs {
		if got.SplitArcs[index] != (PPPSplitArc{SatelliteID: arc.SatelliteID, AmbiguityID: arc.AmbiguityID, StartEpochIndex: arc.StartEpochIndex, EndEpochIndex: arc.EndEpochIndex, EpochCount: arc.EpochCount}) {
			t.Errorf("%s split arc %d = %+v, want %+v", name, index, got.SplitArcs[index], arc)
		}
	}
}

func TestPPPCycleSlipMatchesEngineReference(t *testing.T) {
	want := referenceField[pppReferenceCycleSlip](t, readReferenceFile(t, "precise_positioning.json"), "cycle_slip")
	epochs := pppReferenceDualEpochs(t, want.Epochs)
	if len(want.Updates) != len(epochs) || len(want.Flags) != len(epochs) || len(want.Tags) != len(epochs) {
		t.Fatalf("reference lengths = %d updates, %d flags, %d tags for %d epochs", len(want.Updates), len(want.Flags), len(want.Tags), len(epochs))
	}
	config, err := DefaultPPPCycleSlipConfig()
	if err != nil {
		t.Fatal(err)
	}

	// One satellite through the single-satellite state.
	state, err := NewPPPSatelliteCycleSlipState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	var wideSlips, freeSlips, resets int
	for index, update := range want.Updates {
		observation := epochs[index].Observations[want.SteppedObservationIndex]
		if free, err := PPPGeometryFreeM(observation); err != nil || !pppSameBits(free, update.GeometryFreeM) || free == 0 {
			t.Fatalf("epoch %d geometry-free = %.17g, %v, want %.17g", index, free, err, float64(update.GeometryFreeM))
		}
		if wide, err := PPPMelbourneWubbenaCycles(observation); err != nil || !pppSameBits(wide, update.MelbourneWubbenaCycles) || wide == 0 {
			t.Fatalf("epoch %d Melbourne-Wubbena = %.17g, %v, want %.17g", index, wide, err, float64(update.MelbourneWubbenaCycles))
		}
		wide, err := UpdatePPPMelbourneWubbena(state, observation, config)
		if err != nil || !pppSameBits(wide.MelbourneWubbenaCycles, update.UpdateMelbourneWubbenaCycles) || wide.Slip != update.MelbourneWubbenaSlip {
			t.Fatalf("epoch %d Melbourne-Wubbena update = %+v, %v, want %+v", index, wide, err, update)
		}
		free, err := UpdatePPPGeometryFree(state, observation, PPPGeometryFreeUpdateOptions{HasEpochTimeS: true, EpochTimeS: epochs[index].GapTimeS}, config)
		if err != nil || !pppSameBits(free.GeometryFreeM, update.UpdateGeometryFreeM) || free.Slip != update.GeometryFreeSlip || free.Reset != update.Reset {
			t.Fatalf("epoch %d geometry-free update = %+v, %v, want %+v", index, free, err, update)
		}
		info, err := state.Info()
		if err != nil {
			t.Fatal(err)
		}
		statistic := info.MelbourneWubbena
		if statistic.SampleCount != update.SampleCount || !pppSameBits(statistic.Mean, update.Mean) || !pppSameBits(statistic.Variance, update.Variance) ||
			!pppOptionalBits(statistic.HasStandardDeviation, statistic.StandardDeviation, update.StandardDeviation) ||
			!pppOptionalBits(info.HasPreviousEpochTimeS, info.PreviousEpochTimeS, update.PreviousEpochTimeS) ||
			!pppOptionalBits(info.HasPreviousMelbourneWubbenaCycles, info.PreviousMelbourneWubbenaCycles, update.PreviousMelbourneWubbenaCycles) ||
			!pppOptionalBits(info.HasPreviousGeometryFreeM, info.PreviousGeometryFreeM, update.PreviousGeometryFreeM) || info.HasPreviousEpoch {
			t.Fatalf("epoch %d state = %+v, want %+v", index, info, update)
		}
		for _, flag := range []struct {
			set   bool
			count *int
		}{{update.MelbourneWubbenaSlip, &wideSlips}, {update.GeometryFreeSlip, &freeSlips}, {update.Reset, &resets}} {
			if flag.set {
				*flag.count++
			}
		}
	}
	if wideSlips == 0 || freeSlips == 0 || resets == 0 {
		t.Fatalf("reference arc has %d Melbourne-Wubbena slips, %d geometry-free slips and %d resets", wideSlips, freeSlips, resets)
	}

	// The whole arc through the detector.
	detection, err := DetectPPPCycleSlips(epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, detection)
	flags, err := detection.Epochs()
	if err != nil {
		t.Fatal(err)
	}
	reasonNames := map[string]PPPCycleSlipReason{
		"Lli": PPPCycleSlipReasonLLI, "DataGap": PPPCycleSlipReasonDataGap,
		"GeometryFree": PPPCycleSlipReasonGeometryFree, "MelbourneWubbena": PPPCycleSlipReasonMelbourneWubbena,
	}
	seen := map[PPPCycleSlipReason]bool{}
	wantFlags := make([]PPPCycleSlipFlagEpoch, len(want.Flags))
	for index, epoch := range want.Flags {
		wantFlags[index] = PPPCycleSlipFlagEpoch{HasGapTimeS: true, GapTimeS: float64(*epoch.GapTimeS)}
		for _, observation := range epoch.Observations {
			reasons := []PPPCycleSlipReason{}
			for _, name := range observation.Reasons {
				reason, known := reasonNames[name]
				if !known {
					t.Fatalf("reference names an unknown slip reason %q", name)
				}
				reasons = append(reasons, reason)
				seen[reason] = true
			}
			wantFlags[index].Observations = append(wantFlags[index].Observations, PPPCycleSlipFlagObservation{SatelliteID: observation.SatelliteID, Slip: observation.Slip, Reasons: reasons})
		}
	}
	if !reflect.DeepEqual(flags, wantFlags) {
		t.Fatalf("detection = %+v, want %+v", flags, wantFlags)
	}
	if !seen[PPPCycleSlipReasonLLI] || !seen[PPPCycleSlipReasonGeometryFree] || !seen[PPPCycleSlipReasonMelbourneWubbena] {
		t.Fatalf("reference arc covers only the slip reasons %v", seen)
	}

	// The same arc through ambiguity tagging.
	slip, err := CycleSlipOptionsDefault()
	if err != nil {
		t.Fatal(err)
	}
	floatEpochs := make([]PPPFloatCycleSlipEpoch, len(epochs))
	for index, epoch := range epochs {
		floatEpochs[index] = PPPFloatCycleSlipEpoch{HasGapTimeS: true, GapTimeS: epoch.GapTimeS}
		for _, observation := range epoch.Observations {
			floatEpochs[index].Observations = append(floatEpochs[index].Observations, PPPFloatCycleSlipObservation{SatelliteID: observation.SatelliteID, AmbiguityID: observation.AmbiguityID, Raw: &observation})
		}
	}
	tags, err := SplitPPPFloatCycleSlipEpochs(floatEpochs, slip)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, tags)
	rows, err := tags.Epochs()
	if err != nil {
		t.Fatal(err)
	}
	wantRows := make([][]PPPFloatCycleSlipTag, len(want.Tags))
	renamed := map[string]bool{}
	for index, epoch := range want.Tags {
		for _, tag := range epoch {
			wantRows[index] = append(wantRows[index], PPPFloatCycleSlipTag{SatelliteID: tag.SatelliteID, AmbiguityID: tag.AmbiguityID})
			renamed[tag.AmbiguityID] = true
		}
	}
	if !reflect.DeepEqual(rows, wantRows) {
		t.Fatalf("tags = %+v, want %+v", rows, wantRows)
	}
	if len(renamed) <= len(epochs[0].Observations) {
		t.Fatalf("reference arc renames no ambiguity: %v", renamed)
	}

	// Wide-lane preparation under each slip policy.
	prepared := pppReferenceDualEpochs(t, want.PreparedEpochs)
	wideLane, err := NewPPPWideLanePrepOptions(want.WideLaneMinEpochs, float64(want.WideLaneToleranceCycles))
	if err != nil {
		t.Fatal(err)
	}
	if len(want.DropSatellite.DroppedSatellites) == 0 || len(want.SplitArc.SplitArcs) == 0 {
		t.Fatal("reference preparation drops no satellite or splits no arc")
	}
	for _, entry := range []struct {
		name   string
		policy PPPPrepCycleSlipPolicy
		want   pppReferencePrepared
	}{
		{"drop-satellite preparation", PPPPrepCycleSlipPolicyDropSatellite, want.DropSatellite},
		{"split-arc preparation", PPPPrepCycleSlipPolicySplitArc, want.SplitArc},
	} {
		result, err := PreparePPPWideLaneFixedEpochs(prepared, wideLane, entry.policy, slip)
		if err != nil {
			t.Fatalf("%s: %v", entry.name, err)
		}
		closeAfterTest(t, result)
		values, err := result.Values()
		if err != nil {
			t.Fatalf("%s: %v", entry.name, err)
		}
		checkPPPReferencePreparation(t, entry.name, values, entry.want)
	}
	_, err = PreparePPPWideLaneFixedEpochs(prepared, wideLane, PPPPrepCycleSlipPolicyError, slip)
	_ = pppEngineRefusal(t, err, EngineErrorFamilyPPPPrep, "cycle_slip_detected")
}

type pppReferenceRAIMStatistic struct {
	SatelliteID   string         `json:"satellite_id"`
	Code          referenceFloat `json:"code"`
	Phase         referenceFloat `json:"phase"`
	Statistic     referenceFloat `json:"statistic"`
	CodeTestable  bool           `json:"code_testable"`
	PhaseTestable bool           `json:"phase_testable"`
}

type pppReferenceRAIMResult struct {
	Status              string                      `json:"status"`
	Detected            bool                        `json:"detected"`
	TestStatistic       referenceFloat              `json:"test_statistic"`
	Threshold           *referenceFloat             `json:"threshold"`
	Redundancy          int                         `json:"redundancy"`
	SatelliteStatistics []pppReferenceRAIMStatistic `json:"satellite_statistics"`
	MostLikelyFault     *string                     `json:"most_likely_fault"`
	HPLM                *referenceFloat             `json:"hpl_m"`
	VPLM                *referenceFloat             `json:"vpl_m"`
}

type pppReferenceRAIMIdentification struct {
	Statistics      []pppReferenceRAIMStatistic `json:"statistics"`
	MostLikelyFault *string                     `json:"most_likely_fault"`
}

type pppReferenceRAIM struct {
	LinesOfSight [][3]referenceFloat `json:"lines_of_sight"`
	Residuals    []struct {
		SatelliteID string         `json:"satellite_id"`
		CodeM       referenceFloat `json:"code_m"`
		PhaseM      referenceFloat `json:"phase_m"`
		CodeWeight  referenceFloat `json:"code_weight"`
		PhaseWeight referenceFloat `json:"phase_weight"`
	} `json:"residuals"`
	FaultedIndex             int                            `json:"faulted_index"`
	FaultedCodeM             referenceFloat                 `json:"faulted_code_m"`
	FaultedPhaseM            referenceFloat                 `json:"faulted_phase_m"`
	ScaledMeasurementSigmaM  referenceFloat                 `json:"scaled_measurement_sigma_m"`
	ScaledChiSquareThreshold referenceFloat                 `json:"scaled_chi_square_threshold"`
	StateCount               int                            `json:"state_count"`
	Global                   pppReferenceRAIMResult         `json:"global"`
	Geometry                 pppReferenceRAIMResult         `json:"geometry"`
	GeometryScaled           pppReferenceRAIMResult         `json:"geometry_scaled"`
	GeometryFaulted          pppReferenceRAIMResult         `json:"geometry_faulted"`
	Identification           pppReferenceRAIMIdentification `json:"identification"`
	IdentificationScaled     pppReferenceRAIMIdentification `json:"identification_scaled"`
	IdentificationFaulted    pppReferenceRAIMIdentification `json:"identification_faulted"`
}

func checkPPPReferenceStatistics(t *testing.T, name string, got []PPPRAIMSatelliteStatistic, want []pppReferenceRAIMStatistic) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d satellite statistics, want %d", name, len(got), len(want))
	}
	for index, statistic := range want {
		actual := got[index]
		if actual.SatelliteID != statistic.SatelliteID || !pppSameBits(actual.Code, statistic.Code) || !pppSameBits(actual.Phase, statistic.Phase) || !pppSameBits(actual.Statistic, statistic.Statistic) ||
			actual.CodeTestable != statistic.CodeTestable || actual.PhaseTestable != statistic.PhaseTestable {
			t.Errorf("%s statistic %d = %+v, want %+v", name, index, actual, statistic)
		}
	}
}

func checkPPPReferenceFault(t *testing.T, name string, has bool, got string, want *string) {
	t.Helper()
	if (want == nil) == has || (want != nil && got != *want) || (want == nil && got != "") {
		t.Errorf("%s most likely fault = %v %q, want %v", name, has, got, want)
	}
}

func TestPPPRAIMStatisticsMatchEngineReference(t *testing.T) {
	want := referenceField[pppReferenceRAIM](t, readReferenceFile(t, "precise_positioning.json"), "raim")
	if len(want.Residuals) == 0 || len(want.Residuals) != len(want.LinesOfSight) {
		t.Fatalf("reference has %d residuals and %d lines of sight", len(want.Residuals), len(want.LinesOfSight))
	}
	residuals := make([]PPPFloatResidual, len(want.Residuals))
	geometry := make([]PPPRAIMGeometryRow, len(want.Residuals))
	for index, row := range want.Residuals {
		residuals[index] = PPPFloatResidual{SatelliteID: row.SatelliteID, AmbiguityID: row.SatelliteID, CodeM: float64(row.CodeM), PhaseM: float64(row.PhaseM), CodeWeight: float64(row.CodeWeight), PhaseWeight: float64(row.PhaseWeight)}
		line := want.LinesOfSight[index]
		geometry[index] = PPPRAIMGeometryRow{SatelliteID: row.SatelliteID, LineOfSight: LineOfSight{EX: float64(line[0]), EY: float64(line[1]), EZ: float64(line[2])}}
	}
	faulted := append([]PPPFloatResidual(nil), residuals...)
	faulted[want.FaultedIndex].CodeM = float64(want.FaultedCodeM)
	faulted[want.FaultedIndex].PhaseM = float64(want.FaultedPhaseM)
	config, err := DefaultPPPRAIMConfig()
	if err != nil {
		t.Fatal(err)
	}
	scaled := config
	scaled.MeasurementSigmaM = float64(want.ScaledMeasurementSigmaM)
	scaled.HasChiSquareThreshold, scaled.ChiSquareThreshold = true, float64(want.ScaledChiSquareThreshold)
	statuses := map[string]PPPRAIMStatus{"Passed": PPPRAIMStatusPassed, "FaultDetected": PPPRAIMStatusFaultDetected, "NotEnoughRedundancy": PPPRAIMStatusNotEnoughRedundancy}

	checkResult := func(name string, result *PPPRAIMResult, err error, reference pppReferenceRAIMResult) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		closeAfterTest(t, result)
		values, err := result.Values()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		status, known := statuses[reference.Status]
		if !known {
			t.Fatalf("%s: reference names an unknown status %q", name, reference.Status)
		}
		if values.Status != status || values.Detected != reference.Detected || !pppSameBits(values.TestStatistic, reference.TestStatistic) || values.TestStatistic == 0 ||
			!pppOptionalBits(values.HasThreshold, values.Threshold, reference.Threshold) || values.Redundancy != reference.Redundancy ||
			!pppOptionalBits(values.HasHPLM, values.HPLM, reference.HPLM) || !pppOptionalBits(values.HasVPLM, values.VPLM, reference.VPLM) {
			t.Errorf("%s = %+v, want %+v", name, values, reference)
		}
		checkPPPReferenceStatistics(t, name, values.SatelliteStatistics, reference.SatelliteStatistics)
		checkPPPReferenceFault(t, name, values.HasMostLikelyFault, values.MostLikelyFault, reference.MostLikelyFault)
	}
	checkIdentification := func(name string, identification *PPPRAIMIdentification, err error, reference pppReferenceRAIMIdentification) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		closeAfterTest(t, identification)
		values, err := identification.Values()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(reference.Statistics) != len(residuals) || reference.Statistics[0].Code == 0 || reference.Statistics[0].Statistic == 0 {
			t.Fatalf("%s: the reference statistics are trivial", name)
		}
		checkPPPReferenceStatistics(t, name, values.Statistics, reference.Statistics)
		checkPPPReferenceFault(t, name, values.HasMostLikelyFault, values.MostLikelyFault, reference.MostLikelyFault)
	}

	global, err := PPPRAIMGlobalTest(residuals, want.StateCount, scaled)
	checkResult("global test", global, err, want.Global)
	plain, err := PPPRAIMGlobalTestWithGeometry(residuals, geometry, config)
	checkResult("geometry test", plain, err, want.Geometry)
	withSigma, err := PPPRAIMGlobalTestWithGeometry(residuals, geometry, scaled)
	checkResult("scaled geometry test", withSigma, err, want.GeometryScaled)
	fault, err := PPPRAIMGlobalTestWithGeometry(faulted, geometry, config)
	checkResult("faulted geometry test", fault, err, want.GeometryFaulted)
	if !want.GeometryFaulted.Detected || want.Geometry.Detected {
		t.Fatal("reference fault case is not distinguished from the fault-free case")
	}

	identified, err := PPPRAIMPerSatelliteStatistics(residuals, geometry, config)
	checkIdentification("identification", identified, err, want.Identification)
	identifiedScaled, err := PPPRAIMPerSatelliteStatistics(residuals, geometry, scaled)
	checkIdentification("scaled identification", identifiedScaled, err, want.IdentificationScaled)
	identifiedFault, err := PPPRAIMPerSatelliteStatistics(faulted, geometry, config)
	checkIdentification("faulted identification", identifiedFault, err, want.IdentificationFaulted)
}

type pppReferenceKinematicState struct {
	PositionM    [3]referenceFloat   `json:"position_m"`
	ClockM       referenceFloat      `json:"clock_m"`
	ZTDResidualM referenceFloat      `json:"ztd_residual_m"`
	Ambiguities  []pppReferenceEntry `json:"ambiguities"`
	CovarianceM2 []referenceFloat    `json:"covariance_m2"`
}

type pppReferenceKinematic struct {
	TRxJ2000S    referenceFloat `json:"t_rx_j2000_s"`
	Observations []struct {
		SatelliteID  string         `json:"satellite_id"`
		CodeM        referenceFloat `json:"code_m"`
		PhaseM       referenceFloat `json:"phase_m"`
		Frequency1Hz referenceFloat `json:"frequency1_hz"`
		Frequency2Hz referenceFloat `json:"frequency2_hz"`
	} `json:"observations"`
	Batch struct {
		Initial  pppReferenceKinematicState `json:"initial"`
		Solution struct {
			PositionM            [3]referenceFloat   `json:"position_m"`
			ClockM               referenceFloat      `json:"clock_m"`
			ZTDResidualM         referenceFloat      `json:"ztd_residual_m"`
			Ambiguities          []pppReferenceEntry `json:"ambiguities"`
			PositionCovarianceM2 []referenceFloat    `json:"position_covariance_m2"`
			UsedSatellites       []string            `json:"used_satellites"`
			InnovationRMSM       referenceFloat      `json:"innovation_rms_m"`
			Status               string              `json:"status"`
		} `json:"solution"`
	} `json:"batch"`
	Stepwise struct {
		VelocityMS              [3]referenceFloat          `json:"velocity_m_s"`
		PositionSpectralDensity referenceFloat             `json:"position_spectral_density"`
		ClockWhiteM2S           referenceFloat             `json:"clock_white_m2_s"`
		ZTDRandomWalkM2S        referenceFloat             `json:"ztd_random_walk_m2_s"`
		AmbiguityHoldM2S        referenceFloat             `json:"ambiguity_hold_m2_s"`
		NewAmbiguityVarianceM2  referenceFloat             `json:"new_ambiguity_variance_m2"`
		DtS                     referenceFloat             `json:"dt_s"`
		ActiveAmbiguities       []string                   `json:"active_ambiguities"`
		Initial                 pppReferenceKinematicState `json:"initial"`
		Predicted               pppReferenceKinematicState `json:"predicted"`
		Corrected               pppReferenceKinematicState `json:"corrected"`
		InnovationRMSM          referenceFloat             `json:"innovation_rms_m"`
		UsedSatellites          []string                   `json:"used_satellites"`
	} `json:"stepwise"`
}

func pppReferenceVector(values [3]referenceFloat) [3]float64 {
	return [3]float64{float64(values[0]), float64(values[1]), float64(values[2])}
}

func pppReferenceKinematicValues(value pppReferenceKinematicState) PPPKinematicStateValues {
	return PPPKinematicStateValues{
		PositionM: pppReferenceVector(value.PositionM), ClockM: float64(value.ClockM), ZTDResidualM: float64(value.ZTDResidualM),
		Ambiguities: pppReferenceEntries(value.Ambiguities), CovarianceM2: pppReferenceFloats(value.CovarianceM2),
	}
}

func checkPPPReferenceKinematicState(t *testing.T, name string, state *PPPKinematicState, want pppReferenceKinematicState) {
	t.Helper()
	got, err := state.Values()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	checkReferenceFloats(t, name+" position", got.PositionM[:], want.PositionM[:])
	checkReferenceFloats(t, name+" clock and zenith delay", []float64{got.ClockM, got.ZTDResidualM}, []referenceFloat{want.ClockM, want.ZTDResidualM})
	checkPPPReferenceEntries(t, name+" ambiguities", got.Ambiguities, want.Ambiguities)
	checkReferenceFloats(t, name+" covariance", got.CovarianceM2, want.CovarianceM2)
}

func TestPPPKinematicMatchesEngineReference(t *testing.T) {
	want := referenceField[pppReferenceKinematic](t, readReferenceFile(t, "precise_positioning.json"), "kinematic")
	sp3, _, _, _ := pppFixture(t)
	epoch := PPPEpoch{Civil: CivilDateTime{Year: 2020, Month: 6, Day: 24, Hour: 12}, JDWhole: 2459025, TRxJ2000S: float64(want.TRxJ2000S)}
	for _, observation := range want.Observations {
		epoch.Observations = append(epoch.Observations, PPPObservation{
			SatelliteID: observation.SatelliteID, AmbiguityID: observation.SatelliteID,
			CodeM: float64(observation.CodeM), PhaseM: float64(observation.PhaseM),
			Frequency1Hz: float64(observation.Frequency1Hz), Frequency2Hz: float64(observation.Frequency2Hz),
		})
	}
	if len(epoch.Observations) == 0 {
		t.Fatal("reference epoch has no observations")
	}

	// Batch solve from an offset initial state.
	batch, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, batch)
	start, err := NewPPPKinematicState(pppReferenceKinematicValues(want.Batch.Initial))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, start)
	if err := batch.SetInitialState(start); err != nil {
		t.Fatal(err)
	}
	result, err := SolvePPPKinematic(sp3, []PPPEpoch{epoch}, batch)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, result)
	solutions, err := result.Epochs()
	if err != nil || len(solutions) != 1 {
		t.Fatalf("kinematic solutions = %+v, %v", solutions, err)
	}
	solution, reference := solutions[0], want.Batch.Solution
	statuses := map[string]PPPKinematicEpochStatus{"Updated": PPPKinematicEpochUpdated, "PredictedOnly": PPPKinematicEpochPredictedOnly}
	if status, known := statuses[reference.Status]; !known || status != PPPKinematicEpochUpdated || solution.Status != status {
		t.Fatalf("solution status = %d, reference %q", solution.Status, reference.Status)
	}
	checkReferenceFloats(t, "solution position", solution.PositionM[:], reference.PositionM[:])
	checkReferenceFloats(t, "solution clock, zenith delay and innovation", []float64{solution.ClockM, solution.ZTDResidualM, solution.InnovationRMSM}, []referenceFloat{reference.ClockM, reference.ZTDResidualM, reference.InnovationRMSM})
	if reference.ClockM == 0 || reference.ZTDResidualM == 0 || reference.InnovationRMSM == 0 || len(reference.Ambiguities) == 0 || reference.Ambiguities[0].Value == 0 {
		t.Fatal("reference solution is trivial")
	}
	checkPPPReferenceEntries(t, "solution ambiguities", solution.Ambiguities, reference.Ambiguities)
	var covariance []float64
	for _, row := range solution.PositionCovarianceM2 {
		covariance = append(covariance, row[:]...)
	}
	checkReferenceFloats(t, "solution position covariance", covariance, reference.PositionCovarianceM2)
	if !reflect.DeepEqual(solution.UsedSatellites, reference.UsedSatellites) {
		t.Fatalf("used satellites = %v, want %v", solution.UsedSatellites, reference.UsedSatellites)
	}

	// One time update and one measurement update from a correlated state.
	step := want.Stepwise
	stepwise, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, stepwise)
	if err := stepwise.SetDynamics(PPPKinematicDynamics{
		Motion: PPPKinematicMotionModel{Kind: PPPKinematicMotionConstantVelocity, VelocityMS: pppReferenceVector(step.VelocityMS)},
		ProcessNoise: PPPKinematicProcessNoise{
			Position:      PPPKinematicPositionProcessNoise{Kind: PPPKinematicPositionWhiteNoiseAcceleration, SpectralDensity: float64(step.PositionSpectralDensity)},
			ClockWhiteM2S: float64(step.ClockWhiteM2S), ZTDRandomWalkM2S: float64(step.ZTDRandomWalkM2S), AmbiguityHoldM2S: float64(step.AmbiguityHoldM2S),
		},
		NewAmbiguityVarianceM2: float64(step.NewAmbiguityVarianceM2),
	}); err != nil {
		t.Fatal(err)
	}
	state, err := NewPPPKinematicState(pppReferenceKinematicValues(step.Initial))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	checkPPPReferenceKinematicState(t, "initial state", state, step.Initial)
	if err := PredictPPPKinematicState(state, float64(step.DtS), step.ActiveAmbiguities, stepwise); err != nil {
		t.Fatal(err)
	}
	checkPPPReferenceKinematicState(t, "predicted state", state, step.Predicted)
	summary, err := CorrectPPPKinematicState(sp3, 0, epoch, state, stepwise)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, summary)
	checkPPPReferenceKinematicState(t, "corrected state", state, step.Corrected)
	update, err := summary.Values()
	if err != nil {
		t.Fatal(err)
	}
	if !pppSameBits(update.InnovationRMSM, step.InnovationRMSM) || step.InnovationRMSM == 0 || !reflect.DeepEqual(update.UsedSatellites, step.UsedSatellites) {
		t.Fatalf("update summary = %+v, want innovation %.17g and satellites %v", update, float64(step.InnovationRMSM), step.UsedSatellites)
	}
}
