//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestGalileoIonosphereFixture(t *testing.T) {
	fx := readReferenceFields(t, "rtklib")
	nav := readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	broadcast := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(nav))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	defaults := orbitalResult[RINEXSPPOptions](t)(RINEXSPPOptionsInit())
	options := defaults.WithGalileoIonosphere(GalileoNeQuickG)
	orbitalEqual(t, GalileoNeQuickG)(options.GalileoIonosphere, nil)
	gps := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObs(obs, broadcast, &defaults))
	if _, ok, err := gps.GalileoNeQuick(0); ok || err != nil {
		t.Fatalf("GPS coefficients present = %t, error = %v", ok, err)
	}
	checkSolution := func(name string, results *RINEXSPPSolutions) {
		t.Helper()
		handle := orbitalResource[*SPPSolutionHandle](t)(results.Solution(0))
		fix := orbitalResult[SPPSolution](t)(handle.Solution())
		checkReferenceVector(t, fx, name+"_position", fix.PositionM)
		checkReferenceFloats(t, name+"_clock", []float64{fix.ReceiverClockS}, []referenceFloat{referenceField[referenceFloat](t, fx, name+"_clock")})
	}
	solutions := orbitalResource[*RINEXSPPSolutions](t)
	checkSolution("klobuchar", solutions(gps.Solve(broadcast, false, nil)))
	checkSolution("klobuchar", solutions(SolveSPPFromRINEXObs(broadcast, obs, nil, false, nil)))
	checkSolution("klobuchar", solutions(SolveSPPFromRINEXObs(broadcast, obs, &defaults, false, nil)))
	klobuchar := defaults.WithGalileoIonosphere(GalileoGPSKlobuchar)
	explicitGPS := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, broadcast, &klobuchar))
	checkSolution("klobuchar", solutions(explicitGPS.Solve(broadcast, false, nil)))
	checkSolution("klobuchar", solutions(SolveSPPFromRINEXObsV2(broadcast, obs, &klobuchar, false, nil)))
	inputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, broadcast, &options))
	check := func(inputs *RINEXSPPInputs) {
		t.Helper()
		gal, ok, err := inputs.GalileoNeQuick(0)
		orbitalEqual(t, true)(ok, err)
		checkReferenceVector(t, fx, "galileo", [3]float64{gal.AI0, gal.AI1, gal.AI2})
	}
	check(inputs)
	checkSolution("galileo", solutions(inputs.Solve(broadcast, false, nil)))
	checkSolution("galileo", solutions(SolveSPPFromRINEXObsV2(broadcast, obs, &options, false, nil)))
	messages := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
		RTCMMSMInfo{MessageNumber: 1094, System: GNSSSystemGalileo, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 17, EpochTime: 345600000}},
		[]RTCMMSMSatellite{{ID: 1, RoughRangeMS: 70, RoughRangeMod1: 512}},
		[]RTCMMSMSignal{{SatelliteID: 1, SignalID: 2, FinePseudorange: 10, FinePhaseRange: 20, LockTimeIndicator: 3, CNR: 40}},
	))
	times := []RTCMSPPEpochTime{{System: GNSSSystemGalileo, EpochTime: 345600000, TRxJ2000S: 646315200, Epoch: CalendarEpoch{Year: 2020, Month: 6, Day: 25}}}
	msm := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRTCMMSM(messages, broadcast, &options, times))
	check(msm)
	received := orbitalResult[SPPInputsV2](t)(msm.EpochInputs(0)).Base.Observations
	if len(received) != 1 || received[0].SatelliteID != "E01" {
		t.Fatalf("MSM observations = %+v", received)
	}
	orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, "galileo_msm_pseudorange_m")))(received[0].PseudorangeM, nil)
	t.Run("receive time", func(t *testing.T) {
		row := times[0]
		for _, seconds := range []float64{row.TRxJ2000S + 86400, math.Nextafter(row.TRxJ2000S, 0), math.NaN()} {
			bad := row
			bad.TRxJ2000S = seconds
			got, err := SPPInputsFromRTCMMSM(messages, broadcast, nil, []RTCMSPPEpochTime{bad})
			if got != nil {
				_ = got.Close()
			}
			var status *StatusError
			if got != nil || !errors.As(err, &status) || status.Code != StatusInvalidArgument {
				t.Errorf("receive seconds %g: inputs = %v, error = %v", seconds, got, err)
			}
		}
		row.Epoch.Second = 0.125
		row.TRxJ2000S += row.Epoch.Second
		assembled := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRTCMMSM(messages, broadcast, nil, []RTCMSPPEpochTime{row}))
		input := orbitalResult[SPPInputsV2](t)(assembled.EpochInputs(0))
		orbitalEqual(t, row.TRxJ2000S)(input.Base.TRxJ2000S, nil)
	})
	lines := bytes.Split(nav, []byte("\n"))
	for i, line := range lines {
		if bytes.HasPrefix(line, []byte("GAL ")) {
			lines = append(lines[:i], lines[i+1:]...)
			break
		}
	}
	missing := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(bytes.Join(lines, []byte("\n"))))
	_, rinexErr := SPPInputsFromRINEXObsV2(obs, missing, &options)
	_, solveErr := SolveSPPFromRINEXObsV2(missing, obs, &options, false, nil)
	_, msmErr := SPPInputsFromRTCMMSM(messages, missing, &options, times)
	for _, err := range []error{rinexErr, solveErr, msmErr} {
		var engine *RINEXSPPError
		if !errors.As(err, &engine) || engine.Kind != "missing_galileo_nequick_coefficients" || engine.CaptureError != nil {
			t.Fatalf("missing GAL error = %v, engine = %+v", err, engine)
		}
		var fields map[string]int
		if err := engine.UnmarshalFields(&fields); err != nil {
			t.Fatal(err)
		}
		if index, ok := fields["epoch_index"]; !ok || index != 0 {
			t.Fatalf("missing GAL fields = %s", engine.Fields)
		}
	}
	options.Ionosphere, options.GalileoIonosphere = false, 0
	uncorrected := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, missing, &options))
	_, ok, err := uncorrected.GalileoNeQuick(0)
	orbitalEqual(t, false)(ok, err)
}

func TestRTCMMSMReceiveEpochs(t *testing.T) {
	broadcast := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	t.Run("separate stations", func(t *testing.T) {
		var stream []byte
		const tag = 345600000
		for _, id := range []uint8{1, 2} {
			messages := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
				RTCMMSMInfo{MessageNumber: 1094, System: GNSSSystemGalileo, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 16 + uint16(id), EpochTime: tag}},
				[]RTCMMSMSatellite{{ID: id, RoughRangeMS: 70, RoughRangeMod1: 512}},
				[]RTCMMSMSignal{{SatelliteID: id, SignalID: 2, FinePseudorange: 10, FinePhaseRange: 20, LockTimeIndicator: 3, CNR: 40}},
			))
			stream = append(stream, orbitalResult[[]byte](t)(messages.Frame(0))...)
		}
		messages := orbitalResource[*RTCMMessages](t)(DecodeRTCM(stream))
		times := []RTCMSPPEpochTime{{System: GNSSSystemGalileo, EpochTime: tag, TRxJ2000S: 646315200, Epoch: CalendarEpoch{Year: 2020, Month: 6, Day: 25}}}
		inputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRTCMMSM(messages, broadcast, nil, times))
		orbitalEqual(t, 2)(inputs.Count())
		for index, satellite := range []string{"E01", "E02"} {
			input := orbitalResult[SPPInputsV2](t)(inputs.EpochInputs(index))
			if got := input.Base.Observations; len(got) != 1 || got[0].SatelliteID != satellite {
				t.Fatalf("station %d observations = %+v, want only %s", 17+index, got, satellite)
			}
		}
	})

	t.Run("before midnight", func(t *testing.T) {
		obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
		rinex := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObs(obs, broadcast, nil))
		reference := orbitalResult[SPPInputsV2](t)(rinex.EpochInputs(0))
		var satellites []RTCMMSMSatellite
		var signals []RTCMMSMSignal
		const metresPerMillisecond = 299792.458
		for _, observation := range reference.Base.Observations {
			prn, ok := strings.CutPrefix(observation.SatelliteID, "G")
			if !ok {
				continue
			}
			number := orbitalResult[uint64](t)(strconv.ParseUint(prn, 10, 8))
			rangeMS := observation.PseudorangeM / metresPerMillisecond
			rough := math.Round(rangeMS * 1024)
			milliseconds, modulo := math.Modf(rough / 1024)
			fine := math.Round((rangeMS - rough/1024) * (1 << 24))
			satellites = append(satellites, RTCMMSMSatellite{ID: uint8(number), RoughRangeMS: uint8(milliseconds), RoughRangeMod1: uint16(modulo * 1024)})
			signals = append(signals, RTCMMSMSignal{SatelliteID: uint8(number), SignalID: 2, FinePseudorange: int32(fine), CNR: 40})
		}
		const tag = 345599999
		messages := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
			RTCMMSMInfo{MessageNumber: 1074, System: GNSSSystemGPS, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 17, EpochTime: tag}},
			satellites, signals,
		))
		label := CalendarEpoch{Year: 2020, Month: 6, Day: 24, Hour: 23, Minute: 59, Second: math.Nextafter(60, 0)}
		seconds := orbitalResult[float64](t)(CivilToJ2000Seconds(CivilDateTime(label)))
		times := []RTCMSPPEpochTime{{System: GNSSSystemGPS, EpochTime: tag, TRxJ2000S: seconds, Epoch: label}}
		inputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRTCMMSM(messages, broadcast, nil, times))
		epoch := orbitalResult[RINEXSPPEpoch](t)(inputs.Epoch(0))
		orbitalEqual(t, CivilDateTime(label))(epoch.Epoch, nil)
		input := orbitalResult[SPPInputsV2](t)(inputs.EpochInputs(0))
		orbitalEqual(t, math.Nextafter(86400, 0))(input.Base.TRxSecondOfDayS, nil)
		orbitalEqual(t, math.Nextafter(177, 0))(input.Base.DayOfYear, nil)
		solutions := orbitalResource[*RINEXSPPSolutions](t)(inputs.Solve(broadcast, false, nil))
		if !orbitalResult[bool](t)(solutions.SolutionOK(0)) {
			detail := orbitalResult[string](t)(solutions.SolutionError(0))
			t.Fatalf("boundary epoch solve: %s", detail)
		}
	})

	t.Run("UTC leap labels", func(t *testing.T) {
		const tag = 0
		messages := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
			RTCMMSMInfo{MessageNumber: 1074, System: GNSSSystemGPS, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 17, EpochTime: tag}},
			[]RTCMMSMSatellite{{ID: 1, RoughRangeMS: 70, RoughRangeMod1: 512}},
			[]RTCMMSMSignal{{SatelliteID: 1, SignalID: 2, FinePseudorange: 10, CNR: 40}},
		))
		receiveTime := func(label CalendarEpoch) RTCMSPPEpochTime {
			seconds := orbitalResult[float64](t)(CivilToJ2000Seconds(CivilDateTime(label)))
			return RTCMSPPEpochTime{System: GNSSSystemGPS, EpochTime: tag, TRxJ2000S: seconds, Epoch: label}
		}
		valid := CalendarEpoch{Year: 2016, Month: 12, Day: 31, Hour: 23, Minute: 59, Second: 60.5}
		inputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRTCMMSM(messages, broadcast, nil, []RTCMSPPEpochTime{receiveTime(valid)}))
		epoch := orbitalResult[RINEXSPPEpoch](t)(inputs.Epoch(0))
		orbitalEqual(t, CivilDateTime(valid))(epoch.Epoch, nil)
		input := orbitalResult[SPPInputsV2](t)(inputs.EpochInputs(0))
		orbitalEqual(t, math.Nextafter(86400, 0))(input.Base.TRxSecondOfDayS, nil)

		skipped := CalendarEpoch{Year: 1961, Month: 7, Day: 31, Hour: 23, Minute: 59, Second: 59.99}
		got, err := SPPInputsFromRTCMMSM(messages, broadcast, nil, []RTCMSPPEpochTime{receiveTime(skipped)})
		if got != nil {
			closeAfterTest(t, got)
			t.Fatal("accepted a skipped UTC label")
		}
		var status *StatusError
		var assembly *RINEXSPPError
		if !errors.As(err, &status) || status.Code != StatusInvalidArgument ||
			!errors.As(err, &assembly) || assembly.Kind != "observation" {
			t.Fatalf("skipped UTC label error = %v, want an invalid observation error", err)
		}
	})
}
