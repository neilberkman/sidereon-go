//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"slices"
	"testing"
)

// TestEmptyListIsNotReadAsLeftOut checks each list that nil leaves out. An empty
// one that is not nil is refused by its name.
func TestEmptyListIsNotReadAsLeftOut(t *testing.T) {
	sp3, nav, obs := loadTestSP3AndNav(t)
	epochs := orbitalResult[[]float64](t)(sp3.Epochs())
	receiver := ECEF{X: 4500000, Y: 500000, Z: 4500000}
	mergeOptions := orbitalResult[SP3MergeOptions](t)(NewSP3MergeOptions())
	mergeOptions.MinAgree = 1
	config := broadcastEpoch(t, nav)
	grid := TECGridSamples{
		TimeScale: GPST, MapEpochsJ2000S: []float64{0}, LatNodesDeg: []float64{1, 0}, LonNodesDeg: []float64{0, 1},
		DLatDeg: -1, DLonDeg: 1, ShellHeightKm: 450, BaseRadiusKm: 6371, TECMAPsTECU: []float64{1, 2, 3, 4},
	}
	axes := TECGridInput{EpochsUnixNanos: []float64{0, 1}, LatitudesDeg: []float64{0, 1}, LongitudesDeg: []float64{0, 1}, ValuesTECU: []float64{1, 2, 3, 4, 5, 6, 7, 8}}

	for name, test := range map[string]func(empty bool) error{
		"SP3MergeOptions.Systems": func(empty bool) error {
			options := mergeOptions
			options.Systems = listOrNil[GNSSSystem](empty)
			combined, report, err := MergeSP3([]*SP3{sp3}, &options)
			if err == nil {
				t.Cleanup(func() { _, _ = combined.Close(), report.Close() })
			}
			return err
		},
		"systems": func(empty bool) error {
			_, err := sp3.GeometryPasses(receiver, epochs[0], epochs[len(epochs)-1], 900, 0, listOrNil[GNSSSystem](empty))
			return err
		},
		"StaticPositionEpoch.Weights": func(empty bool) error {
			solution, _, err := SolveStaticPositionBroadcast(nav, []StaticPositionEpoch{{Inputs: SPPInputsV2{Base: config}, Weights: listOrNil[float64](empty)}}, nil)
			if err == nil {
				t.Cleanup(func() { _ = solution.Close() })
			}
			return err
		},
		"StaticPositionEpochV3.Weights": func(empty bool) error {
			solution, _, err := SolveStaticPositionBroadcastV3(nav, []StaticPositionEpochV3{{Inputs: SPPInputsV3{Base: SPPInputsV2{Base: config}}, Weights: listOrNil[float64](empty)}}, nil)
			if err == nil {
				t.Cleanup(func() { _ = solution.Close() })
			}
			return err
		},
		"RINEXSPPOptionsV3.Satellites": func(empty bool) error {
			inputs, err := SPPInputsFromRINEXObsV3(obs, nav, &RINEXSPPOptionsV3{Satellites: listOrNil[string](empty)})
			if err == nil {
				t.Cleanup(func() { _ = inputs.Close() })
			}
			return err
		},
		"TECGridInput.Presence": func(empty bool) error {
			input := axes
			input.Presence = listOrNil[bool](empty)
			built, failure, err := NewTECGrid(input)
			if failure != nil {
				t.Fatalf("TEC grid: %v", failure)
			}
			if err == nil {
				t.Cleanup(func() { _ = built.Close() })
			}
			return err
		},
		"TECGridSamples.TECMAPsPresent": func(empty bool) error {
			samples := grid
			samples.TECMAPsPresent = listOrNil[bool](empty)
			return closeAfter(t)(NewIONEXFromTECGridSamples(samples))
		},
		"TECGridSamples.RMSMAPsPresent": func(empty bool) error {
			samples := grid
			samples.RMSMAPsTECU, samples.RMSMAPsPresent = []float64{1, 1, 1, 1}, listOrNil[bool](empty)
			product, _, err := NewIONEXFromTECGridSamplesWithOutcome(samples)
			return closeAfter(t)(product, err)
		},
	} {
		if err := test(false); err != nil {
			t.Errorf("%s left out: %v", name, err)
		}
		requireInvalidArgumentNaming(t, name, test(true), name+" ")
	}

	// The identity of a merge refuses what the merge refuses.
	mergeOptions.Systems = []GNSSSystem{}
	_, err := BuildSP3MergeInputIdentity(nil, &mergeOptions)
	requireInvalidArgumentNaming(t, "merge identity", err, "SP3MergeOptions.Systems")
	_, err = sp3.GeometryVisibilitySeries(receiver, epochs[0], epochs[1], 900, 0, []GNSSSystem{})
	requireInvalidArgumentNaming(t, "visibility series", err, "systems")
	_, err = sp3.GeometryVisible(receiver, epochs[0], 0, []GNSSSystem{})
	requireInvalidArgumentNaming(t, "visible satellites", err, "systems")
	_, err = FitSGP4TLE(nil, SGP4FitConfig{Weights: []float64{}})
	requireInvalidArgumentNaming(t, "SGP4 fit", err, "SGP4FitConfig.Weights")
	_, err = BuildPPPCorrections(sp3, nil, [3]float64{}, PPPCorrectionsOptions{CodeBias: &BiasSet{}, CodeBiasClockReference: []PPPCodeBiasSystemPair{}})
	requireInvalidArgumentNaming(t, "PPP clock reference", err, "PPPCorrectionsOptions.CodeBiasClockReference")
}

// TestMergeFilterKeepsTheListedSystems checks a filter with content.
func TestMergeFilterKeepsTheListedSystems(t *testing.T) {
	sp3, _, _ := loadTestSP3AndNav(t)
	options := orbitalResult[SP3MergeOptions](t)(NewSP3MergeOptions())
	options.MinAgree, options.Systems = 1, []GNSSSystem{GNSSSystemGPS}
	combined, report, err := MergeSP3([]*SP3{sp3}, &options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = combined.Close(), report.Close() })
	satellites := orbitalResult[[]string](t)(combined.Satellites())
	if len(satellites) == 0 || slices.ContainsFunc(satellites, func(id string) bool { return id[0] != 'G' }) {
		t.Fatalf("satellites of a GPS merge: %v", satellites)
	}
}

// TestSelectionsOfNoSatelliteAreRefused checks that a selection that is switched on
// needs a member, and that one with a member applies.
func TestSelectionsOfNoSatelliteAreRefused(t *testing.T) {
	sp3, nav, obs := loadTestSP3AndNav(t)
	keep := func(product interface{ Close() error }, err error) error {
		if err == nil {
			t.Cleanup(func() { _ = product.Close() })
		}
		return err
	}
	for name, search := range map[string]func(SatelliteSelection) error{
		"SP3OrbitEventOptions.Satellites": func(s SatelliteSelection) error {
			return keep(SP3OrbitEvents([]*SP3{sp3}, &SP3OrbitEventOptions{Satellites: s}))
		},
		"ClockJumpOptions.Satellites": func(s SatelliteSelection) error {
			return keep(SP3ClockEvents([]*SP3{sp3}, &ClockJumpOptions{Satellites: s}))
		},
		"BroadcastEventOptions.Satellites": func(s SatelliteSelection) error {
			return keep(BroadcastEvents(nav, &BroadcastEventOptions{Satellites: s}))
		},
		"RINEXSPPOptionsV3.Satellites": func(s SatelliteSelection) error {
			return keep(SPPInputsFromRINEXObsV3(obs, nav, &RINEXSPPOptionsV3{SatellitesEnabled: s.Kind == SatelliteSelectionKindSatellites, Satellites: s.Satellites}))
		},
	} {
		for _, list := range [][]string{nil, {}} {
			requireInvalidArgumentNaming(t, name, search(SatelliteSelection{Kind: SatelliteSelectionKindSatellites, Satellites: list}), name)
		}
		if err := search(SatelliteSelection{Kind: SatelliteSelectionKindSatellites, Satellites: []string{"G08"}}); err != nil {
			t.Errorf("%s with a satellite: %v", name, err)
		}
		if err := search(SatelliteSelection{}); err != nil {
			t.Errorf("%s with every satellite: %v", name, err)
		}
	}
}

func listOrNil[T any](empty bool) []T {
	if empty {
		return []T{}
	}
	return nil
}

// closeAfter returns the error of a constructor and closes its product at the
// end of the test.
func closeAfter(t *testing.T) func(*IONEX, error) error {
	return func(product *IONEX, err error) error {
		if err == nil {
			t.Cleanup(func() { _ = product.Close() })
		}
		return err
	}
}
