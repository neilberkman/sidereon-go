//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// #include "sidereon.h"
import "C"

func SPPRobustConfigInit() (SPPRobustDefaults, error) {
	var value C.SidereonSppRobustConfig
	err := callStatus(func() uint32 { return uint32(C.sidereon_spp_robust_config_init(&value)) })
	if err != nil {
		return SPPRobustDefaults{}, err
	}
	maxOuter, err := sizeTToInt(value.max_outer, "SPP robust max outer")
	return SPPRobustDefaults{float64(value.huber_k), float64(value.scale_floor_m), maxOuter, float64(value.outer_tol_m)}, err
}

func SPPSolvePolicyInit() (NativeSPPSolvePolicy, error) {
	var value C.SidereonSppSolvePolicy
	err := callStatus(func() uint32 { return uint32(C.sidereon_spp_solve_policy_init(&value)) })
	if err != nil {
		return NativeSPPSolvePolicy{}, err
	}
	return policyFromC(value)
}

func policyFromC(value C.SidereonSppSolvePolicy) (NativeSPPSolvePolicy, error) {
	seeds, err := sizeTToInt(value.coarse_search_seeds, "SPP coarse-search seeds")
	return NativeSPPSolvePolicy{UseValidationOptions: bool(value.use_validation_options), CoarseSearchEnabled: bool(value.coarse_search_enabled), CoarseSearchSeeds: seeds, Validation: NativeSPPValidationOptions{MaxGDOPEnabled: bool(value.validation.max_gdop_enabled), MaxGDOP: float64(value.validation.max_gdop), MaxPDOPEnabled: bool(value.validation.max_pdop_enabled), MaxPDOP: float64(value.validation.max_pdop), MinPlausibleRadiusM: float64(value.validation.min_plausible_radius_m), MaxPlausibleRadiusM: float64(value.validation.max_plausible_radius_m), MaxConvergedResidualRMSM: float64(value.validation.max_converged_residual_rms_m)}}, err
}

func GeodesicPolygonOptionsInit() (GeodesicPolygonOptions, error) {
	var value C.SidereonGeodesicPolygonOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_geodesic_polygon_options_v1_init(&value)) })
	if err != nil {
		return GeodesicPolygonOptions{}, err
	}
	return GeodesicPolygonOptions{Reverse: value.reverse != 0, SignedArea: value.signed_area != 0}, nil
}

func AcquisitionOptionsInit() (SignalDefaults, error) {
	var value C.SidereonAcquisitionOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_acquisition_options_init(&value)) })
	if err != nil {
		return SignalDefaults{}, err
	}
	return SignalDefaults{SampleRateHz: float64(value.sample_rate_hz), DopplerMinHz: float64(value.doppler_min_hz), DopplerMaxHz: float64(value.doppler_max_hz), DopplerStepHz: float64(value.doppler_step_hz)}, nil
}

func ReplicaOptionsInit() (SignalDefaults, error) {
	var value C.SidereonReplicaOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_replica_options_init(&value)) })
	if err != nil {
		return SignalDefaults{}, err
	}
	samples, err := sizeTToInt(value.num_samples, "replica samples")
	return SignalDefaults{SampleRateHz: float64(value.sample_rate_hz), NumSamples: samples, CodePhaseChips: float64(value.code_phase_chips), CodeDopplerHz: float64(value.code_doppler_hz)}, err
}

func CorrelateOptionsInit() (SignalDefaults, error) {
	var value C.SidereonCorrelateOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_correlate_options_init(&value)) })
	if err != nil {
		return SignalDefaults{}, err
	}
	return SignalDefaults{SampleRateHz: float64(value.sample_rate_hz), DopplerHz: float64(value.doppler_hz), CodePhaseChips: float64(value.code_phase_chips), CodeDopplerHz: float64(value.code_doppler_hz)}, nil
}

func NTRIPConfigInit() (NTRIPDefaults, error) {
	var value C.SidereonNtripConfig
	err := callStatus(func() uint32 { return uint32(C.sidereon_ntrip_config_init(&value)) })
	if err != nil {
		return NTRIPDefaults{}, err
	}
	return NTRIPDefaults{Port: uint16(value.port), Version: uint32(value.version)}, nil
}

func NTRIPGGAPositionInit() (NTRIPGGAPosition, error) {
	var value C.SidereonNtripGgaPosition
	err := callStatus(func() uint32 { return uint32(C.sidereon_ntrip_gga_position_init(&value)) })
	if err != nil {
		return NTRIPGGAPosition{}, err
	}
	return NTRIPGGAPosition{LatitudeDeg: float64(value.lat_deg), LongitudeDeg: float64(value.lon_deg), HeightM: float64(value.height_m), FixQuality: uint8(value.fix_quality), Satellites: uint8(value.num_satellites), HDOP: float64(value.hdop)}, nil
}

func StationTideOptionsInit() (StationTideDefaults, error) {
	var value C.SidereonStationTideOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_station_tide_options_init(&value)) })
	if err != nil {
		return StationTideDefaults{}, err
	}
	return StationTideDefaults{SolidEarthTide: bool(value.solid_earth_tide), PoleTide: bool(value.pole_tide), Constants: uint32(value.constants), ValidityMode: uint32(value.validity_mode)}, nil
}

func SPPPlacementOptionsInit() (SPPPlacementOptions, error) {
	var value C.SidereonSppPlacementOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_spp_placement_options_v1_init(&value)) })
	if err != nil {
		return SPPPlacementOptions{}, err
	}
	return SPPPlacementOptions{BeiDouIFBiasCorrected: value.beidou_if_bias_corrected != 0}, nil
}

func GNSSAlmanacParseOptionsInit() (GNSSAlmanacParseOptions, error) {
	var value C.SidereonGnssAlmanacParseOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_gnss_almanac_parse_options_v1_init(&value)) })
	if err != nil {
		return GNSSAlmanacParseOptions{}, err
	}
	return GNSSAlmanacParseOptions{DefaultSystem: uint32(value.default_system), AutoDetectQZSSPRNs: value.auto_detect_qzss_prns != 0, RolloverModulus: uint32(value.rollover_modulus)}, nil
}

func IGSERPEvalOptionsInit() (IGSERPEvalOptions, error) {
	var value C.SidereonIgsErpEvalOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_igs_erp_eval_options_v1_init(&value)) })
	if err != nil {
		return IGSERPEvalOptions{}, err
	}
	return IGSERPEvalOptions{RestoreZonalTides: value.restore_zonal_tides != 0, Extrapolate: value.extrapolate != 0}, nil
}

func NMEAParseOptionsInit() (NMEAParseOptions, error) {
	var value C.SidereonNmeaParseOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_parse_options_v1_init(&value)) })
	if err != nil {
		return NMEAParseOptions{}, err
	}
	return NMEAParseOptions{AllowProprietary: value.allow_proprietary != 0, RequireChecksum: value.require_checksum != 0}, nil
}

func MovingBaselineWarmStartDefault() (bool, error) {
	var value C.SidereonMovingBaselineConfig
	err := callStatus(func() uint32 { return uint32(C.sidereon_moving_baseline_config_init(&value)) })
	return bool(value.warm_start), err
}

func TCAUseDefaultCovarianceDefault() (bool, error) {
	var value C.SidereonTcaPcOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_tca_pc_options_init(&value)) })
	return bool(value.use_default_covariance), err
}

func TLEOpsModeDefault() uint32 {
	return uint32(C.sidereon_tle_ops_mode_default())
}

func SBASIonoVarianceModelDefault() uint32 {
	return uint32(C.sidereon_sbas_iono_variance_model_default())
}

func DopplerEarthRotationDefault() uint32 {
	return uint32(C.sidereon_doppler_velocity_options_v1_default().earth_rotation)
}

func IONEXSlantPolicyDefault() IonexSlantPolicy {
	value := C.sidereon_ionex_slant_policy_default()
	return IonexSlantPolicy{Coverage: uint32(value.coverage), MissingNodes: uint32(value.missing_nodes), Mapping: uint32(value.mapping)}
}

func GeodeticTrajectoryModelInit() (GeodeticTrajectoryModelDefaults, error) {
	var value C.SidereonGeodeticTrajectoryModel
	err := callStatus(func() uint32 { return uint32(C.sidereon_geodetic_trajectory_model_init(&value)) })
	return GeodeticTrajectoryModelDefaults{IncludeAnnual: bool(value.include_annual), IncludeSemiannual: bool(value.include_semiannual)}, err
}

func InertialSimulationOptionsInit() (InertialSimulationDefaults, error) {
	var value C.SidereonInertialSimulationOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_inertial_simulation_options_init(&value)) })
	return InertialSimulationDefaults{Output: uint32(value.output), Seed: uint64(value.seed)}, err
}
