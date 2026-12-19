//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"math"
	"testing"
)

func TestHASHelpersCodecAndSSRIngestion(t *testing.T) {
	// Sentinel constants
	if HASOrbitRadialInvalid != -4096 ||
		HASOrbitAlongCrossInvalid != -2048 ||
		HASClockInvalid != -4096 ||
		HASClockDoNotUse != 4095 ||
		HASCodeBiasInvalid != -1024 ||
		HASPhaseBiasInvalid != -1024 {
		t.Fatal("unexpected HAS sentinel constants")
	}

	// DCM multipliers (0..=3)
	wantDCM := []float64{1.0, 2.0, 3.0, 4.0}
	for i, w := range wantDCM {
		if got := HASDCMMultiplier(uint8(i)); math.Float64bits(got) != math.Float64bits(w) {
			t.Fatalf("HASDCMMultiplier(%d) = %v, want %v", i, got, w)
		}
	}

	// Validity intervals
	vi0, ok0, err := HASValidityIntervalS(0)
	if err != nil || !ok0 || vi0 != 5.0 {
		t.Fatalf("HASValidityIntervalS(0) = %v, %v, %v; want 5, true, nil", vi0, ok0, err)
	}
	if _, ok16, err := HASValidityIntervalS(16); err != nil || ok16 {
		t.Fatalf("HASValidityIntervalS(16) = ok=%v err=%v; want false, nil", ok16, err)
	}

	// Reference J2000 resolution
	gst := GNSSWeekTow{System: GST, Week: 1200, TOWSeconds: 3650.0}
	refJ2000, err := HASMT1ReferenceJ2000S(gst, 40)
	if err != nil || math.Float64bits(refJ2000) != 0x4196a65de0000000 {
		t.Fatalf("HASMT1ReferenceJ2000S = %v (0x%016x), %v; want 0x4196a65de0000000", refJ2000, math.Float64bits(refJ2000), err)
	}

	// Build inline-mask HAS MT1 message
	hdr := HASMT1Header{
		TOHS:         40,
		Mask:         true,
		Orbit:        true,
		ClockFullSet: true,
		CodeBias:     true,
		PhaseBias:    true,
		MaskID:       3,
		IODSetID:     7,
	}
	msg, err := NewHASMT1Message(hdr)
	if err != nil {
		t.Fatalf("NewHASMT1Message: %v", err)
	}
	defer func() { _ = msg.Close() }()

	if err := msg.SetMaskReserved(0); err != nil {
		t.Fatalf("SetMaskReserved: %v", err)
	}
	if err := msg.AddGNSSMask(GNSSSystemGalileo, []uint8{1}, []uint8{0}, true, []bool{true}, 0); err != nil {
		t.Fatalf("AddGNSSMask: %v", err)
	}
	if err := msg.SetOrbit(4, []HASOrbitCorrection{{
		Satellite: "E01", NavMessage: 0, IODE: 12,
		HasRadialM: true, RadialM: 0.25,
		HasAlongM: true, AlongM: -0.16,
		HasCrossM: true, CrossM: 0.08,
	}}); err != nil {
		t.Fatalf("SetOrbit: %v", err)
	}
	if err := msg.SetClockBlock(false, 1,
		[]HASClockSystem{{System: GNSSSystemGalileo, MultiplierIndex: 0}},
		[]HASClockCorrection{{Satellite: "E01", NavMessage: 0, HasCorrectionM: true, CorrectionM: 0.125}},
	); err != nil {
		t.Fatalf("SetClockBlock: %v", err)
	}
	if err := msg.SetCodeBias(5, []HASCodeBias{{Satellite: "E01", SignalID: 0, HasBiasM: true, BiasM: 0.40}}); err != nil {
		t.Fatalf("SetCodeBias: %v", err)
	}
	phaseRec := HASPhaseBias{
		Satellite: "E01", SignalID: 0, HasBiasCycles: true, BiasCycles: 0.50, DiscontinuityIndicator: 2,
	}
	if err := msg.SetPhaseBias(5, []HASPhaseBias{phaseRec}); err != nil {
		t.Fatalf("SetPhaseBias: %v", err)
	}

	// Phase bias conversion & bias_m match each other bit-for-bit
	conv, err := phaseRec.Conversion()
	if err != nil || conv.Kind != HASPhaseBiasConversionAvailable ||
		math.Float64bits(conv.BiasM) != 0x3fb85b8b06a70079 ||
		math.Float64bits(conv.FrequencyHz) != 0x41d779c018000000 {
		t.Fatalf("HASPhaseBias.Conversion = %+v (bias=0x%016x freq=0x%016x), %v",
			conv, math.Float64bits(conv.BiasM), math.Float64bits(conv.FrequencyHz), err)
	}
	biasM, hasBiasM, err := phaseRec.BiasM()
	if err != nil || !hasBiasM || math.Float64bits(biasM) != math.Float64bits(conv.BiasM) {
		t.Fatalf("HASPhaseBias.BiasM = %v, %v, %v; want %v", biasM, hasBiasM, err, conv.BiasM)
	}

	// Encode and decode statelessly + with context
	encoded, err := msg.Encode()
	if err != nil || len(encoded) == 0 {
		t.Fatalf("Encode len=%d err=%v", len(encoded), err)
	}
	stateless, err := DecodeHASMT1Message(encoded)
	if err != nil {
		t.Fatalf("DecodeHASMT1Message: %v", err)
	}
	defer func() { _ = stateless.Close() }()

	decoded, ctx, err := DecodeHASMT1MessageWithContext(encoded, nil)
	if err != nil || ctx == nil {
		t.Fatalf("DecodeHASMT1MessageWithContext: ctx=%v err=%v", ctx, err)
	}
	defer func() { _ = decoded.Close() }()
	defer func() { _ = ctx.Close() }()

	// Context accessors
	maskID, iodSetID, err := ctx.IDs()
	if err != nil || maskID != 3 || iodSetID != 7 {
		t.Fatalf("ctx.IDs = (%d,%d), %v", maskID, iodSetID, err)
	}
	ctxRes, ctxSysCount, err := ctx.MaskSummary()
	if err != nil || ctxRes != 0 || ctxSysCount != 1 {
		t.Fatalf("ctx.MaskSummary = (%d,%d), %v", ctxRes, ctxSysCount, err)
	}
	ctxMeta, err := ctx.MaskSystemMeta(0)
	if err != nil || ctxMeta.System != GNSSSystemGalileo || ctxMeta.SatelliteCount != 1 || ctxMeta.SignalCount != 1 || !ctxMeta.HasCellMask {
		t.Fatalf("ctx.MaskSystemMeta(0) = %+v, %v", ctxMeta, err)
	}
	ctxSats, err := ctx.MaskSystemSatellites(0)
	if err != nil || len(ctxSats) != 1 || ctxSats[0] != 1 {
		t.Fatalf("ctx.MaskSystemSatellites(0) = %v, %v", ctxSats, err)
	}
	ctxSigs, err := ctx.MaskSystemSignals(0)
	if err != nil || len(ctxSigs) != 1 || ctxSigs[0] != 0 {
		t.Fatalf("ctx.MaskSystemSignals(0) = %v, %v", ctxSigs, err)
	}
	ctxCells, err := ctx.MaskSystemCellMask(0)
	if err != nil || len(ctxCells) != 1 || !ctxCells[0] {
		t.Fatalf("ctx.MaskSystemCellMask(0) = %v, %v", ctxCells, err)
	}

	// Message read accessors
	gotHdr, err := decoded.Header()
	if err != nil || gotHdr.TOHS != 40 || gotHdr.MaskID != 3 || gotHdr.IODSetID != 7 {
		t.Fatalf("decoded.Header = %+v, %v", gotHdr, err)
	}
	hasMask, maskRes, sysCount, err := decoded.MaskSummary()
	if err != nil || !hasMask || maskRes != 0 || sysCount != 1 {
		t.Fatalf("decoded.MaskSummary = (%v,%d,%d), %v", hasMask, maskRes, sysCount, err)
	}
	sysMeta, err := decoded.MaskSystemMeta(0)
	if err != nil || sysMeta != ctxMeta {
		t.Fatalf("decoded.MaskSystemMeta(0) = %+v, %v", sysMeta, err)
	}
	sats, err := decoded.MaskSystemSatellites(0)
	if err != nil || len(sats) != 1 || sats[0] != 1 {
		t.Fatalf("MaskSystemSatellites(0) = %v, %v", sats, err)
	}
	sigs, err := decoded.MaskSystemSignals(0)
	if err != nil || len(sigs) != 1 || sigs[0] != 0 {
		t.Fatalf("MaskSystemSignals(0) = %v, %v", sigs, err)
	}
	cells, err := decoded.MaskSystemCellMask(0)
	if err != nil || len(cells) != 1 || !cells[0] {
		t.Fatalf("MaskSystemCellMask(0) = %v, %v", cells, err)
	}
	hasOrb, orbVI, orbCount, err := decoded.OrbitMeta()
	if err != nil || !hasOrb || orbVI != 4 || orbCount != 1 {
		t.Fatalf("OrbitMeta = (%v,%d,%d), %v", hasOrb, orbVI, orbCount, err)
	}
	orbRecs, err := decoded.OrbitRecords()
	if err != nil || len(orbRecs) != 1 || orbRecs[0].Satellite != "E01" || orbRecs[0].IODE != 12 {
		t.Fatalf("OrbitRecords = %+v, %v", orbRecs, err)
	}
	hasClk, clkVI, clkSysCnt, clkRecCnt, err := decoded.ClockMeta(false)
	if err != nil || !hasClk || clkVI != 1 || clkSysCnt != 1 || clkRecCnt != 1 {
		t.Fatalf("ClockMeta = (%v,%d,%d,%d), %v", hasClk, clkVI, clkSysCnt, clkRecCnt, err)
	}
	clkSys, err := decoded.ClockSystems(false)
	if err != nil || len(clkSys) != 1 || clkSys[0].System != GNSSSystemGalileo {
		t.Fatalf("ClockSystems = %+v, %v", clkSys, err)
	}
	clkRecs, err := decoded.ClockRecords(false)
	if err != nil || len(clkRecs) != 1 || clkRecs[0].Satellite != "E01" {
		t.Fatalf("ClockRecords = %+v, %v", clkRecs, err)
	}
	hasCB, cbVI, cbCnt, err := decoded.CodeBiasMeta()
	if err != nil || !hasCB || cbVI != 5 || cbCnt != 1 {
		t.Fatalf("CodeBiasMeta = (%v,%d,%d), %v", hasCB, cbVI, cbCnt, err)
	}
	cbRecs, err := decoded.CodeBiasRecords()
	if err != nil || len(cbRecs) != 1 || cbRecs[0].Satellite != "E01" {
		t.Fatalf("CodeBiasRecords = %+v, %v", cbRecs, err)
	}
	hasPB, pbVI, pbCnt, err := decoded.PhaseBiasMeta()
	if err != nil || !hasPB || pbVI != 5 || pbCnt != 1 {
		t.Fatalf("PhaseBiasMeta = (%v,%d,%d), %v", hasPB, pbVI, pbCnt, err)
	}
	pbRecs, err := decoded.PhaseBiasRecords()
	if err != nil || len(pbRecs) != 1 || pbRecs[0].Satellite != "E01" {
		t.Fatalf("PhaseBiasRecords = %+v, %v", pbRecs, err)
	}
	padBits, err := decoded.PaddingBits()
	if err != nil {
		t.Fatalf("PaddingBits: %v", err)
	}
	if err := decoded.SetPaddingBits(padBits); err != nil {
		t.Fatalf("SetPaddingBits: %v", err)
	}

	// Re-encode without inline mask using prior context (exercises ClearMask + EncodeWithContext)
	if err := msg.ClearMask(); err != nil {
		t.Fatalf("ClearMask: %v", err)
	}
	encNoMask, err := msg.EncodeWithContext(ctx)
	if err != nil || len(encNoMask) == 0 || bytes.Equal(encNoMask, encoded) {
		t.Fatalf("EncodeWithContext len=%d err=%v", len(encNoMask), err)
	}
	decodedWithCtx, yieldedNil, err := DecodeHASMT1MessageWithContext(encNoMask, ctx)
	if err != nil || yieldedNil != nil {
		t.Fatalf("DecodeHASMT1MessageWithContext(no mask): yielded=%v err=%v", yieldedNil, err)
	}
	defer func() { _ = decodedWithCtx.Close() }()

	// Ingest into SSRCorrectionStore (both plain and with report)
	store1, err := NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter)
	if err != nil {
		t.Fatalf("NewSSRCorrectionStore: %v", err)
	}
	defer func() { _ = store1.Close() }()
	if err := store1.IngestHASMT1(decoded, gst); err != nil {
		t.Fatalf("IngestHASMT1: %v", err)
	}

	store2, err := NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter)
	if err != nil {
		t.Fatalf("NewSSRCorrectionStore 2: %v", err)
	}
	defer func() { _ = store2.Close() }()
	report, err := store2.IngestHASMT1WithReport(decoded, gst)
	if err != nil {
		t.Fatalf("IngestHASMT1WithReport: %v", err)
	}
	defer func() { _ = report.Close() }()
	hasRefusals, err := report.HasRefusals()
	if err != nil || hasRefusals {
		t.Fatalf("HasRefusals = %v, %v; want false, nil", hasRefusals, err)
	}
	codeRows, err := report.CodeRecords()
	if err != nil || len(codeRows) != 1 || codeRows[0].Satellite != "E01" ||
		codeRows[0].Reason != HASIngestionReasonAcceptedInitialRecord ||
		codeRows[0].ResultingStatus != HASActiveProvenanceActiveHASUsable {
		t.Fatalf("CodeRecords = %+v, %v", codeRows, err)
	}
	phaseRows, err := report.PhaseRecords()
	if err != nil || len(phaseRows) != 1 || phaseRows[0].Satellite != "E01" ||
		phaseRows[0].Reason != HASIngestionReasonAcceptedInitialRecord {
		t.Fatalf("PhaseRecords = %+v, %v", phaseRows, err)
	}

	// Error typing: truncated HAS body yields *HASError with clean schema v1 fields
	if _, err := DecodeHASMT1Message([]byte{0x00}); err == nil {
		t.Fatal("expected error for truncated HAS MT1 body")
	} else {
		var hasErr *HASError
		if !errors.As(err, &hasErr) {
			t.Fatalf("expected *HASError, got %T (%v)", err, err)
		}
		if hasErr.CaptureError != nil {
			t.Fatalf("expected HASError.CaptureError == nil, got %v", hasErr.CaptureError)
		}
		msgField, ok := hasErr.TypedFields["message"]
		if !ok || msgField.Kind != EngineJSONString || msgField.String == "" {
			t.Fatalf("expected non-empty HASError.TypedFields[message], got %+v", hasErr.TypedFields)
		}
	}

	// Closed handles return ErrClosed
	_ = report.Close()
	if _, err := report.HasRefusals(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed HASIngestionReport.HasRefusals = %v, want ErrClosed", err)
	}
	_ = ctx.Close()
	if _, _, err := ctx.IDs(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed HASMT1Context.IDs = %v, want ErrClosed", err)
	}
	if _, err := ctx.MaskSystemSatellites(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed HASMT1Context.MaskSystemSatellites = %v, want ErrClosed", err)
	}
	if _, err := ctx.MaskSystemSignals(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed HASMT1Context.MaskSystemSignals = %v, want ErrClosed", err)
	}
	if _, err := ctx.MaskSystemCellMask(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed HASMT1Context.MaskSystemCellMask = %v, want ErrClosed", err)
	}
	_ = stateless.Close()
	if _, err := stateless.Header(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed HASMT1Message.Header = %v, want ErrClosed", err)
	}
}
