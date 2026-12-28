//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeCompareEpoch struct {
	BroadcastTJ2000S       float64
	PreciseJDWhole         float64
	PreciseJDFraction      float64
	PrecisePlusJDWhole     float64
	PrecisePlusJDFraction  float64
	PreciseMinusJDWhole    float64
	PreciseMinusJDFraction float64
}

type NativeCompareWindow struct {
	BroadcastWindowStartJ2000S float64
	BroadcastWindowEndJ2000S   float64
	PreciseStartJDWhole        float64
	PreciseStartJDFraction     float64
	StepS                      float64
	VelocityHalfS              float64
}

type NativeCompareStats struct {
	Count                          int
	Orbit3DRMSM, Orbit3DMaxM       float64
	RadialRMSM, RadialMaxM         float64
	AlongRMSM, AlongMaxM           float64
	CrossRMSM, CrossMaxM           float64
	ClockRMSM, ClockMaxM           float64
	ClockDatumRMSM, ClockDatumMaxM float64
}

type BroadcastComparison struct{}

type NativeConstellationConstants struct {
	GMM3PerS2, OmegaERadPerS, DTRF float64
}

type NativeClockOffset struct {
	ClockPolynomialS, RelativisticS, GroupDelayS, TotalS float64
}

type NativeOrbitState struct {
	A, N0, N, TK, MK, EccentricAnomaly                                           float64
	KeplerIterations                                                             int
	SinE, CosE, Nu, Phi, S2, C2, DU, DR, DI, U, R, I, XP, YP, OmegaK, XM, YM, ZM float64
}

type NativeSatelliteState struct {
	Orbit NativeOrbitState
	Clock NativeClockOffset
}

type NativeSppDopplerObservation struct {
	SatelliteID                                 string
	DopplerHz, CarrierHz, SatelliteClockDriftSS float64
}

type NativeSppDopplerVelocity struct {
	VelocityMPerS            [3]float64
	ClockDriftSPerS          float64
	SpeedMPerS               float64
	StateCovariance          [16]float64
	UsedSatelliteCount       int
	UsedSatelliteIDs         []string
	ExtrapolatedSatelliteIDs []string
	ResidualsMPerS           []float64
}

type NativeSppDopplerResult struct {
	Receiver          SPPSolution
	HasVelocity       bool
	VelocityErrorKind uint32
	VelocityError     *EngineError
	Velocity          *NativeSppDopplerVelocity
}

func CompareBroadcast(*BroadcastEphemeris, *SP3, []string, []NativeCompareEpoch, float64) (*BroadcastComparison, error) {
	return nil, unavailable()
}
func CompareBroadcastWindow(*BroadcastEphemeris, *SP3, []string, NativeCompareWindow, uint64) (*BroadcastComparison, error) {
	return nil, unavailable()
}
func EccentricAnomaly(float64, float64) (float64, int, error) {
	return 0, 0, unavailable()
}
func BroadcastSatelliteClockOffset(NativeClockPolynomial, NativeConstellationConstants, NativeKeplerianElements, float64, float64, float64) (NativeClockOffset, error) {
	return NativeClockOffset{}, unavailable()
}
func BroadcastSatellitePosition(NativeKeplerianElements, NativeConstellationConstants, float64, bool) (NativeOrbitState, error) {
	return NativeOrbitState{}, unavailable()
}
func BroadcastSatelliteState(NativeKeplerianElements, NativeClockPolynomial, NativeConstellationConstants, float64, float64, bool) (NativeSatelliteState, error) {
	return NativeSatelliteState{}, unavailable()
}
func SelectSP3([]*SP3, float64, StalenessPolicy) (*SP3, NativeStalenessMetadata, error) {
	return nil, NativeStalenessMetadata{}, unavailable()
}
func SelectSP3OverRange([]*SP3, float64, float64, StalenessPolicy) (*SP3, NativeStalenessMetadata, error) {
	return nil, NativeStalenessMetadata{}, unavailable()
}
func (*BroadcastComparison) Close() error {
	return nil
}
func (*BroadcastComparison) Overall() (NativeCompareStats, error) {
	return NativeCompareStats{}, unavailable()
}
func (*BroadcastComparison) Satellite(int) (string, NativeCompareStats, error) {
	return "", NativeCompareStats{}, unavailable()
}
func (*BroadcastComparison) SatelliteCount() (int, error) {
	return 0, unavailable()
}
func (*BroadcastEphemeris) SolveBroadcast(SPPConfig) (SPPSolution, error) {
	return SPPSolution{}, unavailable()
}
func (*BroadcastEphemeris) SolveBroadcastWithDopplerVelocity(SPPConfig, []NativeSppDopplerObservation) (NativeSppDopplerResult, error) {
	return NativeSppDopplerResult{}, unavailable()
}
