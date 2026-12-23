package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// GeoidInterpolation selects the vertical-grid interpolation method for checked geoid queries.
type GeoidInterpolation uint32

const (
	// GeoidInterpolationBilinear selects standard bilinear grid interpolation.
	GeoidInterpolationBilinear GeoidInterpolation = GeoidInterpolation(native.GeoidInterpolationBilinearValue)
	// GeoidInterpolationBilinearPROJFused selects PROJ-compatible fused multiply-add bilinear interpolation.
	GeoidInterpolationBilinearPROJFused GeoidInterpolation = GeoidInterpolation(native.GeoidInterpolationBilinearPROJFusedValue)
	// GeoidInterpolationNGSBiquadratic selects NOAA NGS nine-point biquadratic interpolation.
	GeoidInterpolationNGSBiquadratic GeoidInterpolation = GeoidInterpolation(native.GeoidInterpolationNGSBiquadraticValue)
	// GeoidInterpolationNGSINTGSpline selects NOAA NGS INTG natural bicubic spline interpolation.
	GeoidInterpolationNGSINTGSpline GeoidInterpolation = GeoidInterpolation(native.GeoidInterpolationNGSINTGSplineValue)
)

// GeoidLengthUnit selects the undulation length unit of a regional geoid file or sample array.
type GeoidLengthUnit uint32

const (
	// GeoidLengthUnitMeters represents undulations in metres.
	GeoidLengthUnitMeters GeoidLengthUnit = GeoidLengthUnit(native.GeoidLengthUnitMetersValue)
	// GeoidLengthUnitMillimeters represents undulations in millimetres.
	GeoidLengthUnitMillimeters GeoidLengthUnit = GeoidLengthUnit(native.GeoidLengthUnitMillimetersValue)
	// GeoidLengthUnitCentimeters represents undulations in centimetres.
	GeoidLengthUnitCentimeters GeoidLengthUnit = GeoidLengthUnit(native.GeoidLengthUnitCentimetersValue)
	// GeoidLengthUnitFeet represents undulations in international feet.
	GeoidLengthUnitFeet GeoidLengthUnit = GeoidLengthUnit(native.GeoidLengthUnitFeetValue)
	// GeoidLengthUnitUSSurveyFeet represents undulations in US survey feet.
	GeoidLengthUnitUSSurveyFeet GeoidLengthUnit = GeoidLengthUnit(native.GeoidLengthUnitUSSurveyFeetValue)
)

// GeoidReferenceField identifies one UTF-8 metadata text field carried by a GeoidGrid.
type GeoidReferenceField uint32

const (
	// GeoidReferenceFieldReferenceFrame selects the horizontal/geometric reference frame label.
	GeoidReferenceFieldReferenceFrame GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldReferenceFrameValue)
	// GeoidReferenceFieldVerticalDatum selects the vertical datum label.
	GeoidReferenceFieldVerticalDatum GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldVerticalDatumValue)
	// GeoidReferenceFieldModelName selects the geoid model name.
	GeoidReferenceFieldModelName GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldModelNameValue)
	// GeoidReferenceFieldModelYear selects the geoid model year label.
	GeoidReferenceFieldModelYear GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldModelYearValue)
	// GeoidReferenceFieldReferenceEllipsoid selects the reference ellipsoid label.
	GeoidReferenceFieldReferenceEllipsoid GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldReferenceEllipsoidValue)
	// GeoidReferenceFieldTideSystem selects the permanent tide system label.
	GeoidReferenceFieldTideSystem GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldTideSystemValue)
	// GeoidReferenceFieldEPSGCode selects the EPSG code label.
	GeoidReferenceFieldEPSGCode GeoidReferenceField = GeoidReferenceField(native.GeoidReferenceFieldEPSGCodeValue)
)

// GeoidGridRegistration selects whether sample coordinates name grid nodes or cell centres.
type GeoidGridRegistration uint32

const (
	// GeoidGridNodeCentered places samples on grid nodes starting at LatMinDeg, LonMinDeg.
	GeoidGridNodeCentered GeoidGridRegistration = GeoidGridRegistration(native.GeoidGridRegistrationNodeCenteredValue)
	// GeoidGridCellCentered places samples at cell centres offset by half a grid step.
	GeoidGridCellCentered GeoidGridRegistration = GeoidGridRegistration(native.GeoidGridRegistrationCellCenteredValue)
)

// GeoidGridRowOrder selects the latitude ordering of caller-supplied geoid sample rows.
type GeoidGridRowOrder uint32

const (
	// GeoidGridSouthToNorth orders rows from southern boundary to northern boundary.
	GeoidGridSouthToNorth GeoidGridRowOrder = GeoidGridRowOrder(native.GeoidGridRowOrderSouthToNorthValue)
	// GeoidGridNorthToSouth orders rows from northern boundary to southern boundary.
	GeoidGridNorthToSouth GeoidGridRowOrder = GeoidGridRowOrder(native.GeoidGridRowOrderNorthToSouthValue)
)

// GeoidQueryKind selects whether GeoidGrid.Query evaluates undulation, orthometric height, or ellipsoidal height.
type GeoidQueryKind uint32

const (
	// GeoidQueryUndulation evaluates geoid undulation N in metres.
	GeoidQueryUndulation GeoidQueryKind = GeoidQueryKind(native.GeoidQueryKindUndulationValue)
	// GeoidQueryOrthometricHeight converts ellipsoidal height to orthometric height in metres.
	GeoidQueryOrthometricHeight GeoidQueryKind = GeoidQueryKind(native.GeoidQueryKindOrthometricHeightValue)
	// GeoidQueryEllipsoidalHeight converts orthometric height to ellipsoidal height in metres.
	GeoidQueryEllipsoidalHeight GeoidQueryKind = GeoidQueryKind(native.GeoidQueryKindEllipsoidalHeightValue)
)

// GeoidReference describes datum, reference frame, and optional provenance metadata attached to a GeoidGrid.
type GeoidReference struct {
	// ReferenceFrame names the horizontal reference frame (empty means unspecified).
	ReferenceFrame string
	// VerticalDatum names the vertical datum (empty means unspecified).
	VerticalDatum string
	// ModelName names the geoid model when present.
	ModelName string
	// ModelYear records the model publication year when present.
	ModelYear string
	// ReferenceEllipsoid names the reference ellipsoid when present.
	ReferenceEllipsoid string
	// TideSystem names the permanent tide system when present.
	TideSystem string
	// EPSGCode records an EPSG authority code when present.
	EPSGCode string
	// PrescribedInterpolation optionally records the format's recommended interpolation method.
	PrescribedInterpolation *GeoidInterpolation
}

// GeoidGridSpec describes origin, spacing, layout, units, no-data masking, and metadata for GeoidGridFromSamples.
type GeoidGridSpec struct {
	// LatMinDeg is the southern grid origin latitude in degrees.
	LatMinDeg float64
	// LonMinDeg is the western grid origin longitude in degrees.
	LonMinDeg float64
	// DLatDeg is the latitude step in degrees.
	DLatDeg float64
	// DLonDeg is the longitude step in degrees.
	DLonDeg float64
	// NLat is the number of latitude rows.
	NLat uint32
	// NLon is the number of longitude columns.
	NLon uint32
	// Registration selects node-centred or cell-centred grid coordinates.
	Registration GeoidGridRegistration
	// RowOrder selects south-to-north or north-to-south row ordering.
	RowOrder GeoidGridRowOrder
	// Unit selects the length unit of the supplied sample values and NoData sentinel.
	Unit GeoidLengthUnit
	// HasNoData enables no-data masking using NoData when true.
	HasNoData bool
	// NoData is the sentinel value in source units when HasNoData is true.
	NoData float64
	// Reference optionally attaches datum and reference-frame metadata to the grid.
	Reference *GeoidReference
}

// GeoidQuery configures one checked interpolation or frame-checked height conversion on a GeoidGrid.
type GeoidQuery struct {
	// Kind selects undulation, orthometric height, or ellipsoidal height.
	Kind GeoidQueryKind
	// Method selects the interpolation algorithm.
	Method GeoidInterpolation
	// Latitude is the query latitude in degrees when Degrees is true, or radians otherwise.
	Latitude float64
	// Longitude is the query longitude in degrees when Degrees is true, or radians otherwise.
	Longitude float64
	// HeightM is the input height in metres for orthometric or ellipsoidal height conversions.
	HeightM float64
	// CoordinateFrame names the coordinate reference frame for frame-checked height conversions (empty means unspecified; must be empty for GeoidQueryUndulation).
	CoordinateFrame string
	// Degrees selects degree inputs when true and radian inputs when false.
	Degrees bool
	// AllowGap reports masked no-data stencils as a successful result with HasValue false when true.
	AllowGap bool
}

// GeoidQueryResult holds the value returned by GeoidGrid.Query.
type GeoidQueryResult struct {
	// HasValue is true when interpolation succeeded and false when AllowGap reported a masked no-data gap.
	HasValue bool
	// ValueM is the computed undulation or height in metres when HasValue is true.
	ValueM float64
}

func nativeGeoidReference(ref *GeoidReference) *native.GeoidReference {
	if ref == nil {
		return nil
	}
	out := &native.GeoidReference{
		ReferenceFrame:     ref.ReferenceFrame,
		VerticalDatum:      ref.VerticalDatum,
		ModelName:          ref.ModelName,
		ModelYear:          ref.ModelYear,
		ReferenceEllipsoid: ref.ReferenceEllipsoid,
		TideSystem:         ref.TideSystem,
		EPSGCode:           ref.EPSGCode,
	}
	if ref.PrescribedInterpolation != nil {
		v := uint32(*ref.PrescribedInterpolation)
		out.PrescribedInterpolation = &v
	}
	return out
}

// GeoidGridFromPROJGTX parses a regional or global PROJ/NOAA GTX grid in the supplied length unit.
func GeoidGridFromPROJGTX(data []byte, unit GeoidLengthUnit) (*GeoidGrid, error) {
	value, err := native.GeoidGridFromPROJGTX(data, uint32(unit))
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromNGSBin parses a NOAA NGS GEOID18/GEOID12B binary grid in either byte order.
// Passing nil reference uses the format's default metadata.
func GeoidGridFromNGSBin(data []byte, reference *GeoidReference) (*GeoidGrid, error) {
	value, err := native.GeoidGridFromNGSBin(data, nativeGeoidReference(reference))
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromISG parses an ISG 2.0 text grid and its header metadata from bytes.
func GeoidGridFromISG(data []byte) (*GeoidGrid, error) {
	value, err := native.GeoidGridFromISG(data)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// GeoidGridFromSamples constructs a node- or cell-centred GeoidGrid from caller-provided samples.
func GeoidGridFromSamples(spec GeoidGridSpec, values []float64) (*GeoidGrid, error) {
	spec = stated(spec)
	value, err := native.GeoidGridFromSamples(native.GeoidGridSpec{
		LatMinDeg:    spec.LatMinDeg,
		LonMinDeg:    spec.LonMinDeg,
		DLatDeg:      spec.DLatDeg,
		DLonDeg:      spec.DLonDeg,
		NLat:         spec.NLat,
		NLon:         spec.NLon,
		Registration: uint32(spec.Registration),
		RowOrder:     uint32(spec.RowOrder),
		Unit:         uint32(spec.Unit),
		HasNoData:    spec.HasNoData,
		NoData:       spec.NoData,
		Reference:    nativeGeoidReference(spec.Reference),
	}, values)
	if err != nil {
		return nil, publicError(err)
	}
	if value == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{native: value}, nil
}

// SetReference attaches or replaces datum and reference-frame metadata on the grid.
// Passing nil resets the grid metadata to unspecified.
func (g *GeoidGrid) SetReference(reference *GeoidReference) error {
	if g == nil || g.native == nil {
		return ErrClosed
	}
	return publicError(g.native.SetReference(nativeGeoidReference(reference)))
}

// CheckFrameCompatibility checks whether coordinateFrame is compatible with the grid's recorded reference frame.
// Passing an empty string selects an unspecified coordinate frame.
func (g *GeoidGrid) CheckFrameCompatibility(coordinateFrame string) error {
	if g == nil || g.native == nil {
		return ErrClosed
	}
	return publicError(g.native.CheckFrameCompatibility(coordinateFrame))
}

// ReferenceText returns one UTF-8 reference metadata label from the grid, or the empty string when absent.
func (g *GeoidGrid) ReferenceText(field GeoidReferenceField) (string, error) {
	if g == nil || g.native == nil {
		return "", ErrClosed
	}
	value, err := g.native.ReferenceText(uint32(field))
	return value, publicError(err)
}

// PrescribedInterpolation returns the grid's prescribed interpolation method and whether one is declared.
func (g *GeoidGrid) PrescribedInterpolation() (GeoidInterpolation, bool, error) {
	if g == nil || g.native == nil {
		return 0, false, ErrClosed
	}
	value, ok, err := g.native.PrescribedInterpolation()
	return GeoidInterpolation(value), ok, publicError(err)
}

// Reference reads all metadata labels and any prescribed interpolation from the grid atomically under one read lock.
func (g *GeoidGrid) Reference() (GeoidReference, error) {
	if g == nil || g.native == nil {
		return GeoidReference{}, ErrClosed
	}
	raw, err := g.native.Reference()
	if err != nil {
		return GeoidReference{}, publicError(err)
	}
	out := GeoidReference{
		ReferenceFrame:     raw.ReferenceFrame,
		VerticalDatum:      raw.VerticalDatum,
		ModelName:          raw.ModelName,
		ModelYear:          raw.ModelYear,
		ReferenceEllipsoid: raw.ReferenceEllipsoid,
		TideSystem:         raw.TideSystem,
		EPSGCode:           raw.EPSGCode,
	}
	if raw.PrescribedInterpolation != nil {
		interp := GeoidInterpolation(*raw.PrescribedInterpolation)
		out.PrescribedInterpolation = &interp
	}
	return out, nil
}

// Query evaluates checked undulation interpolation or frame-checked height conversion on the grid.
func (g *GeoidGrid) Query(query GeoidQuery) (GeoidQueryResult, error) {
	if g == nil || g.native == nil {
		return GeoidQueryResult{}, ErrClosed
	}
	if err := checkModes(anyUse, query); err != nil {
		return GeoidQueryResult{}, err
	}
	v, err := g.native.Query(native.GeoidQuery{
		Kind:            uint32(query.Kind),
		Method:          uint32(query.Method),
		Latitude:        query.Latitude,
		Longitude:       query.Longitude,
		HeightM:         query.HeightM,
		CoordinateFrame: query.CoordinateFrame,
		Degrees:         query.Degrees,
		AllowGap:        query.AllowGap,
	})
	return GeoidQueryResult{HasValue: v.HasValue, ValueM: v.ValueM}, publicError(err)
}
