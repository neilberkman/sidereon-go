package native

const (
	LinearLeastSquaresKindBVLSValue uint32 = 0
	LinearLeastSquaresKindNNLSValue uint32 = 1

	BVLSStatusIterationLimitValue uint8 = 0
	BVLSStatusOptimalityValue     uint8 = 1
	BVLSStatusCostChangeValue     uint8 = 2
	BVLSStatusUnconstrainedValue  uint8 = 3

	DenseQPConstraintEqualityValue   uint32 = 0
	DenseQPConstraintInequalityValue uint32 = 1
	DenseQPConstraintLowerBoundValue uint32 = 2
	DenseQPConstraintUpperBoundValue uint32 = 3
	DenseQPConstraintFixedBoundValue uint32 = 4

	DenseQPStatusNoneValue    uint32 = 0
	DenseQPStatusOptimalValue uint32 = 1
	DenseQPStatusRelaxedValue uint32 = 2

	TrustRegionSubproblemSciPyValue        uint32 = 0
	TrustRegionSubproblemMinpackLMParValue uint32 = 1

	DiffStepDefaultValue      uint32 = 0
	DiffStepScalarValue       uint32 = 1
	DiffStepPerParameterValue uint32 = 2

	FiniteDiffScalingUnscaledValue   uint32 = 0
	FiniteDiffScalingFromXScaleValue uint32 = 1
)

type DenseLinearProblem struct {
	A, B          []float64
	Rows, Columns int
}

type LinearLeastSquaresOptions struct {
	Tolerance       float64
	MaxIterations   uint64
	StartParameters []float64
	StartActiveMask []int8
}

type NNLSOptions struct {
	MaxIterations   uint64
	StartParameters []float64
	StartActiveMask []int8
}

type LinearLeastSquaresSummary struct {
	Kind           uint32
	Factorizations uint64
	Cost           float64
	Optimality     float64
	Iterations     uint64
	Status         uint8
	ResidualNorm   float64
}

type DenseQPConstraintBlock struct {
	Matrix []float64
	RHS    []float64
	Rows   int
}

type DenseQPProblem struct {
	Hessian      []float64
	Linear       []float64
	LowerBounds  []float64
	UpperBounds  []float64
	Variables    int
	Equalities   DenseQPConstraintBlock
	Inequalities DenseQPConstraintBlock
}

type DenseQPOptions struct {
	Tolerance float64
	MaxSteps  uint64
}

type DenseQPSummary struct {
	Objective float64
	Steps     uint64
}

type DenseQPConstraint struct {
	Kind  uint32
	Index uint64
}

type TRLSSolveOptions struct {
	Subproblem      uint32
	DiffStep        uint32
	DiffStepScaling uint32
	DiffStepScalar  float64
	DiffStepValues  []float64
}
