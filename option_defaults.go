package sidereon

import (
	"reflect"
	"sync"
)

// A field of an option type that is left at its zero value has the engine's
// default. Where zero or false is a choice of its own, a field HasX beside the
// field X reports that X is stated; the functions that return the defaults set
// it. In a field without such a switch zero is never a valid choice. The values
// come from the native library and are read once.

// fieldGroups are fields that are given together. They have their defaults
// only when all of them are zero, because one of them may be zero on purpose.
var fieldGroups = [][]string{
	{"PressureHPa", "TemperatureK", "RelativeHumidity"},
	{"PressureHPA", "TemperatureK", "RelativeHumidity"},
	{"SPPPressureHPA", "SPPTemperatureK", "SPPRelativeHumidity"},
	{"F107", "F107A", "Ap"},
	{"BeiDouFirst", "BeiDouSecond"},
	{"SphericalHarmonicMaxDegree", "SphericalHarmonicMaxOrder"},
	{"ThirdBodySun", "ThirdBodyMoon"},
	{"SolidEarthTide", "PoleTide", "OceanLoading"},
	{"DopplerMinHz", "DopplerMaxHz"},
}

// groupFlags names the flag that states a group, by the group's first field.
var groupFlags = map[string]string{"SolidEarthTide": "HasTerms", "DopplerMinHz": "HasDopplerRange"}

// wholeTypes have their defaults only when no field is set: a set of models or
// of values that belong to each other.
var wholeTypes = map[reflect.Type]bool{
	reflect.TypeFor[ZonalHarmonics]():    true,
	reflect.TypeFor[FusionIMUSpec]():     true,
	reflect.TypeFor[AllanEstimatorSet](): true,
}

// ownFields are read by the conversion of their type and are not completed
// here: gravitational parameters beside a flag that states them, the two-body
// term of a stated set of forces, and limits that apply without a flag.
var ownFields = map[string]bool{
	"MuKm3PerS2": true, "MuKm3S2": true, "TwoBodyMuKm3PerS2": true, "HasTwoBody": true,
	"UseValidationOptions": true, "HasUseValidationOptions": true,
	"UseDefaultPrimaryCovariance": true, "PrimaryCovarianceKm2": true,
	"UseDefaultSecondaryCovariance": true, "SecondaryCovarianceKm2": true,
	"ExplicitMaxSpeedMPS": true,
}

// statedBy names the flag of a field where it is not Has and the field name.
var statedBy = map[string]string{"CycleSlipPolicy": "HasCycleSlip"}

// optionDefaults completes the options of one type.
type optionDefaults[T any] func() (T, bool)

// engineDefaults keeps the options that load returns. Without the native
// library there are none; the call that takes the options reports that.
func engineDefaults[T any](load func() (T, error)) optionDefaults[T] {
	return sync.OnceValues(func() (value T, ok bool) {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		value, err := load()
		return value, err == nil
	})
}

func (defaults optionDefaults[T]) complete(value T) T {
	if values, ok := defaults(); ok {
		stateSwitches(reflect.ValueOf(&value).Elem(), reflect.ValueOf(&values).Elem(), true)
		completeOptions(reflect.ValueOf(&value).Elem(), reflect.ValueOf(&values).Elem())
	}
	return value
}

func (defaults optionDefaults[T]) completePointer(value *T) *T {
	if value == nil {
		return nil
	}
	completed := defaults.complete(*value)
	return &completed
}

func completeOptions(value, defaults reflect.Value) {
	kind := value.Type()
	if kind == reflect.TypeFor[SpaceWeather]() { // has to be stated
		return
	}
	if wholeTypes[kind] || kind == reflect.TypeFor[ForceModelComponents]() && value.IsZero() {
		if value.IsZero() {
			value.Set(defaults)
		}
		return
	}
	grouped := map[string]bool{}
	for _, group := range fieldGroups {
		complete := true
		for _, name := range group {
			complete = complete && value.FieldByName(name).IsValid()
		}
		if !complete {
			continue
		}
		flag := value.FieldByName(groupFlags[group[0]])
		stated := flag.IsValid() && flag.Bool()
		for _, name := range group {
			grouped[name] = true
			stated = stated || !value.FieldByName(name).IsZero()
		}
		if !stated {
			for _, name := range group {
				value.FieldByName(name).Set(defaults.FieldByName(name))
			}
			if flag.IsValid() {
				flag.SetBool(true)
			}
		}
	}
	for i := range kind.NumField() {
		field := kind.Field(i)
		if !field.IsExported() || grouped[field.Name] || ownFields[field.Name] {
			continue
		}
		target, source := value.Field(i), defaults.Field(i)
		flagName := statedBy[field.Name]
		if flagName == "" {
			flagName = "Has" + field.Name
		}
		if flag := value.FieldByName(flagName); flag.IsValid() && flag.Kind() == reflect.Bool {
			if !flag.Bool() && target.IsZero() {
				target.Set(source)
				flag.Set(defaults.FieldByName(flagName))
			}
			continue
		}
		switch field.Type.Kind() {
		case reflect.Struct:
			completeOptions(target, source)
		case reflect.Slice, reflect.Map, reflect.Pointer, reflect.Interface, reflect.Func:
			// Unset is a choice the engine knows.
		case reflect.Bool:
			if stateFlag(value, field.Name) {
				continue
			}
			if target.IsZero() {
				target.Set(source)
			}
		default:
			if target.IsZero() {
				target.Set(source)
			}
		}
	}
}

// stateFlag reports whether the field is the flag of another field.
func stateFlag(value reflect.Value, name string) bool {
	for _, flags := range []map[string]string{statedBy, groupFlags} {
		for _, flag := range flags {
			if name == flag {
				return true
			}
		}
	}
	return len(name) > 3 && name[:3] == "Has" && value.FieldByName(name[3:]).IsValid()
}

// completeWith is complete for defaults that depend on the value.
func completeWith[T any](value T, load func() (T, error)) T {
	return engineDefaults(load).complete(value)
}

func withoutError[T any](load func() T) func() (T, error) {
	return func() (T, error) { return load(), nil }
}

var (
	allanOptionsDefaults            = engineDefaults(DefaultAllanOptions)
	almanacSearchDefaults           = engineDefaults(DefaultAlmanacSearch)
	atmosphereInputDefaults         = engineDefaults(withoutError(DefaultAtmosphereInput))
	bodyObserveOptionsDefaults      = engineDefaults(DefaultBodyObserveOptions)
	broadcastEventOptionsDefaults   = engineDefaults(DefaultBroadcastEventOptions)
	broadcastFitOptionsDefaults     = engineDefaults(DefaultBroadcastFitOptions)
	broadcastOptionsDefaults        = engineDefaults(DefaultBroadcastOptions)
	catalogScreeningOptionsDefaults = engineDefaults(DefaultCatalogScreeningOptions)
	clockJumpOptionsDefaults        = engineDefaults(DefaultClockJumpOptions)
	cycleSlipOptionsDefaults        = engineDefaults(CycleSlipOptionsDefault)
	decayConfigDefaults             = engineDefaults(DefaultDecayConfig)
	denseQPOptionsDefaults          = engineDefaults(DefaultDenseQPOptions)
	dragParametersDefaults          = engineDefaults(func() (DragParameters, error) {
		config, err := DefaultPropagationConfig()
		return config.Drag, err
	})
	eopConversionOptionsDefaults          = engineDefaults(DefaultEOPConversionOptions)
	exactCachePruneOptionsDefaults        = engineDefaults(DefaultExactCachePruneOptions)
	exactCacheSingleFlightOptionsDefaults = engineDefaults(DefaultExactCacheSingleFlightOptions)
	exactPassOptionsDefaults              = engineDefaults(DefaultExactPassOptions)
	forceModelComponentsDefaults          = engineDefaults(func() (ForceModelComponents, error) {
		config, err := DefaultPropagationConfig()
		return config.ForceComponents, err
	})
	fusionFilterConfigDefaults           = engineDefaults(DefaultFusionFilterConfig)
	gapFitOptionsDefaults                = engineDefaults(DefaultGapFitOptions)
	geodesicPolygonOptionsDefaults       = engineDefaults(withoutError(DefaultGeodesicPolygonOptions))
	geodeticStepDetectionOptionsDefaults = engineDefaults(DefaultGeodeticStepDetectionOptions)
	geodeticTrajectoryFitOptionsDefaults = engineDefaults(DefaultGeodeticTrajectoryFitOptions)
	geofenceHysteresisDefaults           = engineDefaults(DefaultGeofenceHysteresis)
	geometryQualityThresholdsDefaults    = engineDefaults(withoutError(DefaultGeometryQualityThresholds))
	horizonMaskOptionsDefaults           = engineDefaults(DefaultHorizonMaskOptions)
	integratorOptionsDefaults            = engineDefaults(withoutError(DefaultIntegratorOptions))
	iso8601ParseOptionsDefaults          = engineDefaults(DefaultISO8601ParseOptions)
	lambdaSearchOptionsDefaults          = engineDefaults(DefaultLambdaSearchOptions)
	linearLeastSquaresOptionsDefaults    = engineDefaults(DefaultLinearLeastSquaresOptions)
	brouwerLyddaneOptionsDefaults        = engineDefaults(withoutError(DefaultMeanConversionOptionsBrouwerLyddane))
	ecksteinHechlerOptionsDefaults       = engineDefaults(withoutError(DefaultMeanConversionOptionsEcksteinHechler))
	metDefaults                          = engineDefaults(DefaultMet)
	midasOptionsDefaults                 = engineDefaults(DefaultMIDASOptions)
	solidEarthTideOptionsDefaults        = engineDefaults(DefaultSolidEarthTideOptions)
	atmosphereOptionsDefaults            = engineDefaults(DefaultAtmosphereOptions)
	nmeaAccumulatorOptionsDefaults       = engineDefaults(DefaultNMEAAccumulatorOptions)
	sunElevationOptionsDefaults          = engineDefaults(DefaultSunElevationOptions)
	moonElevationOptionsDefaults         = engineDefaults(DefaultMoonElevationOptions)
	nmeaggaOptionsDefaults               = engineDefaults(ggaDefaults)
	normalizedQROptionsDefaults          = engineDefaults(withoutError(DefaultNormalizedQROptions))
	rtkFilterUpdateConfigDefaults        = engineDefaults(DefaultRTKFilterUpdateConfig)
	pppSSRBiasOptionsDefaults            = engineDefaults(DefaultPPPSSRBiasOptions)
	geometryDOPOptionsDefaults           = engineDefaults(DefaultGeometryDOPOptions)
	observablesOptionsDefaults           = engineDefaults(NewObservablesOptions)
	observeOptionsDefaults               = engineDefaults(DefaultObserveOptions)
	orbitScoreOptionsDefaults            = engineDefaults(func() (OrbitScoreOptions, error) { return DefaultOrbitScoreOptions(nil), nil })
	orbitFitOptionsDefaults              = engineDefaults(OrbitFitOptionsDefaults)
	orbitFitOptionsV2Defaults            = engineDefaults(OrbitFitOptionsV2Defaults)
	orbitParameterFitOptionsDefaults     = engineDefaults(withoutError(DefaultOrbitParameterFitOptions))
	passFinderOptionsDefaults            = engineDefaults(DefaultPassFinderOptions)
	pppAutoInitOptionsDefaults           = engineDefaults(completePPPAutoInitOptions)
	pppCycleSlipConfigDefaults           = engineDefaults(DefaultPPPCycleSlipConfig)
	pppFixedAmbiguityOptionsDefaults     = engineDefaults(DefaultPPPFixAmbiguityOptions)
	pppFloatOptionsDefaults              = engineDefaults(DefaultPPPFloatOptions)
	pppMeasurementWeightsDefaults        = engineDefaults(DefaultPPPMeasurementWeights)
	pppTroposphereOptionsDefaults        = engineDefaults(DefaultPPPTroposphereOptions)
	pppVelocityConfigDefaults            = engineDefaults(DefaultPPPVelocityConfig)
	pppVelocityRobustConfigDefaults      = engineDefaults(DefaultPPPVelocityRobustConfig)
	pppraimConfigDefaults                = engineDefaults(DefaultPPPRAIMConfig)
	predictionQualityOptionsDefaults     = engineDefaults(DefaultPredictionQualityOptions)
	propagationConfigDefaults            = engineDefaults(DefaultPropagationConfig)
	pseudorangeVarianceOptionsDefaults   = engineDefaults(PseudorangeVarianceOptionsInit)
	radiationShadowOptionsDefaults       = engineDefaults(withoutError(DefaultRadiationShadowOptions))
	reliabilityOptionsDefaults           = engineDefaults(DefaultReliabilityOptions)
	relposOptionsDefaults                = engineDefaults(withoutError(DefaultRelposOptions))
	relposOptionsV2Defaults              = engineDefaults(DefaultRelposOptionsV2)
	rinexsppOptionsDefaults              = engineDefaults(RINEXSPPOptionsInit)
	rtkArcConfigDefaults                 = engineDefaults(func() (RTKArcConfig, error) {
		config, err := DefaultRTKWideLaneFixedArcConfig()
		return config.SequentialConfig, err
	})
	rtkArcUpdateOptionsDefaults        = engineDefaults(DefaultRTKArcUpdateOptions)
	rtkIonosphereFreeArcConfigDefaults = engineDefaults(func() (RTKIonosphereFreeArcConfig, error) {
		config, err := DefaultRTKWideLaneFixedArcConfig()
		return config.IonosphereFree, err
	})
	rtkWideLaneArcConfigDefaults = engineDefaults(func() (RTKWideLaneArcConfig, error) {
		config, err := DefaultRTKWideLaneFixedArcConfig()
		return config.WideLane, err
	})
	rtklibsppOptionsDefaults             = engineDefaults(withoutError(DefaultRTKLIBSPPOptions))
	rtkrinexArcOptionsDefaults           = engineDefaults(DefaultRTKRINEXArcOptions)
	rtkrinexDualArcOptionsDefaults       = engineDefaults(DefaultRTKRINEXDualArcOptions)
	rtkrinexStaticBaselineConfigDefaults = engineDefaults(DefaultRTKRINEXStaticBaselineConfig)
	rtkrinexWideLaneFixedConfigDefaults  = engineDefaults(DefaultRTKRINEXWideLaneFixedConfig)
	rtkrinexWideLaneOptionsDefaults      = engineDefaults(DefaultRTKRINEXWideLaneOptions)
	seasonOptionsDefaults                = engineDefaults(DefaultSeasonOptions)
	sgp4FitConfigDefaults                = engineDefaults(SGP4FitConfigDefaults)
	siderealFilterOptionsDefaults        = engineDefaults(DefaultSiderealFilterOptions)
	solutionValidationOptionsDefaults    = engineDefaults(SolutionValidationOptionsInit)
	sourceLocateOptionsDefaults          = engineDefaults(SourceLocateOptionsInit)
	sp3OrbitResidualToleranceDefaults    = engineDefaults(DefaultSP3OrbitResidualTolerance)
	sp3OrbitEventOptionsDefaults         = engineDefaults(DefaultSP3OrbitEventOptions)
	spaceWeatherDefaults                 = engineDefaults(DefaultSpaceWeather)
	spaceWeatherPolicyDefaults           = engineDefaults(DefaultSpaceWeatherPolicy)
	sppConfigDefaults                    = engineDefaults(func() (SPPConfig, error) {
		inputs, err := SPPInputsV2Init()
		// The corrections have no flag, so false in a literal states them off.
		inputs.Base.Ionosphere, inputs.Base.Troposphere = false, false
		return inputs.Base, err
	})
	sppRobustConfigDefaults                   = engineDefaults(DefaultSPPRobustConfig)
	stalenessPolicyDefaults                   = engineDefaults(withoutError(StalenessPolicyDefault))
	staticReferenceStationRinexConfigDefaults = engineDefaults(DefaultStaticReferenceStationRinexConfig)
	tcaCatalogScreeningOptionsDefaults        = engineDefaults(DefaultTCACatalogScreeningOptions)
	tcaPropagatedCovariancePCOptionsDefaults  = engineDefaults(DefaultTCAPropagatedCovariancePCOptionsV2)
	tecConfigDefaults                         = engineDefaults(DefaultTECConfig)
	velocityOptionsDefaults                   = engineDefaults(VelocityOptionsDefaults)
	zonalHarmonicsDefaults                    = engineDefaults(withoutError(DefaultZonalHarmonics))
	zwdProfileDefaults                        = engineDefaults(DefaultZWDProfile)
	zwdSlantOptionsDefaults                   = engineDefaults(DefaultZWDSlantOptions)
	movingBaselineConfigDefaults              = engineDefaults(DefaultMovingBaselineConfig)
	rtkFloatConfigDefaults                    = engineDefaults(defaultRTKFloatConfig)
	rtkFixedConfigDefaults                    = engineDefaults(defaultRTKFixedConfig)
	rtkStaticArcConfigDefaults                = engineDefaults(defaultRTKStaticArcConfig)
	sppPlacementOptionsDefaults               = engineDefaults(DefaultSPPPlacementOptions)
	gnssAlmanacParseOptionsDefaults           = engineDefaults(DefaultGNSSAlmanacParseOptions)
	geodeticTrajectoryModelDefaults           = engineDefaults(DefaultGeodeticTrajectoryModel)
	stationTideOptionsDefaults                = engineDefaults(DefaultStationTideOptions)
	acquisitionOptionsDefaults                = engineDefaults(DefaultAcquisitionOptions)
	replicaOptionsDefaults                    = engineDefaults(DefaultReplicaOptions)
	correlateOptionsDefaults                  = engineDefaults(DefaultCorrelateOptions)
	inertialSimulationOptionsDefaults         = engineDefaults(DefaultInertialSimulationOptions)
	ntripConfigDefaults                       = engineDefaults(DefaultNTRIPConfig)
	nmeaParseOptionsDefaults                  = engineDefaults(DefaultNMEAParseOptions)
	mediaPredictOptionsDefaults               = engineDefaults(DefaultMediaPredictOptions)
	// These complete no field; they are read for the switches.
	sppInputsV2Defaults               = engineDefaults(SPPInputsV2Init)
	sppInputsV3Defaults               = engineDefaults(SPPInputsV3Init)
	rinexSPPOptionsV3Defaults         = engineDefaults(RINEXSPPOptionsV3Init)
	staticPositionOptionsDefaults     = engineDefaults(DefaultStaticPositionOptions)
	sp3MergeOptionsDefaults           = engineDefaults(NewSP3MergeOptions)
	rinexRepairOptionsDefaults        = engineDefaults(NewRINEXRepairOptions)
	fdeOptionsDefaults                = engineDefaults(DefaultFDEOptions)
	emissionMediaOptionsDefaults      = engineDefaults(NewEmissionMediaOptions)
	rtkWideLaneFixedArcConfigDefaults = engineDefaults(DefaultRTKWideLaneFixedArcConfig)
	rangeFDEOptionsDefaults           = engineDefaults(DefaultRangeFDEOptions)
	sppSolvePolicyDefaults            = optionDefaults[SPPSolvePolicy](func() (SPPSolvePolicy, bool) {
		inputs, ok := sppInputsV2Defaults()
		return inputs.Policy, ok
	})
)
