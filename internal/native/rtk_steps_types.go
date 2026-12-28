package native

// RtkReferenceChoice states which satellites are the references.
type RtkReferenceChoice struct {
	Mode      uint32
	Satellite string
	PerSystem []RtkArcReferenceEntry
}

// RtkReferenceEpoch holds the satellites that an epoch offers as reference.
type RtkReferenceEpoch struct {
	Satellites []string
	Positions  []RtkArcPositionEntry
}

// RtkObservationEpoch holds the observations of one epoch.
type RtkObservationEpoch struct{ Base, Rover []RtkArcObservationInput }

// RtkPreparedEpochs holds the epochs after a step of the preparation.
type RtkPreparedEpochs struct {
	Base, Rover       [][]RtkRinexArcObservation
	DroppedSatellites []string
	SplitArcs         []RtkArcSplitArc
}

// RtkDualReceiverObservation is the dual-frequency observation of one receiver.
type RtkDualReceiverObservation struct {
	SatelliteID string
	Observation RtkDualFrequencyObservationInput
}

// RtkDualObservationEpoch holds the dual-frequency observations of one epoch.
type RtkDualObservationEpoch struct {
	EpochSortKey string
	HasGapTimeS  bool
	GapTimeS     float64
	GapEpoch     *ExactEpoch
	Base, Rover  []RtkDualReceiverObservation
}

// RtkPreparedDualObservation is a dual-frequency observation after the preparation.
type RtkPreparedDualObservation struct {
	SatelliteID string
	Observation RtkRinexDualFrequencyObservation
}

// RtkPreparedDualEpochs holds the dual-frequency epochs after the preparation.
type RtkPreparedDualEpochs struct {
	Base, Rover       [][]RtkPreparedDualObservation
	DroppedSatellites []string
	SplitArcs         []RtkArcSplitArc
}

// RtkSatelliteElevation is the elevation of one satellite.
type RtkSatelliteElevation struct {
	SatelliteID string
	Elevation   float64
}

// RtkDoubleDifference is one double difference of code and phase.
type RtkDoubleDifference struct {
	SatelliteID, ReferenceSatelliteID, AmbiguityID string
	CodeM, PhaseM                                  float64
}

// RtkDoubleDifferenceSet holds the double differences of one epoch.
type RtkDoubleDifferenceSet struct {
	Rows              []RtkDoubleDifference
	References        []RtkArcReferenceEntry
	DroppedSatellites []string
}

// RtkFilterReference is the reference ambiguity of one constellation.
type RtkFilterReference struct {
	System      uint32
	AmbiguityID string
}

// RtkHeldAmbiguity is one integer ambiguity that a filter holds.
type RtkHeldAmbiguity struct {
	ID        string
	Cycles    int64
	HasValueM bool
	ValueM    float64
}

// RtkFilterState is the state of a baseline filter in full.
type RtkFilterState struct {
	Version              uint16
	References           []RtkFilterReference
	BaselineM            [3]float64
	Ambiguities          []RtkAmbiguity
	Information          []float64
	AmbiguityPriorSigmaM float64
	EpochCount           int
	Held                 []RtkHeldAmbiguity
}

// RtkFilterUpdateConfig is what an update reads beside the epoch.
type RtkFilterUpdateConfig struct {
	BaseECEFM   [3]float64
	Model       RtkMeasurementModel
	Wavelengths []RtkFloatMapEntry
	Offsets     []RtkFloatMapEntry
	Options     RtkArcUpdateOptions
}

// RtkResidual is one residual row of an RTK solve.
type RtkResidual struct {
	EpochIndex                                     int
	SatelliteID, ReferenceSatelliteID, AmbiguityID string
	CodeM, PhaseM, CodeSigmaM, PhaseSigmaM         float64
	CodeNormalized, PhaseNormalized                float64
}

// RtkIntegerSearch holds the numbers of an integer search.
type RtkIntegerSearch struct {
	Status              uint32
	HasRatio            bool
	Ratio               float64
	HasBestScore        bool
	BestScore           float64
	HasSecondBestScore  bool
	SecondBestScore     float64
	Candidates          int
	PartialEnabled      bool
	PartialFixed        bool
	HasSubsetsEvaluated bool
	SubsetsEvaluated    int
	FixedIDs, FreeIDs   []string
}

// RtkFilterUpdate is the result of one update of a baseline filter.
type RtkFilterUpdate struct {
	ReportedBaselineM      [3]float64
	HasReportedAmbiguities bool
	Ambiguities            []RtkAmbiguity
	IntegerRatio           float64
	IntegerFixed           bool
	Search                 *RtkIntegerSearch
	NewlyFixedIDs          []string
	FixedIDs               []string
	Residuals              []RtkResidual
	GeometryQuality        GeometryQuality
}

// RtkResidualOutlier is an observation that the check of the residuals took out.
type RtkResidualOutlier struct {
	EpochIndex                                     int
	SatelliteID, ReferenceSatelliteID, AmbiguityID string
	IsPhase                                        bool
	ResidualM, SigmaM                              float64
	NormalizedResidual, ThresholdSigma             float64
}

// RtkResidualValidation tells what the check of the residuals did.
type RtkResidualValidation struct {
	Checked            bool
	ThresholdSigma     float64
	MaxExclusions      int
	Exclusions         []RtkResidualOutlier
	ExcludedSatellites []string
}
