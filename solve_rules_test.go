//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// usualSolve returns the first epoch of ESBC with GPS and Galileo, the corrections of
// the defaults and no stated coefficients.
func usualSolve(t *testing.T) (*BroadcastEphemeris, SPPInputsV3) {
	t.Helper()
	_, nav, obs := loadTestSP3AndNav(t)
	input := nequickInputs(t, nav, obs, 0)
	input.GalileoNeQuickEnabled, input.GalileoNeQuick = false, GalileoNeQuickCoeffs{}
	base := &input.Base.Base
	base.KlobucharAlpha, base.KlobucharBeta = [4]float64{}, [4]float64{}
	if !base.Ionosphere || !base.Troposphere {
		t.Fatalf("the corrections of the assembled inputs are off: %+v", base)
	}
	return nav, input
}

// The models that a solution names follow the coefficients that were stated.
func TestSolutionNamesItsIonosphereModels(t *testing.T) {
	nav, input := usualSolve(t)
	source := EphemerisSourceFromBroadcast(nav)
	alpha, beta, err := KlobucharGPS20040101()
	if err != nil || alpha == [4]float64{} || beta == [4]float64{} {
		t.Fatalf("GPS set of 2004 = %v %v, %v", alpha, beta, err)
	}
	mark := orbitalResult[GalileoNeQuickCoeffs](t)(GalileoUsesGPSKlobuchar())
	solve := func(change func(*SPPInputsV3)) SPPSolution {
		t.Helper()
		input := input
		change(&input)
		return orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input)).Solution())
	}
	usual := solve(func(*SPPInputsV3) {})
	old := solve(func(v *SPPInputsV3) { v.Base.Base.KlobucharAlpha, v.Base.Base.KlobucharBeta = alpha, beta })
	gps := solve(func(v *SPPInputsV3) { v.GalileoNeQuickEnabled, v.GalileoNeQuick = true, mark })
	off := solve(func(v *SPPInputsV3) { v.Base.Base.Ionosphere = false })
	nequick := []SystemIonosphere{{GNSSSystemGPS, AppliedIonosphereGPSKlobuchar}, {GNSSSystemGalileo, AppliedIonosphereNeQuickG}}
	klobuchar := []SystemIonosphere{{GNSSSystemGPS, AppliedIonosphereGPSKlobuchar}, {GNSSSystemGalileo, AppliedIonosphereGPSKlobuchar}}
	for _, tc := range []struct {
		name string
		got  SPPSolution
		want []SystemIonosphere
	}{{"product", usual, nequick}, {"set of 2004", old, nequick}, {"GPS set for Galileo", gps, klobuchar}, {"no ionosphere", off, nil}} {
		if !reflect.DeepEqual(tc.got.IonosphereModels, tc.want) {
			t.Errorf("%s: models %v, want %v", tc.name, tc.got.IonosphereModels, tc.want)
		}
	}
	// At night every GPS set gives the same delay, so that of 2004 is left out here.
	for name, other := range map[string]SPPSolution{"GPS set for Galileo": gps, "no ionosphere": off} {
		if usual.PositionM == other.PositionM {
			t.Errorf("%s gave the position with the sets of the product", name)
		}
	}
	var sum float64
	for _, residual := range usual.ResidualsM {
		sum += residual * residual
	}
	if want := math.Sqrt(sum / float64(len(usual.ResidualsM))); math.Abs(usual.ResidualRMSM-want) > 1e-9*want {
		t.Errorf("residual RMS = %v, want %v", usual.ResidualRMSM, want)
	}
}

// A source without coefficients leaves the GPS set to the caller.
func TestGPSSetIsNotFilledIn(t *testing.T) {
	sp3, _, _ := loadTestSP3AndNav(t)
	_, input := usualSolve(t)
	source := EphemerisSourceFromSP3(sp3)
	_, err := SolveSPPV3(source, input)
	if status := requireStatusCode(t, "no GPS set", err, StatusSolve); !strings.Contains(status.Detail, "klobuchar") {
		t.Fatalf("no GPS set: %v", err)
	}
	input.Base.Base.KlobucharAlpha, input.Base.Base.KlobucharBeta, err = KlobucharGPS20040101()
	if err != nil {
		t.Fatal(err)
	}
	orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input))
}

func TestRepeatedGLONASSSlotIsRefused(t *testing.T) {
	nav, input := usualSolve(t)
	source := EphemerisSourceFromBroadcast(nav)
	input.Base.GLONASSChannels = []GLONASSChannel{{Slot: 1, Channel: 1}, {Slot: 2, Channel: -4}}
	orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input))
	input.Base.GLONASSChannels = append(input.Base.GLONASSChannels, GLONASSChannel{Slot: 1, Channel: 1})
	_, err := SolveSPPV3(source, input)
	requireInvalidArgumentNaming(t, "slot 1 twice", err, "slot 1 twice")
}

func TestEmptyRTKPositionsAreRefused(t *testing.T) {
	for _, change := range []func(*RTKArcEpoch){
		func(v *RTKArcEpoch) { v.BaseSatellitePositions = []RTKArcPositionEntry{} },
		func(v *RTKArcEpoch) { v.RoverSatellitePositions = []RTKArcPositionEntry{} },
	} {
		epochs, config := syntheticRTKArcInput(t)
		change(&epochs[0])
		_, err := SolveRTKArc(epochs, config)
		requireInvalidArgumentNaming(t, "empty positions", err, "SatellitePositions")
	}
	dual := []RTKDualFrequencyArcEpoch{{RoverSatellitePositions: []RTKArcPositionEntry{}}}
	requireInvalidArgumentNaming(t, "empty positions, two frequencies", checkDualArcEpochs(dual), "RTKDualFrequencyArcEpoch.RoverSatellitePositions")
}

// A source without a stated age takes the one of the store.
func TestSSRSourceTakesTheAgeOfTheStore(t *testing.T) {
	_, nav, _ := loadTestSP3AndNav(t)
	store := orbitalResource[*SSRCorrectionStore](t)(NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter))
	for _, bad := range []float64{-1, math.NaN()} {
		requireStatusCode(t, "age", store.SetStalenessS(bad), StatusInvalidArgument)
	}
	if err := store.SetStalenessS(45); err != nil {
		t.Fatal(err)
	}
	if got, err := store.StalenessS(); got != 45 || err != nil {
		t.Fatalf("age = %v, %v", got, err)
	}
	source := EphemerisSourceRef{Kind: EphemerisSourceSSRCorrected, Broadcast: nav, SSRStore: store, SSRMissingAction: SSRFallbackToBroadcast}
	if _, err := source.PositionOptionalClockSelectedAtJ2000S("G08", 646318800, 646318800); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.StalenessS(); !errors.Is(err, ErrClosed) {
		t.Errorf("age of a closed store: %v", err)
	}
}

func TestPPPWeightsFromSigmas(t *testing.T) {
	got, err := PPPMeasurementWeightsFromSigmas(0.5, 0.004, true)
	if want := (PPPMeasurementWeights{Code: 2, Phase: 250, ElevationWeighting: true}); err != nil || got != want {
		t.Errorf("weights = %+v, %v, want %+v", got, err, want)
	}
	for _, bad := range [][2]float64{{0, 1}, {1, 0}, {-1, 1}, {1, math.Inf(1)}, {math.NaN(), 1}} {
		_, err := PPPMeasurementWeightsFromSigmas(bad[0], bad[1], false)
		requireStatusCode(t, "standard deviation", err, StatusInvalidArgument)
	}
}

func TestSP3MergeOptionsValidate(t *testing.T) {
	options := orbitalResult[SP3MergeOptions](t)(NewSP3MergeOptions())
	if err := options.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*SP3MergeOptions){
		"tolerance": func(v *SP3MergeOptions) { v.PositionToleranceM = -1 },
		"systems":   func(v *SP3MergeOptions) { v.Systems = []GNSSSystem{} },
		"outliers": func(v *SP3MergeOptions) {
			v.Combine, v.OutlierRejectEnabled = SP3MergeCombineMean, true
		},
	} {
		bad := options
		change(&bad)
		requireStatusCode(t, name, bad.Validate(), StatusInvalidArgument)
	}
}

// A zero that is stated beside its flag reaches the engine, which refuses it.
func TestStatedZeroStepsAreRefused(t *testing.T) {
	start := time.Date(2020, 6, 24, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	station := AlmanacStation{LatitudeDeg: 55, LongitudeDeg: 8}
	usual := orbitalResult[MoonElevationOptions](t)(DefaultMoonElevationOptions())
	if _, err := FindMoonElevationCrossings(station, start, end, &usual); err != nil {
		t.Fatal(err)
	}
	for _, options := range []MoonElevationOptions{{HasStepSeconds: true}, {HasTimeToleranceSeconds: true}} {
		_, err := FindMoonElevationCrossings(station, start, end, &options)
		requireStatusCode(t, "zero", err, StatusInvalidArgument)
	}
	nav, input := usualSolve(t)
	robust := orbitalResult[SPPInputsV2](t)(SPPInputsV2Init()).Robust
	robust.HuberK = 0
	input.Base.RobustEnabled, input.Base.Robust = true, robust
	_, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), input)
	requireStatusCode(t, "Huber constant 0", err, StatusSolve)
}

func TestDensityNeedsItsIndices(t *testing.T) {
	input := DefaultAtmosphereInput()
	input.DayOfYear, input.AltitudeKm = 177, 400
	_, err := NRLMSISE00(input)
	requireStatusCode(t, "defaults without indices", err, StatusInvalidArgument)
	quiet := orbitalResult[SpaceWeather](t)(DefaultSpaceWeather())
	input.F107, input.F107A, input.Ap = quiet.F107, quiet.F107A, quiet.Ap
	if _, err := NRLMSISE00(input); err != nil {
		t.Error(err)
	}
	input.F107, input.F107A, input.Ap = 0, 0, 0
	_, err = NRLMSISE00(input)
	requireStatusCode(t, "indices of zero", err, StatusInvalidArgument)
}

func TestDefaultNTRIPGGAPosition(t *testing.T) {
	got, err := DefaultNTRIPGGAPosition()
	if err != nil || got != (NTRIPGGAPosition{FixQuality: 1, Satellites: 10, HDOP: 1}) {
		t.Fatalf("%+v, %v", got, err)
	}
}

// The grid of the GEO is part of the corrections of an SBAS source, in every solve.
func TestSBASSourceTakesTheGridOfItsStore(t *testing.T) {
	nav, input := usualSolve(t)
	at := input.Base.Base.TRxJ2000S
	seconds := at + 630763200
	week := uint32(seconds / 604800)
	tow := seconds - float64(week)*604800
	store := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStoreWithOptions(SBASStoreOptions{}))
	for _, band := range []uint64{3, 4, 5, 9} {
		ingestSBASGrid(t, store, week, tow-1, band)
	}
	if !orbitalResult[bool](t)(store.HasUsableIonosphereGrid(sbasTestGEO, at)) {
		t.Fatal("the store has no usable grid")
	}
	grid, present, err := store.IonoGrid(sbasTestGEO)
	if err != nil || !present {
		t.Fatal(present, err)
	}
	closeAfterTest(t, grid)
	source := EphemerisSourceFromSBAS(nav, store, sbasTestGEO, SBASMixedAugmentation)
	epoch := orbitalResource[*ExactEpoch](t)(ExactEpochFromJ2000Seconds(at))
	solution := func(handle *SPPSolutionHandle, err error) (SPPSolution, error) {
		return nequickSolution(t, handle, err)
	}
	solves := map[string]func(EphemerisSource, SPPInputsV3) (SPPSolution, error){
		"solve": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) { return solution(SolveSPPV3(s, v)) },
		"strategy": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			return solution(SolveSPPWithStrategy(s, v, orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniqueSPP)), NequickGArithmeticExact))
		},
		"placement": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			var placement SPPPlacementOptions
			for _, row := range v.Base.Base.Observations {
				placement.Pseudoranges = append(placement.Pseudoranges, SPPPlacementPseudorange{Satellite: row.SatelliteID, PseudorangeM: row.PseudorangeM})
			}
			return solution(SolveSPPWithPlacementPseudoranges(s, v, placement))
		},
		"exact epoch": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			v.Base.Base.TRxJ2000S = 0
			return solution(SolveSPPV3AtExactEpoch(s, v, epoch))
		},
		"batch": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			batch, err := SolveSPPBatchV3Serial(s, []SPPInputsV3{v})
			return nequickBatch(t, batch, err)
		},
		"Doppler": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			solved, err := SolveSPPWithDopplerVelocityV3(s, v, nil, nil)
			return solved.Receiver, err
		},
		"fault exclusion": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			result, err := SolveFDEWithSource(s, v, FDEOptions{})
			return nequickFDE(t, result, err)
		},
		"static": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			solved, _, err := SolveStaticPosition(s, []StaticPositionEpochV3{{Inputs: v}}, nil)
			return nequickStatic(t, solved, err)
		},
		"fallback": func(s EphemerisSource, v SPPInputsV3) (SPPSolution, error) {
			solved, err := SolveWithFallbackV2(nil, s, v, nil)
			if err != nil {
				return SPPSolution{}, err
			}
			closeAfterTest(t, solved)
			return solved.Solution()
		},
	}
	alpha, beta, err := KlobucharGPS20040101()
	if err != nil {
		t.Fatal(err)
	}
	for name, solve := range solves {
		t.Run(name, func(t *testing.T) {
			stated, coefficients := input, input
			stated.SBASIono = grid
			coefficients.Base.Base.KlobucharAlpha, coefficients.Base.Base.KlobucharBeta = alpha, beta
			want, wantErr := solve(source, stated)
			got, gotErr := solve(source, input)
			if wantErr != nil || gotErr != nil {
				t.Fatalf("with the grid stated %v, without %v", wantErr, gotErr)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("position %v, want %v", got.PositionM, want.PositionM)
			}
			for _, one := range got.IonosphereModels {
				if one.Model != AppliedIonosphereSBASGrid {
					t.Errorf("models %v", got.IonosphereModels)
				}
			}
			own, err := solve(source, coefficients)
			if err != nil || own.PositionM == got.PositionM {
				t.Errorf("stated coefficients give %v, %v", own.PositionM, err)
			}
			sets := source
			sets.Ionosphere = &BroadcastIonosphere{GPS: &KlobucharCoeffs{Alpha: alpha, Beta: beta}}
			bySource, err := solve(sets, input)
			if err != nil || bySource.PositionM == got.PositionM {
				t.Errorf("coefficients of the source give %v, %v", bySource.PositionM, err)
			}
		})
	}
}

// The arithmetic applies to the coefficients of the product too, in the precise solve of a
// fallback as well.
func TestFastNeQuickWithTheCoefficientsOfTheProduct(t *testing.T) {
	sp3, _, _ := loadTestSP3AndNav(t)
	nav, input := usualSolve(t)
	closeAfterTest(t, orbitalResult[*SPPSolutionHandle](t)(SolveSPPV3WithNequickGArithmetic(nav, input, NequickGArithmeticFast)))
	off := input
	off.Base.Base.Ionosphere = false
	options := orbitalResult[FallbackOptions](t)(DefaultFallbackOptions())
	options.NequickGArithmetic, options.BroadcastInputs = NequickGArithmeticFast, &off
	solved := orbitalResource[*SourcedSolution](t)(SolveWithFallbackV2([]*SP3{sp3}, nav, input, &options))
	solution := orbitalResult[SPPSolution](t)(solved.Solution())
	if want := (SystemIonosphere{GNSSSystemGalileo, AppliedIonosphereNeQuickG}); len(solution.IonosphereModels) != 2 || solution.IonosphereModels[1] != want {
		t.Errorf("models %v", solution.IonosphereModels)
	}
}

func TestRatioThresholdOfAPolicy(t *testing.T) {
	strategy := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniqueRTK))
	for _, threshold := range []float64{0, 1, 3} {
		if policy := orbitalResult[EstimationAmbiguityPolicy](t)(SequentialAmbiguityPolicy(threshold)); policy.RatioThreshold != threshold {
			t.Errorf("threshold %g: %+v", threshold, policy)
		}
	}
	for _, threshold := range []float64{0.5, -1, math.NaN()} {
		requireStatusCode(t, "threshold", second(strategy.AmbiguityPolicy(threshold, 4)), StatusInvalidArgument)
		requireStatusCode(t, "sequential threshold", second(SequentialAmbiguityPolicy(threshold)), StatusInvalidArgument)
	}
}

// The epochs of an observation file take the grid of the GEO before the coefficients of
// the navigation product, and carry it in their inputs.
func TestAssembledEpochsTakeTheGridOfTheStore(t *testing.T) {
	_, nav, obs := loadTestSP3AndNav(t)
	options := RINEXSPPOptionsV3{Base: orbitalResult[RINEXSPPOptions](t)(RINEXSPPOptionsInit()).WithGalileoIonosphere(GalileoBroadcast)}
	plain := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsWithSourceV3(obs, nav, &options))
	at := orbitalResult[SPPInputsV3](t)(plain.EpochInputsV3(0)).Base.Base.TRxJ2000S
	seconds := at + 630763200
	week := uint32(seconds / 604800)
	store := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStoreWithOptions(SBASStoreOptions{}))
	for _, band := range []uint64{3, 4, 5, 9} {
		ingestSBASGrid(t, store, week, seconds-float64(week)*604800-1, band)
	}
	source := EphemerisSourceFromSBAS(nav, store, sbasTestGEO, SBASMixedAugmentation)
	source.RINEXBroadcastContext = nav

	assembled := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsWithSourceV3(obs, source, &options))
	input := orbitalResult[SPPInputsV3](t)(assembled.EpochInputsV3(0))
	base := input.Base.Base
	if input.SBASIono == nil || !base.Ionosphere || base.KlobucharAlpha != [4]float64{} || base.KlobucharBeta != [4]float64{} || input.GalileoNeQuickEnabled {
		t.Fatalf("inputs with a grid: %+v", input)
	}
	points := orbitalResult[[]SBASIGPV2](t)(input.SBASIono.IGPs())
	own, present, err := store.IonoGrid(sbasTestGEO)
	if err != nil || !present {
		t.Fatal(present, err)
	}
	closeAfterTest(t, own)
	if want := orbitalResult[[]SBASIGPV2](t)(own.IGPs()); len(points) == 0 || !reflect.DeepEqual(points, want) {
		t.Errorf("%d grid points, want %d", len(points), len(want))
	}
	if v2 := orbitalResult[SPPInputsV2](t)(assembled.EpochInputs(0)); v2.Base.KlobucharAlpha == [4]float64{} {
		t.Error("the V2 inputs have no coefficients")
	}
	requireInvalidArgumentNaming(t, "variance model", input.SBASIono.SetVarianceModel(SBASIonoVarianceDO229), "RINEXSPPInputs")

	solutions := orbitalResource[*RINEXSPPSolutions](t)(SolveSPPFromRINEXObsWithSourceV3(source, obs, &options, false, nil))
	direct := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(solutions.Solution(0)).Solution())
	if len(direct.IonosphereModels) == 0 || direct.IonosphereModels[0].Model != AppliedIonosphereSBASGrid {
		t.Errorf("models %v", direct.IonosphereModels)
	}
	// The grid outlives the inputs that it came from.
	if err := assembled.Close(); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	stated := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input)).Solution())
	if stated.PositionM != direct.PositionM {
		t.Errorf("the inputs give %v, the file %v", stated.PositionM, direct.PositionM)
	}
	// The precise solve of the fallback takes the grid too, unless its inputs have none.
	sp3, _, _ := loadTestSP3AndNav(t)
	overSBAS := source
	overSBAS.RINEXBroadcastContext = nil
	for _, corrected := range []bool{true, false} {
		precise := input
		if !corrected {
			precise.SBASIono = nil
		}
		fallback := orbitalResource[*SourcedSolution](t)(SolveWithFallbackV2([]*SP3{sp3}, overSBAS, precise, &FallbackOptions{BroadcastInputs: &input}))
		solved := orbitalResult[SPPSolution](t)(fallback.Solution())
		if grid := len(solved.IonosphereModels) != 0 && solved.IonosphereModels[0].Model == AppliedIonosphereSBASGrid; grid != corrected {
			t.Errorf("models %v with a grid stated: %v", solved.IonosphereModels, corrected)
		}
	}
	if err := input.SBASIono.Close(); err != nil {
		t.Fatal(err)
	}
	requireClosed(t, second(input.SBASIono.IGPs()))

	// A stated model keeps the coefficients of the product.
	options.Base = options.Base.WithGalileoIonosphere(GalileoNeQuickG)
	kept := orbitalResult[SPPInputsV3](t)(orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsWithSourceV3(obs, source, &options)).EpochInputsV3(0))
	if kept.SBASIono != nil || !kept.GalileoNeQuickEnabled || kept.Base.Base.KlobucharAlpha == [4]float64{} {
		t.Errorf("inputs with a stated model: %+v", kept)
	}
}

func requireClosed(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrClosed) {
		t.Errorf("a closed handle: %v", err)
	}
}

// satellitesAbove gives a source with five satellites above a place, and the inputs of a
// receiver there with a clock of zero.
func satellitesAbove(t *testing.T, system string, latitudeDeg, longitudeDeg float64) (*EphemerisFunctions, SPPInputsV3) {
	t.Helper()
	latitude, longitude := latitudeDeg*math.Pi/180, longitudeDeg*math.Pi/180
	at := orbitalResult[ECEF](t)(Geodetic{LatitudeRad: latitude, LongitudeRad: longitude}.ToECEF())
	receiver := [3]float64{at.X, at.Y, at.Z}
	sinLat, cosLat, sinLon, cosLon := math.Sin(latitude), math.Cos(latitude), math.Sin(longitude), math.Cos(longitude)
	input := orbitalResult[SPPInputsV3](t)(SPPInputsV3Init())
	base := &input.Base.Base
	base.TRxJ2000S, base.TRxSecondOfDayS, base.DayOfYear = 646272000, 43200, 177
	base.Ionosphere, base.Troposphere = true, false
	positions := map[string][3]float64{}
	for i, direction := range [][2]float64{{85, 0}, {50, 10}, {45, 95}, {55, 190}, {40, 275}} {
		up, azimuth := direction[0]*math.Pi/180, direction[1]*math.Pi/180
		east, north, zenith := math.Cos(up)*math.Sin(azimuth), math.Cos(up)*math.Cos(azimuth), math.Sin(up)
		line := [3]float64{
			-sinLon*east - sinLat*cosLon*north + cosLat*cosLon*zenith,
			cosLon*east - sinLat*sinLon*north + cosLat*sinLon*zenith,
			cosLat*north + sinLat*zenith,
		}
		var position [3]float64
		for axis := range position {
			position[axis] = receiver[axis] + 3.7e7*line[axis]
		}
		satellite := system + "0" + string(rune('1'+i))
		positions[satellite] = position
		pseudorange := distanceM(position, receiver) + orbitalResult[float64](t)(SagnacRangeM(ECEF{X: position[0], Y: position[1], Z: position[2]}, at, nil, nil))
		base.Observations = append(base.Observations, SPPObservation{SatelliteID: satellite, PseudorangeM: pseudorange})
	}
	return &EphemerisFunctions{TimeScale: GPST, ClockIncludesRelativity: true, State: func(satellite string, _, _ float64) (EphemerisFunctionState, error) {
		position, found := positions[satellite]
		return EphemerisFunctionState{HasState: found, PositionECEFM: position, HasClock: found}, nil
	}}, input
}

// The sets of QZSS and NavIC are for an area. Inside of it no GPS set is needed.
func TestRegionalSystemsAreSolvedInTheirArea(t *testing.T) {
	set := &KlobucharCoeffs{Alpha: [4]float64{1e-8}, Beta: [4]float64{9e4}}
	for _, c := range []struct {
		name, system        string
		latitude, longitude float64
		sets                BroadcastIonosphere
		model               AppliedIonosphere
	}{
		{"NavIC at Bangalore", "I", 12.97, 77.59, BroadcastIonosphere{NavIC: set}, AppliedIonosphereNavICKlobuchar},
		{"NavIC at Prague", "I", 50.09, 14.42, BroadcastIonosphere{NavIC: set}, 0},
		{"QZSS at Tokyo", "J", 35.68, 139.69, BroadcastIonosphere{QZSSWideArea: set}, AppliedIonosphereQZSSWideAreaKlobuchar},
		{"QZSS at Prague", "J", 50.09, 14.42, BroadcastIonosphere{QZSSWideArea: set}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			functions, input := satellitesAbove(t, c.system, c.latitude, c.longitude)
			source := EphemerisSourceFromFunctions(functions)
			source.Ionosphere = &c.sets
			handle, err := SolveSPPV3(source, input)
			if c.model == 0 {
				if status := requireStatusCode(t, c.name, err, StatusSolve); !strings.Contains(status.Detail, "klobuchar") {
					t.Error(err)
				}
				return
			}
			solution := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(handle, err).Solution())
			place := orbitalResult[Geodetic](t)(ECEF{X: solution.PositionM[0], Y: solution.PositionM[1], Z: solution.PositionM[2]}.ToGeodetic())
			if math.Abs(place.LatitudeRad*180/math.Pi-c.latitude) > 1e-3 || math.Abs(place.LongitudeRad*180/math.Pi-c.longitude) > 1e-3 {
				t.Errorf("solved at %+v", place)
			}
			if len(solution.IonosphereModels) != 1 || solution.IonosphereModels[0].Model != c.model {
				t.Errorf("models %v", solution.IonosphereModels)
			}
		})
	}
}

// The positions of version 4.15.0 come back with the ways that the changelog gives.
func TestPositionsOfTheFormerDefaults(t *testing.T) {
	_, nav, obs := loadTestSP3AndNav(t)
	input := orbitalResult[SPPInputsV3](t)(orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObs(obs, nav, nil)).EpochInputsV3(0))
	base := &input.Base.Base
	base.KlobucharAlpha, base.KlobucharBeta = [4]float64{}, [4]float64{}
	input.Base.BeidouKlobucharEnabled, input.Base.BeidouKlobucharAlpha, input.Base.BeidouKlobucharBeta = false, [4]float64{}, [4]float64{}
	input.GalileoNeQuickEnabled, input.GalileoNeQuick = false, GalileoNeQuickCoeffs{}
	position := func(source EphemerisSource, input SPPInputsV3) [3]float64 {
		t.Helper()
		return orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, input)).Solution()).PositionM
	}
	former := [3]float64{3.5821041308718994e+06, 532589.8115374028, 5.232755448975191e+06}
	if got := position(nav, input); distanceM(got, former) < 0.1 {
		t.Errorf("the defaults give the former position %v", got)
	}
	alpha, beta, err := KlobucharGPS20040101()
	if err != nil {
		t.Fatal(err)
	}
	source := EphemerisSourceFromBroadcast(nav)
	source.Ionosphere = &BroadcastIonosphere{GPS: &KlobucharCoeffs{Alpha: alpha, Beta: beta}}
	if got := position(source, input); distanceM(got, former) > 1e-6 {
		t.Errorf("with the set of 2004 %v, want %v", got, former)
	}
	sets := orbitalResult[IONOCorrections](t)(nav.IonosphereCorrections())
	source.Ionosphere.GPS = &KlobucharCoeffs{Alpha: sets.GPSAlpha, Beta: sets.GPSBeta}
	epochs := orbitalResource[*RINEXSPPSolutions](t)(SolveSPPFromRINEXObsWithSource(source, obs, nil, false, nil))
	if got := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(epochs.Solution(0)).Solution()).PositionM; distanceM(got, former) > 1e-6 {
		t.Errorf("the file with its GPS set %v, want %v", got, former)
	}
	base.Ionosphere, base.Troposphere = false, false
	if got, want := position(nav, input), ([3]float64{3.582111837184627e+06, 532590.5173451889, 5.23276633456845e+06}); distanceM(got, want) > 1e-6 {
		t.Errorf("without corrections %v, want %v", got, want)
	}
}
