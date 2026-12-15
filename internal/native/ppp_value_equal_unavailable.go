//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func PppAutoInitOptionsEqual(PppAutoInitOptions, PppAutoInitOptions) (bool, error) {
	return false, unavailable()
}
func PppFloatOptionsEqual(PppFloatOptions, PppFloatOptions) (bool, error) {
	return false, unavailable()
}
func PppMeasurementWeightsEqual(PppMeasurementWeights, PppMeasurementWeights) (bool, error) {
	return false, unavailable()
}
func PppVelocityRobustConfigEqual(PppVelocityRobustConfig, PppVelocityRobustConfig) (bool, error) {
	return false, unavailable()
}
func PppVelocityConfigEqual(PppVelocityConfig, PppVelocityConfig) (bool, error) {
	return false, unavailable()
}
func PppReceiverVelocityStateEqual(PppReceiverVelocityState, PppReceiverVelocityState) (bool, error) {
	return false, unavailable()
}
func PppRangeRatePredictionEqual(PppRangeRatePrediction, PppRangeRatePrediction) (bool, error) {
	return false, unavailable()
}
func PppVelocityObservationEqual(PppVelocityObservation, PppVelocityObservation) (bool, error) {
	return false, unavailable()
}
func PppObservationEqual(PppObservation, PppObservation) (bool, error) {
	return false, unavailable()
}
func PppEpochEqual(PppEpoch, PppEpoch) (bool, error) {
	return false, unavailable()
}
func PppTroposphereOptionsEqual(PppTroposphereOptions, PppTroposphereOptions) (bool, error) {
	return false, unavailable()
}
func PppRangeCorrectionsEqual(PppRangeCorrections, PppRangeCorrections) (bool, error) {
	return false, unavailable()
}
func PppFixedAmbiguityOptionsEqual(PppFixedAmbiguityOptions, PppFixedAmbiguityOptions) (bool, error) {
	return false, unavailable()
}
func PppFloatConfigEqual(PppFloatConfig, PppFloatConfig) (bool, error) {
	return false, unavailable()
}
func PppFixedConfigEqual(PppFixedConfig, PppFixedConfig) (bool, error) {
	return false, unavailable()
}
