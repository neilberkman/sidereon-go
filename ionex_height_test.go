//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestIONEXReceiverHeightFixture(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "ionex", "synthetic_2map_7x7.20i"))
	if err != nil {
		t.Fatal(err)
	}
	ionex, err := ParseIONEX(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ionex.Close() })

	epochs, err := ionex.MapEpochsJ2000S()
	if err != nil || len(epochs) == 0 {
		t.Fatalf("MapEpochsJ2000S = (%v, %v)", epochs, err)
	}
	ep := epochs[0]
	if ep != 646228800 {
		t.Fatalf("first IONEX map epoch = %d, want 646228800", ep)
	}

	const (
		wantH424Bits uint64 = 0x4015dbbab8488bc3
		wantH0Bits   uint64 = 0x4015d934a49b0428
	)
	h424 := 424.0
	baseReq := IONEXSlantRequest{
		LatDeg:       0.0,
		LonDeg:       0.0,
		AzimuthDeg:   0.0,
		ElevationDeg: 6.5,
		EpochJ2000S:  ep,
		FrequencyHz:  1_575_420_000.0,
	}
	withHeight := baseReq
	withHeight.ReceiverHeightM = &h424

	// 1. SlantDelays: mixed heights call v2; nil-only preserves v1 bits.
	delaysV2, err := ionex.SlantDelays([]IONEXSlantRequest{withHeight, baseReq})
	if err != nil {
		t.Fatal(err)
	}
	if len(delaysV2) != 2 || math.Float64bits(delaysV2[0]) != wantH424Bits || math.Float64bits(delaysV2[1]) != wantH0Bits {
		t.Fatalf("SlantDelays(v2) bits = [0x%016x, 0x%016x], want [0x%016x, 0x%016x]",
			math.Float64bits(delaysV2[0]), math.Float64bits(delaysV2[1]), wantH424Bits, wantH0Bits)
	}
	delaysV1, err := ionex.SlantDelays([]IONEXSlantRequest{baseReq})
	if err != nil || len(delaysV1) != 1 || math.Float64bits(delaysV1[0]) != wantH0Bits {
		t.Fatalf("SlantDelays(nil default) = (%v, %v), want 0x%016x", delaysV1, err, wantH0Bits)
	}

	// 2. SlantDelayResults: both v1 (nil heights) and v2 (explicit heights).
	policy := DefaultIONEXSlantPolicy()
	resV2, err := ionex.SlantDelayResults([]IONEXSlantRequest{withHeight, baseReq}, policy)
	if err != nil {
		t.Fatal(err)
	}
	if len(resV2.Rows) != 2 || !resV2.Rows[0].IsOK || !resV2.Rows[1].IsOK ||
		math.Float64bits(resV2.Rows[0].Evaluation.DelayM) != wantH424Bits ||
		math.Float64bits(resV2.Rows[1].Evaluation.DelayM) != wantH0Bits {
		t.Fatalf("SlantDelayResults(v2) mismatch: %+v", resV2.Rows)
	}
	resV1, err := ionex.SlantDelayResults([]IONEXSlantRequest{baseReq}, policy)
	if err != nil || len(resV1.Rows) != 1 || !resV1.Rows[0].IsOK || math.Float64bits(resV1.Rows[0].Evaluation.DelayM) != wantH0Bits {
		t.Fatalf("SlantDelayResults(v1) mismatch: %+v %v", resV1.Rows, err)
	}

	// 3 & 4. SlantDelayResultsAtInstants and SlantDelayResultsAtInstantsOwned with ReceiverHeightM.
	epClock := ClockEpoch{
		Scale:          UTC,
		Representation: RINEXClockInstantNanos,
		NanosLow:       uint64(ep) * 1_000_000_000,
	}
	instBase := IONEXInstantSlantRequest{
		LatDeg: 0.0, LonDeg: 0.0, AzimuthDeg: 0.0, ElevationDeg: 6.5,
		Epoch: epClock, FrequencyHz: 1_575_420_000.0,
	}
	instH424 := instBase
	instH424.ReceiverHeightM = &h424

	outRows := make([]IONEXInstantSlantResult, 2)
	if err := ionex.SlantDelayResultsAtInstants([]IONEXInstantSlantRequest{instH424, instBase}, outRows, policy); err != nil {
		t.Fatal(err)
	}
	if !outRows[0].IsOK || !outRows[1].IsOK ||
		math.Float64bits(outRows[0].Evaluation.DelayM) != wantH424Bits ||
		math.Float64bits(outRows[1].Evaluation.DelayM) != wantH0Bits {
		t.Fatalf("SlantDelayResultsAtInstants(v2) mismatch: %+v", outRows)
	}

	owned, err := ionex.SlantDelayResultsAtInstantsOwned([]IONEXInstantSlantRequest{instH424, instBase}, policy)
	if err != nil {
		t.Fatal(err)
	}
	if len(owned.Rows) != 2 || !owned.Rows[0].IsOK || !owned.Rows[1].IsOK ||
		math.Float64bits(owned.Rows[0].Evaluation.DelayM) != wantH424Bits ||
		math.Float64bits(owned.Rows[1].Evaluation.DelayM) != wantH0Bits {
		t.Fatalf("SlantDelayResultsAtInstantsOwned(v2) mismatch: %+v", owned.Rows)
	}

	// Non-finite receiver height is rejected cleanly.
	nanH := math.NaN()
	badReq := baseReq
	badReq.ReceiverHeightM = &nanH
	if _, err := ionex.SlantDelays([]IONEXSlantRequest{badReq}); err == nil {
		t.Fatal("expected error for NaN ReceiverHeightM in SlantDelays")
	}
	badRes, err := ionex.SlantDelayResults([]IONEXSlantRequest{badReq}, policy)
	if err != nil || len(badRes.Rows) != 1 || badRes.Rows[0].IsOK {
		t.Fatalf("expected refused row for NaN ReceiverHeightM in SlantDelayResults, got (%+v, %v)", badRes, err)
	}
}
