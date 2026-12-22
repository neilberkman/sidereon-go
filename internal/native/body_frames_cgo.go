//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

// BodyFrameConstantsMatchHeader reports whether the Go body-frame constants
// equal the values declared by the vendored C header.
func BodyFrameConstantsMatchHeader() bool {
	return !(IAUBodyCountValue != int(C.SIDEREON_IAU_BODY_COUNT) ||
		BodyNameCBytesValue != int(C.SIDEREON_BODY_NAME_C_BYTES) ||
		PCKNameCBytesValue != int(C.SIDEREON_PCK_NAME_C_BYTES) ||
		PCKWordCBytesValue != int(C.SIDEREON_PCK_WORD_C_BYTES) ||
		NAIFMoonIDValue != int32(C.SIDEREON_NAIF_MOON_ID) ||
		MoonPADE421FrameIDValue != int32(C.SIDEREON_MOON_PA_DE421_FRAME_ID) ||
		MoonMEDE421FrameIDValue != int32(C.SIDEREON_MOON_ME_DE421_FRAME_ID) ||
		MoonPADE440FrameIDValue != int32(C.SIDEREON_MOON_PA_DE440_FRAME_ID) ||
		MoonMEDE440ME421FrameIDValue != int32(C.SIDEREON_MOON_ME_DE440_ME421_FRAME_ID) ||
		MoonMeanRadiusKmValue != float64(C.SIDEREON_MOON_MEAN_RADIUS_KM) ||
		BodyFixedFrameKindIAUValue != uint32(C.SIDEREON_BODY_FIXED_FRAME_KIND_IAU) ||
		BodyFixedFrameKindMoonPAValue != uint32(C.SIDEREON_BODY_FIXED_FRAME_KIND_MOON_PA) ||
		BodyFixedFrameKindMoonMEValue != uint32(C.SIDEREON_BODY_FIXED_FRAME_KIND_MOON_ME) ||
		BodyFixedFrameKindPCKFrameValue != uint32(C.SIDEREON_BODY_FIXED_FRAME_KIND_PCK_FRAME) ||
		MoonFrameSeriesDE421Value != uint32(C.SIDEREON_MOON_FRAME_SERIES_DE421) ||
		MoonFrameSeriesDE440Value != uint32(C.SIDEREON_MOON_FRAME_SERIES_DE440) ||
		DAFByteOrderLittleEndianValue != uint32(C.SIDEREON_DAF_BYTE_ORDER_LITTLE_ENDIAN) ||
		DAFByteOrderBigEndianValue != uint32(C.SIDEREON_DAF_BYTE_ORDER_BIG_ENDIAN) ||
		PositiveLongitudeSenseEastValue != uint32(C.SIDEREON_POSITIVE_LONGITUDE_SENSE_EAST) ||
		PositiveLongitudeSenseWestValue != uint32(C.SIDEREON_POSITIVE_LONGITUDE_SENSE_WEST) ||
		SubPointMethodNearPointValue != uint32(C.SIDEREON_SUB_POINT_METHOD_NEAR_POINT) ||
		SubPointMethodInterceptValue != uint32(C.SIDEREON_SUB_POINT_METHOD_INTERCEPT))
}

func vec3ToC(value [3]float64) [3]C.double {
	return [3]C.double{C.double(value[0]), C.double(value[1]), C.double(value[2])}
}

func vec3FromC(value [3]C.double) [3]float64 {
	return [3]float64{float64(value[0]), float64(value[1]), float64(value[2])}
}

func mat3FromC(value [3][3]C.double) [3][3]float64 {
	var out [3][3]float64
	for i := range value {
		out[i] = vec3FromC(value[i])
	}
	return out
}

func cCharsToString(value []C.char) string {
	out := make([]byte, 0, len(value))
	for _, c := range value {
		if c == 0 {
			break
		}
		out = append(out, byte(c))
	}
	return string(out)
}

func bodyFixedFrameToC(value BodyFixedFrame) C.SidereonBodyFixedFrame {
	return C.SidereonBodyFixedFrame{
		kind:         C.uint32_t(value.Kind),
		iau_body:     C.uint32_t(value.IAUBody),
		moon_series:  C.uint32_t(value.MoonSeries),
		pck_frame_id: C.int32_t(value.PCKFrameID),
		body_id:      C.int32_t(value.BodyID),
	}
}

func bodyFixedFrameFromC(value C.SidereonBodyFixedFrame) BodyFixedFrame {
	return BodyFixedFrame{
		Kind:       uint32(value.kind),
		IAUBody:    uint32(value.iau_body),
		MoonSeries: uint32(value.moon_series),
		PCKFrameID: int32(value.pck_frame_id),
		BodyID:     int32(value.body_id),
	}
}

func bodyFixedPositionToC(value BodyFixedPositionKm) C.SidereonBodyFixedPositionKm {
	return C.SidereonBodyFixedPositionKm{frame: bodyFixedFrameToC(value.Frame), position_km: vec3ToC(value.PositionKm)}
}

func bodyFixedPositionFromC(value C.SidereonBodyFixedPositionKm) BodyFixedPositionKm {
	return BodyFixedPositionKm{Frame: bodyFixedFrameFromC(value.frame), PositionKm: vec3FromC(value.position_km)}
}

func bodyFixedStateToC(value BodyFixedStateKm) C.SidereonBodyFixedStateKm {
	return C.SidereonBodyFixedStateKm{
		frame:         bodyFixedFrameToC(value.Frame),
		position_km:   vec3ToC(value.PositionKm),
		velocity_km_s: vec3ToC(value.VelocityKmS),
	}
}

func bodyFixedStateFromC(value C.SidereonBodyFixedStateKm) BodyFixedStateKm {
	return BodyFixedStateKm{
		Frame:       bodyFixedFrameFromC(value.frame),
		PositionKm:  vec3FromC(value.position_km),
		VelocityKmS: vec3FromC(value.velocity_km_s),
	}
}

func bodyInertialPositionToC(value BodyInertialPositionKm) C.SidereonBodyInertialPositionKm {
	return C.SidereonBodyInertialPositionKm{center_body_id: C.int32_t(value.CenterBodyID), position_km: vec3ToC(value.PositionKm)}
}

func bodyInertialPositionFromC(value C.SidereonBodyInertialPositionKm) BodyInertialPositionKm {
	return BodyInertialPositionKm{CenterBodyID: int32(value.center_body_id), PositionKm: vec3FromC(value.position_km)}
}

func bodyInertialStateToC(value BodyInertialStateKm) C.SidereonBodyInertialStateKm {
	return C.SidereonBodyInertialStateKm{
		center_body_id: C.int32_t(value.CenterBodyID),
		position_km:    vec3ToC(value.PositionKm),
		velocity_km_s:  vec3ToC(value.VelocityKmS),
	}
}

func bodyInertialStateFromC(value C.SidereonBodyInertialStateKm) BodyInertialStateKm {
	return BodyInertialStateKm{
		CenterBodyID: int32(value.center_body_id),
		PositionKm:   vec3FromC(value.position_km),
		VelocityKmS:  vec3FromC(value.velocity_km_s),
	}
}

func bodyEllipsoidToC(value BodyEllipsoid) C.SidereonBodyEllipsoid {
	return C.SidereonBodyEllipsoid{a_km: C.double(value.AKm), b_km: C.double(value.BKm), c_km: C.double(value.CKm)}
}

func bodyEllipsoidFromC(value C.SidereonBodyEllipsoid) BodyEllipsoid {
	return BodyEllipsoid{AKm: float64(value.a_km), BKm: float64(value.b_km), CKm: float64(value.c_km)}
}

func planetocentricToC(value PlanetocentricPosition) C.SidereonPlanetocentricPosition {
	return C.SidereonPlanetocentricPosition{
		longitude_east_rad: C.double(value.LongitudeEastRad),
		latitude_rad:       C.double(value.LatitudeRad),
		radius_km:          C.double(value.RadiusKm),
	}
}

func planetocentricFromC(value C.SidereonPlanetocentricPosition) PlanetocentricPosition {
	return PlanetocentricPosition{
		LongitudeEastRad: float64(value.longitude_east_rad),
		LatitudeRad:      float64(value.latitude_rad),
		RadiusKm:         float64(value.radius_km),
	}
}

func planetographicToC(value PlanetographicPosition) C.SidereonPlanetographicPosition {
	return C.SidereonPlanetographicPosition{
		longitude_rad:   C.double(value.LongitudeRad),
		latitude_rad:    C.double(value.LatitudeRad),
		altitude_km:     C.double(value.AltitudeKm),
		longitude_sense: C.uint32_t(value.LongitudeSense),
	}
}

func planetographicFromC(value C.SidereonPlanetographicPosition) PlanetographicPosition {
	return PlanetographicPosition{
		LongitudeRad:   float64(value.longitude_rad),
		LatitudeRad:    float64(value.latitude_rad),
		AltitudeKm:     float64(value.altitude_km),
		LongitudeSense: uint32(value.longitude_sense),
	}
}

func bodySurfaceObserverToC(value BodySurfaceObserver) C.SidereonBodySurfaceObserver {
	return C.SidereonBodySurfaceObserver{
		frame:       bodyFixedFrameToC(value.Frame),
		ellipsoid:   bodyEllipsoidToC(value.Ellipsoid),
		position_km: vec3ToC(value.PositionKm),
	}
}

func bodySurfaceObserverFromC(value C.SidereonBodySurfaceObserver) BodySurfaceObserver {
	return BodySurfaceObserver{
		Frame:      bodyFixedFrameFromC(value.frame),
		Ellipsoid:  bodyEllipsoidFromC(value.ellipsoid),
		PositionKm: vec3FromC(value.position_km),
	}
}

func bodySurfaceLookAngleFromC(value C.SidereonBodySurfaceLookAngle) BodySurfaceLookAngle {
	return BodySurfaceLookAngle{
		AzimuthDeg:       float64(value.azimuth_deg),
		ElevationDeg:     float64(value.elevation_deg),
		RangeKm:          float64(value.range_km),
		AzimuthRad:       float64(value.azimuth_rad),
		ElevationRad:     float64(value.elevation_rad),
		TopocentricENUKm: vec3FromC(value.topocentric_enu_km),
	}
}

func bodyObserveOptionsToC(value BodyObserveOptions) C.SidereonBodyObserveOptionsV1 {
	return C.SidereonBodyObserveOptionsV1{
		abi_version: C.SIDEREON_BODY_OBSERVE_OPTIONS_V1_ABI,
		light_time:  C.bool(value.LightTime),
		deflection:  C.bool(value.Deflection),
		aberration:  C.bool(value.Aberration),
	}
}

func bodyObserveOptionsFromC(value C.SidereonBodyObserveOptionsV1) BodyObserveOptions {
	return BodyObserveOptions{LightTime: bool(value.light_time), Deflection: bool(value.deflection), Aberration: bool(value.aberration)}
}

func bodySurfaceObservationFromC(value C.SidereonBodySurfaceObservation) BodySurfaceObservation {
	return BodySurfaceObservation{
		LookAngle:           bodySurfaceLookAngleFromC(value.look_angle),
		LightTimeS:          float64(value.light_time_s),
		AstrometricICRFKm:   vec3FromC(value.astrometric_icrf_km),
		ApparentICRFKm:      vec3FromC(value.apparent_icrf_km),
		ApparentBodyFixedKm: vec3FromC(value.apparent_body_fixed_km),
	}
}

func pckTransformFromC(value C.SidereonPckTransform) PCKTransform {
	out := PCKTransform{
		FrameID:                 int32(value.frame_id),
		BaseFrameID:             int32(value.base_frame_id),
		ETTDBS:                  float64(value.et_tdb_s),
		Rotation:                mat3FromC(value.rotation),
		RotationRate:            mat3FromC(value.rotation_rate),
		AngularVelocityBaseRadS: vec3FromC(value.angular_velocity_base_rad_s),
	}
	for i := range value.state_transform_6x6 {
		for j := range value.state_transform_6x6[i] {
			out.StateTransform6x6[i][j] = float64(value.state_transform_6x6[i][j])
		}
	}
	return out
}

// Frames.

func bodyFixedFrameFrom(call func(*C.SidereonBodyFixedFrame) C.enum_SidereonStatus) (BodyFixedFrame, error) {
	var out C.SidereonBodyFixedFrame
	if err := callStatus(func() uint32 { return uint32(call(&out)) }); err != nil {
		return BodyFixedFrame{}, err
	}
	return bodyFixedFrameFromC(out), nil
}

func BodyFixedFrameIAU(body uint32) (BodyFixedFrame, error) {
	return bodyFixedFrameFrom(func(out *C.SidereonBodyFixedFrame) C.enum_SidereonStatus {
		return C.sidereon_body_fixed_frame_iau(C.uint32_t(body), out)
	})
}

func BodyFixedFrameMoonPA(series uint32) (BodyFixedFrame, error) {
	return bodyFixedFrameFrom(func(out *C.SidereonBodyFixedFrame) C.enum_SidereonStatus {
		return C.sidereon_body_fixed_frame_moon_pa(C.uint32_t(series), out)
	})
}

func BodyFixedFrameMoonME(series uint32) (BodyFixedFrame, error) {
	return bodyFixedFrameFrom(func(out *C.SidereonBodyFixedFrame) C.enum_SidereonStatus {
		return C.sidereon_body_fixed_frame_moon_me(C.uint32_t(series), out)
	})
}

func BodyFixedFramePCK(frameID, bodyID int32) (BodyFixedFrame, error) {
	return bodyFixedFrameFrom(func(out *C.SidereonBodyFixedFrame) C.enum_SidereonStatus {
		return C.sidereon_body_fixed_frame_pck(C.int32_t(frameID), C.int32_t(bodyID), out)
	})
}

func BodyFixedFrameCenterBodyID(frame BodyFixedFrame) (int32, error) {
	cFrame := bodyFixedFrameToC(frame)
	var out C.int32_t
	err := callStatus(func() uint32 { return uint32(C.sidereon_body_fixed_frame_center_body_id(&cFrame, &out)) })
	return int32(out), err
}

func NewBodyFixedPositionKm(frame BodyFixedFrame, position [3]float64) (BodyFixedPositionKm, error) {
	cFrame := bodyFixedFrameToC(frame)
	cPosition := vec3ToC(position)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_fixed_position_km_new(&cFrame, &cPosition[0], &out))
	}); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func NewBodyFixedStateKm(frame BodyFixedFrame, position, velocity [3]float64) (BodyFixedStateKm, error) {
	cFrame := bodyFixedFrameToC(frame)
	cPosition := vec3ToC(position)
	cVelocity := vec3ToC(velocity)
	var out C.SidereonBodyFixedStateKm
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_fixed_state_km_new(&cFrame, &cPosition[0], &cVelocity[0], &out))
	}); err != nil {
		return BodyFixedStateKm{}, err
	}
	return bodyFixedStateFromC(out), nil
}

func NewBodyInertialPositionKm(center int32, position [3]float64) (BodyInertialPositionKm, error) {
	cPosition := vec3ToC(position)
	var out C.SidereonBodyInertialPositionKm
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_inertial_position_km_new(C.int32_t(center), &cPosition[0], &out))
	}); err != nil {
		return BodyInertialPositionKm{}, err
	}
	return bodyInertialPositionFromC(out), nil
}

func NewBodyInertialStateKm(center int32, position, velocity [3]float64) (BodyInertialStateKm, error) {
	cPosition := vec3ToC(position)
	cVelocity := vec3ToC(velocity)
	var out C.SidereonBodyInertialStateKm
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_inertial_state_km_new(C.int32_t(center), &cPosition[0], &cVelocity[0], &out))
	}); err != nil {
		return BodyInertialStateKm{}, err
	}
	return bodyInertialStateFromC(out), nil
}

// IAU bodies.

func IAUBodyAll() ([]uint32, error) {
	rows, err := orbitReadRows("IAU bodies", func(out *C.uint32_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_iau_body_all(out, length, written, required)
	})
	if err != nil {
		return nil, err
	}
	return orbitMap(rows, func(value C.uint32_t) uint32 { return uint32(value) }), nil
}

func IAUBodyFromNAIFID(naifID int32) (uint32, error) {
	var out C.uint32_t
	err := callStatus(func() uint32 { return uint32(C.sidereon_iau_body_from_naif_id(C.int32_t(naifID), &out)) })
	return uint32(out), err
}

func IAUBodyInfoOf(body uint32) (IAUBodyInfo, error) {
	var out C.SidereonIauBodyInfo
	if err := callStatus(func() uint32 { return uint32(C.sidereon_iau_body_info(C.uint32_t(body), &out)) }); err != nil {
		return IAUBodyInfo{}, err
	}
	return IAUBodyInfo{
		Body:                   uint32(out.body),
		NAIFID:                 int32(out.naif_id),
		Name:                   cCharsToString(out.name[:]),
		IAUFrameName:           cCharsToString(out.iau_frame_name[:]),
		RadiiKm:                vec3FromC(out.radii_km),
		IsRetrograde:           bool(out.is_retrograde),
		PositiveLongitudeSense: uint32(out.positive_longitude_sense),
		Frame:                  bodyFixedFrameFromC(out.frame),
	}, nil
}

func IAUOrientationAnglesAt(body uint32, etTDBS float64) (IAUOrientationAngles, error) {
	var out C.SidereonIauOrientationAngles
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_iau_orientation_angles(C.uint32_t(body), C.double(etTDBS), &out))
	}); err != nil {
		return IAUOrientationAngles{}, err
	}
	return IAUOrientationAngles{
		Body:                   uint32(out.body),
		ETTDBS:                 float64(out.et_tdb_s),
		PoleRARad:              float64(out.pole_ra_rad),
		PoleDecRad:             float64(out.pole_dec_rad),
		PrimeMeridianRad:       float64(out.prime_meridian_rad),
		PoleRARateRadS:         float64(out.pole_ra_rate_rad_s),
		PoleDecRateRadS:        float64(out.pole_dec_rate_rad_s),
		PrimeMeridianRateRadS:  float64(out.prime_meridian_rate_rad_s),
		PoleRA0To2PiRad:        float64(out.pole_ra_0_2pi_rad),
		PrimeMeridian0To2PiRad: float64(out.prime_meridian_0_2pi_rad),
	}, nil
}

func PositiveLongitudeSenseForIAUBody(body uint32) (uint32, error) {
	var out C.uint32_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_positive_longitude_sense_for_iau_body(C.uint32_t(body), &out))
	})
	return uint32(out), err
}

func PositiveLongitudeSenseSign(sense uint32) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 { return uint32(C.sidereon_positive_longitude_sense_sign(C.uint32_t(sense), &out)) })
	return float64(out), err
}

// Orientation handles.

type BodyOrientation struct {
	_      noCopy
	handle *positioningHandle
}

func releaseBodyOrientation(pointer unsafe.Pointer) {
	C.sidereon_body_orientation_free((*C.SidereonBodyOrientation)(pointer))
}

func newBodyOrientation(operation string, call func(**C.SidereonBodyOrientation) error) (*BodyOrientation, error) {
	var out *C.SidereonBodyOrientation
	if err := call(&out); err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_body_orientation_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle(operation)
	}
	return &BodyOrientation{handle: newPositioningHandle(unsafe.Pointer(out), releaseBodyOrientation)}, nil
}

func (o *BodyOrientation) Close() error {
	if o == nil || o.handle == nil {
		return nil
	}
	return o.handle.close()
}

func IAUOrientation(body uint32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("IAU orientation", func(out **C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_iau_orientation(C.uint32_t(body), C.double(etTDBS), out)) })
	})
}

func IAUOrientationByNAIFID(naifID int32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("IAU orientation", func(out **C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iau_orientation_by_naif_id(C.int32_t(naifID), C.double(etTDBS), out))
		})
	})
}

func (o *BodyOrientation) withPointer(fn func(*C.SidereonBodyOrientation) error) error {
	if o == nil || o.handle == nil {
		return ErrClosed
	}
	err := o.handle.with(func(pointer unsafe.Pointer) error { return fn((*C.SidereonBodyOrientation)(pointer)) })
	runtime.KeepAlive(o)
	return err
}

func (o *BodyOrientation) Info() (BodyOrientationInfo, error) {
	var out C.SidereonBodyOrientationInfo
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_info(p, &out)) })
	})
	if err != nil {
		return BodyOrientationInfo{}, err
	}
	return BodyOrientationInfo{
		Frame:                   bodyFixedFrameFromC(out.frame),
		ETTDBS:                  float64(out.et_tdb_s),
		RotationICRFToFixed:     mat3FromC(out.rotation_icrf_to_fixed),
		RotationRateICRFToFixed: mat3FromC(out.rotation_rate_icrf_to_fixed),
	}, nil
}

func (o *BodyOrientation) StateTransform6x6() ([6][6]float64, error) {
	var out [36]C.double
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_state_transform_6x6(p, &out[0])) })
	})
	var matrix [6][6]float64
	if err != nil {
		return matrix, err
	}
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			matrix[i][j] = float64(out[i*6+j])
		}
	}
	return matrix, nil
}

func (o *BodyOrientation) AngularVelocityICRFRadS() ([3]float64, error) {
	var out [3]C.double
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_angular_velocity_icrf_rad_s(p, &out[0])) })
	})
	if err != nil {
		return [3]float64{}, err
	}
	return vec3FromC(out), nil
}

func (o *BodyOrientation) AngularVelocityFixedRadS() ([3]float64, error) {
	var out [3]C.double
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_angular_velocity_fixed_rad_s(p, &out[0])) })
	})
	if err != nil {
		return [3]float64{}, err
	}
	return vec3FromC(out), nil
}

func (o *BodyOrientation) BodyFixedToICRFPosition(position BodyFixedPositionKm) (BodyInertialPositionKm, error) {
	in := bodyFixedPositionToC(position)
	var out C.SidereonBodyInertialPositionKm
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_body_fixed_to_icrf_position(p, &in, &out)) })
	})
	if err != nil {
		return BodyInertialPositionKm{}, err
	}
	return bodyInertialPositionFromC(out), nil
}

func (o *BodyOrientation) BodyFixedToICRFState(state BodyFixedStateKm) (BodyInertialStateKm, error) {
	in := bodyFixedStateToC(state)
	var out C.SidereonBodyInertialStateKm
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_body_fixed_to_icrf_state(p, &in, &out)) })
	})
	if err != nil {
		return BodyInertialStateKm{}, err
	}
	return bodyInertialStateFromC(out), nil
}

func (o *BodyOrientation) ICRFToBodyFixedPosition(position BodyInertialPositionKm) (BodyFixedPositionKm, error) {
	in := bodyInertialPositionToC(position)
	var out C.SidereonBodyFixedPositionKm
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_icrf_to_body_fixed_position(p, &in, &out)) })
	})
	if err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func (o *BodyOrientation) ICRFToBodyFixedState(state BodyInertialStateKm) (BodyFixedStateKm, error) {
	in := bodyInertialStateToC(state)
	var out C.SidereonBodyFixedStateKm
	err := o.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_body_orientation_icrf_to_body_fixed_state(p, &in, &out)) })
	})
	if err != nil {
		return BodyFixedStateKm{}, err
	}
	return bodyFixedStateFromC(out), nil
}

// Binary PCK kernels.

type BinaryPCK struct {
	_      noCopy
	handle *positioningHandle
}

func releaseBinaryPCK(pointer unsafe.Pointer) {
	C.sidereon_binary_pck_free((*C.SidereonBinaryPck)(pointer))
}

func newBinaryPCK(operation string, call func(**C.SidereonBinaryPck) error) (*BinaryPCK, error) {
	var out *C.SidereonBinaryPck
	if err := call(&out); err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_binary_pck_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle(operation)
	}
	return &BinaryPCK{handle: newPositioningHandle(unsafe.Pointer(out), releaseBinaryPCK)}, nil
}

func BinaryPCKFromBytes(data []byte) (*BinaryPCK, error) {
	if _, err := checkedNativeSize(len(data)); err != nil {
		return nil, err
	}
	var pointer unsafe.Pointer
	if len(data) != 0 {
		pointer = C.CBytes(data)
		if pointer == nil {
			return nil, errors.New("sidereon: unable to allocate native binary PCK input")
		}
		defer C.free(pointer)
	}
	return newBinaryPCK("binary PCK parse", func(out **C.SidereonBinaryPck) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_from_bytes((*C.uint8_t)(pointer), C.size_t(len(data)), out))
		})
	})
}

func BinaryPCKLoad(path string) (*BinaryPCK, error) {
	if err := rejectEmbeddedNUL(path, "binary PCK path"); err != nil {
		return nil, err
	}
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	return newBinaryPCK("binary PCK load", func(out **C.SidereonBinaryPck) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_binary_pck_load(cPath, out)) })
	})
}

func (k *BinaryPCK) Close() error {
	if k == nil || k.handle == nil {
		return nil
	}
	return k.handle.close()
}

func (k *BinaryPCK) withPointer(fn func(*C.SidereonBinaryPck) error) error {
	if k == nil || k.handle == nil {
		return ErrClosed
	}
	err := k.handle.with(func(pointer unsafe.Pointer) error { return fn((*C.SidereonBinaryPck)(pointer)) })
	runtime.KeepAlive(k)
	return err
}

func (k *BinaryPCK) FileRecord() (DAFFileRecord, error) {
	var out C.SidereonDafFileRecord
	err := k.withPointer(func(p *C.SidereonBinaryPck) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_binary_pck_file_record(p, &out)) })
	})
	if err != nil {
		return DAFFileRecord{}, err
	}
	return DAFFileRecord{
		IDWord:            cCharsToString(out.id_word[:]),
		FileType:          cCharsToString(out.file_type[:]),
		DoubleComponents:  int32(out.double_components),
		IntegerComponents: int32(out.integer_components),
		InternalName:      cCharsToString(out.internal_name[:]),
		ForwardRecord:     int32(out.forward_record),
		BackwardRecord:    int32(out.backward_record),
		FreeAddress:       int32(out.free_address),
		ByteOrder:         uint32(out.byte_order),
		BinaryFormat:      cCharsToString(out.binary_format[:]),
	}, nil
}

func (k *BinaryPCK) Segments() ([]PCKSegmentDescriptor, error) {
	var rows []C.SidereonPckSegmentDescriptor
	err := k.withPointer(func(p *C.SidereonBinaryPck) error {
		var readErr error
		rows, readErr = orbitReadRows("binary PCK segments", func(out *C.SidereonPckSegmentDescriptor, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_binary_pck_segments(p, out, length, written, required)
		})
		return readErr
	})
	if err != nil {
		return nil, err
	}
	return orbitMap(rows, func(value C.SidereonPckSegmentDescriptor) PCKSegmentDescriptor {
		return PCKSegmentDescriptor{
			Name:         cCharsToString(value.name[:]),
			StartET:      float64(value.start_et),
			StopET:       float64(value.stop_et),
			FrameID:      int32(value.frame_id),
			BaseFrameID:  int32(value.base_frame_id),
			DataType:     int32(value.data_type),
			StartAddress: int32(value.start_address),
			EndAddress:   int32(value.end_address),
		}
	}), nil
}

func (k *BinaryPCK) RawTransform(frameID int32, etTDBS float64) (PCKTransform, error) {
	var out C.SidereonPckTransform
	err := k.withPointer(func(p *C.SidereonBinaryPck) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_raw_transform(p, C.int32_t(frameID), C.double(etTDBS), &out))
		})
	})
	if err != nil {
		return PCKTransform{}, err
	}
	return pckTransformFromC(out), nil
}

func (k *BinaryPCK) TransformFromInertialFrame(frameID, inertialFrameID int32, etTDBS float64) (PCKTransform, error) {
	var out C.SidereonPckTransform
	err := k.withPointer(func(p *C.SidereonBinaryPck) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_transform_from_inertial_frame(p, C.int32_t(frameID), C.int32_t(inertialFrameID), C.double(etTDBS), &out))
		})
	})
	if err != nil {
		return PCKTransform{}, err
	}
	return pckTransformFromC(out), nil
}

func (k *BinaryPCK) Orientation(frameID, centerBodyID int32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("binary PCK orientation", func(out **C.SidereonBodyOrientation) error {
		return k.withPointer(func(p *C.SidereonBinaryPck) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_binary_pck_orientation(p, C.int32_t(frameID), C.int32_t(centerBodyID), C.double(etTDBS), out))
			})
		})
	})
}

func (k *BinaryPCK) MoonPAOrientation(series uint32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("lunar PA orientation", func(out **C.SidereonBodyOrientation) error {
		return k.withPointer(func(p *C.SidereonBinaryPck) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_moon_pa_orientation_from_pck(p, C.uint32_t(series), C.double(etTDBS), out))
			})
		})
	})
}

func (k *BinaryPCK) MoonMEOrientation(series uint32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("lunar ME orientation", func(out **C.SidereonBodyOrientation) error {
		return k.withPointer(func(p *C.SidereonBinaryPck) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_moon_me_orientation_from_pck(p, C.uint32_t(series), C.double(etTDBS), out))
			})
		})
	})
}

type BinaryPCKKernels struct {
	_      noCopy
	handle *positioningHandle
}

func releaseBinaryPCKKernels(pointer unsafe.Pointer) {
	C.sidereon_binary_pck_kernels_free((*C.SidereonBinaryPckKernels)(pointer))
}

func NewBinaryPCKKernels() (*BinaryPCKKernels, error) {
	var out *C.SidereonBinaryPckKernels
	if err := callStatus(func() uint32 { return uint32(C.sidereon_binary_pck_kernels_new(&out)) }); err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_binary_pck_kernels_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("binary PCK kernel pool")
	}
	return &BinaryPCKKernels{handle: newPositioningHandle(unsafe.Pointer(out), releaseBinaryPCKKernels)}, nil
}

func (k *BinaryPCKKernels) Close() error {
	if k == nil || k.handle == nil {
		return nil
	}
	return k.handle.close()
}

func (k *BinaryPCKKernels) withPointer(fn func(*C.SidereonBinaryPckKernels) error) error {
	if k == nil || k.handle == nil {
		return ErrClosed
	}
	err := k.handle.with(func(pointer unsafe.Pointer) error { return fn((*C.SidereonBinaryPckKernels)(pointer)) })
	runtime.KeepAlive(k)
	return err
}

func (k *BinaryPCKKernels) withExclusivePointer(fn func(*C.SidereonBinaryPckKernels) error) error {
	if k == nil || k.handle == nil {
		return ErrClosed
	}
	err := k.handle.withExclusive(func(pointer unsafe.Pointer) error { return fn((*C.SidereonBinaryPckKernels)(pointer)) })
	runtime.KeepAlive(k)
	return err
}

func (k *BinaryPCKKernels) Len() (int, error) {
	var out C.size_t
	err := k.withPointer(func(p *C.SidereonBinaryPckKernels) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_binary_pck_kernels_len(p, &out)) })
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "binary PCK kernel count")
}

func (k *BinaryPCKKernels) Push(pck *BinaryPCK) error {
	if k == nil || k.handle == nil || pck == nil || pck.handle == nil {
		return ErrClosed
	}
	err := withNativeHandles([]nativeHandleInput{{positioning: k.handle, exclusive: true}, {positioning: pck.handle}}, func(pointers []unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_kernels_push((*C.SidereonBinaryPckKernels)(pointers[0]), (*C.SidereonBinaryPck)(pointers[1])))
		})
	})
	runtime.KeepAlive(k)
	runtime.KeepAlive(pck)
	return err
}

func (k *BinaryPCKKernels) PushBytes(data []byte) error {
	if _, err := checkedNativeSize(len(data)); err != nil {
		return err
	}
	var pointer unsafe.Pointer
	if len(data) != 0 {
		pointer = C.CBytes(data)
		if pointer == nil {
			return errors.New("sidereon: unable to allocate native binary PCK input")
		}
		defer C.free(pointer)
	}
	return k.withExclusivePointer(func(p *C.SidereonBinaryPckKernels) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_kernels_push_bytes(p, (*C.uint8_t)(pointer), C.size_t(len(data))))
		})
	})
}

func (k *BinaryPCKKernels) Load(path string) error {
	if err := rejectEmbeddedNUL(path, "binary PCK path"); err != nil {
		return err
	}
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	return k.withExclusivePointer(func(p *C.SidereonBinaryPckKernels) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_binary_pck_kernels_load(p, cPath)) })
	})
}

func (k *BinaryPCKKernels) RawTransform(frameID int32, etTDBS float64) (PCKTransform, error) {
	var out C.SidereonPckTransform
	err := k.withPointer(func(p *C.SidereonBinaryPckKernels) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_kernels_raw_transform(p, C.int32_t(frameID), C.double(etTDBS), &out))
		})
	})
	if err != nil {
		return PCKTransform{}, err
	}
	return pckTransformFromC(out), nil
}

func (k *BinaryPCKKernels) TransformFromInertialFrame(frameID, inertialFrameID int32, etTDBS float64) (PCKTransform, error) {
	var out C.SidereonPckTransform
	err := k.withPointer(func(p *C.SidereonBinaryPckKernels) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_binary_pck_kernels_transform_from_inertial_frame(p, C.int32_t(frameID), C.int32_t(inertialFrameID), C.double(etTDBS), &out))
		})
	})
	if err != nil {
		return PCKTransform{}, err
	}
	return pckTransformFromC(out), nil
}

func (k *BinaryPCKKernels) Orientation(frameID, centerBodyID int32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("binary PCK kernel orientation", func(out **C.SidereonBodyOrientation) error {
		return k.withPointer(func(p *C.SidereonBinaryPckKernels) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_binary_pck_kernels_orientation(p, C.int32_t(frameID), C.int32_t(centerBodyID), C.double(etTDBS), out))
			})
		})
	})
}

func (k *BinaryPCKKernels) MoonPAOrientation(series uint32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("lunar PA orientation", func(out **C.SidereonBodyOrientation) error {
		return k.withPointer(func(p *C.SidereonBinaryPckKernels) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_moon_pa_orientation_from_kernels(p, C.uint32_t(series), C.double(etTDBS), out))
			})
		})
	})
}

func (k *BinaryPCKKernels) MoonMEOrientation(series uint32, etTDBS float64) (*BodyOrientation, error) {
	return newBodyOrientation("lunar ME orientation", func(out **C.SidereonBodyOrientation) error {
		return k.withPointer(func(p *C.SidereonBinaryPckKernels) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_moon_me_orientation_from_kernels(p, C.uint32_t(series), C.double(etTDBS), out))
			})
		})
	})
}

// Lunar frames.

func MoonFrameSeriesInfoOf(series uint32) (MoonFrameSeriesInfo, error) {
	var out C.SidereonMoonFrameSeriesInfo
	if err := callStatus(func() uint32 { return uint32(C.sidereon_moon_frame_series_info(C.uint32_t(series), &out)) }); err != nil {
		return MoonFrameSeriesInfo{}, err
	}
	return MoonFrameSeriesInfo{
		Series:            uint32(out.series),
		PAFrameID:         int32(out.pa_frame_id),
		MEFrameID:         int32(out.me_frame_id),
		METoPAEulerArcsec: vec3FromC(out.me_to_pa_euler_arcsec),
		PAFrame:           bodyFixedFrameFromC(out.pa_frame),
		MEFrame:           bodyFixedFrameFromC(out.me_frame),
	}, nil
}

func moonMatrix(call func(*C.double) C.enum_SidereonStatus) ([3][3]float64, error) {
	var out [9]C.double
	if err := callStatus(func() uint32 { return uint32(call(&out[0])) }); err != nil {
		return [3][3]float64{}, err
	}
	var matrix [3][3]float64
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			matrix[i][j] = float64(out[i*3+j])
		}
	}
	return matrix, nil
}

func MoonPAToMEMatrix(series uint32) ([3][3]float64, error) {
	return moonMatrix(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_moon_pa_to_me_matrix(C.uint32_t(series), out)
	})
}

func MoonMEToPAMatrix(series uint32) ([3][3]float64, error) {
	return moonMatrix(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_moon_me_to_pa_matrix(C.uint32_t(series), out)
	})
}

func MoonPAToMEPosition(position BodyFixedPositionKm) (BodyFixedPositionKm, error) {
	in := bodyFixedPositionToC(position)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 { return uint32(C.sidereon_moon_pa_to_me_position(&in, &out)) }); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func MoonMEToPAPosition(position BodyFixedPositionKm) (BodyFixedPositionKm, error) {
	in := bodyFixedPositionToC(position)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 { return uint32(C.sidereon_moon_me_to_pa_position(&in, &out)) }); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func MoonPAToMEState(state BodyFixedStateKm) (BodyFixedStateKm, error) {
	in := bodyFixedStateToC(state)
	var out C.SidereonBodyFixedStateKm
	if err := callStatus(func() uint32 { return uint32(C.sidereon_moon_pa_to_me_state(&in, &out)) }); err != nil {
		return BodyFixedStateKm{}, err
	}
	return bodyFixedStateFromC(out), nil
}

func MoonMEToPAState(state BodyFixedStateKm) (BodyFixedStateKm, error) {
	in := bodyFixedStateToC(state)
	var out C.SidereonBodyFixedStateKm
	if err := callStatus(func() uint32 { return uint32(C.sidereon_moon_me_to_pa_state(&in, &out)) }); err != nil {
		return BodyFixedStateKm{}, err
	}
	return bodyFixedStateFromC(out), nil
}

func MoonPAToMEOrientation(orientation *BodyOrientation) (*BodyOrientation, error) {
	return newBodyOrientation("lunar PA to ME orientation", func(out **C.SidereonBodyOrientation) error {
		return orientation.withPointer(func(p *C.SidereonBodyOrientation) error {
			return callStatus(func() uint32 { return uint32(C.sidereon_moon_pa_to_me_orientation(p, out)) })
		})
	})
}

func MoonMEToPAOrientation(orientation *BodyOrientation) (*BodyOrientation, error) {
	return newBodyOrientation("lunar ME to PA orientation", func(out **C.SidereonBodyOrientation) error {
		return orientation.withPointer(func(p *C.SidereonBodyOrientation) error {
			return callStatus(func() uint32 { return uint32(C.sidereon_moon_me_to_pa_orientation(p, out)) })
		})
	})
}

// Ellipsoids.

func bodyEllipsoidFrom(call func(*C.SidereonBodyEllipsoid) C.enum_SidereonStatus) (BodyEllipsoid, error) {
	var out C.SidereonBodyEllipsoid
	if err := callStatus(func() uint32 { return uint32(call(&out)) }); err != nil {
		return BodyEllipsoid{}, err
	}
	return bodyEllipsoidFromC(out), nil
}

func BodyEllipsoidSphere(radiusKm float64) (BodyEllipsoid, error) {
	return bodyEllipsoidFrom(func(out *C.SidereonBodyEllipsoid) C.enum_SidereonStatus {
		return C.sidereon_body_ellipsoid_sphere(C.double(radiusKm), out)
	})
}

func BodyEllipsoidOblate(equatorialKm, polarKm float64) (BodyEllipsoid, error) {
	return bodyEllipsoidFrom(func(out *C.SidereonBodyEllipsoid) C.enum_SidereonStatus {
		return C.sidereon_body_ellipsoid_oblate(C.double(equatorialKm), C.double(polarKm), out)
	})
}

func BodyEllipsoidTriaxial(aKm, bKm, cKm float64) (BodyEllipsoid, error) {
	return bodyEllipsoidFrom(func(out *C.SidereonBodyEllipsoid) C.enum_SidereonStatus {
		return C.sidereon_body_ellipsoid_triaxial(C.double(aKm), C.double(bKm), C.double(cKm), out)
	})
}

func BodyEllipsoidFromFlattening(equatorialKm, flattening float64) (BodyEllipsoid, error) {
	return bodyEllipsoidFrom(func(out *C.SidereonBodyEllipsoid) C.enum_SidereonStatus {
		return C.sidereon_body_ellipsoid_from_flattening(C.double(equatorialKm), C.double(flattening), out)
	})
}

func BodyEllipsoidFromIAUBody(body uint32) (BodyEllipsoid, error) {
	return bodyEllipsoidFrom(func(out *C.SidereonBodyEllipsoid) C.enum_SidereonStatus {
		return C.sidereon_body_ellipsoid_from_iau_body(C.uint32_t(body), out)
	})
}

func BodyEllipsoidFlattening(ellipsoid BodyEllipsoid) (float64, error) {
	in := bodyEllipsoidToC(ellipsoid)
	var out C.double
	err := callStatus(func() uint32 { return uint32(C.sidereon_body_ellipsoid_flattening(&in, &out)) })
	return float64(out), err
}

func BodyEllipsoidIsBiaxial(ellipsoid BodyEllipsoid) (bool, error) {
	in := bodyEllipsoidToC(ellipsoid)
	var out C.bool
	err := callStatus(func() uint32 { return uint32(C.sidereon_body_ellipsoid_is_biaxial(&in, &out)) })
	return bool(out), err
}

func BodyEllipsoidNearestPoint(ellipsoid BodyEllipsoid, point [3]float64) ([3]float64, float64, error) {
	in := bodyEllipsoidToC(ellipsoid)
	cPoint := vec3ToC(point)
	var nearest [3]C.double
	var altitude C.double
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_ellipsoid_nearest_point(&in, &cPoint[0], &nearest[0], &altitude))
	}); err != nil {
		return [3]float64{}, 0, err
	}
	return vec3FromC(nearest), float64(altitude), nil
}

func BodyEllipsoidSurfaceIntercept(ellipsoid BodyEllipsoid, origin, direction [3]float64) ([3]float64, bool, error) {
	in := bodyEllipsoidToC(ellipsoid)
	cOrigin := vec3ToC(origin)
	cDirection := vec3ToC(direction)
	var hit C.bool
	var point [3]C.double
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_ellipsoid_surface_intercept(&in, &cOrigin[0], &cDirection[0], &hit, &point[0]))
	}); err != nil {
		return [3]float64{}, false, err
	}
	return vec3FromC(point), bool(hit), nil
}

func BodyEllipsoidSurfaceNormal(ellipsoid BodyEllipsoid, point [3]float64) ([3]float64, error) {
	in := bodyEllipsoidToC(ellipsoid)
	cPoint := vec3ToC(point)
	var out [3]C.double
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_ellipsoid_surface_normal(&in, &cPoint[0], &out[0]))
	}); err != nil {
		return [3]float64{}, err
	}
	return vec3FromC(out), nil
}

func BodyEllipsoidSurfacePointAtDirection(ellipsoid BodyEllipsoid, direction [3]float64) ([3]float64, error) {
	in := bodyEllipsoidToC(ellipsoid)
	cDirection := vec3ToC(direction)
	var out [3]C.double
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_ellipsoid_surface_point_at_direction(&in, &cDirection[0], &out[0]))
	}); err != nil {
		return [3]float64{}, err
	}
	return vec3FromC(out), nil
}

// Planetocentric and planetographic coordinates.

func PlanetocentricFromRadians(longitudeEastRad, latitudeRad, radiusKm float64) (PlanetocentricPosition, error) {
	var out C.SidereonPlanetocentricPosition
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_planetocentric_from_radians(C.double(longitudeEastRad), C.double(latitudeRad), C.double(radiusKm), &out))
	}); err != nil {
		return PlanetocentricPosition{}, err
	}
	return planetocentricFromC(out), nil
}

func PlanetocentricFromDegrees(longitudeEastDeg, latitudeDeg, radiusKm float64) (PlanetocentricPosition, error) {
	var out C.SidereonPlanetocentricPosition
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_planetocentric_from_degrees(C.double(longitudeEastDeg), C.double(latitudeDeg), C.double(radiusKm), &out))
	}); err != nil {
		return PlanetocentricPosition{}, err
	}
	return planetocentricFromC(out), nil
}

func PlanetocentricDegrees(coords PlanetocentricPosition) (float64, float64, error) {
	in := planetocentricToC(coords)
	var longitude, latitude C.double
	err := callStatus(func() uint32 { return uint32(C.sidereon_planetocentric_degrees(&in, &longitude, &latitude)) })
	return float64(longitude), float64(latitude), err
}

func PlanetocentricToBodyFixed(frame BodyFixedFrame, coords PlanetocentricPosition) (BodyFixedPositionKm, error) {
	cFrame := bodyFixedFrameToC(frame)
	in := planetocentricToC(coords)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 { return uint32(C.sidereon_planetocentric_to_body_fixed(&cFrame, &in, &out)) }); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func BodyFixedToPlanetocentric(position BodyFixedPositionKm) (PlanetocentricPosition, error) {
	in := bodyFixedPositionToC(position)
	var out C.SidereonPlanetocentricPosition
	if err := callStatus(func() uint32 { return uint32(C.sidereon_body_fixed_to_planetocentric(&in, &out)) }); err != nil {
		return PlanetocentricPosition{}, err
	}
	return planetocentricFromC(out), nil
}

func PlanetocentricSurfaceToBodyFixed(frame BodyFixedFrame, ellipsoid BodyEllipsoid, longitudeEastRad, latitudeRad float64) (BodyFixedPositionKm, error) {
	cFrame := bodyFixedFrameToC(frame)
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_planetocentric_surface_to_body_fixed(&cFrame, &cEllipsoid, C.double(longitudeEastRad), C.double(latitudeRad), &out))
	}); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func PlanetographicFromRadians(longitudeRad, latitudeRad, altitudeKm float64, sense uint32) (PlanetographicPosition, error) {
	var out C.SidereonPlanetographicPosition
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_planetographic_from_radians(C.double(longitudeRad), C.double(latitudeRad), C.double(altitudeKm), C.uint32_t(sense), &out))
	}); err != nil {
		return PlanetographicPosition{}, err
	}
	return planetographicFromC(out), nil
}

func PlanetographicFromDegrees(longitudeDeg, latitudeDeg, altitudeKm float64, sense uint32) (PlanetographicPosition, error) {
	var out C.SidereonPlanetographicPosition
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_planetographic_from_degrees(C.double(longitudeDeg), C.double(latitudeDeg), C.double(altitudeKm), C.uint32_t(sense), &out))
	}); err != nil {
		return PlanetographicPosition{}, err
	}
	return planetographicFromC(out), nil
}

func PlanetographicDegrees(coords PlanetographicPosition) (float64, float64, error) {
	in := planetographicToC(coords)
	var longitude, latitude C.double
	err := callStatus(func() uint32 { return uint32(C.sidereon_planetographic_degrees(&in, &longitude, &latitude)) })
	return float64(longitude), float64(latitude), err
}

func PlanetographicToBodyFixed(frame BodyFixedFrame, ellipsoid BodyEllipsoid, coords PlanetographicPosition) (BodyFixedPositionKm, error) {
	cFrame := bodyFixedFrameToC(frame)
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	in := planetographicToC(coords)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_planetographic_to_body_fixed(&cFrame, &cEllipsoid, &in, &out))
	}); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func BodyFixedToPlanetographic(position BodyFixedPositionKm, ellipsoid BodyEllipsoid, sense uint32) (PlanetographicPosition, error) {
	in := bodyFixedPositionToC(position)
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	var out C.SidereonPlanetographicPosition
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_fixed_to_planetographic(&in, &cEllipsoid, C.uint32_t(sense), &out))
	}); err != nil {
		return PlanetographicPosition{}, err
	}
	return planetographicFromC(out), nil
}

// Surface geometry.

func SubObserverPointOnBody(ellipsoid BodyEllipsoid, observer BodyFixedPositionKm, method uint32) (SubPointResult, error) {
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	in := bodyFixedPositionToC(observer)
	var out C.SidereonSubPointResult
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_sub_observer_point_on_body(&cEllipsoid, &in, C.uint32_t(method), &out))
	}); err != nil {
		return SubPointResult{}, err
	}
	return SubPointResult{
		SurfacePoint:        bodyFixedPositionFromC(out.surface_point),
		ObserverToSurfaceKm: vec3FromC(out.observer_to_surface_km),
		RangeKm:             float64(out.range_km),
		AltitudeKm:          float64(out.altitude_km),
		SurfaceNormal:       vec3FromC(out.surface_normal),
	}, nil
}

func SurfaceIlluminationAngles(ellipsoid BodyEllipsoid, surfacePoint, observer, illuminator BodyFixedPositionKm) (IlluminationAngles, error) {
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	cSurface := bodyFixedPositionToC(surfacePoint)
	cObserver := bodyFixedPositionToC(observer)
	cIlluminator := bodyFixedPositionToC(illuminator)
	var out C.SidereonIlluminationAngles
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_surface_illumination_angles(&cEllipsoid, &cSurface, &cObserver, &cIlluminator, &out))
	}); err != nil {
		return IlluminationAngles{}, err
	}
	return IlluminationAngles{
		PhaseRad:                float64(out.phase_rad),
		IncidenceRad:            float64(out.incidence_rad),
		EmissionRad:             float64(out.emission_rad),
		PhaseDeg:                float64(out.phase_deg),
		IncidenceDeg:            float64(out.incidence_deg),
		EmissionDeg:             float64(out.emission_deg),
		IlluminatorElevationDeg: float64(out.illuminator_elevation_deg),
	}, nil
}

// Surface observers.

func bodySurfaceObserverFrom(call func(*C.SidereonBodySurfaceObserver) C.enum_SidereonStatus) (BodySurfaceObserver, error) {
	var out C.SidereonBodySurfaceObserver
	if err := callStatus(func() uint32 { return uint32(call(&out)) }); err != nil {
		return BodySurfaceObserver{}, err
	}
	return bodySurfaceObserverFromC(out), nil
}

func BodySurfaceObserverFromBodyFixed(position BodyFixedPositionKm, ellipsoid BodyEllipsoid) (BodySurfaceObserver, error) {
	in := bodyFixedPositionToC(position)
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	return bodySurfaceObserverFrom(func(out *C.SidereonBodySurfaceObserver) C.enum_SidereonStatus {
		return C.sidereon_body_surface_observer_from_body_fixed(&in, &cEllipsoid, out)
	})
}

func BodySurfaceObserverFromPlanetocentric(frame BodyFixedFrame, ellipsoid BodyEllipsoid, coords PlanetocentricPosition) (BodySurfaceObserver, error) {
	cFrame := bodyFixedFrameToC(frame)
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	in := planetocentricToC(coords)
	return bodySurfaceObserverFrom(func(out *C.SidereonBodySurfaceObserver) C.enum_SidereonStatus {
		return C.sidereon_body_surface_observer_from_planetocentric(&cFrame, &cEllipsoid, &in, out)
	})
}

func BodySurfaceObserverFromPlanetographic(frame BodyFixedFrame, ellipsoid BodyEllipsoid, coords PlanetographicPosition) (BodySurfaceObserver, error) {
	cFrame := bodyFixedFrameToC(frame)
	cEllipsoid := bodyEllipsoidToC(ellipsoid)
	in := planetographicToC(coords)
	return bodySurfaceObserverFrom(func(out *C.SidereonBodySurfaceObserver) C.enum_SidereonStatus {
		return C.sidereon_body_surface_observer_from_planetographic(&cFrame, &cEllipsoid, &in, out)
	})
}

func BodySurfaceObserverPosition(observer BodySurfaceObserver) (BodyFixedPositionKm, error) {
	in := bodySurfaceObserverToC(observer)
	var out C.SidereonBodyFixedPositionKm
	if err := callStatus(func() uint32 { return uint32(C.sidereon_body_surface_observer_position(&in, &out)) }); err != nil {
		return BodyFixedPositionKm{}, err
	}
	return bodyFixedPositionFromC(out), nil
}

func BodySurfaceObserverSurfaceNormal(observer BodySurfaceObserver) ([3]float64, error) {
	in := bodySurfaceObserverToC(observer)
	var out [3]C.double
	if err := callStatus(func() uint32 { return uint32(C.sidereon_body_surface_observer_surface_normal(&in, &out[0])) }); err != nil {
		return [3]float64{}, err
	}
	return vec3FromC(out), nil
}

func BodySurfaceObserverLocalENUBasis(observer BodySurfaceObserver) (LocalENUBasis, error) {
	in := bodySurfaceObserverToC(observer)
	var out C.SidereonLocalEnuBasis
	if err := callStatus(func() uint32 { return uint32(C.sidereon_body_surface_observer_local_enu_basis(&in, &out)) }); err != nil {
		return LocalENUBasis{}, err
	}
	return LocalENUBasis{East: vec3FromC(out.east), North: vec3FromC(out.north), Up: vec3FromC(out.up)}, nil
}

func BodySurfaceObserverLookAngle(observer BodySurfaceObserver, target BodyFixedPositionKm) (BodySurfaceLookAngle, error) {
	in := bodySurfaceObserverToC(observer)
	cTarget := bodyFixedPositionToC(target)
	var out C.SidereonBodySurfaceLookAngle
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_body_surface_observer_look_angle_from_body_fixed(&in, &cTarget, &out))
	}); err != nil {
		return BodySurfaceLookAngle{}, err
	}
	return bodySurfaceLookAngleFromC(out), nil
}

// Observation options and observations.

func BodyObserveOptionsDefault() (BodyObserveOptions, error) {
	var out C.SidereonBodyObserveOptionsV1
	withCThread(func() { out = C.sidereon_body_observe_options_v1_default() })
	return bodyObserveOptionsFromC(out), nil
}

func BodyObserveOptionsGeometric() (BodyObserveOptions, error) {
	var out C.SidereonBodyObserveOptionsV1
	withCThread(func() { out = C.sidereon_body_observe_options_v1_geometric() })
	return bodyObserveOptionsFromC(out), nil
}

func BodyObserveOptionsAstrometric() (BodyObserveOptions, error) {
	var out C.SidereonBodyObserveOptionsV1
	withCThread(func() { out = C.sidereon_body_observe_options_v1_astrometric() })
	return bodyObserveOptionsFromC(out), nil
}

func observeOptionsPointer(options *BodyObserveOptions, storage *C.SidereonBodyObserveOptionsV1) *C.SidereonBodyObserveOptionsV1 {
	if options == nil {
		return nil
	}
	*storage = bodyObserveOptionsToC(*options)
	return storage
}

func ObserveFromBodySurfaceSPK(observer BodySurfaceObserver, orientation *BodyOrientation, spk *SPK, target int32, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	if orientation == nil || orientation.handle == nil || spk == nil || spk.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	cObserver := bodySurfaceObserverToC(observer)
	var cOptions C.SidereonBodyObserveOptionsV1
	optionsPointer := observeOptionsPointer(options, &cOptions)
	var out C.SidereonBodySurfaceObservation
	err := withPositioningPair(orientation.handle, spk.handle, func(o, s unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_observe_from_body_surface_spk(&cObserver, (*C.SidereonBodyOrientation)(o), (*C.SidereonSpk)(s), C.int32_t(target), optionsPointer, &out))
		})
	})
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(spk)
	if err != nil {
		return BodySurfaceObservation{}, err
	}
	return bodySurfaceObservationFromC(out), nil
}

func ObserveFromBodySurfaceSPKKernels(observer BodySurfaceObserver, orientation *BodyOrientation, kernels []*SPK, target int32, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	if orientation == nil || orientation.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	handles := make([]*positioningHandle, 0, len(kernels)+1)
	handles = append(handles, orientation.handle)
	for _, kernel := range kernels {
		if kernel == nil || kernel.handle == nil {
			return BodySurfaceObservation{}, ErrClosed
		}
		handles = append(handles, kernel.handle)
	}
	count, err := checkedNativeSize(len(kernels))
	if err != nil {
		return BodySurfaceObservation{}, err
	}
	cObserver := bodySurfaceObserverToC(observer)
	var cOptions C.SidereonBodyObserveOptionsV1
	optionsPointer := observeOptionsPointer(options, &cOptions)
	var out C.SidereonBodySurfaceObservation
	err = withPositioningHandles(handles, func(pointers []unsafe.Pointer) error {
		var kernelArray **C.SidereonSpk
		if len(kernels) != 0 {
			size, sizeErr := checkedNativeAllocationSize(len(kernels), unsafe.Sizeof((*C.SidereonSpk)(nil)))
			if sizeErr != nil {
				return sizeErr
			}
			memory := C.calloc(1, C.size_t(size))
			if memory == nil {
				return errors.New("sidereon: unable to allocate native SPK kernel list")
			}
			defer C.free(memory)
			array := unsafe.Slice((**C.SidereonSpk)(memory), len(kernels))
			for i := range kernels {
				array[i] = (*C.SidereonSpk)(pointers[i+1])
			}
			kernelArray = (**C.SidereonSpk)(memory)
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_observe_from_body_surface_spk_kernels(&cObserver, (*C.SidereonBodyOrientation)(pointers[0]), kernelArray, count, C.int32_t(target), optionsPointer, &out))
		})
	})
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(kernels)
	if err != nil {
		return BodySurfaceObservation{}, err
	}
	return bodySurfaceObservationFromC(out), nil
}

func ObserveFromBodySurfaceBarycentricState(observer BodySurfaceObserver, orientation *BodyOrientation, spk *SPK, targetPositionKm, targetVelocityKmS [3]float64, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	if orientation == nil || orientation.handle == nil || spk == nil || spk.handle == nil {
		return BodySurfaceObservation{}, ErrClosed
	}
	cObserver := bodySurfaceObserverToC(observer)
	cPosition := vec3ToC(targetPositionKm)
	cVelocity := vec3ToC(targetVelocityKmS)
	var cOptions C.SidereonBodyObserveOptionsV1
	optionsPointer := observeOptionsPointer(options, &cOptions)
	var out C.SidereonBodySurfaceObservation
	err := withPositioningPair(orientation.handle, spk.handle, func(o, s unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_observe_from_body_surface_barycentric_state(&cObserver, (*C.SidereonBodyOrientation)(o), (*C.SidereonSpk)(s), &cPosition[0], &cVelocity[0], optionsPointer, &out))
		})
	})
	runtime.KeepAlive(orientation)
	runtime.KeepAlive(spk)
	if err != nil {
		return BodySurfaceObservation{}, err
	}
	return bodySurfaceObservationFromC(out), nil
}

func ObserveFromBodySurfaceDirect(observer BodySurfaceObserver, orientation *BodyOrientation, observerBodyPositionKm, observerBodyVelocityKmS, targetPositionKm, targetVelocityKmS [3]float64, sunPositionKm *[3]float64, options *BodyObserveOptions) (BodySurfaceObservation, error) {
	cObserver := bodySurfaceObserverToC(observer)
	cBodyPosition := vec3ToC(observerBodyPositionKm)
	cBodyVelocity := vec3ToC(observerBodyVelocityKmS)
	cTargetPosition := vec3ToC(targetPositionKm)
	cTargetVelocity := vec3ToC(targetVelocityKmS)
	var cSun [3]C.double
	var sunPointer *C.double
	if sunPositionKm != nil {
		cSun = vec3ToC(*sunPositionKm)
		sunPointer = &cSun[0]
	}
	var cOptions C.SidereonBodyObserveOptionsV1
	optionsPointer := observeOptionsPointer(options, &cOptions)
	var out C.SidereonBodySurfaceObservation
	err := orientation.withPointer(func(p *C.SidereonBodyOrientation) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_observe_from_body_surface_direct(&cObserver, p, &cBodyPosition[0], &cBodyVelocity[0], &cTargetPosition[0], &cTargetVelocity[0], sunPointer, optionsPointer, &out))
		})
	})
	if err != nil {
		return BodySurfaceObservation{}, err
	}
	return bodySurfaceObservationFromC(out), nil
}
