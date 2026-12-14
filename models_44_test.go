//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestAutomaticIntegrationFixture(t *testing.T) {
	fx := readReferenceFields(t, "fits_and_reduced_orbit")
	want := referenceField[[][][]referenceFloat](t, fx, "automatic")
	orbitalEqual(t, PropagationIntegratorAutomatic)(DefaultIntegratorOptions().Integrator, nil)
	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	config.ForceModel = PropagationForceModelTwoBody
	config.PositionKm = [3]float64{7000, 0, 0}
	config.VelocityKmPerS = [3]float64{0, 7.5, .5}
	for i, kind := range []PropagationIntegrator{PropagationIntegratorDP54, PropagationIntegratorRK4} {
		config.Integrator = kind
		eph := orbitalResource[*Ephemeris](t)(PropagateStateWithMethod(config, IntegrationMethodAutomatic, []float64{300}, PropagationEnvironment{}, nil))
		states := orbitalResult[[]CartesianState](t)(eph.States())
		checkReferenceFloats(t, "position", states[0].PositionKm[:], want[i][0])
		checkReferenceFloats(t, "velocity", states[0].VelocityKmPerS[:], want[i][1])
	}
}

func requireModelError(t *testing.T, err error, family EngineErrorFamily, kind string) {
	t.Helper()
	var e *EngineError
	if !errors.As(err, &e) || e.Family != family || e.Kind != kind || e.CaptureError != nil {
		t.Fatalf("error = %v (%+v), want %v/%s", err, e, family, kind)
	}
	var ppp *PPPFilterError
	var relative *RelposError
	var coverage *TimeCoverageError
	switch family {
	case EngineErrorFamilyPPPFilter:
		if !errors.As(err, &ppp) || ppp.EngineError != e {
			t.Fatal("missing PPP filter cause")
		}
	case EngineErrorFamilyRelpos:
		if !errors.As(err, &relative) || relative.EngineError != e {
			t.Fatal("missing relative positioning cause")
		}
	case EngineErrorFamilyTimeCoverage:
		if !errors.As(err, &coverage) || coverage.EngineError != e {
			t.Fatal("missing time coverage cause")
		}
	}
}

func TestAutomaticPropagationConfigFixture(t *testing.T) {
	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	orbitalEqual(t, PropagationIntegratorAutomatic)(config.Integrator, nil)
	config.ForceModel = PropagationForceModelTwoBody
	config.PositionKm = [3]float64{7000, 0, 0}
	config.VelocityKmPerS = [3]float64{0, 7.5, .5}
	eph := orbitalResource[*Ephemeris](t)(PropagateStateWithForceModel(config, []float64{300}, PropagationEnvironment{}, nil))
	states := orbitalResult[[]CartesianState](t)(eph.States())
	fx := readReferenceFields(t, "fits_and_reduced_orbit")
	want := referenceField[[][][]referenceFloat](t, fx, "automatic")[0]
	checkReferenceFloats(t, "position", states[0].PositionKm[:], want[0])
	checkReferenceFloats(t, "velocity", states[0].VelocityKmPerS[:], want[1])
}

func TestGeodesicDetailedFixture(t *testing.T) {
	fx := readReferenceFields(t, "geodesic")
	d := orbitalResult[GeodesicDirectDetailedResult](t)(GeodesicDirectDetailed(37.5, 179.75, 73, 2345678))
	checkReferenceFloats(t, "direct", []float64{d.LatitudeDeg, d.LongitudeDeg, d.FinalAzimuthDeg, d.DistanceM, d.AuxiliaryArcDeg, d.ReducedLengthM, d.Scale12, d.Scale21}, referenceField[[]referenceFloat](t, fx, "direct"))
	orbitalEqual(t, d.GeodesicDirectResult)(GeodesicDirect(37.5, 179.75, 73, 2345678))
	i := orbitalResult[GeodesicInverseDetailedResult](t)(GeodesicInverseDetailed(-41.32, 174.81, 40.96, -5.5))
	checkReferenceFloats(t, "inverse", []float64{i.DistanceM, i.InitialAzimuthDeg, i.FinalAzimuthDeg, i.AuxiliaryArcDeg, i.ReducedLengthM, i.Scale12, i.Scale21}, referenceField[[]referenceFloat](t, fx, "inverse"))
	orbitalEqual(t, i.GeodesicInverseResult)(GeodesicInverse(-41.32, 174.81, 40.96, -5.5))
	if _, err := GeodesicInverseDetailed(91, 0, 0, 0); err == nil {
		t.Fatal("accepted latitude beyond pole")
	}
	if _, err := GeodesicDirectDetailed(0, 0, math.NaN(), 1); err == nil {
		t.Fatal("accepted NaN azimuth")
	}
}

func TestUTCAndTAIFixture(t *testing.T) {
	dates := referenceField[[]referenceFields](t, readReferenceFields(t, "time"), "dates")
	for _, d := range dates {
		parts := referenceField[[2]referenceFloat](t, d, "utc")
		utc := JulianDate{Whole: float64(parts[0]), Fraction: float64(parts[1])}
		tai := orbitalResult[JulianDate](t)(UTCToTAIJD(utc))
		checkReferenceFloats(t, "TAI", []float64{tai.Whole, tai.Fraction}, referenceField[[]referenceFloat](t, d, "tai"))
		date := orbitalResult[JulianDate](t)(TAIToUTCJD(tai))
		checkReferenceFloats(t, "UTC", []float64{date.Whole, date.Fraction}, referenceField[[]referenceFloat](t, d, "inverse"))
		offset := orbitalResult[float64](t)(TryFindLeapSeconds(utc.Whole + utc.Fraction))
		checkReferenceFloats(t, "offset", []float64{offset}, []referenceFloat{referenceField[referenceFloat](t, d, "offset")})
	}
	for _, jd := range []float64{math.NaN(), math.Inf(1), 2400001} {
		_, err := TryFindLeapSeconds(jd)
		requireModelError(t, err, EngineErrorFamilyTimeCoverage, "invalid_input")
		_, err = UTCToTAIJD(JulianDate{Whole: jd})
		requireModelError(t, err, EngineErrorFamilyTimeCoverage, "invalid_input")
		_, err = TAIToUTCJD(JulianDate{Fraction: jd})
		requireModelError(t, err, EngineErrorFamilyTimeCoverage, "invalid_input")
	}
}

func TestOceanTideLoadingARG2Fixture(t *testing.T) {
	fx := readReferenceFields(t, "rtklib")
	station := [3]float64{3546000, 527000, 5231000}
	blq := referenceOceanLoading()
	checkReferenceVector(t, fx, "arg2_m", orbitalResult[[3]float64](t)(OceanTideLoadingARG2(station, 2024, 6, 15, 12.5, blq)))
	checkReferenceVector(t, fx, "default_ocean_m", orbitalResult[[3]float64](t)(OceanTideLoading(station, 2024, 6, 15, 12.5, blq)))
	_, err := OceanTideLoadingARG2([3]float64{0, 0, 6356752}, 2024, 6, 15, 12.5, blq)
	if err == nil {
		t.Fatal("accepted a station without a local longitude")
	}
}

func TestOceanTideLoadingARG2Range(t *testing.T) {
	type result struct {
		Displacement []referenceFloat `json:"displacement_m"`
	}
	fx := referenceField[referenceFields](t, readReferenceFields(t, "rtklib"), "arg2_range")
	checkDisplacement := func(label string, got [3]float64, err error, want []referenceFloat) {
		t.Helper()
		if err != nil {
			t.Errorf("%s: %v", label, err)
			return
		}
		checkReferenceFloats(t, label, got[:], want)
	}
	check := func(label string, station [3]float64, blq OceanLoadingBLQ, want result) {
		t.Helper()
		got, err := OceanTideLoadingARG2(station, 2024, 6, 15, 12.5, blq)
		checkDisplacement(label, got, err, want.Displacement)
	}
	var west OceanLoadingBLQ
	west.AmplitudeM[1][0] = 1
	tiny := [3]float64{3 * 0x1p-1000, 2 * 0x1p-1000, 6356752}
	check("tiny_horizontal", tiny, west, referenceField[result](t, fx, "tiny_horizontal"))
	extreme := referenceField[[3][2]result](t, fx, "extreme_radius")
	hardispExtreme := referenceField[[3][2][]referenceFloat](t, fx, "hardisp_extreme_radius")
	subnormal := referenceField[[3]result](t, fx, "subnormal_horizontal")
	for i, xy := range [][2]float64{{0, 1}, {2, -1}, {-1, 1}} {
		polar := [3]float64{xy[0] * math.SmallestNonzeroFloat64, xy[1] * math.SmallestNonzeroFloat64, 6356752}
		check("subnormal_horizontal", polar, west, subnormal[i])
		for j, station := range [][3]float64{
			{xy[0] * 0x1p600, xy[1] * 0x1p600, 0},
			{xy[0] * 0x1p-600, xy[1] * 0x1p-600, 0},
		} {
			check("extreme_radius", station, west, extreme[i][j])
			hardisp, err := OceanTideLoading(station, 2024, 6, 15, 12.5, west)
			checkDisplacement("hardisp_extreme_radius", hardisp, err, hardispExtreme[i][j])
		}
	}
	station := [3]float64{4075580, 931854, 4801568}
	var full OceanLoadingBLQ
	for i, phase := range []float64{0, 180, 0, 180} {
		full.AmplitudeM[1][i] = 0x1.8p1023
		full.PhaseDeg[1][i] = phase
	}
	check("west_cancellation", station, full, referenceField[result](t, fx, "west_cancellation"))
	equator := [3]float64{6378137, 0, 0}
	var south OceanLoadingBLQ
	south.AmplitudeM[2][0] = 0x1p-1070
	check("south", equator, south, referenceField[result](t, fx, "south"))
	for _, tc := range []struct {
		key   string
		south [11]float64
	}{
		{"mixed_south", [11]float64{0x1p-1070}},
		{"mixed_cancellation", [11]float64{0x1p1019, 1, 0x1.1705774e172ep1019, 0x1.ef855a58dc09fp-1}},
	} {
		mixed := full
		mixed.AmplitudeM[2] = tc.south
		check(tc.key, equator, mixed, referenceField[result](t, fx, tc.key))
	}
	var up OceanLoadingBLQ
	up.AmplitudeM[0] = [11]float64{0x1.8p1023, 0x1.8p1023, 0x1.8p1023, 0x1.8p1023, math.SmallestNonzeroFloat64}
	up.PhaseDeg[0] = [11]float64{163.2211252, 14.999731, 151.4536931, 3.5786999, 0}
	check("up_cancellation", equator, up, referenceField[result](t, fx, "up_cancellation"))
	full.AmplitudeM[1][2], full.AmplitudeM[1][3] = 0, 0
	unrepresentable := referenceField[referenceFields](t, fx, "unrepresentable")
	field := referenceField[string](t, unrepresentable, "invalid_field")
	_, err := OceanTideLoadingARG2(station, 2024, 6, 15, 12.5, full)
	var tide *StationTideError
	if !errors.As(err, &tide) || !tide.HasField || tide.Field != field {
		t.Errorf("unrepresentable displacement: error = %v, want station tide error for %q", err, field)
	}
}

func TestCheckedDOPFixture(t *testing.T) {
	fx := readReferenceFields(t, "rtklib")
	var angles []AzimuthElevationRad
	for _, pair := range referenceField[[][2]referenceFloat](t, fx, "azel") {
		angles = append(angles, AzimuthElevationRad{AzimuthRad: float64(pair[0]), ElevationRad: float64(pair[1])})
	}
	checkReferenceDOP(t, "checked", orbitalResult[DOP](t)(TryDOPRTKLIB(angles, 0)), referenceField[[]referenceFloat](t, fx, "checked_dop"))
	orbitalEqual(t, DOP{})(DOPRTKLIB(angles, math.NaN()))
	satellite := [3]float64{20200000, 13000000, 21500000}
	undefined := orbitalResult[AzimuthElevationRad](t)(AzimuthElevationRTKLIB([3]float64{}, satellite))
	if !math.IsNaN(undefined.AzimuthRad) || !math.IsNaN(undefined.ElevationRad) {
		t.Fatalf("geocentre angles = %+v", undefined)
	}
	_, angleErr := TryAzimuthElevationRTKLIB([3]float64{}, satellite)
	requireModelError(t, angleErr, EngineErrorFamilyDOP, "invalid_input")
	_, err := TryDOPRTKLIB(angles, math.NaN())
	requireModelError(t, err, EngineErrorFamilyDOP, "invalid_input")
	_, err = TryDOPRTKLIB(nil, 0)
	requireModelError(t, err, EngineErrorFamilyDOP, "too_few_satellites")
	_, err = TryDOPRTKLIB(slices.Repeat([]AzimuthElevationRad{{ElevationRad: 1}}, 4), 0)
	requireModelError(t, err, EngineErrorFamilyDOP, "singular")
	t.Run("equal elevations", func(t *testing.T) {
		angles := []AzimuthElevationRad{{2.0 / 37, 0.1}, {1.1, 0.1}, {2.3, 0.1}, {4.7, 0.1}}
		_, err := TryDOPRTKLIB(angles, 0)
		requireModelError(t, err, EngineErrorFamilyDOP, "singular")
	})
}

func TestPPPFilterUpdateFixture(t *testing.T) {
	fx := readReferenceFields(t, "ppp")
	state := []float64{3.25, -1.5, 0}
	covariance := []float64{4, .5, 0, .5, 2, 0, 0, 0, 7}
	design := []float64{1, .25, 2, -.75, 1, 3}
	innovation := []float64{.75, -1.25}
	noise := []float64{.1, .02, .02, .2}
	if err := PPPFilterUpdate(state, covariance, design, innovation, noise); err != nil {
		t.Fatal(err)
	}
	check := func() {
		checkReferenceFloats(t, "state", state, referenceField[[]referenceFloat](t, fx, "state"))
		checkReferenceFloats(t, "covariance", covariance, referenceField[[]referenceFloat](t, fx, "covariance"))
	}
	check()
	err := PPPFilterUpdate(state, covariance, design[:5], innovation, noise)
	requireModelError(t, err, EngineErrorFamilyPPPFilter, "dimensions")
	check()
	err = PPPFilterUpdate(state, covariance, design, []float64{math.NaN(), 1}, noise)
	requireModelError(t, err, EngineErrorFamilyPPPFilter, "non_finite_input")
	check()
	err = PPPFilterUpdate(state, covariance, make([]float64, len(design)), innovation, make([]float64, len(noise)))
	requireModelError(t, err, EngineErrorFamilyPPPFilter, "singular_innovation")
	check()
	if err := PPPFilterUpdate(covariance[:3], covariance, design, innovation, noise); err == nil {
		t.Fatal("overlapping outputs accepted")
	}
	check()
	t.Run("rank-one innovation", func(t *testing.T) {
		state, covariance := []float64{1}, []float64{1}
		err := PPPFilterUpdate(state, covariance, []float64{2, 49}, []float64{1, 1}, make([]float64, 4))
		if state[0] != 1 || covariance[0] != 1 {
			t.Errorf("state = %v, covariance = %v, want the prior", state, covariance)
		}
		requireModelError(t, err, EngineErrorFamilyPPPFilter, "singular_innovation")
	})
	t.Run("negative posterior variance", func(t *testing.T) {
		state, covariance := []float64{1}, []float64{1}
		// P = 1, H = 1 and R = -0.5 give an invertible innovation variance
		// of 0.5 and a posterior variance of -1.
		err := PPPFilterUpdate(state, covariance, []float64{1}, []float64{1}, []float64{-0.5})
		requireOrbitalError[*PPPFilterError](t, err, StatusSolve, "negative_posterior_variance", `{"state_index":0}`)
		orbitalEqual(t, 1.0)(state[0], nil)
		orbitalEqual(t, 1.0)(covariance[0], nil)
	})
}
