//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

func cAlmanacJulianDate(value JulianDate) C.SidereonAlmanacJulianDate {
	return C.SidereonAlmanacJulianDate{
		jd_whole: C.double(value.Whole),
		fraction: C.double(value.Fraction),
	}
}

func almanacJulianDateFromC(value C.SidereonAlmanacJulianDate) JulianDate {
	return JulianDate{
		Whole:    float64(value.jd_whole),
		Fraction: float64(value.fraction),
	}
}

func cAlmanacJDWindow(window AlmanacJDWindow) C.SidereonAlmanacJdWindowV1 {
	return C.SidereonAlmanacJdWindowV1{
		start:                  cAlmanacJulianDate(window.Start),
		end:                    cAlmanacJulianDate(window.End),
		scale:                  C.uint32_t(window.Scale),
		step_seconds:           C.double(window.StepSeconds),
		time_tolerance_seconds: C.double(window.TimeToleranceSeconds),
	}
}

func withOptionalSPK(spk *SPK, fn func(*C.SidereonSpk) error) error {
	if spk == nil {
		return fn(nil)
	}
	if spk.handle == nil {
		return ErrClosed
	}
	err := spk.handle.with(func(pointer unsafe.Pointer) error {
		return fn((*C.SidereonSpk)(pointer))
	})
	runtime.KeepAlive(spk)
	return err
}

func AlmanacSeasonsJD(spk *SPK, window AlmanacJDWindow) ([]SeasonEventJD, error) {
	cWin := cAlmanacJDWindow(window)
	var out []SeasonEventJD
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		var callErr error
		withCThread(func() {
			var written, required C.size_t
			if callErr = statusErrorLocked(uint32(C.sidereon_almanac_seasons_jd(source, &cWin, nil, 0, &written, &required))); callErr != nil {
				return
			}
			requiredInt, convErr := sizeTToInt(required, "almanac seasons JD count")
			if convErr != nil {
				callErr = convErr
				return
			}
			if _, convErr = writtenToInt(written, 0, "almanac seasons JD query written count"); convErr != nil {
				callErr = convErr
				return
			}
			if requiredInt == 0 {
				out = []SeasonEventJD{}
				return
			}
			if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonSeasonEventJd{})); allocErr != nil {
				callErr = allocErr
				return
			}
			buf := make([]C.SidereonSeasonEventJd, requiredInt)
			written, required = 0, 0
			if callErr = statusErrorLocked(uint32(C.sidereon_almanac_seasons_jd(source, &cWin, &buf[0], C.size_t(len(buf)), &written, &required))); callErr != nil {
				return
			}
			count, countErr := validateTwoPassCounts("almanac seasons JD", len(buf), requiredInt, uint64(written), uint64(required))
			if countErr != nil {
				callErr = countErr
				return
			}
			out = make([]SeasonEventJD, count)
			for i := 0; i < count; i++ {
				out[i] = SeasonEventJD{Time: almanacJulianDateFromC(buf[i].time), Kind: uint32(buf[i].kind)}
			}
		})
		return callErr
	})
	return out, err
}

func AlmanacMoonPhasesJD(spk *SPK, window AlmanacJDWindow) ([]MoonPhaseEventJD, error) {
	cWin := cAlmanacJDWindow(window)
	var out []MoonPhaseEventJD
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		var callErr error
		withCThread(func() {
			var written, required C.size_t
			if callErr = statusErrorLocked(uint32(C.sidereon_almanac_moon_phases_jd(source, &cWin, nil, 0, &written, &required))); callErr != nil {
				return
			}
			requiredInt, convErr := sizeTToInt(required, "almanac moon phases JD count")
			if convErr != nil {
				callErr = convErr
				return
			}
			if _, convErr = writtenToInt(written, 0, "almanac moon phases JD query written count"); convErr != nil {
				callErr = convErr
				return
			}
			if requiredInt == 0 {
				out = []MoonPhaseEventJD{}
				return
			}
			if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonMoonPhaseEventJd{})); allocErr != nil {
				callErr = allocErr
				return
			}
			buf := make([]C.SidereonMoonPhaseEventJd, requiredInt)
			written, required = 0, 0
			if callErr = statusErrorLocked(uint32(C.sidereon_almanac_moon_phases_jd(source, &cWin, &buf[0], C.size_t(len(buf)), &written, &required))); callErr != nil {
				return
			}
			count, countErr := validateTwoPassCounts("almanac moon phases JD", len(buf), requiredInt, uint64(written), uint64(required))
			if countErr != nil {
				callErr = countErr
				return
			}
			out = make([]MoonPhaseEventJD, count)
			for i := 0; i < count; i++ {
				out[i] = MoonPhaseEventJD{Time: almanacJulianDateFromC(buf[i].time), Kind: uint32(buf[i].kind)}
			}
		})
		return callErr
	})
	return out, err
}

func AlmanacLunarSolarEclipsesJD(spk *SPK, window AlmanacJDWindow) ([]EclipseEventJD, error) {
	cWin := cAlmanacJDWindow(window)
	var out []EclipseEventJD
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		var callErr error
		withCThread(func() {
			var written, required C.size_t
			if callErr = statusErrorLocked(uint32(C.sidereon_almanac_lunar_solar_eclipses_jd(source, &cWin, nil, 0, &written, &required))); callErr != nil {
				return
			}
			requiredInt, convErr := sizeTToInt(required, "almanac eclipses JD count")
			if convErr != nil {
				callErr = convErr
				return
			}
			if _, convErr = writtenToInt(written, 0, "almanac eclipses JD query written count"); convErr != nil {
				callErr = convErr
				return
			}
			if requiredInt == 0 {
				out = []EclipseEventJD{}
				return
			}
			if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonAlmanacEclipseEventJd{})); allocErr != nil {
				callErr = allocErr
				return
			}
			buf := make([]C.SidereonAlmanacEclipseEventJd, requiredInt)
			written, required = 0, 0
			if callErr = statusErrorLocked(uint32(C.sidereon_almanac_lunar_solar_eclipses_jd(source, &cWin, &buf[0], C.size_t(len(buf)), &written, &required))); callErr != nil {
				return
			}
			count, countErr := validateTwoPassCounts("almanac eclipses JD", len(buf), requiredInt, uint64(written), uint64(required))
			if countErr != nil {
				callErr = countErr
				return
			}
			out = make([]EclipseEventJD, count)
			for i := 0; i < count; i++ {
				out[i] = EclipseEventJD{
					TimeMaximum:     almanacJulianDateFromC(buf[i].time_maximum),
					Kind:            uint32(buf[i].kind),
					Magnitude:       float64(buf[i].magnitude),
					MoonLatitudeDeg: float64(buf[i].moon_latitude_deg),
					Gamma:           float64(buf[i].gamma),
					Uncertain:       buf[i].uncertain != 0,
				}
			}
		})
		return callErr
	})
	return out, err
}

func AlmanacMoonPhaseDegJD(spk *SPK, at JulianDate, scale uint32) (float64, error) {
	cAt := cAlmanacJulianDate(at)
	var out C.double
	err := withOptionalSPK(spk, func(source *C.SidereonSpk) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_almanac_moon_phase_deg_jd(source, cAt, C.uint32_t(scale), &out))
		})
	})
	return float64(out), err
}
