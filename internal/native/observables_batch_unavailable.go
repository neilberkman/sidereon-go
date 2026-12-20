//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func MediaPredictOptionsV1Init() (NativeMediaPredictOptions, error) {
	return NativeMediaPredictOptions{}, unavailable()
}

func (*SP3) PredictObservablesBatchWithMedia([]NativePredictRequest, *NativeMediaPredictOptions) ([]NativeMediaPredictedObservableRow, error) {
	return nil, unavailable()
}

func (*BroadcastEphemeris) PredictObservablesBatchWithMedia([]NativePredictRequest, *NativeMediaPredictOptions) ([]NativeMediaPredictedObservableRow, error) {
	return nil, unavailable()
}

func EphemerisSourcePredictObservablesBatch(EphemerisSourceRef, []NativePredictRequest, *NativeObservablesOptions) ([]NativePredictedObservableRow, error) {
	return nil, unavailable()
}

func EphemerisSourcePredictObservablesBatchWithMedia(EphemerisSourceRef, []NativePredictRequest, *NativeMediaPredictOptions) ([]NativeMediaPredictedObservableRow, error) {
	return nil, unavailable()
}
