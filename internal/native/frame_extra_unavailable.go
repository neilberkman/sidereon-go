//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type FrameGeodeticFromECEF struct {
	LongitudeDeg float64
	LatitudeDeg  float64
	AltitudeM    float64
}

type FrameGeodeticFromITRS struct {
	LatitudeDeg  float64
	LongitudeDeg float64
	AltitudeKm   float64
}

type FrameTEMEToGCRSResult struct {
	PositionKm     [3]float64
	VelocityKmPerS [3]float64
}

func FrameGASTRadians(TimeScales) (float64, error) {
	return 0, unavailable()
}
func FrameGCRSToITRSMatrixWithPolarMotion(TimeScales, float64, float64) (matrix3, error) {
	return matrix3{}, unavailable()
}
func FrameGCRSToITRSWithPolarMotion([3]float64, TimeScales, bool, float64, float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func FrameGeodeticFromECEFProj([3]float64) (FrameGeodeticFromECEF, error) {
	return FrameGeodeticFromECEF{}, unavailable()
}
func FrameGeodeticToITRS(float64, float64, float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func FrameGMSTRadians(TimeScales) (float64, error) {
	return 0, unavailable()
}
func FrameITRSToGCRSMatrixWithPolarMotion(TimeScales, float64, float64) (matrix3, error) {
	return matrix3{}, unavailable()
}
func FrameITRSToGCRSWithPolarMotion([3]float64, TimeScales, float64, float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func FrameITRSToGeodetic([3]float64) (FrameGeodeticFromITRS, error) {
	return FrameGeodeticFromITRS{}, unavailable()
}
func FrameMeanOfDateToITRSMatrix(TimeScales) (matrix3, error) {
	return matrix3{}, unavailable()
}
func FrameMeanOfDateToITRSMatrixWithPolarMotion(TimeScales, float64, float64) (matrix3, error) {
	return matrix3{}, unavailable()
}
func FrameTEMEToGCRSMatrix(TimeScales) (matrix3, error) {
	return matrix3{}, unavailable()
}
func FrameTEMEToGCRS([3]float64, [3]float64, TimeScales, bool) (FrameTEMEToGCRSResult, error) {
	return FrameTEMEToGCRSResult{}, unavailable()
}
func FrameGeocentricUp([3]float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func FrameGeocentricEast([3]float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func FrameGeocentricNEUBasis([3]float64) ([3]float64, [3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, [3]float64{}, unavailable()
}
