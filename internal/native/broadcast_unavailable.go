//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeEphemerisSampleRow struct {
	SatelliteID string
	EpochJ2000S float64
	Status      uint32
	HasPosition bool
	Position    [3]float64
	HasClock    bool
	ClockS      float64
}

type NativePredictedObservables struct {
	GeometricRangeM    float64
	RangeRateMPerS     float64
	DopplerHz          float64
	HasSatelliteClock  bool
	SatelliteClockS    float64
	ElevationDeg       float64
	AzimuthDeg         float64
	TransmitOffsetUS   int64
	TransmitTimeJ2000S float64
	LOSUnit            [3]float64
	SatellitePosition  [3]float64
	SatelliteVelocity  [3]float64
}

type NativePredictRequest struct {
	SatelliteID  string
	ReceiverECEF [3]float64
	TRxJ2000S    float64
}

func (*BroadcastEphemeris) EphemerisSample([]string, float64, float64, float64) ([]NativeEphemerisSampleRow, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) IonoCorrections() (NativeIonoCorrections, error) {
	return NativeIonoCorrections{}, unavailable()
}
func (*BroadcastEphemeris) LeapSeconds() (float64, bool, error) {
	return 0, false, unavailable()
}
func (*BroadcastEphemeris) ObservableState(string, float64) ([3]float64, float64, bool, error) {
	return [3]float64{}, 0, false, unavailable()
}
func (*BroadcastEphemeris) ObservableStates([]string, []float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) ObservableStatesShared([]string, float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) PredictObservables(string, [3]float64, float64, *NativeObservablesOptions) (NativePredictedObservables, error) {
	return NativePredictedObservables{}, unavailable()
}
func (*BroadcastEphemeris) PredictObservablesBatch([]NativePredictRequest, *NativeObservablesOptions) ([]NativePredictedObservables, []bool, error) {
	return nil, nil, unavailable()
}
func (*BroadcastEphemeris) RecordCount() (int, error) {
	return 0, unavailable()
}
func (*BroadcastEphemeris) Records() ([]NativeBroadcastRecord, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) Text() ([]byte, error) {
	return nil, unavailable()
}
