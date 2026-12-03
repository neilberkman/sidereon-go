//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func OrbitParameterFitCorrelation(_ *OrbitParameterFit, _ string, _ string) (OptionalOrbitScalar, error) {
	return OptionalOrbitScalar{}, ErrUnavailable
}

func OrbitParameterFitCovariance(_ *OrbitParameterFit) (OrbitParameterCovariance, error) {
	return OrbitParameterCovariance{}, ErrUnavailable
}

func OrbitParameterFitCovarianceMatrix(_ *OrbitParameterFit, _ bool) ([]float64, error) {
	return nil, ErrUnavailable
}

func OrbitParameterFitEqual(_ *OrbitParameterFit, _ *OrbitParameterFit) (bool, error) {
	return false, ErrUnavailable
}

func OrbitParameterFitForceParameter(_ *OrbitParameterFit, _ string) (EstimatedForceParameter, error) {
	return EstimatedForceParameter{}, ErrUnavailable
}

func OrbitParameterFitParameterName(_ *OrbitParameterFit, _ uint64) (string, error) {
	return "", ErrUnavailable
}

func OrbitParameterFitResiduals(_ *OrbitParameterFit) ([]OrbitRTNResidual, error) {
	return nil, ErrUnavailable
}

func OrbitParameterFitSigma(_ *OrbitParameterFit, _ string) (OptionalOrbitScalar, error) {
	return OptionalOrbitScalar{}, ErrUnavailable
}

func ReadOrbitParameterFitSummary(_ *OrbitParameterFit) (OrbitParameterFitSummary, error) {
	return OrbitParameterFitSummary{}, ErrUnavailable
}

func StateParameterName(_ uint64) (string, error) { return "", ErrUnavailable }

func StateParameterNameCount() uint64 { return 0 }

func OrbitParameterFitOptionsDefault() OrbitParameterFitOptions { return OrbitParameterFitOptions{} }
func FitInertialOrbitParameters([]InertialPositionSample, string, *CartesianState, OrbitParameterFitOptions, *bool) (*OrbitParameterFit, error) {
	return nil, ErrUnavailable
}
func FitSP3ECEFOrbitParameters(*SP3, *IERS2010EarthOrientationProvider, string, *CartesianState, OrbitParameterFitOptions, *bool) (*OrbitParameterFit, error) {
	return nil, ErrUnavailable
}

func OrbitParameterFitForceParameterAt(*OrbitParameterFit, uint64) (EstimatedForceParameter, error) {
	return EstimatedForceParameter{}, ErrUnavailable
}

func DefaultNormalizedQROptions() NormalizedQROptions                 { return NormalizedQROptions{} }
func NormalizedQROptionsEqual(_, _ NormalizedQROptions) (bool, error) { return false, ErrUnavailable }
func DefaultOrbitParameterEstimator() OrbitParameterEstimator         { return OrbitParameterEstimator{} }
func OrbitParameterEstimatorEqual(_, _ OrbitParameterEstimator) (bool, error) {
	return false, ErrUnavailable
}

type FormalOrbitParameterFit struct{}

func (*FormalOrbitParameterFit) Close() error                     { return nil }
func (*FormalOrbitParameterFit) Fit() (*OrbitParameterFit, error) { return nil, ErrUnavailable }
func (*FormalOrbitParameterFit) Evaluations() (uint64, bool, error) {
	return 0, false, ErrUnavailable
}
func (*FormalOrbitParameterFit) Equal(_ *FormalOrbitParameterFit) (bool, error) {
	return false, ErrUnavailable
}
func (*FormalOrbitParameterFit) Covariance() (FormalOrbitParameterCovariance, []float64, []float64, error) {
	return FormalOrbitParameterCovariance{}, nil, nil, ErrUnavailable
}
func (*FormalOrbitParameterFit) Sigma(_ string) (OptionalOrbitScalar, error) {
	return OptionalOrbitScalar{}, ErrUnavailable
}
func (*FormalOrbitParameterFit) Correlation(_, _ string) (OptionalOrbitScalar, error) {
	return OptionalOrbitScalar{}, ErrUnavailable
}
func FitInertialOrbitParametersWithFormalCovariance(_ []InertialPositionSample, _ string, _ *CartesianState, _ OrbitParameterFitOptions, _ *bool) (*FormalOrbitParameterFit, error) {
	return nil, ErrUnavailable
}
func FitSP3ECEFOrbitParametersWithFormalCovariance(_ *SP3, _ *IERS2010EarthOrientationProvider, _ string, _ *CartesianState, _ OrbitParameterFitOptions, _ *bool) (*FormalOrbitParameterFit, error) {
	return nil, ErrUnavailable
}
