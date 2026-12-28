//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// rtkStepEpochs has the epochs of the synthetic baseline as observations.
func rtkStepEpochs(t *testing.T) ([]RTKObservationEpoch, []RTKReferenceEpoch, [3]float64) {
	t.Helper()
	arcs, config := syntheticRTKArcInput(t)
	epochs := make([]RTKObservationEpoch, len(arcs))
	references := make([]RTKReferenceEpoch, len(arcs))
	for i, arc := range arcs {
		epochs[i] = RTKObservationEpoch{Base: arc.Base, Rover: arc.Rover}
		references[i].SatellitePositions = arc.SatellitePositions
		for _, row := range arc.Base {
			references[i].SatelliteIDs = append(references[i].SatelliteIDs, row.SatelliteID)
		}
	}
	return epochs, references, config.BaseM
}

func TestRTKReferencesAndElevationMask(t *testing.T) {
	epochs, references, base := rtkStepEpochs(t)
	positions := make([][]RTKArcPositionEntry, len(references))
	for i, epoch := range references {
		positions[i] = epoch.SatellitePositions
	}
	all := orbitalResult[RTKElevationMaskResult](t)(ApplyRTKElevationMask(base, positions, -90))
	if len(all.KeptSatellites) != 3 || !slices.Equal(all.KeptSatellites[0], references[0].SatelliteIDs) || len(all.MaskedSatellites) != 0 {
		t.Errorf("a mask below every satellite gives %+v", all)
	}
	none := orbitalResult[RTKElevationMaskResult](t)(ApplyRTKElevationMask(base, positions, 89))
	if len(none.KeptSatellites) != 3 || len(none.KeptSatellites[0])+len(none.KeptSatellites[1])+len(none.KeptSatellites[2]) != 0 || !slices.Equal(none.MaskedSatellites, references[0].SatelliteIDs) {
		t.Errorf("a mask above every satellite gives %+v", none)
	}

	chosen := orbitalResult[[]RTKArcReferenceEntry](t)(RTKReferenceSatellites(base, references, RTKReferenceChoice{}))
	if len(chosen) != 1 || chosen[0].System != GNSSSystemGPS {
		t.Fatalf("references = %+v", chosen)
	}
	// The satellite with the highest elevation is the last that a rising mask keeps.
	mask := 0.0
	for ; mask < 90; mask++ {
		kept := orbitalResult[RTKElevationMaskResult](t)(ApplyRTKElevationMask(base, positions[:1], mask)).KeptSatellites[0]
		if len(kept) == 1 {
			if kept[0] != chosen[0].SatelliteID {
				t.Errorf("%s stands highest, the reference is %s", kept[0], chosen[0].SatelliteID)
			}
			break
		}
	}
	if mask == 90 {
		t.Error("no mask keeps one satellite")
	}

	stated := orbitalResult[[]RTKArcReferenceEntry](t)(RTKReferenceSatellites(base, references, RTKReferenceChoice{ReferenceMode: RTKArcReferenceSatellite, ReferenceSatellite: "G03"}))
	perSystem := RTKReferenceChoice{ReferenceMode: RTKArcReferencePerSystem, ReferencePerSystem: stated}
	if again := orbitalResult[[]RTKArcReferenceEntry](t)(RTKReferenceSatellites(base, references, perSystem)); !reflect.DeepEqual(again, []RTKArcReferenceEntry{{System: GNSSSystemGPS, SatelliteID: "G03"}}) {
		t.Errorf("stated reference = %+v", again)
	}
	for name, choice := range map[string]RTKReferenceChoice{
		"a satellite without its mode": {ReferenceSatellite: "G03"},
		"a list without its mode":      {ReferencePerSystem: stated},
		"a satellite nobody observed":  {ReferenceMode: RTKArcReferenceSatellite, ReferenceSatellite: "G09"},
		"an unknown mode":              {ReferenceMode: 9},
	} {
		if _, err := RTKReferenceSatellites(base, references, choice); err == nil {
			t.Errorf("%s is accepted", name)
		}
		if _, err := RTKDoubleDifferences(epochs[0], choice, nil); err == nil {
			t.Errorf("%s is accepted for double differences", name)
		}
	}
}

func TestRTKDoubleDifferences(t *testing.T) {
	epochs, _, _ := rtkStepEpochs(t)
	epoch := epochs[0]
	epoch.Rover = epoch.Rover[:4]
	got := orbitalResult[RTKDoubleDifferenceSet](t)(RTKDoubleDifferences(epoch, RTKReferenceChoice{}, nil))
	if !reflect.DeepEqual(got.References, []RTKArcReferenceEntry{{System: GNSSSystemGPS, SatelliteID: "G01"}}) || !slices.Equal(got.DroppedSatellites, []string{"G06"}) || len(got.Rows) != 3 {
		t.Fatalf("differences = %+v", got)
	}
	for i, row := range got.Rows {
		want := (epoch.Rover[i+1].CodeM - epoch.Base[i+1].CodeM) - (epoch.Rover[0].CodeM - epoch.Base[0].CodeM)
		if row.SatelliteID != epoch.Base[i+1].SatelliteID || row.ReferenceSatelliteID != "G01" || row.AmbiguityID == "" || math.Abs(row.CodeM-want) > 1e-7 || math.Abs(row.PhaseM-want) > 1e-7 {
			t.Errorf("row %d = %+v, want %g m", i, row, want)
		}
	}
	elevations := []RTKSatelliteElevation{{"G01", 10}, {"G02", 20}, {"G03", 70}, {"G05", 40}}
	if high := orbitalResult[RTKDoubleDifferenceSet](t)(RTKDoubleDifferences(epoch, RTKReferenceChoice{}, elevations)); high.References[0].SatelliteID != "G03" {
		t.Errorf("reference with elevations = %+v", high.References)
	}
	if _, err := RTKDoubleDifferences(epoch, RTKReferenceChoice{}, []RTKSatelliteElevation{}); err == nil {
		t.Error("an empty list of elevations is accepted")
	}
}

func TestRTKCodeSmoothingAndCycleSlips(t *testing.T) {
	epochs, _, _ := rtkStepEpochs(t)
	epochs[0].Base[1].CodeM += 3
	smooth := orbitalResult[RTKPreparedEpochs](t)(SmoothRTKCode(epochs, 100))
	if len(smooth.Epochs) != 3 || len(smooth.Epochs[2].Base) != 5 || len(smooth.DroppedSatellites) != 0 {
		t.Fatalf("smoothed epochs = %+v", smooth)
	}
	// An error of 3 m in the first of three epochs weighs a third.
	for epoch, share := range []float64{3, 1.5, 1} {
		row := smooth.Epochs[epoch].Base[1]
		if row.SatelliteID != "G02" || math.Abs(row.CodeM-row.PhaseM-share) > 1e-6 {
			t.Errorf("epoch %d: code minus phase = %g m, want %g", epoch, row.CodeM-row.PhaseM, share)
		}
	}
	if _, err := SmoothRTKCode(epochs, 0); err == nil {
		t.Error("a window of no epoch is accepted")
	}

	epochs[1].Rover[2].HasLLI, epochs[1].Rover[2].LLI = true, 1
	if _, err := PrepareRTKCycleSlips(epochs, RTKCycleSlipError); err == nil {
		t.Error("the policy that refuses a slip accepts one")
	}
	dropped := orbitalResult[RTKPreparedEpochs](t)(PrepareRTKCycleSlips(epochs, RTKCycleSlipDropSatellite))
	if !slices.Equal(dropped.DroppedSatellites, []string{"G03"}) || len(dropped.Epochs[0].Rover) != 4 || len(dropped.SplitArcs) != 0 {
		t.Errorf("dropped = %+v", dropped)
	}
	split := orbitalResult[RTKPreparedEpochs](t)(PrepareRTKCycleSlips(epochs, RTKCycleSlipSplitArc))
	if len(split.SplitArcs) == 0 || split.SplitArcs[0].SatelliteID != "G03" || len(split.DroppedSatellites) != 0 {
		t.Fatalf("split = %+v", split)
	}
	if before, after := split.Epochs[0].Rover[2].AmbiguityID, split.Epochs[1].Rover[2].AmbiguityID; before == after {
		t.Errorf("the ambiguity %s goes on after the slip", before)
	}
}

func TestRTKDualCycleSlips(t *testing.T) {
	epochs := make([]RTKDualObservationEpoch, 3)
	for i, arc := range syntheticRTKDualArcEpochs(t) {
		epochs[i] = RTKDualObservationEpoch{EpochSortKey: string(rune('a' + i)), HasGapTimeS: true, GapTimeS: float64(30 * i)}
		for _, row := range arc.Observations {
			epochs[i].Base = append(epochs[i].Base, RTKDualReceiverObservation{row.SatelliteID, row.Base})
			epochs[i].Rover = append(epochs[i].Rover, RTKDualReceiverObservation{row.SatelliteID, row.Rover})
		}
	}
	whole := orbitalResult[RTKPreparedDualEpochs](t)(PrepareDualRTKCycleSlips(epochs, RTKCycleSlipError, CycleSlipOptions{}))
	if len(whole.Epochs) != 3 || len(whole.SplitArcs) != 0 || !reflect.DeepEqual(whole.Epochs[1].Base[0].Observation.Phi1Cycles, epochs[1].Base[0].Observation.Phi1Cycles) {
		t.Fatalf("epochs without a slip = %+v", whole)
	}
	epochs[1].Rover[2].Observation.HasLLI1, epochs[1].Rover[2].Observation.LLI1 = true, 1
	if _, err := PrepareDualRTKCycleSlips(epochs, RTKCycleSlipError, CycleSlipOptions{}); err == nil {
		t.Error("the policy that refuses a slip accepts one")
	}
	dropped := orbitalResult[RTKPreparedDualEpochs](t)(PrepareDualRTKCycleSlips(epochs, RTKCycleSlipDropSatellite, CycleSlipOptions{}))
	if !slices.Equal(dropped.DroppedSatellites, []string{"G03"}) || len(dropped.Epochs[0].Base) != 4 {
		t.Errorf("dropped = %+v", dropped)
	}
	split := orbitalResult[RTKPreparedDualEpochs](t)(PrepareDualRTKCycleSlips(epochs, RTKCycleSlipSplitArc, CycleSlipOptions{}))
	if len(split.SplitArcs) == 0 || split.SplitArcs[0].SatelliteID != "G03" {
		t.Errorf("split = %+v", split)
	}
}

func TestRTKSolutionDetails(t *testing.T) {
	config := syntheticRTKFixedConfig(t)
	fixed := orbitalResource[*RTKFixedSolution](t)(SolveRTKFixed(config))
	float := orbitalResource[*RTKFloatSolution](t)(fixed.FloatSolution())
	for name, solution := range map[string]interface {
		Residuals() ([]RTKResidual, error)
		BaselineCovariance() ([3][3]float64, error)
	}{"fixed": fixed, "float": float} {
		residuals := orbitalResult[[]RTKResidual](t)(solution.Residuals())
		if len(residuals) != 12 {
			t.Fatalf("%s: %d residuals, want 12", name, len(residuals))
		}
		last := residuals[11]
		if last.EpochIndex != 2 || last.SatelliteID != "G06" || last.ReferenceSatelliteID != "G01" || last.AmbiguityID != "G06" || math.Abs(last.CodeM) > 1e-3 || last.CodeSigmaM <= last.PhaseSigmaM || last.CodeM/last.CodeSigmaM != last.CodeNormalized {
			t.Errorf("%s: last residual = %+v", name, last)
		}
		covariance := orbitalResult[[3][3]float64](t)(solution.BaselineCovariance())
		for i := range 3 {
			if covariance[i][i] <= 0 || math.Abs(covariance[i][(i+1)%3]-covariance[(i+1)%3][i]) > 1e-10*covariance[i][i] {
				t.Errorf("%s: covariance = %v", name, covariance)
			}
		}
	}
	covariance := orbitalResult[[]float64](t)(float.AmbiguityCovariance())
	inverse := orbitalResult[[]float64](t)(float.AmbiguityCovarianceInverse())
	if len(covariance) != 16 || len(inverse) != 16 {
		t.Fatalf("%d and %d values, want 16", len(covariance), len(inverse))
	}
	for i := range 4 {
		for j := range 4 {
			sum := 0.0
			for k := range 4 {
				sum += covariance[4*i+k] * inverse[4*k+j]
			}
			if want := map[bool]float64{true: 1}[i == j]; math.Abs(sum-want) > 1e-5 {
				t.Errorf("product [%d][%d] = %g", i, j, sum)
			}
		}
	}
	if satellites := orbitalResult[[]RTKAmbiguitySatellite](t)(fixed.AmbiguitySatellites()); !reflect.DeepEqual(satellites, config.AmbiguitySatellites) {
		t.Errorf("satellites of the ambiguities = %+v", satellites)
	}
	unchecked := orbitalResult[RTKResidualValidation](t)(fixed.Validation())
	if unchecked.Checked != config.ResidualOptions.ThresholdSigmaEnabled || len(unchecked.Exclusions) != 0 {
		t.Errorf("validation = %+v", unchecked)
	}

	// One wrong code is found and its satellite goes.
	config = syntheticRTKFixedConfig(t)
	config.Epochs[1].NonReference[2].RoverCodeM += 50
	config.ResidualOptions = RTKResidualValidationOptions{ThresholdSigmaEnabled: true, ThresholdSigma: 5, MaxExclusions: 1}
	checked := orbitalResult[RTKResidualValidation](t)(orbitalResource[*RTKFixedSolution](t)(SolveRTKFixed(config)).Validation())
	if !checked.Checked || checked.ThresholdSigma != 5 || checked.MaxExclusions != 1 || !slices.Equal(checked.ExcludedSatellites, []string{"G05"}) || len(checked.Exclusions) != 1 {
		t.Fatalf("validation = %+v", checked)
	}
	if row := checked.Exclusions[0]; row.SatelliteID != "G05" || row.IsPhase || math.Abs(row.NormalizedResidual) <= 5 || row.ThresholdSigma != 5 {
		t.Errorf("exclusion = %+v", row)
	}
}

func TestRTKFilterGoesOnFromItsState(t *testing.T) {
	config := syntheticRTKFixedConfig(t)
	update := RTKFilterUpdateConfig{BaseECEFM: config.BaseECEFM, Model: config.Model}
	for _, id := range []string{"G01", "G02", "G03", "G05", "G06"} {
		update.Wavelengths = append(update.Wavelengths, RTKFloatMapEntry{ID: id, Value: 0.190293672798365})
		update.Offsets = append(update.Offsets, RTKFloatMapEntry{ID: id})
	}
	update.Options.ReportResiduals = true
	references := []RTKFilterReference{{System: GNSSSystemGPS, AmbiguityID: "G01"}}
	filter := orbitalResource[*RTKFilter](t)(NewRTKFilter(references, [3]float64{1.5, -0.5, 2.5}, 10, 100))
	fixed := false
	for i, epoch := range config.Epochs {
		result := orbitalResult[RTKFilterUpdate](t)(filter.Update(epoch, update))
		// The first epoch fixes and holds every ambiguity, so that none is left to search.
		if len(result.Residuals) != 4 || len(result.Ambiguities) == 0 || (result.Search != nil) != (i == 0) {
			t.Errorf("epoch %d = %+v", i, result)
		}
		if fixed = fixed || result.IntegerFixed; fixed && distanceM(result.ReportedBaselineM, [3]float64{1, -1, 2}) > 1e-3 {
			t.Errorf("epoch %d: baseline %v", i, result.ReportedBaselineM)
		}
	}
	state := orbitalResult[RTKFilterState](t)(filter.State())
	if size := 3 + len(state.Ambiguities); !fixed || state.EpochCount != 3 || len(state.Held) == 0 || !reflect.DeepEqual(state.References, references) || len(state.Information) != size*size {
		t.Fatalf("fixed %v, state = %+v", fixed, state)
	}

	second := orbitalResource[*RTKFilter](t)(NewRTKFilterFromState(state))
	if copied := orbitalResult[RTKFilterState](t)(second.State()); !reflect.DeepEqual(copied, state) {
		t.Errorf("the new filter has the state %+v, want %+v", copied, state)
	}
	want := orbitalResult[RTKFilterUpdate](t)(filter.Update(config.Epochs[2], update))
	if got := orbitalResult[RTKFilterUpdate](t)(second.Update(config.Epochs[2], update)); !reflect.DeepEqual(got, want) {
		t.Errorf("the filter from the state gives %+v, want %+v", got, want)
	}

	// A refused epoch leaves the filter as it was.
	before := orbitalResult[RTKFilterState](t)(filter.State())
	broken := config.Epochs[2]
	broken.NonReference = slices.Clone(broken.NonReference)
	broken.NonReference[0].BaseCodeM = math.NaN()
	if _, err := filter.Update(broken, update); err == nil {
		t.Error("a code that is not a number is accepted")
	}
	if after := orbitalResult[RTKFilterState](t)(filter.State()); !reflect.DeepEqual(after, before) {
		t.Error("a refused epoch changed the filter")
	}
	for name, change := range map[string]func(*RTKFilterState){
		"no version":      func(s *RTKFilterState) { s.Version = 0 },
		"another version": func(s *RTKFilterState) { s.Version++ },
	} {
		changed := state
		change(&changed)
		err := func() error {
			filter, err := NewRTKFilterFromState(changed)
			if err != nil {
				return err
			}
			defer func() { _ = filter.Close() }()
			_, err = filter.Update(config.Epochs[2], update)
			return err
		}()
		if err == nil || !strings.Contains(err.Error(), "version") {
			t.Errorf("%s: %v", name, err)
		}
	}
	twice := config.Epochs[2]
	twice.NonReference = append(slices.Clone(twice.NonReference), twice.NonReference[1])
	if _, err := filter.Update(twice, update); err == nil || !strings.Contains(err.Error(), "RTK ambiguity "+twice.NonReference[1].SDAmbiguityID+" has no column or is named twice") {
		t.Errorf("an ambiguity twice in an epoch: %v", err)
	}
	state.Information = state.Information[1:]
	if _, err := NewRTKFilterFromState(state); err == nil {
		t.Error("an information matrix with a missing value is accepted")
	}
	if err := filter.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := filter.State(); err != ErrClosed {
		t.Errorf("State after Close = %v", err)
	}
	if _, err := new(RTKFilter).Update(broken, update); err != ErrClosed {
		t.Errorf("Update of an empty filter = %v", err)
	}
}
