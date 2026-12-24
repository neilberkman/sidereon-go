//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPredictionQualitySpanGridAssessAndContinuity(t *testing.T) {
	if PredictionMaxSpanEpochs != 1_000_000 ||
		PredictionDefaultGridLatitudeBands != 36 ||
		PredictionDefaultGridLongitudes != 72 ||
		PredictionMaxGridReceivers != 1_000_000 {
		t.Fatal("unexpected prediction quality constants")
	}

	// Span constructors & epochs
	// 2020-06-25 00:30:00 .. 01:30:00 GPST, step 900 s (5 epochs inside GBM0MGXRAP 00:00..01:55)
	span, err := NewPredictionSpan(646317000.0, 646320600.0, 900.0)
	if err != nil {
		t.Fatalf("NewPredictionSpan: %v", err)
	}
	epochs, err := span.Epochs()
	if err != nil || len(epochs) != 5 {
		t.Fatalf("PredictionSpan.Epochs len=%d err=%v", len(epochs), err)
	}
	instantSpan, err := InstantPredictionSpan(646318800.0)
	if err != nil {
		t.Fatalf("InstantPredictionSpan: %v", err)
	}
	instEpochs, err := instantSpan.Epochs()
	if err != nil || len(instEpochs) != 1 || instEpochs[0] != 646318800.0 {
		t.Fatalf("InstantPredictionSpan.Epochs = %v, %v", instEpochs, err)
	}

	// Invalid span produces typed PredictionQualityError
	if _, err := NewPredictionSpan(100.0, 50.0, 10.0); err == nil {
		t.Fatal("expected error for inverted span")
	} else {
		var pqErr *PredictionQualityError
		if !errors.As(err, &pqErr) {
			t.Fatalf("expected *PredictionQualityError, got %T (%v)", err, err)
		}
	}

	// ReceiverGrid constructors
	defGrid, err := DefaultReceiverGrid()
	if err != nil {
		t.Fatalf("DefaultReceiverGrid: %v", err)
	}
	defer func() { _ = defGrid.Close() }()
	defCount, err := defGrid.ReceiverCount()
	if err != nil || defCount != PredictionDefaultGridLatitudeBands*PredictionDefaultGridLongitudes {
		t.Fatalf("DefaultReceiverGrid.ReceiverCount = %d, %v", defCount, err)
	}

	eqGrid, err := EqualAreaReceiverGrid(6, 12)
	if err != nil {
		t.Fatalf("EqualAreaReceiverGrid: %v", err)
	}
	defer func() { _ = eqGrid.Close() }()
	eqCount, err := eqGrid.ReceiverCount()
	if err != nil || eqCount != 72 {
		t.Fatalf("EqualAreaReceiverGrid.ReceiverCount = %d, %v", eqCount, err)
	}
	eqPositions, err := eqGrid.PositionsECEFM()
	if err != nil || len(eqPositions) != 72 {
		t.Fatalf("EqualAreaReceiverGrid.PositionsECEFM len=%d err=%v", len(eqPositions), err)
	}

	customGrid, err := ReceiverGridFromECEFM(eqPositions[:4])
	if err != nil {
		t.Fatalf("ReceiverGridFromECEFM: %v", err)
	}
	defer func() { _ = customGrid.Close() }()
	customPos, err := customGrid.PositionsECEFM()
	if err != nil || len(customPos) != 4 {
		t.Fatalf("customGrid.PositionsECEFM len=%d err=%v", len(customPos), err)
	}
	for i := 0; i < 4; i++ {
		for j := 0; j < 3; j++ {
			if math.Float64bits(customPos[i][j]) != math.Float64bits(eqPositions[i][j]) {
				t.Fatalf("customGrid pos[%d][%d] mismatch", i, j)
			}
		}
	}

	// Load public SP3 and broadcast NAV fixtures
	sp3Bytes, err := os.ReadFile(filepath.Join("testdata", "rtk", "GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3"))
	if err != nil {
		t.Fatalf("read SP3: %v", err)
	}
	sp3, err := LoadSP3(sp3Bytes)
	if err != nil {
		t.Fatalf("LoadSP3: %v", err)
	}
	defer func() { _ = sp3.Close() }()

	navBytes, err := os.ReadFile(filepath.Join("testdata", "nav", "ESBC00DNK_R_20201770000_01D_MN.rnx"))
	if err != nil {
		t.Fatalf("read NAV: %v", err)
	}
	bcast, err := ParseBroadcastEphemeris(navBytes)
	if err != nil {
		t.Fatalf("ParseBroadcastEphemeris: %v", err)
	}
	// The reference values are those of the record RTKLIB selects.
	if err := bcast.SetOptions(BroadcastOptions{SelectionPolicy: BroadcastSelectionRTKLIBNearestReference}); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = bcast.Close() }()

	sp3Src := EphemerisSourceFromSP3(sp3)
	bcastSrc := EphemerisSourceFromBroadcast(bcast)

	opts, err := DefaultPredictionQualityOptions()
	if err != nil {
		t.Fatalf("DefaultPredictionQualityOptions: %v", err)
	}
	opts.Grid = eqGrid

	sats := []string{"G08", "G10"}
	report, err := AssessPrediction(bcastSrc, sp3Src, sats, span, &opts)
	if err != nil {
		t.Fatalf("AssessPrediction: %v", err)
	}
	defer func() { _ = report.Close() }()

	repEpochs, err := report.Epochs()
	if err != nil || len(repEpochs) != 5 {
		t.Fatalf("report.Epochs len=%d err=%v", len(repEpochs), err)
	}
	satCount, err := report.SatelliteCount()
	if err != nil || satCount != 2 {
		t.Fatalf("report.SatelliteCount = %d, %v", satCount, err)
	}
	sum0, err := report.SatelliteSummary(0)
	if err != nil {
		t.Fatalf("report.SatelliteSummary(0): %v", err)
	}
	if sum0.Satellite != "G08" || !sum0.HasOrbitRegime || sum0.OrbitRegime != OrbitRegimeMEO ||
		!sum0.Orbit3D.Present || sum0.Coverage.Scored != 5 || !sum0.LineOfSightOrbit.Present {
		t.Fatalf("unexpected SatelliteSummary(0): %+v", sum0)
	}
	if math.Float64bits(sum0.Orbit3D.RMSM) != 0x3ff7af7755917f52 ||
		math.Float64bits(sum0.Orbit3D.MaxAbsM) != 0x3ffd0e57c7aa8a6b ||
		math.Float64bits(sum0.SISREOrbit.RMSM) != 0x3ff364d8bbebf176 ||
		math.Float64bits(sum0.LineOfSightOrbit.RangeRMSM) != 0x3ff35e5125c5f92e ||
		math.Float64bits(sum0.LineOfSightOrbit.DopplerRMSHz) != 0x3f36b89653e5975f {
		t.Fatalf("SatelliteSummary(0) bits mismatch: rms3d=0x%016x max3d=0x%016x sisre=0x%016x losRng=0x%016x losDop=0x%016x",
			math.Float64bits(sum0.Orbit3D.RMSM), math.Float64bits(sum0.Orbit3D.MaxAbsM),
			math.Float64bits(sum0.SISREOrbit.RMSM), math.Float64bits(sum0.LineOfSightOrbit.RangeRMSM),
			math.Float64bits(sum0.LineOfSightOrbit.DopplerRMSHz))
	}
	satEpochs, err := report.SatelliteEpochs(0)
	if err != nil || len(satEpochs) != 5 {
		t.Fatalf("report.SatelliteEpochs(0) len=%d err=%v", len(satEpochs), err)
	}
	if satEpochs[0].EpochIndex != 0 || satEpochs[0].TJ2000S != 646317000.0 || !satEpochs[0].LineOfSightOrbit.Present {
		t.Fatalf("unexpected SatelliteEpochs(0)[0]: %+v", satEpochs[0])
	}

	// Self-assessment (same SP3 handle on both sides exercises deduplicated locking)
	selfReport, err := AssessPrediction(sp3Src, sp3Src, []string{"G08"}, instantSpan, &opts)
	if err != nil {
		t.Fatalf("AssessPrediction(self): %v", err)
	}
	defer func() { _ = selfReport.Close() }()
	selfSum, err := selfReport.SatelliteSummary(0)
	if err != nil || !selfSum.Orbit3D.Present || selfSum.Orbit3D.MaxAbsM != 0 {
		t.Fatalf("self assessment expected zero orbit error, got %+v, err=%v", selfSum, err)
	}

	// Continuity between broadcast and SP3
	cont, err := AssessPredictionContinuity(bcastSrc, sp3Src, sats, span, &opts)
	if err != nil {
		t.Fatalf("AssessPredictionContinuity: %v", err)
	}
	defer func() { _ = cont.Close() }()
	contEpochs, err := cont.Epochs()
	if err != nil || len(contEpochs) != 5 {
		t.Fatalf("continuity.Epochs len=%d err=%v", len(contEpochs), err)
	}
	contSats, err := cont.Satellites()
	if err != nil || len(contSats) != 2 {
		t.Fatalf("continuity.Satellites len=%d err=%v", len(contSats), err)
	}
	if contSats[0].Satellite != "G08" || contSats[0].OverlapEpochs != 5 || !contSats[0].HasOrbit3DMaxM ||
		math.Float64bits(contSats[0].Orbit3DMaxM) != math.Float64bits(sum0.Orbit3D.MaxAbsM) {
		t.Fatalf("unexpected continuity[0]: %+v vs summary %+v", contSats[0], sum0)
	}

	// Closed handles return ErrClosed
	_ = customGrid.Close()
	if _, err := customGrid.ReceiverCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed ReceiverGrid.ReceiverCount = %v, want ErrClosed", err)
	}
	_ = report.Close()
	if _, err := report.SatelliteCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed PredictionQualityReport.SatelliteCount = %v, want ErrClosed", err)
	}
	_ = cont.Close()
	if _, err := cont.Satellites(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed PredictionContinuityReport.Satellites = %v, want ErrClosed", err)
	}
}
