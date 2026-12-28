package sidereon

import "sidereon.dev/go/v4/internal/native"

// PPPCycleSlipReason identifies why a dual-frequency observation was flagged.
type PPPCycleSlipReason uint32

const (
	// PPPCycleSlipReasonLLI marks a set loss-of-lock bit.
	PPPCycleSlipReasonLLI PPPCycleSlipReason = PPPCycleSlipReason(native.PppCycleSlipReasonLLIValue)
	// PPPCycleSlipReasonDataGap marks an arc reset by a data gap.
	PPPCycleSlipReasonDataGap PPPCycleSlipReason = PPPCycleSlipReason(native.PppCycleSlipReasonDataGapValue)
	// PPPCycleSlipReasonGeometryFree marks a geometry-free phase step beyond its threshold.
	PPPCycleSlipReasonGeometryFree PPPCycleSlipReason = PPPCycleSlipReason(native.PppCycleSlipReasonGeometryFreeValue)
	// PPPCycleSlipReasonMelbourneWubbena marks a Melbourne-Wübbena step beyond its threshold.
	PPPCycleSlipReasonMelbourneWubbena PPPCycleSlipReason = PPPCycleSlipReason(native.PppCycleSlipReasonMelbourneWubbenaValue)
)

// PPPCycleSlipConfigErrorKind identifies a refused cycle-slip configuration field.
type PPPCycleSlipConfigErrorKind uint32

const (
	// PPPCycleSlipConfigErrorInvalidMelbourneWubbenaThreshold marks an invalid Melbourne-Wübbena threshold.
	PPPCycleSlipConfigErrorInvalidMelbourneWubbenaThreshold PPPCycleSlipConfigErrorKind = PPPCycleSlipConfigErrorKind(native.PppCycleSlipConfigErrorInvalidMelbourneWubbenaThresholdValue)
	// PPPCycleSlipConfigErrorInvalidGeometryFreeThreshold marks an invalid geometry-free threshold.
	PPPCycleSlipConfigErrorInvalidGeometryFreeThreshold PPPCycleSlipConfigErrorKind = PPPCycleSlipConfigErrorKind(native.PppCycleSlipConfigErrorInvalidGeometryFreeThresholdValue)
	// PPPCycleSlipConfigErrorInvalidMinimumArcLength marks a zero minimum arc length.
	PPPCycleSlipConfigErrorInvalidMinimumArcLength PPPCycleSlipConfigErrorKind = PPPCycleSlipConfigErrorKind(native.PppCycleSlipConfigErrorInvalidMinimumArcLengthValue)
	// PPPCycleSlipConfigErrorInvalidRunningStatisticKFactor marks an invalid running-statistic multiplier.
	PPPCycleSlipConfigErrorInvalidRunningStatisticKFactor PPPCycleSlipConfigErrorKind = PPPCycleSlipConfigErrorKind(native.PppCycleSlipConfigErrorInvalidRunningStatisticKFactorValue)
	// PPPCycleSlipConfigErrorInvalidMaximumGap marks an invalid maximum gap.
	PPPCycleSlipConfigErrorInvalidMaximumGap PPPCycleSlipConfigErrorKind = PPPCycleSlipConfigErrorKind(native.PppCycleSlipConfigErrorInvalidMaximumGapValue)
)

// PPPCycleSlipCarrierPhaseErrorKind identifies a carrier-phase refusal that
// converts to a cycle-slip refusal.
type PPPCycleSlipCarrierPhaseErrorKind uint32

const (
	// PPPCycleSlipCarrierPhaseErrorEqualFrequencies marks effectively equal carrier frequencies.
	PPPCycleSlipCarrierPhaseErrorEqualFrequencies PPPCycleSlipCarrierPhaseErrorKind = PPPCycleSlipCarrierPhaseErrorKind(native.PppCycleSlipCarrierPhaseErrorEqualFrequenciesValue)
	// PPPCycleSlipCarrierPhaseErrorInvalidFrequency marks an invalid carrier frequency.
	PPPCycleSlipCarrierPhaseErrorInvalidFrequency PPPCycleSlipCarrierPhaseErrorKind = PPPCycleSlipCarrierPhaseErrorKind(native.PppCycleSlipCarrierPhaseErrorInvalidFrequencyValue)
	// PPPCycleSlipCarrierPhaseErrorInvalidObservation marks an invalid observation.
	PPPCycleSlipCarrierPhaseErrorInvalidObservation PPPCycleSlipCarrierPhaseErrorKind = PPPCycleSlipCarrierPhaseErrorKind(native.PppCycleSlipCarrierPhaseErrorInvalidObservationValue)
	// PPPCycleSlipCarrierPhaseErrorInvalidThreshold marks an invalid threshold.
	PPPCycleSlipCarrierPhaseErrorInvalidThreshold PPPCycleSlipCarrierPhaseErrorKind = PPPCycleSlipCarrierPhaseErrorKind(native.PppCycleSlipCarrierPhaseErrorInvalidThresholdValue)
)

// PPPCycleSlipErrorKind identifies a refused cycle-slip operation.
type PPPCycleSlipErrorKind uint32

const (
	// PPPCycleSlipErrorInvalidConfig marks an invalid detector configuration.
	PPPCycleSlipErrorInvalidConfig PPPCycleSlipErrorKind = PPPCycleSlipErrorKind(native.PppCycleSlipErrorInvalidConfigValue)
	// PPPCycleSlipErrorNonFiniteObservation marks a non-finite observation scalar.
	PPPCycleSlipErrorNonFiniteObservation PPPCycleSlipErrorKind = PPPCycleSlipErrorKind(native.PppCycleSlipErrorNonFiniteObservationValue)
	// PPPCycleSlipErrorNonFiniteEpochTime marks a non-finite seconds coordinate.
	PPPCycleSlipErrorNonFiniteEpochTime PPPCycleSlipErrorKind = PPPCycleSlipErrorKind(native.PppCycleSlipErrorNonFiniteEpochTimeValue)
	// PPPCycleSlipErrorEpochsNotOrdered marks epochs that do not advance in time.
	PPPCycleSlipErrorEpochsNotOrdered PPPCycleSlipErrorKind = PPPCycleSlipErrorKind(native.PppCycleSlipErrorEpochsNotOrderedValue)
	// PPPCycleSlipErrorInvalidFrequency marks an invalid carrier frequency.
	PPPCycleSlipErrorInvalidFrequency PPPCycleSlipErrorKind = PPPCycleSlipErrorKind(native.PppCycleSlipErrorInvalidFrequencyValue)
	// PPPCycleSlipErrorEqualFrequencies marks effectively equal carrier frequencies.
	PPPCycleSlipErrorEqualFrequencies PPPCycleSlipErrorKind = PPPCycleSlipErrorKind(native.PppCycleSlipErrorEqualFrequenciesValue)
)

// PPPPrepCycleSlipPolicy selects what wide-lane preparation does with a
// detected cycle slip.
type PPPPrepCycleSlipPolicy uint32

const (
	// PPPPrepCycleSlipPolicySplitArc starts a new ambiguity arc at the slip. It is the default.
	PPPPrepCycleSlipPolicySplitArc PPPPrepCycleSlipPolicy = iota
	// PPPPrepCycleSlipPolicyError refuses the preparation.
	PPPPrepCycleSlipPolicyError
	// PPPPrepCycleSlipPolicyDropSatellite drops the affected satellite.
	PPPPrepCycleSlipPolicyDropSatellite
)

// PPPCycleSlipConfig controls the dual-frequency cycle-slip detector. Start
// from DefaultPPPCycleSlipConfig and set fields by name.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type PPPCycleSlipConfig struct {
	_ struct{}

	// MelbourneWubbenaThresholdCycles is the absolute Melbourne-Wübbena threshold in wide-lane cycles.
	MelbourneWubbenaThresholdCycles float64
	// GeometryFreeThresholdM is the geometry-free phase-step threshold in metres.
	GeometryFreeThresholdM float64
	// MinimumArcLength is the minimum usable sample count of an initialized arc.
	MinimumArcLength int
	// RunningStatisticKFactor is the running-statistic sigma multiplier.
	RunningStatisticKFactor float64
	// MaximumGapS is the longest continuous-arc gap in seconds.
	MaximumGapS float64
}

// PPPCycleSlipConvertedError is a cycle-slip refusal produced from another
// refusal kind.
type PPPCycleSlipConvertedError struct {
	// Kind is the resulting cycle-slip refusal kind.
	Kind PPPCycleSlipErrorKind
	// HasConfigCause reports whether ConfigCause is present.
	HasConfigCause bool
	// ConfigCause is the configuration refusal behind an invalid-configuration kind.
	ConfigCause PPPCycleSlipConfigErrorKind
}

// PPPDualFrequencyObservation is one satellite's raw dual-frequency code and
// carrier-phase observation. Set fields by name.
type PPPDualFrequencyObservation struct {
	_ struct{}

	// SatelliteID is the satellite identifier, for example G01.
	SatelliteID string
	// AmbiguityID is the ambiguity-arc identifier.
	AmbiguityID string
	// P1M is the first-band code pseudorange in metres.
	P1M float64
	// P2M is the second-band code pseudorange in metres.
	P2M float64
	// Phi1Cycles is the first-band carrier phase in cycles.
	Phi1Cycles float64
	// Phi2Cycles is the second-band carrier phase in cycles.
	Phi2Cycles float64
	// F1Hz is the first carrier frequency in hertz.
	F1Hz float64
	// F2Hz is the second carrier frequency in hertz.
	F2Hz float64
	// HasLLI1 reports whether LLI1 is present.
	HasLLI1 bool
	// LLI1 is the first-band loss-of-lock indicator.
	LLI1 int64
	// HasLLI2 reports whether LLI2 is present.
	HasLLI2 bool
	// LLI2 is the second-band loss-of-lock indicator.
	LLI2 int64
}

// PPPDualFrequencyEpoch is one epoch of raw dual-frequency observations.
type PPPDualFrequencyEpoch struct {
	// HasGapTimeS reports whether GapTimeS is present.
	HasGapTimeS bool
	// GapTimeS is the comparable epoch coordinate in seconds used for gap tests.
	GapTimeS float64
	// GapEpoch is the optional exact epoch; it stays owned by the caller.
	GapEpoch *ExactEpoch
	// Observations lists the epoch's dual-frequency observations.
	Observations []PPPDualFrequencyObservation
}

// PPPCycleSlipFlagObservation is the detector outcome for one observation.
type PPPCycleSlipFlagObservation struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// Slip reports whether any detector classified a slip.
	Slip bool
	// Reasons lists the detector reasons in a fixed order.
	Reasons []PPPCycleSlipReason
}

// PPPCycleSlipFlagEpoch is the detector outcome for one input epoch.
type PPPCycleSlipFlagEpoch struct {
	// HasGapTimeS reports whether GapTimeS is present.
	HasGapTimeS bool
	// GapTimeS is the comparable epoch coordinate in seconds.
	GapTimeS float64
	// HasGapEpoch reports whether PPPCycleSlipDetection.GapEpoch returns an exact epoch.
	HasGapEpoch bool
	// Observations lists one flag per input observation.
	Observations []PPPCycleSlipFlagObservation
}

// PPPCycleSlipDetection owns the result of DetectPPPCycleSlips.
type PPPCycleSlipDetection struct {
	_      noCopy
	handle *native.PppCycleSlipDetection
}

// PPPRunningMeanVarianceInfo is a snapshot of a running mean and variance.
// Values are comparable with Go's == operator.
type PPPRunningMeanVarianceInfo struct {
	// SampleCount is the number of accumulated samples.
	SampleCount int
	// Mean is the sample mean.
	Mean float64
	// Variance is the sample variance.
	Variance float64
	// HasStandardDeviation reports whether StandardDeviation is present.
	HasStandardDeviation bool
	// StandardDeviation is the sample standard deviation.
	StandardDeviation float64
}

// PPPRunningMeanVariance owns a running mean and variance accumulator.
type PPPRunningMeanVariance struct {
	_      noCopy
	handle *native.PppRunningMeanVariance
}

// PPPSatelliteCycleSlipStateInfo is a snapshot of one satellite's detector
// state. Values are comparable with Go's == operator.
type PPPSatelliteCycleSlipStateInfo struct {
	// HasPreviousEpochTimeS reports whether PreviousEpochTimeS is present.
	HasPreviousEpochTimeS bool
	// PreviousEpochTimeS is the previous epoch coordinate in seconds.
	PreviousEpochTimeS float64
	// HasPreviousEpoch reports whether PreviousEpoch returns an exact epoch.
	HasPreviousEpoch bool
	// HasPreviousMelbourneWubbenaCycles reports whether PreviousMelbourneWubbenaCycles is present.
	HasPreviousMelbourneWubbenaCycles bool
	// PreviousMelbourneWubbenaCycles is the previous Melbourne-Wübbena combination in cycles.
	PreviousMelbourneWubbenaCycles float64
	// MelbourneWubbena is the running Melbourne-Wübbena statistic of the arc.
	MelbourneWubbena PPPRunningMeanVarianceInfo
	// HasPreviousGeometryFreeM reports whether PreviousGeometryFreeM is present.
	HasPreviousGeometryFreeM bool
	// PreviousGeometryFreeM is the previous geometry-free phase in metres.
	PreviousGeometryFreeM float64
}

// PPPSatelliteCycleSlipState owns one satellite's mutable detector state.
type PPPSatelliteCycleSlipState struct {
	_      noCopy
	handle *native.PppSatelliteCycleSlipState
}

// PPPGeometryFreeUpdateOptions carries the optional epoch coordinates of a
// geometry-free update.
type PPPGeometryFreeUpdateOptions struct {
	_ struct{}

	// HasEpochTimeS reports whether EpochTimeS is present.
	HasEpochTimeS bool
	// EpochTimeS is the comparable epoch coordinate in seconds used for gap tests.
	EpochTimeS float64
	// Epoch is the optional exact epoch; it stays owned by the caller.
	Epoch *ExactEpoch
}

// PPPGeometryFreeUpdate is the outcome of a geometry-free state update.
// Values are comparable with Go's == operator.
type PPPGeometryFreeUpdate struct {
	// GeometryFreeM is the geometry-free phase combination in metres.
	GeometryFreeM float64
	// Slip reports whether the detector classified a slip.
	Slip bool
	// Reset reports whether a long gap reset the arc.
	Reset bool
}

// PPPMelbourneWubbenaUpdate is the outcome of a Melbourne-Wübbena state
// update. Values are comparable with Go's == operator.
type PPPMelbourneWubbenaUpdate struct {
	// MelbourneWubbenaCycles is the Melbourne-Wübbena combination in wide-lane cycles.
	MelbourneWubbenaCycles float64
	// Slip reports whether the detector classified a slip.
	Slip bool
}

// PPPFloatCycleSlipObservation is one float observation with optional raw
// dual-frequency detector input.
type PPPFloatCycleSlipObservation struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// AmbiguityID is the input ambiguity identifier.
	AmbiguityID string
	// Raw is the optional raw observation; nil leaves the row untested.
	Raw *PPPDualFrequencyObservation
}

// PPPFloatCycleSlipEpoch is one float epoch submitted for ambiguity tagging.
type PPPFloatCycleSlipEpoch struct {
	// HasGapTimeS reports whether GapTimeS is present.
	HasGapTimeS bool
	// GapTimeS is the comparable epoch coordinate in seconds.
	GapTimeS float64
	// GapEpoch is the optional exact epoch; it stays owned by the caller.
	GapEpoch *ExactEpoch
	// Observations lists the epoch's float observations.
	Observations []PPPFloatCycleSlipObservation
}

// PPPFloatCycleSlipTag is one observation's ambiguity identifier after
// splitting at cycle slips. Values are comparable with Go's == operator.
type PPPFloatCycleSlipTag struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// AmbiguityID is the ambiguity identifier assigned to the observation's arc.
	AmbiguityID string
}

// PPPFloatCycleSlipTags owns the result of SplitPPPFloatCycleSlipEpochs.
type PPPFloatCycleSlipTags struct {
	_      noCopy
	handle *native.PppFloatCycleSlipTaggedResult
}

// PPPWideLanePrepOptions controls wide-lane preparation. Build one with
// NewPPPWideLanePrepOptions or set fields by name.
type PPPWideLanePrepOptions struct {
	_ struct{}

	// MinEpochs is the minimum sample count required of an ambiguity arc.
	MinEpochs int
	// ToleranceCycles is the largest accepted distance from the nearest integer in cycles.
	ToleranceCycles float64
}

// PPPPreparedFloatObservation is one ionosphere-free observation ready for a
// fixed solve. Values are comparable with Go's == operator.
type PPPPreparedFloatObservation struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// AmbiguityID is the ambiguity-arc identifier.
	AmbiguityID string
	// CodeM is the ionosphere-free code in metres.
	CodeM float64
	// PhaseM is the ionosphere-free phase in metres.
	PhaseM float64
}

// PPPPreparedFloatEpoch is one prepared epoch.
type PPPPreparedFloatEpoch struct {
	// EpochIndex is the zero-based index of the epoch in the input.
	EpochIndex int
	// Observations lists the prepared observations of the epoch.
	Observations []PPPPreparedFloatObservation
}

// PPPWideLaneInteger is one fixed wide-lane ambiguity. Values are comparable
// with Go's == operator.
type PPPWideLaneInteger struct {
	// ID is the ambiguity-arc identifier.
	ID string
	// Cycles is the fixed wide-lane integer in cycles.
	Cycles int64
}

// PPPSplitArc is one ambiguity arc retained after splitting at a cycle slip.
// Values are comparable with Go's == operator.
type PPPSplitArc struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// AmbiguityID is the identifier assigned to the arc.
	AmbiguityID string
	// StartEpochIndex is the zero-based input index of the arc's first epoch.
	StartEpochIndex int
	// EndEpochIndex is the zero-based input index of the arc's last epoch.
	EndEpochIndex int
	// EpochCount is the number of samples retained in the arc.
	EpochCount int
}

// PPPWideLanePrepValues is a detached copy of a wide-lane preparation.
type PPPWideLanePrepValues struct {
	// Epochs lists the prepared epochs in input order.
	Epochs []PPPPreparedFloatEpoch
	// WavelengthsM maps each ambiguity arc to its narrow-lane wavelength in metres, in the engine's key order.
	WavelengthsM []PPPFloatMapEntry
	// OffsetsM maps each ambiguity arc to its narrow-lane offset in metres, in the engine's key order.
	OffsetsM []PPPFloatMapEntry
	// WideLaneCycles lists the fixed wide-lane integers, in the engine's key order.
	WideLaneCycles []PPPWideLaneInteger
	// DroppedSatellites lists the satellites removed by the cycle-slip policy.
	DroppedSatellites []string
	// SplitArcs lists the arcs retained after splitting at cycle slips.
	SplitArcs []PPPSplitArc
}

// PPPWideLanePrep owns the result of PreparePPPWideLaneFixedEpochs.
type PPPWideLanePrep struct {
	_      noCopy
	handle *native.PppWideLanePrepResult
}

func nativePPPCycleSlipConfig(value PPPCycleSlipConfig) native.PppCycleSlipConfig {
	value = pppCycleSlipConfigDefaults.complete(value)
	return native.PppCycleSlipConfig{MelbourneWubbenaThresholdCycles: value.MelbourneWubbenaThresholdCycles, GeometryFreeThresholdM: value.GeometryFreeThresholdM, MinimumArcLength: value.MinimumArcLength, RunningStatisticKFactor: value.RunningStatisticKFactor, MaximumGapS: value.MaximumGapS}
}

func nativePPPDualFrequencyObservation(value PPPDualFrequencyObservation) native.PppDualFrequencyObservation {
	value = stated(value)
	return native.PppDualFrequencyObservation{SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID, P1M: value.P1M, P2M: value.P2M, Phi1Cycles: value.Phi1Cycles, Phi2Cycles: value.Phi2Cycles, F1Hz: value.F1Hz, F2Hz: value.F2Hz, HasLLI1: value.HasLLI1, LLI1: value.LLI1, HasLLI2: value.HasLLI2, LLI2: value.LLI2}
}

func nativeOptionalExactEpoch(epoch *ExactEpoch) (*native.ExactEpoch, error) {
	if epoch == nil {
		return nil, nil
	}
	if epoch.handle == nil {
		return nil, ErrClosed
	}
	return epoch.handle, nil
}

func nativePPPDualFrequencyEpoch(value PPPDualFrequencyEpoch) (native.PppDualFrequencyEpoch, error) {
	value = stated(value)
	exact, err := nativeOptionalExactEpoch(value.GapEpoch)
	if err != nil {
		return native.PppDualFrequencyEpoch{}, err
	}
	out := native.PppDualFrequencyEpoch{HasGapTimeS: value.HasGapTimeS, GapTimeS: value.GapTimeS, GapEpoch: exact, Observations: make([]native.PppDualFrequencyObservation, len(value.Observations))}
	for index, observation := range value.Observations {
		out.Observations[index] = nativePPPDualFrequencyObservation(observation)
	}
	return out, nil
}

func nativePPPDualFrequencyEpochs(values []PPPDualFrequencyEpoch) ([]native.PppDualFrequencyEpoch, error) {
	out := make([]native.PppDualFrequencyEpoch, len(values))
	for index, value := range values {
		epoch, err := nativePPPDualFrequencyEpoch(value)
		if err != nil {
			return nil, err
		}
		out[index] = epoch
	}
	return out, nil
}

func nativePPPFloatCycleSlipObservation(value PPPFloatCycleSlipObservation) native.PppFloatCycleSlipObservation {
	value = stated(value)
	out := native.PppFloatCycleSlipObservation{SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID}
	if value.Raw != nil {
		raw := nativePPPDualFrequencyObservation(*value.Raw)
		out.Raw = &raw
	}
	return out
}

func nativePPPFloatCycleSlipEpoch(value PPPFloatCycleSlipEpoch) (native.PppFloatCycleSlipEpoch, error) {
	value = stated(value)
	exact, err := nativeOptionalExactEpoch(value.GapEpoch)
	if err != nil {
		return native.PppFloatCycleSlipEpoch{}, err
	}
	out := native.PppFloatCycleSlipEpoch{HasGapTimeS: value.HasGapTimeS, GapTimeS: value.GapTimeS, GapEpoch: exact, Observations: make([]native.PppFloatCycleSlipObservation, len(value.Observations))}
	for index, observation := range value.Observations {
		out.Observations[index] = nativePPPFloatCycleSlipObservation(observation)
	}
	return out, nil
}

func publicPPPRunningMeanVarianceInfo(value native.PppRunningMeanVarianceInfo) PPPRunningMeanVarianceInfo {
	return PPPRunningMeanVarianceInfo{SampleCount: value.SampleCount, Mean: value.Mean, Variance: value.Variance, HasStandardDeviation: value.HasStandardDeviation, StandardDeviation: value.StandardDeviation}
}

func publicPPPMapEntries(values []native.PppFloatMapEntry) []PPPFloatMapEntry {
	out := make([]PPPFloatMapEntry, len(values))
	for index, value := range values {
		out[index] = PPPFloatMapEntry{ID: value.ID, Value: value.Value}
	}
	return out
}

func publicOptionalExactEpoch(value *native.ExactEpoch, err error) (*ExactEpoch, error) {
	if err != nil || value == nil {
		return nil, publicError(err)
	}
	return &ExactEpoch{handle: value}, nil
}

// DefaultPPPCycleSlipConfig returns the engine's cycle-slip detector defaults.
func DefaultPPPCycleSlipConfig() (PPPCycleSlipConfig, error) {
	value, err := native.PppCycleSlipConfigDefault()
	return PPPCycleSlipConfig{MelbourneWubbenaThresholdCycles: value.MelbourneWubbenaThresholdCycles, GeometryFreeThresholdM: value.GeometryFreeThresholdM, MinimumArcLength: value.MinimumArcLength, RunningStatisticKFactor: value.RunningStatisticKFactor, MaximumGapS: value.MaximumGapS}, publicError(err)
}

// Validate checks the configuration through the engine and returns the typed
// refusal for the first invalid field.
func (config PPPCycleSlipConfig) Validate() error {
	return publicError(native.PppCycleSlipConfigValidate(nativePPPCycleSlipConfig(config)))
}

// Text returns the engine's display text for the configuration refusal kind.
func (kind PPPCycleSlipConfigErrorKind) Text() (string, error) {
	text, err := native.PppCycleSlipConfigErrorText(uint32(kind))
	return text, publicError(err)
}

// Text returns the engine's display text for the cycle-slip refusal kind.
func (kind PPPCycleSlipErrorKind) Text() (string, error) {
	text, err := native.PppCycleSlipErrorText(uint32(kind))
	return text, publicError(err)
}

// PPPCycleSlipErrorFromCarrierPhase converts a carrier-phase refusal kind to
// the cycle-slip refusal the detector reports for it.
func PPPCycleSlipErrorFromCarrierPhase(kind PPPCycleSlipCarrierPhaseErrorKind) (PPPCycleSlipConvertedError, error) {
	value, err := native.PppCycleSlipErrorFromCarrierPhase(uint32(kind))
	return PPPCycleSlipConvertedError{Kind: PPPCycleSlipErrorKind(value.Kind), HasConfigCause: value.HasConfigCause, ConfigCause: PPPCycleSlipConfigErrorKind(value.ConfigCause)}, publicError(err)
}

// PPPCycleSlipErrorFromConfig converts a configuration refusal kind to the
// cycle-slip refusal the detector reports for it.
func PPPCycleSlipErrorFromConfig(kind PPPCycleSlipConfigErrorKind) (PPPCycleSlipConvertedError, error) {
	value, err := native.PppCycleSlipErrorFromConfig(uint32(kind))
	return PPPCycleSlipConvertedError{Kind: PPPCycleSlipErrorKind(value.Kind), HasConfigCause: value.HasConfigCause, ConfigCause: PPPCycleSlipConfigErrorKind(value.ConfigCause)}, publicError(err)
}

// PPPGeometryFreeM returns the geometry-free phase combination in metres.
func PPPGeometryFreeM(observation PPPDualFrequencyObservation) (float64, error) {
	value, err := native.PppGeometryFreeM(nativePPPDualFrequencyObservation(observation))
	return value, publicError(err)
}

// PPPMelbourneWubbenaCycles returns the Melbourne-Wübbena combination in
// wide-lane cycles.
func PPPMelbourneWubbenaCycles(observation PPPDualFrequencyObservation) (float64, error) {
	value, err := native.PppMelbourneWubbenaCycles(nativePPPDualFrequencyObservation(observation))
	return value, publicError(err)
}

// Equal compares two dual-frequency observations through the engine.
func (value PPPDualFrequencyObservation) Equal(other PPPDualFrequencyObservation) (bool, error) {
	equal, err := native.PppDualFrequencyObservationEqual(nativePPPDualFrequencyObservation(value), nativePPPDualFrequencyObservation(other))
	return equal, publicError(err)
}

// Equal compares two dual-frequency epochs through the engine.
func (value PPPDualFrequencyEpoch) Equal(other PPPDualFrequencyEpoch) (bool, error) {
	left, err := nativePPPDualFrequencyEpoch(value)
	if err != nil {
		return false, err
	}
	right, err := nativePPPDualFrequencyEpoch(other)
	if err != nil {
		return false, err
	}
	equal, err := native.PppDualFrequencyEpochEqual(left, right)
	return equal, publicError(err)
}

// DetectPPPCycleSlips runs the dual-frequency detector over time-ordered
// epochs. Close the returned detection after use.
func DetectPPPCycleSlips(epochs []PPPDualFrequencyEpoch, config PPPCycleSlipConfig) (*PPPCycleSlipDetection, error) {
	if err := refuseClosedField("epochs", ".GapEpoch", epochs, func(epoch *PPPDualFrequencyEpoch) *ExactEpoch { return epoch.GapEpoch }); err != nil {
		return nil, err
	}
	values, err := nativePPPDualFrequencyEpochs(epochs)
	if err != nil {
		return nil, err
	}
	handle, err := native.PppDetectCycleSlips(values, nativePPPCycleSlipConfig(config))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPCycleSlipDetection{handle: handle}, nil
}

// Close releases the detection and is safe to call repeatedly.
func (detection *PPPCycleSlipDetection) Close() error {
	if detection == nil || detection.handle == nil {
		return nil
	}
	return publicError(detection.handle.Close())
}

// Equal compares two detections by their complete engine values.
func (detection *PPPCycleSlipDetection) Equal(other *PPPCycleSlipDetection) (bool, error) {
	if detection == nil || detection.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := detection.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Epochs returns a detached copy of the per-epoch flags in input order.
func (detection *PPPCycleSlipDetection) Epochs() ([]PPPCycleSlipFlagEpoch, error) {
	if detection == nil || detection.handle == nil {
		return nil, ErrClosed
	}
	values, err := detection.handle.Epochs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PPPCycleSlipFlagEpoch, len(values))
	for index, value := range values {
		epoch := PPPCycleSlipFlagEpoch{HasGapTimeS: value.HasGapTimeS, GapTimeS: value.GapTimeS, HasGapEpoch: value.HasGapEpoch, Observations: make([]PPPCycleSlipFlagObservation, len(value.Observations))}
		for row, observation := range value.Observations {
			reasons := make([]PPPCycleSlipReason, len(observation.Reasons))
			for position, reason := range observation.Reasons {
				reasons[position] = PPPCycleSlipReason(reason)
			}
			epoch.Observations[row] = PPPCycleSlipFlagObservation{SatelliteID: observation.SatelliteID, Slip: observation.Slip, Reasons: reasons}
		}
		out[index] = epoch
	}
	return out, nil
}

// GapEpoch returns a new exact epoch for the flagged epoch at index, or nil
// when that epoch carries none. Close a returned epoch after use.
func (detection *PPPCycleSlipDetection) GapEpoch(index int) (*ExactEpoch, error) {
	if detection == nil || detection.handle == nil {
		return nil, ErrClosed
	}
	return publicOptionalExactEpoch(detection.handle.GapEpoch(index))
}

// NewPPPRunningMeanVariance returns an empty accumulator. Close it after use.
func NewPPPRunningMeanVariance() (*PPPRunningMeanVariance, error) {
	handle, err := native.NewPppRunningMeanVariance()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRunningMeanVariance{handle: handle}, nil
}

// Close releases the accumulator and is safe to call repeatedly.
func (statistic *PPPRunningMeanVariance) Close() error {
	if statistic == nil || statistic.handle == nil {
		return nil
	}
	return publicError(statistic.handle.Close())
}

// Push adds one sample. It must not run concurrently with other calls on the
// same accumulator.
func (statistic *PPPRunningMeanVariance) Push(value float64) error {
	if statistic == nil || statistic.handle == nil {
		return ErrClosed
	}
	return publicError(statistic.handle.Push(value))
}

// Info returns the current sample count, mean, variance and standard deviation.
func (statistic *PPPRunningMeanVariance) Info() (PPPRunningMeanVarianceInfo, error) {
	if statistic == nil || statistic.handle == nil {
		return PPPRunningMeanVarianceInfo{}, ErrClosed
	}
	value, err := statistic.handle.Info()
	return publicPPPRunningMeanVarianceInfo(value), publicError(err)
}

// Equal compares two accumulators by their complete engine values.
func (statistic *PPPRunningMeanVariance) Equal(other *PPPRunningMeanVariance) (bool, error) {
	if statistic == nil || statistic.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := statistic.handle.Equal(other.handle)
	return equal, publicError(err)
}

// NewPPPSatelliteCycleSlipState returns an empty per-satellite detector
// state. Close it after use.
func NewPPPSatelliteCycleSlipState() (*PPPSatelliteCycleSlipState, error) {
	handle, err := native.NewPppSatelliteCycleSlipState()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPSatelliteCycleSlipState{handle: handle}, nil
}

// Close releases the state and is safe to call repeatedly.
func (state *PPPSatelliteCycleSlipState) Close() error {
	if state == nil || state.handle == nil {
		return nil
	}
	return publicError(state.handle.Close())
}

// Info returns a snapshot of the state.
func (state *PPPSatelliteCycleSlipState) Info() (PPPSatelliteCycleSlipStateInfo, error) {
	if state == nil || state.handle == nil {
		return PPPSatelliteCycleSlipStateInfo{}, ErrClosed
	}
	value, err := state.handle.Info()
	return PPPSatelliteCycleSlipStateInfo{
		HasPreviousEpochTimeS: value.HasPreviousEpochTimeS, PreviousEpochTimeS: value.PreviousEpochTimeS, HasPreviousEpoch: value.HasPreviousEpoch,
		HasPreviousMelbourneWubbenaCycles: value.HasPreviousMelbourneWubbenaCycles, PreviousMelbourneWubbenaCycles: value.PreviousMelbourneWubbenaCycles,
		MelbourneWubbena:         publicPPPRunningMeanVarianceInfo(value.MelbourneWubbena),
		HasPreviousGeometryFreeM: value.HasPreviousGeometryFreeM, PreviousGeometryFreeM: value.PreviousGeometryFreeM,
	}, publicError(err)
}

// PreviousEpoch returns a new exact epoch for the last update, or nil when
// the state holds none. Close a returned epoch after use.
func (state *PPPSatelliteCycleSlipState) PreviousEpoch() (*ExactEpoch, error) {
	if state == nil || state.handle == nil {
		return nil, ErrClosed
	}
	return publicOptionalExactEpoch(state.handle.PreviousEpoch())
}

// ResetArc clears the arc statistics so the next update starts a new arc.
func (state *PPPSatelliteCycleSlipState) ResetArc() error {
	if state == nil || state.handle == nil {
		return ErrClosed
	}
	return publicError(state.handle.ResetArc())
}

// Equal compares two states by their complete engine values.
func (state *PPPSatelliteCycleSlipState) Equal(other *PPPSatelliteCycleSlipState) (bool, error) {
	if state == nil || state.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := state.handle.Equal(other.handle)
	return equal, publicError(err)
}

// UpdatePPPGeometryFree advances state with one observation through the
// geometry-free detector. A refusal is a StatusError carrying the engine error.
func UpdatePPPGeometryFree(state *PPPSatelliteCycleSlipState, observation PPPDualFrequencyObservation, options PPPGeometryFreeUpdateOptions, config PPPCycleSlipConfig) (PPPGeometryFreeUpdate, error) {
	options = stated(options)
	if state == nil || state.handle == nil {
		return PPPGeometryFreeUpdate{}, ErrClosed
	}
	exact, err := nativeOptionalExactEpoch(options.Epoch)
	if err != nil {
		return PPPGeometryFreeUpdate{}, err
	}
	value, err := state.handle.UpdateGeometryFree(nativePPPDualFrequencyObservation(observation), options.HasEpochTimeS, options.EpochTimeS, exact, nativePPPCycleSlipConfig(config))
	return PPPGeometryFreeUpdate{GeometryFreeM: value.GeometryFreeM, Slip: value.Slip, Reset: value.Reset}, publicError(err)
}

// UpdatePPPMelbourneWubbena advances state with one observation through the
// Melbourne-Wübbena detector.
func UpdatePPPMelbourneWubbena(state *PPPSatelliteCycleSlipState, observation PPPDualFrequencyObservation, config PPPCycleSlipConfig) (PPPMelbourneWubbenaUpdate, error) {
	if state == nil || state.handle == nil {
		return PPPMelbourneWubbenaUpdate{}, ErrClosed
	}
	value, err := state.handle.UpdateMelbourneWubbena(nativePPPDualFrequencyObservation(observation), nativePPPCycleSlipConfig(config))
	return PPPMelbourneWubbenaUpdate{MelbourneWubbenaCycles: value.MelbourneWubbenaCycles, Slip: value.Slip}, publicError(err)
}

// Equal compares two float cycle-slip observations through the engine.
func (value PPPFloatCycleSlipObservation) Equal(other PPPFloatCycleSlipObservation) (bool, error) {
	equal, err := native.PppFloatCycleSlipObservationEqual(nativePPPFloatCycleSlipObservation(value), nativePPPFloatCycleSlipObservation(other))
	return equal, publicError(err)
}

// Equal compares two float cycle-slip epochs through the engine.
func (value PPPFloatCycleSlipEpoch) Equal(other PPPFloatCycleSlipEpoch) (bool, error) {
	left, err := nativePPPFloatCycleSlipEpoch(value)
	if err != nil {
		return false, err
	}
	right, err := nativePPPFloatCycleSlipEpoch(other)
	if err != nil {
		return false, err
	}
	equal, err := native.PppFloatCycleSlipEpochEqual(left, right)
	return equal, publicError(err)
}

// SplitPPPFloatCycleSlipEpochs assigns a new ambiguity identifier to each
// arc that follows a detected cycle slip. Close the returned tags after use.
func SplitPPPFloatCycleSlipEpochs(epochs []PPPFloatCycleSlipEpoch, options CycleSlipOptions) (*PPPFloatCycleSlipTags, error) {
	if err := refuseClosedField("epochs", ".GapEpoch", epochs, func(epoch *PPPFloatCycleSlipEpoch) *ExactEpoch { return epoch.GapEpoch }); err != nil {
		return nil, err
	}
	values := make([]native.PppFloatCycleSlipEpoch, len(epochs))
	for index, epoch := range epochs {
		value, err := nativePPPFloatCycleSlipEpoch(epoch)
		if err != nil {
			return nil, err
		}
		values[index] = value
	}
	handle, err := native.PppSplitFloatCycleSlipEpochs(values, *nativeCycleSlipOptions(&options))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPFloatCycleSlipTags{handle: handle}, nil
}

// Close releases the tags and is safe to call repeatedly.
func (tags *PPPFloatCycleSlipTags) Close() error {
	if tags == nil || tags.handle == nil {
		return nil
	}
	return publicError(tags.handle.Close())
}

// Equal compares two tag sets by their complete engine values.
func (tags *PPPFloatCycleSlipTags) Equal(other *PPPFloatCycleSlipTags) (bool, error) {
	if tags == nil || tags.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := tags.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Epochs returns a detached copy of the tags, one slice per input epoch.
func (tags *PPPFloatCycleSlipTags) Epochs() ([][]PPPFloatCycleSlipTag, error) {
	if tags == nil || tags.handle == nil {
		return nil, ErrClosed
	}
	values, err := tags.handle.Epochs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([][]PPPFloatCycleSlipTag, len(values))
	for index, rows := range values {
		out[index] = make([]PPPFloatCycleSlipTag, len(rows))
		for row, value := range rows {
			out[index][row] = PPPFloatCycleSlipTag{SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID}
		}
	}
	return out, nil
}

// NewPPPWideLanePrepOptions builds wide-lane preparation options through the
// engine's constructor.
func NewPPPWideLanePrepOptions(minEpochs int, toleranceCycles float64) (PPPWideLanePrepOptions, error) {
	value, err := native.PppWideLanePrepOptionsNew(minEpochs, toleranceCycles)
	return PPPWideLanePrepOptions{MinEpochs: value.MinEpochs, ToleranceCycles: value.ToleranceCycles}, publicError(err)
}

// PreparePPPWideLaneFixedEpochs fixes wide-lane integers over dual-frequency
// epochs and forms the ionosphere-free observations, wavelengths and offsets
// of a fixed wide-lane and narrow-lane solve. Close the returned preparation
// after use.
func PreparePPPWideLaneFixedEpochs(epochs []PPPDualFrequencyEpoch, wideLane PPPWideLanePrepOptions, policy PPPPrepCycleSlipPolicy, cycleSlip CycleSlipOptions) (*PPPWideLanePrep, error) {
	if err := refuseClosedField("epochs", ".GapEpoch", epochs, func(epoch *PPPDualFrequencyEpoch) *ExactEpoch { return epoch.GapEpoch }); err != nil {
		return nil, err
	}
	values, err := nativePPPDualFrequencyEpochs(epochs)
	if err != nil {
		return nil, err
	}
	handle, err := native.PppPrepareWidelaneFixedEpochs(values, native.PppWideLanePrepOptions{MinEpochs: wideLane.MinEpochs, ToleranceCycles: wideLane.ToleranceCycles}, nativePPPPrepCycleSlipPolicy(policy), *nativeCycleSlipOptions(&cycleSlip))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPWideLanePrep{handle: handle}, nil
}

// Close releases the preparation and is safe to call repeatedly.
func (prepared *PPPWideLanePrep) Close() error {
	if prepared == nil || prepared.handle == nil {
		return nil
	}
	return publicError(prepared.handle.Close())
}

// Equal compares two preparations by their complete engine values.
func (prepared *PPPWideLanePrep) Equal(other *PPPWideLanePrep) (bool, error) {
	if prepared == nil || prepared.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := prepared.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Values returns a detached copy of the prepared epochs, maps and arcs.
func (prepared *PPPWideLanePrep) Values() (PPPWideLanePrepValues, error) {
	if prepared == nil || prepared.handle == nil {
		return PPPWideLanePrepValues{}, ErrClosed
	}
	value, err := prepared.handle.Values()
	if err != nil {
		return PPPWideLanePrepValues{}, publicError(err)
	}
	out := PPPWideLanePrepValues{
		Epochs: make([]PPPPreparedFloatEpoch, len(value.Epochs)), WavelengthsM: publicPPPMapEntries(value.WavelengthsM), OffsetsM: publicPPPMapEntries(value.OffsetsM),
		WideLaneCycles: make([]PPPWideLaneInteger, len(value.WideLaneCycles)), DroppedSatellites: append([]string{}, value.DroppedSatellites...), SplitArcs: make([]PPPSplitArc, len(value.SplitArcs)),
	}
	for index, epoch := range value.Epochs {
		row := PPPPreparedFloatEpoch{EpochIndex: epoch.EpochIndex, Observations: make([]PPPPreparedFloatObservation, len(epoch.Observations))}
		for position, observation := range epoch.Observations {
			row.Observations[position] = PPPPreparedFloatObservation{SatelliteID: observation.SatelliteID, AmbiguityID: observation.AmbiguityID, CodeM: observation.CodeM, PhaseM: observation.PhaseM}
		}
		out.Epochs[index] = row
	}
	for index, entry := range value.WideLaneCycles {
		out.WideLaneCycles[index] = PPPWideLaneInteger{ID: entry.ID, Cycles: entry.Cycles}
	}
	for index, arc := range value.SplitArcs {
		out.SplitArcs[index] = PPPSplitArc{SatelliteID: arc.SatelliteID, AmbiguityID: arc.AmbiguityID, StartEpochIndex: arc.StartEpochIndex, EndEpochIndex: arc.EndEpochIndex, EpochCount: arc.EpochCount}
	}
	return out, nil
}
