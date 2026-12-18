//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func checkOptionalTimeScale(t *testing.T, name string, gotScale TimeScale, gotOK bool, err error, want *uint32) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", name, err)
	}
	if want == nil {
		if gotOK {
			t.Fatalf("%s: ok = true (%v), want false", name, gotScale)
		}
		return
	}
	if !gotOK || uint32(gotScale) != *want {
		t.Fatalf("%s = (%d, %t), want (%d, true)", name, gotScale, gotOK, *want)
	}
}

func checkGNSSAttitude(t *testing.T, value GNSSAttitude, want referenceFields) {
	t.Helper()
	orbitalEqual(t, referenceField[AttitudeMode](t, want, "mode"))(value.Mode, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "yaw_rad")))(value.YawRad, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "nominal_yaw_rad")))(value.NominalYawRad, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "beta_rad")))(value.BetaRad, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "orbit_angle_rad")))(value.OrbitAngleRad, nil)
	checkReferenceVector(t, want, "body_x", value.BodyX)
	checkReferenceVector(t, want, "body_y", value.BodyY)
	checkReferenceVector(t, want, "body_z", value.BodyZ)
	dyb := referenceField[[][]referenceFloat](t, want, "dyb")
	orbitalEqual(t, dyb != nil)(value.HasDYB, nil)
	if value.HasDYB {
		checkReferenceFloats(t, "DYB d", value.DYB.D[:], dyb[0])
		checkReferenceFloats(t, "DYB y", value.DYB.Y[:], dyb[1])
		checkReferenceFloats(t, "DYB b", value.DYB.B[:], dyb[2])
	}
}

func checkOrbitFitReportAgainstCore(t *testing.T, name string, report *OrbitFitReport, want referenceFields) {
	t.Helper()
	fits := orbitalResult[[]OrbitFitSolution](t)(report.Fits())
	expected := referenceField[[]referenceFields](t, want, "fits")
	if len(fits) != len(expected) {
		t.Fatalf("%s: fit count = %d, want %d", name, len(fits), len(expected))
	}
	for i, wantFit := range expected {
		got := fits[i]
		orbitalEqual(t, referenceField[string](t, wantFit, "satellite"))(got.Satellite, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, wantFit, "epoch_tdb_s")))(got.InitialState.EpochTDBSeconds, nil)
		checkReferenceVector(t, wantFit, "position_km", got.InitialState.PositionKm)
		checkReferenceVector(t, wantFit, "velocity_km_s", got.InitialState.VelocityKmPerS)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, wantFit, "seed_rms_3d_m")))(got.SeedRMS3DM, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, wantFit, "fit_rms_3d_m")))(got.FitRMS3DM, nil)
		orbitalEqual(t, referenceField[int](t, wantFit, "iterations"))(got.Iterations, nil)
	}
}

func TestEphemerisQueryAndRINEXReceiveTimeScalesFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "api_45"), "time_scales")
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	sp3Bytes := readPositioningFixture(t, "trimmed.sp3")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(sp3Bytes))
	gloBytes := []byte(strings.Replace(string(sp3Bytes), " GPS ", " GLO ", 1))
	gloSP3 := orbitalResource[*SP3](t)(LoadSP3(gloBytes))
	interpolant := orbitalResource[*PreciseEphemerisInterpolant](t)(BuildPreciseEphemerisInterpolantFromSP3(sp3))
	artifactBytes, _, err := sp3.ArtifactBytes()
	if err != nil {
		t.Fatal(err)
	}
	artifact, _, err := OpenPreciseInterpolantArtifact(artifactBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = artifact.Close() })
	sbas := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStore())
	ssr := orbitalResource[*SSRCorrectionStore](t)(NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter))

	scale, ok, err := nav.QueryTimeScale()
	checkOptionalTimeScale(t, "broadcast query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "broadcast_query"))
	scale, ok, err = nav.RINEXSPPReceiveTimeScale()
	checkOptionalTimeScale(t, "broadcast rinex_spp_receive_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "broadcast_rinex_rx"))

	scale, ok, err = sp3.QueryTimeScale()
	checkOptionalTimeScale(t, "sp3 gps query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "sp3_gps_query"))
	scale, ok, err = sp3.RINEXSPPReceiveTimeScale()
	checkOptionalTimeScale(t, "sp3 gps rinex_spp_receive_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "sp3_gps_rinex_rx"))

	scale, ok, err = gloSP3.QueryTimeScale()
	checkOptionalTimeScale(t, "sp3 glo query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "sp3_glo_query"))
	orbitalEqual(t, GLONASST)(scale, nil)
	scale, ok, err = gloSP3.RINEXSPPReceiveTimeScale()
	checkOptionalTimeScale(t, "sp3 glo rinex_spp_receive_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "sp3_glo_rinex_rx"))
	orbitalEqual(t, GLONASST)(scale, nil)

	scale, ok, err = interpolant.QueryTimeScale()
	checkOptionalTimeScale(t, "interpolant query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "interpolant_query"))
	scale, ok, err = artifact.QueryTimeScale()
	checkOptionalTimeScale(t, "artifact query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "artifact_query"))

	scale, ok, err = sbas.QueryTimeScale(nav, "S35", SBASMixedAugmentation)
	checkOptionalTimeScale(t, "sbas query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "sbas_query"))
	scale, ok, err = ssr.QueryTimeScale(nav, 600, SSRFallbackToBroadcast, false, 0, SSRCorrectionSizeStrict)
	checkOptionalTimeScale(t, "ssr query_time_scale", scale, ok, err, referenceField[*uint32](t, fx, "ssr_query"))

	if _, _, err := (*SP3)(nil).QueryTimeScale(); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SP3 QueryTimeScale = %v, want ErrClosed", err)
	}
	if _, _, err := (*BroadcastEphemeris)(nil).RINEXSPPReceiveTimeScale(); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil BroadcastEphemeris RINEXSPPReceiveTimeScale = %v, want ErrClosed", err)
	}
	if _, _, err := sbas.QueryTimeScale(nav, "S35", SBASSolveMode(99)); err == nil {
		t.Fatal("SBAS QueryTimeScale accepted invalid solve mode")
	}
	if _, _, err := ssr.QueryTimeScale(nav, 600, SSRFallbackToBroadcast, false, 0, SSRCorrectionSizePolicy(99)); err == nil {
		t.Fatal("SSR QueryTimeScale accepted invalid size policy")
	}
}

func TestRINEXSPPUndefinedReceiveTimeFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "api_45"), "undefined_receive_time")
	wantEpochIndex := referenceField[int](t, fx, "epoch_index")
	wantObsScale := referenceField[string](t, fx, "observation_scale")
	wantTargetScale := referenceField[string](t, fx, "target_scale")

	source := string(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"))
	var mutated strings.Builder
	mutated.Grow(len(source))
	changedHeader, changedEpoch := false, false
	for _, line := range strings.Split(source, "\n") {
		switch {
		case strings.Contains(line, "TIME OF FIRST OBS"):
			updated := strings.Replace(line, "GPS", "UTC", 1)
			if updated == line {
				t.Fatal("failed to replace GPS with UTC in TIME OF FIRST OBS")
			}
			mutated.WriteString(updated)
			changedHeader = true
		case !changedEpoch && strings.HasPrefix(line, "> 2020 "):
			mutated.WriteString(strings.Replace(line, "> 2020 ", "> 1959 ", 1))
			changedEpoch = true
		default:
			mutated.WriteString(line)
		}
		mutated.WriteByte('\n')
	}
	if !changedHeader || !changedEpoch {
		t.Fatalf("mutated header=%t epoch=%t", changedHeader, changedEpoch)
	}

	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation([]byte(mutated.String())))
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))

	_, errV1 := SPPInputsFromRINEXObs(obs, nav, nil)
	_, errV2 := SPPInputsFromRINEXObsV2(obs, nav, nil)
	_, errSolveV1 := SolveSPPFromRINEXObs(nav, obs, nil, false, nil)
	_, errSolveV2 := SolveSPPFromRINEXObsV2(nav, obs, nil, false, nil)

	for name, err := range map[string]error{
		"SPPInputsFromRINEXObs":   errV1,
		"SPPInputsFromRINEXObsV2": errV2,
		"SolveSPPFromRINEXObs":    errSolveV1,
		"SolveSPPFromRINEXObsV2":  errSolveV2,
	} {
		var status *StatusError
		var engine *RINEXSPPError
		if !errors.As(err, &status) || status.Code != StatusInvalidArgument ||
			!errors.As(err, &engine) || engine.Kind != "undefined_receive_time" || engine.CaptureError != nil {
			t.Fatalf("%s: error = %v, status = %+v, engine = %+v", name, err, status, engine)
		}
		var fields struct {
			EpochIndex       int    `json:"epoch_index"`
			ObservationScale string `json:"observation_scale"`
			TargetScale      string `json:"target_scale"`
		}
		if err := engine.UnmarshalFields(&fields); err != nil {
			t.Fatalf("%s: unmarshal fields: %v", name, err)
		}
		if fields.EpochIndex != wantEpochIndex || fields.ObservationScale != wantObsScale || fields.TargetScale != wantTargetScale {
			t.Fatalf("%s: fields = %+v, want {%d %s %s}", name, fields, wantEpochIndex, wantObsScale, wantTargetScale)
		}
	}
}

func TestGNSSAttitudeBatchAndProviderFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "api_45"), "attitude_batch")
	turnOrbit := orbitalResource[*EcksteinHechlerPropagator](t)(EcksteinHechlerPropagatorFromMeanElements(0,
		CircularElements{AKm: 26560, IRad: 0.409, MeanLatitudeArgumentRad: 4.9}, ZonalHarmonicsEarth()))
	secondOrbit := orbitalResource[*EcksteinHechlerPropagator](t)(EcksteinHechlerPropagatorFromMeanElements(0,
		CircularElements{AKm: 26560, IRad: 0.96, RaanRad: 0.5, MeanLatitudeArgumentRad: 1.2}, ZonalHarmonicsEarth()))
	trajectory := orbitalResource[*OrbitAttitudeTrajectory](t)(OrbitAttitudeTrajectoryFromEcksteinHechler(turnOrbit))
	secondTrajectory := orbitalResource[*OrbitAttitudeTrajectory](t)(OrbitAttitudeTrajectoryFromEcksteinHechler(secondOrbit))
	gps := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawForBlock(GNSSBlockGPSIIR, 0))

	epochRefs := referenceField[[]referenceFloat](t, fx, "epochs")
	epochs := make([]float64, len(epochRefs))
	for i, value := range epochRefs {
		epochs[i] = float64(value)
	}

	batch := orbitalResult[[]GNSSAttitude](t)(GNSSAttitudeBatch(gps, trajectory, epochs))
	wantBatch := referenceField[[]referenceFields](t, fx, "batch")
	if len(batch) != len(wantBatch) {
		t.Fatalf("GNSSAttitudeBatch len = %d, want %d", len(batch), len(wantBatch))
	}
	for i := range wantBatch {
		checkGNSSAttitude(t, batch[i], wantBatch[i])
	}

	batchGeo := orbitalResult[[]GNSSAttitudeEvaluation](t)(GNSSAttitudeBatchWithTurnTiming(gps, trajectory, epochs, TurnTimingGeometric))
	wantGeo := referenceField[[]referenceFields](t, fx, "batch_geometric")
	for i := range wantGeo {
		checkAttitudeEvaluation(t, batchGeo[i], wantGeo[i])
	}

	batchSingle := orbitalResult[[]GNSSAttitudeEvaluation](t)(GNSSAttitudeBatchWithTurnTiming(gps, trajectory, epochs, TurnTimingOrekitSingleEpoch))
	wantSingle := referenceField[[]referenceFields](t, fx, "batch_orekit_single")
	for i := range wantSingle {
		checkAttitudeEvaluation(t, batchSingle[i], wantSingle[i])
	}

	provider := orbitalResource[*GNSSAttitudeProvider](t)(NewGNSSAttitudeProvider(gps))
	copiedLaw := orbitalResource[*GNSSAttitudeLaw](t)(provider.Law())
	orbitalEqual(t, true)(gps.Equal(copiedLaw))

	wantProvAtt := referenceField[[]referenceFields](t, fx, "provider_attitude")
	for i, epoch := range epochs {
		checkGNSSAttitude(t, orbitalResult[GNSSAttitude](t)(provider.Attitude(trajectory, epoch)), wantProvAtt[i])
	}
	wantProvEval := referenceField[[]referenceFields](t, fx, "provider_evaluation")
	for i, epoch := range epochs {
		checkAttitudeEvaluation(t, orbitalResult[GNSSAttitudeEvaluation](t)(provider.Evaluation(trajectory, epoch)), wantProvEval[i])
	}
	if err := provider.ClearCache(); err != nil {
		t.Fatal(err)
	}
	checkGNSSAttitude(t, orbitalResult[GNSSAttitude](t)(provider.Attitude(secondTrajectory, 0)),
		referenceField[referenceFields](t, fx, "provider_after_clear_cache"))

	batchProvider := orbitalResource[*GNSSAttitudeProvider](t)(NewGNSSAttitudeProvider(gps))
	provAttBatch := orbitalResult[[]GNSSAttitude](t)(batchProvider.AttitudeBatch(trajectory, epochs))
	wantProvAttBatch := referenceField[[]referenceFields](t, fx, "provider_attitude_batch")
	for i := range wantProvAttBatch {
		checkGNSSAttitude(t, provAttBatch[i], wantProvAttBatch[i])
	}
	provEvalBatch := orbitalResult[[]GNSSAttitudeEvaluation](t)(batchProvider.EvaluationBatch(trajectory, epochs))
	wantProvEvalBatch := referenceField[[]referenceFields](t, fx, "provider_evaluation_batch")
	for i := range wantProvEvalBatch {
		checkAttitudeEvaluation(t, provEvalBatch[i], wantProvEvalBatch[i])
	}

	orekitProvider := orbitalResource[*OrekitGNSSAttitudeProvider](t)(NewOrekitGNSSAttitudeProvider(gps))
	orekitBatch := orbitalResult[[]GNSSAttitudeEvaluation](t)(orekitProvider.AttitudeBatch(trajectory, epochs))
	wantOrekitBatch := referenceField[[]referenceFields](t, fx, "orekit_batch")
	for i := range wantOrekitBatch {
		checkAttitudeEvaluation(t, orekitBatch[i], wantOrekitBatch[i])
	}

	// Empty batch succeeds for a valid law and still validates an invalid law.
	empty := orbitalResult[[]GNSSAttitude](t)(GNSSAttitudeBatch(gps, trajectory, nil))
	orbitalEqual(t, 0)(len(empty), nil)
	badLaw := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawGalileoIOVYawRate(0))
	_, err := GNSSAttitudeBatch(badLaw, trajectory, nil)
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "invalid_parameter",
		`{"field":"yaw_rate_rad_s","value":{"bits_hex":"0000000000000000","decimal":"0"}}`)
	_, err = GNSSAttitudeBatchWithTurnTiming(gps, trajectory, []float64{0}, TurnTiming(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_gnss_attitude_batch_with_turn_timing: invalid turn timing 99")
	_, err = provider.AttitudeBatch(trajectory, []float64{0, math.NaN()})
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "non_finite", `{"field":"t_s"}`)

	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Law(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed provider Law = %v, want ErrClosed", err)
	}
	if err := provider.ClearCache(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed provider ClearCache = %v, want ErrClosed", err)
	}
}

func TestOrbitFitOptionsV2AndEstimatorsFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "api_45"), "orbit_fit_v2")

	orbitalEqual(t, OrbitFitEstimator(referenceField[uint32](t, fx, "default_estimator")))(DefaultOrbitFitEstimator(), nil)
	orbitalEqual(t, TrustRegionSolve(referenceField[uint32](t, fx, "default_trust_region_solve")))(DefaultTrustRegionSolve(), nil)

	checkOpts := func(name string, got OrbitFitOptionsV2, want referenceFields) {
		t.Helper()
		orbitalEqual(t, OrbitFitEstimator(referenceField[uint32](t, want, "estimator")))(got.Estimator, nil)
		orbitalEqual(t, TrustRegionSolve(referenceField[uint32](t, want, "linear_solve")))(got.LinearSolve, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "abs_tol")))(got.Base.AbsTol, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "rel_tol")))(got.Base.RelTol, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "solver_gtol")))(got.Base.SolverGTol, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "solver_ftol")))(got.Base.SolverFTol, nil)
		orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "solver_xtol")))(got.Base.SolverXTol, nil)
		orbitalEqual(t, referenceField[int](t, want, "solver_max_nfev"))(got.Base.SolverMaxNFEV, nil)
		orbitalEqual(t, referenceField[int](t, want, "min_ledger_samples"))(got.Base.MinLedgerSamples, nil)
		orbitalEqual(t, referenceField[bool](t, want, "has_explicit_method"))(got.HasExplicitMethod, nil)
		orbitalEqual(t, IntegrationMethod(referenceField[uint32](t, want, "explicit_method")))(got.ExplicitMethod, nil)
	}

	optsDefault := orbitalResult[OrbitFitOptionsV2](t)(OrbitFitOptionsV2Defaults())
	checkOpts("default", optsDefault, referenceField[referenceFields](t, fx, "options_default"))
	optsTRLU := orbitalResult[OrbitFitOptionsV2](t)(OrbitFitOptionsV2TrustRegion(TrustRegionSolveNalgebraLU))
	checkOpts("trust_region_lu", optsTRLU, referenceField[referenceFields](t, fx, "options_trust_region_lu"))
	optsTRGauss := orbitalResult[OrbitFitOptionsV2](t)(OrbitFitOptionsV2TrustRegion(TrustRegionSolveOwnedGaussianFirstTie))
	checkOpts("trust_region_gaussian", optsTRGauss, referenceField[referenceFields](t, fx, "options_trust_region_gaussian"))

	// Equality ignores ExplicitMethod when HasExplicitMethod is false.
	altDefault := optsDefault
	altDefault.ExplicitMethod = IntegrationMethodRungeKutta4
	orbitalEqual(t, true)(optsDefault.Equal(altDefault), nil)
	altDefault.HasExplicitMethod = true
	orbitalEqual(t, false)(optsDefault.Equal(altDefault), nil)
	orbitalEqual(t, false)(optsTRLU.Equal(optsTRGauss), nil)

	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	samples := orbitalResult[[]PreciseEphemerisSample](t)(sp3.PreciseSamples())

	optsNQR := optsDefault
	optsNQR.Estimator = OrbitFitEstimatorNormalizedQR

	checkOrbitFitReportAgainstCore(t, "sp3_g08_normalized_qr",
		orbitalResource[*OrbitFitReport](t)(FitSP3PreciseOrbitV2(sp3, "G08", &optsNQR, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_g08_normalized_qr"))
	checkOrbitFitReportAgainstCore(t, "sp3_g08_trust_region_lu",
		orbitalResource[*OrbitFitReport](t)(FitSP3PreciseOrbitV2(sp3, "G08", &optsTRLU, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_g08_trust_region_lu"))
	checkOrbitFitReportAgainstCore(t, "sp3_g08_trust_region_gaussian",
		orbitalResource[*OrbitFitReport](t)(FitSP3PreciseOrbitV2(sp3, "G08", &optsTRGauss, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_g08_trust_region_gaussian"))
	checkOrbitFitReportAgainstCore(t, "sp3_ecef_g08_normalized_qr",
		orbitalResource[*OrbitFitReport](t)(FitSP3ECEFPreciseOrbitV2(sp3, "G08", &optsNQR, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_ecef_g08_normalized_qr"))
	checkOrbitFitReportAgainstCore(t, "sp3_ecef_g08_trust_region_lu",
		orbitalResource[*OrbitFitReport](t)(FitSP3ECEFPreciseOrbitV2(sp3, "G08", &optsTRLU, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_ecef_g08_trust_region_lu"))
	checkOrbitFitReportAgainstCore(t, "sp3_ecef_selected_normalized_qr",
		orbitalResource[*OrbitFitReport](t)(FitSP3ECEFPreciseOrbitsV2(sp3, []string{"G08", "G10"}, &optsNQR, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_ecef_selected_normalized_qr"))
	checkOrbitFitReportAgainstCore(t, "sp3_ecef_all_normalized_qr",
		orbitalResource[*OrbitFitReport](t)(FitAllSP3ECEFPreciseOrbitsV2(sp3, &optsNQR, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "sp3_ecef_all_normalized_qr"))
	checkOrbitFitReportAgainstCore(t, "samples_g08_trust_region_gaussian",
		orbitalResource[*OrbitFitReport](t)(FitPreciseEphemerisSamplesV2(samples, "G08", &optsTRGauss, PropagationEnvironment{})),
		referenceField[referenceFields](t, fx, "samples_g08_trust_region_gaussian"))

	// Validation of invalid estimator and linear solver codes.
	if _, err := OrbitFitOptionsV2TrustRegion(TrustRegionSolve(99)); err == nil {
		t.Fatal("OrbitFitOptionsV2TrustRegion accepted invalid solver")
	}
	badOpts := optsDefault
	badOpts.Estimator = OrbitFitEstimator(99)
	if _, err := FitSP3PreciseOrbitV2(sp3, "G08", &badOpts, PropagationEnvironment{}); err == nil {
		t.Fatal("FitSP3PreciseOrbitV2 accepted invalid estimator")
	}
}

func TestSplitEpochVelocityQueriesFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "api_45"), "split_epoch_velocity")

	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	interpolant := orbitalResource[*PreciseEphemerisInterpolant](t)(BuildPreciseEphemerisInterpolantFromSP3(sp3))
	sampleValues := orbitalResult[[]PreciseEphemerisSample](t)(sp3.PreciseSamples())
	samples := orbitalResource[*PreciseEphemerisSamples](t)(BuildPreciseEphemerisSamples(sampleValues))
	artifactBytes, _, err := sp3.ArtifactBytes()
	if err != nil {
		t.Fatal(err)
	}
	artifact, _, err := OpenPreciseInterpolantArtifact(artifactBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = artifact.Close() })
	sbas := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStore())
	ssr := orbitalResource[*SSRCorrectionStore](t)(NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter))

	navBase := orbitalResource[*ExactEpochQuery](t)(ExactEpochQueryFromBinaryJ2000Seconds(646329599))
	navTx := orbitalResource[*ExactEpochQuery](t)(navBase.CheckedAddBinarySeconds(0.925123456))
	const navSelS = 646329600.0
	navRx := orbitalResource[*ExactEpochQuery](t)(ExactEpochQueryFromBinaryJ2000Seconds(navSelS))
	iode := referenceField[uint8](t, fx, "broadcast_iode")

	vel := orbitalResult[[3]float64](t)
	checkReferenceVector(t, fx, "broadcast_selected", vel(nav.VelocitySelectedAtEpochQuery(navTx, "G01", navSelS)))
	checkReferenceVector(t, fx, "broadcast_record_no_iode", vel(nav.RecordVelocityAtEpochQueries(navTx, navRx, "G01", nil)))
	checkReferenceVector(t, fx, "broadcast_record_with_iode", vel(nav.RecordVelocityAtEpochQueries(navTx, navRx, "G01", &iode)))

	sp3BaseS := float64(referenceField[referenceFloat](t, fx, "sp3_base_s"))
	sp3Base := orbitalResource[*ExactEpochQuery](t)(ExactEpochQueryFromBinaryJ2000Seconds(sp3BaseS))
	sp3Tx := orbitalResource[*ExactEpochQuery](t)(sp3Base.CheckedAddBinarySeconds(0.37525))

	checkReferenceVector(t, fx, "sp3_selected", vel(sp3.VelocitySelectedAtEpochQuery(sp3Tx, "G08", sp3BaseS)))
	checkReferenceVector(t, fx, "interpolant_selected", vel(interpolant.VelocitySelectedAtEpochQuery(sp3Tx, "G08", sp3BaseS)))
	checkReferenceVector(t, fx, "samples_selected", vel(samples.VelocitySelectedAtEpochQuery(sp3Tx, "G08", sp3BaseS)))
	checkReferenceVector(t, fx, "artifact_selected", vel(artifact.VelocitySelectedAtEpochQuery(sp3Tx, "G08", sp3BaseS)))

	checkReferenceVector(t, fx, "sbas_selected", vel(sbas.VelocitySelectedAtEpochQuery(nav, "S35", SBASMixedAugmentation, "G01", navTx, navSelS)))

	ssrVel, _, err := ssr.VelocitySelectedAtEpochQuery(nav, "G01", navTx, navSelS, 600, SSRFallbackToBroadcast, false, 0, SSRCorrectionSizeStrict)
	if err != nil {
		t.Fatal(err)
	}
	checkReferenceVector(t, fx, "ssr_selected", ssrVel)

	if _, err := (*SP3)(nil).VelocitySelectedAtEpochQuery(sp3Tx, "G08", sp3BaseS); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SP3 VelocitySelectedAtEpochQuery = %v, want ErrClosed", err)
	}
	if _, err := nav.RecordVelocityAtEpochQueries(navTx, nil, "G01", nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil selectionEpoch RecordVelocityAtEpochQueries = %v, want ErrClosed", err)
	}
}
