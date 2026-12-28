//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon_test

import (
	"encoding/hex"
	"encoding/json"
	"strings"

	sidereon "sidereon.dev/go/v4"
)

// reading gives an error of a reader the kind of a content that does not follow
// its format. An orbit model that fails on the elements read keeps its kind.
func reading(err error) error {
	if err == nil {
		return nil
	}
	refused := classify(err)
	if refused.kind != "propagation" {
		refused = refusal{"parse", "", refused.text}
	}
	return refused
}

// stated returns the value of an optional member, or nil without one.
func stated[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}

func decimal(value *json.Number) any {
	if value == nil {
		return nil
	}
	return must(value.Float64())
}

func readNMEA(in, _ *members) map[string]any {
	log, err := sidereon.ParseNMEA(in.content("log"))
	closing(in, log, err)
	summary := must(log.Summary())
	latitudes, longitudes, altitudes, qualities, satellites := []any{}, []any{}, []any{}, []any{}, []any{}
	coordinate := func(value *sidereon.NMEACoordinate) any {
		if value == nil {
			return nil
		}
		return value.DegreesF64
	}
	for _, sentence := range must(log.SentenceRecords()) {
		fix := sentence.Body.GGA
		if fix == nil {
			continue
		}
		latitudes = append(latitudes, coordinate(fix.Latitude))
		longitudes = append(longitudes, coordinate(fix.Longitude))
		altitudes = append(altitudes, decimal(fix.AltitudeMSLM))
		var quality, used any
		if fix.Quality != nil {
			quality = int64(fix.Quality.Value)
		}
		if fix.SatellitesUsed != nil {
			used = int64(*fix.SatellitesUsed)
		}
		qualities, satellites = append(qualities, quality), append(satellites, used)
	}
	return map[string]any{
		"sentence_count": int64(summary.SentenceCount), "skipped_count": int64(summary.SkipCount),
		"gga_latitude_deg": latitudes, "gga_longitude_deg": longitudes, "gga_altitude_m": altitudes,
		"gga_quality": qualities, "gga_satellites_used": satellites,
	}
}

func writeGGA(in, _ *members) map[string]any {
	second, satellites, quality, decimals := in.float("second_of_day"), uint8(in.integer("satellites_used")), uint32(1), uint8(4)
	hdop, altitude, separation := in.float("hdop"), in.float("altitude_m"), in.float("geoid_separation_m")
	sentence, err := sidereon.WriteNMEAGGAFields(sidereon.NMEAGGAFields{
		Talker: in.text("talker"), Quality: &quality,
		Fix: sidereon.NMEAFixFields{
			UTCSecondsOfDay: &second, Position: &sidereon.NMEAPosition{LatitudeDeg: in.float("latitude_deg"), LongitudeDeg: in.float("longitude_deg")},
			CoordinateDecimals: &decimals, SatellitesUsed: &satellites, HDOP: &hdop, AltitudeMSLM: &altitude, GeoidSeparationM: &separation,
		},
	})
	return map[string]any{"sentence": strings.TrimSpace(must(sentence, naming(err, refusal{"", "latitude_deg", "latitude_deg"}, refusal{"", "longitude_deg", "longitude_deg"})))}
}

func decodeStation(in, _ *members) map[string]any {
	frame := must(hex.DecodeString(in.text("frame_hex")))
	_, _, err := sidereon.DecodeRTCMFrame(frame)
	must(frame, reading(err))
	messages, err := sidereon.DecodeRTCM(frame)
	closing(in, messages, reading(err))
	station := must(messages.StationCoordinates(0))
	values := map[string]any{
		"message_number": int64(station.MessageNumber), "station_id": int64(station.ReferenceStationID),
		"position_m": []float64{station.XM, station.YM, station.ZM}, "antenna_height_m": nil,
	}
	if station.HasAntennaHeight {
		values["antenna_height_m"] = station.AntennaHeightM
	}
	return values
}

func readOEM(in, _ *members) map[string]any {
	message, err := sidereon.ParseOEMKVN(in.content("message"))
	closing(in, message, reading(err))
	segment := must(message.Snapshot()).Segments[0]
	epochs, positions, velocities := []string{}, [][3]float64{}, [][3]float64{}
	for i, state := range must(message.SegmentStates(0)) {
		epochs = append(epochs, segment.States[i].Epoch)
		positions, velocities = append(positions, state.PositionKm), append(velocities, state.VelocityKmPerS)
	}
	return map[string]any{
		"segment_count": int64(must(message.SegmentCount())),
		"object_id":     segment.Metadata.ObjectID, "ref_frame": segment.Metadata.RefFrame, "time_system": segment.Metadata.TimeSystem,
		"epochs": epochs, "positions_km": positions, "velocities_km_s": velocities,
		"covariance_count": int64(len(must(message.SegmentCovariances(0)))),
	}
}

func readOPM(in, _ *members) map[string]any {
	message, err := sidereon.ParseOPMKVN(in.content("message"))
	closing(in, message, reading(err))
	data, state := must(message.Snapshot()), must(message.State())
	values := map[string]any{
		"object_id": data.Metadata.ObjectID, "ref_frame": data.Metadata.RefFrame, "time_system": data.Metadata.TimeSystem,
		"epoch": data.State.Epoch, "position_km": state.PositionKm, "velocity_km_s": state.VelocityKmPerS,
		"mass_kg": nil, "maneuver_count": int64(len(data.Maneuvers)),
	}
	if data.Spacecraft != nil && data.Spacecraft.MassKg != nil {
		values["mass_kg"] = *data.Spacecraft.MassKg
	}
	return values
}

func readCDM(in, _ *members) map[string]any {
	message, err := sidereon.ParseCDMKVN(in.content("message"))
	closing(in, message, reading(err))
	text := func(field sidereon.CDMStringField) any {
		value, present, err := message.StringField(field)
		if must(value, err); !present {
			return nil
		}
		return value
	}
	number := func(value sidereon.OptionalNumber) any {
		if !value.Present {
			return nil
		}
		return value.Value
	}
	scalars, first := must(message.Numbers()), must(message.Object(1))
	return map[string]any{
		"message_id": text(sidereon.CDMMessageID), "tca": text(sidereon.CDMTCA),
		"miss_distance_m": number(scalars.MissDistanceM), "relative_speed_m_s": number(scalars.RelativeSpeedMPerS),
		"collision_probability": number(scalars.CollisionProbability),
		"object_1_name":         text(sidereon.CDMObject1Name), "object_2_name": text(sidereon.CDMObject2Name),
		"object_1_position_km": first.PositionKm, "object_1_velocity_km_s": first.VelocityKmPerS, "object_1_covariance_rtn_m2": first.CovarianceRTN,
	}
}

func readOMM(in, _ *members) map[string]any {
	message, err := sidereon.ParseOMM(in.content("message"))
	closing(in, message, reading(err))
	elements := must(message.Snapshot())
	epoch := elements.Epoch
	values := map[string]any{
		"object_name": stated(elements.ObjectName), "object_id": stated(elements.ObjectID), "norad_cat_id": nil,
		"epoch": []int64{int64(epoch.Year), int64(epoch.Month), int64(epoch.Day), int64(epoch.Hour), int64(epoch.Minute),
			int64(epoch.Second), int64(epoch.Microsecond)},
		"mean_motion_rev_per_day": stated(elements.MeanMotion), "eccentricity": elements.Eccentricity, "inclination_deg": elements.InclinationDeg,
		"right_ascension_deg": elements.RAOfAscNodeDeg, "argument_of_perigee_deg": elements.ArgOfPericenterDeg,
		"mean_anomaly_deg": elements.MeanAnomalyDeg, "bstar": stated(elements.BStar),
	}
	if elements.NORADCatID != nil {
		values["norad_cat_id"] = int64(*elements.NORADCatID)
	}
	return values
}

func readTLE(in, _ *members) map[string]any {
	parsed, err := sidereon.ParseTLE(in.text("line_1"), in.text("line_2"))
	closing(in, parsed, reading(err))
	elements := must(parsed.Metadata())
	return map[string]any{
		"catalog_number": strings.TrimSpace(elements.CatalogNumber), "epoch_year": int64(elements.EpochYear),
		"epoch_day_of_year": elements.EpochDayOfYear, "mean_motion_rev_per_day": elements.MeanMotionRevPerDay,
		"eccentricity": elements.Eccentricity, "inclination_deg": elements.InclinationDeg, "right_ascension_deg": elements.RAANDeg,
		"argument_of_perigee_deg": elements.ArgumentOfPerigeeDeg, "mean_anomaly_deg": elements.MeanAnomalyDeg, "bstar": elements.BStar,
		"checksum_warning_count": int64(len(must(parsed.ChecksumWarnings()))),
	}
}

func pseudoranges(in, options *members) map[string]any {
	epoch := in.integer("epoch_index")
	file := observationFile(in, in.content("observations"))
	policy := sidereon.RINEXPseudorangePolicy{KeepDefaults: true}
	if options.has("signals") {
		signals := options.object("signals")
		for system, letter := range map[sidereon.GNSSSystem]string{
			sidereon.GNSSSystemGPS: "G", sidereon.GNSSSystemGLONASS: "R", sidereon.GNSSSystemGalileo: "E", sidereon.GNSSSystemBeiDou: "C",
			sidereon.GNSSSystemQZSS: "J", sidereon.GNSSSystemNavIC: "I", sidereon.GNSSSystemSBAS: "S",
		} {
			if signals.has(letter) {
				policy.Selections = append(policy.Selections, sidereon.RINEXObservationCodeSelection{System: system, Codes: signals.texts(letter)})
			}
		}
	}
	rows, err := file.PseudorangesWithPolicy(epoch, policy)
	must(rows, naming(err, refusal{"not_found", "", "out of range"}, refusal{"invalid_input", "signals", "signal policy"}))
	satellites, ranges := []string{}, []float64{}
	for _, row := range rows {
		satellites, ranges = append(satellites, row.SatelliteID), append(ranges, row.PseudorangeM)
	}
	return map[string]any{"satellites": satellites, "pseudoranges_m": ranges}
}

func clockValue(in, _ *members) map[string]any {
	satellite, epoch := in.text("satellite"), instant(in, "time")
	product, err := sidereon.ParseRINEXClock(in.content("product"))
	closing(in, product, reading(err))
	bias, available, err := product.BiasAtEpoch(satellite, epoch)
	if must(bias, err); !available {
		refuse(refusal{"not_found", "", "no clock at this time"})
	}
	return map[string]any{"clock_s": bias}
}

func ionexSlantDelay(in, options *members) map[string]any {
	epoch := instant(in, "time")
	latitude, longitude := in.float("latitude_deg"), in.float("longitude_deg")
	azimuth, elevation, frequency := in.float("azimuth_deg"), in.float("elevation_deg"), in.float("frequency_hz")
	product, err := sidereon.ParseIONEX(in.content("product"))
	closing(in, product, reading(err))
	outside := refusal{"not_found", "", "out of coverage"}
	if !options.has("coverage") {
		delay, _, err := product.SlantDelayAtInstant(latitude, longitude, azimuth, elevation, epoch, frequency)
		return map[string]any{"delay_m": must(delay, naming(err, outside))}
	}
	coverage, known := map[string]sidereon.IONEXCoveragePolicy{
		"strict": sidereon.IONEXCoveragePolicyStrict, "hold": sidereon.IONEXCoveragePolicyHold,
	}[options.text("coverage")]
	if !known {
		panic("unknown coverage")
	}
	found, err := product.SlantDelayAtInstantWithPolicy(latitude, longitude, azimuth, elevation, epoch, frequency, sidereon.IONEXSlantPolicyFromCoverage(coverage))
	if must(found, naming(err, outside)); !found.IsOK {
		refuse(refusal{"no_solution", "", found.Message})
	}
	return map[string]any{"delay_m": found.Evaluation.DelayM}
}
