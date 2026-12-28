//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func FusionCovarianceIsPSD([]float64, int) (bool, error) {
	return false, unavailable()
}

func FusionCovarianceReprojectPSD([]float64, int) ([]float64, error) {
	return nil, unavailable()
}

func FusionSystemMatrix(NativeFusionNavState, uint32, [3]float64, [3]float64, NativeFusionIMUSpec, *[9]float64) ([]float64, error) {
	return nil, unavailable()
}

func FusionTransitionMatrix([]float64, int, float64) ([]float64, error) {
	return nil, unavailable()
}

func FusionProcessNoise(NativeFusionIMUSpec, uint32, float64) ([]float64, error) {
	return nil, unavailable()
}

func FusionPredictCovariance([]float64, []float64, []float64, int) ([]float64, error) {
	return nil, unavailable()
}

func FusionJosephUpdate([]float64, int, []float64, int, []float64, []float64) ([]float64, error) {
	return nil, unavailable()
}

func FusionApplyErrorState(NativeFusionNavState, []float64) (NativeFusionNavState, error) {
	return NativeFusionNavState{}, unavailable()
}

func (*FusionFilter) FilterState() (FusionFilterState, error) {
	return FusionFilterState{}, unavailable()
}

func NewFusionFilterFromState(FusionFilterState, NativeFusionConfig) (*FusionFilter, error) {
	return nil, unavailable()
}

func CorrectFusionState(FusionFilterState, FusionCorrection, FusionCorrectionOptions, bool) (FusionFilterState, FusionCorrectionReport, error) {
	return FusionFilterState{}, FusionCorrectionReport{}, unavailable()
}

func (*FusionFilter) LastCorrection() (FusionCorrectionReport, error) {
	return FusionCorrectionReport{}, unavailable()
}

func (*FusionFilter) StateJSON() ([]byte, error) {
	return nil, unavailable()
}

func (*FusionFilter) RestoreJSON([]byte) error {
	return unavailable()
}

func (*FusionRTSHistory) State(int, bool) (NativeFusionState, error) {
	return NativeFusionState{}, unavailable()
}

func (*FusionRTSHistory) Covariance(int, bool) ([]float64, error) {
	return nil, unavailable()
}

func (*SmoothedFusionTrajectory) State(int) (NativeFusionState, error) {
	return NativeFusionState{}, unavailable()
}
