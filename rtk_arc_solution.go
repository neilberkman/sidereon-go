package sidereon

import "sidereon.dev/go/v4/internal/native"

// RTKArcReferenceMode selects the reference satellite policy for sequential
// RTK and its derived arc products.
// RTKArcReferenceMode selects how RTK ambiguity references are chosen.
type RTKArcReferenceMode uint32

const (
	// RTKArcReferenceAuto selects automatic ambiguity-reference selection.
	RTKArcReferenceAuto RTKArcReferenceMode = 0
	// RTKArcReferenceSatellite selects single-satellite ambiguity-reference selection.
	RTKArcReferenceSatellite RTKArcReferenceMode = 1
	// RTKArcReferencePerSystem selects per-constellation ambiguity-reference selection.
	RTKArcReferencePerSystem RTKArcReferenceMode = 2
)

// RTKCycleSlipPolicy selects the response to a detected cycle slip.
type RTKCycleSlipPolicy uint32

const (
	// RTKCycleSlipSplitArc selects splitting the arc on a cycle slip. It is the default.
	RTKCycleSlipSplitArc RTKCycleSlipPolicy = iota
	// RTKCycleSlipError reports that cycle-slip handling failed.
	RTKCycleSlipError
	// RTKCycleSlipDropSatellite selects dropping the affected satellite on a cycle slip.
	RTKCycleSlipDropSatellite
)

// RTKCycleSlipReceiver identifies whether a cycle slip belongs to the base or rover receiver.
type RTKCycleSlipReceiver uint32

const (
	// RTKCycleSlipBase selects the base receiver as cycle-slip source.
	RTKCycleSlipBase RTKCycleSlipReceiver = 0
	// RTKCycleSlipRover selects the rover receiver as cycle-slip source.
	RTKCycleSlipRover RTKCycleSlipReceiver = 1
)

// RTKArcEpochIDList selects one per-epoch ambiguity-id list.
type RTKArcEpochIDList uint32

const (
	// RTKArcEpochNewlyFixedIDs selects newly fixed ambiguity IDs.
	RTKArcEpochNewlyFixedIDs RTKArcEpochIDList = 0
	// RTKArcEpochFixedIDs selects all fixed ambiguity IDs.
	RTKArcEpochFixedIDs RTKArcEpochIDList = 1
	// RTKArcEpochFixedDoubleDifferenceIDs selects fixed double-difference ambiguity IDs.
	RTKArcEpochFixedDoubleDifferenceIDs RTKArcEpochIDList = 2
)

// RTKArcPositionEntry is one satellite-keyed ECEF position in meters.
type RTKArcPositionEntry struct {
	// SatelliteID is the GNSS satellite identifier.
	SatelliteID string
	// PositionM contains metres.
	PositionM [3]float64
}

// RTKArcEpoch contains the observations and the satellite positions of one RTK
// epoch. A nil BaseSatellitePositions or RoverSatellitePositions takes
// SatellitePositions; one that is empty and not nil is refused.
type RTKArcEpoch struct {
	Base, Rover             []RTKArcObservation
	SatellitePositions      []RTKArcPositionEntry
	BaseSatellitePositions  []RTKArcPositionEntry
	RoverSatellitePositions []RTKArcPositionEntry
	// HasVelocityMPS reports whether VelocityMPS is supplied.
	HasVelocityMPS bool
	// VelocityMPS contains metres per second.
	VelocityMPS [3]float64
	// HasPredictionTime reports whether PredictionTimeS is valid.
	HasPredictionTime bool
	// PredictionTimeS is the epoch time coordinate in seconds;
	// HasPredictionTime states it when it is zero.
	PredictionTimeS float64
	// PredictionEpoch optionally supplies an exact epoch for prediction deltas.
	// When nil, the legacy scalar prediction-time behavior is unchanged.
	PredictionEpoch *ExactEpoch
}

// RTKArcReferenceEntry specifies a per-constellation reference satellite.
type RTKArcReferenceEntry struct {
	// System identifies the GNSS constellation or constellation set.
	System GNSSSystem
	// SatelliteID is the GNSS satellite identifier.
	SatelliteID string
}

// RTKArcPreprocessing configures the search for cycle slips, the Hatch filter
// and the elevation mask of an arc.
type RTKArcPreprocessing struct {
	// HasCycleSlip reports that CycleSlip is stated. The zero value is the
	// default, so it is not needed.
	HasCycleSlip bool
	// CycleSlip says what happens at a detected cycle slip.
	CycleSlip RTKCycleSlipPolicy
	// NoCycleSlipSearch turns the search for cycle slips off.
	NoCycleSlipSearch bool
	// HasHatchWindowCap reports whether HatchWindowCap is valid.
	HasHatchWindowCap bool
	// HatchWindowCap is the maximum Hatch smoothing window in epochs.
	HatchWindowCap int
	// HasElevationMaskDeg reports whether ElevationMaskDeg is valid.
	HasElevationMaskDeg bool
	// ElevationMaskDeg is the elevation mask in degrees.
	ElevationMaskDeg float64
}

// RTKArcConfig contains all inputs to a sequential RTK arc solve.
// ReferenceSatellite applies only with RTKArcReferenceSatellite and
// ReferencePerSystem only with RTKArcReferencePerSystem; otherwise they are refused.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type RTKArcConfig struct {
	// BaseM contains metres.
	BaseM         [3]float64
	ReferenceMode RTKArcReferenceMode
	// ReferenceSatellite is the selected reference satellite identifier.
	ReferenceSatellite string
	ReferencePerSystem []RTKArcReferenceEntry
	Model              RTKMeasurementModel
	// BaselinePriorSigmaM contains metres.
	BaselinePriorSigmaM float64
	// AmbiguityPriorSigmaM contains metres.
	AmbiguityPriorSigmaM float64
	// InitialBaselineM contains metres.
	InitialBaselineM [3]float64
	Wavelengths      []RTKFloatMapEntry
	Offsets          []RTKFloatMapEntry
	UpdateOptions    RTKArcUpdateOptions
	// ReceiverAntenna refers to an optional value; nil means it is unavailable.
	ReceiverAntenna *RTKReceiverAntennaCorrections
	Preprocessing   RTKArcPreprocessing
	// MinAmbiguityEpochs is the fewest epochs of a part of an arc that a cycle
	// slip or a gap has cut off. The observations of a shorter part are left out,
	// unless an epoch would keep fewer than four double differences, that is five
	// satellites of one constellation. Zero selects the engine's default of two; 1
	// keeps every part.
	MinAmbiguityEpochs int
}

// RTKArcEpochMetadata contains one copied sequential solution epoch.
type RTKArcEpochMetadata struct {
	// ElevationMaskConverged reports whether the rover screen stabilized.
	ElevationMaskConverged bool
	// ReleasedHoldCount, ReferenceSatelliteCount, and ElevationMaskedSatelliteCount are diagnostic list lengths.
	ReleasedHoldCount, ReferenceSatelliteCount, ElevationMaskedSatelliteCount int
	// ReportedBaselineM and FloatBaselineM are rover-minus-base ECEF baselines in metres.
	ReportedBaselineM, FloatBaselineM [3]float64
	// IntegerFixed reports whether integer ambiguities were fixed.
	IntegerFixed bool
	// IntegerRatio is the ambiguity ratio.
	IntegerRatio                                   float64
	NewlyFixedCount, FixedIDCount                  int
	FixedDoubleDifferenceCount, UsedSatelliteCount int
	SDAmbiguityCount, ResidualCount                int
	// HasSearch reports whether integer-search diagnostics are available.
	HasSearch bool
}

// RTKArcReference is one copied per-constellation reference result.
type RTKArcReference struct {
	// System and ReferenceID identifies the GNSS constellation or constellation set.
	System, ReferenceID string
}

// RTKArcSplitArc is one copied cycle-slip split interval.
type RTKArcSplitArc struct {
	Receiver RTKCycleSlipReceiver
	// SatelliteID identifies the satellite; AmbiguityID identifies its carrier-phase ambiguity.
	SatelliteID, AmbiguityID       string
	StartEpochIndex, EndEpochIndex int
	EpochCount                     int
}

// RTKDualFrequencyArcEpoch is one dual-frequency epoch accepted by the
// wide-lane and ionosphere-free C routes.
// RTKDualFrequencyArcEpoch contains dual-frequency observations and satellite positions for one epoch.
type RTKDualFrequencyArcEpoch struct {
	// JDWhole and JDFraction are the split Julian-date day value and fractional day.
	JDWhole, JDFraction float64
	// HasEpochSortKey reports whether the epoch sort key is valid.
	HasEpochSortKey bool
	// EpochSortKey is the caller-provided key used to order epochs.
	EpochSortKey string
	// HasGapTimeS reports whether GapTimeS is valid.
	HasGapTimeS bool
	// GapTimeS is the cycle-slip gap threshold in seconds.
	GapTimeS                float64
	Observations            []RTKDualFrequencySatelliteObservation
	SatellitePositions      []RTKArcPositionEntry
	BaseSatellitePositions  []RTKArcPositionEntry
	RoverSatellitePositions []RTKArcPositionEntry
	// HasVelocityMPS reports whether VelocityMPS is supplied.
	HasVelocityMPS bool
	// VelocityMPS contains metres per second.
	VelocityMPS [3]float64
	// HasPredictionTime reports whether PredictionTimeS is valid.
	HasPredictionTime bool
	// PredictionTimeS is the epoch time coordinate in seconds;
	// HasPredictionTime states it when it is zero.
	PredictionTimeS float64
	// GapEpoch optionally supplies the exact epoch used for gap comparisons.
	// When nil, the legacy split-Julian-day and scalar-gap behavior is unchanged.
	GapEpoch *ExactEpoch
	// PredictionEpoch optionally supplies an exact epoch for prediction deltas.
	PredictionEpoch *ExactEpoch
}

// RTKWideLaneCycle is one fixed Melbourne-Wubbena ambiguity in cycles.
type RTKWideLaneCycle struct {
	// ID identifies the associated record.
	ID string
	// Cycles is the carrier-cycle count.
	Cycles int64
}

// RTKWideLaneOptions controls wide-lane estimation. The zero value is the
// engine's default: 10 epochs, half a cycle, and arcs with fewer epochs left
// out. A zero number beside a stated one is its default as well.
type RTKWideLaneOptions struct {
	// MinEpochs is the least number of epochs an ambiguity is estimated from.
	MinEpochs int
	// ToleranceCycles is how far the mean may lie from the nearest integer.
	ToleranceCycles float64
	// HasSkipShort reports that SkipShort is stated.
	HasSkipShort bool
	// SkipShort leaves out an arc with fewer than MinEpochs epochs instead of
	// refusing the solve.
	SkipShort bool
}

// RTKWideLaneArcConfig configures the wide-lane solver.
type RTKWideLaneArcConfig struct {
	// BaseM contains metres.
	BaseM         [3]float64
	ReferenceMode RTKArcReferenceMode
	// ReferenceSatellite is the selected reference satellite identifier.
	ReferenceSatellite string
	ReferencePerSystem []RTKArcReferenceEntry
	Options            RTKWideLaneOptions
	// HasCycleSlip reports that CycleSlipPolicy is stated. The zero value is the
	// default, so it is not needed.
	HasCycleSlip bool
	// CycleSlipPolicy says what happens at a detected cycle slip.
	CycleSlipPolicy RTKCycleSlipPolicy
	// CycleSlipOptions contains the detection thresholds.
	CycleSlipOptions CycleSlipOptions
	// NoCycleSlipSearch turns the search for cycle slips off.
	NoCycleSlipSearch bool
}

// RTKIonosphereFreeArcConfig configures ionosphere-free preparation.
type RTKIonosphereFreeArcConfig struct {
	// BaseM contains metres.
	BaseM [3]float64
	// InitialBaselineM contains metres.
	InitialBaselineM [3]float64
	ReferenceMode    RTKArcReferenceMode
	// ReferenceSatellite is the selected reference satellite identifier.
	ReferenceSatellite string
	ReferencePerSystem []RTKArcReferenceEntry
	// ApplyTroposphere reports whether the troposphere correction is enabled.
	ApplyTroposphere bool
	// HasApplyTroposphere reports that ApplyTroposphere is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasApplyTroposphere bool
}

// RTKArcSolution owns a sequential RTK result and must not be copied after
// first use.
// RTKArcSolution owns a native sequential RTK arc solution.
type RTKArcSolution struct {
	_      noCopy
	handle *native.RtkArcSolution
}

// RTKIonosphereFreeArcSolution owns an ionosphere-free RTK result and must not
// be copied after first use.
// RTKIonosphereFreeArcSolution owns a native ionosphere-free RTK arc solution.
type RTKIonosphereFreeArcSolution struct {
	_      noCopy
	handle *native.RtkIonosphereFreeArcSolution
}

// RTKWideLaneArcSolution owns a wide-lane result and must not be copied after
// first use.
// RTKWideLaneArcSolution owns a native wide-lane RTK arc solution.
type RTKWideLaneArcSolution struct {
	_      noCopy
	handle *native.RtkWideLaneArcSolution
}

func nativeExactEpoch(value *ExactEpoch) *native.ExactEpoch {
	if value == nil {
		return nil
	}
	return value.handle
}

// checkArcPositions refuses a stated list of receiver positions without a member.
func checkArcPositions(kind string, base, rover []RTKArcPositionEntry) error {
	if err := refuseEmpty(kind+".BaseSatellitePositions", base); err != nil {
		return err
	}
	return refuseEmpty(kind+".RoverSatellitePositions", rover)
}

func checkArcEpochs(epochs []RTKArcEpoch) error {
	if err := refuseClosedField("epochs", ".PredictionEpoch", epochs, func(epoch *RTKArcEpoch) *ExactEpoch { return epoch.PredictionEpoch }); err != nil {
		return err
	}
	for _, epoch := range epochs {
		if err := checkArcPositions("RTKArcEpoch", epoch.BaseSatellitePositions, epoch.RoverSatellitePositions); err != nil {
			return err
		}
	}
	return nil
}

func checkDualArcEpochs(epochs []RTKDualFrequencyArcEpoch) error {
	if err := refuseClosedField("epochs", ".GapEpoch", epochs, func(epoch *RTKDualFrequencyArcEpoch) *ExactEpoch { return epoch.GapEpoch }); err != nil {
		return err
	}
	if err := refuseClosedField("epochs", ".PredictionEpoch", epochs, func(epoch *RTKDualFrequencyArcEpoch) *ExactEpoch { return epoch.PredictionEpoch }); err != nil {
		return err
	}
	for _, epoch := range epochs {
		if err := checkArcPositions("RTKDualFrequencyArcEpoch", epoch.BaseSatellitePositions, epoch.RoverSatellitePositions); err != nil {
			return err
		}
	}
	return nil
}

func nativeRTKArcEpoch(value RTKArcEpoch) native.RtkArcEpochInput {
	value = stated(value)
	result := native.RtkArcEpochInput{HasVelocityMPS: value.HasVelocityMPS, VelocityMPS: value.VelocityMPS, HasPredictionTime: value.HasPredictionTime, PredictionTimeS: value.PredictionTimeS, PredictionEpoch: nativeExactEpoch(value.PredictionEpoch)}
	result.Base = append([]native.RtkArcObservationInput(nil), nativeRTKArcObservations(value.Base)...)
	result.Rover = append([]native.RtkArcObservationInput(nil), nativeRTKArcObservations(value.Rover)...)
	result.SatellitePositions = nativeRTKArcPositions(value.SatellitePositions)
	result.BaseSatellitePositions = nativeRTKArcPositions(value.BaseSatellitePositions)
	result.RoverSatellitePositions = nativeRTKArcPositions(value.RoverSatellitePositions)
	return result
}

func nativeRTKArcObservations(values []RTKArcObservation) []native.RtkArcObservationInput {
	result := make([]native.RtkArcObservationInput, len(values))
	for index, value := range values {
		value = stated(value)
		result[index] = native.RtkArcObservationInput{SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID, CodeM: value.CodeM, PhaseM: value.PhaseM, HasLLI: value.HasLLI, LLI: value.LLI}
	}
	return result
}

func nativeRTKArcPositions(values []RTKArcPositionEntry) []native.RtkArcPositionEntry {
	result := make([]native.RtkArcPositionEntry, len(values))
	for index, value := range values {
		result[index] = native.RtkArcPositionEntry{ID: value.SatelliteID, PositionM: value.PositionM}
	}
	return result
}

func nativeRTKArcReferences(values []RTKArcReferenceEntry) []native.RtkArcReferenceEntry {
	result := make([]native.RtkArcReferenceEntry, len(values))
	for index, value := range values {
		result[index] = native.RtkArcReferenceEntry{System: uint32(value.System), SatelliteID: value.SatelliteID}
	}
	return result
}

func nativeRTKArcConfig(value RTKArcConfig) native.RtkArcConfigInput {
	value = rtkArcConfigDefaults.complete(value)
	return native.RtkArcConfigInput{BaseM: value.BaseM, ReferenceMode: uint32(value.ReferenceMode), ReferenceSatellite: value.ReferenceSatellite, ReferencePerSystem: nativeRTKArcReferences(value.ReferencePerSystem), Model: native.RtkMeasurementModel{CodeSigmaM: value.Model.CodeSigmaM, PhaseSigmaM: value.Model.PhaseSigmaM, Sagnac: value.Model.Sagnac, Stochastic: value.Model.Stochastic, ElevationWeighting: value.Model.ElevationWeighting}, BaselinePriorSigmaM: value.BaselinePriorSigmaM, AmbiguityPriorSigmaM: value.AmbiguityPriorSigmaM, InitialBaselineM: value.InitialBaselineM, Wavelengths: append([]native.RtkFloatMapEntry(nil), nativeRTKFloatMapEntries(value.Wavelengths)...), Offsets: append([]native.RtkFloatMapEntry(nil), nativeRTKFloatMapEntries(value.Offsets)...), UpdateOptions: native.RtkArcUpdateOptions{HoldSigmaM: value.UpdateOptions.HoldSigmaM, PositionTolM: value.UpdateOptions.PositionTolM, AmbiguityTolM: value.UpdateOptions.AmbiguityTolM, MaxIterations: value.UpdateOptions.MaxIterations, ProcessNoiseBaselineSigmaM: value.UpdateOptions.ProcessNoiseBaselineSigmaM, DynamicsVelocityPropagated: value.UpdateOptions.DynamicsVelocityPropagated, FloatOnlySystems: nativeRTKSystems(value.UpdateOptions.FloatOnlySystems), ReportResiduals: value.UpdateOptions.ReportResiduals, HasARArmingSigmaM: value.UpdateOptions.HasARArmingSigmaM, ARArmingSigmaM: value.UpdateOptions.ARArmingSigmaM, RatioThreshold: value.UpdateOptions.RatioThreshold, ReceiverAntenna: nativeRTKReceiverAntenna(value.UpdateOptions.ReceiverAntenna)}, ReceiverAntenna: nativeRTKReceiverAntenna(value.ReceiverAntenna), Preprocessing: nativeRTKPreprocessing(value.Preprocessing), MinAmbiguityEpochs: value.MinAmbiguityEpochs}
}

func nativeRTKPreprocessing(value RTKArcPreprocessing) native.RtkArcPreprocessing {
	return native.RtkArcPreprocessing{HasCycleSlip: value.HasCycleSlip && !value.NoCycleSlipSearch, CycleSlip: nativeRTKCycleSlipPolicy(value.CycleSlip), HasHatchWindowCap: value.HasHatchWindowCap, HatchWindowCap: value.HatchWindowCap, HasElevationMaskDeg: value.HasElevationMaskDeg, ElevationMaskDeg: value.ElevationMaskDeg}
}

func publicRTKPreprocessing(value native.RtkArcPreprocessing) RTKArcPreprocessing {
	return RTKArcPreprocessing{HasCycleSlip: value.HasCycleSlip, CycleSlip: publicRTKCycleSlipPolicy(value.CycleSlip), HasHatchWindowCap: value.HasHatchWindowCap, HatchWindowCap: value.HatchWindowCap, HasElevationMaskDeg: value.HasElevationMaskDeg, ElevationMaskDeg: value.ElevationMaskDeg}
}

func nativeRTKFloatMapEntries(values []RTKFloatMapEntry) []native.RtkFloatMapEntry {
	result := make([]native.RtkFloatMapEntry, len(values))
	for index, value := range values {
		result[index] = native.RtkFloatMapEntry{ID: value.ID, Value: value.Value}
	}
	return result
}

func nativeRTKSystems(values []GNSSSystem) []uint32 {
	result := make([]uint32, len(values))
	for index, value := range values {
		result[index] = uint32(value)
	}
	return result
}

func nativeRTKReceiverAntenna(value *RTKReceiverAntennaCorrections) *native.RtkReceiverAntennaCorrections {
	if value == nil {
		return nil
	}
	result := &native.RtkReceiverAntennaCorrections{}
	result.Base = native.RtkReceiverAntennaCalibration{PCONEUM: value.Base.PCONEUM}
	result.Base.NoAzimuthPCV = make([]native.RtkReceiverAntennaNoAzimuthPCV, len(value.Base.NoAzimuthPCV))
	for index, sample := range value.Base.NoAzimuthPCV {
		result.Base.NoAzimuthPCV[index] = native.RtkReceiverAntennaNoAzimuthPCV{ZenithDeg: sample.ZenithDeg, ValueM: sample.ValueM}
	}
	result.Base.AzimuthPCV = make([]native.RtkReceiverAntennaAzimuthPCV, len(value.Base.AzimuthPCV))
	for index, sample := range value.Base.AzimuthPCV {
		result.Base.AzimuthPCV[index] = native.RtkReceiverAntennaAzimuthPCV{AzimuthDeg: sample.AzimuthDeg, ZenithDeg: sample.ZenithDeg, ValueM: sample.ValueM}
	}
	result.Rover = native.RtkReceiverAntennaCalibration{PCONEUM: value.Rover.PCONEUM}
	result.Rover.NoAzimuthPCV = make([]native.RtkReceiverAntennaNoAzimuthPCV, len(value.Rover.NoAzimuthPCV))
	for index, sample := range value.Rover.NoAzimuthPCV {
		result.Rover.NoAzimuthPCV[index] = native.RtkReceiverAntennaNoAzimuthPCV{ZenithDeg: sample.ZenithDeg, ValueM: sample.ValueM}
	}
	result.Rover.AzimuthPCV = make([]native.RtkReceiverAntennaAzimuthPCV, len(value.Rover.AzimuthPCV))
	for index, sample := range value.Rover.AzimuthPCV {
		result.Rover.AzimuthPCV[index] = native.RtkReceiverAntennaAzimuthPCV{AzimuthDeg: sample.AzimuthDeg, ZenithDeg: sample.ZenithDeg, ValueM: sample.ValueM}
	}
	return result
}

func nativeRTKDualEpoch(value RTKDualFrequencyArcEpoch) native.RtkDualFrequencyArcEpochInput {
	value = stated(value)
	result := native.RtkDualFrequencyArcEpochInput{JDWhole: value.JDWhole, JDFraction: value.JDFraction, HasEpochSortKey: value.HasEpochSortKey, EpochSortKey: value.EpochSortKey, HasGapTimeS: value.HasGapTimeS, GapTimeS: value.GapTimeS, HasVelocityMPS: value.HasVelocityMPS, VelocityMPS: value.VelocityMPS, HasPredictionTime: value.HasPredictionTime, PredictionTimeS: value.PredictionTimeS, GapEpoch: nativeExactEpoch(value.GapEpoch), PredictionEpoch: nativeExactEpoch(value.PredictionEpoch), SatellitePositions: nativeRTKArcPositions(value.SatellitePositions), BaseSatellitePositions: nativeRTKArcPositions(value.BaseSatellitePositions), RoverSatellitePositions: nativeRTKArcPositions(value.RoverSatellitePositions)}
	result.Observations = make([]native.RtkDualFrequencySatelliteObservationInput, len(value.Observations))
	for index, observation := range value.Observations {
		result.Observations[index] = native.RtkDualFrequencySatelliteObservationInput{SatelliteID: observation.SatelliteID, Base: nativeRTKDualObservation(observation.Base), Rover: nativeRTKDualObservation(observation.Rover)}
	}
	return result
}

func nativeRTKDualObservation(value RTKDualFrequencyObservation) native.RtkDualFrequencyObservationInput {
	value = stated(value)
	return native.RtkDualFrequencyObservationInput{AmbiguityID: value.AmbiguityID, P1M: value.P1M, P2M: value.P2M, Phi1Cycles: value.Phi1Cycles, Phi2Cycles: value.Phi2Cycles, F1Hz: value.F1Hz, F2Hz: value.F2Hz, HasLLI1: value.HasLLI1, LLI1: value.LLI1, HasLLI2: value.HasLLI2, LLI2: value.LLI2}
}

func nativeRTKWideConfig(value RTKWideLaneArcConfig) native.RtkWideLaneConfigInput {
	value = rtkWideLaneArcConfigDefaults.complete(value)
	return native.RtkWideLaneConfigInput{BaseM: value.BaseM, ReferenceMode: uint32(value.ReferenceMode), ReferenceSatellite: value.ReferenceSatellite, ReferencePerSystem: nativeRTKArcReferences(value.ReferencePerSystem), Options: native.RtkWideLaneOptions{MinEpochs: value.Options.MinEpochs, ToleranceCycles: value.Options.ToleranceCycles, SkipShort: value.Options.SkipShort}, HasCycleSlip: value.HasCycleSlip && !value.NoCycleSlipSearch, CycleSlipPolicy: nativeRTKCycleSlipPolicy(value.CycleSlipPolicy), CycleSlipOptions: native.CycleSlipOptions{GFThresholdM: value.CycleSlipOptions.GFThresholdM, MWThresholdCycles: value.CycleSlipOptions.MWThresholdCycles, MinArcGapS: value.CycleSlipOptions.MinArcGapS}}
}

func nativeRTKIonosphereFreeConfig(value RTKIonosphereFreeArcConfig) native.RtkIonosphereFreeConfigInput {
	value = rtkIonosphereFreeArcConfigDefaults.complete(value)
	return native.RtkIonosphereFreeConfigInput{BaseM: value.BaseM, InitialBaselineM: value.InitialBaselineM, ReferenceMode: uint32(value.ReferenceMode), ReferenceSatellite: value.ReferenceSatellite, ReferencePerSystem: nativeRTKArcReferences(value.ReferencePerSystem), ApplyTroposphere: value.ApplyTroposphere}
}

func nativeRTKDualEpochs(values []RTKDualFrequencyArcEpoch) []native.RtkDualFrequencyArcEpochInput {
	result := make([]native.RtkDualFrequencyArcEpochInput, len(values))
	for index, value := range values {
		result[index] = nativeRTKDualEpoch(value)
	}
	return result
}

func nativeRTKDualEpochsWithExactEpochs(values []RTKDualFrequencyArcEpoch) ([]native.RtkDualFrequencyArcEpochInput, bool) {
	result := nativeRTKDualEpochs(values)
	useExactEpochs := false
	for index, value := range values {
		useExactEpochs = useExactEpochs || value.GapEpoch != nil || value.PredictionEpoch != nil
		result[index].GapEpoch = nativeExactEpoch(value.GapEpoch)
		result[index].PredictionEpoch = nativeExactEpoch(value.PredictionEpoch)
	}
	return result, useExactEpochs
}

// SolveRTKArc delegates sequential RTK solving to C.
func SolveRTKArc(epochs []RTKArcEpoch, config RTKArcConfig) (*RTKArcSolution, error) {
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	if err := checkArcEpochs(epochs); err != nil {
		return nil, err
	}
	nativeEpochs := make([]native.RtkArcEpochInput, len(epochs))
	for index, value := range epochs {
		nativeEpochs[index] = nativeRTKArcEpoch(value)
	}
	result, err := native.SolveRtkArc(nativeEpochs, nativeRTKArcConfig(config))
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKArcSolution{handle: result}, nil
}

// FixWideLaneRTKArc delegates wide-lane fixing to C.
func FixWideLaneRTKArc(epochs []RTKDualFrequencyArcEpoch, config RTKWideLaneArcConfig) (*RTKWideLaneArcSolution, error) {
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	if err := checkDualArcEpochs(epochs); err != nil {
		return nil, err
	}
	nativeEpochs, useExactEpochs := nativeRTKDualEpochsWithExactEpochs(epochs)
	var result *native.RtkWideLaneArcSolution
	var err error
	if useExactEpochs {
		result, err = native.FixWideLaneRtkArcV2(nativeEpochs, nativeRTKWideConfig(config))
	} else {
		result, err = native.FixWideLaneRtkArc(nativeEpochs, nativeRTKWideConfig(config))
	}
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKWideLaneArcSolution{handle: result}, nil
}

// PrepareIonosphereFreeRTKArc delegates ionosphere-free preparation to C.
func PrepareIonosphereFreeRTKArc(epochs []RTKDualFrequencyArcEpoch, cycles []RTKWideLaneCycle, config RTKIonosphereFreeArcConfig) (*RTKIonosphereFreeArcSolution, error) {
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	nativeCycles := make([]native.RtkWideLaneCycleInput, len(cycles))
	for index, value := range cycles {
		nativeCycles[index] = native.RtkWideLaneCycleInput{ID: value.ID, Cycles: value.Cycles}
	}
	if err := checkDualArcEpochs(epochs); err != nil {
		return nil, err
	}
	nativeEpochs, useExactEpochs := nativeRTKDualEpochsWithExactEpochs(epochs)
	var result *native.RtkIonosphereFreeArcSolution
	var err error
	if useExactEpochs {
		result, err = native.PrepareIonosphereFreeRtkArcV2(nativeEpochs, nativeCycles, nativeRTKIonosphereFreeConfig(config))
	} else {
		result, err = native.PrepareIonosphereFreeRtkArc(nativeEpochs, nativeCycles, nativeRTKIonosphereFreeConfig(config))
	}
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKIonosphereFreeArcSolution{handle: result}, nil
}

// Close releases a sequential RTK solution.
func (s *RTKArcSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Close releases an ionosphere-free RTK solution.
func (s *RTKIonosphereFreeArcSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Close releases a wide-lane RTK solution.
func (s *RTKWideLaneArcSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// EpochCount returns the number of recorded epochs.
func (s *RTKArcSolution) EpochCount() (int, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	value, err := s.handle.EpochCount()
	return value, publicError(err)
}

// FinalEpochCount returns the number of epochs retained in the final RTK arc.
func (s *RTKArcSolution) FinalEpochCount() (int, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	value, err := s.handle.FinalEpochCount()
	return value, publicError(err)
}

// EpochMetadata returns ambiguity, residual, and used-satellite counts for the selected epoch.
func (s *RTKArcSolution) EpochMetadata(index int) (RTKArcEpochMetadata, error) {
	if s == nil || s.handle == nil {
		return RTKArcEpochMetadata{}, ErrClosed
	}
	value, err := s.handle.EpochMetadata(index)
	if err != nil {
		return RTKArcEpochMetadata{}, publicError(err)
	}
	return RTKArcEpochMetadata{ElevationMaskConverged: value.ElevationMaskConverged, ReleasedHoldCount: value.ReleasedHoldCount, ReferenceSatelliteCount: value.ReferenceSatelliteCount, ElevationMaskedSatelliteCount: value.ElevationMaskedSatelliteCount, ReportedBaselineM: value.ReportedBaselineM, FloatBaselineM: value.FloatBaselineM, IntegerFixed: value.IntegerFixed, IntegerRatio: value.IntegerRatio, NewlyFixedCount: value.NewlyFixedCount, FixedIDCount: value.FixedIDCount, FixedDoubleDifferenceCount: value.FixedDoubleDifferenceCount, UsedSatelliteCount: value.UsedSatelliteCount, SDAmbiguityCount: value.SDAmbiguityCount, ResidualCount: value.ResidualCount, HasSearch: value.HasSearch}, nil
}

// EpochSDAmbiguities returns detached single-difference ambiguities for the selected epoch.
func (s *RTKArcSolution) EpochSDAmbiguities(index int) ([]RTKAmbiguity, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochSDAmbiguities(index)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKAmbiguity, len(value))
	for index, row := range value {
		result[index] = RTKAmbiguity{ID: row.ID, ValueM: row.ValueM}
	}
	return result, nil
}

// EpochStringIDs returns the selected detached satellite-ID list for the epoch.
func (s *RTKArcSolution) EpochStringIDs(index int, which RTKArcEpochIDList) ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochStringIDs(index, uint32(which))
	return append([]string(nil), value...), publicError(err)
}

// EpochUsedSatellites returns detached IDs of satellites used at the selected epoch.
func (s *RTKArcSolution) EpochUsedSatellites(index int) ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochUsedSatellites(index)
	return append([]string(nil), value...), publicError(err)
}

// DroppedSatellites returns detached IDs of satellites dropped from the solution.
func (s *RTKArcSolution) DroppedSatellites() ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.DroppedSatellites()
	return append([]string(nil), value...), publicError(err)
}

// ElevationMaskedSatellites returns detached IDs rejected by the elevation mask.
func (s *RTKArcSolution) ElevationMaskedSatellites() ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.ElevationMaskedSatellites()
	return append([]string(nil), value...), publicError(err)
}

// FinalBaseline returns the final rover-minus-base baseline in ECEF metres.
func (s *RTKArcSolution) FinalBaseline() ([3]float64, error) {
	if s == nil || s.handle == nil {
		return [3]float64{}, ErrClosed
	}
	value, err := s.handle.FinalBaseline()
	return value, publicError(err)
}

// MeasurementCovariance returns detached final measurement covariance in row-major order.
func (s *RTKArcSolution) MeasurementCovariance() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.MeasurementCovariance()
	return append([]float64(nil), value...), publicError(err)
}

// References returns detached ambiguity-reference selections used by the solution.
func (s *RTKArcSolution) References() ([]RTKArcReference, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.References()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKArcReference, len(value))
	for index, row := range value {
		result[index] = RTKArcReference{System: row.System, ReferenceID: row.ReferenceID}
	}
	return result, nil
}

// SplitCycleSlipArcs returns detached arc ranges created by cycle-slip splitting.
func (s *RTKArcSolution) SplitCycleSlipArcs() ([]RTKArcSplitArc, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.SplitCycleSlipArcs()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKArcSplitArc, len(value))
	for index, row := range value {
		result[index] = RTKArcSplitArc{Receiver: RTKCycleSlipReceiver(row.Receiver), SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, StartEpochIndex: row.StartEpochIndex, EndEpochIndex: row.EndEpochIndex, EpochCount: row.EpochCount}
	}
	return result, nil
}

// EpochCount returns the number of recorded epochs.
func (s *RTKIonosphereFreeArcSolution) EpochCount() (int, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	value, err := s.handle.EpochCount()
	return value, publicError(err)
}

// EpochBaseObservations returns detached base observations for the selected epoch.
func (s *RTKIonosphereFreeArcSolution) EpochBaseObservations(index int) ([]RTKArcObservation, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochBaseObservations(index)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKArcObservation, len(value))
	for index, row := range value {
		result[index] = RTKArcObservation{SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, CodeM: row.CodeM, PhaseM: row.PhaseM, HasLLI: row.HasLLI, LLI: row.LLI}
	}
	return result, nil
}

// EpochRoverObservations returns detached rover observations for the selected epoch.
func (s *RTKIonosphereFreeArcSolution) EpochRoverObservations(index int) ([]RTKArcObservation, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochRoverObservations(index)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKArcObservation, len(value))
	for index, row := range value {
		result[index] = RTKArcObservation{SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, CodeM: row.CodeM, PhaseM: row.PhaseM, HasLLI: row.HasLLI, LLI: row.LLI}
	}
	return result, nil
}

func publicRTKArcPositions(value []native.RtkRinexArcPosition) []RTKArcPosition {
	result := make([]RTKArcPosition, len(value))
	for index, row := range value {
		result[index] = RTKArcPosition{SatelliteID: row.SatelliteID, PositionM: row.PositionM}
	}
	return result
}

// EpochSatellitePositions returns detached satellite ECEF positions for the selected epoch.
func (s *RTKIonosphereFreeArcSolution) EpochSatellitePositions(index int) ([]RTKArcPosition, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKArcPositions(value), nil
}

// EpochBaseSatellitePositions returns detached base-side satellite positions for the selected epoch.
func (s *RTKIonosphereFreeArcSolution) EpochBaseSatellitePositions(index int) ([]RTKArcPosition, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochBaseSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKArcPositions(value), nil
}

// EpochRoverSatellitePositions returns detached rover-side satellite positions for the selected epoch.
func (s *RTKIonosphereFreeArcSolution) EpochRoverSatellitePositions(index int) ([]RTKArcPosition, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.EpochRoverSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKArcPositions(value), nil
}

// EpochMetadata returns ambiguity, residual, and used-satellite counts for the selected epoch.
func (s *RTKIonosphereFreeArcSolution) EpochMetadata(index int) (RTKRINEXArcEpochMetadata, error) {
	if s == nil || s.handle == nil {
		return RTKRINEXArcEpochMetadata{}, ErrClosed
	}
	value, err := s.handle.EpochMetadata(index)
	if err != nil {
		return RTKRINEXArcEpochMetadata{}, publicError(err)
	}
	return RTKRINEXArcEpochMetadata{BaseCount: value.BaseCount, RoverCount: value.RoverCount, SatellitePositionCount: value.SatellitePositionCount, BaseSatellitePositionCount: value.BaseSatellitePositionCount, RoverSatellitePositionCount: value.RoverSatellitePositionCount, HasVelocityMPS: value.HasVelocityMPS, VelocityMPS: value.VelocityMPS, HasPredictionTime: value.HasPredictionTime, PredictionTimeS: value.PredictionTimeS}, nil
}

// OffsetsM returns detached ionosphere-free code offsets in metres.
func (s *RTKIonosphereFreeArcSolution) OffsetsM() ([]RTKFloatMapEntry, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.OffsetsM()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKFloatMapEntry, len(value))
	for index, row := range value {
		result[index] = RTKFloatMapEntry{ID: row.ID, Value: row.Value}
	}
	return result, nil
}

// WavelengthsM returns detached ionosphere-free carrier wavelengths in metres.
func (s *RTKIonosphereFreeArcSolution) WavelengthsM() ([]RTKFloatMapEntry, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.WavelengthsM()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKFloatMapEntry, len(value))
	for index, row := range value {
		result[index] = RTKFloatMapEntry{ID: row.ID, Value: row.Value}
	}
	return result, nil
}

// References returns detached ambiguity-reference selections used by the solution.
func (s *RTKIonosphereFreeArcSolution) References() ([]RTKArcReference, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.References()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKArcReference, len(value))
	for index, row := range value {
		result[index] = RTKArcReference{System: row.System, ReferenceID: row.ReferenceID}
	}
	return result, nil
}

// RTKHoldReleaseReason identifies why an ambiguity hold was released.
type RTKHoldReleaseReason uint32

const (
	// RTKHoldReleaseUnheldReference means the replacement reference was not held.
	RTKHoldReleaseUnheldReference RTKHoldReleaseReason = 0
	// RTKHoldReleaseIncompatibleWavelengths means the carriers cannot share an integer lattice.
	RTKHoldReleaseIncompatibleWavelengths RTKHoldReleaseReason = 1
)

// ReleasedRTKHold is an ambiguity hold released during reference transport.
type ReleasedRTKHold struct {
	// AmbiguityID identifies the released ambiguity.
	AmbiguityID string
	// Reason identifies the release cause.
	Reason RTKHoldReleaseReason
}

// EpochElevationMaskedSatellites returns the rover-mask rejections at one epoch.
func (s *RTKArcSolution) EpochElevationMaskedSatellites(index int) ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	out, err := s.handle.EpochElevationMaskedSatellites(index)
	return out, publicError(err)
}

// EpochReferenceSatellites returns per-system reference satellite identifiers.
func (s *RTKArcSolution) EpochReferenceSatellites(index int) ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	out, err := s.handle.EpochReferenceSatellites(index)
	return out, publicError(err)
}

// EpochReleasedHolds returns ambiguity holds released at one epoch.
func (s *RTKArcSolution) EpochReleasedHolds(index int) ([]ReleasedRTKHold, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.EpochReleasedHolds(index)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]ReleasedRTKHold, len(values))
	for i, v := range values {
		out[i] = ReleasedRTKHold{AmbiguityID: v.AmbiguityID, Reason: RTKHoldReleaseReason(v.Reason)}
	}
	return out, nil
}
