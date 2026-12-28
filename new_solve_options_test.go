//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func pppFloatPosition(t *testing.T) func(*PPPFloatSolution, error) [3]float64 {
	return func(solution *PPPFloatSolution, err error) [3]float64 {
		t.Helper()
		return orbitalResult[[3]float64](t)(orbitalResource[*PPPFloatSolution](t)(solution, err).Position())
	}
}

// TestPPPSolvesTakeResidualIonosphereAndTables checks that the solves with an
// automatic start estimate the residual ionosphere and apply correction tables
// as the solves with a stated start do.
func TestPPPSolvesTakeTables(t *testing.T) {
	sp3, config, fixed, auto := pppFixture(t)
	start := config
	start.InitialState = PPPFloatState{}
	position := pppFloatPosition(t)
	source := EphemerisSourceFromSP3(sp3)

	options := PPPCorrectionsOptions{SolidEarthTide: true}
	tables := orbitalResource[*PPPCorrectionLookup](t)(BuildPPPLookup(sp3, config.Epochs, config.InitialState.PositionM, options))
	tide := orbitalResult[[]PPPEpochVectorCorrection](t)(tables.Tide())
	if len(tide) != 1 {
		t.Fatalf("tide rows %+v", tide)
	}
	plain := position(SolvePPPAutoInitFloat(sp3, start, auto))
	corrected, stated := start, config
	corrected.CorrectionLookup, stated.CorrectionLookup = tables, tables
	want := position(SolvePPPFloat(sp3, stated))
	for name, got := range map[string][3]float64{
		"SP3":    position(SolvePPPAutoInitFloat(sp3, corrected, auto)),
		"source": position(SolvePPPAutoInitFloatWithSource(source, corrected, auto)),
	} {
		for axis := range got {
			if math.Abs(got[axis]-want[axis]) > 1e-4 {
				t.Errorf("%s with tables: %v, stated start %v", name, got, want)
			}
		}
		if moved := math.Hypot(got[0]-plain[0], got[2]-plain[2]); moved < 1e-3 {
			t.Errorf("%s: the tables move the position by %g m", name, moved)
		}
	}
	other := orbitalResource[*PPPCorrectionLookup](t)(DefaultPPPCorrectionLookup())
	fixed.CorrectionLookup = other
	_, err := SolvePPPAutoInitFixed(sp3, corrected, fixed, auto)
	requireInvalidArgumentNaming(t, "two sets of tables", err, "CorrectionLookup")
}

func TestPPPStartHasLimits(t *testing.T) {
	sp3, config, _, auto := pppFixture(t)
	config.InitialState = PPPFloatState{}
	if full := pppAutoInitOptionsDefaults.complete(PPPAutoInitOptions{}); auto.FollowPPPTroposphere || auto.HasFollowPPPTroposphere || !full.FollowPPPTroposphere {
		t.Fatalf("default start %+v, completed %+v", auto, full)
	}
	both := auto
	both.SPPTroposphere = true
	orbitalResource[*PPPFloatSolution](t)(SolvePPPAutoInitFloat(sp3, config, both))
	both.HasFollowPPPTroposphere = true
	orbitalResource[*PPPFloatSolution](t)(SolvePPPAutoInitFloat(sp3, config, both))
	both.FollowPPPTroposphere = true
	_, err := SolvePPPAutoInitFloat(sp3, config, both)
	requireInvalidArgumentNaming(t, "two tropospheres of the start", err, "FollowPPPTroposphere")
	auto.Policy = SPPSolvePolicy{Validation: SolutionValidationOptions{HasMaxPDOP: true, MaxPDOP: 0.01}}
	_, err = SolvePPPAutoInitFloat(sp3, config, auto)
	requireStatusCode(t, "seed with a PDOP above the limit", err, StatusSolve)
	auto.Policy = SPPSolvePolicy{CoarseSearchSeeds: 16}
	orbitalResource[*PPPFloatSolution](t)(SolvePPPAutoInitFloat(sp3, config, auto))
}

func TestExtrapolationIsStated(t *testing.T) {
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	epochs := orbitalResult[[]float64](t)(sp3.Epochs())
	inside, outside := epochs[len(epochs)-1], epochs[len(epochs)-1]+300
	receiver := ECEF{X: 4484137.56, Y: 550578.02, Z: 4487569.62}
	samples := orbitalResource[*PreciseEphemerisSamples](t)(BuildPreciseEphemerisSamples(orbitalResult[[]PreciseEphemerisSample](t)(sp3.PreciseSamples())))
	interpolant := orbitalResource[*PreciseEphemerisInterpolant](t)(BuildPreciseEphemerisInterpolantFromSP3(sp3))
	encoded, _, err := sp3.ArtifactBytes()
	if err != nil {
		t.Fatal(err)
	}
	artifact, _, err := OpenPreciseInterpolantArtifact(encoded)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, artifact)
	for name, product := range map[string]struct {
		source EphemerisSourceRef
		state  func(bool) error
	}{
		"SP3":         {EphemerisSourceFromSP3(sp3), sp3.SetExtrapolation},
		"interpolant": {EphemerisSourceFromPreciseInterpolant(interpolant), interpolant.SetExtrapolation},
		"artifact":    {EphemerisSourceFromPreciseArtifact(artifact), artifact.SetExtrapolation},
	} {
		orbitalEqual(t, false)(EphemerisExtrapolatesAtJ2000S(product.source, "G08", inside))
		orbitalEqual(t, true)(EphemerisExtrapolatesAtJ2000S(product.source, "G08", outside))
		predict := func(at float64) error {
			rows, err := product.source.PredictObservablesBatch([]PredictRequest{{SatelliteID: "G08", ReceiverECEF: receiver, TRxJ2000S: at}}, nil)
			if err != nil {
				return err
			}
			if !rows[0].OK {
				return fmt.Errorf("%+v", rows[0].Error)
			}
			return nil
		}
		if err := predict(inside); err != nil {
			t.Errorf("%s inside the records: %v", name, err)
		}
		if err := predict(outside); err == nil {
			t.Errorf("%s: a prediction outside the records without a statement", name)
		}
		if err := errors.Join(product.state(true), predict(outside)); err != nil {
			t.Errorf("%s with extrapolation: %v", name, err)
		}
		if err := errors.Join(product.state(true), predict(inside+2000)); err == nil {
			t.Errorf("%s: a prediction 2000 s outside the records", name)
		}
		if err := product.state(false); err != nil {
			t.Fatal(err)
		}
		if err := predict(outside); err == nil {
			t.Errorf("%s: extrapolation stays on", name)
		}
	}
	ranges := func() bool {
		_, err := samples.PredictRanges([]PredictRequest{{SatelliteID: "G08", ReceiverECEF: receiver, TRxJ2000S: outside}}, nil)
		return err == nil
	}
	if ranges() {
		t.Error("samples: a range outside the records without a statement")
	}
	if err := samples.SetExtrapolation(true); err != nil || !ranges() {
		t.Errorf("samples with extrapolation: range %t, %v", ranges(), err)
	}
	var closed *SP3
	if err := closed.SetExtrapolation(true); !errors.Is(err, ErrClosed) {
		t.Errorf("closed SP3: %v", err)
	}
}

func TestCoarseGeoidIsTheOldGrid(t *testing.T) {
	lat, lon := 47*math.Pi/180, 8*math.Pi/180
	coarse := orbitalResult[float64](t)(CoarseGeoidUndulation(lat, lon))
	fine := orbitalResult[float64](t)(GeoidUndulation(lat, lon))
	// EGM96 has 48 m near Zurich.
	if math.Abs(fine-48) > 2 || math.Abs(coarse-fine) < 1 {
		t.Errorf("one-degree grid %g m, 30-degree grid %g m", fine, coarse)
	}
	if rows := orbitalResult[[]float64](t)(CoarseGeoidUndulationsRad([]GeoidPointRad{{LatitudeRad: lat, LongitudeRad: lon}})); len(rows) != 1 || rows[0] != coarse {
		t.Errorf("in radians %v, want %g", rows, coarse)
	}
	degrees := orbitalResult[[]float64](t)(CoarseGeoidUndulationsDeg([]GeoidPointDeg{{LatitudeDeg: 47, LongitudeDeg: 8}}))
	if len(degrees) != 1 || math.Abs(degrees[0]-coarse) > 1e-9 {
		t.Errorf("in degrees %v, want %g", degrees, coarse)
	}
	if _, err := CoarseGeoidUndulation(math.NaN(), 0); err == nil {
		t.Error("a latitude that is not a number was accepted")
	}
}

// TestSBASDefaultsFollowTheGrid stores one band of grid points and asks for
// the defaults before and after.
func TestSBASDefaultsFollowTheGrid(t *testing.T) {
	store := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStore())
	epoch := GNSSWeekTow{System: GPST, Week: 2400, TOWSeconds: 10}
	at := 2400*604800 + 10 - 630763200.0
	usable := func(want bool) {
		t.Helper()
		orbitalEqual(t, want)(store.HasUsableIonosphereGrid("S20", at))
		config := orbitalResult[SPPConfig](t)(store.DefaultSPPConfig("S20", at))
		// The corrections are on with a grid of the GEO and without.
		if !config.Ionosphere || !config.Troposphere || config.TRxJ2000S != at {
			t.Errorf("defaults %+v", config)
		}
	}
	usable(false)
	mask := []sbasTestBitField{{4, 1}, {4, 0}, {2, 1}}
	for i := range 201 {
		mask = append(mask, sbasTestBitField{1, uint64(map[bool]int{true: 1}[i < 15])})
	}
	delays := []sbasTestBitField{{4, 0}, {4, 0}}
	for range 15 {
		delays = append(delays, sbasTestBitField{9, 20}, sbasTestBitField{4, 5})
	}
	delays = append(delays, sbasTestBitField{2, 1})
	for _, message := range [][]byte{encodeSBAS226ForTest(18, mask...), encodeSBAS226ForTest(26, delays...)} {
		block := orbitalResource[*SBASBlock](t)(DecodeSBASBlock(message, SBASWireBody226))
		if err := store.Ingest(block, "S20", epoch); err != nil {
			t.Fatal(err)
		}
	}
	usable(true)
	at += 7200
	usable(false)
}

func TestNoLimitsAcceptAnyFix(t *testing.T) {
	_, nav := statedOptionsSources(t)
	config := broadcastEpoch(t, nav)
	for i := range config.Observations {
		config.Observations[i].PseudorangeM += float64(i%3) * 3e5
	}
	if _, err := SolveBroadcast(nav, config); err == nil {
		t.Fatal("the default limits accept residuals of 100 km")
	}
	none := orbitalResult[SolutionValidationOptions](t)(SolutionValidationOptionsNone())
	config.Validation = &none
	orbitalResult[SPPSolution](t)(SolveBroadcast(nav, config))

	sp3, ppp, _, _ := pppFixture(t)
	epoch := ppp.Epochs[0]
	config = SPPConfig{TRxJ2000S: epoch.TRxJ2000S, TRxSecondOfDayS: 43200, DayOfYear: 176}
	for _, row := range epoch.Observations {
		config.Observations = append(config.Observations, SPPObservation{SatelliteID: row.SatelliteID, PseudorangeM: row.CodeM})
	}
	exact := orbitalResult[SPPSolution](t)(SolveSPP(sp3, config))
	if rows := len(config.Observations); len(exact.Weights) != rows || len(exact.PseudorangeVariancesM2) != rows {
		t.Errorf("weights %v, variances %v, want %d of each", exact.Weights, exact.PseudorangeVariancesM2, rows)
	}
	for i := range config.Observations {
		config.Observations[i].PseudorangeM += float64(i%3) * 3e5
	}
	if _, err := SolveSPP(sp3, config); err == nil {
		t.Error("SP3: the default limits accept residuals of 100 km")
	}
	config.Validation = &none
	orbitalResult[SPPSolution](t)(SolveSPP(sp3, config))
}

func TestGGADefaultsNeedTimeAndPosition(t *testing.T) {
	options := DefaultNMEAGGAOptions()
	if !math.IsNaN(options.Position.LatitudeRad) || !math.IsNaN(options.UTCSecondsOfDay) {
		t.Fatalf("defaults %+v", options)
	}
	if _, err := WriteNMEAGGA(options); err == nil {
		t.Error("a sentence without a position was written")
	}
}

func TestShortArcsAreLeftOut(t *testing.T) {
	epochs, config := syntheticRTKArcInput(t)
	last := len(epochs) - 1
	// A sixth satellite: an epoch keeps five, also with short arcs.
	const wavelength = 0.190293672798365
	for i := range epochs {
		for _, rows := range []*[]RTKArcObservation{&epochs[i].Base, &epochs[i].Rover} {
			for _, row := range *rows {
				if row.SatelliteID == "G05" {
					row.SatelliteID, row.AmbiguityID = "G07", "G07"
					*rows = append(*rows, row)
				}
			}
		}
		for _, row := range epochs[i].SatellitePositions {
			if row.SatelliteID == "G05" {
				row.SatelliteID = "G07"
				epochs[i].SatellitePositions = append(epochs[i].SatellitePositions, row)
			}
		}
	}
	config.Wavelengths = append(config.Wavelengths, RTKFloatMapEntry{ID: "G07", Value: wavelength})
	config.Offsets = append(config.Offsets, RTKFloatMapEntry{ID: "G07"})
	for _, rows := range []*[]RTKArcObservation{&epochs[last].Base, &epochs[last].Rover} {
		for i := range *rows {
			if (*rows)[i].SatelliteID == "G06" {
				(*rows)[i].AmbiguityID = "G06#2"
			}
		}
	}
	config.Wavelengths = append(config.Wavelengths, RTKFloatMapEntry{ID: "G06#2", Value: wavelength})
	config.Offsets = append(config.Offsets, RTKFloatMapEntry{ID: "G06#2"})
	used := func(least int) int {
		config.MinAmbiguityEpochs = least
		solution := orbitalResource[*RTKArcSolution](t)(SolveRTKArc(epochs, config))
		return orbitalResult[RTKArcEpochMetadata](t)(solution.EpochMetadata(last)).UsedSatelliteCount
	}
	if usual, two, every := used(0), used(2), used(1); usual != 5 || two != usual || every != 6 {
		t.Errorf("satellites of the last epoch: default %d, two epochs %d, one epoch %d", usual, two, every)
	}
	config.MinAmbiguityEpochs = -1
	if _, err := SolveRTKArc(epochs, config); err == nil {
		t.Error("a negative number of epochs was accepted")
	}
}

func TestReferenceStationTakesACodePolicy(t *testing.T) {
	sp3, reference, rover := rinexRTKFixture(t)
	config := orbitalResult[StaticReferenceStationRinexConfig](t)(DefaultStaticReferenceStationRinexConfig())
	config.ReferencePositionM = [3]float64{3582105.291, 532589.7313, 5232754.8054}
	config.CodePolicy = &SPPSolvePolicy{Validation: SolutionValidationOptions{HasMaxPDOP: true, MaxPDOP: 0.01}}
	config.HasEnableCarrierRTK, config.EnableCarrierRTK = true, false
	if solution, err := SolveStaticReferenceStationRINEX(sp3, reference, rover, config); err == nil {
		_ = solution.Close()
		t.Error("a PDOP limit of 0.01 accepted the code solution")
	}
	config.CodePolicy.Validation.MaxPDOP = 1000
	orbitalResource[*StaticReferenceStationSolution](t)(SolveStaticReferenceStationRINEX(sp3, reference, rover, config))
	config.HasEnableCarrierRTK, config.EnableCarrierRTK, config.HasEnableCodeDGNSS, config.EnableCodeDGNSS = true, true, true, false
	_, err := SolveStaticReferenceStationRINEX(sp3, reference, rover, config)
	requireInvalidArgumentNaming(t, "a code policy without the code solve", err, "CodePolicy")
}

func TestContinuityToleranceFollowsTheOrbit(t *testing.T) {
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "GAP_G01_20201760000_15M.sp3")))
	policy := orbitalResult[SP3ContinuityPolicy](t)(DefaultSP3ContinuityPolicy(SP3OrbitClassMEOGNSS))
	report := func(policy SP3ContinuityPolicy) string {
		t.Helper()
		return string(orbitalResult[[]byte](t)(sp3.ContinuityReportJSON(policy)))
	}
	usual := report(policy)
	if zero := report(SP3ContinuityPolicy{SpeedBoundKind: policy.SpeedBoundKind, OrbitClass: policy.OrbitClass}); zero != usual {
		t.Errorf("without a tolerance %s, default %s", zero, usual)
	}
	defaults := orbitalResult[SP3OrbitResidualTolerance](t)(DefaultSP3OrbitResidualTolerance())
	if defaults.BaseM <= 0 || defaults.BoundFactor <= 0 || defaults.MaximumM <= defaults.BaseM || !defaults.BuiltInLimits {
		t.Fatalf("orbit tolerance %+v", defaults)
	}
	policy.OrbitTolerance = &defaults
	if stated := report(policy); stated != usual {
		t.Errorf("stated defaults %s, default %s", stated, usual)
	}
	tight := defaults
	tight.HasBaseM, tight.BaseM, tight.HasBoundFactor, tight.BoundFactor, tight.MaximumM = true, 1e-9, true, 0, 1e-9
	policy.OrbitTolerance = &tight
	if stated := report(policy); stated == usual {
		t.Error("a tolerance of a nanometre changes nothing")
	}
	policy.HasResidualToleranceM, policy.ResidualToleranceM = true, 1
	_, err := sp3.ContinuityReportJSON(policy)
	requireInvalidArgumentNaming(t, "two tolerances", err, "OrbitTolerance")
}

// TestERPWithoutCelestialPoleOffsets reads a file that has no dX and dY.
func TestERPWithoutCelestialPoleOffsets(t *testing.T) {
	data, err := os.ReadFile("testdata/igs_erp/jpl10007.erp")
	if err != nil {
		t.Fatal(err)
	}
	erp := orbitalResource[*IGSERP](t)(ParseIGSERP(data))
	const epoch = (51247.0 - 51544.5) * 86400
	for name, provider := range map[string]func() (*IERS2010EarthOrientationProvider, error){
		"default": func() (*IERS2010EarthOrientationProvider, error) { return erp.ToIERS2010Provider(true) },
		"kept missing": func() (*IERS2010EarthOrientationProvider, error) {
			return erp.ToIERS2010ProviderWithPolicy(true, EOPMissingFieldKeep)
		},
	} {
		if _, err := orbitalResource[*IERS2010EarthOrientationProvider](t)(provider()).OrientationAtTDBSeconds(epoch); err == nil {
			t.Errorf("%s: an orientation without dX and dY", name)
		}
	}
	zero := orbitalResource[*IERS2010EarthOrientationProvider](t)(erp.ToIERS2010ProviderWithPolicy(true, EOPMissingFieldZero))
	if _, err := zero.OrientationAtTDBSeconds(epoch); err != nil {
		t.Errorf("read as zero: %v", err)
	}
	if _, err := erp.ToIERS2010ProviderWithPolicy(true, EOPMissingFieldPolicy(9)); err == nil {
		t.Error("an unknown policy was accepted")
	}
}

func TestStaticSolveTakesTheRobustChoiceFromItsOptions(t *testing.T) {
	_, nav := statedOptionsSources(t)
	config := broadcastEpoch(t, nav)
	robust := SPPInputsV2{Base: config, RobustEnabled: true}
	_, _, err := SolveStaticPositionBroadcast(nav, []StaticPositionEpoch{{Inputs: robust}}, nil)
	requireInvalidArgumentNaming(t, "robust weights of one epoch", err, "robust")
}

func TestConicalShadowHasNoMoon(t *testing.T) {
	conical := nativeRadiationShadowOptions(RadiationShadowOptions{ShadowFunction: ShadowFunctionConical})
	if conical.MoonEclipseEnabled {
		t.Error("a conical Earth shadow turns the eclipse by the Moon on")
	}
	if !nativeRadiationShadowOptions(RadiationShadowOptions{}).MoonEclipseEnabled {
		t.Error("the default leaves the eclipse by the Moon off")
	}
}

func TestEcksteinHechlerDefaultIsThePublishedTheory(t *testing.T) {
	epoch, gravity := 646315200.25, DefaultZonalHarmonics()
	mean := CircularElements{AKm: 7200, Ex: .001, Ey: .002, IRad: .5, RaanRad: .25, MeanLatitudeArgumentRad: .125}
	at := func(options ...EcksteinHechlerTerms) CartesianState {
		if len(options) == 0 {
			return orbitalResult[CartesianState](t)(orbitalResource[*EcksteinHechlerPropagator](t)(EcksteinHechlerPropagatorFromMeanElements(epoch, mean, gravity)).Propagate(epoch + 600))
		}
		return orbitalResult[CartesianState](t)(orbitalResource[*EcksteinHechlerPropagator](t)(EcksteinHechlerPropagatorFromMeanElementsWithTerms(epoch, mean, gravity, options[0])).Propagate(epoch + 600))
	}
	usual, published, orekit := at(), at(EcksteinHechlerTermsPublished), at(EcksteinHechlerTermsOrekit)
	if !reflect.DeepEqual(usual, published) || reflect.DeepEqual(usual, orekit) {
		t.Errorf("default %+v, published %+v, Orekit %+v", usual, published, orekit)
	}
}

func TestRetryableProductStatus(t *testing.T) {
	for status, want := range map[int]bool{200: false, 404: false, 429: true, 500: true, 503: true} {
		if got := anotherAttemptMayHelp(&HTTPStatusError{Status: status}); got != want {
			t.Errorf("status %d: retried %t, want %t", status, got, want)
		}
	}
}

func TestUnreadIntegratorFieldsAreInvalidArguments(t *testing.T) {
	sp3, _ := statedOptionsSources(t)
	state := CartesianState{PositionKm: [3]float64{6528.137, 0, 0}, VelocityKmPerS: [3]float64{0, 7.814, 0}}
	propagation := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	propagation.PositionKm, propagation.VelocityKmPerS = state.PositionKm, state.VelocityKmPerS
	propagation.Integrator, propagation.RelTol = PropagationIntegratorRK4, 1e-6
	_, err := PropagateState(propagation, []float64{60})
	requireInvalidArgumentNaming(t, "PropagateState", err, "rel_tol")
	_, err = PropagateCovariance(propagation, Covariance6{}, []float64{60}, CovarianceInertial, CovarianceInertial, ProcessNoise{})
	requireInvalidArgumentNaming(t, "PropagateCovariance", err, "rel_tol")

	decay := orbitalResult[DecayConfig](t)(DefaultDecayConfig())
	decay.Integrator, decay.MaxStepS = PropagationIntegratorRK4, 17
	_, err = EstimateDecay(state, decay)
	requireInvalidArgumentNaming(t, "EstimateDecay", err, "max_step_s")

	fit := OrbitFitOptionsV2{ExplicitMethod: IntegrationMethodDormandPrince853}
	fit.Base.InitialStepS = 17
	_, err = FitSP3PreciseOrbitV2(sp3, "G08", &fit, PropagationEnvironment{})
	requireInvalidArgumentNaming(t, "FitSP3PreciseOrbitV2", err, "initial_step_s")
}

func TestLinearSolverOfTheNormalizedQRFit(t *testing.T) {
	sp3, _ := statedOptionsSources(t)
	fit := func(options OrbitFitOptionsV2) error {
		options.Estimator = OrbitFitEstimatorNormalizedQR
		report, err := FitSP3PreciseOrbitV2(sp3, "G08", &options, PropagationEnvironment{})
		if err == nil {
			closeAfterTest(t, report)
		}
		return err
	}
	for name, options := range map[string]OrbitFitOptionsV2{
		"no solver": {}, "default solver": {HasLinearSolve: true, LinearSolve: DefaultTrustRegionSolve()},
	} {
		if err := fit(options); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	requireInvalidArgumentNaming(t, "a solver that no step uses", fit(OrbitFitOptionsV2{LinearSolve: TrustRegionSolveNalgebraLU}), "LinearSolve")
}

// recordedMergeOptions states a precedence scope that a mean does not use.
func recordedMergeOptions(t *testing.T) SP3MergeOptions {
	t.Helper()
	options := orbitalResult[SP3MergeOptions](t)(NewSP3MergeOptions())
	options.Combine, options.PrecedenceScope = SP3MergeCombineMean, SP3MergePrecedenceSatelliteArc
	return options
}

func mergeStableID(t *testing.T, options SP3MergeOptions) string {
	t.Helper()
	resolved := orbitalResult[ProductIdentity](t)(ResolveProductIdentity(gfzUltraRequest()))
	resolved.HasFormatVersion, resolved.FormatVersion = true, "c"
	identity := orbitalResource[*SP3MergeInputIdentity](t)(BuildSP3MergeInputIdentity([]SP3ArtifactIdentity{{
		RequestedIdentity: resolved, ResolvedIdentity: resolved,
		Distribution: DistributionSourceInMemory, OfficialFilename: resolved.OfficialFilename,
		ProductSHA256: strings.Repeat("a", 64), ProductByteLength: 1000,
		ArchiveSHA256: strings.Repeat("b", 64), ArchiveByteLength: 1000,
	}}, &options))
	return string(orbitalResult[[]byte](t)(identity.StableID()))
}

func TestMergeIdentityRecordedWithAnUnusedPrecedenceScope(t *testing.T) {
	options := recordedMergeOptions(t)
	// The identity that 4.7.0 formed.
	const recorded = "sidereon-sp3-merge-input-v1:6cf02aa675b75649b1365bec7e1a92646f4b52a539d0a0895369c38b6efc9394"
	if got := mergeStableID(t, options); got != recorded {
		t.Errorf("identity %q, 4.7.0 recorded %q", got, recorded)
	}
	cell := options
	cell.PrecedenceScope = SP3MergePrecedenceCell
	const recordedCell = "sidereon-sp3-merge-input-v1:ba23e57d8f2a948e03d21885563463203ade997d89055de1ca9fbb8bb93e578d"
	if got := mergeStableID(t, cell); got != recordedCell {
		t.Errorf("identity %q, 4.7.0 recorded %q", got, recordedCell)
	}

	sp3, _ := statedOptionsSources(t)
	_, _, err := MergeSP3([]*SP3{sp3, sp3}, &options)
	requireInvalidArgumentNaming(t, "a merge with that scope", err, "PrecedenceScope")
}

// movingPPPArc returns observations of 90 minutes, simulated from precise orbits
// with a receiver clock of 25 m and a residual ionosphere of each satellite, and
// that ionosphere.
func movingPPPArc(t *testing.T) (*SP3, PPPFloatConfig, map[string]float64) {
	t.Helper()
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3")))
	receiver := [3]float64{3582105.291, 532589.7313, 5232754.8054}
	_, config, _, _ := pppFixture(t)
	config.InitialState, config.Epochs = PPPFloatState{}, nil
	delays := map[string]float64{}
	for step := 2; step <= 20; step++ {
		at := 646315200 + 300*float64(step)
		epoch := PPPEpoch{Civil: CivilDateTime{Year: 2020, Month: 6, Day: 25, Hour: step / 12, Minute: step % 12 * 5}, JDWhole: 2459025.5, JDFraction: 300 * float64(step) / 86400, TRxJ2000S: at}
		for number := 1; number <= 32; number++ {
			satellite := fmt.Sprintf("G%02d", number)
			rows, err := EphemerisSourceFromSP3(sp3).PredictObservablesBatch([]PredictRequest{{
				SatelliteID: satellite, ReceiverECEF: ECEF{X: receiver[0], Y: receiver[1], Z: receiver[2]}, TRxJ2000S: at,
			}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !rows[0].OK || rows[0].Observables.ElevationDeg < 15 || !rows[0].Observables.HasSatelliteClock {
				continue
			}
			delay := 0.02 * float64(number%5)
			delays[satellite] = delay
			rangeM := rows[0].Observables.GeometricRangeM - 299792458*rows[0].Observables.SatelliteClockS + 25
			epoch.Observations = append(epoch.Observations, PPPObservation{
				SatelliteID: satellite, AmbiguityID: satellite, CodeM: rangeM + delay, PhaseM: rangeM - delay + float64(number),
				Frequency1Hz: 1575420000, Frequency2Hz: 1227600000,
			})
		}
		config.Epochs = append(config.Epochs, epoch)
	}
	return sp3, config, delays
}

func TestResidualIonosphereStatesSumToZero(t *testing.T) {
	sp3, config, delays := movingPPPArc(t)
	mean := 0.0
	for _, delay := range delays {
		mean += delay / float64(len(delays))
	}
	auto := orbitalResult[PPPAutoInitOptions](t)(DefaultPPPAutoInitOptions())
	plain := pppFloatPosition(t)(SolvePPPAutoInitFloat(sp3, config, auto))
	config.EstimateResidualIonosphere = true
	truth := [3]float64{3582105.291, 532589.7313, 5232754.8054}

	check := func(name string, solution *PPPFloatSolution, err error) *PPPFloatSolution {
		t.Helper()
		solution = orbitalResource[*PPPFloatSolution](t)(solution, err)
		position := orbitalResult[[3]float64](t)(solution.Position())
		for axis := range position {
			if math.Abs(position[axis]-truth[axis]) > 1e-3 || math.Abs(plain[axis]-truth[axis]) > 1e-1 {
				t.Errorf("%s: position %v, without states %v, want %v", name, position, plain, truth)
				break
			}
		}
		for _, clock := range orbitalResult[[]float64](t)(solution.EpochClocksM()) {
			if math.Abs(clock-25-mean) > 1e-3 {
				t.Errorf("%s: clock %.6f m, want %.6f", name, clock, 25+mean)
				break
			}
		}
		states, sum := orbitalResult[[]PPPResidualIonosphere](t)(solution.ResidualIonosphere()), 0.0
		if len(states) != len(delays) {
			t.Errorf("%s: %d states, want %d", name, len(states), len(delays))
		}
		for _, state := range states {
			sum += state.ValueM
			if want := delays[state.AmbiguityID] - mean; math.Abs(state.ValueM-want) > 1e-3 {
				t.Errorf("%s: state of %s %.6f m, want %.6f", name, state.AmbiguityID, state.ValueM, want)
			}
		}
		if math.Abs(sum) > 1e-6 {
			t.Errorf("%s: the states sum to %g m", name, sum)
		}
		return solution
	}

	found, err := SolvePPPAutoInitFloat(sp3, config, auto)
	solution := check("its own start", found, err)
	found, err = SolvePPPAutoInitFloatWithSource(EphemerisSourceFromSP3(sp3), config, auto)
	check("its own start from a source", found, err)
	for name, start := range map[string]struct{ position, clock float64 }{
		"at the receiver": {}, "a clock of 1 mm": {0.001, 0.001}, "100 m away": {100, 100}, "a clock of 8 km": {0, 8000},
	} {
		guess := auto
		guess.HasInitialGuess = true
		guess.InitialGuessPosition, guess.InitialGuessClockM = truth, start.clock
		guess.InitialGuessPosition[0] += start.position
		found, err = SolvePPPAutoInitFloat(sp3, config, guess)
		check(name, found, err)

		stated := config
		stated.InitialState = PPPFloatState{PositionM: guess.InitialGuessPosition, ClocksM: make([]float64, len(config.Epochs))}
		for i := range stated.InitialState.ClocksM {
			stated.InitialState.ClocksM[i] = start.clock
		}
		for satellite := range delays {
			stated.InitialState.AmbiguitiesM = append(stated.InitialState.AmbiguitiesM, PPPFloatMapEntry{ID: satellite})
		}
		found, err = SolvePPPFloat(sp3, stated)
		check("stated state, "+name, found, err)
	}

	_, _, fixed, _ := pppFixture(t)
	fixed.Epochs, fixed.Ambiguity.WavelengthsM, fixed.Ambiguity.OffsetsM = config.Epochs, nil, nil
	for satellite := range delays {
		fixed.Ambiguity.WavelengthsM = append(fixed.Ambiguity.WavelengthsM, PPPFloatMapEntry{ID: satellite, Value: 0.107})
		fixed.Ambiguity.OffsetsM = append(fixed.Ambiguity.OffsetsM, PPPFloatMapEntry{ID: satellite})
	}
	_, err = SolvePPPFixed(sp3, solution, fixed)
	requireInvalidArgumentNaming(t, "a float solution with states", err, "residual_ionosphere_m")
	_, err = SolvePPPAutoInitFixed(sp3, config, fixed, auto)
	requireInvalidArgumentNaming(t, "a float configuration with states", err, "residual_ionosphere")
	fixed.EstimateResidualIonosphere = true
	_, err = SolvePPPFixed(sp3, solution, fixed)
	requireInvalidArgumentNaming(t, "states in a fixed solve", err, "estimate_residual_ionosphere")
	config.EstimateResidualIonosphere = false
	_, err = SolvePPPAutoInitFixed(sp3, config, fixed, auto)
	requireInvalidArgumentNaming(t, "states in a fixed solve that starts itself", err, "estimate_residual_ionosphere")
}

func TestPPPSolvesHaveOneStatusForOneError(t *testing.T) {
	sp3, config, fixed, auto := pppFixture(t)
	solution := orbitalResource[*PPPFloatSolution](t)(SolvePPPFloat(sp3, config))
	source := EphemerisSourceFromSP3(sp3)
	type inputs struct {
		epochs  []PPPEpoch
		weights PPPMeasurementWeights
		auto    PPPAutoInitOptions
	}
	check := func(name string, change func(*inputs), stated, started StatusCode) {
		t.Helper()
		epochs := append([]PPPEpoch(nil), config.Epochs...)
		epochs[0].Observations = append([]PPPObservation(nil), epochs[0].Observations...)
		input := inputs{epochs, config.Weights, auto}
		change(&input)
		float, fixed := config, fixed
		float.Epochs, float.Weights = input.epochs, input.weights
		fixed.Epochs, fixed.Weights = input.epochs, input.weights
		if len(input.epochs) == 0 {
			float.InitialState.ClocksM = nil
		}
		if stated != StatusOK {
			_, err := SolvePPPFloat(sp3, float)
			requireStatusCode(t, name+", float", err, stated)
			_, err = SolvePPPFixed(sp3, solution, fixed)
			requireStatusCode(t, name+", fixed", err, stated)
			if len(input.epochs) == 1 {
				_, err = SolvePPPFloatEpoch(sp3, float)
				requireStatusCode(t, name+", float epoch", err, stated)
			}
		}
		start := float
		start.InitialState = PPPFloatState{}
		_, err := SolvePPPAutoInitFloat(sp3, start, input.auto)
		requireStatusCode(t, name+", float that starts itself", err, started)
		_, err = SolvePPPAutoInitFloatWithSource(source, start, input.auto)
		requireStatusCode(t, name+", float from a source", err, started)
		_, err = SolvePPPAutoInitFixed(sp3, start, fixed, input.auto)
		requireStatusCode(t, name+", fixed that starts itself", err, started)
		_, err = SolvePPPAutoInitFixedWithSource(source, start, fixed, input.auto)
		requireStatusCode(t, name+", fixed from a source", err, started)
	}
	const refused = StatusInvalidArgument
	check("no epochs", func(v *inputs) { v.epochs = nil }, refused, refused)
	check("code", func(v *inputs) { v.epochs[0].Observations[0].CodeM = math.NaN() }, refused, refused)
	check("receive time", func(v *inputs) { v.epochs[0].TRxJ2000S = math.NaN() }, refused, refused)
	check("weight", func(v *inputs) { v.weights.Code = -1 }, refused, refused)
	check("start", func(v *inputs) { v.auto.SPPInitialGuess[0] = math.NaN() }, StatusOK, refused)
	check("weather of the start", func(v *inputs) {
		v.auto.SPPTroposphere = true
		v.auto.SPPPressureHPA, v.auto.SPPTemperatureK, v.auto.SPPRelativeHumidity = 1013.25, -5, 0.5
	}, StatusOK, refused)
	check("three satellites", func(v *inputs) { v.epochs[0].Observations = v.epochs[0].Observations[:3] }, StatusOK, StatusSolve)

	start := config
	start.InitialState = PPPFloatState{}
	for name, change := range map[string]func(*PPPFixedConfig){
		"wavelength": func(v *PPPFixedConfig) { v.Ambiguity.WavelengthsM = v.Ambiguity.WavelengthsM[1:] },
		"offset":     func(v *PPPFixedConfig) { v.Ambiguity.OffsetsM = v.Ambiguity.OffsetsM[1:] },
	} {
		missing := fixed
		change(&missing)
		_, err := SolvePPPFixed(sp3, solution, missing)
		requireStatusCode(t, "no "+name, err, refused)
		_, err = SolvePPPAutoInitFixed(sp3, start, missing, auto)
		requireStatusCode(t, "no "+name+", fixed that starts itself", err, refused)
		_, err = SolvePPPAutoInitFixedWithSource(source, start, missing, auto)
		requireStatusCode(t, "no "+name+", fixed from a source", err, refused)
	}
}

// No source that a PPP solve takes here reads UT1; the correction tables do.
func TestPPPCorrectionTablesOutsideTheUT1Table(t *testing.T) {
	sp3, config, _, _ := pppFixture(t)
	epoch := config.Epochs[0]
	epoch.Civil = CivilDateTime{Year: 2040, Month: 1, Day: 1, Hour: 12}
	epoch.TRxJ2000S = 14610 * 86400
	_, err := BuildPPPLookup(sp3, []PPPEpoch{epoch}, config.InitialState.PositionM, PPPCorrectionsOptions{SolidEarthTide: true})
	requireStatusCode(t, "tables in 2040", err, StatusUT1OutsideCoverage)
}

func TestUnstatedWeatherOfTheTroposphereFunctions(t *testing.T) {
	sea := Met{PressureHPa: 1013.25, TemperatureK: 288.15, RelativeHumidity: 0.5}
	orbitalEqual(t, sea)(DefaultMet())
	station := Geodetic{LatitudeRad: 0.8, HeightM: 1500}
	stated := orbitalResult[ZenithDelay](t)(TropoZenithDelay(station, sea))
	orbitalEqual(t, stated)(TropoZenithDelay(station, Met{}))
	if input := orbitalResult[SPPInputsV3](t)(SPPInputsV3Init()).Base.Base; input.PressureHPA != 0 || input.TemperatureK != 0 || input.RelativeHumidity != 0 {
		t.Errorf("solve inputs state weather: %+v", input)
	}
	if input := orbitalResult[PPPTroposphereOptions](t)(DefaultPPPTroposphereOptions()); input.PressureHPA != 0 || input.TemperatureK != 0 || input.RelativeHumidity != 0 {
		t.Errorf("PPP options state weather: %+v", input)
	}
}
