//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNavigation47Fixture(t *testing.T) {
	// DefaultBroadcastOptions and BroadcastBeiDouGroupDelays bit-for-bit check.
	bOpts, err := DefaultBroadcastOptions()
	if err != nil {
		t.Fatal(err)
	}
	if bOpts.SelectionPolicy != BroadcastSelectionRTKLIBNearestReference ||
		bOpts.BeiDouFirst != BeiDouSPPSignalB1I ||
		bOpts.BeiDouSecond != BeiDouSPPSignalB3I {
		t.Fatalf("unexpected DefaultBroadcastOptions: %+v", bOpts)
	}

	delays := BroadcastGroupDelays{
		HasBeiDouTGD1: true,
		BeiDouTGD1:    1.2e-8,
		HasBeiDouTGD2: true,
		BeiDouTGD2:    -0.5e-8,
	}
	b13, err := BroadcastBeiDouGroupDelays(delays, BeiDouSPPSignalB1I, BeiDouSPPSignalB3I)
	if err != nil {
		t.Fatal(err)
	}
	if !b13.HasIonosphereFreeDelay ||
		math.Float64bits(b13.FirstDelayM) != 0x400cc7b30f02f49e ||
		math.Float64bits(b13.SecondDelayM) != 0x0000000000000000 ||
		math.Float64bits(b13.IonosphereFreeDelayM) != 0x40252e0a67424b76 {
		t.Fatalf("BroadcastBeiDouGroupDelays(B1I,B3I) mismatch: %+v", b13)
	}
	b12, err := BroadcastBeiDouGroupDelays(delays, BeiDouSPPSignalB1I, BeiDouSPPSignalB2I)
	if err != nil {
		t.Fatal(err)
	}
	if !b12.HasIonosphereFreeDelay ||
		math.Float64bits(b12.SecondDelayM) != 0xbff7fbbfe1d7cbda ||
		math.Float64bits(b12.IonosphereFreeDelayM) != 0x40265a884319831e {
		t.Fatalf("BroadcastBeiDouGroupDelays(B1I,B2I) mismatch: %+v", b12)
	}
	b11, err := BroadcastBeiDouGroupDelays(delays, BeiDouSPPSignalB1I, BeiDouSPPSignalB1I)
	if err != nil {
		t.Fatalf("BroadcastBeiDouGroupDelays(B1I, B1I) err = %v", err)
	}
	if b11.HasIonosphereFreeDelay ||
		math.Float64bits(b11.FirstDelayM) != math.Float64bits(b13.FirstDelayM) ||
		math.Float64bits(b11.SecondDelayM) != math.Float64bits(b13.FirstDelayM) {
		t.Fatalf("BroadcastBeiDouGroupDelays(B1I, B1I) = %+v, want HasIonosphereFreeDelay=false and equal single-carrier delays", b11)
	}

	// Non-finite or overflowing active BeiDou group delays are refused by C with StatusInvalidArgument.
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1.0e305, -1.0e305} {
		d1 := BroadcastGroupDelays{HasBeiDouTGD1: true, BeiDouTGD1: bad}
		for _, pair := range [][2]BeiDouSPPSignal{
			{BeiDouSPPSignalB1I, BeiDouSPPSignalB2I},
			{BeiDouSPPSignalB2I, BeiDouSPPSignalB1I},
			{BeiDouSPPSignalB1I, BeiDouSPPSignalB3I},
		} {
			if _, err := BroadcastBeiDouGroupDelays(d1, pair[0], pair[1]); err == nil {
				t.Fatalf("BroadcastBeiDouGroupDelays(TGD1=%v, %d, %d): expected error", bad, pair[0], pair[1])
			} else {
				var statusErr *StatusError
				if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || !beiDouDelayRefusal(statusErr) {
					t.Fatalf("BroadcastBeiDouGroupDelays(TGD1=%v, %d, %d) err = %v, want StatusInvalidArgument naming BeiDou group delay", bad, pair[0], pair[1], err)
				}
			}
		}

		d2 := BroadcastGroupDelays{HasBeiDouTGD2: true, BeiDouTGD2: bad}
		for _, pair := range [][2]BeiDouSPPSignal{
			{BeiDouSPPSignalB1I, BeiDouSPPSignalB2I},
			{BeiDouSPPSignalB2I, BeiDouSPPSignalB1I},
			{BeiDouSPPSignalB3I, BeiDouSPPSignalB2I},
		} {
			if _, err := BroadcastBeiDouGroupDelays(d2, pair[0], pair[1]); err == nil {
				t.Fatalf("BroadcastBeiDouGroupDelays(TGD2=%v, %d, %d): expected error", bad, pair[0], pair[1])
			} else {
				var statusErr *StatusError
				if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || !beiDouDelayRefusal(statusErr) {
					t.Fatalf("BroadcastBeiDouGroupDelays(TGD2=%v, %d, %d) err = %v, want StatusInvalidArgument naming BeiDou group delay", bad, pair[0], pair[1], err)
				}
			}
		}
	}

	// Inactive and unselected fields must not be checked.
	inactiveDelays := BroadcastGroupDelays{
		HasGPSTGD:          true,
		GPSTGD:             math.NaN(),
		HasGalileoBGDE5AE1: true,
		GalileoBGDE5AE1:    math.Inf(1),
		HasBeiDouTGD1:      false,
		BeiDouTGD1:         math.NaN(),
		HasBeiDouTGD2:      false,
		BeiDouTGD2:         math.Inf(-1),
	}
	if got, err := BroadcastBeiDouGroupDelays(inactiveDelays, BeiDouSPPSignalB1I, BeiDouSPPSignalB2I); err != nil ||
		math.Float64bits(got.FirstDelayM) != 0 || math.Float64bits(got.SecondDelayM) != 0 || !got.HasIonosphereFreeDelay || math.Float64bits(got.IonosphereFreeDelayM) != 0x8000000000000000 {
		t.Fatalf("BroadcastBeiDouGroupDelays(inactive) = (%+v, %v)", got, err)
	}
	unselectedB2I := BroadcastGroupDelays{
		HasBeiDouTGD1: true,
		BeiDouTGD1:    1.2e-8,
		HasBeiDouTGD2: true,
		BeiDouTGD2:    math.NaN(),
	}
	if got, err := BroadcastBeiDouGroupDelays(unselectedB2I, BeiDouSPPSignalB1I, BeiDouSPPSignalB3I); err != nil ||
		!got.HasIonosphereFreeDelay ||
		math.Float64bits(got.FirstDelayM) != math.Float64bits(b13.FirstDelayM) ||
		math.Float64bits(got.SecondDelayM) != 0 ||
		math.Float64bits(got.IonosphereFreeDelayM) != math.Float64bits(b13.IonosphereFreeDelayM) {
		t.Fatalf("BroadcastBeiDouGroupDelays(unselected B2I) = (%+v, %v)", got, err)
	}
	unselectedDelays := BroadcastGroupDelays{
		HasBeiDouTGD1: true,
		BeiDouTGD1:    math.NaN(),
		HasBeiDouTGD2: true,
		BeiDouTGD2:    1.0e305,
	}
	if got, err := BroadcastBeiDouGroupDelays(unselectedDelays, BeiDouSPPSignalB3I, BeiDouSPPSignalB1C); err != nil ||
		math.Float64bits(got.FirstDelayM) != 0 || math.Float64bits(got.SecondDelayM) != 0 || !got.HasIonosphereFreeDelay {
		t.Fatalf("BroadcastBeiDouGroupDelays(unselected B3I/B1C) = (%+v, %v)", got, err)
	}
	// Finite individual delay (5e299 s) whose ionosphere-free combination overflows f64 reports
	// finite code delays and HasIonosphereFreeDelay == false, matching the engine.
	largeFinite, err := BroadcastBeiDouGroupDelays(BroadcastGroupDelays{
		HasBeiDouTGD1: true,
		BeiDouTGD1:    5.0e299,
	}, BeiDouSPPSignalB1I, BeiDouSPPSignalB2I)
	if err != nil {
		t.Fatalf("BroadcastBeiDouGroupDelays(5e299) err = %v", err)
	}
	if math.IsNaN(largeFinite.FirstDelayM) || math.IsInf(largeFinite.FirstDelayM, 0) ||
		math.Float64bits(largeFinite.SecondDelayM) != 0 || largeFinite.HasIonosphereFreeDelay || math.Float64bits(largeFinite.IonosphereFreeDelayM) != 0 {
		t.Fatalf("BroadcastBeiDouGroupDelays(5e299) unexpected result: %+v", largeFinite)
	}

	// ESBC broadcast ephemeris: SetOptions, BeiDouIonosphereFreeCodeAt, TransmissionTimes,
	// SolveSPPWithPlacementPseudoranges, and DopplerVelocityV2.
	sp3, nav, obs := loadTestSP3AndNav(t)
	rinexOpts, err := RINEXSPPOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	rinexOpts.Ionosphere = true
	rinexOpts.Troposphere = true
	inputs, err := SPPInputsFromRINEXObs(obs, nav, &rinexOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inputs.Close() })
	v2, err := inputs.EpochInputs(0)
	if err != nil {
		t.Fatal(err)
	}

	rxEpoch := RTKLIBEpoch{WholeJ2000S: int64(v2.Base.TRxJ2000S), FractionS: 0.0}
	c10IF, err := nav.BeiDouIonosphereFreeCodeAt("C10", rxEpoch, 38352566.929, 38352559.892)
	if err != nil {
		t.Fatal(err)
	}
	if bits := math.Float64bits(c10IF); bits != 0x418249b5f914f298 {
		t.Fatalf("BeiDouIonosphereFreeCodeAt(C10, B1I/B3I) bits = 0x%016x, want 0x418249b5f914f298", bits)
	}

	// SetOptions to B1I/B2I changes BeiDouIonosphereFreeCodeAt bit-for-bit against the engine.
	if err := nav.SetOptions(BroadcastOptions{
		SelectionPolicy: BroadcastSelectionLatestUsable,
		BeiDouFirst:     BeiDouSPPSignalB1I,
		BeiDouSecond:    BeiDouSPPSignalB2I,
	}); err != nil {
		t.Fatal(err)
	}
	c10B12, err := nav.BeiDouIonosphereFreeCodeAt("C10", rxEpoch, 38352566.929, 38352559.892)
	if err != nil {
		t.Fatal(err)
	}
	if bits := math.Float64bits(c10B12); bits != 0x418249b5ef7194c7 {
		t.Fatalf("BeiDouIonosphereFreeCodeAt(C10, B1I/B2I) bits = 0x%016x, want 0x418249b5ef7194c7", bits)
	}
	if err := nav.SetOptions(bOpts); err != nil {
		t.Fatal(err)
	}
	if err := nav.SetOptions(BroadcastOptions{SelectionPolicy: BroadcastSelectionPolicy(99)}); err == nil {
		t.Fatal("expected invalid SelectionPolicy error")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("invalid SelectionPolicy err = %v, want StatusInvalidArgument", err)
		}
	}
	if err := nav.SetOptions(BroadcastOptions{
		SelectionPolicy: BroadcastSelectionRTKLIBNearestReference,
		BeiDouFirst:     BeiDouSPPSignalB2I,
		BeiDouSecond:    BeiDouSPPSignalB2I,
	}); err == nil {
		t.Fatal("expected equal BeiDou signals refusal in SetOptions")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("equal BeiDou signals err = %v, want StatusInvalidArgument", err)
		}
	}

	// SetOptions SelectionPolicy effect on a 2-record synthetic GPS RINEX 3 nav:
	// at 2026-06-29 00:50:00 GPST (sow 89400), record 0 (toe 86400) is nearest
	// while record 1 (toe 93600, t_trans 87000) is the latest usable record.
	synthNavPol := []byte(
		"     3.04           N: GNSS NAV DATA    G: GPS              RINEX VERSION / TYPE\n" +
			"                                                            END OF HEADER\n" +
			"G01 2026 06 29 00 00 00 1.000000000000D-04 0.000000000000D+00 0.000000000000D+00\n" +
			"     1.000000000000D+01 0.000000000000D+00 4.500000000000D-09 0.000000000000D+00\n" +
			"     0.000000000000D+00 1.000000000000D-02 0.000000000000D+00 5.153650000000D+03\n" +
			"     8.640000000000D+04 0.000000000000D+00 0.000000000000D+00 0.000000000000D+00\n" +
			"     9.600000000000D-01 0.000000000000D+00 0.000000000000D+00-8.000000000000D-09\n" +
			"     0.000000000000D+00 1.000000000000D+00 2.425000000000D+03 0.000000000000D+00\n" +
			"     2.000000000000D+00 0.000000000000D+00 0.000000000000D+00 1.000000000000D+01\n" +
			"     8.280000000000D+04 4.000000000000D+00\n" +
			"G01 2026 06 29 02 00 00 2.000000000000D-04 0.000000000000D+00 0.000000000000D+00\n" +
			"     1.100000000000D+01 0.000000000000D+00 4.500000000000D-09 5.000000000000D-01\n" +
			"     0.000000000000D+00 1.000000000000D-02 0.000000000000D+00 5.153650000000D+03\n" +
			"     9.360000000000D+04 0.000000000000D+00 0.000000000000D+00 0.000000000000D+00\n" +
			"     9.600000000000D-01 0.000000000000D+00 0.000000000000D+00-8.000000000000D-09\n" +
			"     0.000000000000D+00 1.000000000000D+00 2.425000000000D+03 0.000000000000D+00\n" +
			"     2.000000000000D+00 0.000000000000D+00 0.000000000000D+00 1.100000000000D+01\n" +
			"     8.700000000000D+04 4.000000000000D+00\n",
	)
	polNav, err := ParseBroadcastEphemeris(synthNavPol)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = polNav.Close() })
	const polEpochJ2000 = 835966200.0
	stNear, err := polNav.PositionOptionalClockSelectedAtJ2000S("G01", polEpochJ2000, polEpochJ2000)
	if err != nil || !stNear.HasState || !stNear.HasClock {
		t.Fatalf("NearestReference state = (%+v, %v)", stNear, err)
	}
	if math.Float64bits(stNear.ClockS) != 0x3f1a363ab590fdf8 ||
		math.Float64bits(stNear.PositionECEFM[0]) != 0x417777eba6d572b0 {
		t.Fatalf("NearestReference bits mismatch: clk=0x%016x x=0x%016x", math.Float64bits(stNear.ClockS), math.Float64bits(stNear.PositionECEFM[0]))
	}
	if err := polNav.SetOptions(BroadcastOptions{
		SelectionPolicy: BroadcastSelectionLatestUsable,
		BeiDouFirst:     BeiDouSPPSignalB1I,
		BeiDouSecond:    BeiDouSPPSignalB3I,
	}); err != nil {
		t.Fatal(err)
	}
	stLatest, err := polNav.PositionOptionalClockSelectedAtJ2000S("G01", polEpochJ2000, polEpochJ2000)
	if err != nil || !stLatest.HasState || !stLatest.HasClock {
		t.Fatalf("LatestUsable state = (%+v, %v)", stLatest, err)
	}
	if math.Float64bits(stLatest.ClockS) != 0x3f2a36f93e103186 ||
		math.Float64bits(stLatest.PositionECEFM[0]) != 0x4177d64ed572bb61 {
		t.Fatalf("LatestUsable bits mismatch: clk=0x%016x x=0x%016x", math.Float64bits(stLatest.ClockS), math.Float64bits(stLatest.PositionECEFM[0]))
	}

	// TransmissionTimes on BroadcastEphemeris: pin exact count and boundary rows against the engine.
	ttRows, err := nav.TransmissionTimes()
	if err != nil {
		t.Fatal(err)
	}
	if len(ttRows) != 1435 {
		t.Fatalf("BroadcastEphemeris.TransmissionTimes() len = %d, want 1435", len(ttRows))
	}
	if first := ttRows[0]; first.Satellite != "C05" ||
		first.RecordKind != BroadcastTransmissionKeplerian ||
		first.RecordIndex != 0 ||
		!first.HasStated || !first.HasKnown ||
		math.Float64bits(first.StatedS) != 0x4114a7ee66666666 ||
		math.Float64bits(first.KnownS) != 0x4114a7ee66666666 {
		t.Fatalf("TransmissionTimes[0] mismatch: %+v", first)
	}
	if last := ttRows[len(ttRows)-1]; last.Satellite != "G32" ||
		last.RecordKind != BroadcastTransmissionKeplerian ||
		last.RecordIndex != 1434 ||
		!last.HasStated || !last.HasKnown ||
		math.Float64bits(last.StatedS) != 0x41190cc800000000 ||
		math.Float64bits(last.KnownS) != 0x41190cc800000000 {
		t.Fatalf("TransmissionTimes[last] mismatch: %+v", last)
	}

	// Keplerian record carrying the .9999E+09 sentinel reports HasStated=true and HasKnown=false.
	synthSentinelNav := []byte(
		"     3.04           N: GNSS NAV DATA    G: GPS              RINEX VERSION / TYPE\n" +
			"                                                            END OF HEADER\n" +
			"G01 2026 06 29 00 00 00 1.000000000000D-04 0.000000000000D+00 0.000000000000D+00\n" +
			"     1.000000000000D+01 0.000000000000D+00 4.500000000000D-09 0.000000000000D+00\n" +
			"     0.000000000000D+00 1.000000000000D-02 0.000000000000D+00 5.153650000000D+03\n" +
			"     8.640000000000D+04 0.000000000000D+00 0.000000000000D+00 0.000000000000D+00\n" +
			"     9.600000000000D-01 0.000000000000D+00 0.000000000000D+00-8.000000000000D-09\n" +
			"     0.000000000000D+00 1.000000000000D+00 2.425000000000D+03 0.000000000000D+00\n" +
			"     2.000000000000D+00 0.000000000000D+00 0.000000000000D+00 1.000000000000D+01\n" +
			"     0.999900000000D+09 4.000000000000D+00\n",
	)
	sentNav, err := ParseBroadcastEphemeris(synthSentinelNav)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sentNav.Close() })
	sentRows, err := sentNav.TransmissionTimes()
	if err != nil || len(sentRows) != 1 || !sentRows[0].HasStated || sentRows[0].HasKnown ||
		math.Float64bits(sentRows[0].StatedS) != math.Float64bits(9.999e8) {
		t.Fatalf("Keplerian sentinel TransmissionTimes = (%+v, %v)", sentRows, err)
	}

	// RINEXNavFrameTransmissionTimes on real RINEX 4 fixture (0 STO/EOP frames in trim) and synthetic STO+EOP.
	rnx4Bytes, err := os.ReadFile(filepath.Join("testdata", "nav", "BRD400DLR_S_20261800000_01H_MN_trim.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	frameRows, err := RINEXNavFrameTransmissionTimes(rnx4Bytes)
	if err != nil {
		t.Fatalf("RINEXNavFrameTransmissionTimes failed: %v", err)
	}
	if len(frameRows) != 0 {
		t.Fatalf("RINEXNavFrameTransmissionTimes(BRD400DLR trim) len = %d, want 0", len(frameRows))
	}

	synthFramesRNX4 := []byte(
		"     4.00           N: GNSS NAV DATA    M: MIXED            RINEX VERSION / TYPE\n" +
			"                                                            END OF HEADER\n" +
			"> STO G01 LNAV\n" +
			"    2026 06 29 00 00 00 GPUT\n" +
			"     0.999900000000E+09 0.000000000000E+00 0.000000000000E+00 0.000000000000E+00\n" +
			"> EOP G02 CNAV\n" +
			"    2026 06 29 00 00 00 0.100000000000E+00 0.000000000000E+00 0.000000000000E+00\n" +
			"                        0.200000000000E+00 0.000000000000E+00 0.000000000000E+00\n" +
			"     8.640000000000E+04 0.300000000000E+00 0.000000000000E+00 0.000000000000E+00\n",
	)
	sentFrames, err := RINEXNavFrameTransmissionTimes(synthFramesRNX4)
	if err != nil {
		t.Fatal(err)
	}
	if len(sentFrames) != 2 {
		t.Fatalf("RINEXNavFrameTransmissionTimes(STO+EOP) len = %d, want 2", len(sentFrames))
	}
	if sentFrames[0].Satellite != "G01" ||
		sentFrames[0].RecordKind != BroadcastTransmissionSystemTimeOffset ||
		sentFrames[0].RecordIndex != 0 ||
		!sentFrames[0].HasStated || sentFrames[0].HasKnown ||
		math.Float64bits(sentFrames[0].StatedS) != math.Float64bits(9.999e8) {
		t.Fatalf("STO sentinel frame mismatch: %+v", sentFrames[0])
	}
	if sentFrames[1].Satellite != "G02" ||
		sentFrames[1].RecordKind != BroadcastTransmissionEarthOrientation ||
		sentFrames[1].RecordIndex != 1 ||
		!sentFrames[1].HasStated || !sentFrames[1].HasKnown ||
		math.Float64bits(sentFrames[1].StatedS) != math.Float64bits(86400.0) ||
		math.Float64bits(sentFrames[1].KnownS) != math.Float64bits(86400.0) {
		t.Fatalf("EOP known frame mismatch: %+v", sentFrames[1])
	}

	// Invalid RINEX nav records EngineErrorFamilyFacade / rinex_nav.
	if _, err := RINEXNavFrameTransmissionTimes([]byte("     4.00           N: GNSS NAV DATA    M: MIXED            RINEX VERSION / TYPE\n")); err == nil {
		t.Fatal("expected parse error for RINEX nav missing END OF HEADER")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument ||
			statusErr.Engine == nil || statusErr.Engine.Family != EngineErrorFamilyFacade ||
			statusErr.Engine.Kind != "rinex_nav" {
			t.Fatalf("unexpected invalid RINEX nav error: %v (status=%+v)", err, statusErr)
		}
		var fields struct {
			Cause struct {
				Kind string `json:"kind"`
			} `json:"cause"`
		}
		if err := json.Unmarshal(statusErr.Engine.Fields, &fields); err != nil || fields.Cause.Kind != "missing_header_end" {
			t.Fatalf("unexpected rinex_nav fields: %s (err=%v)", string(statusErr.Engine.Fields), err)
		}
	}

	// SolveSPPWithPlacementPseudoranges: identical raw codes, distinct raw codes (SF + IF),
	// BeiDouIFBiasCorrected false vs true, and non-default policy refusal.
	v3, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	v3.Base = v2
	var identicalRows, shiftedRows []SPPPlacementPseudorange
	for _, obsRow := range v2.Base.Observations {
		identicalRows = append(identicalRows, SPPPlacementPseudorange{
			Satellite:    obsRow.SatelliteID,
			PseudorangeM: obsRow.PseudorangeM,
		})
		shiftedRows = append(shiftedRows, SPPPlacementPseudorange{
			Satellite:    obsRow.SatelliteID,
			PseudorangeM: obsRow.PseudorangeM + 50.0,
		})
	}
	pSolH, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), v3, SPPPlacementOptions{
		Pseudoranges:          identicalRows,
		BeiDouIFBiasCorrected: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pSolH.Close() })
	pSol, err := pSolH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantSF := [3]uint64{0x414b544bf22a6934, 0x412040db9e50714a, 0x4153f61cc7d31913}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(pSol.PositionM[i]); bits != wantSF[i] {
			t.Fatalf("SolveSPPWithPlacementPseudoranges(identical) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantSF[i])
		}
	}

	// Distinct raw placement pseudoranges (+50 m) on single-frequency inputs.
	pShiftedSFH, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), v3, SPPPlacementOptions{
		Pseudoranges:          shiftedRows,
		BeiDouIFBiasCorrected: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pShiftedSFH.Close() })
	pShiftedSF, err := pShiftedSFH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantShiftedSF := [3]uint64{0x414b544bf22aa383, 0x412040db9e47683a, 0x4153f61cc7d2575e}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(pShiftedSF.PositionM[i]); bits != wantShiftedSF[i] {
			t.Fatalf("placement(SF,+50) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantShiftedSF[i])
		}
	}
	if math.Float64bits(pShiftedSF.ReceiverClockS) != 0x3f3f849d3aea560b {
		t.Fatalf("placement(SF,+50) clk = 0x%016x, want 0x3f3f849d3aea560b", math.Float64bits(pShiftedSF.ReceiverClockS))
	}

	// BeiDouIFBiasCorrected=true is refused on single-frequency inputs.
	if _, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), v3, SPPPlacementOptions{
		Pseudoranges:          shiftedRows,
		BeiDouIFBiasCorrected: true,
	}); err == nil {
		t.Fatal("expected BeiDouIFBiasCorrected=true refusal on single-frequency inputs")
	}

	// Distinct raw placement pseudoranges on ionosphere-free inputs: BeiDouIFBiasCorrected false vs true.
	v3IF := v3
	v3IF.PseudorangeCode = PseudorangeCodeIonosphereFree
	v3IF.Base.Base.Ionosphere = false
	pIFFalseH, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), v3IF, SPPPlacementOptions{
		Pseudoranges:          shiftedRows,
		BeiDouIFBiasCorrected: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pIFFalseH.Close() })
	pIFFalse, err := pIFFalseH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantIFFalse := [3]uint64{0x414b544b5fa511cd, 0x412040db127a4b5c, 0x4153f61f7edf2578}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(pIFFalse.PositionM[i]); bits != wantIFFalse[i] {
			t.Fatalf("placement(IF,false) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantIFFalse[i])
		}
	}
	if math.Float64bits(pIFFalse.ReceiverClockS) != 0x3f3f84ed74ffe795 {
		t.Fatalf("placement(IF,false) clk = 0x%016x, want 0x3f3f84ed74ffe795", math.Float64bits(pIFFalse.ReceiverClockS))
	}

	pIFTrueH, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), v3IF, SPPPlacementOptions{
		Pseudoranges:          shiftedRows,
		BeiDouIFBiasCorrected: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pIFTrueH.Close() })
	pIFTrue, err := pIFTrueH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantIFTrue := [3]uint64{0x414b544cb6249e6e, 0x412040dadfbdf67f, 0x4153f61d263f07f4}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(pIFTrue.PositionM[i]); bits != wantIFTrue[i] {
			t.Fatalf("placement(IF,true) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantIFTrue[i])
		}
	}
	if math.Float64bits(pIFTrue.ReceiverClockS) != 0x3f3f84b5ec796412 {
		t.Fatalf("placement(IF,true) clk = 0x%016x, want 0x3f3f84b5ec796412", math.Float64bits(pIFTrue.ReceiverClockS))
	}

	// Non-default Base.Policy is refused by SolveSPPWithPlacementPseudoranges,
	// while inactive Validation fields (UseValidationOptions=false) are ignored.
	badCoarse := v3
	badCoarse.Base.Policy.CoarseSearchEnabled = true
	badCoarse.Base.Policy.CoarseSearchSeeds = 4
	if _, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), badCoarse, SPPPlacementOptions{Pseudoranges: shiftedRows}); err == nil {
		t.Fatal("expected refusal for CoarseSearchEnabled in SolveSPPWithPlacementPseudoranges")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("CoarseSearchEnabled err = %v, want StatusInvalidArgument", err)
		}
	}
	badVal := v3
	badVal.Base.Policy.UseValidationOptions = true
	badVal.Base.Policy.Validation.HasMaxGDOP = true
	badVal.Base.Policy.Validation.MaxGDOP = 25.0
	if _, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), badVal, SPPPlacementOptions{Pseudoranges: shiftedRows}); err == nil {
		t.Fatal("expected refusal for custom Validation policy in SolveSPPWithPlacementPseudoranges")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("custom Validation err = %v, want StatusInvalidArgument", err)
		}
	}
	inactiveVal := v3
	inactiveVal.Base.Policy.UseValidationOptions = false
	inactiveVal.Base.Policy.Validation.HasMaxGDOP = true
	inactiveVal.Base.Policy.Validation.MaxGDOP = 25.0
	inactiveH, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), inactiveVal, SPPPlacementOptions{Pseudoranges: shiftedRows})
	if err != nil {
		t.Fatalf("inactive Validation policy should be accepted: %v", err)
	}
	_ = inactiveH.Close()

	// SolveBroadcastWithDopplerVelocityV2 and SolveSPPWithDopplerVelocityV2 pinned bit-for-bit.
	var dopplerRows []SPPDopplerObservation
	for _, obsRow := range v2.Base.Observations {
		if len(obsRow.SatelliteID) > 0 && obsRow.SatelliteID[0] == 'G' {
			dopplerRows = append(dopplerRows, SPPDopplerObservation{
				SatelliteID: obsRow.SatelliteID,
				DopplerHz:   -1200.0,
				CarrierHz:   1575.42e6,
			})
		}
	}
	bcDefault, err := SolveBroadcastWithDopplerVelocityV2(nav, v2, dopplerRows, nil)
	if err != nil {
		t.Fatal(err)
	}
	bcResdop, err := SolveBroadcastWithDopplerVelocityV2(nav, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRTKLIBResdop})
	if err != nil {
		t.Fatal(err)
	}
	bcRangeDeriv, err := SolveBroadcastWithDopplerVelocityV2(nav, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRangeDerivative})
	if err != nil {
		t.Fatal(err)
	}
	sp3Resdop, err := SolveSPPWithDopplerVelocityV2(sp3, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRTKLIBResdop})
	if err != nil {
		t.Fatal(err)
	}
	sp3RangeDeriv, err := SolveSPPWithDopplerVelocityV2(sp3, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRangeDerivative})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		got   SPPDopplerSolution
		vel   [3]uint64
		drift uint64
	}{
		{"bcDefault", bcDefault, [3]uint64{0x40402fe39d10bad3, 0x40809ac3843691ec, 0x4082379300d2dca1}, 0x3ec19d603ba4e5a4},
		{"bcResdop", bcResdop, [3]uint64{0x40402fe39d10bad3, 0x40809ac3843691ec, 0x4082379300d2dca1}, 0x3ec19d603ba4e5a4},
		{"bcRangeDeriv", bcRangeDeriv, [3]uint64{0x4040300dc543f5dd, 0x40809ac33991bd36, 0x4082378d681f0cee}, 0x3ec19d5c4e1e900c},
		{"sp3Resdop", sp3Resdop, [3]uint64{0x40402fdc82bfa371, 0x40809ac39115a29b, 0x40823792a980dc36}, 0x3ec19d5ffcd17de8},
		{"sp3RangeDeriv", sp3RangeDeriv, [3]uint64{0x40403006aafb07fb, 0x40809ac34670ff3b, 0x4082378d10cd2bac}, 0x3ec19d5c0f4b3da4},
	} {
		if !tc.got.HasVelocity {
			t.Fatalf("%s: expected HasVelocity=true", tc.name)
		}
		for i := 0; i < 3; i++ {
			if bits := math.Float64bits(tc.got.Velocity.VelocityMPerS[i]); bits != tc.vel[i] {
				t.Fatalf("%s vel[%d] = 0x%016x, want 0x%016x", tc.name, i, bits, tc.vel[i])
			}
		}
		if bits := math.Float64bits(tc.got.Velocity.ClockDriftSPerS); bits != tc.drift {
			t.Fatalf("%s drift = 0x%016x, want 0x%016x", tc.name, bits, tc.drift)
		}
	}
	if _, err := SolveSPPWithDopplerVelocityV2(sp3, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotation(99)}); err == nil {
		t.Fatal("expected invalid DopplerEarthRotation error")
	}

	// The Doppler solves apply the stated limits and coarse search of the input
	// policy, and leave the subfields of an unused policy unread.
	defaultVal, err := SolutionValidationOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	basePolicyV2 := v2
	basePolicyV2.Policy = SPPSolvePolicy{
		UseValidationOptions: true,
		Validation:           defaultVal,
	}

	badCoarseDop := basePolicyV2
	badCoarseDop.Policy.CoarseSearchEnabled = true
	badCoarseDop.Policy.CoarseSearchSeeds = 4

	badGDOPDop := basePolicyV2
	badGDOPDop.Policy.Validation.HasMaxGDOP = true
	badGDOPDop.Policy.Validation.MaxGDOP = 0.01

	badPDOPDop := basePolicyV2
	badPDOPDop.Policy.Validation.HasMaxPDOP = true
	badPDOPDop.Policy.Validation.MaxPDOP = 0.01

	badMinRadDop := basePolicyV2
	badMinRadDop.Policy.Validation.MinPlausibleRadiusM = defaultVal.MaxPlausibleRadiusM - 10.0

	badMaxRadDop := basePolicyV2
	badMaxRadDop.Policy.Validation.MaxPlausibleRadiusM = defaultVal.MinPlausibleRadiusM + 10.0

	dopOpts := &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRTKLIBResdop}
	refusedLimit := func(name, wantKind string, got SPPDopplerSolution, err error) {
		t.Helper()
		var status *StatusError
		if !errors.As(err, &status) || status.Code != StatusSolve || status.Engine == nil || status.Engine.Family != EngineErrorFamilySppPolicy {
			t.Fatalf("%s: %T %v, want the position refused by its policy", name, err, err)
		}
		if cause := status.Engine.TypedFields["cause"].Object["kind"].String; cause != wantKind {
			t.Fatalf("%s: cause %q, want %q", name, cause, wantKind)
		}
		if got.HasVelocity || got.Velocity != nil || got.Receiver.UsedSatelliteCount != 0 {
			t.Fatalf("%s: a refused solve returned %+v", name, got)
		}
	}
	for _, tc := range []struct {
		name     string
		in       SPPInputsV2
		wantKind string
	}{
		{"max_gdop", badGDOPDop, "degenerate_geometry_gdop"},
		{"max_pdop", badPDOPDop, "degenerate_geometry_pdop"},
		{"min_plausible_radius_m", badMinRadDop, "implausible_position"},
		{"max_plausible_radius_m", badMaxRadDop, "implausible_position"},
	} {
		got, err := SolveSPPWithDopplerVelocityV2(sp3, tc.in, dopplerRows, dopOpts)
		refusedLimit("SolveSPPWithDopplerVelocityV2 "+tc.name, tc.wantKind, got, err)
		got, err = SolveBroadcastWithDopplerVelocityV2(nav, tc.in, dopplerRows, dopOpts)
		refusedLimit("SolveBroadcastWithDopplerVelocityV2 "+tc.name, tc.wantKind, got, err)
		got, err = SolveSPPWithDopplerVelocity(sp3, tc.in, dopplerRows)
		refusedLimit("SolveSPPWithDopplerVelocity "+tc.name, tc.wantKind, got, err)
		config := tc.in.Base
		config.Validation = &tc.in.Policy.Validation
		got, err = SolveBroadcastWithDopplerVelocity(nav, config, dopplerRows)
		refusedLimit("SolveBroadcastWithDopplerVelocity "+tc.name, tc.wantKind, got, err)
	}
	// A stated coarse search starts from its own seeds, so a bad initial guess
	// does not matter.
	far := badCoarseDop
	far.Base.InitialGuess = [4]float64{5e7, 0, 0, 0}
	far.Policy.CoarseSearchSeeds = 32
	alone := far
	alone.Policy.CoarseSearchEnabled = false
	alone.Policy.Validation.MinPlausibleRadiusM++
	if _, err := SolveSPPWithDopplerVelocity(sp3, alone, dopplerRows); err == nil {
		t.Fatal("the initial guess gives a fix without a coarse search")
	}
	for name, solve := range map[string]func() (SPPDopplerSolution, error){
		"SP3": func() (SPPDopplerSolution, error) { return SolveSPPWithDopplerVelocity(sp3, far, dopplerRows) },
		"SP3 V2": func() (SPPDopplerSolution, error) {
			return SolveSPPWithDopplerVelocityV2(sp3, far, dopplerRows, dopOpts)
		},
		"broadcast V2": func() (SPPDopplerSolution, error) {
			return SolveBroadcastWithDopplerVelocityV2(nav, far, dopplerRows, dopOpts)
		},
	} {
		got, err := solve()
		if err != nil || !got.HasVelocity {
			t.Fatalf("%s with a coarse search: %+v, %v", name, got, err)
		}
	}

	// Inactive policy subfields are ignored by both V2 Doppler solves and reproduce exact reference bits.
	inactiveValDop := basePolicyV2
	inactiveValDop.Policy.UseValidationOptions = false
	inactiveValDop.Policy.CoarseSearchSeeds = 16
	inactiveValDop.Policy.Validation.HasMaxGDOP = true
	inactiveValDop.Policy.Validation.MaxGDOP = math.NaN()
	inactiveValDop.Policy.Validation.HasMaxPDOP = true
	inactiveValDop.Policy.Validation.MaxPDOP = math.Inf(1)
	inactiveValDop.Policy.Validation.MinPlausibleRadiusM = math.NaN()
	inactiveValDop.Policy.Validation.MaxPlausibleRadiusM = math.Inf(1)
	inactiveValDop.Policy.Validation.MaxConvergedResidualRMSM = math.NaN()

	inactiveSubfieldsDop := basePolicyV2
	inactiveSubfieldsDop.Policy.CoarseSearchSeeds = 16
	inactiveSubfieldsDop.Policy.Validation.MaxGDOP = math.NaN()
	inactiveSubfieldsDop.Policy.Validation.MaxPDOP = math.Inf(1)

	for _, tc := range []struct {
		name string
		in   SPPInputsV2
	}{
		{"inactive_validation", inactiveValDop},
		{"inactive_subfields", inactiveSubfieldsDop},
	} {
		gotSP3, err := SolveSPPWithDopplerVelocityV2(sp3, tc.in, dopplerRows, dopOpts)
		if err != nil || !gotSP3.HasVelocity {
			t.Fatalf("SolveSPPWithDopplerVelocityV2(%s) = (%+v, %v)", tc.name, gotSP3, err)
		}
		for i := 0; i < 3; i++ {
			if math.Float64bits(gotSP3.Velocity.VelocityMPerS[i]) != math.Float64bits(sp3Resdop.Velocity.VelocityMPerS[i]) {
				t.Fatalf("SolveSPPWithDopplerVelocityV2(%s) vel[%d] mismatch", tc.name, i)
			}
		}
		gotNav, err := SolveBroadcastWithDopplerVelocityV2(nav, tc.in, dopplerRows, dopOpts)
		if err != nil || !gotNav.HasVelocity {
			t.Fatalf("SolveBroadcastWithDopplerVelocityV2(%s) = (%+v, %v)", tc.name, gotNav, err)
		}
		for i := 0; i < 3; i++ {
			if math.Float64bits(gotNav.Velocity.VelocityMPerS[i]) != math.Float64bits(bcResdop.Velocity.VelocityMPerS[i]) {
				t.Fatalf("SolveBroadcastWithDopplerVelocityV2(%s) vel[%d] mismatch", tc.name, i)
			}
		}
	}

	// SBASIonoGrid.SetVarianceModel and SlantVarianceM2WithModel with non-zero T0J2000S.
	grid, err := NewSBASIonoGrid(3, []SBASIGPV2{
		{Base: SBASIGP{LatitudeDeg: 40.0, LongitudeDeg: -20.0, VerticalDelayM: 2.5, HasGIVEVariance: true, GIVEVarianceM2: 0.25}, T0J2000S: 1000.0},
		{Base: SBASIGP{LatitudeDeg: 40.0, LongitudeDeg: -15.0, VerticalDelayM: 2.5, HasGIVEVariance: true, GIVEVarianceM2: 0.25}, T0J2000S: 1000.0},
		{Base: SBASIGP{LatitudeDeg: 45.0, LongitudeDeg: -20.0, VerticalDelayM: 2.5, HasGIVEVariance: true, GIVEVarianceM2: 0.25}, T0J2000S: 1000.0},
		{Base: SBASIGP{LatitudeDeg: 45.0, LongitudeDeg: -15.0, VerticalDelayM: 2.5, HasGIVEVariance: true, GIVEVarianceM2: 0.25}, T0J2000S: 1000.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = grid.Close() })

	degToRad := func(deg float64) float64 {
		const factor = math.Pi / 180.0
		return deg * factor
	}
	rx := Geodetic{LatitudeRad: degToRad(42.5), LongitudeRad: degToRad(-17.5), HeightM: 50.0}
	vRTK, ok, err := grid.SlantVarianceM2WithModel(rx, degToRad(60.0), 0.0, 1575.42e6, 2000.0, SBASIonoVarianceRTKLIBAgeScaled)
	if err != nil || !ok || math.Float64bits(vRTK) != 0x3efe6df81bfcc073 {
		t.Fatalf("SBAS RTKLIBAgeScaled variance = (0x%016x, %v, %v), want 0x3efe6df81bfcc073", math.Float64bits(vRTK), ok, err)
	}
	vDO, ok, err := grid.SlantVarianceM2WithModel(rx, degToRad(60.0), 0.0, 1575.42e6, 2000.0, SBASIonoVarianceDO229)
	if err != nil || !ok || math.Float64bits(vDO) != 0x3fd4a2e934503dd9 {
		t.Fatalf("SBAS DO229 variance = (0x%016x, %v, %v), want 0x3fd4a2e934503dd9", math.Float64bits(vDO), ok, err)
	}
	// Uncovered point returns (0, false, nil) and invalid model returns an error.
	farRx := Geodetic{LatitudeRad: degToRad(-30.0), LongitudeRad: degToRad(140.0), HeightM: 50.0}
	if _, ok, err := grid.SlantVarianceM2WithModel(farRx, degToRad(60.0), 0.0, 1575.42e6, 2000.0, SBASIonoVarianceDO229); err != nil || ok {
		t.Fatalf("uncovered SlantVarianceM2WithModel = (_, %v, %v), want (false, nil)", ok, err)
	}
	if _, _, err := grid.SlantVarianceM2WithModel(rx, degToRad(60.0), 0.0, 1575.42e6, 2000.0, SBASIonoVarianceModel(99)); err == nil {
		t.Fatal("expected invalid model error from SlantVarianceM2WithModel")
	}
	if err := grid.SetVarianceModel(SBASIonoVarianceModel(99)); err == nil {
		t.Fatal("expected invalid SBASIonoVarianceModel error")
	}

	// Verify SetVarianceModel changes downstream SolveSPPV3 weights bit-for-bit.
	t0 := v2.Base.TRxJ2000S - 1000.0
	var esbcIGPs []SBASIGPV2
	for lat := 35; lat <= 75; lat += 5 {
		lonStep := 5
		if lat > 55 {
			lonStep = 10
		}
		for lon := -20; lon <= 40; lon += lonStep {
			esbcIGPs = append(esbcIGPs, SBASIGPV2{
				Base: SBASIGP{
					LatitudeDeg:     float64(lat),
					LongitudeDeg:    float64(lon),
					VerticalDelayM:  2.5 + 0.01*float64(lat-50),
					HasGIVEVariance: true,
					GIVEVarianceM2:  0.25 + 0.02*(float64(lon+20)/10.0),
				},
				T0J2000S: t0,
			})
		}
	}
	esbcSBAS, err := NewSBASIonoGrid(3, esbcIGPs)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = esbcSBAS.Close() })
	v3SBAS := v3
	v3SBAS.SBASIono = esbcSBAS
	sbasRTKH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3SBAS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasRTKH.Close() })
	sbasRTK, err := sbasRTKH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantSBASRTK := [3]uint64{0x414b544b380300fd, 0x412040db3785c1cf, 0x4153f61c54431b6f}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(sbasRTK.PositionM[i]); bits != wantSBASRTK[i] {
			t.Fatalf("SolveSPPV3(SBAS RTKLIBAgeScaled) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantSBASRTK[i])
		}
	}
	if math.Float64bits(sbasRTK.ReceiverClockS) != 0x3f3f846ea6f00329 {
		t.Fatalf("SolveSPPV3(SBAS RTKLIBAgeScaled) clk = 0x%016x, want 0x3f3f846ea6f00329", math.Float64bits(sbasRTK.ReceiverClockS))
	}
	if err := esbcSBAS.SetVarianceModel(SBASIonoVarianceDO229); err != nil {
		t.Fatal(err)
	}
	sbasDOH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3SBAS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasDOH.Close() })
	sbasDO, err := sbasDOH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantSBASDO := [3]uint64{0x414b544b3ba14080, 0x412040db34671510, 0x4153f61c5418ef4e}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(sbasDO.PositionM[i]); bits != wantSBASDO[i] {
			t.Fatalf("SolveSPPV3(SBAS DO229) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantSBASDO[i])
		}
	}
	if math.Float64bits(sbasDO.ReceiverClockS) != 0x3f3f846ec2b89902 {
		t.Fatalf("SolveSPPV3(SBAS DO229) clk = 0x%016x, want 0x3f3f846ec2b89902", math.Float64bits(sbasDO.ReceiverClockS))
	}

	// Closed handles return ErrClosed.
	_ = grid.Close()
	if err := grid.SetVarianceModel(SBASIonoVarianceDO229); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SetVarianceModel err = %v, want ErrClosed", err)
	}
	if _, _, err := grid.SlantVarianceM2WithModel(rx, degToRad(60.0), 0.0, 1575.42e6, 2000.0, SBASIonoVarianceDO229); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SlantVarianceM2WithModel err = %v, want ErrClosed", err)
	}
}

// beiDouDelayRefusal accepts the two refusals of an unusable BeiDou group
// delay: the engine's typed missing-delay error for an absent or NaN delay, and
// the native refusal of a delay that is not finite in metres.
func beiDouDelayRefusal(err *StatusError) bool {
	if err.Engine != nil && err.Engine.Family == EngineErrorFamilyRINEXNav && err.Engine.Kind == "missing_broadcast_group_delay" {
		return true
	}
	return strings.Contains(err.Detail, "BeiDou group delay")
}
