package sidereon

import (
	"errors"
	"slices"

	"sidereon.dev/go/v4/internal/native"
)

// The steps that prepare the observations of a baseline, each on its own.
// SolveRTKArc does them together.

// RTKReferenceChoice states which satellites are the references. The zero value
// lets the engine choose. ReferenceSatellite applies only with
// RTKArcReferenceSatellite and ReferencePerSystem only with
// RTKArcReferencePerSystem; otherwise they are refused.
type RTKReferenceChoice struct {
	ReferenceMode RTKArcReferenceMode
	// ReferenceSatellite is the one reference satellite.
	ReferenceSatellite string
	// ReferencePerSystem names a reference satellite for each constellation.
	ReferencePerSystem []RTKArcReferenceEntry
}

// RTKReferenceEpoch holds the satellites that one epoch offers as reference.
type RTKReferenceEpoch struct {
	// SatelliteIDs are the satellites that base and rover share.
	SatelliteIDs []string
	// SatellitePositions are their Earth-fixed positions.
	SatellitePositions []RTKArcPositionEntry
}

// RTKObservationEpoch holds the observations of one epoch at the base and at the
// rover.
type RTKObservationEpoch struct{ Base, Rover []RTKArcObservation }

// RTKPreparedEpochs holds the epochs after a step of the preparation.
type RTKPreparedEpochs struct {
	Epochs []RTKObservationEpoch
	// DroppedSatellites are the satellites that the step took out.
	DroppedSatellites []string
	// SplitArcs are the parts into which cycle slips cut the arcs.
	SplitArcs []RTKArcSplitArc
}

// RTKDualReceiverObservation is the dual-frequency observation of one satellite
// at one receiver.
type RTKDualReceiverObservation struct {
	SatelliteID string
	Observation RTKDualFrequencyObservation
}

// RTKDualObservationEpoch holds the dual-frequency observations of one epoch at
// the base and at the rover.
type RTKDualObservationEpoch struct {
	// EpochSortKey is a text that orders the epochs.
	EpochSortKey string
	// HasGapTimeS reports that GapTimeS is stated, also when it is zero.
	HasGapTimeS bool
	// GapTimeS is a time in seconds on any one scale, from which the length of a
	// gap follows.
	GapTimeS float64
	// GapEpoch optionally gives the exact instant for the length of a gap.
	GapEpoch    *ExactEpoch
	Base, Rover []RTKDualReceiverObservation
}

// RTKPreparedDualEpochs holds the dual-frequency epochs after the search for
// cycle slips. The epochs have only their observations.
type RTKPreparedDualEpochs struct {
	Epochs []RTKDualObservationEpoch
	// DroppedSatellites are the satellites that the step took out.
	DroppedSatellites []string
	// SplitArcs are the parts into which cycle slips cut the arcs.
	SplitArcs []RTKArcSplitArc
}

// RTKElevationMaskResult tells which satellites stand above an elevation mask.
type RTKElevationMaskResult struct {
	// KeptSatellites are the satellites above the mask, for each epoch.
	KeptSatellites [][]string
	// MaskedSatellites are the satellites below the mask in any epoch.
	MaskedSatellites []string
}

// RTKSatelliteElevation is the elevation of one satellite, in any unit that all
// entries of a list share.
type RTKSatelliteElevation struct {
	SatelliteID string
	Elevation   float64
}

// RTKDoubleDifference is one double difference of code and phase.
type RTKDoubleDifference struct {
	SatelliteID, ReferenceSatelliteID string
	// AmbiguityID is the ambiguity of the double difference.
	AmbiguityID string
	// CodeM and PhaseM are in metres.
	CodeM, PhaseM float64
}

// RTKDoubleDifferenceSet holds the double differences of one epoch.
type RTKDoubleDifferenceSet struct {
	Rows []RTKDoubleDifference
	// References are the reference satellites of the constellations.
	References []RTKArcReferenceEntry
	// DroppedSatellites are the satellites that only one receiver observed.
	DroppedSatellites []string
}

func nativeRTKReferenceChoice(value RTKReferenceChoice) (native.RtkReferenceChoice, error) {
	if err := checkModes(anyUse, value); err != nil {
		return native.RtkReferenceChoice{}, err
	}
	return native.RtkReferenceChoice{Mode: uint32(value.ReferenceMode), Satellite: value.ReferenceSatellite, PerSystem: nativeRTKArcReferences(value.ReferencePerSystem)}, nil
}

func publicRTKReferenceEntries(values []native.RtkArcReferenceEntry) []RTKArcReferenceEntry {
	result := make([]RTKArcReferenceEntry, len(values))
	for i, value := range values {
		result[i] = RTKArcReferenceEntry{System: GNSSSystem(value.System), SatelliteID: value.SatelliteID}
	}
	return result
}

func publicRTKSplitArcs(values []native.RtkArcSplitArc) []RTKArcSplitArc {
	result := make([]RTKArcSplitArc, len(values))
	for i, row := range values {
		result[i] = RTKArcSplitArc{Receiver: RTKCycleSlipReceiver(row.Receiver), SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, StartEpochIndex: row.StartEpochIndex, EndEpochIndex: row.EndEpochIndex, EpochCount: row.EpochCount}
	}
	return result
}

func publicRTKAmbiguities(values []native.RtkAmbiguity) []RTKAmbiguity {
	result := make([]RTKAmbiguity, len(values))
	for i, row := range values {
		result[i] = RTKAmbiguity(row)
	}
	return result
}

// ApplyRTKElevationMask tells for every epoch which satellites stand above an
// elevation mask at the base. Each epoch is a list of Earth-fixed satellite
// positions.
func ApplyRTKElevationMask(baseECEFM [3]float64, epochs [][]RTKArcPositionEntry, maskDeg float64) (RTKElevationMaskResult, error) {
	positions := make([][]native.RtkArcPositionEntry, len(epochs))
	for i, epoch := range epochs {
		positions[i] = nativeRTKArcPositions(epoch)
	}
	kept, masked, err := native.RtkApplyElevationMask(baseECEFM, positions, maskDeg)
	return RTKElevationMaskResult{KeptSatellites: kept, MaskedSatellites: masked}, publicError(err)
}

// RTKReferenceSatellites returns the reference satellite of every constellation
// of a baseline. By default it is the satellite with the highest average
// elevation at the base among those that all epochs share; the other modes check
// the stated satellites. The result is a list for ReferencePerSystem.
func RTKReferenceSatellites(baseECEFM [3]float64, epochs []RTKReferenceEpoch, reference RTKReferenceChoice) ([]RTKArcReferenceEntry, error) {
	choice, err := nativeRTKReferenceChoice(reference)
	if err != nil {
		return nil, err
	}
	rows := make([]native.RtkReferenceEpoch, len(epochs))
	for i, epoch := range epochs {
		rows[i] = native.RtkReferenceEpoch{Satellites: epoch.SatelliteIDs, Positions: nativeRTKArcPositions(epoch.SatellitePositions)}
	}
	found, err := native.RtkBaselineReferenceSatellites(baseECEFM, rows, choice)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKReferenceEntries(found), nil
}

func nativeRTKObservationEpochs(epochs []RTKObservationEpoch) []native.RtkObservationEpoch {
	result := make([]native.RtkObservationEpoch, len(epochs))
	for i, epoch := range epochs {
		result[i] = native.RtkObservationEpoch{Base: nativeRTKArcObservations(epoch.Base), Rover: nativeRTKArcObservations(epoch.Rover)}
	}
	return result
}

func publicRTKArcObservations(values []native.RtkRinexArcObservation) []RTKArcObservation {
	result := make([]RTKArcObservation, len(values))
	for i, row := range values {
		result[i] = RTKArcObservation(row)
	}
	return result
}

func publicRTKPreparedEpochs(value native.RtkPreparedEpochs, err error) (RTKPreparedEpochs, error) {
	if err != nil {
		return RTKPreparedEpochs{}, publicError(err)
	}
	result := RTKPreparedEpochs{Epochs: make([]RTKObservationEpoch, len(value.Base)), DroppedSatellites: value.DroppedSatellites, SplitArcs: publicRTKSplitArcs(value.SplitArcs)}
	for i := range result.Epochs {
		result.Epochs[i] = RTKObservationEpoch{Base: publicRTKArcObservations(value.Base[i]), Rover: publicRTKArcObservations(value.Rover[i])}
	}
	return result, nil
}

// SmoothRTKCode smooths the code of base and rover with the phase, each receiver
// and each ambiguity on its own, over at most hatchWindowCap epochs. The
// smoothing starts anew where bit 0 of a loss-of-lock indicator is set.
func SmoothRTKCode(epochs []RTKObservationEpoch, hatchWindowCap int) (RTKPreparedEpochs, error) {
	return publicRTKPreparedEpochs(native.RtkSmoothBaselineCode(nativeRTKObservationEpochs(epochs), hatchWindowCap))
}

// PrepareRTKCycleSlips handles the cycle slips that the loss-of-lock indicators
// of base and rover tell. The policy refuses a slip, drops the satellite, or
// gives the observations after the slip a new ambiguity.
func PrepareRTKCycleSlips(epochs []RTKObservationEpoch, policy RTKCycleSlipPolicy) (RTKPreparedEpochs, error) {
	return publicRTKPreparedEpochs(native.RtkPrepareCycleSlips(nativeRTKObservationEpochs(epochs), nativeRTKCycleSlipPolicy(policy)))
}

func nativeRTKDualReceiver(values []RTKDualReceiverObservation) []native.RtkDualReceiverObservation {
	result := make([]native.RtkDualReceiverObservation, len(values))
	for i, value := range values {
		result[i] = native.RtkDualReceiverObservation{SatelliteID: value.SatelliteID, Observation: nativeRTKDualObservation(value.Observation)}
	}
	return result
}

func publicRTKDualReceiver(values []native.RtkPreparedDualObservation) []RTKDualReceiverObservation {
	result := make([]RTKDualReceiverObservation, len(values))
	for i, value := range values {
		result[i] = RTKDualReceiverObservation{SatelliteID: value.SatelliteID, Observation: RTKDualFrequencyObservation(value.Observation)}
	}
	return result
}

// PrepareDualRTKCycleSlips handles the cycle slips of dual-frequency
// observations of base and rover: those the loss-of-lock indicators tell and
// those found in the geometry-free and the Melbourne-Wubbena combination and in
// gaps. The epochs are put in the order of their EpochSortKey to find them. A
// zero threshold in options has the engine's default.
func PrepareDualRTKCycleSlips(epochs []RTKDualObservationEpoch, policy RTKCycleSlipPolicy, options CycleSlipOptions) (RTKPreparedDualEpochs, error) {
	if err := refuseClosedField("epochs", ".GapEpoch", epochs, func(epoch *RTKDualObservationEpoch) *ExactEpoch { return epoch.GapEpoch }); err != nil {
		return RTKPreparedDualEpochs{}, err
	}
	rows := make([]native.RtkDualObservationEpoch, len(epochs))
	for i, epoch := range epochs {
		epoch = stated(epoch)
		rows[i] = native.RtkDualObservationEpoch{
			EpochSortKey: epoch.EpochSortKey, HasGapTimeS: epoch.HasGapTimeS, GapTimeS: epoch.GapTimeS, GapEpoch: nativeExactEpoch(epoch.GapEpoch),
			Base: nativeRTKDualReceiver(epoch.Base), Rover: nativeRTKDualReceiver(epoch.Rover),
		}
	}
	value, err := native.RtkPrepareDualCycleSlips(rows, nativeRTKCycleSlipPolicy(policy), *nativeCycleSlipOptions(&options))
	if err != nil {
		return RTKPreparedDualEpochs{}, publicError(err)
	}
	result := RTKPreparedDualEpochs{Epochs: make([]RTKDualObservationEpoch, len(value.Base)), DroppedSatellites: value.DroppedSatellites, SplitArcs: publicRTKSplitArcs(value.SplitArcs)}
	for i := range result.Epochs {
		result.Epochs[i] = RTKDualObservationEpoch{Base: publicRTKDualReceiver(value.Base[i]), Rover: publicRTKDualReceiver(value.Rover[i])}
	}
	return result, nil
}

// RTKDoubleDifferences forms the double differences of one epoch. The
// loss-of-lock indicators are not read. Unless reference states the satellites,
// the common satellite with the highest elevation of a constellation is its
// reference, and without elevations the one with the lowest satellite id.
func RTKDoubleDifferences(epoch RTKObservationEpoch, reference RTKReferenceChoice, elevations []RTKSatelliteElevation) (RTKDoubleDifferenceSet, error) {
	if err := refuseEmpty("elevations", elevations); err != nil {
		return RTKDoubleDifferenceSet{}, err
	}
	choice, err := nativeRTKReferenceChoice(reference)
	if err != nil {
		return RTKDoubleDifferenceSet{}, err
	}
	heights := make([]native.RtkSatelliteElevation, len(elevations))
	for i, value := range elevations {
		heights[i] = native.RtkSatelliteElevation(value)
	}
	value, err := native.RtkDoubleDifferences(nativeRTKObservationEpochs([]RTKObservationEpoch{epoch})[0], choice, heights)
	if err != nil {
		return RTKDoubleDifferenceSet{}, publicError(err)
	}
	result := RTKDoubleDifferenceSet{Rows: make([]RTKDoubleDifference, len(value.Rows)), References: publicRTKReferenceEntries(value.References), DroppedSatellites: value.DroppedSatellites}
	for i, row := range value.Rows {
		result.Rows[i] = RTKDoubleDifference(row)
	}
	return result, nil
}

// RTKResidual is one residual row of an RTK solve.
type RTKResidual struct {
	EpochIndex                        int
	SatelliteID, ReferenceSatelliteID string
	// AmbiguityID is the ambiguity of the double difference.
	AmbiguityID string
	// CodeM and PhaseM are the residuals in metres, CodeSigmaM and PhaseSigmaM
	// their standard deviations.
	CodeM, PhaseM, CodeSigmaM, PhaseSigmaM float64
	// CodeNormalized and PhaseNormalized are the residuals over their standard
	// deviations.
	CodeNormalized, PhaseNormalized float64
}

func publicRTKResiduals(values []native.RtkResidual, err error) ([]RTKResidual, error) {
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKResidual, len(values))
	for i, row := range values {
		result[i] = RTKResidual(row)
	}
	return result, nil
}

var errBaselineCovariance = errors.New("sidereon: the native covariance of a baseline does not have nine values")

func publicRTKBaselineCovariance(values []float64, err error) (result [3][3]float64, _ error) {
	if err != nil {
		return result, publicError(err)
	}
	if len(values) != 9 {
		return result, errBaselineCovariance
	}
	return matrixOf9([9]float64(values)), nil
}

// Residuals returns the residual rows of the solution.
func (s *RTKFloatSolution) Residuals() ([]RTKResidual, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return publicRTKResiduals(s.handle.Residuals())
}

// BaselineCovariance returns the covariance of the Earth-fixed baseline in
// square metres.
func (s *RTKFloatSolution) BaselineCovariance() ([3][3]float64, error) {
	if s == nil || s.handle == nil {
		return [3][3]float64{}, ErrClosed
	}
	return publicRTKBaselineCovariance(s.handle.BaselineCovariance())
}

// AmbiguityCovariance returns the covariance of the ambiguities row by row in
// square metres, in the order of Ambiguities. AmbiguityCovarianceInverse returns
// its inverse, as the integer search reads it.
func (s *RTKFloatSolution) AmbiguityCovariance() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.AmbiguityCovariance(false)
	return value, publicError(err)
}

// AmbiguityCovarianceInverse returns the inverse of AmbiguityCovariance row by
// row.
func (s *RTKFloatSolution) AmbiguityCovarianceInverse() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.AmbiguityCovariance(true)
	return value, publicError(err)
}

// RTKResidualOutlier is one observation that the check of the residuals took out
// of a fixed solve.
type RTKResidualOutlier struct {
	EpochIndex                        int
	SatelliteID, ReferenceSatelliteID string
	// AmbiguityID is the ambiguity of the double difference.
	AmbiguityID string
	// IsPhase reports that the phase stood out; false stands for the code.
	IsPhase bool
	// ResidualM is the residual and SigmaM its standard deviation, in metres.
	ResidualM, SigmaM float64
	// NormalizedResidual is the residual over its standard deviation and
	// ThresholdSigma the limit it exceeded.
	NormalizedResidual, ThresholdSigma float64
}

// RTKResidualValidation tells what the check of the residuals of a fixed solve
// did.
type RTKResidualValidation struct {
	// Checked reports that the check was asked for. Without it the other fields
	// are empty.
	Checked bool
	// ThresholdSigma is the limit in standard deviations.
	ThresholdSigma float64
	// MaxExclusions is the most satellites the check may take out.
	MaxExclusions int
	// Exclusions are the observations that it took out.
	Exclusions []RTKResidualOutlier
	// ExcludedSatellites are the satellites that it took out.
	ExcludedSatellites []string
}

// FloatSolution returns the float solution that the fixed one started from. It
// has its own Close.
func (s *RTKFixedSolution) FloatSolution() (*RTKFloatSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	handle, err := s.handle.FloatSolution()
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKFloatSolution{handle: handle}, nil
}

// Residuals returns the residual rows of the fixed solution.
func (s *RTKFixedSolution) Residuals() ([]RTKResidual, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return publicRTKResiduals(s.handle.Residuals())
}

// BaselineCovariance returns the covariance of the fixed Earth-fixed baseline in
// square metres.
func (s *RTKFixedSolution) BaselineCovariance() ([3][3]float64, error) {
	if s == nil || s.handle == nil {
		return [3][3]float64{}, ErrClosed
	}
	return publicRTKBaselineCovariance(s.handle.BaselineCovariance())
}

// Validation tells what the check of the residuals did.
func (s *RTKFixedSolution) Validation() (RTKResidualValidation, error) {
	if s == nil || s.handle == nil {
		return RTKResidualValidation{}, ErrClosed
	}
	value, err := s.handle.Validation()
	if err != nil {
		return RTKResidualValidation{}, publicError(err)
	}
	result := RTKResidualValidation{Checked: value.Checked, ThresholdSigma: value.ThresholdSigma, MaxExclusions: value.MaxExclusions, ExcludedSatellites: value.ExcludedSatellites, Exclusions: make([]RTKResidualOutlier, len(value.Exclusions))}
	for i, row := range value.Exclusions {
		result.Exclusions[i] = RTKResidualOutlier(row)
	}
	return result, nil
}

// AmbiguitySatellites returns the satellite of every ambiguity of the solution.
func (s *RTKFixedSolution) AmbiguitySatellites() ([]RTKAmbiguitySatellite, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	value, err := s.handle.AmbiguitySatellites()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]RTKAmbiguitySatellite, len(value))
	for i, row := range value {
		result[i] = RTKAmbiguitySatellite(row)
	}
	return result, nil
}

// RTKFilterReference names the reference ambiguity of one constellation in a
// baseline filter.
type RTKFilterReference struct {
	System GNSSSystem
	// AmbiguityID is the single-difference ambiguity of the reference satellite.
	AmbiguityID string
}

// RTKHeldAmbiguity is one integer ambiguity that a filter holds.
type RTKHeldAmbiguity struct {
	// ID is the ambiguity of the double difference.
	ID     string
	Cycles int64
	// HasValueM reports whether ValueM carries the held value.
	HasValueM bool
	// ValueM is the held value in metres.
	ValueM float64
}

// RTKFilterState is the state of a baseline filter in full.
// NewRTKFilterFromState goes on from it.
type RTKFilterState struct {
	// Version is the version of the layout of the state, as RTKFilter.State gives it. An
	// update refuses a state of another version, and zero.
	Version    uint16
	References []RTKFilterReference
	// BaselineM is rover minus base in Earth-fixed metres, with the ambiguities
	// not fixed.
	BaselineM [3]float64
	// Ambiguities are the single-difference ambiguities.
	Ambiguities []RTKAmbiguity
	// Information is the inverse of the covariance row by row: first the three
	// components of the baseline, then the ambiguities.
	Information []float64
	// AmbiguityPriorSigmaM is the prior standard deviation of a new ambiguity in
	// metres.
	AmbiguityPriorSigmaM float64
	// EpochCount is the number of epochs the filter has taken.
	EpochCount int
	// Held are the integer ambiguities that the filter holds.
	Held []RTKHeldAmbiguity
}

// RTKFilterUpdateConfig is what an update of a baseline filter reads beside the
// epoch.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type RTKFilterUpdateConfig struct {
	// BaseECEFM is the position of the base in Earth-fixed metres.
	BaseECEFM [3]float64
	Model     RTKMeasurementModel
	// Wavelengths and Offsets are in metres, by single-difference ambiguity.
	Wavelengths, Offsets []RTKFloatMapEntry
	Options              RTKArcUpdateOptions
}

// DefaultRTKFilterUpdateConfig returns the engine's defaults for an update. The
// position of the base and the wavelengths stay to be stated.
func DefaultRTKFilterUpdateConfig() (RTKFilterUpdateConfig, error) {
	value, err := native.RtkFilterUpdateConfigInit()
	return RTKFilterUpdateConfig{
		BaseECEFM: value.BaseECEFM, Options: publicRTKUpdateOptions(value.Options),
		Model: RTKMeasurementModel{CodeSigmaM: value.Model.CodeSigmaM, PhaseSigmaM: value.Model.PhaseSigmaM, HasSagnac: true, Sagnac: value.Model.Sagnac, Stochastic: value.Model.Stochastic, ElevationWeighting: value.Model.ElevationWeighting},
	}, publicError(err)
}

func nativeRTKFilterUpdateConfig(value RTKFilterUpdateConfig) native.RtkFilterUpdateConfig {
	value = rtkFilterUpdateConfigDefaults.complete(value)
	return native.RtkFilterUpdateConfig{
		BaseECEFM: value.BaseECEFM, Wavelengths: nativeRTKFloatMapEntries(value.Wavelengths), Offsets: nativeRTKFloatMapEntries(value.Offsets), Options: nativeRTKUpdateOptions(value.Options),
		Model: native.RtkMeasurementModel{CodeSigmaM: value.Model.CodeSigmaM, PhaseSigmaM: value.Model.PhaseSigmaM, Sagnac: value.Model.Sagnac, Stochastic: value.Model.Stochastic, ElevationWeighting: value.Model.ElevationWeighting},
	}
}

// RTKIntegerSearch holds the numbers of an integer search.
type RTKIntegerSearch struct {
	Status RTKIntegerStatus
	// HasRatio reports whether Ratio, the second-best score over the best one, is
	// valid.
	HasRatio           bool
	Ratio              float64
	HasBestScore       bool
	BestScore          float64
	HasSecondBestScore bool
	SecondBestScore    float64
	Candidates         int
	// PartialEnabled reports that the search may fix a part of the ambiguities,
	// PartialFixed that it did.
	PartialEnabled, PartialFixed bool
	// HasSubsetsEvaluated reports whether SubsetsEvaluated is valid.
	HasSubsetsEvaluated bool
	// SubsetsEvaluated is the number of subsets that the search for a part tried.
	SubsetsEvaluated int
	// FixedIDs are the ambiguities that the search fixed and FreeIDs those that
	// it left. Both are empty unless PartialEnabled is set.
	FixedIDs, FreeIDs []string
}

// RTKFilterUpdate is the result of one update of a baseline filter.
type RTKFilterUpdate struct {
	// ReportedBaselineM is in Earth-fixed metres. After an accepted integer search
	// it is the baseline with those integers held; the state of the filter keeps
	// the other one.
	ReportedBaselineM [3]float64
	// HasReportedAmbiguities reports whether the ambiguities were estimated again
	// with the integers held.
	HasReportedAmbiguities bool
	// Ambiguities are the ambiguities of the update.
	Ambiguities []RTKAmbiguity
	// IntegerRatio is the ratio of the integer search, zero without a search.
	IntegerRatio float64
	// IntegerFixed reports whether the filter holds any integer after the update.
	IntegerFixed bool
	// Search holds the numbers of the integer search, nil without one.
	Search *RTKIntegerSearch
	// NewlyFixedIDs are the ambiguities fixed in this epoch and FixedIDs those
	// held after it.
	NewlyFixedIDs, FixedIDs []string
	// Residuals are given where Options.ReportResiduals asks for them.
	Residuals       []RTKResidual
	GeometryQuality SPPGeometryQuality
}

// RTKFilter is a baseline filter that takes one epoch at a time. It must not be
// copied after first use; Close releases it.
type RTKFilter struct {
	_      noCopy
	handle *native.RtkFilter
}

// NewRTKFilter returns a baseline filter before its first epoch. references
// names the reference ambiguity of every constellation that the epochs hold.
// baselineM is the first baseline in Earth-fixed metres; the two standard
// deviations are those of the baseline and of a new ambiguity in metres.
func NewRTKFilter(references []RTKFilterReference, baselineM [3]float64, baselinePriorSigmaM, ambiguityPriorSigmaM float64) (*RTKFilter, error) {
	handle, err := native.NewRtkFilter(nativeRTKFilterReferences(references), baselineM, baselinePriorSigmaM, ambiguityPriorSigmaM)
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKFilter{handle: handle}, nil
}

func nativeRTKFilterReferences(values []RTKFilterReference) []native.RtkFilterReference {
	result := make([]native.RtkFilterReference, len(values))
	for i, value := range values {
		result[i] = native.RtkFilterReference{System: uint32(value.System), AmbiguityID: value.AmbiguityID}
	}
	return result
}

// NewRTKFilterFromState returns a baseline filter that goes on from a state, for
// example one that State returned earlier. The next update checks the state.
func NewRTKFilterFromState(state RTKFilterState) (*RTKFilter, error) {
	value := native.RtkFilterState{
		Version:    state.Version,
		References: nativeRTKFilterReferences(state.References), BaselineM: state.BaselineM, Information: state.Information,
		Ambiguities: make([]native.RtkAmbiguity, len(state.Ambiguities)), AmbiguityPriorSigmaM: state.AmbiguityPriorSigmaM, EpochCount: state.EpochCount,
		Held: make([]native.RtkHeldAmbiguity, len(state.Held)),
	}
	for i, row := range state.Ambiguities {
		value.Ambiguities[i] = native.RtkAmbiguity(row)
	}
	for i, row := range state.Held {
		value.Held[i] = native.RtkHeldAmbiguity(stated(row))
	}
	handle, err := native.NewRtkFilterFromState(value)
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKFilter{handle: handle}, nil
}

// Close releases the filter; repeated calls are safe.
func (f *RTKFilter) Close() error {
	if f == nil || f.handle == nil {
		return nil
	}
	return publicError(f.handle.Close())
}

// State returns a copy of the state of the filter.
func (f *RTKFilter) State() (RTKFilterState, error) {
	if f == nil || f.handle == nil {
		return RTKFilterState{}, ErrClosed
	}
	value, err := f.handle.State()
	if err != nil {
		return RTKFilterState{}, publicError(err)
	}
	state := RTKFilterState{
		Version:    value.Version,
		References: make([]RTKFilterReference, len(value.References)), BaselineM: value.BaselineM, Ambiguities: publicRTKAmbiguities(value.Ambiguities),
		Information: value.Information, AmbiguityPriorSigmaM: value.AmbiguityPriorSigmaM, EpochCount: value.EpochCount, Held: make([]RTKHeldAmbiguity, len(value.Held)),
	}
	for i, row := range value.References {
		state.References[i] = RTKFilterReference{System: GNSSSystem(row.System), AmbiguityID: row.AmbiguityID}
	}
	for i, row := range value.Held {
		state.Held[i] = RTKHeldAmbiguity(row)
	}
	return state, nil
}

// Update takes one epoch into the filter. After an error the filter has its
// former state.
func (f *RTKFilter) Update(epoch RTKEpoch, config RTKFilterUpdateConfig) (RTKFilterUpdate, error) {
	if f == nil || f.handle == nil {
		return RTKFilterUpdate{}, ErrClosed
	}
	value, err := f.handle.Update(nativeRTKEpochs([]RTKEpoch{epoch})[0], nativeRTKFilterUpdateConfig(config))
	if err != nil {
		return RTKFilterUpdate{}, publicError(err)
	}
	residuals, err := publicRTKResiduals(value.Residuals, nil)
	result := RTKFilterUpdate{
		ReportedBaselineM: value.ReportedBaselineM, HasReportedAmbiguities: value.HasReportedAmbiguities, Ambiguities: publicRTKAmbiguities(value.Ambiguities),
		IntegerRatio: value.IntegerRatio, IntegerFixed: value.IntegerFixed, NewlyFixedIDs: value.NewlyFixedIDs, FixedIDs: value.FixedIDs,
		Residuals: residuals, GeometryQuality: publicRTKGeometry(value.GeometryQuality),
	}
	if search := value.Search; search != nil {
		result.Search = &RTKIntegerSearch{
			Status: RTKIntegerStatus(search.Status), HasRatio: search.HasRatio, Ratio: search.Ratio, HasBestScore: search.HasBestScore, BestScore: search.BestScore,
			HasSecondBestScore: search.HasSecondBestScore, SecondBestScore: search.SecondBestScore, Candidates: search.Candidates,
			PartialEnabled: search.PartialEnabled, PartialFixed: search.PartialFixed, HasSubsetsEvaluated: search.HasSubsetsEvaluated, SubsetsEvaluated: search.SubsetsEvaluated,
			FixedIDs: slices.Clone(search.FixedIDs), FreeIDs: slices.Clone(search.FreeIDs),
		}
	}
	return result, err
}
