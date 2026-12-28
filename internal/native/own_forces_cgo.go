//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>

extern int32_t sidereonGoAcceleration(void *, SidereonCartesianState *, double *, size_t, double *);

static inline SidereonAccelerationFunction go_acceleration(void) {
	return (SidereonAccelerationFunction)sidereonGoAcceleration;
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

var _ = [1]struct{}{}[C.SIDEREON_SOLID_EARTH_TIDE_COEFFICIENT_COUNT-SolidEarthTideCoefficientCount]

//export sidereonGoAcceleration
func sidereonGoAcceleration(data unsafe.Pointer, state *C.SidereonCartesianState, parameters *C.double, count C.size_t, out *C.double) C.int32_t {
	call := callerFunctionOf(data)
	return call.run(func() error {
		value, err := call.function.(func(CartesianState, []float64) ([3]float64, error))(cartesianStateFromC(*state), doublesFromC(unsafe.Slice(parameters, count)))
		copy(unsafe.Slice(out, 3), doublesToC(value[:]))
		return err
	})
}

func AccelerationDifferenceQuotientPartials(function func(CartesianState, []float64) ([3]float64, error), state CartesianState, parameters []float64) (AccelerationPartials, error) {
	values, input := doublesToC(parameters), cCartesianState(state)
	var out C.SidereonAccelerationPartials
	err := withCallerFunction(function, func(data unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_acceleration_difference_quotient_partials(C.go_acceleration(), data, &input, firstRow(values), C.size_t(len(values)), &out)
		})
	})
	return orbitAccelerationPartialsFromC(out), err
}

func ForceModelDifferenceQuotientPartials(model *ForceModel, state CartesianState, parameters []float64, context *PropagationContext) (AccelerationPartials, error) {
	values, input := doublesToC(parameters), cCartesianState(state)
	return withOrbitContext([]*positioningHandle{model.orbitHandle()}, context, func(pointers []unsafe.Pointer, contextC *C.SidereonPropagationContext) (AccelerationPartials, error) {
		var out C.SidereonAccelerationPartials
		err := statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_force_model_difference_quotient_partials((*C.SidereonForceModel)(pointers[0]), &input, firstRow(values), C.size_t(len(values)), contextC, &out)
		})
		return orbitAccelerationPartialsFromC(out), err
	})
}

func SphericalHarmonicGravityFromCoefficients(info SphericalHarmonicGravityInfo, coefficients []SphericalHarmonicCoefficient) (*SphericalHarmonicGravity, error) {
	rows := orbitMap(coefficients, func(value SphericalHarmonicCoefficient) C.SidereonSphericalHarmonicCoefficient {
		return C.SidereonSphericalHarmonicCoefficient{degree: C.uint16_t(value.Degree), order: C.uint16_t(value.Order), c: C.double(value.C), s: C.double(value.S)}
	})
	var out *C.SidereonSphericalHarmonicGravity
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_spherical_harmonic_gravity_from_coefficients(C.double(info.MuKm3S2), C.double(info.ReferenceRadiusKm),
			C.uint16_t(info.MaxDegree), C.uint16_t(info.MaxOrder), firstRow(rows), C.size_t(len(rows)), C.uint32_t(info.TideSystem), &out)
	})
	return newOrbitSphericalHarmonicGravity(out, err)
}

func (v *SphericalHarmonicGravity) Info() (SphericalHarmonicGravityInfo, error) {
	return withOrbitHandles([]*positioningHandle{v.orbitHandle()}, func(pointers []unsafe.Pointer) (SphericalHarmonicGravityInfo, error) {
		var out C.SidereonSphericalHarmonicGravityInfo
		err := statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_spherical_harmonic_gravity_info((*C.SidereonSphericalHarmonicGravity)(pointers[0]), &out)
		})
		return SphericalHarmonicGravityInfo{
			MuKm3S2: float64(out.mu_km3_s2), ReferenceRadiusKm: float64(out.reference_radius_km),
			MaxDegree: uint16(out.max_degree), MaxOrder: uint16(out.max_order), TideSystem: uint32(out.tide_system),
		}, err
	})
}

func solidEarthTideOptionsC(value *SolidEarthTideOptions) *C.SidereonSolidEarthTideOptions {
	if value == nil {
		return nil
	}
	return &C.SidereonSolidEarthTideOptions{
		mu_earth_km3_s2: C.double(value.MuEarthKm3S2), reference_radius_km: C.double(value.ReferenceRadiusKm),
		gm_sun_km3_s2: C.double(value.GMSunKm3S2), gm_moon_km3_s2: C.double(value.GMMoonKm3S2),
		frequency_dependent: C.bool(value.FrequencyDependent), tide_system: C.uint32_t(value.TideSystem),
	}
}

func solidEarthTideOptionsFromC(value C.SidereonSolidEarthTideOptions) SolidEarthTideOptions {
	return SolidEarthTideOptions{
		MuEarthKm3S2: float64(value.mu_earth_km3_s2), ReferenceRadiusKm: float64(value.reference_radius_km),
		GMSunKm3S2: float64(value.gm_sun_km3_s2), GMMoonKm3S2: float64(value.gm_moon_km3_s2),
		FrequencyDependent: bool(value.frequency_dependent), TideSystem: uint32(value.tide_system),
	}
}

func SolidEarthTideOptionsDefault() (SolidEarthTideOptions, error) {
	var out C.SidereonSolidEarthTideOptions
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_solid_earth_tide_options_init(&out) })
	return solidEarthTideOptionsFromC(out), err
}

func (v *SphericalHarmonicGravity) SolidEarthTideOptions() (SolidEarthTideOptions, error) {
	return withOrbitHandles([]*positioningHandle{v.orbitHandle()}, func(pointers []unsafe.Pointer) (SolidEarthTideOptions, error) {
		var out C.SidereonSolidEarthTideOptions
		err := statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_solid_earth_tide_options_for_geopotential((*C.SidereonSphericalHarmonicGravity)(pointers[0]), &out)
		})
		return solidEarthTideOptionsFromC(out), err
	})
}

func SolidEarthTideGravityNewWithOptions(options *SolidEarthTideOptions) (*ForceModel, error) {
	var out *C.SidereonForceModel
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_solid_earth_tide_gravity_new_with_options(solidEarthTideOptionsC(options), &out)
	})
	return newOrbitForceModel(out, err)
}

func SolidEarthPoleTideGravityNewWithConstants(muEarthKm3S2, referenceRadiusKm float64) (*ForceModel, error) {
	var out *C.SidereonForceModel
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_solid_earth_pole_tide_gravity_new_with_constants(C.double(muEarthKm3S2), C.double(referenceRadiusKm), &out)
	})
	return newOrbitForceModel(out, err)
}

func SolidEarthPoleTideCoefficientCorrection(scales TimeScales, xpArcsec, ypArcsec float64) (SphericalHarmonicCoefficient, error) {
	input := cTimeScales(scales)
	var out C.SidereonSphericalHarmonicCoefficient
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_solid_earth_pole_tide_coefficient_correction(&input, C.double(xpArcsec), C.double(ypArcsec), &out)
	})
	return orbitSphericalHarmonicCoefficientFromC(out), err
}

func tideCorrectionsFromC(rows [SolidEarthTideCoefficientCount]C.SidereonSphericalHarmonicCoefficient) (out [SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient) {
	for i, row := range rows {
		out[i] = orbitSphericalHarmonicCoefficientFromC(row)
	}
	return out
}

func SolidEarthTideCoefficientCorrections(options *SolidEarthTideOptions, epochTDBSeconds float64, context *PropagationContext) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
	input := solidEarthTideOptionsC(options)
	return withOrbitContext(nil, context, func(_ []unsafe.Pointer, contextC *C.SidereonPropagationContext) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
		var rows [SolidEarthTideCoefficientCount]C.SidereonSphericalHarmonicCoefficient
		err := statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_solid_earth_tide_coefficient_corrections_at_epoch(input, C.double(epochTDBSeconds), contextC, &rows[0])
		})
		return tideCorrectionsFromC(rows), err
	})
}

func SolidEarthTideCoefficientCorrectionsForBodies(options *SolidEarthTideOptions, sunITRFKm, moonITRFKm [3]float64) ([SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient, error) {
	input, sun, moon := solidEarthTideOptionsC(options), vector3C(sunITRFKm), vector3C(moonITRFKm)
	var rows [SolidEarthTideCoefficientCount]C.SidereonSphericalHarmonicCoefficient
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_solid_earth_tide_coefficient_corrections_for_bodies(input, &sun[0], &moon[0], &rows[0])
	})
	runtime.KeepAlive(options)
	return tideCorrectionsFromC(rows), err
}
