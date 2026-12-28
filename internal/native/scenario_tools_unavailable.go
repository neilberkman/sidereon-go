//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func ScenarioSimulateJSONWithSource([]byte, *EphemerisSourceRef, *Ionex, uint64) (*ScenarioSimulation, error) {
	return nil, unavailable()
}

func ScenarioSourceFingerprint([]byte, EphemerisSourceRef, *Ionex, uint64) (string, error) {
	return "", unavailable()
}

func (*Ionex) ContentFingerprint() (string, error) {
	return "", unavailable()
}

func ScenarioValidateJSON([]byte) error {
	return unavailable()
}

func ScenarioEpochsFromJSON([]byte, uint64) ([]float64, error) {
	return nil, unavailable()
}

func ScenarioSatellitesFromJSON([]byte) ([]string, error) {
	return nil, unavailable()
}

func (*ScenarioSimulation) EpochPseudoranges(int) ([]NativeRinexObsPseudorange, error) {
	return nil, unavailable()
}

func (*ScenarioSimulation) RINEXObservation() (*RinexObs, error) {
	return nil, unavailable()
}
