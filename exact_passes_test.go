//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func loadISSTLEForExactPasses(t *testing.T) (string, string, *TLE) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "iss.tle"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) < 2 {
		t.Fatalf("unexpected iss.tle line count: %d", len(lines))
	}
	line1 := strings.TrimRight(lines[0], "\r")
	line2 := strings.TrimRight(lines[1], "\r")
	tle, err := ParseTLEWithOpsMode(line1, line2, OpsModeImproved)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tle.Close() })
	return line1, line2, tle
}

func TestExactPassesAndInstantLookAnglesBitExact(t *testing.T) {
	line1, line2, tle := loadISSTLEForExactPasses(t)
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 50.0}
	start := time.UnixMicro(1_530_662_400_000_000).UTC()
	end := time.UnixMicro(1_530_662_400_000_000 + 86_400_000_000).UTC()

	defPassOpts, err := DefaultExactPassOptions()
	if err != nil {
		t.Fatal(err)
	}
	if defPassOpts.PermissiveUT1 {
		t.Fatalf("DefaultExactPassOptions PermissiveUT1 = true, want false")
	}
	defLAOpts, err := DefaultLookAngleOptions()
	if err != nil {
		t.Fatal(err)
	}
	if defLAOpts.PermissiveUT1 {
		t.Fatalf("DefaultLookAngleOptions PermissiveUT1 = true, want false")
	}

	// Single-TLE exact passes pinned bit-for-bit against sidereon-core.
	list, err := tle.FindExactPasses(station, start, end, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = list.Close() })
	count, err := list.Count()
	if err != nil || count != 7 {
		t.Fatalf("ExactPassList.Count() = (%d, %v), want (7, nil)", count, err)
	}
	if deg, err := list.UT1Degraded(); err != nil || deg != UT1NotDegraded {
		t.Fatalf("ExactPassList.UT1Degraded() = (%v, %v), want (UT1NotDegraded, nil)", deg, err)
	}
	passes, err := list.Values()
	if err != nil || len(passes) != 7 {
		t.Fatalf("ExactPassList.Values() = (len %d, %v), want (7, nil)", len(passes), err)
	}
	p0 := passes[0]
	assertClockEpochJD(t, "p0.AOS", p0.AOS, TT, 0x4142c15f80000000, 0x3fee0ba32d400000)
	assertClockEpochJD(t, "p0.LOS", p0.LOS, TT, 0x4142c15f80000000, 0x3fee45a958c00000)
	assertClockEpochJD(t, "p0.Culmination", p0.Culmination, TT, 0x4142c15f80000000, 0x3fee288775800000)
	assertBitsEqual(t, "p0.MaxElevationDeg", p0.MaxElevationDeg, 0x403bd0eebf13bacf)

	// Convenience value form matches handle values identically.
	convenience, err := tle.FindExactPassesValues(station, start, end, nil)
	if err != nil || len(convenience) != len(passes) || convenience[0] != p0 {
		t.Fatalf("FindExactPassesValues mismatch: len=%d err=%v", len(convenience), err)
	}

	// ToUTCPasses matches engine ExactSatellitePass::to_utc_pass bit-for-bit.
	utcPasses, err := list.ToUTCPasses()
	if err != nil || len(utcPasses) != 7 {
		t.Fatalf("ExactPassList.ToUTCPasses() = (len %d, %v)", len(utcPasses), err)
	}
	if utcPasses[0].AOS.UnixMicro() != 1_530_700_253_554_300 ||
		utcPasses[0].LOS.UnixMicro() != 1_530_700_865_527_243 ||
		utcPasses[0].Culmination.UnixMicro() != 1_530_700_558_271_738 {
		t.Fatalf("utcPasses[0] timestamps = (%d, %d, %d)",
			utcPasses[0].AOS.UnixMicro(), utcPasses[0].LOS.UnixMicro(), utcPasses[0].Culmination.UnixMicro())
	}
	assertBitsEqual(t, "utcPasses[0].MaxElevationDeg", utcPasses[0].MaxElevationDeg, 0x403bd0eebf13bacf)

	// Strict UT1 validity rejects 2040 out-of-coverage window; permissive succeeds with AfterCoverage.
	start2040 := time.UnixMicro(2_208_988_800_000_000).UTC()
	end2040 := time.UnixMicro(2_208_988_800_000_000 + 43_200_000_000).UTC()
	if _, err := tle.FindExactPassesWithValidity(station, start2040, end2040, &defPassOpts); err == nil {
		t.Fatal("strict FindExactPassesWithValidity accepted 2040 out-of-coverage window")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusUT1OutsideCoverage {
			t.Fatalf("strict 2040 error = %v, want StatusUT1OutsideCoverage", err)
		}
	}
	permOpts := defPassOpts
	permOpts.PermissiveUT1 = true
	list2040, err := tle.FindExactPassesWithValidity(station, start2040, end2040, &permOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = list2040.Close() })
	if deg, err := list2040.UT1Degraded(); err != nil || deg != UT1DegradedAfterCoverage {
		t.Fatalf("2040 UT1Degraded = (%v, %v), want (UT1DegradedAfterCoverage, nil)", deg, err)
	}
	if n, err := list2040.Count(); err != nil || n != 0 {
		t.Fatalf("2040 pass count = (%d, %v), want (0, nil)", n, err)
	}

	// Batch TLE exact passes (both serial and parallel) match single-TLE exact passes bit-for-bit.
	pairs := []TLEPair{{Line1: line1, Line2: line2}}
	for _, parallel := range []bool{false, true} {
		batch, err := BatchTLEFindExactPasses(pairs, station, start, end, OpsModeImproved, parallel, nil)
		if err != nil {
			t.Fatalf("BatchTLEFindExactPasses(parallel=%v): %v", parallel, err)
		}
		if n, err := batch.SatelliteCount(); err != nil || n != 1 {
			_ = batch.Close()
			t.Fatalf("SatelliteCount = (%d, %v), want (1, nil)", n, err)
		}
		if n, err := batch.PassCount(0); err != nil || n != 7 {
			_ = batch.Close()
			t.Fatalf("PassCount(0) = (%d, %v), want (7, nil)", n, err)
		}
		if deg, err := batch.UT1Degraded(0); err != nil || deg != UT1NotDegraded {
			_ = batch.Close()
			t.Fatalf("batch.UT1Degraded(0) = (%v, %v)", deg, err)
		}
		bVals, err := batch.Values(0)
		if err != nil || len(bVals) != 7 || bVals[0] != p0 {
			_ = batch.Close()
			t.Fatalf("batch.Values(0) mismatch: err=%v", err)
		}
		bUTC, err := batch.ToUTCPasses(0)
		if err != nil || len(bUTC) != 7 || bUTC[0] != utcPasses[0] {
			_ = batch.Close()
			t.Fatalf("batch.ToUTCPasses(0) mismatch: err=%v", err)
		}
		if _, err := batch.PassCount(1); err == nil {
			_ = batch.Close()
			t.Fatal("batch.PassCount(1) accepted out-of-range index")
		}
		if err := batch.Close(); err != nil {
			t.Fatal(err)
		}
	}

	// AFSPC batch exact passes match engine AFSPC result bit-for-bit.
	afspcBatch, err := BatchTLEFindExactPasses(pairs, station, start, end, OpsModeAFSPC, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	afspcVals, err := afspcBatch.Values(0)
	_ = afspcBatch.Close()
	if err != nil || len(afspcVals) == 0 {
		t.Fatalf("afspcBatch.Values(0): %v", err)
	}
	assertClockEpochJD(t, "afspc[0].Culmination", afspcVals[0].Culmination, TT, 0x4142c15f80000000, 0x3fee288775800000)
	assertBitsEqual(t, "afspc[0].MaxElevationDeg", afspcVals[0].MaxElevationDeg, 0x403bd0eebf13bacf)

	// SatelliteConstellation exact passes and instant look angles.
	sc, err := NewSatelliteConstellation([]*TLE{tle})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sc.Close() })
	cPasses, err := sc.ExactPasses(station, start, end, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cPasses.Close() })
	if n, err := cPasses.Count(); err != nil || n != 7 {
		t.Fatalf("ConstellationExactPasses.Count() = (%d, %v), want (7, nil)", n, err)
	}
	if deg, err := cPasses.UT1Degraded(0); err != nil || deg != UT1NotDegraded {
		t.Fatalf("ConstellationExactPasses.UT1Degraded(0) = (%v, %v)", deg, err)
	}
	cVals, err := cPasses.Values()
	if err != nil || len(cVals) != 7 || cVals[0].SatelliteIndex != 0 || cVals[0].Pass != p0 {
		t.Fatalf("ConstellationExactPasses.Values() mismatch: err=%v", err)
	}
	cUTC, err := cPasses.ToUTCPasses()
	if err != nil || len(cUTC) != 7 || cUTC[0].SatelliteIndex != 0 || cUTC[0].Pass != utcPasses[0] {
		t.Fatalf("ConstellationExactPasses.ToUTCPasses() mismatch: err=%v", err)
	}
	if _, err := cPasses.ErrorPayload(0); err == nil {
		t.Fatal("expected no error payload for successful satellite scan")
	}
	if _, err := cPasses.ErrorDetail(0); err == nil {
		t.Fatal("expected no error detail for successful satellite scan")
	}

	// Single, arc, batch, and constellation look angles at full-precision instants.
	la0, err := tle.LookAngleAtInstant(station, p0.Culmination)
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "la0.AzimuthDeg", la0.AzimuthDeg, 0x406097dc33dee0ad)
	assertBitsEqual(t, "la0.ElevationDeg", la0.ElevationDeg, 0x403bd0eebf13badc)
	assertBitsEqual(t, "la0.RangeKm", la0.RangeKm, 0x4088ebda7bd98ccf)

	inst2040, err := ParseISO8601Instant("2040-01-01T06:00:00Z", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := tle.LookAngleAtInstantWithValidity(station, inst2040, &defLAOpts); err == nil {
		t.Fatal("strict LookAngleAtInstantWithValidity accepted 2040 instant")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || (statusErr.Code != StatusUT1OutsideCoverage && statusErr.Code != StatusSolve) {
			t.Fatalf("strict LookAngleAtInstantWithValidity 2040 err = %v", err)
		}
		if !strings.Contains(err.Error(), "UT1") {
			t.Fatalf("strict LookAngleAtInstantWithValidity 2040 err = %v, want UT1 coverage detail", err)
		}
	}
	permLA := LookAngleOptions{PermissiveUT1: true}
	la2040, deg2040, err := tle.LookAngleAtInstantWithValidity(station, inst2040, &permLA)
	if err != nil {
		t.Fatal(err)
	}
	if deg2040 != UT1DegradedAfterCoverage {
		t.Fatalf("la2040 degraded = %v, want UT1DegradedAfterCoverage", deg2040)
	}
	assertBitsEqual(t, "la2040.AzimuthDeg", la2040.AzimuthDeg, 0x4069865c8501c89f)
	assertBitsEqual(t, "la2040.ElevationDeg", la2040.ElevationDeg, 0xc04729fa08041e45)
	assertBitsEqual(t, "la2040.RangeKm", la2040.RangeKm, 0x40c2661ed5ff9bb0)

	instants := []ClockEpoch{p0.AOS, p0.Culmination, p0.LOS}
	arc, err := tle.LookAnglesAtInstants(station, instants)
	if err != nil {
		t.Fatal(err)
	}
	arcVals, err := arc.Values()
	_ = arc.Close()
	if err != nil || len(arcVals) != 3 || arcVals[1] != la0 {
		t.Fatalf("LookAnglesAtInstants mismatch: len=%d err=%v", len(arcVals), err)
	}
	arc2040, arcDeg, err := tle.LookAnglesAtInstantsWithValidity(station, []ClockEpoch{inst2040}, &permLA)
	if err != nil {
		t.Fatal(err)
	}
	arc2040Vals, err := arc2040.Values()
	_ = arc2040.Close()
	if err != nil || arcDeg != UT1DegradedAfterCoverage || len(arc2040Vals) != 1 || arc2040Vals[0] != la2040 {
		t.Fatalf("LookAnglesAtInstantsWithValidity mismatch: deg=%v err=%v", arcDeg, err)
	}

	batchLA, err := BatchTLELookAnglesAtInstants(pairs, station, instants, OpsModeImproved, false)
	if err != nil {
		t.Fatal(err)
	}
	batchLAVals, err := batchLA.Values()
	_ = batchLA.Close()
	if err != nil || len(batchLAVals) != 3 || batchLAVals[1] != la0 {
		t.Fatalf("BatchTLELookAnglesAtInstants mismatch: err=%v", err)
	}
	batchLA2040, bDeg, err := BatchTLELookAnglesAtInstantsWithValidity(pairs, station, []ClockEpoch{inst2040}, OpsModeImproved, true, &permLA)
	if err != nil {
		t.Fatal(err)
	}
	batchLA2040Vals, err := batchLA2040.Values()
	_ = batchLA2040.Close()
	if err != nil || bDeg != UT1DegradedAfterCoverage || len(batchLA2040Vals) != 1 || batchLA2040Vals[0] != la2040 {
		t.Fatalf("BatchTLELookAnglesAtInstantsWithValidity mismatch: deg=%v err=%v", bDeg, err)
	}

	scLA, err := sc.LookAnglesAtInstants(station, []ClockEpoch{inst2040}, false, &permLA)
	if err != nil {
		t.Fatal(err)
	}
	if scDeg, err := scLA.UT1Degraded(0); err != nil || scDeg != UT1DegradedAfterCoverage {
		_ = scLA.Close()
		t.Fatalf("ConstellationLookAngleArcs.UT1Degraded(0) = (%v, %v), want UT1DegradedAfterCoverage", scDeg, err)
	}
	scLAVals, err := scLA.Values()
	_ = scLA.Close()
	if err != nil || len(scLAVals) != 1 || scLAVals[0] != la2040 {
		t.Fatalf("SatelliteConstellation.LookAnglesAtInstants mismatch: err=%v", err)
	}

	// PassInstantToUTCEpoch bit-exact on culmination, January 1, and refusal on leap second.
	rtkCulm, err := PassInstantToUTCEpoch(p0.Culmination)
	if err != nil {
		t.Fatal(err)
	}
	if rtkCulm.WholeJ2000S != 583_972_558 {
		t.Fatalf("rtkCulm.WholeJ2000S = %d, want 583972558", rtkCulm.WholeJ2000S)
	}
	assertBitsEqual(t, "rtkCulm.FractionS", rtkCulm.FractionS, 0x3fd1642890640000)

	jan1Inst, err := ParseISO8601Instant("2024-01-01T00:00:00.125Z", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	rtkJan1, err := PassInstantToUTCEpoch(jan1Inst)
	if err != nil {
		t.Fatal(err)
	}
	if rtkJan1.WholeJ2000S != 757_339_200 {
		t.Fatalf("rtkJan1.WholeJ2000S = %d, want 757339200", rtkJan1.WholeJ2000S)
	}
	assertBitsEqual(t, "rtkJan1.FractionS", rtkJan1.FractionS, 0x3fc0000000000000)

	leapInst, err := ParseISO8601Instant("2016-12-31T23:59:60.25Z", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PassInstantToUTCEpoch(leapInst); err == nil {
		t.Fatal("PassInstantToUTCEpoch accepted leap-second instant")
	}

	// Tropo mapping factors, checked mapping factors, and slant delay at RTKLIBEpoch.
	defTropoOpts, err := DefaultTropoMappingOptions()
	if err != nil || defTropoOpts.Model != TropoMappingModelNiell {
		t.Fatalf("DefaultTropoMappingOptions = (%+v, %v), want Niell", defTropoOpts, err)
	}
	degToRad := float64(math.Pi) / 180.0
	rxGeo := Geodetic{
		LatitudeRad:  37.7749 * degToRad,
		LongitudeRad: -122.4194 * degToRad,
		HeightM:      50.0,
	}
	elRad := 25.0 * degToRad
	mfNiell, err := TropoMappingFactorsAtRTKLIBEpoch(elRad, rxGeo, rtkCulm, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "mfNiell.Dry", mfNiell.Dry, 0x4002d242509d65fa)
	assertBitsEqual(t, "mfNiell.Wet", mfNiell.Wet, 0x4002e152c1488d89)

	// VMF1 coefficients apply only with the VMF1 model.
	niellVMF1 := TropoMappingOptions{Model: TropoMappingModelNiell, VMF1Aw: 6e-4}
	_, err = TropoMappingFactorsAtRTKLIBEpoch(elRad, rxGeo, rtkCulm, &niellVMF1)
	requireInvalidArgumentNaming(t, "Niell with a VMF1 coefficient", err, "TropoMappingOptions.VMF1Aw")

	vmfOpts := TropoMappingOptions{Model: TropoMappingModelVMF1, VMF1Ah: 0.00123, VMF1Aw: 0.00055}
	mfVMF1, err := TropoMappingFactorsAtRTKLIBEpoch(elRad, rxGeo, rtkCulm, &vmfOpts)
	if err != nil {
		t.Fatal(err)
	}
	pins := jsonAt(t, loadEngineFixture(t, "request_options.json"), "reworked_pins", "vmf1_rtklib_epoch")
	requireBit(t, "mfVMF1.Dry", mfVMF1.Dry, jsonAt(t, pins, "dry"))
	requireBit(t, "mfVMF1.Wet", mfVMF1.Wet, jsonAt(t, pins, "wet"))

	mfChecked, detail, err := TropoMappingFactorsCheckedAtRTKLIBEpoch(elRad, rxGeo, rtkCulm, &vmfOpts)
	if err != nil || detail.Kind != TropoMappingErrorNone || mfChecked != mfVMF1 {
		t.Fatalf("TropoMappingFactorsCheckedAtRTKLIBEpoch = (%+v, %+v, %v)", mfChecked, detail, err)
	}
	_, lowDetail, lowErr := TropoMappingFactorsCheckedAtRTKLIBEpoch(1.0*math.Pi/180.0, rxGeo, rtkCulm, nil)
	if lowErr == nil || lowDetail.Kind != TropoMappingErrorLowElevation {
		t.Fatalf("low elevation checked tropo = (%+v, %v), want LowElevation error", lowDetail, lowErr)
	}

	// Unknown model code and negative VMF1 coefficient are refused by C.
	badModel := TropoMappingOptions{Model: TropoMappingModel(99)}
	if _, err := TropoMappingFactorsAtRTKLIBEpoch(elRad, rxGeo, rtkCulm, &badModel); err == nil {
		t.Fatal("unknown TropoMappingModel was accepted")
	}
	badVMF := TropoMappingOptions{Model: TropoMappingModelVMF1, VMF1Ah: -0.01, VMF1Aw: 0.00055}
	if _, err := TropoMappingFactorsAtRTKLIBEpoch(elRad, rxGeo, rtkCulm, &badVMF); err == nil {
		t.Fatal("negative VMF1 ah was accepted")
	}

	met := Met{PressureHPa: 1013.25, TemperatureK: 291.15, RelativeHumidity: 0.5}
	slant, err := TropoSlantDelayAtRTKLIBEpoch(elRad, rxGeo, met, rtkCulm)
	if err != nil {
		t.Fatal(err)
	}
	assertBitsEqual(t, "TropoSlantDelayAtRTKLIBEpoch", slant, 0x4016b2adcc0afd95)
	if _, err := TropoSlantDelayAtRTKLIBEpoch(elRad, rxGeo, met, RTKLIBEpoch{WholeJ2000S: 0, FractionS: 1.5}); err == nil {
		t.Fatal("invalid RTKLIBEpoch fraction was accepted")
	}

	// IONEX slant delay at RTKLIBEpoch (default policy + explicit Hold policy + out-of-coverage refusal).
	ionexData, err := os.ReadFile(filepath.Join("testdata", "ionex", "synthetic_2map_7x7.20i"))
	if err != nil {
		t.Fatal(err)
	}
	ionex, err := ParseIONEX(ionexData)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ionex.Close() })

	epIn, err := RTKLIBEpochFromCivil(2020, 6, 24, 1, 0, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	epOut, err := RTKLIBEpochFromCivil(2020, 6, 24, 3, 0, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	ionoGeo := Geodetic{
		LatitudeRad:  40.0 * degToRad,
		LongitudeRad: -100.0 * degToRad,
		HeightM:      1500.0,
	}
	ionoIn, epochErr, err := ionex.SlantDelayAtRTKLIBEpoch(ionoGeo, 30.0*degToRad, 45.0*degToRad, epIn, 1_575_420_000.0)
	if err != nil || epochErr != nil {
		t.Fatalf("SlantDelayAtRTKLIBEpoch(in) = (%v, %+v, %v)", ionoIn, epochErr, err)
	}
	assertBitsEqual(t, "IONEX.SlantDelayAtRTKLIBEpoch", ionoIn, 0x40119d5ea852c67c)

	if _, _, err := ionex.SlantDelayAtRTKLIBEpoch(ionoGeo, 30.0*degToRad, 45.0*degToRad, epOut, 1_575_420_000.0); err == nil {
		t.Fatal("strict SlantDelayAtRTKLIBEpoch accepted out-of-coverage epoch")
	}
	holdPolicy := NewIONEXSlantPolicy(IONEXCoveragePolicyHold, IONEXMissingNodesRenormalize, IONEXMappingSingleLayer)
	eval, slantErr, epErr, err := ionex.SlantDelayWithPolicyAtRTKLIBEpoch(ionoGeo, 30.0*degToRad, 45.0*degToRad, epOut, 1_575_420_000.0, holdPolicy)
	if err != nil || slantErr != nil || epErr != nil {
		t.Fatalf("SlantDelayWithPolicyAtRTKLIBEpoch(hold) = (%+v, %+v, %+v, %v)", eval, slantErr, epErr, err)
	}
	assertBitsEqual(t, "IONEX.SlantDelayWithPolicyAtRTKLIBEpoch.DelayM", eval.DelayM, 0x401723dba973aa76)
	if !eval.HasHeld || eval.CoverageError != IONEXCoverageErrorEpochAfterLastMap {
		t.Fatalf("eval held/coverage = (%v, %v), want (true, IONEXCoverageErrorEpochAfterLastMap)", eval.HasHeld, eval.CoverageError)
	}
}

func TestExactPassesClosedHandlesAndCloseRace(t *testing.T) {
	var zeroList ExactPassList
	var zeroBatch TLEBatchExactPasses
	var zeroConst ConstellationExactPasses
	var zeroTLE TLE
	var zeroSC SatelliteConstellation
	var zeroIONEX IONEX
	var zeroArcs ConstellationLookAngleArcs

	if err := zeroList.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := zeroList.Count(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroList.Count() = %v, want ErrClosed", err)
	}
	if _, err := zeroList.Values(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroList.Values() = %v, want ErrClosed", err)
	}
	if _, err := zeroList.ToUTCPasses(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroList.ToUTCPasses() = %v, want ErrClosed", err)
	}
	if _, err := zeroList.UT1Degraded(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroList.UT1Degraded() = %v, want ErrClosed", err)
	}

	if err := zeroBatch.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := zeroBatch.SatelliteCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroBatch.SatelliteCount() = %v, want ErrClosed", err)
	}
	if _, err := zeroBatch.PassCount(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroBatch.PassCount(0) = %v, want ErrClosed", err)
	}
	if _, err := zeroBatch.Values(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroBatch.Values(0) = %v, want ErrClosed", err)
	}
	if _, err := zeroBatch.ToUTCPasses(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroBatch.ToUTCPasses(0) = %v, want ErrClosed", err)
	}
	if _, err := zeroBatch.UT1Degraded(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroBatch.UT1Degraded(0) = %v, want ErrClosed", err)
	}

	if err := zeroConst.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := zeroConst.Count(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroConst.Count() = %v, want ErrClosed", err)
	}
	if _, err := zeroConst.Values(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroConst.Values() = %v, want ErrClosed", err)
	}
	if _, err := zeroConst.ToUTCPasses(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroConst.ToUTCPasses() = %v, want ErrClosed", err)
	}
	if _, err := zeroConst.UT1Degraded(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroConst.UT1Degraded(0) = %v, want ErrClosed", err)
	}
	if _, err := zeroConst.ErrorPayload(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroConst.ErrorPayload(0) = %v, want ErrClosed", err)
	}

	now := time.UnixMicro(1_530_662_400_000_000).UTC()
	if _, err := zeroTLE.FindExactPasses(PassStation{}, now, now, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroTLE.FindExactPasses = %v, want ErrClosed", err)
	}
	if _, err := zeroTLE.FindExactPassesWithValidity(PassStation{}, now, now, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroTLE.FindExactPassesWithValidity = %v, want ErrClosed", err)
	}
	if _, err := zeroTLE.LookAngleAtInstant(PassStation{}, ClockEpoch{}); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroTLE.LookAngleAtInstant = %v, want ErrClosed", err)
	}
	if _, _, err := zeroTLE.LookAngleAtInstantWithValidity(PassStation{}, ClockEpoch{}, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroTLE.LookAngleAtInstantWithValidity = %v, want ErrClosed", err)
	}
	if _, err := zeroTLE.LookAnglesAtInstants(PassStation{}, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroTLE.LookAnglesAtInstants = %v, want ErrClosed", err)
	}
	if _, _, err := zeroTLE.LookAnglesAtInstantsWithValidity(PassStation{}, nil, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroTLE.LookAnglesAtInstantsWithValidity = %v, want ErrClosed", err)
	}
	if _, err := zeroSC.ExactPasses(PassStation{}, now, now, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroSC.ExactPasses = %v, want ErrClosed", err)
	}
	if _, err := zeroSC.LookAnglesAtInstants(PassStation{}, nil, false, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroSC.LookAnglesAtInstants = %v, want ErrClosed", err)
	}
	if _, err := zeroArcs.UT1Degraded(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroArcs.UT1Degraded = %v, want ErrClosed", err)
	}
	if _, _, err := zeroIONEX.SlantDelayAtRTKLIBEpoch(Geodetic{}, 0.5, 0, RTKLIBEpoch{}, 1_575_420_000.0); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroIONEX.SlantDelayAtRTKLIBEpoch = %v, want ErrClosed", err)
	}
	if _, _, _, err := zeroIONEX.SlantDelayWithPolicyAtRTKLIBEpoch(Geodetic{}, 0.5, 0, RTKLIBEpoch{}, 1_575_420_000.0, DefaultIONEXSlantPolicy()); !errors.Is(err, ErrClosed) {
		t.Fatalf("zeroIONEX.SlantDelayWithPolicyAtRTKLIBEpoch = %v, want ErrClosed", err)
	}

	// Concurrent read/Close race safety on exact pass handles.
	_, _, tle := loadISSTLEForExactPasses(t)
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 50.0}
	end := now.Add(24 * time.Hour)
	list, err := tle.FindExactPasses(station, now, end, nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				_, _ = list.Count()
				_, _ = list.Values()
				_, _ = list.ToUTCPasses()
				_, _ = list.UT1Degraded()
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 6; j++ {
			_ = list.Close()
		}
	}()
	wg.Wait()
	if err := list.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPassInstantToUTCEpochWholeDayAndJan1(t *testing.T) {
	const dayStartJ2000 = int64(771_681_600) // 2024-06-15T00:00:00Z in J2000 seconds
	for s := 0; s < 86_400; s++ {
		hh := s / 3600
		mm := (s % 3600) / 60
		ss := s % 60
		text := fmt.Sprintf("2024-06-15T%02d:%02d:%02dZ", hh, mm, ss)
		inst, err := ParseISO8601Instant(text, UTC, nil)
		if err != nil {
			t.Fatalf("second %d (%s): ParseISO8601Instant: %v", s, text, err)
		}
		rtk, err := PassInstantToUTCEpoch(inst)
		if err != nil {
			t.Fatalf("second %d (%s): PassInstantToUTCEpoch: %v", s, text, err)
		}
		wantWhole := dayStartJ2000 + int64(s)
		diffS := float64(rtk.WholeJ2000S-wantWhole) + rtk.FractionS
		if rtk.FractionS < 0 || rtk.FractionS >= 1 || math.Abs(diffS) > 1e-11 {
			t.Fatalf("second %d (%s): PassInstantToUTCEpoch = (%d, %.17g), diff=%.3e", s, text, rtk.WholeJ2000S, rtk.FractionS, diffS)
		}
	}
	for _, text := range []string{
		"2024-01-01T00:00:00Z",
		"2024-01-01T11:59:10Z",
		"2024-01-01T12:00:00Z",
		"2024-01-01T23:59:59.5Z",
	} {
		inst, err := ParseISO8601Instant(text, UTC, nil)
		if err != nil {
			t.Fatalf("Jan 1 %s: ParseISO8601Instant: %v", text, err)
		}
		rtk, err := PassInstantToUTCEpoch(inst)
		if err != nil || rtk.FractionS < 0 || rtk.FractionS >= 1 {
			t.Fatalf("Jan 1 %s: PassInstantToUTCEpoch = (%+v, %v)", text, rtk, err)
		}
	}
}

func TestBatchTLELookAnglesAtInstantsErrorPaths(t *testing.T) {
	line1, line2, _ := loadISSTLEForExactPasses(t)
	pairs := []TLEPair{{Line1: line1, Line2: line2}}
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 50.0}
	farInstant, err := ParseISO8601Instant("2100-01-01T00:00:00Z", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}
	inRangeInstant, err := ParseISO8601Instant("2018-07-04T00:00:00Z", UTC, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Strict UT1 outside-coverage failure must record the exact C operation name
	// for BatchTLELookAnglesAtInstants in both serial and parallel modes.
	for _, parallel := range []bool{false, true} {
		batch, err := BatchTLELookAnglesAtInstants(pairs, station, []ClockEpoch{farInstant}, OpsModeImproved, parallel)
		if err == nil {
			_ = batch.Close()
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) accepted out-of-coverage 2100 instant", parallel)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) {
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) error type = %T, want *StatusError", parallel, err)
		}
		if statusErr.Code != StatusUT1OutsideCoverage {
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) status = %v, want StatusUT1OutsideCoverage", parallel, statusErr.Code)
		}
		if statusErr.Engine == nil {
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) missing EngineError: %v", parallel, statusErr)
		}
		if statusErr.Engine.Family != EngineErrorFamilyLookAngle {
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) family = %v, want EngineErrorFamilyLookAngle", parallel, statusErr.Engine.Family)
		}
		if statusErr.Engine.Operation != "sidereon_tle_batch_look_angles_at_instants" {
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) operation = %q, want %q",
				parallel, statusErr.Engine.Operation, "sidereon_tle_batch_look_angles_at_instants")
		}
		if !strings.HasPrefix(statusErr.Detail, "sidereon_tle_batch_look_angles_at_instants:") {
			t.Fatalf("BatchTLELookAnglesAtInstants(parallel=%v) detail = %q, want prefix %q",
				parallel, statusErr.Detail, "sidereon_tle_batch_look_angles_at_instants:")
		}
	}

	// Pre-engine validation failure must carry the exact operation prefix and
	// clear any retained engine error from the preceding failure.
	if batch, err := BatchTLELookAnglesAtInstants(pairs, station, []ClockEpoch{inRangeInstant}, OpsMode(99), false); err == nil {
		_ = batch.Close()
		t.Fatal("BatchTLELookAnglesAtInstants accepted unknown OpsMode 99")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) {
			t.Fatalf("invalid OpsMode error type = %T, want *StatusError", err)
		}
		if statusErr.Code != StatusInvalidArgument {
			t.Fatalf("invalid OpsMode status = %v, want StatusInvalidArgument", statusErr.Code)
		}
		if statusErr.Engine != nil {
			t.Fatalf("invalid OpsMode retained prior EngineError: %+v", statusErr.Engine)
		}
		if !strings.HasPrefix(statusErr.Detail, "sidereon_tle_batch_look_angles_at_instants:") {
			t.Fatalf("invalid OpsMode detail = %q, want prefix %q",
				statusErr.Detail, "sidereon_tle_batch_look_angles_at_instants:")
		}
	}

	// Companion BatchTLELookAnglesAtInstantsWithValidity keeps its own operation name.
	defOpts, err := DefaultLookAngleOptions()
	if err != nil {
		t.Fatal(err)
	}
	if batch, _, err := BatchTLELookAnglesAtInstantsWithValidity(pairs, station, []ClockEpoch{farInstant}, OpsModeImproved, false, &defOpts); err == nil {
		_ = batch.Close()
		t.Fatal("strict BatchTLELookAnglesAtInstantsWithValidity accepted out-of-coverage 2100 instant")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusUT1OutsideCoverage || statusErr.Engine == nil {
			t.Fatalf("strict BatchTLELookAnglesAtInstantsWithValidity err = %v, want StatusUT1OutsideCoverage with EngineError", err)
		}
		if statusErr.Engine.Family != EngineErrorFamilyLookAngle {
			t.Fatalf("with_validity family = %v, want EngineErrorFamilyLookAngle", statusErr.Engine.Family)
		}
		if statusErr.Engine.Operation != "sidereon_tle_batch_look_angles_at_instants_with_validity" {
			t.Fatalf("with_validity operation = %q, want %q",
				statusErr.Engine.Operation, "sidereon_tle_batch_look_angles_at_instants_with_validity")
		}
		if !strings.HasPrefix(statusErr.Detail, "sidereon_tle_batch_look_angles_at_instants_with_validity:") {
			t.Fatalf("with_validity detail = %q, want prefix %q",
				statusErr.Detail, "sidereon_tle_batch_look_angles_at_instants_with_validity:")
		}
	}
}

func TestTropoMappingFactorsCheckedAtRTKLIBEpochErrorPaths(t *testing.T) {
	degToRad := math.Pi / 180.0
	validEl := 25.0 * degToRad
	lowEl := 1.0 * degToRad
	rxGeo := Geodetic{
		LatitudeRad:  37.7749 * degToRad,
		LongitudeRad: -122.4194 * degToRad,
		HeightM:      50.0,
	}
	epoch, err := RTKLIBEpochFromCivil(2020, 6, 25, 4, 15, 12.25)
	if err != nil {
		t.Fatal(err)
	}

	assertCheckedInvalidInput := func(name string, el float64, geo Geodetic, ep RTKLIBEpoch, opts *TropoMappingOptions) {
		t.Helper()
		_, detail, err := TropoMappingFactorsCheckedAtRTKLIBEpoch(el, geo, ep, opts)
		if err == nil {
			t.Fatalf("%s: expected error, got nil (detail=%+v)", name, detail)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("%s: err = %v, want StatusInvalidArgument", name, err)
		}
		if detail.Kind != TropoMappingErrorInvalidInput {
			t.Fatalf("%s: detail.Kind = %v, want TropoMappingErrorInvalidInput", name, detail.Kind)
		}
		if math.Float64bits(detail.ElevationRad) != math.Float64bits(el) {
			t.Fatalf("%s: detail.ElevationRad = %x, want %x", name, math.Float64bits(detail.ElevationRad), math.Float64bits(el))
		}
		if !strings.HasPrefix(statusErr.Detail, "sidereon_tropo_mapping_factors_checked_at_rtklib_epoch:") {
			t.Fatalf("%s: status detail = %q, want prefix %q",
				name, statusErr.Detail, "sidereon_tropo_mapping_factors_checked_at_rtklib_epoch:")
		}
	}

	// Pre-core invalid inputs must report TropoMappingErrorInvalidInput.
	assertCheckedInvalidInput(
		"out-of-range epoch fraction",
		validEl, rxGeo, RTKLIBEpoch{WholeJ2000S: 0, FractionS: 1.5}, nil,
	)
	assertCheckedInvalidInput(
		"non-finite epoch fraction",
		validEl, rxGeo, RTKLIBEpoch{WholeJ2000S: 0, FractionS: math.NaN()}, nil,
	)
	assertCheckedInvalidInput(
		"invalid receiver latitude",
		validEl, Geodetic{LatitudeRad: 2.0, LongitudeRad: rxGeo.LongitudeRad, HeightM: rxGeo.HeightM}, epoch, nil,
	)
	assertCheckedInvalidInput(
		"unknown mapping model",
		validEl, rxGeo, epoch, &TropoMappingOptions{Model: TropoMappingModel(99)},
	)

	// Invalid VMF1 coefficients combined with low elevation must classify as
	// TropoMappingErrorInvalidInput (core validates model before elevation).
	for _, tc := range []struct {
		name string
		ah   float64
		aw   float64
	}{
		{"negative VMF1 ah at low elevation", -0.01, 0.00055},
		{"NaN VMF1 ah at low elevation", math.NaN(), 0.00055},
		{"negative VMF1 aw at low elevation", 0.00123, -0.01},
		{"NaN VMF1 aw at low elevation", 0.00123, math.NaN()},
	} {
		opts := TropoMappingOptions{Model: TropoMappingModelVMF1, VMF1Ah: tc.ah, VMF1Aw: tc.aw}
		assertCheckedInvalidInput(tc.name, lowEl, rxGeo, epoch, &opts)
	}

	// Valid VMF1 coefficients at low elevation still report TropoMappingErrorLowElevation.
	validVMF1 := TropoMappingOptions{Model: TropoMappingModelVMF1, VMF1Ah: 0.00123, VMF1Aw: 0.00055}
	_, lowDetail, lowErr := TropoMappingFactorsCheckedAtRTKLIBEpoch(lowEl, rxGeo, epoch, &validVMF1)
	if lowErr == nil {
		t.Fatal("valid VMF1 at low elevation: expected error, got nil")
	}
	var statusErr *StatusError
	if !errors.As(lowErr, &statusErr) || statusErr.Code != StatusInvalidArgument {
		t.Fatalf("valid VMF1 at low elevation: err = %v, want StatusInvalidArgument", lowErr)
	}
	if lowDetail.Kind != TropoMappingErrorLowElevation {
		t.Fatalf("valid VMF1 at low elevation: detail.Kind = %v, want TropoMappingErrorLowElevation", lowDetail.Kind)
	}
}

func TestPassSearchesRefuseTooManySteps(t *testing.T) {
	line1, line2, tle := loadISSTLEForExactPasses(t)
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 50.0}
	start := time.UnixMicro(1_530_662_400_000_000).UTC()
	end := start.Add(24 * time.Hour)
	options, err := DefaultPassFinderOptions()
	if err != nil {
		t.Fatal(err)
	}
	// A step of a microsecond divides a day into 8.64e10.
	options.StepSeconds = 1e-6
	exact, err := DefaultExactPassOptions()
	if err != nil {
		t.Fatal(err)
	}
	exact.StepSeconds = options.StepSeconds
	refuse := func(label string, err error) {
		t.Helper()
		st := requireStatusCode(t, label, err, StatusInvalidArgument)
		if !strings.Contains(st.Detail, "coarse_step_seconds") || !strings.Contains(st.Detail, "too many samples") {
			t.Fatalf("%s: %q", label, st.Detail)
		}
	}
	_, err = tle.FindPassesValues(station, start, end, &options)
	refuse("passes", err)
	_, err = tle.FindExactPassesValues(station, start, end, &options)
	refuse("exact passes", err)
	_, err = tle.FindExactPassesWithValidity(station, start, end, &exact)
	refuse("exact passes with validity", err)
	_, err = BatchTLEFindExactPasses([]TLEPair{{Line1: line1, Line2: line2}}, station, start, end, OpsModeImproved, false, &exact)
	refuse("batch of exact passes", err)

	fleet, err := NewSatelliteConstellation([]*TLE{tle})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fleet.Close() }()
	passes, err := fleet.Passes(station, start, end, &options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = passes.Close() }()
	if detail, err := passes.ErrorDetail(0); err != nil || detail.Fields.Field != "coarse_step_seconds" || detail.Fields.Reason != "too many samples" {
		t.Fatalf("constellation passes: %+v (%v)", detail, err)
	}
	exactPasses, err := fleet.ExactPasses(station, start, end, &exact)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = exactPasses.Close() }()
	if detail, err := exactPasses.ErrorDetail(0); err != nil || detail.Fields.Field != "coarse_step_seconds" || detail.Fields.Reason != "too many samples" {
		t.Fatalf("exact constellation passes: %+v (%v)", detail, err)
	}

	// With an hour between steps the interval is the cause.
	exact.StepSeconds, exact.PermissiveUT1 = 3600, true
	_, err = tle.FindExactPassesWithValidity(station, start, start.AddDate(1000, 0, 0), &exact)
	st := requireStatusCode(t, "1000 years", err, StatusInvalidArgument)
	if !strings.Contains(st.Detail, "end_time") || !strings.Contains(st.Detail, "too many samples") {
		t.Fatalf("1000 years: %q", st.Detail)
	}
}

func TestPassSearchWithFractionalStep(t *testing.T) {
	_, _, tle := loadISSTLEForExactPasses(t)
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 50.0}
	start := time.UnixMicro(1_530_662_400_000_000).UTC()
	options := PassFinderOptions{ElevationMaskDeg: 10, StepSeconds: 0.7, TimeToleranceSeconds: 0.01}
	fine, err := tle.FindPassesValues(station, start, start.Add(9*24*time.Hour), &options)
	if err != nil {
		t.Fatal(err)
	}
	options.StepSeconds = 7
	coarse, err := tle.FindPassesValues(station, start, start.Add(9*24*time.Hour), &options)
	if err != nil {
		t.Fatal(err)
	}
	if len(fine) == 0 || len(fine) != len(coarse) {
		t.Fatalf("%d passes at a step of 0.7 s, %d at 7 s", len(fine), len(coarse))
	}
	for i := range fine {
		if d := fine[i].AOS.Sub(coarse[i].AOS).Abs(); d > 50*time.Millisecond {
			t.Fatalf("pass %d: AOS differs by %v", i, d)
		}
	}
}

// Two GLONASS satellites that dip below the mask near the end of the window.
func TestDefaultPassSearchFindsPassesThatEndBeforeTheWindow(t *testing.T) {
	station := PassStation{}
	start := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	end := start.Add(6 * time.Hour)
	for name, want := range map[string]struct {
		line1, line2 string
		rise, set    float64
	}{
		"COSMOS 2476": {
			"1 37867U 11064A   26356.28522569 -.00000020  00000+0  00000+0 0  9995",
			"2 37867  65.3846  66.5322 0025384 235.2461 232.4172  2.13103686117778", 1935.8, 14312,
		},
		"COSMOS 2485": {
			"1 39155U 13019A   26357.02145418 -.00000017  00000+0  00000+0 0  9992",
			"2 39155  65.5335  67.2781 0025780 231.1007 128.7217  2.13102935106303", 0, 11701,
		},
	} {
		tle := orbitalResource[*TLE](t)(ParseTLE(want.line1, want.line2))
		check := func(search string, passes []SatellitePass) {
			t.Helper()
			if len(passes) != 1 {
				t.Errorf("%s, %s: %d passes %+v, want 1", name, search, len(passes), passes)
				return
			}
			rise, set := passes[0].AOS.Sub(start).Seconds(), passes[0].LOS.Sub(start).Seconds()
			if math.Abs(rise-want.rise) > 1 || math.Abs(set-want.set) > 1 {
				t.Errorf("%s, %s: pass from %.1f to %.1f s, want %.1f to %.1f", name, search, rise, set, want.rise, want.set)
			}
		}
		options := orbitalResult[PassFinderOptions](t)(DefaultPassFinderOptions())
		options.ElevationMaskDeg = 10
		check("default", orbitalResult[[]SatellitePass](t)(tle.FindPassesValues(station, start, end, &options)))
		exact := orbitalResource[*ExactPassList](t)(tle.FindExactPasses(station, start, end, &options))
		check("exact", orbitalResult[[]SatellitePass](t)(exact.ToUTCPasses()))
		options.StepSeconds, options.TimeToleranceSeconds = 120, 1e-3
		check("scan", orbitalResult[[]SatellitePass](t)(tle.FindPassesValues(station, start, end, &options)))
	}
}

// tleLine1WithDrag gives the first line of a low orbit with a stated drag term. A
// large one ends the orbit in days.
func tleLine1WithDrag(bstar string) string {
	body := "1 25544U 98067A   18184.80969102  .00001614  00000-0 " + bstar + " 0  999"
	sum := 0
	for _, c := range body {
		switch {
		case c >= '0' && c <= '9':
			sum += int(c - '0')
		case c == '-':
			sum++
		}
	}
	return fmt.Sprintf("%s%d", body, sum%10)
}

// TestPassSearchesReportSatelliteWithoutState checks that a satellite that came down
// before the window is an error, and that it does not stop the others of a fleet.
func TestPassSearchesReportSatelliteWithoutState(t *testing.T) {
	const line2 = "2 25544  51.6414 295.8524 0003435 262.6267 204.2868 15.54005638121106"
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 15}
	start := time.Date(2018, 9, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	pairs := []TLEPair{
		{Line1: tleLine1WithDrag(" 31745-4"), Line2: line2},
		{Line1: tleLine1WithDrag(" 99999-1"), Line2: line2},
	}
	tles := make([]*TLE, len(pairs))
	for i, pair := range pairs {
		tles[i] = orbitalResource[*TLE](t)(ParseTLEWithOpsMode(pair.Line1, pair.Line2, OpsModeImproved))
	}
	refused := func(name string, err error) {
		t.Helper()
		if status := requireStatusCode(t, name, err, StatusInvalidArgument); !strings.Contains(status.Detail, "elements") {
			t.Errorf("%s: %q", name, status.Detail)
		}
	}
	_, err := tles[1].FindPassesValues(station, start, end, nil)
	refused("passes", err)
	_, err = tles[1].FindExactPassesValues(station, start, end, nil)
	refused("exact passes", err)
	_, err = tles[1].FindExactPassesWithValidity(station, start, end, nil)
	refused("exact passes with validity", err)

	single := orbitalResult[[]ExactSatellitePass](t)(tles[0].FindExactPassesValues(station, start, end, nil))
	if len(single) == 0 {
		t.Fatal("the satellite in orbit has no pass")
	}
	checkDetail := func(name string, detail ConstellationPassErrorDetail, err error) {
		t.Helper()
		if err != nil || detail.Kind != "invalid_input" || detail.Fields.Field != "elements" ||
			detail.Fields.SGP4Code == nil || *detail.Fields.SGP4Code == 0 || len(detail.Raw) == 0 {
			t.Errorf("%s: %+v (%v)", name, detail, err)
		}
	}
	var closed *TLEBatchExactPasses
	for _, parallel := range []bool{false, true} {
		batch := orbitalResource[*TLEBatchExactPasses](t)(BatchTLEFindExactPasses(pairs, station, start, end, OpsModeImproved, parallel, nil))
		if got := orbitalResult[[]ExactSatellitePass](t)(batch.Values(0)); len(got) != len(single) || got[0] != single[0] {
			t.Errorf("batch: %d passes of the satellite in orbit, want %d", len(got), len(single))
		}
		_, err := batch.PassCount(1)
		requireStatusCode(t, "count of the refused satellite", err, StatusInvalidArgument)
		_, err = batch.Values(1)
		requireStatusCode(t, "passes of the refused satellite", err, StatusInvalidArgument)
		_, err = batch.ToUTCPasses(1)
		requireStatusCode(t, "UTC passes of the refused satellite", err, StatusInvalidArgument)
		_, err = batch.UT1Degraded(1)
		requireStatusCode(t, "UT1 of the refused satellite", err, StatusInvalidArgument)
		detail, err := batch.ErrorDetail(1)
		checkDetail("batch", detail, err)
		for _, index := range []int{-1, 0, 2} {
			if payload, err := batch.ErrorPayload(index); err == nil {
				t.Errorf("error of satellite %d: %s", index, payload)
			}
		}
		if err := batch.Close(); err != nil {
			t.Fatal(err)
		}
		closed = batch
	}
	if _, err := closed.ErrorDetail(1); !errors.Is(err, ErrClosed) {
		t.Errorf("error of a closed batch: %v", err)
	}

	// Lines that are no valid TLE fail alone as well.
	wrongSum := pairs[0]
	wrongSum.Line1 = wrongSum.Line1[:68] + string('0'+(wrongSum.Line1[68]-'0'+1)%10)
	mixed := []TLEPair{
		wrongSum, pairs[0], {Line1: "no TLE", Line2: line2}, {Line2: line2}, {Line1: pairs[0].Line1},
		{Line1: strings.Repeat("1", 129), Line2: line2}, {Line1: pairs[0].Line1, Line2: "2 25544\xff"}, {},
	}
	for _, parallel := range []bool{false, true} {
		batch := orbitalResource[*TLEBatchExactPasses](t)(BatchTLEFindExactPasses(mixed, station, start, end, OpsModeImproved, parallel, nil))
		if got := orbitalResult[[]ExactSatellitePass](t)(batch.Values(1)); len(got) != len(single) || got[0] != single[0] {
			t.Errorf("beside lines without a TLE: %d passes, want %d", len(got), len(single))
		}
		for _, index := range []int{0, 2, 3, 4, 5, 6, 7} {
			_, err := batch.Values(index)
			requireStatusCode(t, "passes of lines without a TLE", err, StatusInvalidArgument)
			detail, err := batch.ErrorDetail(index)
			if err != nil || detail.Fields.Field == "" || detail.Fields.Reason == "" || detail.Fields.SGP4Code != nil {
				t.Errorf("lines without a TLE, satellite %d: %+v (%v)", index, detail, err)
			}
		}
	}
	if _, err := BatchTLEFindExactPasses([]TLEPair{pairs[0], {Line1: "1\x00", Line2: line2}}, station, start, end, OpsModeImproved, false, nil); err == nil {
		t.Error("a line with a NUL byte was accepted")
	}

	fleet := orbitalResource[*SatelliteConstellation](t)(NewSatelliteConstellation(tles))
	passes := orbitalResource[*ConstellationPasses](t)(fleet.Passes(station, start, end, nil))
	detail, err := passes.ErrorDetail(1)
	checkDetail("constellation", detail, err)
	exact := orbitalResource[*ConstellationExactPasses](t)(fleet.ExactPasses(station, start, end, nil))
	detail, err = exact.ErrorDetail(1)
	checkDetail("exact constellation", detail, err)
}

func seasonCount(seasons *ConstellationSeasons, err error) (int, error) {
	if err != nil {
		return 0, err
	}
	defer func() { _ = seasons.Close() }()
	return seasons.Count()
}

// TestSearchWindowEnds checks that a window that ends before it starts is refused and
// that equal ends are one instant.
func TestSearchWindowEnds(t *testing.T) {
	line1, line2, tle := loadISSTLEForExactPasses(t)
	station := PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 50}
	fleet := orbitalResource[*SatelliteConstellation](t)(NewSatelliteConstellation([]*TLE{tle}))
	start := time.UnixMicro(1_530_662_400_000_000).UTC()

	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")))
	epochs := orbitalResult[[]float64](t)(sp3.Epochs())
	receiver := ECEF{X: 4500000, Y: 500000, Z: 4500000}

	orbit := orbitalResource[*EcksteinHechlerPropagator](t)(EcksteinHechlerPropagatorFromMeanElementsWithTerms(0,
		CircularElements{AKm: 26560, IRad: 0.96, RaanRad: 0.5, MeanLatitudeArgumentRad: 1.2}, ZonalHarmonicsEarth(), EcksteinHechlerTermsOrekit))
	trajectory := orbitalResource[*OrbitAttitudeTrajectory](t)(OrbitAttitudeTrajectoryFromEcksteinHechler(orbit))

	for name, search := range map[string]struct {
		run  func(seconds float64) (int, error)
		want int
	}{
		"FindPasses": {func(s float64) (int, error) {
			v, err := tle.FindPassesValues(station, start, start.Add(time.Duration(s*1e9)), nil)
			return len(v), err
		}, 0},
		"FindExactPasses": {func(s float64) (int, error) {
			v, err := tle.FindExactPassesValues(station, start, start.Add(time.Duration(s*1e9)), nil)
			return len(v), err
		}, 0},
		"BatchTLEFindExactPasses": {func(s float64) (int, error) {
			v, err := BatchTLEFindExactPasses([]TLEPair{{Line1: line1, Line2: line2}}, station, start, start.Add(time.Duration(s*1e9)), OpsModeImproved, false, nil)
			if err != nil {
				return 0, err
			}
			defer func() { _ = v.Close() }()
			return v.PassCount(0)
		}, 0},
		"BatchTLEFindExactPasses without satellites": {func(s float64) (int, error) {
			v, err := BatchTLEFindExactPasses(nil, station, start, start.Add(time.Duration(s*1e9)), OpsModeImproved, true, nil)
			if err != nil {
				return 0, err
			}
			defer func() { _ = v.Close() }()
			return v.SatelliteCount()
		}, 0},
		"ConstellationSeasonsSerial": {func(s float64) (int, error) {
			return seasonCount(ConstellationSeasonsSerial(nil, []*OrbitAttitudeTrajectory{trajectory}, 0, s, nil))
		}, 1},
		"ConstellationSeasonsParallel": {func(s float64) (int, error) {
			return seasonCount(ConstellationSeasonsParallel(nil, []*OrbitAttitudeTrajectory{trajectory}, 0, s, nil))
		}, 1},
		"ConstellationSeasonsSerial without satellites": {func(s float64) (int, error) {
			return seasonCount(ConstellationSeasonsSerial(nil, nil, 0, s, nil))
		}, 0},
		"ConstellationSeasonsParallel without satellites": {func(s float64) (int, error) {
			return seasonCount(ConstellationSeasonsParallel(nil, nil, 0, s, nil))
		}, 0},
		"SatelliteConstellation.Passes": {func(s float64) (int, error) {
			v, err := fleet.Passes(station, start, start.Add(time.Duration(s*1e9)), nil)
			if err != nil {
				return 0, err
			}
			defer func() { _ = v.Close() }()
			values, err := v.Values()
			return len(values), err
		}, 0},
		"SP3.GeometryVisibilitySeries": {func(s float64) (int, error) {
			v, err := sp3.GeometryVisibilitySeries(receiver, epochs[1], epochs[1]+s, 900, 5, nil)
			return len(v), err
		}, 1},
		"SP3.GeometryPasses": {func(s float64) (int, error) {
			v, err := sp3.GeometryPasses(receiver, epochs[1], epochs[1]+s, 900, 5, nil)
			if err == nil && len(v) == 0 {
				t.Error("no satellite is in view at one instant")
			}
			return 0, err
		}, 0},
		"FindEclipseSeasons": {func(s float64) (int, error) {
			v, err := FindEclipseSeasons(trajectory, 0, s, nil)
			if err != nil {
				return 0, err
			}
			return 0, v.Close()
		}, 0},
	} {
		if got, err := search.run(0); err != nil || got != search.want {
			t.Errorf("%s with equal ends: %d results, want %d (%v)", name, got, search.want, err)
		}
		_, err := search.run(-1)
		requireStatusCode(t, name+" with a reversed window", err, StatusInvalidArgument)
	}
}
