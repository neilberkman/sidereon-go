//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"math"
	"testing"
)

func newYear(year, minute int) CalendarEpoch {
	return CalendarEpoch{Year: year, Month: 1, Day: 1, Hour: minute / 60, Minute: minute % 60}
}

func TestStepsOfAPropagationCoverItsStates(t *testing.T) {
	start := CartesianState{PositionKm: [3]float64{7000, 0, 0}, VelocityKmPerS: [3]float64{0, 7.5, 1}}
	config := PropagationConfig{PositionKm: start.PositionKm, VelocityKmPerS: start.VelocityKmPerS}
	last, dense, err := PropagateStateWithDenseOutput(config, 600, PropagationEnvironment{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, dense)
	segments := orbitalResult[[]DenseSegment](t)(dense.Segments())
	if len(segments) == 0 || segments[0].Start.PositionKm != start.PositionKm {
		t.Fatalf("segments %+v", segments)
	}
	total := 0.0
	for _, segment := range segments {
		total += segment.StepSeconds
	}
	if math.Abs(total-600) > 1e-9 {
		t.Errorf("the steps take %v s", total)
	}
	gravity := orbitalResource[*TwoBodyGravity](t)(NewTwoBodyGravity(398600.4418))
	derivative := orbitalResult[StateDerivative](t)(gravity.Derivative(start, nil))
	if derivative.PositionRateKmPerS != start.VelocityKmPerS {
		t.Errorf("position rate %v", derivative.PositionRateKmPerS)
	}
	// The first stage is the derivative at the start.
	stage := segments[0].Stages[0]
	for axis := range 3 {
		for _, pair := range [][2]float64{
			{stage.PositionRateKmPerS[axis], derivative.PositionRateKmPerS[axis]},
			{stage.VelocityRateKmPerS2[axis], derivative.VelocityRateKmPerS2[axis]},
		} {
			if math.Abs(pair[0]-pair[1]) > 1e-8*math.Abs(pair[1]) {
				t.Errorf("axis %d: stage %v, derivative %v", axis, pair[0], pair[1])
			}
		}
	}
	if state := orbitalResult[CartesianState](t)(dense.State(600)); state.PositionKm != last.PositionKm {
		t.Errorf("last state %+v, want %+v", state, last)
	}
	for _, outside := range []float64{601, math.NaN()} {
		requireStatusCode(t, "outside", second(dense.State(outside)), StatusInvalidArgument)
	}
	if err := second((*DenseOutput)(nil).Segments()); err != ErrClosed {
		t.Errorf("no output: %v", err)
	}
}

func TestForceAfterTheUT1TableIsReported(t *testing.T) {
	// 2025-11-21 and the day after; the late state is of 2028.
	samples := []IERS2010EopSample{
		{MJDUTC: 61000, XpArcsec: 0.1, YpArcsec: 0.3, Ut1MinusUTCS: 0.05},
		{MJDUTC: 61001, XpArcsec: 0.1, YpArcsec: 0.3, Ut1MinusUTCS: 0.05},
	}
	strict := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider(samples))
	permissive := orbitalResource[*IERS2010EarthOrientationProvider](t)(strict.WithValidity(true))
	field := orbitalResource[*SphericalHarmonicGravity](t)(SphericalHarmonicGravityEGM96(4, 4))
	model := orbitalResource[*ForceModel](t)(field.AsForceModel())
	inside := (61000-51544.5)*86400 + 43200
	for _, run := range []struct {
		name     string
		provider *IERS2010EarthOrientationProvider
		epoch    float64
		want     UT1DegradeReason
		refused  bool
	}{
		{"permissive, late", permissive, 883569600, UT1DegradedAfterCoverage, false},
		{"permissive, inside", permissive, inside, UT1NotDegraded, false},
		{"strict, late", strict, 883569600, UT1NotDegraded, true},
	} {
		state := CartesianState{EpochTDBSeconds: run.epoch, PositionKm: [3]float64{7000, 0, 0}, VelocityKmPerS: [3]float64{0, 7.5, 1}}
		reason, err := PropagationUT1Degraded(func() error {
			return second(model.Acceleration(state, &PropagationContext{EarthOrientation: run.provider}))
		})
		if run.refused {
			requireStatusCode(t, run.name, err, StatusUT1OutsideCoverage)
		} else if err != nil {
			t.Errorf("%s: %v", run.name, err)
		}
		if reason != run.want {
			t.Errorf("%s: reason %v, want %v", run.name, reason, run.want)
		}
	}
	// The record belongs to one propagation.
	if reason, err := PropagationUT1Degraded(func() error { return nil }); err != nil || reason != UT1NotDegraded {
		t.Errorf("without a propagation: %v, %v", reason, err)
	}
	requireStatusCode(t, "no function", second(PropagationUT1Degraded(nil)), StatusInvalidArgument)
}

// reducedOrbitTLE is a satellite of the first day of a year.
func reducedOrbitTLE(t *testing.T, year string) *TLE {
	t.Helper()
	line1 := "1 25544U 98067A   " + year + "001.00000000  .00001614  00000-0  31745-4 0  9993"
	return orbitalResource[*TLE](t)(ParseTLEWithPolicy(line1, fixtureISSLine2, TLEFilePolicyLenient))
}

// reducedModes runs a call in both modes. The strict mode refuses only late epochs.
func reducedModes[T any](t *testing.T, label string, late bool, call func(permissive bool) (T, UT1DegradeReason, error)) T {
	t.Helper()
	_, reason, err := call(false)
	if late {
		requireStatusCode(t, label, err, StatusUT1OutsideCoverage)
	} else if err != nil {
		t.Errorf("%s: %v", label, err)
	}
	if reason != UT1NotDegraded {
		t.Errorf("%s: reason %v in the strict mode", label, reason)
	}
	want := UT1NotDegraded
	if late {
		want = UT1DegradedAfterCoverage
	}
	value, reason, err := call(true)
	if err != nil || reason != want {
		t.Errorf("%s: reason %v, %v", label, reason, err)
	}
	return value
}

func TestReducedOrbitReportsTheUseOfTheLongTermUT1(t *testing.T) {
	for _, run := range []struct {
		year int
		text string
		late bool
	}{{2018, "18", false}, {2050, "50", true}} {
		source := ReducedOrbitSource{TLE: reducedOrbitTLE(t, run.text)}
		start, end, at := newYear(run.year, 0), newYear(run.year, 90), newYear(run.year, 17)
		sampling := ReducedOrbitSourceSampling{Start: start, End: end, CadenceS: 300}
		steps := reducedModes(t, "steps", run.late, func(permissive bool) ([]OrbitSourceStep, UT1DegradeReason, error) {
			steps, reason, err := SampleReducedOrbitSource(source, sampling, 0, permissive)
			if run.late && !permissive && err == nil {
				// Each step has its own reason.
				err = stepError(t, steps)
			}
			return steps, reason, err
		})
		var truth []ECEFSample
		for _, step := range steps {
			if step.Kind != OrbitSourceStepPosition || len(step.Error) != 0 {
				t.Fatalf("step %+v", step)
			}
			truth = append(truth, ECEFSample{Epoch: step.Epoch, XM: step.PositionECEFM[0], YM: step.PositionECEFM[1], ZM: step.PositionECEFM[2]})
		}
		if len(truth) != 19 {
			t.Fatalf("%d steps", len(truth))
		}

		type fitted struct {
			elements ReducedOrbitElements
			stats    ReducedOrbitFitStats
		}
		fit := reducedModes(t, "fit", run.late, func(permissive bool) (fitted, UT1DegradeReason, error) {
			elements, stats, reason, err := ReducedOrbitFitWithValidity(truth, UTC, ReducedOrbitCircularSecular, permissive)
			return fitted{elements, stats}, reason, err
		})
		options := ReducedOrbitSourceFitOptions{Sampling: sampling, Model: ReducedOrbitCircularSecular}
		ofSource := reducedModes(t, "fit of a source", run.late, func(permissive bool) (fitted, UT1DegradeReason, error) {
			elements, stats, reason, err := ReducedOrbitFitSource(source, options, 0, permissive)
			return fitted{elements, stats.Fit}, reason, err
		})
		if fit != ofSource || fit.stats.SampleCount != 19 {
			t.Errorf("fit %+v, of the source %+v", fit, ofSource)
		}
		position := reducedModes(t, "position", run.late, func(permissive bool) ([3]float64, UT1DegradeReason, error) {
			return fit.elements.PositionWithValidity(at, UTC, ReducedOrbitECEF, permissive)
		})
		if state := reducedModes(t, "position and velocity", run.late, func(permissive bool) ([2][3]float64, UT1DegradeReason, error) {
			position, velocity, reason, err := fit.elements.PositionVelocityWithValidity(at, UTC, ReducedOrbitECEF, permissive)
			return [2][3]float64{position, velocity}, reason, err
		}); state[0] != position || state[1] == ([3]float64{}) {
			t.Errorf("state %v, position %v", state, position)
		}
		// The inertial frame does not read UT1.
		if _, reason, err := fit.elements.PositionWithValidity(at, UTC, ReducedOrbitGCRS, true); err != nil || reason != UT1NotDegraded {
			t.Errorf("inertial: %v, %v", reason, err)
		}

		type drift struct {
			entries   []ReducedOrbitDriftEntry
			summary   ReducedOrbitDriftSummary
			requested int
		}
		read := func(report *ReducedOrbitDriftReport, reason UT1DegradeReason, err error) (*drift, UT1DegradeReason, error) {
			if err != nil {
				return nil, reason, err
			}
			defer func() { _ = report.Close() }()
			entries, summary, requested, err := report.Output()
			return &drift{entries, summary, requested}, reason, err
		}
		compare := ReducedOrbitSourceDriftOptions{Sampling: sampling, ThresholdM: 500}
		same := func(label string, left, right *drift) {
			t.Helper()
			if left == nil || right == nil {
				t.Fatalf("%s: no report", label)
			}
			if left.summary != right.summary || len(left.entries) != 19 || len(right.entries) != 19 || left.requested != right.requested {
				t.Errorf("%s: %+v and %+v", label, left, right)
			}
		}
		same("drift",
			reducedModes(t, "drift", run.late, func(permissive bool) (*drift, UT1DegradeReason, error) {
				return read(ReducedOrbitDriftWithValidity(fit.elements, truth, UTC, 500, permissive))
			}),
			reducedModes(t, "drift of a source", run.late, func(permissive bool) (*drift, UT1DegradeReason, error) {
				return read(ReducedOrbitDriftSource(fit.elements, UTC, source, compare, 0, permissive))
			}))

		piecewise := reducedModes(t, "pieces", run.late, func(permissive bool) (*ReducedOrbitPiecewise, UT1DegradeReason, error) {
			pieces, reason, err := ReducedOrbitFitPiecewiseWithValidity(truth, UTC, ReducedOrbitCircularSecular, start, end, 2700, permissive)
			if err == nil {
				closeAfterTest(t, pieces)
			}
			return pieces, reason, err
		})
		ofSourcePieces := reducedModes(t, "pieces of a source", run.late, func(permissive bool) (*ReducedOrbitPiecewise, UT1DegradeReason, error) {
			pieces, stats, reason, err := ReducedOrbitFitPiecewiseSource(source, options, 2700, 0, permissive)
			if err == nil {
				closeAfterTest(t, pieces)
				if stats.RequestedSamples != 19 {
					t.Errorf("%d samples requested", stats.RequestedSamples)
				}
			}
			return pieces, reason, err
		})
		position = reducedModes(t, "piece position", run.late, func(permissive bool) ([3]float64, UT1DegradeReason, error) {
			return piecewise.PositionWithValidity(at, ReducedOrbitECEF, permissive)
		})
		if state := reducedModes(t, "piece state", run.late, func(permissive bool) ([3]float64, UT1DegradeReason, error) {
			position, _, reason, err := ofSourcePieces.PositionVelocityWithValidity(at, ReducedOrbitECEF, permissive)
			return position, reason, err
		}); state != position {
			t.Errorf("pieces give %v and %v", position, state)
		}
		same("drift of pieces",
			reducedModes(t, "piece drift", run.late, func(permissive bool) (*drift, UT1DegradeReason, error) {
				return read(piecewise.DriftWithValidity(truth, 500, permissive))
			}),
			reducedModes(t, "piece drift of a source", run.late, func(permissive bool) (*drift, UT1DegradeReason, error) {
				return read(piecewise.DriftSource(source, compare, 0, permissive))
			}))

		// The scale of the elements is that of the source.
		_, _, err := ReducedOrbitDriftSource(fit.elements, GPST, source, compare, 0, true)
		requireInvalidArgumentNaming(t, "scale", err, "the orbit is in GPST")
		_, _, _, err = ReducedOrbitFitSource(source, options, 5, true)
		requireStatusCode(t, "limit of the steps", err, StatusInvalidArgument)
	}
	_, _, err := SampleReducedOrbitSource(ReducedOrbitSource{}, ReducedOrbitSourceSampling{Start: newYear(2018, 0), End: newYear(2018, 2), CadenceS: 60}, 0, false)
	requireStatusCode(t, "no source", err, StatusInvalidArgument)
}

// stepError is the refusal of UT1 that the steps have, if all have it.
func stepError(t *testing.T, steps []OrbitSourceStep) error {
	t.Helper()
	for _, step := range steps {
		if step.Kind == OrbitSourceStepPosition || step.PositionECEFM != ([3]float64{}) || !json.Valid(step.Error) {
			t.Errorf("step %+v", step)
		}
	}
	return &StatusError{Code: StatusUT1OutsideCoverage}
}

func TestStepOfADecayedSatelliteHasItsReason(t *testing.T) {
	down := orbitalResource[*TLE](t)(ParseTLEWithPolicy(decayedLine1, fixtureISSLine2, TLEFilePolicyLenient))
	day := func(minute int) CalendarEpoch { return CalendarEpoch{Year: 2018, Month: 9, Day: 1, Minute: minute} }
	steps, reason, err := SampleReducedOrbitSource(ReducedOrbitSource{TLE: down}, ReducedOrbitSourceSampling{Start: day(0), End: day(2), CadenceS: 60}, 0, false)
	if err != nil || reason != UT1NotDegraded || len(steps) != 3 {
		t.Fatalf("%+v, %v, %v", steps, reason, err)
	}
	for minute, step := range steps {
		var detail struct {
			Kind  string `json:"kind"`
			Error struct {
				Kind string `json:"kind"`
			} `json:"error"`
		}
		if err := json.Unmarshal(step.Error, &detail); err != nil {
			t.Fatal(err)
		}
		if step.Kind != OrbitSourceStepSGP4 || step.Epoch != day(minute) || detail.Kind != "sgp4" || detail.Error.Kind == "" {
			t.Errorf("step %+v with %s", step, step.Error)
		}
	}
}
