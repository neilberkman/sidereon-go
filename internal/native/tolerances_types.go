package native

const (
	TolerancePivotEpsilonValue                 float64 = 1.0e-12
	ToleranceFrequencyMatchEpsHzValue          float64 = 1.0e-6
	ToleranceFrequencyDenominatorEpsHzValue    float64 = 1.0
	ToleranceWholeSecondEpsSValue              float64 = 1.0e-6
	ToleranceEccentricityZeroEpsValue          float64 = 1.0e-12
	ToleranceVectorNormZeroEpsValue            float64 = 1.0e-12
	ToleranceYawSingularityEpsRadValue         float64 = 1.0e-12
	ToleranceGLONASSTimeEpsSValue              float64 = 1.0e-9
	ToleranceDopplerGridEdgeEpsHzValue         float64 = 1.0e-9
	ToleranceSBASIGPCoordEpsDegValue           float64 = 1.0e-9
	TolerancePPPFrequencyRelEpsValue           float64 = 1.0e-12
	TolerancePPPFrequencyAbsEpsHzValue         float64 = 1.0e-3
	ToleranceLambdaReductionEpsValue           float64 = 1.0e-6
	ToleranceReducedOrbitSolverTolValue        float64 = 1.0e-12
	ToleranceReducedOrbitKeplerStepEpsRadValue float64 = 1.0e-14
)

// Tolerances mirrors SidereonTolerances.
type Tolerances struct {
	PivotEpsilon                 float64
	FrequencyMatchEpsHz          float64
	FrequencyDenominatorEpsHz    float64
	WholeSecondEpsS              float64
	EccentricityZeroEps          float64
	VectorNormZeroEps            float64
	YawSingularityEpsRad         float64
	GLONASSTimeEpsS              float64
	DopplerGridEdgeEpsHz         float64
	SBASIGPCoordEpsDeg           float64
	PPPFrequencyRelEps           float64
	PPPFrequencyAbsEpsHz         float64
	LambdaReductionEps           float64
	ReducedOrbitSolverTol        float64
	ReducedOrbitKeplerStepEpsRad float64
}
