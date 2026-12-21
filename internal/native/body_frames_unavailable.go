//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func BodyFrameConstantsMatchHeader() bool { return true }

func BodyFixedFrameIAU(uint32) (BodyFixedFrame, error)    { return BodyFixedFrame{}, unavailable() }
func BodyFixedFrameMoonPA(uint32) (BodyFixedFrame, error) { return BodyFixedFrame{}, unavailable() }
func BodyFixedFrameMoonME(uint32) (BodyFixedFrame, error) { return BodyFixedFrame{}, unavailable() }
func BodyFixedFramePCK(int32, int32) (BodyFixedFrame, error) {
	return BodyFixedFrame{}, unavailable()
}
func BodyFixedFrameCenterBodyID(BodyFixedFrame) (int32, error) { return 0, unavailable() }
func NewBodyFixedPositionKm(BodyFixedFrame, [3]float64) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func NewBodyFixedStateKm(BodyFixedFrame, [3]float64, [3]float64) (BodyFixedStateKm, error) {
	return BodyFixedStateKm{}, unavailable()
}
func NewBodyInertialPositionKm(int32, [3]float64) (BodyInertialPositionKm, error) {
	return BodyInertialPositionKm{}, unavailable()
}
func NewBodyInertialStateKm(int32, [3]float64, [3]float64) (BodyInertialStateKm, error) {
	return BodyInertialStateKm{}, unavailable()
}

func IAUBodyAll() ([]uint32, error)             { return nil, unavailable() }
func IAUBodyFromNAIFID(int32) (uint32, error)   { return 0, unavailable() }
func IAUBodyInfoOf(uint32) (IAUBodyInfo, error) { return IAUBodyInfo{}, unavailable() }
func IAUOrientationAnglesAt(uint32, float64) (IAUOrientationAngles, error) {
	return IAUOrientationAngles{}, unavailable()
}
func PositiveLongitudeSenseForIAUBody(uint32) (uint32, error) { return 0, unavailable() }
func PositiveLongitudeSenseSign(uint32) (float64, error)      { return 0, unavailable() }

type BodyOrientation struct{}

func IAUOrientation(uint32, float64) (*BodyOrientation, error)        { return nil, unavailable() }
func IAUOrientationByNAIFID(int32, float64) (*BodyOrientation, error) { return nil, unavailable() }
func (*BodyOrientation) Close() error                                 { return nil }
func (*BodyOrientation) Info() (BodyOrientationInfo, error) {
	return BodyOrientationInfo{}, unavailable()
}
func (*BodyOrientation) StateTransform6x6() ([6][6]float64, error) {
	return [6][6]float64{}, unavailable()
}
func (*BodyOrientation) AngularVelocityICRFRadS() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*BodyOrientation) AngularVelocityFixedRadS() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*BodyOrientation) BodyFixedToICRFPosition(BodyFixedPositionKm) (BodyInertialPositionKm, error) {
	return BodyInertialPositionKm{}, unavailable()
}
func (*BodyOrientation) BodyFixedToICRFState(BodyFixedStateKm) (BodyInertialStateKm, error) {
	return BodyInertialStateKm{}, unavailable()
}
func (*BodyOrientation) ICRFToBodyFixedPosition(BodyInertialPositionKm) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func (*BodyOrientation) ICRFToBodyFixedState(BodyInertialStateKm) (BodyFixedStateKm, error) {
	return BodyFixedStateKm{}, unavailable()
}

type BinaryPCK struct{}

func BinaryPCKFromBytes([]byte) (*BinaryPCK, error)          { return nil, unavailable() }
func BinaryPCKLoad(string) (*BinaryPCK, error)               { return nil, unavailable() }
func (*BinaryPCK) Close() error                              { return nil }
func (*BinaryPCK) FileRecord() (DAFFileRecord, error)        { return DAFFileRecord{}, unavailable() }
func (*BinaryPCK) Segments() ([]PCKSegmentDescriptor, error) { return nil, unavailable() }
func (*BinaryPCK) RawTransform(int32, float64) (PCKTransform, error) {
	return PCKTransform{}, unavailable()
}
func (*BinaryPCK) TransformFromInertialFrame(int32, int32, float64) (PCKTransform, error) {
	return PCKTransform{}, unavailable()
}
func (*BinaryPCK) Orientation(int32, int32, float64) (*BodyOrientation, error) {
	return nil, unavailable()
}
func (*BinaryPCK) MoonPAOrientation(uint32, float64) (*BodyOrientation, error) {
	return nil, unavailable()
}
func (*BinaryPCK) MoonMEOrientation(uint32, float64) (*BodyOrientation, error) {
	return nil, unavailable()
}

type BinaryPCKKernels struct{}

func NewBinaryPCKKernels() (*BinaryPCKKernels, error) { return nil, unavailable() }
func (*BinaryPCKKernels) Close() error                { return nil }
func (*BinaryPCKKernels) Len() (int, error)           { return 0, unavailable() }
func (*BinaryPCKKernels) Push(*BinaryPCK) error       { return unavailable() }
func (*BinaryPCKKernels) PushBytes([]byte) error      { return unavailable() }
func (*BinaryPCKKernels) Load(string) error           { return unavailable() }
func (*BinaryPCKKernels) RawTransform(int32, float64) (PCKTransform, error) {
	return PCKTransform{}, unavailable()
}
func (*BinaryPCKKernels) TransformFromInertialFrame(int32, int32, float64) (PCKTransform, error) {
	return PCKTransform{}, unavailable()
}
func (*BinaryPCKKernels) Orientation(int32, int32, float64) (*BodyOrientation, error) {
	return nil, unavailable()
}
func (*BinaryPCKKernels) MoonPAOrientation(uint32, float64) (*BodyOrientation, error) {
	return nil, unavailable()
}
func (*BinaryPCKKernels) MoonMEOrientation(uint32, float64) (*BodyOrientation, error) {
	return nil, unavailable()
}

func MoonFrameSeriesInfoOf(uint32) (MoonFrameSeriesInfo, error) {
	return MoonFrameSeriesInfo{}, unavailable()
}
func MoonPAToMEMatrix(uint32) ([3][3]float64, error) { return [3][3]float64{}, unavailable() }
func MoonMEToPAMatrix(uint32) ([3][3]float64, error) { return [3][3]float64{}, unavailable() }
func MoonPAToMEPosition(BodyFixedPositionKm) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func MoonMEToPAPosition(BodyFixedPositionKm) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func MoonPAToMEState(BodyFixedStateKm) (BodyFixedStateKm, error) {
	return BodyFixedStateKm{}, unavailable()
}
func MoonMEToPAState(BodyFixedStateKm) (BodyFixedStateKm, error) {
	return BodyFixedStateKm{}, unavailable()
}
func MoonPAToMEOrientation(*BodyOrientation) (*BodyOrientation, error) { return nil, unavailable() }
func MoonMEToPAOrientation(*BodyOrientation) (*BodyOrientation, error) { return nil, unavailable() }

func BodyEllipsoidSphere(float64) (BodyEllipsoid, error) { return BodyEllipsoid{}, unavailable() }
func BodyEllipsoidOblate(float64, float64) (BodyEllipsoid, error) {
	return BodyEllipsoid{}, unavailable()
}
func BodyEllipsoidTriaxial(float64, float64, float64) (BodyEllipsoid, error) {
	return BodyEllipsoid{}, unavailable()
}
func BodyEllipsoidFromFlattening(float64, float64) (BodyEllipsoid, error) {
	return BodyEllipsoid{}, unavailable()
}
func BodyEllipsoidFromIAUBody(uint32) (BodyEllipsoid, error) { return BodyEllipsoid{}, unavailable() }
func BodyEllipsoidFlattening(BodyEllipsoid) (float64, error) { return 0, unavailable() }
func BodyEllipsoidIsBiaxial(BodyEllipsoid) (bool, error)     { return false, unavailable() }
func BodyEllipsoidNearestPoint(BodyEllipsoid, [3]float64) ([3]float64, float64, error) {
	return [3]float64{}, 0, unavailable()
}
func BodyEllipsoidSurfaceIntercept(BodyEllipsoid, [3]float64, [3]float64) ([3]float64, bool, error) {
	return [3]float64{}, false, unavailable()
}
func BodyEllipsoidSurfaceNormal(BodyEllipsoid, [3]float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func BodyEllipsoidSurfacePointAtDirection(BodyEllipsoid, [3]float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}

func PlanetocentricFromRadians(float64, float64, float64) (PlanetocentricPosition, error) {
	return PlanetocentricPosition{}, unavailable()
}
func PlanetocentricFromDegrees(float64, float64, float64) (PlanetocentricPosition, error) {
	return PlanetocentricPosition{}, unavailable()
}
func PlanetocentricDegrees(PlanetocentricPosition) (float64, float64, error) {
	return 0, 0, unavailable()
}
func PlanetocentricToBodyFixed(BodyFixedFrame, PlanetocentricPosition) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func BodyFixedToPlanetocentric(BodyFixedPositionKm) (PlanetocentricPosition, error) {
	return PlanetocentricPosition{}, unavailable()
}
func PlanetocentricSurfaceToBodyFixed(BodyFixedFrame, BodyEllipsoid, float64, float64) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func PlanetographicFromRadians(float64, float64, float64, uint32) (PlanetographicPosition, error) {
	return PlanetographicPosition{}, unavailable()
}
func PlanetographicFromDegrees(float64, float64, float64, uint32) (PlanetographicPosition, error) {
	return PlanetographicPosition{}, unavailable()
}
func PlanetographicDegrees(PlanetographicPosition) (float64, float64, error) {
	return 0, 0, unavailable()
}
func PlanetographicToBodyFixed(BodyFixedFrame, BodyEllipsoid, PlanetographicPosition) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func BodyFixedToPlanetographic(BodyFixedPositionKm, BodyEllipsoid, uint32) (PlanetographicPosition, error) {
	return PlanetographicPosition{}, unavailable()
}

func SubObserverPointOnBody(BodyEllipsoid, BodyFixedPositionKm, uint32) (SubPointResult, error) {
	return SubPointResult{}, unavailable()
}
func SurfaceIlluminationAngles(BodyEllipsoid, BodyFixedPositionKm, BodyFixedPositionKm, BodyFixedPositionKm) (IlluminationAngles, error) {
	return IlluminationAngles{}, unavailable()
}

func BodySurfaceObserverFromBodyFixed(BodyFixedPositionKm, BodyEllipsoid) (BodySurfaceObserver, error) {
	return BodySurfaceObserver{}, unavailable()
}
func BodySurfaceObserverFromPlanetocentric(BodyFixedFrame, BodyEllipsoid, PlanetocentricPosition) (BodySurfaceObserver, error) {
	return BodySurfaceObserver{}, unavailable()
}
func BodySurfaceObserverFromPlanetographic(BodyFixedFrame, BodyEllipsoid, PlanetographicPosition) (BodySurfaceObserver, error) {
	return BodySurfaceObserver{}, unavailable()
}
func BodySurfaceObserverPosition(BodySurfaceObserver) (BodyFixedPositionKm, error) {
	return BodyFixedPositionKm{}, unavailable()
}
func BodySurfaceObserverSurfaceNormal(BodySurfaceObserver) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func BodySurfaceObserverLocalENUBasis(BodySurfaceObserver) (LocalENUBasis, error) {
	return LocalENUBasis{}, unavailable()
}
func BodySurfaceObserverLookAngle(BodySurfaceObserver, BodyFixedPositionKm) (BodySurfaceLookAngle, error) {
	return BodySurfaceLookAngle{}, unavailable()
}

func BodyObserveOptionsDefault() (BodyObserveOptions, error) {
	return BodyObserveOptions{}, unavailable()
}
func BodyObserveOptionsGeometric() (BodyObserveOptions, error) {
	return BodyObserveOptions{}, unavailable()
}
func BodyObserveOptionsAstrometric() (BodyObserveOptions, error) {
	return BodyObserveOptions{}, unavailable()
}
func ObserveFromBodySurfaceSPK(BodySurfaceObserver, *BodyOrientation, *SPK, int32, *BodyObserveOptions) (BodySurfaceObservation, error) {
	return BodySurfaceObservation{}, unavailable()
}
func ObserveFromBodySurfaceSPKKernels(BodySurfaceObserver, *BodyOrientation, []*SPK, int32, *BodyObserveOptions) (BodySurfaceObservation, error) {
	return BodySurfaceObservation{}, unavailable()
}
func ObserveFromBodySurfaceBarycentricState(BodySurfaceObserver, *BodyOrientation, *SPK, [3]float64, [3]float64, *BodyObserveOptions) (BodySurfaceObservation, error) {
	return BodySurfaceObservation{}, unavailable()
}
func ObserveFromBodySurfaceDirect(BodySurfaceObserver, *BodyOrientation, [3]float64, [3]float64, [3]float64, [3]float64, *[3]float64, *BodyObserveOptions) (BodySurfaceObservation, error) {
	return BodySurfaceObservation{}, unavailable()
}
