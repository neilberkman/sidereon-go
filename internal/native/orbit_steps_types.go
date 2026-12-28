package native

// StateDerivative is the rate of change of a Cartesian state.
type StateDerivative struct {
	PositionRateKmPerS  [3]float64
	VelocityRateKmPerS2 [3]float64
}

// DenseSegment is one accepted step of an integration.
type DenseSegment struct {
	StartTDBSeconds float64
	StepSeconds     float64
	Start           CartesianState
	End             CartesianState
	Stages          [7]StateDerivative
}

// ReducedOrbitSource is the satellite that a fit or a drift samples: SP3 with its
// satellite, or TLE.
type ReducedOrbitSource struct {
	SP3       *SP3
	Satellite string
	TLE       *TLE
}

// OrbitSourceStep is one step of a source. Error is there for a step without a position.
type OrbitSourceStep struct {
	Epoch         NativeCalendarEpoch
	Kind          uint32
	PositionECEFM [3]float64
	Error         []byte
}
