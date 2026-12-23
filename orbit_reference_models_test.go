//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestBrouwerLyddaneOrekitTermsFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "analytic_gravity_scoring"), "bl_orekit")
	mean := AnalyticKeplerianElements{AKm: 7000, E: .03, IRad: .7, ArgPerigeeRad: .2, RaanRad: .3, MeanAnomalyRad: .4}
	gravity := ZonalHarmonicsEarth()
	convert := DefaultMeanConversionOptionsBrouwerLyddane()
	propagator := orbitalResource[*BrouwerLyddanePropagator](t)(BrouwerLyddanePropagatorFromMeanElementsWithOrekitTerms(0, mean, gravity, 1e-17))
	checkKep := func(key string, value AnalyticKeplerianElements) {
		t.Helper()
		checkReferenceFloats(t, key, []float64{value.AKm, value.E, value.IRad, value.ArgPerigeeRad, value.RaanRad, value.MeanAnomalyRad},
			referenceField[[]referenceFloat](t, fx, key))
	}
	var initial CartesianState
	for _, probe := range []struct {
		epoch float64
		key   string
	}{{0, "s0"}, {600, "s600"}} {
		state := orbitalResult[CartesianState](t)(propagator.Propagate(probe.epoch))
		want := referenceField[[][]referenceFloat](t, fx, probe.key)
		checkReferenceFloats(t, probe.key+" position", state.PositionKm[:], want[0])
		checkReferenceFloats(t, probe.key+" velocity", state.VelocityKmPerS[:], want[1])
		if probe.epoch == 0 {
			initial = CartesianState{PositionKm: toVector(want[0]), VelocityKmPerS: toVector(want[1])}
		}
	}
	recovered := orbitalResource[*BrouwerLyddanePropagator](t)(NewBrouwerLyddanePropagatorWithOrekitTerms(initial, gravity, 1e-17, convert))
	checkKep("from_state_mean", orbitalResult[AnalyticKeplerianElements](t)(recovered.MeanElements()))
	state := AnalyticCartesian{PositionKm: initial.PositionKm, VelocityKmS: initial.VelocityKmPerS}
	converted := orbitalResult[MeanElements[AnalyticKeplerianElements]](t)(BrouwerLyddaneMeanElementsWithOrekitTerms(state, gravity, convert))
	orbitalEqual(t, referenceField[uint32](t, fx, "mean_iterations"))(converted.Iterations, nil)
	checkKep("mean_elements", converted.Elements)
	checkKep("osc_elements", orbitalResult[AnalyticKeplerianElements](t)(BrouwerLyddaneOsculatingElementsWithOrekitTerms(mean, gravity)))

	convert.MaxIterations = 1
	_, err := BrouwerLyddaneMeanElementsWithOrekitTerms(state, gravity, convert)
	requireOrbitalError[*AnalyticPropagationError](t, err, StatusInvalidArgument, "mean_elements_not_converged",
		`{"theory":"Brouwer-Lyddane","iterations":1}`)
	mean.E = 1
	_, err = BrouwerLyddaneOsculatingElementsWithOrekitTerms(mean, gravity)
	requireOrbitalError[*AnalyticPropagationError](t, err, StatusInvalidArgument, "not_elliptic", `{"field":"mean elements"}`)
}

func toVector(values []referenceFloat) [3]float64 {
	return [3]float64{float64(values[0]), float64(values[1]), float64(values[2])}
}

func TestBodyFixedGravityPerturbationFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "analytic_gravity_scoring"), "gravity_si")
	field := orbitalResource[*ICGEMGravityField](t)(ParseICGEMGravityField(`begin_of_head ================================================
product_type               gravity_field
modelname                  TEST_SI
earth_gravity_constant     3.9860044150e+14
radius                     6.3781363000e+06
max_degree                 2
errors                     no
norm                       fully_normalized
tide_system                tide_free
end_of_head ==================================================
gfc 0 0 1.0 0.0
gfc 1 0 0.0 0.0
gfc 1 1 0.0 0.0
gfc 2 0 -4.84165371736e-04 0.0
gfc 2 1 0.0 0.0
gfc 2 2 2.43914352398e-06 -1.40016683654e-06
`))
	gravity := orbitalResource[*SphericalHarmonicGravity](t)(field.Gravity(2, 2))
	potential, acceleration, err := gravity.BodyFixedPerturbationAtSI([3]float64{6800000, 1200000, 2100000}, 0)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, "potential")))(potential, err)
	checkReferenceVector(t, fx, "acceleration", acceleration)
	_, _, err = gravity.BodyFixedPerturbationAtSI([3]float64{}, 0)
	requireOrbitalFamily(t, err, StatusSolve, EngineErrorFamilyPropagation, "numerical_failure",
		`{"message":"zero position magnitude","reason":"zero position magnitude"}`)

	if err := gravity.Close(); err != nil {
		t.Fatal(err)
	}
	_, _, err = gravity.BodyFixedPerturbationAtSI([3]float64{6800000, 1200000, 2100000}, 0)
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("closed gravity: %v", err)
	}
}

func TestHermiteAndEarthOrientationScoringFixture(t *testing.T) {
	fx := readReferenceFields(t, "analytic_gravity_scoring")
	checkReferenceVector(t, fx, "tnw", orbitalResult[[3]float64](t)(TNWComponents(
		[3]float64{1.5, -2.25, .75}, [3]float64{15000000, 20000000, 5000000}, [3]float64{-2200, 1900, 2400})))
	reference := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, orbitReferenceSP3)))
	epochs := orbitalResult[[]float64](t)(reference.Epochs())
	samples := make([]TrajectorySample, len(epochs))
	for i, epoch := range epochs {
		state := orbitalResult[SP3State](t)(reference.State("G01", i))
		p := state.PositionM
		samples[i] = TrajectorySample{Satellite: "G01", Epoch: orbitalClockEpoch(GPST, uint64(epoch)),
			PositionECEFM: [3]float64{p[0] + 1, p[1] - .5, p[2] + .25},
			ClockS:        OptionalOrbitScalar{Present: state.HasClock, Value: state.ClockS}}
	}
	origin := orbitalResult[float64](t)(CivilToJ2000Seconds(CivilDateTime{Year: 2026, Month: 4, Day: 30, Hour: 9, Minute: 45}))
	source := orbitalResource[*OrbitTrajectory](t)(NewOrbitTrajectory("IGc20", orbitalClockEpoch(GPST, uint64(origin)), samples))
	provider := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider([]IERS2010EopSample{
		{MJDUTC: 61159, XpArcsec: .13, YpArcsec: .32, Ut1MinusUTCS: .085, LodS: .001, DxArcsec: .00012, DyArcsec: -.00021},
		{MJDUTC: 61161, XpArcsec: .14, YpArcsec: .33, Ut1MinusUTCS: .083, LodS: .002, DxArcsec: .00015, DyArcsec: -.00024},
	}))
	satellites := []string{"G01"}
	options := DefaultOrbitScoreOptions([]float64{-1, 9000})
	inertial := orbitalResource[*OrbitScoreReport](t)(ScoreOrbitWithEarthOrientation(source, reference, satellites, options, provider))
	defaultReport := orbitalResource[*OrbitScoreReport](t)(ScoreOrbit(source, reference, satellites, options))
	checkScoringBin(t, inertial, referenceField[referenceFields](t, fx, "hermite_inertial_bin"))
	checkScoringBin(t, defaultReport, referenceField[referenceFields](t, fx, "default_inertial_bin"))
	short := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider([]IERS2010EopSample{{MJDUTC: 59024}, {MJDUTC: 59025}}))
	_, err := ScoreOrbitWithEarthOrientation(source, reference, satellites, options, short)
	requireOrbitalError[*OrbitScoreError](t, err, StatusInvalidArgument, "earth_orientation",
		`{"cause":{"kind":"ut1_outside_coverage","fields":{"reason":"after_coverage"}}}`)
	_, err = ScoreOrbitWithHermiteReference(source, reference, satellites, options)
	requireOrbitalError[*OrbitScoreError](t, err, StatusInvalidArgument, "invalid_input",
		`{"field":"orientation_at","reason":"required for an inertial frame"}`)

	options.Triad = TriadVelocityEarthFixed
	hermite := orbitalResource[*OrbitScoreReport](t)(ScoreOrbitWithHermiteReference(source, reference, satellites, options))
	checkScoringBin(t, hermite, referenceField[referenceFields](t, fx, "hermite_ef_bin"))
	finiteDifference := orbitalResource[*OrbitScoreReport](t)(ScoreOrbitWithEarthOrientation(source, reference, satellites, options, short))
	checkScoringBin(t, finiteDifference, referenceField[referenceFields](t, fx, "finite_difference_ef_bin"))

	_, err = TNWComponents([3]float64{}, [3]float64{1, 0, 0}, [3]float64{2, 0, 0})
	requireOrbitalError[*OrbitScoreError](t, err, StatusInvalidArgument, "invalid_input",
		`{"field":"position_m","reason":"zero, or parallel to the velocity"}`)
}

func checkScoringBin(t *testing.T, report *OrbitScoreReport, fx referenceFields) {
	t.Helper()
	bins := orbitalResult[[]HorizonBinStats](t)(report.SatelliteBins(0))
	if len(bins) != 1 {
		t.Fatalf("bins = %+v", bins)
	}
	for key, statistic := range map[string]ErrorStats{"radial_rms": bins[0].Radial, "transverse_rms": bins[0].Transverse, "normal_rms": bins[0].Normal, "rms_3d": bins[0].Orbit3d} {
		if _, ok := fx[key]; ok {
			orbitalEqual(t, true)(statistic.Present, nil)
			orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, key)))(statistic.RMSM, nil)
		}
	}
}

func TestFormalOrbitParameterFitFixture(t *testing.T) {
	fx := readReferenceFields(t, "fits_and_reduced_orbit")
	options := DefaultOrbitParameterFitOptions()
	options.ForceModel = PropagationForceModelTwoBody
	qr := DefaultNormalizedQROptions()
	orbitalEqual(t, 0.001)(qr.PositionScaleM, nil)
	orbitalEqual(t, OptionalOrbitScalar{})(qr.PositionToleranceM, nil)
	orbitalEqual(t, 1e-11)(qr.QRThreshold, nil)
	orbitalEqual(t, 1e-14)(qr.CovarianceThreshold, nil)
	orbitalEqual(t, uint64(80))(qr.MaxEvaluations, nil)
	orbitalEqual(t, 0)(len(qr.ForceParameterScales), nil)
	orbitalEqual(t, "normalized_qr")(options.Estimator.Kind(), nil)
	orbitalEqual(t, "column_scaled")(OrbitParameterEstimatorColumnScaled().Kind(), nil)
	orbitalEqual(t, true)(options.Estimator.Equal(DefaultOrbitParameterEstimator()))
	orbitalEqual(t, true)(options.Estimator.Equal(OrbitParameterEstimatorNormalizedQR(nil)))
	orbitalEqual(t, false)(options.Estimator.Equal(OrbitParameterEstimatorColumnScaled()))
	orbitalEqual(t, true)(qr.Equal(DefaultNormalizedQROptions()))
	qr.PositionToleranceM = OptionalOrbitScalar{Present: true, Value: 1e-6}
	orbitalEqual(t, false)(qr.Equal(DefaultNormalizedQROptions()))
	qr.ForceParameterScales = map[string]float64{"empirical.along.constant": 2e-8}
	settings := OrbitParameterEstimatorNormalizedQR(&qr)
	copied, present := settings.NormalizedQROptions()
	orbitalEqual(t, true)(present, nil)
	orbitalEqual(t, 2e-8)(copied.ForceParameterScales["empirical.along.constant"], nil)
	qr.ForceParameterScales["empirical.along.constant"] = 3e-8
	orbitalEqual(t, false)(settings.Equal(OrbitParameterEstimatorNormalizedQR(&qr)))
	copied.ForceParameterScales["empirical.along.constant"] = 4e-8
	copied, _ = settings.NormalizedQROptions()
	orbitalEqual(t, 2e-8)(copied.ForceParameterScales["empirical.along.constant"], nil)
	_, present = OrbitParameterEstimatorColumnScaled().NormalizedQROptions()
	orbitalEqual(t, false)(present, nil)
	qr.ForceParameterScales = nil
	options.Estimator = OrbitParameterEstimatorNormalizedQR(&qr)

	var samples []InertialPositionSample
	for i, row := range referenceField[[][]referenceFloat](t, fx, "inertial_samples") {
		samples = append(samples, InertialPositionSample{Epoch: orbitalClockEpoch(TDB, uint64(i)*120), PositionGCRFM: toVector(row)})
	}
	makeFit := orbitalResource[*FormalOrbitParameterFit](t)
	fit := makeFit(FitInertialOrbitParametersWithFormalCovariance(samples, "G01", nil, options))
	validity := makeFit(FitInertialOrbitParametersWithFormalCovarianceAndValidity(samples, "G01", nil, options, false))
	orbitalEqual(t, true)(fit.Equal(validity))
	inertial := referenceField[referenceFields](t, fx, "inertial_formal")
	evaluations := requireFitEvaluations(t, fit, inertial)
	normalized := orbitalResource[*OrbitParameterFit](t)(fit.Fit())
	summary := orbitalResult[OrbitParameterFitSummary](t)(normalized.Summary())
	orbitalEqual(t, summary.Iterations+1)(evaluations.Value, nil)
	covariance := checkFormalCovariance(t, fit, inertial)
	for key, matrix := range map[string][]float64{"matrix": covariance.Matrix, "correlation": covariance.Correlation} {
		want := referenceField[[][]referenceFloat](t, inertial, key)
		for i, row := range want {
			checkReferenceFloats(t, key, matrix[i*len(row):(i+1)*len(row)], row)
		}
	}
	snapshot := orbitalResult[*FormalOrbitParameterCovariance](t)(validity.FormalCovariance())
	orbitalEqual(t, true)(covariance.Equal(*snapshot), nil)
	snapshot.Matrix[0] = 0
	orbitalEqual(t, false)(covariance.Equal(*snapshot), nil)
	orbitalEqual(t, referenceOptionalScalar(t, inertial, "corr_x_vx"))(fit.Correlation("x_km", "vx_km_s"))
	orbitalEqual(t, OptionalOrbitScalar{})(fit.Sigma("missing"))
	orbitalEqual(t, OptionalOrbitScalar{})(fit.Correlation("x_km", "missing"))

	zero := makeFit(FitInertialOrbitParametersWithFormalCovariance(samples[:2], "G01", nil, options))
	zeroDOF := referenceField[referenceFields](t, fx, "zero_dof")
	checkFormalCovariance(t, zero, zeroDOF)
	requireFitEvaluations(t, zero, zeroDOF)
	orbitalEqual(t, false)(fit.Equal(zero))
	scaled := orbitalResource[*OrbitParameterFit](t)(zero.Fit())
	if err := zero.Close(); err != nil {
		t.Fatal(err)
	}
	orbitalEqual(t, OrbitParameterCovariance{})(scaled.Covariance())
	_, err := zero.Sigma("x_km")
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("closed fit: %v", err)
	}
	if _, err := zero.Evaluations(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed fit evaluations: %v", err)
	}

	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, orbitReferenceSP3)))
	orientation := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider([]IERS2010EopSample{{MJDUTC: 61159}, {MJDUTC: 61161}}))
	options.Estimator = DefaultOrbitParameterEstimator()
	sp3Fit := makeFit(FitSP3ECEFOrbitParametersWithFormalCovariance(sp3, orientation, "G01", nil, options))
	sp3Validity := makeFit(FitSP3ECEFOrbitParametersWithFormalCovarianceAndValidity(sp3, orientation, "G01", nil, options, false))
	orbitalEqual(t, true)(sp3Fit.Equal(sp3Validity))
	wantSP3 := referenceField[referenceFields](t, fx, "sp3_formal")
	checkFormalCovariance(t, sp3Fit, wantSP3)
	requireFitEvaluations(t, sp3Fit, wantSP3)
	orbitalEqual(t, referenceOptionalScalar(t, wantSP3, "corr_x_y"))(sp3Fit.Correlation("x_km", "y_km"))

	_, err = FitInertialOrbitParametersWithFormalCovariance(nil, "G01", nil, options)
	requireOrbitalError[*OrbitParameterFitError](t, err, StatusInvalidArgument, "fit",
		`{"cause":{"kind":"too_few_samples","fields":{"satellite":"G01","got":0,"required":2}}}`)
	options.EstimatedParameters = []string{"unknown.force"}
	_, err = FitInertialOrbitParametersWithFormalCovariance(samples, "G01", nil, options)
	requireOrbitalError[*OrbitParameterFitError](t, err, StatusInvalidArgument, "invalid_parameter",
		`{"name":"unknown.force","reason":"is not a parameter of the force models"}`)

}

func requireFitEvaluations(t *testing.T, fit *FormalOrbitParameterFit, want referenceFields) OptionalOrbitCount {
	t.Helper()
	count := referenceField[*uint64](t, want, "evaluations")
	expected := OptionalOrbitCount{}
	if count != nil {
		expected = OptionalOrbitCount{Present: true, Value: *count}
	}
	got := orbitalResult[OptionalOrbitCount](t)(fit.Evaluations())
	orbitalEqual(t, expected)(got, nil)
	return got
}

func checkFormalCovariance(t *testing.T, fit *FormalOrbitParameterFit, want referenceFields) *FormalOrbitParameterCovariance {
	t.Helper()
	value := orbitalResult[*FormalOrbitParameterCovariance](t)(fit.FormalCovariance())
	if value == nil {
		t.Fatal("formal covariance unavailable")
	}
	orbitalEqual(t, uint64(6))(value.Dimension, nil)
	orbitalEqual(t, referenceField[uint64](t, want, "degrees_of_freedom"))(value.DegreesOfFreedom, nil)
	orbitalEqual(t, referenceOptionalScalar(t, want, "variance_factor"))(value.VarianceFactor, nil)
	orbitalEqual(t, referenceOptionalScalar(t, want, "sigma_x_km"))(fit.Sigma("x_km"))
	return value
}

func referenceOptionalScalar(t *testing.T, fields referenceFields, name string) OptionalOrbitScalar {
	t.Helper()
	value := referenceField[*referenceFloat](t, fields, name)
	if value == nil {
		return OptionalOrbitScalar{}
	}
	return OptionalOrbitScalar{Present: true, Value: float64(*value)}
}

func TestReducedOrbitGCRSTrustRegionFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "fits_and_reduced_orbit"), "reduced_orbit_gcrs")
	seedValues := referenceField[[4]referenceFloat](t, fx, "seed")
	seed := ReducedOrbitElements{
		Model: ReducedOrbitEccentricSecular, Epoch: CalendarEpoch{Year: 2026, Month: 4, Day: 30, Hour: 10},
		SemiMajorAxisM: float64(seedValues[0]), Eccentricity: .01, InclinationRad: float64(seedValues[1]), RAANRad: 1.2,
		RAANRateRadS: -1.4e-8, ArgumentOfLatitudeRad: .4, MeanMotionRadS: 1.4585e-4,
		H: float64(seedValues[2]), K: .008, ArgumentOfPerigeeRad: float64(seedValues[3]),
	}
	var samples []GCRSOffsetSample
	for i, row := range referenceField[[][]referenceFloat](t, fx, "samples") {
		samples = append(samples, GCRSOffsetSample{OffsetSeconds: float64(i) * 900, PositionGCRSM: toVector(row)})
	}
	budget := uint64(200)
	gradientTolerance, costTolerance, stepTolerance := 1e-10, 1e-8, 1e-8
	scales := []float64{1e5, 1e-3, 1e-3, 1e-9, 1e-3, 1e-3, 1e-3, 1e-7}
	fit, stats, err := FitGCRSTrustRegion(samples, seed, UTC, scales, &ReducedOrbitTrustRegionOptions{GTol: &gradientTolerance, FTol: &costTolerance, XTol: &stepTolerance, MaxNFEV: &budget})
	if err != nil {
		t.Fatal(err)
	}
	checkReferenceFloats(t, "fit", []float64{fit.SemiMajorAxisM, fit.InclinationRad, fit.RAANRad, fit.RAANRateRadS,
		fit.H, fit.K, fit.ArgumentOfLatitudeRad, fit.MeanMotionRadS, stats.RMSM, stats.MaxM}, referenceField[[]referenceFloat](t, fx, "fitted"))
	orbitalEqual(t, seed.Model)(fit.Model, nil)
	orbitalEqual(t, seed.Epoch)(fit.Epoch, nil)
	orbitalEqual(t, 8)(stats.SampleCount, nil)
	position, velocity, err := PositionVelocityGCRSAtOffset(fit, 1234.5, UTC)
	if err != nil {
		t.Fatal(err)
	}
	checkReferenceVector(t, fx, "eval_pos_m", position)
	checkReferenceVector(t, fx, "eval_vel_m_s", velocity)
	t.Run("invalid parameter scales", func(t *testing.T) {
		_, _, err := FitGCRSTrustRegion(samples, seed, UTC, scales[:7], nil)
		requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyReducedOrbit, "invalid_input",
			`{"field":"parameter scales","reason":"length mismatch"}`)
	})
	t.Run("too few samples", func(t *testing.T) {
		_, _, err := FitGCRSTrustRegion(samples[:3], seed, UTC, scales, nil)
		requireOrbitalFamily(t, err, StatusSolve, EngineErrorFamilyReducedOrbit, "too_few_samples", `{"got":3,"required":4}`)
	})
	t.Run("equal offsets", func(t *testing.T) {
		coincident := slices.Clone(samples)
		for i := range coincident {
			coincident[i].OffsetSeconds = 0
		}
		_, _, err := FitGCRSTrustRegion(coincident, seed, UTC, scales, nil)
		requireOrbitalFamily(t, err, StatusSolve, EngineErrorFamilyReducedOrbit, "invalid_window", `{}`)
	})
	t.Run("evaluation budget exhausted", func(t *testing.T) {
		maxEvaluations := uint64(1)
		_, _, err := FitGCRSTrustRegion(samples, seed, UTC, scales, &ReducedOrbitTrustRegionOptions{MaxNFEV: &maxEvaluations})
		requireOrbitalFamily(t, err, StatusSolve, EngineErrorFamilyReducedOrbit, "fit_did_not_converge", `{}`)
	})
	t.Run("negative gradient tolerance", func(t *testing.T) {
		gtol := -1.0
		_, _, err := FitGCRSTrustRegion(samples, seed, UTC, scales, &ReducedOrbitTrustRegionOptions{GTol: &gtol})
		requireOrbitalFamily(t, err, StatusSolve, EngineErrorFamilyReducedOrbit, "singular",
			`{"cause":{"kind":"invalid_input","fields":{"field":"gtol","reason":"not positive"}}}`)
	})

	_, _, err = PositionVelocityGCRSAtOffset(fit, math.NaN(), UTC)
	requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyReducedOrbit, "invalid_input",
		`{"field":"elapsed seconds","reason":"must be finite"}`)

}

func TestExplicitIntegrationMethodFixture(t *testing.T) {
	fx := readReferenceFields(t, "fits_and_reduced_orbit")
	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	config.ForceModel = PropagationForceModelTwoBody
	config.PositionKm = [3]float64{7000, 0, 0}
	config.VelocityKmPerS = [3]float64{0, 7.5, .5}
	orbitalEqual(t, IntegrationMethod(0))(IntegrationMethodRungeKutta4, nil)
	orbitalEqual(t, IntegrationMethod(1))(IntegrationMethodDormandPrince54, nil)
	orbitalEqual(t, IntegrationMethod(2))(IntegrationMethodDormandPrince853, nil)
	method := IntegrationMethodDormandPrince853
	ephemeris := orbitalResource[*Ephemeris](t)(PropagateStateWithMethod(config, method, []float64{300}, PropagationEnvironment{}, nil))
	states := orbitalResult[[]CartesianState](t)(ephemeris.States())
	orbitalEqual(t, 1)(len(states), nil)
	state, dense, err := PropagateStateWithDenseOutputAndMethod(config, method, 300, PropagationEnvironment{}, nil)
	if dense != nil {
		closeAfterTest(t, dense)
		t.Fatal("explicit DP853 returned a dense output handle")
	}
	var propagation *EngineError
	var status *StatusError
	if !errors.As(err, &status) || status.Code != StatusInvalidArgument ||
		!errors.As(err, &propagation) || propagation.Family != EngineErrorFamilyPropagation || propagation.Kind != "invalid_input" {
		t.Fatalf("explicit DP853 dense output error = %v, want an invalid input propagation error", err)
	}
	orbitalEqual(t, CartesianState{})(state, nil)
	want := referenceField[[][]referenceFloat](t, fx, "dp853_state")
	got := states[0]
	orbitalEqual(t, 300.0)(got.EpochTDBSeconds, nil)
	checkReferenceFloats(t, "DP853 position", got.PositionKm[:], want[0])
	checkReferenceFloats(t, "DP853 velocity", got.VelocityKmPerS[:], want[1])
	options := DefaultIntegratorOptions()
	orbitalEqual(t, false)(options.HasMethod, nil)
	explicit := options
	explicit.Integrator = PropagationIntegratorDP54
	explicit.HasMethod, explicit.Method = true, method
	orbitalEqual(t, false)(explicit.Equal(options), nil)
	orbitalEqual(t, true)(explicit.Equal(explicit), nil)
	force := orbitalResource[*TwoBodyGravity](t)(NewTwoBodyGravity(398600.4418))
	initial := CartesianState{PositionKm: config.PositionKm, VelocityKmPerS: config.VelocityKmPerS}
	wantVariational := referenceField[referenceFields](t, fx, "dp853_variational")
	checkVariational := func(t *testing.T, integrator IntegratorOptions) {
		t.Helper()
		trajectory := orbitalResource[*VariationalTrajectory](t)(PropagateVariational(initial,
			[]VariationalEpoch{VariationalEpochFromTDBSeconds(0, 300)}, VariationalEquations{Force: force}, integrator, nil))
		variational := orbitalResult[VariationalState](t)(trajectory.State(0))
		checkReferenceVector(t, wantVariational, "position", variational.State.PositionKm)
		checkReferenceVector(t, wantVariational, "velocity", variational.State.VelocityKmPerS)
		for i, row := range referenceField[[][]referenceFloat](t, wantVariational, "state_transition") {
			checkReferenceFloats(t, "state transition", variational.StateTransition[6*i:6*(i+1)], row)
		}
	}
	t.Run("explicit DP853", func(t *testing.T) { checkVariational(t, explicit) })
	t.Run("default automatic", func(t *testing.T) { checkVariational(t, options) })

	_, err = PropagateStateWithMethod(config, IntegrationMethod(99), []float64{300}, PropagationEnvironment{}, nil)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_propagate_state_with_method: invalid integration method 99")
	_, _, err = PropagateStateWithDenseOutputAndMethod(config, IntegrationMethod(99), 300, PropagationEnvironment{}, nil)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_propagate_state_with_dense_output_and_method: invalid integration method 99")

}

func TestOrbitFitIntegrationMethodsFixture(t *testing.T) {
	fx := readReferenceFields(t, "fits_and_reduced_orbit")
	results := referenceField[referenceFields](t, fx, "method_fits")
	var samples []InertialPositionSample
	for i, row := range referenceField[[][]referenceFloat](t, fx, "inertial_samples") {
		samples = append(samples, InertialPositionSample{Epoch: orbitalClockEpoch(TDB, uint64(i)*120), PositionGCRFM: toVector(row)})
	}
	qr := DefaultNormalizedQROptions()
	qr.PositionToleranceM = OptionalOrbitScalar{Present: true, Value: 1e-6}
	for _, estimator := range []OrbitParameterEstimator{OrbitParameterEstimatorNormalizedQR(&qr), OrbitParameterEstimatorColumnScaled()} {
		type methodCase struct {
			name       string
			integrator PropagationIntegrator
			explicit   bool
			method     IntegrationMethod
		}
		methods := []methodCase{
			{"default", PropagationIntegratorAutomatic, false, 0},
			{"rk4_fallback", PropagationIntegratorRK4, false, 0},
			{"explicit_dp54", PropagationIntegratorRK4, true, IntegrationMethodDormandPrince54},
			{"explicit_dp853", PropagationIntegratorRK4, true, IntegrationMethodDormandPrince853},
			{"automatic", PropagationIntegratorDP54, true, IntegrationMethodAutomatic},
		}
		for _, test := range methods {
			name := estimator.Kind() + "_" + test.name
			t.Run(name, func(t *testing.T) {
				options := DefaultOrbitParameterFitOptions()
				options.ForceModel = PropagationForceModelTwoBody
				options.Estimator = estimator
				options.IntegratorOptions.Integrator = test.integrator
				options.IntegratorOptions.HasMethod, options.IntegratorOptions.Method = test.explicit, test.method
				fit := orbitalResource[*OrbitParameterFit](t)(FitInertialOrbitParameters(samples, "G01", nil, options))
				summary := orbitalResult[OrbitParameterFitSummary](t)(fit.Summary())
				want := referenceField[referenceFields](t, results, name)
				state := referenceField[[][]referenceFloat](t, want, "state")
				checkReferenceFloats(t, "initial position", summary.InitialState.PositionKm[:], state[0])
				checkReferenceFloats(t, "initial velocity", summary.InitialState.VelocityKmPerS[:], state[1])
				orbitalEqual(t, referenceField[uint64](t, want, "iterations"))(summary.Iterations, nil)
				orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "rms")))(summary.ResidualStats.RMS3DM, nil)
				formal := orbitalResource[*FormalOrbitParameterFit](t)(FitInertialOrbitParametersWithFormalCovariance(samples, "G01", nil, options))
				requireFitEvaluations(t, formal, want)
			})
		}
	}
}
