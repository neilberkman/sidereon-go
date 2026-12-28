//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon_test

import (
	"math"

	sidereon "sidereon.dev/go/v4"
)

// degree is one degree in radians.
const degree float64 = math.Pi / 180

// Time.

func scaleOffset(in, _ *members) map[string]any {
	from, to := timeScale(in.text("from")), timeScale(in.text("to"))
	var offset float64
	var err error
	if in.has("utc_julian_date") {
		offset, err = sidereon.TimeScaleOffsetAt(from, to, in.float("utc_julian_date"))
	} else {
		offset, err = sidereon.TimeScaleOffset(from, to)
	}
	return map[string]any{"offset_s": must(offset, naming(err, refusal{"", "utc_julian_date", "epoch-dependent"}, refusal{"unsupported", "", "no fixed/constant offset"}))}
}

// timeScales returns the scales of the UTC calendar time of a case.
func timeScales(in *members) sidereon.TimeScales {
	stated := in.object("time")
	if timeScale(stated.text("scale")) != sidereon.UTC {
		panic("the time is not in UTC")
	}
	fields := civil(stated)
	scales, err := sidereon.TimeScalesFromUTC(sidereon.CivilDateTime{
		Year: int(fields.Year), Month: int(fields.Month), Day: int(fields.Day), Hour: int(fields.Hour), Minute: int(fields.Minute), Second: fields.Second,
	})
	return must(scales, naming(err, refusal{"", "time", "civil datetime"}))
}

func resolvedScales(in, _ *members) map[string]any {
	scales := timeScales(in)
	return map[string]any{
		"jd_whole": scales.JDWhole, "ut1_fraction": scales.UT1Fraction, "tt_fraction": scales.TTFraction, "tdb_fraction": scales.TDBFraction,
		"ut1_in_table": scales.UT1Degraded == 0,
	}
}

func j2000Seconds(in, _ *members) map[string]any {
	return map[string]any{"j2000_s": must(instant(in, "time").J2000Seconds())}
}

func toGNSSWeek(in, _ *members) map[string]any {
	week := must(instant(in, "time").GNSSWeekTow())
	return map[string]any{"week": int64(week.Week), "time_of_week_s": week.TOWSeconds}
}

func calendarValues(epoch sidereon.ClockEpoch) map[string]any {
	fields := must(epoch.Calendar())
	return map[string]any{
		"civil":  []int64{int64(fields.Year), int64(fields.Month), int64(fields.Day), int64(fields.Hour), int64(fields.Minute)},
		"second": fields.Second,
	}
}

func fromGNSSWeek(in, _ *members) map[string]any {
	week := sidereon.GNSSWeekTow{System: timeScale(in.text("scale")), Week: uint32(in.integer("week")), TOWSeconds: in.float("time_of_week_s")}
	epoch, err := sidereon.InstantFromGNSSWeekTow(week)
	return calendarValues(must(epoch, naming(err, refusal{"", "time_of_week_s", "tow_s"})))
}

func parseISO8601(in, options *members) map[string]any {
	var stated *sidereon.ISO8601ParseOptions
	if options.has("require_utc_designator") {
		stated = &sidereon.ISO8601ParseOptions{RequireUTCDesignator: options.on("require_utc_designator")}
	}
	epoch, err := sidereon.ParseISO8601Instant(in.text("text"), timeScale(in.text("scale")), stated)
	return calendarValues(must(epoch, reading(err)))
}

func formatISO8601(in, _ *members) map[string]any {
	text, err := instant(in, "time").ToISO8601(uint8(in.integer("fractional_digits")))
	return map[string]any{"text": must(text, naming(err, refusal{"", "fractional_digits", "fractional digit count"}))}
}

// Frames and geodesy.

func temeToGCRS(in, _ *members) map[string]any {
	state, err := sidereon.FrameTEMEToGCRS(in.triple("position_km"), in.triple("velocity_km_s"), timeScales(in), in.on("skyfield_arithmetic"))
	must(state, err)
	return map[string]any{"position_km": state.PositionKm, "velocity_km_s": state.VelocityKmPerS}
}

func gcrsToITRS(in, _ *members) map[string]any {
	position, err := sidereon.GCRSToITRS(in.triple("position_km"), timeScales(in), in.on("skyfield_arithmetic"))
	return map[string]any{"position_km": must(position, naming(err, refusal{"", "position_km", "gcrs_position_km"}))}
}

func itrsToGCRS(in, _ *members) map[string]any {
	return map[string]any{"position_km": must(sidereon.ITRSToGCRS(in.triple("position_km"), timeScales(in)))}
}

func siderealTime(in, _ *members) map[string]any {
	scales := timeScales(in)
	return map[string]any{"mean_rad": must(sidereon.FrameGMSTRadians(scales)), "apparent_rad": must(sidereon.FrameGASTRadians(scales))}
}

func geodeticToITRF(in, _ *members) map[string]any {
	position := must(sidereon.GeodeticToECEF(sidereon.Geodetic{
		LatitudeRad: in.float("latitude_rad"), LongitudeRad: in.float("longitude_rad"), HeightM: in.float("height_m"),
	}))
	return map[string]any{"position_m": []float64{position.X, position.Y, position.Z}}
}

func geodeticFromITRF(in, _ *members) map[string]any {
	position := in.triple("position_m")
	point := must(sidereon.ECEFToGeodetic(sidereon.ECEF{X: position[0], Y: position[1], Z: position[2]}))
	return map[string]any{"latitude_rad": point.LatitudeRad, "longitude_rad": point.LongitudeRad, "height_m": point.HeightM}
}

func inverseGeodesic(in, _ *members) map[string]any {
	line, err := sidereon.GeodesicInverse(in.float("latitude_1_deg"), in.float("longitude_1_deg"), in.float("latitude_2_deg"), in.float("longitude_2_deg"))
	must(line, naming(err, refusal{"", "latitude_1_deg", "lat1_deg"}, refusal{"", "longitude_1_deg", "lon1_deg"},
		refusal{"", "latitude_2_deg", "lat2_deg"}, refusal{"", "longitude_2_deg", "lon2_deg"}))
	return map[string]any{"distance_m": line.DistanceM, "azimuth_1_deg": line.InitialAzimuthDeg, "azimuth_2_deg": line.FinalAzimuthDeg}
}

func directGeodesic(in, _ *members) map[string]any {
	end := must(sidereon.GeodesicDirect(in.float("latitude_1_deg"), in.float("longitude_1_deg"), in.float("azimuth_1_deg"), in.float("distance_m")))
	return map[string]any{"latitude_2_deg": end.LatitudeDeg, "longitude_2_deg": end.LongitudeDeg, "azimuth_2_deg": end.FinalAzimuthDeg}
}

func geoidUndulation(in, _ *members) map[string]any {
	return map[string]any{"undulation_m": must(sidereon.EGM96Undulation(in.float("latitude_rad"), in.float("longitude_rad")))}
}

// receiver is the point of a case that is stated in degrees.
func receiver(in *members, heightM float64) sidereon.Geodetic {
	return sidereon.Geodetic{LatitudeRad: in.float("latitude_deg") * degree, LongitudeRad: in.float("longitude_deg") * degree, HeightM: heightM}
}

func dopOfLines(in, _ *members) map[string]any {
	var lines []sidereon.LineOfSight
	for _, row := range in.list("lines_of_sight") {
		line := numbers("lines_of_sight", row)
		lines = append(lines, sidereon.LineOfSight{EX: line[0], EY: line[1], EZ: line[2]})
	}
	dop, err := sidereon.ComputeDOP(lines, in.floats("weights"), receiver(in, 0))
	must(dop, naming(err, refusal{"", "lines_of_sight", "DOP input los"}))
	return map[string]any{"gdop": dop.GDOP, "pdop": dop.PDOP, "hdop": dop.HDOP, "vdop": dop.VDOP, "tdop": dop.TDOP}
}

// Troposphere and combinations.

func air(in *members) sidereon.Met {
	return sidereon.Met{PressureHPa: in.float("pressure_hpa"), TemperatureK: in.float("temperature_k"), RelativeHumidity: in.float("relative_humidity")}
}

func zenithDelay(in, _ *members) map[string]any {
	delay := must(sidereon.TropoZenithDelay(receiver(in, in.float("height_m")), air(in)))
	return map[string]any{"dry_m": delay.DryM, "wet_m": delay.WetM}
}

func slantDelay(in, _ *members) map[string]any {
	epoch := instant(in, "time")
	date := must(epoch.JulianDate())
	return map[string]any{"delay_m": must(sidereon.TropoSlantDelay(in.float("elevation_deg")*degree, receiver(in, in.float("height_m")), air(in),
		must(epoch.Calendar()).Scale, date.Whole, date.Fraction))}
}

func ionosphereFree(in, _ *members) map[string]any {
	return map[string]any{"combined_m": must(sidereon.IonosphereFreePseudorange(in.float("observation_1_m"), in.float("observation_2_m"),
		in.float("frequency_1_hz"), in.float("frequency_2_hz")))}
}

// Orbits.

func gravitation(options *members) float64 {
	if options.has("mu_km3_s2") {
		return options.float("mu_km3_s2")
	}
	return sidereon.EarthMuKm3PerS2
}

func cartesian(stated *members) sidereon.CartesianState {
	return sidereon.CartesianState{PositionKm: stated.triple("position_km"), VelocityKmPerS: stated.triple("velocity_km_s")}
}

func cartesianValues(state sidereon.CartesianState) map[string]any {
	return map[string]any{"position_km": state.PositionKm, "velocity_km_s": state.VelocityKmPerS}
}

func elementsFromState(in, options *members) map[string]any {
	elements := must(sidereon.CartesianToClassical(cartesian(in), gravitation(options)))
	return map[string]any{
		"semi_latus_rectum_km": elements.P, "semi_major_axis_km": elements.A, "eccentricity": elements.Ecc, "inclination_rad": elements.Incl,
		"right_ascension_rad": elements.RAAN, "argument_of_perigee_rad": elements.ArgP, "true_anomaly_rad": elements.Nu,
	}
}

func elementsToState(in, options *members) map[string]any {
	return cartesianValues(must(sidereon.ClassicalToCartesian(sidereon.ClassicalElements{
		P: in.float("semi_latus_rectum_km"), Ecc: in.float("eccentricity"), Incl: in.float("inclination_rad"),
		RAAN: in.float("right_ascension_rad"), ArgP: in.float("argument_of_perigee_rad"), Nu: in.float("true_anomaly_rad"),
		OrbitType: sidereon.OrbitEllipticalInclined,
	}, gravitation(options))))
}

func relativeState(in, _ *members) map[string]any {
	state, err := sidereon.RelativeState(cartesian(in.object("chief")), cartesian(in.object("deputy")))
	return cartesianValues(must(state, naming(err, refusal{"", "chief", "ZeroPosition"}, refusal{"", "chief", "ParallelPositionVelocity"})))
}

func collisionProbability(in, options *members) map[string]any {
	object := func(name string) sidereon.ConjunctionState {
		stated := in.object(name)
		state := sidereon.ConjunctionState{PositionKm: stated.triple("position_km"), VelocityKmPerS: stated.triple("velocity_km_s")}
		for i, row := range stated.list("covariance_km2") {
			state.CovarianceKm2[i] = [3]float64(numbers("covariance_km2", row))
		}
		return state
	}
	var method sidereon.PCMethod
	if options.has("method") {
		stated, known := map[string]sidereon.PCMethod{
			"alfano_2005": sidereon.PCMethodAlfano2005, "foster_numerical": sidereon.PCMethodFosterNumerical, "foster_equal_area": sidereon.PCMethodFosterEqualArea,
		}[options.text("method")]
		if !known {
			panic("unknown method")
		}
		method = stated
	}
	found, err := sidereon.CollisionProbability(object("object_1"), object("object_2"), in.float("hard_body_radius_km"), method)
	must(found, naming(err, refusal{"no_solution", "", "encounter frame is undefined"}))
	return map[string]any{"probability": found.PC, "miss_distance_km": found.MissKm, "relative_speed_km_s": found.RelativeSpeedKmPerS}
}

func eclipseStatus(in, _ *members) map[string]any {
	satellite, sun := in.triple("satellite_position_km"), in.triple("sun_position_km")
	label, known := map[sidereon.EclipseStatus]string{
		sidereon.EclipseSunlit: "sunlit", sidereon.EclipsePenumbra: "penumbra", sidereon.EclipseUmbra: "umbra",
	}[must(sidereon.EclipseStatusFor(satellite, sun))]
	if !known {
		panic("unknown eclipse status")
	}
	return map[string]any{"status": label, "shadow_fraction": must(sidereon.EclipseShadowFraction(satellite, sun))}
}

func dopplerRangeRate(in, _ *members) map[string]any {
	stated := in.object("station")
	shift := must(sidereon.ComputeDopplerShift(in.triple("position_km"), in.triple("velocity_km_s"), sidereon.GroundStation{
		LatitudeDeg: stated.float("latitude_deg"), LongitudeDeg: stated.float("longitude_deg"), AltitudeKm: stated.float("altitude_m") / 1000,
	}, timeScales(in), in.float("frequency_hz")))
	return map[string]any{"range_rate_km_s": shift.RangeRateKmS, "doppler_hz": shift.DopplerHz}
}
