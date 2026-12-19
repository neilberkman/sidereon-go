package native

// PreciseEphemerisStateSample mirrors SidereonPreciseEphemerisStateSample.
type PreciseEphemerisStateSample struct {
	Satellite      string
	TimeScale      uint32
	EpochJ2000S    float64
	PositionECEFM  [3]float64
	VelocityECEFMS [3]float64
	HasClock       bool
	ClockS         float64
	HasClockRate   bool
	ClockRateSS    float64
	ClockEvent     bool
}

// OrientedPreciseEphemerisStateSample mirrors SidereonOrientedPreciseEphemerisStateSample.
type OrientedPreciseEphemerisStateSample struct {
	Sample                   PreciseEphemerisStateSample
	TimeScales               TimeScales
	PolarMotionRad           [2]float64
	PermissiveOrientationUT1 bool
}
