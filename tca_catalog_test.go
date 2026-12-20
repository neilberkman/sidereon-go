//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestTCACatalogFixture(t *testing.T) {
	defaults, err := DefaultTCACatalogScreeningOptions()
	if err != nil {
		t.Fatal(err)
	}
	if defaults.Finder.CoarseStepSeconds != 0 || defaults.Finder.TimeToleranceSeconds != 0 || defaults.MaxGridMemoryBytes != 64*1024*1024 || defaults.Parallel {
		t.Fatalf("unexpected default TCA catalog options: %+v", defaults)
	}

	const (
		line1  = "1 25544U 98067A   18184.80969102  .00001614  00000-0  31745-4 0  9993"
		line2  = "2 25544  51.6414 295.8524 0003435 262.6267 204.2868 15.54005638121106"
		chaser = "2 25544  51.6414 295.8524 0003435 262.6267 202.7868 15.64005638121100"
	)
	entries := []TCACatalogEntry{
		{Name: "ISS", Line1: line1, Line2: line2, OpsMode: OpsModeImproved},
		{Name: "BAD_TLE", Line1: "1 00000U", Line2: "2 00000", OpsMode: OpsModeImproved},
		{Name: "CHASER", Line1: line1, Line2: chaser, OpsMode: OpsModeImproved},
	}
	start := JulianDate{Whole: math.Float64frombits(0x4142c15f40000000), Fraction: math.Float64frombits(0x3fe9e8fd245879ea)}
	end := JulianDate{Whole: math.Float64frombits(0x4142c15f40000000), Fraction: math.Float64frombits(0x3fee5ac440ca4106)}

	serialReport, err := ScreenTCACatalog(entries, start, end, 30.0, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serialReport.Close() })

	hits, err := serialReport.Hits()
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("hits len = %d, want 1", len(hits))
	}
	h0 := hits[0]
	if h0.PrimaryIndex != 0 || h0.SecondaryIndex != 2 || h0.PrimaryName != "ISS" || h0.SecondaryName != "CHASER" {
		t.Fatalf("unexpected hit identity: %+v", h0)
	}
	if math.Float64bits(h0.Candidate.TCATimeJDWhole) != 0x4142c15f80000000 ||
		math.Float64bits(h0.Candidate.TCATimeJDFraction) != 0x3fd67ca0fb2d2e2f ||
		math.Float64bits(h0.Candidate.MissDistanceKm) != 0x403cf12909857d4f ||
		math.Float64bits(h0.Candidate.TCASecondsSinceWindowStart) != 0x40ac1fd622763778 {
		t.Fatalf("hit candidate bits mismatch: %+v", h0.Candidate)
	}

	if name, err := serialReport.HitName(0, false); err != nil || name != "ISS" {
		t.Fatalf("HitName(0, false) = (%q, %v), want ISS", name, err)
	}
	if name, err := serialReport.HitName(0, true); err != nil || name != "CHASER" {
		t.Fatalf("HitName(0, true) = (%q, %v), want CHASER", name, err)
	}
	if _, err := serialReport.HitName(5, false); err == nil {
		t.Fatal("expected out-of-range HitName error")
	}

	satErrors, err := serialReport.Errors()
	if err != nil {
		t.Fatal(err)
	}
	if len(satErrors) != 1 || satErrors[0].Index != 1 || satErrors[0].Name != "BAD_TLE" || satErrors[0].Kind != "tle" {
		t.Fatalf("unexpected satellite errors: %+v", satErrors)
	}

	counts, err := serialReport.StageCounts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.PairsTotal != 1 || counts.TimeTiles == 0 {
		t.Fatalf("unexpected stage counts: %+v", counts)
	}

	// Parallel execution matches serial bit-for-bit.
	parOpts := defaults
	parOpts.Parallel = true
	parReport, err := ScreenTCACatalog(entries, start, end, 30.0, &parOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = parReport.Close() })
	parHits, err := parReport.Hits()
	if err != nil || len(parHits) != 1 ||
		math.Float64bits(parHits[0].Candidate.MissDistanceKm) != math.Float64bits(h0.Candidate.MissDistanceKm) ||
		math.Float64bits(parHits[0].Candidate.TCATimeJDFraction) != math.Float64bits(h0.Candidate.TCATimeJDFraction) {
		t.Fatalf("parallel hit diverged from serial: %+v vs %+v (err=%v)", parHits, h0, err)
	}

	// Closed handle returns ErrClosed.
	if err := serialReport.Close(); err != nil {
		t.Fatal(err)
	}
	if err := serialReport.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := serialReport.Hits(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Hits err = %v, want ErrClosed", err)
	}
	if _, err := serialReport.StageCounts(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed StageCounts err = %v, want ErrClosed", err)
	}
}
