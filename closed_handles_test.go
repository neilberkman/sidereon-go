//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Every function that takes a list with handles names the closed one of the list.
func TestClosedHandleOfAListIsNamed(t *testing.T) {
	closed := func(handle interface{ Close() error }) {
		t.Helper()
		if err := handle.Close(); err != nil {
			t.Fatal(err)
		}
	}
	sp3, source, input := sp3Solve(t)
	closedSP3 := otherDaySP3(t)
	closed(closedSP3)
	products := []*SP3{sp3, closedSP3}
	tles := []*TLE{orbitTLE(t, fixtureISSLine2), orbitTLE(t, fixtureISSLine2)}
	closed(tles[1])
	first, last := orbitSatellite(t, fixtureISSLine2), orbitSatellite(t, fixtureISSLine2)
	closed(last)
	kernels := []*SPK{planetKernel(t), planetKernel(t)}
	closed(kernels[1])
	maps := []*IONEX{syntheticIONEX(t), syntheticIONEX(t)}
	closeAfterTest(t, maps[0])
	closed(maps[1])
	trajectories := []*OrbitAttitudeTrajectory{ecksteinHechlerAttitude(t), ecksteinHechlerAttitude(t)}
	law := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawOrbitNormal())
	closed(law)
	openTrajectories := []*OrbitAttitudeTrajectory{trajectories[0], trajectories[0]}
	closed(trajectories[1])
	orientation := orbitalResource[*BodyOrientation](t)(IAUOrientationByNAIFID(499, 0))
	exact := orbitalResource[*ExactEpoch](t)(NewExactEpoch(1, 0))
	closed(exact)
	grid := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(1, []SBASIGPV2{{Base: SBASIGP{LatitudeDeg: 40, VerticalDelayM: 2}}}))
	closed(grid)
	withGrid := input
	withGrid.Base.Base.Ionosphere, withGrid.SBASIono = true, grid
	epochs := []StaticPositionEpochV3{{Inputs: input}, {Inputs: withGrid}}

	epoch := orbitalResult[JulianDate](t)(first.Epoch())
	end := JulianDate{Whole: epoch.Whole + 1, Fraction: epoch.Fraction}
	times, now := []time.Time{orbitStart}, orbitStart
	stations := []PassStation{orbitStation}
	satellites := []*SGP4Satellite{first, last}
	covariances := []TCASatelliteWithCovariance{{Satellite: first}, {Satellite: last}}
	dual := []RTKDualFrequencyArcEpoch{{}, {GapEpoch: exact}}
	arcs := []ArcEpoch{{}, {GapEpoch: exact}}
	raw := []RTKArcEpoch{{}, {PredictionEpoch: exact}}
	policy := StalenessPolicy{}
	open, shut := orbitalResource[*J2Gravity](t)(NewJ2Gravity(398600.4418, 6378.137, 1.0826e-3)), orbitalResource[*J2Gravity](t)(NewJ2Gravity(398600.4418, 6378.137, 1.0826e-3))
	closed(shut)
	forces := []Force{open, shut}
	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	fit := DefaultOrbitParameterFitOptions()
	fit.AdditionalForces = []Force{open, nil}
	outside := PropagationEnvironment{}

	for name, test := range map[string]struct {
		element string
		call    func() error
	}{
		"SelectSP3":            {"products[1]", func() error { return third(SelectSP3(products, 0, policy)) }},
		"SelectSP3OverRange":   {"products[1]", func() error { return third(SelectSP3OverRange(products, 0, 1, policy)) }},
		"SP3OrbitEvents":       {"products[1]", func() error { return second(SP3OrbitEvents(products, nil)) }},
		"SP3ClockEvents":       {"products[1]", func() error { return second(SP3ClockEvents(products, nil)) }},
		"MergeSP3":             {"sources[1]", func() error { return third(MergeSP3(products, nil)) }},
		"SolveWithFallbackV2":  {"precise[1]", func() error { return second(SolveWithFallbackV2(products, source, input, nil)) }},
		"SelectIONEX":          {"products[1]", func() error { return third(SelectIONEX(maps, 0, policy)) }},
		"SelectIONEXOverRange": {"products[1]", func() error { return third(SelectIONEXOverRange(maps, 0, 1, policy)) }},
		"SelectIONEXAtInstant": {"products[1]", func() error { _, _, _, err := SelectIONEXAtInstant(maps, ClockEpoch{}, policy); return err }},
		"SelectIONEXOverInstant": {"products[1]", func() error {
			_, _, _, err := SelectIONEXOverInstantRange(maps, ClockEpoch{}, ClockEpoch{}, policy)
			return err
		}},

		"NewSatelliteConstellation":      {"tles[1]", func() error { return second(NewSatelliteConstellation(tles)) }},
		"VisibleSatellites":              {"tles[1]", func() error { return second(VisibleSatellites(tles, nil, orbitStation, now, 0)) }},
		"VisibilityOutcomes":             {"tles[1]", func() error { return third(VisibilityOutcomes(tles, nil, orbitStation, now, 0, nil)) }},
		"GroundTracksWithValidity":       {"tles[1]", func() error { return third(GroundTracksWithValidity(tles, times, nil, false)) }},
		"CoverageLookAngles":             {"tles[1]", func() error { return second(CoverageLookAngles(tles, stations, now)) }},
		"CoverageLookAnglesWithValidity": {"tles[1]", func() error { return third(CoverageLookAnglesWithValidity(tles, stations, now, nil)) }},

		"ScreenSatelliteTCACandidates": {"secondaries[1]", func() error {
			return second(ScreenSatelliteTCACandidates(first, satellites, epoch, end, 30, nil, false))
		}},
		"ScreenSatelliteTCAConjunctionsWithPropagatedCovariance": {"secondaries[1].Satellite", func() error {
			return second(ScreenSatelliteTCAConjunctionsWithPropagatedCovariance(covariances[0], covariances, epoch, end, 30, nil, TCAPropagatedCovariancePCOptions{HardBodyRadiusKm: 0.02}, false))
		}},
		"ScreenTCASatelliteCatalog": {"catalog[1].Satellite", func() error {
			return second(ScreenTCASatelliteCatalog([]TCACatalogSatellite{{Name: "A", Satellite: first}, {Name: "B"}}, epoch, end, 30, nil))
		}},

		"ObserveFromBodySurfaceSPKKernels": {"kernels[1]", func() error {
			return second(ObserveFromBodySurfaceSPKKernels(BodySurfaceObserver{}, orientation, kernels, 301, nil))
		}},
		"NewSPKKernels": {"kernels[1]", func() error { return second(NewSPKKernels(kernels...)) }},
		"NewOMMArray":   {"values[0]", func() error { return second(NewOMMArray(nil)) }},
		"ConstellationSeasonsSerial": {"trajectories[1]", func() error {
			return second(ConstellationSeasonsSerial(nil, trajectories, 0, 1, nil))
		}},
		"ConstellationSeasonsParallel": {"laws[1]", func() error {
			return second(ConstellationSeasonsParallel([]*GNSSAttitudeLaw{nil, law}, openTrajectories, 0, 1, nil))
		}},

		"SolveSPPBatchV3Serial": {"inputs[1].SBASIono", func() error { return second(SolveSPPBatchV3Serial(source, []SPPInputsV3{input, withGrid})) }},
		"SolveStaticPosition":   {"epochs[1].Inputs.SBASIono", func() error { return third(SolveStaticPosition(source, epochs, nil)) }},
		"WithSSRBiases": {"options.Continuity[0].Arc", func() error {
			return third((*PPPCorrectionLookup)(nil).WithSSRBiases(source, nil, PPPSSRBiasOptions{Continuity: []PPPPhaseContinuity{{}}}))
		}},

		"NewCompositeForceModel": {"models[1]", func() error { return second(NewCompositeForceModel(forces...)) }},
		"PropagateStateWithForceModel": {"additionalForces[1]", func() error {
			return second(PropagateStateWithForceModel(config, nil, outside, forces))
		}},
		"PropagateStateWithMethod": {"additionalForces[1]", func() error {
			return second(PropagateStateWithMethod(config, 0, nil, outside, forces))
		}},
		"PropagateStateWithDenseOutput": {"additionalForces[1]", func() error {
			return third(PropagateStateWithDenseOutput(config, 0, outside, forces))
		}},
		"PropagateStateWithDenseOutputAndMethod": {"additionalForces[1]", func() error {
			return third(PropagateStateWithDenseOutputAndMethod(config, 0, 0, outside, forces))
		}},
		"FitInertialOrbitParameters": {"options.AdditionalForces[1]", func() error {
			return second(FitInertialOrbitParameters(nil, "G01", nil, fit))
		}},
		"FitInertialOrbitParametersWithFormalCovariance": {"options.AdditionalForces[1]", func() error {
			return second(FitInertialOrbitParametersWithFormalCovariance(nil, "G01", nil, fit))
		}},
		"FitSP3ECEFOrbitParameters": {"options.AdditionalForces[1]", func() error {
			return second(FitSP3ECEFOrbitParameters(sp3, nil, "G01", nil, fit))
		}},
		"FitSP3ECEFOrbitParametersWithFormalCovariance": {"options.AdditionalForces[1]", func() error {
			return second(FitSP3ECEFOrbitParametersWithFormalCovariance(sp3, nil, "G01", nil, fit))
		}},

		"DetectCycleSlips":   {"epochs[1].GapEpoch", func() error { return second(DetectCycleSlips(arcs, nil)) }},
		"SmoothCode":         {"epochs[1].GapEpoch", func() error { return second(SmoothCode(arcs, nil, 5)) }},
		"SmoothIonoFreeCode": {"epochs[1].GapEpoch", func() error { return second(SmoothIonoFreeCode(arcs, nil, 5)) }},
		"PrepareDualRTKCycleSlips": {"epochs[1].GapEpoch", func() error {
			return second(PrepareDualRTKCycleSlips([]RTKDualObservationEpoch{{}, {GapEpoch: exact}}, 0, CycleSlipOptions{}))
		}},
		"DetectPPPCycleSlips": {"epochs[1].GapEpoch", func() error {
			return second(DetectPPPCycleSlips([]PPPDualFrequencyEpoch{{}, {GapEpoch: exact}}, PPPCycleSlipConfig{}))
		}},
		"SplitPPPFloatCycleSlipEpochs": {"epochs[1].GapEpoch", func() error {
			return second(SplitPPPFloatCycleSlipEpochs([]PPPFloatCycleSlipEpoch{{}, {GapEpoch: exact}}, CycleSlipOptions{}))
		}},
		"SolveRTKArc":              {"epochs[1].PredictionEpoch", func() error { return second(SolveRTKArc(raw, RTKArcConfig{})) }},
		"SolveStaticRTKArc":        {"epochs[1].PredictionEpoch", func() error { return second(SolveStaticRTKArc(raw, RTKStaticArcConfig{})) }},
		"FixWideLaneRTKArc":        {"epochs[1].GapEpoch", func() error { return second(FixWideLaneRTKArc(dual, RTKWideLaneArcConfig{})) }},
		"SolveWideLaneFixedRTKArc": {"epochs[1].GapEpoch", func() error { return second(SolveWideLaneFixedRTKArc(dual, RTKWideLaneFixedArcConfig{})) }},
		"PrepareIonosphereFreeRTKArc": {"epochs[1].GapEpoch", func() error {
			return second(PrepareIonosphereFreeRTKArc(dual, nil, RTKIonosphereFreeArcConfig{}))
		}},
	} {
		if err := test.call(); !errors.Is(err, ErrClosed) || !strings.HasPrefix(err.Error(), test.element+": ") {
			t.Errorf("%s: %v, want %s named as closed", name, err, test.element)
		}
	}
}
