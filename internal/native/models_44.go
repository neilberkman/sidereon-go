//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
*/
import "C"

import (
	"slices"
	"unsafe"
)

const PropagationIntegratorAutomaticValue = uint32(C.SIDEREON_PROPAGATION_INTEGRATOR_AUTOMATIC)

func isAutomaticIntegrator(value uint32) bool { return value == PropagationIntegratorAutomaticValue }

func GeodesicDirectDetailed(lat, lon, azimuth, distance float64) ([8]float64, error) {
	var d C.SidereonGeodesicDirectDetailedResult
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_geodesic_direct_detailed(C.double(lat), C.double(lon), C.double(azimuth), C.double(distance), &d))
	})
	return [8]float64{float64(d.lat2_deg), float64(d.lon2_deg), float64(d.azi2_deg), float64(d.s12_m), float64(d.a12_deg), float64(d.m12_m), float64(d.scale12), float64(d.scale21)}, err
}

func GeodesicInverseDetailed(lat1, lon1, lat2, lon2 float64) ([7]float64, error) {
	var d C.SidereonGeodesicInverseDetailedResult
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_geodesic_inverse_detailed(C.double(lat1), C.double(lon1), C.double(lat2), C.double(lon2), &d))
	})
	return [7]float64{float64(d.s12_m), float64(d.azi1_deg), float64(d.azi2_deg), float64(d.a12_deg), float64(d.m12_m), float64(d.scale12), float64(d.scale21)}, err
}

func TryFindLeapSeconds(jd float64) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 { return uint32(C.sidereon_try_find_leap_seconds(C.double(jd), &out)) })
	return float64(out), err
}

func UTCToTAIJD(jd JulianDate) (JulianDate, error) {
	var out [2]C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_utc_to_tai_jd(C.double(jd.Whole), C.double(jd.Fraction), &out[0]))
	})
	return JulianDate{Whole: float64(out[0]), Fraction: float64(out[1])}, err
}

func TAIToUTCJD(jd JulianDate) (JulianDate, error) {
	var out [2]C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tai_to_utc_jd(C.double(jd.Whole), C.double(jd.Fraction), &out[0]))
	})
	return JulianDate{Whole: float64(out[0]), Fraction: float64(out[1])}, err
}

func TryDOPRTKLIB(angles []AzimuthElevationRad, mask float64) (Dop, error) {
	rows := relposAngles(angles)
	var out C.SidereonDop
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_try_dop_rtklib(unsafe.SliceData(rows), C.size_t(len(rows)), C.double(mask), &out))
	})
	return rtklibDOPFromC(out), err
}

func relposAngles(angles []AzimuthElevationRad) []C.SidereonAzimuthElevationRad {
	return orbitMap(angles, func(v AzimuthElevationRad) C.SidereonAzimuthElevationRad {
		return C.SidereonAzimuthElevationRad{azimuth_rad: C.double(v.AzimuthRad), elevation_rad: C.double(v.ElevationRad)}
	})
}

func OceanTideLoadingARG2(station [3]float64, year, month, day int32, hour float64, loading OceanLoadingBLQ) (out [3]float64, typed NativeStationTideError, err error) {
	input := cOcean(loading)
	err = withCThreadError(func() error {
		status := C.sidereon_ocean_tide_loading_arg2((*C.double)(unsafe.Pointer(&station)), C.int32_t(year), C.int32_t(month), C.int32_t(day), C.double(hour), &input, (*C.double)(unsafe.Pointer(&out)))
		if status == C.SIDEREON_STATUS_OK {
			return nil
		}
		var captureErr error
		typed, captureErr = readStationTideErrorLocked(status)
		return captureErr
	})
	return
}

func PPPFilterUpdate(state, covariance, design, innovation, noise []float64) error {
	if len(state) > 0 && len(covariance) > 0 {
		const width = unsafe.Sizeof(float64(0))
		x, p := uintptr(unsafe.Pointer(&state[0])), uintptr(unsafe.Pointer(&covariance[0]))
		if x <= p && p-x < uintptr(len(state))*width || p < x && x-p < uintptr(len(covariance))*width {
			return invalidArgument("overlapping PPP state and covariance")
		}
	}
	// Separate writable buffers also allow read-only inputs to alias the priors.
	x, p := slices.Clone(state), slices.Clone(covariance)
	data := func(v []float64) *C.double { return (*C.double)(unsafe.Pointer(unsafe.SliceData(v))) }
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ppp_filter_update(data(x), C.size_t(len(x)), data(p), C.size_t(len(p)), data(design), C.size_t(len(design)), data(innovation), C.size_t(len(innovation)), data(noise), C.size_t(len(noise))))
	})
	if err == nil {
		copy(state, x)
		copy(covariance, p)
	}
	return err
}
