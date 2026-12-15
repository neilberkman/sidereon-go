//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppVelocityRobustConfig struct {
	HuberK       float64
	ScaleFloorMS float64
	MaxOuter     int
	OuterTolMS   float64
}

type PppVelocityConfig struct {
	MinimumObservations int
	Robust              *PppVelocityRobustConfig
}

type PppReceiverVelocityState struct {
	PositionM    [3]float64
	VelocityMS   [3]float64
	ClockDriftMS float64
}

type PppVelocityObservation struct {
	SatelliteID           string
	SatellitePositionM    [3]float64
	SatelliteVelocityMS   [3]float64
	MeasuredRangeRateMS   float64
	SigmaMS               float64
	SatelliteClockDriftMS float64
}

type PppRangeRatePrediction struct {
	LOSUnit     [3]float64
	RangeRateMS float64
}

type PppVelocitySolutionValues struct {
	VelocityMS       [3]float64
	ClockDriftMS     float64
	ResidualRMSMS    float64
	RobustIterations int
	HasRobustScale   bool
	RobustScaleMS    float64
}

type PppVelocitySolution struct{}

func PppVelocityRobustConfigInit() (PppVelocityRobustConfig, error) {
	return PppVelocityRobustConfig{}, unavailable()
}
func PppVelocityConfigInit() (PppVelocityConfig, error) {
	return PppVelocityConfig{}, unavailable()
}
func PppReceiverVelocityStateStationaryAt([3]float64) (PppReceiverVelocityState, error) {
	return PppReceiverVelocityState{}, unavailable()
}
func PppPredictRangeRateMS(PppVelocityObservation, PppReceiverVelocityState) (PppRangeRatePrediction, error) {
	return PppRangeRatePrediction{}, unavailable()
}
func SolvePppVelocityLeastSquares([]PppVelocityObservation, [3]float64, PppVelocityConfig) (*PppVelocitySolution, error) {
	return nil, unavailable()
}
func (*PppVelocitySolution) Close() error {
	return nil
}
func (*PppVelocitySolution) DownweightedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
func (*PppVelocitySolution) Equal(*PppVelocitySolution) (bool, error) {
	return false, unavailable()
}
func (*PppVelocitySolution) UsedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
func (*PppVelocitySolution) Values() (PppVelocitySolutionValues, error) {
	return PppVelocitySolutionValues{}, unavailable()
}
