package native

const (
	SatelliteEventKindManeuverValue  uint32 = 0
	SatelliteEventKindClockJumpValue uint32 = 1
	SatelliteEventKindOutageValue    uint32 = 2
)

const (
	EventEvidenceKindSP3ManeuverFlagValue     uint32 = 0
	EventEvidenceKindSP3ClockEventFlagValue   uint32 = 1
	EventEvidenceKindProductDisagreementValue uint32 = 2
	EventEvidenceKindHoldOutResidualValue     uint32 = 3
	EventEvidenceKindArcFitResidualValue      uint32 = 4
	EventEvidenceKindBroadcastHealthValue     uint32 = 5
	EventEvidenceKindBroadcastUploadValue     uint32 = 6
	EventEvidenceKindBroadcastOrbitStepValue  uint32 = 7
	EventEvidenceKindBroadcastClockStepValue  uint32 = 8
	EventEvidenceKindClockSeriesStepValue     uint32 = 9
)

const (
	EventSizeKindNoneValue               uint32 = 0
	EventSizeKindPositionMValue          uint32 = 1
	EventSizeKindAlongTrackDeltaVMSValue uint32 = 2
	EventSizeKindClockSValue             uint32 = 3
)

const (
	UntestedReasonTooFewSamplesValue          uint32 = 0
	UntestedReasonGapTooLongValue             uint32 = 1
	UntestedReasonFitFailedValue              uint32 = 2
	UntestedReasonClockGapValue               uint32 = 3
	UntestedReasonBroadcastExtrapolationValue uint32 = 4
	UntestedReasonIsolatedDataSetValue        uint32 = 5
	UntestedReasonRunEndValue                 uint32 = 6
	UntestedReasonToleranceAboveMaximumValue  uint32 = 7
	UntestedReasonNoOrbitLimitsValue          uint32 = 8
)

const (
	FitTargetOrbitValue         uint32 = 0
	FitTargetClockValue         uint32 = 1
	FitTargetOrbitAndClockValue uint32 = 2
)

const (
	SatelliteSelectionKindAllValue        uint32 = 0
	SatelliteSelectionKindSystemValue     uint32 = 1
	SatelliteSelectionKindSatellitesValue uint32 = 2
)

// SatelliteSelection chooses which satellites an event detector examines.
type SatelliteSelection struct {
	Kind       uint32
	System     uint32
	Satellites []string
}

// ClockSample represents one epoch and clock offset in a clock series.
type ClockSample struct {
	EpochJ2000S float64
	ClockS      float64
}

// GapFitOptions configures arc-fit testing across SP3 position gaps.
type GapFitOptions struct {
	SideS          float64
	MinSideSamples int
	MaxGapS        float64
	BoundM         float64
	UseCustomFit   bool
	Fit            OrbitFitOptionsV2
	Environment    PropagationEnvironment
	PermissiveUT1  bool
}

// SP3OrbitEventOptions configures SP3 orbit event detection.
type SP3OrbitEventOptions struct {
	Satellites                   SatelliteSelection
	HasProductDisagreementBoundM bool
	ProductDisagreementBoundM    float64
	HoldOutKind                  uint8
	HoldOutToleranceM            float64
	OrbitTolerance               *Sp3OrbitResidualTolerance
	EnableGapFit                 bool
	GapFit                       GapFitOptions
}

// ClockJumpOptions configures clock jump detection over SP3 products or sample series.
type ClockJumpOptions struct {
	Satellites      SatelliteSelection
	ThresholdSigmas float64
	MinStepS        float64
	MinDifferences  int
	GapFactor       float64
}

// BroadcastEventOptions configures broadcast navigation event detection and seeding.
type BroadcastEventOptions struct {
	Satellites        SatelliteSelection
	OrbitStepBoundM   float64
	ClockStepBoundS   float64
	MaxExtrapolationS float64
}

// EventSize holds the strongest measured magnitude of a satellite event.
type EventSize struct {
	Kind  uint32
	Value float64
}

// EventEvidence holds one piece of evidence supporting a satellite event.
type EventEvidence struct {
	Kind               uint32
	Records            int
	Samples            int
	Health             uint32
	SeparationM        float64
	BoundM             float64
	ResidualM          float64
	ToleranceM         float64
	RMS3DM             float64
	ToeOffsetS         float64
	SemiMajorAxisStepM float64
	AlongTrackDeltaVMS float64
	StepS              float64
	BoundS             float64
	NoiseS             float64
	ThresholdSigmas    float64
}

// SatelliteEventSummary holds summary fields of one satellite event.
type SatelliteEventSummary struct {
	Satellite     string
	Kind          uint32
	StartJ2000S   float64
	HasEndJ2000S  bool
	EndJ2000S     float64
	Size          EventSize
	EvidenceCount int
}

// UntestedInterval holds one span of a series that a detector could not examine.
type UntestedInterval struct {
	StartJ2000S float64
	EndJ2000S   float64
	Reason      uint32
}

// EventFreeArc holds one maximal event-free span for a satellite.
type EventFreeArc struct {
	Satellite   string
	StartJ2000S float64
	EndJ2000S   float64
	DurationS   float64
}

// SatelliteTimelineSummary holds summary metadata of one satellite's timeline.
type SatelliteTimelineSummary struct {
	Satellite     string
	FirstJ2000S   float64
	LastJ2000S    float64
	EventCount    int
	UntestedCount int
}

// PostEventSeed holds a post-event satellite state seeded from broadcast navigation.
type PostEventSeed struct {
	Satellite          string
	EpochJ2000S        float64
	PositionECEFM      [3]float64
	VelocityECEFMS     [3]float64
	ClockS             float64
	ClockDriftSS       float64
	ToeJ2000S          float64
	TransmittedJ2000S  float64
	PostEventJ2000S    float64
	HasIssueOfData     bool
	IssueOfDataIssue   uint32
	IssueOfDataMessage uint32
	HasSVAccuracyM     bool
	SVAccuracyM        float64
	BroadcastHistoryS  float64
}
