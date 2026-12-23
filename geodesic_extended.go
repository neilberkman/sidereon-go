package sidereon

import "sidereon.dev/go/v4/internal/native"

// GeodesicEllipsoid owns a Karney geodesic ellipsoid handle with equatorial
// radius and flattening. Read methods may run concurrently. Close is
// idempotent. The handle must not be copied after first use.
type GeodesicEllipsoid struct {
	_      noCopy
	native *native.GeodesicEllipsoid
}

// NewGeodesicEllipsoid constructs a Karney geodesic ellipsoid from equatorial
// radius in metres and flattening. Zero flattening selects a sphere; negative
// flattening selects a prolate ellipsoid.
func NewGeodesicEllipsoid(radiusM, flattening float64) (*GeodesicEllipsoid, error) {
	handle, err := native.NewGeodesicEllipsoid(radiusM, flattening)
	if err != nil {
		return nil, publicError(err)
	}
	return &GeodesicEllipsoid{native: handle}, nil
}

// Close releases the native ellipsoid handle and is idempotent.
func (e *GeodesicEllipsoid) Close() error {
	if e == nil || e.native == nil {
		return nil
	}
	return publicError(e.native.Close())
}

// Direct solves the detailed direct geodesic problem on this ellipsoid.
func (e *GeodesicEllipsoid) Direct(latitudeDeg, longitudeDeg, azimuthDeg, distanceM float64) (GeodesicDirectDetailedResult, error) {
	if e == nil || e.native == nil {
		return GeodesicDirectDetailedResult{}, ErrClosed
	}
	d, err := e.native.Direct(latitudeDeg, longitudeDeg, azimuthDeg, distanceM)
	if err != nil {
		return GeodesicDirectDetailedResult{}, publicError(err)
	}
	return GeodesicDirectDetailedResult{
		GeodesicDirectResult: GeodesicDirectResult{LatitudeDeg: d[0], LongitudeDeg: d[1], FinalAzimuthDeg: d[2]},
		DistanceM:            d[3],
		AuxiliaryArcDeg:      d[4],
		ReducedLengthM:       d[5],
		Scale12:              d[6],
		Scale21:              d[7],
	}, nil
}

// Inverse solves the detailed inverse geodesic problem on this ellipsoid.
func (e *GeodesicEllipsoid) Inverse(latitude1Deg, longitude1Deg, latitude2Deg, longitude2Deg float64) (GeodesicInverseDetailedResult, error) {
	if e == nil || e.native == nil {
		return GeodesicInverseDetailedResult{}, ErrClosed
	}
	d, err := e.native.Inverse(latitude1Deg, longitude1Deg, latitude2Deg, longitude2Deg)
	if err != nil {
		return GeodesicInverseDetailedResult{}, publicError(err)
	}
	return GeodesicInverseDetailedResult{
		GeodesicInverseResult: GeodesicInverseResult{DistanceM: d[0], InitialAzimuthDeg: d[1], FinalAzimuthDeg: d[2]},
		AuxiliaryArcDeg:       d[3],
		ReducedLengthM:        d[4],
		Scale12:               d[5],
		Scale21:               d[6],
	}, nil
}

// GeodesicPolygonOptions controls area sign and traversal orientation for geodesic polygons.
type GeodesicPolygonOptions struct {
	// Reverse treats clockwise traversal as positive when true (default false counts counter-clockwise as positive).
	Reverse bool
	// SignedArea reduces polygon area to (-A0/2, A0/2] when true or [0, A0) when false.
	SignedArea bool
	// HasSignedArea reports that SignedArea is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasSignedArea bool
}

// DefaultGeodesicPolygonOptions returns counter-clockwise, signed-area polygon options matching a nil options pointer.
func DefaultGeodesicPolygonOptions() GeodesicPolygonOptions {
	value, err := native.GeodesicPolygonOptionsInit()
	if err != nil {
		panic(publicError(err))
	}
	return GeodesicPolygonOptions{Reverse: value.Reverse, HasSignedArea: true, SignedArea: value.SignedArea}
}

// GeodesicPolygonResult holds vertex count, perimeter in metres, and optional closed area in square metres.
type GeodesicPolygonResult struct {
	// Vertices is the number of accumulated vertices (including a tentative vertex for TestPoint/TestEdge).
	Vertices uint64
	// PerimeterM is the accumulated perimeter or polyline length in metres.
	PerimeterM float64
	// HasArea is true for a closed polygon and false for an open polyline.
	HasArea bool
	// AreaM2 is the geodesic polygon area in square metres when HasArea is true.
	AreaM2 float64
}

// GeodesicPolygonWithHolesResult holds exterior, hole, and net area in square metres plus total perimeter in metres.
type GeodesicPolygonWithHolesResult struct {
	// ExteriorAreaM2 is the geodesic area of the exterior ring in square metres.
	ExteriorAreaM2 float64
	// HolesAreaM2 is the summed area of all hole rings in square metres.
	HolesAreaM2 float64
	// AreaM2 is the net polygon area (exterior minus holes) in square metres.
	AreaM2 float64
	// PerimeterM is the summed perimeter of the exterior ring and all hole rings in metres.
	PerimeterM float64
	// HoleCount is the number of hole rings evaluated.
	HoleCount uint64
}

// GeodesicPolygon owns a stateful geodesic polygon or open-polyline accumulator.
// Mutating calls (AddPoint, AddEdge) and Close are serialized. The handle must
// not be copied after first use.
type GeodesicPolygon struct {
	_      noCopy
	native *native.GeodesicPolygon
}

func nativeGeodesicPolygonOptions(options *GeodesicPolygonOptions) *native.GeodesicPolygonOptions {
	options = geodesicPolygonOptionsDefaults.completePointer(options)
	if options == nil {
		return nil
	}
	return &native.GeodesicPolygonOptions{Reverse: options.Reverse, SignedArea: options.SignedArea}
}

func publicGeodesicPolygonResult(v native.GeodesicPolygonResult) GeodesicPolygonResult {
	return GeodesicPolygonResult{
		Vertices:   v.Vertices,
		PerimeterM: v.PerimeterM,
		HasArea:    v.HasArea,
		AreaM2:     v.AreaM2,
	}
}

// NewGeodesicPolygon creates a closed polygon (polyline false) or open polyline
// (polyline true) accumulator. Passing a nil ellipsoid selects WGS84.
func NewGeodesicPolygon(ellipsoid *GeodesicEllipsoid, polyline bool) (*GeodesicPolygon, error) {
	var nEll *native.GeodesicEllipsoid
	if ellipsoid != nil {
		if ellipsoid.native == nil {
			return nil, ErrClosed
		}
		nEll = ellipsoid.native
	}
	handle, err := native.NewGeodesicPolygon(nEll, polyline)
	if err != nil {
		return nil, publicError(err)
	}
	return &GeodesicPolygon{native: handle}, nil
}

// NewPolygon creates a closed polygon (polyline false) or open polyline (polyline true) on this ellipsoid.
func (e *GeodesicEllipsoid) NewPolygon(polyline bool) (*GeodesicPolygon, error) {
	if e == nil || e.native == nil {
		return nil, ErrClosed
	}
	return NewGeodesicPolygon(e, polyline)
}

// Close releases the native polygon accumulator and is idempotent.
func (p *GeodesicPolygon) Close() error {
	if p == nil || p.native == nil {
		return nil
	}
	return publicError(p.native.Close())
}

// AddPoint appends a vertex at latitude and longitude in degrees.
func (p *GeodesicPolygon) AddPoint(latitudeDeg, longitudeDeg float64) error {
	if p == nil || p.native == nil {
		return ErrClosed
	}
	return publicError(p.native.AddPoint(latitudeDeg, longitudeDeg))
}

// AddEdge advances from the current vertex along azimuthDeg in degrees for distanceM metres.
func (p *GeodesicPolygon) AddEdge(azimuthDeg, distanceM float64) error {
	if p == nil || p.native == nil {
		return ErrClosed
	}
	return publicError(p.native.AddEdge(azimuthDeg, distanceM))
}

// Compute evaluates the accumulated polygon or polyline. Passing nil options uses counter-clockwise signed area.
func (p *GeodesicPolygon) Compute(options *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	if p == nil || p.native == nil {
		return GeodesicPolygonResult{}, ErrClosed
	}
	v, err := p.native.Compute(nativeGeodesicPolygonOptions(options))
	return publicGeodesicPolygonResult(v), publicError(err)
}

// TestPoint previews appending a final vertex without modifying the accumulator.
func (p *GeodesicPolygon) TestPoint(latitudeDeg, longitudeDeg float64, options *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	if p == nil || p.native == nil {
		return GeodesicPolygonResult{}, ErrClosed
	}
	v, err := p.native.TestPoint(latitudeDeg, longitudeDeg, nativeGeodesicPolygonOptions(options))
	return publicGeodesicPolygonResult(v), publicError(err)
}

// TestEdge previews appending a final edge without modifying the accumulator.
func (p *GeodesicPolygon) TestEdge(azimuthDeg, distanceM float64, options *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	if p == nil || p.native == nil {
		return GeodesicPolygonResult{}, ErrClosed
	}
	v, err := p.native.TestEdge(azimuthDeg, distanceM, nativeGeodesicPolygonOptions(options))
	return publicGeodesicPolygonResult(v), publicError(err)
}

// GeodesicPolygonWithHolesAreaPerimeter measures an exterior ring and zero or more hole rings, each as [latDeg, lonDeg] pairs.
// Passing a nil ellipsoid selects WGS84; passing nil options uses counter-clockwise signed exterior area.
func GeodesicPolygonWithHolesAreaPerimeter(ellipsoid *GeodesicEllipsoid, exterior [][2]float64, holes [][][2]float64, options *GeodesicPolygonOptions) (GeodesicPolygonWithHolesResult, error) {
	var nEll *native.GeodesicEllipsoid
	if ellipsoid != nil {
		if ellipsoid.native == nil {
			return GeodesicPolygonWithHolesResult{}, ErrClosed
		}
		nEll = ellipsoid.native
	}
	v, err := native.GeodesicPolygonWithHolesAreaPerimeter(nEll, exterior, holes, nativeGeodesicPolygonOptions(options))
	return GeodesicPolygonWithHolesResult{
		ExteriorAreaM2: v.ExteriorAreaM2,
		HolesAreaM2:    v.HolesAreaM2,
		AreaM2:         v.AreaM2,
		PerimeterM:     v.PerimeterM,
		HoleCount:      v.HoleCount,
	}, publicError(err)
}

// PolygonWithHolesAreaPerimeter measures an exterior ring and zero or more hole rings on this ellipsoid.
func (e *GeodesicEllipsoid) PolygonWithHolesAreaPerimeter(exterior [][2]float64, holes [][][2]float64, options *GeodesicPolygonOptions) (GeodesicPolygonWithHolesResult, error) {
	if e == nil || e.native == nil {
		return GeodesicPolygonWithHolesResult{}, ErrClosed
	}
	return GeodesicPolygonWithHolesAreaPerimeter(e, exterior, holes, options)
}
