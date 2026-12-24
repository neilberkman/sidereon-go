package sidereon

import (
	"encoding/json"
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

// LinearLeastSquaresKind identifies whether a dense linear least-squares solution came from BVLS or NNLS.
type LinearLeastSquaresKind uint32

const (
	// LinearLeastSquaresKindBVLS identifies a bounded-variable least-squares solution.
	LinearLeastSquaresKindBVLS LinearLeastSquaresKind = LinearLeastSquaresKind(native.LinearLeastSquaresKindBVLSValue)
	// LinearLeastSquaresKindNNLS identifies a nonnegative least-squares solution.
	LinearLeastSquaresKindNNLS LinearLeastSquaresKind = LinearLeastSquaresKind(native.LinearLeastSquaresKindNNLSValue)
)

// BVLSStatus reports the termination condition of bounded-variable least squares.
type BVLSStatus uint8

const (
	// BVLSStatusIterationLimit reports that the solver reached its iteration limit.
	BVLSStatusIterationLimit BVLSStatus = BVLSStatus(native.BVLSStatusIterationLimitValue)
	// BVLSStatusOptimality reports convergence under the optimality tolerance.
	BVLSStatusOptimality BVLSStatus = BVLSStatus(native.BVLSStatusOptimalityValue)
	// BVLSStatusCostChange reports convergence under the relative cost-change tolerance.
	BVLSStatusCostChange BVLSStatus = BVLSStatus(native.BVLSStatusCostChangeValue)
	// BVLSStatusUnconstrained reports that the unconstrained optimum lies within the bounds.
	BVLSStatusUnconstrained BVLSStatus = BVLSStatus(native.BVLSStatusUnconstrainedValue)
)

// DenseLinearProblem describes a dense row-major design matrix A and right-hand side B for BVLS or NNLS.
type DenseLinearProblem struct {
	// A holds the row-major design matrix of length Rows*Columns.
	A []float64
	// B holds the right-hand-side vector of length Rows.
	B []float64
	// Rows is the number of residual rows.
	Rows int
	// Columns is the number of unknown parameters.
	Columns int
}

// LinearLeastSquaresOptions configures tolerance, iteration budget, and optional warm start for SolveBVLS.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type LinearLeastSquaresOptions struct {
	// Tolerance is the absolute optimality and relative cost tolerance of the steps
	// in binary64. It does not change the minimum.
	Tolerance float64
	// HasTolerance reports that Tolerance is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero Tolerance.
	HasTolerance bool
	// MaxIterations limits the steps in binary64. Zero sets no limit: steps with
	// exact decisions follow where the default number does not suffice. A solve that
	// reaches the limit returns BVLSStatusIterationLimit and the values of the last
	// step, which are not the minimum.
	MaxIterations uint64
	// StartParameters supplies an optional warm-start parameter vector of length Columns.
	StartParameters []float64
	// StartActiveMask supplies an optional warm-start active mask of length Columns (-1 lower, 0 free, 1 upper).
	// Supply at most one of StartParameters or StartActiveMask.
	StartActiveMask []int8
}

// NNLSOptions configures iteration budget and optional warm start for SolveNNLS.
type NNLSOptions struct {
	// MaxIterations limits the steps in binary64; a solve that reaches it returns
	// StatusSolve (kind "iteration_limit"). Zero sets no limit: steps with exact
	// decisions follow where the default number does not suffice.
	MaxIterations uint64
	// StartParameters supplies an optional warm-start parameter vector of length Columns.
	StartParameters []float64
	// StartActiveMask supplies an optional warm-start active mask of length Columns (-1 lower bound, 0 free).
	// Supply at most one of StartParameters or StartActiveMask.
	StartActiveMask []int8
}

// LinearLeastSquaresSummary contains detached diagnostics from a BVLS or NNLS solve.
type LinearLeastSquaresSummary struct {
	// Kind reports whether the solution came from BVLS or NNLS.
	Kind LinearLeastSquaresKind
	// Factorizations counts the matrix factorizations performed by the solver.
	Factorizations uint64
	// Cost is the BVLS objective value 0.5*||Ax - b||^2 (zero for NNLS).
	Cost float64
	// Optimality is the BVLS optimality measure (zero for NNLS).
	Optimality float64
	// Iterations is the BVLS outer iteration count (zero for NNLS).
	Iterations uint64
	// Status is the BVLS termination status (zero for NNLS).
	Status BVLSStatus
	// ResidualNorm is the NNLS Euclidean residual norm ||Ax - b||_2 (zero for BVLS).
	ResidualNorm float64
}

// LinearLeastSquaresSolution owns a native BVLS or NNLS solution handle.
// Read methods may run concurrently. Close is idempotent.
type LinearLeastSquaresSolution struct {
	_      noCopy
	handle *native.LinearLeastSquares
}

// DefaultLinearLeastSquaresOptions returns the engine default options for SolveBVLS.
func DefaultLinearLeastSquaresOptions() (LinearLeastSquaresOptions, error) {
	v, err := native.DefaultLinearLeastSquaresOptions()
	if err != nil {
		return LinearLeastSquaresOptions{}, publicError(err)
	}
	return LinearLeastSquaresOptions{
		HasTolerance: true, Tolerance: v.Tolerance,
		MaxIterations: v.MaxIterations,
	}, nil
}

// DefaultNNLSOptions returns the engine default options for SolveNNLS.
func DefaultNNLSOptions() (NNLSOptions, error) {
	v, err := native.DefaultNNLSOptions()
	if err != nil {
		return NNLSOptions{}, publicError(err)
	}
	return NNLSOptions{
		MaxIterations: v.MaxIterations,
	}, nil
}

const maxDenseF64SliceLen = int(^uint(0)>>1) / 8

func denseProductExceedsF64Limit(a, b int) bool {
	if a < 0 || b < 0 {
		return false
	}
	if a > maxDenseF64SliceLen || b > maxDenseF64SliceLen {
		return true
	}
	return a != 0 && b > maxDenseF64SliceLen/a
}

func trlsInvalidArgumentError(operation, argument, reason string) error {
	fields := map[string]string{
		"argument": argument,
		"reason":   reason,
	}
	fieldsJSON, _ := json.Marshal(fields)
	envelope := map[string]any{
		"schema_version": 1,
		"family":         EngineErrorFamilyTrls.Name(),
		"operation":      operation,
		"error": map[string]any{
			"kind":   "invalid_argument",
			"fields": fields,
		},
	}
	payloadJSON, _ := json.Marshal(envelope)
	return &StatusError{
		Code:   StatusInvalidArgument,
		Text:   "invalid argument",
		Detail: fmt.Sprintf("%s: %s: %s", operation, argument, reason),
		Engine: &EngineError{
			Family:     EngineErrorFamilyTrls,
			FamilyName: EngineErrorFamilyTrls.Name(),
			Schema:     1,
			Operation:  operation,
			Kind:       "invalid_argument",
			Fields:     fieldsJSON,
			TypedFields: map[string]EngineJSONValue{
				"argument": {Kind: EngineJSONString, String: argument},
				"reason":   {Kind: EngineJSONString, String: reason},
			},
			Payload: payloadJSON,
		},
	}
}

func validateDenseLinearProblem(operation string, problem DenseLinearProblem) (native.DenseLinearProblem, bool, error) {
	if problem.Rows < 0 {
		return native.DenseLinearProblem{}, false, trlsInvalidArgumentError(operation, "b", "row count must not be negative")
	}
	if problem.Columns < 0 {
		return native.DenseLinearProblem{}, false, trlsInvalidArgumentError(operation, "a", "column count must not be negative")
	}
	if denseProductExceedsF64Limit(problem.Rows, problem.Columns) {
		return native.DenseLinearProblem{
			Rows:    problem.Rows,
			Columns: problem.Columns,
		}, true, nil
	}
	expectedA := problem.Rows * problem.Columns
	if len(problem.A) != expectedA {
		return native.DenseLinearProblem{}, false, trlsInvalidArgumentError(operation, "a", "length must be Rows*Columns")
	}
	if len(problem.B) != problem.Rows {
		return native.DenseLinearProblem{}, false, trlsInvalidArgumentError(operation, "b", "length must be Rows")
	}
	return native.DenseLinearProblem{
		A:       append([]float64(nil), problem.A...),
		B:       append([]float64(nil), problem.B...),
		Rows:    problem.Rows,
		Columns: problem.Columns,
	}, false, nil
}

func validateLinearStart(operation string, columns int, startParameters []float64, startActiveMask []int8) ([]float64, []int8, error) {
	if startParameters != nil && startActiveMask != nil && columns == 0 {
		return nil, nil, trlsInvalidArgumentError(operation, "start", "supply only one starting point")
	}
	if startParameters != nil && len(startParameters) != columns {
		return nil, nil, trlsInvalidArgumentError(operation, "start", "start parameters length must be Columns")
	}
	if startActiveMask != nil && len(startActiveMask) != columns {
		return nil, nil, trlsInvalidArgumentError(operation, "start", "start active mask length must be Columns")
	}
	var copiedParams []float64
	var copiedMask []int8
	if startParameters != nil {
		copiedParams = append([]float64{}, startParameters...)
	}
	if startActiveMask != nil {
		copiedMask = append([]int8{}, startActiveMask...)
	}
	return copiedParams, copiedMask, nil
}

// SolveBVLS solves bounded-variable least squares with per-parameter lower and upper bounds.
// Passing nil options uses the engine defaults. Infinite bounds omit that side; equal finite bounds fix a variable.
//
// The parameters, residuals and cost are those of the exact minimizer for the given doubles, each
// rounded once to the nearest double. Residuals and cost are those at the exact minimizer,
// not at the rounded one. If dependent columns give more than one minimizer, the one with the least
// sum of squares is returned. Optimality is zero, and the status is BVLSStatusUnconstrained if no
// parameter is at a bound and BVLSStatusOptimality if one is; only options.MaxIterations can end a
// solve earlier. A start changes Iterations and Factorizations and not the result, except whether
// options.MaxIterations or the limit of work is reached.
//
// StatusSolve with EngineErrorFamilyTrls (kind "numerical_failure") is returned where a parameter,
// a residual or the cost is beyond the range of binary64, and where the exact solve exceeds a fixed
// limit of work. Independent columns take about 0.02 s for 100 parameters and 1 to 3 s for 500. If
// columns depend on others up to rounding errors and the bounds leave both free, 200 parameters can
// take 2 s and 400 can take 30 s; such designs, and numbers that differ in size by hundreds of
// orders of magnitude, can reach the limit. The solve needs up to 8 times the memory of a large design.
func SolveBVLS(problem DenseLinearProblem, lowerBounds, upperBounds []float64, options *LinearLeastSquaresOptions) (*LinearLeastSquaresSolution, error) {
	options = linearLeastSquaresOptionsDefaults.completePointer(options)
	const op = "sidereon_lsq_linear_bvls"
	nProblem, forwardOverflow, err := validateDenseLinearProblem(op, problem)
	if err != nil {
		return nil, err
	}
	if forwardOverflow {
		handle, callErr := native.SolveBVLS(nProblem, nil, nil, nil)
		if callErr != nil {
			return nil, publicError(callErr)
		}
		return &LinearLeastSquaresSolution{handle: handle}, nil
	}
	var nOpts *native.LinearLeastSquaresOptions
	if options != nil {
		params, mask, startErr := validateLinearStart(op, problem.Columns, options.StartParameters, options.StartActiveMask)
		if startErr != nil {
			return nil, startErr
		}
		nOpts = &native.LinearLeastSquaresOptions{
			Tolerance:       options.Tolerance,
			MaxIterations:   options.MaxIterations,
			StartParameters: params,
			StartActiveMask: mask,
		}
	}
	if len(lowerBounds) != problem.Columns {
		return nil, trlsInvalidArgumentError(op, "lb", "length must be Columns")
	}
	if len(upperBounds) != problem.Columns {
		return nil, trlsInvalidArgumentError(op, "ub", "length must be Columns")
	}
	handle, err := native.SolveBVLS(nProblem, append([]float64(nil), lowerBounds...), append([]float64(nil), upperBounds...), nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &LinearLeastSquaresSolution{handle: handle}, nil
}

// SolveNNLS solves nonnegative least squares with optional warm-start and iteration-budget options.
// Passing nil options uses the engine defaults.
//
// The parameters and the residual norm are those of the exact problem, each rounded once, as for
// SolveBVLS. The time, memory and limit of work stated there apply here too. A start changes
// Factorizations and not the result, except whether options.MaxIterations or the limit of work is
// reached.
func SolveNNLS(problem DenseLinearProblem, options *NNLSOptions) (*LinearLeastSquaresSolution, error) {
	const op = "sidereon_nnls"
	nProblem, forwardOverflow, err := validateDenseLinearProblem(op, problem)
	if err != nil {
		return nil, err
	}
	if forwardOverflow {
		handle, callErr := native.SolveNNLS(nProblem, nil)
		if callErr != nil {
			return nil, publicError(callErr)
		}
		return &LinearLeastSquaresSolution{handle: handle}, nil
	}
	var nOpts *native.NNLSOptions
	if options != nil {
		params, mask, startErr := validateLinearStart(op, problem.Columns, options.StartParameters, options.StartActiveMask)
		if startErr != nil {
			return nil, startErr
		}
		nOpts = &native.NNLSOptions{
			MaxIterations:   options.MaxIterations,
			StartParameters: params,
			StartActiveMask: mask,
		}
	}
	handle, err := native.SolveNNLS(nProblem, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &LinearLeastSquaresSolution{handle: handle}, nil
}

// Close releases the native linear least-squares solution and is idempotent.
func (s *LinearLeastSquaresSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Summary returns detached diagnostics for the BVLS or NNLS solution.
func (s *LinearLeastSquaresSolution) Summary() (LinearLeastSquaresSummary, error) {
	if s == nil || s.handle == nil {
		return LinearLeastSquaresSummary{}, ErrClosed
	}
	v, err := s.handle.Summary()
	if err != nil {
		return LinearLeastSquaresSummary{}, publicError(err)
	}
	return LinearLeastSquaresSummary{
		Kind:           LinearLeastSquaresKind(v.Kind),
		Factorizations: v.Factorizations,
		Cost:           v.Cost,
		Optimality:     v.Optimality,
		Iterations:     v.Iterations,
		Status:         BVLSStatus(v.Status),
		ResidualNorm:   v.ResidualNorm,
	}, nil
}

// Parameters returns the detached fitted parameter vector x.
func (s *LinearLeastSquaresSolution) Parameters() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, err := s.handle.Values(0)
	return append([]float64(nil), v...), publicError(err)
}

// Residuals returns the detached BVLS residual vector Ax - b. Calling Residuals on an NNLS solution returns an error.
func (s *LinearLeastSquaresSolution) Residuals() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, err := s.handle.Values(1)
	return append([]float64(nil), v...), publicError(err)
}

// ActiveMask returns the detached active-set mask (-1 at lower bound, 0 free, 1 at upper bound).
func (s *LinearLeastSquaresSolution) ActiveMask() ([]int8, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, err := s.handle.ActiveMask()
	return append([]int8(nil), v...), publicError(err)
}

// DenseQPStatus reports which constraints a dense quadratic program solution is optimal for.
type DenseQPStatus uint32

const (
	// DenseQPStatusNone is returned with every error. No solution has it.
	DenseQPStatusNone DenseQPStatus = DenseQPStatus(native.DenseQPStatusNoneValue)
	// DenseQPStatusOptimal reports the optimum of the problem as given.
	DenseQPStatusOptimal DenseQPStatus = DenseQPStatus(native.DenseQPStatusOptimalValue)
	// DenseQPStatusRelaxed reports that the constraints have no common point, and that the solution is
	// optimal with all equalities and inequalities relaxed by DenseQPOptions.Tolerance.
	DenseQPStatusRelaxed DenseQPStatus = DenseQPStatus(native.DenseQPStatusRelaxedValue)
)

// DenseQPConstraintKind identifies which constraint family an active QP constraint belongs to.
type DenseQPConstraintKind uint32

const (
	// DenseQPConstraintEquality identifies an equality constraint row.
	DenseQPConstraintEquality DenseQPConstraintKind = DenseQPConstraintKind(native.DenseQPConstraintEqualityValue)
	// DenseQPConstraintInequality identifies an inequality constraint row (G x >= rhs).
	DenseQPConstraintInequality DenseQPConstraintKind = DenseQPConstraintKind(native.DenseQPConstraintInequalityValue)
	// DenseQPConstraintLowerBound identifies a variable lower bound.
	DenseQPConstraintLowerBound DenseQPConstraintKind = DenseQPConstraintKind(native.DenseQPConstraintLowerBoundValue)
	// DenseQPConstraintUpperBound identifies a variable upper bound.
	DenseQPConstraintUpperBound DenseQPConstraintKind = DenseQPConstraintKind(native.DenseQPConstraintUpperBoundValue)
	// DenseQPConstraintFixedBound identifies a variable fixed by equal lower and upper bounds.
	DenseQPConstraintFixedBound DenseQPConstraintKind = DenseQPConstraintKind(native.DenseQPConstraintFixedBoundValue)
)

// DenseQPConstraint identifies one active constraint in a solved dense quadratic program.
type DenseQPConstraint struct {
	// Kind selects whether Index refers to equalities, inequalities, or variable bounds.
	Kind DenseQPConstraintKind
	// Index is the zero-based index into the corresponding constraint block or variable bounds.
	Index uint64
}

// DenseQPConstraintBlock holds a row-major linear constraint matrix and its right-hand side.
type DenseQPConstraintBlock struct {
	// Matrix holds the row-major constraint matrix of length Rows*Variables.
	Matrix []float64
	// RHS holds the constraint right-hand-side vector of length Rows.
	RHS []float64
	// Rows is the number of constraint rows in the block.
	Rows int
}

// DenseQPProblem specifies the quadratic objective 0.5*x^T*H*x + c^T*x, variable bounds,
// linear equalities A*x = b, and linear inequalities G*x >= h.
type DenseQPProblem struct {
	// Hessian holds the symmetric row-major matrix H of length Variables*Variables.
	Hessian []float64
	// Linear holds the linear cost vector c of length Variables.
	Linear []float64
	// LowerBounds holds the per-variable lower bounds of length Variables.
	LowerBounds []float64
	// UpperBounds holds the per-variable upper bounds of length Variables.
	UpperBounds []float64
	// Variables is the number of optimization variables.
	Variables int
	// Equalities holds optional linear equality constraints A*x = b.
	Equalities DenseQPConstraintBlock
	// Inequalities holds optional linear inequality constraints G*x >= h.
	Inequalities DenseQPConstraintBlock
}

// DenseQPOptions configures the relaxation of contradicting constraints and the step budget for SolveDenseQP.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type DenseQPOptions struct {
	// Tolerance relaxes the right-hand sides of all equalities and inequalities, relative to the size of
	// their numbers, if these and the bounds have no common point. Bounds stay as they are. It is at
	// least 0 and below 1, and 2^-46 by default. Zero refuses every contradiction. It does not change
	// the result of a feasible problem.
	Tolerance float64
	// HasTolerance reports that Tolerance is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero Tolerance.
	HasTolerance bool
	// MaxSteps limits the active-set changes of a solve, 10000 by default. Nearly singular Hessians with
	// hundreds of variables can take more, which returns StatusSolve (kind "step_limit").
	MaxSteps uint64
}

// DenseQPSummary contains the objective value and step count from a solved dense quadratic program.
type DenseQPSummary struct {
	// Objective is the optimal objective value 0.5*x^T*H*x + c^T*x.
	Objective float64
	// Steps counts the active-set changes, including those of attempts in binary64 or with fewer bits
	// that had to be continued with exact decisions.
	Steps uint64
}

// DenseQPSolution owns a native dense quadratic programming solution.
// Read methods may run concurrently. Close is idempotent.
type DenseQPSolution struct {
	_      noCopy
	handle *native.DenseQP
}

// DefaultDenseQPOptions returns the engine default tolerance and step limit for SolveDenseQP.
func DefaultDenseQPOptions() (DenseQPOptions, error) {
	v, err := native.DefaultDenseQPOptions()
	if err != nil {
		return DenseQPOptions{}, publicError(err)
	}
	return DenseQPOptions{
		HasTolerance: true, Tolerance: v.Tolerance,
		MaxSteps: v.MaxSteps,
	}, nil
}

// SolveDenseQP minimizes 0.5*x^T*H*x + c^T*x subject to the supplied bounds and linear constraints.
// Passing nil options uses the engine defaults.
//
// The solution, the objective and the multipliers are those of the exact minimizer for the given
// doubles, each rounded once to the nearest double. If the coefficients of the active constraints
// depend on each other, the multipliers with the least sum of squares are returned. The errors of
// kind "infeasible", "non_convex", "semidefinite_hessian" and "unbounded" are decisions on the exact
// problem too, or on the relaxed one if the constraints contradict each other. A product B^T*B with fewer rows than columns often gets a slightly negative
// eigenvalue by rounding and is then "non_convex"; add a small multiple of the identity to it.
// StatusSolve with kind "numerical_failure" is returned where a result is beyond the range of
// binary64, and where the exact solve exceeds a fixed limit of work. The limit can be reached for
// numbers that differ in size by hundreds of orders of magnitude, for hundreds of active constraints
// that nearly depend on each other, for nearly singular matrices, and for programs with hundreds of
// variables and thousands of rows whose equalities depend on each other or whose constraints are
// relaxed.
//
// On one core, a program with 100 variables and 200 rows takes about 0.02 s, and one with 500 variables
// and 1000 rows about 2 s. Exact steps take longer: with one equality that follows from others up to
// rounding, about 5 s for 300 variables and 40 s for 500. The limit of work ends a solve after one to
// two minutes.
//
// Constraints can contradict each other or the bounds because their numbers are rounded: x = 0.1, y = 0.2 and
// x + y = 0.3 have no common point. If the problem is infeasible and options.Tolerance is not
// zero, each equality a*x = b becomes b - d <= a*x <= b + d and each inequality a*x >= b becomes
// a*x >= b - d, with d = Tolerance * (|b| + max|a_j| + sum |a_j|*m_j), where m_j is the least size
// that the bounds of x_j admit: zero if they admit zero, and the size of the value of a fixed
// variable. Bounds stay as they are.
// (*DenseQPSolution).Status then returns DenseQPStatusRelaxed, and each side of a relaxed equality
// counts as that equality in the active set and the multipliers. Constraints that still contradict
// each other are infeasible.
func SolveDenseQP(problem DenseQPProblem, options *DenseQPOptions) (*DenseQPSolution, error) {
	options = denseQPOptionsDefaults.completePointer(options)
	const op = "sidereon_solve_dense_qp"
	if problem.Variables < 0 {
		return nil, trlsInvalidArgumentError(op, "h", "variable count must not be negative")
	}
	if problem.Equalities.Rows < 0 {
		return nil, trlsInvalidArgumentError(op, "eq", "equality constraint row count must not be negative")
	}
	if problem.Inequalities.Rows < 0 {
		return nil, trlsInvalidArgumentError(op, "ineq", "inequality constraint row count must not be negative")
	}
	var nOpts *native.DenseQPOptions
	if options != nil {
		nOpts = &native.DenseQPOptions{
			Tolerance: options.Tolerance,
			MaxSteps:  options.MaxSteps,
		}
	}
	if denseProductExceedsF64Limit(problem.Variables, problem.Variables) {
		handle, err := native.SolveDenseQP(native.DenseQPProblem{Variables: problem.Variables}, nOpts)
		if err != nil {
			return nil, publicError(err)
		}
		return &DenseQPSolution{handle: handle}, nil
	}
	expectedH := problem.Variables * problem.Variables
	if len(problem.Hessian) != expectedH {
		return nil, trlsInvalidArgumentError(op, "h", "length must be Variables*Variables")
	}
	if len(problem.Linear) != problem.Variables {
		return nil, trlsInvalidArgumentError(op, "c", "length must be Variables")
	}
	if len(problem.LowerBounds) != problem.Variables {
		return nil, trlsInvalidArgumentError(op, "lb", "length must be Variables")
	}
	if len(problem.UpperBounds) != problem.Variables {
		return nil, trlsInvalidArgumentError(op, "ub", "length must be Variables")
	}
	nProblem := native.DenseQPProblem{
		Hessian:     append([]float64(nil), problem.Hessian...),
		Linear:      append([]float64(nil), problem.Linear...),
		LowerBounds: append([]float64(nil), problem.LowerBounds...),
		UpperBounds: append([]float64(nil), problem.UpperBounds...),
		Variables:   problem.Variables,
	}
	if denseProductExceedsF64Limit(problem.Equalities.Rows, problem.Variables) {
		nProblem.Equalities = native.DenseQPConstraintBlock{Rows: problem.Equalities.Rows}
		handle, err := native.SolveDenseQP(nProblem, nOpts)
		if err != nil {
			return nil, publicError(err)
		}
		return &DenseQPSolution{handle: handle}, nil
	}
	expectedEq := problem.Equalities.Rows * problem.Variables
	if len(problem.Equalities.Matrix) != expectedEq || len(problem.Equalities.RHS) != problem.Equalities.Rows {
		return nil, trlsInvalidArgumentError(op, "eq", "constraint matrix and RHS lengths must match Rows and Variables")
	}
	nProblem.Equalities = native.DenseQPConstraintBlock{
		Matrix: append([]float64(nil), problem.Equalities.Matrix...),
		RHS:    append([]float64(nil), problem.Equalities.RHS...),
		Rows:   problem.Equalities.Rows,
	}
	if denseProductExceedsF64Limit(problem.Inequalities.Rows, problem.Variables) {
		nProblem.Inequalities = native.DenseQPConstraintBlock{Rows: problem.Inequalities.Rows}
		handle, err := native.SolveDenseQP(nProblem, nOpts)
		if err != nil {
			return nil, publicError(err)
		}
		return &DenseQPSolution{handle: handle}, nil
	}
	expectedIneq := problem.Inequalities.Rows * problem.Variables
	if len(problem.Inequalities.Matrix) != expectedIneq || len(problem.Inequalities.RHS) != problem.Inequalities.Rows {
		return nil, trlsInvalidArgumentError(op, "ineq", "constraint matrix and RHS lengths must match Rows and Variables")
	}
	nProblem.Inequalities = native.DenseQPConstraintBlock{
		Matrix: append([]float64(nil), problem.Inequalities.Matrix...),
		RHS:    append([]float64(nil), problem.Inequalities.RHS...),
		Rows:   problem.Inequalities.Rows,
	}
	handle, err := native.SolveDenseQP(nProblem, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &DenseQPSolution{handle: handle}, nil
}

// Close releases the native dense QP solution and is idempotent.
func (q *DenseQPSolution) Close() error {
	if q == nil || q.handle == nil {
		return nil
	}
	return publicError(q.handle.Close())
}

// Summary returns the detached objective value and step count of the dense QP solution.
func (q *DenseQPSolution) Summary() (DenseQPSummary, error) {
	if q == nil || q.handle == nil {
		return DenseQPSummary{}, ErrClosed
	}
	v, err := q.handle.Summary()
	if err != nil {
		return DenseQPSummary{}, publicError(err)
	}
	return DenseQPSummary{Objective: v.Objective, Steps: v.Steps}, nil
}

// Status reports whether the solution is optimal for the problem as given or for relaxed constraints.
// A status that this module does not know is an error.
func (q *DenseQPSolution) Status() (DenseQPStatus, error) {
	if q == nil || q.handle == nil {
		return 0, ErrClosed
	}
	v, err := q.handle.Status()
	return DenseQPStatus(v), publicError(err)
}

// Parameters returns the detached optimal parameter vector x.
func (q *DenseQPSolution) Parameters() ([]float64, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	v, err := q.handle.Values(0)
	return append([]float64(nil), v...), publicError(err)
}

// EqualityMultipliers returns the detached Lagrange multipliers for the equality constraints.
func (q *DenseQPSolution) EqualityMultipliers() ([]float64, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	v, err := q.handle.Values(1)
	return append([]float64(nil), v...), publicError(err)
}

// InequalityMultipliers returns the detached Lagrange multipliers for the inequality constraints.
func (q *DenseQPSolution) InequalityMultipliers() ([]float64, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	v, err := q.handle.Values(2)
	return append([]float64(nil), v...), publicError(err)
}

// LowerMultipliers returns the detached Lagrange multipliers for the variable lower bounds.
func (q *DenseQPSolution) LowerMultipliers() ([]float64, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	v, err := q.handle.Values(3)
	return append([]float64(nil), v...), publicError(err)
}

// UpperMultipliers returns the detached Lagrange multipliers for the variable upper bounds.
func (q *DenseQPSolution) UpperMultipliers() ([]float64, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	v, err := q.handle.Values(4)
	return append([]float64(nil), v...), publicError(err)
}

// ActiveSet returns the detached list of the constraints that hold as equations at the exact minimizer:
// equalities and fixed bounds first, then inequalities and bounds. Rows without a nonzero coefficient
// are left out.
func (q *DenseQPSolution) ActiveSet() ([]DenseQPConstraint, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	raw, err := q.handle.ActiveSet()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]DenseQPConstraint, len(raw))
	for i, item := range raw {
		out[i] = DenseQPConstraint{Kind: DenseQPConstraintKind(item.Kind), Index: item.Index}
	}
	return out, nil
}

// TrustRegionSubproblem selects the step of the trust-region solver, in TRLS, the
// static solves, the TLE and broadcast fits, the source localization and the
// geodetic trajectory fit.
type TrustRegionSubproblem uint32

const (
	// TrustRegionSubproblemMinpackLMPar selects the MINPACK lmpar Levenberg-Marquardt parameter solver.
	// It is the default.
	TrustRegionSubproblemMinpackLMPar TrustRegionSubproblem = iota
	// TrustRegionSubproblemSciPy selects the SciPy exact trust-region subproblem solver.
	TrustRegionSubproblemSciPy
)

// DiffStepKind selects how TRLS chooses finite-difference Jacobian step sizes.
type DiffStepKind uint32

const (
	// DiffStepDefault uses the solver's default relative finite-difference step.
	DiffStepDefault DiffStepKind = DiffStepKind(native.DiffStepDefaultValue)
	// DiffStepScalar uses TRLSSolveOptions.DiffStepScalar for every parameter.
	DiffStepScalar DiffStepKind = DiffStepKind(native.DiffStepScalarValue)
	// DiffStepPerParameter uses TRLSSolveOptions.DiffStepValues with one step per parameter.
	DiffStepPerParameter DiffStepKind = DiffStepKind(native.DiffStepPerParameterValue)
)

// FiniteDiffScaling selects whether TRLS finite-difference steps incorporate parameter scaling.
type FiniteDiffScaling uint32

const (
	// FiniteDiffScalingUnscaled computes finite-difference steps without applying x-scale factors.
	FiniteDiffScalingUnscaled FiniteDiffScaling = FiniteDiffScaling(native.FiniteDiffScalingUnscaledValue)
	// FiniteDiffScalingFromXScale scales finite-difference steps by the active x-scale vector.
	FiniteDiffScalingFromXScale FiniteDiffScaling = FiniteDiffScaling(native.FiniteDiffScalingFromXScaleValue)
)

// TRLSSolveOptions configures trust-region subproblem selection and finite-difference Jacobian stepping.
type TRLSSolveOptions struct {
	// Subproblem selects the trust-region subproblem solver.
	Subproblem TrustRegionSubproblem
	// DiffStep selects default, scalar, or per-parameter finite-difference step sizing.
	DiffStep DiffStepKind
	// DiffStepScaling selects whether x-scale factors scale the finite-difference step.
	DiffStepScaling FiniteDiffScaling
	// DiffStepScalar supplies the relative step when DiffStep is DiffStepScalar.
	DiffStepScalar float64
	// DiffStepValues supplies per-parameter relative steps when DiffStep is DiffStepPerParameter.
	DiffStepValues []float64
}

// DefaultTRLSSolveOptions returns the engine default trust-region and finite-difference options.
func DefaultTRLSSolveOptions() (TRLSSolveOptions, error) {
	v, err := native.DefaultTRLSSolveOptions()
	if err != nil {
		return TRLSSolveOptions{}, publicError(err)
	}
	return TRLSSolveOptions{
		Subproblem:      TrustRegionSubproblem(trustRegionSubproblemNumbers.public(v.Subproblem)),
		DiffStep:        DiffStepKind(v.DiffStep),
		DiffStepScaling: FiniteDiffScaling(v.DiffStepScaling),
		DiffStepScalar:  v.DiffStepScalar,
	}, nil
}

func nativeTRLSSolveOptions(options *TRLSSolveOptions) *native.TRLSSolveOptions {
	if options == nil {
		return nil
	}
	return &native.TRLSSolveOptions{
		Subproblem:      trustRegionSubproblemNumbers.native(uint32(options.Subproblem)),
		DiffStep:        uint32(options.DiffStep),
		DiffStepScaling: uint32(options.DiffStepScaling),
		DiffStepScalar:  options.DiffStepScalar,
		DiffStepValues:  append([]float64(nil), options.DiffStepValues...),
	}
}

// SolveTRLSWithOptions solves a checked TRLS problem with configurable trust-region and finite-difference options.
// It returns finite numbers only: a cost, a gradient, a sum of squares or another number of a step that
// ends the solve beyond the range of binary64 is StatusSolve with EngineErrorFamilyTrls (kind "backend"),
// and StatusError.Detail names the number. Residuals or parameters above about 1e154 have squares beyond
// that range, and higher powers inside a step can leave it earlier, so a solve can be refused although its
// minimum is in range. Scale the residuals and the parameters of such a problem to ordinary sizes.
// Passing nil options uses the engine defaults.
func SolveTRLSWithOptions(problem TRLSProblem, options *TRLSSolveOptions) (*TRLSSolution, error) {
	if err := checkModes(anyUse, problem, options); err != nil {
		return nil, err
	}
	if err := validateTRLSProblem(problem); err != nil {
		return nil, err
	}
	v, err := native.SolveTRLSWithOptions(nativeTRLSProblem(problem), nativeTRLSSolveOptions(options), false)
	if err != nil {
		return nil, publicError(err)
	}
	return &TRLSSolution{handle: v.(*native.TRLSSolution)}, nil
}

// SolveTRLSDropOneWithOptions computes leave-one-out TRLS diagnostics using the same solver options for every solve.
// Passing nil options uses the engine defaults. It returns finite numbers only, as SolveTRLSWithOptions.
func SolveTRLSDropOneWithOptions(problem TRLSProblem, options *TRLSSolveOptions) (*TRLSDropOne, error) {
	if err := checkModes(anyUse, problem, options); err != nil {
		return nil, err
	}
	if err := validateTRLSProblem(problem); err != nil {
		return nil, err
	}
	v, err := native.SolveTRLSWithOptions(nativeTRLSProblem(problem), nativeTRLSSolveOptions(options), true)
	if err != nil {
		return nil, publicError(err)
	}
	return &TRLSDropOne{handle: v.(*native.TRLSDropOne)}, nil
}
