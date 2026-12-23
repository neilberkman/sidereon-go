//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "fmt"

type FDESolution struct{}

type NativeFDEOptions struct {
	PFA              float64
	HasPFA           bool
	MaxExclusions    *uint64
	MaxExclusionRMSM *float64
	WeightsMode      uint32
	Weights          []NativeFDERaimWeight
	SystemsEnabled   bool
	Systems          int64
	UseValidation    bool
	HasUseValidation bool
}

type NativeFDEOutput struct {
	Iterations uint64
	Excluded   []string
}

type NativeFDEUnresolvedError struct {
	Reason        uint32
	Solution      SPPSolution
	HasSolution   bool
	Excluded      []string
	HasExcluded   bool
	RAIM          NativeRaimResult
	Normalized    []NativeRaimNormalizedResidual
	HasNormalized bool
	HasRAIM       bool
	Cause         error
	CaptureError  error
}

func FDEOptionsDefault() (NativeFDEOptions, error) {
	return NativeFDEOptions{}, unavailable()
}
func SolveFDESPP(*SP3, SPPConfig, NativeFDEOptions) (*FDESolution, error) {
	return nil, unavailable()
}
func SolveFDEBroadcast(*BroadcastEphemeris, SPPConfig, NativeFDEOptions) (*FDESolution, error) {
	return nil, unavailable()
}
func SolveRobustFDESPP(*SP3, SPPConfig, NativeSPPRobustConfig, NativeFDEOptions) (*FDESolution, error) {
	return nil, unavailable()
}
func SolveRobustFDEBroadcast(*BroadcastEphemeris, SPPConfig, NativeSPPRobustConfig, NativeFDEOptions) (*FDESolution, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) NavMessagePreference() (uint32, error) {
	return 0, unavailable()
}
func (*FDESolution) AcceptedRAIM() (NativeRaimResult, []NativeRaimNormalizedResidual, error) {
	return NativeRaimResult{}, nil, unavailable()
}
func (*FDESolution) Close() error {
	return nil
}
func (*FDESolution) Output() (NativeFDEOutput, error) {
	return NativeFDEOutput{}, unavailable()
}
func (*FDESolution) RecomputeRAIM(float64, uint32, []NativeFDERaimWeight, bool, int64) (NativeRaimResult, error) {
	return NativeRaimResult{}, unavailable()
}
func (*FDESolution) Solution() (SPPSolution, error) {
	return SPPSolution{}, unavailable()
}
func (e *NativeFDEUnresolvedError) Error() string {
	return fmt.Sprintf("sidereon: FDE unresolved (reason %d)", e.Reason)
}
func (e *NativeFDEUnresolvedError) Unwrap() error { return e.Cause }
