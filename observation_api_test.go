package sidereon

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"sync"
	"testing"
)

func assertConcurrentClose(t *testing.T, read func() error, closeHandle func() error) {
	t.Helper()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := read(); err != nil && !errors.Is(err, ErrClosed) {
				t.Errorf("concurrent read: %v", err)
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		if err := closeHandle(); err != nil {
			t.Errorf("concurrent close: %v", err)
		}
	}()
	close(start)
	wg.Wait()
	if err := closeHandle(); err != nil {
		t.Fatalf("repeated close: %v", err)
	}
	if err := read(); !errors.Is(err, ErrClosed) {
		t.Fatalf("post-close read = %v", err)
	}
}

func observationFixture(t *testing.T) []byte {
	t.Helper()
	b, e := os.ReadFile("testdata/obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func readObservationFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/obs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRINEXLintFindingEpochOrderDetails(t *testing.T) {
	data := readObservationFixture(t, "ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")
	first := []byte("> 2020 06 25 00 00 00.0000000  0 43")
	second := []byte("> 2020 06 25 00 00 30.0000000  0 43")
	if !bytes.Contains(data, first) || !bytes.Contains(data, second) {
		t.Fatal("fixture lacks the expected adjacent epochs")
	}
	marker := bytes.Repeat([]byte{'X'}, len(first))
	if len(marker) != len(first) {
		t.Fatal("epoch marker length mismatch")
	}
	reordered := bytes.Replace(data, first, marker, 1)
	reordered = bytes.Replace(reordered, second, first, 1)
	reordered = bytes.Replace(reordered, marker, second, 1)
	report, err := LintRINEXObservation(reordered)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := report.Close(); err != nil {
			t.Errorf("close lint report: %v", err)
		}
	}()
	findings, err := report.Findings()
	if err != nil {
		t.Fatal(err)
	}
	if err := report.Close(); err != nil {
		t.Fatal(err)
	}
	var got *RINEXLintFinding
	for i := range findings {
		if findings[i].Code == "OBS-B01" {
			got = &findings[i]
			break
		}
	}
	if got == nil {
		t.Fatalf("missing epoch-order finding in %+v", findings)
	}
	if got.Kind != "ObsEpochOrder" || got.SpecRef != "RINEX 3.05 Table A3" || !got.HasEpochIndex || got.EpochIndex != 1 {
		t.Fatalf("epoch-order identity/location=%+v", *got)
	}
	wantPrevious := map[string]any{"year": json.Number("2020"), "month": json.Number("6"), "day": json.Number("25"), "hour": json.Number("0"), "minute": json.Number("0"), "second": json.Number("30.0")}
	wantCurrent := map[string]any{"year": json.Number("2020"), "month": json.Number("6"), "day": json.Number("25"), "hour": json.Number("0"), "minute": json.Number("0"), "second": json.Number("0.0")}
	if !reflect.DeepEqual(got.Details, map[string]any{"previous": wantPrevious, "current": wantCurrent}) {
		t.Fatalf("epoch-order detail=%#v", got.Details)
	}
}

func TestCommittedObservationFixtureHashesAndInventory(t *testing.T) {
	cases := []struct {
		name, hash, marker                          string
		version                                     float64
		epochs, codes, values, carrier, pseudorange int
		firstSatelliteCount                         int
		firstSatellite, firstCode                   string
		firstKind                                   RINEXObservationKind
		firstValue, firstPseudorange, firstCarrierM float64
		firstLLI, firstSSI                          int32
	}{
		{"ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx", "c1fbc120be90d7498b3ff138f28ceb7865ce050ddd9cd2f55ce413e553f2e7e0", "ESBC00DNK", 3.05, 2, 90, 720, 174, 39, 43, "G02", "C1C", RINEXObservationPseudorange, 25847357.745, 25847357.745, 0, -1, 3},
		{"ESBC00DNK_R_20201770000_01D_30S_MO_trim.crx", "73b2294711f317c20a043c290c5d590917b037caac8feb21d74dc7600f55f5c2", "ESBC00DNK", 3.05, 2, 90, 720, 174, 39, 43, "G02", "C1C", RINEXObservationPseudorange, 25847357.745, 25847357.745, 0, -1, 3},
		{"algo0010_2015001_v1_trim.rnx", "f2eae58b37fa267b6f64549de8eb1504473057b46fba1d039b9d2f063b536f22", "ALGO CACS-GSD 883160 Algonquin Park ON Canada", 2.11, 2, 16, 160, 40, 20, 20, "G01", "L1C", RINEXObservationCarrierPhase, 132905208.937, 25291008.79, 25291020.342655797, 4, 5},
		{"algo0010_2015001_v1_trim.crx", "acc0d16347d28fb5911798f792046b1d32b8177a73b8b8fb4e521fa1fcf0af38", "ALGO CACS-GSD 883160 Algonquin Park ON Canada", 2.11, 2, 16, 160, 40, 20, 20, "G01", "L1C", RINEXObservationCarrierPhase, 132905208.937, 25291008.79, 25291020.342655797, 4, 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := readObservationFixture(t, tc.name)
			gotHash := fmt.Sprintf("%x", sha256.Sum256(data))
			if gotHash != tc.hash {
				t.Fatalf("hash=%s, want %s", gotHash, tc.hash)
			}
			if len(tc.name) > 4 && tc.name[len(tc.name)-4:] == ".crx" {
				var err error
				data, err = DecodeCRINEX(data)
				if err != nil {
					t.Fatal(err)
				}
			}
			obs, err := ParseRINEXObservation(data)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := obs.Close(); err != nil {
					t.Error(err)
				}
			}()
			header, err := obs.Header()
			if err != nil {
				t.Fatal(err)
			}
			if header.Version != tc.version || !header.HasMarkerName || header.MarkerName != tc.marker || !header.HasInterval || header.IntervalS != 30 {
				t.Fatalf("header version/marker=(%v,%q), want (%v,%q)", header.Version, header.MarkerName, tc.version, tc.marker)
			}
			codes, err := obs.Codes()
			if err != nil || len(codes) == 0 {
				t.Fatalf("codes=%d err=%v", len(codes), err)
			}
			epochs, err := obs.Epochs()
			if err != nil || len(epochs) == 0 {
				t.Fatalf("epochs=%d err=%v", len(epochs), err)
			}
			values, err := obs.Values(0)
			if err != nil || len(values) == 0 {
				t.Fatalf("values=%d err=%v", len(values), err)
			}
			carrier, err := obs.CarrierPhase(0)
			if err != nil || len(carrier) == 0 {
				t.Fatalf("carrier=%d err=%v", len(carrier), err)
			}
			pseudoranges, err := obs.Pseudoranges(0)
			if err != nil || len(pseudoranges) == 0 {
				t.Fatalf("pseudoranges=%d err=%v", len(pseudoranges), err)
			}
			if len(epochs) != tc.epochs || len(values) != tc.values || len(carrier) != tc.carrier || len(pseudoranges) != tc.pseudorange || len(codes) != tc.codes || header.ObservationCodeCount != tc.codes || epochs[0].SatelliteCount != tc.firstSatelliteCount {
				t.Fatalf("counts epochs=%d codes=%d values=%d carrier=%d pseudoranges=%d", len(epochs), len(codes), len(values), len(carrier), len(pseudoranges))
			}
			if values[0].SatelliteID != tc.firstSatellite || values[0].Code != tc.firstCode || values[0].Kind != tc.firstKind || values[0].Value != tc.firstValue || values[0].LLI != tc.firstLLI || values[0].SSI != tc.firstSSI {
				t.Fatalf("first observation=%+v", values[0])
			}
			if pseudoranges[0].PseudorangeM != tc.firstPseudorange || carrier[0].ValueM != tc.firstCarrierM {
				t.Fatalf("first pseudorange=%+v carrier=%+v", pseudoranges[0], carrier[0])
			}
			clock, err := obs.ReceiverClockPhaseDeviations()
			if err != nil {
				t.Fatal(err)
			}
			if len(clock) != tc.epochs || clock[0].HasPhaseS || clock[1].HasPhaseS {
				t.Fatalf("clock phase=%+v, want two absent samples", clock)
			}
		})
	}
}

func TestRINEXObservationFixtureAndCRINEX(t *testing.T) {
	data := observationFixture(t)
	obs, e := ParseRINEXObservation(data)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if e := obs.Close(); e != nil {
			t.Fatal(e)
		}
	}()
	h, e := obs.Header()
	if e != nil {
		t.Fatal(e)
	}
	if h.Version < 3 || !h.HasMarkerName {
		t.Fatalf("header=%+v", h)
	}
	epochs, e := obs.Epochs()
	if e != nil || len(epochs) == 0 {
		t.Fatalf("epochs=%d err=%v", len(epochs), e)
	}
	codes, e := obs.Codes()
	if e != nil || len(codes) == 0 {
		t.Fatalf("codes=%d err=%v", len(codes), e)
	}
	values, e := obs.Values(0)
	if e != nil || len(values) == 0 {
		t.Fatalf("values=%d err=%v", len(values), e)
	}
	if values[0].SatelliteID != "G02" || values[0].Code != "C1C" || !values[0].HasValue {
		t.Fatalf("first observation=%+v", values[0])
	}
	if values[0].Value != 25847357.745 {
		t.Fatalf("first observation value=%.12g, want frozen fixture value", values[0].Value)
	}
	text, e := obs.RINEXText()
	if e != nil || len(text) == 0 {
		t.Fatalf("text=%d err=%v", len(text), e)
	}
	roundTrip, e := ParseRINEXObservation(append([]byte(nil), text...))
	if e != nil {
		t.Fatal(e)
	}
	if e = roundTrip.Close(); e != nil {
		t.Fatal(e)
	}
	crx, e := EncodeCRINEX(data)
	if e != nil || len(crx) == 0 {
		t.Fatalf("crx=%d err=%v", len(crx), e)
	}
	rnx, e := DecodeCRINEX(crx)
	if e != nil || len(rnx) == 0 {
		t.Fatalf("rnx=%d err=%v", len(rnx), e)
	}
	decoded, e := ParseRINEXObservation(rnx)
	if e != nil {
		t.Fatal(e)
	}
	if e = decoded.Close(); e != nil {
		t.Fatal(e)
	}
	crxFixture := readObservationFixture(t, "ESBC00DNK_R_20201770000_01D_30S_MO_trim.crx")
	decodedFixture, e := DecodeCRINEX(crxFixture)
	if e != nil || len(decodedFixture) == 0 {
		t.Fatalf("decode committed CRINEX fixture: bytes=%d err=%v", len(decodedFixture), e)
	}
	decodedFixtureObs, e := ParseRINEXObservation(decodedFixture)
	if e != nil {
		t.Fatal(e)
	}
	if e = decodedFixtureObs.Close(); e != nil {
		t.Fatal(e)
	}
}

func TestRINEXCarrierPhaseRetainsCorrectionStatusAndConflicts(t *testing.T) {
	data := []byte("     3.05           OBSERVATION DATA    M (MIXED)           RINEX VERSION / TYPE\n" +
		"G    2 C1C L1W                                              SYS / # / OBS TYPES\n" +
		"G L1W  0.25000  01 G01                                      SYS / PHASE SHIFT\n" +
		"G L1W  0.50000  02 G02 G01                                  SYS / PHASE SHIFT\n" +
		"                                                            END OF HEADER\n" +
		"> 2020 01 01 00 00  0.0000000  0  2\n" +
		"G01  20000000.000   105000000.000\n" +
		"G02  21000000.000   110000000.000\n")
	obs, err := ParseRINEXObservation(data)
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, obs)
	rows, err := obs.CarrierPhase(0)
	if err != nil {
		t.Fatal(err)
	}
	rowIndex := -1
	for index, row := range rows {
		if row.Code == "L1W" && row.SatelliteID == "G01" {
			rowIndex = index
			if row.PhaseShiftStatus != RINEXCorrectionAmbiguous || row.PhaseShiftConflictCount != 2 || !math.IsNaN(row.PhaseShiftCycles) {
				t.Fatalf("ambiguous phase correction row = %+v", row)
			}
			break
		}
	}
	if rowIndex < 0 {
		t.Fatal("fixture epoch has no GPS L1C carrier row")
	}
	conflicts, err := obs.CarrierPhaseConflicts(0, rowIndex)
	if err != nil || len(conflicts) != 2 || !conflicts[0].HasCycles || conflicts[0].Cycles != 0.25 || !conflicts[1].HasCycles || conflicts[1].Cycles != 0.5 {
		t.Fatalf("phase-shift conflict records = %+v, %v", conflicts, err)
	}
	if err := obs.Close(); err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 2 || conflicts[1].Cycles != 0.5 {
		t.Fatalf("detached phase-shift conflicts changed after close: %+v", conflicts)
	}
}

func TestRINEXObservationWriteOutcomeRetainsTypedRefusal(t *testing.T) {
	valid, err := ParseRINEXObservation(observationFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, valid)
	written, err := valid.RINEXTextWithOutcome()
	if err != nil || !written.IsOK || written.Status != StatusOK || written.Error != nil || len(written.Text) == 0 {
		t.Fatalf("valid write outcome=%+v err=%v", written, err)
	}
	legacyText, err := valid.RINEXText()
	if err != nil || !bytes.Equal(written.Text, legacyText) {
		t.Fatalf("outcome text differs from existing writer: %v", err)
	}
	if err := valid.Close(); err != nil {
		t.Fatal(err)
	}

	refusalText := []byte("     2.11           OBSERVATION DATA    G (GPS)             RINEX VERSION / TYPE\n" +
		"     1     Z                                                # / TYPES OF OBSERV\n" +
		"G   10  0                                                   SYS / SCALE FACTOR\n" +
		"                                                            END OF HEADER\n" +
		" 15  1  1  0  0  0.0000000  0  1G 1\n" +
		"      1234.567\n")
	refused, err := ParseRINEXObservation(refusalText)
	if err != nil {
		t.Fatalf("parse writer-refusal fixture: %v", err)
	}
	closeAfterTest(t, refused)
	outcome, err := refused.RINEXTextWithOutcome()
	if err != nil || outcome.IsOK || outcome.Status != StatusInvalidArgument || outcome.Error == nil || outcome.Error.Kind != RINEXWriteErrorScaleFactorsInVersionTwo || !outcome.Error.HasCount || outcome.Error.Count != 1 || outcome.Error.Message == "" || outcome.Error.Error() != outcome.Error.Message {
		t.Fatalf("typed write refusal=%+v err=%v", outcome, err)
	}
	message := outcome.Error.Message
	if _, err := refused.RINEXText(); err == nil {
		t.Fatal("existing convenience writer accepted a typed refusal")
	}
	if err := refused.Close(); err != nil {
		t.Fatal(err)
	}
	if outcome.Error.Message != message || outcome.Error.Error() != message {
		t.Fatalf("write refusal snapshot changed after later native call and close: %+v", outcome.Error)
	}

	repaired, err := RepairRINEXObservation(refusalText, nil)
	if err != nil {
		t.Fatalf("repair writer-refusal fixture: %v", err)
	}
	closeAfterTest(t, repaired)
	repairOutcome, err := repaired.RINEXTextWithOutcome()
	if err != nil || repairOutcome.IsOK || repairOutcome.Status != StatusInvalidArgument || repairOutcome.Error == nil || repairOutcome.Error.Kind != RINEXWriteErrorScaleFactorsInVersionTwo || !repairOutcome.Error.HasCount || repairOutcome.Error.Count != 1 || repairOutcome.Error.Message == "" {
		t.Fatalf("typed repair writer refusal=%+v err=%v", repairOutcome, err)
	}
	repairMessage := repairOutcome.Error.Message
	if _, err := repaired.RINEXText(); err == nil {
		t.Fatal("existing repair writer accepted a typed refusal")
	}
	if err := repaired.Close(); err != nil {
		t.Fatal(err)
	}
	if repairOutcome.Error.Message != repairMessage || repairOutcome.Error.Error() != repairMessage {
		t.Fatalf("repair refusal snapshot changed after later call and close: %+v", repairOutcome.Error)
	}
}

func TestRINEXObservationValidationAndConcurrentClose(t *testing.T) {
	obs, e := ParseRINEXObservation(observationFixture(t))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = obs.Values(-1); e == nil {
		t.Fatal("negative epoch accepted")
	}
	if _, _, _, _, e = obs.Observation(0, "G01\x00", "C1C"); e == nil {
		t.Fatal("embedded NUL accepted")
	}
	if e = obs.Close(); e != nil {
		t.Fatal(e)
	}
	if e = obs.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = obs.Version(); e == nil {
		t.Fatal("use after close accepted")
	}
	obs, e = ParseRINEXObservation(observationFixture(t))
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = obs.EpochCount() }()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := obs.Close(); err != nil {
			t.Error(err)
		}
	}()
	wg.Wait()
}

func TestRINEXTextIsIndependent(t *testing.T) {
	data := observationFixture(t)
	obs, e := ParseRINEXObservation(data)
	if e != nil {
		t.Fatal(e)
	}
	data[0] = 'x'
	if version, err := obs.Version(); err != nil || version != 3.05 {
		t.Fatalf("input mutation changed parsed handle: version=%v err=%v", version, err)
	}
	defer func() {
		if err := obs.Close(); err != nil {
			t.Error(err)
		}
	}()
	a, e := obs.RINEXText()
	if e != nil {
		t.Fatal(e)
	}
	b, e := obs.RINEXText()
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("copied text differs")
	}
	a[0] = 'x'
	if bytes.Equal(a, b) {
		t.Fatal("text aliases")
	}
	valuesA, err := obs.Values(0)
	if err != nil {
		t.Fatal(err)
	}
	valuesB, err := obs.Values(0)
	if err != nil {
		t.Fatal(err)
	}
	valuesA[0].Value++
	if valuesA[0].Value == valuesB[0].Value {
		t.Fatal("observation values alias")
	}
}

func TestOwningHandlesCloseAndReadRace(t *testing.T) {
	obs, err := ParseRINEXObservation(observationFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := obs.EpochCount(); return err }, obs.Close)

	data := readObservationFixture(t, "algo0010_2015001_v1_trim.rnx")
	quality, err := ParseObservationQC(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := quality.Summary(); return err }, quality.Close)
	lint, err := LintRINEXObservation(data)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := lint.Summary(); return err }, lint.Close)
	repairOptions := RINEXRepairOptions{DropUnsupported: true}
	repair, err := RepairRINEXObservation(data, &repairOptions)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := repair.Summary(); return err }, repair.Close)

	nav, err := os.ReadFile("testdata/nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	if err != nil {
		t.Fatal(err)
	}
	broadcast, err := ParseBroadcastEphemeris(nav)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := broadcast.RecordCount(); return err }, broadcast.Close)

	body := []byte{0x00, 0x01, 0x02, 0x03}
	frame, err := EncodeRTCMFrame(body)
	if err != nil {
		t.Fatal(err)
	}
	frames, err := ScanRTCMFrames(frame)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := frames.Count(); return err }, frames.Close)
	messages, diagnostics, err := DecodeRTCMStream(frame)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := messages.Count(); return err }, messages.Close)
	assertConcurrentClose(t, func() error { _, err := diagnostics.SkippedCount(); return err }, diagnostics.Close)
	tracker, err := NewRTCMLockTimeTracker()
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, tracker.Reset, tracker.Close)

	sbas, err := NewSBASCorrectionStore()
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, _, err := sbas.PreferredGEO(0); return err }, sbas.Close)
	ssr, err := NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, _, err := ssr.Clock("G01"); return err }, ssr.Close)

	glonass, err := ParseRINEXGLONASSRecords(nav)
	if err != nil {
		t.Fatal(err)
	}
	assertConcurrentClose(t, func() error { _, err := glonass.Count(); return err }, glonass.Close)
}

func TestTypedSelectorValidation(t *testing.T) {
	if err := validateGNSSSystem(GNSSSystem(99)); err == nil {
		t.Fatal("invalid GNSS system accepted")
	}
	if err := validateTimeScale(TimeScale(99)); err == nil {
		t.Fatal("invalid time scale accepted")
	}
	if err := validateRTCMStringField(RTCMAntennaStringField(99)); err == nil {
		t.Fatal("invalid RTCM antenna string field accepted")
	}
	if err := validateSignalModulationKind(SignalModulationKind(99)); err == nil {
		t.Fatal("invalid signal modulation accepted")
	}
	if _, err := ModulationLabel(SignalModulation{Kind: SignalModulationKind(99)}); err == nil {
		t.Fatal("invalid modulation reached native call")
	}
	if _, err := DLLThermalNoiseJitter(BPSK(1), DLLTrackingOptions{}, DLLProcessing(99)); err == nil {
		t.Fatal("invalid DLL processing accepted")
	}
	if _, err := BuildRTCMMSM(RTCMMSMInfo{System: GNSSSystemGPS, Kind: RTCMMSMKind(99)}, nil, nil); err == nil {
		t.Fatal("invalid RTCM MSM kind accepted")
	}
	if _, _, err := MinimumLockTimeMS(RTCMMSMKind(99), 0); err == nil {
		t.Fatal("invalid RTCM MSM selector accepted")
	}
	if _, err := NewSSRCorrectionStore(SSRReferencePoint(99)); err == nil {
		t.Fatal("invalid SSR reference point accepted")
	}
	if err := validateSBASSolveMode(SBASSolveMode(99)); err == nil {
		t.Fatal("invalid SBAS solve mode accepted")
	}
	if err := validateSSRMissingAction(SSRMissingCorrectionAction(99)); err == nil {
		t.Fatal("invalid SSR missing action accepted")
	}
	if err := validateRINEXLintSeverity(RINEXLintSeverity(99)); err == nil {
		t.Fatal("invalid RINEX lint severity accepted")
	}
}

func TestObservablesRoutesWithCommittedProducts(t *testing.T) {
	nav, err := os.ReadFile("testdata/nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	if err != nil {
		t.Fatal(err)
	}
	broadcast, err := ParseBroadcastEphemeris(nav)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := broadcast.Close(); err != nil {
			t.Error(err)
		}
	}()
	records, err := broadcast.Records()
	if err != nil || len(records) == 0 {
		t.Fatalf("broadcast records=%d err=%v", len(records), err)
	}
	broadcastEpoch, err := CivilToJ2000Seconds(CivilDateTime{Year: 2020, Month: 6, Day: 24, Hour: 22})
	if err != nil {
		t.Fatal(err)
	}
	sp3Data, err := os.ReadFile("testdata/trimmed.sp3")
	if err != nil {
		t.Fatal(err)
	}
	sp3, err := LoadSP3(sp3Data)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := sp3.Close(); err != nil {
			t.Error(err)
		}
	}()
	sp3Epochs, err := sp3.Epochs()
	if err != nil || len(sp3Epochs) == 0 {
		t.Fatalf("SP3 epochs=%d err=%v", len(sp3Epochs), err)
	}
	sp3Satellites, err := sp3.Satellites()
	if err != nil || len(sp3Satellites) == 0 {
		t.Fatalf("SP3 satellites=%d err=%v", len(sp3Satellites), err)
	}
	position, err := MissingObservablePositionECEF()
	if err != nil || !math.IsNaN(position[0]) || !math.IsNaN(position[1]) || !math.IsNaN(position[2]) {
		t.Fatalf("missing position=%v err=%v", position, err)
	}
	// The original five-epoch fixture's first query was 11:45. The expanded
	// fixture supplies the same source epoch plus enough neighboring records
	// for the current eleven-node precise interpolation window.
	legacySP3Query, err := CivilToJ2000Seconds(CivilDateTime{Year: 2020, Month: 6, Day: 24, Hour: 11, Minute: 45})
	if err != nil {
		t.Fatalf("old SP3 query time: %v", err)
	}
	queryIndex := -1
	for index, epoch := range sp3Epochs {
		if epoch == legacySP3Query {
			queryIndex = index
			break
		}
	}
	if queryIndex != 5 || len(sp3Epochs) != 13 || queryIndex < 5 || len(sp3Epochs)-queryIndex < 6 {
		t.Fatalf("SP3 fixture no longer contains the original 11:45 query with an 11-node window: index=%d epochs=%d query=%.0f", queryIndex, len(sp3Epochs), legacySP3Query)
	}
	for index := 1; index <= 10; index++ {
		if sp3Epochs[index]-sp3Epochs[index-1] != 900 {
			t.Fatalf("SP3 11-node oracle window cadence at %d = %.17g seconds", index, sp3Epochs[index]-sp3Epochs[index-1])
		}
	}
	hasG08 := false
	for _, satellite := range sp3Satellites {
		if satellite == "G08" {
			hasG08 = true
			break
		}
	}
	if !hasG08 {
		t.Fatal("SP3 fixture lost G08 used by the original public regression")
	}
	var receiver ECEF
	var products referenceFields
	if core44 {
		products = readReferenceFile(t, "products.json")
		xyz := decodeReferenceVector(t, products, "receiver")
		receiver = ECEF{X: xyz[0], Y: xyz[1], Z: xyz[2]}
		_, err := broadcast.PredictObservables(records[0].SatelliteID, ECEF{}, broadcastEpoch, nil)
		var status *StatusError
		if !errors.As(err, &status) || status.Code != StatusInvalidArgument {
			t.Fatalf("undefined receiver frame error = %v", err)
		}
	}
	sp3Rows, err := sp3.EmissionMediaBatch([]string{"G08"}, []float64{legacySP3Query}, receiver, nil)
	if err != nil || len(sp3Rows) != 1 {
		t.Fatalf("SP3 emission rows=%d err=%v", len(sp3Rows), err)
	}
	broadcastRows, err := broadcast.EmissionMediaBatch([]string{records[0].SatelliteID}, []float64{broadcastEpoch}, receiver, nil)
	if err != nil || len(broadcastRows) != 1 {
		t.Fatalf("broadcast emission rows=%d err=%v", len(broadcastRows), err)
	}
	sample, err := broadcast.EphemerisSample([]string{records[0].SatelliteID}, broadcastEpoch, broadcastEpoch+3600, 3600)
	if err != nil || len(sample) != 2 {
		t.Fatalf("broadcast sample rows=%d err=%v", len(sample), err)
	}
	statePosition, stateClock, statePresent, err := broadcast.ObservableState(records[0].SatelliteID, broadcastEpoch)
	if err != nil {
		t.Fatalf("broadcast observable state err=%v", err)
	}
	states, err := broadcast.ObservableStates([]string{records[0].SatelliteID}, []float64{broadcastEpoch})
	if err != nil || len(states) != 1 {
		t.Fatalf("broadcast states=%d err=%v", len(states), err)
	}
	shared, err := broadcast.ObservableStatesShared([]string{records[0].SatelliteID}, broadcastEpoch)
	if err != nil || len(shared) != 1 {
		t.Fatalf("broadcast shared states=%d err=%v", len(shared), err)
	}
	predicted, err := broadcast.PredictObservables(records[0].SatelliteID, receiver, broadcastEpoch, nil)
	if err != nil {
		t.Fatalf("broadcast predicted observables err=%v", err)
	}
	batch, accepted, err := broadcast.PredictObservablesBatch([]PredictRequest{{SatelliteID: records[0].SatelliteID, ReceiverECEF: receiver, TRxJ2000S: broadcastEpoch}}, nil)
	if err != nil || len(batch) != 1 || len(accepted) != 1 {
		t.Fatalf("broadcast predicted batch=%d accepted=%d err=%v", len(batch), len(accepted), err)
	}
	if len(sp3Rows) == 0 || len(broadcastRows) == 0 || len(sample) == 0 || len(states) == 0 || len(shared) == 0 || len(batch) == 0 {
		t.Fatal("observable route returned no rows")
	}
	missingRows, err := broadcast.EmissionMediaBatch([]string{"G32"}, []float64{broadcastEpoch}, receiver, nil)
	if err != nil || len(missingRows) != 1 {
		t.Fatalf("missing broadcast emission rows=%d err=%v", len(missingRows), err)
	}
	missing := missingRows[0]
	if missing.HasPosition || !math.IsNaN(missing.PositionECEFM[0]) || !math.IsNaN(missing.PositionECEFM[1]) || !math.IsNaN(missing.PositionECEFM[2]) || missing.Status != EmissionMediaGap || missing.ResultStatus != StatusSolve {
		t.Fatalf("missing emission sentinel/status = %+v", missing)
	}
	detailedRows, err := broadcast.EmissionMediaBatch([]string{records[0].SatelliteID, "G99"}, []float64{broadcastEpoch, broadcastEpoch}, receiver, nil)
	if err != nil || len(detailedRows) != 2 {
		t.Fatalf("detailed emission rows=%d err=%v", len(detailedRows), err)
	}
	if detailedRows[0].Error != nil || !detailedRows[0].HasPosition || detailedRows[0].Status != EmissionMediaValid || detailedRows[0].ResultStatus != StatusOK {
		t.Fatalf("valid mixed row = %+v", detailedRows[0])
	}
	failed := detailedRows[1].Error
	if failed == nil || failed.Index != 1 || failed.Status != StatusSolve || failed.DecodeError != nil || failed.EngineError == nil || failed.EngineError.Family != EngineErrorFamilyObservables || failed.EngineError.Operation != "sidereon_broadcast_emission_media_batch_at_j2000_s" || failed.EngineError.Kind != "no_ephemeris" || !json.Valid(failed.Payload) || detailedRows[1].Status != EmissionMediaGap || detailedRows[1].ResultStatus != StatusSolve {
		if failed == nil {
			t.Fatalf("failed mixed row envelope/status = %+v", detailedRows[1])
		}
		t.Fatalf("failed mixed row envelope/status = %+v, engine=%+v payload=%s", detailedRows[1], failed.EngineError, failed.Payload)
	}
	var failureFields map[string]json.RawMessage
	if err := failed.EngineError.UnmarshalFields(&failureFields); err != nil || len(failureFields) != 0 {
		t.Fatalf("failed mixed row no_ephemeris fields = %+v, %v", failureFields, err)
	}
	assertBits := func(label string, actual float64, expected uint64) {
		t.Helper()
		if bits := math.Float64bits(actual); bits != expected {
			t.Fatalf("%s bits = %016x, want %016x", label, bits, expected)
		}
	}
	assertMedia := func(label string, row EmissionMediaRow, expected [4]uint64) {
		t.Helper()
		if !row.HasPosition || !row.HasClock || !row.HasIonosphereSlantDelay || !row.HasTroposphereDelay || row.Status != EmissionMediaValid || row.ResultStatus != StatusOK {
			t.Fatalf("%s presence/status = %+v", label, row)
		}
		if core44 {
			checkReferenceFloats(t, label, []float64{row.PositionECEFM[0], row.PositionECEFM[1], row.PositionECEFM[2], row.ClockS},
				referenceField[[]referenceFloat](t, products, label))
			return
		}
		for index := range row.PositionECEFM {
			assertBits(label+" position", row.PositionECEFM[index], expected[index])
		}
		assertBits(label+" clock", row.ClockS, expected[3])
	}
	assertMedia("sp3", sp3Rows[0], [4]uint64{0x415b0f8f0f9db22d, 0xc17540ec987ef9db, 0x41678ed0e05a1cac, 0xbf0442e1be8b9d32})
	assertMedia("broadcast", broadcastRows[0], [4]uint64{0x4174e5f16a0c82aa, 0x41812ab508561eea, 0xc12c036525890f14, 0xbf40e3fbdd7beaad})
	if sample[0].SatelliteID != records[0].SatelliteID || sample[0].Status != EphemerisSampleValid || !sample[0].HasPosition || !sample[0].HasClock || sample[1].Status != EphemerisSampleValid || !sample[1].HasPosition || !sample[1].HasClock {
		t.Fatalf("sample presence/status = %+v", sample)
	}
	for index, expected := range [][4]uint64{
		{0x4174e5f16a0c82aa, 0x41812ab508561eea, 0xc12c036525890f14, 0xbf40e3fbdd7beaad},
		{0x4174e38491022c04, 0x41812a81ddbb90d6, 0xc1300399cef2c78e, 0xbf40e60376ea7ee7},
	} {
		if index >= len(sample) {
			break
		}
		for coordinate := range sample[index].PositionECEFM {
			assertBits(fmt.Sprintf("sample[%d] position[%d]", index, coordinate), sample[index].PositionECEFM[coordinate], expected[coordinate])
		}
		assertBits(fmt.Sprintf("sample[%d] clock", index), sample[index].ClockS, expected[3])
	}
	if !statePresent || statePosition != broadcastRows[0].PositionECEFM || math.Float64bits(stateClock) != math.Float64bits(broadcastRows[0].ClockS) {
		t.Fatalf("observable state = %v, %v, %v", statePosition, stateClock, statePresent)
	}
	for label, state := range map[string]ObservableStateRow{"states": states[0], "shared": shared[0]} {
		if state.ElementStatus != ObservableStateValid || state.ResultStatus != StatusOK || !state.HasClock {
			t.Fatalf("%s presence/status = %+v", label, state)
		}
		if state.PositionECEFM != broadcastRows[0].PositionECEFM || math.Float64bits(state.ClockS) != math.Float64bits(broadcastRows[0].ClockS) {
			t.Fatalf("%s values = %+v", label, state)
		}
	}
	if !predicted.HasSatelliteClock || predicted != batch[0] || !accepted[0] {
		t.Fatalf("predicted/batch = %+v, %+v, accepted=%v", predicted, batch[0], accepted)
	}
	if core44 {
		orbitalEqual(t, referenceField[int64](t, products, "transmit_offset_us"))(predicted.TransmitOffsetUS, nil)
		checkReferenceFloats(t, "prediction", []float64{predicted.GeometricRangeM, predicted.RangeRateMPerS, predicted.DopplerHz,
			predicted.SatelliteClockS, predicted.ElevationDeg, predicted.AzimuthDeg, predicted.TransmitTimeJ2000S},
			referenceField[[]referenceFloat](t, products, "prediction"))
		checkReferenceVector(t, products, "los", predicted.LOSUnit)
		checkReferenceVector(t, products, "position", predicted.SatellitePositionECEFM)
		checkReferenceVector(t, products, "velocity", predicted.SatelliteVelocityMPerS)
		return
	}
	orbitalEqual(t, int64(140618))(predicted.TransmitOffsetUS, nil)
	for index, value := range []float64{predicted.GeometricRangeM, predicted.RangeRateMPerS, predicted.DopplerHz, predicted.SatelliteClockS, predicted.ElevationDeg, predicted.AzimuthDeg, predicted.TransmitTimeJ2000S} {
		assertBits(fmt.Sprintf("predicted scalar[%d]", index), value, [...]uint64{0x41841a04123953f0, 0xbff1252865173d62, 0x4016864b831a3d43, 0xbf40e3fbd84ba469, 0x403f5203b2874418, 0x4056dd79f47ba28e, 0x41c342f04fee003c}[index])
	}
	for index, expected := range [][3]uint64{{0x3fe0a26383e1be54, 0x3feb53f08a085920, 0xbf964c12613259cb}, {0x4174e608821ba771, 0x41812aae03c39c3e, 0xc12c035843c6f304}} {
		for coordinate := range expected {
			var actual float64
			if index == 0 {
				actual = predicted.LOSUnit[coordinate]
			} else {
				actual = predicted.SatellitePositionECEFM[coordinate]
			}
			assertBits(fmt.Sprintf("predicted vector[%d]", coordinate), actual, expected[coordinate])
		}
	}
}

func TestRTCMFrameRoundTripAndDiagnostics(t *testing.T) {
	body := []byte{0x00, 0x01, 0x02, 0x03}
	frame, e := EncodeRTCMFrame(body)
	if e != nil {
		t.Fatal(e)
	}
	frames, e := ScanRTCMFrames(frame)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := frames.Close(); err != nil {
			t.Error(err)
		}
	}()
	if n, e := frames.Count(); e != nil || n != 1 {
		t.Fatalf("frames=%d err=%v", n, e)
	}
	got, e := frames.Body(0)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("body=%x want %x", got, body)
	}
	messages, e := DecodeRTCM(frame)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := messages.Close(); err != nil {
			t.Error(err)
		}
	}()
	if n, e := messages.Count(); e != nil || n != 1 {
		t.Fatalf("messages=%d err=%v", n, e)
	}
	bad := append([]byte(nil), frame...)
	bad[len(bad)-1] ^= 1
	if _, _, e = DecodeRTCMFrame(bad); e == nil {
		t.Fatal("strict frame decoder accepted bad CRC")
	}
	if _, _, e = DecodeRTCMFrame(frame[:len(frame)-1]); e == nil {
		t.Fatal("strict frame decoder accepted truncation")
	}
	if _, e = DecodeRTCM(bad); e == nil {
		t.Fatal("strict stream decoder accepted a bad CRC")
	}
	m, diag, e := DecodeRTCMStream(append(bad, frame...))
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := m.Close(); err != nil {
			t.Error(err)
		}
	}()
	defer func() {
		if err := diag.Close(); err != nil {
			t.Error(err)
		}
	}()
	if n, e := m.Count(); e != nil || n != 1 {
		t.Fatalf("stream messages=%d err=%v", n, e)
	}
	resync, e := diag.ResyncBytes()
	if e != nil || resync == 0 {
		t.Fatalf("stream resync bytes=%d err=%v", resync, e)
	}
	malformedBody := []byte{0x3e, 0xe0} // RTCM message 1006 with a truncated body.
	malformedFrame, e := EncodeRTCMFrame(malformedBody)
	if e != nil {
		t.Fatal(e)
	}
	_, malformedDiag, e := DecodeRTCMStream(malformedFrame)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := malformedDiag.Close(); err != nil {
			t.Error(err)
		}
	}()
	if skipped, e := malformedDiag.SkippedCount(); e != nil || skipped != 1 {
		t.Fatalf("malformed skipped=%d err=%v", skipped, e)
	}
	skip, e := malformedDiag.Skipped(0)
	if e != nil || !skip.HasMessageNumber || skip.MessageNumber != 1006 || skip.Reason != RTCMFrameTruncated {
		t.Fatalf("malformed skip=%+v err=%v", skip, e)
	}
	if message, e := malformedDiag.SkippedMessage(0); e != nil || message != "" {
		t.Fatalf("truncated skip message=%q err=%v", message, e)
	}
}

func TestObservationQualityLintRepairAndSignalValidation(t *testing.T) {
	data := readObservationFixture(t, "algo0010_2015001_v1_trim.rnx")
	obs, err := ParseRINEXObservation(data)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := obs.Close(); err != nil {
			t.Fatal(err)
		}
	}()
	options, err := NewObservationQCOptions()
	if err != nil {
		t.Fatal(err)
	}
	report, err := obs.Quality(&options)
	if err != nil {
		t.Fatal(err)
	}
	qcSummary, err := report.Summary()
	if err != nil {
		t.Fatal(err)
	}
	wantQCSummary := ObservationQCSummary{TotalEpochRecords: 2, ObservationEpochs: 2, IntervalS: 30, HasInterval: true, IntervalSource: ObservationQCIntervalSource(1), SatelliteCount: 20, SatelliteSignalCount: 153, SystemSignalCount: 16}
	if qcSummary != wantQCSummary {
		t.Fatalf("QC summary=%+v, want %+v", qcSummary, wantQCSummary)
	}
	if _, err := report.Gaps(); err != nil {
		t.Fatal(err)
	}
	if _, err := report.ClockJumps(); err != nil {
		t.Fatal(err)
	}
	if _, err := report.CycleSlips(); err != nil {
		t.Fatal(err)
	}
	cycleSlipSystems, err := report.CycleSlipSystems()
	if err != nil {
		t.Fatal(err)
	}
	if len(cycleSlipSystems) != 1 || cycleSlipSystems[0].System != GNSSSystemGPS || cycleSlipSystems[0].Observations != 23 || cycleSlipSystems[0].Slips != 0 {
		t.Fatalf("dual-frequency cycle-slip systems = %+v, want GPS only (GLONASS has no resolvable channel pair in this RINEX 2.11 fixture)", cycleSlipSystems)
	}
	if _, err := report.Satellites(); err != nil {
		t.Fatal(err)
	}
	if _, err := report.SatelliteSignals(); err != nil {
		t.Fatal(err)
	}
	systemSignals, err := report.SystemSignals()
	if err != nil {
		t.Fatal(err)
	}
	gpsC2 := map[string]int{}
	for _, signal := range systemSignals {
		if signal.System == GNSSSystemGPS && (signal.Code == "C2X" || signal.Code == "C2W" || signal.Code == "C2C") {
			gpsC2[signal.Code] = signal.ValueObservations
		}
	}
	if len(gpsC2) != 2 || gpsC2["C2X"] != 10 || gpsC2["C2W"] != 23 {
		t.Fatalf("RINEX 2.11 GPS L2 signal counts = %+v, want C2X=10 and C2W=23", gpsC2)
	}
	if _, err := report.SatelliteMultipath(); err != nil {
		t.Fatal(err)
	}
	if _, err := report.SystemMultipath(); err != nil {
		t.Fatal(err)
	}
	textRender, err := report.Text()
	if err != nil || len(textRender) == 0 {
		t.Fatalf("quality text bytes=%d err=%v", len(textRender), err)
	}
	htmlRender, err := report.HTML()
	if err != nil || len(htmlRender) == 0 {
		t.Fatalf("quality HTML bytes=%d err=%v", len(htmlRender), err)
	}
	jsonA, err := report.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(textRender)); got != "42152036aa54398d0d41f0fa50b2f202d3cc9e01d3edfb3cf398f7c734a39f43" {
		t.Fatalf("quality text hash = %s", got)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(htmlRender)); got != "8e35c7a39d5dc8d13236dfa68ff9efedace09f3f6848f5b72f960a3e1fefbd8b" {
		t.Fatalf("quality HTML hash = %s", got)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(jsonA)); got != "2ad9fd34da62e6986cc66a61b40f4e8235df865d8bc8fc0eac8f2b99160d8d36" {
		t.Fatalf("quality JSON hash = %s", got)
	}
	jsonB, err := report.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(jsonA, jsonB) {
		t.Fatal("quality JSON copies differ")
	}
	jsonA[0] ^= 1
	if bytes.Equal(jsonA, jsonB) {
		t.Fatal("quality JSON output aliases")
	}
	if err := report.Close(); err != nil {
		t.Fatal(err)
	}
	if err := report.Close(); err != nil {
		t.Fatal(err)
	}

	lint, err := LintRINEXObservation(data)
	if err != nil {
		t.Fatal(err)
	}
	lintSummary, err := lint.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if lintSummary != (RINEXLintSummary{FindingCount: 9, ErrorCount: 8, InfoCount: 1, IsClean: false}) {
		t.Fatalf("lint summary=%+v", lintSummary)
	}
	findings, err := lint.Findings()
	if err != nil {
		t.Fatal(err)
	}
	wantFindings := []RINEXLintFinding{
		{Kind: "ObsUnretainedHeader", SpecRef: "RINEX 3.05 section 6.6", Details: map[string]any{"label": "WAVELENGTH FACT L1/2"}, Code: "OBS-H90", Severity: RINEXLintInfo, HasField: true, Field: "header"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R05", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R05", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R06", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R06", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R07", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R07", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R09", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R09", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R15", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R15", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R16", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R16", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R17", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R17", HasField: true, Field: "GLONASS SLOT / FRQ #"},
		{Kind: "ObsGlonassSlotIssue", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"satellite": "R24", "issue": "missing slot"}, Code: "OBS-H12", Severity: RINEXLintError, HasSatellite: true, Satellite: "R24", HasField: true, Field: "GLONASS SLOT / FRQ #"},
	}
	if len(findings) != len(wantFindings) {
		t.Fatalf("lint findings=%+v", findings)
	}
	for index := range wantFindings {
		if !reflect.DeepEqual(findings[index], wantFindings[index]) {
			t.Fatalf("lint finding[%d]=%+v want %+v", index, findings[index], wantFindings[index])
		}
	}
	if err := lint.Close(); err != nil {
		t.Fatal(err)
	}
	repairOptions, err := NewRINEXRepairOptions()
	if err != nil {
		t.Fatal(err)
	}
	repairOptions.DropUnsupported = true
	repair, err := RepairRINEXObservation(data, &repairOptions)
	if err != nil {
		t.Fatal(err)
	}
	repairSummary, err := repair.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if repairSummary != (RINEXLintSummary{FindingCount: 8, ErrorCount: 8, IsClean: false}) {
		t.Fatalf("repair summary=%+v", repairSummary)
	}
	actions, err := repair.Actions()
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 1 || actions[0] != (RINEXRepairAction{ID: "OBS-H90", Message: "dropped 1 unretained header records"}) {
		t.Fatalf("repair actions=%+v", actions)
	}
	repairedText, err := repair.RINEXText()
	if err != nil {
		t.Fatal(err)
	}
	if len(repairedText) == 0 {
		t.Fatal("empty repaired RINEX output")
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(repairedText)); got != "7a2198f2760ba178387913a5c118e6e45f033f48e823e43bdc6c3db189f89107" {
		t.Fatalf("repair text hash = %s", got)
	}
	// Repaired RINEX 2.11 output must remain readable as RINEX 2.11; older
	// output used RINEX 3 epoch records under this version header.
	reparsedRepair, err := ParseRINEXObservation(repairedText)
	if err != nil {
		t.Fatalf("repaired RINEX is not parseable: %v", err)
	}
	reparsedQuality, err := reparsedRepair.Quality(&options)
	if err != nil {
		t.Fatal(err)
	}
	reparsedSummary, err := reparsedQuality.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if reparsedSummary != wantQCSummary {
		t.Fatalf("repaired observation summary=%+v, want %+v", reparsedSummary, wantQCSummary)
	}
	if err := reparsedQuality.Close(); err != nil {
		t.Fatal(err)
	}
	if err := reparsedRepair.Close(); err != nil {
		t.Fatal(err)
	}
	if err := repair.Close(); err != nil {
		t.Fatal(err)
	}
	crxRepair, err := RepairRINEXObservation(readObservationFixture(t, "ESBC00DNK_R_20201770000_01D_30S_MO_trim.crx"), &repairOptions)
	if err != nil {
		t.Fatal(err)
	}
	repairedCRX, err := crxRepair.CRINEXText()
	if err != nil {
		t.Fatal(err)
	}
	repairedRNX, err := DecodeCRINEX(repairedCRX)
	if err != nil {
		t.Fatal(err)
	}
	reparsedCRX, err := ParseRINEXObservation(repairedRNX)
	if err != nil {
		t.Fatal(err)
	}
	if err := reparsedCRX.Close(); err != nil {
		t.Fatal(err)
	}
	if err := crxRepair.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := RINEXObservationFrequency(GNSSSystem(99), "C1C", 3.04, nil); err == nil {
		t.Fatal("invalid signal mapping accepted")
	}
	if _, err := RINEXObservationFrequency(GNSSSystem(1), "C1C\x00", 3.04, nil); err == nil {
		t.Fatal("embedded NUL accepted by signal mapping")
	}
	if _, err := RINEXObservationFrequency(GNSSSystem(1), "C1234567", 3.04, nil); err == nil {
		t.Fatal("overlong observation code accepted")
	}
	code, err := CACode(1)
	if err != nil || len(code) != 1023 {
		t.Fatalf("C/A code length=%d err=%v", len(code), err)
	}
	chip, err := CAChip(1, 0)
	if err != nil || chip != code[0] {
		t.Fatalf("C/A first chip=%d code[0]=%d err=%v", chip, code[0], err)
	}
	label, err := ModulationLabel(BPSK(1))
	if err != nil || label == "" {
		t.Fatalf("modulation label=%q err=%v", label, err)
	}
}

func replaceFirstFindingMutation(t *testing.T, data []byte, old, replacement string) []byte {
	t.Helper()
	if len(old) != len(replacement) {
		t.Fatalf("mutation changes width: %q => %q", old, replacement)
	}
	out := append([]byte(nil), data...)
	index := bytes.Index(out, []byte(old))
	if index < 0 {
		t.Fatalf("fixture lacks mutation text %q", old)
	}
	copy(out[index:index+len(old)], replacement)
	return out
}

func TestRINEXLintFindingHeaderMutations(t *testing.T) {
	base := readObservationFixture(t, "algo0010_2015001_v1_trim.rnx")
	tests := []struct {
		name   string
		mutate func(*testing.T, []byte) []byte
		want   RINEXLintFinding
	}{
		{
			name: "interval mismatch",
			mutate: func(t *testing.T, data []byte) []byte {
				return replaceFirstFindingMutation(t, data, "30.0000", "01.0000")
			},
			want: RINEXLintFinding{Kind: "ObsIntervalMismatch", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"declared_s": json.Number("1.0"), "observed_s": json.Number("30.0")}, Code: "OBS-H09", Severity: RINEXLintWarning, Repairable: true, HasField: true, Field: "INTERVAL"},
		},
		{
			name: "implausible approximate position",
			mutate: func(t *testing.T, data []byte) []byte {
				data = replaceFirstFindingMutation(t, data, "918129.4000", "     1.0000")
				data = replaceFirstFindingMutation(t, data, "-4346071.2000", "       1.0000")
				return replaceFirstFindingMutation(t, data, "4561977.8000", "      1.0000")
			},
			want: RINEXLintFinding{Kind: "ObsImplausibleApproxPosition", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{"radius_m": json.Number("1.7320508075688772")}, Code: "OBS-H17", Severity: RINEXLintWarning, HasField: true, Field: "APPROX POSITION XYZ"},
		},
		{
			name: "first observation time mismatch",
			mutate: func(t *testing.T, data []byte) []byte {
				return replaceFirstFindingMutation(t, data, "  2015     1     1     0     0    0.0000000", "  2015     1     2     0     0    0.0000000")
			},
			want: RINEXLintFinding{Kind: "ObsTimeOfFirstMismatch", SpecRef: "RINEX 3.05 Table A2", Details: map[string]any{
				"declared":       map[string]any{"year": json.Number("2015"), "month": json.Number("1"), "day": json.Number("2"), "hour": json.Number("0"), "minute": json.Number("0"), "second": json.Number("0.0")},
				"declared_scale": "GPST",
				"observed":       map[string]any{"year": json.Number("2015"), "month": json.Number("1"), "day": json.Number("1"), "hour": json.Number("0"), "minute": json.Number("0"), "second": json.Number("0.0")},
				"observed_scale": "GPST",
			}, Code: "OBS-H07", Severity: RINEXLintError, Repairable: true, HasField: true, Field: "TIME OF FIRST OBS"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report, err := LintRINEXObservation(test.mutate(t, base))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := report.Close(); err != nil {
					t.Errorf("close lint report: %v", err)
				}
			})
			findings, err := report.Findings()
			if err != nil {
				t.Fatal(err)
			}
			var got *RINEXLintFinding
			for i := range findings {
				if findings[i].Code == test.want.Code {
					got = &findings[i]
					break
				}
			}
			if got == nil || !reflect.DeepEqual(*got, test.want) {
				t.Fatalf("finding = %#v, want %#v", got, test.want)
			}
		})
	}
}
