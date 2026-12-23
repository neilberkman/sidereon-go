//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestLambdaAndRelposV2Fixture(t *testing.T) {
	if RTKLIBMaxSat != 221 {
		t.Fatalf("RTKLIBMaxSat = %d, want 221", RTKLIBMaxSat)
	}
	if MaxLambdaSearchIterations != 10_000_000 {
		t.Fatalf("MaxLambdaSearchIterations = %d, want 10000000", MaxLambdaSearchIterations)
	}

	// Verify BeiDou PRNs 47..63 map cleanly to satellites 205..221.
	for prn := uint16(47); prn <= 63; prn++ {
		wantSat := uint64(205 + (prn - 47))
		sat, err := RTKLIBSatelliteNumber(GNSSSystemBeiDou, prn)
		if err != nil || sat != wantSat {
			t.Fatalf("RTKLIBSatelliteNumber(BeiDou, %d) = (%d, %v), want %d", prn, sat, err, wantSat)
		}
		sys, gotPRN, err := RTKLIBSatelliteSystem(sat)
		if err != nil || sys != GNSSSystemBeiDou || gotPRN != prn {
			t.Fatalf("RTKLIBSatelliteSystem(%d) = (%v, %d, %v), want (BeiDou, %d)", sat, sys, gotPRN, err, prn)
		}
	}

	// DefaultLambdaSearchOptions and LambdaILSWithOptions bit-for-bit check.
	lOpts, err := DefaultLambdaSearchOptions()
	if err != nil {
		t.Fatal(err)
	}
	if lOpts.IterationLimit != 1_000_000 {
		t.Fatalf("DefaultLambdaSearchOptions().IterationLimit = %d, want 1000000", lOpts.IterationLimit)
	}

	flt := []float64{1.25, -2.4, 0.7}
	cov := []float64{
		0.25, 0.05, 0.02,
		0.05, 0.20, 0.03,
		0.02, 0.03, 0.15,
	}
	res, err := LambdaILSWithOptions(flt, cov, 3.0, &lOpts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fixed) != 3 || res.Fixed[0] != 1 || res.Fixed[1] != -2 || res.Fixed[2] != 1 ||
		math.Float64bits(res.Ratio) != 0x3ff9dafc8f77b715 ||
		math.Float64bits(res.BestScore) != 0x3ffc6dfd9e5cdfd9 ||
		res.CandidatesEvaluated != 2 {
		t.Fatalf("LambdaILSWithOptions mismatch: %+v", res)
	}
	// nil options matches DefaultLambdaSearchOptions bit-for-bit.
	resNil, err := LambdaILSWithOptions(flt, cov, 3.0, nil)
	if err != nil || math.Float64bits(resNil.Ratio) != math.Float64bits(res.Ratio) {
		t.Fatalf("LambdaILSWithOptions(nil) mismatch: %+v %v", resNil, err)
	}

	// An IterationLimit left out has the default; one above MaxLambdaSearchIterations is refused.
	resUnset, err := LambdaILSWithOptions(flt, cov, 3.0, &LambdaSearchOptions{})
	if err != nil || math.Float64bits(resUnset.Ratio) != math.Float64bits(res.Ratio) {
		t.Fatalf("LambdaILSWithOptions(LambdaSearchOptions{}) mismatch: %+v %v", resUnset, err)
	}
	for _, limit := range []uint64{MaxLambdaSearchIterations + 1} {
		_, err := LambdaILSWithOptions(flt, cov, 3.0, &LambdaSearchOptions{IterationLimit: limit})
		if err == nil {
			t.Fatalf("expected error for IterationLimit=%d", limit)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("IterationLimit=%d err = %v, want StatusInvalidArgument", limit, err)
		}
	}

	// Exhausting IterationLimit=1 reports EngineErrorFamilyIls / iteration_limit_exceeded.
	_, err = LambdaILSWithOptions(flt, cov, 3.0, &LambdaSearchOptions{IterationLimit: 1})
	if err == nil {
		t.Fatal("expected iteration_limit_exceeded error for IterationLimit=1")
	}
	var statusErr *StatusError
	if !errors.As(err, &statusErr) || statusErr.Engine == nil ||
		statusErr.Engine.Family != EngineErrorFamilyIls ||
		statusErr.Engine.Kind != "iteration_limit_exceeded" {
		t.Fatalf("unexpected LAMBDA limit error: %v", err)
	}

	// DefaultRelposOptionsV2 and NewRTKLIBRelposV2 (HydrostaticTroposphere true vs false).
	rOpts, err := DefaultRelposOptionsV2()
	if err != nil {
		t.Fatal(err)
	}
	if !rOpts.HydrostaticTroposphere {
		t.Fatal("DefaultRelposOptionsV2().HydrostaticTroposphere must default to true")
	}

	rOpts.Base.Dynamics = false
	rOpts.Base.Frequencies = 1
	rOpts.Base.Systems = 1 << GNSSSystemGPS
	rOpts.Base.AmbiguityMode = RelposAmbiguityOff
	rOpts.Base.GLONASSAmbiguityMode = RelposGLONASSOff
	rOpts.Base.BaseECEFM = [3]float64{6378137, 0, 0}

	// Invalid RelposOptionsV2 are refused cleanly.
	badFreq := rOpts
	badFreq.Base.Frequencies = 99
	if _, err := NewRTKLIBRelposV2(badFreq); err == nil {
		t.Fatal("expected error for RelposOptionsV2 Frequencies=99")
	} else {
		var sErr *StatusError
		if !errors.As(err, &sErr) || sErr.Code != StatusInvalidArgument {
			t.Fatalf("Frequencies=99 err = %v, want StatusInvalidArgument", err)
		}
	}
	badMode := rOpts
	badMode.Base.Mode = RelposMode(99)
	if _, err := NewRTKLIBRelposV2(badMode); err == nil {
		t.Fatal("expected error for RelposOptionsV2 invalid Mode")
	} else {
		var sErr *StatusError
		if !errors.As(err, &sErr) || sErr.Code != StatusInvalidArgument {
			t.Fatalf("invalid Mode err = %v, want StatusInvalidArgument", err)
		}
	}

	fHydroOn, err := NewRTKLIBRelposV2(rOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fHydroOn.Close() })

	rOptsOff := rOpts
	rOptsOff.HydrostaticTroposphere = false
	fHydroOff, err := NewRTKLIBRelposV2(rOptsOff)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fHydroOff.Close() })

	// Displaced rover (~5 km altitude difference) highlights the hydrostatic troposphere switch.
	roverPos := [3]float64{6383137, 0, 0}
	basePos := rOpts.Base.BaseECEFM
	epoch := RTKLIBEpoch{WholeJ2000S: 646272000, FractionS: 0.25}
	fix := NewRelposRoverFix(true, epoch, roverPos)
	satPositions := [][3]float64{
		{26000000, 1500000, 500000},
		{19000000, 16000000, -6000000},
		{17000000, -12000000, 17000000},
		{16000000, -16000000, -14000000},
		{18000000, 9000000, 17000000},
	}
	const cMS = 299792458.0
	const fL1Hz = 1575420000.0
	lambdaL1 := cMS / fL1Hz
	geomRange := func(a, b [3]float64) float64 {
		dx, dy, dz := b[0]-a[0], b[1]-a[1], b[2]-a[2]
		return math.Sqrt(dx*dx + dy*dy + dz*dz)
	}
	var obs []RelposObservation
	for _, receiver := range []RelposReceiver{RelposRover, RelposBase} {
		rxPos := basePos
		if receiver == RelposRover {
			rxPos = roverPos
		}
		for i, pos := range satPositions {
			row := NewRelposObservation(GNSSSystemGPS, uint16(i+1), receiver, epoch)
			row.SatellitePositionM = pos
			row.SatelliteHealth = 0
			row.Codes[0] = 1
			row.FrequencyHz[0] = fL1Hz
			dist := geomRange(rxPos, pos)
			row.PseudorangeM[0] = dist
			row.CarrierPhaseCycles[0] = dist / lambdaL1
			if receiver == RelposRover {
				angle, err := AzimuthElevationRTKLIB(roverPos, pos)
				if err != nil {
					t.Fatal(err)
				}
				fix.AzimuthElevationRad = append(fix.AzimuthElevationRad, angle)
				row.PseudorangeM[0] += 0.25
				row.CarrierPhaseCycles[0] += 0.25 / lambdaL1
			}
			obs = append(obs, row)
		}
	}
	input := NewRelposEpoch(obs, fix)
	if ok, err := fHydroOn.Update(input); err != nil || !ok {
		t.Fatalf("fHydroOn.Update = (%v, %v)", ok, err)
	}
	if ok, err := fHydroOff.Update(input); err != nil || !ok {
		t.Fatalf("fHydroOff.Update = (%v, %v)", ok, err)
	}
	solOn, err := fHydroOn.Solution()
	if err != nil {
		t.Fatal(err)
	}
	solOff, err := fHydroOff.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantOn := [3]uint64{0x41585988cf81ecac, 0x0000000000000000, 0x0000000000000000}
	wantOff := [3]uint64{0x415859883f45903b, 0x0000000000000000, 0x0000000000000000}
	for i := 0; i < 3; i++ {
		if bits := math.Float64bits(solOn.PositionECEFM[i]); bits != wantOn[i] {
			t.Fatalf("RelposV2(hydro=true) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantOn[i])
		}
		if bits := math.Float64bits(solOff.PositionECEFM[i]); bits != wantOff[i] {
			t.Fatalf("RelposV2(hydro=false) pos[%d] = 0x%016x, want 0x%016x", i, bits, wantOff[i])
		}
	}

	// Verify V2 with HydrostaticTroposphere=true matches V1 NewRTKLIBRelpos bit-for-bit.
	fV1, err := NewRTKLIBRelpos(rOpts.Base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fV1.Close() })
	if ok, err := fV1.Update(input); err != nil || !ok {
		t.Fatalf("fV1.Update = (%v, %v)", ok, err)
	}
	solV1, err := fV1.Solution()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(solOn.PositionECEFM[i]) != math.Float64bits(solV1.PositionECEFM[i]) {
			t.Fatalf("RelposV2(hydro=true) pos[%d] = 0x%016x, want V1 0x%016x", i, math.Float64bits(solOn.PositionECEFM[i]), math.Float64bits(solV1.PositionECEFM[i]))
		}
	}
}
