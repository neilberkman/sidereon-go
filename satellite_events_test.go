//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadG03ManeuverFixtures(t *testing.T) ([]*SP3, *BroadcastEphemeris, []byte) {
	t.Helper()
	sp3Files := []string{
		filepath.Join("testdata", "sp3", "IGS0OPSFIN_20240040000_01D_15M_ORB_G03_G04_G05.SP3"),
		filepath.Join("testdata", "sp3", "IGS0OPSFIN_20240050000_01D_15M_ORB_G03_G04_G05.SP3"),
		filepath.Join("testdata", "sp3", "IGS0OPSFIN_20240060000_01D_15M_ORB_G03_G04_G05.SP3"),
	}
	sp3s := make([]*SP3, len(sp3Files))
	for i, path := range sp3Files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		sp3, err := LoadSP3(raw)
		if err != nil {
			t.Fatalf("LoadSP3(%s): %v", path, err)
		}
		t.Cleanup(func() { _ = sp3.Close() })
		sp3s[i] = sp3
	}
	navBytes, err := os.ReadFile(filepath.Join("testdata", "nav", "BRDC00IGS_R_20240050000_01D_MN_G03_G04_G05.rnx"))
	if err != nil {
		t.Fatalf("read G03 nav: %v", err)
	}
	nav, err := ParseBroadcastEphemeris(navBytes)
	if err != nil {
		t.Fatalf("ParseBroadcastEphemeris: %v", err)
	}
	t.Cleanup(func() { _ = nav.Close() })
	return sp3s, nav, navBytes
}

func TestSatelliteEventsG03ManeuverBitExact(t *testing.T) {
	sp3s, nav, navBytes := loadG03ManeuverFixtures(t)

	// Option default constructors
	selDef, err := DefaultSatelliteSelection()
	if err != nil || selDef.Kind != SatelliteSelectionKindAll {
		t.Fatalf("DefaultSatelliteSelection = %+v, %v", selDef, err)
	}
	gapDef, err := DefaultGapFitOptions()
	if err != nil || gapDef.SideS <= 0 || !gapDef.PermissiveUT1 {
		t.Fatalf("DefaultGapFitOptions = %+v, %v", gapDef, err)
	}
	orbitOpts, err := DefaultSP3OrbitEventOptions()
	if err != nil || !orbitOpts.EnableGapFit {
		t.Fatalf("DefaultSP3OrbitEventOptions = %+v, %v", orbitOpts, err)
	}
	clkOpts, err := DefaultClockJumpOptions()
	if err != nil || clkOpts.ThresholdSigmas <= 0 {
		t.Fatalf("DefaultClockJumpOptions = %+v, %v", clkOpts, err)
	}
	bcastOpts, err := DefaultBroadcastEventOptions()
	if err != nil || bcastOpts.OrbitStepBoundM <= 0 {
		t.Fatalf("DefaultBroadcastEventOptions = %+v, %v", bcastOpts, err)
	}

	// 1. SP3 orbit events across 2024-01-04..06
	orbitRep, err := SP3OrbitEvents(sp3s, &orbitOpts)
	if err != nil {
		t.Fatalf("SP3OrbitEvents: %v", err)
	}
	defer func() { _ = orbitRep.Close() }()

	if ts, err := orbitRep.TimeScale(); err != nil || ts != GPST {
		t.Fatalf("orbitRep.TimeScale = %v, %v; want GPST", ts, err)
	}
	if cnt, err := orbitRep.SatelliteCount(); err != nil || cnt != 3 {
		t.Fatalf("orbitRep.SatelliteCount = %d, %v; want 3", cnt, err)
	}
	sats, err := orbitRep.Satellites()
	if err != nil || len(sats) != 3 || sats[0] != "G03" || sats[1] != "G04" || sats[2] != "G05" {
		t.Fatalf("orbitRep.Satellites = %v, %v; want [G03 G04 G05]", sats, err)
	}

	g03Sum, ok, err := orbitRep.TimelineSummary("G03")
	if err != nil || !ok {
		t.Fatalf("TimelineSummary(G03) = %+v, %v, %v", g03Sum, ok, err)
	}
	if math.Float64bits(g03Sum.FirstJ2000S) != 0x41c6940460000000 ||
		math.Float64bits(g03Sum.LastJ2000S) != 0x41c695fcde000000 ||
		g03Sum.EventCount != 1 || g03Sum.UntestedCount != 4 {
		t.Fatalf("G03 orbit summary mismatch: %+v (first=0x%016x last=0x%016x)", g03Sum, math.Float64bits(g03Sum.FirstJ2000S), math.Float64bits(g03Sum.LastJ2000S))
	}
	if _, present, err := orbitRep.TimelineSummary("G99"); err != nil || present {
		t.Fatalf("TimelineSummary(G99) = present=%v err=%v; want false, nil", present, err)
	}

	g03TL, ok, err := orbitRep.Timeline("G03")
	if err != nil || !ok || g03TL == nil {
		t.Fatalf("Timeline(G03) = %v, %v, %v", g03TL, ok, err)
	}
	defer func() { _ = g03TL.Close() }()
	if tlSum, err := g03TL.Summary(); err != nil || tlSum != g03Sum {
		t.Fatalf("g03TL.Summary = %+v, %v; want %+v", tlSum, err, g03Sum)
	}

	g03Evs, err := g03TL.Events()
	if err != nil || len(g03Evs) != 1 {
		t.Fatalf("g03TL.Events len=%d err=%v", len(g03Evs), err)
	}
	ev0 := g03Evs[0]
	if ev0.Satellite != "G03" || ev0.Kind != SatelliteEventKindManeuver ||
		math.Float64bits(ev0.StartJ2000S) != 0x41c694c238000000 ||
		!ev0.HasEndJ2000S || math.Float64bits(ev0.EndJ2000S) != 0x41c6958010000000 ||
		ev0.Size.Kind != EventSizeKindPositionM ||
		math.Float64bits(ev0.Size.Value) != math.Float64bits(2818.1450860265636) ||
		ev0.EvidenceCount != 1 {
		t.Fatalf("G03 orbit event mismatch: %+v", ev0)
	}
	g03Evidence, err := g03TL.EventEvidence(0)
	if err != nil || len(g03Evidence) != 1 {
		t.Fatalf("g03TL.EventEvidence(0) = %+v, %v", g03Evidence, err)
	}
	if g03Evidence[0].Kind != EventEvidenceKindArcFitResidual ||
		math.Float64bits(g03Evidence[0].RMS3DM) != math.Float64bits(2818.1450860265636) ||
		math.Float64bits(g03Evidence[0].BoundM) != math.Float64bits(500.0) ||
		g03Evidence[0].Samples != 50 {
		t.Fatalf("G03 orbit evidence mismatch: %+v", g03Evidence[0])
	}

	// EventsOf filtering
	if mEvs, err := g03TL.EventsOf(SatelliteEventKindManeuver); err != nil || len(mEvs) != 1 {
		t.Fatalf("EventsOf(Maneuver) len=%d err=%v", len(mEvs), err)
	}
	if cEvs, err := g03TL.EventsOf(SatelliteEventKindClockJump); err != nil || len(cEvs) != 0 {
		t.Fatalf("EventsOf(ClockJump) len=%d err=%v", len(cEvs), err)
	}

	// Untested intervals
	if untested, err := g03TL.Untested(); err != nil || len(untested) != 4 {
		t.Fatalf("Untested len=%d err=%v", len(untested), err)
	}

	// CleanHistoryAfterS matches bit-for-bit
	cleanHist, hasHist, err := g03TL.CleanHistoryAfterS(0)
	if err != nil || !hasHist || math.Float64bits(cleanHist) != 0x40ef338000000000 {
		t.Fatalf("CleanHistoryAfterS(0) = (0x%016x, %v, %v), want 0x40ef338000000000", math.Float64bits(cleanHist), hasHist, err)
	}

	// EventFreeArcs for all 3 FitTargets match bit-for-bit
	orbArcs, err := g03TL.EventFreeArcs(FitTargetOrbit)
	if err != nil || len(orbArcs) != 2 ||
		math.Float64bits(orbArcs[0].StartJ2000S) != 0x41c6940460000000 ||
		math.Float64bits(orbArcs[0].EndJ2000S) != 0x41c694c238000000 ||
		math.Float64bits(orbArcs[0].DurationS) != 0x40f7bb0000000000 ||
		math.Float64bits(orbArcs[1].StartJ2000S) != 0x41c6958010000000 ||
		math.Float64bits(orbArcs[1].EndJ2000S) != 0x41c695fcde000000 ||
		math.Float64bits(orbArcs[1].DurationS) != 0x40ef338000000000 {
		t.Fatalf("G03 Orbit event-free arcs mismatch: %+v (err=%v)", orbArcs, err)
	}
	clkArcs, err := g03TL.EventFreeArcs(FitTargetClock)
	if err != nil || len(clkArcs) != 1 || math.Float64bits(clkArcs[0].DurationS) != 0x410f87e000000000 {
		t.Fatalf("G03 Clock event-free arcs mismatch: %+v (err=%v)", clkArcs, err)
	}
	jointArcs, err := g03TL.EventFreeArcs(FitTargetOrbitAndClock)
	if err != nil || len(jointArcs) != 2 {
		t.Fatalf("G03 OrbitAndClock event-free arcs mismatch: %+v (err=%v)", jointArcs, err)
	}
	repArcs, err := orbitRep.EventFreeArcs(FitTargetOrbit)
	if err != nil || len(repArcs) != 4 {
		t.Fatalf("orbitRep.EventFreeArcs(Orbit) len=%d want 4 (err=%v)", len(repArcs), err)
	}

	// 2. SP3 clock events
	clkRep, err := SP3ClockEvents(sp3s, &clkOpts)
	if err != nil {
		t.Fatalf("SP3ClockEvents: %v", err)
	}
	defer func() { _ = clkRep.Close() }()
	if cnt, err := clkRep.EventCount(); err != nil || cnt != 2 {
		t.Fatalf("clkRep.EventCount = %d, %v; want 2", cnt, err)
	}
	clkEvs, err := clkRep.Events()
	if err != nil || len(clkEvs) != 2 {
		t.Fatalf("clkRep.Events len=%d err=%v", len(clkEvs), err)
	}
	if clkEvs[0].Satellite != "G03" || clkEvs[0].Kind != SatelliteEventKindClockJump ||
		math.Float64bits(clkEvs[0].StartJ2000S) != 0x41c695e280000000 ||
		!clkEvs[0].HasEndJ2000S || math.Float64bits(clkEvs[0].EndJ2000S) != 0x41c695e442000000 ||
		clkEvs[0].Size.Kind != EventSizeKindClockS ||
		math.Float64bits(clkEvs[0].Size.Value) != math.Float64bits(-3.860000000026098e-10) {
		t.Fatalf("clkEvs[0] mismatch: %+v", clkEvs[0])
	}
	if clkEvs[1].Satellite != "G04" || clkEvs[1].Kind != SatelliteEventKindClockJump ||
		math.Float64bits(clkEvs[1].StartJ2000S) != 0x41c694715c000000 ||
		!clkEvs[1].HasEndJ2000S || math.Float64bits(clkEvs[1].EndJ2000S) != 0x41c694731e000000 ||
		math.Float64bits(clkEvs[1].Size.Value) != math.Float64bits(1.660000000414284e-10) {
		t.Fatalf("clkEvs[1] mismatch: %+v", clkEvs[1])
	}
	clkEv0Evidence, err := clkRep.EventEvidence(0)
	if err != nil || len(clkEv0Evidence) != 1 || clkEv0Evidence[0].Kind != EventEvidenceKindClockSeriesStep ||
		math.Float64bits(clkEv0Evidence[0].StepS) != math.Float64bits(-3.860000000026098e-10) ||
		math.Float64bits(clkEv0Evidence[0].NoiseS) != math.Float64bits(7.56127131631412e-11) {
		t.Fatalf("clkRep.EventEvidence(0) mismatch: %+v (err=%v)", clkEv0Evidence, err)
	}

	// 3. ClockSeriesJumps on synthetic 40-sample series with 5 ns step
	samples := make([]ClockSample, 40)
	for i := range samples {
		ts := 30.0 * float64(i)
		step := 0.0
		if i > 20 {
			step = 5.0e-9
		}
		samples[i] = ClockSample{EpochJ2000S: 7.5e8 + ts, ClockS: 1.0e-4 + 1.0e-11*ts + step}
	}
	jumpTL, err := ClockSeriesJumps("G03", samples, &clkOpts)
	if err != nil {
		t.Fatalf("ClockSeriesJumps: %v", err)
	}
	defer func() { _ = jumpTL.Close() }()
	jumpEvs, err := jumpTL.Events()
	if err != nil || len(jumpEvs) != 1 ||
		math.Float64bits(jumpEvs[0].StartJ2000S) != 0x41c65a0cec000000 ||
		!jumpEvs[0].HasEndJ2000S || math.Float64bits(jumpEvs[0].EndJ2000S) != 0x41c65a0cfb000000 ||
		math.Float64bits(jumpEvs[0].Size.Value) != math.Float64bits(4.999999999997411e-9) {
		t.Fatalf("ClockSeriesJumps event mismatch: %+v (err=%v)", jumpEvs, err)
	}

	// 4. BroadcastEvents on 2024-01-05 broadcast nav
	bcastRep, err := BroadcastEvents(nav, &bcastOpts)
	if err != nil {
		t.Fatalf("BroadcastEvents: %v", err)
	}
	defer func() { _ = bcastRep.Close() }()
	bcastEvs, err := bcastRep.Events()
	if err != nil || len(bcastEvs) != 1 ||
		bcastEvs[0].Satellite != "G03" || bcastEvs[0].Kind != SatelliteEventKindManeuver ||
		math.Float64bits(bcastEvs[0].StartJ2000S) != 0x41c694e410000000 ||
		!bcastEvs[0].HasEndJ2000S || math.Float64bits(bcastEvs[0].EndJ2000S) != 0x41c695050d000000 ||
		bcastEvs[0].Size.Kind != EventSizeKindAlongTrackDeltaVMS ||
		math.Float64bits(bcastEvs[0].Size.Value) != math.Float64bits(0.20000580451706731) ||
		bcastEvs[0].EvidenceCount != 3 {
		t.Fatalf("BroadcastEvents event mismatch: %+v (err=%v)", bcastEvs, err)
	}
	bcastEvidence, err := bcastRep.EventEvidence(0)
	if err != nil || len(bcastEvidence) != 3 ||
		bcastEvidence[0].Kind != EventEvidenceKindBroadcastHealth || bcastEvidence[0].Health != 63 || bcastEvidence[0].Records != 4 ||
		bcastEvidence[1].Kind != EventEvidenceKindBroadcastUpload || math.Float64bits(bcastEvidence[1].ToeOffsetS) != math.Float64bits(-16.0) ||
		bcastEvidence[2].Kind != EventEvidenceKindBroadcastOrbitStep ||
		math.Float64bits(bcastEvidence[2].SeparationM) != math.Float64bits(985.1984540865786) ||
		math.Float64bits(bcastEvidence[2].SemiMajorAxisStepM) != math.Float64bits(2742.329947948456) ||
		math.Float64bits(bcastEvidence[2].AlongTrackDeltaVMS) != math.Float64bits(0.20000580451706731) {
		t.Fatalf("BroadcastEvents evidence mismatch: %+v (err=%v)", bcastEvidence, err)
	}

	// 5. Combine orbit + clock + broadcast reports
	combOC, err := orbitRep.Combine(clkRep)
	if err != nil {
		t.Fatalf("Combine(orbit, clock): %v", err)
	}
	defer func() { _ = combOC.Close() }()
	combAll, err := combOC.Combine(bcastRep)
	if err != nil {
		t.Fatalf("Combine(+broadcast): %v", err)
	}
	defer func() { _ = combAll.Close() }()
	if cnt, err := combAll.EventCount(); err != nil || cnt != 3 {
		t.Fatalf("combAll.EventCount = %d, %v; want 3", cnt, err)
	}

	// 6. PostEventBroadcastSeed (at toe and explicit epoch) + HistorySAt
	orbitEvHandle, err := g03TL.Event(0)
	if err != nil {
		t.Fatalf("g03TL.Event(0): %v", err)
	}
	defer func() { _ = orbitEvHandle.Close() }()
	if sum, err := orbitEvHandle.Summary(); err != nil || sum != ev0 {
		t.Fatalf("orbitEvHandle.Summary = %+v, %v; want %+v", sum, err, ev0)
	}
	if sz, err := orbitEvHandle.Size(); err != nil || sz != ev0.Size {
		t.Fatalf("orbitEvHandle.Size = %+v, %v; want %+v", sz, err, ev0.Size)
	}
	if evs, err := orbitEvHandle.Evidence(); err != nil || len(evs) != 1 || evs[0] != g03Evidence[0] {
		t.Fatalf("orbitEvHandle.Evidence = %+v, %v", evs, err)
	}

	seedToe, err := PostEventBroadcastSeed(nav, orbitEvHandle, nil, &bcastOpts)
	if err != nil {
		t.Fatalf("PostEventBroadcastSeed(toe): %v", err)
	}
	if seedToe.Satellite != "G03" ||
		math.Float64bits(seedToe.EpochJ2000S) != 0x41c6950f88000000 ||
		math.Float64bits(seedToe.PositionECEFM[0]) != 0xc16b39f022e881e9 ||
		math.Float64bits(seedToe.PositionECEFM[1]) != 0xc14c1b7460aaf6d2 ||
		math.Float64bits(seedToe.PositionECEFM[2]) != 0x4174ee7ba417bda0 ||
		math.Float64bits(seedToe.VelocityECEFMS[0]) != 0x408f226c98b40000 ||
		math.Float64bits(seedToe.VelocityECEFMS[1]) != 0xc0a491e921dce000 ||
		math.Float64bits(seedToe.VelocityECEFMS[2]) != 0x406af5bd1f900000 ||
		math.Float64bits(seedToe.ClockS) != 0x3f1b99cee630deb5 ||
		math.Float64bits(seedToe.ClockDriftSS) != 0x3dbb6f6e0c000000 ||
		math.Float64bits(seedToe.ToeJ2000S) != 0x41c6950f88000000 ||
		math.Float64bits(seedToe.TransmittedJ2000S) != 0x41c695050d000000 ||
		math.Float64bits(seedToe.PostEventJ2000S) != 0x41c695050d000000 ||
		!seedToe.HasIssueOfData || seedToe.IssueOfDataIssue != 46 ||
		!seedToe.HasSVAccuracyM || math.Float64bits(seedToe.SVAccuracyM) != 0x4006666666666666 ||
		math.Float64bits(seedToe.BroadcastHistoryS) != 0x40e0b30000000000 {
		t.Fatalf("seedToe mismatch: %+v", seedToe)
	}

	explicitEpoch := seedToe.ToeJ2000S + 900.0
	seedExp, err := PostEventBroadcastSeed(nav, orbitEvHandle, &explicitEpoch, &bcastOpts)
	if err != nil {
		t.Fatalf("PostEventBroadcastSeed(explicit): %v", err)
	}
	if math.Float64bits(seedExp.EpochJ2000S) != 0x41c695114a000000 ||
		math.Float64bits(seedExp.PositionECEFM[0]) != 0xc169a3bfcd2eb5a9 ||
		math.Float64bits(seedExp.PositionECEFM[1]) != 0xc15731d141a30e3a ||
		math.Float64bits(seedExp.PositionECEFM[2]) != 0x4174ef0483e28e2a ||
		math.Float64bits(seedExp.VelocityECEFMS[0]) != 0x408a8924af740000 ||
		math.Float64bits(seedExp.VelocityECEFMS[1]) != 0xc0a4f602a9aa8000 ||
		math.Float64bits(seedExp.VelocityECEFMS[2]) != 0xc06a581dfcf00000 ||
		math.Float64bits(seedExp.ClockS) != 0x3f1b9b517bd263be {
		t.Fatalf("seedExp mismatch: %+v", seedExp)
	}
	histAt, err := seedExp.HistorySAt(explicitEpoch)
	if err != nil || math.Float64bits(histAt) != 0x40b87a0000000000 {
		t.Fatalf("seedExp.HistorySAt = 0x%016x, %v; want 0x40b87a0000000000", math.Float64bits(histAt), err)
	}

	// 7. Open-ended event stays distinguishable from ended event:
	//    (a) real truncated broadcast nav (cut before recovery at line 151)
	lines := strings.Split(string(navBytes), "\n")
	if len(lines) < 151 {
		t.Fatalf("unexpected short nav fixture: %d lines", len(lines))
	}
	truncNavText := strings.Join(lines[:151], "\n") + "\n"
	truncNav, err := ParseBroadcastEphemeris([]byte(truncNavText))
	if err != nil {
		t.Fatalf("ParseBroadcastEphemeris(truncated): %v", err)
	}
	defer func() { _ = truncNav.Close() }()
	openRep, err := BroadcastEvents(truncNav, &bcastOpts)
	if err != nil {
		t.Fatalf("BroadcastEvents(truncated): %v", err)
	}
	defer func() { _ = openRep.Close() }()
	openTL, ok, err := openRep.Timeline("G03")
	if err != nil || !ok {
		t.Fatalf("openRep.Timeline(G03) = %v, %v, %v", openTL, ok, err)
	}
	defer func() { _ = openTL.Close() }()
	openEvs, err := openTL.Events()
	if err != nil || len(openEvs) != 1 || openEvs[0].HasEndJ2000S ||
		math.Float64bits(openEvs[0].StartJ2000S) != 0x41c694e410000000 ||
		math.Float64bits(openEvs[0].EndJ2000S) != 0 {
		t.Fatalf("expected open-ended G03 event with HasEndJ2000S=false, got %+v (err=%v)", openEvs, err)
	}
	if _, present, err := openTL.CleanHistoryAfterS(0); err != nil || present {
		t.Fatalf("open event CleanHistoryAfterS(0) = present=%v err=%v; want false, nil", present, err)
	}
	if arcs, err := openTL.EventFreeArcs(FitTargetOrbit); err != nil || len(arcs) != 1 {
		t.Fatalf("open event EventFreeArcs(Orbit) len=%d err=%v; want 1", len(arcs), err)
	}

	//    (b) SetBounds(..., false, ...) -> PostEventBroadcastSeed yields typed *SatelliteEventError(event_not_ended)
	openEv, err := orbitRep.Event(0)
	if err != nil {
		t.Fatalf("orbitRep.Event(0): %v", err)
	}
	defer func() { _ = openEv.Close() }()
	if err := openEv.SetBounds(seedToe.TransmittedJ2000S+36000.0, false, 999.0); err != nil {
		t.Fatalf("SetBounds(open): %v", err)
	}
	if sum, err := openEv.Summary(); err != nil || sum.HasEndJ2000S || math.Float64bits(sum.EndJ2000S) != 0 {
		t.Fatalf("openEv.Summary after SetBounds = %+v, %v", sum, err)
	}
	if _, err := PostEventBroadcastSeed(nav, openEv, nil, &bcastOpts); err == nil {
		t.Fatal("expected event_not_ended error for open-ended event")
	} else {
		var seErr *SatelliteEventError
		if !errors.As(err, &seErr) || seErr.Family != EngineErrorFamilySatelliteEvents || seErr.Kind != "event_not_ended" || seErr.CaptureError != nil {
			t.Fatalf("expected *SatelliteEventError(event_not_ended), got %T (%v)", err, err)
		}
		if sat, ok := seErr.TypedFields["satellite"]; !ok || sat.Kind != EngineJSONString || sat.String != "G03" {
			t.Fatalf("expected TypedFields[satellite]=G03, got %+v", seErr.TypedFields)
		}
	}

	// 8. Selection filters (Satellites, System) + custom gap_fit options
	filteredOpts := bcastOpts
	filteredOpts.Satellites = SatelliteSelection{
		Kind:       SatelliteSelectionKindSatellites,
		Satellites: []string{"G03"},
	}
	filteredRep, err := BroadcastEvents(nav, &filteredOpts)
	if err != nil {
		t.Fatalf("BroadcastEvents(Satellites=[G03]): %v", err)
	}
	defer func() { _ = filteredRep.Close() }()
	if cnt, err := filteredRep.SatelliteCount(); err != nil || cnt != 1 {
		t.Fatalf("filteredRep.SatelliteCount = %d, %v; want 1", cnt, err)
	}

	sysOpts := orbitOpts
	sysOpts.Satellites = SatelliteSelection{
		Kind:   SatelliteSelectionKindSystem,
		System: GNSSSystemGPS,
	}
	sysOpts.GapFit.UseCustomFit = true
	sysRep, err := SP3OrbitEvents(sp3s, &sysOpts)
	if err != nil {
		t.Fatalf("SP3OrbitEvents(System=GPS, UseCustomFit=true): %v", err)
	}
	defer func() { _ = sysRep.Close() }()
	if cnt, err := sysRep.EventCount(); err != nil || cnt != 1 {
		t.Fatalf("sysRep.EventCount = %d, %v; want 1", cnt, err)
	}

	// 9. Typed *SatelliteEventError on empty inputs
	if _, err := SP3OrbitEvents(nil, nil); err == nil {
		t.Fatal("expected no_products error")
	} else {
		var seErr *SatelliteEventError
		if !errors.As(err, &seErr) || seErr.Kind != "no_products" || seErr.CaptureError != nil {
			t.Fatalf("SP3OrbitEvents(nil) err = %T (%v), want *SatelliteEventError(no_products)", err, err)
		}
	}
	if _, err := ClockSeriesJumps("G03", nil, nil); err == nil {
		t.Fatal("expected empty_series error")
	} else {
		var seErr *SatelliteEventError
		if !errors.As(err, &seErr) || seErr.Kind != "empty_series" || seErr.CaptureError != nil {
			t.Fatalf("ClockSeriesJumps(nil) err = %T (%v), want *SatelliteEventError(empty_series)", err, err)
		}
	}

	// 10. Closed handles return ErrClosed
	_ = openEv.Close()
	if _, err := openEv.Summary(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SatelliteEvent.Summary = %v, want ErrClosed", err)
	}
	_ = openTL.Close()
	if _, err := openTL.Summary(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SatelliteTimeline.Summary = %v, want ErrClosed", err)
	}
	_ = openRep.Close()
	if _, err := openRep.SatelliteCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SatelliteEventReport.SatelliteCount = %v, want ErrClosed", err)
	}
}

func TestSatelliteTimelineCleanHistoryNegativeIndexOpenAndClosed(t *testing.T) {
	sp3s, _, _ := loadG03ManeuverFixtures(t)
	opts, err := DefaultSP3OrbitEventOptions()
	if err != nil {
		t.Fatalf("DefaultSP3OrbitEventOptions: %v", err)
	}
	rep, err := SP3OrbitEvents(sp3s, &opts)
	if err != nil {
		t.Fatalf("SP3OrbitEvents: %v", err)
	}
	defer func() { _ = rep.Close() }()

	tl, ok, err := rep.Timeline("G03")
	if err != nil || !ok || tl == nil {
		t.Fatalf("Timeline(G03) = %v, %v, %v", tl, ok, err)
	}

	// Open timeline: negative index is out of range -> (0, false, nil).
	hist, present, err := tl.CleanHistoryAfterS(-1)
	if err != nil || present || math.Float64bits(hist) != 0 {
		t.Fatalf("open CleanHistoryAfterS(-1) = (0x%016x, %v, %v), want (0, false, nil)", math.Float64bits(hist), present, err)
	}

	// Nil and zero timelines: ErrClosed for any index, including negative.
	var nilTL *SatelliteTimeline
	if _, _, err := nilTL.CleanHistoryAfterS(-1); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil CleanHistoryAfterS(-1) err = %v, want ErrClosed", err)
	}
	var zeroTL SatelliteTimeline
	if _, _, err := zeroTL.CleanHistoryAfterS(-1); !errors.Is(err, ErrClosed) {
		t.Fatalf("zero CleanHistoryAfterS(-1) err = %v, want ErrClosed", err)
	}

	// Closed timeline: ErrClosed for both negative and non-negative indices.
	if err := tl.Close(); err != nil {
		t.Fatalf("tl.Close: %v", err)
	}
	if hist, present, err := tl.CleanHistoryAfterS(-1); !errors.Is(err, ErrClosed) || present || math.Float64bits(hist) != 0 {
		t.Fatalf("closed CleanHistoryAfterS(-1) = (0x%016x, %v, %v), want (0, false, ErrClosed)", math.Float64bits(hist), present, err)
	}
	if hist, present, err := tl.CleanHistoryAfterS(0); !errors.Is(err, ErrClosed) || present || math.Float64bits(hist) != 0 {
		t.Fatalf("closed CleanHistoryAfterS(0) = (0x%016x, %v, %v), want (0, false, ErrClosed)", math.Float64bits(hist), present, err)
	}
}

func TestSP3OrbitEventsHoldOutTolerance(t *testing.T) {
	sp3s, _, _ := loadG03ManeuverFixtures(t)
	// The numbers of events and of spans that the hold-out check could not judge.
	run := func(options SP3OrbitEventOptions) (holdOut, noLimits int, err error) {
		options.HasEnableGapFit, options.HasEnableProductDisagreement = true, true
		report, err := SP3OrbitEvents(sp3s, &options)
		if err != nil {
			return 0, 0, err
		}
		defer func() { _ = report.Close() }()
		events, err := report.Events()
		if err != nil {
			return 0, 0, err
		}
		timeline, ok, err := report.Timeline("G03")
		if err != nil || !ok {
			t.Fatalf("Timeline(G03) = %v, %v", ok, err)
		}
		defer func() { _ = timeline.Close() }()
		untested, err := timeline.Untested()
		if err != nil {
			return 0, 0, err
		}
		for _, span := range untested {
			if span.Reason == UntestedReasonNoOrbitLimits {
				noLimits++
			}
		}
		return len(events), noLimits, nil
	}
	for _, tc := range []struct {
		name             string
		options          SP3OrbitEventOptions
		events, noLimits bool
	}{
		// The maneuver lies in a gap, so this check alone needs a tolerance of zero.
		{"default", SP3OrbitEventOptions{}, false, false},
		{"flat", SP3OrbitEventOptions{HoldOutToleranceM: 1}, false, false},
		{"flat zero", SP3OrbitEventOptions{HasHoldOutToleranceM: true}, true, false},
		{"orbit zero", SP3OrbitEventOptions{OrbitTolerance: &SP3OrbitResidualTolerance{HasBaseM: true, HasBoundFactor: true}}, true, false},
		{"off", SP3OrbitEventOptions{HasEnableHoldOut: true}, false, false},
		{"no limits", SP3OrbitEventOptions{OrbitTolerance: &SP3OrbitResidualTolerance{HasBuiltInLimits: true}}, false, true},
	} {
		events, noLimits, err := run(tc.options)
		if err != nil || events > 0 != tc.events || noLimits > 0 != tc.noLimits {
			t.Errorf("%s: %d events, %d spans without limits, %v", tc.name, events, noLimits, err)
		}
	}
	tolerance := &SP3OrbitResidualTolerance{}
	for name, options := range map[string]SP3OrbitEventOptions{
		"beside a flat one": {OrbitTolerance: tolerance, HoldOutToleranceM: 1},
		"without the check": {OrbitTolerance: tolerance, HasEnableHoldOut: true},
	} {
		_, _, err := run(options)
		requireStatusCode(t, name, err, StatusInvalidArgument)
	}
}

func TestSP3OrbitEventsIgnoresInactiveGapFitWhenDisabled(t *testing.T) {
	sp3s, _, _ := loadG03ManeuverFixtures(t)
	baseOpts, err := DefaultSP3OrbitEventOptions()
	if err != nil {
		t.Fatalf("DefaultSP3OrbitEventOptions: %v", err)
	}
	baseOpts.EnableGapFit = false

	wantRep, err := SP3OrbitEvents(sp3s, &baseOpts)
	if err != nil {
		t.Fatalf("SP3OrbitEvents(EnableGapFit=false baseline): %v", err)
	}
	defer func() { _ = wantRep.Close() }()
	wantEvents, err := wantRep.Events()
	if err != nil {
		t.Fatalf("wantRep.Events: %v", err)
	}
	wantArcs, err := wantRep.EventFreeArcs(FitTargetOrbit)
	if err != nil {
		t.Fatalf("wantRep.EventFreeArcs: %v", err)
	}

	cases := []struct {
		name   string
		gapFit GapFitOptions
	}{
		{
			name: "negative_min_side_samples",
			gapFit: GapFitOptions{
				MinSideSamples: -1,
			},
		},
		{
			name: "custom_fit_invalid_force_model",
			gapFit: GapFitOptions{
				UseCustomFit: true,
				Fit: OrbitFitOptionsV2{
					Base: OrbitFitOptions{
						ForceModel: PropagationForceModel(999),
					},
				},
			},
		},
		{
			name: "custom_fit_invalid_integrator",
			gapFit: GapFitOptions{
				UseCustomFit: true,
				Fit: OrbitFitOptionsV2{
					Base: OrbitFitOptions{
						Integrator: PropagationIntegrator(999),
					},
				},
			},
		},
		{
			name: "custom_fit_negative_solver_limits_and_closed_env",
			gapFit: GapFitOptions{
				MinSideSamples: -5,
				UseCustomFit:   true,
				Fit: OrbitFitOptionsV2{
					Base: OrbitFitOptions{
						SolverMaxNFEV: -1,
					},
				},
				Environment: PropagationEnvironment{
					SpaceWeather: &SpaceWeatherTable{},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := baseOpts
			opts.EnableGapFit = false
			opts.GapFit = tc.gapFit
			rep, err := SP3OrbitEvents(sp3s, &opts)
			if err != nil {
				t.Fatalf("SP3OrbitEvents(EnableGapFit=false, %s): %v", tc.name, err)
			}
			defer func() { _ = rep.Close() }()

			gotEvents, err := rep.Events()
			if err != nil {
				t.Fatalf("rep.Events: %v", err)
			}
			if len(gotEvents) != len(wantEvents) {
				t.Fatalf("events len = %d, want %d", len(gotEvents), len(wantEvents))
			}
			for i := range wantEvents {
				if gotEvents[i] != wantEvents[i] {
					t.Fatalf("event[%d] = %+v, want %+v", i, gotEvents[i], wantEvents[i])
				}
			}

			gotArcs, err := rep.EventFreeArcs(FitTargetOrbit)
			if err != nil {
				t.Fatalf("rep.EventFreeArcs: %v", err)
			}
			if len(gotArcs) != len(wantArcs) {
				t.Fatalf("arcs len = %d, want %d", len(gotArcs), len(wantArcs))
			}
			for i := range wantArcs {
				if gotArcs[i] != wantArcs[i] {
					t.Fatalf("arc[%d] = %+v, want %+v", i, gotArcs[i], wantArcs[i])
				}
			}
		})
	}

	// When EnableGapFit is true, invalid GapFit fields are still rejected.
	activeNeg := baseOpts
	activeNeg.EnableGapFit = true
	activeNeg.GapFit.MinSideSamples = -1
	if _, err := SP3OrbitEvents(sp3s, &activeNeg); err == nil {
		t.Fatal("expected error when EnableGapFit=true and GapFit.MinSideSamples < 0")
	}

	activeBadFit := baseOpts
	activeBadFit.EnableGapFit = true
	activeBadFit.GapFit.UseCustomFit = true
	activeBadFit.GapFit.Fit.Base.ForceModel = PropagationForceModel(999)
	if _, err := SP3OrbitEvents(sp3s, &activeBadFit); err == nil {
		t.Fatal("expected error when EnableGapFit=true and GapFit.UseCustomFit=true with invalid Fit")
	}
}
