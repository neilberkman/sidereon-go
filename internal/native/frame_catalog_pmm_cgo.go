//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import "unsafe"

func plateRotationPoleFromC(raw C.SidereonPlateRotationPole) PlateRotationPole {
	return PlateRotationPole{
		PlateCode:      cFixedString(&raw.plate_code[0], 5),
		ReferenceFrame: TerrestrialFrame(raw.reference_frame),
		SiteCount:      uint32(raw.site_count),
		OmegaMASPerYear: [3]float64{
			float64(raw.omega_mas_per_year[0]),
			float64(raw.omega_mas_per_year[1]),
			float64(raw.omega_mas_per_year[2]),
		},
		OmegaRadPerYear: [3]float64{
			float64(raw.omega_rad_per_year[0]),
			float64(raw.omega_rad_per_year[1]),
			float64(raw.omega_rad_per_year[2]),
		},
		OmegaSigmaMASPerYear: [3]float64{
			float64(raw.omega_sigma_mas_per_year[0]),
			float64(raw.omega_sigma_mas_per_year[1]),
			float64(raw.omega_sigma_mas_per_year[2]),
		},
		AngularRateDegPerMyr:      float64(raw.angular_rate_deg_per_myr),
		AngularRateSigmaDegPerMyr: float64(raw.angular_rate_sigma_deg_per_myr),
		ResidualWRMSENMmPerYear: [2]float64{
			float64(raw.residual_wrms_en_mm_per_year[0]),
			float64(raw.residual_wrms_en_mm_per_year[1]),
		},
		HasOriginRateBias: raw.has_origin_rate_bias != 0,
		OriginRateBiasMmPerYear: [3]float64{
			float64(raw.origin_rate_bias_mm_per_year[0]),
			float64(raw.origin_rate_bias_mm_per_year[1]),
			float64(raw.origin_rate_bias_mm_per_year[2]),
		},
		OriginRateBiasSigmaMmPerYr: [3]float64{
			float64(raw.origin_rate_bias_sigma_mm_per_year[0]),
			float64(raw.origin_rate_bias_sigma_mm_per_year[1]),
			float64(raw.origin_rate_bias_sigma_mm_per_year[2]),
		},
	}
}

func FrameCatalogPlateMotionPoles(model uint32) ([]PlateRotationPole, error) {
	var out []PlateRotationPole
	var err error
	withCThread(func() {
		var written, required C.size_t
		if err = statusErrorLocked(uint32(C.sidereon_frame_catalog_plate_motion_poles(C.uint32_t(model), nil, 0, &written, &required))); err != nil {
			return
		}
		requiredInt, convErr := sizeTToInt(required, "plate motion poles count")
		if convErr != nil {
			err = convErr
			return
		}
		if _, convErr = writtenToInt(written, 0, "plate motion poles query written count"); convErr != nil {
			err = convErr
			return
		}
		if requiredInt == 0 {
			out = []PlateRotationPole{}
			return
		}
		if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonPlateRotationPole{})); allocErr != nil {
			err = allocErr
			return
		}
		buf := make([]C.SidereonPlateRotationPole, requiredInt)
		written, required = 0, 0
		if err = statusErrorLocked(uint32(C.sidereon_frame_catalog_plate_motion_poles(C.uint32_t(model), &buf[0], C.size_t(len(buf)), &written, &required))); err != nil {
			return
		}
		count, countErr := validateTwoPassCounts("plate motion poles", len(buf), requiredInt, uint64(written), uint64(required))
		if countErr != nil {
			err = countErr
			return
		}
		out = make([]PlateRotationPole, count)
		for i := 0; i < count; i++ {
			out[i] = plateRotationPoleFromC(buf[i])
		}
	})
	return out, err
}

func FrameCatalogPlateVelocity(position TerrestrialPosition, plate string, model uint32, localENU bool) (TerrestrialVelocity, error) {
	cPos := cTerrestrialPosition(position)
	var enuFlag C.uint8_t
	if localENU {
		enuFlag = 1
	}
	var out C.SidereonTerrestrialVelocity
	err := withStringError(plate, func(cPlate *C.char) error {
		return statusErrorLocked(uint32(C.sidereon_frame_catalog_plate_velocity(&cPos, cPlate, C.uint32_t(model), enuFlag, &out)))
	})
	return terrestrialVelocityFromC(out), err
}

func FrameCatalogPlateDisplacement(position TerrestrialPosition, plate string, model uint32, fromEpochYear, toEpochYear float64) (TerrestrialPosition, error) {
	cPos := cTerrestrialPosition(position)
	var out C.SidereonTerrestrialPosition
	err := withStringError(plate, func(cPlate *C.char) error {
		return statusErrorLocked(uint32(C.sidereon_frame_catalog_plate_displacement(&cPos, cPlate, C.uint32_t(model), C.double(fromEpochYear), C.double(toEpochYear), &out)))
	})
	return terrestrialPositionFromC(out), err
}

func FrameCatalogPropagatePositionOnPlate(position TerrestrialPosition, plate string, model uint32, fromEpochYear, toEpochYear float64) (TerrestrialPosition, error) {
	cPos := cTerrestrialPosition(position)
	var out C.SidereonTerrestrialPosition
	err := withStringError(plate, func(cPlate *C.char) error {
		return statusErrorLocked(uint32(C.sidereon_frame_catalog_propagate_position_on_plate(&cPos, cPlate, C.uint32_t(model), C.double(fromEpochYear), C.double(toEpochYear), &out)))
	})
	return terrestrialPositionFromC(out), err
}

func FrameCatalogTransformBetweenEpochs(position TerrestrialPosition, from TerrestrialFrame, sourceEpochYear float64, to TerrestrialFrame, targetEpochYear float64, plate string, model uint32) (TerrestrialState, error) {
	cPos := cTerrestrialPosition(position)
	var out C.SidereonTerrestrialState
	err := withStringError(plate, func(cPlate *C.char) error {
		return statusErrorLocked(uint32(C.sidereon_frame_catalog_transform_between_epochs(&cPos, C.uint32_t(from), C.double(sourceEpochYear), C.uint32_t(to), C.double(targetEpochYear), cPlate, C.uint32_t(model), &out)))
	})
	return terrestrialStateFromC(out), err
}
