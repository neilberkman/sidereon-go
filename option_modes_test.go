//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// fieldsOfEveryMode lists the fields of each type in modeTable that apply in all
// modes. A new field goes into a rule of the table or, if it does, in here.
var fieldsOfEveryMode = map[string]string{
	"BroadcastEventOptions":             "ClockStepBoundS HasMaxExtrapolationS MaxExtrapolationS OrbitStepBoundM",
	"ClockJumpOptions":                  "GapFactor HasMinStepS MinDifferences MinStepS ThresholdSigmas",
	"ObservablesOptions":                "HasLightTime HasSagnac LightTime Sagnac",
	"OrbitScoreOptions":                 "ClockDatum Epochs FrameReconciliation Gaps HorizonBinEdgesS SISREWeights Triad",
	"PredictionQualityOptions":          "CarrierHz ChipRateHz ClockDatum ElevationMaskDeg Grid Triad UseCustomSISREWeights VelocityHalfStepS",
	"RINEXRepairOptions":                "DropUnsupported HasFileStamp SortRecords",
	"RTKArcPreprocessing":               "ElevationMaskDeg HasCycleSlip HasElevationMaskDeg HasHatchWindowCap HatchWindowCap NoCycleSlipSearch",
	"RINEXSPPOptions":                   "HasIonosphere HasTroposphere InitialGuess InitialGuessEnabled Ionosphere Models PressureHPA RelativeHumidity Robust RobustEnabled TemperatureK Troposphere",
	"ARAIMAllocation":                   "HasPEMT PEMT PFAHorizontal PFAVertical PHMIHorizontal PHMITotal PHMIVertical PThresholdUnmonitored",
	"CCSDSCDSEpoch":                     "Kind",
	"CCSDSCDSTime":                      "DayWidth Days Epoch MillisOfDay SubmillisResolution",
	"CCSDSCUCEpoch":                     "Kind",
	"EmissionMediaOptions":              "CarrierHz IonosphereKind MinElevationEnabled MinElevationRad TroposphereEnabled",
	"EphemerisSourceRef":                "Ionosphere Kind RINEXBroadcastContext",
	"FDEOptions":                        "HasPFA HasUseValidationOptions PFA Systems SystemsEnabled WeightsMode",
	"GeometryDOPOptions":                "ElevationMaskDeg HasElevationMaskDeg LightTime Satellites Weighting",
	"GeodeticTrajectoryFitOptions":      "Loss MaxNFEV MaxNFEVPresent Subproblem",
	"GeofenceUncertainty":               "Kind",
	"GeoidQuery":                        "AllowGap CoordinateFrame Degrees Kind Latitude Longitude Method",
	"ISO8601FormatOptions":              "DateFormat PrecisionMode Separator UTCSuffix",
	"MediaPredictOptions":               "IonosphereKind Prediction TroposphereEnabled",
	"ObserveOptions":                    "Aberration Deflection HasAberration HasDeflection HasPolarMotion HasRefraction Refraction",
	"OrbitFitOptions":                   "AbsTol Drag ForceModel HasDrag HasMinStepS InitialStepS Integrator MaxStepS MaxSteps MinLedgerSamples MinStepS MuKm3PerS2 MuKm3PerS2Enabled RelTol SolverFTol SolverGTol SolverMaxNFEV SolverXTol",
	"OrbitFitOptionsV2":                 "Base Estimator ExplicitMethod GeometryThresholds HasExplicitMethod HasLinearSolve",
	"OrbitFrame":                        "Kind",
	"OrbitParameterFitOptions":          "AdditionalForces ConvergenceThreshold Drag EstimatedParameters Estimator ForceModel GravityTideSystem IntegratorOptions MaxConditionNumber MaxIterations MinLedgerSamples MuKm3S2 ObservationSigmaM PropagationContext SpaceWeather",
	"PPPAutoInitOptions":                "HasFollowPPPTroposphere HasInitialGuess InitialGuessClockM InitialGuessPosition",
	"PPPCorrectionsOptions":             "CodeBias HasCodeBiasClockReference OceanLoading PhaseWindup PoleTide SatelliteAntenna SolidEarthTide",
	"PPPFloatConfig":                    "CorrectionLookup Corrections Epochs Options Troposphere Weights",
	"PPPKinematicMotionModel":           "Kind",
	"PPPSSRBiasOptions":                 "ApplyCodeBiases ApplyPhaseBiases HasApplyCodeBiases HasApplyPhaseBiases",
	"PPPTroposphereOptions":             "Enabled",
	"ProcessNoise":                      "Kind",
	"PropagationConfig":                 "AbsTol Drag EpochTDBSeconds ForceModel HasDrag HasMinStepS InitialStepS Integrator MaxStepS MaxSteps MinStepS MuEnabled MuKm3S2 PositionKm RelTol VelocityKmPerS",
	"PseudorangeVarianceOptions":        "AM BM HasAM HasBM HasCN0 HasCN0ScaleM2 Model",
	"RAIMOptions":                       "HasPFA PFA Systems SystemsEnabled WeightsMode",
	"RTKArcConfig":                      "AmbiguityPriorSigmaM BaseM BaselinePriorSigmaM InitialBaselineM MinAmbiguityEpochs Model Offsets Preprocessing ReceiverAntenna ReferenceMode UpdateOptions Wavelengths",
	"RTKFixedOptions":                   "AmbiguityTolM MaxIterations PartialAmbiguityResolution PositionTolM RatioThreshold",
	"RTKIonosphereFreeArcConfig":        "ApplyTroposphere BaseM HasApplyTroposphere InitialBaselineM ReferenceMode",
	"RTKLIBSPPInputs":                   "InitialPositionM Ionosphere Observations PseudorangeCode Troposphere",
	"RTKRINEXStaticBaselineConfig":      "ArcOptions BaseM FixedOptions FloatOptions InitialBaselineM Model Preprocessing ReferenceMode ResidualOptions",
	"RTKRINEXWideLaneFixedConfig":       "ApplyTroposphere ArcOptions BaseM FixedOptions FloatOptions HasApplyTroposphere InitialBaselineM Model ReferenceMode ResidualOptions",
	"RTKRINEXWideLaneOptions":           "HasCycleSlip NoCycleSlipSearch WideLane",
	"RTKReferenceChoice":                "ReferenceMode",
	"RTKStaticArcConfig":                "FixedOptions FloatOptions ResidualOptions",
	"RTKWideLaneArcConfig":              "BaseM HasCycleSlip NoCycleSlipSearch Options ReferenceMode",
	"RTKWideLaneFixedArcConfig":         "IonosphereFree SolveBranch WideLane",
	"RelposOptions":                     "AmbiguityMode AntennaDeltaENUM AntennaOffsetENUM BaseECEFM BeiDouAmbiguities BiasProcessNoise CodePhaseRatio Dynamics ElevationMaskRad Frequencies GLONASSAmbiguityMode HasAmbiguityFilter HasBiasProcessNoise HasCodePhaseRatio HasDynamics HasElevationMaskRad HasHoldVarianceCycles2 HasInitialBiasStdCycles HasMaxAgeS HasMaxInnovationM HasMaxOutage HasMaxPositionVarianceM2 HasMaxRatioThreshold HasMinDropSatellites HasMinFix HasMinFixSatellites HasMinHoldSatellites HasMinRatioThreshold HasPhaseErrorElevationM HasPhaseErrorM HasRatioThreshold HasSatelliteClockStability HasSlipThresholdM InitialBiasStdCycles Iterations MaxAgeS MaxInnovationM MaxOutage MinLock Mode PhaseErrorBaselineM PhaseErrorElevationM PhaseErrorM SatelliteClockStability SlipThresholdM SolidEarthTide Systems",
	"SGP4FitConfig":                     "BStarSeed CatalogNumber Classification ElementSetNumber EpochKind FTol FitBStar GTol HasElementSetNumber HasFTol HasFitBStar HasGTol HasMaxNFEV HasUseVelocity HasVelocityWeightS HasXTol InternationalDesignator Loss MaxNFEV OMMHeader ObjectName OpsMode RevAtEpoch Subproblem UseVelocity VelocityWeightS Weights XScaleKind XTol",
	"SP3ContinuityPolicy":               "GapThresholdFactor HasResidualToleranceEnabled HasResidualToleranceM OrbitClass ResidualToleranceEnabled SpeedBoundKind",
	"SP3MergeOptions":                   "AssertedFrameLabelSets ClockMinCommon ClockToleranceS Combine HelmertFrameReconciliation MinAgree OutlierRejectClockTolerance OutlierRejectEnabled OutlierRejectPositionTolerance PositionToleranceM ProvenanceMode Systems TargetEpochIntervalEnabled TargetEpochIntervalS VerifyContinuity",
	"SPPConfig":                         "DayOfYear InitialGuess Observations PseudorangeCode TRxJ2000S TRxSecondOfDayS Validation WithGeodetic",
	"SPPInputsV2":                       "Base BeidouKlobucharEnabled GLONASSChannels Policy Robust RobustEnabled",
	"SPPInputsV3":                       "Base GalileoNeQuickEnabled PseudorangeCode",
	"SatelliteSelection":                "Kind",
	"SeasonOptions":                     "GMM3S2 HasEarthModel HasScanStepS HasShadowPasses ShadowPasses",
	"SiderealFilterOptions":             "MinCoverage PriorPeriods SampleIntervalS TemplateMethod",
	"SourceLocateOptions":               "FTOL GTOL HasFTOL HasGTOL HasMaxNFEV HasXTOL Loss MaxNFEV Mode Subproblem TimingSigmaS XTOL",
	"StaticReferenceStationRinexConfig": "EnableCarrierRTK EnableCodeDGNSS HasEnableCarrierRTK HasEnableCodeDGNSS ReferencePositionM WithGeodetic",
	"TCAPCOptions":                      "HardBodyRadiusKm Method UseDefaultCovariance",
	"TCAPCOptionsV2":                    "HardBodyRadiusKm Method UseDefaultPrimaryCovariance UseDefaultSecondaryCovariance",
	"TCAPropagatedCovariancePCOptions":  "AbsTol ForceModel HardBodyRadiusKm HasMinStepSeconds InitialStepSeconds Integrator MaxStepSeconds MaxSteps Method MinStepSeconds MuKm3PerS2 MuKm3PerS2Enabled PrimaryCovariance0 ProcessNoise RelTol SecondaryCovariance0",
	"TRLSProblem":                       "Backend FTOL GTOL HasFTOL HasGTOL HasXTOL Kind Loss MaxNFEV X0 XScaleMode XTOL",
	"TRLSSolveOptions":                  "DiffStep DiffStepScaling Subproblem",
	"TauGrid":                           "Kind",
	"TropoMappingOptions":               "Model",
}

func TestModeTableListsEveryField(t *testing.T) {
	for kind, options := range modeTable {
		ruled := map[string]bool{}
		for _, rule := range options.rules {
			for _, field := range rule.fields {
				if !fieldAt(reflect.New(kind).Elem(), field).IsValid() {
					t.Errorf("%s has no field %s", kind.Name(), field)
				}
				ruled[strings.Split(field, ".")[0]] = true
			}
		}
		var free []string
		for i := range kind.NumField() {
			if field := kind.Field(i); field.IsExported() && !ruled[field.Name] {
				free = append(free, field.Name)
			}
		}
		sort.Strings(free)
		if got := strings.Join(free, " "); got != fieldsOfEveryMode[kind.Name()] {
			t.Errorf("fields without a rule: %q: %q,", kind.Name(), got)
		}
	}
	if len(fieldsOfEveryMode) != len(modeTable) {
		t.Errorf("%d types are listed, the table has %d", len(fieldsOfEveryMode), len(modeTable))
	}
}

// modesOf returns functions that choose a mode: each value of an enumeration, a
// bool, or a product or list that is there.
func modesOf(kind reflect.Type, prefix string, depth int) []func(reflect.Value) {
	var result []func(reflect.Value)
	set := func(path string, change func(reflect.Value)) {
		result = append(result, func(value reflect.Value) { change(fieldAt(value, path)) })
	}
	for i := range kind.NumField() {
		field := kind.Field(i)
		if !field.IsExported() {
			continue
		}
		path := prefix + field.Name
		switch field.Type.Kind() {
		case reflect.Bool:
			for _, on := range []bool{true, false} {
				set(path, func(value reflect.Value) { value.SetBool(on) })
			}
		case reflect.Uint32, reflect.Int:
			for number := range 9 {
				set(path, func(value reflect.Value) {
					if value.CanUint() {
						value.SetUint(uint64(number))
					} else {
						value.SetInt(int64(number))
					}
				})
			}
		case reflect.Pointer:
			set(path, func(value reflect.Value) { value.Set(reflect.New(value.Type().Elem())) })
		case reflect.Slice:
			set(path, func(value reflect.Value) { value.Set(reflect.MakeSlice(value.Type(), 1, 1)) })
		case reflect.Struct:
			if depth > 0 {
				result = append(result, modesOf(field.Type, path+".", depth-1)...)
			}
		}
	}
	return result
}

// acceptedTogether are fields that are accepted only with an equal value in
// another field.
var acceptedTogether = map[string]bool{
	"RTKWideLaneFixedArcConfig.SequentialConfig.ReferenceSatellite": true,
	"RTKWideLaneFixedArcConfig.StaticConfig.Arc.ReferenceSatellite": true,
	"StaticReferenceStationRinexConfig.Carrier.BaseM":               true,
}

// stateZero turns on the switch of a field, if it has one.
func stateZero(value reflect.Value, path string) bool {
	owner, name := ownerOf(value, path)
	for _, plan := range switchesOf(owner.Type()).switches {
		for _, index := range plan.fields {
			if owner.Type().Field(index).Name == name {
				owner.Field(plan.flag).SetBool(true)
				return true
			}
		}
	}
	return false
}

// TestModeTableRefusesEachField goes over the table. Each field is refused by
// its name in some mode and, unless a use never reads it, accepted in another.
func TestModeTableRefusesEachField(t *testing.T) {
	for kind, options := range modeTable {
		if _, ok := options.defaults(reflect.New(kind).Elem().Interface()); !ok {
			t.Errorf("%s has no defaults", kind.Name())
			continue
		}
		modes := append(modesOf(kind, "", 2), func(reflect.Value) {})
		for _, rule := range options.rules {
			for _, field := range rule.fields {
				refused, accepted, only := false, false, false
				defaults, _ := options.defaults(reflect.New(kind).Elem().Interface())
				try := func(choices ...func(reflect.Value)) {
					value := reflect.New(kind).Elem()
					for _, choose := range choices {
						choose(value)
					}
					target := fieldAt(value, field)
					if !target.CanSet() { // behind a pointer that is not there
						return
					}
					usual := fieldAt(reflect.ValueOf(defaults), field)
					if usual.Kind() == reflect.Bool && usual.Bool() { // false is stated by the flag
						if !stateZero(value, field) {
							refused, accepted, only = true, true, true
							return
						}
					} else {
						target.Set(probe(t, target.Type(), usual))
					}
					err := options.check(rule.use, value)
					accepted = accepted || err == nil
					if err != nil && strings.Contains(err.Error(), kind.Name()+"."+field+" "+rule.reason) {
						refused = true
						only = only || !rule.applies(options.complete(value.Interface()))
					}
				}
				for _, first := range modes {
					try(first)
				}
				for i := 0; i < len(modes) && (!refused || !accepted && !rule.never); i++ {
					for _, second := range modes {
						try(modes[i], second)
					}
				}
				if strings.HasPrefix(field, "ForceComponents.ThirdBody") {
					// Both are on in what the engine returns; HasThirdBody is refused.
					continue
				}
				if !refused || !only {
					t.Errorf("%s.%s is refused in no mode", kind.Name(), field)
				}
				if !accepted && !rule.never && !acceptedTogether[kind.Name()+"."+field] {
					t.Errorf("%s.%s is accepted in no mode", kind.Name(), field)
				}
			}
		}
		// What the engine returned and an empty literal state nothing.
		for _, use := range []string{anyUse, automaticStart, kinematicMeasurement, analyticBody, automaticFaultOrder, differentialSolve, identityOfMerge, entriesWithCN0, integrityTest, seasonGeometry, turnSeasons, clockSeries, seedAfterEvent, navigationRepair, rangePrediction, continuityOfOrbits, hermiteReference} {
			defaults, _ := options.defaults(reflect.New(kind).Elem().Interface())
			for _, value := range []any{defaults, reflect.New(kind).Elem().Interface()} {
				if use == differentialSolve && (kind == reflect.TypeFor[SPPInputsV2]() || kind == reflect.TypeFor[SPPInputsV3]()) && !reflect.ValueOf(value).IsZero() {
					// The corrections are on in the defaults of a position solve.
					requireInvalidArgumentNaming(t, kind.Name(), checkModes(use, value), "SPPConfig.Ionosphere")
					continue
				}
				if err := checkModes(use, value); err != nil {
					t.Errorf("%s unchanged: %v", kind.Name(), err)
				}
			}
		}
	}
}

// A clock without a position is accepted, although a solve that finds its own
// start does not read it.
func TestInitialClockWithoutAPosition(t *testing.T) {
	clock := [4]float64{0, 0, 0, 30}
	if err := checkModes(anyUse, SPPConfig{InitialGuess: clock}, RINEXSPPOptions{InitialGuess: clock}); err != nil {
		t.Error(err)
	}
}

// modeChoice sets one field that may choose a mode.
type modeChoice struct {
	path, value string
	set         func(reflect.Value)
}

func modeChoices(kind reflect.Type, prefix string, depth int) []modeChoice {
	var result []modeChoice
	for i := range kind.NumField() {
		field := kind.Field(i)
		if !field.IsExported() {
			continue
		}
		path := prefix + field.Name
		add := func(value any, change func(reflect.Value)) {
			result = append(result, modeChoice{path, fmt.Sprint(value), func(options reflect.Value) {
				if target := fieldAt(options, path); target.CanSet() {
					change(target)
				}
			}})
		}
		switch field.Type.Kind() {
		case reflect.Bool:
			for _, on := range []bool{false, true} {
				add(on, func(value reflect.Value) { value.SetBool(on) })
			}
		case reflect.Uint32:
			count := uint64(7)
			if field.Type == reflect.TypeFor[EphemerisSourceKind]() {
				count = 8
			}
			for number := range count {
				add(number, func(value reflect.Value) { value.SetUint(number) })
			}
		case reflect.Pointer, reflect.Slice:
			add("nil", func(value reflect.Value) { value.SetZero() })
			add("set", func(value reflect.Value) {
				if value.Kind() == reflect.Pointer {
					value.Set(reflect.New(value.Type().Elem()))
				} else {
					value.Set(reflect.MakeSlice(value.Type(), 1, 1))
				}
			})
		case reflect.Struct:
			if depth > 0 {
				result = append(result, modeChoices(field.Type, path+".", depth-1)...)
			}
		}
	}
	return result
}

// acceptingModes finds a mode that accepts a stated field and returns the
// fields that decide about it, each with the values that keep it accepted.
func acceptingModes(t *testing.T, kind reflect.Type, options modeOptions, rule modeRule, field string) string {
	t.Helper()
	defaults, _ := options.defaults(reflect.New(kind).Elem().Interface())
	accepted := func(choices ...modeChoice) bool {
		value := reflect.New(kind).Elem()
		for _, choice := range choices {
			choice.set(value)
		}
		target := fieldAt(value, field)
		if _, known := options.defaults(value.Interface()); !known || !target.CanSet() {
			return false
		}
		if usual := fieldAt(reflect.ValueOf(defaults), field); usual.Kind() == reflect.Bool && usual.Bool() {
			target.SetBool(false)
			stateZero(value, field)
		} else {
			target.Set(probe(t, target.Type(), usual))
		}
		return modeOptions{options.complete, options.defaults, []modeRule{rule}}.check(rule.use, value) == nil
	}
	choices := modeChoices(kind, "", 2)
	describe := func(base ...modeChoice) string {
		var result []string
		for i := 0; i < len(choices); {
			path, values, all := choices[i].path, []string(nil), true
			for ; i < len(choices) && choices[i].path == path; i++ {
				if path != field && accepted(append(base[:len(base):len(base)], choices[i])...) {
					values = append(values, choices[i].value)
				} else if path != field {
					all = false
				}
			}
			if !all {
				result = append(result, path+" "+strings.Join(values, ","))
			}
		}
		return strings.Join(result, "; ")
	}
	if accepted() {
		return describe()
	}
	for _, first := range choices {
		if first.path != field && accepted(first) {
			return describe(first)
		}
	}
	for _, first := range choices {
		for _, second := range choices {
			if first.path != field && second.path != field && accepted(first, second) {
				return describe(first, second)
			}
		}
	}
	return "none"
}

// TestModeTableAcceptsInTheListedModes pins, for each rule, the modes that read
// its fields. A number that no constant has is accepted here; C refuses it.
func TestModeTableAcceptsInTheListedModes(t *testing.T) {
	seen := map[string]bool{}
	for kind, options := range modeTable {
		if _, ok := options.defaults(reflect.New(kind).Elem().Interface()); !ok {
			t.Fatalf("%s has no defaults", kind.Name())
		}
		for _, rule := range options.rules {
			if rule.never {
				continue
			}
			for _, field := range rule.fields {
				name := kind.Name() + "." + field
				seen[name] = true
				if got := acceptingModes(t, kind, options, rule, field); got != modesOfFields[name] {
					t.Errorf("%q: %q,", name, got)
				}
			}
		}
	}
	for name := range modesOfFields {
		if !seen[name] {
			t.Errorf("%s has no rule", name)
		}
	}
}

// modesOfFields holds the fields that decide whether a field of modeTable is
// read, each with the values that let it be read.
var modesOfFields = map[string]string{
	"PPPSSRBiasOptions.Continuity":                                                             "HasApplyPhaseBiases false",
	"RTKReferenceChoice.ReferenceSatellite":                                                    "ReferenceMode 1,3,4,5,6",
	"RTKReferenceChoice.ReferencePerSystem":                                                    "ReferenceMode 2,3,4,5,6",
	"StaticReferenceStationRinexConfig.CodePolicy":                                             "HasEnableCodeDGNSS false",
	"SP3ContinuityPolicy.OrbitTolerance":                                                       "OrbitClass 0,1,2; HasResidualToleranceEnabled false; HasResidualToleranceM false",
	"SP3ContinuityPolicy.ResidualToleranceM":                                                   "OrbitClass 0,1,2; HasResidualToleranceEnabled false",
	"RTKWideLaneArcConfig.CycleSlipPolicy":                                                     "NoCycleSlipSearch false",
	"PPPAutoInitOptions.Policy":                                                                "HasInitialGuess false",
	"PPPAutoInitOptions.FollowPPPTroposphere":                                                  "HasInitialGuess false",
	"RTKArcPreprocessing.CycleSlip":                                                            "NoCycleSlipSearch false",
	"CCSDSCDSEpoch.AgencyMJD":                                                                  "Kind 1,2,3,4,5,6",
	"CCSDSCDSTime.Microseconds":                                                                "SubmillisResolution 1,3,4,5,6",
	"CCSDSCDSTime.Picoseconds":                                                                 "SubmillisResolution 2,3,4,5,6",
	"CCSDSCUCEpoch.AgencyEpochMJD":                                                             "Kind 1,2,3,4,5,6",
	"CCSDSCUCEpoch.AgencyScale":                                                                "Kind 1,2,3,4,5,6",
	"EmissionMediaOptions.GalileoNeQuickAI0":                                                   "IonosphereKind 2,5,6",
	"EmissionMediaOptions.GalileoNeQuickAI1":                                                   "IonosphereKind 2,5,6",
	"EmissionMediaOptions.GalileoNeQuickAI2":                                                   "IonosphereKind 2,5,6",
	"EmissionMediaOptions.IONEX":                                                               "IonosphereKind 0,3,4,5,6",
	"EmissionMediaOptions.IONEXPolicy":                                                         "IONEX set; IonosphereKind 0,4,5,6",
	"EmissionMediaOptions.IONEXPolicyEnabled":                                                  "IONEX set; IonosphereKind 0,4,5,6",
	"EmissionMediaOptions.KlobucharAlpha":                                                      "IonosphereKind 1,5,6",
	"EmissionMediaOptions.KlobucharBeta":                                                       "IonosphereKind 1,5,6",
	"EmissionMediaOptions.PressureHPA":                                                         "TroposphereEnabled true",
	"EmissionMediaOptions.RelativeHumidity":                                                    "TroposphereEnabled true",
	"EmissionMediaOptions.TemperatureK":                                                        "TroposphereEnabled true",
	"EmissionMediaOptions.TropoMappingModel":                                                   "TroposphereEnabled true",
	"EmissionMediaOptions.TropoVMF1Ah":                                                         "TroposphereEnabled true; TropoMappingModel 1,2,3,4,5,6",
	"EmissionMediaOptions.TropoVMF1Aw":                                                         "TroposphereEnabled true; TropoMappingModel 1,2,3,4,5,6",
	"EphemerisSourceRef.Broadcast":                                                             "Kind 1,4,5,7",
	"GeometryDOPOptions.Selection.Satellites":                                                  "Satellites nil",
	"GeometryDOPOptions.Selection.Systems":                                                     "Satellites nil",
	"EphemerisSourceRef.Functions":                                                             "Kind 6,7",
	"EphemerisSourceRef.PreciseArtifact":                                                       "Kind 3,7",
	"EphemerisSourceRef.PreciseInterpolant":                                                    "Kind 2,7",
	"EphemerisSourceRef.SBASGeoSatellite":                                                      "Kind 4,7",
	"EphemerisSourceRef.SBASMode":                                                              "Kind 4,7",
	"EphemerisSourceRef.SBASStore":                                                             "Kind 4,7",
	"EphemerisSourceRef.SP3":                                                                   "Kind 0,7",
	"EphemerisSourceRef.SSRAllowRegionalProvider":                                              "Kind 5,7",
	"EphemerisSourceRef.SSRMissingAction":                                                      "Kind 5,7",
	"EphemerisSourceRef.SSRRegionalProviderID":                                                 "Kind 5,7",
	"EphemerisSourceRef.HasSSRStaleness":                                                       "Kind 5,7",
	"EphemerisSourceRef.SSRSizePolicy":                                                         "Kind 5,7",
	"EphemerisSourceRef.SSRRegionalProviders":                                                  "Kind 5,7",
	"EphemerisSourceRef.SSRSatelliteAntennas":                                                  "Kind 5,7",
	"EphemerisSourceRef.SSRSatelliteAttitude":                                                  "Kind 5,7",
	"EphemerisSourceRef.SSRPermissiveUT1":                                                      "Kind 5,7",
	"EphemerisSourceRef.SSRUT1Departure":                                                       "Kind 5,7",
	"EphemerisSourceRef.SSRStalenessS":                                                         "Kind 5,7",
	"EphemerisSourceRef.SSRStore":                                                              "Kind 5,7",
	"FDEOptions.Weights":                                                                       "WeightsMode 2,3,4,5,6",
	"GeodeticTrajectoryFitOptions.FScaleM":                                                     "Loss 1,2,3,4,5,6",
	"GeofenceUncertainty.CovarianceM2":                                                         "Kind 0,1,3,4,5,6",
	"GeofenceUncertainty.RadiusM":                                                              "Kind 2,3,4,5,6",
	"GeoidQuery.HeightM":                                                                       "Kind 1,2,3,4,5,6",
	"ISO8601FormatOptions.FractionalDigits":                                                    "PrecisionMode 0,2,3,4,5,6",
	"MediaPredictOptions.GalileoNeQuickAI0":                                                    "IonosphereKind 2,5,6",
	"MediaPredictOptions.GalileoNeQuickAI1":                                                    "IonosphereKind 2,5,6",
	"MediaPredictOptions.GalileoNeQuickAI2":                                                    "IonosphereKind 2,5,6",
	"MediaPredictOptions.IONEX":                                                                "IonosphereKind 0,3,4,5,6",
	"MediaPredictOptions.IONEXPolicy":                                                          "IonosphereKind 4,5,6",
	"MediaPredictOptions.KlobucharAlpha":                                                       "IonosphereKind 1,5,6",
	"MediaPredictOptions.KlobucharBeta":                                                        "IonosphereKind 1,5,6",
	"MediaPredictOptions.Met":                                                                  "TroposphereEnabled true",
	"MediaPredictOptions.TropoMappingModel":                                                    "TroposphereEnabled true",
	"MediaPredictOptions.TropoVMF1Ah":                                                          "TroposphereEnabled true; TropoMappingModel 1,2,3,4,5,6",
	"MediaPredictOptions.TropoVMF1Aw":                                                          "TroposphereEnabled true; TropoMappingModel 1,2,3,4,5,6",
	"OrbitFitOptions.ForceComponents.EarthRadiationPressure":                                   "ForceModel 0,3,4,5,6",
	"OrbitFitOptions.ForceComponents.HasEarthRadiationPressure":                                "ForceModel 0,3,4,5,6",
	"OrbitFitOptions.ForceComponents.HasRelativity":                                            "ForceModel 0,3,4,5,6",
	"OrbitFitOptions.ForceComponents.HasSolarRadiationPressure":                                "ForceModel 0,3,4,5,6",
	"OrbitFitOptions.ForceComponents.HasSolidEarthPoleTide":                                    "ForceModel 3,6",
	"OrbitFitOptions.ForceComponents.HasSolidEarthTide":                                        "ForceModel 3,6",
	"OrbitFitOptions.ForceComponents.HasSphericalHarmonic":                                     "ForceModel 3,5,6",
	"OrbitFitOptions.ForceComponents.HasThirdBody":                                             "ForceModel 0,3,4,5,6; ForceComponents.ThirdBodySun false; ForceComponents.ThirdBodyMoon false",
	"OrbitFitOptions.ForceComponents.HasZonal":                                                 "ForceModel 0,3,4,6; ForceComponents.ZonalMaxDegree 0,6",
	"OrbitFitOptions.ForceComponents.SolarRadiationPressure":                                   "ForceModel 0,3,4,5,6",
	"OrbitFitOptions.ForceComponents.SphericalHarmonicMaxDegree":                               "ForceModel 3,5,6",
	"OrbitFitOptions.ForceComponents.SphericalHarmonicMaxOrder":                                "ForceModel 3,5,6",
	"OrbitFitOptions.ForceComponents.ThirdBodyMoon":                                            "ForceModel 0,3,4,5,6; ForceComponents.ThirdBodySun false",
	"OrbitFitOptions.ForceComponents.ThirdBodySun":                                             "ForceModel 0,3,4,5,6; ForceComponents.ThirdBodyMoon false",
	"OrbitFitOptions.ForceComponents.TwoBodyMuKm3PerS2":                                        "ForceModel 3,6",
	"OrbitFitOptions.ForceComponents.ZonalMaxDegree":                                           "ForceModel 3,6",
	"OrbitFitOptionsV2.LinearSolve":                                                            "Estimator 0,2,3,4,5,6",
	"OrbitFrame.FrameLabel":                                                                    "Kind 0,2,3,4,5,6",
	"OrbitParameterFitOptions.ForceComponents.EarthRadiationPressure":                          "ForceModel 0,3,4,5,6",
	"OrbitParameterFitOptions.ForceComponents.HasEarthRadiationPressure":                       "ForceModel 0,3,4,5,6",
	"OrbitParameterFitOptions.ForceComponents.HasRelativity":                                   "ForceModel 0,3,4,5,6",
	"OrbitParameterFitOptions.ForceComponents.HasSolarRadiationPressure":                       "ForceModel 0,3,4,5,6",
	"OrbitParameterFitOptions.ForceComponents.HasSolidEarthPoleTide":                           "ForceModel 3,6",
	"OrbitParameterFitOptions.ForceComponents.HasSolidEarthTide":                               "ForceModel 3,6",
	"OrbitParameterFitOptions.ForceComponents.HasSphericalHarmonic":                            "ForceModel 3,5,6",
	"OrbitParameterFitOptions.ForceComponents.HasThirdBody":                                    "ForceModel 0,3,4,5,6; ForceComponents.ThirdBodySun false; ForceComponents.ThirdBodyMoon false",
	"OrbitParameterFitOptions.ForceComponents.HasZonal":                                        "ForceModel 0,3,4,6; ForceComponents.ZonalMaxDegree 0,6",
	"OrbitParameterFitOptions.ForceComponents.SolarRadiationPressure":                          "ForceModel 0,3,4,5,6",
	"OrbitParameterFitOptions.ForceComponents.SphericalHarmonicMaxDegree":                      "ForceModel 3,5,6",
	"OrbitParameterFitOptions.ForceComponents.SphericalHarmonicMaxOrder":                       "ForceModel 3,5,6",
	"OrbitParameterFitOptions.ForceComponents.ThirdBodyMoon":                                   "ForceModel 0,3,4,5,6; ForceComponents.ThirdBodySun false",
	"OrbitParameterFitOptions.ForceComponents.ThirdBodySun":                                    "ForceModel 0,3,4,5,6; ForceComponents.ThirdBodyMoon false",
	"OrbitParameterFitOptions.ForceComponents.TwoBodyMuKm3PerS2":                               "ForceModel 3,6",
	"OrbitParameterFitOptions.ForceComponents.ZonalMaxDegree":                                  "ForceModel 3,6",
	"PPPAutoInitOptions.SPPInitialGuess":                                                       "HasInitialGuess false",
	"PPPAutoInitOptions.SPPPressureHPA":                                                        "HasInitialGuess false; SPPTroposphere true",
	"PPPAutoInitOptions.SPPRelativeHumidity":                                                   "HasInitialGuess false; SPPTroposphere true",
	"PPPAutoInitOptions.SPPTemperatureK":                                                       "HasInitialGuess false; SPPTroposphere true",
	"PPPAutoInitOptions.SPPTroposphere":                                                        "HasInitialGuess false",
	"PPPCorrectionsOptions.CodeBiasClockReference":                                             "CodeBias set",
	"PPPCorrectionsOptions.CodeBiasSatellitePairs":                                             "CodeBias set",
	"PPPCorrectionsOptions.CodeBiasSystemPairs":                                                "CodeBias set",
	"PPPKinematicMotionModel.VelocityMS":                                                       "Kind 1,2,3,4,5,6",
	"PPPTroposphereOptions.EstimateTropoGradient":                                              "Enabled true",
	"PPPTroposphereOptions.EstimateZTD":                                                        "Enabled true",
	"PPPTroposphereOptions.Mapping":                                                            "Enabled true",
	"PPPTroposphereOptions.PressureHPA":                                                        "Enabled true",
	"PPPTroposphereOptions.RelativeHumidity":                                                   "Enabled true",
	"PPPTroposphereOptions.TemperatureK":                                                       "Enabled true",
	"PPPTroposphereOptions.VMFSamples":                                                         "Enabled true; Mapping 1,2,3,4,5,6",
	"ProcessNoise.NormalKm2S3":                                                                 "Kind 1,2,3,4,5,6",
	"ProcessNoise.RadialKm2S3":                                                                 "Kind 1,2,3,4,5,6",
	"ProcessNoise.TransverseKm2S3":                                                             "Kind 1,2,3,4,5,6",
	"PropagationConfig.ForceComponents.EarthRadiationPressure":                                 "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.HasEarthRadiationPressure":                              "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.HasRelativity":                                          "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.HasSolarRadiationPressure":                              "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.HasSolidEarthPoleTide":                                  "ForceModel 3,6",
	"PropagationConfig.ForceComponents.HasSolidEarthTide":                                      "ForceModel 3,6",
	"PropagationConfig.ForceComponents.HasSphericalHarmonic":                                   "ForceModel 3,5,6",
	"PropagationConfig.ForceComponents.HasThirdBody":                                           "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.HasZonal":                                               "ForceModel 3,4,6",
	"PropagationConfig.ForceComponents.SolarRadiationPressure":                                 "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.SphericalHarmonicMaxDegree":                             "ForceModel 3,5,6",
	"PropagationConfig.ForceComponents.SphericalHarmonicMaxOrder":                              "ForceModel 3,5,6",
	"PropagationConfig.ForceComponents.ThirdBodyMoon":                                          "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.ThirdBodySun":                                           "ForceModel 3,4,5,6",
	"PropagationConfig.ForceComponents.TwoBodyMuKm3PerS2":                                      "ForceModel 3,6",
	"PropagationConfig.ForceComponents.ZonalMaxDegree":                                         "ForceModel 3,6",
	"PseudorangeVarianceOptions.CN0DBHz":                                                       "Model 1,2,3,4,5,6",
	"PseudorangeVarianceOptions.CN0ScaleM2":                                                    "Model 1,2,3,4,5,6",
	"RAIMOptions.Weights":                                                                      "WeightsMode 2,3,4,5,6",
	"RTKArcConfig.ReferencePerSystem":                                                          "ReferenceMode 2,3,4,5,6",
	"RTKArcConfig.ReferenceSatellite":                                                          "ReferenceMode 1,3,4,5,6",
	"RTKFixedOptions.PartialMinAmbiguities":                                                    "PartialAmbiguityResolution true",
	"RTKIonosphereFreeArcConfig.ReferencePerSystem":                                            "ReferenceMode 2,3,4,5,6",
	"RTKIonosphereFreeArcConfig.ReferenceSatellite":                                            "ReferenceMode 1,3,4,5,6",
	"RTKLIBSPPInputs.KlobucharAlpha":                                                           "Ionosphere true",
	"RTKLIBSPPInputs.KlobucharBeta":                                                            "Ionosphere true",
	"RTKRINEXStaticBaselineConfig.ReferencePerSystem":                                          "ReferenceMode 2,3,4,5,6",
	"RTKRINEXStaticBaselineConfig.ReferenceSatellite":                                          "ReferenceMode 1,3,4,5,6",
	"RTKRINEXWideLaneFixedConfig.ReferencePerSystem":                                           "ReferenceMode 2,3,4,5,6",
	"RTKRINEXWideLaneFixedConfig.ReferenceSatellite":                                           "ReferenceMode 1,3,4,5,6",
	"RTKRINEXWideLaneOptions.CycleSlipOptions":                                                 "NoCycleSlipSearch false",
	"RTKRINEXWideLaneOptions.CycleSlipPolicy":                                                  "NoCycleSlipSearch false",
	"RTKWideLaneArcConfig.CycleSlipOptions":                                                    "NoCycleSlipSearch false",
	"RTKWideLaneArcConfig.ReferencePerSystem":                                                  "ReferenceMode 2,3,4,5,6",
	"RTKWideLaneArcConfig.ReferenceSatellite":                                                  "ReferenceMode 1,3,4,5,6",
	"RTKWideLaneFixedArcConfig.SequentialConfig":                                               "SolveBranch 1,2,3,4,5,6",
	"RTKWideLaneFixedArcConfig.SequentialConfig.ReferenceMode":                                 "WideLane.ReferenceMode 1; WideLane.ReferencePerSystem nil; SequentialConfig.ReferencePerSystem nil",
	"RTKWideLaneFixedArcConfig.SequentialConfig.ReferencePerSystem":                            "WideLane.ReferenceMode 0; WideLane.ReferencePerSystem set; SequentialConfig.ReferenceMode 0",
	"RTKWideLaneFixedArcConfig.SequentialConfig.ReferenceSatellite":                            "none",
	"RTKWideLaneFixedArcConfig.StaticConfig":                                                   "SolveBranch 0,2,3,4,5,6",
	"RTKWideLaneFixedArcConfig.StaticConfig.Arc.ReferenceMode":                                 "WideLane.ReferenceMode 1; WideLane.ReferencePerSystem nil; StaticConfig.Arc.ReferencePerSystem nil",
	"RTKWideLaneFixedArcConfig.StaticConfig.Arc.ReferencePerSystem":                            "WideLane.ReferenceMode 0; WideLane.ReferencePerSystem set; StaticConfig.Arc.ReferenceMode 0",
	"RTKWideLaneFixedArcConfig.StaticConfig.Arc.ReferenceSatellite":                            "none",
	"RelposOptions.AmbiguityElevationMaskRad":                                                  "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.AmbiguityFilter":                                                            "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.HoldElevationMaskRad":                                                       "AmbiguityMode 0,4,5,6",
	"RelposOptions.HoldVarianceCycles2":                                                        "AmbiguityMode 0,4,5,6",
	"RelposOptions.MaxPositionVarianceM2":                                                      "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.MaxRatioThreshold":                                                          "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.MinDropSatellites":                                                          "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.MinFix":                                                                     "AmbiguityMode 0,4,5,6",
	"RelposOptions.MinFixSatellites":                                                           "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.MinHoldSatellites":                                                          "AmbiguityMode 0,4,5,6",
	"RelposOptions.MinRatioThreshold":                                                          "AmbiguityMode 0,2,3,4,5,6",
	"RelposOptions.RatioThreshold":                                                             "AmbiguityMode 0,2,3,4,5,6",
	"SGP4FitConfig.EpochJDFraction":                                                            "EpochKind 4,5,6",
	"SGP4FitConfig.EpochJDWhole":                                                               "EpochKind 4,5,6",
	"SGP4FitConfig.EpochSampleIndex":                                                           "EpochKind 3,5,6",
	"SGP4FitConfig.FScale":                                                                     "Loss 1,2,3,4,5,6",
	"SGP4FitConfig.XScaleValues":                                                               "XScaleKind 2,4,5,6",
	"SP3ContinuityPolicy.ExplicitMaxSpeedMPS":                                                  "SpeedBoundKind 2,3,4,5,6; OrbitClass 0,1,2",
	"SP3MergeOptions.PrecedenceScope":                                                          "Combine 2,3,4,5,6",
	"SPPConfig.KlobucharAlpha":                                                                 "Ionosphere true",
	"SPPConfig.KlobucharBeta":                                                                  "Ionosphere true",
	"SPPConfig.Models.TroposphereModel":                                                        "Troposphere true",
	"SPPConfig.PressureHPA":                                                                    "Troposphere true",
	"SPPConfig.RelativeHumidity":                                                               "Troposphere true",
	"SPPConfig.TemperatureK":                                                                   "Troposphere true",
	"SPPInputsV2.BeidouKlobucharAlpha":                                                         "Base.Ionosphere true",
	"SPPInputsV2.BeidouKlobucharBeta":                                                          "Base.Ionosphere true",
	"SPPInputsV2.Models.TroposphereModel":                                                      "Base.Troposphere true",
	"SPPInputsV3.GalileoNeQuick":                                                               "Base.Base.Ionosphere true",
	"SPPInputsV3.Models.TroposphereModel":                                                      "Base.Base.Troposphere true; Models set",
	"SPPInputsV3.SBASIono":                                                                     "Base.Base.Ionosphere true",
	"SatelliteSelection.Satellites":                                                            "Kind 2,3,4,5,6",
	"SatelliteSelection.System":                                                                "Kind 1,3,4,5,6",
	"SeasonOptions.LimitBetaRad":                                                               "LimitKind 2,3,4,5,6",
	"SiderealFilterOptions.EWMAAlpha":                                                          "TemplateMethod 2,3,4,5,6",
	"SourceLocateOptions.FScaleS":                                                              "Loss 1,2,3,4,5,6",
	"SourceLocateOptions.ReferenceSensor":                                                      "Mode 1,2,3,4,5,6",
	"StaticReferenceStationRinexConfig.Carrier.BaseM":                                          "EnableCarrierRTK false; HasEnableCarrierRTK true",
	"TCAPCOptions.PrimaryCovarianceKm2":                                                        "UseDefaultCovariance false",
	"TCAPCOptions.SecondaryCovarianceKm2":                                                      "UseDefaultCovariance false",
	"TCAPCOptionsV2.PrimaryCovarianceKm2":                                                      "UseDefaultPrimaryCovariance false",
	"TCAPCOptionsV2.SecondaryCovarianceKm2":                                                    "UseDefaultSecondaryCovariance false",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.EarthRadiationPressure":     "ForceModel 3,4,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasEarthRadiationPressure":  "ForceModel 3,4,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasRelativity":              "ForceModel 3,4,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasSolarRadiationPressure":  "ForceModel 3,4,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasSolidEarthPoleTide":      "ForceModel 3,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasSolidEarthTide":          "ForceModel 3,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasSphericalHarmonic":       "ForceModel 3,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasThirdBody":               "ForceModel 3,4,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.HasZonal":                   "ForceModel 3,4,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.SolarRadiationPressure":     "ForceModel 3,4,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.SphericalHarmonicMaxDegree": "ForceModel 3,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.SphericalHarmonicMaxOrder":  "ForceModel 3,5,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.ThirdBodyMoon":              "ForceModel 3,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.ThirdBodySun":               "ForceModel 3,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.TwoBodyMuKm3PerS2":          "ForceModel 3,6; ForceOptions set",
	"TCAPropagatedCovariancePCOptions.ForceOptions.ForceComponents.ZonalMaxDegree":             "ForceModel 3,6; ForceOptions set",
	"TRLSProblem.A":                   "Kind 0",
	"TRLSProblem.B":                   "Kind 0",
	"TRLSProblem.Degree":              "Kind 1",
	"TRLSProblem.FScale":              "Kind 0,1,2; Loss 1,2,3,4,5,6",
	"TRLSProblem.M":                   "Kind 0",
	"TRLSProblem.N":                   "Kind 0",
	"TRLSProblem.T":                   "Kind 1,2",
	"TRLSProblem.XScaleValues":        "Kind 0,1,2; XScaleMode 2,3,4,5,6",
	"TRLSProblem.Y":                   "Kind 1,2",
	"TRLSSolveOptions.DiffStepScalar": "DiffStep 1,3,4,5,6",
	"TRLSSolveOptions.DiffStepValues": "DiffStep 2,3,4,5,6",
	"TauGrid.AveragingFactors":        "Kind 2,3,4,5,6",
	"TropoMappingOptions.VMF1Ah":      "Model 1,2,3,4,5,6",
	"TropoMappingOptions.VMF1Aw":      "Model 1,2,3,4,5,6",
}

// TestValuesThatAgreeWithTheMode checks that a stated value is accepted, and
// changes nothing, where the mode has it anyway.
func TestValuesThatAgreeWithTheMode(t *testing.T) {
	states := func(model PropagationForceModel, components ForceModelComponents) []CartesianState {
		config := PropagationConfig{PositionKm: [3]float64{7000, 100, 50}, VelocityKmPerS: [3]float64{0, 7.4, 1}, ForceModel: model, ForceComponents: components}
		return orbitalResult[[]CartesianState](t)(orbitalResource[*Ephemeris](t)(PropagateState(config, []float64{0, 3000})).States())
	}
	moonAndSun := ForceModelComponents{HasTwoBody: true, HasThirdBody: true, ThirdBodySun: true, ThirdBodyMoon: true, HasRelativity: true}
	phaseA := moonAndSun
	phaseA.HasZonal, phaseA.ZonalMaxDegree = true, 6
	for model, components := range map[PropagationForceModel]ForceModelComponents{
		PropagationForceModelTwoBody:     {HasTwoBody: true},
		PropagationForceModelTwoBodyJ2:   {HasTwoBody: true, HasZonal: true, ZonalMaxDegree: 2},
		PropagationForceModelEarthPhaseA: phaseA,
		PropagationForceModelEarthPhaseB: moonAndSun,
	} {
		if got, want := states(model, components), states(model, ForceModelComponents{}); !reflect.DeepEqual(got, want) {
			t.Errorf("force model %d with its own forces: %v, want %v", model, got, want)
		}
	}
	other := PropagationConfig{PositionKm: [3]float64{7000, 0, 0}, VelocityKmPerS: [3]float64{0, 7.4, 1}, ForceModel: PropagationForceModelTwoBodyJ2, ForceComponents: ForceModelComponents{HasZonal: true, ZonalMaxDegree: 4}}
	_, err := PropagateState(other, []float64{0, 60})
	requireInvalidArgumentNaming(t, "J2 with degree 4", err, "ForceComponents.HasZonal")

	station, at := AlmanacStation{LatitudeDeg: 51.5, LongitudeDeg: -0.13, AltitudeKm: 0.08}, time.Date(2024, 3, 5, 12, 0, 0, 0, time.UTC)
	for _, target := range []ObserveTargetKind{ObserveSun, ObserveMoon} {
		_, err := ObserveBody(station, at, target, nil, 0, nil, nil, &ObserveOptions{XPRad: 1e-6})
		requireInvalidArgumentNaming(t, "polar motion", err, "ObserveOptions.XPRad")
	}

	// An entry with its own density has the C/N0 model, with the stated scale.
	entries := []WeightEntry{{SatelliteID: "G01", ElevationDeg: 30, HasCN0: true, CN0DBHz: 40}, {SatelliteID: "G02", ElevationDeg: 30}}
	options := PseudorangeVarianceOptions{AM: .3, BM: .3, CN0ScaleM2: 2500}
	variance := .3*.3 + .3*.3/.25
	want := []float64{math.Sqrt(variance + 2500*1e-4), math.Sqrt(variance)}
	sigmas := orbitalResult[[]SigmaValue](t)(PseudorangeSigmas(entries, options))
	weights := orbitalResult[[]SigmaValue](t)(WeightVector(entries, options))
	for i := range want {
		if !sigmas[i].Present || math.Abs(sigmas[i].Value-want[i]) > 1e-12 || !weights[i].Present || math.Abs(weights[i].Value*want[i]*want[i]-1) > 1e-12 {
			t.Errorf("entry %d: sigma %v, weight %v, want sigma %v", i, sigmas[i], weights[i], want[i])
		}
	}
	density := options
	density.CN0DBHz = 40
	for name, call := range map[string]func() error{
		"scale without a density":    func() error { _, err := PseudorangeSigmas(entries[1:], options); return err },
		"weights without a density":  func() error { _, err := WeightVector(entries[1:], options); return err },
		"scale of a single variance": func() error { _, err := PseudorangeVariance(30, options); return err },
	} {
		requireInvalidArgumentNaming(t, name, call(), "PseudorangeVarianceOptions.CN0ScaleM2")
	}
	_, err = PseudorangeSigmas(entries, density)
	requireInvalidArgumentNaming(t, "density of the options", err, "PseudorangeVarianceOptions.CN0DBHz")
}

// TestResultsArePassedOnUnchanged gives records of the library, as they are, to
// the functions that take them.
func TestResultsArePassedOnUnchanged(t *testing.T) {
	epoch := orbitalResult[ClockEpoch](t)(InstantFromCCSDSCDS(CCSDSCDSTime{Days: 20000, MillisOfDay: 1500, SubmillisResolution: CCSDSCDSSubmillisMicroseconds, Microseconds: 250}))
	for _, from := range []CCSDSCDSEpoch{{}, {Kind: CCSDSCDSEpochAgency, AgencyMJD: 51544}} {
		for _, resolution := range []CCSDSCDSSubmillisResolution{CCSDSCDSSubmillisNone, CCSDSCDSSubmillisMicroseconds, CCSDSCDSSubmillisPicoseconds} {
			value, err := epoch.ToCCSDSCDS(from, CCSDSCDSDayWidthBits16, resolution)
			if err != nil {
				t.Fatalf("CDS resolution %d: %v", resolution, err)
			}
			data := orbitalResult[[]byte](t)(EncodeCCSDSCDS(value, true))
			var options *CCSDSCDSDecodeOptions
			if from.Kind == CCSDSCDSEpochAgency {
				options = &CCSDSCDSDecodeOptions{HasAgencyEpochMJD: true, AgencyEpochMJD: from.AgencyMJD}
			}
			decoded := orbitalResult[CCSDSCDSTime](t)(DecodeCCSDSCDS(data, options))
			orbitalResult[ClockEpoch](t)(InstantFromCCSDSCDS(decoded))
			orbitalEqual(t, string(data))(string(orbitalResult[[]byte](t)(EncodeCCSDSCDS(decoded, true))), nil)
		}
	}
	atomic := orbitalResult[ClockEpoch](t)(InstantFromCCSDSCUC(CCSDSCUCTime{CoarseOctets: 4, FineOctets: 2, CoarseSeconds: 2000000000}))
	for _, from := range []CCSDSCUCEpoch{{}, {Kind: CCSDSCUCEpochAgency, AgencyScale: TAI, AgencyEpochMJD: 51544}} {
		value := orbitalResult[CCSDSCUCTime](t)(atomic.ToCCSDSCUC(from, 4, 2))
		data := orbitalResult[[]byte](t)(EncodeCCSDSCUC(value, true))
		var options *CCSDSCUCDecodeOptions
		if from.Kind == CCSDSCUCEpochAgency {
			options = &CCSDSCUCDecodeOptions{HasAgencyEpoch: true, AgencyScale: TAI, AgencyEpochMJD: from.AgencyEpochMJD}
		}
		decoded := orbitalResult[CCSDSCUCTime](t)(DecodeCCSDSCUC(data, options))
		orbitalResult[ClockEpoch](t)(InstantFromCCSDSCUC(decoded))
		orbitalEqual(t, string(data))(string(orbitalResult[[]byte](t)(EncodeCCSDSCUC(decoded, true))), nil)
	}

	built := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
		RTCMMSMInfo{MessageNumber: 1094, System: GNSSSystemGalileo, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 17, EpochTime: 345600000}},
		[]RTCMMSMSatellite{{ID: 1, RoughRangeMS: 70, RoughRangeMod1: 512}, {ID: 2, RoughRangeMS: 71}},
		[]RTCMMSMSignal{{SatelliteID: 1, SignalID: 2, FinePseudorange: 10, CNR: 40}, {SatelliteID: 2, SignalID: 2, FinePseudorange: 10, CNR: 40}, {SatelliteID: 2, SignalID: 3, FinePseudorange: 10, CNR: 40}},
	))
	info := orbitalResult[RTCMMSMInfo](t)(built.MSMInfo(0))
	satellites := orbitalResult[[]RTCMMSMSatellite](t)(built.MSMSatellites(0))
	signals := orbitalResult[[]RTCMMSMSignal](t)(built.MSMSignals(0))
	if info.SatelliteCount != 2 || info.SignalCount != 3 {
		t.Fatalf("decoded MSM counts = %+v", info)
	}
	again := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(info, satellites, signals))
	orbitalEqual(t, string(orbitalResult[[]byte](t)(built.Frame(0))))(string(orbitalResult[[]byte](t)(again.Frame(0))), nil)

	broadcast := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/BRD400DLR_S_20261800000_01H_MN_trim.rnx")))
	count := 0
	for _, record := range orbitalResult[[]BroadcastRecord](t)(broadcast.Records()) {
		if record.CNAV.Present {
			count++
			if _, _, err := CNAVURANEDM(record.CNAV, record.CNAV.Top.Week, record.CNAV.Top.TOWSeconds); err != nil {
				t.Errorf("CNAV record of %s: %v", record.SatelliteID, err)
			}
		}
	}
	if count == 0 {
		t.Error("the file has no CNAV record")
	}

	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	solution := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV2(sp3, SPPInputsV2{Base: usedSPPConfig()})).Solution())
	input := RAIMInput{SatelliteIDs: solution.UsedSatelliteIDs, ResidualsM: solution.ResidualsM, VariancesM2: make([]float64, len(solution.ResidualsM))}
	for i := range input.VariancesM2 {
		input.VariancesM2[i] = 2
	}
	weights := map[string]float64{}
	for i, satellite := range input.SatelliteIDs {
		weights[satellite] = 0.5 + float64(i%2)
	}
	bare := RAIMInput{SatelliteIDs: input.SatelliteIDs, ResidualsM: input.ResidualsM}
	for _, options := range []RAIMOptions{{WeightsMode: FDEWeightsUnit}, {WeightsMode: FDEWeightsBySatellite, Weights: weights}} {
		want, _, err := RAIM(bare, options)
		if err != nil {
			t.Fatal(err)
		}
		if got, _, err := RAIM(input, options); err != nil || got != want {
			t.Errorf("RAIM with variances, weights %d: %+v, %v, want %+v", options.WeightsMode, got, err, want)
		}
	}
}
