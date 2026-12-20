package native

type IGSERPEvalOptions struct {
	RestoreZonalTides bool
	Extrapolate       bool
}

type IGSERPValue struct {
	MJDUTC             float64
	XpRad              float64
	YpRad              float64
	UT1MinusUTCS       float64
	UT1MinusTAIS       float64
	LODSD              float64
	XprRadD            float64
	YprRadD            float64
	HasXpr             bool
	HasYpr             bool
	Extrapolated       bool
	ZonalTidesRestored bool
}
