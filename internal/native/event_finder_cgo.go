//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>

extern int32_t sidereonGoScalarOfTime(void *, double, double *);
extern int32_t sidereonGoStateOfTime(void *, double, _Bool *);

static inline SidereonScalarTimeFunction go_scalar_of_time(void) {
	return (SidereonScalarTimeFunction)sidereonGoScalarOfTime;
}
static inline SidereonStateTimeFunction go_state_of_time(void) {
	return (SidereonStateTimeFunction)sidereonGoStateOfTime;
}
*/
import "C"

import (
	"unsafe"
)

const (
	EventRisingValue  uint32 = C.SIDEREON_EVENT_CROSSING_DIRECTION_RISING
	EventFallingValue uint32 = C.SIDEREON_EVENT_CROSSING_DIRECTION_FALLING
	EventMaximumValue uint32 = C.SIDEREON_EVENT_EXTREMUM_KIND_MAXIMUM
	EventMinimumValue uint32 = C.SIDEREON_EVENT_EXTREMUM_KIND_MINIMUM
)

//export sidereonGoScalarOfTime
func sidereonGoScalarOfTime(data unsafe.Pointer, time C.double, out *C.double) C.int32_t {
	call := callerFunctionOf(data)
	return call.run(func() error {
		value, err := call.function.(func(float64) (float64, error))(float64(time))
		*out = C.double(value)
		return err
	})
}

//export sidereonGoStateOfTime
func sidereonGoStateOfTime(data unsafe.Pointer, time C.double, out *C.bool) C.int32_t {
	call := callerFunctionOf(data)
	return call.run(func() error {
		value, err := call.function.(func(float64) (bool, error))(float64(time))
		*out = C.bool(value)
		return err
	})
}

func eventWindowC(window EventWindow) C.SidereonEventWindow {
	return C.SidereonEventWindow{start_s: C.double(window.StartS), end_s: C.double(window.EndS), step_s: C.double(window.StepS), time_tolerance_s: C.double(window.TimeToleranceS)}
}

// foundEvents reads the rows of a search with a function of the caller.
func foundEvents[T any](label string, function any, call func(data unsafe.Pointer, out *T, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus) (rows []T, err error) {
	err = withCallerFunction(function, func(data unsafe.Pointer) error {
		return withCThreadError(func() error {
			var err error
			rows, err = searchedRowsLocked(label, func(out *T, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus { return call(data, out, n, w, r) })
			return err
		})
	})
	return rows, err
}

func FindEventCrossings(function func(float64) (float64, error), window EventWindow, threshold float64) ([]EventCrossing, error) {
	input := eventWindowC(window)
	rows, err := foundEvents("event crossings", function, func(data unsafe.Pointer, out *C.SidereonEventCrossing, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_event_find_crossings(C.go_scalar_of_time(), data, &input, C.double(threshold), out, n, w, r)
	})
	return orbitMap(rows, func(row C.SidereonEventCrossing) EventCrossing {
		return EventCrossing{TimeS: float64(row.time_s), Value: float64(row.value), Direction: uint32(row.direction)}
	}), err
}

func FindEventExtrema(function func(float64) (float64, error), window EventWindow) ([]EventExtremum, error) {
	input := eventWindowC(window)
	rows, err := foundEvents("event extrema", function, func(data unsafe.Pointer, out *C.SidereonEventExtremum, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_event_find_extrema(C.go_scalar_of_time(), data, &input, out, n, w, r)
	})
	return orbitMap(rows, func(row C.SidereonEventExtremum) EventExtremum {
		return EventExtremum{TimeS: float64(row.time_s), Value: float64(row.value), Kind: uint32(row.kind)}
	}), err
}

func FindEventStateChanges(function func(float64) (bool, error), window EventWindow) ([]EventStateChange, error) {
	input := eventWindowC(window)
	rows, err := foundEvents("event state changes", function, func(data unsafe.Pointer, out *C.SidereonEventStateChange, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_event_find_state_changes(C.go_state_of_time(), data, &input, out, n, w, r)
	})
	return orbitMap(rows, func(row C.SidereonEventStateChange) EventStateChange {
		return EventStateChange{TimeS: float64(row.time_s), PreviousState: bool(row.previous_state), NextState: bool(row.next_state)}
	}), err
}

func EventSignChangeBracketed(low, high float64) (bool, error) {
	var out C.bool
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_event_sign_change_bracketed(C.double(low), C.double(high), &out)
	})
	return bool(out), err
}

func BisectEvent(function func(float64) (float64, error), lowS, highS, timeToleranceS float64) (float64, error) {
	var out C.double
	err := withCallerFunction(function, func(data unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_event_bisect(C.go_scalar_of_time(), data, C.double(lowS), C.double(highS), C.double(timeToleranceS), &out)
		})
	})
	return float64(out), err
}

func BisectEventIterations(function func(float64) (float64, error), lowS, highS float64, iterations int) (float64, error) {
	count, err := cSize(iterations, "iterations")
	if err != nil {
		return 0, err
	}
	var out C.double
	err = withCallerFunction(function, func(data unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_event_bisect_iterations(C.go_scalar_of_time(), data, C.double(lowS), C.double(highS), count, &out)
		})
	})
	return float64(out), err
}
