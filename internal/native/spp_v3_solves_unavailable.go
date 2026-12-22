//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func SolveSPPBatchV3(*SP3, []SppInputsV3, bool, bool, NativeSPPSolvePolicy, uint32) (*SPPBatch, error) {
	return nil, unavailable()
}
func SolveSPPBatchV3Serial(*SP3, []SppInputsV3, uint32) (*SPPBatch, error) {
	return nil, unavailable()
}
func SolveSPPV3AtExactEpoch(EphemerisSourceRef, SppInputsV3, *ExactEpoch, uint32) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func SolveSPPWithDopplerV3(*SP3, SppInputsV3, []NativeSppDopplerObservation, *DopplerVelocityOptions, uint32) (NativeSppDopplerResult, error) {
	return NativeSppDopplerResult{}, unavailable()
}
func SolveBroadcastWithDopplerV3(*BroadcastEphemeris, SppInputsV3, []NativeSppDopplerObservation, *DopplerVelocityOptions, uint32) (NativeSppDopplerResult, error) {
	return NativeSppDopplerResult{}, unavailable()
}
func SolveDgnssPositionV3(*SP3, [3]float64, []DgnssCodeObservation, []DgnssCodeObservation, SppInputsV3) (*DgnssSolution, error) {
	return nil, unavailable()
}
func StaticPositionEpochV3Init() (SppInputsV3, error) { return SppInputsV3{}, unavailable() }
func SolveStaticPositionSP3V3(*SP3, []StaticPositionEpochV3Input, *StaticPositionOptionsInput, uint32) (*StaticPositionSolution, uint32, error) {
	return nil, 0, unavailable()
}
func SolveStaticPositionBroadcastV3(*BroadcastEphemeris, []StaticPositionEpochV3Input, *StaticPositionOptionsInput, uint32) (*StaticPositionSolution, uint32, error) {
	return nil, 0, unavailable()
}
