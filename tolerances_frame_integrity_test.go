//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestFrameGeocentricNEUBasis(t *testing.T) {
	pos := [3]float64{3898736.12, 855345.45, 4958372.88}
	up, err := FrameGeocentricUp(pos)
	if err != nil {
		t.Fatalf("FrameGeocentricUp: %v", err)
	}
	east, err := FrameGeocentricEast(up)
	if err != nil {
		t.Fatalf("FrameGeocentricEast: %v", err)
	}
	north, east2, up2, err := FrameGeocentricNEUBasis(pos)
	if err != nil {
		t.Fatalf("FrameGeocentricNEUBasis: %v", err)
	}
	wantN := [3]uint64{0xbfe8590f40bc1156, 0xbfc55de514a884fb, 0x3fe410e90c6cd7ce}
	wantE := [3]uint64{0xbfcb6dfb00e49b05, 0x3fef41b191764aa5, 0x0000000000000000}
	wantU := [3]uint64{0x3fe39993762a880a, 0x3fc1333ba1817bfc, 0x3fe8ed4d5468bbfc}
	for i := 0; i < 3; i++ {
		if math.Float64bits(north[i]) != wantN[i] {
			t.Fatalf("north[%d] bits = 0x%016x, want 0x%016x", i, math.Float64bits(north[i]), wantN[i])
		}
		if math.Float64bits(east2[i]) != wantE[i] || math.Float64bits(east[i]) != wantE[i] {
			t.Fatalf("east[%d] bits = (0x%016x,0x%016x), want 0x%016x", i, math.Float64bits(east[i]), math.Float64bits(east2[i]), wantE[i])
		}
		if math.Float64bits(up2[i]) != wantU[i] || math.Float64bits(up[i]) != wantU[i] {
			t.Fatalf("up[%d] bits = (0x%016x,0x%016x), want 0x%016x", i, math.Float64bits(up[i]), math.Float64bits(up2[i]), wantU[i])
		}
	}
	// Orthonormal basis check
	dot := func(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
	if math.Abs(dot(north, north)-1) > 1e-15 || math.Abs(dot(east, east)-1) > 1e-15 || math.Abs(dot(up, up)-1) > 1e-15 {
		t.Fatalf("basis not unit length: N=%v E=%v U=%v", north, east, up)
	}
	if math.Abs(dot(north, east)) > 1e-15 || math.Abs(dot(north, up)) > 1e-15 || math.Abs(dot(east, up)) > 1e-15 {
		t.Fatalf("basis not orthogonal: N=%v E=%v U=%v", north, east, up)
	}

	// Degenerate zero position -> +Z up, +X east
	degUp, err := FrameGeocentricUp([3]float64{0, 0, 0})
	if err != nil || degUp != ([3]float64{0, 0, 1}) {
		t.Fatalf("FrameGeocentricUp(0) = %v, %v; want [0 0 1]", degUp, err)
	}
	degEast, err := FrameGeocentricEast([3]float64{0, 0, 1})
	if err != nil || degEast != ([3]float64{1, 0, 0}) {
		t.Fatalf("FrameGeocentricEast(+Z) = %v, %v; want [1 0 0]", degEast, err)
	}
}

func TestIntegrityHelpersAndErrors(t *testing.T) {
	cov := [4]float64{4.0, 1.25, 1.25, 9.0}
	e95, err := IntegrityErrorEllipse2x2(cov, 0.95)
	if err != nil {
		t.Fatalf("IntegrityErrorEllipse2x2: %v", err)
	}
	if math.Float64bits(e95.Confidence) != math.Float64bits(0.95) ||
		math.Float64bits(e95.ChiSquareScale) != 0x4017f7427b73e38e ||
		math.Float64bits(e95.SemiMajor) != 0x401dd9c1658cbb35 ||
		math.Float64bits(e95.SemiMinor) != 0x4012d8894bc655d1 ||
		math.Float64bits(e95.OrientationRad) != 0x3ff56c6e7397f5ae {
		t.Fatalf("unexpected 95%% ellipse: %+v", e95)
	}
	eUnit, err := IntegrityErrorEllipse2x2Unit(cov)
	if err != nil {
		t.Fatalf("IntegrityErrorEllipse2x2Unit: %v", err)
	}
	if math.Float64bits(eUnit.ChiSquareScale) != math.Float64bits(1.0) ||
		math.Float64bits(eUnit.SemiMajor) != 0x400863e8f5b4d257 ||
		math.Float64bits(eUnit.SemiMinor) != 0x3ffecc0b6cb54e10 ||
		math.Float64bits(eUnit.OrientationRad) != 0x3ff56c6e7397f5ae {
		t.Fatalf("unexpected unit ellipse: %+v", eUnit)
	}

	// Non-PSD covariance, invalid probability, and NaN covariance produce typed
	// IntegrityError with clean schema v1 fields (CaptureError == nil).
	if _, err := IntegrityErrorEllipse2x2Unit([4]float64{1, 5, 5, 1}); err == nil {
		t.Fatal("expected error for non-PSD covariance")
	} else {
		var iErr *IntegrityError
		if !errors.As(err, &iErr) || iErr.Kind != "not_positive_semidefinite" {
			t.Fatalf("expected *IntegrityError(not_positive_semidefinite), got %T (%v)", err, err)
		}
		if iErr.CaptureError != nil || iErr.TypedFields == nil {
			t.Fatalf("expected clean schema v1 fields on not_positive_semidefinite, got capture=%v fields=%+v", iErr.CaptureError, iErr.TypedFields)
		}
	}
	if _, err := IntegrityErrorEllipse2x2(cov, 1.5); err == nil {
		t.Fatal("expected error for invalid probability")
	} else {
		var iErr *IntegrityError
		if !errors.As(err, &iErr) || iErr.Kind != "invalid_probability" {
			t.Fatalf("expected *IntegrityError(invalid_probability), got %T (%v)", err, err)
		}
		if iErr.CaptureError != nil {
			t.Fatalf("expected CaptureError == nil on invalid_probability, got %v", iErr.CaptureError)
		}
		if reason, ok := iErr.TypedFields["reason"]; !ok || reason.Kind != EngineJSONString || reason.String == "" {
			t.Fatalf("expected non-empty reason in TypedFields, got %+v", iErr.TypedFields)
		}
	}
	if _, err := IntegrityErrorEllipse2x2Unit([4]float64{math.NaN(), 0, 0, 1}); err == nil {
		t.Fatal("expected error for NaN covariance")
	} else {
		var iErr *IntegrityError
		if !errors.As(err, &iErr) || iErr.Kind != "non_finite" {
			t.Fatalf("expected *IntegrityError(non_finite), got %T (%v)", err, err)
		}
		if iErr.CaptureError != nil || iErr.TypedFields == nil {
			t.Fatalf("expected clean schema v1 fields on non_finite, got capture=%v fields=%+v", iErr.CaptureError, iErr.TypedFields)
		}
	}

	ga := []float64{0.25, -0.5, 0.75, 0.125}
	gb := []float64{-0.1, 0.4, 0.2, -0.3}
	sigmas := []float64{1.5, 2.0, 0.8, 1.2}
	sigma, err := IntegrityMetricSigma(ga, sigmas)
	if err != nil || math.Float64bits(sigma) != 0x3ff3bf138d1255ad {
		t.Fatalf("IntegrityMetricSigma = %v (0x%016x), %v", sigma, math.Float64bits(sigma), err)
	}
	cross, err := IntegrityMetricCross(ga, gb, sigmas)
	if err != nil || math.Float64bits(cross) != 0xbfea0e5604189376 {
		t.Fatalf("IntegrityMetricCross = %v (0x%016x), %v", cross, math.Float64bits(cross), err)
	}

	if q0 := IntegrityNormalQ(0); math.Abs(q0-0.5) > 1e-15 {
		t.Fatalf("IntegrityNormalQ(0) = %.17g, want 0.5", q0)
	}
	if q196 := IntegrityNormalQ(1.96); math.Float64bits(q196) != 0x3f99990c58859312 {
		t.Fatalf("IntegrityNormalQ(1.96) = 0x%016x, want 0x3f99990c58859312", math.Float64bits(q196))
	}
	if v, ok, err := IntegrityErfcInv(0.5); err != nil || !ok || math.Float64bits(v) != 0x3fde861fbb24c00a {
		t.Fatalf("IntegrityErfcInv(0.5) = %v (0x%016x), %v, %v", v, math.Float64bits(v), ok, err)
	}
	if _, ok, err := IntegrityErfcInv(0.0); err != nil || ok {
		t.Fatalf("IntegrityErfcInv(0.0) = ok=%v, err=%v; want false, nil", ok, err)
	}
	qInv, ok, err := IntegrityNormalQInv(0.025)
	if err != nil || !ok || math.Float64bits(qInv) != 0x3fff5c0331eeff86 {
		t.Fatalf("IntegrityNormalQInv(0.025) = %.17g (0x%016x), %v, %v", qInv, math.Float64bits(qInv), ok, err)
	}
	if _, ok, err := IntegrityNormalQInv(1.0); err != nil || ok {
		t.Fatalf("IntegrityNormalQInv(1.0) = ok=%v, err=%v; want false, nil", ok, err)
	}
}

func TestEngineTolerancesMatchConstantsBitExact(t *testing.T) {
	got := EngineTolerances()
	pairs := []struct {
		name      string
		got, want float64
	}{
		{"PivotEpsilon", got.PivotEpsilon, TolerancePivotEpsilon},
		{"FrequencyMatchEpsHz", got.FrequencyMatchEpsHz, ToleranceFrequencyMatchEpsHz},
		{"FrequencyDenominatorEpsHz", got.FrequencyDenominatorEpsHz, ToleranceFrequencyDenominatorEpsHz},
		{"WholeSecondEpsS", got.WholeSecondEpsS, ToleranceWholeSecondEpsS},
		{"EccentricityZeroEps", got.EccentricityZeroEps, ToleranceEccentricityZeroEps},
		{"VectorNormZeroEps", got.VectorNormZeroEps, ToleranceVectorNormZeroEps},
		{"YawSingularityEpsRad", got.YawSingularityEpsRad, ToleranceYawSingularityEpsRad},
		{"GLONASSTimeEpsS", got.GLONASSTimeEpsS, ToleranceGLONASSTimeEpsS},
		{"DopplerGridEdgeEpsHz", got.DopplerGridEdgeEpsHz, ToleranceDopplerGridEdgeEpsHz},
		{"SBASIGPCoordEpsDeg", got.SBASIGPCoordEpsDeg, ToleranceSBASIGPCoordEpsDeg},
		{"PPPFrequencyRelEps", got.PPPFrequencyRelEps, TolerancePPPFrequencyRelEps},
		{"PPPFrequencyAbsEpsHz", got.PPPFrequencyAbsEpsHz, TolerancePPPFrequencyAbsEpsHz},
		{"LambdaReductionEps", got.LambdaReductionEps, ToleranceLambdaReductionEps},
		{"ReducedOrbitSolverTol", got.ReducedOrbitSolverTol, ToleranceReducedOrbitSolverTol},
		{"ReducedOrbitKeplerStepEpsRad", got.ReducedOrbitKeplerStepEpsRad, ToleranceReducedOrbitKeplerStepEpsRad},
	}
	for _, p := range pairs {
		if math.Float64bits(p.got) != math.Float64bits(p.want) {
			t.Fatalf("%s bits mismatch: got %.17g want %.17g", p.name, p.got, p.want)
		}
	}
}
