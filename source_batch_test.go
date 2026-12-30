//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
)

const batchSpeedMS = 343

// The names of the C functions in the texts of the batch and of the single call.
const batchName, singleName = "sidereon_locate_source_batch", "sidereon_locate_source_with_subproblem"

func batchSensors() []SourceSensor {
	var sensors []SourceSensor
	for _, position := range [][2]float64{{0, 0}, {410, 5}, {395, 300}, {-10, 320}, {180, 140}} {
		sensors = append(sensors, SourceSensor{Dimension: 2, PositionM: [3]float64{position[0], position[1]}})
	}
	return sensors
}

// batchArrivals gives 40 events. Row 3 has a time too few, row 8 a NaN, row 13 no
// times, row 17 an infinity, row 21 times too far apart to solve and row 26 a time
// too many. Row 30 has a time that does not fit the others.
func batchArrivals(sensors []SourceSensor) [][]float64 {
	arrivalsS := make([][]float64, 40)
	for i := range arrivalsS {
		shift := float64(i)
		for _, sensor := range sensors {
			distance := math.Hypot(12+7*shift-sensor.PositionM[0], 90-3*shift-sensor.PositionM[1])
			arrivalsS[i] = append(arrivalsS[i], 0.25*shift+distance/batchSpeedMS)
		}
	}
	arrivalsS[3] = arrivalsS[3][:len(sensors)-1]
	arrivalsS[8][1] = math.NaN()
	arrivalsS[13] = nil
	arrivalsS[17][0] = math.Inf(1)
	arrivalsS[21] = []float64{1e200, -1e200, 3e200, 0, 1}[:len(sensors)]
	arrivalsS[26] = append(arrivalsS[26], 1)
	arrivalsS[30][len(sensors)-1] += 0.5
	return arrivalsS
}

// sourceRow writes every field of a solution. A number is written so that it reads
// back to the same bits.
func sourceRow(t *testing.T, solution *SourceSolution) string {
	t.Helper()
	covariance, present, err := solution.Covariance()
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%+v\n%+v %v\n%+v\n%+v", orbitalResult[SourceSolutionSummary](t)(solution.Summary()), covariance, present,
		orbitalResult[[]SourceResidual](t)(solution.Residuals()), orbitalResult[[]SourceSensorInfluence](t)(solution.Influences()))
}

// requireSameSourceError demands the error of the single call, apart from the name of
// the C function.
func requireSameSourceError(t *testing.T, label string, got, want error) {
	t.Helper()
	var row, single *StatusError
	var engine *EngineError
	if !errors.As(got, &row) || !errors.As(want, &single) || !errors.As(got, &engine) || single.Engine == nil {
		t.Fatalf("%s: %#v, the single call gives %#v", label, got, want)
	}
	renamed, renamedEngine := *row, *row.Engine
	renamed.Detail = strings.ReplaceAll(row.Detail, batchName, singleName)
	renamedEngine.Operation = strings.ReplaceAll(row.Engine.Operation, batchName, singleName)
	renamedEngine.Payload = bytes.ReplaceAll(row.Engine.Payload, []byte(batchName), []byte(singleName))
	renamed.Engine = &renamedEngine
	if !reflect.DeepEqual(&renamed, single) {
		t.Fatalf("%s: %+v with %+v, the single call gives %+v with %+v", label, renamed, renamedEngine, *single, *single.Engine)
	}
}

// requireSingleSolves compares each row with LocateSourceWith and returns the number
// of rows that failed.
func requireSingleSolves(t *testing.T, sensors []SourceSensor, arrivalsS [][]float64, options *SourceLocateOptions, influence bool) int {
	t.Helper()
	failed := 0
	for _, parallel := range []bool{false, true} {
		batch := orbitalResource[*SourceBatch](t)(LocateSourceBatch(sensors, arrivalsS, batchSpeedMS, options, influence, parallel))
		if count := orbitalResult[int](t)(batch.Count()); count != len(arrivalsS) {
			t.Fatalf("%d rows for %d events", count, len(arrivalsS))
		}
		failed = 0
		for i, event := range arrivalsS {
			label := fmt.Sprintf("parallel %v, row %d", parallel, i)
			solution, err := batch.Solution(i)
			single, singleErr := LocateSourceWith(sensors, event, batchSpeedMS, options, influence)
			if err == nil && singleErr == nil {
				if got, want := sourceRow(t, solution), sourceRow(t, single); got != want {
					t.Fatalf("%s:\n%s\nthe single call gives\n%s", label, got, want)
				}
				closeAfterTest(t, solution)
				closeAfterTest(t, single)
				continue
			}
			failed++
			if solution != nil || single != nil || err == nil || singleErr == nil {
				t.Fatalf("%s: %v, the single call gives %v", label, err, singleErr)
			}
			if len(event) != len(sensors) {
				// The single call refuses the slice before the engine sees it.
				requireStatusCode(t, label, singleErr, StatusInvalidArgument)
				requireStatusEngineError(t, label, err, StatusInvalidArgument, EngineErrorFamilySourceLocalization, "invalid_input")
				continue
			}
			requireSameSourceError(t, label, err, singleErr)
		}
	}
	return failed
}

func TestSourceBatchRowsAreTheSingleSolves(t *testing.T) {
	sensors := batchSensors()
	arrivalsS := batchArrivals(sensors)
	defaults := orbitalResult[SourceLocateOptions](t)(SourceLocateOptionsInit())
	differences := defaults
	differences.Mode, differences.ReferenceSensor = SourceSolveTDOA, 2
	robust := defaults
	robust.Loss, robust.TimingSigmaS, robust.FScaleS = SourceLossCauchy, 1e-3, 2
	robust.Subproblem = TrustRegionSubproblemSciPy
	for name, options := range map[string]*SourceLocateOptions{"no options": nil, "arrival times": &defaults, "time differences": &differences, "robust": &robust} {
		for _, influence := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, influence %v", name, influence), func(t *testing.T) {
				if failed := requireSingleSolves(t, sensors, arrivalsS, options, influence); failed < 6 || failed > 10 {
					t.Fatalf("%d rows failed", failed)
				}
			})
		}
	}
}

// unevenArrivals gives 24 events around the sensors. Its times have errors of up to
// 0.024 s, so that a solve takes several steps. Row 5 has a time too few.
func unevenArrivals(sensors []SourceSensor) [][]float64 {
	arrivalsS := make([][]float64, 24)
	for i := range arrivalsS {
		source := [3]float64{float64(i*67%400) - 20, float64(i*91%350) - 10, float64(i * 29 % 90)}
		for j, sensor := range sensors {
			sum := 0.0
			for axis := range sensor.Dimension {
				sum += (source[axis] - sensor.PositionM[axis]) * (source[axis] - sensor.PositionM[axis])
			}
			arrivalsS[i] = append(arrivalsS[i], 0.25*float64(i)+math.Sqrt(sum)/batchSpeedMS+float64((7*i+11*j+i*j)%13-6)*0.004)
		}
	}
	arrivalsS[5] = arrivalsS[5][1:]
	return arrivalsS
}

// singleRows writes the solution or the error of LocateSourceWith for each event.
func singleRows(t *testing.T, sensors []SourceSensor, arrivalsS [][]float64, options SourceLocateOptions) []string {
	t.Helper()
	rows := make([]string, len(arrivalsS))
	for i, event := range arrivalsS {
		solution, err := LocateSourceWith(sensors, event, batchSpeedMS, &options, true)
		if err != nil {
			rows[i] = err.Error()
			continue
		}
		closeAfterTest(t, solution)
		rows[i] = sourceRow(t, solution)
	}
	return rows
}

// Each case changes one input of a solve. It has to change rows of the single call,
// so that a batch which leaves the input out cannot pass.
func TestSourceBatchUsesEachInput(t *testing.T) {
	flat := append(batchSensors(), SourceSensor{Dimension: 2, PositionM: [3]float64{250, -60}}, SourceSensor{Dimension: 2, PositionM: [3]float64{-70, 150}})
	flatWithSpeed := append([]SourceSensor(nil), flat...)
	flatWithSpeed[1].HasPropagationSpeed, flatWithSpeed[1].PropagationSpeedMS = true, 300
	solid := append([]SourceSensor(nil), flat...)
	for i, height := range []float64{0, 35, 5, 60, 120, 15, 80} {
		solid[i].Dimension, solid[i].PositionM[2] = 3, height
	}
	higher := append([]SourceSensor(nil), solid...)
	higher[4].PositionM[2] = 150
	solidWithSpeed := append([]SourceSensor(nil), solid...)
	solidWithSpeed[2].HasPropagationSpeed, solidWithSpeed[2].PropagationSpeedMS = true, 310

	defaults := orbitalResult[SourceLocateOptions](t)(SourceLocateOptionsInit())
	with := func(change func(*SourceLocateOptions)) SourceLocateOptions {
		options := defaults
		change(&options)
		return options
	}
	limited := with(func(o *SourceLocateOptions) { o.HasMaxNFEV, o.MaxNFEV = true, 2 })
	// Both steps of the solver give other bits here.
	soft := with(func(o *SourceLocateOptions) {
		o.Loss, o.TimingSigmaS, o.FScaleS = SourceLossSoftL1, 0.5, 0.01
		o.HasGTOL, o.GTOL = true, 1e-4
	})
	softSciPy := soft
	softSciPy.Subproblem = TrustRegionSubproblemSciPy
	for name, test := range map[string]struct {
		sensors, otherSensors []SourceSensor
		options, otherOptions SourceLocateOptions
	}{
		"own speed":         {flatWithSpeed, flat, defaults, defaults},
		"third coordinate":  {higher, solid, defaults, defaults},
		"own speed in 3-D":  {solidWithSpeed, solid, defaults, defaults},
		"evaluations":       {flat, flat, limited, defaults},
		"evaluations, 3-D":  {solidWithSpeed, solidWithSpeed, limited, defaults},
		"cost tolerance":    {flat, flat, with(func(o *SourceLocateOptions) { o.HasFTOL, o.FTOL = true, 1e-2 }), defaults},
		"step tolerance":    {flat, flat, with(func(o *SourceLocateOptions) { o.HasXTOL, o.XTOL = true, 1e-2 }), defaults},
		"gradient":          {flat, flat, with(func(o *SourceLocateOptions) { o.HasGTOL, o.GTOL = true, 1e-2 }), defaults},
		"step of the solve": {flatWithSpeed, flatWithSpeed, softSciPy, soft},
	} {
		t.Run(name, func(t *testing.T) {
			arrivalsS := unevenArrivals(test.sensors)
			rows, others := singleRows(t, test.sensors, arrivalsS, test.options), singleRows(t, test.otherSensors, arrivalsS, test.otherOptions)
			changed := 0
			for i := range rows {
				if rows[i] != others[i] {
					changed++
				}
			}
			t.Logf("%d of %d rows change", changed, len(rows))
			if changed == 0 {
				t.Error("the input changes no row")
			}
			failed := requireSingleSolves(t, test.sensors, arrivalsS, &test.options, true)
			t.Logf("%d of %d rows fail", failed, len(rows))
			if !test.options.HasMaxNFEV && failed == len(rows) {
				t.Error("no row is solved")
			}
		})
	}
}

func TestSourceBatchGivesASharedFaultToEveryRow(t *testing.T) {
	sensors := batchSensors()
	arrivalsS := batchArrivals(sensors)
	defaults := orbitalResult[SourceLocateOptions](t)(SourceLocateOptionsInit())
	sigma, reference := defaults, defaults
	sigma.TimingSigmaS = -1
	reference.Mode, reference.ReferenceSensor = SourceSolveTDOA, len(sensors)
	for name, options := range map[string]*SourceLocateOptions{"timing sigma": &sigma, "reference sensor": &reference} {
		if failed := requireSingleSolves(t, sensors, arrivalsS, options, true); failed != len(arrivalsS) {
			t.Errorf("%s: %d of %d rows failed", name, failed, len(arrivalsS))
		}
	}
	few := sensors[:2]
	if failed := requireSingleSolves(t, few, batchArrivals(few), nil, true); failed != len(arrivalsS) {
		t.Errorf("two sensors: %d of %d rows failed", failed, len(arrivalsS))
	}
	// The single call refuses a call without sensors before the engine sees it. Here
	// every event keeps its row, also when no event has a time.
	for _, arrivalsS := range [][][]float64{{nil, {1}}, {nil, {}, nil}} {
		for _, parallel := range []bool{false, true} {
			batch := orbitalResource[*SourceBatch](t)(LocateSourceBatch(nil, arrivalsS, batchSpeedMS, nil, true, parallel))
			if count := orbitalResult[int](t)(batch.Count()); count != len(arrivalsS) {
				t.Fatalf("no sensors: %d rows for %d events", count, len(arrivalsS))
			}
			for i := range arrivalsS {
				solution, err := batch.Solution(i)
				if status := requireStatusCode(t, "no sensors", err, StatusInvalidArgument); solution != nil || status.Engine == nil || status.Engine.Family != EngineErrorFamilySourceLocalization {
					t.Errorf("no sensors, row %d: %v", i, err)
				}
			}
		}
	}
}

func TestSourceBatchRefusesWhatTheSingleCallRefuses(t *testing.T) {
	sensors := batchSensors()
	arrivalsS := batchArrivals(sensors)
	flat := batchSensors()
	flat[1].Dimension = 4
	for name, test := range map[string]struct {
		sensors []SourceSensor
		options SourceLocateOptions
	}{
		"mode":             {sensors, SourceLocateOptions{Mode: 99}},
		"loss":             {sensors, SourceLocateOptions{Loss: 99}},
		"step":             {sensors, SourceLocateOptions{Subproblem: 99}},
		"unused option":    {sensors, SourceLocateOptions{ReferenceSensor: 1}},
		"reference sensor": {sensors, SourceLocateOptions{Mode: SourceSolveTDOA, ReferenceSensor: -1}},
		"dimension":        {flat, SourceLocateOptions{}},
	} {
		_, single := LocateSourceWith(test.sensors, arrivalsS[0], batchSpeedMS, &test.options, true)
		for _, rows := range [][][]float64{arrivalsS, nil} {
			batch, err := LocateSourceBatch(test.sensors, rows, batchSpeedMS, &test.options, true, true)
			if batch != nil || err == nil || single == nil || strings.ReplaceAll(err.Error(), batchName, singleName) != single.Error() || reflect.TypeOf(err) != reflect.TypeOf(single) {
				t.Errorf("%s with %d events: %v, the single call gives %v", name, len(rows), err, single)
			}
		}
	}
}

func TestSourceBatchWithoutEventsIsEmpty(t *testing.T) {
	for _, arrivalsS := range [][][]float64{nil, {}} {
		for _, sensors := range [][]SourceSensor{batchSensors(), nil} {
			for _, parallel := range []bool{false, true} {
				batch := orbitalResource[*SourceBatch](t)(LocateSourceBatch(sensors, arrivalsS, batchSpeedMS, nil, true, parallel))
				if count, err := batch.Count(); err != nil || count != 0 {
					t.Fatalf("%d rows, %v", count, err)
				}
				_, err := batch.Solution(0)
				requireStatusCode(t, "row of an empty batch", err, StatusInvalidArgument)
			}
		}
	}
}

func TestSourceBatchIndexAndClose(t *testing.T) {
	sensors := batchSensors()
	batch := orbitalResult[*SourceBatch](t)(LocateSourceBatch(sensors, batchArrivals(sensors)[:2], batchSpeedMS, nil, true, false))
	closeAfterTest(t, batch)
	if _, err := batch.Solution(-1); err == nil {
		t.Error("a negative index is accepted")
	}
	_, err := batch.Solution(2)
	if status := requireStatusCode(t, "index out of range", err, StatusInvalidArgument); status.Engine != nil {
		t.Errorf("index out of range: %+v", status.Engine)
	}
	solution := orbitalResource[*SourceSolution](t)(batch.Solution(1))
	before := sourceRow(t, solution)

	var readers sync.WaitGroup
	for range 8 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for range 50 {
				if _, err := batch.Count(); err != nil && !errors.Is(err, ErrClosed) {
					t.Error(err)
				}
				row, err := batch.Solution(0)
				if err != nil && !errors.Is(err, ErrClosed) {
					t.Error(err)
				}
				if err := row.Close(); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	if err := batch.Close(); err != nil {
		t.Error(err)
	}
	readers.Wait()
	if after := sourceRow(t, solution); after != before {
		t.Errorf("a solution after its batch is closed:\n%s\nbefore\n%s", after, before)
	}
	for name, closed := range map[string]*SourceBatch{"closed": batch, "zero": {}, "nil": nil} {
		if err := closed.Close(); err != nil {
			t.Errorf("%s: Close gives %v", name, err)
		}
		if _, err := closed.Count(); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: Count gives %v", name, err)
		}
		if _, err := closed.Solution(0); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: Solution gives %v", name, err)
		}
	}
}
