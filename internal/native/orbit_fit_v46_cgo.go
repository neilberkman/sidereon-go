//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

type validatedOrbitFit struct {
	report   *OrbitFitReport
	degraded bool
}

func prepareOrbitFitOptions(options *OrbitFitOptionsV2) (C.SidereonOrbitFitOptionsV2, *C.SidereonOrbitFitOptionsV2, C.SidereonOrbitFitOptionsV3, *C.SidereonOrbitFitOptionsV3, error) {
	var cV2 C.SidereonOrbitFitOptionsV2
	var cV3 C.SidereonOrbitFitOptionsV3
	if options == nil {
		return cV2, nil, cV3, nil, nil
	}
	if options.GeometryThresholds != nil {
		var err error
		cV3, err = cOrbitFitOptionsV3(*options)
		if err != nil {
			return cV2, nil, cV3, nil, err
		}
		return cV2, nil, cV3, &cV3, nil
	}
	var err error
	cV2, err = cOrbitFitOptionsV2(*options)
	if err != nil {
		return cV2, nil, cV3, nil, err
	}
	return cV2, &cV2, cV3, nil, nil
}

func prepareOrbitFitSatelliteTokens(satellites []string) ([]C.SidereonSatelliteToken, *C.SidereonSatelliteToken, error) {
	if len(satellites) == 0 {
		return nil, nil, nil
	}
	if _, err := checkedNativeAllocationSize(len(satellites), unsafe.Sizeof(C.SidereonSatelliteToken{})); err != nil {
		return nil, nil, err
	}
	tokens := make([]C.SidereonSatelliteToken, len(satellites))
	for i, value := range satellites {
		if value == "" {
			return nil, nil, invalidArgument("orbit-fit satellite ID must not be empty")
		}
		if err := rejectEmbeddedNUL(value, "orbit-fit satellite ID"); err != nil {
			return nil, nil, err
		}
		var err error
		tokens[i], err = tokenToC(value)
		if err != nil {
			return nil, nil, err
		}
	}
	return tokens, &tokens[0], nil
}

func preparePreciseSamples(samples []PreciseEphemerisSample) ([]C.SidereonPreciseEphemerisSample, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	if _, err := checkedNativeAllocationSize(len(samples), unsafe.Sizeof(C.SidereonPreciseEphemerisSample{})); err != nil {
		return nil, err
	}
	values := make([]C.SidereonPreciseEphemerisSample, len(samples))
	for i, sample := range samples {
		var err error
		values[i], err = cPreciseSample(sample)
		if err != nil {
			return nil, err
		}
	}
	return values, nil
}

func cOrientedStateSample(value OrientedPreciseEphemerisStateSample) (C.SidereonOrientedPreciseEphemerisStateSample, error) {
	if value.Sample.Satellite == "" {
		return C.SidereonOrientedPreciseEphemerisStateSample{}, invalidArgument("precise-ephemeris state sample satellite ID must not be empty")
	}
	sat, err := tokenToC(value.Sample.Satellite)
	if err != nil {
		return C.SidereonOrientedPreciseEphemerisStateSample{}, err
	}
	if err := validTimeScale(value.Sample.TimeScale); err != nil {
		return C.SidereonOrientedPreciseEphemerisStateSample{}, err
	}
	var sample C.SidereonPreciseEphemerisStateSample
	sample.sat = sat
	sample.time_scale = C.uint32_t(value.Sample.TimeScale)
	sample.epoch_j2000_s = C.double(value.Sample.EpochJ2000S)
	for i := 0; i < 3; i++ {
		sample.position_ecef_m[i] = C.double(value.Sample.PositionECEFM[i])
		sample.velocity_ecef_m_s[i] = C.double(value.Sample.VelocityECEFMS[i])
	}
	sample.has_clock_s = C.bool(value.Sample.HasClock)
	sample.clock_s = C.double(value.Sample.ClockS)
	sample.has_clock_rate_s_s = C.bool(value.Sample.HasClockRate)
	sample.clock_rate_s_s = C.double(value.Sample.ClockRateSS)
	sample.clock_event = C.bool(value.Sample.ClockEvent)

	return C.SidereonOrientedPreciseEphemerisStateSample{
		sample:                     sample,
		time_scales:                cTimeScales(value.TimeScales),
		polar_motion_rad:           [2]C.double{C.double(value.PolarMotionRad[0]), C.double(value.PolarMotionRad[1])},
		permissive_orientation_ut1: C.bool(value.PermissiveOrientationUT1),
	}, nil
}

func prepareOrientedStateSamples(samples []OrientedPreciseEphemerisStateSample) ([]C.SidereonOrientedPreciseEphemerisStateSample, error) {
	if len(samples) == 0 {
		return nil, nil
	}
	if _, err := checkedNativeAllocationSize(len(samples), unsafe.Sizeof(C.SidereonOrientedPreciseEphemerisStateSample{})); err != nil {
		return nil, err
	}
	values := make([]C.SidereonOrientedPreciseEphemerisStateSample, len(samples))
	for i, sample := range samples {
		var err error
		values[i], err = cOrientedStateSample(sample)
		if err != nil {
			return nil, err
		}
	}
	return values, nil
}

func validateOrbitFitSatID(satID string) error {
	if err := rejectEmbeddedNUL(satID, "orbit-fit satellite ID"); err != nil {
		return err
	}
	if satID == "" {
		return invalidArgument("orbit-fit satellite ID must not be empty")
	}
	return nil
}

func FitSP3PreciseOrbitWithValidity(sp3 *SP3, satID string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, false, ErrClosed
	}
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_precise_orbit_with_validity_v3((*C.SidereonSp3)(pointers[0]), value, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_sp3_precise_orbit_with_validity((*C.SidereonSp3)(pointers[0]), value, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitSP3PreciseOrbitWithInitialState(sp3 *SP3, satID string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	cSeed := cCartesianState(initialState)
	report, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_precise_orbit_with_initial_state_v3((*C.SidereonSp3)(pointers[0]), value, &cSeed, v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_sp3_precise_orbit_with_initial_state((*C.SidereonSp3)(pointers[0]), value, &cSeed, v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitSP3PreciseOrbitWithInitialStateWithValidity(sp3 *SP3, satID string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, false, ErrClosed
	}
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	cSeed := cCartesianState(initialState)
	res, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_precise_orbit_with_initial_state_with_validity_v3((*C.SidereonSp3)(pointers[0]), value, &cSeed, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_sp3_precise_orbit_with_initial_state_with_validity((*C.SidereonSp3)(pointers[0]), value, &cSeed, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitSP3PreciseOrbits(sp3 *SP3, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	report, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_precise_orbits_v3((*C.SidereonSp3)(pointers[0]), tokenPtr, C.size_t(len(tokens)), v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_sp3_precise_orbits((*C.SidereonSp3)(pointers[0]), tokenPtr, C.size_t(len(tokens)), v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitSP3PreciseOrbitsWithValidity(sp3 *SP3, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, false, ErrClosed
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_precise_orbits_with_validity_v3((*C.SidereonSp3)(pointers[0]), tokenPtr, C.size_t(len(tokens)), v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_sp3_precise_orbits_with_validity((*C.SidereonSp3)(pointers[0]), tokenPtr, C.size_t(len(tokens)), v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitAllSP3PreciseOrbits(sp3 *SP3, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	report, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_all_sp3_precise_orbits_v3((*C.SidereonSp3)(pointers[0]), v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_all_sp3_precise_orbits((*C.SidereonSp3)(pointers[0]), v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitAllSP3PreciseOrbitsWithValidity(sp3 *SP3, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, false, ErrClosed
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment([]*positioningHandle{sp3.handle}, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_all_sp3_precise_orbits_with_validity_v3((*C.SidereonSp3)(pointers[0]), v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_all_sp3_precise_orbits_with_validity((*C.SidereonSp3)(pointers[0]), v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func sp3AndOrientationHandles(sp3 *SP3, orientation *IERS2010EarthOrientationProvider) ([]*positioningHandle, bool, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, false, ErrClosed
	}
	handles := []*positioningHandle{sp3.handle}
	if orientation != nil {
		h := orientation.orbitHandle()
		if h == nil {
			return nil, false, ErrClosed
		}
		handles = append(handles, h)
		return handles, true, nil
	}
	return handles, false, nil
}

func FitSP3ECEFPreciseOrbitWithValidity(sp3 *SP3, satID string, orientation *IERS2010EarthOrientationProvider, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	handles, hasOri, err := sp3AndOrientationHandles(sp3, orientation)
	if err != nil {
		return nil, false, err
	}
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(handles, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var oriPtr *C.SidereonIers2010EarthOrientationProvider
		if hasOri {
			oriPtr = (*C.SidereonIers2010EarthOrientationProvider)(pointers[1])
		}
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_ecef_precise_orbit_with_validity_v3((*C.SidereonSp3)(pointers[0]), value, oriPtr, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_sp3_ecef_precise_orbit_with_validity((*C.SidereonSp3)(pointers[0]), value, oriPtr, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitSP3ECEFPreciseOrbitsWithValidity(sp3 *SP3, satellites []string, orientation *IERS2010EarthOrientationProvider, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	handles, hasOri, err := sp3AndOrientationHandles(sp3, orientation)
	if err != nil {
		return nil, false, err
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(handles, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var oriPtr *C.SidereonIers2010EarthOrientationProvider
		if hasOri {
			oriPtr = (*C.SidereonIers2010EarthOrientationProvider)(pointers[1])
		}
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_sp3_ecef_precise_orbits_with_validity_v3((*C.SidereonSp3)(pointers[0]), tokenPtr, C.size_t(len(tokens)), oriPtr, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_sp3_ecef_precise_orbits_with_validity((*C.SidereonSp3)(pointers[0]), tokenPtr, C.size_t(len(tokens)), oriPtr, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitAllSP3ECEFPreciseOrbitsWithValidity(sp3 *SP3, orientation *IERS2010EarthOrientationProvider, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	handles, hasOri, err := sp3AndOrientationHandles(sp3, orientation)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(handles, environment, func(pointers []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var oriPtr *C.SidereonIers2010EarthOrientationProvider
		if hasOri {
			oriPtr = (*C.SidereonIers2010EarthOrientationProvider)(pointers[1])
		}
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_all_sp3_ecef_precise_orbits_with_validity_v3((*C.SidereonSp3)(pointers[0]), oriPtr, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_all_sp3_ecef_precise_orbits_with_validity((*C.SidereonSp3)(pointers[0]), oriPtr, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitPreciseEphemerisSampleOrbitWithValidity(samples []PreciseEphemerisSample, satID string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, false, err
	}
	values, err := preparePreciseSamples(samples)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_sample_orbit_with_validity_v3(unsafe.SliceData(values), C.size_t(len(values)), value, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_sample_orbit_with_validity(unsafe.SliceData(values), C.size_t(len(values)), value, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitPreciseEphemerisSampleOrbitWithInitialState(samples []PreciseEphemerisSample, satID string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, err
	}
	values, err := preparePreciseSamples(samples)
	if err != nil {
		return nil, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	cSeed := cCartesianState(initialState)
	report, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_sample_orbit_with_initial_state_v3(unsafe.SliceData(values), C.size_t(len(values)), value, &cSeed, v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_sample_orbit_with_initial_state(unsafe.SliceData(values), C.size_t(len(values)), value, &cSeed, v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity(samples []PreciseEphemerisSample, satID string, initialState CartesianState, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, false, err
	}
	values, err := preparePreciseSamples(samples)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	cSeed := cCartesianState(initialState)
	res, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_sample_orbit_with_initial_state_with_validity_v3(unsafe.SliceData(values), C.size_t(len(values)), value, &cSeed, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_sample_orbit_with_initial_state_with_validity(unsafe.SliceData(values), C.size_t(len(values)), value, &cSeed, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitPreciseEphemerisSampleOrbits(samples []PreciseEphemerisSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	values, err := preparePreciseSamples(samples)
	if err != nil {
		return nil, err
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	report, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_sample_orbits_v3(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_sample_orbits(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitPreciseEphemerisSampleOrbitsWithValidity(samples []PreciseEphemerisSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	values, err := preparePreciseSamples(samples)
	if err != nil {
		return nil, false, err
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_sample_orbits_with_validity_v3(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_sample_orbits_with_validity(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitPreciseEphemerisStateSampleOrbit(samples []OrientedPreciseEphemerisStateSample, satID string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, err
	}
	values, err := prepareOrientedStateSamples(samples)
	if err != nil {
		return nil, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	report, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbit_v3(unsafe.SliceData(values), C.size_t(len(values)), value, v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbit(unsafe.SliceData(values), C.size_t(len(values)), value, v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitPreciseEphemerisStateSampleOrbitWithValidity(samples []OrientedPreciseEphemerisStateSample, satID string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	if err := validateOrbitFitSatID(satID); err != nil {
		return nil, false, err
	}
	values, err := prepareOrientedStateSamples(samples)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := withString(satID, func(value *C.char) uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbit_with_validity_v3(unsafe.SliceData(values), C.size_t(len(values)), value, v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbit_with_validity(unsafe.SliceData(values), C.size_t(len(values)), value, v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}

func FitPreciseEphemerisStateSampleOrbits(samples []OrientedPreciseEphemerisStateSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment) (*OrbitFitReport, error) {
	values, err := prepareOrientedStateSamples(samples)
	if err != nil {
		return nil, err
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, err
	}
	report, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (*OrbitFitReport, error) {
		var out *C.SidereonOrbitFitReport
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbits_v3(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v3Ptr, raw, &out))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbits(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v2Ptr, raw, &out))
		})
		return adoptOrbitFitReport(out, callErr)
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return report, err
}

func FitPreciseEphemerisStateSampleOrbitsWithValidity(samples []OrientedPreciseEphemerisStateSample, satellites []string, options *OrbitFitOptionsV2, environment PropagationEnvironment, permissiveUT1 bool) (*OrbitFitReport, bool, error) {
	values, err := prepareOrientedStateSamples(samples)
	if err != nil {
		return nil, false, err
	}
	tokens, tokenPtr, err := prepareOrbitFitSatelliteTokens(satellites)
	if err != nil {
		return nil, false, err
	}
	cV2, v2Ptr, cV3, v3Ptr, err := prepareOrbitFitOptions(options)
	if err != nil {
		return nil, false, err
	}
	res, err := withPropagationEnvironment(nil, environment, func(_ []unsafe.Pointer, raw *C.SidereonStatePropagationEnvironment) (validatedOrbitFit, error) {
		var out *C.SidereonOrbitFitReport
		var degraded C.bool
		callErr := callStatus(func() uint32 {
			if v3Ptr != nil {
				return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbits_with_validity_v3(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v3Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
			}
			return uint32(C.sidereon_fit_precise_ephemeris_state_sample_orbits_with_validity(unsafe.SliceData(values), C.size_t(len(values)), tokenPtr, C.size_t(len(tokens)), v2Ptr, raw, C.bool(permissiveUT1), &out, &degraded))
		})
		report, adoptErr := adoptOrbitFitReport(out, callErr)
		return validatedOrbitFit{report: report, degraded: bool(degraded)}, adoptErr
	})
	runtime.KeepAlive(values)
	runtime.KeepAlive(tokens)
	runtime.KeepAlive(cV2)
	runtime.KeepAlive(cV3)
	return res.report, res.degraded, err
}
