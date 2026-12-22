//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestDenseOptimizationFixture(t *testing.T) {
	checkTRLSInvalidArg := func(label, wantArg string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error", label)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("%s: err = %v, want *StatusError{Code: StatusInvalidArgument}", label, err)
		}
		if statusErr.Engine == nil {
			t.Fatalf("%s: statusErr.Engine is nil, want EngineErrorFamilyTrls", label)
		}
		var engineErr *EngineError
		if !errors.As(err, &engineErr) || engineErr.Family != EngineErrorFamilyTrls || engineErr.FamilyName != "trls" || engineErr.Schema != 1 || engineErr.Kind != "invalid_argument" {
			t.Fatalf("%s: engineErr = %+v, want family=trls schema=1 kind=invalid_argument", label, engineErr)
		}
		var fields struct {
			Argument string `json:"argument"`
			Reason   string `json:"reason"`
		}
		if uErr := engineErr.UnmarshalFields(&fields); uErr != nil || fields.Argument != wantArg || fields.Reason == "" {
			t.Fatalf("%s: fields = (%+v, %v), want argument=%q non-empty reason", label, fields, uErr, wantArg)
		}
		if gotArg := engineErr.TypedFields["argument"]; gotArg.Kind != EngineJSONString || gotArg.String != wantArg {
			t.Fatalf("%s: TypedFields[argument] = %+v, want %q", label, gotArg, wantArg)
		}
		if gotReason := engineErr.TypedFields["reason"]; gotReason.Kind != EngineJSONString || gotReason.String == "" {
			t.Fatalf("%s: TypedFields[reason] = %+v, want non-empty string", label, gotReason)
		}
	}
	checkInvalidArg := func(label string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error", label)
		}
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("%s: err = %v, want *StatusError{Code: StatusInvalidArgument}", label, err)
		}
	}

	// BVLS cold start, active-mask warm start, parameter warm start, and error paths.
	llsOpts, err := DefaultLinearLeastSquaresOptions()
	if err != nil {
		t.Fatal(err)
	}
	if llsOpts.Tolerance <= 0 || llsOpts.MaxIterations != 0 {
		t.Fatalf("unexpected DefaultLinearLeastSquaresOptions: %+v", llsOpts)
	}

	linProb := DenseLinearProblem{
		A:       []float64{1, 0, 0, 1, 1, 1},
		B:       []float64{4, -1, 2},
		Rows:    3,
		Columns: 2,
	}
	lb := []float64{0, 0}
	ub := []float64{2, math.Inf(1)}

	bvls, err := SolveBVLS(linProb, lb, ub, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bvls.Close() })

	sum, err := bvls.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if sum.Kind != LinearLeastSquaresKindBVLS ||
		sum.Factorizations != 1 ||
		sum.Iterations != 1 ||
		sum.Status != BVLSStatusOptimality ||
		math.Float64bits(sum.Cost) != 0x4004000000000000 ||
		math.Float64bits(sum.Optimality) != 0x0000000000000000 {
		t.Fatalf("BVLS summary mismatch: %+v", sum)
	}
	x, err := bvls.Parameters()
	if err != nil || len(x) != 2 || math.Float64bits(x[0]) != 0x4000000000000000 || math.Float64bits(x[1]) != 0x0000000000000000 {
		t.Fatalf("BVLS parameters = (%v, %v)", x, err)
	}
	res, err := bvls.Residuals()
	if err != nil || len(res) != 3 ||
		math.Float64bits(res[0]) != 0xc000000000000000 ||
		math.Float64bits(res[1]) != 0x3ff0000000000000 ||
		math.Float64bits(res[2]) != 0x0000000000000000 {
		t.Fatalf("BVLS residuals = (%v, %v)", res, err)
	}
	mask, err := bvls.ActiveMask()
	if err != nil || len(mask) != 2 || mask[0] != 1 || mask[1] != -1 {
		t.Fatalf("BVLS active mask = (%v, %v)", mask, err)
	}

	warmOpts := llsOpts
	warmOpts.StartActiveMask = []int8{1, -1}
	bvlsWarm, err := SolveBVLS(linProb, lb, ub, &warmOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bvlsWarm.Close() })
	warmX, err := bvlsWarm.Parameters()
	if err != nil || math.Float64bits(warmX[0]) != 0x4000000000000000 || math.Float64bits(warmX[1]) != 0x0000000000000000 {
		t.Fatalf("BVLS active-mask warm-start parameters = (%v, %v)", warmX, err)
	}

	paramWarmOpts := llsOpts
	paramWarmOpts.StartParameters = []float64{1.0, 0.0}
	bvlsParamWarm, err := SolveBVLS(linProb, lb, ub, &paramWarmOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bvlsParamWarm.Close() })
	pwSum, err := bvlsParamWarm.Summary()
	if err != nil || pwSum.Iterations != 2 || math.Float64bits(pwSum.Cost) != 0x4004000000000000 {
		t.Fatalf("BVLS StartParameters summary = (%+v, %v)", pwSum, err)
	}
	pwX, err := bvlsParamWarm.Parameters()
	if err != nil || math.Float64bits(pwX[0]) != 0x4000000000000000 || math.Float64bits(pwX[1]) != 0x0000000000000000 {
		t.Fatalf("BVLS StartParameters x = (%v, %v)", pwX, err)
	}

	// Supplying both warm starts, invalid tolerance, overflows (C-side), and invalid dimensions (Go-side)
	// all carry structured EngineErrorFamilyTrls invalid_argument details.
	bothOpts := llsOpts
	bothOpts.StartParameters = []float64{1, 0}
	bothOpts.StartActiveMask = []int8{0, -1}
	_, err = SolveBVLS(linProb, lb, ub, &bothOpts)
	checkTRLSInvalidArg("BVLS both warm starts", "start", err)
	negTolOpts := llsOpts
	negTolOpts.Tolerance = -1.0
	_, err = SolveBVLS(linProb, lb, ub, &negTolOpts)
	checkTRLSInvalidArg("BVLS negative tolerance", "tol", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: -1, Columns: 2}, lb, ub, nil)
	checkTRLSInvalidArg("BVLS negative rows", "b", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: 2, Columns: -1}, nil, nil, nil)
	checkTRLSInvalidArg("BVLS negative columns", "a", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: 3, Columns: 2, A: []float64{1, 2}, B: []float64{1, 2, 3}}, lb, ub, nil)
	checkTRLSInvalidArg("BVLS short A", "a", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: 3, Columns: 0, A: nil, B: []float64{1}}, nil, nil, nil)
	checkTRLSInvalidArg("BVLS zero columns mismatched B", "b", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: 0, Columns: 0}, nil, nil, &LinearLeastSquaresOptions{
		Tolerance:       llsOpts.Tolerance,
		StartParameters: []float64{},
		StartActiveMask: []int8{},
	})
	checkTRLSInvalidArg("BVLS zero columns both empty starts", "start", err)
	_, err = SolveBVLS(linProb, []float64{0}, ub, nil)
	checkTRLSInvalidArg("BVLS short lb", "lb", err)
	_, err = SolveBVLS(linProb, lb, []float64{2}, nil)
	checkTRLSInvalidArg("BVLS short ub", "ub", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: 1 << 32, Columns: 1 << 32}, nil, nil, nil)
	checkTRLSInvalidArg("BVLS overflowing Rows*Columns", "a", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: maxDenseF64SliceLen + 1, Columns: 0}, nil, nil, nil)
	checkTRLSInvalidArg("BVLS overflowing Rows", "b", err)
	_, err = SolveBVLS(DenseLinearProblem{Rows: 0, Columns: maxDenseF64SliceLen + 1}, nil, nil, nil)
	checkTRLSInvalidArg("BVLS overflowing Columns", "a", err)

	// DefaultNNLSOptions and SolveNNLS cold start + StartParameters + StartActiveMask + error paths.
	nnlsDef, err := DefaultNNLSOptions()
	if err != nil {
		t.Fatal(err)
	}
	if nnlsDef.MaxIterations != 0 || nnlsDef.StartParameters != nil || nnlsDef.StartActiveMask != nil {
		t.Fatalf("unexpected DefaultNNLSOptions: %+v", nnlsDef)
	}

	nnls, err := SolveNNLS(linProb, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nnls.Close() })
	nSum, err := nnls.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if nSum.Kind != LinearLeastSquaresKindNNLS || nSum.Factorizations != 1 || math.Float64bits(nSum.ResidualNorm) != 0x3ffbb67ae8584caa {
		t.Fatalf("NNLS summary mismatch: %+v", nSum)
	}
	nX, err := nnls.Parameters()
	if err != nil || len(nX) != 2 || math.Float64bits(nX[0]) != 0x4008000000000000 || math.Float64bits(nX[1]) != 0x0000000000000000 {
		t.Fatalf("NNLS parameters = (%v, %v)", nX, err)
	}
	nMask, err := nnls.ActiveMask()
	if err != nil || len(nMask) != 2 || nMask[0] != 0 || nMask[1] != -1 {
		t.Fatalf("NNLS active mask = (%v, %v)", nMask, err)
	}
	if _, err := nnls.Residuals(); err == nil {
		t.Fatal("expected Residuals() to fail on NNLS solution")
	}

	nnlsSP, err := SolveNNLS(linProb, &NNLSOptions{
		MaxIterations:   10,
		StartParameters: []float64{1.0, 0.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nnlsSP.Close() })
	spSum, err := nnlsSP.Summary()
	if err != nil || spSum.Factorizations != 1 || math.Float64bits(spSum.ResidualNorm) != 0x3ffbb67ae8584caa {
		t.Fatalf("NNLS StartParameters summary = (%+v, %v)", spSum, err)
	}
	spX, err := nnlsSP.Parameters()
	if err != nil || math.Float64bits(spX[0]) != 0x4008000000000000 || math.Float64bits(spX[1]) != 0x0000000000000000 {
		t.Fatalf("NNLS StartParameters x = (%v, %v)", spX, err)
	}

	nnlsAM, err := SolveNNLS(linProb, &NNLSOptions{
		MaxIterations:   10,
		StartActiveMask: []int8{-1, 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nnlsAM.Close() })
	amSum, err := nnlsAM.Summary()
	if err != nil || amSum.Factorizations != 2 || math.Float64bits(amSum.ResidualNorm) != 0x3ffbb67ae8584caa {
		t.Fatalf("NNLS StartActiveMask summary = (%+v, %v)", amSum, err)
	}
	amX, err := nnlsAM.Parameters()
	if err != nil || math.Float64bits(amX[0]) != 0x4008000000000000 || math.Float64bits(amX[1]) != 0x0000000000000000 {
		t.Fatalf("NNLS StartActiveMask x = (%v, %v)", amX, err)
	}

	// NNLS refuses upper-bound active mask (+1), dual warm starts, overflows, and invalid dimensions with structured TRLS details.
	_, err = SolveNNLS(linProb, &NNLSOptions{StartActiveMask: []int8{1, 0}})
	checkTRLSInvalidArg("NNLS upper-bound mask +1", "start", err)
	_, err = SolveNNLS(linProb, &NNLSOptions{StartParameters: []float64{1, 0}, StartActiveMask: []int8{0, -1}})
	checkTRLSInvalidArg("NNLS both warm starts", "start", err)
	_, err = SolveNNLS(linProb, &NNLSOptions{StartParameters: []float64{1}})
	checkTRLSInvalidArg("NNLS short StartParameters", "start", err)
	_, err = SolveNNLS(linProb, &NNLSOptions{StartActiveMask: []int8{0}})
	checkTRLSInvalidArg("NNLS short StartActiveMask", "start", err)
	_, err = SolveNNLS(DenseLinearProblem{Rows: 2, Columns: 0, B: []float64{1}}, nil)
	checkTRLSInvalidArg("NNLS zero columns mismatched B", "b", err)
	_, err = SolveNNLS(DenseLinearProblem{Rows: 1 << 32, Columns: 1 << 32}, nil)
	checkTRLSInvalidArg("NNLS overflowing Rows*Columns", "a", err)
	_, err = SolveNNLS(DenseLinearProblem{Rows: maxDenseF64SliceLen + 1, Columns: 0}, nil)
	checkTRLSInvalidArg("NNLS overflowing Rows", "b", err)
	_, err = SolveNNLS(DenseLinearProblem{Rows: 0, Columns: maxDenseF64SliceLen + 1}, nil)
	checkTRLSInvalidArg("NNLS overflowing Columns", "a", err)

	// Dense QP 2-variable and 3-variable (with non-zero lower, upper, and equality multipliers) bit-for-bit.
	qpOpts, err := DefaultDenseQPOptions()
	if err != nil {
		t.Fatal(err)
	}
	if qpOpts.Tolerance <= 0 || qpOpts.MaxSteps == 0 {
		t.Fatalf("unexpected DefaultDenseQPOptions: %+v", qpOpts)
	}
	qp, err := SolveDenseQP(DenseQPProblem{
		Hessian:      []float64{2, 0, 0, 2},
		Linear:       []float64{-2, -5},
		LowerBounds:  []float64{0, 0},
		UpperBounds:  []float64{math.Inf(1), math.Inf(1)},
		Variables:    2,
		Equalities:   DenseQPConstraintBlock{Matrix: []float64{1, 1}, RHS: []float64{3}, Rows: 1},
		Inequalities: DenseQPConstraintBlock{Matrix: []float64{1, -1}, RHS: []float64{0}, Rows: 1},
	}, &qpOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = qp.Close() })
	qSum, err := qp.Summary()
	if err != nil || qSum.Steps != 2 || math.Float64bits(qSum.Objective) != 0xc018000000000000 {
		t.Fatalf("DenseQP summary = (%+v, %v)", qSum, err)
	}
	qX, err := qp.Parameters()
	if err != nil || len(qX) != 2 || math.Float64bits(qX[0]) != 0x3ff8000000000000 || math.Float64bits(qX[1]) != 0x3ff8000000000000 {
		t.Fatalf("DenseQP parameters = (%v, %v)", qX, err)
	}
	eqM, err := qp.EqualityMultipliers()
	if err != nil || len(eqM) != 1 || math.Float64bits(eqM[0]) != 0xbfe0000000000000 {
		t.Fatalf("DenseQP equality multipliers = (%v, %v)", eqM, err)
	}
	ineqM, err := qp.InequalityMultipliers()
	if err != nil || len(ineqM) != 1 || math.Float64bits(ineqM[0]) != 0x3ff8000000000000 {
		t.Fatalf("DenseQP inequality multipliers = (%v, %v)", ineqM, err)
	}
	lM, err := qp.LowerMultipliers()
	if err != nil || len(lM) != 2 || lM[0] != 0 || lM[1] != 0 {
		t.Fatalf("DenseQP lower multipliers = (%v, %v)", lM, err)
	}
	uM, err := qp.UpperMultipliers()
	if err != nil || len(uM) != 2 || uM[0] != 0 || uM[1] != 0 {
		t.Fatalf("DenseQP upper multipliers = (%v, %v)", uM, err)
	}
	active, err := qp.ActiveSet()
	if err != nil || len(active) != 2 ||
		active[0] != (DenseQPConstraint{Kind: DenseQPConstraintEquality, Index: 0}) ||
		active[1] != (DenseQPConstraint{Kind: DenseQPConstraintInequality, Index: 0}) {
		t.Fatalf("DenseQP active set = (%+v, %v)", active, err)
	}

	// 3-variable DenseQP exercising Equality, UpperBound, and LowerBound active multipliers bit-for-bit.
	qp3, err := SolveDenseQP(DenseQPProblem{
		Hessian:      []float64{2, 0, 0, 0, 2, 0, 0, 0, 2},
		Linear:       []float64{-6, 4, -2},
		LowerBounds:  []float64{0, 0, 0},
		UpperBounds:  []float64{1, 5, 5},
		Variables:    3,
		Equalities:   DenseQPConstraintBlock{Matrix: []float64{1, 1, 1}, RHS: []float64{3}, Rows: 1},
		Inequalities: DenseQPConstraintBlock{Matrix: []float64{0, 0, 1}, RHS: []float64{1.5}, Rows: 1},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = qp3.Close() })
	q3Sum, err := qp3.Summary()
	if err != nil || q3Sum.Steps != 3 || math.Float64bits(q3Sum.Objective) != 0xc014000000000000 {
		t.Fatalf("DenseQP(3-var) summary = (%+v, %v)", q3Sum, err)
	}
	q3X, err := qp3.Parameters()
	if err != nil || len(q3X) != 3 ||
		math.Float64bits(q3X[0]) != 0x3ff0000000000000 ||
		math.Float64bits(q3X[1]) != 0x0000000000000000 ||
		math.Float64bits(q3X[2]) != 0x4000000000000000 {
		t.Fatalf("DenseQP(3-var) x = (%v, %v)", q3X, err)
	}
	q3Eq, err := qp3.EqualityMultipliers()
	if err != nil || len(q3Eq) != 1 || math.Float64bits(q3Eq[0]) != 0x4000000000000000 {
		t.Fatalf("DenseQP(3-var) eqM = (%v, %v)", q3Eq, err)
	}
	q3Ineq, err := qp3.InequalityMultipliers()
	if err != nil || len(q3Ineq) != 1 || math.Float64bits(q3Ineq[0]) != 0x0000000000000000 {
		t.Fatalf("DenseQP(3-var) ineqM = (%v, %v)", q3Ineq, err)
	}
	q3LB, err := qp3.LowerMultipliers()
	if err != nil || len(q3LB) != 3 ||
		math.Float64bits(q3LB[0]) != 0x0000000000000000 ||
		math.Float64bits(q3LB[1]) != 0x4000000000000000 ||
		math.Float64bits(q3LB[2]) != 0x0000000000000000 {
		t.Fatalf("DenseQP(3-var) lM = (%v, %v)", q3LB, err)
	}
	q3UB, err := qp3.UpperMultipliers()
	if err != nil || len(q3UB) != 3 ||
		math.Float64bits(q3UB[0]) != 0x4018000000000000 ||
		math.Float64bits(q3UB[1]) != 0x0000000000000000 ||
		math.Float64bits(q3UB[2]) != 0x0000000000000000 {
		t.Fatalf("DenseQP(3-var) uM = (%v, %v)", q3UB, err)
	}
	q3Active, err := qp3.ActiveSet()
	if err != nil || len(q3Active) != 3 ||
		q3Active[0] != (DenseQPConstraint{Kind: DenseQPConstraintEquality, Index: 0}) ||
		q3Active[1] != (DenseQPConstraint{Kind: DenseQPConstraintUpperBound, Index: 0}) ||
		q3Active[2] != (DenseQPConstraint{Kind: DenseQPConstraintLowerBound, Index: 1}) {
		t.Fatalf("DenseQP(3-var) active set = (%+v, %v)", q3Active, err)
	}

	// DenseQP error paths: infeasible, non_convex, invalid options, and invalid/overflowing dimensions.
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian:     []float64{2, 0, 0, 2},
		Linear:      []float64{0, 0},
		LowerBounds: []float64{2, 2},
		UpperBounds: []float64{5, 5},
		Variables:   2,
		Equalities:  DenseQPConstraintBlock{Matrix: []float64{1, 1}, RHS: []float64{1}, Rows: 1},
	}, nil)
	if err == nil {
		t.Fatal("expected infeasible QP error")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Engine == nil ||
			statusErr.Engine.Family != EngineErrorFamilyTrls || statusErr.Engine.Kind != "infeasible" {
			t.Fatalf("infeasible QP err = %v (status=%+v)", err, statusErr)
		}
	}
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian:     []float64{-2, 0, 0, -2},
		Linear:      []float64{0, 0},
		LowerBounds: []float64{0, 0},
		UpperBounds: []float64{1, 1},
		Variables:   2,
	}, nil)
	if err == nil {
		t.Fatal("expected non_convex QP error")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Engine == nil ||
			statusErr.Engine.Family != EngineErrorFamilyTrls || statusErr.Engine.Kind != "non_convex" {
			t.Fatalf("non_convex QP err = %v (status=%+v)", err, statusErr)
		}
	}
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2}, Linear: []float64{0}, LowerBounds: []float64{0}, UpperBounds: []float64{1}, Variables: 1,
	}, &DenseQPOptions{Tolerance: -1.0, MaxSteps: 10})
	checkTRLSInvalidArg("DenseQP negative tolerance", "tolerance", err)
	_, err = SolveDenseQP(DenseQPProblem{Variables: -1}, nil)
	checkTRLSInvalidArg("DenseQP negative Variables", "h", err)
	_, err = SolveDenseQP(DenseQPProblem{Variables: 0, Equalities: DenseQPConstraintBlock{Rows: -1}}, nil)
	checkTRLSInvalidArg("DenseQP negative Equalities.Rows", "eq", err)
	_, err = SolveDenseQP(DenseQPProblem{Variables: 0, Inequalities: DenseQPConstraintBlock{Rows: -1}}, nil)
	checkTRLSInvalidArg("DenseQP negative Inequalities.Rows", "ineq", err)
	_, err = SolveDenseQP(DenseQPProblem{Variables: 1 << 32}, nil)
	checkTRLSInvalidArg("DenseQP overflowing Variables*Variables (1<<32)", "h", err)
	_, err = SolveDenseQP(DenseQPProblem{Variables: 1 << 31}, nil)
	checkTRLSInvalidArg("DenseQP overflowing Variables*Variables (1<<31)", "h", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0}, Linear: []float64{0, 0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1, 1}, Variables: 2,
	}, nil)
	checkTRLSInvalidArg("DenseQP short Hessian", "h", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1, 1}, Variables: 2,
	}, nil)
	checkTRLSInvalidArg("DenseQP short Linear", "c", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, LowerBounds: []float64{0}, UpperBounds: []float64{1, 1}, Variables: 2,
	}, nil)
	checkTRLSInvalidArg("DenseQP short LowerBounds", "lb", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1}, Variables: 2,
	}, nil)
	checkTRLSInvalidArg("DenseQP short UpperBounds", "ub", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1, 1}, Variables: 2,
		Equalities: DenseQPConstraintBlock{Rows: maxDenseF64SliceLen/2 + 1},
	}, nil)
	checkTRLSInvalidArg("DenseQP overflowing Equalities matrix", "eq", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Variables:  0,
		Equalities: DenseQPConstraintBlock{Rows: maxDenseF64SliceLen + 1},
	}, nil)
	checkTRLSInvalidArg("DenseQP overflowing Equalities rows", "eq", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1, 1}, Variables: 2,
		Inequalities: DenseQPConstraintBlock{Rows: maxDenseF64SliceLen/2 + 1},
	}, nil)
	checkTRLSInvalidArg("DenseQP overflowing Inequalities matrix", "ineq", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Variables:    0,
		Inequalities: DenseQPConstraintBlock{Rows: maxDenseF64SliceLen + 1},
	}, nil)
	checkTRLSInvalidArg("DenseQP overflowing Inequalities rows", "ineq", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1, 1}, Variables: 2,
		Equalities: DenseQPConstraintBlock{Matrix: []float64{1}, RHS: []float64{1}, Rows: 1},
	}, nil)
	checkTRLSInvalidArg("DenseQP short Equalities matrix", "eq", err)
	_, err = SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, LowerBounds: []float64{0, 0}, UpperBounds: []float64{1, 1}, Variables: 2,
		Inequalities: DenseQPConstraintBlock{Matrix: []float64{1}, RHS: []float64{1}, Rows: 1},
	}, nil)
	checkTRLSInvalidArg("DenseQP short Inequalities matrix", "ineq", err)

	// TRLS SolveTRLSWithOptions & SolveTRLSDropOneWithOptions bit-for-bit check.
	trlsOpts, err := DefaultTRLSSolveOptions()
	if err != nil {
		t.Fatal(err)
	}
	if trlsOpts.Subproblem != TrustRegionSubproblemSciPy || trlsOpts.DiffStep != DiffStepDefault || trlsOpts.DiffStepScaling != FiniteDiffScalingUnscaled {
		t.Fatalf("unexpected DefaultTRLSSolveOptions: %+v", trlsOpts)
	}
	trlsProb, err := DefaultTRLSProblem(TRLSLinear)
	if err != nil {
		t.Fatal(err)
	}
	trlsProb.A = []float64{1, 0, 0, 2, 1, 1}
	trlsProb.B = []float64{0.4, 0.8, 1.5}
	trlsProb.X0 = []float64{0.1, 0.1}
	trlsProb.M = 3
	trlsProb.N = 2

	minpackOpts := &TRLSSolveOptions{
		Subproblem:      TrustRegionSubproblemMinpackLMPar,
		DiffStep:        DiffStepScalar,
		DiffStepScaling: FiniteDiffScalingFromXScale,
		DiffStepScalar:  1e-6,
	}
	tSol, err := SolveTRLSWithOptions(trlsProb, minpackOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tSol.Close() })
	tSum, err := tSol.Summary()
	if err != nil || tSum.NFEV != 4 || math.Float64bits(tSum.Cost) != 0x3fbbe02468acf132 {
		t.Fatalf("TRLS Minpack summary = (%+v, %v)", tSum, err)
	}
	tX, err := tSol.X()
	if err != nil || math.Float64bits(tX[0]) != 0x3fe6c16c16c1b21a || math.Float64bits(tX[1]) != 0x3fde93e93e940c42 {
		t.Fatalf("TRLS Minpack x = (%v, %v)", tX, err)
	}

	perParamOpts := &TRLSSolveOptions{
		Subproblem:      TrustRegionSubproblemMinpackLMPar,
		DiffStep:        DiffStepPerParameter,
		DiffStepScaling: FiniteDiffScalingUnscaled,
		DiffStepValues:  []float64{1e-6, 2e-6},
	}
	tSolP, err := SolveTRLSWithOptions(trlsProb, perParamOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tSolP.Close() })
	tXP, err := tSolP.X()
	if err != nil || math.Float64bits(tXP[0]) != 0x3fe6c16c16c16c16 || math.Float64bits(tXP[1]) != 0x3fde93e93e93e93e {
		t.Fatalf("TRLS PerParameter x = (%v, %v)", tXP, err)
	}

	// SolveTRLSDropOneWithOptions pinned bit-for-bit on every dropped row.
	dropOne, err := SolveTRLSDropOneWithOptions(trlsProb, minpackOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dropOne.Close() })
	dropCount, err := dropOne.Count()
	if err != nil || dropCount != 3 {
		t.Fatalf("TRLS drop-one count = (%d, %v), want 3", dropCount, err)
	}
	baseSum, err := dropOne.BaseSummary()
	if err != nil || math.Float64bits(baseSum.Cost) != math.Float64bits(tSum.Cost) {
		t.Fatalf("TRLS drop-one base summary = (%+v, %v), want cost 0x%016x", baseSum, err, math.Float64bits(tSum.Cost))
	}
	deltas, err := dropOne.CostDeltas()
	if err != nil || len(deltas) != 3 {
		t.Fatalf("TRLS drop-one CostDeltas = (%v, %v)", deltas, err)
	}
	wantDrops := []struct {
		cost, delta, x0, x1 uint64
	}{
		{0x3b6a760fc4000000, 0xbfbbe02468acf132, 0x3ff1999999985061, 0x3fd999999999999a},
		{0x3b575ae1d2000000, 0xbfbbe02468acf132, 0x3fd999999999999a, 0x3ff19999999a744d},
		{0x0000000000000000, 0xbfbbe02468acf132, 0x3fd999999999999a, 0x3fd999999999999a},
	}
	for i, want := range wantDrops {
		if bits := math.Float64bits(deltas[i]); bits != want.delta {
			t.Fatalf("TRLS drop[%d] delta = 0x%016x, want 0x%016x", i, bits, want.delta)
		}
		dSum, err := dropOne.Summary(i)
		if err != nil || math.Float64bits(dSum.Cost) != want.cost {
			t.Fatalf("TRLS drop[%d] cost = (0x%016x, %v), want 0x%016x", i, math.Float64bits(dSum.Cost), err, want.cost)
		}
		dX, err := dropOne.X(i)
		if err != nil || len(dX) != 2 || math.Float64bits(dX[0]) != want.x0 || math.Float64bits(dX[1]) != want.x1 {
			t.Fatalf("TRLS drop[%d] x = (0x%016x, 0x%016x, %v), want (0x%016x, 0x%016x)",
				i, math.Float64bits(dX[0]), math.Float64bits(dX[1]), err, want.x0, want.x1)
		}
	}

	// Inactive-mode DiffStep fields pass straight to C and return C's StatusInvalidArgument.
	for _, tc := range []struct {
		name string
		opts TRLSSolveOptions
	}{
		{"Default+Scalar", TRLSSolveOptions{DiffStep: DiffStepDefault, DiffStepScalar: 1e-6}},
		{"Default+NaNScalar", TRLSSolveOptions{DiffStep: DiffStepDefault, DiffStepScalar: math.NaN()}},
		{"Default+Values", TRLSSolveOptions{DiffStep: DiffStepDefault, DiffStepValues: []float64{1e-6, 1e-6}}},
		{"Scalar+Values", TRLSSolveOptions{DiffStep: DiffStepScalar, DiffStepScalar: 1e-6, DiffStepValues: []float64{1e-6, 1e-6}}},
		{"PerParam+Scalar", TRLSSolveOptions{DiffStep: DiffStepPerParameter, DiffStepScalar: 1e-6, DiffStepValues: []float64{1e-6, 1e-6}}},
		{"PerParam+NaNScalar", TRLSSolveOptions{DiffStep: DiffStepPerParameter, DiffStepScalar: math.NaN(), DiffStepValues: []float64{1e-6, 1e-6}}},
	} {
		_, err := SolveTRLSWithOptions(trlsProb, &tc.opts)
		checkInvalidArg("TRLS "+tc.name, err)
	}

	// Closed handles return ErrClosed.
	_ = bvls.Close()
	if _, err := bvls.Summary(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed BVLS Summary err = %v, want ErrClosed", err)
	}
	_ = qp.Close()
	if _, err := qp.Summary(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed DenseQP Summary err = %v, want ErrClosed", err)
	}
}

func TestDenseQPRelaxesContradictionsByRounding(t *testing.T) {
	// 0.1 + 0.2 is not 0.3 for the exact values of the three doubles.
	problem := func(sum float64) DenseQPProblem {
		unbounded := []float64{math.Inf(1), math.Inf(1)}
		return DenseQPProblem{
			Hessian: []float64{2, 0, 0, 2}, Linear: []float64{0, 0}, Variables: 2,
			LowerBounds: []float64{math.Inf(-1), math.Inf(-1)}, UpperBounds: unbounded,
			Equalities: DenseQPConstraintBlock{Matrix: []float64{1, 0, 0, 1, 1, 1}, RHS: []float64{0.1, 0.2, sum}, Rows: 3},
		}
	}
	options, err := DefaultDenseQPOptions()
	if err != nil {
		t.Fatal(err)
	}
	relaxed, err := SolveDenseQP(problem(0.3), &options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = relaxed.Close() }()
	summary, err := relaxed.Summary()
	if err != nil || math.Abs(summary.Objective-0.05) > 1e-13 {
		t.Fatalf("relaxed: %+v (%v)", summary, err)
	}
	if status, err := relaxed.Status(); err != nil || status != DenseQPStatusRelaxed {
		t.Fatalf("relaxed: status %v (%v)", status, err)
	}
	x, err := relaxed.Parameters()
	if err != nil || len(x) != 2 || math.Abs(x[0]-0.1) > 1e-13 || math.Abs(x[1]-0.2) > 1e-13 {
		t.Fatalf("relaxed solution: %v (%v)", x, err)
	}

	infeasible := func(label string, sum, tolerance float64) {
		t.Helper()
		strict := options
		strict.Tolerance = tolerance
		_, err := SolveDenseQP(problem(sum), &strict)
		var status *StatusError
		if !errors.As(err, &status) || status.Engine == nil || status.Engine.Kind != "infeasible" {
			t.Fatalf("%s: %v", label, err)
		}
	}
	infeasible("tolerance 0", 0.3, 0)
	infeasible("a contradiction above the tolerance", 0.31, options.Tolerance)

	feasible := problem(0.3)
	feasible.Equalities = DenseQPConstraintBlock{Matrix: []float64{1, 1}, RHS: []float64{0.3}, Rows: 1}
	optimal, err := SolveDenseQP(feasible, &options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = optimal.Close() }()
	if status, err := optimal.Status(); err != nil || status != DenseQPStatusOptimal {
		t.Fatalf("feasible: status %v (%v)", status, err)
	}
	if err := optimal.Close(); err != nil {
		t.Fatal(err)
	}
	if status, err := optimal.Status(); !errors.Is(err, ErrClosed) || status != DenseQPStatusNone {
		t.Fatalf("closed: status %v (%v)", status, err)
	}

	// Rounding leaves 1000.1 + 2000.2 - 3000.3 at 1.1e-13, which contradicts the
	// bounds of the fixed variables.
	fixed := []float64{1000.1, 2000.2, 3000.3}
	bounds, err := SolveDenseQP(DenseQPProblem{
		Hessian: []float64{2, 0, 0, 0, 2, 0, 0, 0, 2}, Linear: []float64{0, 0, 0}, Variables: 3,
		LowerBounds: fixed, UpperBounds: fixed,
		Equalities: DenseQPConstraintBlock{Matrix: []float64{1, 1, -1}, RHS: []float64{0}, Rows: 1},
	}, &options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = bounds.Close() }()
	if status, err := bounds.Status(); err != nil || status != DenseQPStatusRelaxed {
		t.Fatalf("fixed variables: status %v (%v)", status, err)
	}
}

func TestTRLSNamesTheNumberBeyondBinary64(t *testing.T) {
	// The minimum has the cost zero, but the square of 1e160 is beyond binary64.
	problem, err := DefaultTRLSProblem(TRLSLinear)
	if err != nil {
		t.Fatal(err)
	}
	problem.M, problem.N = 3, 2
	problem.A, problem.B = []float64{1, 0, 0, 1, 1, 1}, []float64{1e160, 1e160, 2e160}
	problem.X0 = []float64{0, 0}
	// SolveTRLS reports the cost as it is, the calls with options refuse it.
	solution, err := SolveTRLS(problem)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := solution.Summary()
	if closeErr := solution.Close(); err != nil || closeErr != nil || !math.IsInf(summary.Cost, 1) {
		t.Fatalf("SolveTRLS: cost %v (%v, %v), want +Inf", summary.Cost, err, closeErr)
	}
	refused := func(name string, err error) {
		t.Helper()
		status := requireStatusEngineError(t, name, err, StatusSolve, EngineErrorFamilyTrls, "backend")
		if !strings.Contains(status.Detail, "the cost at the initial parameters is beyond the range of f64") {
			t.Fatalf("%s: detail %q", name, status.Detail)
		}
	}
	solution, err = SolveTRLSWithOptions(problem, nil)
	if solution != nil {
		_ = solution.Close()
	}
	refused("SolveTRLSWithOptions", err)
	dropOne, err := SolveTRLSDropOneWithOptions(problem, nil)
	if dropOne != nil {
		_ = dropOne.Close()
	}
	refused("SolveTRLSDropOneWithOptions", err)
}
