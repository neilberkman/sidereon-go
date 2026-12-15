//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppFloatResidual struct {
	EpochIndex  int
	SatelliteID string
	AmbiguityID string
	CodeM       float64
	PhaseM      float64
	CodeWeight  float64
	PhaseWeight float64
}

type PppResidualIonosphere struct {
	AmbiguityID string
	ValueM      float64
}

func (*PppFixedSolution) Equal(*PppFixedSolution) (bool, error) {
	return false, unavailable()
}
func (*PppFixedSolution) PosteriorVarianceFactor() (float64, error) {
	return 0, unavailable()
}
func (*PppFixedSolution) PosteriorVarianceFactorEstimated() (bool, error) {
	return false, unavailable()
}
func (*PppFixedSolution) ResidualIonosphere() ([]PppResidualIonosphere, error) {
	return nil, unavailable()
}
func (*PppFloatSolution) DecorrelationTimeEpochs() (float64, error) {
	return 0, unavailable()
}
func (*PppFloatSolution) Equal(*PppFloatSolution) (bool, error) {
	return false, unavailable()
}
func (*PppFloatSolution) PosteriorVarianceFactor() (float64, error) {
	return 0, unavailable()
}
func (*PppFloatSolution) PosteriorVarianceFactorEstimated() (bool, error) {
	return false, unavailable()
}
func (*PppFloatSolution) ResidualIonosphere() ([]PppResidualIonosphere, error) {
	return nil, unavailable()
}
func (*PppFloatSolution) Residuals() ([]PppFloatResidual, error) {
	return nil, unavailable()
}
