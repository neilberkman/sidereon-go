package native

// StaticPositionEpochV3Input is one static-position epoch with the complete
// V3 inputs.
type StaticPositionEpochV3Input struct {
	Inputs  SppInputsV3
	Weights []float64
}
