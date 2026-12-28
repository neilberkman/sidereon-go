//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestEclipseSeasonsTurnsGeometryAndConstellation(t *testing.T) {
	start := 25.0 * 365.25 * 86400.0
	end := start + 200.0*86400.0
	gravity := ZonalHarmonicsEarth()

	el1 := CircularElements{
		AKm:  26560.0,
		IRad: 55.0 * math.Pi / 180.0,
	}
	el2 := el1
	el2.RaanRad = 60.0 * math.Pi / 180.0

	prop1, err := EcksteinHechlerPropagatorFromMeanElementsWithTerms(start, el1, gravity, EcksteinHechlerTermsOrekit)
	if err != nil {
		t.Fatalf("prop1: %v", err)
	}
	defer func() { _ = prop1.Close() }()
	prop2, err := EcksteinHechlerPropagatorFromMeanElementsWithTerms(start, el2, gravity, EcksteinHechlerTermsOrekit)
	if err != nil {
		t.Fatalf("prop2: %v", err)
	}
	defer func() { _ = prop2.Close() }()

	traj1, err := OrbitAttitudeTrajectoryFromEcksteinHechler(prop1)
	if err != nil {
		t.Fatalf("traj1: %v", err)
	}
	defer func() { _ = traj1.Close() }()
	traj2, err := OrbitAttitudeTrajectoryFromEcksteinHechler(prop2)
	if err != nil {
		t.Fatalf("traj2: %v", err)
	}
	defer func() { _ = traj2.Close() }()

	law1, err := GNSSAttitudeLawForBlock(GNSSBlockGPSIIF, 0)
	if err != nil {
		t.Fatalf("law1: %v", err)
	}
	defer func() { _ = law1.Close() }()
	law2, err := GNSSAttitudeLawForBlock(GNSSBlockGPSIII, 0)
	if err != nil {
		t.Fatalf("law2: %v", err)
	}
	defer func() { _ = law2.Close() }()

	// 1. Default options & yaw-rate beta limit
	opts, err := DefaultSeasonOptions()
	if err != nil {
		t.Fatalf("DefaultSeasonOptions: %v", err)
	}
	if opts.LimitKind != EclipseSeasonLimitPenumbra || !opts.ShadowPasses || opts.EarthModel != EarthShadowWGS84Oblate {
		t.Fatalf("unexpected DefaultSeasonOptions: %+v", opts)
	}
	// The reference values below are those of a spherical Earth.
	opts.HasEarthModel, opts.EarthModel = true, EarthShadowSpherical

	limitRad, err := EclipseSeasonYawRateBetaLimitRad(0.00836*math.Pi/180.0, 0.11*math.Pi/180.0)
	if err != nil {
		t.Fatalf("EclipseSeasonYawRateBetaLimitRad: %v", err)
	}
	if got := math.Float64bits(limitRad); got != 0x3fb36b2df507625a {
		t.Fatalf("yaw rate beta limit bits = 0x%016x, want 0x3fb36b2df507625a", got)
	}

	// Invalid yaw rate produces typed EclipseSeasonError
	if _, err := EclipseSeasonYawRateBetaLimitRad(0.00836*math.Pi/180.0, 0); err == nil {
		t.Fatal("expected error for zero yaw rate")
	} else {
		var esErr *EclipseSeasonError
		if !errors.As(err, &esErr) {
			t.Fatalf("expected *EclipseSeasonError, got %T (%v)", err, err)
		}
	}

	// 2. Turn limits for GPS IIF
	limits, err := EclipseSeasonGNSSTurnLimits(law1)
	if err != nil {
		t.Fatalf("EclipseSeasonGNSSTurnLimits: %v", err)
	}
	if !limits.Noon.Present || !limits.Midnight.Present || limits.LowBeta.Present {
		t.Fatalf("unexpected GPS IIF turn limits: %+v", limits)
	}

	// 3. Season geometry at trajectory sample
	sample, err := traj1.Sample(start)
	if err != nil {
		t.Fatalf("traj1.Sample: %v", err)
	}
	geom, err := EclipseSeasonGeometry(sample, nil)
	if err != nil {
		t.Fatalf("EclipseSeasonGeometry: %v", err)
	}
	if math.Float64bits(geom.BetaRad) != 0x3fe151a124051210 || math.Float64bits(geom.PeriodS) != 0x40e5093a342f55f8 {
		t.Fatalf("SeasonGeometry bits mismatch: beta=0x%016x period=0x%016x", math.Float64bits(geom.BetaRad), math.Float64bits(geom.PeriodS))
	}

	// 4. Eclipse seasons with shadow passes
	seasons, err := FindEclipseSeasons(traj1, start, end, &opts)
	if err != nil {
		t.Fatalf("FindEclipseSeasons: %v", err)
	}
	defer func() { _ = seasons.Close() }()
	count, err := seasons.Count()
	if err != nil || count < 1 {
		t.Fatalf("EclipseSeasons.Count = %d, %v", count, err)
	}
	span0, err := seasons.Span(0)
	if err != nil {
		t.Fatalf("EclipseSeasons.Span(0): %v", err)
	}
	if math.Float64bits(span0.EntryS) != 0x41c7a2f25f66b472 || math.Float64bits(span0.ExitS) != 0x41c7c5a4aa0e9356 {
		t.Fatalf("span0 bits mismatch: entry=0x%016x exit=0x%016x", math.Float64bits(span0.EntryS), math.Float64bits(span0.ExitS))
	}
	passes0, err := seasons.Passes(0)
	if err != nil || len(passes0) == 0 {
		t.Fatalf("EclipseSeasons.Passes(0) len=%d err=%v", len(passes0), err)
	}
	longest, hasLongest, err := seasons.LongestPass(0)
	if err != nil || !hasLongest || math.Float64bits(longest.DurationS) != 0x40aa7c46f6840000 {
		t.Fatalf("EclipseSeasons.LongestPass(0) = %+v (0x%016x), %v, %v", longest, math.Float64bits(longest.DurationS), hasLongest, err)
	}

	// 5. GNSS yaw-turn seasons
	optsNoPass := opts
	optsNoPass.ShadowPasses = false
	optsTurns := optsNoPass
	optsTurns.HasShadowPasses = false
	optsTurns.HasEarthModel, optsTurns.EarthModel = false, EarthShadowWGS84Oblate
	turns, err := FindGNSSTurnSeasons(law1, traj1, start, end, &optsTurns)
	if err != nil {
		t.Fatalf("FindGNSSTurnSeasons: %v", err)
	}
	defer func() { _ = turns.Close() }()
	noon, err := turns.Noon()
	if err != nil || len(noon) == 0 {
		t.Fatalf("GNSSTurnSeasons.Noon len=%d err=%v", len(noon), err)
	}
	midnight, err := turns.Midnight()
	if err != nil || len(midnight) == 0 {
		t.Fatalf("GNSSTurnSeasons.Midnight len=%d err=%v", len(midnight), err)
	}
	if _, err := turns.LowBeta(); err != nil {
		t.Fatalf("GNSSTurnSeasons.LowBeta: %v", err)
	}

	// 6. Constellation serial vs parallel (including repeated trajectory/law and nil law)
	laws := []*GNSSAttitudeLaw{law1, law2, nil}
	trajs := []*OrbitAttitudeTrajectory{traj1, traj2, traj1}
	serialRes, err := ConstellationSeasonsSerial(laws, trajs, start, end, &optsNoPass)
	if err != nil {
		t.Fatalf("ConstellationSeasonsSerial: %v", err)
	}
	defer func() { _ = serialRes.Close() }()
	parRes, err := ConstellationSeasonsParallel(laws, trajs, start, end, &optsNoPass)
	if err != nil {
		t.Fatalf("ConstellationSeasonsParallel: %v", err)
	}
	defer func() { _ = parRes.Close() }()

	sc, err := serialRes.Count()
	if err != nil || sc != 3 {
		t.Fatalf("serial Count = %d, %v; want 3", sc, err)
	}
	pc, err := parRes.Count()
	if err != nil || pc != 3 {
		t.Fatalf("parallel Count = %d, %v; want 3", pc, err)
	}
	for i := 0; i < 3; i++ {
		sOK, sMsg, err := serialRes.ItemStatus(i)
		if err != nil || !sOK || sMsg != "" {
			t.Fatalf("serial ItemStatus(%d) = %v, %q, %v", i, sOK, sMsg, err)
		}
		pOK, pMsg, err := parRes.ItemStatus(i)
		if err != nil || !pOK || pMsg != "" {
			t.Fatalf("parallel ItemStatus(%d) = %v, %q, %v", i, pOK, pMsg, err)
		}
		sEcl, hasSE, err := serialRes.ItemEclipse(i)
		if err != nil || !hasSE {
			t.Fatalf("serial ItemEclipse(%d): has=%v err=%v", i, hasSE, err)
		}
		pEcl, hasPE, err := parRes.ItemEclipse(i)
		if err != nil || !hasPE {
			t.Fatalf("parallel ItemEclipse(%d): has=%v err=%v", i, hasPE, err)
		}
		sCnt, _ := sEcl.Count()
		pCnt, _ := pEcl.Count()
		if sCnt != pCnt || sCnt == 0 {
			t.Fatalf("item %d eclipse count serial=%d parallel=%d", i, sCnt, pCnt)
		}
		sSpan, _ := sEcl.Span(0)
		pSpan, _ := pEcl.Span(0)
		if math.Float64bits(sSpan.EntryS) != math.Float64bits(pSpan.EntryS) ||
			math.Float64bits(sSpan.ExitS) != math.Float64bits(pSpan.ExitS) ||
			math.Float64bits(sSpan.MinAbsBetaRad) != math.Float64bits(pSpan.MinAbsBetaRad) {
			t.Fatalf("item %d serial vs parallel span mismatch: %+v vs %+v", i, sSpan, pSpan)
		}
		_ = sEcl.Close()
		_ = pEcl.Close()

		sTurns, hasST, err := serialRes.ItemTurns(i)
		if err != nil || !hasST {
			t.Fatalf("serial ItemTurns(%d): has=%v err=%v", i, hasST, err)
		}
		pTurns, hasPT, err := parRes.ItemTurns(i)
		if err != nil || !hasPT {
			t.Fatalf("parallel ItemTurns(%d): has=%v err=%v", i, hasPT, err)
		}
		sNoon, _ := sTurns.Noon()
		pNoon, _ := pTurns.Noon()
		if len(sNoon) != len(pNoon) {
			t.Fatalf("item %d noon count serial=%d parallel=%d", i, len(sNoon), len(pNoon))
		}
		if i == 2 && len(sNoon) != 0 {
			t.Fatalf("item 2 (nil law) expected 0 noon turns, got %d", len(sNoon))
		}
		_ = sTurns.Close()
		_ = pTurns.Close()
	}

	// Nil laws slice (all satellites without attitude laws)
	noLawRes, err := ConstellationSeasonsSerial(nil, []*OrbitAttitudeTrajectory{traj1}, start, end, &optsNoPass)
	if err != nil {
		t.Fatalf("ConstellationSeasonsSerial(nil laws): %v", err)
	}
	_ = noLawRes.Close()

	// A nil law means no attitude law; a zero-value or closed one is an error.
	closedLaw, err := GNSSAttitudeLawForBlock(GNSSBlockGPSIIF, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := closedLaw.Close(); err != nil {
		t.Fatal(err)
	}
	sweeps := map[string]func([]*GNSSAttitudeLaw, []*OrbitAttitudeTrajectory, float64, float64, *SeasonOptions) (*ConstellationSeasons, error){
		"serial": ConstellationSeasonsSerial, "parallel": ConstellationSeasonsParallel,
	}
	for name, sweep := range sweeps {
		for state, law := range map[string]*GNSSAttitudeLaw{"zero-value": {}, "closed": closedLaw} {
			got, err := sweep([]*GNSSAttitudeLaw{law}, []*OrbitAttitudeTrajectory{traj1}, start, end, &optsNoPass)
			if !errors.Is(err, ErrClosed) || got != nil {
				t.Errorf("%s sweep with a %s law = %v, %v, want ErrClosed", name, state, got, err)
			}
		}
		if got, err := sweep(nil, []*OrbitAttitudeTrajectory{{}}, start, end, &optsNoPass); !errors.Is(err, ErrClosed) || got != nil {
			t.Errorf("%s sweep with a zero-value trajectory = %v, %v, want ErrClosed", name, got, err)
		}
	}

	// Closed handles return ErrClosed
	_ = seasons.Close()
	if _, err := seasons.Count(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed EclipseSeasons.Count = %v, want ErrClosed", err)
	}
	_ = turns.Close()
	if _, err := turns.Noon(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed GNSSTurnSeasons.Noon = %v, want ErrClosed", err)
	}
	_ = serialRes.Close()
	if _, err := serialRes.Count(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed ConstellationSeasons.Count = %v, want ErrClosed", err)
	}
}
