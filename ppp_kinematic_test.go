//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"os"
	"reflect"
	"testing"
)

func pppKinematicSP3(t *testing.T) *SP3 {
	t.Helper()
	data, err := os.ReadFile("testdata/sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")
	if err != nil {
		t.Fatal(err)
	}
	sp3, err := LoadSP3(data)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, sp3)
	return sp3
}

func pppKinematicEpoch(observations ...PPPObservation) PPPEpoch {
	return PPPEpoch{Civil: CivilDateTime{Year: 2026, Month: 4, Day: 30, Hour: 9, Minute: 45}, JDWhole: 2461160, JDFraction: -0.09375, TRxJ2000S: 830000000, Observations: observations}
}

func pppDiagonal(dimension int, value float64) []float64 {
	out := make([]float64, dimension*dimension)
	for index := range dimension {
		out[index*dimension+index] = value
	}
	return out
}

func pppKinematicDefaults(t *testing.T) (*PPPKinematicConfig, *PPPKinematicState) {
	t.Helper()
	config, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, config)
	state, err := config.InitialState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	return config, state
}

func TestPPPKinematicDefaultsAndValueEquality(t *testing.T) {
	config, initial := pppKinematicDefaults(t)
	info, err := config.Info()
	if err != nil {
		t.Fatal(err)
	}
	want := PPPKinematicConfigInfo{
		Motion:                        PPPKinematicMotionModel{Kind: PPPKinematicMotionHold},
		ProcessNoise:                  PPPKinematicProcessNoise{Position: PPPKinematicPositionProcessNoise{Kind: PPPKinematicPositionRandomWalk, SpectralDensity: 1}, ClockWhiteM2S: 100, ZTDRandomWalkM2S: 1e-6},
		NewAmbiguityVarianceM2:        1e8,
		Weights:                       PPPMeasurementWeights{Code: 1, Phase: 100},
		InitialCovarianceElementCount: 25,
	}
	if info != want {
		t.Fatalf("kinematic defaults = %+v", info)
	}
	values, err := initial.Values()
	if err != nil {
		t.Fatal(err)
	}
	if values.PositionM != ([3]float64{}) || values.ClockM != 0 || values.ZTDResidualM != 0 || len(values.Ambiguities) != 0 || !reflect.DeepEqual(values.CovarianceM2, pppDiagonal(5, 1e8)) {
		t.Fatalf("initial state = %+v", values)
	}
	if dimension, err := initial.Dimension(); err != nil || dimension != 5 {
		t.Fatalf("initial dimension = %d, %v", dimension, err)
	}
	state, err := DefaultPPPKinematicState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	if equal, err := state.Equal(initial); err != nil || !equal {
		t.Fatalf("default state differs from the configured initial state: %v, %v", equal, err)
	}
	rebuilt, err := NewPPPKinematicState(values)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, rebuilt)
	if equal, err := rebuilt.Equal(state); err != nil || !equal {
		t.Fatalf("rebuilt state equality = %v, %v", equal, err)
	}
	moved, err := NewPPPKinematicState(PPPKinematicStateValues{ClockM: 1, CovarianceM2: pppDiagonal(5, 1e8)})
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, moved)
	if equal, err := moved.Equal(state); err != nil || equal {
		t.Fatalf("state inequality = %v, %v", equal, err)
	}
	other, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, other)
	if equal, err := config.Equal(other); err != nil || !equal {
		t.Fatalf("default configuration equality = %v, %v", equal, err)
	}

	dynamics := PPPKinematicDynamics{
		Motion:                 PPPKinematicMotionModel{Kind: PPPKinematicMotionConstantVelocity, VelocityMS: [3]float64{3, -2, 1}},
		ProcessNoise:           PPPKinematicProcessNoise{Position: PPPKinematicPositionProcessNoise{Kind: PPPKinematicPositionWhiteNoiseAcceleration, SpectralDensity: 0.25}, ClockWhiteM2S: 5, ZTDRandomWalkM2S: 7, AmbiguityHoldM2S: 11},
		NewAmbiguityVarianceM2: 99,
	}
	if err := other.SetDynamics(dynamics); err != nil {
		t.Fatal(err)
	}
	changed, err := other.Info()
	if err != nil || changed.Motion != dynamics.Motion || changed.ProcessNoise != dynamics.ProcessNoise || changed.NewAmbiguityVarianceM2 != 99 {
		t.Fatalf("configured dynamics = %+v, %v", changed, err)
	}
	if equal, err := config.Equal(other); err != nil || equal {
		t.Fatalf("configuration inequality = %v, %v", equal, err)
	}
	var status *StatusError
	unknown := dynamics
	unknown.Motion.Kind = 2
	if err := other.SetDynamics(unknown); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("unknown motion kind error = %v", err)
	}
	unknown = dynamics
	unknown.ProcessNoise.Position.Kind = 2
	if err := other.SetDynamics(unknown); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("unknown process-noise kind error = %v", err)
	}

	if err := other.SetInitialState(moved); err != nil {
		t.Fatal(err)
	}
	configured, err := other.InitialState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, configured)
	if equal, err := configured.Equal(moved); err != nil || !equal {
		t.Fatalf("configured initial state equality = %v, %v", equal, err)
	}

	_, float, _, _ := pppFixture(t)
	float.Weights = PPPMeasurementWeights{Code: 2, Phase: 50, ElevationWeighting: true}
	if err := other.SetMeasurementConfig(float); err != nil {
		t.Fatal(err)
	}
	if measured, err := other.Info(); err != nil || measured.Weights != float.Weights || measured.TropoEnabled || measured.EstimateZTD {
		t.Fatalf("measurement configuration = %+v, %v", measured, err)
	}

	if _, err := NewPPPKinematicState(PPPKinematicStateValues{}); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("missing covariance error = %v", err)
	}
	if text, err := PPPKinematicSolveErrorSingularGeometry.Text(); err != nil || text != "kinematic PPP geometry is singular" {
		t.Fatalf("kinematic text = %q, %v", text, err)
	}
	if _, err := PPPKinematicSolveErrorKind(6).Text(); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("unknown kinematic kind error = %v", err)
	}
}

func TestPPPKinematicPredictionValuesAndRefusals(t *testing.T) {
	config, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, config)
	if err := config.SetDynamics(PPPKinematicDynamics{
		Motion:                 PPPKinematicMotionModel{Kind: PPPKinematicMotionConstantVelocity, VelocityMS: [3]float64{3, -2, 1}},
		ProcessNoise:           PPPKinematicProcessNoise{Position: PPPKinematicPositionProcessNoise{Kind: PPPKinematicPositionRandomWalk, SpectralDensity: 3}, ClockWhiteM2S: 5, ZTDRandomWalkM2S: 7, AmbiguityHoldM2S: 11},
		NewAmbiguityVarianceM2: 99,
	}); err != nil {
		t.Fatal(err)
	}
	state, err := NewPPPKinematicState(PPPKinematicStateValues{PositionM: [3]float64{1, 2, 3}, CovarianceM2: pppDiagonal(5, 4)})
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	if err := PredictPPPKinematicState(state, 2, []string{"G08#1"}, config); err != nil {
		t.Fatal(err)
	}
	values, err := state.Values()
	if err != nil {
		t.Fatal(err)
	}
	if values.PositionM != ([3]float64{7, -2, 5}) || !reflect.DeepEqual(values.Ambiguities, []PPPFloatMapEntry{{ID: "G08#1"}}) {
		t.Fatalf("predicted state = %+v", values)
	}
	if dimension, err := state.Dimension(); err != nil || dimension != 6 || len(values.CovarianceM2) != 36 {
		t.Fatalf("predicted dimension = %d (%d covariance entries), %v", dimension, len(values.CovarianceM2), err)
	}
	wantDiagonal := []float64{10, 10, 10, 14, 18, 121}
	for row := range 6 {
		for column := range 6 {
			want := 0.0
			if row == column {
				want = wantDiagonal[row]
			}
			if values.CovarianceM2[row*6+column] != want {
				t.Fatalf("predicted covariance [%d][%d] = %g, want %g", row, column, values.CovarianceM2[row*6+column], want)
			}
		}
	}

	defaults, initial := pppKinematicDefaults(t)
	if err := PredictPPPKinematicState(initial, 2, []string{"G01"}, defaults); err != nil {
		t.Fatal(err)
	}
	predicted, err := initial.Values()
	if err != nil || !reflect.DeepEqual(predicted.Ambiguities, []PPPFloatMapEntry{{ID: "G01"}}) || len(predicted.CovarianceM2) != 36 || predicted.CovarianceM2[35] != 1e8 {
		t.Fatalf("default prediction = %+v, %v", predicted, err)
	}

	indefinite := make([]float64, 25)
	indefinite[0], indefinite[6], indefinite[1], indefinite[5] = 1, 1, 2, 2
	refused, err := NewPPPKinematicState(PPPKinematicStateValues{CovarianceM2: indefinite})
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, refused)
	err = PredictPPPKinematicState(refused, 0, nil, defaults)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPKinematic, "invalid_input", "kinematic PPP covariance positive semidefinite", "must be positive semidefinite within tolerance")
	if err := PredictPPPKinematicState(refused, 0, []string{"G\x0001"}, defaults); err == nil {
		t.Fatal("embedded NUL in an ambiguity ID was accepted")
	}
}

func TestPPPKinematicCorrectionAndSolve(t *testing.T) {
	sp3 := pppKinematicSP3(t)
	config, state := pppKinematicDefaults(t)
	summary, err := CorrectPPPKinematicState(sp3, 0, pppKinematicEpoch(), state, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, summary)
	values, err := summary.Values()
	if err != nil {
		t.Fatal(err)
	}
	if values.InnovationRMSM != 0 || len(values.UsedSatellites) != 0 || len(values.SSRBiasExclusions) != 0 || len(values.UnplacedObservations) != 0 {
		t.Fatalf("empty-epoch summary = %+v", values)
	}
	corrected, err := state.Values()
	if err != nil || !reflect.DeepEqual(corrected.CovarianceM2, pppDiagonal(5, 1e8)) {
		t.Fatalf("empty-epoch correction changed the covariance: %+v, %v", corrected, err)
	}
	repeat, err := CorrectPPPKinematicState(sp3, 0, pppKinematicEpoch(), state, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, repeat)
	if equal, err := summary.Equal(repeat); err != nil || !equal {
		t.Fatalf("summary equality = %v, %v", equal, err)
	}

	unplaceable := PPPObservation{SatelliteID: "G01", AmbiguityID: "G01"}
	epochs := []PPPEpoch{pppKinematicEpoch(unplaceable)}
	result, err := SolvePPPKinematic(sp3, epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, result)
	solutions, err := result.Epochs()
	if err != nil || len(solutions) != 1 {
		t.Fatalf("kinematic solutions = %+v, %v", solutions, err)
	}
	solution := solutions[0]
	wantCovariance := [3][3]float64{{1e8, 0, 0}, {0, 1e8, 0}, {0, 0, 1e8}}
	if solution.Status != PPPKinematicEpochPredictedOnly || solution.PositionM != ([3]float64{}) || solution.PositionCovarianceM2 != wantCovariance || len(solution.UsedSatellites) != 0 {
		t.Fatalf("predicted-only solution = %+v", solution)
	}
	if len(solution.UnplacedObservations) != 1 || solution.UnplacedObservations[0].Reason != PPPUnplacedObservationCodeNotPositive || solution.UnplacedObservations[0].SatelliteID != "G01" {
		t.Fatalf("unplaced observations = %+v", solution.UnplacedObservations)
	}
	again, err := SolvePPPKinematic(sp3, epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, again)
	if equal, err := result.Equal(again); err != nil || !equal {
		t.Fatalf("result equality = %v, %v", equal, err)
	}
	other, err := SolvePPPKinematic(sp3, []PPPEpoch{pppKinematicEpoch(PPPObservation{SatelliteID: "G02", AmbiguityID: "G02"})}, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, other)
	if equal, err := result.Equal(other); err != nil || equal {
		t.Fatalf("result inequality = %v, %v", equal, err)
	}
	unplacedSummary, err := CorrectPPPKinematicState(sp3, 3, pppKinematicEpoch(unplaceable), state, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, unplacedSummary)
	unplacedValues, err := unplacedSummary.Values()
	if err != nil || len(unplacedValues.UnplacedObservations) != 1 || unplacedValues.UnplacedObservations[0].EpochIndex != 3 || unplacedValues.UnplacedObservations[0].Reason != PPPUnplacedObservationCodeNotPositive {
		t.Fatalf("unplaced summary = %+v, %v", unplacedValues, err)
	}
	if equal, err := summary.Equal(unplacedSummary); err != nil || equal {
		t.Fatalf("summary inequality = %v, %v", equal, err)
	}

	_, err = SolvePPPKinematic(sp3, nil, config)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPKinematic, "invalid_input", "kinematic PPP epochs", "must not be empty")
	_, err = SolvePPPKinematic(sp3, []PPPEpoch{pppKinematicEpoch()}, config)
	pppFieldRefusal(t, err, EngineErrorFamilyPPPKinematic, "invalid_input", "kinematic PPP epoch observations", "must not be empty")
}

func TestPPPKinematicSolveTracksStaticFixture(t *testing.T) {
	sp3, float, _, _ := pppFixture(t)
	config, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, config)
	if err := config.SetMeasurementConfig(float); err != nil {
		t.Fatal(err)
	}
	start, err := NewPPPKinematicState(PPPKinematicStateValues{PositionM: float.InitialState.PositionM, CovarianceM2: pppDiagonal(5, 1e8)})
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, start)
	if err := config.SetInitialState(start); err != nil {
		t.Fatal(err)
	}
	result, err := SolvePPPKinematic(sp3, float.Epochs, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, result)
	solutions, err := result.Epochs()
	if err != nil || len(solutions) != 1 {
		t.Fatalf("kinematic solutions = %+v, %v", solutions, err)
	}
	solution := solutions[0]
	if solution.Status != PPPKinematicEpochUpdated || !reflect.DeepEqual(solution.UsedSatellites, []string{"G08", "G10", "G16", "G18", "G20", "G21"}) || len(solution.Ambiguities) != 6 {
		t.Fatalf("updated solution = %+v", solution)
	}

	// The same epoch through the stepwise route gives the batch solve's bits.
	state, err := config.InitialState()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	ambiguities := make([]string, len(float.Epochs[0].Observations))
	for index, observation := range float.Epochs[0].Observations {
		ambiguities[index] = observation.AmbiguityID
	}
	if err := PredictPPPKinematicState(state, 0, ambiguities, config); err != nil {
		t.Fatal(err)
	}
	summary, err := CorrectPPPKinematicState(sp3, 0, float.Epochs[0], state, config)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, summary)
	stepped, err := state.Values()
	if err != nil {
		t.Fatal(err)
	}
	update, err := summary.Values()
	if err != nil {
		t.Fatal(err)
	}
	if stepped.PositionM != solution.PositionM || stepped.ClockM != solution.ClockM || !reflect.DeepEqual(stepped.Ambiguities, solution.Ambiguities) || update.InnovationRMSM != solution.InnovationRMSM || !reflect.DeepEqual(update.UsedSatellites, solution.UsedSatellites) {
		t.Fatalf("stepwise state %+v / %+v differs from the batch solution %+v", stepped, update, solution)
	}
	for row := range 3 {
		for column := range 3 {
			if stepped.CovarianceM2[row*len(ambiguities)+row*5+column] != solution.PositionCovarianceM2[row][column] {
				t.Fatalf("stepwise covariance [%d][%d] differs from the batch solution", row, column)
			}
		}
	}
}

func TestPPPKinematicHandlesCloseCleanly(t *testing.T) {
	sp3 := pppKinematicSP3(t)
	config, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	state, err := DefaultPPPKinematicState()
	if err != nil {
		t.Fatal(err)
	}
	live, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, live)
	summary, err := CorrectPPPKinematicState(sp3, 0, pppKinematicEpoch(), state, config)
	if err != nil {
		t.Fatal(err)
	}
	result, err := SolvePPPKinematic(sp3, []PPPEpoch{pppKinematicEpoch(PPPObservation{SatelliteID: "G01", AmbiguityID: "G01"})}, config)
	if err != nil {
		t.Fatal(err)
	}
	for _, handle := range []testCloseable{config, state, summary, result} {
		for range 2 {
			if err := handle.Close(); err != nil {
				t.Fatalf("close %T = %v", handle, err)
			}
		}
	}
	closedCalls := map[string]func() error{
		"config info":          func() error { _, err := config.Info(); return err },
		"config initial state": func() error { _, err := config.InitialState(); return err },
		"config equal":         func() error { _, err := config.Equal(live); return err },
		"config dynamics":      func() error { return config.SetDynamics(PPPKinematicDynamics{}) },
		"config initial":       func() error { return live.SetInitialState(state) },
		"config measurement":   func() error { return config.SetMeasurementConfig(PPPFloatConfig{}) },
		"state values":         func() error { _, err := state.Values(); return err },
		"state dimension":      func() error { _, err := state.Dimension(); return err },
		"state equal":          func() error { _, err := state.Equal(state); return err },
		"predict":              func() error { return PredictPPPKinematicState(state, 1, nil, live) },
		"predict config":       func() error { return PredictPPPKinematicState(nil, 1, nil, config) },
		"correct": func() error {
			_, err := CorrectPPPKinematicState(sp3, 0, pppKinematicEpoch(), state, live)
			return err
		},
		"solve":          func() error { _, err := SolvePPPKinematic(sp3, nil, config); return err },
		"solve nil SP3":  func() error { _, err := SolvePPPKinematic(nil, nil, live); return err },
		"summary values": func() error { _, err := summary.Values(); return err },
		"summary equal":  func() error { _, err := summary.Equal(summary); return err },
		"result epochs":  func() error { _, err := result.Epochs(); return err },
		"result equal":   func() error { _, err := result.Equal(result); return err },
	}
	for name, call := range closedCalls {
		if err := call(); !errors.Is(err, ErrClosed) {
			t.Errorf("%s after close = %v, want ErrClosed", name, err)
		}
	}
}

// pppLabelledCovariance lays named variances and covariances out row-major in
// the given state order.
func pppLabelledCovariance(order []string, entries map[[2]string]float64) []float64 {
	index := make(map[string]int, len(order))
	for position, label := range order {
		index[label] = position
	}
	out := make([]float64, len(order)*len(order))
	for pair, value := range entries {
		row, column := index[pair[0]], index[pair[1]]
		out[row*len(order)+column] = value
		out[column*len(order)+row] = value
	}
	return out
}

func TestPPPKinematicStateKeepsCovarianceWithUnorderedAmbiguities(t *testing.T) {
	entries := map[[2]string]float64{
		{"x", "x"}: 4, {"y", "y"}: 5, {"z", "z"}: 6, {"clock", "clock"}: 7, {"ztd", "ztd"}: 8,
		{"G21", "G21"}: 1, {"G08", "G08"}: 1e6, {"R05", "R05"}: 9,
		{"G21", "G08"}: 0.5, {"G21", "R05"}: 0.25, {"G08", "R05"}: 2,
		{"x", "G21"}: 0.125, {"clock", "G08"}: 0.75, {"ztd", "R05"}: -0.375,
	}
	fixed := []string{"x", "y", "z", "clock", "ztd"}
	givenOrder := append(append([]string(nil), fixed...), "G21", "G08", "R05")
	ascendingOrder := append(append([]string(nil), fixed...), "G08", "G21", "R05")
	position := [3]float64{1, 2, 3}
	unordered := PPPKinematicStateValues{
		PositionM: position, ClockM: 4, ZTDResidualM: 5,
		Ambiguities:  []PPPFloatMapEntry{{ID: "G21", Value: 11}, {ID: "G08", Value: 22}, {ID: "R05", Value: 33}},
		CovarianceM2: pppLabelledCovariance(givenOrder, entries),
	}
	ascending := PPPKinematicStateValues{
		PositionM: position, ClockM: 4, ZTDResidualM: 5,
		Ambiguities:  []PPPFloatMapEntry{{ID: "G08", Value: 22}, {ID: "G21", Value: 11}, {ID: "R05", Value: 33}},
		CovarianceM2: pppLabelledCovariance(ascendingOrder, entries),
	}
	given := append([]float64(nil), unordered.CovarianceM2...)
	state, err := NewPPPKinematicState(unordered)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, state)
	if !reflect.DeepEqual(unordered.CovarianceM2, given) || unordered.Ambiguities[0].ID != "G21" {
		t.Fatal("construction changed the caller's values")
	}
	values, err := state.Values()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(values, ascending) {
		t.Fatalf("state built from unordered ambiguities = %+v, want %+v", values, ascending)
	}
	reference, err := NewPPPKinematicState(ascending)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, reference)
	if equal, err := state.Equal(reference); err != nil || !equal {
		t.Fatalf("unordered and ascending constructions differ: %v, %v", equal, err)
	}

	// Dropping every ambiguity but G08 leaves G08 with the variance and the
	// clock covariance the caller gave it.
	config, err := DefaultPPPKinematicConfig()
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, config)
	if err := PredictPPPKinematicState(state, 0, []string{"G08"}, config); err != nil {
		t.Fatal(err)
	}
	kept, err := state.Values()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(kept.Ambiguities, []PPPFloatMapEntry{{ID: "G08", Value: 22}}) || len(kept.CovarianceM2) != 36 {
		t.Fatalf("state after dropping ambiguities = %+v", kept)
	}
	if kept.CovarianceM2[5*6+5] != 1e6 || kept.CovarianceM2[3*6+5] != 0.75 || kept.CovarianceM2[5*6+3] != 0.75 {
		t.Fatalf("G08 variance = %g, clock covariance = %g / %g, want 1e6 and 0.75", kept.CovarianceM2[5*6+5], kept.CovarianceM2[3*6+5], kept.CovarianceM2[5*6+3])
	}

	// A covariance of the wrong size is refused in either order.
	short := unordered
	short.CovarianceM2 = short.CovarianceM2[:63]
	var status *StatusError
	if _, err := NewPPPKinematicState(short); !errors.As(err, &status) || status.Code != StatusInvalidArgument {
		t.Fatalf("short covariance error = %v", err)
	}
}
