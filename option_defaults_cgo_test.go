//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"sidereon.dev/go/v4/internal/native"
)

var testedDefaults = map[string]bool{}

func testDefault[T any](t *testing.T, name string, load func() (T, error)) {
	t.Helper()
	testedDefaults[name] = true
	t.Run(name, func(t *testing.T) {
		want, err := load()
		if err != nil {
			t.Fatal(err)
		}
		defaults := engineDefaults(load)
		var zero T
		got := defaults.complete(zero)
		compareDefaults(t, reflect.TypeFor[T]().Name(), reflect.ValueOf(got), reflect.ValueOf(want))
		if again := defaults.complete(want); !sameValue(reflect.ValueOf(again), reflect.ValueOf(want)) {
			t.Errorf("the defaults changed:\n%+v\n%+v", again, want)
		}
		checkStatedFields(t, defaults, want)
		checkSelections(t, reflect.TypeFor[T]().Name(), reflect.ValueOf(want))
		checkFlagsSet(t, reflect.TypeFor[T]().Name(), reflect.ValueOf(want))
	})
}

// checkFlagsSet requires the flag beside each returned value that is not zero.
// A caller who sets such a field to zero would get the default back otherwise.
func checkFlagsSet(t *testing.T, path string, value reflect.Value) {
	t.Helper()
	if value.Kind() != reflect.Struct {
		return
	}
	for i := range value.NumField() {
		field := value.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		flag := value.FieldByName("Has" + field.Name)
		// WithGeodetic has no effect.
		if field.Type.Kind() == reflect.Bool && value.Field(i).Bool() && !flag.IsValid() && !stateFlag(value, field.Name) && !ownFields[field.Name] && !keptByLiteral[value.Type().Name()+"."+field.Name] && field.Name != "WithGeodetic" && !wholeTypes[value.Type()] && !groupedField(value, field.Name) {
			t.Errorf("%s.%s is on by default and has no flag to turn it off", path, field.Name)
		}
		// The flags of drag, solar radiation pressure and the explicit method turn them on.
		enables := field.Type.Kind() == reflect.Struct || field.Name == "ExplicitMethod"
		if !enables && flag.IsValid() && flag.Kind() == reflect.Bool && !flag.Bool() && !value.Field(i).IsZero() {
			t.Errorf("%s.%s is %v without its flag", path, field.Name, value.Field(i))
		}
		checkFlagsSet(t, path+"."+field.Name, value.Field(i))
	}
}

// groupedField reports whether the field belongs to a group of the value.
func groupedField(value reflect.Value, name string) bool {
	for _, group := range fieldGroups {
		found, complete := false, true
		for _, each := range group {
			found, complete = found || each == name, complete && value.FieldByName(each).IsValid()
		}
		if found && complete {
			return true
		}
	}
	return false
}

// compareDefaults reports the fields that differ, except those that the
// conversion of their type reads itself.
func compareDefaults(t *testing.T, path string, got, want reflect.Value) {
	t.Helper()
	if got.Kind() != reflect.Struct {
		switch got.Kind() {
		case reflect.Pointer:
			// Nil stands for the engine's default.
			if got.IsNil() {
				return
			}
		case reflect.Slice:
			if got.Len() == 0 && want.Len() == 0 {
				return
			}
		}
		if !sameValue(got, want) {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
		return
	}
	for i := range got.NumField() {
		field := got.Type().Field(i)
		if !field.IsExported() || ownFields[field.Name] {
			continue
		}
		if keptByLiteral[got.Type().Name()+"."+field.Name] {
			// A struct that is switched on by a flag is completed as a whole.
			if number := got.Field(i); !sameValue(number, want.Field(i)) && !number.IsZero() && !(number.CanFloat() && math.IsNaN(number.Float())) {
				t.Errorf("%s.%s = %v in a literal that does not state it", path, field.Name, number)
			}
			continue
		}
		compareDefaults(t, path+"."+field.Name, got.Field(i), want.Field(i))
	}
}

// keptByLiteral holds the fields that a literal does not take from the engine. The
// corrections of a solve have no flag beside them, and space weather has to be
// stated.
var keptByLiteral = map[string]bool{
	"SPPConfig.Ionosphere": true, "SPPConfig.Troposphere": true,
	"SPPInputs.Ionosphere": true, "SPPInputs.Troposphere": true,
	"SpaceWeather.F107": true, "SpaceWeather.F107A": true, "SpaceWeather.Ap": true,
}

// checkStatedFields states zero for each field that has a flag.
func checkStatedFields[T any](t *testing.T, defaults optionDefaults[T], want T) {
	t.Helper()
	kind := reflect.TypeFor[T]()
	for i := range kind.NumField() {
		field := kind.Field(i)
		flag, ok := kind.FieldByName("Has" + field.Name)
		if !ok || flag.Type.Kind() != reflect.Bool || field.Type.Kind() == reflect.Struct || ownFields[field.Name] {
			continue
		}
		var stated T
		value := reflect.ValueOf(&stated).Elem()
		value.FieldByIndex(flag.Index).SetBool(true)
		got := reflect.ValueOf(defaults.complete(stated))
		if !got.Field(i).IsZero() {
			t.Errorf("%s: stated zero became %v", field.Name, got.Field(i))
		}
	}
}

// checkSelections requires that the default of a selection is the zero value of
// its type. A caller could not choose the zero value otherwise.
func checkSelections(t *testing.T, path string, value reflect.Value) {
	t.Helper()
	if value.Kind() != reflect.Struct {
		return
	}
	for i := range value.NumField() {
		field := value.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		switch field.Type {
		case reflect.TypeFor[PropagationForceModel](), reflect.TypeFor[NTRIPVersion]():
			// Zero has no other meaning than the default.
			continue
		case reflect.TypeFor[BeiDouSPPSignal]():
			// Two zero signals are not a pair.
			continue
		}
		if field.Type.Kind() == reflect.Uint32 && field.Type.PkgPath() != "" && !value.Field(i).IsZero() &&
			!value.FieldByName("Has"+field.Name).IsValid() && statedBy[field.Name] == "" {
			t.Errorf("%s.%s: the default %v is not the zero value", path, field.Name, value.Field(i))
		}
		checkSelections(t, path+"."+field.Name, value.Field(i))
	}
}

func TestSelectionNumbers(t *testing.T) {
	tables := map[string]nativeNumbers{
		"OpsMode": opsModeNumbers, "PropagationIntegrator": propagationIntegratorNumbers,
		"IONEXMappingPolicy": ionexMappingPolicyNumbers, "EarthShadowModel": earthShadowModelNumbers,
		"DTEDInterpolation": dtedInterpolationNumbers, "RelposAmbiguityMode": relposAmbiguityModeNumbers,
		"InertialSimulationOutput": inertialSimulationOutputNumbers, "SP3SpeedBoundKind": sp3SpeedBoundNumbers,
		"DopplerEarthRotation": dopplerEarthRotationNumbers, "PCMethod": pcMethodNumbers, "SBASIonoVarianceModel": sbasIonoVarianceModelNumbers,
		"TrustRegionSubproblem": trustRegionSubproblemNumbers,
	}
	for name, numbers := range tables {
		for public := range uint32(len(numbers)) {
			if got := numbers.public(numbers.native(public)); got != public {
				t.Errorf("%s %d comes back as %d", name, public, got)
			}
		}
		unknown := uint32(len(numbers)) + 95
		if numbers.native(unknown) != unknown || numbers.public(unknown) != unknown {
			t.Errorf("%s: an unknown number changes", name)
		}
	}
	for model := PropagationForceModelTwoBody; model <= PropagationForceModelEarthPhaseB; model++ {
		if got := publicPropagationForceModel(nativePropagationForceModel(model)); got != model {
			t.Errorf("PropagationForceModel %d comes back as %d", model, got)
		}
	}

	// The names stand for the numbers of the C header.
	numbers := []struct {
		name      string
		got, want uint32
	}{
		{"TrustRegionSubproblemMinpackLMPar", nativeTrustRegionSubproblem(TrustRegionSubproblemMinpackLMPar), 1},
		{"TrustRegionSubproblemSciPy", nativeTrustRegionSubproblem(TrustRegionSubproblemSciPy), 0},
		{"OpsModeAFSPC", nativeOpsMode(OpsModeAFSPC), 0},
		{"OpsModeImproved", nativeOpsMode(OpsModeImproved), 1},
		{"PropagationIntegratorDP54", nativePropagationIntegrator(PropagationIntegratorDP54), 0},
		{"PropagationIntegratorRK4", nativePropagationIntegrator(PropagationIntegratorRK4), 1},
		{"PropagationIntegratorAutomatic", nativePropagationIntegrator(PropagationIntegratorAutomatic), 2},
		{"PropagationForceModelTwoBody", nativePropagationForceModel(PropagationForceModelTwoBody), 0},
		{"PropagationForceModelTwoBodyJ2", nativePropagationForceModel(PropagationForceModelTwoBodyJ2), 1},
		{"PropagationForceModelComposite", nativePropagationForceModel(PropagationForceModelComposite), 2},
		{"PropagationForceModelEarthPhaseA", nativePropagationForceModel(PropagationForceModelEarthPhaseA), 3},
		{"PropagationForceModelEarthPhaseB", nativePropagationForceModel(PropagationForceModelEarthPhaseB), 4},
		{"IONEXMappingDeclared", nativeIONEXMappingPolicy(IONEXMappingDeclared), 0},
		{"IONEXMappingSingleLayer", nativeIONEXMappingPolicy(IONEXMappingSingleLayer), 1},
		{"EarthShadowSpherical", nativeEarthShadowModel(EarthShadowSpherical), 0},
		{"EarthShadowWGS84Oblate", nativeEarthShadowModel(EarthShadowWGS84Oblate), 1},
		{"DTEDNearestPosting", nativeDTEDInterpolation(DTEDNearestPosting), 0},
		{"DTEDBilinear", nativeDTEDInterpolation(DTEDBilinear), 1},
		{"InertialSimulationRate", nativeInertialSimulationOutput(InertialSimulationRate), 0},
		{"InertialSimulationIncrement", nativeInertialSimulationOutput(InertialSimulationIncrement), 1},
		{"SP3SpeedBoundNone", nativeSP3SpeedBoundKind(SP3SpeedBoundNone), 0},
		{"SP3SpeedBoundOrbitClass", nativeSP3SpeedBoundKind(SP3SpeedBoundOrbitClass), 1},
		{"SP3SpeedBoundExplicit", nativeSP3SpeedBoundKind(SP3SpeedBoundExplicit), 2},
		{"RelposAmbiguityOff", nativeRelposAmbiguityMode(RelposAmbiguityOff), 0},
		{"RelposAmbiguityContinuous", nativeRelposAmbiguityMode(RelposAmbiguityContinuous), 1},
		{"RelposAmbiguityInstantaneous", nativeRelposAmbiguityMode(RelposAmbiguityInstantaneous), 2},
		{"RelposAmbiguityFixAndHold", nativeRelposAmbiguityMode(RelposAmbiguityFixAndHold), 3},
		{"PCMethodFosterEqualArea", nativePCMethod(PCMethodFosterEqualArea), 0},
		{"PCMethodFosterNumerical", nativePCMethod(PCMethodFosterNumerical), 1},
		{"PCMethodAlfano2005", nativePCMethod(PCMethodAlfano2005), 2},
		{"BroadcastSelectionRTKLIBNearestReference", nativeBroadcastSelectionPolicy(BroadcastSelectionRTKLIBNearestReference), 0},
		{"BroadcastSelectionLatestUsable", nativeBroadcastSelectionPolicy(BroadcastSelectionLatestUsable), 1},
		{"TrustRegionSolveNalgebraLU", nativeTrustRegionSolve(TrustRegionSolveNalgebraLU), 0},
		{"TrustRegionSolveOwnedGaussianFirstTie", nativeTrustRegionSolve(TrustRegionSolveOwnedGaussianFirstTie), 1},
		{"DopplerEarthRotationRTKLIBResdop", nativeDopplerEarthRotation(DopplerEarthRotationRTKLIBResdop), 0},
		{"DopplerEarthRotationRangeDerivative", nativeDopplerEarthRotation(DopplerEarthRotationRangeDerivative), 1},
		{"SBASIonoVarianceRTKLIBAgeScaled", nativeSBASIonoVarianceModel(SBASIonoVarianceRTKLIBAgeScaled), 0},
		{"SBASIonoVarianceDO229", nativeSBASIonoVarianceModel(SBASIonoVarianceDO229), 1},
		{"RTKCycleSlipError", nativeRTKCycleSlipPolicy(RTKCycleSlipError), 0},
		{"RTKCycleSlipDropSatellite", nativeRTKCycleSlipPolicy(RTKCycleSlipDropSatellite), 1},
		{"RTKCycleSlipSplitArc", nativeRTKCycleSlipPolicy(RTKCycleSlipSplitArc), 2},
		{"PPPPrepCycleSlipPolicyError", nativePPPPrepCycleSlipPolicy(PPPPrepCycleSlipPolicyError), 0},
		{"PPPPrepCycleSlipPolicyDropSatellite", nativePPPPrepCycleSlipPolicy(PPPPrepCycleSlipPolicyDropSatellite), 1},
		{"PPPPrepCycleSlipPolicySplitArc", nativePPPPrepCycleSlipPolicy(PPPPrepCycleSlipPolicySplitArc), 2},
		{"EcksteinHechlerTermsOrekit", uint32(nativeEcksteinHechlerTerms(EcksteinHechlerTermsOrekit)), 0},
		{"EcksteinHechlerTermsPublished", uint32(nativeEcksteinHechlerTerms(EcksteinHechlerTermsPublished)), 1},
		{"RelposGLONASSOff", uint32(RelposGLONASSOff), 0},
		{"RelposGLONASSOn", uint32(RelposGLONASSOn), 1},
		{"RelposGLONASSAutocal", uint32(RelposGLONASSAutocal), 2},
		{"RelposGLONASSFixAndHold", uint32(RelposGLONASSFixAndHold), 3},
	}
	for _, row := range numbers {
		if row.got != row.want {
			t.Errorf("%s = %d in C, want %d", row.name, row.got, row.want)
		}
	}

	// The engine's own functions return the default of these.
	defaults := []struct {
		name      string
		zero, got uint32
	}{
		{"OpsMode", nativeOpsMode(0), native.TLEOpsModeDefault()},
		{"SBASIonoVarianceModel", nativeSBASIonoVarianceModel(0), native.SBASIonoVarianceModelDefault()},
		{"DopplerEarthRotation", nativeDopplerEarthRotation(0), native.DopplerEarthRotationDefault()},
		{"IONEXMappingPolicy", nativeIONEXMappingPolicy(0), native.IONEXSlantPolicyDefault().Mapping},
		{"TrustRegionSolve", 0, uint32(DefaultTrustRegionSolve())},
		{"ARAIMAlgorithm", 0, uint32(DefaultARAIMAlgorithm())},
	}
	for _, row := range defaults {
		if row.zero != row.got {
			t.Errorf("%s: zero is %d in C, the engine's default is %d", row.name, row.zero, row.got)
		}
	}
}

func TestOptionDefaults(t *testing.T) {
	testDefault(t, "DefaultAcquisitionOptions", DefaultAcquisitionOptions)
	testDefault(t, "DefaultAllanOptions", DefaultAllanOptions)
	testDefault(t, "DefaultAlmanacSearch", DefaultAlmanacSearch)
	testDefault(t, "DefaultCCSDSVersions", DefaultCCSDSVersions)
	testDefault(t, "DefaultCatalogScreeningOptions", DefaultCatalogScreeningOptions)
	testDefault(t, "DefaultSPPConfig", DefaultSPPConfig)
	testDefault(t, "DefaultAtmosphereInput", withoutError(DefaultAtmosphereInput))
	testDefault(t, "DefaultAtmosphereOptions", DefaultAtmosphereOptions)
	testDefault(t, "DefaultBeiDouCNAVFields", DefaultBeiDouCNAVFields)
	testDefault(t, "DefaultBodyObserveOptions", DefaultBodyObserveOptions)
	testDefault(t, "DefaultBroadcastEventOptions", DefaultBroadcastEventOptions)
	testDefault(t, "DefaultBroadcastFitOptions", DefaultBroadcastFitOptions)
	testDefault(t, "DefaultBroadcastOptions", DefaultBroadcastOptions)
	testDefault(t, "DefaultCCSDSCDSDecodeOptions", DefaultCCSDSCDSDecodeOptions)
	testDefault(t, "DefaultCCSDSCUCDecodeOptions", DefaultCCSDSCUCDecodeOptions)
	testDefault(t, "DefaultClockJumpOptions", DefaultClockJumpOptions)
	testDefault(t, "DefaultCorrelateOptions", DefaultCorrelateOptions)
	testDefault(t, "CycleSlipOptionsDefault", CycleSlipOptionsDefault)
	testDefault(t, "DefaultDecayConfig", DefaultDecayConfig)
	testDefault(t, "DefaultDenseQPOptions", DefaultDenseQPOptions)
	testDefault(t, "DefaultDTEDLookupOptions", DefaultDTEDLookupOptions)
	testDefault(t, "DefaultEOPConversionOptions", DefaultEOPConversionOptions)
	testDefault(t, "DefaultExactCachePruneOptions", DefaultExactCachePruneOptions)
	testDefault(t, "DefaultExactCacheSingleFlightOptions", DefaultExactCacheSingleFlightOptions)
	testDefault(t, "DefaultExactPassOptions", DefaultExactPassOptions)
	testDefault(t, "DefaultFallbackOptions", DefaultFallbackOptions)
	testDefault(t, "DefaultFDEOptions", DefaultFDEOptions)
	testDefault(t, "DefaultFusionFilterConfig", DefaultFusionFilterConfig)
	testDefault(t, "DefaultGapFitOptions", DefaultGapFitOptions)
	testDefault(t, "DefaultGeodesicPolygonOptions", withoutError(DefaultGeodesicPolygonOptions))
	testDefault(t, "DefaultGeometryDOPOptions", DefaultGeometryDOPOptions)
	testDefault(t, "DefaultRTKFilterUpdateConfig", DefaultRTKFilterUpdateConfig)
	testDefault(t, "DefaultPPPSSRBiasOptions", DefaultPPPSSRBiasOptions)
	testDefault(t, "DefaultGeodeticStepDetectionOptions", DefaultGeodeticStepDetectionOptions)
	testDefault(t, "DefaultGeodeticTrajectoryFitOptions", DefaultGeodeticTrajectoryFitOptions)
	testDefault(t, "DefaultGeodeticTrajectoryModel", DefaultGeodeticTrajectoryModel)
	testDefault(t, "DefaultGeofenceHysteresis", DefaultGeofenceHysteresis)
	testDefault(t, "DefaultGeofenceProbabilityOptions", DefaultGeofenceProbabilityOptions)
	testDefault(t, "DefaultGeometryQualityThresholds", withoutError(DefaultGeometryQualityThresholds))
	testDefault(t, "DefaultGNSSAlmanacParseOptions", DefaultGNSSAlmanacParseOptions)
	testDefault(t, "DefaultHorizonMaskOptions", DefaultHorizonMaskOptions)
	testDefault(t, "DefaultIGSERPEvalOptions", DefaultIGSERPEvalOptions)
	testDefault(t, "DefaultInertialSimulationOptions", DefaultInertialSimulationOptions)
	testDefault(t, "DefaultIntegratorOptions", withoutError(DefaultIntegratorOptions))
	testDefault(t, "DefaultIONEXSlantPolicy", withoutError(DefaultIONEXSlantPolicy))
	testDefault(t, "DefaultISO8601ParseOptions", DefaultISO8601ParseOptions)
	testDefault(t, "DefaultLambdaSearchOptions", DefaultLambdaSearchOptions)
	testDefault(t, "DefaultLinearLeastSquaresOptions", DefaultLinearLeastSquaresOptions)
	testDefault(t, "DefaultLookAngleOptions", DefaultLookAngleOptions)
	testDefault(t, "DefaultMeanConversionOptionsBrouwerLyddane", withoutError(DefaultMeanConversionOptionsBrouwerLyddane))
	testDefault(t, "DefaultMeanConversionOptionsEcksteinHechler", withoutError(DefaultMeanConversionOptionsEcksteinHechler))
	testDefault(t, "DefaultMediaPredictOptions", DefaultMediaPredictOptions)
	testDefault(t, "DefaultMet", DefaultMet)
	testDefault(t, "DefaultMIDASOptions", DefaultMIDASOptions)
	testDefault(t, "DefaultMoonElevationOptions", DefaultMoonElevationOptions)
	testDefault(t, "DefaultMovingBaselineConfig", DefaultMovingBaselineConfig)
	testDefault(t, "DefaultNMEAAccumulatorOptions", DefaultNMEAAccumulatorOptions)
	testDefault(t, "DefaultNavICL1Fields", DefaultNavICL1Fields)
	testDefault(t, "DefaultNMEAGGAOptions", withoutError(DefaultNMEAGGAOptions))
	testDefault(t, "DefaultNMEAParseOptions", DefaultNMEAParseOptions)
	testDefault(t, "DefaultNNLSOptions", DefaultNNLSOptions)
	testDefault(t, "DefaultNormalizedQROptions", withoutError(DefaultNormalizedQROptions))
	testDefault(t, "DefaultNTRIPConfig", DefaultNTRIPConfig)
	testDefault(t, "NewObservablesOptions", NewObservablesOptions)
	testDefault(t, "DefaultObserveOptions", DefaultObserveOptions)
	testDefault(t, "OrbitFitOptionsDefaults", OrbitFitOptionsDefaults)
	testDefault(t, "OrbitFitOptionsV2Defaults", OrbitFitOptionsV2Defaults)
	testDefault(t, "OrbitFitOptionsV3Defaults", OrbitFitOptionsV3Defaults)
	testDefault(t, "DefaultOrbitParameterEstimator", withoutError(DefaultOrbitParameterEstimator))
	testDefault(t, "DefaultOrbitParameterFitOptions", withoutError(DefaultOrbitParameterFitOptions))
	testDefault(t, "DefaultPassFinderOptions", DefaultPassFinderOptions)
	testDefault(t, "DefaultPPPAutoInitOptions", DefaultPPPAutoInitOptions)
	testDefault(t, "DefaultPPPCycleSlipConfig", DefaultPPPCycleSlipConfig)
	testDefault(t, "DefaultPPPFixAmbiguityOptions", DefaultPPPFixAmbiguityOptions)
	testDefault(t, "DefaultPPPFloatOptions", DefaultPPPFloatOptions)
	testDefault(t, "DefaultPPPMeasurementWeights", DefaultPPPMeasurementWeights)
	testDefault(t, "DefaultPPPRAIMConfig", DefaultPPPRAIMConfig)
	testDefault(t, "DefaultPPPRangeCorrections", DefaultPPPRangeCorrections)
	testDefault(t, "DefaultPPPTroposphereOptions", DefaultPPPTroposphereOptions)
	testDefault(t, "DefaultPPPVelocityConfig", DefaultPPPVelocityConfig)
	testDefault(t, "DefaultPPPVelocityRobustConfig", DefaultPPPVelocityRobustConfig)
	testDefault(t, "DefaultPredictionQualityOptions", DefaultPredictionQualityOptions)
	testDefault(t, "DefaultPropagationConfig", DefaultPropagationConfig)
	testDefault(t, "PseudorangeVarianceOptionsInit", PseudorangeVarianceOptionsInit)
	testDefault(t, "DefaultRadiationShadowOptions", withoutError(DefaultRadiationShadowOptions))
	testDefault(t, "DefaultRangeFDEOptions", DefaultRangeFDEOptions)
	testDefault(t, "DefaultReliabilityOptions", DefaultReliabilityOptions)
	testDefault(t, "DefaultRelposOptions", withoutError(DefaultRelposOptions))
	testDefault(t, "DefaultRelposOptionsV2", DefaultRelposOptionsV2)
	testDefault(t, "DefaultReplicaOptions", DefaultReplicaOptions)
	testDefault(t, "RINEXSPPOptionsInit", RINEXSPPOptionsInit)
	testDefault(t, "RINEXSPPOptionsV3Init", RINEXSPPOptionsV3Init)
	testDefault(t, "DefaultRTKArcUpdateOptions", DefaultRTKArcUpdateOptions)
	testDefault(t, "DefaultRTKFixedOptions", DefaultRTKFixedOptions)
	testDefault(t, "DefaultRTKFloatOptions", DefaultRTKFloatOptions)
	testDefault(t, "DefaultRTKLIBSPPOptions", withoutError(DefaultRTKLIBSPPOptions))
	testDefault(t, "DefaultRTKMeasurementModel", DefaultRTKMeasurementModel)
	testDefault(t, "DefaultRTKResidualValidationOptions", DefaultRTKResidualValidationOptions)
	testDefault(t, "DefaultRTKRINEXArcOptions", DefaultRTKRINEXArcOptions)
	testDefault(t, "DefaultRTKRINEXDualArcOptions", DefaultRTKRINEXDualArcOptions)
	testDefault(t, "DefaultRTKRINEXStaticBaselineConfig", DefaultRTKRINEXStaticBaselineConfig)
	testDefault(t, "DefaultRTKRINEXWideLaneFixedConfig", DefaultRTKRINEXWideLaneFixedConfig)
	testDefault(t, "DefaultRTKRINEXWideLaneOptions", DefaultRTKRINEXWideLaneOptions)
	testDefault(t, "DefaultRTKWideLaneFixedArcConfig", DefaultRTKWideLaneFixedArcConfig)
	testDefault(t, "DefaultSatelliteSelection", DefaultSatelliteSelection)
	testDefault(t, "DefaultSeasonOptions", DefaultSeasonOptions)
	testDefault(t, "SGP4FitConfigDefaults", SGP4FitConfigDefaults)
	testDefault(t, "DefaultSiderealFilterOptions", DefaultSiderealFilterOptions)
	testDefault(t, "DefaultSolidEarthTideOptions", DefaultSolidEarthTideOptions)
	testDefault(t, "SolutionValidationOptionsInit", SolutionValidationOptionsInit)
	testDefault(t, "SourceLocateOptionsInit", SourceLocateOptionsInit)
	testDefault(t, "DefaultSP3OrbitResidualTolerance", DefaultSP3OrbitResidualTolerance)
	testDefault(t, "DefaultSP3OrbitEventOptions", DefaultSP3OrbitEventOptions)
	testDefault(t, "DefaultSpaceWeather", DefaultSpaceWeather)
	testDefault(t, "DefaultSpaceWeatherPolicy", DefaultSpaceWeatherPolicy)
	testDefault(t, "SPPInputsV2Init", SPPInputsV2Init)
	testDefault(t, "SPPInputsV3Init", SPPInputsV3Init)
	testDefault(t, "DefaultSPPModelOptions", DefaultSPPModelOptions)
	testDefault(t, "DefaultSPPPlacementOptions", DefaultSPPPlacementOptions)
	testDefault(t, "DefaultSPPRobustConfig", DefaultSPPRobustConfig)
	testDefault(t, "StalenessPolicyDefault", withoutError(StalenessPolicyDefault))
	testDefault(t, "StaticPositionEpochV3Init", StaticPositionEpochV3Init)
	testDefault(t, "DefaultStaticPositionOptions", DefaultStaticPositionOptions)
	testDefault(t, "DefaultStaticReferenceStationRinexConfig", DefaultStaticReferenceStationRinexConfig)
	testDefault(t, "DefaultStationTideOptions", DefaultStationTideOptions)
	testDefault(t, "DefaultSunElevationOptions", DefaultSunElevationOptions)
	testDefault(t, "DefaultTCACatalogScreeningOptions", DefaultTCACatalogScreeningOptions)
	testDefault(t, "DefaultTCAFinderOptions", DefaultTCAFinderOptions)
	testDefault(t, "DefaultTCAPCOptionsV2", DefaultTCAPCOptionsV2)
	testDefault(t, "DefaultTCAPropagatedCovariancePCOptionsV2", DefaultTCAPropagatedCovariancePCOptionsV2)
	testDefault(t, "DefaultTECGridSlantOptions", DefaultTECGridSlantOptions)
	testDefault(t, "DefaultTDMPolicy", withoutError(DefaultTDMPolicy))
	testDefault(t, "DefaultTDMWritePolicy", withoutError(DefaultTDMWritePolicy))
	testDefault(t, "DefaultTECConfig", DefaultTECConfig)
	testDefault(t, "DefaultTRLSSolveOptions", DefaultTRLSSolveOptions)
	testDefault(t, "DefaultTropoMappingOptions", DefaultTropoMappingOptions)
	testDefault(t, "DefaultTropoZenithOptions", DefaultTropoZenithOptions)
	testDefault(t, "VelocityOptionsDefaults", VelocityOptionsDefaults)
	testDefault(t, "DefaultZonalHarmonics", withoutError(DefaultZonalHarmonics))
	testDefault(t, "DefaultZWDProfile", DefaultZWDProfile)
	testDefault(t, "DefaultZWDSlantOptions", DefaultZWDSlantOptions)

	withoutTest := map[string]string{
		"DefaultIonosphereFreePair":   "the bands of one system",
		"DefaultOrbitScoreOptions":    "takes the bin edges",
		"DefaultPowerLawNoiseOptions": "takes the interval and bandwidth",
		"DefaultSP3ContinuityPolicy":  "takes the orbit class",
		"DefaultTRLSProblem":          "takes the kind",
		"DefaultNTRIPGGAPosition":     "has zeros for the place, see TestDefaultNTRIPGGAPosition",
	}
	files, err := parser.ParseDir(token.NewFileSet(), ".", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	structs := map[string]bool{}
	for _, file := range files["sidereon"].Files {
		for _, declaration := range file.Decls {
			if general, ok := declaration.(*ast.GenDecl); ok {
				for _, spec := range general.Specs {
					if named, ok := spec.(*ast.TypeSpec); ok {
						_, structs[named.Name.Name] = named.Type.(*ast.StructType)
					}
				}
			}
		}
	}
	name := regexp.MustCompile(`^Default|Defaults?$|Init$|^NewObservablesOptions$`)
	for path, file := range files["sidereon"].Files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil || !function.Name.IsExported() || !name.MatchString(function.Name.Name) || function.Type.Results == nil {
				continue
			}
			result, ok := function.Type.Results.List[0].Type.(*ast.Ident)
			if ok && structs[result.Name] && !testedDefaults[function.Name.Name] && withoutTest[function.Name.Name] == "" {
				t.Errorf("%s: %s is not in the table", path, function.Name.Name)
			}
		}
	}
}

func requireSameConversion[T, N any](t *testing.T, name string, load func() (T, error), convert func(*T) (N, error)) {
	t.Helper()
	stated, err := load()
	if err != nil {
		t.Fatal(err)
	}
	want, err := convert(&stated)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var unset T
	got, err := convert(&unset)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	compareDefaults(t, name, reflect.ValueOf(&got).Elem(), reflect.ValueOf(&want).Elem())
}

func passed[T, N any](convert func(T) N) func(*T) (N, error) {
	return func(value *T) (N, error) { return convert(*value), nil }
}

func passedPointer[T, N any](convert func(*T) *N) func(*T) (N, error) {
	return func(value *T) (N, error) { return *convert(value), nil }
}

func passedPointerWithError[T, N any](convert func(*T) (*N, error)) func(*T) (N, error) {
	return func(value *T) (result N, err error) {
		converted, err := convert(value)
		if converted != nil {
			result = *converted
		}
		return result, err
	}
}

func passedWithError[T, N any](convert func(T) (N, error)) func(*T) (N, error) {
	return func(value *T) (N, error) { return convert(*value) }
}

// The library gets the same options for an empty literal and for the defaults.
func TestEmptyOptionsConvertToDefaults(t *testing.T) {
	// The propagation parameter has a flag; the call adds the engine's value.
	defaultMu := func() (PropagationConfig, error) {
		config, err := DefaultPropagationConfig()
		config.MuKm3S2 = 0
		return config, err
	}
	requireSameConversion(t, "BodyObserveOptions", DefaultBodyObserveOptions, passedPointer(nativeObserveOptions))
	requireSameConversion(t, "BroadcastFitOptions", DefaultBroadcastFitOptions, passed(broadcastFitOptionsToNative))
	requireSameConversion(t, "AllanOptions", DefaultAllanOptions, passed(nativeAllanOptions))
	requireSameConversion(t, "TCAFinderOptions", DefaultTCAFinderOptions, passedPointer(nativeOptions))
	requireSameConversion(t, "PropagationConfig", defaultMu, passed(nativePropagationConfig))
	requireSameConversion(t, "TRLSSolveOptions", DefaultTRLSSolveOptions, passedPointer(nativeTRLSSolveOptions))
	requireSameConversion(t, "SpaceWeather", DefaultSpaceWeather, passed(nativeSpaceWeather))
	requireSameConversion(t, "DecayConfig", DefaultDecayConfig, passed(nativeDecayConfig))
	requireSameConversion(t, "SeasonOptions", DefaultSeasonOptions, passed(seasonOptionsToNative))
	requireSameConversion(t, "EOPConversionOptions", DefaultEOPConversionOptions, passedPointerWithError(nativeEOPConversionOptions))
	requireSameConversion(t, "GeometryDOPOptions", DefaultGeometryDOPOptions, func(value *GeometryDOPOptions) (native.GeometryDopOptions, error) {
		return nativeGeometryDOPOptions(value)
	})
	requireSameConversion(t, "RTKFilterUpdateConfig", DefaultRTKFilterUpdateConfig, passed(nativeRTKFilterUpdateConfig))
	requireSameConversion(t, "PPPSSRBiasOptions", DefaultPPPSSRBiasOptions, passedWithError(nativePPPSSRBiasOptions))
	requireSameConversion(t, "SPPInputsV3", SPPInputsV3Init, passedWithError(nativeSppV3))
	requireSameConversion(t, "PseudorangeVarianceOptions", PseudorangeVarianceOptionsInit, passed(nativeVarianceOptions))
	requireSameConversion(t, "ExactCacheSingleFlightOptions", DefaultExactCacheSingleFlightOptions, passedWithError(nativeExactCacheSingleFlightOptions))
	requireSameConversion(t, "ExactPassOptions", DefaultExactPassOptions, passedPointer(nativeExactPassOptions))
	requireSameConversion(t, "LookAngleOptions", DefaultLookAngleOptions, passedPointer(nativeLookAngleOptions))
	requireSameConversion(t, "TropoMappingOptions", DefaultTropoMappingOptions, passedPointer(nativeTropoMappingOptions))
	requireSameConversion(t, "SPPRobustConfig", DefaultSPPRobustConfig, passedWithError(nativeRobustConfig))
	requireSameConversion(t, "GeodesicPolygonOptions", withoutError(DefaultGeodesicPolygonOptions), passedPointer(nativeGeodesicPolygonOptions))
	requireSameConversion(t, "AtmosphereInput", withoutError(DefaultAtmosphereInput), passed(atmosphereInputToNative))
	requireSameConversion(t, "MIDASOptions", DefaultMIDASOptions, passed(nativeMIDAS))
	requireSameConversion(t, "InertialSimulationOptions", DefaultInertialSimulationOptions, passed(nativeInertialSimulationOptions))
	requireSameConversion(t, "IONEXSlantPolicy", withoutError(DefaultIONEXSlantPolicy), passed(nativeIONEXPolicy))
	requireSameConversion(t, "BeiDouCNAVFields", DefaultBeiDouCNAVFields, passed(nativeBeiDouCNAVFields))
	requireSameConversion(t, "NMEAParseOptions", DefaultNMEAParseOptions, passedPointer(nativeNMEAParseOptions))
	requireSameConversion(t, "MediaPredictOptions", DefaultMediaPredictOptions, passedPointerWithError(nativeMediaPredictOptions))
	requireSameConversion(t, "OrbitFitOptions", OrbitFitOptionsDefaults, passed(nativeOrbitFitOptions))
	requireSameConversion(t, "OrbitFitOptionsV2", OrbitFitOptionsV2Defaults, passed(nativeOrbitFitOptionsV2))
	requireSameConversion(t, "OrbitParameterFitOptions", withoutError(DefaultOrbitParameterFitOptions), passed(nativeOrbitParameterFitOptions))
	requireSameConversion(t, "NormalizedQROptions", withoutError(DefaultNormalizedQROptions), passed(nativeNormalizedQROptions))
	requireSameConversion(t, "IntegratorOptions", withoutError(DefaultIntegratorOptions), passed(nativeIntegratorOptions))
	requireSameConversion(t, "RadiationShadowOptions", withoutError(DefaultRadiationShadowOptions), passed(nativeRadiationShadowOptions))
	requireSameConversion(t, "ZonalHarmonics", withoutError(DefaultZonalHarmonics), passed(nativeZonalHarmonics))
	requireSameConversion(t, "PPPAutoInitOptions", completePPPAutoInitOptions, passedWithError(nativePPPAutoInitOptions))
	requireSameConversion(t, "PPPMeasurementWeights", DefaultPPPMeasurementWeights, passed(nativePPPWeights))
	requireSameConversion(t, "PPPTroposphereOptions", DefaultPPPTroposphereOptions, passed(nativePPPTroposphere))
	requireSameConversion(t, "PPPRangeCorrections", DefaultPPPRangeCorrections, passed(nativePPPRangeCorrections))
	requireSameConversion(t, "PPPFloatOptions", DefaultPPPFloatOptions, passed(nativePPPFloatOptions))
	requireSameConversion(t, "PPPCycleSlipConfig", DefaultPPPCycleSlipConfig, passed(nativePPPCycleSlipConfig))
	requireSameConversion(t, "PPPRAIMConfig", DefaultPPPRAIMConfig, passed(nativePPPRAIMConfig))
	requireSameConversion(t, "PPPVelocityRobustConfig", DefaultPPPVelocityRobustConfig, passed(nativePPPVelocityRobustConfig))
	requireSameConversion(t, "PPPVelocityConfig", DefaultPPPVelocityConfig, passed(nativePPPVelocityConfig))
	requireSameConversion(t, "PredictionQualityOptions", DefaultPredictionQualityOptions, passedWithError(predictionQualityOptionsToNative))
	requireSameConversion(t, "RelposOptions", withoutError(DefaultRelposOptions), passed(relposOptionsToNative))
	requireSameConversion(t, "RINEXSPPOptionsV3", RINEXSPPOptionsV3Init, passedPointerWithError(nativeRinexSppOptionsV3))
	requireSameConversion(t, "RTKFloatConfig", defaultRTKFloatConfig, passed(nativeRTKFloatConfig))
	requireSameConversion(t, "RTKRINEXStaticBaselineConfig", DefaultRTKRINEXStaticBaselineConfig, passed(nativeRTKRINEXStaticConfig))
	requireSameConversion(t, "RTKRINEXWideLaneFixedConfig", DefaultRTKRINEXWideLaneFixedConfig, passed(nativeRTKRINEXWideLaneFixedConfig))
	requireSameConversion(t, "RTKRINEXWideLaneOptions", DefaultRTKRINEXWideLaneOptions, passed(nativeRTKRINEXWideLaneOptions))
	requireSameConversion(t, "RTKArcUpdateOptions", DefaultRTKArcUpdateOptions, passed(nativeRTKUpdateOptions))
	requireSameConversion(t, "RTKStaticArcConfig", defaultRTKStaticArcConfig, passed(nativeRTKStaticArcConfig))
	requireSameConversion(t, "RTKFixedConfig", defaultRTKFixedConfig, passed(nativeRTKFixedConfig))
	requireSameConversion(t, "CycleSlipOptions", CycleSlipOptionsDefault, passedPointer(nativeCycleSlipOptions))
	requireSameConversion(t, "RTKRINEXArcOptions", DefaultRTKRINEXArcOptions, passed(nativeRTKRINEXArcOptions))
	requireSameConversion(t, "RTKRINEXDualArcOptions", DefaultRTKRINEXDualArcOptions, passed(nativeRTKRINEXDualArcOptions))
	requireSameConversion(t, "SatelliteSelection", DefaultSatelliteSelection, passed(nativeSatelliteSelection))
	requireSameConversion(t, "GapFitOptions", DefaultGapFitOptions, passed(nativeGapFitOptions))
	requireSameConversion(t, "SGP4FitConfig", SGP4FitConfigDefaults, passed(nativeSGP4FitConfig))
	requireSameConversion(t, "SiderealFilterOptions", DefaultSiderealFilterOptions, passed(nativeSiderealOptions))
	requireSameConversion(t, "SourceLocateOptions", SourceLocateOptionsInit, passed(nativeSourceLocateOptions))
	requireSameConversion(t, "SpaceWeatherPolicy", DefaultSpaceWeatherPolicy, passedPointer(nativeSpaceWeatherPolicyPtr))
	requireSameConversion(t, "SPPInputsV2", SPPInputsV2Init, passedWithError(nativeSppV2))
	requireSameConversion(t, "RINEXSPPOptions", RINEXSPPOptionsInit, passedWithError(nativeRinexSppOptions))
	requireSameConversion(t, "StaticPositionOptions", DefaultStaticPositionOptions, passedPointerWithError(nativeStaticOptions))
	requireSameConversion(t, "StationTideOptions", DefaultStationTideOptions, passed(nativeStationTideOptions))
	requireSameConversion(t, "TCAPCOptionsV2", DefaultTCAPCOptionsV2, passed(nativeTCAPCOptionsV2))
	requireSameConversion(t, "TDMPolicy", withoutError(DefaultTDMPolicy), passed(nativeTDMPolicy))
	requireSameConversion(t, "TDMWritePolicy", withoutError(DefaultTDMWritePolicy), passed(nativeTDMWritePolicy))
	requireSameConversion(t, "HorizonMaskOptions", DefaultHorizonMaskOptions, passedPointerWithError(nativeHorizonMaskOptions))
	requireSameConversion(t, "ISO8601ParseOptions", DefaultISO8601ParseOptions, passedPointer(nativeISO8601ParseOptions))
	requireSameConversion(t, "ZWDProfile", DefaultZWDProfile, passed(nativeZWDProfile))
	requireSameConversion(t, "VelocityOptions", VelocityOptionsDefaults, passedPointer(nativeVelocityOptions))
	requireSameConversion(t, "MovingBaselineConfig", DefaultMovingBaselineConfig, passed(nativeMovingBaselineConfig))
}

func TestDefaultsThatDependOnTheOptions(t *testing.T) {
	for _, class := range []SP3OrbitClass{SP3OrbitClassMEOGNSS, SP3OrbitClassLEO} {
		load := func() (SP3ContinuityPolicy, error) { return DefaultSP3ContinuityPolicy(class) }
		want, err := load()
		if err != nil {
			t.Fatal(err)
		}
		got, expected := nativeSP3ContinuityPolicy(SP3ContinuityPolicy{OrbitClass: class}), nativeSP3ContinuityPolicy(want)
		// The explicit speed is read only with SP3SpeedBoundExplicit.
		got.ExplicitMaxSpeedMPS, expected.ExplicitMaxSpeedMPS = 0, 0
		// The tolerance that follows the orbit has no value in metres.
		if !math.IsNaN(got.ResidualToleranceM) || !math.IsNaN(expected.ResidualToleranceM) {
			t.Errorf("tolerance of class %d = %v and %v, want none", class, got.ResidualToleranceM, expected.ResidualToleranceM)
		}
		got.ResidualToleranceM, expected.ResidualToleranceM = 0, 0
		if got != expected || got.ResidualToleranceKind != residualToleranceOrbit {
			t.Errorf("continuity of class %d = %+v, want %+v", class, got, expected)
		}
	}
	off := nativeSP3ContinuityPolicy(SP3ContinuityPolicy{SpeedBoundKind: SP3SpeedBoundExplicit, HasResidualToleranceEnabled: true})
	if off.ResidualToleranceKind != residualToleranceOff || off.ExplicitMaxSpeedMPS != 0 {
		t.Errorf("stated continuity options = %+v", off)
	}

	for _, kind := range []TRLSKind{TRLSLinear, TRLSPolynomial, TRLSExponential} {
		want, err := DefaultTRLSProblem(kind)
		if err != nil {
			t.Fatal(err)
		}
		got := nativeTRLSProblem(TRLSProblem{Kind: kind})
		if got.FTOL != want.FTOL || got.XTOL != want.XTOL || got.GTOL != want.GTOL {
			t.Errorf("tolerances of kind %d = %v %v %v, want %v %v %v", kind, got.FTOL, got.XTOL, got.GTOL, want.FTOL, want.XTOL, want.GTOL)
		}
		if got := nativeTRLSProblem(TRLSProblem{Kind: kind, HasFTOL: true}); got.FTOL != 0 {
			t.Errorf("stated ftol 0 of kind %d = %v", kind, got.FTOL)
		}
	}

	if options := ecksteinHechlerOptionsDefaults.complete(MeanConversionOptions{}); options != DefaultMeanConversionOptionsEcksteinHechler() {
		t.Errorf("Eckstein-Hechler options = %+v", options)
	}
	lpv, err := ARAIMAllocationLPV200()
	if err != nil {
		t.Fatal(err)
	}
	if got := nativeARAIMAllocation(ARAIMAllocation{}); got.PEMT != lpv.PEMT {
		t.Errorf("PEMT left out = %v, want %v", got.PEMT, lpv.PEMT)
	}
	if got := nativeARAIMAllocation(ARAIMAllocation{HasPEMT: true}); got.PEMT != 0 {
		t.Errorf("stated PEMT 0 = %v", got.PEMT)
	}

	pc := nativeTCAPCOptions(TCAPCOptions{HardBodyRadiusKm: 0.01})
	if !pc.UseDefaultCovariance {
		t.Error("no covariance does not select the default covariance")
	}
	if pc := nativeTCAPCOptions(TCAPCOptions{PrimaryCovarianceKm2: [3][3]float64{{1}}}); pc.UseDefaultCovariance {
		t.Error("a stated covariance is dropped")
	}
	if value, err := native.TCAUseDefaultCovarianceDefault(); err != nil || !value {
		t.Errorf("engine default covariance = %v, %v", value, err)
	}

	// A weather field that is zero beside another value is stated.
	met := metDefaults.complete(Met{PressureHPa: 900, TemperatureK: 280})
	if met != (Met{PressureHPa: 900, TemperatureK: 280}) {
		t.Errorf("stated weather = %+v", met)
	}
	for _, policy := range []RTKCycleSlipPolicy{RTKCycleSlipError, RTKCycleSlipDropSatellite, RTKCycleSlipSplitArc} {
		if got := rtkWideLaneArcConfigDefaults.complete(RTKWideLaneArcConfig{HasCycleSlip: true, CycleSlipPolicy: policy}); got.CycleSlipPolicy != policy {
			t.Errorf("stated cycle-slip policy %d = %d", policy, got.CycleSlipPolicy)
		}
	}
}

// A literal that does not state the corrections of a solve or space weather gets
// neither from the engine.
func TestLiteralsStateTheirCorrectionsAndWeather(t *testing.T) {
	inputs, err := nativeSppV2(SPPInputsV2{})
	if err != nil || inputs.Base.Ionosphere || inputs.Base.Troposphere {
		t.Errorf("literal inputs = %+v, %v", inputs.Base, err)
	}
	if usual, err := DefaultSPPConfig(); err != nil || !usual.Ionosphere || !usual.Troposphere {
		t.Errorf("DefaultSPPConfig = %+v, %v", usual, err)
	}
	state := CartesianState{PositionKm: [3]float64{6778, 0, 0}, VelocityKmPerS: [3]float64{0, 7.67, 0}}
	_, err = DragForceAcceleration(DragParameters{BCFactorM2PerKg: 0.01}, state)
	requireStatusCode(t, "drag without weather", err, StatusInvalidArgument)
	quiet, err := DefaultSpaceWeather()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DragForceAcceleration(DragParameters{BCFactorM2PerKg: 0.01, Weather: quiet}, state); err != nil {
		t.Errorf("drag with the weather of a quiet Sun: %v", err)
	}
	config := PropagationConfig{PositionKm: state.PositionKm, VelocityKmPerS: state.VelocityKmPerS, HasDrag: true, Drag: DragParameters{BCFactorM2PerKg: 0.01}}
	_, err = PropagateState(config, []float64{60})
	requireStatusCode(t, "propagation with drag without weather", err, StatusInvalidArgument)
}

// The space weather of a quiet Sun is one set of values in the library.
func TestDefaultSpaceWeatherIsTheReference(t *testing.T) {
	f107, f107a, ap, err := native.AtmosphereReferenceIndices()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := DefaultSpaceWeather(); err != nil || got != (SpaceWeather{F107: f107, F107A: f107a, Ap: ap}) {
		t.Errorf("DefaultSpaceWeather = %+v, %v, want %g %g %g", got, err, f107, f107a, ap)
	}
}
