package native

const (
	// PredictionMaxSpanEpochsValue matches SIDEREON_PREDICTION_MAX_SPAN_EPOCHS.
	PredictionMaxSpanEpochsValue = 1_000_000
	// PredictionDefaultGridLatitudeBandsValue matches SIDEREON_PREDICTION_DEFAULT_GRID_LATITUDE_BANDS.
	PredictionDefaultGridLatitudeBandsValue = 36
	// PredictionDefaultGridLongitudesValue matches SIDEREON_PREDICTION_DEFAULT_GRID_LONGITUDES.
	PredictionDefaultGridLongitudesValue = 72
	// PredictionMaxGridReceiversValue matches SIDEREON_PREDICTION_MAX_GRID_RECEIVERS.
	PredictionMaxGridReceiversValue = 1_000_000
)

// PredictionSpan mirrors SidereonPredictionSpan.
type PredictionSpan struct {
	StartJ2000S float64
	EndJ2000S   float64
	StepS       float64
}

// PredictionQualityOptions mirrors SidereonPredictionQualityOptions.
type PredictionQualityOptions struct {
	Triad                 TriadVelocity
	VelocityHalfStepS     float64
	UseCustomSISREWeights bool
	SISREWeights          SISREWeights
	ClockDatum            ClockDatum
	Grid                  *ReceiverGrid
	ElevationMaskDeg      float64
	ChipRateHz            float64
	CarrierHz             float64
}

// LineOfSightErrorStats mirrors SidereonLineOfSightErrorStats.
type LineOfSightErrorStats struct {
	Present              bool
	Count                int
	RangeMaxAbsM         float64
	RangeRMSM            float64
	RangeRateMaxAbsMS    float64
	RangeRateRMSMS       float64
	CodePhaseMaxAbsChips float64
	CodePhaseRMSChips    float64
	DopplerMaxAbsHz      float64
	DopplerRMSHz         float64
}

// PredictionEpochQuality mirrors SidereonPredictionEpochQuality.
type PredictionEpochQuality struct {
	EpochIndex       int
	TJ2000S          float64
	Components       RTNComponents
	Orbit3DM         float64
	HasClockM        bool
	ClockM           float64
	HasClockRateMS   bool
	ClockRateMS      float64
	SISREOrbitM      float64
	HasSISREM        bool
	SISREM           float64
	LineOfSightOrbit LineOfSightErrorStats
	LineOfSight      LineOfSightErrorStats
}

// PredictionCoverage mirrors SidereonPredictionCoverage.
type PredictionCoverage struct {
	Epochs           int
	Scored           int
	Clocked          int
	TruthMissing     int
	PredictedMissing int
}

// SatellitePredictionSummary mirrors SidereonSatellitePredictionSummary.
type SatellitePredictionSummary struct {
	Satellite        string
	HasOrbitRegime   bool
	OrbitRegime      OrbitRegime
	HasSISREWeights  bool
	SISREWeights     SISREWeights
	EpochCount       int
	Radial           ErrorStats
	Transverse       ErrorStats
	Normal           ErrorStats
	Orbit3D          ErrorStats
	SISREOrbit       ErrorStats
	Clock            ErrorStats
	SISRE            ErrorStats
	LineOfSightOrbit LineOfSightErrorStats
	LineOfSight      LineOfSightErrorStats
	Coverage         PredictionCoverage
}

// PredictionContinuity mirrors SidereonPredictionContinuity.
type PredictionContinuity struct {
	Satellite          string
	OverlapEpochs      int
	HasOverlapStart    bool
	OverlapStartJ2000S float64
	HasOverlapEnd      bool
	OverlapEndJ2000S   float64
	HasOrbit3DMaxM     bool
	Orbit3DMaxM        float64
	HasClockMaxAbsM    bool
	ClockMaxAbsM       float64
	LineOfSightOrbit   LineOfSightErrorStats
	LineOfSight        LineOfSightErrorStats
}
