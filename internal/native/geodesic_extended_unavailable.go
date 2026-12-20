//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type GeodesicEllipsoid struct{}
type GeodesicPolygon struct{}

func NewGeodesicEllipsoid(float64, float64) (*GeodesicEllipsoid, error) { return nil, unavailable() }
func (*GeodesicEllipsoid) Close() error                                 { return nil }
func (*GeodesicEllipsoid) Direct(float64, float64, float64, float64) ([8]float64, error) {
	return [8]float64{}, unavailable()
}
func (*GeodesicEllipsoid) Inverse(float64, float64, float64, float64) ([7]float64, error) {
	return [7]float64{}, unavailable()
}

func NewGeodesicPolygon(*GeodesicEllipsoid, bool) (*GeodesicPolygon, error) {
	return nil, unavailable()
}
func (*GeodesicPolygon) Close() error                    { return nil }
func (*GeodesicPolygon) AddPoint(float64, float64) error { return unavailable() }
func (*GeodesicPolygon) AddEdge(float64, float64) error  { return unavailable() }
func (*GeodesicPolygon) Compute(*GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	return GeodesicPolygonResult{}, unavailable()
}
func (*GeodesicPolygon) TestPoint(float64, float64, *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	return GeodesicPolygonResult{}, unavailable()
}
func (*GeodesicPolygon) TestEdge(float64, float64, *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	return GeodesicPolygonResult{}, unavailable()
}
func GeodesicPolygonWithHolesAreaPerimeter(*GeodesicEllipsoid, [][2]float64, [][][2]float64, *GeodesicPolygonOptions) (GeodesicPolygonWithHolesResult, error) {
	return GeodesicPolygonWithHolesResult{}, unavailable()
}
