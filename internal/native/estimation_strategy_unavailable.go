//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func EstimationStrategyReference(uint32) (EstimationStrategy, error) {
	return EstimationStrategy{}, unavailable()
}

func EstimationStrategyCanonical(uint32) (EstimationStrategy, error) {
	return EstimationStrategy{}, unavailable()
}

func EstimationStrategyRecipe(EstimationStrategy) (EstimationRecipe, error) {
	return EstimationRecipe{}, unavailable()
}

func EstimationStrategyAmbiguityPolicy(EstimationStrategy, float64, int) (EstimationAmbiguityPolicy, error) {
	return EstimationAmbiguityPolicy{}, unavailable()
}

func EstimationSequentialAmbiguityPolicy(float64) (EstimationAmbiguityPolicy, error) {
	return EstimationAmbiguityPolicy{}, unavailable()
}

func SolveSppWithStrategy(EphemerisSourceRef, SppInputsV3, EstimationStrategy, uint32) (*SppSolutionHandle, error) {
	return nil, unavailable()
}

func SolveSppWithSolver(EphemerisSourceRef, SppInputsV3, uint32, uint32) (*SppSolutionHandle, error) {
	return nil, unavailable()
}

func SolveRtkFloatWithStrategy(RtkFloatConfig, EstimationStrategy) (*RtkFloatSolution, error) {
	return nil, unavailable()
}

func SolveRtkFixedWithStrategy(RtkFixedConfig, EstimationStrategy) (*RtkFixedSolution, error) {
	return nil, unavailable()
}

func SolvePppFloatWithStrategy(EphemerisSourceRef, PppFloatConfig, EstimationStrategy) (*PppFloatSolution, error) {
	return nil, unavailable()
}

func SolvePppFixedWithStrategy(EphemerisSourceRef, *PppFloatSolution, PppFixedConfig, EstimationStrategy) (*PppFixedSolution, error) {
	return nil, unavailable()
}

func ResidualDiagnosticsOf([]float64, []float64, int, *float64) (ResidualDiagnostics, error) {
	return ResidualDiagnostics{}, unavailable()
}

func ValidateSolutionValues(SolutionValues, NativeSolutionValidationOptions) error {
	return unavailable()
}

func DopplerToRangeRate(float64, float64) (float64, error) {
	return 0, unavailable()
}

func RangeRateToDoppler(float64, float64) (float64, error) {
	return 0, unavailable()
}

func (*PppFixedSolution) Residuals() ([]PppFloatResidual, error) {
	return nil, unavailable()
}

func (*PppFixedSolution) FloatSolution() (*PppFloatSolution, error) {
	return nil, unavailable()
}
