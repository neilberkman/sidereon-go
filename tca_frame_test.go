//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestTEMEToGCRSMatrixAndCovarianceBitExact(t *testing.T) {
	ts, err := TimeScalesFromUTC(CivilDateTime{Year: 2020, Month: 7, Day: 2, Hour: 17, Minute: 28, Second: 42.25})
	if err != nil {
		t.Fatal(err)
	}

	// Bit-exact comparison against sidereon-core teme_to_gcrs_matrix.
	rot, err := FrameTEMEToGCRSMatrix(ts)
	if err != nil {
		t.Fatal(err)
	}
	wantRot := [3][3]uint64{
		{0x3fefffe5eecc0171, 0x3f72c77cef09f678, 0x3f600d2cb1d0af2f},
		{0xbf72c77c4c71f252, 0x3fefffe9f5675993, 0xbed7e78e2e19e02a},
		{0xbf600d2faab67990, 0xbecb8cd5f17b457e, 0x3feffffbf964748e},
	}
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if gotBits := math.Float64bits(rot[r][c]); gotBits != wantRot[r][c] {
				t.Fatalf("rot[%d][%d] = 0x%016x, want 0x%016x", r, c, gotBits, wantRot[r][c])
			}
		}
	}

	// Orthogonality check: R * R^T == I to machine precision.
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			dot := rot[i][0]*rot[j][0] + rot[i][1]*rot[j][1] + rot[i][2]*rot[j][2]
			want := 0.0
			if i == j {
				want = 1.0
			}
			if math.Abs(dot-want) > 1e-14 {
				t.Fatalf("(R*R^T)[%d][%d] = %.17g, want %.17g", i, j, dot, want)
			}
		}
	}

	// Bit-exact comparison against sidereon-core teme_to_gcrs_position_covariance.
	covTEME := [3][3]float64{
		{1.25, 0.2, -0.1},
		{0.2, 4.5, 0.35},
		{-0.1, 0.35, 0.75},
	}
	covGCRS, err := TCATEMEToGCRSPositionCovariance(covTEME, JulianDate{Whole: ts.JDWhole, Fraction: ts.UT1Fraction})
	if err != nil {
		t.Fatal(err)
	}
	wantCov := [3][3]uint64{
		{0x3ff40634462895c2, 0x3fcb98164afe47a4, 0xbfb970afe4669090},
		{0x3fcb98164afe47a4, 0x4011fe0c4cffafe1, 0x3fd6674aad91d10b},
		{0xbfb970afe466908f, 0x3fd6674aad91d10a, 0x3fe803350bb15544},
	}
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if gotBits := math.Float64bits(covGCRS[r][c]); gotBits != wantCov[r][c] {
				t.Fatalf("covGCRS[%d][%d] = 0x%016x, want 0x%016x", r, c, gotBits, wantCov[r][c])
			}
		}
	}

	// Error paths: non-finite TimeScales -> StatusInvalidArgument + EngineErrorFamilyFrameTransform.
	badTS := ts
	badTS.JDTT = math.NaN()
	if _, err := FrameTEMEToGCRSMatrix(badTS); err == nil {
		t.Fatal("FrameTEMEToGCRSMatrix accepted NaN JDTT")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("bad TimeScales error = %v, want StatusInvalidArgument", err)
		}
		if statusErr.Engine == nil || statusErr.Engine.Family != EngineErrorFamilyFrameTransform {
			t.Fatalf("bad TimeScales engine error = %+v, want EngineErrorFamilyFrameTransform", statusErr.Engine)
		}
	}

	// Error paths: non-finite covariance entry and non-finite JD -> StatusInvalidArgument + EngineErrorFamilyTca.
	badCov := covTEME
	badCov[1][2] = math.Inf(1)
	if _, err := TCATEMEToGCRSPositionCovariance(badCov, JulianDate{Whole: ts.JDWhole, Fraction: ts.UT1Fraction}); err == nil {
		t.Fatal("TCATEMEToGCRSPositionCovariance accepted Inf entry")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("bad cov error = %v, want StatusInvalidArgument", err)
		}
		if statusErr.Engine == nil || statusErr.Engine.Family != EngineErrorFamilyTca {
			t.Fatalf("bad cov engine error = %+v, want EngineErrorFamilyTca", statusErr.Engine)
		}
	}
	if _, err := TCATEMEToGCRSPositionCovariance(covTEME, JulianDate{Whole: math.NaN(), Fraction: 0}); err == nil {
		t.Fatal("TCATEMEToGCRSPositionCovariance accepted NaN JD")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("bad JD error = %v, want StatusInvalidArgument", err)
		}
		if statusErr.Engine == nil || statusErr.Engine.Family != EngineErrorFamilyTca {
			t.Fatalf("bad JD engine error = %+v, want EngineErrorFamilyTca", statusErr.Engine)
		}
	}
}
