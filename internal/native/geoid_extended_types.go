package native

const (
	GeoidInterpolationBilinearValue          uint32 = 0
	GeoidInterpolationBilinearPROJFusedValue uint32 = 1
	GeoidInterpolationNGSBiquadraticValue    uint32 = 2
	GeoidInterpolationNGSINTGSplineValue     uint32 = 3

	GeoidLengthUnitMetersValue       uint32 = 0
	GeoidLengthUnitMillimetersValue  uint32 = 1
	GeoidLengthUnitCentimetersValue  uint32 = 2
	GeoidLengthUnitFeetValue         uint32 = 3
	GeoidLengthUnitUSSurveyFeetValue uint32 = 4

	GeoidReferenceFieldReferenceFrameValue     uint32 = 0
	GeoidReferenceFieldVerticalDatumValue      uint32 = 1
	GeoidReferenceFieldModelNameValue          uint32 = 2
	GeoidReferenceFieldModelYearValue          uint32 = 3
	GeoidReferenceFieldReferenceEllipsoidValue uint32 = 4
	GeoidReferenceFieldTideSystemValue         uint32 = 5
	GeoidReferenceFieldEPSGCodeValue           uint32 = 6

	GeoidGridRegistrationNodeCenteredValue uint32 = 0
	GeoidGridRegistrationCellCenteredValue uint32 = 1

	GeoidGridRowOrderSouthToNorthValue uint32 = 0
	GeoidGridRowOrderNorthToSouthValue uint32 = 1

	GeoidQueryKindUndulationValue        uint32 = 0
	GeoidQueryKindOrthometricHeightValue uint32 = 1
	GeoidQueryKindEllipsoidalHeightValue uint32 = 2
)

type GeoidReference struct {
	ReferenceFrame          string
	VerticalDatum           string
	ModelName               string
	ModelYear               string
	ReferenceEllipsoid      string
	TideSystem              string
	EPSGCode                string
	PrescribedInterpolation *uint32
}

type GeoidGridSpec struct {
	LatMinDeg    float64
	LonMinDeg    float64
	DLatDeg      float64
	DLonDeg      float64
	NLat         uint32
	NLon         uint32
	Registration uint32
	RowOrder     uint32
	Unit         uint32
	HasNoData    bool
	NoData       float64
	Reference    *GeoidReference
}

type GeoidQuery struct {
	Kind            uint32
	Method          uint32
	Latitude        float64
	Longitude       float64
	HeightM         float64
	CoordinateFrame string
	Degrees         bool
	AllowGap        bool
}

type GeoidQueryResult struct {
	HasValue bool
	ValueM   float64
}
