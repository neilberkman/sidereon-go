//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func BroadcastFitMessageNominalFitIntervalS(uint32) (float64, error) { return 0, ErrUnavailable }
func BroadcastFitMessageReferenceTimeStepS(uint32) (float64, error)  { return 0, ErrUnavailable }
func BroadcastFitMessageNavMessage(uint32) (uint32, error)           { return 0, ErrUnavailable }
func BroadcastFitOptionsDefault() (BroadcastFitOptions, error) {
	return BroadcastFitOptions{}, ErrUnavailable
}
func BroadcastFitOptionsForMessage(uint32) (BroadcastFitOptions, error) {
	return BroadcastFitOptions{}, ErrUnavailable
}
func FitBroadcastEphemeris(EphemerisSourceRef, string, NativeGnssWeekTow, *BroadcastFitOptions) (BroadcastFit, error) {
	return BroadcastFit{}, ErrUnavailable
}
func BroadcastRecordFitAccuracy(EphemerisSourceRef, NativeBroadcastRecord, *BroadcastFitOptions) (BroadcastFitAccuracy, error) {
	return BroadcastFitAccuracy{}, ErrUnavailable
}
func QuantizeBroadcastRecord(NativeBroadcastRecord) (NativeBroadcastRecord, error) {
	return NativeBroadcastRecord{}, ErrUnavailable
}
