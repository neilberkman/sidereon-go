package sidereon

import (
	"reflect"
	"strings"
	"sync"
)

// A stated value that the chosen mode does not read is refused with the name
// of its field. A value that agrees with what happens anyway, such as the
// engine's default, is not refused. modeTable lists the modes and the fields;
// checkModes is called by each function that takes options of a listed type.

// Uses of a type that read fewer of its fields than others do.
const (
	anyUse               = ""
	automaticStart       = "automatic start"
	kinematicMeasurement = "kinematic measurement"
	analyticBody         = "analytic body"
	automaticFaultOrder  = "automatic fault order"
	differentialSolve    = "differential solve"
	identityOfMerge      = "identity of a merge"
	entriesWithCN0       = "entries with a carrier-to-noise density"
	integrityTest        = "integrity test"
	seasonGeometry       = "season geometry"
	turnSeasons          = "turn seasons"
	clockSeries          = "clock series of one satellite"
	seedAfterEvent       = "seed after an event"
	navigationRepair     = "navigation repair"
	rangePrediction      = "range prediction"
	continuityOfOrbits   = "continuity of two predictions"
	hermiteReference     = "Hermite reference"
)

// modeRule holds fields that are read only in some modes of their type.
type modeRule struct {
	use     string
	unless  string // a use that reads the fields in each mode
	applies func(options any) bool
	reason  string
	fields  []string
	never   bool
}

// modeOptions holds the rules of one type. complete returns the options as the
// engine takes them, and defaults those that apply without a statement.
type modeOptions struct {
	complete func(options any) any
	defaults func(options any) (any, bool)
	rules    []modeRule
}

func modeRules[T any](defaults func(T) (T, bool), complete func(T) T, rules ...modeRule) modeOptions {
	return modeOptions{
		complete: func(options any) any { return complete(options.(T)) },
		defaults: func(options any) (any, bool) { return defaults(options.(T)) },
		rules:    rules,
	}
}

// withDefaults is for a type that is completed with the engine's defaults.
func withDefaults[T any](defaults optionDefaults[T], rules ...modeRule) modeOptions {
	return modeRules(func(T) (T, bool) { return defaults() }, defaults.complete, rules...)
}

// withSwitches is for a type that is not completed, but has defaults.
func withSwitches[T any](defaults optionDefaults[T], rules ...modeRule) modeOptions {
	return modeRules(func(T) (T, bool) { return defaults() }, defaults.state, rules...)
}

// withoutDefaults is for a type whose zero value states nothing.
func withoutDefaults[T any](rules ...modeRule) modeOptions {
	return modeRules(func(T) (zero T, ok bool) { return zero, true }, stated[T], rules...)
}

// when lists fields that apply where the condition holds.
func when[T any](applies func(T) bool, reason string, fields ...string) modeRule {
	return modeRule{applies: func(options any) bool { return applies(options.(T)) }, reason: reason, fields: fields}
}

// never lists fields that one use of the type does not read.
func never(use, reason string, fields ...string) modeRule {
	return modeRule{use: use, applies: func(any) bool { return false }, reason: reason, fields: fields, never: true}
}

// exceptFor returns the rule for all uses but one.
func (rule modeRule) exceptFor(use string) modeRule {
	rule.unless = use
	return rule
}

var modeTable map[reflect.Type]modeOptions

// The table refers to conversions that call checkModes.
func init() { modeTable = newModeTable() }

func newModeTable() map[reflect.Type]modeOptions {
	table := map[reflect.Type]modeOptions{}
	add := func(kind reflect.Type, options modeOptions) { table[kind] = options }
	addPositioningModes(add)
	addPPPModes(add)
	addRTKModes(add)
	addForceModes(add)
	addMediaModes(add)
	addAnalysisModes(add)
	addTimeModes(add)
	return table
}

func addPositioningModes(add func(reflect.Type, modeOptions)) {
	const ionosphere, troposphere = "applies only with Ionosphere", "applies only with Troposphere"
	add(reflect.TypeFor[SPPConfig](), withDefaults(sppConfigDefaults,
		never(differentialSolve, "does not apply to a DGNSS solve, whose differential removes the common path delays", "Ionosphere", "Troposphere"),
		when(func(v SPPConfig) bool { return v.Ionosphere }, ionosphere, "KlobucharAlpha", "KlobucharBeta"),
		when(func(v SPPConfig) bool { return v.Troposphere }, troposphere, "PressureHPA", "TemperatureK", "RelativeHumidity", "Models.TroposphereModel"),
	))
	add(reflect.TypeFor[SPPInputsV2](), withSwitches(sppInputsV2Defaults,
		when(func(v SPPInputsV2) bool { return v.Base.Ionosphere }, ionosphere, "BeidouKlobucharAlpha", "BeidouKlobucharBeta"),
		when(func(v SPPInputsV2) bool { return v.Base.Troposphere }, troposphere, "Models.TroposphereModel"),
	))
	add(reflect.TypeFor[SPPInputsV3](), withSwitches(sppInputsV3Defaults,
		when(func(v SPPInputsV3) bool { return v.Base.Base.Ionosphere }, ionosphere, "GalileoNeQuick", "SBASIono"),
		when(func(v SPPInputsV3) bool { return v.Base.Base.Troposphere }, troposphere, "Models.TroposphereModel"),
	))
	add(reflect.TypeFor[RINEXSPPOptions](), withDefaults(rinexsppOptionsDefaults))
	add(reflect.TypeFor[RTKLIBSPPInputs](), withoutDefaults[RTKLIBSPPInputs](
		when(func(v RTKLIBSPPInputs) bool { return v.Ionosphere }, ionosphere, "KlobucharAlpha", "KlobucharBeta"),
	))
	const bySatellite = "applies only with FDEWeightsBySatellite"
	add(reflect.TypeFor[FDEOptions](), withSwitches(fdeOptionsDefaults,
		when(func(v FDEOptions) bool { return v.WeightsMode != FDEWeightsSolution && v.WeightsMode != FDEWeightsUnit }, bySatellite, "Weights"),
		never(integrityTest, "does not apply to RAIM, which excludes nothing", "MaxExclusions", "MaxExclusionRMSM", "UseValidationOptions"),
	))
	add(reflect.TypeFor[RAIMOptions](), withoutDefaults[RAIMOptions](
		when(func(v RAIMOptions) bool {
			return v.WeightsMode != FDEWeightsSolution && v.WeightsMode != FDEWeightsUnit
		}, bySatellite, "Weights"),
	))
	add(reflect.TypeFor[PseudorangeVarianceOptions](), withDefaults(pseudorangeVarianceOptionsDefaults,
		when(func(v PseudorangeVarianceOptions) bool { return v.Model != PseudorangeVarianceElevation }, "applies only with PseudorangeVarianceElevationCN0", "CN0DBHz"),
		// An entry with its own density has the C/N0 model.
		when(func(v PseudorangeVarianceOptions) bool { return v.Model != PseudorangeVarianceElevation }, "applies only with PseudorangeVarianceElevationCN0", "CN0ScaleM2").exceptFor(entriesWithCN0),
	))
	add(reflect.TypeFor[ARAIMAllocation](), modeRules(
		func(ARAIMAllocation) (ARAIMAllocation, bool) {
			v, err := ARAIMAllocationLPV200()
			return v, err == nil
		}, stated[ARAIMAllocation],
		never(automaticFaultOrder, "does not apply to ARAIMAlgorithmMAASTAutomatic, which sets its own maximum", "MaxFaultOrder"),
	))
	is := func(kinds ...EphemerisSourceKind) func(EphemerisSourceRef) bool {
		return func(v EphemerisSourceRef) bool {
			for _, kind := range kinds {
				if v.Kind == kind {
					return true
				}
			}
			return v.Kind > EphemerisSourceFunctions
		}
	}
	add(reflect.TypeFor[EphemerisSourceRef](), withoutDefaults[EphemerisSourceRef](
		when(is(EphemerisSourceSP3), "applies only with EphemerisSourceSP3", "SP3"),
		when(is(EphemerisSourceBroadcast, EphemerisSourceSBASCorrected, EphemerisSourceSSRCorrected), "applies only with a broadcast or a corrected broadcast source", "Broadcast"),
		when(is(EphemerisSourcePreciseInterpolant), "applies only with EphemerisSourcePreciseInterpolant", "PreciseInterpolant"),
		when(is(EphemerisSourcePreciseArtifact), "applies only with EphemerisSourcePreciseArtifact", "PreciseArtifact"),
		when(is(EphemerisSourceFunctions), "applies only with EphemerisSourceFunctions", "Functions"),
		when(is(EphemerisSourceSBASCorrected), "applies only with EphemerisSourceSBASCorrected", "SBASStore", "SBASGeoSatellite", "SBASMode"),
		when(is(EphemerisSourceSSRCorrected), "applies only with EphemerisSourceSSRCorrected", "SSRStore", "HasSSRStaleness", "SSRStalenessS", "SSRMissingAction", "SSRAllowRegionalProvider", "SSRRegionalProviderID", "SSRSizePolicy", "SSRRegionalProviders", "SSRSatelliteAntennas", "SSRSatelliteAttitude", "SSRPermissiveUT1", "SSRUT1Departure"),
	))
}

func addPPPModes(add func(reflect.Type, modeOptions)) {
	add(reflect.TypeFor[PPPTroposphereOptions](), withDefaults(pppTroposphereOptionsDefaults,
		when(func(v PPPTroposphereOptions) bool { return v.Enabled }, "applies only with Enabled", "EstimateZTD", "EstimateTropoGradient", "PressureHPA", "TemperatureK", "RelativeHumidity", "Mapping"),
		when(func(v PPPTroposphereOptions) bool { return v.Enabled && v.Mapping != PPPTropoMappingNiell }, "applies only with Enabled and PPPTropoMappingVMF1", "VMFSamples"),
	))
	const start = "does not apply to a solve that starts itself"
	const measurement = "does not apply to a kinematic measurement configuration"
	add(reflect.TypeFor[PPPFloatConfig](), withoutDefaults[PPPFloatConfig](
		never(automaticStart, start, "InitialState"),
		never(kinematicMeasurement, measurement, "HasElevationCutoff", "ElevationCutoffDeg", "ResidualScreen", "EstimateResidualIonosphere"),
	))
	add(reflect.TypeFor[PPPAutoInitOptions](), withDefaults(pppAutoInitOptionsDefaults,
		when(func(v PPPAutoInitOptions) bool { return !v.HasInitialGuess }, "does not apply beside a stated initial guess", "SPPInitialGuess", "SPPTroposphere", "FollowPPPTroposphere", "Policy"),
		when(func(v PPPAutoInitOptions) bool { return !v.HasInitialGuess && v.SPPTroposphere }, "applies only with SPPTroposphere and without a stated initial guess", "SPPPressureHPA", "SPPTemperatureK", "SPPRelativeHumidity"),
	))
	add(reflect.TypeFor[PPPCorrectionsOptions](), withoutDefaults[PPPCorrectionsOptions](
		when(func(v PPPCorrectionsOptions) bool { return v.CodeBias != nil }, "applies only with CodeBias", "CodeBiasSystemPairs", "CodeBiasSatellitePairs", "CodeBiasClockReference"),
	))
	add(reflect.TypeFor[PPPSSRBiasOptions](), withDefaults(pppSSRBiasOptionsDefaults,
		when(func(v PPPSSRBiasOptions) bool { return v.ApplyPhaseBiases }, "applies only with ApplyPhaseBiases", "Continuity"),
	))
	add(reflect.TypeFor[PPPKinematicMotionModel](), withoutDefaults[PPPKinematicMotionModel](
		when(func(v PPPKinematicMotionModel) bool { return v.Kind != PPPKinematicMotionHold }, "applies only with PPPKinematicMotionConstantVelocity", "VelocityMS"),
	))
}

// referenceModes returns the rules of the reference satellites of a type.
func referenceModes[T any](mode func(T) RTKArcReferenceMode) []modeRule {
	return []modeRule{
		when(func(v T) bool { return mode(v) != RTKArcReferenceAuto && mode(v) != RTKArcReferencePerSystem }, "applies only with RTKArcReferenceSatellite", "ReferenceSatellite"),
		when(func(v T) bool { return mode(v) != RTKArcReferenceAuto && mode(v) != RTKArcReferenceSatellite }, "applies only with RTKArcReferencePerSystem", "ReferencePerSystem"),
	}
}

// sequentialFields are read only by the sequential solve of an arc.
func sequentialFields(prefix string) modeRule {
	fields := []string{
		"BaselinePriorSigmaM", "AmbiguityPriorSigmaM",
		"UpdateOptions.HoldSigmaM", "UpdateOptions.PositionTolM", "UpdateOptions.AmbiguityTolM", "UpdateOptions.MaxIterations",
		"UpdateOptions.ProcessNoiseBaselineSigmaM", "UpdateOptions.DynamicsVelocityPropagated", "UpdateOptions.ReportResiduals",
		"UpdateOptions.ARArmingSigmaM", "UpdateOptions.RatioThreshold",
	}
	for i := range fields {
		fields[i] = prefix + fields[i]
	}
	return never(anyUse, "does not apply to a static solve", fields...)
}

func addRTKModes(add func(reflect.Type, modeOptions)) {
	add(reflect.TypeFor[RTKReferenceChoice](), withoutDefaults[RTKReferenceChoice](
		referenceModes(func(v RTKReferenceChoice) RTKArcReferenceMode { return v.ReferenceMode })...,
	))
	add(reflect.TypeFor[RTKArcConfig](), withDefaults(rtkArcConfigDefaults,
		referenceModes(func(v RTKArcConfig) RTKArcReferenceMode { return v.ReferenceMode })...,
	))
	add(reflect.TypeFor[RTKArcPreprocessing](), withoutDefaults[RTKArcPreprocessing](
		when(func(v RTKArcPreprocessing) bool { return !v.NoCycleSlipSearch }, "does not apply with NoCycleSlipSearch", "CycleSlip"),
	))
	add(reflect.TypeFor[RTKIonosphereFreeArcConfig](), withDefaults(rtkIonosphereFreeArcConfigDefaults,
		referenceModes(func(v RTKIonosphereFreeArcConfig) RTKArcReferenceMode { return v.ReferenceMode })...,
	))
	add(reflect.TypeFor[RTKWideLaneArcConfig](), withDefaults(rtkWideLaneArcConfigDefaults, append(
		referenceModes(func(v RTKWideLaneArcConfig) RTKArcReferenceMode { return v.ReferenceMode }),
		when(func(v RTKWideLaneArcConfig) bool { return !v.NoCycleSlipSearch }, "does not apply with NoCycleSlipSearch", "CycleSlipPolicy", "CycleSlipOptions"),
	)...))
	add(reflect.TypeFor[RTKStaticArcConfig](), withDefaults(rtkStaticArcConfigDefaults, sequentialFields("Arc.")))
	add(reflect.TypeFor[RTKRINEXStaticBaselineConfig](), withDefaults(rtkrinexStaticBaselineConfigDefaults, append(
		referenceModes(func(v RTKRINEXStaticBaselineConfig) RTKArcReferenceMode { return v.ReferenceMode }), sequentialFields(""),
	)...))
	add(reflect.TypeFor[RTKRINEXWideLaneFixedConfig](), withDefaults(rtkrinexWideLaneFixedConfigDefaults, append(
		referenceModes(func(v RTKRINEXWideLaneFixedConfig) RTKArcReferenceMode { return v.ReferenceMode }), sequentialFields(""),
	)...))
	add(reflect.TypeFor[RTKRINEXWideLaneOptions](), withDefaults(rtkrinexWideLaneOptionsDefaults,
		when(func(v RTKRINEXWideLaneOptions) bool { return !v.NoCycleSlipSearch }, "does not apply with NoCycleSlipSearch", "CycleSlipPolicy", "CycleSlipOptions"),
	))
	add(reflect.TypeFor[RTKFixedOptions](), withSwitches(engineDefaults(DefaultRTKFixedOptions),
		when(func(v RTKFixedOptions) bool { return v.PartialAmbiguityResolution }, "applies only with PartialAmbiguityResolution", "PartialMinAmbiguities"),
	))
	sameReference := func(v RTKWideLaneFixedArcConfig, arc RTKArcConfig) bool {
		return v.WideLane.ReferenceMode == arc.ReferenceMode && v.WideLane.ReferenceSatellite == arc.ReferenceSatellite && reflect.DeepEqual(v.WideLane.ReferencePerSystem, arc.ReferencePerSystem)
	}
	const wideLaneReference, wideLaneMaps = "does not apply here; the reference of WideLane is used", "does not apply here; the ionosphere-free stage sets it"
	add(reflect.TypeFor[RTKWideLaneFixedArcConfig](), withSwitches(rtkWideLaneFixedArcConfigDefaults,
		when(func(v RTKWideLaneFixedArcConfig) bool { return v.SolveBranch != RTKWideLaneFixedArcBranchSequential }, "applies only with RTKWideLaneFixedArcBranchStatic", "StaticConfig"),
		when(func(v RTKWideLaneFixedArcConfig) bool { return v.SolveBranch != RTKWideLaneFixedArcBranchStatic }, "applies only with RTKWideLaneFixedArcBranchSequential", "SequentialConfig"),
		when(func(v RTKWideLaneFixedArcConfig) bool { return sameReference(v, v.StaticConfig.Arc) }, wideLaneReference, "StaticConfig.Arc.ReferenceMode", "StaticConfig.Arc.ReferenceSatellite", "StaticConfig.Arc.ReferencePerSystem"),
		when(func(v RTKWideLaneFixedArcConfig) bool { return sameReference(v, v.SequentialConfig) }, wideLaneReference, "SequentialConfig.ReferenceMode", "SequentialConfig.ReferenceSatellite", "SequentialConfig.ReferencePerSystem"),
		never(anyUse, wideLaneMaps, "StaticConfig.Arc.Wavelengths", "StaticConfig.Arc.Offsets", "SequentialConfig.Wavelengths", "SequentialConfig.Offsets"),
		never(anyUse, "does not apply here", "StaticConfig.Arc.MinAmbiguityEpochs", "SequentialConfig.MinAmbiguityEpochs"),
	))
	add(reflect.TypeFor[StaticReferenceStationRinexConfig](), withDefaults(staticReferenceStationRinexConfigDefaults,
		when(func(v StaticReferenceStationRinexConfig) bool {
			return !v.EnableCarrierRTK || v.Carrier.BaseM == v.ReferencePositionM
		}, "does not apply here; ReferencePositionM is used", "Carrier.BaseM"),
		when(func(v StaticReferenceStationRinexConfig) bool { return v.EnableCodeDGNSS }, "applies only with EnableCodeDGNSS", "CodePolicy"),
	))
	const fixing, holding = "does not apply with RelposAmbiguityOff", "applies only with RelposAmbiguityFixAndHold"
	add(reflect.TypeFor[RelposOptions](), withDefaults(relposOptionsDefaults,
		when(func(v RelposOptions) bool { return v.AmbiguityMode != RelposAmbiguityOff }, fixing, "MinFixSatellites", "MinDropSatellites", "RatioThreshold", "MinRatioThreshold", "MaxRatioThreshold", "MaxPositionVarianceM2", "AmbiguityElevationMaskRad", "AmbiguityFilter"),
		when(func(v RelposOptions) bool {
			return v.AmbiguityMode != RelposAmbiguityOff && v.AmbiguityMode != RelposAmbiguityContinuous && v.AmbiguityMode != RelposAmbiguityInstantaneous
		}, holding, "MinFix", "MinHoldSatellites", "HoldVarianceCycles2", "HoldElevationMaskRad"),
	))
}

// forceModes returns the rules of the force set of a type; path is its field.
func forceModes[T any](path string, model func(T) PropagationForceModel) []modeRule {
	names := func(fields ...string) []string {
		for i := range fields {
			fields[i] = path + "." + fields[i]
		}
		return fields
	}
	not := func(models ...PropagationForceModel) func(T) bool {
		return func(v T) bool {
			for _, each := range models {
				if model(v) == each {
					return false
				}
			}
			return true
		}
	}
	const twoBody, j2, phaseA, phaseB = PropagationForceModelTwoBody, PropagationForceModelTwoBodyJ2, PropagationForceModelEarthPhaseA, PropagationForceModelEarthPhaseB
	const composite = "applies only with PropagationForceModelComposite"
	free := not(twoBody, j2, phaseA, phaseB)
	forces := func(v T) ForceModelComponents {
		return forceModelComponentsDefaults.complete(fieldAt(reflect.ValueOf(v), path).Interface().(ForceModelComponents))
	}
	// A force that the model has anyway is accepted.
	return []modeRule{
		when(free, composite, names("TwoBodyMuKm3PerS2", "HasSolidEarthTide", "HasSolidEarthPoleTide")...),
		when(func(v T) bool {
			degree := forces(v).ZonalMaxDegree
			return free(v) || model(v) == j2 && degree == 2 || model(v) == phaseA && degree == 6
		}, composite, names("HasZonal", "ZonalMaxDegree")...),
		when(func(v T) bool {
			return not(twoBody, j2)(v) && (free(v) || forces(v).ThirdBodySun && forces(v).ThirdBodyMoon)
		}, composite, names("HasThirdBody", "ThirdBodySun", "ThirdBodyMoon")...),
		when(not(twoBody, j2), composite, names("HasRelativity")...),
		when(not(twoBody, j2, phaseA), "applies only with PropagationForceModelComposite or PropagationForceModelEarthPhaseB",
			names("HasSphericalHarmonic", "SphericalHarmonicMaxDegree", "SphericalHarmonicMaxOrder")...),
		when(not(twoBody, j2), "applies only with PropagationForceModelComposite, PropagationForceModelEarthPhaseA or PropagationForceModelEarthPhaseB",
			names("HasSolarRadiationPressure", "SolarRadiationPressure", "HasEarthRadiationPressure", "EarthRadiationPressure")...),
	}
}

func addForceModes(add func(reflect.Type, modeOptions)) {
	add(reflect.TypeFor[PropagationConfig](), withDefaults(propagationConfigDefaults,
		forceModes("ForceComponents", func(v PropagationConfig) PropagationForceModel { return v.ForceModel })...))
	add(reflect.TypeFor[OrbitFitOptions](), withDefaults(orbitFitOptionsDefaults,
		forceModes("ForceComponents", func(v OrbitFitOptions) PropagationForceModel { return v.ForceModel })...))
	add(reflect.TypeFor[OrbitFitOptionsV2](), withDefaults(orbitFitOptionsV2Defaults,
		// The C library cannot tell a stated NalgebraLU, its zero, from no choice.
		when(func(v OrbitFitOptionsV2) bool { return v.Estimator != OrbitFitEstimatorNormalizedQR }, "does not apply with OrbitFitEstimatorNormalizedQR", "LinearSolve"),
	))
	add(reflect.TypeFor[OrbitParameterFitOptions](), withDefaults(orbitParameterFitOptionsDefaults,
		forceModes("ForceComponents", func(v OrbitParameterFitOptions) PropagationForceModel { return v.ForceModel })...))
	add(reflect.TypeFor[TCAPropagatedCovariancePCOptions](), withDefaults(tcaPropagatedCovariancePCOptionsDefaults,
		forceModes("ForceOptions.ForceComponents", func(v TCAPropagatedCovariancePCOptions) PropagationForceModel { return v.ForceModel })...))
	add(reflect.TypeFor[ProcessNoise](), withoutDefaults[ProcessNoise](
		when(func(v ProcessNoise) bool { return v.Kind != ProcessNoiseNone }, "applies only with ProcessNoiseRTNAccelerationPSD", "RadialKm2S3", "TransverseKm2S3", "NormalKm2S3"),
	))
	add(reflect.TypeFor[TCAPCOptions](), withoutDefaults[TCAPCOptions](
		when(func(v TCAPCOptions) bool { return !v.UseDefaultCovariance }, "conflicts with UseDefaultCovariance", "PrimaryCovarianceKm2", "SecondaryCovarianceKm2"),
	))
	add(reflect.TypeFor[TCAPCOptionsV2](), withSwitches(engineDefaults(DefaultTCAPCOptionsV2),
		when(func(v TCAPCOptionsV2) bool { return !v.UseDefaultPrimaryCovariance }, "conflicts with UseDefaultPrimaryCovariance", "PrimaryCovarianceKm2"),
		when(func(v TCAPCOptionsV2) bool { return !v.UseDefaultSecondaryCovariance }, "conflicts with UseDefaultSecondaryCovariance", "SecondaryCovarianceKm2"),
	))
}

// ionosphereOf returns the ionosphere model that media options select: a
// product selects itself, with a stated policy when there is one.
func ionosphereOf(kind ObservableIonosphereKind, product *IONEX, policy bool) ObservableIonosphereKind {
	switch {
	case kind != ObservableIonosphereNone || product == nil:
		return kind
	case policy:
		return ObservableIonosphereIONEXWithPolicy
	}
	return ObservableIonosphereIONEX
}

const policyReason = "applies only to an IONEX product and conflicts with ObservableIonosphereIONEX"

// mediaModes returns the rules that both media option types have.
func mediaModes[T any](troposphere func(T) bool, mapping func(T) TropoMappingModel, ionosphere func(T) ObservableIonosphereKind, meteorology ...string) []modeRule {
	is := func(kinds ...ObservableIonosphereKind) func(T) bool {
		return func(v T) bool {
			for _, kind := range kinds {
				if ionosphere(v) == kind {
					return true
				}
			}
			return ionosphere(v) > ObservableIonosphereIONEXWithPolicy
		}
	}
	return []modeRule{
		when(troposphere, "applies only with TroposphereEnabled", append(meteorology, "TropoMappingModel")...),
		when(func(v T) bool { return troposphere(v) && mapping(v) != TropoMappingModelNiell }, "applies only with TroposphereEnabled and TropoMappingModelVMF1", "TropoVMF1Ah", "TropoVMF1Aw"),
		when(is(ObservableIonosphereBroadcastKlobuchar), "applies only with ObservableIonosphereBroadcastKlobuchar", "KlobucharAlpha", "KlobucharBeta"),
		when(is(ObservableIonosphereBroadcastGalileoNeQuickG), "applies only with ObservableIonosphereBroadcastGalileoNeQuickG", "GalileoNeQuickAI0", "GalileoNeQuickAI1", "GalileoNeQuickAI2"),
		when(is(ObservableIonosphereIONEX, ObservableIonosphereIONEXWithPolicy), "does not apply to a broadcast ionosphere model", "IONEX"),
		when(is(ObservableIonosphereIONEXWithPolicy), policyReason, "IONEXPolicy"),
	}
}

func addMediaModes(add func(reflect.Type, modeOptions)) {
	add(reflect.TypeFor[MediaPredictOptions](), withDefaults(mediaPredictOptionsDefaults, mediaModes(
		func(v MediaPredictOptions) bool { return v.TroposphereEnabled },
		func(v MediaPredictOptions) TropoMappingModel { return v.TropoMappingModel },
		func(v MediaPredictOptions) ObservableIonosphereKind {
			return ionosphereOf(v.IonosphereKind, v.IONEX, v.statesIONEXPolicy())
		}, "Met")...))
	add(reflect.TypeFor[EmissionMediaOptions](), withSwitches(emissionMediaOptionsDefaults, append([]modeRule{
		when(func(v EmissionMediaOptions) bool {
			return ionosphereOf(v.IonosphereKind, v.IONEX, v.IONEXPolicyEnabled) >= ObservableIonosphereIONEXWithPolicy
		}, policyReason, "IONEXPolicyEnabled"),
	}, mediaModes(
		func(v EmissionMediaOptions) bool { return v.TroposphereEnabled },
		func(v EmissionMediaOptions) TropoMappingModel { return v.TropoMappingModel },
		func(v EmissionMediaOptions) ObservableIonosphereKind {
			return ionosphereOf(v.IonosphereKind, v.IONEX, v.IONEXPolicyEnabled)
		}, "PressureHPA", "TemperatureK", "RelativeHumidity")...)...))
	add(reflect.TypeFor[TropoMappingOptions](), withoutDefaults[TropoMappingOptions](
		when(func(v TropoMappingOptions) bool { return v.Model != TropoMappingModelNiell }, "applies only with TropoMappingModelVMF1", "VMF1Ah", "VMF1Aw"),
	))
}

func addAnalysisModes(add func(reflect.Type, modeOptions)) {
	add(reflect.TypeFor[SP3MergeOptions](), withSwitches(sp3MergeOptionsDefaults,
		when(func(v SP3MergeOptions) bool {
			return v.Combine != SP3MergeCombineMean && v.Combine != SP3MergeCombineMedian
		}, "applies only with SP3MergeCombinePrecedence", "PrecedenceScope").exceptFor(identityOfMerge), // 4.7.0 recorded it
	))
	add(reflect.TypeFor[SP3ContinuityPolicy](), modeRules(
		func(v SP3ContinuityPolicy) (SP3ContinuityPolicy, bool) {
			defaults, err := DefaultSP3ContinuityPolicy(v.OrbitClass)
			return defaults, err == nil
		}, completeSP3ContinuityPolicy,
		when(func(v SP3ContinuityPolicy) bool {
			return v.SpeedBoundKind != SP3SpeedBoundOrbitClass && v.SpeedBoundKind != SP3SpeedBoundNone
		}, "applies only with SP3SpeedBoundExplicit", "ExplicitMaxSpeedMPS"),
		when(func(v SP3ContinuityPolicy) bool { return v.ResidualToleranceEnabled }, "applies only with ResidualToleranceEnabled", "ResidualToleranceM"),
		when(func(v SP3ContinuityPolicy) bool { return v.ResidualToleranceEnabled && !v.HasResidualToleranceM }, "applies only with ResidualToleranceEnabled and without ResidualToleranceM", "OrbitTolerance"),
	))
	add(reflect.TypeFor[SourceLocateOptions](), withDefaults(sourceLocateOptionsDefaults,
		when(func(v SourceLocateOptions) bool { return v.Mode != SourceSolveTOA }, "applies only with SourceSolveTDOA", "ReferenceSensor"),
		when(func(v SourceLocateOptions) bool { return v.Loss != SourceLossLinear }, "does not apply with SourceLossLinear", "FScaleS"),
	))
	add(reflect.TypeFor[GeodeticTrajectoryFitOptions](), withDefaults(geodeticTrajectoryFitOptionsDefaults,
		when(func(v GeodeticTrajectoryFitOptions) bool { return v.Loss != GeodeticTrajectoryLossLinear }, "does not apply with GeodeticTrajectoryLossLinear", "FScaleM"),
	))
	add(reflect.TypeFor[SiderealFilterOptions](), withDefaults(siderealFilterOptionsDefaults,
		when(func(v SiderealFilterOptions) bool {
			return v.TemplateMethod != SiderealTemplateMean && v.TemplateMethod != SiderealTemplateRobustMAD
		}, "applies only with SiderealTemplateEWMA", "EWMAAlpha"),
	))
	add(reflect.TypeFor[GeofenceUncertainty](), withoutDefaults[GeofenceUncertainty](
		when(func(v GeofenceUncertainty) bool { return v.Kind != GeofenceCEPRadiusM }, "does not apply with GeofenceCEPRadiusM", "CovarianceM2"),
		when(func(v GeofenceUncertainty) bool {
			return v.Kind != GeofenceENUCovarianceM2 && v.Kind != GeofenceECEFCovarianceM2
		}, "applies only with GeofenceCEPRadiusM", "RadiusM"),
	))
	add(reflect.TypeFor[ObserveOptions](), withDefaults(observeOptionsDefaults,
		never(analyticBody, "does not apply to the analytic Sun and Moon", "XPRad", "YPRad"),
	))
	add(reflect.TypeFor[SGP4FitConfig](), withDefaults(sgp4FitConfigDefaults,
		when(func(v SGP4FitConfig) bool { return v.EpochKind >= SGP4FitEpochSample && v.EpochKind != SGP4FitEpochJD }, "applies only with SGP4FitEpochSample", "EpochSampleIndex"),
		when(func(v SGP4FitConfig) bool { return v.EpochKind >= SGP4FitEpochJD }, "applies only with SGP4FitEpochJD", "EpochJDWhole", "EpochJDFraction"),
		when(func(v SGP4FitConfig) bool {
			return v.XScaleKind >= SGP4XScaleValues && v.XScaleKind != SGP4XScaleJacobian
		}, "applies only with SGP4XScaleValues", "XScaleValues"),
		when(func(v SGP4FitConfig) bool { return v.Loss != SGP4LossLinear }, "does not apply with SGP4LossLinear", "FScale"),
	))
	add(reflect.TypeFor[TRLSProblem](), modeRules(
		func(v TRLSProblem) (TRLSProblem, bool) {
			defaults, err := DefaultTRLSProblem(v.Kind)
			return defaults, err == nil
		},
		func(v TRLSProblem) TRLSProblem {
			return completeWith(v, func() (TRLSProblem, error) { return DefaultTRLSProblem(v.Kind) })
		},
		when(func(v TRLSProblem) bool { return v.Kind != TRLSPolynomial && v.Kind != TRLSExponential }, "applies only with TRLSLinear", "A", "B"),
		when(func(v TRLSProblem) bool {
			return v.Kind != TRLSPolynomial && v.Kind != TRLSExponential || v.N == len(v.X0)
		}, "differs from the parameter count of the model", "N"),
		when(func(v TRLSProblem) bool {
			return v.Kind != TRLSPolynomial && v.Kind != TRLSExponential || v.M == len(v.Y)
		}, "differs from the length of Y", "M"),
		when(func(v TRLSProblem) bool { return v.Kind != TRLSLinear }, "does not apply with TRLSLinear", "T", "Y"),
		when(func(v TRLSProblem) bool { return v.Kind != TRLSLinear && v.Kind != TRLSExponential }, "applies only with TRLSPolynomial", "Degree"),
		when(func(v TRLSProblem) bool { return v.Loss != TRLSLossLinear }, "does not apply with TRLSLossLinear", "FScale"),
		when(func(v TRLSProblem) bool { return v.XScaleMode != TRLSXScaleUnit && v.XScaleMode != TRLSXScaleJac }, "applies only with TRLSXScaleValues", "XScaleValues"),
	))
	add(reflect.TypeFor[TRLSSolveOptions](), withoutDefaults[TRLSSolveOptions](
		when(func(v TRLSSolveOptions) bool {
			return v.DiffStep != DiffStepDefault && v.DiffStep != DiffStepPerParameter
		}, "applies only with DiffStepScalar", "DiffStepScalar"),
		when(func(v TRLSSolveOptions) bool { return v.DiffStep != DiffStepDefault && v.DiffStep != DiffStepScalar }, "applies only with DiffStepPerParameter", "DiffStepValues"),
	))
	add(reflect.TypeFor[TauGrid](), withoutDefaults[TauGrid](
		when(func(v TauGrid) bool { return v.Kind != AllanTauGridOctave && v.Kind != AllanTauGridAll }, "applies only with AllanTauGridExplicit", "AveragingFactors"),
	))
	add(reflect.TypeFor[SeasonOptions](), withDefaults(seasonOptionsDefaults,
		never(seasonGeometry, "does not apply to the geometry of one sample", "LimitKind", "LimitBetaRad", "ScanStepS", "TimeToleranceS"),
		never(turnSeasons, "does not apply to yaw-turn seasons", "LimitKind", "LimitBetaRad", "EarthModel"),
		when(func(v SeasonOptions) bool {
			return v.LimitKind != EclipseSeasonLimitPenumbra && v.LimitKind != EclipseSeasonLimitUmbra
		}, "applies only with EclipseSeasonLimitBeta", "LimitBetaRad"),
	))
	add(reflect.TypeFor[ClockJumpOptions](), withDefaults(clockJumpOptionsDefaults,
		never(clockSeries, "does not apply to the clock series of one satellite", "Satellites"),
	))
	add(reflect.TypeFor[BroadcastEventOptions](), withDefaults(broadcastEventOptionsDefaults,
		never(seedAfterEvent, "does not apply here; the satellite of the event is used", "Satellites"),
	))
	add(reflect.TypeFor[RINEXRepairOptions](), withSwitches(rinexRepairOptionsDefaults,
		never(navigationRepair, "does not apply to a navigation file", "Program", "RunBy", "Date", "SetInterval", "SetTimeOfLastObs", "SetObservationCounts", "DropEmptyRecords"),
	))
	add(reflect.TypeFor[GeometryDOPOptions](), withDefaults(geometryDOPOptionsDefaults,
		when(func(v GeometryDOPOptions) bool { return v.Satellites == nil }, "does not apply beside Satellites, which are taken as they are", "Selection.Satellites", "Selection.Systems"),
	))
	add(reflect.TypeFor[ObservablesOptions](), withDefaults(observablesOptionsDefaults,
		never(rangePrediction, "does not apply to ranges, which have no Doppler shift", "CarrierHz"),
	))
	add(reflect.TypeFor[PredictionQualityOptions](), withDefaults(predictionQualityOptionsDefaults,
		never(continuityOfOrbits, "does not apply to the continuity of two predictions", "SISREWeights"),
	))
	add(reflect.TypeFor[OrbitScoreOptions](), withDefaults(orbitScoreOptionsDefaults,
		never(hermiteReference, "does not apply to the Hermite reference velocity", "VelocityHalfStepS"),
	))
	add(reflect.TypeFor[GeoidQuery](), withoutDefaults[GeoidQuery](
		when(func(v GeoidQuery) bool { return v.Kind != GeoidQueryUndulation }, "does not apply with GeoidQueryUndulation", "HeightM"),
	))
	add(reflect.TypeFor[SatelliteSelection](), withoutDefaults[SatelliteSelection](
		when(func(v SatelliteSelection) bool {
			return v.Kind != SatelliteSelectionKindAll && v.Kind != SatelliteSelectionKindSatellites
		}, "applies only with SatelliteSelectionKindSystem", "System"),
		when(func(v SatelliteSelection) bool {
			return v.Kind != SatelliteSelectionKindAll && v.Kind != SatelliteSelectionKindSystem
		}, "applies only with SatelliteSelectionKindSatellites", "Satellites"),
	))
	add(reflect.TypeFor[OrbitFrame](), withoutDefaults[OrbitFrame](
		when(func(v OrbitFrame) bool { return v.Kind != OrbitFrameKindBroadcastDatums }, "applies only with OrbitFrameKindLabel", "FrameLabel"),
	))
}

func addTimeModes(add func(reflect.Type, modeOptions)) {
	add(reflect.TypeFor[ISO8601FormatOptions](), withoutDefaults[ISO8601FormatOptions](
		when(func(v ISO8601FormatOptions) bool { return v.PrecisionMode != ISO8601PrecisionModeFull }, "applies only with ISO8601PrecisionModeFixed", "FractionalDigits"),
	))
	add(reflect.TypeFor[CCSDSCDSTime](), withoutDefaults[CCSDSCDSTime](
		when(func(v CCSDSCDSTime) bool {
			return v.SubmillisResolution != CCSDSCDSSubmillisNone && v.SubmillisResolution != CCSDSCDSSubmillisPicoseconds
		}, "applies only with CCSDSCDSSubmillisMicroseconds", "Microseconds"),
		when(func(v CCSDSCDSTime) bool {
			return v.SubmillisResolution != CCSDSCDSSubmillisNone && v.SubmillisResolution != CCSDSCDSSubmillisMicroseconds
		}, "applies only with CCSDSCDSSubmillisPicoseconds", "Picoseconds"),
	))
	add(reflect.TypeFor[CCSDSCDSEpoch](), withoutDefaults[CCSDSCDSEpoch](
		when(func(v CCSDSCDSEpoch) bool { return v.Kind != CCSDSCDSEpochStandard1958 }, "applies only with CCSDSCDSEpochAgency", "AgencyMJD"),
	))
	add(reflect.TypeFor[CCSDSCUCEpoch](), withoutDefaults[CCSDSCUCEpoch](
		when(func(v CCSDSCUCEpoch) bool { return v.Kind != CCSDSCUCEpochStandard1958TAI }, "applies only with CCSDSCUCEpochAgency", "AgencyScale", "AgencyEpochMJD"),
	))
}

// checkArithmetic refuses the fast arithmetic of NeQuick-G where no epoch
// corrects the ionosphere.
func checkArithmetic(arithmetic NequickGArithmetic, epochs ...SPPInputsV3) error {
	if arithmetic != NequickGArithmeticFast || len(epochs) == 0 {
		return nil
	}
	for _, epoch := range epochs {
		if epoch.Base.Base.Ionosphere {
			return nil
		}
	}
	return refusedArgument("NequickGArithmeticFast applies only with Ionosphere")
}

// checkStaticModels refuses a troposphere model where no epoch corrects the
// troposphere. The models of a static solve hold for all its epochs.
func checkStaticModels(options *StaticPositionOptions, epochs int, troposphere func(int) bool) error {
	if options == nil || options.Models.TroposphereModel == TroposphereSaastamoinenNiell || epochs == 0 {
		return nil
	}
	for i := range epochs {
		if troposphere(i) {
			return nil
		}
	}
	return refusedArgument("StaticPositionOptions.Models.TroposphereModel applies only with Troposphere")
}

// checkModes refuses a stated value of options, or of options in them, that
// the chosen mode does not read. use names a use of the options that reads
// fewer fields.
func checkModes(use string, options ...any) error {
	for _, each := range options {
		if each == nil {
			continue
		}
		if err := checkModeValue(use, reflect.ValueOf(each)); err != nil {
			return err
		}
	}
	return nil
}

func checkModeValue(use string, value reflect.Value) error {
	if !hasModes(value.Type()) {
		return nil
	}
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return nil
		}
		return checkModeValue(use, value.Elem())
	case reflect.Slice:
		for i := range value.Len() {
			if err := checkModeValue(use, value.Index(i)); err != nil {
				return err
			}
		}
		return nil
	}
	if options, ok := modeTable[value.Type()]; ok {
		if err := options.check(use, value); err != nil {
			return err
		}
	}
	for i := range value.NumField() {
		if value.Type().Field(i).IsExported() {
			if err := checkModeValue(use, value.Field(i)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (options modeOptions) check(use string, value reflect.Value) error {
	var completed, defaults reflect.Value
	for _, rule := range options.rules {
		if rule.use != anyUse && rule.use != use || rule.unless != anyUse && rule.unless == use {
			continue
		}
		for _, field := range rule.fields {
			if !fieldStated(value, field) {
				continue
			}
			if !completed.IsValid() {
				completed = reflect.ValueOf(options.complete(value.Interface()))
				values, ok := options.defaults(value.Interface())
				if !ok {
					return nil
				}
				defaults = reflect.ValueOf(values)
			}
			if rule.applies(completed.Interface()) {
				break
			}
			if !sameValue(fieldAt(completed, field), fieldAt(defaults, field)) {
				return refusedArgument(value.Type().Name() + "." + field + " " + rule.reason)
			}
		}
	}
	return nil
}

// fieldAt returns the field at a path. Behind a nil pointer each field is zero.
func fieldAt(value reflect.Value, path string) reflect.Value {
	owner, name := ownerOf(value, path)
	return owner.FieldByName(name)
}

// ownerOf returns the struct that holds the field at a path, and its name.
func ownerOf(value reflect.Value, path string) (reflect.Value, string) {
	names := strings.Split(path, ".")
	for i, name := range names {
		if value.Kind() == reflect.Pointer {
			if value.IsNil() {
				value = reflect.Zero(value.Type().Elem())
			} else {
				value = value.Elem()
			}
		}
		if i == len(names)-1 {
			return value, name
		}
		value = value.FieldByName(name)
	}
	return value, path
}

// fieldStated reports a value that is not zero, or a zero stated by a switch.
func fieldStated(value reflect.Value, path string) bool {
	owner, name := ownerOf(value, path)
	if !unset(owner.FieldByName(name)) {
		return true
	}
	for _, each := range switchesOf(owner.Type()).switches {
		if !owner.Field(each.flag).Bool() {
			continue
		}
		for _, index := range each.fields {
			if owner.Type().Field(index).Name == name {
				return true
			}
		}
	}
	return false
}

var typesWithModes sync.Map

// hasModes reports whether a type is in the table or contains one that is.
func hasModes(kind reflect.Type) bool {
	if known, ok := typesWithModes.Load(kind); ok {
		return known.(bool)
	}
	found := containsModes(kind, map[reflect.Type]bool{})
	typesWithModes.Store(kind, found)
	return found
}

func containsModes(kind reflect.Type, seen map[reflect.Type]bool) bool {
	switch kind.Kind() {
	case reflect.Pointer, reflect.Slice:
		return containsModes(kind.Elem(), seen)
	case reflect.Struct:
	default:
		return false
	}
	if _, ok := modeTable[kind]; ok {
		return true
	}
	if seen[kind] {
		return false
	}
	seen[kind] = true
	for i := range kind.NumField() {
		if field := kind.Field(i); field.IsExported() && containsModes(field.Type, seen) {
			return true
		}
	}
	return false
}
