package sidereon

import (
	"math"
	"reflect"
	"sync"
)

// One rule holds for each switch beside a value: a value that is not zero is
// stated, with or without its switch. The switch states a value of zero or
// false. A value that the engine returned beside a switch that is off does not
// turn the switch on.

// switchedFields names the switches that are not Has and the name of their
// field, with the fields they state.
var switchedFields = map[reflect.Type]map[string][]string{
	reflect.TypeFor[ARAIMSatelliteModel](): {
		"HasEffectiveIntegrity": {"EffectiveIntegrityM"},
		"HasEffectiveAccuracy":  {"EffectiveAccuracyM"},
	},
	reflect.TypeFor[BodySurfaceDirectStates](): {"HasSunPosition": {"SunPositionKm"}},
	reflect.TypeFor[BroadcastRecord]():         {"HasFitInterval": {"FitIntervalS"}},
	reflect.TypeFor[CCSDSCUCDecodeOptions]():   {"HasAgencyEpoch": {"AgencyScale", "AgencyEpochMJD"}},
	reflect.TypeFor[DecayConfig]():             {"MuKm3PerS2Enabled": {"MuKm3PerS2"}},
	reflect.TypeFor[EmissionMediaOptions]():    {"MinElevationEnabled": {"MinElevationRad"}, "IONEXPolicyEnabled": {"IONEXPolicy"}},
	reflect.TypeFor[EphemerisSourceRef]():      {"HasSSRStaleness": {"SSRStalenessS"}},
	reflect.TypeFor[FDEOptions]():              {"SystemsEnabled": {"Systems"}},
	reflect.TypeFor[ForceModelComponents](): {
		"TwoBodyMuKm3PerS2Enabled": {"TwoBodyMuKm3PerS2"},
		"HasZonal":                 {"ZonalMaxDegree"},
		"HasSphericalHarmonic":     {"SphericalHarmonicMaxDegree", "SphericalHarmonicMaxOrder"},
		"HasThirdBody":             {"ThirdBodySun", "ThirdBodyMoon"},
	},
	reflect.TypeFor[FusionIMUSpec](): {
		"HasAccelScaleInstability": {"AccelScaleInstabilityPPM"},
		"HasGyroScaleInstability":  {"GyroScaleInstabilityPPM"},
	},
	reflect.TypeFor[FusionLooseMeasurement]():       {"HasVelocity": {"VelocityECEFMPerS"}},
	reflect.TypeFor[GapFitOptions]():                {"UseCustomFit": {"Fit", "Environment"}},
	reflect.TypeFor[GeodeticPositionSample]():       {"CovariancePresent": {"CovarianceM2"}},
	reflect.TypeFor[GeodeticTrajectoryFitOptions](): {"MaxNFEVPresent": {"MaxNFEV"}},
	reflect.TypeFor[GeodeticTrajectoryModel]():      {"ReferenceEpochPresent": {"ReferenceEpochYear"}},
	reflect.TypeFor[IERS2010EopSample]():            {"HasPoleRates": {"PoleRatesRadS"}},
	reflect.TypeFor[InertialSimulationOptions](): {
		"HasRateRandomWalk": {"AccelRateRandomWalkMPerS2SqrtS", "GyroRateRandomWalkRadPerSSqrtS"},
	},
	reflect.TypeFor[GLONASSRecord](): {"HasMessageFrameTime": {"MessageFrameTimeS"}},
	reflect.TypeFor[IONOCorrections](): {
		"GPSPresent":         {"GPSAlpha", "GPSBeta"},
		"BeiDouPresent":      {"BeiDouAlpha", "BeiDouBeta"},
		"GalileoPresent":     {"GalileoAI0", "GalileoAI1", "GalileoAI2"},
		"QZSSPresent":        {"QZSSAlpha", "QZSSBeta"},
		"NavICPresent":       {"NavICAlpha", "NavICBeta"},
		"BeiDouBDGIMPresent": {"BeiDouBDGIM"},
	},
	reflect.TypeFor[NTRIPConfig](): {
		"HasCredentials": {"Username", "Password"},
		"HasGGAInterval": {"GGAIntervalS"},
	},
	reflect.TypeFor[ObservationQCOptions]():        {"HasIntervalOverride": {"IntervalOverrideS"}},
	reflect.TypeFor[ObserveOptions]():              {"HasPolarMotion": {"XPRad", "YPRad"}},
	reflect.TypeFor[OrbitFitOptions]():             {"MuKm3PerS2Enabled": {"MuKm3PerS2"}},
	reflect.TypeFor[PPPAutoInitOptions]():          {"HasInitialGuess": {"InitialGuessPosition", "InitialGuessClockM"}},
	reflect.TypeFor[PPPFixedConfig]():              {"HasElevationCutoff": {"ElevationCutoffDeg"}},
	reflect.TypeFor[PPPFloatConfig]():              {"HasElevationCutoff": {"ElevationCutoffDeg"}},
	reflect.TypeFor[PostEventSeed]():               {"HasIssueOfData": {"IssueOfDataIssue", "IssueOfDataMessage"}},
	reflect.TypeFor[PreciseEphemerisSample]():      {"HasClock": {"ClockS"}},
	reflect.TypeFor[PreciseEphemerisSampleV2]():    {"HasClock": {"ClockS"}},
	reflect.TypeFor[PreciseEphemerisStateSample](): {"HasClock": {"ClockS"}, "HasClockRate": {"ClockRateSS"}},
	reflect.TypeFor[PredictionQualityOptions]():    {"UseCustomSISREWeights": {"SISREWeights"}},
	reflect.TypeFor[PropagationConfig]():           {"MuEnabled": {"MuKm3S2"}},
	reflect.TypeFor[PseudorangeVarianceOptions]():  {"HasCN0": {"CN0DBHz"}},
	reflect.TypeFor[RAIMOptions]():                 {"SystemsEnabled": {"Systems"}},
	reflect.TypeFor[ReferenceState]():              {"HasClock": {"ClockS"}},
	reflect.TypeFor[RINEXRepairOptions]():          {"HasFileStamp": {"Program", "RunBy", "Date"}},
	reflect.TypeFor[RINEXSPPOptions]():             {"InitialGuessEnabled": {"InitialGuess"}, "RobustEnabled": {"Robust"}},
	reflect.TypeFor[RINEXSPPOptionsV3]():           {"SatellitesEnabled": {"Satellites"}},
	reflect.TypeFor[RTCMHelmertTransformation]():   {"HasRotationPoint": {"RotationPointX", "RotationPointY", "RotationPointZ"}},
	reflect.TypeFor[RTCMMSMSatellite]():            {"HasRoughPhaseRangeRate": {"RoughPhaseRangeRateMS"}},
	reflect.TypeFor[RTCMPreviousLock]():            {"HasMinLockTime": {"MinLockTimeMS"}},
	reflect.TypeFor[RTKArcEpoch]():                 {"HasPredictionTime": {"PredictionTimeS"}},
	reflect.TypeFor[RTKDualFrequencyArcEpoch]():    {"HasPredictionTime": {"PredictionTimeS"}},
	reflect.TypeFor[RTKResidualValidationOptions](): {
		"ThresholdSigmaEnabled": {"ThresholdSigma"},
	},
	reflect.TypeFor[SBASIGP]():          {"HasGIVEVariance": {"GIVEVarianceM2"}},
	reflect.TypeFor[SBASStoreOptions](): {"HasMaxStaleness": {"MaxStalenessS"}},
	reflect.TypeFor[SP3MergeOptions](): {
		"OutlierRejectEnabled":       {"OutlierRejectPositionTolerance", "OutlierRejectClockTolerance"},
		"TargetEpochIntervalEnabled": {"TargetEpochIntervalS"},
	},
	reflect.TypeFor[SPPInputsV2](): {
		"BeidouKlobucharEnabled": {"BeidouKlobucharAlpha", "BeidouKlobucharBeta"},
		"RobustEnabled":          {"Robust"},
	},
	reflect.TypeFor[SPPInputsV3](): {"GalileoNeQuickEnabled": {"GalileoNeQuick"}},
	reflect.TypeFor[SPPSolvePolicy](): {
		"UseValidationOptions": {"Validation"},
		"CoarseSearchEnabled":  {"CoarseSearchSeeds"},
	},
	reflect.TypeFor[SourceSensor]():          {"HasPropagationSpeed": {"PropagationSpeedMS"}},
	reflect.TypeFor[StaticPositionOptions](): {"RobustEnabled": {"Robust"}},
	reflect.TypeFor[StationTideEpoch]():      {"HasPolarMotion": {"XPArcsec", "YPArcsec"}},
	reflect.TypeFor[TCAPropagatedCovariancePCOptions](): {
		"MuKm3PerS2Enabled": {"MuKm3PerS2"},
	},
	reflect.TypeFor[TDMRecordInput](): {"HasObservableParticipant": {"ObservableParticipant"}},
	reflect.TypeFor[TECSample](): {
		"EpochJ2000WholeSPresent": {"EpochJ2000WholeS"},
		"HeightOffsetPresent":     {"HeightOffsetKm"},
		"RMSPresent":              {"RMSTECU"},
	},
	reflect.TypeFor[TECGridSamples](): {
		"RMSPresent":    {"RMSMAPsTECU"},
		"HeightPresent": {"HeightMapsKm"},
	},
	reflect.TypeFor[OptionalOrbitScalar](): {"Present": {"Value"}},
	reflect.TypeFor[TDMStringField]():      {"Present": {"Value"}},
	reflect.TypeFor[WeightEntry]():         {"HasCN0": {"CN0DBHz"}},
}

// switchPlan is a switch of a type with the fields it states, by index.
type switchPlan struct {
	name   string
	flag   int
	fields []int
}

type typeSwitches struct {
	switches []switchPlan
	nested   []int
}

var switchPlans sync.Map

// switchesOf finds the switches of a type and the fields that contain some.
func switchesOf(kind reflect.Type) typeSwitches {
	if known, ok := switchPlans.Load(kind); ok {
		return known.(typeSwitches)
	}
	var plan typeSwitches
	named := switchedFields[kind]
	for i := range kind.NumField() {
		field := kind.Field(i)
		if !field.IsExported() {
			continue
		}
		if field.Type.Kind() == reflect.Struct {
			inner := switchesOf(field.Type)
			if len(inner.switches)+len(inner.nested) > 0 {
				plan.nested = append(plan.nested, i)
			}
			continue
		}
		if field.Type.Kind() != reflect.Bool {
			continue
		}
		var fields []int
		for _, name := range statedNames(kind, field.Name, named) {
			if stated, ok := kind.FieldByName(name); ok && len(stated.Index) == 1 {
				fields = append(fields, stated.Index[0])
			}
		}
		if len(fields) > 0 {
			plan.switches = append(plan.switches, switchPlan{name: field.Name, flag: i, fields: fields})
		}
	}
	switchPlans.Store(kind, plan)
	return plan
}

// statedNames returns the fields that a switch states.
func statedNames(kind reflect.Type, flag string, named map[string][]string) []string {
	if fields := named[flag]; fields != nil {
		return fields
	}
	for field, name := range statedBy {
		if name == flag {
			return []string{field}
		}
	}
	for first, name := range groupFlags {
		if name != flag {
			continue
		}
		for _, group := range fieldGroups {
			if group[0] == first {
				return group
			}
		}
	}
	if len(flag) > 3 && flag[:3] == "Has" {
		return []string{flag[3:]}
	}
	return nil
}

// stateSwitches turns on each switch whose value is stated. The defaults can
// be the zero reflect.Value. With completed the options are completed next, and
// a default behind a switch that is on is then no reason to keep it off.
func stateSwitches(value, defaults reflect.Value, completed bool) {
	completed = completed && !wholeTypes[value.Type()]
	plan := switchesOf(value.Type())
	field := func(index int) reflect.Value {
		if !defaults.IsValid() {
			return reflect.Value{}
		}
		return defaults.Field(index)
	}
	for _, index := range plan.nested {
		stateSwitches(value.Field(index), field(index), completed)
	}
	// Options with a zero where the engine returned a value behind a switch
	// were written out, and then each value in them is stated. Completed options
	// have no such zero, so that completing them again changes nothing.
	written := !defaults.IsValid()
	for _, each := range plan.switches {
		for _, index := range each.fields {
			if value.Field(each.flag).Bool() || value.Field(index).Kind() == reflect.Bool || ownFields[value.Type().Field(index).Name] {
				continue
			}
			written = written || unset(value.Field(index)) && !unset(field(index))
		}
	}
	for _, each := range plan.switches {
		if value.Field(each.flag).Bool() {
			continue
		}
		stated, returned := false, !written && (!completed || !defaults.Field(each.flag).Bool())
		for _, index := range each.fields {
			stated = stated || !unset(value.Field(index))
			returned = returned && sameValue(value.Field(index), field(index))
		}
		if stated && !returned {
			value.Field(each.flag).SetBool(true)
		}
	}
}

// unset reports a value that states nothing without its switch: zero, an empty
// list, or the NaN that the engine returns for a value that is not there.
func unset(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Float64:
		return value.Float() == 0 || math.IsNaN(value.Float())
	case reflect.Slice, reflect.Map:
		return value.Len() == 0
	}
	return value.IsZero()
}

// sameValue compares two values. A NaN is the same as another one, because the
// engine returns it for a value that has no default.
func sameValue(a, b reflect.Value) bool {
	switch a.Kind() {
	case reflect.Float64:
		return a.Float() == b.Float() || math.IsNaN(a.Float()) && math.IsNaN(b.Float())
	case reflect.Struct:
		for i := range a.NumField() {
			if a.Type().Field(i).IsExported() && !sameValue(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice, reflect.Map:
		if a.Len() == 0 && b.Len() == 0 {
			return true
		}
	}
	return reflect.DeepEqual(a.Interface(), b.Interface())
}

// stated turns on the switches of the values that value states. It is for
// types without defaults of the engine; the others are completed.
func stated[T any](value T) T {
	stateSwitches(reflect.ValueOf(&value).Elem(), reflect.Value{}, false)
	return value
}

func statedPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}
	result := stated(*value)
	return &result
}

// state is stated for a type whose defaults have values beside their switches.
func (defaults optionDefaults[T]) state(value T) T {
	if values, ok := defaults(); ok {
		stateSwitches(reflect.ValueOf(&value).Elem(), reflect.ValueOf(&values).Elem(), false)
		return value
	}
	return stated(value)
}

func (defaults optionDefaults[T]) statePointer(value *T) *T {
	if value == nil {
		return nil
	}
	result := defaults.state(*value)
	return &result
}
