//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
*/
import "C"

import "unsafe"

func Chi2InvAccurate(probability float64, dof uint64) (float64, error) {
	var output C.double
	err := callQualityStatus(func() uint32 {
		return uint32(C.sidereon_chi2_inv_accurate(C.double(probability), C.size_t(dof), &output))
	})
	return float64(output), err
}

func Chi2IsfAccurate(probability float64, dof uint64) (float64, error) {
	var output C.double
	err := callQualityStatus(func() uint32 {
		return uint32(C.sidereon_chi2_isf_accurate(C.double(probability), C.size_t(dof), &output))
	})
	return float64(output), err
}

func Chi2InvCephes(probability float64, dof uint64) (float64, error) {
	var output C.double
	err := callQualityStatus(func() uint32 {
		return uint32(C.sidereon_chi2_inv_cephes(C.double(probability), C.size_t(dof), &output))
	})
	return float64(output), err
}

func Chi2IsfCephes(probability float64, dof uint64) (float64, error) {
	var output C.double
	err := callQualityStatus(func() uint32 {
		return uint32(C.sidereon_chi2_isf_cephes(C.double(probability), C.size_t(dof), &output))
	})
	return float64(output), err
}

func OrekitEarthLightingRatioM(satellitePositionM, sunPositionM [3]float64, model uint32) (float64, error) {
	var output C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_orekit_earth_lighting_ratio_m((*C.double)(unsafe.Pointer(&satellitePositionM)), (*C.double)(unsafe.Pointer(&sunPositionM)), C.uint32_t(model), &output))
	})
	return float64(output), err
}

func OrekitMoonLightingRatioM(satellitePositionM, sunPositionM, moonPositionM [3]float64) (float64, error) {
	var output C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_orekit_moon_lighting_ratio_m((*C.double)(unsafe.Pointer(&satellitePositionM)), (*C.double)(unsafe.Pointer(&sunPositionM)), (*C.double)(unsafe.Pointer(&moonPositionM)), &output))
	})
	return float64(output), err
}

func OrekitEarthMoonLightingRatioM(satellitePositionM, sunPositionM, moonPositionM [3]float64, model uint32) (float64, error) {
	var output C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_orekit_earth_moon_lighting_ratio_m((*C.double)(unsafe.Pointer(&satellitePositionM)), (*C.double)(unsafe.Pointer(&sunPositionM)), (*C.double)(unsafe.Pointer(&moonPositionM)), C.uint32_t(model), &output))
	})
	return float64(output), err
}

func OrekitEarthMoonShadowFractionM(satellitePositionM, sunPositionM, moonPositionM [3]float64, model uint32) (float64, error) {
	var output C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_orekit_earth_moon_shadow_fraction_m((*C.double)(unsafe.Pointer(&satellitePositionM)), (*C.double)(unsafe.Pointer(&sunPositionM)), (*C.double)(unsafe.Pointer(&moonPositionM)), C.uint32_t(model), &output))
	})
	return float64(output), err
}

func GCRSToMeanOfDateVector(vector [3]float64, scales TimeScales) (output [3]float64, err error) {
	input := cTimeScales(scales)
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_frame_gcrs_to_mean_of_date_vector((*C.double)(unsafe.Pointer(&vector)), &input, (*C.double)(unsafe.Pointer(&output))))
	})
	return output, err
}

func MeanOfDateToGCRSVector(vector [3]float64, scales TimeScales) (output [3]float64, err error) {
	input := cTimeScales(scales)
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_frame_mean_of_date_to_gcrs_vector((*C.double)(unsafe.Pointer(&vector)), &input, (*C.double)(unsafe.Pointer(&output))))
	})
	return output, err
}

func ITRSToTopocentricSkyfield(positionKm [3]float64, latitudeDeg, longitudeDeg, altitudeKm float64) (output [3]float64, err error) {
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_frame_itrs_to_topocentric_skyfield((*C.double)(unsafe.Pointer(&positionKm)),
			C.double(latitudeDeg), C.double(longitudeDeg), C.double(altitudeKm), (*C.double)(unsafe.Pointer(&output))))
	})
	return output, err
}

func SolarRadiationPressureWithPressureAndSpacecraft(cr, areaM2, massKg, pressureNM2, referenceDistanceM float64, shadow RadiationShadowOptions) (*ForceModel, error) {
	var value *C.SidereonForceModel
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_solar_radiation_pressure_with_pressure_and_spacecraft(C.double(cr), C.double(areaM2),
			C.double(massKg), C.double(pressureNM2), C.double(referenceDistanceM), orbitRadiationShadowOptionsToC(shadow), &value))
	})
	return newOrbitForceModel(value, err)
}

func SolarRadiationPressureAccelerationWithOrekitEclipseM(model *ForceModel, positionM, sunPositionM, moonPositionM [3]float64) ([3]float64, error) {
	return withOrbitHandles([]*positioningHandle{model.orbitHandle()}, func(pointers []unsafe.Pointer) ([3]float64, error) {
		var value C.SidereonVector3
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_solar_radiation_pressure_acceleration_with_orekit_eclipse_m((*C.SidereonForceModel)(pointers[0]),
				orbitVectorToC(positionM), orbitVectorToC(sunPositionM), orbitVectorToC(moonPositionM), &value))
		})
		return orbitVectorFromC(value), err
	})
}

func SphericalHarmonicGravityBodyFixedPerturbationAtSI(gravity *SphericalHarmonicGravity, positionM [3]float64, epochTTSeconds float64) (float64, [3]float64, error) {
	var potential C.double
	var acceleration C.SidereonVector3
	err := gravity.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_spherical_harmonic_gravity_body_fixed_perturbation_at_si((*C.SidereonSphericalHarmonicGravity)(pointer),
				orbitVectorToC(positionM), C.double(epochTTSeconds), &potential, &acceleration))
		})
	})
	return float64(potential), orbitVectorFromC(acceleration), err
}

func OceanTideLoadingRTKLIB(stationECEFM [3]float64, year, month, day int32, fractionalHour float64, loading OceanLoadingBLQ) (output [3]float64, typed NativeStationTideError, err error) {
	input := cOcean(loading)
	err = withCThreadError(func() error {
		status := C.sidereon_ocean_tide_loading_rtklib((*C.double)(unsafe.Pointer(&stationECEFM)), C.int32_t(year), C.int32_t(month),
			C.int32_t(day), C.double(fractionalHour), &input, (*C.double)(unsafe.Pointer(&output)))
		if status == C.SIDEREON_STATUS_OK {
			return nil
		}
		var captureErr error
		typed, captureErr = readStationTideErrorLocked(status)
		return captureErr
	})
	return output, typed, err
}
