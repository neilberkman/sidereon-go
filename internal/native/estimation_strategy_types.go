package native

// EstimationStrategy is the name of a strategy.
type EstimationStrategy struct {
	Canonical         bool
	Technique, Target uint32
}

// EstimationRecipe tells what a strategy consists of.
type EstimationRecipe struct {
	Range, Sagnac, Frame, Normal, Solver, Screen, ResidualNorm uint32
}

// EstimationAmbiguityPolicy tells how a strategy resolves integer ambiguities.
type EstimationAmbiguityPolicy struct {
	Present               bool
	Differencing          uint32
	FloatOnlyGating       bool
	Partial               bool
	PartialMinAmbiguities int
	RatioThreshold        float64
}

// ResidualDiagnostics judges post-fit residuals.
type ResidualDiagnostics struct {
	NormalizedResiduals []float64
	ParameterCount      int
	DegreesOfFreedom    int
	WeightedSumSquares  float64
	RMSM                float64
	HasWorstIndex       bool
	WorstIndex          int
	HasReducedChiSquare bool
	ReducedChiSquare    float64
	HasThreshold        bool
	ChiSquareThreshold  float64
	Consistent          bool
}

// SolutionValues are the values of a solution that the limits are applied to.
type SolutionValues struct {
	PositionECEFM      [3]float64
	ResidualsM         []float64
	HasPDOP            bool
	PDOP               float64
	HasSingleClockGDOP bool
	SingleClockGDOP    float64
}
