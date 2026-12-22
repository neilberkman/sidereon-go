//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type LinearLeastSquares struct{}

type DenseQP struct{}

func DefaultLinearLeastSquaresOptions() (LinearLeastSquaresOptions, error) {
	return LinearLeastSquaresOptions{}, unavailable()
}

func DefaultNNLSOptions() (NNLSOptions, error) {
	return NNLSOptions{}, unavailable()
}

func SolveBVLS(DenseLinearProblem, []float64, []float64, *LinearLeastSquaresOptions) (*LinearLeastSquares, error) {
	return nil, unavailable()
}

func SolveNNLS(DenseLinearProblem, *NNLSOptions) (*LinearLeastSquares, error) {
	return nil, unavailable()
}

func (*LinearLeastSquares) Close() error { return nil }

func (*LinearLeastSquares) Summary() (LinearLeastSquaresSummary, error) {
	return LinearLeastSquaresSummary{}, unavailable()
}

func (*LinearLeastSquares) Values(uint32) ([]float64, error) { return nil, unavailable() }

func (*LinearLeastSquares) ActiveMask() ([]int8, error) { return nil, unavailable() }

func DefaultDenseQPOptions() (DenseQPOptions, error) { return DenseQPOptions{}, unavailable() }

func SolveDenseQP(DenseQPProblem, *DenseQPOptions) (*DenseQP, error) { return nil, unavailable() }

func (*DenseQP) Close() error { return nil }

func (*DenseQP) Summary() (DenseQPSummary, error) { return DenseQPSummary{}, unavailable() }

func (*DenseQP) Status() (uint32, error) { return 0, unavailable() }

func (*DenseQP) Values(uint32) ([]float64, error) { return nil, unavailable() }

func (*DenseQP) ActiveSet() ([]DenseQPConstraint, error) { return nil, unavailable() }

func DefaultTRLSSolveOptions() (TRLSSolveOptions, error) { return TRLSSolveOptions{}, unavailable() }

func SolveTRLSWithOptions(NativeTRLSProblem, *TRLSSolveOptions, bool) (any, error) {
	return nil, unavailable()
}
