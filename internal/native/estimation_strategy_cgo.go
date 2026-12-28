//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import "unsafe"

func (s EstimationStrategy) toC() C.SidereonEstimationStrategy {
	return C.SidereonEstimationStrategy{canonical: C.bool(s.Canonical), technique: C.uint32_t(s.Technique), target: C.uint32_t(s.Target)}
}

func estimationStrategyFromC(call func(*C.SidereonEstimationStrategy) C.enum_SidereonStatus) (EstimationStrategy, error) {
	var out C.SidereonEstimationStrategy
	err := statusCall(func() C.enum_SidereonStatus { return call(&out) })
	return EstimationStrategy{Canonical: bool(out.canonical), Technique: uint32(out.technique), Target: uint32(out.target)}, err
}

// EstimationStrategyReference names the strategy that the solves take by default.
func EstimationStrategyReference(technique uint32) (EstimationStrategy, error) {
	return estimationStrategyFromC(func(out *C.SidereonEstimationStrategy) C.enum_SidereonStatus {
		return C.sidereon_estimation_strategy_reference(C.uint32_t(technique), out)
	})
}

// EstimationStrategyCanonical names the canonical strategy of a technique.
func EstimationStrategyCanonical(technique uint32) (EstimationStrategy, error) {
	return estimationStrategyFromC(func(out *C.SidereonEstimationStrategy) C.enum_SidereonStatus {
		return C.sidereon_estimation_strategy_canonical(C.uint32_t(technique), out)
	})
}

// EstimationStrategyRecipe tells what a strategy consists of.
func EstimationStrategyRecipe(strategy EstimationStrategy) (EstimationRecipe, error) {
	name := strategy.toC()
	var out C.SidereonEstimationRecipe
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_estimation_strategy_recipe(&name, &out) })
	return EstimationRecipe{
		Range: uint32(out._range), Sagnac: uint32(out.sagnac), Frame: uint32(out.frame), Normal: uint32(out.normal),
		Solver: uint32(out.solver), Screen: uint32(out.screen), ResidualNorm: uint32(out.residual_norm),
	}, err
}

func ambiguityPolicyFromC(call func(*C.SidereonEstimationAmbiguityPolicy) C.enum_SidereonStatus) (EstimationAmbiguityPolicy, error) {
	var out C.SidereonEstimationAmbiguityPolicy
	if err := statusCall(func() C.enum_SidereonStatus { return call(&out) }); err != nil {
		return EstimationAmbiguityPolicy{}, err
	}
	fewest, err := sizeTToInt(out.partial_min_ambiguities, "ambiguities of a partial fix")
	return EstimationAmbiguityPolicy{
		Present: bool(out.present), Differencing: uint32(out.differencing), FloatOnlyGating: bool(out.float_only_gating),
		Partial: bool(out.partial), PartialMinAmbiguities: fewest, RatioThreshold: float64(out.ratio_threshold),
	}, err
}

// EstimationStrategyAmbiguityPolicy tells how a strategy resolves integer ambiguities.
func EstimationStrategyAmbiguityPolicy(strategy EstimationStrategy, ratioThreshold float64, partialMinAmbiguities int) (EstimationAmbiguityPolicy, error) {
	fewest, err := checkedNativeSize(partialMinAmbiguities)
	if err != nil {
		return EstimationAmbiguityPolicy{}, err
	}
	name := strategy.toC()
	return ambiguityPolicyFromC(func(out *C.SidereonEstimationAmbiguityPolicy) C.enum_SidereonStatus {
		return C.sidereon_estimation_strategy_ambiguity_policy(&name, C.double(ratioThreshold), fewest, out)
	})
}

// EstimationSequentialAmbiguityPolicy tells how the baseline solve by epochs resolves them.
func EstimationSequentialAmbiguityPolicy(ratioThreshold float64) (EstimationAmbiguityPolicy, error) {
	return ambiguityPolicyFromC(func(out *C.SidereonEstimationAmbiguityPolicy) C.enum_SidereonStatus {
		return C.sidereon_estimation_sequential_ambiguity_policy(C.double(ratioThreshold), out)
	})
}

// SolveSppWithStrategy solves one position under a stated strategy.
func SolveSppWithStrategy(src EphemerisSourceRef, input SppInputsV3, strategy EstimationStrategy, nequickGArithmetic uint32) (*SppSolutionHandle, error) {
	name := strategy.toC()
	return solveSppV3(src, input, func(ref *C.SidereonEphemerisSourceRef, cInput *C.SidereonSppInputsV3, out **C.SidereonSppSolution) C.enum_SidereonStatus {
		return C.sidereon_solve_spp_with_strategy(ref, cInput, &name, C.uint32_t(nequickGArithmetic), out)
	})
}

// SolveSppWithSolver solves one position with a stated solver.
func SolveSppWithSolver(src EphemerisSourceRef, input SppInputsV3, solver, nequickGArithmetic uint32) (*SppSolutionHandle, error) {
	return solveSppV3(src, input, func(ref *C.SidereonEphemerisSourceRef, cInput *C.SidereonSppInputsV3, out **C.SidereonSppSolution) C.enum_SidereonStatus {
		return C.sidereon_solve_spp_with_solver(ref, cInput, C.uint32_t(solver), C.uint32_t(nequickGArithmetic), out)
	})
}

// SolveRtkFloatWithStrategy solves a float baseline under a stated strategy.
func SolveRtkFloatWithStrategy(config RtkFloatConfig, strategy EstimationStrategy) (*RtkFloatSolution, error) {
	name := strategy.toC()
	return solveRtkFloat(config, func(config *C.SidereonRtkFloatConfig, out **C.SidereonRtkFloatSolution) C.enum_SidereonStatus {
		return C.sidereon_solve_rtk_float_with_strategy(config, &name, out)
	})
}

// SolveRtkFixedWithStrategy solves a fixed baseline under a stated strategy.
func SolveRtkFixedWithStrategy(config RtkFixedConfig, strategy EstimationStrategy) (*RtkFixedSolution, error) {
	name := strategy.toC()
	return solveRtkFixed(config, func(config *C.SidereonRtkFixedConfig, out **C.SidereonRtkFixedSolution) C.enum_SidereonStatus {
		return C.sidereon_solve_rtk_fixed_with_strategy(config, &name, out)
	})
}

// SolvePppFloatWithStrategy solves a float point position under a stated strategy.
func SolvePppFloatWithStrategy(src EphemerisSourceRef, config PppFloatConfig, strategy EstimationStrategy) (*PppFloatSolution, error) {
	name := strategy.toC()
	return solvePppFloat(src, config, func(ref *C.SidereonEphemerisSourceRef, config *C.SidereonPppFloatConfigV2, tables *C.SidereonPppCorrectionLookup, out **C.SidereonPppFloatSolution) C.enum_SidereonStatus {
		return C.sidereon_solve_ppp_float_with_strategy(ref, config, tables, &name, out)
	})
}

// SolvePppFixedWithStrategy fixes the ambiguities under a stated strategy.
func SolvePppFixedWithStrategy(src EphemerisSourceRef, floatSolution *PppFloatSolution, config PppFixedConfig, strategy EstimationStrategy) (*PppFixedSolution, error) {
	name := strategy.toC()
	return solvePppFixed(src, floatSolution, config, func(ref *C.SidereonEphemerisSourceRef, start *C.SidereonPppFloatSolution, config *C.SidereonPppFixedConfigV2, tables *C.SidereonPppCorrectionLookup, out **C.SidereonPppFixedSolution) C.enum_SidereonStatus {
		return C.sidereon_solve_ppp_fixed_with_strategy(ref, start, config, tables, &name, out)
	})
}

// ResidualDiagnosticsOf judges post-fit residuals. A nil list of weights stands for
// weights of 1, a nil probability for no test.
func ResidualDiagnosticsOf(residualsM, weights []float64, parameterCount int, falseAlarmProbability *float64) (ResidualDiagnostics, error) {
	parameters, err := checkedNativeSize(parameterCount)
	if err != nil {
		return ResidualDiagnostics{}, err
	}
	values, cWeights := doublesToC(residualsM), doublesToC(weights)
	var probability *C.double
	if falseAlarmProbability != nil {
		value := C.double(*falseAlarmProbability)
		probability = &value
	}
	var out C.SidereonResidualDiagnostics
	var normalized []C.double
	err = withCThreadError(func() error {
		var err error
		normalized, err = copyRowsLocked("normalized residuals", func(rows *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_residual_diagnostics(firstRow(values), C.size_t(len(values)), firstRow(cWeights), parameters, probability, &out, rows, length, written, required)
		})
		return err
	})
	if err != nil {
		return ResidualDiagnostics{}, err
	}
	worst, err := sizeTToInt(out.worst_index, "index of the largest residual")
	if err != nil {
		return ResidualDiagnostics{}, err
	}
	result := ResidualDiagnostics{
		NormalizedResiduals: make([]float64, len(normalized)), ParameterCount: parameterCount, DegreesOfFreedom: int(out.degrees_of_freedom),
		WeightedSumSquares: float64(out.weighted_sum_squares), RMSM: float64(out.rms_m), HasWorstIndex: bool(out.has_worst_index), WorstIndex: worst,
		HasReducedChiSquare: bool(out.has_reduced_chi_square), ReducedChiSquare: float64(out.reduced_chi_square),
		HasThreshold: bool(out.has_chi_square_threshold), ChiSquareThreshold: float64(out.chi_square_threshold), Consistent: bool(out.consistent),
	}
	for i, value := range normalized {
		result.NormalizedResiduals[i] = float64(value)
	}
	return result, nil
}

// ValidateSolutionValues applies the limits to the values of a solution.
func ValidateSolutionValues(values SolutionValues, options NativeSolutionValidationOptions) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	residuals, err := allocRows[C.double](alloc, len(values.ResidualsM), "solution residuals")
	if err != nil {
		return err
	}
	for i, value := range values.ResidualsM {
		residuals[i] = C.double(value)
	}
	input := C.SidereonSolutionValues{
		position_ecef_m: vector3C(values.PositionECEFM), residuals_m: firstRow(residuals), residual_count: C.size_t(len(residuals)),
		has_pdop: C.bool(values.HasPDOP), pdop: C.double(values.PDOP), has_single_clock_gdop: C.bool(values.HasSingleClockGDOP), single_clock_gdop: C.double(values.SingleClockGDOP),
	}
	limits := cSolutionValidationOptions(options)
	return statusCall(func() C.enum_SidereonStatus { return C.sidereon_validate_solution_values(&input, &limits) })
}

// DopplerToRangeRate converts a Doppler shift into a range rate.
func DopplerToRangeRate(dopplerHz, carrierHz float64) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_doppler_to_range_rate(C.double(dopplerHz), C.double(carrierHz), &out)
	})
	return float64(out), err
}

// RangeRateToDoppler converts a range rate into a Doppler shift.
func RangeRateToDoppler(rangeRateMPS, carrierHz float64) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_range_rate_to_doppler(C.double(rangeRateMPS), C.double(carrierHz), &out)
	})
	return float64(out), err
}

// Residuals copies the residual rows of a fixed solution.
func (s *PppFixedSolution) Residuals() ([]PppFloatResidual, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []PppFloatResidual
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("PPP fixed residuals", func(out *C.SidereonPppFloatResidual, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_fixed_solution_residuals((*C.SidereonPppFixedSolution)(pointer), out, length, written, required)
			})
			if err != nil {
				return err
			}
			result = make([]PppFloatResidual, len(rows))
			for i, row := range rows {
				index, err := sizeTToInt(row.epoch_index, "PPP residual epoch index")
				if err != nil {
					return err
				}
				result[i] = PppFloatResidual{
					EpochIndex: index, SatelliteID: C.GoString(&row.satellite_id.bytes[0]), AmbiguityID: C.GoString(&row.ambiguity_id.bytes[0]),
					CodeM: float64(row.code_m), PhaseM: float64(row.phase_m), CodeWeight: float64(row.code_weight), PhaseWeight: float64(row.phase_weight),
				}
			}
			return nil
		})
	})
	return result, err
}

// FloatSolution copies the float solution that a fixed one started from.
func (s *PppFixedSolution) FloatSolution() (*PppFloatSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonPppFloatSolution
	if err := s.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_ppp_fixed_solution_float_solution((*C.SidereonPppFixedSolution)(pointer), &out)
		})
	}); err != nil {
		return nil, err
	}
	return newPppFloatSolution(out)
}
