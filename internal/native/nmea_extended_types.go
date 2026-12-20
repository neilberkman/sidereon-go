package native

type NMEAParseOptions struct {
	AllowProprietary bool
	RequireChecksum  bool
}

type NMEAVTGWriteOptions struct {
	Talker            string
	CourseTrueDeg     *float64
	CourseMagneticDeg *float64
	SpeedKn           *float64
	SpeedKMH          *float64
	FAAMode           byte
}

type NMEAGSTWriteOptions struct {
	Talker            string
	Time              *string
	RMSRangeResidualM *float64
	SemiMajorErrorM   *float64
	SemiMinorErrorM   *float64
	OrientationDeg    *float64
	LatitudeSigmaM    *float64
	LongitudeSigmaM   *float64
	AltitudeSigmaM    *float64
}
