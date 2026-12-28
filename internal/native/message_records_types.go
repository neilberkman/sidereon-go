package native

// OrbitMessageState is one state of an orbit message.
type OrbitMessageState struct {
	PositionKm          [3]float64
	VelocityKmPerS      [3]float64
	HasAcceleration     bool
	AccelerationKmPerS2 [3]float64
}

// CDMRelativeState is the state of the second object against the first.
type CDMRelativeState struct {
	MissDistanceM      float64
	RelativeSpeedMPerS float64
	PositionRTNM       [3]float64
	VelocityRTNMPerS   [3]float64
}
