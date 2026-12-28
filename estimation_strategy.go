package sidereon

import "sidereon.dev/go/v4/internal/native"

// EstimationTechnique is what a strategy estimates.
type EstimationTechnique uint32

const (
	// EstimationTechniqueSPP is a single-point position.
	EstimationTechniqueSPP EstimationTechnique = iota
	// EstimationTechniqueRTK is a baseline from double differences.
	EstimationTechniqueRTK
	// EstimationTechniquePPP is a precise point position.
	EstimationTechniquePPP
)

// EstimationTarget is the program whose results a reference strategy reproduces.
type EstimationTarget uint32

const (
	// EstimationTargetSkyfield is Skyfield, for single-point positions.
	EstimationTargetSkyfield EstimationTarget = iota
	// EstimationTargetRTKLIB is RTKLIB, for baselines.
	EstimationTargetRTKLIB
	// EstimationTargetSciPy is SciPy. No technique has this strategy; it is refused.
	EstimationTargetSciPy
	// EstimationTargetPPPOracle is the frozen results of the engine, for precise
	// point positions.
	EstimationTargetPPPOracle
	// EstimationTargetOwnedDeterministic is the engine's own solver with operations
	// in a fixed order, for single-point positions.
	EstimationTargetOwnedDeterministic
)

// EstimationRange is how the transmission time and the range of a satellite are
// formed.
type EstimationRange uint32

const (
	// EstimationRangeRTKLIBSatpossPseudorange takes the transmission time from the
	// pseudorange, as RTKLIB places it.
	EstimationRangeRTKLIBSatpossPseudorange EstimationRange = iota
	// EstimationRangeSPPMeasuredPseudorangeFixedIter takes a fixed number of
	// light-time steps from the measured pseudorange.
	EstimationRangeSPPMeasuredPseudorangeFixedIter
	// EstimationRangeObservableRoundedMicrosecondFixedIter takes a fixed number of
	// light-time steps, rounded to a microsecond.
	EstimationRangeObservableRoundedMicrosecondFixedIter
	// EstimationRangeRTKProvidedTxFirstOrderSagnac takes the stated satellite
	// positions with the first-order correction for the rotation of the Earth.
	EstimationRangeRTKProvidedTxFirstOrderSagnac
	// EstimationRangeCanonicalLightTimeClosedFormSagnac iterates the light time
	// until it settles, with the rotation of the Earth in closed form.
	EstimationRangeCanonicalLightTimeClosedFormSagnac
)

// EstimationSagnac is how the rotation of the Earth during the flight of the
// signal enters.
type EstimationSagnac uint32

const (
	// EstimationSagnacClosedFormZRotation rotates the satellite position about the
	// axis of the Earth.
	EstimationSagnacClosedFormZRotation EstimationSagnac = iota
	// EstimationSagnacRTKLIBFirstOrderScalar is the first-order range correction of
	// RTKLIB.
	EstimationSagnacRTKLIBFirstOrderScalar
	// EstimationSagnacOff leaves the rotation out.
	EstimationSagnacOff
)

// EstimationFrame is how the local frame at the receiver is formed.
type EstimationFrame uint32

const (
	// EstimationFrameSPPSkyfieldAUThreeIter forms the geodetic position by three
	// steps in astronomical units, as Skyfield does.
	EstimationFrameSPPSkyfieldAUThreeIter EstimationFrame = iota
	// EstimationFrameDOPENURotation takes east, north and up as for a DOP.
	EstimationFrameDOPENURotation
	// EstimationFrameCanonicalWGS84 takes the geodetic position on WGS84 in metres.
	EstimationFrameCanonicalWGS84
)

// EstimationNormal is how the normal equations are formed.
type EstimationNormal uint32

const (
	// EstimationNormalSPPWeightedResidualFiniteDifference takes weighted residuals
	// with finite differences.
	EstimationNormalSPPWeightedResidualFiniteDifference EstimationNormal = iota
	// EstimationNormalRTKDoubleDifferenceBlockFirstTie takes blocks of double
	// differences and the first of equal pivots.
	EstimationNormalRTKDoubleDifferenceBlockFirstTie
	// EstimationNormalPPPDenseLastTie takes a dense matrix and the last of equal
	// pivots.
	EstimationNormalPPPDenseLastTie
	// EstimationNormalCanonicalSquareRoot takes the square root of the information
	// matrix.
	EstimationNormalCanonicalSquareRoot
)

// SolverRecipe is the linear solver of an estimation.
type SolverRecipe uint32

const (
	// SolverRecipeOwnedDeterministicTRF is trust-region least squares with
	// operations in a fixed order and an own Gaussian elimination. The bits are the
	// same on every platform.
	SolverRecipeOwnedDeterministicTRF SolverRecipe = iota
	// SolverRecipeNalgebraTRFLegacy is trust-region least squares with the LU
	// factorization of release 4.2.0.
	SolverRecipeNalgebraTRFLegacy
	// SolverRecipeFlatGaussianFirstTie is a Gaussian elimination that takes the
	// first of equal pivots, for baselines.
	SolverRecipeFlatGaussianFirstTie
	// SolverRecipeDenseGaussianLastTie is a Gaussian elimination that takes the last
	// of equal pivots, for precise point positions.
	SolverRecipeDenseGaussianLastTie
	// SolverRecipeSciPyHostLAPACKReference is the trust-region step of SciPy on
	// portable kernels.
	SolverRecipeSciPyHostLAPACKReference
	// SolverRecipeOwnedDeterministicCholesky is a Cholesky factorization with
	// operations in a fixed order, for baselines and precise point positions.
	SolverRecipeOwnedDeterministicCholesky
)

// EstimationScreen is the check of the residuals that belongs to a strategy.
type EstimationScreen uint32

const (
	// EstimationScreenRAIMChiSquare is the chi-square test of a single-point position.
	EstimationScreenRAIMChiSquare EstimationScreen = iota
	// EstimationScreenRTKFixedResidualValidation checks the residuals of a fixed
	// baseline.
	EstimationScreenRTKFixedResidualValidation
	// EstimationScreenPPPFloatLeaveOneOut leaves out one observation of a precise
	// point position at a time.
	EstimationScreenPPPFloatLeaveOneOut
)

// EstimationResidualNorm is how a check of the residuals normalizes them.
type EstimationResidualNorm uint32

const (
	// EstimationResidualNormNone does not normalize them one by one.
	EstimationResidualNormNone EstimationResidualNorm = iota
	// EstimationResidualNormRTKInverseSigmaResidual divides a residual by its
	// standard deviation.
	EstimationResidualNormRTKInverseSigmaResidual
	// EstimationResidualNormPPPInverseSigmaMagnitude divides the magnitude of a
	// residual by its standard deviation.
	EstimationResidualNormPPPInverseSigmaMagnitude
)

// EstimationDifferencing tells which differences the integer ambiguities belong
// to.
type EstimationDifferencing uint32

const (
	// EstimationDifferencingDoubleDifferencePerSystemReference stands for double
	// differences with one reference satellite for each constellation.
	EstimationDifferencingDoubleDifferencePerSystemReference EstimationDifferencing = iota
	// EstimationDifferencingUndifferenced stands for no differences.
	EstimationDifferencingUndifferenced
)

// EstimationStrategy names a strategy. ReferenceEstimationStrategy and
// CanonicalEstimationStrategy return those of a technique.
type EstimationStrategy struct {
	// Canonical states the canonical model: the most rigorous one, which reproduces
	// no other program.
	Canonical bool
	Technique EstimationTechnique
	// Target is the program whose results the strategy reproduces. A canonical
	// strategy has none and refuses a target other than zero.
	Target EstimationTarget
}

// EstimationRecipe tells what a strategy consists of.
type EstimationRecipe struct {
	Range        EstimationRange
	Sagnac       EstimationSagnac
	Frame        EstimationFrame
	Normal       EstimationNormal
	Solver       SolverRecipe
	Screen       EstimationScreen
	ResidualNorm EstimationResidualNorm
}

// EstimationAmbiguityPolicy tells how a strategy resolves integer ambiguities.
type EstimationAmbiguityPolicy struct {
	// Present reports whether the technique has integer ambiguities at all. A
	// single-point position has none, and the other fields are zero.
	Present      bool
	Differencing EstimationDifferencing
	// FloatOnlyGating reports whether constellations can be left out of the integer
	// search.
	FloatOnlyGating bool
	// Partial reports whether a part of the ambiguities may be fixed, and
	// PartialMinAmbiguities is the fewest of such a part.
	Partial               bool
	PartialMinAmbiguities int
	// RatioThreshold is the least ratio that accepts an integer solution; 0 where there is
	// no ratio test.
	RatioThreshold float64
}

func publicEstimationStrategy(value native.EstimationStrategy, err error) (EstimationStrategy, error) {
	return EstimationStrategy{Canonical: value.Canonical, Technique: EstimationTechnique(value.Technique), Target: EstimationTarget(value.Target)}, publicError(err)
}

func nativeEstimationStrategy(value EstimationStrategy) native.EstimationStrategy {
	return native.EstimationStrategy{Canonical: value.Canonical, Technique: uint32(value.Technique), Target: uint32(value.Target)}
}

func publicAmbiguityPolicy(value native.EstimationAmbiguityPolicy, err error) (EstimationAmbiguityPolicy, error) {
	return EstimationAmbiguityPolicy{Present: value.Present, Differencing: EstimationDifferencing(value.Differencing), FloatOnlyGating: value.FloatOnlyGating, Partial: value.Partial, PartialMinAmbiguities: value.PartialMinAmbiguities, RatioThreshold: value.RatioThreshold}, publicError(err)
}

// ReferenceEstimationStrategy returns the strategy that the solves of a
// technique take without a stated one.
func ReferenceEstimationStrategy(technique EstimationTechnique) (EstimationStrategy, error) {
	return publicEstimationStrategy(native.EstimationStrategyReference(uint32(technique)))
}

// CanonicalEstimationStrategy returns the canonical strategy of a technique.
func CanonicalEstimationStrategy(technique EstimationTechnique) (EstimationStrategy, error) {
	return publicEstimationStrategy(native.EstimationStrategyCanonical(uint32(technique)))
}

// Recipe tells what the strategy consists of. A name that the engine has no
// strategy for is refused.
func (strategy EstimationStrategy) Recipe() (EstimationRecipe, error) {
	value, err := native.EstimationStrategyRecipe(nativeEstimationStrategy(strategy))
	return EstimationRecipe{
		Range: EstimationRange(value.Range), Sagnac: EstimationSagnac(value.Sagnac), Frame: EstimationFrame(value.Frame), Normal: EstimationNormal(value.Normal),
		Solver: SolverRecipe(value.Solver), Screen: EstimationScreen(value.Screen), ResidualNorm: EstimationResidualNorm(value.ResidualNorm),
	}, publicError(err)
}

// AmbiguityPolicy tells how the strategy resolves integer ambiguities with a
// ratio threshold and, for a baseline, the fewest ambiguities of a part that may
// be fixed. A ratio threshold of 0 turns the ratio test off; one between 0 and 1 is
// refused.
func (strategy EstimationStrategy) AmbiguityPolicy(ratioThreshold float64, partialMinAmbiguities int) (EstimationAmbiguityPolicy, error) {
	return publicAmbiguityPolicy(native.EstimationStrategyAmbiguityPolicy(nativeEstimationStrategy(strategy), ratioThreshold, partialMinAmbiguities))
}

// SequentialAmbiguityPolicy tells how RTKFilter and SolveRTKArc, which take one
// epoch at a time, resolve integer ambiguities with a ratio threshold: 0, which turns
// the ratio test off, or at least 1.
func SequentialAmbiguityPolicy(ratioThreshold float64) (EstimationAmbiguityPolicy, error) {
	return publicAmbiguityPolicy(native.EstimationSequentialAmbiguityPolicy(ratioThreshold))
}

func solveSPPWith(source EphemerisSource, input SPPInputsV3, nequickGArithmetic NequickGArithmetic, solve func(native.EphemerisSourceRef, native.SppInputsV3) (*native.SppSolutionHandle, error)) (*SPPSolutionHandle, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	inputs, err := nativeSppV3(input)
	if err != nil {
		return nil, publicError(err)
	}
	if err := checkArithmetic(nequickGArithmetic, input); err != nil {
		return nil, err
	}
	handle, err := solve(src, inputs)
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPSolutionHandle{handle: handle}, nil
}

// SolveSPPWithStrategy solves one position over any ephemeris source under a
// stated strategy. nequickGArithmetic follows SolveSPPV3WithNequickGArithmetic.
func SolveSPPWithStrategy(source EphemerisSource, input SPPInputsV3, strategy EstimationStrategy, nequickGArithmetic NequickGArithmetic) (*SPPSolutionHandle, error) {
	return solveSPPWith(source, input, nequickGArithmetic, func(src native.EphemerisSourceRef, inputs native.SppInputsV3) (*native.SppSolutionHandle, error) {
		return native.SolveSppWithStrategy(src, inputs, nativeEstimationStrategy(strategy), uint32(nequickGArithmetic))
	})
}

// SolveSPPWithSolver solves one position over any ephemeris source with a stated
// solver; SolveSPPV3 solves the normal equations of RTKLIB instead.
//
// Each new selection of satellites is solved by trust-region least squares, and
// a selection that holds takes weighted least-squares steps until one is shorter
// than 1e-4 m. SolverRecipeOwnedDeterministicTRF, SolverRecipeNalgebraTRFLegacy
// and SolverRecipeSciPyHostLAPACKReference choose the trust-region step; the
// others take the step of MINPACK. nequickGArithmetic follows
// SolveSPPV3WithNequickGArithmetic.
func SolveSPPWithSolver(source EphemerisSource, input SPPInputsV3, solver SolverRecipe, nequickGArithmetic NequickGArithmetic) (*SPPSolutionHandle, error) {
	return solveSPPWith(source, input, nequickGArithmetic, func(src native.EphemerisSourceRef, inputs native.SppInputsV3) (*native.SppSolutionHandle, error) {
		return native.SolveSppWithSolver(src, inputs, uint32(solver), uint32(nequickGArithmetic))
	})
}

// SolveRTKFloatWithStrategy is SolveRTKFloat under a stated strategy.
func SolveRTKFloatWithStrategy(config RTKFloatConfig, strategy EstimationStrategy) (*RTKFloatSolution, error) {
	handle, err := native.SolveRtkFloatWithStrategy(nativeRTKFloatConfig(config), nativeEstimationStrategy(strategy))
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKFloatSolution{handle: handle}, nil
}

// SolveRTKFixedWithStrategy is SolveRTKFixed under a stated strategy.
func SolveRTKFixedWithStrategy(config RTKFixedConfig, strategy EstimationStrategy) (*RTKFixedSolution, error) {
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	handle, err := native.SolveRtkFixedWithStrategy(nativeRTKFixedConfig(config), nativeEstimationStrategy(strategy))
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKFixedSolution{handle: handle}, nil
}

// SolvePPPFloatWithStrategy is SolvePPPFloat under a stated strategy.
func SolvePPPFloatWithStrategy(source EphemerisSource, config PPPFloatConfig, strategy EstimationStrategy) (*PPPFloatSolution, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	handle, err := native.SolvePppFloatWithStrategy(src, nativePPPFloatConfig(config), nativeEstimationStrategy(strategy))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPFloatSolution{handle: handle}, nil
}

// SolvePPPFixedWithStrategy is SolvePPPFixed under a stated strategy.
func SolvePPPFixedWithStrategy(source EphemerisSource, floatSolution *PPPFloatSolution, config PPPFixedConfig, strategy EstimationStrategy) (*PPPFixedSolution, error) {
	if floatSolution == nil || floatSolution.handle == nil {
		return nil, ErrClosed
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	handle, err := native.SolvePppFixedWithStrategy(src, floatSolution.handle, nativePPPFixedConfig(config), nativeEstimationStrategy(strategy))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPFixedSolution{handle: handle}, nil
}

// ResidualDiagnostics judges the residuals of a solve after the fit.
type ResidualDiagnostics struct {
	// NormalizedResiduals are the residuals times the square roots of their weights.
	NormalizedResiduals []float64
	// ParameterCount is the number of estimated parameters.
	ParameterCount int
	// DegreesOfFreedom is the number of residuals less the parameters; it is
	// negative where there are too few residuals.
	DegreesOfFreedom int
	// WeightedSumSquares is the sum of the squared residuals times their weights.
	WeightedSumSquares float64
	// RMSM is the root mean square of the residuals without weights in metres.
	RMSM float64
	// HasWorstIndex reports whether WorstIndex, the index of the residual that is
	// largest after normalization, is valid.
	HasWorstIndex bool
	WorstIndex    int
	// HasReducedChiSquare reports whether ReducedChiSquare, the weighted sum of
	// squares over the degrees of freedom, is valid. It needs degrees of freedom.
	HasReducedChiSquare bool
	ReducedChiSquare    float64
	// HasChiSquareThreshold reports whether ChiSquareThreshold and Consistent are
	// valid. They need degrees of freedom and a stated probability.
	HasChiSquareThreshold bool
	// ChiSquareThreshold is the limit of the weighted sum of squares, and Consistent
	// reports whether the sum keeps it.
	ChiSquareThreshold float64
	Consistent         bool
}

// ResidualDiagnosticsOf judges post-fit residuals in metres. weights are inverse
// variances, one for each residual; nil stands for weights of 1.
// falseAlarmProbability is the probability of a wrong alarm of the chi-square
// test; nil leaves the test out.
func ResidualDiagnosticsOf(residualsM, weights []float64, parameterCount int, falseAlarmProbability *float64) (ResidualDiagnostics, error) {
	if weights != nil && len(weights) != len(residualsM) {
		return ResidualDiagnostics{}, refusedArgument("weights must have one value for each residual; nil leaves them out")
	}
	value, err := native.ResidualDiagnosticsOf(residualsM, weights, parameterCount, falseAlarmProbability)
	return ResidualDiagnostics{
		NormalizedResiduals: value.NormalizedResiduals, ParameterCount: value.ParameterCount, DegreesOfFreedom: value.DegreesOfFreedom,
		WeightedSumSquares: value.WeightedSumSquares, RMSM: value.RMSM, HasWorstIndex: value.HasWorstIndex, WorstIndex: value.WorstIndex,
		HasReducedChiSquare: value.HasReducedChiSquare, ReducedChiSquare: value.ReducedChiSquare,
		HasChiSquareThreshold: value.HasThreshold, ChiSquareThreshold: value.ChiSquareThreshold, Consistent: value.Consistent,
	}, publicError(err)
}

// SolutionValues are the values of a finished position solution that
// ValidateSolutionValues checks.
type SolutionValues struct {
	// PositionECEFM is the receiver position in Earth-fixed metres.
	PositionECEFM [3]float64
	// ResidualsM are the residuals of the used satellites after the fit.
	ResidualsM []float64
	// HasPDOP reports that PDOP is stated, also when it is zero. Without it the
	// geometry counts as rank deficient, which is refused.
	HasPDOP bool
	PDOP    float64
	// HasSingleClockGDOP reports that SingleClockGDOP is stated, also when it is
	// zero. A limit of the GDOP refuses values without it.
	HasSingleClockGDOP bool
	// SingleClockGDOP is the geometric dilution of precision with one receiver clock.
	SingleClockGDOP float64
}

// SolutionValuesOf returns the values of a solution that ValidateSolutionValues
// checks.
func SolutionValuesOf(solution SPPSolution) SolutionValues {
	values := SolutionValues{PositionECEFM: solution.PositionM, ResidualsM: solution.ResidualsM}
	if solution.DOP != nil {
		values.HasPDOP, values.PDOP = true, solution.DOP.PDOP
	}
	if solution.RTKLIBSingleClockDOP != nil {
		values.HasSingleClockGDOP, values.SingleClockGDOP = true, solution.RTKLIBSingleClockDOP.GDOP
	}
	return values
}

// ValidateSolutionValues checks a finished solution against the limits that a
// solve applies. A solution outside them is an invalid argument, and the error names
// the limit. The zero value of options has the engine's default limits.
func ValidateSolutionValues(values SolutionValues, options SolutionValidationOptions) error {
	values, options = stated(values), solutionValidationOptionsDefaults.complete(options)
	return publicError(native.ValidateSolutionValues(native.SolutionValues(values), native.NativeSolutionValidationOptions{
		HasMaxGDOP: options.HasMaxGDOP, MaxGDOP: options.MaxGDOP, HasMaxPDOP: options.HasMaxPDOP, MaxPDOP: options.MaxPDOP,
		MinPlausibleRadiusM: options.MinPlausibleRadiusM, MaxPlausibleRadiusM: options.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: options.MaxConvergedResidualRMSM,
	}))
}

// DopplerToRangeRate converts a Doppler shift on a carrier, both in hertz, into
// the rate at which the range grows in metres per second.
func DopplerToRangeRate(dopplerHz, carrierHz float64) (float64, error) {
	value, err := native.DopplerToRangeRate(dopplerHz, carrierHz)
	return value, publicError(err)
}

// RangeRateToDoppler converts the rate at which the range grows in metres per
// second into the Doppler shift on a carrier, both in hertz.
func RangeRateToDoppler(rangeRateMPS, carrierHz float64) (float64, error) {
	value, err := native.RangeRateToDoppler(rangeRateMPS, carrierHz)
	return value, publicError(err)
}
