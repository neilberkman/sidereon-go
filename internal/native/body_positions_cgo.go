//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"time"
)

const (
	SunRisingValue  uint32 = C.SIDEREON_SUN_RISE_SET_KIND_RISING
	SunSettingValue uint32 = C.SIDEREON_SUN_RISE_SET_KIND_SETTING
)

// atStation calls a function of a station and a UTC instant with a rule for UT1.
func atStation(station AlmanacStation, epoch time.Time, call func(*C.SidereonGeodeticStation, C.int64_t, *C.uint32_t) C.enum_SidereonStatus) (uint32, error) {
	unix, err := UnixMicroseconds(epoch)
	if err != nil {
		return 0, err
	}
	place := cAlmanacStation(station)
	var degraded C.uint32_t
	err = statusCall(func() C.enum_SidereonStatus { return call(&place, C.int64_t(unix), &degraded) })
	return uint32(degraded), err
}

func bodyAzElFromC(value C.SidereonBodyAzEl) BodyAzEl {
	return BodyAzEl{AzimuthDeg: float64(value.azimuth_deg), ElevationDeg: float64(value.elevation_deg), RangeKm: float64(value.range_km)}
}

func SunAzElWithValidity(station AlmanacStation, epoch time.Time, permissiveUT1 bool) (BodyAzEl, uint32, error) {
	var out C.SidereonBodyAzEl
	degraded, err := atStation(station, epoch, func(place *C.SidereonGeodeticStation, unix C.int64_t, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_sun_az_el_with_validity(place, unix, C.bool(permissiveUT1), &out, degraded)
	})
	return bodyAzElFromC(out), degraded, err
}

func MoonAzElWithValidity(station AlmanacStation, epoch time.Time, permissiveUT1 bool) (BodyAzEl, uint32, error) {
	var out C.SidereonBodyAzEl
	degraded, err := atStation(station, epoch, func(place *C.SidereonGeodeticStation, unix C.int64_t, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_moon_az_el_with_validity(place, unix, C.bool(permissiveUT1), &out, degraded)
	})
	return bodyAzElFromC(out), degraded, err
}

func MoonIlluminationWithValidity(station AlmanacStation, epoch time.Time, permissiveUT1 bool) (MoonIlluminationValue, uint32, error) {
	var out C.SidereonMoonIllumination
	degraded, err := atStation(station, epoch, func(place *C.SidereonGeodeticStation, unix C.int64_t, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_moon_illumination_with_validity(place, unix, C.bool(permissiveUT1), &out, degraded)
	})
	return MoonIlluminationValue{IlluminatedFraction: float64(out.illuminated_fraction), PhaseAngleDeg: float64(out.phase_angle_deg)}, degraded, err
}

func SunElevationOptionsDefaults() (SunElevationOptions, error) {
	var out C.SidereonSunElevationOptions
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_sun_elevation_options_init(&out) })
	return SunElevationOptions{
		ElevationThresholdDeg: float64(out.elevation_threshold_deg), StepSeconds: float64(out.step_seconds), TimeToleranceSeconds: float64(out.time_tolerance_seconds),
	}, err
}

// searchedEvents runs a search over a window. Each call of C is a whole search, so the
// first one has room for the events of an ordinary window.
func searchedEvents[T any](label string, start, end time.Time, call func(start, end C.int64_t, out *T, n C.size_t, w, r *C.size_t, degraded *C.uint32_t) C.enum_SidereonStatus) ([]T, uint32, error) {
	first, err := UnixMicroseconds(start)
	if err != nil {
		return nil, 0, err
	}
	last, err := UnixMicroseconds(end)
	if err != nil {
		return nil, 0, err
	}
	var degraded C.uint32_t
	var rows []T
	err = withCThreadError(func() error {
		var err error
		rows, err = searchedRowsLocked(label, func(out *T, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return call(C.int64_t(first), C.int64_t(last), out, n, w, r, &degraded)
		})
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return rows, uint32(degraded), nil
}

func FindSunElevationCrossings(station AlmanacStation, start, end time.Time, options SunElevationOptions, permissiveUT1 bool) ([]SunElevationCrossing, uint32, error) {
	place := cAlmanacStation(station)
	search := C.SidereonSunElevationOptions{
		elevation_threshold_deg: C.double(options.ElevationThresholdDeg), step_seconds: C.double(options.StepSeconds), time_tolerance_seconds: C.double(options.TimeToleranceSeconds),
	}
	rows, degraded, err := searchedEvents("Sun elevation crossings", start, end, func(start, end C.int64_t, out *C.SidereonSunElevationCrossing, n C.size_t, w, r *C.size_t, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_find_sun_elevation_crossings(&place, start, end, &search, C.bool(permissiveUT1), out, n, w, r, degraded)
	})
	return orbitMap(rows, func(row C.SidereonSunElevationCrossing) SunElevationCrossing {
		return SunElevationCrossing{Time: unixTime(row.time_unix_us), Kind: uint32(row.kind), ElevationDeg: float64(row.elevation_deg)}
	}), degraded, err
}

func FindMoonElevationCrossingsWithValidity(station AlmanacStation, start, end time.Time, options MoonElevationOptions, permissiveUT1 bool) ([]MoonElevationCrossing, uint32, error) {
	place, search := cAlmanacStation(station), cMoonOptions(options)
	rows, degraded, err := searchedEvents("Moon elevation crossings", start, end, func(start, end C.int64_t, out *C.SidereonMoonElevationCrossing, n C.size_t, w, r *C.size_t, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_find_moon_elevation_crossings_with_validity(&place, start, end, &search, C.bool(permissiveUT1), out, n, w, r, degraded)
	})
	return orbitMap(rows, func(row C.SidereonMoonElevationCrossing) MoonElevationCrossing {
		return MoonElevationCrossing{Time: unixTime(row.time_unix_us), Kind: uint32(row.kind), ElevationDeg: float64(row.elevation_deg)}
	}), degraded, err
}

func FindMoonTransitsWithValidity(station AlmanacStation, start, end time.Time, stepSeconds, toleranceSeconds float64, permissiveUT1 bool) ([]MoonTransit, uint32, error) {
	place := cAlmanacStation(station)
	rows, degraded, err := searchedEvents("Moon transits", start, end, func(start, end C.int64_t, out *C.SidereonMoonTransit, n C.size_t, w, r *C.size_t, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_find_moon_transits_with_validity(&place, start, end, C.double(stepSeconds), C.double(toleranceSeconds), C.bool(permissiveUT1), out, n, w, r, degraded)
	})
	return orbitMap(rows, func(row C.SidereonMoonTransit) MoonTransit {
		return MoonTransit{Time: unixTime(row.time_unix_us), Kind: uint32(row.kind), ElevationDeg: float64(row.elevation_deg)}
	}), degraded, err
}

func AlmanacMeridianTransitsWithValidity(spk *SPK, station AlmanacStation, body, planet uint32, start, end time.Time, stepSeconds, toleranceSeconds float64, permissiveUT1 bool) (transits []MeridianTransit, degraded uint32, err error) {
	place := cAlmanacStation(station)
	err = withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		rows, reason, err := searchedEvents("meridian transits", start, end, func(start, end C.int64_t, out *C.SidereonMeridianTransit, n C.size_t, w, r *C.size_t, degraded *C.uint32_t) C.enum_SidereonStatus {
			return C.sidereon_almanac_meridian_transits_with_validity(source, C.uint32_t(body), C.uint32_t(planet), &place, start, end, C.double(stepSeconds), C.double(toleranceSeconds), C.bool(permissiveUT1), out, n, w, r, degraded)
		})
		transits, degraded = orbitMap(rows, func(row C.SidereonMeridianTransit) MeridianTransit {
			return MeridianTransit{Time: unixTime(row.time_unix_us), Kind: uint32(row.kind), AltitudeDeg: float64(row.altitude_deg)}
		}), reason
		return err
	})
	return transits, degraded, err
}

// observation has the arguments that every observation of a body takes.
type observation struct {
	station            C.SidereonGeodeticStation
	position, velocity *[3]C.double
	options            *C.SidereonObserveOptions
}

func newObservation(station AlmanacStation, positionKm, velocityKmPerS *[3]float64, options *ObserveOptions) observation {
	out := observation{station: cAlmanacStation(station)}
	if positionKm != nil {
		value := vector3C(*positionKm)
		out.position = &value
	}
	if velocityKmPerS != nil {
		value := vector3C(*velocityKmPerS)
		out.velocity = &value
	}
	if options != nil {
		value := cObserveOptions(*options)
		out.options = &value
	}
	return out
}

func vectorPointer(value *[3]C.double) *C.double {
	if value == nil {
		return nil
	}
	return &value[0]
}

func ObserveWithValidity(station AlmanacStation, epoch time.Time, target uint32, spk *SPK, naifID int32, positionKm, velocityKmPerS *[3]float64, options *ObserveOptions, permissiveUT1 bool) (value BodyObservation, degraded uint32, err error) {
	input := newObservation(station, positionKm, velocityKmPerS, options)
	var out C.SidereonBodyObservation
	err = withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		var err error
		degraded, err = atStation(station, epoch, func(place *C.SidereonGeodeticStation, unix C.int64_t, degraded *C.uint32_t) C.enum_SidereonStatus {
			return C.sidereon_observe_with_validity(place, unix, C.uint32_t(target), source, C.int32_t(naifID), vectorPointer(input.position), vectorPointer(input.velocity), input.options, C.bool(permissiveUT1), &out, degraded)
		})
		return err
	})
	return bodyObservationFromC(out), degraded, err
}

func ObserveAtTimeScales(station AlmanacStation, scales TimeScales, target uint32, spk *SPK, naifID int32, positionKm, velocityKmPerS *[3]float64, options *ObserveOptions) (BodyObservation, error) {
	input, ts := newObservation(station, positionKm, velocityKmPerS, options), cTimeScales(scales)
	var out C.SidereonBodyObservation
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_observe_with_time_scales(&input.station, &ts, C.uint32_t(target), source, C.int32_t(naifID), vectorPointer(input.position), vectorPointer(input.velocity), input.options, &out)
		})
	})
	return bodyObservationFromC(out), err
}

func ObserveSPKBodyWithValidity(station AlmanacStation, epoch time.Time, spk *SPK, naifID int32, permissiveUT1 bool) (value BodyObservation, degraded uint32, err error) {
	if spk == nil {
		return value, 0, ErrClosed
	}
	var out C.SidereonBodyObservation
	err = withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		var err error
		degraded, err = atStation(station, epoch, func(place *C.SidereonGeodeticStation, unix C.int64_t, degraded *C.uint32_t) C.enum_SidereonStatus {
			return C.sidereon_observe_spk_body_with_validity(place, unix, source, C.int32_t(naifID), C.bool(permissiveUT1), &out, degraded)
		})
		return err
	})
	return bodyObservationFromC(out), degraded, err
}

func SunMoonECEFWithPolarMotion(scales TimeScales, xpRad, ypRad float64) ([3]float64, [3]float64, error) {
	ts := cTimeScales(scales)
	var sun, moon [3]C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sun_moon_ecef_with_polar_motion(&ts, C.double(xpRad), C.double(ypRad), &sun[0], &moon[0])
	})
	return vector3FromC(sun), vector3FromC(moon), err
}

func AlmanacMoonPhaseDeg(spk *SPK, epoch time.Time) (float64, error) {
	unix, err := UnixMicroseconds(epoch)
	if err != nil {
		return 0, err
	}
	var out C.double
	err = withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_almanac_moon_phase_deg(source, C.int64_t(unix), &out) })
	})
	return float64(out), err
}

func ApparentGeocentric(spk *SPK, naifID int32, scales TimeScales) ([3]float64, error) {
	ts := cTimeScales(scales)
	var out [3]C.double
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_apparent_geocentric(source, C.int32_t(naifID), &ts, &out[0])
		})
	})
	return vector3FromC(out), err
}

func ApparentTopocentric(spk *SPK, naifID int32, station AlmanacStation, scales TimeScales) (TopocentricApparent, error) {
	place, ts := cAlmanacStation(station), cTimeScales(scales)
	var out C.SidereonTopocentricApparent
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_topocentric_apparent(source, C.int32_t(naifID), &place, &ts, &out)
		})
	})
	return TopocentricApparent{
		RightAscensionDeg: float64(out.right_ascension_deg), DeclinationDeg: float64(out.declination_deg), DistanceKm: float64(out.distance_km),
		HourAngleDeg: float64(out.hour_angle_deg), AltitudeDeg: float64(out.altitude_deg),
	}, err
}

func AlmanacGeocentricEcliptic(positionM [3]float64, scales TimeScales) (longitudeDeg, latitudeDeg float64, err error) {
	position, ts := vector3C(positionM), cTimeScales(scales)
	var longitude, latitude C.double
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_almanac_geocentric_ecliptic(&position[0], &ts, &longitude, &latitude)
	})
	return float64(longitude), float64(latitude), err
}

func FrameGCRSToTEME(positionKm, velocityKmPerS [3]float64, scales TimeScales, skyfieldCompatible bool) ([3]float64, [3]float64, error) {
	ts := cTimeScales(scales)
	return rotatedState(positionKm, velocityKmPerS, func(position, velocity, outPosition, outVelocity *C.double) C.enum_SidereonStatus {
		return C.sidereon_frame_gcrs_to_teme(position, velocity, &ts, C.bool(skyfieldCompatible), outPosition, outVelocity)
	})
}

func matrixCall(call func(*C.double) C.enum_SidereonStatus) (matrix [3][3]float64, err error) {
	var out [9]C.double
	err = statusCall(func() C.enum_SidereonStatus { return call(&out[0]) })
	for i, value := range out {
		matrix[i/3][i%3] = float64(value)
	}
	return matrix, err
}

func GCRSToTrueOfDateMatrix(scales TimeScales) ([3][3]float64, error) {
	ts := cTimeScales(scales)
	return matrixCall(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_frame_gcrs_to_true_of_date_matrix(&ts, out)
	})
}

func FrameCatalogParametersAt(from, to TerrestrialFrame, epochYear float64) (HelmertParameters, error) {
	var out C.SidereonHelmertParameters
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_frame_catalog_parameters_at(C.uint32_t(from), C.uint32_t(to), C.double(epochYear), &out)
	})
	return HelmertParameters{TranslationMm: vector3FromC(out.translation_mm), ScalePPB: float64(out.scale_ppb), RotationMAS: vector3FromC(out.rotation_mas)}, err
}
