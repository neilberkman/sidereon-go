//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeAlphaBetaState struct {
	Level, Rate float64
}

type NativeAlphaBetaGains struct {
	Alpha, Beta float64
}

type NativeAlphaBetaStep struct {
	Predicted  NativeAlphaBetaState
	Updated    NativeAlphaBetaState
	Innovation float64
}

type NativeScalarKalmanGains struct {
	PositionGain, RateGain float64
}

type NativeResidualMoments struct {
	Mean, Variance, Skewness, KurtosisExcess float64
}

type NativeJarqueBera struct {
	Statistic, PValue float64
}

type NativeShapiroWilk struct {
	W, PValue float64
}

type NativeIlsResult struct {
	FixedStatus         bool
	Ratio               float64
	BestScore           float64
	SecondBestPresent   bool
	SecondBestScore     float64
	CandidatesEvaluated uint64
}

type NativeWTestNoncentrality struct {
	Delta0, Lambda0 float64
}

type NativeWeightEntry struct {
	SatelliteID  string
	ElevationDeg float64
	HasCN0       bool
	CN0DBHz      float64
}

type NativeProcessNoise struct {
	Kind                                      uint32
	RadialKm2S3, TransverseKm2S3, NormalKm2S3 float64
}

type NativeCovarianceTransportSegment struct {
	STM            [6][6]float64
	DTSeconds      float64
	QRotationState NativeCartesianState
}

type NativeCartesianState struct {
	EpochS                  float64
	PositionKm, VelocityKmS [3]float64
}

type NativeBoundedILS struct {
	Radius         int64
	CandidateLimit uint64
}

type NativeFDERaimWeight struct {
	SatelliteID string
	Weight      float64
}

type NativeRaimResult struct {
	FaultDetected           bool
	TestStatistic           float64
	HasThreshold            bool
	Threshold               float64
	HasReducedChiSquare     bool
	ReducedChiSquare        float64
	RMSM                    float64
	DOF                     int64
	Testable                bool
	NormalizedResidualCount uint64
	HasWorstSatellite       bool
	WorstSatellite          string
}

type NativeRaimNormalizedResidual struct {
	SatelliteID        string
	NormalizedResidual float64
}

const (
	PseudorangeVarianceElevationValue    = uint32(0)
	PseudorangeVarianceElevationCN0Value = uint32(1)
	ReducedOrbitCircularSecularValue     = uint32(0)
	ReducedOrbitEccentricSecularValue    = uint32(1)
	ReducedOrbitFrameGCRSValue           = uint32(0)
	ReducedOrbitFrameECEFValue           = uint32(1)
	FusionFilterEKFValue                 = uint32(0)
	FusionFilterUKFValue                 = uint32(1)
	FusionLayoutFifteenValue             = uint32(0)
	FusionLayoutTwentyOneValue           = uint32(1)
	FusionImuGradeMEMSValue              = uint32(0)
	FusionImuGradeTacticalValue          = uint32(1)
	FusionImuGradeNavigationValue        = uint32(2)
	FusionSampleRateValue                = uint32(0)
	FusionSampleIncrementValue           = uint32(1)
	FusionFixSingleValue                 = uint32(0)
	FusionFixFloatValue                  = uint32(1)
	FusionFixFixedValue                  = uint32(2)
	TrlsLinearValue                      = uint32(0)
	TrlsPolynomialValue                  = uint32(1)
	TrlsExponentialValue                 = uint32(2)
	TrlsLossLinearValue                  = uint32(0)
	TrlsLossSoftL1Value                  = uint32(1)
	TrlsLossHuberValue                   = uint32(2)
	TrlsLossCauchyValue                  = uint32(3)
	TrlsLossArctanValue                  = uint32(4)
	TrlsXScaleUnitValue                  = uint32(0)
	TrlsXScaleJacValue                   = uint32(1)
	TrlsXScaleValuesValue                = uint32(2)
	TrlsBackendNativeValue               = uint32(0)
	TrlsBackendHostLAPACKValue           = uint32(1)
	TrackFrameECEFValue                  = uint32(0)
	TrackFrameENUValue                   = uint32(1)
	TrackFrameCallerCartesianValue       = uint32(2)
)

func WTestNoncentrality(float64, float64) (NativeWTestNoncentrality, error) {
	return NativeWTestNoncentrality{}, unavailable()
}
func AlphaBetaSteadyStateGains(float64) (NativeAlphaBetaGains, error) {
	return NativeAlphaBetaGains{}, unavailable()
}
func AlphaBetaFilterStep(NativeAlphaBetaState, float64, float64, NativeAlphaBetaGains) (NativeAlphaBetaStep, error) {
	return NativeAlphaBetaStep{}, unavailable()
}
func ScalarKalmanSteadyStateGains(float64, float64, float64) (NativeScalarKalmanGains, error) {
	return NativeScalarKalmanGains{}, unavailable()
}
func HessianTrace([]float64, int, int) (float64, error) {
	return 0, unavailable()
}
func NormalCovariance([]float64, int, int, float64) ([]float64, error) {
	return nil, unavailable()
}
func ResidualSkewness([]float64, bool) (float64, error) {
	return 0, unavailable()
}
func ResidualKurtosis([]float64, bool, bool) (float64, error) {
	return 0, unavailable()
}
func ResidualMoments([]float64, bool, bool) (NativeResidualMoments, error) {
	return NativeResidualMoments{}, unavailable()
}
func ResidualJarqueBera([]float64) (NativeJarqueBera, error) {
	return NativeJarqueBera{}, unavailable()
}
func ResidualShapiroWilk([]float64) (NativeShapiroWilk, error) {
	return NativeShapiroWilk{}, unavailable()
}
func MadGaussianConsistency() (float64, error) {
	return 0, unavailable()
}
func MadSpread([]float64, float64) (float64, error) {
	return 0, unavailable()
}
func EWMA(float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func EWMAPowerOfTwo(float64, float64, uint32) (float64, error) {
	return 0, unavailable()
}
func CFARMultiplier(uint64, float64) (float64, error) {
	return 0, unavailable()
}
func CFARPFA(uint64, float64) (float64, error) {
	return 0, unavailable()
}
func CFARThreshold(uint64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func CFARFalseAlarmProbability(uint64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func NormalizedInnovation(float64, float64) (float64, error) {
	return 0, unavailable()
}
func WeightVector([]NativeWeightEntry, NativePseudorangeVarianceOptions) ([]float64, []bool, error) {
	return nil, nil, unavailable()
}
func Sigmas([]NativeWeightEntry, NativePseudorangeVarianceOptions) ([]float64, []bool, error) {
	return nil, nil, unavailable()
}
func CovarianceIsSymmetric([3][3]float64) (bool, error) {
	return false, unavailable()
}
func CovarianceIsPositiveSemidefinite([3][3]float64) (bool, error) {
	return false, unavailable()
}
func CovarianceFromJacobian([]float64, int, int, float64) ([]float64, error) {
	return nil, unavailable()
}
func CovarianceTransport([6][6]float64, []NativeCovarianceTransportSegment, NativeProcessNoise) ([][6][6]float64, error) {
	return nil, unavailable()
}
func CovarianceECIToRTN([6][6]float64, NativeCartesianState) ([6][6]float64, error) {
	return [6][6]float64{}, unavailable()
}
func CovarianceRTNToECI([6][6]float64, NativeCartesianState) ([6][6]float64, error) {
	return [6][6]float64{}, unavailable()
}
func LambdaILS([]float64, []float64, int, float64, *NativeBoundedILS) ([]int64, NativeIlsResult, error) {
	return nil, NativeIlsResult{}, unavailable()
}
func RAIM([]string, []float64, []float64, []NativeFDERaimWeight, float64, uint32, bool, int64) (NativeRaimResult, []NativeRaimNormalizedResidual, error) {
	return NativeRaimResult{}, nil, unavailable()
}
