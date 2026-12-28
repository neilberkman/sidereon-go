package native

import (
	"time"
)

// SunElevationOptions selects a search for crossings of an elevation by the Sun.
type SunElevationOptions struct {
	ElevationThresholdDeg, StepSeconds, TimeToleranceSeconds float64
}

// SunElevationCrossing is one crossing.
type SunElevationCrossing struct {
	Time         time.Time
	Kind         uint32
	ElevationDeg float64
}

// TopocentricApparent is the apparent direction of a body at a station.
type TopocentricApparent struct {
	RightAscensionDeg, DeclinationDeg, DistanceKm, HourAngleDeg, AltitudeDeg float64
}
