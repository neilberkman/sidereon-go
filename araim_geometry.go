package sidereon

import "sidereon.dev/go/v4/internal/native"

// ARAIMGeometryFromSolution forms the geometry for ARAIM from a finished position
// solution: the lines of sight from its position to its satellites at the receive
// time tRxJ2000S, in seconds since J2000, over the ephemeris source it was solved
// with. The second result tells whether a satellite position read UT1 outside the
// UT1 table, and on which side.
func ARAIMGeometryFromSolution(solution *SPPSolutionHandle, source EphemerisSource, tRxJ2000S float64) (ARAIMGeometry, UT1DegradeReason, error) {
	if solution == nil || solution.handle == nil {
		return ARAIMGeometry{}, 0, ErrClosed
	}
	src, err := nativeSource(source)
	if err != nil {
		return ARAIMGeometry{}, 0, err
	}
	value, degradation, err := native.AraimGeometryFromSppSolution(solution.handle, src, tRxJ2000S)
	if err != nil {
		return ARAIMGeometry{}, 0, publicError(err)
	}
	geometry := ARAIMGeometry{Rows: make([]ARAIMRow, len(value.Rows)), Receiver: Geodetic(value.Receiver), ClockSystems: value.ClockSystems}
	for i, row := range value.Rows {
		geometry.Rows[i] = ARAIMRow{SatelliteID: row.SatelliteID, LineOfSight: LineOfSight(row.LineOfSight), System: row.System, ElevationRad: row.ElevationRad}
	}
	return geometry, UT1DegradeReason(degradation), nil
}

// ARAIMFaultHypothesis is one fault mode that ARAIM monitors, before a protection
// level is formed.
type ARAIMFaultHypothesis struct {
	// ExcludedSatellites are the satellites that the mode takes out.
	ExcludedSatellites []string
	// HasExcludedConstellation reports whether the mode takes out a whole
	// constellation, ExcludedConstellation.
	HasExcludedConstellation bool
	ExcludedConstellation    uint32
	// Prior is the prior probability of the mode.
	Prior float64
}

// EnumerateARAIMFaultModes lists the fault modes that ARAIM monitors for a
// geometry, with their prior probabilities and without a protection level. The
// first one takes out nothing. The limits of the inputs are those of RunARAIM.
func EnumerateARAIMFaultModes(geometry ARAIMGeometry, ism ARAIMISM, allocation ARAIMAllocation) ([]ARAIMFaultHypothesis, error) {
	if allocation.MaxFaultOrder < 0 {
		return nil, invalidArgument("maximum fault order must not be negative")
	}
	if err := checkModes(anyUse, allocation); err != nil {
		return nil, err
	}
	values, err := native.EnumerateAraimFaultModes(nativeARAIMGeometry(geometry), nativeARAIMISM(ism), nativeARAIMAllocation(allocation))
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]ARAIMFaultHypothesis, len(values))
	for i, value := range values {
		result[i] = ARAIMFaultHypothesis(value)
	}
	return result, nil
}
