package native

type GeodesicPolygonOptions struct {
	Reverse    bool
	SignedArea bool
}

type GeodesicPolygonResult struct {
	Vertices   uint64
	PerimeterM float64
	HasArea    bool
	AreaM2     float64
}

type GeodesicPolygonWithHolesResult struct {
	ExteriorAreaM2 float64
	HolesAreaM2    float64
	AreaM2         float64
	PerimeterM     float64
	HoleCount      uint64
}
