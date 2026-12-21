//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*Ionex) SlantDelayAtHeight(float64, float64, float64, float64, float64, int64, float64) (float64, error) {
	return 0, unavailable()
}
func (*Ionex) SlantDelayWithCoveragePolicyAtHeight(float64, float64, float64, float64, float64, int64, float64, uint32) (IonexSlantDelayEvaluation, IonexSlantError, error) {
	return IonexSlantDelayEvaluation{}, IonexSlantError{}, unavailable()
}
func (*Ionex) SlantDelayWithPolicyAtHeight(float64, float64, float64, float64, float64, int64, float64, IonexSlantPolicy) (IonexSlantDelayEvaluation, IonexSlantError, error) {
	return IonexSlantDelayEvaluation{}, IonexSlantError{}, unavailable()
}
func (*Ionex) SlantDelayAtInstantAtHeight(float64, float64, float64, float64, float64, NativeClockEpoch, float64) (float64, IonexEpochError, error) {
	return 0, IonexEpochError{}, unavailable()
}
func (*Ionex) SlantDelayAtInstantWithPolicyAtHeight(float64, float64, float64, float64, float64, NativeClockEpoch, float64, IonexSlantPolicy) (IonexInstantSlantRow, error) {
	return IonexInstantSlantRow{}, unavailable()
}
