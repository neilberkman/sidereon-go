package sidereon

import "sidereon.dev/go/v4/internal/native"

const (
	// TolerancePivotEpsilon is the linear-algebra pivot tolerance.
	TolerancePivotEpsilon float64 = native.TolerancePivotEpsilonValue
	// ToleranceFrequencyMatchEpsHz is the frequency difference accepted when
	// checking matching carrier frequencies in Hz.
	ToleranceFrequencyMatchEpsHz float64 = native.ToleranceFrequencyMatchEpsHzValue
	// ToleranceFrequencyDenominatorEpsHz is the frequency denominator threshold
	// below which carrier combinations are degenerate in Hz.
	ToleranceFrequencyDenominatorEpsHz float64 = native.ToleranceFrequencyDenominatorEpsHzValue
	// ToleranceWholeSecondEpsS is the tolerance for comparing SP3 epoch instants
	// carried as float64 seconds.
	ToleranceWholeSecondEpsS float64 = native.ToleranceWholeSecondEpsSValue
	// ToleranceEccentricityZeroEps is the threshold below which a fitted
	// eccentricity uses the circular fast path.
	ToleranceEccentricityZeroEps float64 = native.ToleranceEccentricityZeroEpsValue
	// ToleranceVectorNormZeroEps is the degenerate vector-norm threshold for
	// geometry setup.
	ToleranceVectorNormZeroEps float64 = native.ToleranceVectorNormZeroEpsValue
	// ToleranceYawSingularityEpsRad is the satellite-yaw singularity threshold
	// in radians.
	ToleranceYawSingularityEpsRad float64 = native.ToleranceYawSingularityEpsRadValue
	// ToleranceGLONASSTimeEpsS is the GLONASS fixed-step residual-time loop
	// tolerance in seconds.
	ToleranceGLONASSTimeEpsS float64 = native.ToleranceGLONASSTimeEpsSValue
	// ToleranceDopplerGridEdgeEpsHz is the signal Doppler-grid endpoint
	// tolerance in Hz.
	ToleranceDopplerGridEdgeEpsHz float64 = native.ToleranceDopplerGridEdgeEpsHzValue
	// ToleranceSBASIGPCoordEpsDeg is the SBAS IGP coordinate equality tolerance
	// for grid merge and lookups in degrees.
	ToleranceSBASIGPCoordEpsDeg float64 = native.ToleranceSBASIGPCoordEpsDegValue
	// TolerancePPPFrequencyRelEps is the relative carrier-frequency tolerance
	// for PPP code-bias observable checks.
	TolerancePPPFrequencyRelEps float64 = native.TolerancePPPFrequencyRelEpsValue
	// TolerancePPPFrequencyAbsEpsHz is the absolute carrier-frequency tolerance
	// floor for PPP observable matching in Hz.
	TolerancePPPFrequencyAbsEpsHz float64 = native.TolerancePPPFrequencyAbsEpsHzValue
	// ToleranceLambdaReductionEps is the RTKLIB LAMBDA reduction permutation
	// hysteresis.
	ToleranceLambdaReductionEps float64 = native.ToleranceLambdaReductionEpsValue
	// ToleranceReducedOrbitSolverTol is the reduced-orbit trust-region solve
	// convergence tolerance.
	ToleranceReducedOrbitSolverTol float64 = native.ToleranceReducedOrbitSolverTolValue
	// ToleranceReducedOrbitKeplerStepEpsRad is the reduced-orbit eccentric
	// anomaly Newton-step convergence threshold in radians.
	ToleranceReducedOrbitKeplerStepEpsRad float64 = native.ToleranceReducedOrbitKeplerStepEpsRadValue
)

// Tolerances holds a snapshot of all named numerical tolerances exported by the
// native engine.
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

// EngineTolerances returns all named numerical tolerances from the native
// engine.
func EngineTolerances() Tolerances {
	return Tolerances(native.EngineTolerances())
}
