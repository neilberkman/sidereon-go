//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

const (
	LeapSecondsValidValue       uint32 = C.SIDEREON_LEAP_SECOND_EXPIRATION_VALID
	LeapSecondsExpiredValue     uint32 = C.SIDEREON_LEAP_SECOND_EXPIRATION_EXPIRED
	LeapSecondsUnspecifiedValue uint32 = C.SIDEREON_LEAP_SECOND_EXPIRATION_UNSPECIFIED
)

func (f *EOPFile) LeapSecondExpiration(mjdUTC int32) (value LeapSecondExpiration, err error) {
	var state C.enum_SidereonLeapSecondExpiration
	var expires, days C.int32_t
	err = withEOPFiles(f, nil, func(file, _ *C.SidereonEopFile) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_eop_leap_second_expiration(file, C.int32_t(mjdUTC), &state, &expires, &days)
		})
	})
	if err != nil {
		return value, err
	}
	return LeapSecondExpiration{State: uint32(state), ExpiresMJD: int32(expires), DaysExpired: int32(days)}, nil
}

func polarMotionSampleFromC(value C.SidereonPolarMotionSample) PolarMotionSample {
	return PolarMotionSample{EpochTDBSeconds: float64(value.epoch_tdb_seconds), XpRad: float64(value.xp_rad), YpRad: float64(value.yp_rad)}
}

func (f *EOPFile) UT1Entries(options *EOPConversionOptions) (entries []UT1Entry, err error) {
	err = withEOPFiles(f, nil, func(file, _ *C.SidereonEopFile) error {
		pointer, _ := cEOPConversionOptions(options)
		rows, err := orbitReadRows("UT1 entries", func(out *C.SidereonUt1Entry, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_eop_ut1_entries(file, pointer, out, n, w, r)
		})
		entries = orbitMap(rows, ut1EntryFromC)
		return err
	})
	return entries, err
}

func (f *EOPFile) PolarMotionSamples(leapFile *EOPFile, options *EOPConversionOptions) (samples []PolarMotionSample, err error) {
	err = withEOPFiles(f, leapFile, func(file, leap *C.SidereonEopFile) error {
		pointer, _ := cEOPConversionOptions(options)
		rows, err := orbitReadRows("polar motion samples", func(out *C.SidereonPolarMotionSample, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_eop_polar_motion_samples(file, leap, pointer, out, n, w, r)
		})
		samples = orbitMap(rows, polarMotionSampleFromC)
		return err
	})
	return samples, err
}

func (f *EOPFile) IERS2010Samples(options *EOPConversionOptions) (samples []IERS2010EopSample, err error) {
	err = withEOPFiles(f, nil, func(file, _ *C.SidereonEopFile) error {
		pointer, _ := cEOPConversionOptions(options)
		rows, err := orbitReadRows("Earth orientation samples", func(out *C.SidereonIers2010EopSample, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_eop_iers2010_samples(file, pointer, out, n, w, r)
		})
		samples = orbitMap(rows, iers2010EopSampleFromC)
		return err
	})
	return samples, err
}

func iers2010EopSampleFromC(value C.SidereonIers2010EopSample) IERS2010EopSample {
	return IERS2010EopSample{
		MJDUTC: int32(value.mjd_utc), XpArcsec: float64(value.xp_arcsec), YpArcsec: float64(value.yp_arcsec),
		Ut1MinusUTCS: float64(value.ut1_minus_utc_s), LodS: float64(value.lod_s),
		DxArcsec: float64(value.dx_arcsec), DyArcsec: float64(value.dy_arcsec),
		HasPoleRates:  bool(value.has_pole_rates),
		PoleRatesRadS: [2]float64{float64(value.pole_rates_rad_s[0]), float64(value.pole_rates_rad_s[1])},
	}
}

func NewEOPPolarMotionProvider(samples []PolarMotionSample, tables *TimeTables, permissiveUT1 bool) (*EOPPolarMotionProvider, error) {
	rows := orbitMap(samples, func(sample PolarMotionSample) C.SidereonPolarMotionSample {
		return C.SidereonPolarMotionSample{epoch_tdb_seconds: C.double(sample.EpochTDBSeconds), xp_rad: C.double(sample.XpRad), yp_rad: C.double(sample.YpRad)}
	})
	var provider *EOPPolarMotionProvider
	err := withOptionalTables(tables, func(pointer *C.SidereonTimeTables) error {
		handle, err := ownedHandle("polar motion provider", func(value unsafe.Pointer) {
			C.sidereon_eop_polar_motion_provider_free((*C.SidereonEopPolarMotionProvider)(value))
		}, func(out **C.SidereonEopPolarMotionProvider) C.enum_SidereonStatus {
			return C.sidereon_eop_polar_motion_provider_new(firstRow(rows), C.size_t(len(rows)), pointer, C.bool(permissiveUT1), out)
		})
		provider = &EOPPolarMotionProvider{handle: handle}
		return err
	})
	if err != nil {
		return nil, err
	}
	return provider, nil
}

func (p *EOPPolarMotionProvider) PolarMotionAtTDBSeconds(epochTDBSeconds float64) (PolarMotionSample, error) {
	if p == nil {
		return PolarMotionSample{}, ErrClosed
	}
	var out C.SidereonPolarMotionSample
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_eop_polar_motion_provider_polar_motion_at_tdb_seconds((*C.SidereonEopPolarMotionProvider)(pointer), C.double(epochTDBSeconds), &out)
		})
	})
	runtime.KeepAlive(p)
	return polarMotionSampleFromC(out), err
}

func NewIERS2010EarthOrientationProviderWithTables(samples []IERS2010EopSample, tables *TimeTables) (*IERS2010EarthOrientationProvider, error) {
	rows := orbitMap(samples, orbitIERS2010EopSampleToC)
	var value *C.SidereonIers2010EarthOrientationProvider
	err := withOptionalTables(tables, func(pointer *C.SidereonTimeTables) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_iers2010_earth_orientation_provider_new_with_tables(firstRow(rows), C.size_t(len(rows)), pointer, &value)
		})
	})
	return newOrbitIERS2010EarthOrientationProvider(value, err)
}

func EarthOrientationFromTimeScales(scales TimeScales, xpArcsec, ypArcsec float64, permissiveUT1 bool) (EarthOrientation, uint32, error) {
	input := cTimeScales(scales)
	var out C.SidereonEarthOrientation
	var degraded C.uint32_t
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_earth_orientation_from_time_scales(&input, C.double(xpArcsec), C.double(ypArcsec), C.bool(permissiveUT1), &out, &degraded)
	})
	if err != nil {
		return EarthOrientation{}, 0, err
	}
	return orbitEarthOrientationFromC(out), uint32(degraded), nil
}

// rotatedState calls a rotation of a position and a velocity.
func rotatedState(positionKm, velocityKmPerS [3]float64, call func(position, velocity, outPosition, outVelocity *C.double) C.enum_SidereonStatus) ([3]float64, [3]float64, error) {
	position, velocity := vector3C(positionKm), vector3C(velocityKmPerS)
	var outPosition, outVelocity [3]C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return call(&position[0], &velocity[0], &outPosition[0], &outVelocity[0])
	})
	return vector3FromC(outPosition), vector3FromC(outVelocity), err
}

func ITRFToGCRFStateKm(positionKm, velocityKmPerS [3]float64, scales TimeScales, xpArcsec, ypArcsec float64) ([3]float64, [3]float64, error) {
	input := cTimeScales(scales)
	return rotatedState(positionKm, velocityKmPerS, func(position, velocity, outPosition, outVelocity *C.double) C.enum_SidereonStatus {
		return C.sidereon_earth_orientation_itrf_to_gcrf_state_km(&input, C.double(xpArcsec), C.double(ypArcsec), position, velocity, outPosition, outVelocity)
	})
}

func GCRFToITRFStateKm(positionKm, velocityKmPerS [3]float64, scales TimeScales, xpArcsec, ypArcsec float64) ([3]float64, [3]float64, error) {
	input := cTimeScales(scales)
	return rotatedState(positionKm, velocityKmPerS, func(position, velocity, outPosition, outVelocity *C.double) C.enum_SidereonStatus {
		return C.sidereon_earth_orientation_gcrf_to_itrf_state_km(&input, C.double(xpArcsec), C.double(ypArcsec), position, velocity, outPosition, outVelocity)
	})
}

func IERS2010StateKmAtTDBSeconds(provider *IERS2010EarthOrientationProvider, toITRF bool, positionKm, velocityKmPerS [3]float64, epochTDBSeconds float64) (outPosition, outVelocity [3]float64, err error) {
	err = provider.orbitHandle().with(func(pointer unsafe.Pointer) error {
		source := (*C.SidereonIers2010EarthOrientationProvider)(pointer)
		var callErr error
		outPosition, outVelocity, callErr = rotatedState(positionKm, velocityKmPerS, func(position, velocity, outPosition, outVelocity *C.double) C.enum_SidereonStatus {
			if toITRF {
				return C.sidereon_iers2010_earth_orientation_provider_gcrf_to_itrf_state_km_at_tdb_seconds(source, C.double(epochTDBSeconds), position, velocity, outPosition, outVelocity)
			}
			return C.sidereon_iers2010_earth_orientation_provider_itrf_to_gcrf_state_km_at_tdb_seconds(source, C.double(epochTDBSeconds), position, velocity, outPosition, outVelocity)
		})
		return callErr
	})
	runtime.KeepAlive(provider)
	return outPosition, outVelocity, err
}

func (e *IGSERP) with(call func(*C.SidereonIgsErp) error) error {
	if e == nil {
		return ErrClosed
	}
	err := e.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonIgsErp)(pointer)) })
	runtime.KeepAlive(e)
	return err
}

func (e *IGSERP) Evaluate(instant NativeClockEpoch, options *IGSERPEvalOptions) (IGSERPValue, error) {
	value, pointer := clockEpochToC(instant), igsERPEvalOptionsC(options)
	var out C.SidereonIgsErpValue
	err := e.with(func(erp *C.SidereonIgsErp) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_igs_erp_evaluate(erp, &value, pointer, &out) })
	})
	return igsERPValueFromC(out), err
}

func (e *IGSERP) HasZonalTidesRemoved() (bool, error) {
	var out C.bool
	err := e.with(func(erp *C.SidereonIgsErp) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_igs_erp_has_zonal_tides_removed(erp, &out) })
	})
	return bool(out), err
}

func (e *IGSERP) RestoreZonalTides() (*IGSERP, error) {
	var restored *IGSERP
	err := e.with(func(erp *C.SidereonIgsErp) error {
		handle, err := ownedHandle("IGS ERP", func(value unsafe.Pointer) {
			C.sidereon_igs_erp_free((*C.SidereonIgsErp)(value))
		}, func(out **C.SidereonIgsErp) C.enum_SidereonStatus {
			return C.sidereon_igs_erp_restore_zonal_tides(erp, out)
		})
		restored = &IGSERP{handle: handle}
		return err
	})
	if err != nil {
		return nil, err
	}
	return restored, nil
}

func (e *IGSERP) PolarMotionSamples() (samples []PolarMotionSample, err error) {
	err = e.with(func(erp *C.SidereonIgsErp) error {
		rows, err := orbitReadRows("polar motion samples", func(out *C.SidereonPolarMotionSample, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_igs_erp_polar_motion_samples(erp, out, n, w, r)
		})
		samples = orbitMap(rows, polarMotionSampleFromC)
		return err
	})
	return samples, err
}

func (e *IGSERP) IERS2010Samples(restoreZonalTides bool, missingCelestialPole uint32) (samples []IERS2010EopSample, err error) {
	var restore C.uint8_t
	if restoreZonalTides {
		restore = 1
	}
	err = e.with(func(erp *C.SidereonIgsErp) error {
		rows, err := orbitReadRows("Earth orientation samples", func(out *C.SidereonIers2010EopSample, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_igs_erp_iers2010_samples(erp, restore, C.uint32_t(missingCelestialPole), out, n, w, r)
		})
		samples = orbitMap(rows, iers2010EopSampleFromC)
		return err
	})
	return samples, err
}

func zonalTideCorrection(call func(*C.SidereonZonalTideCorrection) C.enum_SidereonStatus) (ZonalTideCorrection, error) {
	var out C.SidereonZonalTideCorrection
	err := statusCall(func() C.enum_SidereonStatus { return call(&out) })
	return ZonalTideCorrection{UT1S: float64(out.dut1_s), LODSPerDay: float64(out.dlod_s_d), RotationRateRadPerS: float64(out.domega_rad_s)}, err
}

func ZonalTideUT1RCorrection(centuriesTT float64) (ZonalTideCorrection, error) {
	return zonalTideCorrection(func(out *C.SidereonZonalTideCorrection) C.enum_SidereonStatus {
		return C.sidereon_zonal_tide_ut1r_correction(C.double(centuriesTT), out)
	})
}

func ZonalTideUT1SCorrection(centuriesTT float64) (ZonalTideCorrection, error) {
	return zonalTideCorrection(func(out *C.SidereonZonalTideCorrection) C.enum_SidereonStatus {
		return C.sidereon_zonal_tide_ut1s_correction(C.double(centuriesTT), out)
	})
}

func LunisolarFundamentalArguments(centuriesTT float64) (arguments [5]float64, err error) {
	var out [5]C.double
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_lunisolar_fundamental_arguments(C.double(centuriesTT), &out[0])
	})
	for i := range out {
		arguments[i] = float64(out[i])
	}
	return arguments, err
}
