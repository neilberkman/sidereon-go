//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon_test

import (
	"errors"
	"fmt"
	"strings"
	"time"

	sidereon "sidereon.dev/go/v4"
)

// caseAdapters has one adapter for each call of CALLS.md. A nil adapter stands
// for a call that the package has no function for.
var caseAdapters = map[string]caseAdapter{
	"spp.solve_rinex":                   solveRINEX,
	"spp.solve_assembled":               solveAssembled,
	"spp.solve_rows":                    solveRows,
	"fde.solve_rows":                    solveRowsWithExclusion,
	"static.solve":                      solveStatic,
	"dop.from_line_of_sight":            dopOfLines,
	"rinex_obs.pseudoranges":            pseudoranges,
	"combinations.ionosphere_free":      ionosphereFree,
	"velocity.solve_doppler":            solveDoppler,
	"velocity.doppler_to_range_rate":    rangeRateOfDoppler,
	"raim.check":                        checkResiduals,
	"raim.chi2_inv":                     chiSquareQuantile,
	"sp3.read":                          readSP3,
	"sp3.position":                      positionSP3,
	"sp3.merge":                         mergeSP3,
	"rinex_clock.value":                 clockValue,
	"broadcast.read":                    readBroadcast,
	"broadcast.position":                positionBroadcast,
	"bias.code_osb":                     codeOSB,
	"bias.code_dcb":                     codeDCB,
	"bias.phase_osb":                    phaseOSB,
	"ionosphere.klobuchar_delay":        klobucharDelay,
	"ionosphere.galileo_nequick_delay":  galileoNequickDelay,
	"ionex.slant_delay":                 ionexSlantDelay,
	"troposphere.zenith_delay":          zenithDelay,
	"troposphere.slant_delay":           slantDelay,
	"time.scale_offset":                 scaleOffset,
	"time.scales":                       resolvedScales,
	"time.j2000_seconds":                j2000Seconds,
	"time.to_gnss_week":                 toGNSSWeek,
	"time.from_gnss_week":               fromGNSSWeek,
	"time.parse_iso8601":                parseISO8601,
	"time.format_iso8601":               formatISO8601,
	"frames.teme_to_gcrs":               temeToGCRS,
	"frames.gcrs_to_itrs":               gcrsToITRS,
	"frames.itrs_to_gcrs":               itrsToGCRS,
	"frames.sidereal_time":              siderealTime,
	"geodetic.to_itrf":                  geodeticToITRF,
	"geodetic.from_itrf":                geodeticFromITRF,
	"geodesic.inverse":                  inverseGeodesic,
	"geodesic.direct":                   directGeodesic,
	"geoid.undulation":                  geoidUndulation,
	"sgp4.propagate":                    propagateTLE,
	"sgp4.propagate_minutes":            propagateTLEMinutes,
	"passes.look_angle":                 lookAngle,
	"passes.find":                       findPasses,
	"passes.find_elements":              findElementPasses,
	"propagation.state":                 propagateState,
	"propagation.covariance":            propagateCovariance,
	"elements.from_state":               elementsFromState,
	"elements.to_state":                 elementsToState,
	"relative.state":                    relativeState,
	"conjunction.collision_probability": collisionProbability,
	"almanac.seasons":                   almanacSeasons,
	"quality.check_solution":            checkSolution,
	"events.eclipse_status":             eclipseStatus,
	"doppler.range_rate":                dopplerRangeRate,
	"nmea.read":                         readNMEA,
	"nmea.write_gga":                    writeGGA,
	"rtcm.decode_station":               decodeStation,
	"oem.read":                          readOEM,
	"opm.read":                          readOPM,
	"cdm.read":                          readCDM,
	"omm.read":                          readOMM,
	"tle.read":                          readTLE,
}

// classify returns the kind and the field of a refusal of the package.
func classify(err error) refusal {
	refused := refusal{text: err.Error()}
	var stated refusal
	if errors.As(err, &stated) {
		return stated
	}
	var status *sidereon.StatusError
	if errors.As(err, &status) {
		switch status.Code {
		case sidereon.StatusNullPointer, sidereon.StatusInvalidArgument, sidereon.StatusInvalidToken:
			refused.kind = "invalid_input"
		case sidereon.StatusSP3Parse:
			refused.kind = "parse"
		case sidereon.StatusSolve:
			refused.kind = "no_solution"
		case sidereon.StatusUT1OutsideCoverage:
			refused.kind = "unsupported"
		}
		if status.SGP4 != nil {
			switch status.SGP4.Kind {
			case sidereon.SGP4ErrorInvalidInput:
				refused.kind = "invalid_input"
			case sidereon.SGP4ErrorInvalidTLE:
				refused.kind = "parse"
			default:
				refused.kind = "propagation"
			}
		}
		if status.Bias != nil {
			refused.field = string(status.Bias.Field)
		}
	}
	var engine *sidereon.EngineError
	if errors.As(err, &engine) {
		if field := engine.TypedFields["field"]; field.Kind == sidereon.EngineJSONString {
			refused.field = field.String
		}
	}
	var quality *sidereon.QualityError
	if errors.As(err, &quality) {
		refused.kind = "invalid_input"
		switch quality.Kind {
		case sidereon.QualityErrorMissingVariances, sidereon.QualityErrorInvalidVariance:
			refused.field = "variances_m2"
		case sidereon.QualityErrorInvalidWeight:
			refused.field = "weights"
		case sidereon.QualityErrorInvalidProbability:
			refused.field = "p_fa"
		case sidereon.QualityErrorInvalidSystemCount:
			refused.field = "system_count"
		case sidereon.QualityErrorInvalidResiduals:
			refused.field = "residuals_m"
		case sidereon.QualityErrorSingularGeometry:
			refused.kind = "no_solution"
		}
	}
	return refused
}

// naming gives a refusal the kind and the name that CALLS.md has for it. The text
// of each refusal is a part of the text of the package, or the name it has for
// the input. An empty kind keeps the one of classify.
func naming(err error, names ...refusal) error {
	if err == nil {
		return nil
	}
	refused := classify(err)
	for _, name := range names {
		if strings.Contains(refused.text, name.text) || refused.field == name.text {
			refused.field = name.field
			if name.kind != "" {
				refused.kind = name.kind
			}
			break
		}
	}
	return refused
}

// duplicate is how a solve refuses two observations of a satellite.
var duplicate = refusal{"invalid_input", "observations", "observed more than once"}

// withoutSet is how a solve refuses rows for which nothing states a GPS set.
var withoutSet = refusal{"invalid_input", "klobuchar", "klobuchar: missing"}

// Times.

func civil(stated *members) sidereon.CalendarDateTime {
	fields := stated.floats("civil")
	return sidereon.CalendarDateTime{
		Year: int32(fields[0]), Month: uint8(fields[1]), Day: uint8(fields[2]),
		Hour: uint8(fields[3]), Minute: uint8(fields[4]), Second: stated.float("second"),
	}
}

func timeScale(label string) sidereon.TimeScale {
	for scale, name := range map[sidereon.TimeScale]string{
		sidereon.UTC: "UTC", sidereon.TAI: "TAI", sidereon.TT: "TT", sidereon.TCG: "TCG", sidereon.TDB: "TDB", sidereon.TCB: "TCB",
		sidereon.GPST: "GPST", sidereon.GST: "GST", sidereon.BDT: "BDT", sidereon.GLONASST: "GLONASST", sidereon.QZSST: "QZSST",
	} {
		if name == label {
			return scale
		}
	}
	panic("unknown time scale " + label)
}

func instant(in *members, name string) sidereon.ClockEpoch {
	stated := in.object(name)
	scale := timeScale(stated.text("scale"))
	if stated.has("unix_us") {
		return must(sidereon.InstantFromUTCUnixMicroseconds(scale, int64(stated.integer("unix_us"))))
	}
	fields := civil(stated)
	fields.Scale = scale
	return must(sidereon.InstantFromCalendar(fields))
}

func utcTime(in *members, name string) time.Time {
	return time.UnixMicro(must(instant(in, name).UTCUnixMicroseconds())).UTC()
}

// secondAndDay returns the second of the day and the fractional day of the year in
// the scale of the instant.
func secondAndDay(epoch sidereon.ClockEpoch) (second, day float64) {
	calendar := must(epoch.Calendar())
	_, day, err := epoch.DayOfYear()
	must(day, err)
	return float64(calendar.Hour)*3600 + float64(calendar.Minute)*60 + calendar.Second, day
}

// Positioning.

func navigation(in *members, content []byte) *sidereon.BroadcastEphemeris {
	broadcast, err := sidereon.ParseBroadcastEphemeris(content)
	return closing(in, broadcast, reading(err))
}

func weather(options *members, pressureHPA, temperatureK, humidity *float64) {
	if options.has("weather") {
		stated := options.object("weather")
		*pressureHPA, *temperatureK, *humidity = stated.float("pressure_hpa"), stated.float("temperature_k"), stated.float("relative_humidity")
	}
}

func robust(options *members, enabled *bool, config *sidereon.SPPRobustConfig) {
	if !options.has("robust") {
		return
	}
	stated := options.object("robust")
	*enabled = true
	if stated.has("huber_k") {
		config.HuberK, config.HasHuberK = stated.float("huber_k"), true
	}
	if stated.has("scale_floor_m") {
		config.ScaleFloorM = stated.float("scale_floor_m")
	}
	if stated.has("max_outer") {
		config.MaxOuter = stated.integer("max_outer")
	}
	if stated.has("outer_tol_m") {
		config.OuterToleranceM = stated.float("outer_tol_m")
	}
}

func troposphereModel(options *members) sidereon.TroposphereModel {
	if options.has("troposphere_model") {
		switch label := options.text("troposphere_model"); label {
		case "saastamoinen_niell":
			return sidereon.TroposphereSaastamoinenNiell
		case "rtklib":
			return sidereon.TroposphereRTKLIB
		default:
			panic("unknown troposphere model " + label)
		}
	}
	return 0
}

func solvePolicy(options *members) sidereon.SPPSolvePolicy {
	var policy sidereon.SPPSolvePolicy
	if options.has("max_pdop") {
		policy.Validation.HasMaxPDOP, policy.Validation.MaxPDOP = true, options.float("max_pdop")
	}
	if options.has("max_gdop") {
		policy.Validation.HasMaxGDOP, policy.Validation.MaxGDOP = true, options.float("max_gdop")
	}
	return policy
}

func initialGuess(options *members, guess *[4]float64) bool {
	if !options.has("initial_position_m") {
		return false
	}
	position := options.triple("initial_position_m")
	*guess = [4]float64{position[0], position[1], position[2], 0}
	return true
}

func rinexOptions(options *members) *sidereon.RINEXSPPOptionsV3 {
	var stated sidereon.RINEXSPPOptionsV3
	base := &stated.Base
	if options.has("ionosphere") {
		base.HasIonosphere, base.Ionosphere = true, options.on("ionosphere")
	}
	if options.has("troposphere") {
		base.HasTroposphere, base.Troposphere = true, options.on("troposphere")
	}
	weather(options, &base.PressureHPA, &base.TemperatureK, &base.RelativeHumidity)
	robust(options, &base.RobustEnabled, &base.Robust)
	base.Models.TroposphereModel = troposphereModel(options)
	base.InitialGuessEnabled = initialGuess(options, &base.InitialGuess)
	if options.has("galileo_ionosphere") {
		switch label := options.text("galileo_ionosphere"); label {
		case "gps_klobuchar":
			base.GalileoIonosphere, base.HasGalileoIonosphere = sidereon.GalileoGPSKlobuchar, true
		case "nequick_g":
			base.GalileoIonosphere = sidereon.GalileoNeQuickG
		default:
			panic("unknown Galileo ionosphere " + label)
		}
	}
	if options.has("satellites") {
		stated.Satellites = options.texts("satellites")
	}
	return &stated
}

func solutionValues(in *members, handle *sidereon.SPPSolutionHandle) map[string]any {
	values := positionValues(must(handle.Solution()))
	rejected := []string{}
	for _, row := range must(handle.RejectedSatellites()) {
		rejected = append(rejected, row.SatelliteID)
	}
	values["rejected_satellites"] = rejected
	return values
}

// ionosphereModels has the name of each model in CALLS.md.
var ionosphereModels = map[sidereon.AppliedIonosphere]string{
	sidereon.AppliedIonosphereGPSKlobuchar: "gps_klobuchar", sidereon.AppliedIonosphereBeiDouKlobuchar: "beidou_klobuchar",
	sidereon.AppliedIonosphereNeQuickG: "nequick_g",
}

func letterOfSystem(system sidereon.GNSSSystem) string {
	for letter, one := range systemOfLetter {
		if one == system {
			return letter
		}
	}
	panic("unknown system")
}

func positionValues(solution sidereon.SPPSolution) map[string]any {
	models := map[string]any{}
	for _, row := range solution.IonosphereModels {
		models[letterOfSystem(row.System)] = ionosphereModels[row.Model]
	}
	values := map[string]any{
		"residual_rms_m": solution.ResidualRMSM, "ionosphere_models": models,
		"position_m": solution.PositionM, "clock_s": solution.ReceiverClockS,
		"used_satellites": solution.UsedSatelliteIDs, "residuals_m": solution.ResidualsM,
		"gdop": nil, "pdop": nil,
		"converged": solution.Metadata.Converged, "ionosphere_applied": solution.Metadata.IonosphereApplied,
		"troposphere_applied": solution.Metadata.TroposphereApplied, "redundancy": solution.Metadata.Redundancy,
	}
	if solution.DOP != nil {
		values["gdop"], values["pdop"] = solution.DOP.GDOP, solution.DOP.PDOP
	}
	if solution.Geodetic != nil {
		values["latitude_longitude_rad"] = []float64{solution.Geodetic.LatitudeRad, solution.Geodetic.LongitudeRad}
		values["height_m"] = solution.Geodetic.HeightM
	}
	return values
}

func observationFile(in *members, content []byte) *sidereon.RINEXObservation {
	observations, err := sidereon.ParseRINEXObservation(content)
	return closing(in, observations, reading(err))
}

func solveRINEX(in, options *members) map[string]any {
	observationText, navigationText := in.content("observations"), in.content("navigation")
	epoch, policy, stated := in.integer("epoch_index"), solvePolicy(options), rinexOptions(options)
	observations, broadcast := observationFile(in, observationText), navigation(in, navigationText)
	solved, err := sidereon.SolveSPPFromRINEXObsV3(broadcast, observations, stated, true, &policy)
	closing(in, solved, err)
	for i := range must(solved.Count()) {
		if must(solved.Epoch(i)).Index == epoch {
			solution, err := solved.Solution(i)
			return solutionValues(in, closing(in, solution, naming(err, refusal{"invalid_input", "", "invalid SPP input"})))
		}
	}
	refuse(refusal{"not_found", "", fmt.Sprintf("no epoch %d", epoch)})
	return nil
}

func solveAssembled(in, options *members) map[string]any {
	observationText, navigationText := in.content("observations"), in.content("navigation")
	epoch, policy, stated := in.integer("epoch_index"), solvePolicy(options), rinexOptions(options)
	observations, broadcast := observationFile(in, observationText), navigation(in, navigationText)
	assembled, err := sidereon.SPPInputsFromRINEXObsV3(observations, broadcast, stated)
	closing(in, assembled, err)
	for i := range must(assembled.Count()) {
		if must(assembled.Epoch(i)).Index == epoch {
			inputs := must(assembled.EpochInputsV3(i))
			if options.has("max_pdop") || options.has("max_gdop") {
				inputs.Base.Policy = policy
			}
			solution, err := sidereon.SolveSPPV3(sidereon.EphemerisSourceFromBroadcast(broadcast), inputs)
			return solutionValues(in, closing(in, solution, naming(err, refusal{"invalid_input", "", "invalid SPP input"})))
		}
	}
	refuse(refusal{"not_found", "", fmt.Sprintf("no epoch %d", epoch)})
	return nil
}

func coefficients(options *members, name string) (alpha, beta [4]float64) {
	stated := options.object(name)
	return [4]float64(stated.floats("alpha")), [4]float64(stated.floats("beta"))
}

// rowInputs adds the time and the observations of one epoch to its options.
func rowInputs(in *members, inputs sidereon.SPPInputsV3) sidereon.SPPInputsV3 {
	receive := instant(in, "time")
	config := &inputs.Base.Base
	config.TRxJ2000S = must(receive.J2000Seconds())
	config.TRxSecondOfDayS, config.DayOfYear = secondAndDay(receive)
	for _, row := range in.objects("observations") {
		config.Observations = append(config.Observations, sidereon.SPPObservation{SatelliteID: row.text("satellite"), PseudorangeM: row.float("pseudorange_m")})
	}
	return inputs
}

func rowOptions(options *members) sidereon.SPPInputsV3 {
	config := must(sidereon.DefaultSPPConfig())
	if options.has("ionosphere") {
		config.Ionosphere = options.on("ionosphere")
	}
	if options.has("troposphere") {
		config.Troposphere = options.on("troposphere")
	}
	weather(options, &config.PressureHPA, &config.TemperatureK, &config.RelativeHumidity)
	initialGuess(options, &config.InitialGuess)
	config.Models.TroposphereModel = troposphereModel(options)
	if options.has("klobuchar") {
		config.KlobucharAlpha, config.KlobucharBeta = coefficients(options, "klobuchar")
	}
	inputs := sidereon.SPPInputsV3{Base: sidereon.SPPInputsV2{Base: config, Policy: solvePolicy(options)}}
	robust(options, &inputs.Base.RobustEnabled, &inputs.Base.Robust)
	if options.has("beidou_klobuchar") {
		inputs.Base.BeidouKlobucharEnabled = true
		inputs.Base.BeidouKlobucharAlpha, inputs.Base.BeidouKlobucharBeta = coefficients(options, "beidou_klobuchar")
	}
	if options.has("galileo_nequick") {
		set := options.triple("galileo_nequick")
		inputs.GalileoNeQuickEnabled = true
		inputs.GalileoNeQuick = sidereon.GalileoNeQuickCoeffs{AI0: set[0], AI1: set[1], AI2: set[2]}
	}
	if options.has("galileo_ionosphere") {
		if label := options.text("galileo_ionosphere"); label != "gps_klobuchar" {
			panic("unknown Galileo ionosphere " + label)
		}
		inputs.GalileoNeQuickEnabled = true
		inputs.GalileoNeQuick = must(sidereon.GalileoUsesGPSKlobuchar())
	}
	if options.has("glonass_channels") {
		for _, row := range options.objects("glonass_channels") {
			inputs.Base.GLONASSChannels = append(inputs.Base.GLONASSChannels, sidereon.GLONASSChannel{Slot: uint8(row.integer("slot")), Channel: int8(row.integer("channel"))})
		}
	}
	return inputs
}

func solveRows(in, options *members) map[string]any {
	inputs := rowInputs(in, rowOptions(options))
	broadcast := navigation(in, in.content("navigation"))
	solution, err := sidereon.SolveSPPV3(sidereon.EphemerisSourceFromBroadcast(broadcast), inputs)
	return solutionValues(in, closing(in, solution, naming(err, duplicate, withoutSet)))
}

func solveRowsWithExclusion(in, options *members) map[string]any {
	inputs := rowInputs(in, rowOptions(options))
	var stated sidereon.FDEOptions
	if options.has("p_fa") {
		stated.HasPFA, stated.PFA = true, options.float("p_fa")
	}
	if options.has("max_exclusions") {
		count := uint64(options.integer("max_exclusions"))
		stated.MaxExclusions = &count
	}
	if options.has("max_exclusion_rms_m") {
		limit := options.float("max_exclusion_rms_m")
		stated.MaxExclusionRMSM = &limit
	}
	broadcast := navigation(in, in.content("navigation"))
	result, err := sidereon.SolveFDEBroadcastV2(broadcast, inputs, stated)
	closing(in, result, naming(err, duplicate))
	values := positionValues(must(result.Solution()))
	values["excluded_satellites"] = must(result.Diagnostics()).ExcludedSatelliteIDs
	test, _, err := result.AcceptedRAIM()
	values["fault_detected"] = must(test, err).FaultDetected
	return values
}

func solveStatic(in, options *members) map[string]any {
	epochs, common := []sidereon.StaticPositionEpochV3{}, rowOptions(options)
	// The start and the robust weighting hold for the whole solve.
	shared := sidereon.StaticPositionOptions{RobustEnabled: common.Base.RobustEnabled, Robust: common.Base.Robust}
	common.Base.RobustEnabled, common.Base.Robust, common.Base.Base.InitialGuess = false, sidereon.SPPRobustConfig{}, [4]float64{}
	for _, stated := range in.objects("epochs") {
		epochs = append(epochs, sidereon.StaticPositionEpochV3{Inputs: rowInputs(stated, common)})
	}
	if options.has("initial_position_m") {
		shared.InitialPositionM = options.triple("initial_position_m")
	}
	broadcast := navigation(in, in.content("navigation"))
	solution, kind, err := sidereon.SolveStaticPositionBroadcastV3(broadcast, epochs, &shared)
	if err != nil {
		switch kind {
		case sidereon.StaticPositionErrorEmptyEpochs:
			err = refusal{"invalid_input", "epochs", err.Error()}
		case sidereon.StaticPositionErrorDuplicateObservation:
			err = refusal{"invalid_input", "observations", err.Error()}
		case sidereon.StaticPositionErrorTooFewMeasurements, sidereon.StaticPositionErrorSingular:
			err = refusal{"no_solution", "", err.Error()}
		}
	}
	closing(in, solution, err)
	clocks, used := []float64{}, make([][]string, len(epochs))
	for _, clock := range must(solution.ClockBiases()) {
		clocks = append(clocks, clock.ClockS)
	}
	for _, row := range must(solution.Residuals()) {
		used[row.EpochIndex] = append(used[row.EpochIndex], row.SatelliteID)
	}
	return map[string]any{"position_m": must(solution.Position()), "clocks_s": clocks, "used_satellites": used}
}

func solveDoppler(in, options *members) map[string]any {
	var rows []sidereon.VelocityObservation
	for _, row := range in.objects("observations") {
		stated := sidereon.VelocityObservation{SatelliteID: row.text("satellite"), Value: row.float("doppler_hz"), CarrierHz: row.float("carrier_hz")}
		if row.has("satellite_clock_drift_s_s") {
			stated.SatelliteClockDrift = row.float("satellite_clock_drift_s_s")
		}
		rows = append(rows, stated)
	}
	stated := sidereon.VelocityOptions{Observable: sidereon.VelocityObservableDoppler}
	if options.has("light_time") {
		stated.HasLightTime, stated.LightTime = true, options.on("light_time")
	}
	if options.has("sagnac") {
		stated.HasSagnac, stated.Sagnac = true, options.on("sagnac")
	}
	position, receive := in.triple("receiver_position_m"), must(instant(in, "time").J2000Seconds())
	broadcast := navigation(in, in.content("navigation"))
	solution, err := sidereon.SolveVelocityBroadcast(broadcast, rows, position, receive, &stated)
	closing(in, solution, naming(err, refusal{"", "carrier_hz", "carrier"}, refusal{"invalid_input", "observations", "invalid observation"}))
	return map[string]any{
		"velocity_m_s": must(solution.Velocity()), "speed_m_s": must(solution.Speed()), "clock_drift_s_s": must(solution.ClockDrift()),
		"used_satellites": must(solution.UsedSatelliteIDs()), "residuals_m_s": must(solution.Residuals()),
	}
}

func checkResiduals(in, options *members) map[string]any {
	input := sidereon.RAIMInput{SatelliteIDs: in.texts("satellites"), ResidualsM: in.floats("residuals_m")}
	if in.has("variances_m2") {
		input.VariancesM2 = in.floats("variances_m2")
	}
	var stated sidereon.RAIMOptions
	if options.has("p_fa") {
		stated.HasPFA, stated.PFA = true, options.float("p_fa")
	}
	if options.has("weights") {
		switch label := options.text("weights"); label {
		case "solution":
			stated.WeightsMode = sidereon.FDEWeightsSolution
		case "unit":
			stated.WeightsMode = sidereon.FDEWeightsUnit
		default:
			panic("unknown weights " + label)
		}
	}
	if options.has("satellite_weights") {
		stated.WeightsMode, stated.Weights = sidereon.FDEWeightsBySatellite, map[string]float64{}
		weights := options.object("satellite_weights")
		for name := range weights.values {
			stated.Weights[name] = weights.float(name)
		}
	}
	if options.has("system_count") {
		stated.SystemsEnabled, stated.Systems = true, int64(options.integer("system_count"))
	}
	result, _, err := sidereon.RAIM(input, stated)
	must(result, err)
	values := map[string]any{
		"fault_detected": result.FaultDetected, "test_statistic": result.TestStatistic, "threshold": nil,
		"degrees_of_freedom": result.DOF, "testable": result.Testable, "worst_satellite": nil,
	}
	if result.HasThreshold {
		values["threshold"] = result.Threshold
	}
	if result.HasWorstSatellite {
		values["worst_satellite"] = result.WorstSatellite
	}
	return values
}

func rangeRateOfDoppler(in, _ *members) map[string]any {
	value, err := sidereon.DopplerToRangeRate(in.float("doppler_hz"), in.float("carrier_hz"))
	return map[string]any{"range_rate_m_s": must(value, naming(err, refusal{"", "carrier_hz", "carrier_hz"}))}
}

func checkSolution(in, options *members) map[string]any {
	values := sidereon.SolutionValues{PositionECEFM: in.triple("position_m"), ResidualsM: in.floats("residuals_m")}
	if in.has("pdop") {
		values.HasPDOP, values.PDOP = true, in.float("pdop")
	}
	if in.has("gdop") {
		values.HasSingleClockGDOP, values.SingleClockGDOP = true, in.float("gdop")
	}
	var limits sidereon.SolutionValidationOptions
	if options.has("max_pdop") {
		limits.HasMaxPDOP, limits.MaxPDOP = true, options.float("max_pdop")
	}
	if options.has("max_gdop") {
		limits.HasMaxGDOP, limits.MaxGDOP = true, options.float("max_gdop")
	}
	if err := sidereon.ValidateSolutionValues(values, limits); err != nil {
		refuse(naming(err, refusal{"no_solution", "", "exceeds the configured limit"}, refusal{"no_solution", "", "geometry is rank deficient"}, refusal{"no_solution", "", "plausibl"}))
	}
	return map[string]any{"accepted": true}
}

func chiSquareQuantile(in, _ *members) map[string]any {
	return map[string]any{"quantile": must(sidereon.ChiSquareInverse(in.float("probability"), uint64(in.integer("degrees_of_freedom"))))}
}

// Precise orbits.

func productSP3(in *members, content []byte) *sidereon.SP3 {
	product, err := sidereon.LoadSP3(content)
	return closing(in, product, err)
}

func readSP3(in, _ *members) map[string]any {
	product := productSP3(in, in.content("product"))
	satellites := []string{}
	for _, row := range must(product.Coverage()).Satellites {
		if row.Positions.Epochs != 0 {
			satellites = append(satellites, row.Satellite)
		}
	}
	scale, stated, err := product.QueryTimeScale()
	values := map[string]any{"epoch_count": int64(must(product.EpochCount())), "satellites": satellites, "time_scale": nil}
	if must(stated, err) {
		values["time_scale"] = must(sidereon.TimeScaleLabel(scale))
	}
	header := must(product.Header())
	values["agency"], values["coordinate_system"], values["epoch_interval_s"] = header.Agency, header.CoordinateSystem, header.EpochIntervalS
	values["skipped_records"] = int64(must(product.SkippedRecords()))
	return values
}

func stateValues(state sidereon.SP3State) map[string]any {
	values := map[string]any{"position_m": state.PositionM, "clock_s": nil}
	if state.HasClock {
		values["clock_s"] = state.ClockS
	}
	return values
}

func positionSP3(in, _ *members) map[string]any {
	satellite := in.text("satellite")
	query, err := sidereon.ExactEpochQueryFromBinaryJ2000Seconds(must(instant(in, "time").J2000Seconds()))
	closing(in, query, err)
	product := productSP3(in, in.content("product"))
	state, err := product.StateAt(query, satellite)
	return stateValues(must(state, naming(err, refusal{"not_found", "", "unknown satellite"}, refusal{"not_found", "", "epoch out of range"})))
}

var systemOfLetter = map[string]sidereon.GNSSSystem{
	"G": sidereon.GNSSSystemGPS, "R": sidereon.GNSSSystemGLONASS, "E": sidereon.GNSSSystemGalileo, "C": sidereon.GNSSSystemBeiDou,
	"J": sidereon.GNSSSystemQZSS, "I": sidereon.GNSSSystemNavIC, "S": sidereon.GNSSSystemSBAS,
}

func mergeSP3(in, options *members) map[string]any {
	var products []*sidereon.SP3
	for _, file := range in.objects("products") {
		products = append(products, productSP3(in, fileContent(file)))
	}
	satellite, epoch := "", 0
	if in.has("sample") {
		sample := in.object("sample")
		satellite, epoch = sample.text("satellite"), sample.integer("epoch_index")
	}
	stated := must(sidereon.NewSP3MergeOptions())
	if options.has("position_tolerance_m") {
		stated.PositionToleranceM = options.float("position_tolerance_m")
	}
	if options.has("clock_tolerance_s") {
		stated.ClockToleranceS = options.float("clock_tolerance_s")
	}
	if options.has("min_agree") {
		stated.MinAgree = options.integer("min_agree")
	}
	if options.has("clock_min_common") {
		stated.ClockMinCommon = options.integer("clock_min_common")
	}
	if options.has("combine") {
		mode, known := map[string]sidereon.SP3MergeCombine{
			"mean": sidereon.SP3MergeCombineMean, "median": sidereon.SP3MergeCombineMedian, "precedence": sidereon.SP3MergeCombinePrecedence,
		}[options.text("combine")]
		if !known {
			panic("unknown combine mode")
		}
		stated.Combine = mode
	}
	if options.has("precedence_scope") {
		scope, known := map[string]sidereon.SP3MergePrecedenceScope{
			"cell": sidereon.SP3MergePrecedenceCell, "satellite_arc": sidereon.SP3MergePrecedenceSatelliteArc,
		}[options.text("precedence_scope")]
		if !known {
			panic("unknown precedence scope")
		}
		stated.PrecedenceScope = scope
	}
	if options.has("outlier_reject") {
		limits := options.object("outlier_reject")
		stated.OutlierRejectEnabled = true
		stated.OutlierRejectPositionTolerance, stated.OutlierRejectClockTolerance = limits.float("position_tolerance_m"), limits.float("clock_tolerance_s")
	}
	if options.has("target_epoch_interval_s") {
		stated.TargetEpochIntervalEnabled, stated.TargetEpochIntervalS = true, options.float("target_epoch_interval_s")
	}
	if options.has("systems") {
		stated.Systems = []sidereon.GNSSSystem{}
		for _, letter := range options.texts("systems") {
			system, known := systemOfLetter[letter]
			if !known {
				panic("unknown system " + letter)
			}
			stated.Systems = append(stated.Systems, system)
		}
	}
	combined, report, err := sidereon.MergeSP3(products, &stated)
	closing(in, combined, naming(err, refusal{"", "systems", "SP3MergeOptions.Systems"}, refusal{"", "outlier_reject", "outlier"},
		refusal{"", "precedence_scope", "PrecedenceScope"}, refusal{"", "precedence_scope", "precedence"}, refusal{"", "min_agree", "minimum agreement"}, refusal{"", "clock_min_common", "minimum common clock"},
		refusal{"", "position_tolerance_m", "position tolerance"}, refusal{"", "clock_tolerance_s", "clock tolerance"},
		refusal{"", "target_epoch_interval_s", "target_epoch_interval_s"}))
	closing(in, report, nil)
	values := map[string]any{}
	if in.has("sample") {
		state, err := combined.State(satellite, epoch)
		values = stateValues(must(state, naming(err, refusal{"not_found", "", "unknown satellite"})))
	}
	values["epoch_count"], values["satellites"] = int64(must(combined.EpochCount())), must(combined.Satellites())
	for name, kind := range map[string]sidereon.SP3MergeFlagKind{
		"single_source_count": sidereon.SP3MergeFlagSingleSource, "quarantined_count": sidereon.SP3MergeFlagQuarantined,
		"position_outlier_count": sidereon.SP3MergeFlagPositionOutlier, "clock_outlier_count": sidereon.SP3MergeFlagClockOutlier,
	} {
		values[name] = int64(must(report.FlagCount(kind)))
	}
	return values
}

// Broadcast ephemerides.

func readBroadcast(in, _ *members) map[string]any {
	broadcast := navigation(in, in.content("navigation"))
	leap, stated, err := broadcast.LeapSeconds()
	must(leap, err)
	ionosphere := must(broadcast.IonosphereCorrections())
	values := map[string]any{
		"record_count": int64(must(broadcast.RecordCount())), "glonass_record_count": int64(len(must(broadcast.GLONASSRecords()))),
		"leap_seconds": nil, "gps_klobuchar": nil, "beidou_klobuchar": nil, "galileo_nequick": nil,
	}
	if stated && leap == float64(int64(leap)) {
		values["leap_seconds"] = int64(leap)
	}
	if ionosphere.GPSPresent {
		values["gps_klobuchar"] = map[string]any{"alpha": ionosphere.GPSAlpha, "beta": ionosphere.GPSBeta}
	}
	if ionosphere.BeiDouPresent {
		values["beidou_klobuchar"] = map[string]any{"alpha": ionosphere.BeiDouAlpha, "beta": ionosphere.BeiDouBeta}
	}
	if ionosphere.GalileoPresent {
		values["galileo_nequick"] = []float64{ionosphere.GalileoAI0, ionosphere.GalileoAI1, ionosphere.GalileoAI2}
	}
	channels := []map[string]any{}
	for _, row := range must(broadcast.GLONASSFrequencyChannels()) {
		channels = append(channels, map[string]any{"slot": int64(row.Slot), "channel": int64(row.Channel)})
	}
	values["glonass_channels"] = channels
	return values
}

func positionBroadcast(in, _ *members) map[string]any {
	satellite, at := in.text("satellite"), must(instant(in, "time").J2000Seconds())
	position, clock, present, err := navigation(in, in.content("navigation")).ObservableState(satellite, at)
	must(position, naming(err, refusal{"not_found", "", "no ephemeris"}))
	if !present {
		refuse(refusal{"not_found", "", "no record for " + satellite})
	}
	return map[string]any{"position_m": position, "clock_s": clock}
}

// Biases.

func biasEpoch(in *members) sidereon.BiasEpoch {
	fields := civil(in.object("time"))
	day := must(sidereon.DataDayOfYear(int(fields.Year), fields.Month, fields.Day))
	return sidereon.BiasEpoch{Year: fields.Year, DayOfYear: day, SecondOfDay: uint32(fields.Hour)*3600 + uint32(fields.Minute)*60 + uint32(fields.Second)}
}

func biasValue(found sidereon.BiasLookup) float64 {
	switch found.Status {
	case sidereon.BiasLookupAvailable:
	case sidereon.BiasLookupAbsent:
		refuse(refusal{"not_found", "", "no bias at this time"})
	case sidereon.BiasLookupUnsupportedScale:
		refuse(refusal{"invalid_input", "time_scale", "another scale than that of the product"})
	default:
		refuse(refusal{"no_solution", "", fmt.Sprintf("lookup status %d", found.Status)})
	}
	return found.Value
}

func codeOSB(in, options *members) map[string]any {
	satellite, observable, epoch := in.text("satellite"), in.text("observable"), biasEpoch(in)
	set, err := sidereon.ParseBiasSINEX(in.content("product"))
	closing(in, set, err)
	if options.has("time_scale") {
		return map[string]any{"bias_s": biasValue(must(set.CodeOSBLookupInTimeScale(satellite, observable, epoch, timeScale(options.text("time_scale")))))}
	}
	return map[string]any{"bias_s": biasValue(must(set.CodeOSBLookup(satellite, observable, epoch)))}
}

func codeDCB(in, options *members) map[string]any {
	content, pair := in.content("product"), in.texts("pair")
	year, month := int32(in.integer("year")), uint8(in.integer("month"))
	satellite, observables, epoch := in.text("satellite"), in.texts("observables"), biasEpoch(in)
	set, err := sidereon.ParseCodeDCB(content, &sidereon.CodeDCBOptions{Obs1: pair[0], Obs2: pair[1], Year: year, Month: month})
	closing(in, set, err)
	var found sidereon.BiasLookup
	if options.has("time_scale") {
		found = must(set.CodeDSBLookupInTimeScale(satellite, observables[0], observables[1], epoch, timeScale(options.text("time_scale"))))
	} else {
		found = must(set.CodeDSBLookup(satellite, observables[0], observables[1], epoch))
	}
	return map[string]any{"bias_s": biasValue(found), "record_count": int64(must(set.RecordCount()))}
}

func phaseOSB(in, options *members) map[string]any {
	satellite, observable, epoch := in.text("satellite"), in.text("observable"), biasEpoch(in)
	carrier, carrierHz := in.has("carrier_hz"), 0.0
	if carrier {
		carrierHz = in.float("carrier_hz")
	}
	set, err := sidereon.ParseBiasSINEX(in.content("product"))
	closing(in, set, err)
	if options.has("time_scale") {
		return map[string]any{"bias_cycles": biasValue(must(set.PhaseOSBLookupInTimeScale(satellite, observable, epoch, timeScale(options.text("time_scale")), carrier, carrierHz)))}
	}
	return map[string]any{"bias_cycles": biasValue(must(set.PhaseOSBLookup(satellite, observable, epoch, carrier, carrierHz)))}
}

// Ionosphere.

func klobucharDelay(in, _ *members) map[string]any {
	return map[string]any{"delay_m": must(sidereon.KlobucharNative([4]float64(in.floats("alpha")), [4]float64(in.floats("beta")),
		in.float("latitude_deg"), in.float("longitude_deg"), in.float("azimuth_deg"), in.float("elevation_deg"), in.float("gps_seconds"), in.float("frequency_hz")))}
}

func galileoNequickDelay(in, _ *members) map[string]any {
	set := in.triple("coefficients")
	in.float("azimuth_deg") // The model does not depend on it.
	// The function takes the time in GST.
	at := must(sidereon.InstantFromUTCUnixMicroseconds(sidereon.GST, must(instant(in, "time").UTCUnixMicroseconds())))
	second, day := secondAndDay(at)
	return map[string]any{"delay_m": must(sidereon.GalileoNequickGNative(set[0], set[1], set[2],
		in.float("latitude_deg"), in.float("longitude_deg"), in.float("elevation_deg"), second, day, in.float("frequency_hz")))}
}

// SGP4 and passes.

func elementsTLE(in, options *members) *sidereon.TLE {
	lines := in.texts("tle")
	if !options.has("mode") {
		parsed, err := sidereon.ParseTLE(lines[0], lines[1])
		return closing(in, parsed, reading(err))
	}
	parsed, err := sidereon.ParseTLEWithOpsMode(lines[0], lines[1], opsMode(options))
	return closing(in, parsed, reading(err))
}

func opsMode(options *members) sidereon.OpsMode {
	mode, known := map[string]sidereon.OpsMode{"improved": sidereon.OpsModeImproved, "afspc": sidereon.OpsModeAFSPC}[options.text("mode")]
	if !known {
		panic("unknown mode")
	}
	return mode
}

func temeValues(state sidereon.TEMEState) map[string]any {
	return map[string]any{"position_km": state.PositionKm, "velocity_km_s": state.VelocityKmPerS}
}

func propagateTLE(in, options *members) map[string]any {
	at := utcTime(in, "time")
	return temeValues(must(elementsTLE(in, options).Propagate([]time.Time{at}))[0])
}

func propagateTLEMinutes(in, options *members) map[string]any {
	minutes, elements := in.float("minutes_since_epoch"), elementsTLE(in, options)
	latch, err := sidereon.NewSGP4DecayLatch()
	closing(in, latch, err)
	state, err := elements.PropagateWithDecayLatch(minutes, latch)
	return temeValues(must(state, naming(err, refusal{"propagation", "", "decay latch first failed"})))
}

func station(in *members) sidereon.PassStation {
	stated := in.object("station")
	return sidereon.PassStation{LatitudeDeg: stated.float("latitude_deg"), LongitudeDeg: stated.float("longitude_deg"), AltitudeM: stated.float("altitude_m")}
}

func lookAngle(in, options *members) map[string]any {
	from, at := station(in), utcTime(in, "time")
	angles, err := elementsTLE(in, options).LookAngles(from, []time.Time{at})
	closing(in, angles, err)
	angle := must(angles.Values())[0]
	return map[string]any{"azimuth_deg": angle.AzimuthDeg, "elevation_deg": angle.ElevationDeg, "range_km": angle.RangeKm}
}

func findPasses(in, options *members) map[string]any {
	return passesOf(elementsTLE(in, options), in, options)
}

func findElementPasses(in, options *members) map[string]any {
	stated, mode := in.object("elements"), sidereon.OpsModeImproved
	// The elements are refused before the rest is used.
	_, _, _ = station(in), utcTime(in, "start"), utcTime(in, "end")
	if options.has("mode") {
		mode = opsMode(options)
	}
	satellite, err := sidereon.NewSGP4SatelliteFromElements(sidereon.OMMElementSet{
		Epoch: must(instant(stated, "epoch").JulianDate()), BStar: stated.float("bstar"), Eccentricity: stated.float("eccentricity"),
		InclinationDeg: stated.float("inclination_deg"), RightAscensionDeg: stated.float("right_ascension_deg"),
		ArgumentOfPerigeeDeg: stated.float("argument_of_perigee_deg"), MeanAnomalyDeg: stated.float("mean_anomaly_deg"),
		MeanMotionRevPerDay: stated.float("mean_motion_rev_per_day"),
	}, mode)
	closing(in, satellite, naming(err, refusal{"", "eccentricity", "element.eccentricity"}))
	elements, err := satellite.TLE("elements")
	return passesOf(closing(in, elements, err), in, options)
}

func passesOf(satellite *sidereon.TLE, in, options *members) map[string]any {
	var stated sidereon.PassFinderOptions
	if options.has("elevation_mask_deg") {
		stated.ElevationMaskDeg = options.float("elevation_mask_deg")
	}
	if options.has("step_s") {
		stated.StepSeconds, stated.HasStepSeconds = options.float("step_s"), true
	}
	if options.has("time_tolerance_s") {
		stated.TimeToleranceSeconds = options.float("time_tolerance_s")
	}
	from, start, end := station(in), utcTime(in, "start"), utcTime(in, "end")
	found, err := satellite.FindExactPasses(from, start, end, &stated)
	closing(in, found, naming(err, refusal{"", "step_s", "step"}, refusal{"", "time_tolerance_s", "time_tolerance"},
		refusal{"", "end", "end_time"}, refusal{"", "start", "start_time"}))
	rise, culmination, set, elevation := []int64{}, []int64{}, []int64{}, []float64{}
	for _, pass := range must(found.ToUTCPasses()) {
		rise = append(rise, pass.AOS.UnixMicro())
		culmination = append(culmination, pass.Culmination.UnixMicro())
		set = append(set, pass.LOS.UnixMicro())
		elevation = append(elevation, pass.MaxElevationDeg)
	}
	return map[string]any{"count": int64(len(rise)), "rise_unix_us": rise, "culmination_unix_us": culmination, "set_unix_us": set, "max_elevation_deg": elevation}
}

// Numerical propagation.

func propagation(in, options *members) sidereon.PropagationConfig {
	config := sidereon.PropagationConfig{
		EpochTDBSeconds: in.float("epoch_tdb_j2000_s"), PositionKm: in.triple("position_km"), VelocityKmPerS: in.triple("velocity_km_s"),
	}
	if options.has("force_model") {
		model, known := map[string]sidereon.PropagationForceModel{
			"two_body": sidereon.PropagationForceModelTwoBody, "two_body_j2": sidereon.PropagationForceModelTwoBodyJ2,
		}[options.text("force_model")]
		if !known {
			panic("unknown force model")
		}
		config.ForceModel = model
	}
	if options.has("mu_km3_s2") {
		config.MuEnabled, config.MuKm3S2 = true, options.float("mu_km3_s2")
	}
	return config
}

func propagateState(in, options *members) map[string]any {
	ephemeris, err := sidereon.PropagateState(propagation(in, options), in.floats("times_tdb_j2000_s"))
	closing(in, ephemeris, naming(err, refusal{"invalid_input", "", "Invalid input"}))
	positions, velocities := [][3]float64{}, [][3]float64{}
	for _, state := range must(ephemeris.States()) {
		positions, velocities = append(positions, state.PositionKm), append(velocities, state.VelocityKmPerS)
	}
	return map[string]any{"positions_km": positions, "velocities_km_s": velocities}
}

func covarianceFrame(label string) sidereon.CovarianceFrame {
	switch label {
	case "inertial":
		return sidereon.CovarianceInertial
	case "rtn":
		return sidereon.CovarianceRTN
	}
	panic("unknown covariance frame " + label)
}

func propagateCovariance(in, options *members) map[string]any {
	config := propagation(in, options)
	var initial sidereon.Covariance6
	for i, row := range in.list("covariance") {
		initial.Values[i] = [6]float64(numbers("covariance", row))
	}
	var output sidereon.CovarianceFrame
	if options.has("output_frame") {
		output = covarianceFrame(options.text("output_frame"))
	}
	var noise sidereon.ProcessNoise
	if options.has("process_noise_km2_s3") {
		stated := options.object("process_noise_km2_s3")
		noise = sidereon.ProcessNoise{Kind: sidereon.ProcessNoiseRTNAccelerationPSD,
			RadialKm2S3: stated.float("radial"), TransverseKm2S3: stated.float("transverse"), NormalKm2S3: stated.float("normal")}
	}
	nodes, err := sidereon.PropagateCovariance(config, initial, in.floats("times_tdb_j2000_s"), covarianceFrame(in.text("covariance_frame")), output, noise)
	closing(in, nodes, err)
	all := must(nodes.Nodes())
	last := all[len(all)-1]
	return map[string]any{"last_covariance": last.Covariance.Values, "last_position_km": last.State.PositionKm}
}

// Almanac.

func almanacSeasons(in, options *members) map[string]any {
	search := must(sidereon.DefaultAlmanacSearch())
	if options.has("step_s") {
		search.StepSeconds = options.float("step_s")
	}
	if options.has("time_tolerance_s") {
		search.TimeToleranceSeconds = options.float("time_tolerance_s")
	}
	names := map[sidereon.SeasonKind]string{
		sidereon.MarchEquinox: "march_equinox", sidereon.JuneSolstice: "june_solstice",
		sidereon.SeptemberEquinox: "september_equinox", sidereon.DecemberSolstice: "december_solstice",
	}
	kinds, times := []string{}, []int64{}
	for _, event := range must(sidereon.AlmanacSeasons(nil, utcTime(in, "start"), utcTime(in, "end"), search.StepSeconds, search.TimeToleranceSeconds)) {
		kinds, times = append(kinds, names[event.Kind]), append(times, event.Time.UnixMicro())
	}
	return map[string]any{"kinds": kinds, "times_unix_us": times}
}
