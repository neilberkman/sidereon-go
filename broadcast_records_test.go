//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const esbcNavigation = "nav/ESBC00DNK_R_20201770000_01D_MN.rnx"

// esbcEpoch is 2020-06-25 02:00:00 in GPS time.
const esbcEpoch = 646322400.0

func broadcastFixture(t *testing.T, name string) *BroadcastEphemeris {
	t.Helper()
	return orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, name)))
}

func TestRecordThatABroadcastProductUses(t *testing.T) {
	broadcast := broadcastFixture(t, esbcNavigation)
	satellites := map[string]bool{}
	for _, record := range orbitalResult[[]BroadcastRecord](t)(broadcast.Records()) {
		satellites[record.SatelliteID] = true
	}
	selected, delayed, byIssue := 0, 0, 0
	for satellite := range satellites {
		record, found, err := broadcast.SelectRecordAt(satellite, esbcEpoch)
		if err != nil {
			t.Fatal(err)
		}
		position, clock, held, err := broadcast.ObservableState(satellite, esbcEpoch)
		if held != found || (err == nil) != found {
			t.Fatalf("%s: a record is found %v, a state %v, %v", satellite, found, held, err)
		}
		delay, hasDelay, err := broadcast.SingleFrequencyGroupDelayS(satellite, esbcEpoch)
		if err != nil {
			t.Fatal(err)
		}
		if !found {
			if hasDelay || !reflect.DeepEqual(record, BroadcastRecord{}) {
				t.Errorf("%s: a value without a record", satellite)
			}
			continue
		}
		selected++
		if record.SatelliteID != satellite {
			t.Errorf("%s: record of %s", satellite, record.SatelliteID)
		}
		if satellite[0] == 'G' {
			want, present, err := record.GroupDelays.ForMessage(GNSSSystemGPS, record.Message)
			if err != nil || !present || !hasDelay || delay != want || want != record.GroupDelays.GPSTGD {
				t.Errorf("%s: group delay %v, of the message %v, %v", satellite, delay, want, err)
			}
			delayed++
			iode := uint8(record.Issue)
			same, found, err := broadcast.SelectByIODEAt(satellite, iode, esbcEpoch)
			if err != nil || !found || !reflect.DeepEqual(same, record) {
				t.Errorf("%s: another record for issue %d, %v", satellite, iode, err)
			}
			atIssue, clockAtIssue, found, err := broadcast.StateByIODEAt(satellite, iode, esbcEpoch)
			if err != nil || !found || atIssue != position || clockAtIssue != clock {
				t.Errorf("%s: state of issue %d is %v %v, want %v %v, %v", satellite, iode, atIssue, clockAtIssue, position, clock, err)
			}
			byIssue++
		}
		if place, _, found, err := broadcast.StateByIODEAt(satellite, uint8(record.Issue)+1, esbcEpoch); err != nil || found && place == position || !found && place != [3]float64{} {
			t.Errorf("%s: another issue gives %v %v, %v", satellite, place, found, err)
		}
	}
	if selected < 20 || delayed < 5 || byIssue < 5 {
		t.Errorf("%d records, %d delays, %d issues", selected, delayed, byIssue)
	}
	if _, found, err := broadcast.SelectRecordAt("G01", esbcEpoch-1e8); found || err != nil {
		t.Errorf("a record holds three years before: %v", err)
	}
	for label, err := range map[string]error{
		"instant": third(broadcast.SelectRecordAt("G01", math.NaN())),
		"delay":   third(broadcast.SingleFrequencyGroupDelayS("G01", math.Inf(1))),
	} {
		requireStatusCode(t, label, err, StatusInvalidArgument)
	}
	requireStatusCode(t, "satellite", third(broadcast.SelectRecordAt("G", esbcEpoch)), StatusInvalidToken)
}

func third[T, U any](_ T, _ U, err error) error { return err }

func TestOnlyChosenRecordsStay(t *testing.T) {
	broadcast := broadcastFixture(t, esbcNavigation)
	all := orbitalResult[[]BroadcastRecord](t)(broadcast.Records())
	glonass := len(orbitalResult[[]GLONASSRecord](t)(broadcast.GLONASSRecords()))
	refused, calls := errors.New("no more records"), 0
	if err := broadcast.Retain(func(BroadcastRecord) (bool, error) {
		if calls++; calls == 5 {
			return false, refused
		}
		return false, nil
	}); err != refused || calls != 5 {
		t.Errorf("error of the function: %v after %d calls", err, calls)
	}
	func() {
		defer func() {
			if value := recover(); value != "stop" {
				t.Errorf("panic of the function: %v", value)
			}
		}()
		_ = broadcast.Retain(func(BroadcastRecord) (bool, error) { panic("stop") })
	}()
	requireInvalidArgumentNaming(t, "no function", broadcast.Retain(nil), "function")
	if got := orbitalResult[[]BroadcastRecord](t)(broadcast.Records()); !reflect.DeepEqual(got, all) {
		t.Fatalf("a call that ended changed the product: %d records of %d", len(got), len(all))
	}

	// The function can use another product.
	other := broadcastFixture(t, esbcNavigation)
	if err := broadcast.Retain(func(record BroadcastRecord) (bool, error) {
		_, found, err := other.SelectRecordAt(record.SatelliteID, esbcEpoch)
		return record.SatelliteID[0] == 'G' && found, err
	}); err != nil {
		t.Fatal(err)
	}
	kept := orbitalResult[[]BroadcastRecord](t)(broadcast.Records())
	want := 0
	for _, record := range all {
		if _, found, _ := other.SelectRecordAt(record.SatelliteID, esbcEpoch); record.SatelliteID[0] == 'G' && found {
			want++
		}
	}
	if len(kept) != want || want == 0 || want == len(all) {
		t.Errorf("%d records of %d, want %d", len(kept), len(all), want)
	}
	if got := len(orbitalResult[[]GLONASSRecord](t)(broadcast.GLONASSRecords())); got != glonass {
		t.Errorf("%d GLONASS records of %d", got, glonass)
	}
	if err := broadcast.Close(); err != nil {
		t.Fatal(err)
	}
	if err := broadcast.Retain(func(BroadcastRecord) (bool, error) { return true, nil }); !errors.Is(err, ErrClosed) {
		t.Errorf("closed product: %v", err)
	}
}

func TestCNAVStateOfARecord(t *testing.T) {
	// The CNAV messages of the file mark L1 as not healthy, and the product does not use
	// such a record. The health stands before the group delay.
	text := string(readPositioningFixture(t, "nav/BRD400DLR_S_20261800000_01H_MN_trim.rnx"))
	for _, delay := range []string{"-8.847564458847e-09", " 1.396983861923e-09"} {
		if !strings.Contains(text, " 1.000000000000e+00"+delay) {
			t.Fatalf("no record has the delay %s", delay)
		}
		text = strings.Replace(text, " 1.000000000000e+00"+delay, " 0.000000000000e+00"+delay, 1)
	}
	broadcast := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris([]byte(text)))
	if err := broadcast.Retain(func(record BroadcastRecord) (bool, error) { return record.CNAV.Present, nil }); err != nil {
		t.Fatal(err)
	}
	if err := broadcast.SetNavMessagePreference(NavMessagePreferModern); err != nil {
		t.Fatal(err)
	}
	gps := ConstellationConstants{GMM3PerS2: 3.986005e14, OmegaERadPerS: 7.2921151467e-5, DTRF: -4.442807633e-10}
	states := 0
	for _, record := range orbitalResult[[]BroadcastRecord](t)(broadcast.Records()) {
		if record.SatelliteID[0] != 'G' {
			continue
		}
		offset := 600.0
		state, err := BroadcastSatelliteStateCNAV(record.Elements, record.CNAV.ADOTMPerS, record.CNAV.DeltaN0DotRadPerS2, record.Clock, gps, record.Elements.ToeSOW+offset, 0)
		if err != nil {
			t.Fatal(err)
		}
		toe := (float64(record.Toe.Week)*604800 + record.Toe.TOWSeconds) - 630763200
		used, found, err := broadcast.SelectRecordAt(record.SatelliteID, toe+offset)
		if err != nil {
			t.Fatal(err)
		}
		if !found {
			continue
		}
		if used.Message != record.Message || used.Toe != record.Toe || used.Elements != record.Elements {
			t.Errorf("%s: selected %+v, want %+v", record.SatelliteID, used, record)
		}
		position, clock, _, err := broadcast.ObservableState(record.SatelliteID, toe+offset)
		if err != nil || position != [3]float64{state.Orbit.XM, state.Orbit.YM, state.Orbit.ZM} || clock != state.Clock.TotalS {
			t.Errorf("%s: %+v %v, the product has %v %v, %v", record.SatelliteID, state.Orbit, state.Clock.TotalS, position, clock, err)
		}
		still, err := BroadcastSatelliteStateCNAV(record.Elements, record.CNAV.ADOTMPerS+1, record.CNAV.DeltaN0DotRadPerS2, record.Clock, gps, record.Elements.ToeSOW+offset, 0)
		if err != nil || still.Orbit.XM == state.Orbit.XM {
			t.Errorf("the rate of the semi-major axis has no effect, %v", err)
		}
		requireStatusCode(t, "rate", second(BroadcastSatelliteStateCNAV(record.Elements, math.NaN(), 0, record.Clock, gps, record.Elements.ToeSOW, 0)), StatusInvalidArgument)
		states++
	}
	if states != 2 {
		t.Errorf("%d CNAV records are compared", states)
	}
}

func TestSBASAndGLONASSRecords(t *testing.T) {
	broadcast := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris([]byte(mixedNavigation(t))))
	records := orbitalResult[[]SBASRecord](t)(broadcast.SBASRecords())
	if len(records) != 1 || records[0].SatelliteID != "S20" {
		t.Fatalf("SBAS records: %+v", records)
	}
	sbas := records[0]
	// 2026-06-29 00:02:24 in GPS time.
	epoch := 836006400.0 + 144 - 43200
	for _, dt := range []float64{0, 30} {
		position, clock, err := sbas.StateAt(epoch + dt)
		if err != nil {
			t.Fatal(err)
		}
		for i := range position {
			want := sbas.PositionM[i] + sbas.VelocityMPerS[i]*dt + sbas.AccelerationMPerS2[i]*dt*dt/2
			if math.Abs(position[i]-want) > 1e-6 {
				t.Errorf("after %v s: axis %d %v, want %v", dt, i, position[i], want)
			}
		}
		if want := sbas.AF0S + sbas.AF1SPerS*dt; math.Abs(clock-want) > 1e-15 {
			t.Errorf("after %v s: clock %v, want %v", dt, clock, want)
		}
	}
	sbas.Epoch.Day = 31
	requireInvalidArgumentNaming(t, "no date", third(sbas.StateAt(epoch)), "no date and time")

	glonass := orbitalResult[[]GLONASSRecord](t)(broadcast.GLONASSRecords())[0]
	values := orbitalResult[GLONASSRecordValues](t)(glonass.Values())
	if !values.HasL1L2GroupDelayS || values.L1L2GroupDelayS != 1.0e-9 || !values.HasStatusFlags || values.StatusFlags != 179 || values.ToeGPSTJ2000S != glonass.ToeUTCJ2000S+18 {
		t.Errorf("GLONASS values: %+v", values)
	}
	delay, present, err := broadcast.SingleFrequencyGroupDelayS("R05", values.ToeGPSTJ2000S)
	if err != nil || present != values.HasSingleFrequencyGroupDelayS || delay != values.SingleFrequencyGroupDelayS {
		t.Errorf("GLONASS group delay: %v %v, %v", delay, present, err)
	}
	unknown := glonass
	unknown.L1L2GroupDelayFieldS = 0.999999999999e+09
	if values := orbitalResult[GLONASSRecordValues](t)(unknown.Values()); values.HasL1L2GroupDelayS {
		t.Errorf("an unknown delay is given: %+v", values)
	}
	// The time is that of the satellite clock, which is ahead by the bias.
	for _, dt := range []float64{0, 300} {
		got := orbitalResult[float64](t)(glonass.ClockBiasAtS(values.ToeGPSTJ2000S + dt))
		if want := glonass.ClockBiasS + glonass.GammaN*(dt-glonass.ClockBiasS); math.Abs(got-want) > 1e-19 {
			t.Errorf("GLONASS clock after %v s: %v, want %v", dt, got, want)
		}
	}

	skipped, departures, err := broadcast.ReadReport()
	if err != nil || len(skipped) != 1 || skipped[0].SatelliteID != "G09" || skipped[0].Line == 0 || !strings.Contains(skipped[0].Message, "G09") {
		t.Errorf("skipped: %+v, %v", skipped, err)
	}
	file := parseNavFile(t, mixedNavigation(t))
	if want := orbitalResult[[]NavDeparture](t)(file.Departures()); !reflect.DeepEqual(departures, want) {
		t.Errorf("departures: %+v, want %+v", departures, want)
	}

	// The frames were sent at 03:00, that of BeiDou in its own time, 14 s later; before that
	// the header holds.
	frame := epoch - 144 + 3*3600
	before, after := orbitalResult[IONOCorrections](t)(broadcast.IonosphereCorrectionsAt(frame-1)), orbitalResult[IONOCorrections](t)(broadcast.IonosphereCorrectionsAt(frame+14))
	if between := orbitalResult[IONOCorrections](t)(broadcast.IonosphereCorrectionsAt(frame)); between.GPSAlpha != after.GPSAlpha || between.BeiDouBDGIMPresent {
		t.Errorf("before the frame of BeiDou: %+v", between)
	}
	if before.GPSAlpha[0] != 7.4506e-09 || before.BeiDouBDGIMPresent || before.HasGalileoDisturbanceFlags {
		t.Errorf("before the frames: %+v", before)
	}
	if after.GPSAlpha[0] != 1.0e-8 || !after.BeiDouBDGIMPresent || after.BeiDouBDGIM != [9]float64{10, 1, 2, 3, 4, 5, 6, 7, 8} || after.GalileoAI0 != 40 || !after.HasGalileoDisturbanceFlags {
		t.Errorf("after the frames: %+v", after)
	}
	if latest := orbitalResult[IONOCorrections](t)(broadcast.IonosphereCorrections()); latest != after {
		t.Errorf("latest: %+v, want %+v", latest, after)
	}
}

func TestBeiDouGEOSatellites(t *testing.T) {
	for satellite, want := range map[string]bool{"C01": true, "C05": true, "C06": false, "C19": false, "C59": true, "G01": false} {
		if got := orbitalResult[bool](t)(IsBeiDouGEO(satellite)); got != want {
			t.Errorf("%s: %v", satellite, got)
		}
	}
	if _, err := IsBeiDouGEO("C"); err == nil {
		t.Error("an identifier without a number is taken")
	}
	if _, present, err := (BroadcastGroupDelays{}).ForMessage(GNSSSystemGPS, 0); present || err != nil {
		t.Errorf("a delay that is not stated: %v", err)
	}
	requireStatusCode(t, "message", third((BroadcastGroupDelays{}).ForMessage(GNSSSystemGPS, 99)), StatusInvalidArgument)
}

func TestEpochsOfAComparisonWindow(t *testing.T) {
	window := CompareWindow{BroadcastWindowStartJ2000S: 646272000, BroadcastWindowEndJ2000S: 646276000, PreciseStartJDWhole: 2459024.5, PreciseStartJDFraction: 0.5, StepS: 900, VelocityHalfS: 1}
	epochs := orbitalResult[[]CompareEpoch](t)(window.Epochs())
	if len(epochs) != 6 || epochs[1].BroadcastTJ2000S != 646272900 || epochs[5].BroadcastTJ2000S != 646276000 {
		t.Fatalf("epochs: %+v", epochs)
	}
	last := epochs[5]
	if day := last.PreciseJDWhole - 2459024.5 + last.PreciseJDFraction - 0.5; math.Abs(day*86400-4000) > 1e-6 {
		t.Errorf("the last precise epoch is %v days after the start", day)
	}
	if limit := orbitalResult[uint64](t)(DefaultCompareWindowMaxEpochs()); limit < 6 {
		t.Errorf("default limit: %d", limit)
	}
	few, reversed, still := window, window, window
	few.MaxEpochs, reversed.BroadcastWindowEndJ2000S, still.StepS = 5, window.BroadcastWindowStartJ2000S-1, 0
	for label, bad := range map[string]CompareWindow{"limit": few, "reversed": reversed, "step": still} {
		if _, err := bad.Epochs(); err == nil {
			t.Errorf("%s: no error", label)
		}
	}

	broadcast := broadcastFixture(t, esbcNavigation)
	precise := orbitalResource[*SP3](t)(LoadSP3(velocityOrbit(t)))
	for label, call := range map[string]error{
		"limit":         second(CompareBroadcastWindow(broadcast, precise, []string{"G01"}, few)),
		"no satellites": second(CompareBroadcastWindow(broadcast, precise, nil, window)),
	} {
		if call == nil {
			t.Errorf("comparison, %s: no error", label)
		}
	}
	if _, _, err := broadcast.ReadReport(); err != nil {
		t.Error(err)
	}
}
