//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"unsafe"
)

func DefaultLambdaSearchOptions() (LambdaSearchOptions, error) {
	var raw C.SidereonLambdaSearchOptionsV1
	withCThread(func() {
		raw = C.sidereon_lambda_search_options_v1_default()
	})
	return LambdaSearchOptions{IterationLimit: uint64(raw.iteration_limit)}, nil
}

func LambdaILSWithOptions(floatCycles, covariance []float64, n int, ratioThreshold float64, options *LambdaSearchOptions) ([]int64, NativeIlsResult, error) {
	if n < 1 || len(floatCycles) != n {
		return nil, NativeIlsResult{}, errors.New("sidereon: ILS dimension does not match float ambiguities")
	}
	expected, productErr := checkedProduct(n, n, "ILS covariance shape")
	if productErr != nil {
		return nil, NativeIlsResult{}, productErr
	}
	if len(covariance) != expected {
		return nil, NativeIlsResult{}, errors.New("sidereon: ILS covariance shape must be n by n")
	}
	nativeN, err := cSize(n, "ILS dimension")
	if err != nil {
		return nil, NativeIlsResult{}, err
	}
	floatPointer, floatLength, err := cFloats(floatCycles, "ILS ambiguities")
	if err != nil {
		return nil, NativeIlsResult{}, err
	}
	defer C.free(floatPointer)
	covPointer, covarianceLength, err := cFloats(covariance, "ILS covariance")
	if err != nil {
		return nil, NativeIlsResult{}, err
	}
	defer C.free(covPointer)
	if _, err := checkedNativeAllocationSize(n, unsafe.Sizeof(C.int64_t(0))); err != nil {
		return nil, NativeIlsResult{}, err
	}
	fixed := make([]C.int64_t, n)
	var result C.SidereonIlsResult
	var cOptsPtr *C.SidereonLambdaSearchOptionsV1
	var cOpts C.SidereonLambdaSearchOptionsV1
	if options != nil {
		cOpts = C.SidereonLambdaSearchOptionsV1{iteration_limit: C.uint64_t(options.IterationLimit)}
		cOptsPtr = &cOpts
	}
	var operationErr error
	withCThread(func() {
		status := C.sidereon_lambda_ils_search_with_options(
			(*C.double)(floatPointer),
			nativeN,
			(*C.double)(covPointer),
			covarianceLength,
			C.double(ratioThreshold),
			cOptsPtr,
			&fixed[0],
			&result,
		)
		operationErr = statusErrorLocked(uint32(status))
	})
	if operationErr != nil {
		return nil, NativeIlsResult{}, operationErr
	}
	if floatLength != nativeN {
		return nil, NativeIlsResult{}, errors.New("sidereon: ILS ambiguity count changed during conversion")
	}
	output := make([]int64, n)
	for index := range fixed {
		output[index] = int64(fixed[index])
	}
	return output, NativeIlsResult{
		FixedStatus:         bool(result.fixed_status),
		Ratio:               float64(result.ratio),
		BestScore:           float64(result.best_score),
		SecondBestPresent:   bool(result.second_best_present),
		SecondBestScore:     float64(result.second_best_score),
		CandidatesEvaluated: uint64(result.candidates_evaluated),
	}, nil
}

func relposOptionsFromC(c C.SidereonRelposOptions) RelposOptions {
	v := RelposOptions{
		Mode: RelposMode(c.mode), Dynamics: bool(c.dynamics), Frequencies: uint64(c.frequencies), Systems: uint32(c.systems),
		ElevationMaskRad: float64(c.elevation_mask_rad), AmbiguityMode: RelposAmbiguityMode(c.ambiguity_mode),
		GLONASSAmbiguityMode: RelposGLONASSAmbiguityMode(c.glonass_ambiguity_mode), BeiDouAmbiguities: bool(c.beidou_ambiguities),
		AmbiguityFilter: bool(c.ambiguity_filter), MaxOutage: uint32(c.max_outage), MinLock: int32(c.min_lock),
		MinFixSatellites: int32(c.min_fix_satellites), MinHoldSatellites: int32(c.min_hold_satellites), MinDropSatellites: int32(c.min_drop_satellites), MinFix: int32(c.min_fix),
		PhaseErrorM: float64(c.phase_error_m), PhaseErrorElevationM: float64(c.phase_error_elevation_m), PhaseErrorBaselineM: float64(c.phase_error_baseline_m),
		SatelliteClockStability: float64(c.satellite_clock_stability), InitialBiasStdCycles: float64(c.initial_bias_std_cycles), BiasProcessNoise: float64(c.bias_process_noise),
		RatioThreshold: float64(c.ratio_threshold), MaxPositionVarianceM2: float64(c.max_position_variance_m2), MinRatioThreshold: float64(c.min_ratio_threshold), MaxRatioThreshold: float64(c.max_ratio_threshold),
		AmbiguityElevationMaskRad: float64(c.ambiguity_elevation_mask_rad), HoldElevationMaskRad: float64(c.hold_elevation_mask_rad), SlipThresholdM: float64(c.slip_threshold_m), HoldVarianceCycles2: float64(c.hold_variance_cycles2), MaxAgeS: float64(c.max_age_s),
		Iterations: uint64(c.iterations), SolidEarthTide: bool(c.solid_earth_tide),
	}
	for i := range 3 {
		v.CodePhaseRatio[i] = float64(c.code_phase_ratio[i])
		v.BaseECEFM[i] = float64(c.base_ecef_m[i])
	}
	for r := range 2 {
		v.MaxInnovationM[r] = float64(c.max_innovation_m[r])
		for i := range 3 {
			v.AntennaDeltaENUM[r][i] = float64(c.antenna_delta_enu_m[r][i])
			for j := range 3 {
				v.AntennaOffsetENUM[r][i][j] = float64(c.antenna_offset_enu_m[r][i][j])
			}
		}
	}
	return v
}

func DefaultRelposOptionsV2() (RelposOptionsV2, error) {
	var raw C.SidereonRelposOptionsV2
	withCThread(func() {
		raw = C.sidereon_relpos_options_v2_default()
	})
	return RelposOptionsV2{
		Base:                   relposOptionsFromC(raw.base),
		HydrostaticTroposphere: raw.hydrostatic_troposphere != 0,
	}, nil
}

func NewRTKLIBRelposV2(options RelposOptionsV2) (*RTKLIBRelpos, error) {
	var hydro C.uint8_t
	if options.HydrostaticTroposphere {
		hydro = 1
	}
	c := C.SidereonRelposOptionsV2{
		base:                    options.Base.cOptions(),
		hydrostatic_troposphere: hydro,
	}
	var out *C.SidereonRtklibRelpos
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtklib_relpos_new_v2(&c, &out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtklib_relpos_free(out) })
		}
		return nil, err
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(out), func(p unsafe.Pointer) {
		C.sidereon_rtklib_relpos_free((*C.SidereonRtklibRelpos)(p))
	})
	if err != nil {
		return nil, err
	}
	return &RTKLIBRelpos{handle}, nil
}
