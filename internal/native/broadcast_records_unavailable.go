//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*BroadcastEphemeris) IonoCorrectionsAt(float64) (NativeIonoCorrections, error) {
	return NativeIonoCorrections{}, unavailable()
}

func (*BroadcastEphemeris) SelectRecordAt(string, float64) (NativeBroadcastRecord, bool, error) {
	return NativeBroadcastRecord{}, false, unavailable()
}

func (*BroadcastEphemeris) SelectByIODEAt(string, uint8, float64) (NativeBroadcastRecord, bool, error) {
	return NativeBroadcastRecord{}, false, unavailable()
}

func (*BroadcastEphemeris) StateByIODEAt(string, uint8, float64) ([3]float64, float64, bool, error) {
	return [3]float64{}, 0, false, unavailable()
}

func (*BroadcastEphemeris) SingleFrequencyGroupDelayS(string, float64) (float64, bool, error) {
	return 0, false, unavailable()
}

func (*BroadcastEphemeris) SBASRecords() ([]NativeSbasRecord, error) {
	return nil, unavailable()
}

func (*BroadcastEphemeris) Report() ([]NavDeparture, []NavDeparture, error) {
	return nil, nil, unavailable()
}

func (*BroadcastEphemeris) Retain(func(NativeBroadcastRecord) (bool, error)) error {
	return unavailable()
}

func SBASRecordPositionClock(NativeSbasRecord, float64) ([3]float64, float64, error) {
	return [3]float64{}, 0, unavailable()
}

func GlonassRecordValuesOf(NativeGlonassRecord) (GlonassRecordValues, error) {
	return GlonassRecordValues{}, unavailable()
}

func GlonassRecordClockBiasS(NativeGlonassRecord, float64) (float64, error) {
	return 0, unavailable()
}

func GroupDelayForMessage(NativeBroadcastGroupDelays, uint32, uint32) (float64, bool, error) {
	return 0, false, unavailable()
}

func IsBeiDouGEO(string) (bool, error) {
	return false, unavailable()
}

func BroadcastSatelliteStateCNAV(NativeKeplerianElements, float64, float64, NativeClockPolynomial, NativeConstellationConstants, float64, float64) (NativeSatelliteState, error) {
	return NativeSatelliteState{}, unavailable()
}

func CompareWindowDefaultMaxEpochs() (uint64, error) {
	return 0, unavailable()
}

func CompareWindowEpochs(NativeCompareWindow, uint64) ([]NativeCompareEpoch, error) {
	return nil, unavailable()
}
