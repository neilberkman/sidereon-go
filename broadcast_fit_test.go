//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestBroadcastFitConstantsAndMessageMetadata(t *testing.T) {
	if math.Float64bits(GPSCNAVARefM) != math.Float64bits(26559710.0) {
		t.Fatalf("GPSCNAVARefM = %v", GPSCNAVARefM)
	}
	if math.Float64bits(GPSCNAVOmegaDotRefSemicirclesPerS) != math.Float64bits(-2.6e-9) {
		t.Fatalf("GPSCNAVOmegaDotRefSemicirclesPerS = %v", GPSCNAVOmegaDotRefSemicirclesPerS)
	}

	lnavInterval, err := BroadcastFitMessageGPSLNAV.NominalFitIntervalS()
	if err != nil || lnavInterval != 14400.0 {
		t.Fatalf("GPSLNAV NominalFitIntervalS = %v, %v; want 14400", lnavInterval, err)
	}
	lnavStep, err := BroadcastFitMessageGPSLNAV.ReferenceTimeStepS()
	if err != nil || lnavStep != 16.0 {
		t.Fatalf("GPSLNAV ReferenceTimeStepS = %v, %v; want 16", lnavStep, err)
	}
	lnavNavMsg, err := BroadcastFitMessageGPSLNAV.NavMessage()
	if err != nil {
		t.Fatalf("GPSLNAV NavMessage: %v", err)
	}

	cnavInterval, err := BroadcastFitMessageGPSCNAV.NominalFitIntervalS()
	if err != nil || cnavInterval <= 0 {
		t.Fatalf("GPSCNAV NominalFitIntervalS = %v, %v", cnavInterval, err)
	}
	cnavStep, err := BroadcastFitMessageGPSCNAV.ReferenceTimeStepS()
	if err != nil || cnavStep != 300.0 {
		t.Fatalf("GPSCNAV ReferenceTimeStepS = %v, %v; want 300", cnavStep, err)
	}
	cnavNavMsg, err := BroadcastFitMessageGPSCNAV.NavMessage()
	if err != nil || cnavNavMsg == lnavNavMsg {
		t.Fatalf("GPSCNAV NavMessage = %d (LNAV=%d), %v", cnavNavMsg, lnavNavMsg, err)
	}

	defOpts, err := DefaultBroadcastFitOptions()
	if err != nil {
		t.Fatalf("DefaultBroadcastFitOptions: %v", err)
	}
	if defOpts.Message != BroadcastFitMessageGPSLNAV || defOpts.FitIntervalS != 14400.0 {
		t.Fatalf("DefaultBroadcastFitOptions = %+v", defOpts)
	}
	cnavOpts, err := BroadcastFitOptionsForMessage(BroadcastFitMessageGPSCNAV)
	if err != nil {
		t.Fatalf("BroadcastFitOptionsForMessage(CNAV): %v", err)
	}
	if cnavOpts.Message != BroadcastFitMessageGPSCNAV || cnavOpts.FitIntervalS != cnavInterval {
		t.Fatalf("BroadcastFitOptionsForMessage(CNAV) = %+v", cnavOpts)
	}
}

func TestBroadcastFitLNAVAndCNAVQuantizeAccuracyAndPartialErrors(t *testing.T) {
	// Load public SP3 (2020-06-25 00:00..01:55, 24 epochs at 5 min) and full-day broadcast NAV.
	sp3Bytes, err := os.ReadFile(filepath.Join("testdata", "rtk", "GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3"))
	if err != nil {
		t.Fatalf("read SP3: %v", err)
	}
	sp3, err := LoadSP3(sp3Bytes)
	if err != nil {
		t.Fatalf("LoadSP3: %v", err)
	}
	defer func() { _ = sp3.Close() }()

	sp3Src := EphemerisSourceFromSP3(sp3)
	// 2020-06-25 01:00:00 GPST = GPS week 2111, tow 349200 s (multiple of both 16 and 300)
	toeSP3 := GNSSWeekTow{System: GPST, Week: 2111, TOWSeconds: 349200.0}

	wantBits := map[BroadcastFitMessage]struct {
		cost, sqrtA, af0, posRMS, ureRMS uint64
	}{
		BroadcastFitMessageGPSLNAV: {
			cost:   0x3f3e47b60e054788,
			sqrtA:  0x40b421b0adc00000,
			af0:    0xbf044b6000000000,
			posRMS: 0x3f97928c5d7c104a,
			ureRMS: 0x3fc4154b365b5c59,
		},
		BroadcastFitMessageGPSCNAV: {
			cost:   0x3ec08f9d8c656800,
			sqrtA:  0x40b421b09de9358e,
			af0:    0xbf044b5f00000000,
			posRMS: 0x3f8fd1a405d2af1a,
			ureRMS: 0x3fc3bb3b9bbfe4bf,
		},
	}

	for _, msg := range []BroadcastFitMessage{BroadcastFitMessageGPSLNAV, BroadcastFitMessageGPSCNAV} {
		opts, err := BroadcastFitOptionsForMessage(msg)
		if err != nil {
			t.Fatalf("BroadcastFitOptionsForMessage(%d): %v", msg, err)
		}
		// Fit inside the 2-hour SP3 arc (00:15..01:45 = 5400 s centered at 01:00)
		opts.FitIntervalS = 5400.0
		opts.SampleStepS = 300.0

		fit, err := FitBroadcastEphemeris(sp3Src, "G08", toeSP3, &opts)
		if err != nil {
			t.Fatalf("FitBroadcastEphemeris(msg=%d): %v", msg, err)
		}
		if fit.SampleCount != 19 || fit.Status < 1 || fit.Status > 4 {
			t.Fatalf("unexpected fit diagnostics (msg=%d): samples=%d status=%d nfev=%d", msg, fit.SampleCount, fit.Status, fit.NFEV)
		}
		wb := wantBits[msg]
		if math.Float64bits(fit.Cost) != wb.cost ||
			math.Float64bits(fit.Quantized.Record.Elements.SqrtA) != wb.sqrtA ||
			math.Float64bits(fit.Quantized.Record.Clock.AF0) != wb.af0 ||
			math.Float64bits(fit.Quantized.Accuracy.PositionRMSM) != wb.posRMS ||
			math.Float64bits(fit.Quantized.Accuracy.URERMSM) != wb.ureRMS {
			t.Fatalf("fit bits mismatch (msg=%d): cost=0x%016x sqrtA=0x%016x af0=0x%016x posRMS=0x%016x ureRMS=0x%016x",
				msg, math.Float64bits(fit.Cost), math.Float64bits(fit.Quantized.Record.Elements.SqrtA),
				math.Float64bits(fit.Quantized.Record.Clock.AF0), math.Float64bits(fit.Quantized.Accuracy.PositionRMSM),
				math.Float64bits(fit.Quantized.Accuracy.URERMSM))
		}

		// Quantizing float record must match fit.Quantized.Record bit-for-bit.
		qRec, err := QuantizeBroadcastRecord(fit.FloatSolution.Record)
		if err != nil {
			t.Fatalf("QuantizeBroadcastRecord(msg=%d): %v", msg, err)
		}
		if math.Float64bits(qRec.Elements.SqrtA) != math.Float64bits(fit.Quantized.Record.Elements.SqrtA) ||
			math.Float64bits(qRec.Clock.AF0) != math.Float64bits(fit.Quantized.Record.Clock.AF0) ||
			math.Float64bits(qRec.Elements.M0) != math.Float64bits(fit.Quantized.Record.Elements.M0) {
			t.Fatalf("QuantizeBroadcastRecord mismatch (msg=%d)", msg)
		}

		// Standalone accuracy evaluation must match fit.Quantized.Accuracy bit-for-bit.
		acc, err := BroadcastRecordFitAccuracy(sp3Src, qRec, &opts)
		if err != nil {
			t.Fatalf("BroadcastRecordFitAccuracy(msg=%d): %v", msg, err)
		}
		if math.Float64bits(acc.PositionRMSM) != math.Float64bits(fit.Quantized.Accuracy.PositionRMSM) ||
			math.Float64bits(acc.URERMSM) != math.Float64bits(fit.Quantized.Accuracy.URERMSM) ||
			math.Float64bits(acc.ClockRMSM) != math.Float64bits(fit.Quantized.Accuracy.ClockRMSM) {
			t.Fatalf("BroadcastRecordFitAccuracy mismatch (msg=%d): got %+v want %+v", msg, acc, fit.Quantized.Accuracy)
		}
	}

	// Default options (nil) over 4-hour broadcast ephemeris window
	navBytes, err := os.ReadFile(filepath.Join("testdata", "nav", "ESBC00DNK_R_20201770000_01D_MN.rnx"))
	if err != nil {
		t.Fatalf("read NAV: %v", err)
	}
	bcast, err := ParseBroadcastEphemeris(navBytes)
	if err != nil {
		t.Fatalf("ParseBroadcastEphemeris: %v", err)
	}
	defer func() { _ = bcast.Close() }()
	// 2020-06-25 12:00:00 GPST = GPS week 2111, tow 388800 s
	toeNav := GNSSWeekTow{System: GPST, Week: 2111, TOWSeconds: 388800.0}
	navFit, err := FitBroadcastEphemeris(EphemerisSourceFromBroadcast(bcast), "G08", toeNav, nil)
	if err != nil {
		t.Fatalf("FitBroadcastEphemeris(broadcast, nil opts): %v", err)
	}
	if navFit.SampleCount == 0 || navFit.Status < 1 {
		t.Fatalf("unexpected default broadcast fit: %+v", navFit)
	}

	// Non-GPS satellite produces typed BroadcastFitError
	if _, err := FitBroadcastEphemeris(sp3Src, "E01", toeSP3, nil); err == nil {
		t.Fatal("expected error for non-GPS satellite")
	} else {
		var bfErr *BroadcastFitError
		if !errors.As(err, &bfErr) || bfErr.Kind != "not_gps" {
			t.Fatalf("expected *BroadcastFitError(not_gps), got %T (%v)", err, err)
		}
	}

	// Non-convergence (MaxNFEV = 1) returns partial BroadcastFit + BroadcastFitError(did_not_converge)
	shortOpts, err := DefaultBroadcastFitOptions()
	if err != nil {
		t.Fatalf("DefaultBroadcastFitOptions: %v", err)
	}
	shortOpts.FitIntervalS = 5400.0
	shortOpts.SampleStepS = 300.0
	shortOpts.MaxNFEV = 1
	partialFit, err := FitBroadcastEphemeris(sp3Src, "G08", toeSP3, &shortOpts)
	if err == nil {
		t.Fatal("expected non-convergence error with MaxNFEV=1")
	}
	var bfErr *BroadcastFitError
	if !errors.As(err, &bfErr) || bfErr.Kind != "did_not_converge" {
		t.Fatalf("expected *BroadcastFitError(did_not_converge), got %T (%v)", err, err)
	}
	if partialFit.SampleCount != 19 || partialFit.NFEV == 0 {
		t.Fatalf("expected populated partial fit on did_not_converge, got %+v", partialFit)
	}

	// Quantize error on non-GPS record produces BroadcastQuantizeError
	badRec := navFit.FloatSolution.Record
	badRec.SatelliteID = "E01"
	if _, err := QuantizeBroadcastRecord(badRec); err == nil {
		t.Fatal("expected quantize error for E01")
	} else {
		var bqErr *BroadcastQuantizeError
		if !errors.As(err, &bqErr) {
			t.Fatalf("expected *BroadcastQuantizeError, got %T (%v)", err, err)
		}
	}
}
