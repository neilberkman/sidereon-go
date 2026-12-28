//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func sine(timeS float64) (float64, error) { return math.Sin(timeS), nil }

func tenSeconds() EventWindow {
	return EventWindow{EndS: 10, StepS: 0.5, TimeToleranceS: 1e-6}
}

func TestEventsOfAnOwnFunction(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if !(math.Abs(got-want) < 2e-6) {
			t.Errorf("%s at %v, want %v", name, got, want)
		}
	}
	crossings := orbitalResult[[]EventCrossing](t)(FindEventCrossings(sine, tenSeconds(), 0.5))
	if len(crossings) != 4 {
		t.Fatalf("crossings: %+v", crossings)
	}
	for i, sixths := range []float64{1, 5, 13, 17} {
		near("crossing", crossings[i].TimeS, sixths*math.Pi/6)
		near("value", crossings[i].Value, 0.5)
		if want := []EventCrossingDirection{EventRising, EventFalling}[i%2]; crossings[i].Direction != want {
			t.Errorf("crossing %d goes %d, want %d", i, crossings[i].Direction, want)
		}
	}
	extrema := orbitalResult[[]EventExtremum](t)(FindEventExtrema(sine, tenSeconds()))
	if len(extrema) != 3 {
		t.Fatalf("extrema: %+v", extrema)
	}
	for i, row := range extrema {
		if math.Abs(row.TimeS-(float64(i)+0.5)*math.Pi) > 1e-5 || math.Abs(math.Abs(row.Value)-1) > 1e-9 {
			t.Errorf("extremum %d: %+v", i, row)
		}
		if want := []EventExtremumKind{EventMaximum, EventMinimum}[i%2]; row.Kind != want {
			t.Errorf("extremum %d is %d, want %d", i, row.Kind, want)
		}
	}
	changes := orbitalResult[[]EventStateChange](t)(FindEventStateChanges(func(timeS float64) (bool, error) { return math.Sin(timeS) >= 0, nil }, tenSeconds()))
	if len(changes) != 3 {
		t.Fatalf("changes: %+v", changes)
	}
	for i, row := range changes {
		near("change", row.TimeS, float64(i+1)*math.Pi)
		if row.PreviousState != (i%2 == 0) || row.NextState == row.PreviousState {
			t.Errorf("change %d: %+v", i, row)
		}
	}
	none, err := FindEventCrossings(sine, tenSeconds(), 2)
	if err != nil || len(none) != 0 {
		t.Errorf("a threshold that is never reached: %v, %v", none, err)
	}
}

func TestEventFunctionsThatFail(t *testing.T) {
	own := errors.New("no value")
	calls := 0
	failing := func(timeS float64) (float64, error) {
		if calls++; calls == 3 {
			return 0, own
		}
		return math.Sin(timeS), nil
	}
	if rows, err := FindEventCrossings(failing, tenSeconds(), 0.5); err != own || rows != nil || calls != 3 {
		t.Errorf("crossings after a failure: %v, %v, %d calls", rows, err, calls)
	}
	if _, err := FindEventStateChanges(func(float64) (bool, error) { return false, own }, tenSeconds()); err != own {
		t.Errorf("state changes: %v", err)
	}
	if _, err := BisectEvent(func(float64) (float64, error) { return 0, own }, 3, 4, 1e-9); err != own {
		t.Errorf("bisection: %v", err)
	}
	func() {
		defer func() {
			if got := recover(); got != "own panic" {
				t.Errorf("the panic arrives as %v", got)
			}
		}()
		_, _ = FindEventExtrema(func(float64) (float64, error) { panic("own panic") }, tenSeconds())
		t.Error("the panic is gone")
	}()
	nan := func(float64) (float64, error) { return math.NaN(), nil }
	requireStatusCode(t, "a value that is no number", second(FindEventExtrema(nan, tenSeconds())), StatusInvalidArgument)
	for name, err := range map[string]error{
		"crossings": second(FindEventCrossings(nil, tenSeconds(), 0)), "extrema": second(FindEventExtrema(nil, tenSeconds())),
		"changes": second(FindEventStateChanges(nil, tenSeconds())), "bisection": second(BisectEvent(nil, 3, 4, 0)),
		"iterations": second(BisectEventIterations(nil, 3, 4, 5)),
	} {
		if !errors.Is(err, errNoFunction) {
			t.Errorf("%s without a function: %v", name, err)
		}
	}
	// A search inside a function.
	inside := func(timeS float64) (float64, error) {
		root, err := BisectEvent(sine, 3, 4, 1e-9)
		return timeS - root, err
	}
	rows := orbitalResult[[]EventCrossing](t)(FindEventCrossings(inside, tenSeconds(), 0))
	if len(rows) != 1 || math.Abs(rows[0].TimeS-math.Pi) > 2e-6 {
		t.Errorf("a search inside a search: %+v", rows)
	}
}

func TestEventWindowsAreChecked(t *testing.T) {
	for name, change := range map[string]func(*EventWindow){
		"end": func(w *EventWindow) { w.EndS = -1 }, "step": func(w *EventWindow) { w.StepS = 0 },
		"tolerance": func(w *EventWindow) { w.TimeToleranceS = math.NaN() }, "samples": func(w *EventWindow) { w.StepS = 1e-9 },
	} {
		window := tenSeconds()
		change(&window)
		requireStatusCode(t, name, second(FindEventCrossings(sine, window, 0.5)), StatusInvalidArgument)
		requireStatusCode(t, name, second(FindEventExtrema(sine, window)), StatusInvalidArgument)
		requireStatusCode(t, name, second(FindEventStateChanges(func(float64) (bool, error) { return true, nil }, window)), StatusInvalidArgument)
	}
	requireStatusCode(t, "threshold", second(FindEventCrossings(sine, tenSeconds(), math.NaN())), StatusInvalidArgument)
}

func TestEventBisection(t *testing.T) {
	if root := orbitalResult[float64](t)(BisectEvent(sine, 3, 4, 1e-9)); math.Abs(root-math.Pi) > 1e-9 {
		t.Errorf("root at %v", root)
	}
	if root := orbitalResult[float64](t)(BisectEvent(sine, 3, 4, 0)); math.Abs(root-math.Pi) > 1e-15 {
		t.Errorf("root without a tolerance at %v", root)
	}
	if root := orbitalResult[float64](t)(BisectEventIterations(sine, 3, 4, 10)); math.Abs(root-math.Pi) > 1.0/1024 {
		t.Errorf("root after ten steps at %v", root)
	}
	// Without a zero in the interval the result is next to one of its ends.
	if end := orbitalResult[float64](t)(BisectEvent(sine, 1, 2, 1e-9)); math.Min(math.Abs(end-1), math.Abs(end-2)) > 1e-9 {
		t.Errorf("no zero: %v", end)
	}
	requireStatusCode(t, "tolerance", second(BisectEvent(sine, 3, 4, -1)), StatusInvalidArgument)
	if err := second(BisectEventIterations(sine, 3, 4, -1)); err == nil {
		t.Error("a negative number of steps is accepted")
	}
	if !orbitalResult[bool](t)(EventSignChangeBracketed(math.Sin(3), math.Sin(4))) || orbitalResult[bool](t)(EventSignChangeBracketed(1, 2)) {
		t.Error("the signs are read wrong")
	}
	requireStatusCode(t, "sign of no number", second(EventSignChangeBracketed(math.NaN(), 1)), StatusInvalidArgument)
}
