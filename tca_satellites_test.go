//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"testing"
)

// chaserLine2 is the second line of a satellite that comes near that of the fixture.
const chaserLine2 = "2 25544  51.6414 295.8524 0003435 262.6267 202.7868 15.64005638121100"

func TestSatellitesHaveTheApproachesOfTheirLines(t *testing.T) {
	first, chaser := orbitSatellite(t, fixtureISSLine2), orbitSatellite(t, chaserLine2)
	start := orbitalResult[JulianDate](t)(first.Epoch())
	end := start
	end.Fraction += 0.14
	want := orbitalResult[[]TCACandidate](t)(FindTCACandidates(fixtureISSLine1, fixtureISSLine2, fixtureISSLine1, chaserLine2, start, end, nil))
	candidates := orbitalResult[[]TCACandidate](t)(FindSatelliteTCACandidates(first, chaser, start, end, nil))
	if len(candidates) == 0 || len(candidates) != len(want) {
		t.Fatalf("%d approaches, %d of the lines", len(candidates), len(want))
	}
	for i := range want {
		if candidates[i] != want[i] {
			t.Errorf("approach %d: %+v, want %+v", i, candidates[i], want[i])
		}
	}

	pc := orbitalResult[TCAPCOptionsV2](t)(DefaultTCAPCOptionsV2())
	pc.HardBodyRadiusKm = 0.02
	conjunctions := orbitalResult[[]TCAConjunction](t)(FindSatelliteTCAConjunctions(first, chaser, start, end, nil, pc))
	if len(conjunctions) != len(candidates) || conjunctions[0].Candidate != candidates[0] {
		t.Errorf("conjunctions %+v", conjunctions)
	}

	var covariance [6][6]float64
	for axis := range 3 {
		covariance[axis][axis], covariance[axis+3][axis+3] = 1e-2, 1e-10
	}
	without := orbitalResult[TCAPropagatedCovariancePCOptions](t)(DefaultTCAPropagatedCovariancePCOptionsV2())
	without.HardBodyRadiusKm = 0.02
	with := without
	with.PrimaryCovariance0, with.SecondaryCovariance0 = covariance, covariance
	propagated := orbitalResult[[]TCAConjunction](t)(FindSatelliteTCAConjunctionsWithPropagatedCovariance(first, chaser, start, end, nil, with))
	if known := orbitalResult[TCAConjunction](t)(TCACollisionProbabilityWithPropagatedCovariance(first, chaser, candidates[0], with)); known != propagated[0] {
		t.Errorf("known approach %+v, want %+v", known, propagated[0])
	}

	for _, parallel := range []bool{false, true} {
		secondaries := []*SGP4Satellite{chaser}
		hits := orbitalResult[[]TCAScreeningHit](t)(ScreenSatelliteTCACandidates(first, secondaries, start, end, 30, nil, parallel))
		if len(hits) != 1 || hits[0].SecondaryIndex != 0 || !contains(candidates, hits[0].Candidate) {
			t.Fatalf("hits %+v", hits)
		}
		withPC := orbitalResult[[]TCAScreeningConjunctionHit](t)(ScreenSatelliteTCAConjunctions(first, secondaries, start, end, 30, nil, pc, parallel))
		if len(withPC) != 1 || withPC[0].Conjunction.Candidate != hits[0].Candidate {
			t.Errorf("conjunctions %+v", withPC)
		}
		own := func(satellite *SGP4Satellite) TCASatelliteWithCovariance {
			return TCASatelliteWithCovariance{Satellite: satellite, Covariance0: covariance}
		}
		screen := func(options TCAPropagatedCovariancePCOptions) ([]TCAScreeningConjunctionHit, error) {
			return ScreenSatelliteTCAConjunctionsWithPropagatedCovariance(own(first), []TCASatelliteWithCovariance{own(chaser)}, start, end, 30, nil, options, parallel)
		}
		found := orbitalResult[[]TCAScreeningConjunctionHit](t)(screen(without))
		if len(found) != 1 || !contains(propagated, found[0].Conjunction) {
			t.Errorf("conjunctions %+v, want one of %+v", found, propagated)
		}
		requireInvalidArgumentNaming(t, "covariances twice", second(screen(with)), "covariances of pc_options")
	}

	report := orbitalResource[*TCACatalogScreeningReport](t)(ScreenTCASatelliteCatalog(
		[]TCACatalogSatellite{{Name: "ISS", Satellite: first}, {Name: "CHASER", Satellite: chaser}}, start, end, 30, nil))
	hits := orbitalResult[[]TCACatalogHit](t)(report.Hits())
	if len(hits) != 1 || hits[0].PrimaryName != "ISS" || hits[0].SecondaryName != "CHASER" || !contains(candidates, hits[0].Candidate) {
		t.Errorf("catalog hits %+v", hits)
	}
	for name, call := range map[string]func() error{
		"primary": func() error { return second(FindSatelliteTCACandidates(nil, chaser, start, end, nil)) },
		"list": func() error {
			return second(ScreenSatelliteTCACandidates(first, []*SGP4Satellite{nil}, start, end, 30, nil, false))
		},
		"catalog": func() error {
			return second(ScreenTCASatelliteCatalog([]TCACatalogSatellite{{Name: "ISS"}}, start, end, 30, nil))
		},
	} {
		if err := call(); !errors.Is(err, ErrClosed) {
			t.Errorf("no satellite in %s: %v", name, err)
		}
	}
}

func contains[T comparable](rows []T, row T) bool {
	for _, each := range rows {
		if each == row {
			return true
		}
	}
	return false
}

func TestCatalogOfStatesIsScreenedByDistanceAndProbability(t *testing.T) {
	positions := [][3]float64{{7000, 0, 0}, {7000, 1, 0}, {7000, 0, 500}}
	pairs := orbitalResult[[]CatalogPair](t)(ScreenCatalogPairs(positions, 5))
	if len(pairs) != 1 || pairs[0] != (CatalogPair{FirstIndex: 0, SecondIndex: 1, MissKm: 1}) {
		t.Errorf("pairs %+v", pairs)
	}
	var objects []CatalogStateVector
	for i, position := range positions {
		objects = append(objects, CatalogStateVector{
			PositionKm: position, VelocityKmPerS: [3]float64{0, 0, 7.5 - float64(i)},
			CovarianceKm2: [3][3]float64{{0.25}, {0, 0.25}, {0, 0, 0.25}}, HardBodyRadiusKm: 0.01,
		})
	}
	options := orbitalResult[CatalogScreeningOptions](t)(DefaultCatalogScreeningOptions())
	rows := orbitalResult[[]CatalogScreeningRow](t)(ScreenStateVectorCatalog(objects, nil))
	if len(rows) != 1 || rows[0].Pair != pairs[0] || rows[0].Probability == nil || rows[0].Probability.PC <= 0 || len(rows[0].Error) != 0 {
		t.Fatalf("rows %+v", rows)
	}
	same := orbitalResult[[]CatalogScreeningRow](t)(ScreenStateVectorCatalog(objects, &options))
	if len(same) != 1 || *same[0].Probability != *rows[0].Probability {
		t.Errorf("rows with the stated defaults %+v", same)
	}
	options.PCThreshold = 0.99
	if rows := orbitalResult[[]CatalogScreeningRow](t)(ScreenStateVectorCatalog(objects, &options)); len(rows) != 0 {
		t.Errorf("rows above the threshold %+v", rows)
	}
	// A pair without a relative velocity stays, with the reason.
	objects[1].VelocityKmPerS = objects[0].VelocityKmPerS
	rows = orbitalResult[[]CatalogScreeningRow](t)(ScreenStateVectorCatalog(objects, &options))
	if len(rows) != 1 || rows[0].Probability != nil || len(rows[0].Error) == 0 {
		t.Errorf("rows without a velocity %+v", rows)
	}
	nothing := CatalogScreeningOptions{HasMissThresholdKm: true}
	if rows, err := ScreenStateVectorCatalog(objects, &nothing); err == nil && len(rows) != 0 {
		t.Errorf("rows within zero %+v", rows)
	}
}
