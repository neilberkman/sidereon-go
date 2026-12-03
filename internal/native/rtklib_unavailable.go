//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func NewRTKLIBEpoch(_ int64, _ float64) (RTKLIBEpoch, error) { return RTKLIBEpoch{}, ErrUnavailable }
func RTKLIBEpochFromCivil(_, _, _, _, _ int32, _ float64) (RTKLIBEpoch, error) {
	return RTKLIBEpoch{}, ErrUnavailable
}
func RTKLIBEpochCheckedAddSeconds(_ RTKLIBEpoch, _ float64) (RTKLIBEpoch, error) {
	return RTKLIBEpoch{}, ErrUnavailable
}
func RTKLIBEpochSecondsSince(_, _ RTKLIBEpoch) (float64, error) { return 0, ErrUnavailable }
func SP3PositionRTKLIB(_ *SP3, _ string, _ RTKLIBEpoch) (SP3State, error) {
	return SP3State{}, ErrUnavailable
}
func SP3TransmitStateRTKLIB(_ *SP3, _ string, _ RTKLIBEpoch, _ float64) (RTKLIBEpoch, SP3State, error) {
	return RTKLIBEpoch{}, SP3State{}, ErrUnavailable
}
func DefaultRTKLIBSPPOptions() RTKLIBSPPOptions { return RTKLIBSPPOptions{} }
func SolveRTKLIB(_ *BroadcastEphemeris, _ RTKLIBSPPInputs, _ RTKLIBEpoch, _ *RTKLIBSPPOptions) (RTKLIBSPPSolution, error) {
	return RTKLIBSPPSolution{}, ErrUnavailable
}
func AzimuthElevationRTKLIB(_, _ [3]float64) (AzimuthElevationRad, error) {
	return AzimuthElevationRad{}, ErrUnavailable
}
func TryAzimuthElevationRTKLIB(_, _ [3]float64) (AzimuthElevationRad, error) {
	return AzimuthElevationRad{}, ErrUnavailable
}
func DOPRTKLIB(_ []AzimuthElevationRad, _ float64) (Dop, error) { return Dop{}, ErrUnavailable }
