//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func SPPRobustConfigInit() (SPPRobustDefaults, error) { return SPPRobustDefaults{}, unavailable() }

func SPPSolvePolicyInit() (NativeSPPSolvePolicy, error) { return NativeSPPSolvePolicy{}, unavailable() }

func GeodesicPolygonOptionsInit() (GeodesicPolygonOptions, error) {
	return GeodesicPolygonOptions{}, unavailable()
}

func AcquisitionOptionsInit() (SignalDefaults, error) { return SignalDefaults{}, unavailable() }

func ReplicaOptionsInit() (SignalDefaults, error) { return SignalDefaults{}, unavailable() }

func CorrelateOptionsInit() (SignalDefaults, error) { return SignalDefaults{}, unavailable() }

func NTRIPConfigInit() (NTRIPDefaults, error) { return NTRIPDefaults{}, unavailable() }

func NTRIPGGAPositionInit() (NTRIPGGAPosition, error) { return NTRIPGGAPosition{}, unavailable() }

func StationTideOptionsInit() (StationTideDefaults, error) {
	return StationTideDefaults{}, unavailable()
}

func SPPPlacementOptionsInit() (SPPPlacementOptions, error) {
	return SPPPlacementOptions{}, unavailable()
}

func GNSSAlmanacParseOptionsInit() (GNSSAlmanacParseOptions, error) {
	return GNSSAlmanacParseOptions{}, unavailable()
}

func IGSERPEvalOptionsInit() (IGSERPEvalOptions, error) { return IGSERPEvalOptions{}, unavailable() }

func NMEAParseOptionsInit() (NMEAParseOptions, error) { return NMEAParseOptions{}, unavailable() }

func MovingBaselineWarmStartDefault() (bool, error) { return false, unavailable() }

func TCAUseDefaultCovarianceDefault() (bool, error) { return false, unavailable() }

func TLEOpsModeDefault() uint32 { panic(unavailable()) }

func SBASIonoVarianceModelDefault() uint32 { panic(unavailable()) }

func DopplerEarthRotationDefault() uint32 { panic(unavailable()) }

func IONEXSlantPolicyDefault() IonexSlantPolicy { panic(unavailable()) }

func GeodeticTrajectoryModelInit() (GeodeticTrajectoryModelDefaults, error) {
	return GeodeticTrajectoryModelDefaults{}, unavailable()
}

func InertialSimulationOptionsInit() (InertialSimulationDefaults, error) {
	return InertialSimulationDefaults{}, unavailable()
}
