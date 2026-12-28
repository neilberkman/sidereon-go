package native

const (
	EphemerisSourceKindSP3Value                uint32 = 0
	EphemerisSourceKindBroadcastValue          uint32 = 1
	EphemerisSourceKindPreciseInterpolantValue uint32 = 2
	EphemerisSourceKindPreciseArtifactValue    uint32 = 3
	EphemerisSourceKindSBASCorrectedValue      uint32 = 4
	EphemerisSourceKindSSRCorrectedValue       uint32 = 5
)

const (
	RtkWideLaneFixedArcBranchStaticValue     uint32 = 0
	RtkWideLaneFixedArcBranchSequentialValue uint32 = 1
)

const (
	RtkWideLaneFixedArcMethodLambdaValue     uint32 = 0
	RtkWideLaneFixedArcMethodSequentialValue uint32 = 1
)

// EphemerisSourceRef describes a borrowed ephemeris source across all source
// handles supported by the C ABI.
type EphemerisSourceRef struct {
	Kind                     uint32
	SP3                      *SP3
	Broadcast                *BroadcastEphemeris
	PreciseInterpolant       *PreciseEphemerisInterpolant
	PreciseArtifact          *PreciseInterpolantArtifact
	SBASStore                *SBASCorrectionStore
	SBASGeoSat               string
	SBASMode                 uint32
	SSRStore                 *SSRCorrectionStore
	HasSSRStaleness          bool
	SSRStalenessS            float64
	SSRMissingAction         uint32
	SSRAllowRegionalProvider bool
	SSRRegionalProviderID    uint16
	SSRSizePolicy            uint32
	RINEXBroadcastContext    *BroadcastEphemeris
}

// EphemerisPositionOptionalClock carries satellite ECEF position in metres and
// optional clock offset in seconds.
type EphemerisPositionOptionalClock struct {
	HasState      bool
	PositionECEFM [3]float64
	HasClock      bool
	ClockS        float64
	Degraded      bool
}

// NativeSBASIGPV2 carries an SBAS ionospheric grid point together with its
// reference epoch in seconds since J2000.
type NativeSBASIGPV2 struct {
	Base     NativeSBASIGP
	T0J2000S float64
}

// SppInputsV3 carries the complete single-point positioning inputs including
// BeiDou Klobuchar, Galileo NeQuick-G, optional SBAS ionospheric grid, GLONASS
// FDMA channels, pseudorange code, robust controls, solve policy, and optional
// model overrides.
type SppInputsV3 struct {
	Base                  SppInputsV2
	PseudorangeCode       uint32
	GalileoNeQuickPresent bool
	GalileoNeQuickAI0     float64
	GalileoNeQuickAI1     float64
	GalileoNeQuickAI2     float64
	SBASIono              *SBASIonoGrid
	Models                *NativeSPPModelOptions
}

// GeometryQualityThresholds holds condition-number and GDOP cutoffs for
// geometry observability classification.
type GeometryQualityThresholds struct {
	CondCutoff float64
	GDOPCutoff float64
}

// RtkWideLaneFixedArcConfigInput configures the combined arc-level wide-lane
// fixed RTK pipeline for Static or Sequential branches.
type RtkWideLaneFixedArcConfigInput struct {
	WideLane         RtkWideLaneConfigInput
	IonosphereFree   RtkIonosphereFreeConfigInput
	SolveBranch      uint32
	StaticConfig     RtkStaticArcConfigInput
	SequentialConfig RtkArcConfigInput
}

// RtkWideLaneFixedArcMetadata summarizes the outcome of an arc-level wide-lane
// fixed RTK solve.
type RtkWideLaneFixedArcMetadata struct {
	IntegerMethod            uint32
	WideLaneFixed            bool
	WideLaneAmbiguityCount   int
	DroppedCycleSlipSatCount int
	SplitCycleSlipArcCount   int
}
