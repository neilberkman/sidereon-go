//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeTRLSProblem struct {
	Kind             uint32
	A, B, T, Y, X0   []float64
	M, N, Degree     uint64
	Loss             uint32
	FScale           float64
	XScaleMode       uint32
	XScaleValues     []float64
	MaxNFEV          int64
	FTOL, XTOL, GTOL float64
	Backend          uint32
}

type TRLSSolution struct{}

type TRLSDropOne struct{}

type NativeTRLSSummary struct {
	Cost, Optimality float64
	NFEV, NJEV       uint64
	Status           int32
	Success          bool
	N, M             uint64
}

func DefaultTRLSProblem(uint32) (NativeTRLSProblem, error) {
	return NativeTRLSProblem{}, unavailable()
}
func SolveTRLS(NativeTRLSProblem, bool) (any, error) {
	return nil, unavailable()
}
func (*TRLSDropOne) BaseSummary() (NativeTRLSSummary, error) {
	return NativeTRLSSummary{}, unavailable()
}
func (*TRLSDropOne) Close() error {
	return nil
}
func (*TRLSDropOne) Count() (int, error) {
	return 0, unavailable()
}
func (*TRLSDropOne) Summary(int) (NativeTRLSSummary, error) {
	return NativeTRLSSummary{}, unavailable()
}
func (*TRLSDropOne) Values() ([]float64, error) {
	return nil, unavailable()
}
func (*TRLSDropOne) X(int) ([]float64, error) {
	return nil, unavailable()
}
func (*TRLSSolution) Close() error {
	return nil
}
func (*TRLSSolution) Summary() (NativeTRLSSummary, error) {
	return NativeTRLSSummary{}, unavailable()
}
func (*TRLSSolution) Values(uint32) ([]float64, error) {
	return nil, unavailable()
}
