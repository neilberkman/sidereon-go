//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// ReceiverGrid is unavailable when built without native support.
type ReceiverGrid struct{}

// PredictionQualityReport is unavailable when built without native support.
type PredictionQualityReport struct{}

// PredictionContinuityReport is unavailable when built without native support.
type PredictionContinuityReport struct{}

func PredictionSpanNew(float64, float64, float64) (PredictionSpan, error) {
	return PredictionSpan{}, ErrUnavailable
}
func PredictionSpanInstant(float64) (PredictionSpan, error) {
	return PredictionSpan{}, ErrUnavailable
}
func PredictionSpanEpochs(PredictionSpan) ([]float64, error) { return nil, ErrUnavailable }
func ReceiverGridDefault() (*ReceiverGrid, error)            { return nil, ErrUnavailable }
func ReceiverGridEqualArea(int, int) (*ReceiverGrid, error)  { return nil, ErrUnavailable }
func ReceiverGridFromECEFM([][3]float64) (*ReceiverGrid, error) {
	return nil, ErrUnavailable
}
func (*ReceiverGrid) Close() error                { return nil }
func (*ReceiverGrid) ReceiverCount() (int, error) { return 0, ErrUnavailable }
func (*ReceiverGrid) PositionsECEFM() ([][3]float64, error) {
	return nil, ErrUnavailable
}
func PredictionQualityOptionsDefault() (PredictionQualityOptions, error) {
	return PredictionQualityOptions{}, ErrUnavailable
}
func PredictionQualityAssess(EphemerisSourceRef, EphemerisSourceRef, []string, PredictionSpan, *PredictionQualityOptions) (*PredictionQualityReport, error) {
	return nil, ErrUnavailable
}
func PredictionQualityContinuity(EphemerisSourceRef, EphemerisSourceRef, []string, PredictionSpan, *PredictionQualityOptions) (*PredictionContinuityReport, error) {
	return nil, ErrUnavailable
}
func (*PredictionQualityReport) Close() error                 { return nil }
func (*PredictionQualityReport) Epochs() ([]float64, error)   { return nil, ErrUnavailable }
func (*PredictionQualityReport) SatelliteCount() (int, error) { return 0, ErrUnavailable }
func (*PredictionQualityReport) SatelliteSummary(int) (SatellitePredictionSummary, error) {
	return SatellitePredictionSummary{}, ErrUnavailable
}
func (*PredictionQualityReport) SatelliteEpochs(int) ([]PredictionEpochQuality, error) {
	return nil, ErrUnavailable
}
func (*PredictionContinuityReport) Close() error               { return nil }
func (*PredictionContinuityReport) Epochs() ([]float64, error) { return nil, ErrUnavailable }
func (*PredictionContinuityReport) Satellites() ([]PredictionContinuity, error) {
	return nil, ErrUnavailable
}
