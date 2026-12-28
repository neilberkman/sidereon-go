//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"strings"
	"testing"
)

// ssrNavigation is the navigation of 2026-07-02, or that 61 weeks later.
func ssrNavigation(t *testing.T, later bool) *BroadcastEphemeris {
	t.Helper()
	text := string(readPositioningFixture(t, "nav/BRDC00WRD_S_20261820000_G30_G31.rnx"))
	if later {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "G30 2026 07 02", "G30 2027 09 02"), "2.425000000000e+03", "2.486000000000e+03")
		if !strings.Contains(text, "G30 2027 09 02") || !strings.Contains(text, "2.486000000000e+03") {
			t.Fatal("the records do not move")
		}
	}
	return orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris([]byte(text)))
}

func ssrMessageOf(t *testing.T, number uint16, kind RTCMSSRKind, change func(*RTCMSSRHeader), orbits []RTCMSSROrbitRecord, clocks []RTCMSSRClockRecord, code []RTCMSSRCodeBiasGroup, phase []RTCMSSRPhaseBiasGroup) *RTCMMessages {
	t.Helper()
	header := RTCMSSRHeader{EpochTimeS: biasTowS, IODSSR: 3, ProviderID: 9, SolutionID: 1, SatelliteCount: 1}
	change(&header)
	return orbitalResource[*RTCMMessages](t)(BuildRTCMSSRMessageV2(RTCMSSRInfoV2{MessageNumber: number, System: GNSSSystemGPS, Kind: kind, Header: header}, orbits, clocks, nil, code, phase))
}

func ssrOrbitMessage(t *testing.T, regional bool) *RTCMMessages {
	t.Helper()
	return ssrMessageOf(t, 1060, RTCMSSRCombinedOrbitClock, func(h *RTCMSSRHeader) { h.HasSatelliteReferenceDatum, h.SatelliteReferenceDatum = true, regional },
		[]RTCMSSROrbitRecord{{SatelliteID: 30, IODE: 90, DeltaRadial: 2000, DeltaAlong: 300}}, []RTCMSSRClockRecord{{SatelliteID: 30, C0: 500}}, nil, nil)
}

func ssrPhaseMessage(t *testing.T, epochS uint32, counter uint8) *RTCMMessages {
	t.Helper()
	return ssrMessageOf(t, 1265, RTCMSSRPhaseBias, func(h *RTCMSSRHeader) {
		h.EpochTimeS = epochS
		h.HasDispersiveBiasConsistency, h.DispersiveBiasConsistency, h.HasMWConsistency, h.MWConsistency = true, true, true, true
	}, nil, nil, nil, []RTCMSSRPhaseBiasGroup{{Record: RTCMSSRPhaseBiasRecord{SatelliteID: 30}, Signals: []RTCMSSRPhaseBiasSignal{{0, 1, 2, counter, 1200}}}})
}

func ssrStoreOf(t *testing.T, point SSRReferencePoint, week uint32, messages ...*RTCMMessages) *SSRCorrectionStore {
	t.Helper()
	store := orbitalResource[*SSRCorrectionStore](t)(NewSSRCorrectionStore(point))
	for _, message := range messages {
		if err := store.Ingest(message, GNSSWeekTow{System: GPST, Week: week, TOWSeconds: biasTowS}); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func TestCodeBiasOfAnSSRStoreWithItsReason(t *testing.T) {
	message := ssrMessageOf(t, 1059, RTCMSSRCodeBias, func(*RTCMSSRHeader) {}, nil, nil,
		[]RTCMSSRCodeBiasGroup{{Record: RTCMSSRCodeBiasRecord{SatelliteID: 30}, Signals: []RTCMSSRCodeBiasSignal{{0, 25}, {11, -40}}}}, nil)
	store := ssrStoreOf(t, SSRReferencePointAntennaPhaseCenter, biasWeek, message)
	signal := PPPSSRSignalKey{IsPhysical: true, System: GNSSSystemGPS, Code: "1C"}
	// Index 0 of an RTCM message is L1 C/A.
	for _, signal := range []PPPSSRSignalKey{signal, {System: GNSSSystemGPS, Source: SSRSourceRTCM}} {
		got := orbitalResult[SSRBiasQueryResult](t)(store.QueryCodeBias("G30", signal, biasEpochS+1))
		if got.Status != SSRBiasAvailable || got.Reason != SSRBiasReasonAvailable || !got.HasBiasM || got.BiasM != 0.25 || !got.Signal.IsPhysical || got.Signal.Code != "1C" ||
			!got.HasSourceSignal || got.SourceSignal.Index != 0 || got.Solution.ProviderID != 9 || got.Solution.SolutionID != 1 || !got.HasIODSSR || got.IODSSR != 3 ||
			!got.HasRefEpoch || got.RefEpochJ2000S != biasEpochS || got.HasBiasCycles || got.HasDiscontinuity {
			t.Errorf("code bias = %+v", got)
		}
	}
	other := signal
	other.Code = "5Q"
	if got := orbitalResult[SSRBiasQueryResult](t)(store.QueryCodeBias("G30", other, biasEpochS+1)); got.Status != SSRBiasMissing || got.Reason != SSRBiasReasonNoRecord || got.HasBiasM || got.HasSolution {
		t.Errorf("bias without a record = %+v", got)
	}
	if got := orbitalResult[SSRBiasQueryResult](t)(store.QueryCodeBias("G30", signal, biasEpochS-3600)); got.Status != SSRBiasNotYetValid || got.Reason != SSRBiasReasonEpochBeforeReference || got.ReasonRefEpochJ2000S != biasEpochS {
		t.Errorf("bias before its epoch = %+v", got)
	}
	galileo, short := signal, signal
	galileo.System, short.Code = GNSSSystemGalileo, "1"
	for name, c := range map[string]struct {
		signal PPPSSRSignalKey
		at     float64
	}{
		"a signal of another system": {galileo, biasEpochS}, "a code of one character": {short, biasEpochS},
		"a time that is no number": {signal, math.NaN()}, "an unknown source": {PPPSSRSignalKey{System: GNSSSystemGPS, Source: 3}, biasEpochS},
	} {
		if _, err := store.QueryCodeBias("G30", c.signal, c.at); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}

func TestPhaseBiasKeepsItsArc(t *testing.T) {
	store := ssrStoreOf(t, SSRReferencePointAntennaPhaseCenter, biasWeek, ssrPhaseMessage(t, biasTowS, 4))
	signal := PPPSSRSignalKey{IsPhysical: true, System: GNSSSystemGPS, Code: "1C"}
	query := func(at float64, arc *SSRPhaseContinuity) (SSRBiasQueryResult, *SSRPhaseContinuity) {
		t.Helper()
		result, next, err := store.QueryPhaseBias("G30", signal, at, arc)
		if err != nil || next == nil {
			t.Fatalf("query = %+v, %v, %v", result, next, err)
		}
		closeAfterTest(t, next)
		return result, next
	}
	first, arc := query(biasEpochS, nil)
	if first.Status != SSRBiasAvailable || !first.HasBiasM || !first.HasDiscontinuityIndicator || first.DiscontinuityIndicatorIsHAS || first.DiscontinuityIndicator != 4 || first.Discontinuity != SSRDiscontinuityInitial {
		t.Errorf("first bias = %+v", first)
	}
	if info := orbitalResult[SSRPhaseContinuityInfo](t)(arc.Info()); info.SatelliteID != "G30" || info.Signal.Code != "1C" || info.RawIndicator != 4 || info.ArcStartJ2000S != biasEpochS || info.Solution.ProviderID != 9 {
		t.Errorf("arc = %+v", info)
	}
	if same, _ := query(biasEpochS+1, arc); same.Status != SSRBiasAvailable || same.Discontinuity != SSRDiscontinuityContinuous {
		t.Errorf("the same arc = %+v", same)
	}
	if err := store.Ingest(ssrPhaseMessage(t, biasTowS+5, 5), GNSSWeekTow{System: GPST, Week: biasWeek, TOWSeconds: biasTowS + 5}); err != nil {
		t.Fatal(err)
	}
	reset, next := query(biasEpochS+6, arc)
	if reset.Status != SSRBiasPhaseDiscontinuityNeedsReset || reset.Reason != SSRBiasReasonPhaseDiscontinuity || reset.Discontinuity != SSRDiscontinuityRTCMCounterChanged || reset.PreviousIndicator != 4 || reset.CurrentIndicator != 5 {
		t.Errorf("a new arc = %+v", reset)
	}
	if known, _ := query(biasEpochS+6, next); known.Status != SSRBiasAvailable {
		t.Errorf("the new arc acknowledged = %+v", known)
	}
	missing := signal
	missing.Code = "5Q"
	if result, none, err := store.QueryPhaseBias("G30", missing, biasEpochS, nil); err != nil || none != nil || result.Status != SSRBiasMissing {
		t.Errorf("phase bias without a record = %+v, %v, %v", result, none, err)
	}
	if err := arc.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.QueryPhaseBias("G30", signal, biasEpochS, arc); err != ErrClosed {
		t.Errorf("a query with a closed arc: %v", err)
	}
	if _, err := arc.Info(); err != ErrClosed {
		t.Errorf("a closed arc states: %v", err)
	}
}

func TestSignalOfAnSSRIndex(t *testing.T) {
	reserved := 0
	for _, source := range []SSRSource{SSRSourceRTCM, SSRSourceGalileoHAS, SSRSourceIGSSSR} {
		for index := range uint8(32) {
			got := orbitalResult[PPPSSRSignalKey](t)(SSRSignalOfIndex(source, GNSSSystemGalileo, index))
			if got.System != GNSSSystemGalileo || got.IsPhysical != (got.Code != "") {
				t.Errorf("index %d of source %d = %+v", index, source, got)
			}
			if !got.IsPhysical {
				reserved++
				if got.Index != index || got.Source != source {
					t.Errorf("reserved index %d of source %d = %+v", index, source, got)
				}
			}
		}
	}
	if reserved == 0 || reserved == 96 {
		t.Errorf("%d reserved indices", reserved)
	}
	if got := orbitalResult[PPPSSRSignalKey](t)(SSRSignalOfIndex(SSRSourceRTCM, GNSSSystemGPS, 0)); got.Code != "1C" {
		t.Errorf("index 0 = %+v", got)
	}
	if _, err := SSRSignalOfIndex(3, GNSSSystemGPS, 0); err == nil {
		t.Error("an unknown source is accepted")
	}
	if _, err := SSRSignalOfIndex(SSRSourceRTCM, 99, 0); err == nil {
		t.Error("an unknown system is accepted")
	}
}

func TestRegionalSSRProviders(t *testing.T) {
	store := ssrStoreOf(t, SSRReferencePointAntennaPhaseCenter, biasWeek, ssrOrbitMessage(t, true))
	source := EphemerisSourceFromSSR(ssrNavigation(t, false), store, 120, SSRDeclineMissingCorrection, false, 0, SSRCorrectionSizeStrict)
	state := func(providers []uint16) (EphemerisPositionOptionalClock, error) {
		source := source
		source.SSRRegionalProviders = providers
		return source.PositionOptionalClockSelectedAtJ2000S("G30", biasEpochS+1, biasEpochS+1)
	}
	for _, providers := range [][]uint16{nil, {4}} {
		if got := orbitalResult[EphemerisPositionOptionalClock](t)(state(providers)); got.HasState {
			t.Errorf("a state with the providers %v", providers)
		}
	}
	got := orbitalResult[EphemerisPositionOptionalClock](t)(state([]uint16{4, 9}))
	single := source
	single.SSRAllowRegionalProvider, single.SSRRegionalProviderID = true, 9
	if want := orbitalResult[EphemerisPositionOptionalClock](t)(single.PositionOptionalClockSelectedAtJ2000S("G30", biasEpochS+1, biasEpochS+1)); !got.HasState || got != want {
		t.Errorf("state = %+v, want %+v", got, want)
	}
	if _, err := state([]uint16{}); err == nil {
		t.Error("an empty list is accepted")
	}
	plain := EphemerisSourceFromBroadcast(source.Broadcast)
	plain.SSRRegionalProviders = []uint16{9}
	if _, err := plain.PositionOptionalClockSelectedAtJ2000S("G30", biasEpochS+1, biasEpochS+1); err == nil {
		t.Error("a broadcast source takes SSR options")
	}
}

func TestSSROrbitOfTheCentreOfMass(t *testing.T) {
	antennas := orbitalResource[*ANTEX](t)(ParseANTEX(readPositioningFixture(t, "antex/igs20_wettzell_trim.atx")))
	for _, later := range []bool{false, true} {
		week, at, reason := uint32(biasWeek), float64(biasEpochS+1), UT1NotDegraded
		if later {
			week, at, reason = week+61, at+61*604800, UT1DegradedAfterCoverage
		}
		store := ssrStoreOf(t, SSRReferencePointCenterOfMass, week, ssrOrbitMessage(t, false))
		plain := EphemerisSourceFromSSR(ssrNavigation(t, later), store, 120, SSRDeclineMissingCorrection, false, 0, SSRCorrectionSizeStrict)
		state := func(change func(*EphemerisSourceRef)) (EphemerisPositionOptionalClock, error) {
			source := plain
			change(&source)
			return source.PositionOptionalClockSelectedAtJ2000S("G30", at, at)
		}
		if got := orbitalResult[EphemerisPositionOptionalClock](t)(state(func(*EphemerisSourceRef) {})); got.HasState {
			t.Error("a state without antennas")
		}
		for name, change := range map[string]func(*EphemerisSourceRef){
			"antennas without an attitude": func(s *EphemerisSourceRef) { s.SSRSatelliteAntennas = antennas },
			"an attitude without antennas": func(s *EphemerisSourceRef) { s.SSRSatelliteAttitude = SSRSatelliteAttitudeNominalSunFixed },
			"an unknown attitude":          func(s *EphemerisSourceRef) { s.SSRSatelliteAntennas, s.SSRSatelliteAttitude = antennas, 2 },
		} {
			if _, err := state(change); err == nil {
				t.Errorf("%s is accepted", name)
			}
		}
		departure := UT1NotDegraded
		both := func(s *EphemerisSourceRef) {
			s.SSRSatelliteAntennas, s.SSRSatelliteAttitude, s.SSRUT1Departure = antennas, SSRSatelliteAttitudeNominalSunFixed, &departure
		}
		if got, err := state(both); later == (err == nil) || got.HasState == later {
			t.Errorf("later %v: state = %+v, %v", later, got, err)
		}
		if departure != UT1NotDegraded {
			t.Errorf("a refused instant departs: %v", departure)
		}
		got := orbitalResult[EphemerisPositionOptionalClock](t)(state(func(s *EphemerisSourceRef) { both(s); s.SSRPermissiveUT1 = true }))
		if !got.HasState || departure != reason {
			t.Errorf("later %v: state = %+v, UT1 %v", later, got, departure)
		}
		// The phase centre is some metres from the centre of mass, the correction 2 m.
		broadcast := orbitalResult[EphemerisPositionOptionalClock](t)(EphemerisSourceFromBroadcast(plain.Broadcast).PositionOptionalClockSelectedAtJ2000S("G30", at, at))
		if d := distanceM(got.PositionECEFM, broadcast.PositionECEFM); d < 0.01 || d > 10 {
			t.Errorf("the corrected orbit is %g m away", d)
		}
	}
	closed := orbitalResult[*ANTEX](t)(ParseANTEX(readPositioningFixture(t, "antex/igs20_wettzell_trim.atx")))
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	store := ssrStoreOf(t, SSRReferencePointCenterOfMass, biasWeek, ssrOrbitMessage(t, false))
	source := EphemerisSourceFromSSR(ssrNavigation(t, false), store, 120, SSRDeclineMissingCorrection, false, 0, SSRCorrectionSizeStrict)
	source.SSRSatelliteAntennas, source.SSRSatelliteAttitude = closed, SSRSatelliteAttitudeNominalSunFixed
	if _, err := source.PositionOptionalClockSelectedAtJ2000S("G30", biasEpochS+1, biasEpochS+1); err != ErrClosed {
		t.Errorf("closed antennas: %v", err)
	}
}

func TestGroupDelayOfASource(t *testing.T) {
	source, _ := ssrBiasSource(t)
	want, present, err := source.Broadcast.SingleFrequencyGroupDelayS("G30", biasEpochS+1)
	if err != nil || !present || want == 0 {
		t.Fatalf("group delay of the record = %v, %v", want, err)
	}
	for _, source := range []EphemerisSource{source, source.Broadcast} {
		if got, present, err := SingleFrequencyGroupDelayS(source, "G30", biasEpochS+1); err != nil || !present || got != want {
			t.Errorf("group delay = %v, %v, %v, want %v", got, present, err, want)
		}
	}
	if got, present, err := SingleFrequencyGroupDelayS(source, "G29", biasEpochS+1); err != nil || present || got != 0 {
		t.Errorf("group delay without a state = %v, %v, %v", got, present, err)
	}
	if _, _, err := SingleFrequencyGroupDelayS(source, "G30", math.Inf(1)); err == nil {
		t.Error("an infinite time is accepted")
	}
}
