//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeFusionVelocityMatchState struct {
	Epoch              float64
	Position, Velocity [3]float64
}

type NativeFusionVelocityMatchingConfig struct {
	MaxOutageDuration float64
}

type NativeFusionVelocityMatchedTrajectory struct {
	StateCount                                             uint64
	EndpointPositionCorrection, EndpointVelocityCorrection [3]float64
}

type SmoothedFusionTrajectory struct{}

func FusionVelocityMatchOutage([]NativeFusionVelocityMatchState, NativeFusionLooseMeasurement, NativeFusionVelocityMatchingConfig) ([]NativeFusionVelocityMatchState, NativeFusionVelocityMatchedTrajectory, error) {
	return nil, NativeFusionVelocityMatchedTrajectory{}, unavailable()
}
func (*FusionRTSHistory) Smooth() (*SmoothedFusionTrajectory, error) {
	return nil, unavailable()
}
func (*SmoothedFusionTrajectory) Close() error {
	return nil
}
func (*SmoothedFusionTrajectory) Epoch(int) (NativeFusionRTSEpoch, error) {
	return NativeFusionRTSEpoch{}, unavailable()
}
func (*SmoothedFusionTrajectory) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*SmoothedFusionTrajectory) Values(int, uint32) ([]float64, error) {
	return nil, unavailable()
}
