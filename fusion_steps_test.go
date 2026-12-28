//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func fusionStepState(layout FusionErrorStateLayout) FusionFilterState {
	rows, _ := fusionCovarianceDimension(layout)
	state := FusionFilterState{Nav: FusionNavState{EpochJ2000S: 1000, PositionECEFM: [3]float64{6378137, 0, 0}, AttitudeBodyToECEF: [9]float64{1, 0, 0, 0, 1, 0, 0, 0, 1}}, Layout: layout, Covariance: make([]float64, rows*rows)}
	for i := range rows {
		state.Covariance[i*rows+i] = 4
	}
	// Position and velocity along x are correlated.
	state.Covariance[3], state.Covariance[3*rows] = 1, 1
	return state
}

func TestFilterFromAStateWithItsCovariance(t *testing.T) {
	for _, layout := range []FusionErrorStateLayout{FusionFifteenState, FusionTwentyOneState} {
		config := orbitalResult[FusionFilterConfig](t)(DefaultFusionFilterConfig())
		config.Layout = layout
		state := fusionStepState(layout)
		if layout == FusionTwentyOneState {
			state.Nav.AccelScaleFactor = [3]float64{1e-4, 2e-4, 3e-4}
		}
		filter := orbitalResource[*FusionFilter](t)(NewFusionFilterFromState(state, config))
		if got := orbitalResult[FusionFilterState](t)(filter.FilterState()); !reflect.DeepEqual(got, state) {
			t.Errorf("state of the filter: %+v", got.Nav)
		}
		if got := orbitalResult[[]float64](t)(filter.Covariance()); !reflect.DeepEqual(got, state.Covariance) {
			t.Error("the covariance of the filter differs")
		}
	}
	config := orbitalResult[FusionFilterConfig](t)(DefaultFusionFilterConfig())
	config.Layout = FusionFifteenState
	scale, short, negative := fusionStepState(FusionFifteenState), fusionStepState(FusionFifteenState), fusionStepState(FusionFifteenState)
	scale.Nav.GyroScaleFactor[0], short.Covariance, negative.Covariance[0] = 1e-3, short.Covariance[1:], -4
	for name, state := range map[string]FusionFilterState{"another layout": fusionStepState(FusionTwentyOneState), "scale factors": scale, "size": short} {
		requireStatusCode(t, name, second(NewFusionFilterFromState(state, config)), StatusInvalidArgument)
	}
	requireStatusCode(t, "negative variance", second(NewFusionFilterFromState(negative, config)), StatusSolve)
}

func TestCorrectionOfAState(t *testing.T) {
	state := fusionStepState(FusionFifteenState)
	// One row that measures the x coordinate: P = 4, R = 4, so the gain is 1/2.
	correction := FusionCorrection{Innovation: []float64{2}, Design: make([]float64, 15), MeasurementCovariance: []float64{4}}
	correction.Design[0] = 1
	for name, correct := range map[string]func(FusionCorrection, FusionCorrectionOptions) (FusionFilterState, FusionCorrectionReport, error){"EKF": state.CorrectEKF, "UKF": state.CorrectUKF} {
		corrected, report, err := correct(correction, FusionCorrectionOptions{})
		if err != nil {
			t.Fatal(name, err)
		}
		near := func(what string, got, want float64) {
			t.Helper()
			if math.Abs(got-want) > 1e-6 {
				t.Errorf("%s: %s %v, want %v", name, what, got, want)
			}
		}
		if !report.Applied || report.StateDimension != 15 || report.InnovationDimension != 1 || report.AcceptedRows != 1 || len(report.KalmanGain) != 15 || len(report.ErrorState) != 15 || report.InnovationGate != nil || report.JointInnovationGate != nil {
			t.Fatalf("%s: %+v", name, report)
		}
		near("NIS", report.NIS, .5)
		near("innovation covariance", report.InnovationCovariance[0], 8)
		near("gain of the position", report.KalmanGain[0], .5)
		near("gain of the velocity", report.KalmanGain[3], .125)
		near("variance of the position", corrected.Covariance[0], 2)
		near("variance of the velocity", corrected.Covariance[3*15+3], 4-1./8)
		near("position error", report.ErrorState[0], 1)
		applied := orbitalResult[FusionNavState](t)(ApplyFusionErrorState(state.Nav, [15]float64(report.ErrorState)))
		near("position", corrected.Nav.PositionECEFM[0], applied.PositionECEFM[0])
		near("size of the correction", math.Abs(corrected.Nav.PositionECEFM[0]-state.Nav.PositionECEFM[0]), 1)
		joseph := orbitalResult[[]float64](t)(JosephCovarianceUpdate(15, 1, state.Covariance, correction.Design, report.KalmanGain, correction.MeasurementCovariance))
		for i := range joseph {
			near("Joseph form", corrected.Covariance[i], joseph[i])
		}

		far := correction
		far.Innovation = []float64{100}
		same, report, err := correct(far, FusionCorrectionOptions{InnovationGate: &FusionInnovationGate{ThresholdSigma: 3, MinRows: 1}})
		if gate := report.InnovationGate; err != nil || report.Applied || !reflect.DeepEqual(same, state) || gate == nil || !gate.Coasted || gate.InputRows != 1 || gate.Gate.ThresholdSigma != 3 || !gate.HasMaxRejectedAbsNormalizedInnovation || math.Abs(gate.MaxRejectedAbsNormalizedInnovation-100/math.Sqrt(8)) > 1e-6 {
			t.Errorf("%s: rejected row: %+v, %v", name, report, err)
		}
		same, report, err = correct(far, FusionCorrectionOptions{HasJointInnovationGateProbability: true, JointInnovationGateProbability: .01})
		if gate := report.JointInnovationGate; err != nil || report.Applied || !reflect.DeepEqual(same, state) || gate == nil || gate.Accepted || gate.DOF != 1 || gate.Probability != .01 {
			t.Errorf("%s: rejected measurement: %+v, %v", name, report, err)
		}
	}

	gate, transform := &FusionInnovationGate{ThresholdSigma: 3, MinRows: 1}, &FusionUKFTransform{Alpha: .3, Beta: 2}
	short, wide := correction, correction
	short.Design, wide.MeasurementCovariance = short.Design[1:], []float64{4, 0}
	for name, c := range map[string]struct {
		correction FusionCorrection
		options    FusionCorrectionOptions
	}{
		"no rows": {FusionCorrection{}, FusionCorrectionOptions{}}, "short design": {short, FusionCorrectionOptions{}}, "wide covariance": {wide, FusionCorrectionOptions{}},
		"two tests":   {correction, FusionCorrectionOptions{InnovationGate: gate, HasJointInnovationGateProbability: true, JointInnovationGateProbability: .01}},
		"probability": {correction, FusionCorrectionOptions{JointInnovationGateProbability: .01}},
		"transform":   {correction, FusionCorrectionOptions{UKFTransform: transform}},
	} {
		_, _, err := state.CorrectEKF(c.correction, c.options)
		requireStatusCode(t, name, err, StatusInvalidArgument)
	}
	if _, _, err := state.CorrectUKF(correction, FusionCorrectionOptions{UKFTransform: transform}); err != nil {
		t.Errorf("own sigma points: %v", err)
	}
}

func TestMatricesOfTheErrorState(t *testing.T) {
	state, spec := fusionStepState(FusionFifteenState), orbitalResult[FusionIMUSpec](t)(FusionIMUPreset(FusionIMUMEMS))
	force, rate := [3]float64{9.8, 0, 0}, [3]float64{0, 0, .01}
	const dt = .5
	system := orbitalResult[[]float64](t)(FusionSystemMatrix(state.Nav, FusionFifteenState, force, rate, spec, nil))
	identity := [9]float64{1, 0, 0, 0, 1, 0, 0, 0, 1}
	if same := orbitalResult[[]float64](t)(FusionSystemMatrix(state.Nav, FusionFifteenState, force, rate, spec, &identity)); !reflect.DeepEqual(same, system) {
		t.Error("sensor axes along the body differ from none")
	}
	turned := [9]float64{0, 1, 0, -1, 0, 0, 0, 0, 1}
	if other := orbitalResult[[]float64](t)(FusionSystemMatrix(state.Nav, FusionFifteenState, force, rate, spec, &turned)); reflect.DeepEqual(other, system) {
		t.Error("the axes of the sensors have no effect")
	}
	if system[3] != 1 || system[0] != 0 {
		t.Errorf("the position changes by %v times the velocity", system[3])
	}
	transition := orbitalResult[[]float64](t)(FusionTransitionMatrix(FusionFifteenState, system, dt))
	for i := range 15 {
		for j := range 15 {
			want := dt * system[i*15+j]
			if i == j {
				want++
			}
			for k := range 15 {
				want += dt * dt / 2 * system[i*15+k] * system[k*15+j]
			}
			if math.Abs(transition[i*15+j]-want) > 1e-12 {
				t.Fatalf("transition %d,%d = %v, want %v", i, j, transition[i*15+j], want)
			}
		}
	}
	noise := orbitalResult[[]float64](t)(FusionProcessNoise(FusionFifteenState, spec, dt))
	if want := spec.AccelVRWMPerSqrtS * spec.AccelVRWMPerSqrtS * dt; math.Abs(noise[3*15+3]-want) > 1e-12*want {
		t.Errorf("noise of the velocity %v, want %v", noise[3*15+3], want)
	}
	predicted := orbitalResult[[]float64](t)(PredictFusionCovariance(FusionFifteenState, state.Covariance, transition, noise))
	var want float64
	for i := range 15 {
		for j := range 15 {
			want += transition[i] * state.Covariance[i*15+j] * transition[j]
		}
	}
	if want += noise[0]; math.Abs(predicted[0]-want) > 1e-9 {
		t.Errorf("predicted variance %v, want %v", predicted[0], want)
	}
	if n := len(orbitalResult[[]float64](t)(FusionProcessNoise(FusionTwentyOneState, spec, dt))); n != 21*21 {
		t.Errorf("%d values of the noise for 21 states", n)
	}
	for name, err := range map[string]error{
		"another size": second(FusionTransitionMatrix(FusionTwentyOneState, system, dt)), "layout": second(FusionTransitionMatrix(9, system, dt)),
		"negative step": second(FusionProcessNoise(FusionFifteenState, spec, -1)), "short noise": second(PredictFusionCovariance(FusionFifteenState, state.Covariance, transition, noise[1:])),
		"gain": second(JosephCovarianceUpdate(15, 1, state.Covariance, make([]float64, 15), make([]float64, 14), []float64{1})),
	} {
		requireStatusCode(t, name, err, StatusInvalidArgument)
	}

	rounded, wrong := []float64{1, 1, 1, 1 - 1e-16}, []float64{1, 2, 2, 1}
	fixed := orbitalResult[[]float64](t)(ReprojectFusionCovariance(rounded, 2))
	if ok := orbitalResult[bool](t)(FusionCovarianceIsPSD(fixed, 2)); !ok || fixed[1] != fixed[2] || math.Abs(fixed[3]-1) > 1e-12 {
		t.Errorf("reprojected covariance %v", fixed)
	}
	if ok := orbitalResult[bool](t)(FusionCovarianceIsPSD(wrong, 2)); ok {
		t.Error("a covariance with a negative eigenvalue passes")
	}
	requireStatusCode(t, "negative eigenvalue", second(ReprojectFusionCovariance(wrong, 2)), StatusSolve)
	for name, err := range map[string]error{
		"no rows": second(FusionCovarianceIsPSD(nil, 0)), "no rows to reproject": second(ReprojectFusionCovariance(nil, 0)),
		"no states": second(JosephCovarianceUpdate(0, 1, nil, nil, nil, []float64{1})),
	} {
		requireInvalidArgumentNaming(t, name, err, "must not be empty")
	}
}

func TestTightUpdateOverAnySource(t *testing.T) {
	sp3, epoch := fusionConstantSource(t)
	functions := &EphemerisFunctions{ClockIncludesRelativity: true, State: func(satellite string, _, _ float64) (EphemerisFunctionState, error) {
		if satellite != "G08" {
			return EphemerisFunctionState{}, nil
		}
		return EphemerisFunctionState{PositionECEFM: [3]float64{0, 0, 4096000}, HasClock: true}, nil
	}}
	update := func(source EphemerisSource, mode FusionTightUpdateMode) (FusionState, FusionCorrectionReport, error) {
		t.Helper()
		config := fusionGateConfig(t, FusionEKF, true, true)
		config.TightModel = &FusionTightModelOptions{InitialClockBiasVarianceM2: 2, InitialClockDriftVarianceM2PerS2: 3}
		filter := fusionLiteralFilter(t, config, epoch, 0, [3]float64{0, 0, 4095968})
		if err := second(filter.LastCorrection()); err == nil {
			t.Error("a filter without an update has a correction")
		}
		var history *FusionRTSHistoryBuilder
		if mode == FusionTightRecorded {
			history = orbitalResource[*FusionRTSHistoryBuilder](t)(NewFusionRTSHistoryBuilderFromFilter(filter))
		}
		if _, _, err := filter.UpdateTight(fusionClockEpoch(epoch, [2]float64{1, 2}), source, history, mode); err != nil {
			return FusionState{}, FusionCorrectionReport{}, err
		}
		report := orbitalResult[FusionCorrectionReport](t)(filter.LastCorrection())
		return orbitalResult[FusionState](t)(filter.State()), report, nil
	}
	want, report, err := update(sp3, FusionTightDirect)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Applied || report.StateDimension != 17 || report.InnovationDimension != 2 || report.UT1Departure != UT1NotDegraded || math.Abs(report.NIS-(1./3+4./7)) > 1e-9 {
		t.Errorf("last correction: %+v", report)
	}
	for _, mode := range []FusionTightUpdateMode{FusionTightDirect, FusionTightRecorded, FusionTightTimeSync} {
		for name, source := range map[string]EphemerisSource{"SP3": sp3, "reference": EphemerisSourceFromSP3(sp3), "functions": functions} {
			got, _, err := update(source, mode)
			if err != nil || math.Abs(got.TightClockBiasM-want.TightClockBiasM) > 1e-9 || math.Abs(got.TightClockDriftMPerS-want.TightClockDriftMPerS) > 1e-6 || name != "functions" && got != want {
				t.Errorf("%v over %s: %v, %v, want %v", mode, name, got.TightClockBiasM, err, want.TightClockBiasM)
			}
		}
	}
	own := errors.New("no state")
	if _, _, err := update(&EphemerisFunctions{State: func(string, float64, float64) (EphemerisFunctionState, error) { return EphemerisFunctionState{}, own }}, FusionTightDirect); err != own {
		t.Errorf("error of the function: %v", err)
	}
	config := orbitalResult[FusionFilterConfig](t)(DefaultFusionFilterConfig())
	filter := fusionLiteralFilter(t, config, epoch, 1)
	history := orbitalResource[*FusionRTSHistoryBuilder](t)(NewFusionRTSHistoryBuilder())
	_, _, err = filter.UpdateTight(fusionClockEpoch(epoch, [2]float64{}), sp3, history, FusionTightDirect)
	requireStatusCode(t, "a history that records nothing", err, StatusInvalidArgument)
	if _, _, err := filter.UpdateTight(FusionTightEpoch{}, nil, nil, FusionTightDirect); !errors.Is(err, ErrClosed) {
		t.Errorf("no source: %v", err)
	}
}

func TestStatesOfAFilterRun(t *testing.T) {
	config := orbitalResult[FusionFilterConfig](t)(DefaultFusionFilterConfig())
	filter := fusionLiteralFilter(t, config, 1000, 1)
	builder := orbitalResource[*FusionRTSHistoryBuilder](t)(NewFusionRTSHistoryBuilderFromFilter(filter))
	covariance := []float64{1, 0, 0, 0, 1, 0, 0, 0, 1}
	var updated []FusionState
	for i := range 3 {
		at := 1001 + float64(i)
		sample := FusionIMUSample{EpochJ2000S: at, SpecificForceMPerS2: [3]float64{9.8, 0, 0}, DTS: 1}
		if err := filter.PropagateRecorded(sample, builder); err != nil {
			t.Fatal(err)
		}
		measurement := FusionLooseMeasurement{EpochJ2000S: at, PositionECEFM: [3]float64{6378138, 1, 2}, Covariance: covariance, SatellitesUsed: 8, SolutionValid: true}
		result := orbitalResult[FusionUpdate](t)(filter.UpdateLooseRecorded(measurement, builder))
		if report := orbitalResult[FusionCorrectionReport](t)(filter.LastCorrection()); report.NIS != result.NIS || report.InnovationDimension != result.Rows || !report.Applied {
			t.Errorf("last correction %+v, update %+v", report, result)
		}
		updated = append(updated, orbitalResult[FusionState](t)(filter.State()))
	}

	text := orbitalResult[[]byte](t)(filter.StateJSON())
	other := fusionLiteralFilter(t, config, 1000, 1)
	if err := other.RestoreStateJSON(text); err != nil {
		t.Fatal(err)
	}
	if got := orbitalResult[FusionState](t)(other.State()); got != updated[2] {
		t.Errorf("restored state %+v", got)
	}
	if again := orbitalResult[[]byte](t)(other.StateJSON()); string(again) != string(text) {
		t.Error("the text of the restored state differs")
	}
	if err := second(other.LastCorrection()); err == nil {
		t.Error("a restored filter has a correction")
	}
	for name, bad := range map[string][]byte{"no text": nil, "no state": []byte("{}"), "half": text[:len(text)/2]} {
		if err := other.RestoreStateJSON(bad); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if got := orbitalResult[FusionState](t)(other.State()); got != updated[2] {
		t.Error("a refused text changes the filter")
	}

	history := orbitalResource[*FusionRTSHistory](t)(builder.Finish())
	smoothed := orbitalResource[*SmoothedFusionTrajectory](t)(history.Smooth())
	count := orbitalResult[int](t)(history.EpochCount())
	for i := range count {
		before, after := orbitalResult[FusionState](t)(history.PredictedState(i)), orbitalResult[FusionState](t)(history.UpdatedState(i))
		if !reflect.DeepEqual(before.PositionECEFM[:], orbitalResult[[]float64](t)(history.PredictedPosition(i))) || !reflect.DeepEqual(after.PositionECEFM[:], orbitalResult[[]float64](t)(history.UpdatedPosition(i))) {
			t.Errorf("epoch %d: the positions of the states differ", i)
		}
		epoch := orbitalResult[FusionRTSEpoch](t)(history.Epoch(i))
		first, last := orbitalResult[[]float64](t)(history.PredictedCovariance(i)), orbitalResult[[]float64](t)(history.UpdatedCovariance(i))
		if n := epoch.AugmentedDimension * epoch.AugmentedDimension; len(first) != n || len(last) != n || last[0] > first[0] {
			t.Errorf("epoch %d: %d and %d values of %d, variance %v after %v", i, len(first), len(last), n, last[0], first[0])
		}
		state := orbitalResult[FusionState](t)(smoothed.State(i))
		if !reflect.DeepEqual(state.PositionECEFM[:], orbitalResult[[]float64](t)(smoothed.PositionECEF(i))) || state.EpochJ2000S != epoch.EpochJ2000S || state.AttitudeBodyToECEF == [9]float64{} {
			t.Errorf("smoothed epoch %d: %+v", i, state)
		}
	}
	if last := orbitalResult[FusionState](t)(history.UpdatedState(count - 1)); last.VelocityECEFMPerS != updated[2].VelocityECEFMPerS || last.AccelBiasMPerS2 != updated[2].AccelBiasMPerS2 {
		t.Errorf("last epoch %+v, want %+v", last, updated[2])
	}
	for _, err := range []error{second(history.UpdatedState(count)), second(smoothed.State(-1)), second(history.PredictedCovariance(count))} {
		if err == nil {
			t.Error("an epoch that is not there is read")
		}
	}
	if err := second((*SmoothedFusionTrajectory)(nil).State(0)); !errors.Is(err, ErrClosed) {
		t.Errorf("no trajectory: %v", err)
	}
}
