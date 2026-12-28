package native

// VisibilityOutcome is the visibility of one satellite of a list. Satellite is there
// where Code states a visible one, and Error where it states a failed one.
type VisibilityOutcome struct {
	Code      uint32
	Satellite VisibleSatellite
	Error     []byte
}

// StationCoverage is the coverage of one station.
type StationCoverage struct {
	Visible, Failed    int
	HasMaxElevationDeg bool
	MaxElevationDeg    float64
}
