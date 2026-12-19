//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

func EngineTolerances() Tolerances {
	v := C.sidereon_tolerances()
	return Tolerances{
		PivotEpsilon:                 float64(v.pivot_epsilon),
		FrequencyMatchEpsHz:          float64(v.frequency_match_eps_hz),
		FrequencyDenominatorEpsHz:    float64(v.frequency_denominator_eps_hz),
		WholeSecondEpsS:              float64(v.whole_second_eps_s),
		EccentricityZeroEps:          float64(v.eccentricity_zero_eps),
		VectorNormZeroEps:            float64(v.vector_norm_zero_eps),
		YawSingularityEpsRad:         float64(v.yaw_singularity_eps_rad),
		GLONASSTimeEpsS:              float64(v.glonass_time_eps_s),
		DopplerGridEdgeEpsHz:         float64(v.doppler_grid_edge_eps_hz),
		SBASIGPCoordEpsDeg:           float64(v.sbas_igp_coord_eps_deg),
		PPPFrequencyRelEps:           float64(v.ppp_frequency_rel_eps),
		PPPFrequencyAbsEpsHz:         float64(v.ppp_frequency_abs_eps_hz),
		LambdaReductionEps:           float64(v.lambda_reduction_eps),
		ReducedOrbitSolverTol:        float64(v.reduced_orbit_solver_tol),
		ReducedOrbitKeplerStepEpsRad: float64(v.reduced_orbit_kepler_step_eps_rad),
	}
}
