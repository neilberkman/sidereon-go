//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

type LinearLeastSquares struct {
	_      noCopy
	handle *surfaceHandle
}

type DenseQP struct {
	_      noCopy
	handle *surfaceHandle
}

func cInt8s(values []int8, label string) (unsafe.Pointer, C.size_t, error) {
	length, err := cSize(len(values), label+" length")
	if err != nil {
		return nil, 0, err
	}
	if len(values) == 0 {
		return nil, length, nil
	}
	size, err := checkedNativeAllocationSize(len(values), unsafe.Sizeof(C.int8_t(0)))
	if err != nil {
		return nil, 0, fmt.Errorf("sidereon: %s: %w", label, err)
	}
	pointer := C.calloc(1, C.size_t(size))
	if pointer == nil {
		return nil, 0, errors.New("sidereon: unable to allocate native int8 buffer")
	}
	output := unsafe.Slice((*C.int8_t)(pointer), len(values))
	for index, value := range values {
		output[index] = C.int8_t(value)
	}
	return pointer, length, nil
}

func DefaultLinearLeastSquaresOptions() (LinearLeastSquaresOptions, error) {
	raw := C.sidereon_linear_least_squares_options_v1_default()
	return LinearLeastSquaresOptions{
		Tolerance:     float64(raw.tolerance),
		MaxIterations: uint64(raw.max_iterations),
	}, nil
}

func DefaultNNLSOptions() (NNLSOptions, error) {
	raw := C.sidereon_nnls_options_v1_default()
	return NNLSOptions{
		MaxIterations: uint64(raw.max_iterations),
	}, nil
}

func newLinearLeastSquares(pointer *C.SidereonLinearLeastSquares) (*LinearLeastSquares, error) {
	h, err := newSurfaceHandle(unsafe.Pointer(pointer), func(p unsafe.Pointer) {
		C.sidereon_linear_least_squares_free((*C.SidereonLinearLeastSquares)(p))
	})
	if err != nil {
		return nil, err
	}
	return &LinearLeastSquares{handle: h}, nil
}

func marshalDenseLinearProblem(problem DenseLinearProblem, allocated *[]unsafe.Pointer) (C.SidereonDenseLinearProblem, error) {
	rows, err := cSize(problem.Rows, "linear least squares rows")
	if err != nil {
		return C.SidereonDenseLinearProblem{}, err
	}
	cols, err := cSize(problem.Columns, "linear least squares columns")
	if err != nil {
		return C.SidereonDenseLinearProblem{}, err
	}
	aPtr, _, err := cFloats(problem.A, "linear least squares matrix A")
	if err != nil {
		return C.SidereonDenseLinearProblem{}, err
	}
	*allocated = append(*allocated, aPtr)
	bPtr, _, err := cFloats(problem.B, "linear least squares vector b")
	if err != nil {
		return C.SidereonDenseLinearProblem{}, err
	}
	*allocated = append(*allocated, bPtr)
	return C.SidereonDenseLinearProblem{
		a:       (*C.double)(aPtr),
		b:       (*C.double)(bPtr),
		rows:    rows,
		columns: cols,
	}, nil
}

func marshalLinearStart(startParams []float64, startMask []int8, allocated *[]unsafe.Pointer) (*C.double, *C.int8_t, error) {
	var cStartParams *C.double
	var cStartMask *C.int8_t
	if startParams != nil {
		startPtr, _, err := cFloats(startParams, "linear least squares start parameters")
		if err != nil {
			return nil, nil, err
		}
		*allocated = append(*allocated, startPtr)
		cStartParams = (*C.double)(startPtr)
	}
	if startMask != nil {
		maskPtr, _, err := cInt8s(startMask, "linear least squares start active mask")
		if err != nil {
			return nil, nil, err
		}
		*allocated = append(*allocated, maskPtr)
		cStartMask = (*C.int8_t)(maskPtr)
	}
	return cStartParams, cStartMask, nil
}

func SolveBVLS(problem DenseLinearProblem, lowerBounds, upperBounds []float64, options *LinearLeastSquaresOptions) (*LinearLeastSquares, error) {
	var allocated []unsafe.Pointer
	defer func() {
		for _, p := range allocated {
			if p != nil {
				C.free(p)
			}
		}
	}()
	cProblem, err := marshalDenseLinearProblem(problem, &allocated)
	if err != nil {
		return nil, err
	}
	var cOpts *C.SidereonLinearLeastSquaresOptionsV1
	if options != nil {
		opts := C.sidereon_linear_least_squares_options_v1_default()
		opts.tolerance = C.double(options.Tolerance)
		opts.max_iterations = C.uint64_t(options.MaxIterations)
		startParams, startMask, startErr := marshalLinearStart(options.StartParameters, options.StartActiveMask, &allocated)
		if startErr != nil {
			return nil, startErr
		}
		opts.start_parameters = startParams
		opts.start_active_mask = startMask
		cOpts = &opts
	}
	lbPtr, _, err := cFloats(lowerBounds, "BVLS lower bounds")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, lbPtr)
	ubPtr, _, err := cFloats(upperBounds, "BVLS upper bounds")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, ubPtr)
	var handle *C.SidereonLinearLeastSquares
	var opErr error
	withCThread(func() {
		opErr = statusErrorLocked(uint32(C.sidereon_lsq_linear_bvls(&cProblem, (*C.double)(lbPtr), (*C.double)(ubPtr), cOpts, &handle)))
	})
	if opErr != nil {
		return nil, opErr
	}
	return newLinearLeastSquares(handle)
}

func SolveNNLS(problem DenseLinearProblem, options *NNLSOptions) (*LinearLeastSquares, error) {
	var allocated []unsafe.Pointer
	defer func() {
		for _, p := range allocated {
			if p != nil {
				C.free(p)
			}
		}
	}()
	cProblem, err := marshalDenseLinearProblem(problem, &allocated)
	if err != nil {
		return nil, err
	}
	var cOpts *C.SidereonNnlsOptionsV1
	if options != nil {
		opts := C.sidereon_nnls_options_v1_default()
		opts.max_iterations = C.uint64_t(options.MaxIterations)
		startParams, startMask, startErr := marshalLinearStart(options.StartParameters, options.StartActiveMask, &allocated)
		if startErr != nil {
			return nil, startErr
		}
		opts.start_parameters = startParams
		opts.start_active_mask = startMask
		cOpts = &opts
	}
	var handle *C.SidereonLinearLeastSquares
	var opErr error
	withCThread(func() {
		opErr = statusErrorLocked(uint32(C.sidereon_nnls(&cProblem, cOpts, &handle)))
	})
	if opErr != nil {
		return nil, opErr
	}
	return newLinearLeastSquares(handle)
}

func (s *LinearLeastSquares) Close() error {
	if s == nil {
		return nil
	}
	return s.handle.close()
}

func (s *LinearLeastSquares) Summary() (LinearLeastSquaresSummary, error) {
	if s == nil || s.handle == nil {
		return LinearLeastSquaresSummary{}, ErrClosed
	}
	var raw C.SidereonLinearLeastSquaresSummary
	var opErr error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			opErr = statusErrorLocked(uint32(C.sidereon_linear_least_squares_summary((*C.SidereonLinearLeastSquares)(p), &raw)))
		})
		return opErr
	})
	if err != nil {
		return LinearLeastSquaresSummary{}, err
	}
	return LinearLeastSquaresSummary{
		Kind:           uint32(raw.kind),
		Factorizations: uint64(raw.factorizations),
		Cost:           float64(raw.cost),
		Optimality:     float64(raw.optimality),
		Iterations:     uint64(raw.iterations),
		Status:         uint8(raw.status),
		ResidualNorm:   float64(raw.residual_norm),
	}, nil
}

func (s *LinearLeastSquares) Values(field uint32) ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return copySurfaceDoubles(s.handle, "linear least squares values", func(p unsafe.Pointer, out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_linear_least_squares_values((*C.SidereonLinearLeastSquares)(p), C.uint32_t(field), out, length, written, required)
	})
}

func (s *LinearLeastSquares) ActiveMask() ([]int8, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []int8
	var opErr error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_linear_least_squares_active_mask((*C.SidereonLinearLeastSquares)(p), nil, 0, &written, &required))); err != nil {
				opErr = err
				return
			}
			count, err := sizeTToInt(required, "linear least squares active mask required count")
			if err != nil {
				opErr = err
				return
			}
			if _, err := writtenToInt(written, 0, "linear least squares active mask first-call written count"); err != nil {
				opErr = err
				return
			}
			if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.int8_t(0))); err != nil {
				opErr = err
				return
			}
			buf := make([]C.int8_t, count)
			outLen, err := cSize(len(buf), "linear least squares active mask output capacity")
			if err != nil {
				opErr = err
				return
			}
			var outPtr *C.int8_t
			if len(buf) != 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_linear_least_squares_active_mask((*C.SidereonLinearLeastSquares)(p), outPtr, outLen, &written, &required))); err != nil {
				opErr = err
				return
			}
			writtenCount, err := validateTwoPassCounts("linear least squares active mask", len(buf), count, uint64(written), uint64(required))
			if err != nil {
				opErr = err
				return
			}
			result = make([]int8, writtenCount)
			for index := range result {
				result[index] = int8(buf[index])
			}
		})
		return opErr
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func DefaultDenseQPOptions() (DenseQPOptions, error) {
	raw := C.sidereon_dense_qp_options_v1_default()
	return DenseQPOptions{
		Tolerance: float64(raw.tolerance),
		MaxSteps:  uint64(raw.max_steps),
	}, nil
}

func newDenseQP(pointer *C.SidereonDenseQp) (*DenseQP, error) {
	h, err := newSurfaceHandle(unsafe.Pointer(pointer), func(p unsafe.Pointer) {
		C.sidereon_dense_qp_free((*C.SidereonDenseQp)(p))
	})
	if err != nil {
		return nil, err
	}
	return &DenseQP{handle: h}, nil
}

func SolveDenseQP(problem DenseQPProblem, options *DenseQPOptions) (*DenseQP, error) {
	var allocated []unsafe.Pointer
	defer func() {
		for _, p := range allocated {
			if p != nil {
				C.free(p)
			}
		}
	}()
	vars, err := cSize(problem.Variables, "dense QP variables")
	if err != nil {
		return nil, err
	}
	eqRows, err := cSize(problem.Equalities.Rows, "dense QP equality rows")
	if err != nil {
		return nil, err
	}
	ineqRows, err := cSize(problem.Inequalities.Rows, "dense QP inequality rows")
	if err != nil {
		return nil, err
	}
	hPtr, _, err := cFloats(problem.Hessian, "dense QP Hessian")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, hPtr)
	cPtr, _, err := cFloats(problem.Linear, "dense QP linear term")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, cPtr)
	lbPtr, _, err := cFloats(problem.LowerBounds, "dense QP lower bounds")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, lbPtr)
	ubPtr, _, err := cFloats(problem.UpperBounds, "dense QP upper bounds")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, ubPtr)
	eqMatPtr, _, err := cFloats(problem.Equalities.Matrix, "dense QP equality matrix")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, eqMatPtr)
	eqRHSPtr, _, err := cFloats(problem.Equalities.RHS, "dense QP equality rhs")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, eqRHSPtr)
	ineqMatPtr, _, err := cFloats(problem.Inequalities.Matrix, "dense QP inequality matrix")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, ineqMatPtr)
	ineqRHSPtr, _, err := cFloats(problem.Inequalities.RHS, "dense QP inequality rhs")
	if err != nil {
		return nil, err
	}
	allocated = append(allocated, ineqRHSPtr)

	cProblem := C.SidereonDenseQpProblem{
		hessian:      (*C.double)(hPtr),
		linear:       (*C.double)(cPtr),
		lower_bounds: (*C.double)(lbPtr),
		upper_bounds: (*C.double)(ubPtr),
		variables:    vars,
		equalities: C.SidereonDenseQpConstraintBlock{
			matrix: (*C.double)(eqMatPtr),
			rhs:    (*C.double)(eqRHSPtr),
			rows:   eqRows,
		},
		inequalities: C.SidereonDenseQpConstraintBlock{
			matrix: (*C.double)(ineqMatPtr),
			rhs:    (*C.double)(ineqRHSPtr),
			rows:   ineqRows,
		},
	}
	var cOpts *C.SidereonDenseQpOptionsV1
	if options != nil {
		opts := C.sidereon_dense_qp_options_v1_default()
		opts.tolerance = C.double(options.Tolerance)
		opts.max_steps = C.uint64_t(options.MaxSteps)
		cOpts = &opts
	}
	var handle *C.SidereonDenseQp
	var opErr error
	withCThread(func() {
		opErr = statusErrorLocked(uint32(C.sidereon_solve_dense_qp(&cProblem, cOpts, &handle)))
	})
	if opErr != nil {
		return nil, opErr
	}
	return newDenseQP(handle)
}

func (q *DenseQP) Close() error {
	if q == nil {
		return nil
	}
	return q.handle.close()
}

func (q *DenseQP) Summary() (DenseQPSummary, error) {
	if q == nil || q.handle == nil {
		return DenseQPSummary{}, ErrClosed
	}
	var raw C.SidereonDenseQpSummary
	var opErr error
	err := q.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			opErr = statusErrorLocked(uint32(C.sidereon_dense_qp_summary((*C.SidereonDenseQp)(p), &raw)))
		})
		return opErr
	})
	if err != nil {
		return DenseQPSummary{}, err
	}
	return DenseQPSummary{
		Objective: float64(raw.objective),
		Steps:     uint64(raw.steps),
	}, nil
}

// Status returns one of the DenseQPStatus values and refuses any other.
func (q *DenseQP) Status() (uint32, error) {
	if q == nil || q.handle == nil {
		return 0, ErrClosed
	}
	var raw C.uint32_t
	var opErr error
	err := q.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			opErr = statusErrorLocked(uint32(C.sidereon_dense_qp_status((*C.SidereonDenseQp)(p), &raw)))
		})
		return opErr
	})
	if err != nil {
		return 0, err
	}
	return checkedDenseQPStatus(uint32(raw))
}

func checkedDenseQPStatus(status uint32) (uint32, error) {
	switch status {
	case uint32(C.SIDEREON_DENSE_QP_STATUS_OPTIMAL):
		return DenseQPStatusOptimalValue, nil
	case uint32(C.SIDEREON_DENSE_QP_STATUS_RELAXED):
		return DenseQPStatusRelaxedValue, nil
	default:
		return 0, invalidArgument(fmt.Sprintf("unknown dense QP status %d", status))
	}
}

func (q *DenseQP) Values(field uint32) ([]float64, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	return copySurfaceDoubles(q.handle, "dense QP values", func(p unsafe.Pointer, out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_dense_qp_values((*C.SidereonDenseQp)(p), C.uint32_t(field), out, length, written, required)
	})
}

func (q *DenseQP) ActiveSet() ([]DenseQPConstraint, error) {
	if q == nil || q.handle == nil {
		return nil, ErrClosed
	}
	var result []DenseQPConstraint
	var opErr error
	err := q.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_dense_qp_active_set((*C.SidereonDenseQp)(p), nil, 0, &written, &required))); err != nil {
				opErr = err
				return
			}
			count, err := sizeTToInt(required, "dense QP active set required count")
			if err != nil {
				opErr = err
				return
			}
			if _, err := writtenToInt(written, 0, "dense QP active set first-call written count"); err != nil {
				opErr = err
				return
			}
			if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonDenseQpConstraint{})); err != nil {
				opErr = err
				return
			}
			buf := make([]C.SidereonDenseQpConstraint, count)
			outLen, err := cSize(len(buf), "dense QP active set output capacity")
			if err != nil {
				opErr = err
				return
			}
			var outPtr *C.SidereonDenseQpConstraint
			if len(buf) != 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_dense_qp_active_set((*C.SidereonDenseQp)(p), outPtr, outLen, &written, &required))); err != nil {
				opErr = err
				return
			}
			writtenCount, err := validateTwoPassCounts("dense QP active set", len(buf), count, uint64(written), uint64(required))
			if err != nil {
				opErr = err
				return
			}
			result = make([]DenseQPConstraint, writtenCount)
			for index := range result {
				result[index] = DenseQPConstraint{
					Kind:  uint32(buf[index].kind),
					Index: uint64(buf[index].index),
				}
			}
		})
		return opErr
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func DefaultTRLSSolveOptions() (TRLSSolveOptions, error) {
	raw := C.sidereon_trls_solve_options_v1_default()
	return TRLSSolveOptions{
		Subproblem:      uint32(raw.subproblem),
		DiffStep:        uint32(raw.diff_step),
		DiffStepScaling: uint32(raw.diff_step_scaling),
		DiffStepScalar:  float64(raw.diff_step_scalar),
	}, nil
}

func SolveTRLSWithOptions(value NativeTRLSProblem, options *TRLSSolveOptions, dropOne bool) (any, error) {
	problem, pointers, err := nativeTRLSProblem(value)
	if err != nil {
		return nil, err
	}
	defer func() {
		for _, p := range pointers {
			if p != nil {
				C.free(p)
			}
		}
	}()
	var cOpts *C.SidereonTrlsSolveOptionsV1
	var stepPtr unsafe.Pointer
	if options != nil {
		opts := C.sidereon_trls_solve_options_v1_default()
		opts.subproblem = C.uint32_t(options.Subproblem)
		opts.diff_step = C.uint32_t(options.DiffStep)
		opts.diff_step_scaling = C.uint32_t(options.DiffStepScaling)
		opts.diff_step_scalar = C.double(options.DiffStepScalar)
		if len(options.DiffStepValues) > 0 {
			var stepLen C.size_t
			stepPtr, stepLen, err = cFloats(options.DiffStepValues, "TRLS diff step values")
			if err != nil {
				return nil, err
			}
			defer C.free(stepPtr)
			opts.diff_step_values = (*C.double)(stepPtr)
			opts.diff_step_len = stepLen
		}
		cOpts = &opts
	}
	var solution *C.SidereonTrlsSolution
	var drop *C.SidereonTrlsDropOne
	var opErr error
	withCThread(func() {
		if dropOne {
			opErr = statusErrorLocked(uint32(C.sidereon_solve_data_problem_drop_one_with_options(&problem, cOpts, &drop)))
		} else {
			opErr = statusErrorLocked(uint32(C.sidereon_solve_data_problem_with_options(&problem, cOpts, &solution)))
		}
	})
	if opErr != nil {
		return nil, opErr
	}
	if dropOne {
		return newTRLSDropOne(drop)
	}
	return newTRLSSolution(solution)
}
