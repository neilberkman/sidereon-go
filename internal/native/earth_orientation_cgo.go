//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"unsafe"
)

func IERS2010EarthOrientationProviderEqual(left *IERS2010EarthOrientationProvider, right *IERS2010EarthOrientationProvider) (bool, error) {
	return withOrbitHandles([]*positioningHandle{left.orbitHandle(), right.orbitHandle()}, func(pointers []unsafe.Pointer) (bool, error) {
		var value C.bool
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_iers2010_earth_orientation_provider_equal((*C.SidereonIers2010EarthOrientationProvider)(pointers[0]), (*C.SidereonIers2010EarthOrientationProvider)(pointers[1]), &value))
		})
		return bool(value), err
	})
}

func IERS2010EarthOrientationProviderNew(samples []IERS2010EopSample) (*IERS2010EarthOrientationProvider, error) {
	samplesC := orbitMap(samples, func(item IERS2010EopSample) C.SidereonIers2010EopSample { return orbitIERS2010EopSampleToC(item) })
	var value *C.SidereonIers2010EarthOrientationProvider
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iers2010_earth_orientation_provider_new(unsafe.SliceData(samplesC), C.size_t(len(samples)), &value))
	})
	return newOrbitIERS2010EarthOrientationProvider(value, err)
}

func IERS2010EarthOrientationProviderOrientationAtTDBSeconds(provider *IERS2010EarthOrientationProvider, epochTDBSeconds float64) (EarthOrientation, error) {
	return withOrbitHandles([]*positioningHandle{provider.orbitHandle()}, func(pointers []unsafe.Pointer) (EarthOrientation, error) {
		var value C.SidereonEarthOrientation
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_iers2010_earth_orientation_provider_orientation_at_tdb_seconds((*C.SidereonIers2010EarthOrientationProvider)(pointers[0]), C.double(epochTDBSeconds), &value))
		})
		return orbitEarthOrientationFromC(value), err
	})
}

func IERS2010EarthOrientationProviderOrientationAtUTCMJD(provider *IERS2010EarthOrientationProvider, mjdUTC int32, secondsInDay float64) (EarthOrientation, error) {
	return withOrbitHandles([]*positioningHandle{provider.orbitHandle()}, func(pointers []unsafe.Pointer) (EarthOrientation, error) {
		var value C.SidereonEarthOrientation
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_iers2010_earth_orientation_provider_orientation_at_utc_mjd((*C.SidereonIers2010EarthOrientationProvider)(pointers[0]), C.int32_t(mjdUTC), C.double(secondsInDay), &value))
		})
		return orbitEarthOrientationFromC(value), err
	})
}

func IERS2010EarthOrientationProviderWithValidity(provider *IERS2010EarthOrientationProvider, permissive bool) (*IERS2010EarthOrientationProvider, error) {
	return withOrbitHandles([]*positioningHandle{provider.orbitHandle()}, func(pointers []unsafe.Pointer) (*IERS2010EarthOrientationProvider, error) {
		var value *C.SidereonIers2010EarthOrientationProvider
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_iers2010_earth_orientation_provider_with_validity((*C.SidereonIers2010EarthOrientationProvider)(pointers[0]), C.bool(permissive), &value))
		})
		return newOrbitIERS2010EarthOrientationProvider(value, err)
	})
}

func ITRFToGCRFPositionM(positionM [3]float64, scales TimeScales, xpArcsec, ypArcsec float64) (output [3]float64, err error) {
	input := cTimeScales(scales)
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_earth_orientation_itrf_to_gcrf_position_m(&input, C.double(xpArcsec), C.double(ypArcsec),
			(*C.double)(unsafe.Pointer(&positionM)), (*C.double)(unsafe.Pointer(&output))))
	})
	return output, err
}

func IERS2010ITRFToGCRFPositionMAtTDBSeconds(provider *IERS2010EarthOrientationProvider, positionM [3]float64, epochTDBSeconds float64) (output [3]float64, err error) {
	err = provider.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iers2010_earth_orientation_provider_itrf_to_gcrf_position_m_at_tdb_seconds(
				(*C.SidereonIers2010EarthOrientationProvider)(pointer), C.double(epochTDBSeconds),
				(*C.double)(unsafe.Pointer(&positionM)), (*C.double)(unsafe.Pointer(&output))))
		})
	})
	return output, err
}

func IERS2010ITRFToGCRFPositionMAtUTCMJD(provider *IERS2010EarthOrientationProvider, positionM [3]float64, mjdUTC int32, secondsInDay float64) (output [3]float64, err error) {
	err = provider.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iers2010_earth_orientation_provider_itrf_to_gcrf_position_m_at_utc_mjd(
				(*C.SidereonIers2010EarthOrientationProvider)(pointer), C.int32_t(mjdUTC), C.double(secondsInDay),
				(*C.double)(unsafe.Pointer(&positionM)), (*C.double)(unsafe.Pointer(&output))))
		})
	})
	return output, err
}

type IAU2006Rotation struct {
	handle *positioningHandle
}

func (rotation *IAU2006Rotation) orbitHandle() *positioningHandle {
	if rotation == nil {
		return nil
	}
	return rotation.handle
}

func (rotation *IAU2006Rotation) Close() error { return rotation.orbitHandle().close() }

func newIAU2006Rotation(value *C.SidereonIau2006Rotation, err error) (*IAU2006Rotation, error) {
	handle, err := adoptOrbitHandle(unsafe.Pointer(value), err, func(pointer unsafe.Pointer) {
		C.sidereon_iau2006_rotation_free((*C.SidereonIau2006Rotation)(pointer))
	})
	if err != nil {
		return nil, err
	}
	return &IAU2006Rotation{handle: handle}, nil
}

func NewIAU2006Rotation(tt, ut1, polarMotionRad [2]float64) (*IAU2006Rotation, error) {
	var value *C.SidereonIau2006Rotation
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iau2006_rotation_new((*C.double)(unsafe.Pointer(&tt)), (*C.double)(unsafe.Pointer(&ut1)),
			(*C.double)(unsafe.Pointer(&polarMotionRad)), &value))
	})
	return newIAU2006Rotation(value, err)
}

func IAU2006RotationFromUTC(utc [2]float64, before, after IERS2010EopSample) (*IAU2006Rotation, error) {
	var value *C.SidereonIau2006Rotation
	first, second := orbitIERS2010EopSampleToC(before), orbitIERS2010EopSampleToC(after)
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iau2006_rotation_from_utc((*C.double)(unsafe.Pointer(&utc)), &first, &second, &value))
	})
	return newIAU2006Rotation(value, err)
}

func (rotation *IAU2006Rotation) GCRSToCIRSMatrix() ([3][3]float64, error) {
	var output [9]C.double
	err := rotation.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iau2006_rotation_gcrs_to_cirs_matrix((*C.SidereonIau2006Rotation)(pointer), &output[0]))
		})
	})
	return flatToMatrix(&output), err
}

func (rotation *IAU2006Rotation) CIRSToITRSMatrix() ([3][3]float64, error) {
	var output [9]C.double
	err := rotation.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iau2006_rotation_cirs_to_itrs_matrix((*C.SidereonIau2006Rotation)(pointer), &output[0]))
		})
	})
	return flatToMatrix(&output), err
}

func (rotation *IAU2006Rotation) ToITRS(vector [3]float64) (output [3]float64, err error) {
	err = rotation.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iau2006_rotation_to_itrs((*C.SidereonIau2006Rotation)(pointer),
				(*C.double)(unsafe.Pointer(&vector)), (*C.double)(unsafe.Pointer(&output))))
		})
	})
	return output, err
}

func (rotation *IAU2006Rotation) ToGCRS(vector [3]float64) (output [3]float64, err error) {
	err = rotation.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_iau2006_rotation_to_gcrs((*C.SidereonIau2006Rotation)(pointer),
				(*C.double)(unsafe.Pointer(&vector)), (*C.double)(unsafe.Pointer(&output))))
		})
	})
	return output, err
}
