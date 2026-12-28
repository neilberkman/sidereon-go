//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestPPPEpochNamesEachObservationOnce(t *testing.T) {
	sp3, float, fixed, _ := pppFixture(t)
	single := orbitalResource[*PPPFloatSolution](t)(SolvePPPFloat(sp3, float))
	raim := orbitalResult[PPPRAIMConfig](t)(DefaultPPPRAIMConfig())

	// The second code and carrier of the satellite are in the third GPS band.
	signal := float.Epochs[0].Observations[0]
	signal.AmbiguityID, signal.Frequency2Hz = "G08 L5", 1176450000
	with := func(added PPPObservation) (PPPFloatConfig, PPPFixedConfig) {
		more, last := float, fixed
		more.Epochs, last.Epochs = slices.Clone(float.Epochs), slices.Clone(fixed.Epochs)
		more.Epochs[0].Observations = append(slices.Clone(float.Epochs[0].Observations), added)
		last.Epochs[0].Observations = more.Epochs[0].Observations
		if added.AmbiguityID != added.SatelliteID {
			more.InitialState.AmbiguitiesM = append(slices.Clone(float.InitialState.AmbiguitiesM), PPPFloatMapEntry{ID: added.AmbiguityID})
			last.Ambiguity.WavelengthsM = append(slices.Clone(fixed.Ambiguity.WavelengthsM), PPPFloatMapEntry{ID: added.AmbiguityID, Value: 0.19029367279836487})
			last.Ambiguity.OffsetsM = append(slices.Clone(fixed.Ambiguity.OffsetsM), PPPFloatMapEntry{ID: added.AmbiguityID})
		}
		return more, last
	}

	both, last := with(signal)
	solution := orbitalResource[*PPPFloatSolution](t)(SolvePPPFloat(sp3, both))
	if at := orbitalResult[[3]float64](t)(solution.Position()); !orbitalResult[PPPFloatMetadata](t)(solution.Metadata()).Converged || distanceM(at, float.InitialState.PositionM) > 1e-3 {
		t.Errorf("position of two signals: %v", at)
	}
	orbitalResource[*PPPFixedSolution](t)(SolvePPPFixed(sp3, solution, last))

	sameSignal := signal
	sameSignal.Frequency2Hz = float.Epochs[0].Observations[0].Frequency2Hz
	for _, c := range []struct {
		name, ambiguity string
		added           PPPObservation
	}{
		{"the same observation", "G08", float.Epochs[0].Observations[0]},
		{"a second ambiguity of one signal", "G08 L5", sameSignal},
	} {
		config, last := with(c.added)
		for name, solve := range map[string]func() error{
			"float": func() error { return second(SolvePPPFloat(sp3, config)) },
			"epoch": func() error { return second(SolvePPPFloatEpoch(sp3, config)) },
			"fixed": func() error { return second(SolvePPPFixed(sp3, single, last)) },
			"RAIM":  func() error { return second(SolvePPPFloatEpochWithRAIM(sp3, config, raim)) },
		} {
			t.Run(c.name+"/"+name, func(t *testing.T) {
				if status := requireStatusCode(t, name, solve(), StatusSolve); !strings.Contains(status.Detail, "PPP ambiguity "+c.ambiguity+" is missing, or an epoch names it or its satellite twice") {
					t.Errorf("error %+v", status)
				}
			})
		}
	}
}

func TestKinematicPPPEpochNamesEachObservationOnce(t *testing.T) {
	sp3, float, _, _ := pppFixture(t)
	config := orbitalResource[*PPPKinematicConfig](t)(DefaultPPPKinematicConfig())
	if err := config.SetMeasurementConfig(float); err != nil {
		t.Fatal(err)
	}
	if err := config.SetInitialState(orbitalResource[*PPPKinematicState](t)(NewPPPKinematicState(PPPKinematicStateValues{PositionM: float.InitialState.PositionM, CovarianceM2: pppDiagonal(5, 1e8)}))); err != nil {
		t.Fatal(err)
	}
	solve := func(added PPPObservation) (*PPPKinematicResult, error) {
		epoch := float.Epochs[0]
		epoch.Observations = append(slices.Clone(epoch.Observations), added)
		return SolvePPPKinematic(sp3, []PPPEpoch{epoch}, config)
	}
	row := float.Epochs[0].Observations[0]
	requireInvalidArgumentNaming(t, "the same observation", second(solve(row)), "kinematic PPP epoch observations")
	row.AmbiguityID, row.Frequency2Hz = "G08 L5", 1176450000
	epochs := orbitalResult[[]PPPKinematicEpochSolution](t)(orbitalResource[*PPPKinematicResult](t)(solve(row)).Epochs())
	if len(epochs) != 1 || epochs[0].Status != PPPKinematicEpochUpdated || len(epochs[0].Ambiguities) != 7 {
		t.Errorf("solution of two signals: %+v", epochs)
	}
}

func TestPPPVelocityNamesEachSatelliteOnce(t *testing.T) {
	positions := [][3]float64{{20200000, 0, 0}, {0, 21100000, 0}, {0, 0, 22300000}, {-20900000, 19700000, 21500000}, {18600000, -20400000, 23100000}}
	var observations []PPPVelocityObservation
	for i, id := range []string{"G01", "G02", "G03", "G04", "G05"} {
		observations = append(observations, PPPVelocityObservation{SatelliteID: id, SatellitePositionM: positions[i], SigmaMS: 0.1})
	}
	config := orbitalResult[PPPVelocityConfig](t)(DefaultPPPVelocityConfig())
	orbitalResource[*PPPVelocitySolution](t)(SolvePPPVelocityLeastSquares(observations, [3]float64{}, config))
	observations[4].SatelliteID = "G02"
	requireInvalidArgumentNaming(t, "velocity", second(SolvePPPVelocityLeastSquares(observations, [3]float64{}, config)), "velocity observations")
}

func TestRTKArcEpochNamesEachSatelliteOnce(t *testing.T) {
	epochs, config := syntheticRTKArcInput(t)
	fixed := config
	fixed.BaselinePriorSigmaM, fixed.AmbiguityPriorSigmaM = 0, 0
	static := RTKStaticArcConfig{Arc: fixed, FloatOptions: orbitalResult[RTKFloatOptions](t)(DefaultRTKFloatOptions()), FixedOptions: orbitalResult[RTKFixedOptions](t)(DefaultRTKFixedOptions()), ResidualOptions: orbitalResult[RTKResidualValidationOptions](t)(DefaultRTKResidualValidationOptions())}
	orbitalResource[*RTKStaticArcSolution](t)(SolveStaticRTKArc(epochs, static))
	base := func(rows []RTKArcObservation) []RTKArcObservation {
		return append(slices.Clone(rows), rows[slices.IndexFunc(rows, func(row RTKArcObservation) bool { return row.SatelliteID == "G03" })])
	}
	const detail = "arc names satellite G03 twice in one epoch"
	for _, receiver := range []string{"base", "rover"} {
		twice := slices.Clone(epochs)
		if receiver == "base" {
			twice[1].Base = base(twice[1].Base)
		} else {
			twice[1].Rover = base(twice[1].Rover)
		}
		requireInvalidArgumentNaming(t, "arc, "+receiver, second(SolveRTKArc(twice, config)), detail)
		requireInvalidArgumentNaming(t, "static arc, "+receiver, second(SolveStaticRTKArc(twice, static)), detail)
	}

	dual := syntheticRTKDualArcEpochs(t)
	i := slices.IndexFunc(dual[0].Observations, func(row RTKDualFrequencySatelliteObservation) bool { return row.SatelliteID == "G03" })
	dual[0].Observations = append(dual[0].Observations, dual[0].Observations[i])
	requireInvalidArgumentNaming(t, "wide-lane", second(FixWideLaneRTKArc(dual, RTKWideLaneArcConfig{BaseM: config.BaseM, ReferenceMode: RTKArcReferenceAuto, Options: RTKWideLaneOptions{MinEpochs: 1, ToleranceCycles: 0.5}})), detail)
	var cycles []RTKWideLaneCycle
	for _, id := range []string{"G01", "G02", "G03", "G05", "G06"} {
		cycles = append(cycles, RTKWideLaneCycle{ID: id})
	}
	requireInvalidArgumentNaming(t, "ionosphere-free", second(PrepareIonosphereFreeRTKArc(dual, cycles, RTKIonosphereFreeArcConfig{BaseM: config.BaseM, InitialBaselineM: config.InitialBaselineM, ReferenceMode: RTKArcReferenceAuto})), detail)
}

func TestIntegrityRowsHaveOneIDEach(t *testing.T) {
	one := uint64(1)
	options := RangeFDEOptions{PFA: 1e-3, MaxExclusions: &one, MinRedundancy: &one}
	fde := []RangeFDERow{
		{ID: "clock", DesignRow: []float64{1, 0}, Weight: 1},
		{ID: "a", ResidualM: 0.1, DesignRow: []float64{0, 1}, Weight: 1},
		{ID: "a", ResidualM: -0.1, DesignRow: []float64{0, 1}, Weight: 1},
	}
	requireStatusCode(t, "RunRangeFDE", second(RunRangeFDE(fde, options)), StatusInvalidArgument)
	fde[2].ID = "b"
	orbitalResource[*RangeFDEResult](t)(RunRangeFDE(fde, options))

	reliability := orbitalResult[ReliabilityOptions](t)(DefaultReliabilityOptions())
	rows := []ReliabilityRow{
		{SatelliteID: "clock", DesignRow: []float64{1, 0}, SigmaM: 1},
		{SatelliteID: "a", DesignRow: []float64{0, 1}, SigmaM: 1},
		{SatelliteID: "a", DesignRow: []float64{0, 1}, SigmaM: 1},
	}
	requireStatusCode(t, "ReliabilityFromDesign", second(ReliabilityFromDesign(rows, reliability)), StatusInvalidArgument)
	rows[2].SatelliteID = "b"
	orbitalResource[*ReliabilityReport](t)(ReliabilityFromDesign(rows, reliability))
}

func TestProtectionNamesEachSatelliteOnce(t *testing.T) {
	receiver := Geodetic{LatitudeRad: 0.8, LongitudeRad: 0.1, HeightM: 100}
	var araim ARAIMGeometry
	araim.Receiver, araim.ClockSystems = receiver, []uint32{0}
	var rows []SBASProtectionRow
	var model []SBASSISError
	for i, at := range [][2]float64{{90, 60}, {270, 60}, {0, 50}, {180, 50}, {45, 30}, {135, 25}} {
		line := orbitalResult[LineOfSight](t)(LineOfSightFromAzEl(at[0], at[1], receiver))
		id, elevation := "G0"+string(rune('1'+i)), at[1]*math.Pi/180
		rows = append(rows, SBASProtectionRow{SatelliteID: id, LineOfSight: line, System: GNSSSystemGPS, ElevationRad: elevation})
		araim.Rows = append(araim.Rows, ARAIMRow{SatelliteID: id, LineOfSight: line, ElevationRad: elevation})
		model = append(model, SBASSISError{SatelliteID: id, SigmaFLTM: 1, SigmaUIREM: 1, SigmaAirM: 0.5, SigmaTropoM: 0.2})
	}
	multipliers := orbitalResult[SBASKMultipliers](t)(NewSBASKMultipliersPrecisionApproach())
	levels := func() (SBASProtectionError, error) {
		_, outcome, err := SBASProtectionLevels(rows, receiver, []GNSSSystem{GNSSSystemGPS}, model, multipliers)
		return outcome, err
	}
	ism := ARAIMISM{Constellations: []ARAIMConstellationISM{{ConstellationFaultProbability: 1e-4, DefaultSatellite: ARAIMSatelliteModel{SigmaURAM: 0.75, SigmaUREM: 0.5, NominalBiasM: 0.5, SatelliteFaultProbability: 1e-5}}}}
	reliability := orbitalResult[ReliabilityOptions](t)(DefaultReliabilityOptions())
	orbitalResource[*ReliabilityReport](t)(ReliabilityFromARAIM(araim, ism, reliability))
	if outcome, err := levels(); err != nil {
		t.Errorf("levels: %v, %v", outcome, err)
	}
	rows[5].SatelliteID, model[5].SatelliteID, araim.Rows[5].SatelliteID = "G01", "G01", "G01"
	if outcome, err := levels(); err == nil || outcome != SBASProtectionInsufficientGeometry {
		t.Errorf("levels with a satellite twice: %v, %v", outcome, err)
	}
	requireStatusCode(t, "ReliabilityFromARAIM", second(ReliabilityFromARAIM(araim, ism, reliability)), StatusSolve)
}

func TestGeometryListNamesEachSatelliteOnce(t *testing.T) {
	sp3, _, input := sp3Solve(t)
	receiver := ECEF{X: 3582105.291, Y: 532589.7313, Z: 5232754.8054}
	start := input.Base.Base.TRxJ2000S + 3600
	window := orbitalResult[GeometrySeriesWindow](t)(NewGeometrySeriesWindow(start, start+1200, 600))
	twice := []string{"G01", "G05", "G02", "G05"}
	selection := GeometrySelection{Satellites: twice}
	for name, err := range map[string]error{
		"visible":                   second(GeometryVisibleSatellites(sp3, receiver, start, 10, selection)),
		"series":                    second(GeometryVisibilitySeries(sp3, receiver, window, 10, selection)),
		"passes":                    second(GeometryPasses(sp3, receiver, window, 10, selection)),
		"DOP of a selection":        second(GeometryDOPAt(sp3, receiver, start, &GeometryDOPOptions{Selection: selection})),
		"DOP of satellites":         second(GeometryDOPAt(sp3, receiver, start, &GeometryDOPOptions{Satellites: twice})),
		"DOP series of a selection": second(GeometryDOPSeries(sp3, receiver, window, &GeometryDOPOptions{Selection: selection})),
	} {
		requireInvalidArgumentNaming(t, name, err, "G05 is named twice")
	}
}

func TestRefusedStateLeavesTheFusionFilter(t *testing.T) {
	config := orbitalResult[FusionFilterConfig](t)(DefaultFusionFilterConfig())
	filter := fusionLiteralFilter(t, config, 1000, 1)
	want := orbitalResult[[]byte](t)(filter.Encode())
	for name, bad := range map[string][]byte{"half": want[:len(want)/2], "no data": {}, "a changed byte": append(slices.Clone(want[:len(want)-1]), want[len(want)-1]^0xff)} {
		if err := filter.Restore(bad); err == nil {
			t.Errorf("%s is accepted", name)
		}
		if got := orbitalResult[[]byte](t)(filter.Encode()); !reflect.DeepEqual(got, want) {
			t.Errorf("%s changes the filter", name)
		}
	}
	if err := filter.Restore(want); err != nil {
		t.Error(err)
	}
}
