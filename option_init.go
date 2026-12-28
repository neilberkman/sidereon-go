package sidereon

import "sidereon.dev/go/v4/internal/native"

// DefaultSPPRobustConfig returns the engine's Huber weighting defaults.
func DefaultSPPRobustConfig() (SPPRobustConfig, error) {
	value, err := native.SPPRobustConfigInit()
	if err != nil {
		return SPPRobustConfig{}, publicError(err)
	}
	return SPPRobustConfig{HasHuberK: true, HuberK: value.HuberK, ScaleFloorM: value.ScaleFloorM, MaxOuter: value.MaxOuter, OuterToleranceM: value.OuterToleranceM}, nil
}

// DefaultAcquisitionOptions returns the engine's sample rate and Doppler grid
// for AcquireSignal.
func DefaultAcquisitionOptions() (AcquisitionOptions, error) {
	value, err := native.AcquisitionOptionsInit()
	if err != nil {
		return AcquisitionOptions{}, publicError(err)
	}
	return AcquisitionOptions{HasDopplerRange: true, SampleRateHz: value.SampleRateHz, DopplerMinHz: value.DopplerMinHz, DopplerMaxHz: value.DopplerMaxHz, DopplerStepHz: value.DopplerStepHz}, nil
}

// DefaultReplicaOptions returns the engine's sample rate and sample count for
// SignalReplica.
func DefaultReplicaOptions() (ReplicaOptions, error) {
	value, err := native.ReplicaOptionsInit()
	if err != nil {
		return ReplicaOptions{}, publicError(err)
	}
	return ReplicaOptions{SampleRateHz: value.SampleRateHz, NumSamples: value.NumSamples, CodePhaseChips: value.CodePhaseChips, CodeDopplerHz: value.CodeDopplerHz}, nil
}

// DefaultCorrelateOptions returns the engine's sample rate for CorrelateSignal.
func DefaultCorrelateOptions() (CorrelateOptions, error) {
	value, err := native.CorrelateOptionsInit()
	if err != nil {
		return CorrelateOptions{}, publicError(err)
	}
	return CorrelateOptions{SampleRateHz: value.SampleRateHz, DopplerHz: value.DopplerHz, CodePhaseChips: value.CodePhaseChips, CodeDopplerHz: value.CodeDopplerHz}, nil
}

// DefaultNTRIPConfig returns the engine's caster port and protocol revision.
// Host and Mountpoint are left empty.
func DefaultNTRIPConfig() (NTRIPConfig, error) {
	value, err := native.NTRIPConfigInit()
	if err != nil {
		return NTRIPConfig{}, publicError(err)
	}
	return NTRIPConfig{Port: value.Port, Version: NTRIPVersion(value.Version)}, nil
}

// DefaultNTRIPGGAPosition returns the engine's fix quality, number of satellites
// and HDOP of a position message. The latitude, longitude and height are zero; set
// them.
func DefaultNTRIPGGAPosition() (NTRIPGGAPosition, error) {
	value, err := native.NTRIPGGAPositionInit()
	if err != nil {
		return NTRIPGGAPosition{}, publicError(err)
	}
	return NTRIPGGAPosition(value), nil
}

// DefaultStationTideOptions returns the engine's station tide terms and
// constants.
func DefaultStationTideOptions() (StationTideOptions, error) {
	value, err := native.StationTideOptionsInit()
	if err != nil {
		return StationTideOptions{}, publicError(err)
	}
	return StationTideOptions{HasTerms: true, SolidEarthTide: value.SolidEarthTide, PoleTide: value.PoleTide, Constants: StationTideConstants(value.Constants), Validity: StationTideValidityMode(value.ValidityMode)}, nil
}

// DefaultSPPPlacementOptions returns the engine's placement options without
// pseudoranges.
func DefaultSPPPlacementOptions() (SPPPlacementOptions, error) {
	value, err := native.SPPPlacementOptionsInit()
	if err != nil {
		return SPPPlacementOptions{}, publicError(err)
	}
	return SPPPlacementOptions{HasBeiDouIFBiasCorrected: true, BeiDouIFBiasCorrected: value.BeiDouIFBiasCorrected}, nil
}

// DefaultGNSSAlmanacParseOptions returns the engine's almanac parsing options.
func DefaultGNSSAlmanacParseOptions() (GNSSAlmanacParseOptions, error) {
	value, err := native.GNSSAlmanacParseOptionsInit()
	if err != nil {
		return GNSSAlmanacParseOptions{}, publicError(err)
	}
	return GNSSAlmanacParseOptions{DefaultSystem: GNSSSystem(value.DefaultSystem), HasAutoDetectQZSSPRNs: true, AutoDetectQZSSPRNs: value.AutoDetectQZSSPRNs, RolloverModulus: value.RolloverModulus}, nil
}

// DefaultIGSERPEvalOptions returns the engine's Earth rotation evaluation
// options.
func DefaultIGSERPEvalOptions() (IGSERPEvalOptions, error) {
	value, err := native.IGSERPEvalOptionsInit()
	if err != nil {
		return IGSERPEvalOptions{}, publicError(err)
	}
	return IGSERPEvalOptions{RestoreZonalTides: value.RestoreZonalTides, Extrapolate: value.Extrapolate}, nil
}

// DefaultNMEAParseOptions returns the engine's NMEA parsing options.
func DefaultNMEAParseOptions() (NMEAParseOptions, error) {
	value, err := native.NMEAParseOptionsInit()
	if err != nil {
		return NMEAParseOptions{}, publicError(err)
	}
	return NMEAParseOptions{HasAllowProprietary: true, AllowProprietary: value.AllowProprietary, RequireChecksum: value.RequireChecksum}, nil
}

// DefaultGeodeticTrajectoryModel returns the engine's trajectory terms.
func DefaultGeodeticTrajectoryModel() (GeodeticTrajectoryModel, error) {
	value, err := native.GeodeticTrajectoryModelInit()
	if err != nil {
		return GeodeticTrajectoryModel{}, publicError(err)
	}
	return GeodeticTrajectoryModel{HasIncludeAnnual: true, IncludeAnnual: value.IncludeAnnual, HasIncludeSemiannual: true, IncludeSemiannual: value.IncludeSemiannual}, nil
}

// DefaultInertialSimulationOptions returns the engine's simulation output and
// seed.
func DefaultInertialSimulationOptions() (InertialSimulationOptions, error) {
	value, err := native.InertialSimulationOptionsInit()
	if err != nil {
		return InertialSimulationOptions{}, publicError(err)
	}
	return InertialSimulationOptions{Output: publicInertialSimulationOutput(value.Output), HasSeed: true, Seed: value.Seed}, nil
}

// DefaultMovingBaselineConfig returns the engine's moving-baseline model and
// solver options without epochs.
func DefaultMovingBaselineConfig() (MovingBaselineConfig, error) {
	warmStart, err := native.MovingBaselineWarmStartDefault()
	if err != nil {
		return MovingBaselineConfig{}, publicError(err)
	}
	fixed, err := defaultRTKFixedConfig()
	return MovingBaselineConfig{Model: fixed.Model, FloatOptions: fixed.FloatOptions, FixedOptions: fixed.FixedOptions, HasWarmStart: true, WarmStart: warmStart}, err
}

func defaultRTKFloatConfig() (RTKFloatConfig, error) {
	model, err := DefaultRTKMeasurementModel()
	if err != nil {
		return RTKFloatConfig{}, err
	}
	options, err := DefaultRTKFloatOptions()
	return RTKFloatConfig{Model: model, Options: options}, err
}

func defaultRTKFixedConfig() (RTKFixedConfig, error) {
	float, err := defaultRTKFloatConfig()
	if err != nil {
		return RTKFixedConfig{}, err
	}
	fixed, err := DefaultRTKFixedOptions()
	if err != nil {
		return RTKFixedConfig{}, err
	}
	residual, err := DefaultRTKResidualValidationOptions()
	return RTKFixedConfig{Model: float.Model, FloatOptions: float.Options, FixedOptions: fixed, ResidualOptions: residual}, err
}

func defaultRTKStaticArcConfig() (RTKStaticArcConfig, error) {
	config, err := DefaultRTKWideLaneFixedArcConfig()
	return config.StaticConfig, err
}
