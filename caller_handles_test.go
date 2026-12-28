//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// inTime runs a call that must not wait without end.
func inTime(t *testing.T, call func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		call()
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		stacks := make([]byte, 1<<20)
		t.Fatalf("the call does not end:\n%s", stacks[:runtime.Stack(stacks, true)])
	}
}

// requireInUse demands an error that names the handle and both calls.
func requireInUse(t *testing.T, name string, err error, words ...string) {
	t.Helper()
	if !errors.Is(err, ErrHandleInUse) {
		t.Errorf("%s: %v", name, err)
		return
	}
	for _, word := range words {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("%s: %q does not name %s", name, err, word)
		}
	}
}

// closeInBackground closes a handle on another goroutine and returns when that waits.
func closeInBackground(handle interface{ Close() error }) <-chan error {
	closed, started := make(chan error, 1), make(chan struct{})
	go func() {
		close(started)
		closed <- handle.Close()
	}()
	<-started
	time.Sleep(100 * time.Millisecond)
	return closed
}

func TestFunctionCannotUseTheFilterOfItsUpdate(t *testing.T) {
	_, epoch := fusionConstantSource(t)
	config := fusionGateConfig(t, FusionEKF, true, true)
	config.TightModel = &FusionTightModelOptions{InitialClockBiasVarianceM2: 2, InitialClockDriftVarianceM2PerS2: 3}
	filter := fusionLiteralFilter(t, config, epoch, 0, [3]float64{0, 0, 4095968})
	calls := 0
	source := &EphemerisFunctions{ClockIncludesRelativity: true, State: func(satellite string, _, _ float64) (EphemerisFunctionState, error) {
		calls++
		_, err := filter.State()
		requireInUse(t, "State", err, "the FusionFilter while", "FusionFilter.UpdateTight holds", "FusionFilter.State")
		requireInUse(t, "Close", filter.Close(), "FusionFilter.UpdateTight holds", "FusionFilter.Close")
		return EphemerisFunctionState{HasState: satellite == "G08", PositionECEFM: [3]float64{0, 0, 4096000}, HasClock: satellite == "G08"}, nil
	}}
	inTime(t, func() {
		// The refused error of the function is the error of the call.
		failing := &EphemerisFunctions{State: func(string, float64, float64) (EphemerisFunctionState, error) {
			_, err := filter.State()
			return EphemerisFunctionState{}, err
		}}
		_, _, err := filter.UpdateTight(fusionClockEpoch(epoch, [2]float64{1, 2}), failing, nil, FusionTightDirect)
		requireInUse(t, "error of the function", err, "FusionFilter")
		if _, _, err := filter.UpdateTight(fusionClockEpoch(epoch, [2]float64{1, 2}), source, nil, FusionTightDirect); err != nil {
			t.Error(err)
		}
	})
	if calls == 0 {
		t.Error("the function did not run")
	}
	if _, err := filter.State(); err != nil {
		t.Errorf("the filter after the call: %v", err)
	}
}

// otherDaySP3 gives a product that has no state at the epoch of the inputs, so that a
// fallback goes on to its second source.
func otherDaySP3(t *testing.T) *SP3 {
	t.Helper()
	return orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
}

func TestFunctionReadsAHandleThatAnotherGoroutineCloses(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	want := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(statesOfSP3(sp3), input)).Solution())
	other := otherDaySP3(t)
	var closed <-chan error
	states := statesOfSP3(sp3)
	source := &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, at, remainder float64) (EphemerisFunctionState, error) {
		if closed == nil {
			closed = closeInBackground(other)
		}
		if _, err := other.EpochCount(); err != nil {
			t.Errorf("a product of the call: %v", err)
		}
		requireInUse(t, "Close", other.Close(), "SolveWithFallbackV2 holds the SP3", "SP3.Close")
		return states.State(satellite, at, remainder)
	}}
	inTime(t, func() {
		solved, err := SolveWithFallbackV2([]*SP3{other}, source, input, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = solved.Close() }()
		got, err := solved.Solution()
		if err != nil || got.PositionM != want.PositionM {
			t.Errorf("position %v, %v, want %v", got.PositionM, err, want.PositionM)
		}
		if closed == nil {
			t.Error("the function did not run")
		} else if err := <-closed; err != nil {
			t.Errorf("Close on the other goroutine: %v", err)
		}
	})
	if _, err := other.EpochCount(); !errors.Is(err, ErrClosed) {
		t.Errorf("the product after Close: %v", err)
	}
}

// A handle that the function uses on its own is waited for as in any other call, and is
// free again after it.
func TestFunctionUsesHandlesOfItsOwn(t *testing.T) {
	sp3, nav, input := sp3Solve(t)
	other := otherDaySP3(t)
	states, calls := statesOfSP3(sp3), 0
	source := &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, at, remainder float64) (EphemerisFunctionState, error) {
		if calls++; calls == 1 {
			// A call with a function inside the function, over the same product.
			nested, err := SolveSPPV3(states, input)
			if err != nil {
				t.Errorf("a solve inside the function: %v", err)
			} else if err := nested.Close(); err != nil {
				t.Errorf("Close of a handle that the call does not use: %v", err)
			}
			if err := other.Close(); err != nil {
				t.Errorf("Close of a product that the call does not use: %v", err)
			}
		}
		return states.State(satellite, at, remainder)
	}}
	inTime(t, func() {
		handle, err := SolveSPPV3(source, input)
		if err != nil {
			t.Error(err)
			return
		}
		_ = handle.Close()
	})
	for name, handle := range map[string]interface{ Close() error }{"SP3": sp3, "navigation": nav} {
		inTime(t, func() {
			if err := handle.Close(); err != nil {
				t.Errorf("%s after the call: %v", name, err)
			}
		})
	}
}

// The outer call holds the product and the inner one names it as its own source.
func TestFunctionStartsACallOverTheSameHandle(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	other := otherDaySP3(t)
	states := statesOfSP3(sp3)
	inner := &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, at, remainder float64) (EphemerisFunctionState, error) {
		requireInUse(t, "Close two calls inside", other.Close(), "SolveWithFallbackV2", "SP3.Close")
		return states.State(satellite, at, remainder)
	}}
	calls := 0
	outer := &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, at, remainder float64) (EphemerisFunctionState, error) {
		if calls++; calls == 1 {
			solved, err := SolveWithFallbackV2([]*SP3{other}, inner, input, nil)
			if err != nil {
				t.Errorf("the inner call: %v", err)
			} else {
				_ = solved.Close()
			}
			requireInUse(t, "Close after the inner call", other.Close(), "SP3.Close")
		}
		return states.State(satellite, at, remainder)
	}}
	inTime(t, func() {
		solved, err := SolveWithFallbackV2([]*SP3{other}, outer, input, nil)
		if err != nil {
			t.Error(err)
			return
		}
		_ = solved.Close()
	})
	if err := other.Close(); err != nil {
		t.Errorf("Close after the calls: %v", err)
	}
}

func TestRetainRefusesItsProductInTheFunction(t *testing.T) {
	broadcast := broadcastFixture(t, esbcNavigation)
	all := len(orbitalResult[[]BroadcastRecord](t)(broadcast.Records()))
	first := true
	inTime(t, func() {
		if err := broadcast.Retain(func(BroadcastRecord) (bool, error) {
			if first {
				first = false
				requireInUse(t, "Records", second(broadcast.Records()), "BroadcastEphemeris.Retain holds the BroadcastEphemeris", "BroadcastEphemeris.Records")
				requireInUse(t, "Close", broadcast.Close(), "BroadcastEphemeris.Close")
				requireInUse(t, "Retain", broadcast.Retain(func(BroadcastRecord) (bool, error) { return true, nil }), "BroadcastEphemeris.Retain")
			}
			return true, nil
		}); err != nil {
			t.Error(err)
		}
	})
	if got := len(orbitalResult[[]BroadcastRecord](t)(broadcast.Records())); first || got != all {
		t.Errorf("%d records stay of %d", got, all)
	}
}

func TestGeodeticFunctionReadsItsGrid(t *testing.T) {
	grid := slantGrid(t, true)
	options := orbitalResult[TECGridSlantOptions](t)(DefaultTECGridSlantOptions())
	options.MissingNodes = IONEXMissingNodesRenormalize
	calls := 0
	options.ToGeodetic = func([3]float64) ([3]float64, error) {
		calls++
		if _, err := grid.Dimensions(); err != nil {
			t.Errorf("the grid of the call: %v", err)
		}
		requireInUse(t, "Close", grid.Close(), "TECGrid.SlantTEC holds the TECGrid", "TECGrid.Close")
		return [3]float64{10, 5, 0}, nil
	}
	inTime(t, func() {
		if _, refused, err := grid.SlantTEC(0, [3]float64{26378137, 0, 0}, [3]float64{6378137, 0, 0}, &options); refused != nil || err != nil || calls == 0 {
			t.Errorf("%v, %v after %d calls", refused, err, calls)
		}
	})
}

// wideGrid is the points of a grid over Europe that is a minute old at a time.
func wideGrid(at float64) (points []SBASIGPV2) {
	for latitude := 30.0; latitude <= 75; latitude += 5 {
		for longitude := -40.0; longitude <= 60; longitude += 5 {
			points = append(points, SBASIGPV2{Base: SBASIGP{LatitudeDeg: latitude, LongitudeDeg: longitude, VerticalDelayM: 2, HasGIVEVariance: true, GIVEVarianceM2: 0.25}, T0J2000S: at - 60})
		}
	}
	return points
}

func TestFunctionOfAGridSolveCannotChangeTheGrid(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	points := wideGrid(input.Base.Base.TRxJ2000S)
	grid := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(1, points))
	input.Base.Base.Ionosphere, input.SBASIono = true, grid
	states, calls := statesOfSP3(sp3), 0
	source := &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, at, remainder float64) (EphemerisFunctionState, error) {
		if calls++; calls == 1 {
			if rows, err := grid.IGPs(); err != nil || len(rows) != len(points) {
				t.Errorf("%d grid points, %v", len(rows), err)
			}
			requireInUse(t, "SetVarianceModel", grid.SetVarianceModel(SBASIonoVarianceDO229), "holds the SBASIonoGrid", "SBASIonoGrid.SetVarianceModel")
			requireInUse(t, "Close", grid.Close(), "holds the SBASIonoGrid", "SBASIonoGrid.Close")
		}
		return states.State(satellite, at, remainder)
	}}
	placement := SPPPlacementOptions{}
	for _, row := range input.Base.Base.Observations {
		placement.Pseudoranges = append(placement.Pseudoranges, SPPPlacementPseudorange{Satellite: row.SatelliteID, PseudorangeM: row.PseudorangeM})
	}
	for name, solve := range map[string]func() (interface{ Close() error }, error){
		"position": func() (interface{ Close() error }, error) { return SolveSPPV3(source, input) },
		"batch":    func() (interface{ Close() error }, error) { return SolveSPPBatchV3Serial(source, []SPPInputsV3{input}) },
		"placement": func() (interface{ Close() error }, error) {
			return SolveSPPWithPlacementPseudoranges(source, input, placement)
		},
		"faults": func() (interface{ Close() error }, error) { return SolveFDEWithSource(source, input, FDEOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			calls = 0
			inTime(t, func() {
				handle, err := solve()
				if err != nil || calls == 0 {
					t.Errorf("%v after %d calls", err, calls)
				} else if handle != nil {
					_ = handle.Close()
				}
			})
		})
	}
	if err := grid.SetVarianceModel(SBASIonoVarianceDO229); err != nil {
		t.Errorf("after the solves: %v", err)
	}
}

// Goexit in the function ends the goroutine and gives every handle back.
func TestHandlesAfterTheFunctionEndsItsGoroutine(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	other := otherDaySP3(t)
	inTime(t, func() {
		_, _ = SolveWithFallbackV2([]*SP3{other}, &EphemerisFunctions{State: func(string, float64, float64) (EphemerisFunctionState, error) {
			runtime.Goexit()
			return EphemerisFunctionState{}, nil
		}}, input, nil)
		t.Error("the call goes on")
	})
	inTime(t, func() {
		if _, err := SolveSPPV3(statesOfSP3(sp3), input); err != nil {
			t.Error(err)
		}
		if err := other.Close(); err != nil {
			t.Error(err)
		}
	})
}

// Calls with functions on many goroutines share a product and do not see each other.
func TestFunctionsOnManyGoroutinesShareAHandle(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	other := otherDaySP3(t)
	var failed atomic.Int64
	errs := make(chan error, 8)
	inTime(t, func() {
		for range cap(errs) {
			go func() {
				states := statesOfSP3(sp3)
				source := &EphemerisFunctions{TimeScale: GPST, State: func(satellite string, at, remainder float64) (EphemerisFunctionState, error) {
					if _, err := other.EpochCount(); err != nil {
						failed.Add(1)
					}
					return states.State(satellite, at, remainder)
				}}
				for range 5 {
					solved, err := SolveWithFallbackV2([]*SP3{other}, source, input, nil)
					if err != nil {
						errs <- err
						return
					}
					_ = solved.Close()
				}
				errs <- nil
			}()
		}
		if all := slices.Collect(func(yield func(error) bool) {
			for range cap(errs) {
				if err := <-errs; err != nil && !yield(err) {
					return
				}
			}
		}); len(all) != 0 || failed.Load() != 0 {
			t.Errorf("%v, %d failed reads", all, failed.Load())
		}
	})
}

// Goroutines without a function use the grid that solves with functions hold, while short
// calls with a function start and end on every thread. Such a goroutine can wait, but the
// marks of a call are not its own: it is never refused, and never reads without its lock.
// Stopping the world moves goroutines to other threads between two steps.
// SIDEREON_LOCK_STRESS sets a longer time, such as 60s.
func TestGoroutineWithoutAFunctionTakesItsOwnLock(t *testing.T) {
	length := time.Second
	if stated := os.Getenv("SIDEREON_LOCK_STRESS"); stated != "" {
		length = orbitalResult[time.Duration](t)(time.ParseDuration(stated))
	}
	sp3, _, input := sp3Solve(t)
	grid := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(1, wideGrid(input.Base.Base.TRxJ2000S)))
	input.Base.Base.Ionosphere, input.SBASIono = true, grid
	source := statesOfSP3(sp3)
	crossing := func(x float64) (float64, error) { return x - 0.3, second(sp3.EpochCount()) }

	var stop atomic.Bool
	calls := make([]atomic.Int64, 5)
	failed := make(chan error, 64)
	var running sync.WaitGroup
	repeat := func(goroutines, kind int, call func() error) {
		for range goroutines {
			running.Add(1)
			go func() {
				defer running.Done()
				defer func() {
					if value := recover(); value != nil {
						stop.Store(true)
						failed <- fmt.Errorf("panic: %v", value)
					}
				}()
				for !stop.Load() {
					if err := call(); err != nil {
						stop.Store(true)
						failed <- err
						return
					}
					calls[kind].Add(1)
				}
			}()
		}
	}
	repeat(4, 0, func() error {
		solution, err := SolveSPPV3(source, input)
		if err != nil {
			return err
		}
		return solution.Close()
	})
	repeat(6, 1, func() error { return second(BisectEvent(crossing, 0, 1, 0.1)) })
	repeat(6, 2, func() error { return grid.SetVarianceModel(SBASIonoVarianceDO229) })
	repeat(6, 3, func() error { return second(grid.IODI()) })
	repeat(1, 4, func() error { runtime.ReadMemStats(new(runtime.MemStats)); return nil })
	for end := time.Now().Add(length); !stop.Load() && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	stop.Store(true)
	inTime(t, running.Wait)
	close(failed)
	for err := range failed {
		t.Error(err)
	}
	t.Logf("%d solves, %d short calls with a function, %d writes, %d reads", calls[0].Load(), calls[1].Load(), calls[2].Load(), calls[3].Load())
}

func benchmarkShortCall(b *testing.B) {
	data, err := os.ReadFile("testdata/trimmed.sp3")
	if err != nil {
		b.Fatal(err)
	}
	sp3, err := LoadSP3(data)
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = sp3.Close() }()
	for b.Loop() {
		if _, err := sp3.EpochCount(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkShortCall(b *testing.B) { benchmarkShortCall(b) }

// BenchmarkShortCallBesideAFunction measures it while a function runs on another goroutine.
func BenchmarkShortCallBesideAFunction(b *testing.B) {
	started, end, ended := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		_, _ = BisectEvent(func(float64) (float64, error) {
			close(started)
			<-end
			return 0, errors.New("the end")
		}, 0, 1, 0)
	}()
	<-started
	benchmarkShortCall(b)
	close(end)
	<-ended
}
