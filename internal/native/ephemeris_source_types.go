package native

const (
	EphemerisSourceKindSP3Value                uint32 = 0
	EphemerisSourceKindBroadcastValue          uint32 = 1
	EphemerisSourceKindPreciseInterpolantValue uint32 = 2
	EphemerisSourceKindPreciseArtifactValue    uint32 = 3
	EphemerisSourceKindSBASCorrectedValue      uint32 = 4
	EphemerisSourceKindSSRCorrectedValue       uint32 = 5
	EphemerisSourceKindFunctionsValue          uint32 = 6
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
	Functions                *EphemerisFunctions
	Ionosphere               *BroadcastIonosphere
	SSROptions               *SSRSourceOptions
}

// EphemerisFunctions is a source whose states a Go function gives.
type EphemerisFunctions struct {
	State                   func(satellite string, tJ2000S, remainderS float64) (EphemerisFunctionState, error)
	ClockIncludesRelativity bool
	HasTimeScale            bool
	TimeScale               uint32
}

// EphemerisFunctionState is the state that such a function gives.
type EphemerisFunctionState struct {
	HasState           bool
	PositionECEFM      [3]float64
	HasClock           bool
	ClockS             float64
	HasVelocity        bool
	VelocityECEFMS     [3]float64
	HasGroupDelay      bool
	GroupDelayS        float64
	HasClockRelativity bool
	ClockRelativityS   float64
	VarianceM2         float64
}

// KlobucharSet holds one set of Klobuchar coefficients.
type KlobucharSet struct {
	Present     bool
	Alpha, Beta [4]float64
}

// KlobucharArea is the area that a Klobuchar set is for, degrees.
type KlobucharArea struct {
	LongitudeDeg, LatitudeDeg [2]float64
}

// BroadcastIonosphere holds the ionosphere coefficients of all systems.
type BroadcastIonosphere struct {
	GPS, BeiDou                 KlobucharSet
	GalileoPresent              bool
	Galileo                     [3]float64
	QZSSWideArea, QZSSJapanArea KlobucharSet
	NavIC                       KlobucharSet
	NavICL1                     KlobucharSet
	NavICL1Area                 KlobucharArea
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
