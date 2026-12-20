//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func AlmanacSeasonsJD(*SPK, AlmanacJDWindow) ([]SeasonEventJD, error) { return nil, unavailable() }
func AlmanacMoonPhasesJD(*SPK, AlmanacJDWindow) ([]MoonPhaseEventJD, error) {
	return nil, unavailable()
}
func AlmanacLunarSolarEclipsesJD(*SPK, AlmanacJDWindow) ([]EclipseEventJD, error) {
	return nil, unavailable()
}
func AlmanacMoonPhaseDegJD(*SPK, JulianDate, uint32) (float64, error) { return 0, unavailable() }
