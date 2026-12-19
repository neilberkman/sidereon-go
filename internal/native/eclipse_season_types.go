package native

const (
	// EclipseSeasonLimitKindPenumbraValue matches SIDEREON_ECLIPSE_SEASON_LIMIT_KIND_PENUMBRA.
	EclipseSeasonLimitKindPenumbraValue uint32 = 0
	// EclipseSeasonLimitKindUmbraValue matches SIDEREON_ECLIPSE_SEASON_LIMIT_KIND_UMBRA.
	EclipseSeasonLimitKindUmbraValue uint32 = 1
	// EclipseSeasonLimitKindBetaValue matches SIDEREON_ECLIPSE_SEASON_LIMIT_KIND_BETA.
	EclipseSeasonLimitKindBetaValue uint32 = 2

	// BetaLimitKindFixedValue matches SIDEREON_BETA_LIMIT_KIND_FIXED.
	BetaLimitKindFixedValue uint32 = 0
	// BetaLimitKindYawRateValue matches SIDEREON_BETA_LIMIT_KIND_YAW_RATE.
	BetaLimitKindYawRateValue uint32 = 1
	// BetaLimitKindHysteresisValue matches SIDEREON_BETA_LIMIT_KIND_HYSTERESIS.
	BetaLimitKindHysteresisValue uint32 = 2
)

// SeasonOptions mirrors SidereonSeasonOptions.
type SeasonOptions struct {
	LimitKind      uint32
	LimitBetaRad   float64
	EarthModel     uint32
	HasScanStepS   bool
	ScanStepS      float64
	TimeToleranceS float64
	ShadowPasses   bool
	GMM3S2         float64
}

// SeasonSpan mirrors SidereonSeasonSpan.
type SeasonSpan struct {
	EntryS           float64
	ExitS            float64
	EntryInWindow    bool
	ExitInWindow     bool
	EntryBetaRad     float64
	ExitBetaRad      float64
	MinAbsBetaRad    float64
	MinAbsBetaEpochS float64
	DurationS        float64
}

// ShadowPass mirrors SidereonShadowPass.
type ShadowPass struct {
	PenumbraEntryS float64
	PenumbraExitS  float64
	HasUmbra       bool
	UmbraEntryS    float64
	UmbraExitS     float64
	DeepestS       float64
	BetaRad        float64
	DurationS      float64
	UmbraDurationS float64
}

// SeasonGeometry mirrors SidereonSeasonGeometry.
type SeasonGeometry struct {
	BetaRad              float64
	PenumbraFunctionRad  float64
	UmbraFunctionRad     float64
	PenumbraClearanceRad float64
	UmbraClearanceRad    float64
	Eccentricity         float64
	PeriodS              float64
	HasNoonRateRadS      bool
	NoonRateRadS         float64
	HasMidnightRateRadS  bool
	MidnightRateRadS     float64
}

// BetaLimit mirrors SidereonBetaLimit.
type BetaLimit struct {
	Kind        uint32
	LimitRad    float64
	YawRateRadS float64
	EnterRad    float64
	ExitRad     float64
}

// TurnLimit mirrors SidereonTurnLimit.
type TurnLimit struct {
	Present bool
	Mode    AttitudeMode
	Limit   BetaLimit
}

// GNSSTurnLimits mirrors SidereonGnssTurnLimits.
type GNSSTurnLimits struct {
	Noon     TurnLimit
	Midnight TurnLimit
	LowBeta  TurnLimit
}

// YawTurnSeason mirrors SidereonYawTurnSeason.
type YawTurnSeason struct {
	Mode  AttitudeMode
	Limit BetaLimit
	Span  SeasonSpan
}
