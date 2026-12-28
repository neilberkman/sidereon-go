//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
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
