package native

// LeapSecondExpiration tells whether a leap second file has expired at a date.
type LeapSecondExpiration struct {
	State                   uint32
	ExpiresMJD, DaysExpired int32
}

// PolarMotionSample has the coordinates of the pole at an epoch.
type PolarMotionSample struct {
	EpochTDBSeconds, XpRad, YpRad float64
}

// ZonalTideCorrection is the part of the zonal tides in the rotation of the Earth.
type ZonalTideCorrection struct {
	UT1S, LODSPerDay, RotationRateRadPerS float64
}
