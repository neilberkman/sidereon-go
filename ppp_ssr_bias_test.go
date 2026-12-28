//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"reflect"
	"testing"
)

const (
	biasWeek = 2425
	biasTowS = 344970.0
	// biasEpochS is that time of week in seconds since J2000.
	biasEpochS = biasWeek*604800 + biasTowS - 630763200
)

// ssrBiasSource has orbit, clock, code and phase corrections of G30 and an
// epoch that observes it.
func ssrBiasSource(t *testing.T) (EphemerisSourceRef, []PPPEpoch) {
	t.Helper()
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/BRDC00WRD_S_20261820000_G30_G31.rnx")))
	header := RTCMSSRHeader{EpochTimeS: biasTowS, IODSSR: 3, ProviderID: 9, SolutionID: 1, SatelliteCount: 1}
	var stream []byte
	add := func(number uint16, kind RTCMSSRKind, change func(*RTCMSSRHeader), orbits []RTCMSSROrbitRecord, clocks []RTCMSSRClockRecord, code []RTCMSSRCodeBiasGroup, phase []RTCMSSRPhaseBiasGroup) {
		header := header
		change(&header)
		message := orbitalResource[*RTCMMessages](t)(BuildRTCMSSRMessageV2(RTCMSSRInfoV2{MessageNumber: number, System: GNSSSystemGPS, Kind: kind, Header: header}, orbits, clocks, nil, code, phase))
		stream = append(stream, orbitalResult[[]byte](t)(message.Frame(0))...)
	}
	// 0 is L1 C/A and 11 L2 Z-tracking.
	add(1060, RTCMSSRCombinedOrbitClock, func(h *RTCMSSRHeader) { h.HasSatelliteReferenceDatum = true },
		[]RTCMSSROrbitRecord{{SatelliteID: 30, IODE: 90, DeltaRadial: 100}}, []RTCMSSRClockRecord{{SatelliteID: 30}}, nil, nil)
	add(1059, RTCMSSRCodeBias, func(*RTCMSSRHeader) {}, nil, nil,
		[]RTCMSSRCodeBiasGroup{{Record: RTCMSSRCodeBiasRecord{SatelliteID: 30}, Signals: []RTCMSSRCodeBiasSignal{{0, 25}, {11, -40}}}}, nil)
	add(1265, RTCMSSRPhaseBias, func(h *RTCMSSRHeader) {
		h.HasDispersiveBiasConsistency, h.DispersiveBiasConsistency, h.HasMWConsistency, h.MWConsistency = true, true, true, true
	}, nil, nil, nil, []RTCMSSRPhaseBiasGroup{{Record: RTCMSSRPhaseBiasRecord{SatelliteID: 30}, Signals: []RTCMSSRPhaseBiasSignal{{0, 1, 2, 4, 1200}, {11, 1, 2, 4, -900}}}})
	store := orbitalResource[*SSRCorrectionStore](t)(NewSSRCorrectionStoreFromRTCM(stream, GNSSWeekTow{System: GPST, Week: biasWeek, TOWSeconds: biasTowS}))
	epochs := []PPPEpoch{{
		Civil: CivilDateTime{Year: 2026, Month: 7, Day: 1, Hour: 23, Minute: 49, Second: 31}, JDWhole: 2461223, JDFraction: 0.5, TRxJ2000S: biasEpochS + 1,
		Observations: []PPPObservation{{
			SatelliteID: "G30", AmbiguityID: "G30", CodeM: 22e6, PhaseM: 22e6, Frequency1Hz: 1575420000, Frequency2Hz: 1227600000,
			Code1Signal: "1C", Code2Signal: "2W", Phase1Signal: "1C", Phase2Signal: "2W",
		}},
	}}
	return EphemerisSourceFromSSR(nav, store, 120, SSRDeclineMissingCorrection, false, 0, SSRCorrectionSizeStrict), epochs
}

func TestPPPTakesTheBiasesOfAnSSRStream(t *testing.T) {
	source, epochs := ssrBiasSource(t)
	build := func(options PPPSSRBiasOptions) (*PPPCorrectionLookup, *PPPSSRBiasReport) {
		t.Helper()
		lookup, report, err := (*PPPCorrectionLookup)(nil).WithSSRBiases(source, epochs, options)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = lookup.Close(), report.Close() })
		return lookup, report
	}
	lookup, report := build(PPPSSRBiasOptions{})
	summary := orbitalResult[PPPSSRBiasSummary](t)(report.Summary())
	if summary.Status != PPPSSRBiasAllApplied || summary.CodeAppliedCount != 1 || summary.PhaseAppliedCount != 1 || summary.CodeFailedCount+summary.PhaseFailedCount != 0 || summary.ObservationCount != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	rows := orbitalResult[[]PPPSSRBias](t)(lookup.SSRBiases())
	if len(rows) != 1 || rows[0].SatelliteID != "G30" || rows[0].AmbiguityID != "G30" || !rows[0].HasCodeBiasM || !rows[0].HasPhaseBiasM || len(rows[0].CodeRecords) != 2 || len(rows[0].PhaseRecords) != 2 || rows[0].CodeRecords[0].IODSSR != 3 || rows[0].CodeRecords[0].Solution.ProviderID != 9 {
		t.Fatalf("biases = %+v", rows)
	}
	observations := orbitalResult[[]PPPSSRBiasObservation](t)(report.Observations())
	if len(observations) != 1 || observations[0].SatelliteID != "G30" {
		t.Fatalf("observations = %+v", observations)
	}

	codeOnly, _ := build(PPPSSRBiasOptions{HasApplyPhaseBiases: true})
	if rows := orbitalResult[[]PPPSSRBias](t)(codeOnly.SSRBiases()); len(rows) != 1 || !rows[0].HasCodeBiasM || rows[0].HasPhaseBiasM {
		t.Errorf("biases of the code alone = %+v", rows)
	}

	// The arc of a phase bias goes back in with the next epochs.
	arc := orbitalResource[*SSRPhaseContinuity](t)(report.PhaseContinuity(0, 0))
	known := PPPPhaseContinuity{AmbiguityID: "G30", Signal: "1C", Arc: arc}
	_, next := build(PPPSSRBiasOptions{Continuity: []PPPPhaseContinuity{known}})
	if summary := orbitalResult[PPPSSRBiasSummary](t)(next.Summary()); summary.PhaseDiscontinuityCount != 0 {
		t.Errorf("the arc breaks: %+v", summary)
	}
	for name, options := range map[string]PPPSSRBiasOptions{
		"an arc without phase biases": {HasApplyPhaseBiases: true, Continuity: []PPPPhaseContinuity{known}},
		"one arc twice":               {Continuity: []PPPPhaseContinuity{known, known}},
		"an empty list":               {Continuity: []PPPPhaseContinuity{}},
		"a row without an arc":        {Continuity: []PPPPhaseContinuity{{AmbiguityID: "G30", Signal: "1C"}}},
	} {
		if _, _, err := lookup.WithSSRBiases(source, epochs, options); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
	if _, err := report.PhaseContinuity(0, 2); err == nil {
		t.Error("a third phase is accepted")
	}
	if _, err := report.PhaseContinuity(1, 0); err == nil {
		t.Error("an observation that is not there is accepted")
	}

	// Without its signals an observation has no biases.
	row := &epochs[0].Observations[0]
	row.Code2Signal = ""
	if _, _, err := lookup.WithSSRBiases(source, epochs, PPPSSRBiasOptions{}); err == nil {
		t.Error("three of the four signals are accepted")
	}
	row.Code1Signal, row.Phase1Signal, row.Phase2Signal = "", "", ""
	_, missing := build(PPPSSRBiasOptions{})
	if summary := orbitalResult[PPPSSRBiasSummary](t)(missing.Summary()); summary.CodeAppliedCount != 0 || summary.CodeFailedCount != 1 {
		t.Errorf("summary without signals = %+v", summary)
	}
	nav, _ := usualSolve(t)
	if _, _, err := lookup.WithSSRBiases(nav, epochs, PPPSSRBiasOptions{}); err == nil {
		t.Error("a source without an SSR stream is accepted")
	}
}

func TestPPPTakesStatedBiases(t *testing.T) {
	sp3, config, _, _ := pppFixture(t)
	usual := orbitalResult[[3]float64](t)(orbitalResource[*PPPFloatSolution](t)(SolvePPPFloat(sp3, config)).Position())
	var biases []PPPStatedBias
	for i := range config.Epochs[0].Observations {
		row := &config.Epochs[0].Observations[i]
		bias := float64(i) - 2
		row.CodeM, row.PhaseM = row.CodeM+bias, row.PhaseM+bias
		biases = append(biases, PPPStatedBias{SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, HasCodeBiasM: true, CodeBiasM: bias, PhaseBiasM: -bias, HasPhaseBiasM: true})
	}
	lookup := orbitalResource[*PPPCorrectionLookup](t)((*PPPCorrectionLookup)(nil).WithStatedBiases(biases))
	rows := orbitalResult[[]PPPSSRBias](t)(lookup.SSRBiases())
	if len(rows) != len(biases) || rows[0].CodeBiasM != -2 || rows[0].PhaseBiasM != 2 || rows[0].CodeRecords != nil {
		t.Errorf("stated biases = %+v", rows)
	}
	config.CorrectionLookup = lookup
	got := orbitalResult[[3]float64](t)(orbitalResource[*PPPFloatSolution](t)(SolvePPPFloat(sp3, config)).Position())
	if distanceM(got, usual) > 1e-3 {
		t.Errorf("the position with biases is %g m away", distanceM(got, usual))
	}
	for name, rows := range map[string][]PPPStatedBias{
		"a row without a bias": {{SatelliteID: "G08", AmbiguityID: "G08"}},
		"one row twice":        {biases[0], biases[0]},
	} {
		if _, err := lookup.WithStatedBiases(rows); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
	if _, err := (*PPPCorrectionLookup)(nil).SSRBiases(); err != ErrClosed {
		t.Errorf("biases of no lookup: %v", err)
	}
	if !reflect.DeepEqual(rows[0].PhaseRecords, []PPPSSRBiasRecord(nil)) {
		t.Errorf("records of a stated bias = %+v", rows[0].PhaseRecords)
	}
}
