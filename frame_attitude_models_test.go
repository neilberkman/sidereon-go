//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func checkReferenceVector(t *testing.T, fields referenceFields, key string, got [3]float64) {
	t.Helper()
	checkReferenceFloats(t, key, got[:], referenceField[[]referenceFloat](t, fields, key))
}

func TestIAU2006AndFrameFixture(t *testing.T) {
	fx := readReferenceFields(t, "frames")
	vector := [3]float64{7000, -1200, 3400}
	scales := orbitalResult[TimeScales](t)(TimeScalesFromUTC(CivilDateTime{Year: 2020, Month: 6, Day: 24, Hour: 12}))
	transform := orbitalResult[[3]float64](t)
	mod := transform(GCRSToMeanOfDateVector(vector, scales))
	checkReferenceVector(t, fx, "gcrs_to_mod", mod)
	checkReferenceVector(t, fx, "mod_to_gcrs", transform(MeanOfDateToGCRSVector(mod, scales)))
	topocentric := orbitalResult[Topocentric](t)(ITRSToTopocentricSkyfield([3]float64{4200, 1200, 5100}, GroundStation{
		LatitudeDeg: 51.4769, LongitudeDeg: -0.0005, AltitudeKm: 0.05,
	}))
	checkReferenceVector(t, fx, "topocentric_skyfield", [3]float64{topocentric.AzimuthDeg, topocentric.ElevationDeg, topocentric.RangeKm})

	before := IERS2010EopSample{MJDUTC: 59024, XpArcsec: .12, YpArcsec: .34, Ut1MinusUTCS: -.21, LodS: .0005}
	after := IERS2010EopSample{MJDUTC: 59025, XpArcsec: .13, YpArcsec: .35, Ut1MinusUTCS: -.211, LodS: .0005}
	rotation := orbitalResource[*IAU2006Rotation](t)(NewIAU2006Rotation(
		[2]float64{2459024.5, .5}, [2]float64{2459024.5, .499998}, [2]float64{1e-6, 1.5e-6}))
	rotWant := referenceField[referenceFields](t, fx, "iau_new")
	for key, getter := range map[string]func() (Matrix3, error){"gcrs_to_cirs": rotation.GCRSToCIRSMatrix, "cirs_to_itrs": rotation.CIRSToITRSMatrix} {
		matrix := orbitalResult[Matrix3](t)(getter())
		want := referenceField[[][]referenceFloat](t, rotWant, key)
		for i, row := range matrix {
			checkReferenceFloats(t, key, row[:], want[i])
		}
	}
	checkReferenceVector(t, rotWant, "to_itrs", transform(rotation.ToITRS(vector)))
	checkReferenceVector(t, rotWant, "to_gcrs", transform(rotation.ToGCRS(vector)))

	utcRotation := orbitalResource[*IAU2006Rotation](t)(IAU2006RotationFromUTC([2]float64{2459024.5, .5}, before, after))
	checkReferenceVector(t, fx, "iau_utc_to_itrs", transform(utcRotation.ToITRS(vector)))
	upper := orbitalResource[*IAU2006Rotation](t)(IAU2006RotationFromUTC([2]float64{2459025.5, 0}, before, after))
	checkReferenceVector(t, fx, "iau_upper_to_gcrs", transform(upper.ToGCRS(vector)))
	historical := orbitalResource[*IAU2006Rotation](t)(IAU2006RotationFromUTC([2]float64{2438761.5, .25},
		IERS2010EopSample{MJDUTC: 38761, XpArcsec: .05, YpArcsec: .15, Ut1MinusUTCS: .01},
		IERS2010EopSample{MJDUTC: 38762, XpArcsec: .06, YpArcsec: .16, Ut1MinusUTCS: .008}))
	checkReferenceVector(t, fx, "iau_pre72_to_itrs", transform(historical.ToITRS(vector)))

	provider := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider([]IERS2010EopSample{before, after}))
	position := [3]float64{4500000, 500000, 4500000}
	checkReferenceVector(t, fx, "itrf_to_gcrf_position_m", transform(provider.ITRFToGCRFPositionMAtUTCMJD(position, 59024, 43200)))
	checkReferenceVector(t, fx, "itrf_to_gcrf_tdb_position_m", transform(provider.ITRFToGCRFPositionMAtTDBSeconds(position, 646272000.25)))
	checkReferenceVector(t, fx, "itrf_to_gcrf_polar_motion_position_m", transform(ITRFToGCRFPositionM(position, scales, .12, .34)))

	badTT := scales
	badTT.TTFraction = math.NaN()
	for _, rotate := range []func([3]float64, TimeScales) ([3]float64, error){GCRSToMeanOfDateVector, MeanOfDateToGCRSVector} {
		_, err := rotate(vector, badTT)
		requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyFrameTransform, "invalid_input",
			`{"field":"tt_fraction","reason":"must be finite"}`)
	}
	_, err := ITRSToTopocentricSkyfield([3]float64{math.Inf(1)}, GroundStation{})
	requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyFrameTransform, "invalid_input",
		`{"field":"target_itrs_km","reason":"components must be finite"}`)
	_, err = NewIAU2006Rotation([2]float64{math.NaN(), 0}, [2]float64{}, [2]float64{})
	requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyFrameTransform, "invalid_input",
		`{"field":"earth orientation","reason":"non-finite"}`)
	_, err = IAU2006RotationFromUTC([2]float64{2459025.5, .25}, before, after)
	requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyFrameTransform, "invalid_input",
		`{"field":"UTC","reason":"outside the Earth orientation interval"}`)

	orbitalEqual(t, struct{}{})(struct{}{}, rotation.Close())
	_, err = rotation.ToITRS(vector)
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("closed rotation: %v", err)
	}
}

func checkAttitudeEvaluation(t *testing.T, value GNSSAttitudeEvaluation, want referenceFields) {
	t.Helper()
	orbitalEqual(t, referenceField[AttitudeMode](t, want, "mode"))(value.Mode, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "yaw_rad")))(value.YawRad, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "beta_rad")))(value.BetaRad, nil)
	for key, got := range map[string]OptionalOrbitScalar{"nominal_yaw_rad": value.NominalYawRad, "orbit_angle_rad": value.OrbitAngleRad} {
		expected := referenceField[*referenceFloat](t, want, key)
		if expected == nil {
			orbitalEqual(t, OptionalOrbitScalar{})(got, nil)
		} else {
			orbitalEqual(t, OptionalOrbitScalar{Present: true, Value: float64(*expected)})(got, nil)
		}
	}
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

func TestOrbitAttitudeTurnTimingFixture(t *testing.T) {
	fx := readReferenceFields(t, "attitude")
	orbit := orbitalResource[*EcksteinHechlerPropagator](t)(EcksteinHechlerPropagatorFromMeanElementsWithTerms(0,
		CircularElements{AKm: 26560, IRad: .409, MeanLatitudeArgumentRad: 4.9}, ZonalHarmonicsEarth(), EcksteinHechlerTermsOrekit))
	trajectory := orbitalResource[*OrbitAttitudeTrajectory](t)(OrbitAttitudeTrajectoryFromEcksteinHechler(orbit))
	gps := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawForBlock(GNSSBlockGPSIIR, 0))
	galileo := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawGalileoIOVYawRate(.002))
	orbitalEqual(t, TurnTimingGeometric)(DefaultTurnTiming(), nil)
	orbitalEqual(t, TurnTiming(1))(TurnTimingOrekitSingleEpoch, nil)
	eval := orbitalResult[GNSSAttitudeEvaluation](t)
	geometric := eval(GNSSAttitudeWithTurnTiming(gps, trajectory, 0, TurnTimingGeometric))
	checkAttitudeEvaluation(t, geometric, referenceField[referenceFields](t, fx, "geometric"))
	single := eval(GNSSAttitudeWithTurnTiming(gps, trajectory, 0, TurnTimingOrekitSingleEpoch))
	checkAttitudeEvaluation(t, single, referenceField[referenceFields](t, fx, "orekit_single"))
	checkAttitudeEvaluation(t, eval(GNSSAttitudeWithTurnTiming(galileo, trajectory, 0, TurnTimingOrekitSingleEpoch)),
		referenceField[referenceFields](t, fx, "galileo_iov_yaw_rate"))
	orbitalEqual(t, true)(geometric.Equal(geometric), nil)
	orbitalEqual(t, false)(geometric.Equal(single), nil)

	provider := orbitalResource[*OrekitGNSSAttitudeProvider](t)(NewOrekitGNSSAttitudeProvider(gps))
	reused := referenceField[[]referenceFields](t, fx, "seq_reused")
	fresh := referenceField[[]referenceFields](t, fx, "seq_single")
	for i, epoch := range referenceField[[]referenceFloat](t, fx, "seq_epochs") {
		checkAttitudeEvaluation(t, eval(provider.Attitude(trajectory, float64(epoch))), reused[i])
		checkAttitudeEvaluation(t, eval(GNSSAttitudeWithTurnTiming(gps, trajectory, float64(epoch), TurnTimingOrekitSingleEpoch)), fresh[i])
	}
	_, err := provider.Attitude(trajectory, math.NaN())
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "non_finite", `{"field":"t_s"}`)
	badLaw := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawGalileoIOVYawRate(0))
	_, err = GNSSAttitudeWithTurnTiming(badLaw, trajectory, 0, TurnTimingOrekitSingleEpoch)
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "invalid_parameter",
		`{"field":"yaw_rate_rad_s","value":{"bits_hex":"0000000000000000","decimal":"0"}}`)

	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = provider.Attitude(trajectory, 0)
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("closed provider: %v", err)
	}
	_, err = GNSSAttitudeWithTurnTiming(gps, trajectory, 0, TurnTiming(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_gnss_attitude_with_turn_timing: invalid turn timing 99")
	_, err = GNSSAttitudeWithTurnTiming(gps, trajectory, math.Inf(1), TurnTimingGeometric)
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "non_finite", `{"field":"t_s"}`)

	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	config.ForceModel = PropagationForceModelTwoBody
	config.PositionKm = decodeReferenceVector(t, fx, "radial_sun_r0_km")
	config.VelocityKmPerS = decodeReferenceVector(t, fx, "radial_sun_v0_km_s")
	_, dense, err := PropagateStateWithDenseOutput(config, 300, PropagationEnvironment{}, nil)
	dense = orbitalResource[*DenseOutput](t)(dense, err)
	radial := orbitalResource[*OrbitAttitudeTrajectory](t)(OrbitAttitudeTrajectoryFromDenseOutput(dense))
	normal := orbitalResource[*GNSSAttitudeLaw](t)(GNSSAttitudeLawOrbitNormal())
	checkAttitudeEvaluation(t, eval(GNSSAttitudeWithTurnTiming(normal, radial, 0, TurnTimingOrekitSingleEpoch)), referenceField[referenceFields](t, fx, "radial_sun_eval"))
	_, err = GNSSAttitudeWithTurnTiming(gps, radial, 0, TurnTimingOrekitSingleEpoch)
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "degenerate_geometry",
		`{"t_s":{"bits_hex":"0000000000000000","decimal":"0"}}`)
	_, err = GNSSAttitudeLawForBlock(GNSSBlockGPSIIA, 0)
	requireOrbitalError[*GNSSAttitudeError](t, err, StatusInvalidArgument, "no_default_yaw_rate", `{"prn":null}`)

}

func decodeReferenceVector(t *testing.T, fields referenceFields, key string) [3]float64 {
	t.Helper()
	values := referenceField[[3]referenceFloat](t, fields, key)
	return [3]float64{float64(values[0]), float64(values[1]), float64(values[2])}
}

func TestOrekitEclipseAndSpacecraftFixture(t *testing.T) {
	fx := readReferenceFields(t, "eclipse_srp")
	sun := [3]float64{149597870700, 0, 0}
	penumbra := [3]float64{-10000000, 6410000, 0}
	moon := [3]float64{377400000, 6410000, 0}
	check := func(key string) func(float64, error) {
		return orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, key)))
	}
	check("earth_umbra_sph")(OrekitEarthLightingRatioM([3]float64{-7000000, 0, 0}, sun, EarthShadowSpherical))
	check("earth_penumbra_wgs84")(OrekitEarthLightingRatioM(penumbra, sun, EarthShadowWGS84Oblate))
	check("earth_sunlit_sph")(OrekitEarthLightingRatioM([3]float64{7000000, 0, 0}, sun, EarthShadowSpherical))
	check("moon_partial")(OrekitMoonLightingRatioM([3]float64{380000000, 1500000, 0}, sun, [3]float64{384400000, 0, 0}))
	check("earth_moon_lighting")(OrekitEarthMoonLightingRatioM(penumbra, sun, moon, EarthShadowWGS84Oblate))
	check("earth_moon_shadow")(OrekitEarthMoonShadowFractionM(penumbra, sun, moon, EarthShadowWGS84Oblate))
	options := DefaultRadiationShadowOptions()
	withMoon := orbitalResource[*SolarRadiationPressureForce](t)(NewSolarRadiationPressureForceWithPressureAndSpacecraft(1.25, 15, 1200, 4.56e-6, 149597870700, options))
	checkReferenceVector(t, fx, "srp_acc_moon", orbitalResult[[3]float64](t)(withMoon.AccelerationWithOrekitEclipseM(penumbra, sun, moon)))
	withoutMoon := orbitalResource[*SolarRadiationPressureForce](t)(withMoon.WithMoonEclipse(false))
	checkReferenceVector(t, fx, "srp_acc_no_moon", orbitalResult[[3]float64](t)(withoutMoon.AccelerationWithOrekitEclipseM(penumbra, sun, moon)))
	_, err := OrekitEarthLightingRatioM(penumbra, sun, EarthShadowModel(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_orekit_earth_lighting_ratio_m: invalid Earth shadow model")
	_, err = OrekitEarthMoonLightingRatioM(penumbra, sun, moon, EarthShadowModel(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_orekit_earth_moon_lighting_ratio_m: invalid Earth shadow model")
	_, err = OrekitEarthMoonShadowFractionM(penumbra, sun, moon, EarthShadowModel(99))
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_orekit_earth_moon_shadow_fraction_m: invalid Earth shadow model")

	_, err = OrekitMoonLightingRatioM(penumbra, sun, [3]float64{math.NaN()})
	requireOrbitalError[*EclipseError](t, err, StatusInvalidArgument, "invalid_input",
		`{"field":"moon_pos","reason":"not finite"}`)
	_, err = NewSolarRadiationPressureForceWithPressureAndSpacecraft(1.25, 15, 0, 4.56e-6, 149597870700, options)
	requireOrbitalFamily(t, err, StatusInvalidArgument, EngineErrorFamilyPropagation, "invalid_input",
		`{"message":"mass_kg must be finite and positive","reason":"mass_kg must be finite and positive"}`)

}
