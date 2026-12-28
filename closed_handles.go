package sidereon

import (
	"fmt"
)

// A list of handles is checked before the first of them is used. The error names the
// argument and the index of a closed one.

type closable interface {
	comparable
	closed() bool
}

func refuseClosed[T closable](argument string, values []T) error {
	for i, value := range values {
		if value.closed() {
			return fmt.Errorf("%s[%d]: %w", argument, i, ErrClosed)
		}
	}
	return nil
}

// refuseClosedField does the same for a handle that an element of a list may state.
func refuseClosedField[E any, T closable](argument, field string, values []E, handle func(*E) T) error {
	var none T
	for i := range values {
		if value := handle(&values[i]); value != none && value.closed() {
			return fmt.Errorf("%s[%d]%s: %w", argument, i, field, ErrClosed)
		}
	}
	return nil
}

// refuseClosedForces does the same for a list of forces.
func refuseClosedForces(argument string, forces []Force) error {
	return refuseClosed(argument, orbitMap(forces, func(force Force) *ForceModel {
		return &ForceModel{handle: nativeForceHandle(force)}
	}))
}

// needed makes a handle that is not stated a closed one.
func needed[T any](handle *T) *T {
	if handle == nil {
		return new(T)
	}
	return handle
}

func closedHandle[T interface {
	comparable
	Closed() bool
}](handle T) bool {
	var none T
	return handle == none || handle.Closed()
}

func (value *TLE) closed() bool             { return value == nil || closedHandle(value.handle) }
func (value *SP3) closed() bool             { return value == nil || closedHandle(value.handle) }
func (value *SPK) closed() bool             { return value == nil || closedHandle(value.handle) }
func (value *IONEX) closed() bool           { return value == nil || closedHandle(value.handle) }
func (value *GNSSAttitudeLaw) closed() bool { return value == nil || closedHandle(value.handle) }
func (value *OrbitAttitudeTrajectory) closed() bool {
	return value == nil || closedHandle(value.handle)
}
func (value *SGP4Satellite) closed() bool      { return value == nil || closedHandle(value.handle) }
func (value *OMM) closed() bool                { return value == nil || closedHandle(value.handle) }
func (value *SBASIonoGrid) closed() bool       { return value == nil || closedHandle(value.handle) }
func (value *ExactEpoch) closed() bool         { return value == nil || closedHandle(value.handle) }
func (value *SSRPhaseContinuity) closed() bool { return value == nil || closedHandle(value.handle) }
func (value *ForceModel) closed() bool         { return value == nil || closedHandle(value.handle) }
