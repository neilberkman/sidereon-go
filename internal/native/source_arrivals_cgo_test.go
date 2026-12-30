//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import (
	"math"
	"slices"
	"testing"
)

func TestArrivalsAreCopiedByTheCountsOfOnePass(t *testing.T) {
	rows := [][]float64{{1, 2}, nil, {3}, {4, 5, 6}}
	counts := make([]uint64, len(rows))
	total, err := takeArrivalCounts(counts, rows)
	if err != nil || total != 6 || !slices.Equal(counts, []uint64{2, 0, 1, 3}) {
		t.Fatalf("%d times, counts %v, %v", total, counts, err)
	}
	times := make([]float64, total)
	if err := copyArrivals(times, counts, rows); err != nil || !slices.Equal(times, []float64{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("times %v, %v", times, err)
	}
	for name, changed := range map[string][]float64{"longer": {7, 8, 9}, "shorter": {7}, "gone": nil} {
		later := slices.Clone(rows)
		later[0] = changed
		requireInvalidArrivals(t, name, copyArrivals(times, counts, later), "source arrival times of event 0 changed during the call")
	}
	if !slices.Equal(times, []float64{1, 2, 3, 4, 5, 6}) {
		t.Errorf("a refused row was copied: %v", times)
	}
}

func TestArrivalCountsBeyondAnIntAreRefused(t *testing.T) {
	// A row of empty structs has a length and no memory.
	rows := [][]struct{}{make([]struct{}, math.MaxInt-1), make([]struct{}, 1), nil}
	counts := make([]uint64, len(rows)+1)
	if total, err := takeArrivalCounts(counts, rows); err != nil || total != math.MaxInt {
		t.Fatalf("%d times, %v", total, err)
	}
	_, err := takeArrivalCounts(counts, append(rows, make([]struct{}, 1)))
	requireInvalidArrivals(t, "sum", err, "too many source arrival times")
}

func requireInvalidArrivals(t *testing.T, name string, err error, detail string) {
	t.Helper()
	status, ok := err.(*StatusError)
	if !ok || status.Text != "invalid argument" || status.Detail != detail {
		t.Errorf("%s: %v", name, err)
	}
}
