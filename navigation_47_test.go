//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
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
		t.Fatalf("BeiDouIonosphereFreeCodeAt(C10) bits = 0x%016x, want 0x418249b5f914f298", bits)
	}

	// SetOptions to LatestUsable + B1I/B2I, then restore defaults.
	if err := nav.SetOptions(BroadcastOptions{
		SelectionPolicy: BroadcastSelectionLatestUsable,
		BeiDouFirst:     BeiDouSPPSignalB1I,
		BeiDouSecond:    BeiDouSPPSignalB2I,
	}); err != nil {
		t.Fatal(err)
	}
	if err := nav.SetOptions(bOpts); err != nil {
		t.Fatal(err)
	}
	if err := nav.SetOptions(BroadcastOptions{SelectionPolicy: BroadcastSelectionPolicy(99)}); err == nil {
		t.Fatal("expected invalid SelectionPolicy error")
	}

	// TransmissionTimes on BroadcastEphemeris and RINEXNavFrameTransmissionTimes on RINEX 4 file.
	ttRows, err := nav.TransmissionTimes()
	if err != nil || len(ttRows) == 0 {
		t.Fatalf("BroadcastEphemeris.TransmissionTimes() = (len %d, %v)", len(ttRows), err)
	}
	rnx4Bytes, err := os.ReadFile(filepath.Join("testdata", "nav", "BRD400DLR_S_20261800000_01H_MN_trim.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	frameRows, err := RINEXNavFrameTransmissionTimes(rnx4Bytes)
	if err != nil {
		t.Fatalf("RINEXNavFrameTransmissionTimes failed: %v", err)
	}
	_ = frameRows
	// Sentinel .9999E+09 sets HasStated=true and HasKnown=false on a RINEX 4 STO/EOP frame.
	sentinelRNX4 := []byte(
		"     4.00           N: GNSS NAV DATA    M: MIXED            RINEX VERSION / TYPE\n" +
			"                                                            END OF HEADER\n" +
			"> STO G01 LNAV\n" +
			"    2026 06 29 00 00 00 GPUT\n" +
			"     0.999900000000E+09 0.000000000000E+00 0.000000000000E+00 0.000000000000E+00\n",
	)
	sentFrames, err := RINEXNavFrameTransmissionTimes(sentinelRNX4)
	if err != nil {
		t.Fatal(err)
	}
	if len(sentFrames) != 1 || sentFrames[0].RecordKind != BroadcastTransmissionSystemTimeOffset || !sentFrames[0].HasStated || sentFrames[0].HasKnown {
		t.Fatalf("sentinel RINEX 4 STO frame = %+v, want HasStated=true HasKnown=false", sentFrames)
	}

	// SolveSPPWithPlacementPseudoranges.
	v3, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	v3.Base = v2
	var placementRows []SPPPlacementPseudorange
	for _, obsRow := range v2.Base.Observations {
		placementRows = append(placementRows, SPPPlacementPseudorange{
			Satellite:    obsRow.SatelliteID,
			PseudorangeM: obsRow.PseudorangeM,
		})
	}
	pSolH, err := SolveSPPWithPlacementPseudoranges(EphemerisSourceFromBroadcast(nav), v3, SPPPlacementOptions{
		Pseudoranges:          placementRows,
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
	// Using identical raw placement pseudoranges reproduces the single-frequency SPP solution bit-for-bit.
	wantSF := [3]uint64{0x414b544bf22a6934, 0x412040db9e50714a, 0x4153f61cc7d31913}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(pSol.PositionM[i]); bits != wantSF[i] {
			t.Fatalf("SolveSPPWithPlacementPseudoranges pos[%d] = 0x%016x, want 0x%016x", i, bits, wantSF[i])
		}
	}

	// SolveBroadcastWithDopplerVelocityV2 and SolveSPPWithDopplerVelocityV2:
	// nil options matches RTKLIBResdop bit-for-bit, and RangeDerivative produces a distinct velocity.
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
	if !bcDefault.HasVelocity || !bcResdop.HasVelocity || !bcRangeDeriv.HasVelocity {
		t.Fatalf("expected Doppler velocity solutions: default=%v resdop=%v deriv=%v", bcDefault.HasVelocity, bcResdop.HasVelocity, bcRangeDeriv.HasVelocity)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(bcDefault.Velocity.VelocityMPerS[i]) != math.Float64bits(bcResdop.Velocity.VelocityMPerS[i]) {
			t.Fatalf("Broadcast Doppler nil vs RTKLIBResdop vel[%d] mismatch", i)
		}
	}
	if math.Float64bits(bcDefault.Velocity.VelocityMPerS[0]) == math.Float64bits(bcRangeDeriv.Velocity.VelocityMPerS[0]) {
		t.Fatal("DopplerEarthRotationRangeDerivative must change Doppler velocity")
	}

	sp3Resdop, err := SolveSPPWithDopplerVelocityV2(sp3, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRTKLIBResdop})
	if err != nil {
		t.Fatal(err)
	}
	sp3RangeDeriv, err := SolveSPPWithDopplerVelocityV2(sp3, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRangeDerivative})
	if err != nil {
		t.Fatal(err)
	}
	if !sp3Resdop.HasVelocity || !sp3RangeDeriv.HasVelocity {
		t.Fatalf("expected SP3 Doppler velocity solutions: resdop=%v deriv=%v", sp3Resdop.HasVelocity, sp3RangeDeriv.HasVelocity)
	}
	if math.Float64bits(sp3Resdop.Velocity.VelocityMPerS[0]) == math.Float64bits(sp3RangeDeriv.Velocity.VelocityMPerS[0]) {
		t.Fatal("SP3 DopplerEarthRotationRangeDerivative must change Doppler velocity")
	}
	if _, err := SolveSPPWithDopplerVelocityV2(sp3, v2, dopplerRows, &DopplerVelocityOptions{EarthRotation: DopplerEarthRotation(99)}); err == nil {
		t.Fatal("expected invalid DopplerEarthRotation error")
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
	if err := grid.SetVarianceModel(SBASIonoVarianceDO229); err != nil {
		t.Fatal(err)
	}
	if err := grid.SetVarianceModel(SBASIonoVarianceModel(99)); err == nil {
		t.Fatal("expected invalid SBASIonoVarianceModel error")
	}

	// Closed handles return ErrClosed.
	_ = grid.Close()
	if err := grid.SetVarianceModel(SBASIonoVarianceDO229); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SetVarianceModel err = %v, want ErrClosed", err)
	}
}
