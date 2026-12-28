package native

// The texts of an SP3 header, by their SidereonSp3HeaderText code.
const (
	SP3HeaderDataUsed = iota
	SP3HeaderCoordinateSystem
	SP3HeaderOrbitType
	SP3HeaderAgency
	SP3HeaderFileType
	SP3HeaderTimeSystem
	sp3HeaderTexts
)

// SP3Header mirrors SidereonSp3Header with its texts and satellites.
type SP3Header struct {
	Version          uint32
	DataType         uint32
	EpochCount       uint64
	Week             uint32
	SecondsOfWeek    float64
	EpochIntervalS   float64
	MJD              uint32
	MJDFraction      float64
	TimeScale        uint32
	HasPosVelBase    bool
	PosVelBase       float64
	HasClockRateBase bool
	ClockRateBase    float64
	// Texts has a text for every code; HasText says which of them the file states.
	Texts      [sp3HeaderTexts]string
	HasText    [sp3HeaderTexts]bool
	Satellites []SP3HeaderSatellite
}

// SP3HeaderSatellite mirrors SidereonSp3HeaderSatellite.
type SP3HeaderSatellite struct {
	Satellite       string
	HasAccuracyCode bool
	AccuracyCode    uint16
}

// SP3ClockRecord mirrors SidereonSp3ClockRecord.
type SP3ClockRecord struct {
	Satellite       string
	ClockS          float64
	ClockUS         float64
	HasVelocity     bool
	VelocityMPerS   [3]float64
	HasClockRate    bool
	ClockRateSPerS  float64
	HasClockRateRaw bool
	ClockRateRaw    float64
	ClockEvent      bool
	ClockPredicted  bool
	Maneuver        bool
	OrbitPredicted  bool
}

// ReferenceState mirrors SidereonReferenceState.
type ReferenceState struct {
	EpochJ2000S   float64
	PositionECEFM [3]float64
	HasClock      bool
	ClockS        float64
}

// InterpolationComparison mirrors SidereonInterpolationComparison.
type InterpolationComparison struct {
	MaxPositionDifferenceM float64
	RMSPositionDifferenceM float64
	HasMaxClockDifference  bool
	MaxClockDifferenceS    float64
}

// InterpolationDivergence mirrors SidereonInterpolationDivergence.
type InterpolationDivergence struct {
	EpochJ2000S           float64
	InterpolatedPositionM [3]float64
	ReferencePositionM    [3]float64
	PositionDifferenceM   [3]float64
	PositionDistanceM     float64
	HasInterpolatedClock  bool
	InterpolatedClockS    float64
	HasReferenceClock     bool
	ReferenceClockS       float64
	HasClockDifference    bool
	ClockDifferenceS      float64
}

// PreciseStoreRecord mirrors SidereonPreciseStoreRecord.
type PreciseStoreRecord struct {
	EpochIndex    int
	HasPosition   bool
	PositionECEFM [3]float64
	HasClock      bool
	ClockS        float64
	ClockEvent    bool
}
