//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

const (
	OrbitSourceStepPositionValue  uint32 = C.SIDEREON_ORBIT_SOURCE_STEP_KIND_POSITION
	OrbitSourceStepNoInstantValue uint32 = C.SIDEREON_ORBIT_SOURCE_STEP_KIND_NO_INSTANT
	OrbitSourceStepSP3Value       uint32 = C.SIDEREON_ORBIT_SOURCE_STEP_KIND_SP3
	OrbitSourceStepSGP4Value      uint32 = C.SIDEREON_ORBIT_SOURCE_STEP_KIND_SGP4
	OrbitSourceStepFrameValue     uint32 = C.SIDEREON_ORBIT_SOURCE_STEP_KIND_FRAME
)

func stateDerivativeFromC(raw C.SidereonStateDerivative) StateDerivative {
	return StateDerivative{PositionRateKmPerS: vector3FromC(raw.position_rate_km_s), VelocityRateKmPerS2: vector3FromC(raw.velocity_rate_km_s2)}
}

// PropagationDerivative evaluates the equations of motion under a force model.
func PropagationDerivative(model *ForceModel, state CartesianState, context *PropagationContext) (StateDerivative, error) {
	return withOrbitContext([]*positioningHandle{model.orbitHandle()}, context, func(pointers []unsafe.Pointer, contextC *C.SidereonPropagationContext) (StateDerivative, error) {
		var raw C.SidereonStateDerivative
		err := statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_state_propagation_derivative((*C.SidereonForceModel)(pointers[0]), cCartesianState(state), contextC, &raw)
		})
		return stateDerivativeFromC(raw), err
	})
}

// PropagationUT1Degraded runs propagate on one thread and gives the UT1 degradation of
// the last propagation in it. Without a propagation there is none.
func PropagationUT1Degraded(propagate func() error) (uint32, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := forgetPropagation(); err != nil {
		return 0, err
	}
	if err := propagate(); err != nil {
		return 0, err
	}
	var degraded C.uint32_t
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_last_propagation_ut1_degraded(&degraded) })
	return uint32(degraded), err
}

// forgetPropagation replaces the record of the thread by that of a force that reads no
// Earth orientation.
func forgetPropagation() error {
	var model *C.SidereonForceModel
	return statusCall(func() C.enum_SidereonStatus {
		status := C.sidereon_two_body_gravity_new(1, &model)
		if status != C.SIDEREON_STATUS_OK {
			return status
		}
		defer C.sidereon_force_model_free(model)
		var state C.SidereonCartesianState
		state.position_km[0], state.velocity_km_s[1] = 7000, 7
		var derivative C.SidereonStateDerivative
		return C.sidereon_state_propagation_derivative(model, state, nil, &derivative)
	})
}

// State evaluates a continuous output at a TDB time.
func (output *DenseOutput) State(tdbSeconds float64) (CartesianState, error) {
	if output == nil || output.handle == nil {
		return CartesianState{}, ErrClosed
	}
	var raw C.SidereonCartesianState
	err := output.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_dense_output_eval((*C.SidereonDenseOutput)(pointer), C.double(tdbSeconds), &raw)
		})
	})
	runtime.KeepAlive(output)
	if err != nil {
		return CartesianState{}, err
	}
	return cartesianStateFromC(raw), nil
}

// Segments copies the integration steps of a continuous output.
func (output *DenseOutput) Segments() ([]DenseSegment, error) {
	if output == nil || output.handle == nil {
		return nil, ErrClosed
	}
	var segments []DenseSegment
	err := output.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("integration steps", func(out *C.SidereonDenseSegment, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_dense_output_segments((*C.SidereonDenseOutput)(pointer), out, length, written, required)
			})
			segments = make([]DenseSegment, len(rows))
			for i, row := range rows {
				segments[i] = DenseSegment{
					StartTDBSeconds: float64(row.start_tdb_seconds), StepSeconds: float64(row.step_s),
					Start: cartesianStateFromC(row.start), End: cartesianStateFromC(row.end),
				}
				for j, stage := range row.stages {
					segments[i].Stages[j] = stateDerivativeFromC(stage)
				}
			}
			return err
		})
	})
	runtime.KeepAlive(output)
	if err != nil {
		return nil, err
	}
	return segments, nil
}

// withReducedOrbitSource gives call the source, and the pointers of first before it.
func withReducedOrbitSource(source ReducedOrbitSource, first []nativeHandleInput, call func([]unsafe.Pointer, *C.SidereonReducedOrbitSource) C.enum_SidereonStatus) error {
	var alloc cRtkAlloc
	defer alloc.close()
	var satellite *C.char
	inputs := append([]nativeHandleInput{}, first...)
	if source.SP3 != nil || source.Satellite != "" {
		var err error
		if satellite, err = alloc.cstring(source.Satellite, "reduced-orbit satellite"); err != nil {
			return err
		}
	}
	if source.SP3 != nil {
		inputs = append(inputs, nativeHandleInput{positioning: source.SP3.handle})
	}
	if source.TLE != nil {
		inputs = append(inputs, nativeHandleInput{positioning: source.TLE.handle})
	}
	raws, err := allocRows[C.SidereonReducedOrbitSource](&alloc, 1, "reduced-orbit source")
	if err != nil {
		return err
	}
	err = withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		raw := &raws[0]
		*raw = C.SidereonReducedOrbitSource{sat_id: satellite}
		next := len(first)
		if source.SP3 != nil {
			raw.sp3 = (*C.SidereonSp3)(pointers[next])
			next++
		}
		if source.TLE != nil {
			raw.tle = (*C.SidereonTle)(pointers[next])
		}
		return statusCall(func() C.enum_SidereonStatus { return call(pointers, raw) })
	})
	runtime.KeepAlive(source)
	return err
}

// ReducedOrbitFitWithValidity fits samples with a rule for those outside the UT1 table.
func ReducedOrbitFitWithValidity(samples []NativeECEFSample, scale, model uint32, permissiveUT1 bool) (NativeReducedElements, NativeReducedFitStats, uint32, error) {
	rows, count, err := reducedSamples(samples)
	if err != nil {
		return NativeReducedElements{}, NativeReducedFitStats{}, 0, err
	}
	defer C.free(rows)
	var elements C.SidereonReducedOrbitElements
	var stats C.SidereonReducedOrbitFitStats
	var degraded C.uint32_t
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_fit_with_validity((*C.SidereonEcefSample)(rows), count, C.uint32_t(scale), C.uint32_t(model), C.bool(permissiveUT1), &elements, &stats, &degraded)
	})
	if err != nil {
		return NativeReducedElements{}, NativeReducedFitStats{}, 0, err
	}
	return reducedElementsFromC(elements), reducedFitStats(stats), uint32(degraded), nil
}

// ReducedOrbitFitSource fits a source with a rule for steps outside the UT1 table.
func ReducedOrbitFitSource(source ReducedOrbitSource, options NativeReducedSourceFitOptions, maxSteps uint64, permissiveUT1 bool) (NativeReducedElements, NativeReducedSourceFitStats, uint32, error) {
	raw := reducedSourceFitOptions(options)
	var elements C.SidereonReducedOrbitElements
	var stats C.SidereonReducedOrbitSourceFitStats
	var degraded C.uint32_t
	err := withReducedOrbitSource(source, nil, func(_ []unsafe.Pointer, sourceC *C.SidereonReducedOrbitSource) C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_fit_source_with_validity(sourceC, &raw, C.uint64_t(maxSteps), C.bool(permissiveUT1), &elements, &stats, &degraded)
	})
	if err != nil {
		return NativeReducedElements{}, NativeReducedSourceFitStats{}, 0, err
	}
	return reducedElementsFromC(elements), NativeReducedSourceFitStats{reducedFitStats(stats.fit), uint64(stats.requested_samples)}, uint32(degraded), nil
}

// ReducedOrbitPositionWithValidity evaluates a reduced orbit with a rule for epochs outside the UT1 table.
func ReducedOrbitPositionWithValidity(elements NativeReducedElements, epoch NativeCalendarEpoch, scale, frame uint32, permissiveUT1 bool) ([3]float64, uint32, error) {
	elementsC, epochC := reducedElements(elements), reducedEpoch(epoch)
	var position [3]C.double
	var degraded C.uint32_t
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_position_with_validity(&elementsC, &epochC, C.uint32_t(scale), C.uint32_t(frame), C.bool(permissiveUT1), &position[0], &degraded)
	})
	return vector3FromC(position), uint32(degraded), err
}

// ReducedOrbitPositionVelocityWithValidity is ReducedOrbitPositionWithValidity with the velocity.
func ReducedOrbitPositionVelocityWithValidity(elements NativeReducedElements, epoch NativeCalendarEpoch, scale, frame uint32, permissiveUT1 bool) ([3]float64, [3]float64, uint32, error) {
	elementsC, epochC := reducedElements(elements), reducedEpoch(epoch)
	var position, velocity [3]C.double
	var degraded C.uint32_t
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_position_velocity_with_validity(&elementsC, &epochC, C.uint32_t(scale), C.uint32_t(frame), C.bool(permissiveUT1), &position[0], &velocity[0], &degraded)
	})
	return vector3FromC(position), vector3FromC(velocity), uint32(degraded), err
}

func reducedDriftWithDegradation(raw *C.SidereonReducedOrbitDriftReport, degraded C.uint32_t, err error) (*ReducedDriftReport, uint32, error) {
	if err != nil {
		if raw != nil {
			withCThread(func() { C.sidereon_reduced_orbit_drift_report_free(raw) })
		}
		return nil, 0, err
	}
	report, err := newReducedDrift(raw)
	return report, uint32(degraded), err
}

// ReducedOrbitDriftWithValidity compares a reduced orbit with samples, with a rule for those outside the UT1 table.
func ReducedOrbitDriftWithValidity(elements NativeReducedElements, samples []NativeECEFSample, scale uint32, thresholdM float64, permissiveUT1 bool) (*ReducedDriftReport, uint32, error) {
	rows, count, err := reducedSamples(samples)
	if err != nil {
		return nil, 0, err
	}
	defer C.free(rows)
	elementsC := reducedElements(elements)
	var raw *C.SidereonReducedOrbitDriftReport
	var degraded C.uint32_t
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_drift_with_validity(&elementsC, (*C.SidereonEcefSample)(rows), count, C.uint32_t(scale), C.double(thresholdM), C.bool(permissiveUT1), &raw, &degraded)
	})
	return reducedDriftWithDegradation(raw, degraded, err)
}

// ReducedOrbitDriftSource compares a reduced orbit in a time scale with a source.
func ReducedOrbitDriftSource(elements NativeReducedElements, scale uint32, source ReducedOrbitSource, options NativeReducedSourceDriftOptions, maxSteps uint64, permissiveUT1 bool) (*ReducedDriftReport, uint32, error) {
	elementsC, optionsC := reducedElements(elements), reducedSourceDriftOptions(options)
	var raw *C.SidereonReducedOrbitDriftReport
	var degraded C.uint32_t
	err := withReducedOrbitSource(source, nil, func(_ []unsafe.Pointer, sourceC *C.SidereonReducedOrbitSource) C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_drift_source_with_validity(&elementsC, C.uint32_t(scale), sourceC, &optionsC, C.uint64_t(maxSteps), C.bool(permissiveUT1), &raw, &degraded)
	})
	return reducedDriftWithDegradation(raw, degraded, err)
}

func reducedPiecewiseWithDegradation(raw *C.SidereonReducedOrbitPiecewise, degraded C.uint32_t, err error) (*ReducedPiecewise, uint32, error) {
	if err != nil {
		if raw != nil {
			withCThread(func() { C.sidereon_reduced_orbit_piecewise_free(raw) })
		}
		return nil, 0, err
	}
	piecewise, err := newReducedPiecewise(raw)
	return piecewise, uint32(degraded), err
}

// ReducedOrbitFitPiecewiseWithValidity fits a piecewise orbit with a rule for samples outside the UT1 table.
func ReducedOrbitFitPiecewiseWithValidity(samples []NativeECEFSample, scale, model uint32, start, end NativeCalendarEpoch, segmentSeconds int64, permissiveUT1 bool) (*ReducedPiecewise, uint32, error) {
	rows, count, err := reducedSamples(samples)
	if err != nil {
		return nil, 0, err
	}
	defer C.free(rows)
	startC, endC := reducedEpoch(start), reducedEpoch(end)
	var raw *C.SidereonReducedOrbitPiecewise
	var degraded C.uint32_t
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_fit_piecewise_with_validity((*C.SidereonEcefSample)(rows), count, C.uint32_t(scale), C.uint32_t(model), &startC, &endC, C.int64_t(segmentSeconds), C.bool(permissiveUT1), &raw, &degraded)
	})
	return reducedPiecewiseWithDegradation(raw, degraded, err)
}

// ReducedOrbitFitPiecewiseSource fits a piecewise orbit to a source.
func ReducedOrbitFitPiecewiseSource(source ReducedOrbitSource, options NativeReducedSourceFitOptions, segmentSeconds float64, maxSteps uint64, permissiveUT1 bool) (*ReducedPiecewise, NativeReducedPiecewiseSourceStats, uint32, error) {
	optionsC := reducedSourceFitOptions(options)
	var raw *C.SidereonReducedOrbitPiecewise
	var stats C.SidereonReducedOrbitPiecewiseSourceFitStats
	var degraded C.uint32_t
	err := withReducedOrbitSource(source, nil, func(_ []unsafe.Pointer, sourceC *C.SidereonReducedOrbitSource) C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_fit_piecewise_source_with_validity(sourceC, &optionsC, C.double(segmentSeconds), C.uint64_t(maxSteps), C.bool(permissiveUT1), &raw, &stats, &degraded)
	})
	piecewise, reason, err := reducedPiecewiseWithDegradation(raw, degraded, err)
	if err != nil {
		return nil, NativeReducedPiecewiseSourceStats{}, 0, err
	}
	return piecewise, NativeReducedPiecewiseSourceStats{uint64(stats.requested_samples), uint64(stats.used_samples)}, reason, nil
}

// PositionWithValidity evaluates a piecewise orbit with a rule for epochs outside the UT1 table.
func (p *ReducedPiecewise) PositionWithValidity(epoch NativeCalendarEpoch, frame uint32, permissiveUT1 bool) ([3]float64, uint32, error) {
	epochC := reducedEpoch(epoch)
	var position [3]C.double
	var degraded C.uint32_t
	err := (*positioningHandle)(p.handle).with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_reduced_orbit_piecewise_position_with_validity((*C.SidereonReducedOrbitPiecewise)(pointer), &epochC, C.uint32_t(frame), C.bool(permissiveUT1), &position[0], &degraded)
		})
	})
	runtime.KeepAlive(p)
	return vector3FromC(position), uint32(degraded), err
}

// PositionVelocityWithValidity is PositionWithValidity with the velocity.
func (p *ReducedPiecewise) PositionVelocityWithValidity(epoch NativeCalendarEpoch, frame uint32, permissiveUT1 bool) ([3]float64, [3]float64, uint32, error) {
	epochC := reducedEpoch(epoch)
	var position, velocity [3]C.double
	var degraded C.uint32_t
	err := (*positioningHandle)(p.handle).with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_reduced_orbit_piecewise_position_velocity_with_validity((*C.SidereonReducedOrbitPiecewise)(pointer), &epochC, C.uint32_t(frame), C.bool(permissiveUT1), &position[0], &velocity[0], &degraded)
		})
	})
	runtime.KeepAlive(p)
	return vector3FromC(position), vector3FromC(velocity), uint32(degraded), err
}

// DriftWithValidity compares a piecewise orbit with samples, with a rule for those outside the UT1 table.
func (p *ReducedPiecewise) DriftWithValidity(samples []NativeECEFSample, thresholdM float64, permissiveUT1 bool) (*ReducedDriftReport, uint32, error) {
	rows, count, err := reducedSamples(samples)
	if err != nil {
		return nil, 0, err
	}
	defer C.free(rows)
	var raw *C.SidereonReducedOrbitDriftReport
	var degraded C.uint32_t
	err = (*positioningHandle)(p.handle).with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_reduced_orbit_piecewise_drift_with_validity((*C.SidereonReducedOrbitPiecewise)(pointer), (*C.SidereonEcefSample)(rows), count, C.double(thresholdM), C.bool(permissiveUT1), &raw, &degraded)
		})
	})
	runtime.KeepAlive(p)
	return reducedDriftWithDegradation(raw, degraded, err)
}

// DriftSource compares a piecewise orbit with a source.
func (p *ReducedPiecewise) DriftSource(source ReducedOrbitSource, options NativeReducedSourceDriftOptions, maxSteps uint64, permissiveUT1 bool) (*ReducedDriftReport, uint32, error) {
	optionsC := reducedSourceDriftOptions(options)
	var raw *C.SidereonReducedOrbitDriftReport
	var degraded C.uint32_t
	err := withReducedOrbitSource(source, []nativeHandleInput{{positioning: (*positioningHandle)(p.handle)}}, func(pointers []unsafe.Pointer, sourceC *C.SidereonReducedOrbitSource) C.enum_SidereonStatus {
		return C.sidereon_reduced_orbit_piecewise_drift_source_with_validity((*C.SidereonReducedOrbitPiecewise)(pointers[0]), sourceC, &optionsC, C.uint64_t(maxSteps), C.bool(permissiveUT1), &raw, &degraded)
	})
	runtime.KeepAlive(p)
	return reducedDriftWithDegradation(raw, degraded, err)
}

// SampleOrbitSource samples a source at the steps of a window.
func SampleOrbitSource(source ReducedOrbitSource, sampling NativeReducedSampling, maxSteps uint64, permissiveUT1 bool) ([]OrbitSourceStep, uint32, error) {
	switch {
	case (source.SP3 == nil) == (source.TLE == nil):
		return nil, 0, invalidArgument("the source states not exactly one of SP3 and TLE")
	case source.TLE != nil && source.Satellite != "":
		return nil, 0, invalidArgument("the satellite of the source is not used with a TLE")
	}
	samplingC := reducedSampling(sampling)
	options := cLookAngleOptions(LookAngleOptions{PermissiveUT1: permissiveUT1})
	var raw *C.SidereonOrbitSourceSteps
	var degraded C.uint32_t
	err := withReducedOrbitSource(source, nil, func(_ []unsafe.Pointer, sourceC *C.SidereonReducedOrbitSource) C.enum_SidereonStatus {
		if sourceC.tle != nil {
			return C.sidereon_orbit_source_steps_from_tle(sourceC.tle, &samplingC, C.uint64_t(maxSteps), &options, &degraded, &raw)
		}
		return C.sidereon_orbit_source_steps_from_sp3(sourceC.sp3, sourceC.sat_id, &samplingC, C.uint64_t(maxSteps), &raw)
	})
	defer withCThread(func() { C.sidereon_orbit_source_steps_free(raw) })
	if err != nil {
		return nil, 0, err
	}
	var steps []OrbitSourceStep
	err = withCThreadError(func() error {
		rows, err := copyRowsLocked("orbit source steps", func(out *C.SidereonOrbitSourceStep, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_orbit_source_steps_values(raw, out, length, written, required)
		})
		if err != nil {
			return err
		}
		steps = make([]OrbitSourceStep, len(rows))
		for i, row := range rows {
			steps[i] = OrbitSourceStep{Epoch: reducedEpochFromC(row.epoch), Kind: uint32(row.kind), PositionECEFM: vector3FromC(row.position_ecef_m)}
			if row.kind == C.SIDEREON_ORBIT_SOURCE_STEP_KIND_POSITION {
				continue
			}
			steps[i].Error, err = copyNativeBytesLocked("orbit source step error", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_orbit_source_steps_error_payload(raw, C.size_t(i), out, length, written, required)
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return steps, uint32(degraded), nil
}
