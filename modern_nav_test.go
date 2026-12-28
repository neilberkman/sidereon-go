//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bufio"
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"sidereon.dev/go/v4/internal/native"
)

// The expected values come from the engine itself: scripts/orbital-fixtures
// (dynamics.py --modern-nav) evaluates the same files with sidereon-core.
const stationTRxJ2000S = 820_756_800.0

var modernSignals = map[string]BeiDouSPPSignal{
	"B1I": BeiDouSPPSignalB1I, "B2I": BeiDouSPPSignalB2I, "B3I": BeiDouSPPSignalB3I, "B1C": BeiDouSPPSignalB1C,
	"B1C_DATA": BeiDouSPPSignalB1CData, "B1C_PILOT": BeiDouSPPSignalB1CPilot, "B2A_DATA": BeiDouSPPSignalB2AData,
	"B2A_PILOT": BeiDouSPPSignalB2APilot, "B2B_I": BeiDouSPPSignalB2BI,
}

var debugTimeScales = map[string]TimeScale{"Gpst": GPST, "Bdt": BDT, "Gst": GST, "Qzsst": QZSST}

func readModernNav(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "rinex_nav_modern", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func optionalBits(t *testing.T, label string, has bool, value float64, want any) {
	t.Helper()
	if want == nil {
		if has {
			t.Fatalf("%s present, want absent", label)
		}
		return
	}
	if !has {
		t.Fatalf("%s absent, want %v", label, want)
	}
	requireBit(t, label, value, want)
}

func optionalInt(t *testing.T, label string, has bool, value int64, want any) {
	t.Helper()
	if want == nil {
		if has {
			t.Fatalf("%s present, want absent", label)
		}
		return
	}
	if !has || value != jsonInt(t, want) {
		t.Fatalf("%s = (%v, %d), want %v", label, has, value, want)
	}
}

func requireDelayResult(t *testing.T, label string, got float64, err error, want any) {
	t.Helper()
	w := want.(map[string]any)
	if ok, present := w["ok"]; present {
		if err != nil {
			t.Fatalf("%s: %v, want %v", label, err, ok)
		}
		requireBit(t, label, got, ok)
		return
	}
	debug := w["err"].(string)
	requireEngineError(t, label, err, EngineErrorFamilyRINEXNav, engineKindFromDebug(debug))
	var navErr *RINEXNavError
	if !errors.As(err, &navErr) {
		t.Fatalf("%s: %T is not a RINEXNavError", label, err)
	}
}

func requireModernRecord(t *testing.T, label string, r ModernBroadcastRecord, want any) {
	t.Helper()
	if r.SatelliteID != jsonAt(t, want, "satellite") || int64(r.Message) != jsonInt(t, jsonAt(t, want, "message")) {
		t.Fatalf("%s identity = %s/%d, want %v", label, r.SatelliteID, r.Message, want)
	}
	e := r.ClockEpoch
	requireBits(t, label+".clock_epoch", []float64{float64(e.Year), float64(e.Month), float64(e.Day), float64(e.Hour), float64(e.Minute), e.Second}, jsonAt(t, want, "clock_epoch"))
	for _, c := range []struct {
		key string
		v   GNSSWeekTow
	}{{"toc", r.Toc}, {"toe", r.Toe}} {
		w := jsonAt(t, want, c.key)
		if c.v.System != debugTimeScales[jsonAt(t, w, "system").(string)] || int64(c.v.Week) != jsonInt(t, jsonAt(t, w, "week")) {
			t.Fatalf("%s.%s = %+v, want %v", label, c.key, c.v, w)
		}
		requireBit(t, label+"."+c.key+".tow", c.v.TOWSeconds, jsonAt(t, w, "tow"))
	}
	k := r.Elements
	requireBits(t, label+".elements", []float64{k.SqrtA, k.E, k.M0, k.DeltaN, k.Omega0, k.I0, k.Omega, k.OmegaDot, k.IDot, k.CUC, k.CUS, k.CRC, k.CRS, k.CIC, k.CIS, k.ToeSOW}, jsonAt(t, want, "elements"))
	requireBits(t, label+".clock", []float64{r.Clock.AF0, r.Clock.AF1, r.Clock.AF2, r.Clock.TocSOW}, jsonAt(t, want, "clock"))
	optionalBits(t, label+".adot", r.HasADotMPerS, r.ADotMPerS, jsonAt(t, want, "adot_m_s"))
	optionalBits(t, label+".delta_n_dot", r.HasDeltaNDotRadPerS2, r.DeltaNDotRadPerS2, jsonAt(t, want, "delta_n_dot_rad_s2"))
	optionalInt(t, label+".health", r.HasHealth, int64(r.Health), jsonAt(t, want, "health"))
	optionalBits(t, label+".stated_tx", r.HasStatedTransmissionTimeSOW, r.StatedTransmissionTimeSOW, jsonAt(t, want, "stated_transmission_time_sow"))
	p := jsonAt(t, want, "parameters")
	if int64(r.ParametersKind) != jsonInt(t, jsonAt(t, p, "kind")) {
		t.Fatalf("%s parameters kind = %d, want %v", label, r.ParametersKind, p)
	}
	empty := func(v any) bool { return v == nil }
	if r.ParametersKind == ModernNavParametersBeiDou {
		f := r.BeiDou
		if r.NavIC != (NavICL1Fields{}) {
			t.Fatalf("%s carries NavIC fields", label)
		}
		optionalInt(t, label+".satellite_type", f.HasSatelliteType, int64(f.SatelliteType), jsonAt(t, p, "satellite_type"))
		optionalBits(t, label+".top_sow", f.HasTopSOW, f.TopSOW, jsonAt(t, p, "top_sow"))
		for i := 0; i < 4; i++ {
			optionalInt(t, label+".sisai"+strconv.Itoa(i), f.HasSISAI[i], int64(f.SISAI[i]), jsonAt(t, p, "sisai", i))
		}
		optionalInt(t, label+".sismai", f.HasSISMAI, int64(f.SISMAI), jsonAt(t, p, "sismai"))
		optionalInt(t, label+".integrity", f.HasIntegrity, int64(f.Integrity), jsonAt(t, p, "integrity"))
		optionalBits(t, label+".isc_b1cd", f.HasISCB1CDS, f.ISCB1CDS, jsonAt(t, p, "isc_b1cd_s"))
		optionalBits(t, label+".isc_b2ad", f.HasISCB2ADS, f.ISCB2ADS, jsonAt(t, p, "isc_b2ad_s"))
		optionalBits(t, label+".tgd_b1cp", f.HasTGDB1CPS, f.TGDB1CPS, jsonAt(t, p, "tgd_b1cp_s"))
		optionalBits(t, label+".tgd_b2ap", f.HasTGDB2APS, f.TGDB2APS, jsonAt(t, p, "tgd_b2ap_s"))
		optionalBits(t, label+".tgd_b2bi", f.HasTGDB2BIS, f.TGDB2BIS, jsonAt(t, p, "tgd_b2bi_s"))
		optionalInt(t, label+".iode", f.HasIODE, int64(f.IODE), jsonAt(t, p, "iode"))
		optionalInt(t, label+".iodc", f.HasIODC, int64(f.IODC), jsonAt(t, p, "iodc"))
	} else {
		f := r.NavIC
		if r.BeiDou != (BeiDouCNAVFields{}) {
			t.Fatalf("%s carries BeiDou fields", label)
		}
		optionalInt(t, label+".iodec", f.HasIODEC, int64(f.IODEC), jsonAt(t, p, "iodec"))
		optionalInt(t, label+".urai", f.HasURAI, int64(f.URAI), jsonAt(t, p, "urai"))
		optionalInt(t, label+".rsf", f.HasRSF, int64(f.RSF), jsonAt(t, p, "rsf"))
		optionalBits(t, label+".tgd_l1p_l5", f.HasTGDL1PL5S, f.TGDL1PL5S, jsonAt(t, p, "tgd_l1p_l5_s"))
		optionalBits(t, label+".tgd_s_l5", f.HasTGDSL5S, f.TGDSL5S, jsonAt(t, p, "tgd_s_l5_s"))
		optionalBits(t, label+".isc_s_l1p", f.HasISCSL1PS, f.ISCSL1PS, jsonAt(t, p, "isc_s_l1p_s"))
		optionalBits(t, label+".isc_l1d_l1p", f.HasISCL1DL1PS, f.ISCL1DL1PS, jsonAt(t, p, "isc_l1d_l1p_s"))
		optionalBits(t, label+".isc_l1p_s", f.HasISCL1PSS, f.ISCL1PSS, jsonAt(t, p, "isc_l1p_s_s"))
		optionalBits(t, label+".isc_l1d_s", f.HasISCL1DSS, f.ISCL1DSS, jsonAt(t, p, "isc_l1d_s_s"))
	}
	_ = empty
}

func requireModernDerived(t *testing.T, label string, r ModernBroadcastRecord, want any) {
	t.Helper()
	if err := r.Validate(); err != nil {
		t.Fatalf("%s Validate: %v", label, err)
	}
	issue, present, err := r.Issue()
	if err != nil {
		t.Fatal(err)
	}
	optionalInt(t, label+".issue", present, int64(issue), jsonAt(t, want, "issue"))
	limit, present, err := r.ValidityLimitS()
	if err != nil {
		t.Fatal(err)
	}
	optionalBits(t, label+".validity", present, limit, jsonAt(t, want, "validity_limit_s"))
	if usable, err := r.IsUsable(); err != nil || usable != jsonAt(t, want, "is_usable") {
		t.Fatalf("%s IsUsable = %v, %v", label, usable, err)
	}
	deltaA, present, err := r.DeltaAM()
	if err != nil {
		t.Fatal(err)
	}
	optionalBits(t, label+".delta_a", present, deltaA, jsonAt(t, want, "delta_a_m"))
	sow, present, err := r.TransmissionTimeSOW()
	if err != nil {
		t.Fatal(err)
	}
	optionalBits(t, label+".tx_sow", present, sow, jsonAt(t, want, "transmission_time_sow"))
	for _, d := range jsonAt(t, want, "beidou_delays").([]any) {
		name := jsonAt(t, d, "signal").(string)
		v, err := r.BeiDouCodeDelayS(modernSignals[name])
		requireDelayResult(t, label+".delay."+name, v, err, jsonAt(t, d, "delay"))
	}
	if r.ParametersKind == ModernNavParametersBeiDou {
		v, err := r.BeiDouIonosphereFreeDelayS(BeiDouSPPSignalB1CPilot, BeiDouSPPSignalB2APilot)
		requireDelayResult(t, label+".if_b1cp_b2ap", v, err, jsonAt(t, want, "beidou_if_b1cp_b2ap"))
		v, err = r.BeiDouIonosphereFreeDelayS(BeiDouSPPSignalB1I, BeiDouSPPSignalB3I)
		requireDelayResult(t, label+".if_b1i_b3i", v, err, jsonAt(t, want, "beidou_if_b1i_b3i"))
		if _, err := r.NavICL5CodeDelayS(); err == nil {
			t.Fatalf("%s NavICL5CodeDelayS accepted a BeiDou record", label)
		}
	} else {
		v, err := r.NavICL1CodeDelayS(false)
		requireDelayResult(t, label+".l1_pilot", v, err, jsonAt(t, want, "navic_l1_pilot"))
		v, err = r.NavICL1CodeDelayS(true)
		requireDelayResult(t, label+".l1_data", v, err, jsonAt(t, want, "navic_l1_data"))
		v, err = r.NavICL5CodeDelayS()
		requireDelayResult(t, label+".l5", v, err, jsonAt(t, want, "navic_l5"))
		if _, err := r.BeiDouCodeDelayS(BeiDouSPPSignalB1CPilot); err == nil {
			t.Fatalf("%s BeiDouCodeDelayS accepted a NavIC record", label)
		}
	}
	for i, ev := range jsonAt(t, want, "evaluations").([]any) {
		toe, toc := jsonFloat(t, jsonAt(t, ev, "toe_offset")), jsonFloat(t, jsonAt(t, ev, "toc_offset"))
		got, err := r.Evaluate(toe, toc)
		if errText, failed := ev.(map[string]any)["err"]; failed {
			if err == nil {
				t.Fatalf("%s evaluation %d accepted, want %v", label, i, errText)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s evaluation %d: %v", label, i, err)
		}
		o := got.State.Orbit
		requireBits(t, label+".orbit", []float64{o.A, o.N0, o.N, o.TK, o.MK, o.EccentricAnomaly, o.SinE, o.CosE, o.Nu, o.Phi, o.S2, o.C2, o.DU, o.DR, o.DI, o.U, o.R, o.I, o.XP, o.YP, o.OmegaK, o.XM, o.YM, o.ZM}, jsonAt(t, ev, "state", "orbit"))
		if int64(o.KeplerIterations) != jsonInt(t, jsonAt(t, ev, "state", "kepler_iterations")) {
			t.Fatalf("%s kepler iterations = %d", label, o.KeplerIterations)
		}
		c := got.State.Clock
		requireBits(t, label+".clock", []float64{c.ClockPolynomialS, c.RelativisticS, c.GroupDelayS, c.TotalS}, jsonAt(t, ev, "state", "clock"))
		requireBits(t, label+".velocity", got.VelocityMPerS[:], jsonAt(t, ev, "velocity"))
	}
	text, err := r.ToRINEX()
	if err != nil || string(text) != jsonAt(t, want, "rinex") {
		t.Fatalf("%s ToRINEX = %q, %v\nwant %q", label, text, err, jsonAt(t, want, "rinex"))
	}
}

func TestModernNavRecordsBitExact(t *testing.T) {
	if !native.ModernNavConstantsMatchHeader() {
		t.Fatal("modern navigation constants disagree with the vendored C header")
	}
	golden := loadEngineFixture(t, "modern_nav.json")
	for _, file := range []string{"beidou", "navic"} {
		data := readModernNav(t, file+".rnx")
		records, err := ParseRINEXNavModernRecords(data)
		if err != nil {
			t.Fatal(err)
		}
		want := jsonAt(t, golden, file, "records").([]any)
		if len(records) != len(want) {
			t.Fatalf("%s: %d records, want %d", file, len(records), len(want))
		}
		for i, r := range records {
			label := file + "[" + strconv.Itoa(i) + "]"
			requireModernRecord(t, label, r, want[i])
			requireModernDerived(t, label, r, want[i])
		}
		first, err := ModernBroadcastRecordFromRINEX([]byte(jsonAt(t, want[0], "rinex").(string)))
		if err != nil {
			t.Fatal(err)
		}
		requireModernRecord(t, file+".from_rinex", first, jsonAt(t, golden, file, "first_frame_record"))
		encoded, err := EncodeRINEXNavV4Modern(records)
		if err != nil || string(encoded) != jsonAt(t, golden, file, "encoded") {
			t.Fatalf("%s EncodeRINEXNavV4Modern = %v\n%s", file, err, encoded)
		}
		reparsed, err := ParseRINEXNavModernRecords(encoded)
		if err != nil || len(reparsed) != len(records) {
			t.Fatalf("%s reparsed encoding = %d, %v", file, len(reparsed), err)
		}
		for i := range records {
			if reparsed[i] != records[i] {
				t.Fatalf("%s reparsed record %d differs", file, i)
			}
		}
	}

	beidou, err := ParseRINEXNavModernRecords(readModernNav(t, "beidou.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	navic, err := ParseRINEXNavModernRecords(readModernNav(t, "navic.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	// Fields of the inactive message kind and invalid flags are refused.
	mixed := beidou[0]
	mixed.NavIC.HasIODEC = true
	if err := mixed.Validate(); err == nil {
		t.Fatal("Validate accepted NavIC fields on a BeiDou record")
	}
	mixed = navic[0]
	mixed.BeiDou.HasIODE = true
	if _, err := mixed.ToRINEX(); err == nil {
		t.Fatal("ToRINEX accepted BeiDou fields on a NavIC record")
	}
	badKind := beidou[0]
	badKind.ParametersKind = ModernNavParametersKind(7)
	if err := badKind.Validate(); err == nil {
		t.Fatal("Validate accepted parameters kind 7")
	}
	badMessage := beidou[0]
	badMessage.Message = ModernNavMessage(9)
	if err := badMessage.Validate(); err == nil {
		t.Fatal("Validate accepted message 9")
	}
	badToken := beidou[0]
	badToken.SatelliteID = "C1\x009"
	if err := badToken.Validate(); err == nil {
		t.Fatal("Validate accepted an embedded NUL")
	}
	badElements := beidou[0]
	badElements.Elements.E = math.NaN()
	if err := badElements.Validate(); err == nil {
		t.Fatal("Validate accepted a NaN eccentricity")
	} else {
		requireEngineError(t, "NaN eccentricity", err, EngineErrorFamilyRINEXNav, mustEngineKind(t, err))
	}
	if _, err := ModernBroadcastRecordFromRINEX([]byte("> EPH C19 CNV9\n")); err == nil {
		t.Fatal("ModernBroadcastRecordFromRINEX accepted CNV9")
	}
	if _, err := ModernBroadcastRecordFromRINEX(nil); err == nil {
		t.Fatal("ModernBroadcastRecordFromRINEX accepted an empty frame")
	}
	if records, err := ParseRINEXNavModernRecords(readModernNav(t, "station.rnx")); err != nil || len(records) != 9 {
		t.Fatalf("station records = %d, %v", len(records), err)
	}
	if encoded, err := EncodeRINEXNavV4Modern(nil); err != nil || len(encoded) == 0 {
		t.Fatalf("EncodeRINEXNavV4Modern(nil) = %q, %v", encoded, err)
	}

	defaults, err := DefaultBeiDouCNAVFields()
	if err != nil || defaults != (BeiDouCNAVFields{}) {
		t.Fatalf("DefaultBeiDouCNAVFields = %+v, %v", defaults, err)
	}
	navicDefaults, err := DefaultNavICL1Fields()
	if err != nil || navicDefaults != (NavICL1Fields{}) {
		t.Fatalf("DefaultNavICL1Fields = %+v, %v", navicDefaults, err)
	}
	for token, message := range map[string]ModernNavMessage{"CNV1": ModernNavMessageBeiDouCNAV1, "CNV2": ModernNavMessageBeiDouCNAV2, "CNV3": ModernNavMessageBeiDouCNAV3} {
		got, found, err := ModernNavMessageFromRINEX(GNSSSystemBeiDou, token)
		if err != nil || !found || got != message {
			t.Fatalf("ModernNavMessageFromRINEX(BeiDou, %s) = %d, %v, %v", token, got, found, err)
		}
		if text, err := message.RINEXToken(); err != nil || text != token {
			t.Fatalf("%d.RINEXToken() = %q, %v", message, text, err)
		}
	}
	if got, found, err := ModernNavMessageFromRINEX(GNSSSystemNavIC, "L1NV"); err != nil || !found || got != ModernNavMessageNavICL1 {
		t.Fatalf("ModernNavMessageFromRINEX(NavIC, L1NV) = %d, %v, %v", got, found, err)
	}
	if _, found, err := ModernNavMessageFromRINEX(GNSSSystemGPS, "CNV1"); err != nil || found {
		t.Fatalf("ModernNavMessageFromRINEX(GPS, CNV1) = %v, %v", found, err)
	}
	if _, err := ModernNavMessage(4).RINEXToken(); err == nil {
		t.Fatal("RINEXToken accepted message 4")
	}
	for code, want := range map[uint8]BeiDouSatelliteType{1: BeiDouSatelliteTypeGEO, 2: BeiDouSatelliteTypeIGSO, 3: BeiDouSatelliteTypeMEO} {
		got, found, err := BeiDouSatelliteTypeFromCode(code)
		if err != nil || !found || got != want {
			t.Fatalf("BeiDouSatelliteTypeFromCode(%d) = %d, %v, %v", code, got, found, err)
		}
		if axis, err := got.ReferenceAxisM(); err != nil || axis <= 0 {
			t.Fatalf("%d.ReferenceAxisM() = %v, %v", got, axis, err)
		}
	}
	if _, found, err := BeiDouSatelliteTypeFromCode(0); err != nil || found {
		t.Fatalf("BeiDouSatelliteTypeFromCode(0) = %v, %v", found, err)
	}
	if _, err := BeiDouSatelliteType(9).ReferenceAxisM(); err == nil {
		t.Fatal("ReferenceAxisM accepted type 9")
	}
}

func mustEngineKind(t *testing.T, err error) string {
	t.Helper()
	var status *StatusError
	if !errors.As(err, &status) || status.Engine == nil || status.Engine.Kind == "" {
		t.Fatalf("error %v carries no engine kind", err)
	}
	return status.Engine.Kind
}

func TestModernNavBroadcastStoreSelectionAndDelays(t *testing.T) {
	golden := loadEngineFixture(t, "modern_nav.json")
	data := readModernNav(t, "beidou.rnx")
	store, err := ParseBroadcastEphemeris(data)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if n, err := store.ModernRecordCount(); err != nil || int64(n) != jsonInt(t, jsonAt(t, golden, "store", "modern_count")) {
		t.Fatalf("ModernRecordCount = %d, %v", n, err)
	}
	parsed, err := ParseRINEXNavModernRecords(data)
	if err != nil {
		t.Fatal(err)
	}
	held, err := store.ModernRecords()
	if err != nil || len(held) != len(parsed) {
		t.Fatalf("ModernRecords = %d, %v", len(held), err)
	}
	for i := range held {
		if held[i] != parsed[i] {
			t.Fatalf("ModernRecords[%d] differs from the parsed record", i)
		}
	}
	signals := map[string]BeiDouSPPSignal{"B1I": BeiDouSPPSignalB1I, "B1C_PILOT": BeiDouSPPSignalB1CPilot, "B2A_DATA": BeiDouSPPSignalB2AData, "B2B_I": BeiDouSPPSignalB2BI}
	for _, sel := range jsonAt(t, golden, "store", "selections").([]any) {
		s, err := ParseBroadcastEphemeris(data)
		if err != nil {
			t.Fatal(err)
		}
		preference := NavMessagePreferLegacy
		if jsonAt(t, sel, "preference") == true {
			preference = NavMessagePreferModern
		}
		if err := s.SetNavMessagePreference(preference); err != nil {
			t.Fatal(err)
		}
		first := jsonAt(t, sel, "first").(string)
		setErr := s.SetOptions(BroadcastOptions{SelectionPolicy: BroadcastSelectionRTKLIBNearestReference, BeiDouFirst: signals[first], BeiDouSecond: BeiDouSPPSignalB3I})
		if (setErr == nil) != jsonAt(t, sel, "set_ok") {
			t.Fatalf("SetOptions(%s) = %v, want ok %v", first, setErr, jsonAt(t, sel, "set_ok"))
		}
		satellite := jsonAt(t, sel, "satellite").(string)
		record, present, err := s.SelectModernRecordAt(satellite, stationTRxJ2000S+1800.0)
		if err != nil {
			t.Fatal(err)
		}
		want := jsonAt(t, sel, "selected")
		if (want == nil) != !present {
			t.Fatalf("%v %s %s: present %v, want %v", preference, first, satellite, present, want)
		}
		if present {
			if int64(record.Message) != jsonInt(t, jsonAt(t, want, "message")) {
				t.Fatalf("%s %s message = %d, want %v", first, satellite, record.Message, want)
			}
			requireBit(t, "selected toe", record.Toe.TOWSeconds, jsonAt(t, want, "toe"))
		}
		_ = s.Close()
	}
	for _, w := range jsonAt(t, golden, "store", "by_issue").([]any) {
		record, present, err := store.SelectModernByIssueAt(jsonAt(t, w, "satellite").(string), ModernNavMessage(jsonInt(t, jsonAt(t, w, "message"))), uint8(jsonInt(t, jsonAt(t, w, "issue"))), stationTRxJ2000S+1800.0)
		if err != nil {
			t.Fatal(err)
		}
		found := jsonAt(t, w, "found_toe")
		if (found == nil) != !present {
			t.Fatalf("SelectModernByIssueAt %v: present %v", w, present)
		}
		if present {
			requireBit(t, "by issue toe", record.Toe.TOWSeconds, found)
		}
	}
	if _, present, err := store.SelectModernByIssueAt("C19", ModernNavMessageBeiDouCNAV1, 255, stationTRxJ2000S); err != nil || present || jsonAt(t, golden, "store", "by_issue_missing") != true {
		t.Fatalf("SelectModernByIssueAt(255) = %v, %v", present, err)
	}
	if _, _, err := store.SelectModernRecordAt("C1\x009", stationTRxJ2000S); err == nil {
		t.Fatal("SelectModernRecordAt accepted an embedded NUL")
	}

	// Legacy D1/D2 delays by code: a modern code is a typed missing-delay error.
	records, err := store.Records()
	if err != nil {
		t.Fatal(err)
	}
	var legacy *BroadcastRecord
	for i := range records {
		if strings.HasPrefix(records[i].SatelliteID, "C") {
			legacy = &records[i]
			break
		}
	}
	if legacy == nil {
		t.Fatal("no legacy BeiDou record")
	}
	for _, d := range jsonAt(t, golden, "legacy_try_delays").([]any) {
		if legacy.SatelliteID != jsonAt(t, d, "satellite") {
			t.Fatalf("legacy record %s, want %v", legacy.SatelliteID, d)
		}
		name := jsonAt(t, d, "signal").(string)
		v, err := legacy.GroupDelays.TryBeiDouCodeDelayM(modernSignals[name])
		requireDelayResult(t, "legacy."+name, v, err, jsonAt(t, d, "delay"))
	}
	if _, err := legacy.GroupDelays.TryBeiDouCodeDelayM(BeiDouSPPSignal(42)); err == nil {
		t.Fatal("TryBeiDouCodeDelayM accepted signal 42")
	}

	// Stores built from records, extended, and closed.
	built, err := BroadcastEphemerisFromModernRecords(parsed[:3])
	if err != nil {
		t.Fatal(err)
	}
	if err := built.ExtendModernRecords(parsed[3:]); err != nil {
		t.Fatal(err)
	}
	if n, err := built.ModernRecordCount(); err != nil || n != len(parsed) {
		t.Fatalf("built ModernRecordCount = %d, %v", n, err)
	}
	broken := parsed[0]
	broken.Elements.SqrtA = -1
	if err := built.ExtendModernRecords([]ModernBroadcastRecord{parsed[0], broken}); err == nil {
		t.Fatal("ExtendModernRecords accepted an invalid record")
	}
	if n, err := built.ModernRecordCount(); err != nil || n != len(parsed) {
		t.Fatalf("ModernRecordCount after a refused extension = %d, %v", n, err)
	}
	empty, err := BroadcastEphemerisFromModernRecords(nil)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := empty.ModernRecordCount(); err != nil || n != 0 {
		t.Fatalf("empty store count = %d, %v", n, err)
	}
	_ = empty.Close()
	_ = built.Close()
	if _, err := built.ModernRecords(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed ModernRecords error = %v", err)
	}
	if _, _, err := built.SelectModernRecordAt("C19", stationTRxJ2000S); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SelectModernRecordAt error = %v", err)
	}
	var nilStore *BroadcastEphemeris
	if err := nilStore.ExtendModernRecords(parsed); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil ExtendModernRecords error = %v", err)
	}
}

func readStationObservations(t *testing.T) (first, second []SPPObservation) {
	t.Helper()
	scanner := bufio.NewScanner(bytes.NewReader(readModernNav(t, "station.tsv")))
	header := true
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		if header {
			header = false
			continue
		}
		fields := strings.Fields(line)
		a, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		b, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			t.Fatal(err)
		}
		first = append(first, SPPObservation{SatelliteID: fields[0], PseudorangeM: a})
		second = append(second, SPPObservation{SatelliteID: fields[0], PseudorangeM: b})
	}
	return first, second
}

func TestModernNavPositioningByCode(t *testing.T) {
	golden := loadEngineFixture(t, "modern_nav.json")
	requireBit(t, "station epoch", stationTRxJ2000S, jsonAt(t, golden, "station", "t_rx_j2000_s"))
	first, second := readStationObservations(t)
	solve := func(signal BeiDouSPPSignal, observations []SPPObservation, preference uint32) (SPPSolution, error) {
		t.Helper()
		store, err := ParseBroadcastEphemeris(readModernNav(t, "station.rnx"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = store.Close() }()
		if err := store.SetNavMessagePreference(preference); err != nil {
			t.Fatal(err)
		}
		if err := store.SetOptions(BroadcastOptions{SelectionPolicy: BroadcastSelectionRTKLIBNearestReference, BeiDouFirst: signal, BeiDouSecond: BeiDouSPPSignalB3I}); err != nil {
			t.Fatal(err)
		}
		return SolveBroadcast(store, SPPConfig{Observations: observations, TRxJ2000S: stationTRxJ2000S, TRxSecondOfDayS: 0, DayOfYear: 4})
	}
	for _, c := range []struct {
		key          string
		signal       BeiDouSPPSignal
		observations []SPPObservation
		preference   uint32
	}{
		{"b1c_pilot", BeiDouSPPSignalB1CPilot, first, NavMessagePreferLegacy},
		{"b2a_pilot", BeiDouSPPSignalB2APilot, second, NavMessagePreferModern},
	} {
		got, err := solve(c.signal, c.observations, c.preference)
		if err != nil {
			t.Fatalf("%s: %v", c.key, err)
		}
		want := jsonAt(t, golden, "station", c.key)
		requireBits(t, c.key+".position", got.PositionM[:], jsonAt(t, want, "position"))
		requireBit(t, c.key+".clock", got.ReceiverClockS, jsonAt(t, want, "clock"))
		requireBits(t, c.key+".residuals", got.ResidualsM, jsonAt(t, want, "residuals"))
		used := jsonAt(t, want, "used").([]any)
		if len(used) != len(got.UsedSatelliteIDs) {
			t.Fatalf("%s used = %v, want %v", c.key, got.UsedSatelliteIDs, used)
		}
		for i := range used {
			if got.UsedSatelliteIDs[i] != used[i] {
				t.Fatalf("%s used = %v, want %v", c.key, got.UsedSatelliteIDs, used)
			}
		}
	}
	// CNV1 records carry no B2b I delay: the solve refuses with the typed missing-delay error.
	_, err := solve(BeiDouSPPSignalB2BI, first, NavMessagePreferModern)
	want := jsonAt(t, golden, "station", "b2b_i_missing", "err").(string)
	status := requireEngineError(t, "missing B2b I", err, EngineErrorFamilyFacade, "spp")
	cause := status.Engine.TypedFields["cause"].Object["fields"].Object["cause"].Object
	if cause["kind"].String != engineKindFromDebug(want) || cause["fields"].Object["kind"].String != "missing" {
		t.Fatalf("missing delay fields = %s", status.Engine.Fields)
	}
}
