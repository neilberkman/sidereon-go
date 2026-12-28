package native

// GeometrySeriesWindow holds the sampled times of a series. MaxSamples 0 takes the
// engine's largest number.
type GeometrySeriesWindow struct {
	StartJ2000S, EndJ2000S float64
	StepS                  uint64
	MaxSamples             uint64
}

// GeometryDopOptions tells which satellites a DOP is formed of, and how.
type GeometryDopOptions struct {
	ElevationMaskDeg float64
	Systems          []uint32
	Weighting        uint32
	LightTime        bool
	ScanSatellites   []string
	Satellites       []string
}

const (
	DopWeightingUnitValue      uint32 = 0
	DopWeightingElevationValue uint32 = 1
)

// GeometryDopPoint is one DOP of a series.
type GeometryDopPoint struct {
	StepIndex   int
	DOP         Dop
	Satellites  []string
	SystemTDOPs []NativeSPPSystemTDOP
}

// PseudorangeTransmitState is the transmission of a measured pseudorange.
type PseudorangeTransmitState struct {
	ClockEpochJ2000S, TransmitTimeJ2000S, SignalFlightTimeS float64
	TransmitOffsetUS                                        int64
	HasClock                                                bool
	ClockS                                                  float64
	PositionECEFM, VelocityMS                               [3]float64
	GeometricRangeM                                         float64
	LOSUnit                                                 [3]float64
	ElevationDeg, AzimuthDeg                                float64
}

// MediaRangePrediction is a predicted range with the delays of the atmosphere.
type MediaRangePrediction struct {
	Prediction NativeRangePrediction
	RangeM     float64
	Media      NativeAppliedMediaCorrections
}

// DopDesignCofactor holds the cofactor matrices of stated design rows.
type DopDesignCofactor struct {
	State                     []float64
	Position, PositionRotated [9]float64
}

// DopGeometryCofactor holds the cofactor matrices of a satellite geometry.
type DopGeometryCofactor struct {
	State                     [16]float64
	PositionECEF, PositionENU [9]float64
}
