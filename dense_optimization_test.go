//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestDenseOptimizationFixture(t *testing.T) {
	// BVLS cold start and warm start.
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
		math.Float64bits(sum.Optimality) != 0xbff0000000000000 {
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
		t.Fatalf("BVLS warm-start parameters = (%v, %v)", warmX, err)
	}

	// Supplying both warm starts is rejected.
	bothOpts := llsOpts
	bothOpts.StartParameters = []float64{1, 0}
	bothOpts.StartActiveMask = []int8{0, -1}
	if _, err := SolveBVLS(linProb, lb, ub, &bothOpts); err == nil {
		t.Fatal("expected error when both StartParameters and StartActiveMask are supplied")
	}

	// NNLS bit-for-bit check.
	nnls, err := SolveNNLS(linProb, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nnls.Close() })
	nSum, err := nnls.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if nSum.Kind != LinearLeastSquaresKindNNLS || nSum.Factorizations != 1 || math.Float64bits(nSum.ResidualNorm) != 0x3ffbb67ae8584cab {
		t.Fatalf("NNLS summary mismatch: %+v", nSum)
	}
	nX, err := nnls.Parameters()
	if err != nil || len(nX) != 2 || math.Float64bits(nX[0]) != 0x4007ffffffffffff || math.Float64bits(nX[1]) != 0x0000000000000000 {
		t.Fatalf("NNLS parameters = (%v, %v)", nX, err)
	}
	nMask, err := nnls.ActiveMask()
	if err != nil || len(nMask) != 2 || nMask[0] != 0 || nMask[1] != -1 {
		t.Fatalf("NNLS active mask = (%v, %v)", nMask, err)
	}
	if _, err := nnls.Residuals(); err == nil {
		t.Fatal("expected Residuals() to fail on NNLS solution")
	}

	// Dense QP bit-for-bit check.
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
	if err != nil || len(eqM) != 1 || math.Float64bits(eqM[0]) != 0xbfdffffffffffff2 {
		t.Fatalf("DenseQP equality multipliers = (%v, %v)", eqM, err)
	}
	ineqM, err := qp.InequalityMultipliers()
	if err != nil || len(ineqM) != 1 || math.Float64bits(ineqM[0]) != 0x3ff7ffffffffffff {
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

	// Inactive-mode options must be refused rather than silently ignored.
	if _, err := SolveTRLSWithOptions(trlsProb, &TRLSSolveOptions{DiffStep: DiffStepDefault, DiffStepScalar: 1e-6}); err == nil {
		t.Fatal("expected error when DiffStepScalar is set under DiffStepDefault")
	}
	if _, err := SolveTRLSWithOptions(trlsProb, &TRLSSolveOptions{DiffStep: DiffStepScalar, DiffStepScalar: 1e-6, DiffStepValues: []float64{1e-6, 1e-6}}); err == nil {
		t.Fatal("expected error when DiffStepValues is set under DiffStepScalar")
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
