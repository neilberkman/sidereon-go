package sidereon

import "sidereon.dev/go/v4/internal/native"

// EventWindow is the window of a search for events. Its times are seconds in any scale
// that the function of the caller takes, such as TDB seconds since J2000.
type EventWindow struct {
	// StartS and EndS are the first and the last time.
	StartS, EndS float64
	// StepS is the distance of the samples, above 0. Two events between two samples are
	// not seen. A search has at most a million samples.
	StepS float64
	// TimeToleranceS is the width of the interval at which the refinement of a time
	// ends, above 0.
	TimeToleranceS float64
}

// EventCrossingDirection is the direction in which a value crosses a threshold.
type EventCrossingDirection uint32

const (
	// EventRising goes from below the threshold to it or above it.
	EventRising EventCrossingDirection = EventCrossingDirection(native.EventRisingValue)
	// EventFalling goes below the threshold.
	EventFalling EventCrossingDirection = EventCrossingDirection(native.EventFallingValue)
)

// EventExtremumKind tells a maximum from a minimum.
type EventExtremumKind uint32

const (
	// EventMaximum is a local maximum.
	EventMaximum EventExtremumKind = EventExtremumKind(native.EventMaximumValue)
	// EventMinimum is a local minimum.
	EventMinimum EventExtremumKind = EventExtremumKind(native.EventMinimumValue)
)

// EventCrossing is a crossing of a threshold.
type EventCrossing struct {
	// TimeS is the time in the scale of the window.
	TimeS float64
	// Value is the value of the function at that time.
	Value float64
	// Direction is the direction of the crossing.
	Direction EventCrossingDirection
}

// EventExtremum is a local maximum or minimum.
type EventExtremum struct {
	// TimeS is the time in the scale of the window.
	TimeS float64
	// Value is the value of the function at that time.
	Value float64
	// Kind tells a maximum from a minimum.
	Kind EventExtremumKind
}

// EventStateChange is a change of a state.
type EventStateChange struct {
	// TimeS is the time in the scale of the window.
	TimeS float64
	// PreviousState and NextState are the states before and after the change.
	PreviousState, NextState bool
}

// FindEventCrossings returns the times at which a function of the caller crosses a
// threshold. The function runs during the call, on the goroutine of the caller, and has to
// give the same value for a time again. Its error ends the search and is returned as it
// is; a value that is not finite is refused.
//
// The call holds no handle while the function runs: the function may use every handle, also
// from a goroutine that it starts.
func FindEventCrossings(function func(timeS float64) (float64, error), window EventWindow, threshold float64) ([]EventCrossing, error) {
	if function == nil {
		return nil, errNoFunction
	}
	rows, err := native.FindEventCrossings(function, native.EventWindow(window), threshold)
	return orbitMap(rows, func(row native.EventCrossing) EventCrossing {
		return EventCrossing{TimeS: row.TimeS, Value: row.Value, Direction: EventCrossingDirection(row.Direction)}
	}), publicError(err)
}

// FindEventExtrema returns the local maxima and minima of a function of the caller; the
// ends of the window are none. The rules for the function are those of FindEventCrossings.
func FindEventExtrema(function func(timeS float64) (float64, error), window EventWindow) ([]EventExtremum, error) {
	if function == nil {
		return nil, errNoFunction
	}
	rows, err := native.FindEventExtrema(function, native.EventWindow(window))
	return orbitMap(rows, func(row native.EventExtremum) EventExtremum {
		return EventExtremum{TimeS: row.TimeS, Value: row.Value, Kind: EventExtremumKind(row.Kind)}
	}), publicError(err)
}

// FindEventStateChanges returns the times at which a state of the caller changes, such as
// visible or not. The rules for the function are those of FindEventCrossings.
func FindEventStateChanges(function func(timeS float64) (bool, error), window EventWindow) ([]EventStateChange, error) {
	if function == nil {
		return nil, errNoFunction
	}
	rows, err := native.FindEventStateChanges(function, native.EventWindow(window))
	return orbitMap(rows, func(row native.EventStateChange) EventStateChange { return EventStateChange(row) }), publicError(err)
}

// EventSignChangeBracketed tells whether two values lie on opposite sides of zero, so that
// a zero lies between their times. Zero counts as positive.
func EventSignChangeBracketed(lowValue, highValue float64) (bool, error) {
	value, err := native.EventSignChangeBracketed(lowValue, highValue)
	return value, publicError(err)
}

// BisectEvent refines the time of a zero of a function of the caller until the interval is
// no wider than timeToleranceS, and returns its middle; 0 ends at neighbouring numbers.
// The values at lowS and highS have to lie on opposite sides of zero, see
// EventSignChangeBracketed. This is not checked: without a zero between them the result
// is a time next to one of the ends. The rules for the function are those of
// FindEventCrossings.
func BisectEvent(function func(timeS float64) (float64, error), lowS, highS, timeToleranceS float64) (float64, error) {
	if function == nil {
		return 0, errNoFunction
	}
	value, err := native.BisectEvent(function, lowS, highS, timeToleranceS)
	return value, publicError(err)
}

// BisectEventIterations is BisectEvent with a number of halvings in place of a tolerance.
func BisectEventIterations(function func(timeS float64) (float64, error), lowS, highS float64, iterations int) (float64, error) {
	if function == nil {
		return 0, errNoFunction
	}
	value, err := native.BisectEventIterations(function, lowS, highS, iterations)
	return value, publicError(err)
}
