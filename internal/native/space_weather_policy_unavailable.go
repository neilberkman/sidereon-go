//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*SpaceWeatherTable) WithPolicy(*SpaceWeatherPolicy) (*SpaceWeatherTable, error) {
	return nil, unavailable()
}
func (*SpaceWeatherTable) Policy() (SpaceWeatherPolicy, error) {
	return SpaceWeatherPolicy{}, unavailable()
}
func SourcedDragForceNewWithPolicy(float64, float64, *SpaceWeatherTable, *SpaceWeatherPolicy) (*ForceModel, error) {
	return nil, unavailable()
}
func EstimateDecayWithSpaceWeatherTableAndPolicy(CartesianState, DecayConfig, *SpaceWeatherTable, *SpaceWeatherPolicy) (DecayEstimate, error) {
	return DecayEstimate{}, unavailable()
}
func EstimateDecayWithSourcePolicyAndContext(CartesianState, DecayConfig, *SpaceWeatherTable, *SpaceWeatherPolicy, *PropagationContext) (DecayEstimate, error) {
	return DecayEstimate{}, unavailable()
}
