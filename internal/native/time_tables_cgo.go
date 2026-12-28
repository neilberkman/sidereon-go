//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>

extern int32_t sidereonGoTimeScales(void *, SidereonTimeScales *);

static inline SidereonTimeScalesFunction go_time_scales(void) {
	return (SidereonTimeScalesFunction)sidereonGoTimeScales;
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// TimeTables owns a leap second table and a UT1 table.
type TimeTables struct {
	handle *positioningHandle
}

func releaseTimeTables(pointer unsafe.Pointer) {
	C.sidereon_time_tables_free((*C.SidereonTimeTables)(pointer))
}

func (tables *TimeTables) Close() error {
	if tables == nil {
		return nil
	}
	return tables.handle.close()
}

func (tables *TimeTables) with(call func(*C.SidereonTimeTables) error) error {
	if tables == nil {
		return ErrClosed
	}
	err := tables.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonTimeTables)(pointer)) })
	runtime.KeepAlive(tables)
	return err
}

// withOptionalTables gives nil for the built-in tables.
func withOptionalTables(tables *TimeTables, call func(*C.SidereonTimeTables) error) error {
	if tables == nil {
		return call(nil)
	}
	return tables.with(call)
}

func NewTimeTables(leapSeconds []LeapSecondEntry, ut1 []UT1Entry) (*TimeTables, error) {
	leap := orbitMap(leapSeconds, func(entry LeapSecondEntry) C.SidereonLeapSecondEntry {
		return C.SidereonLeapSecondEntry{mjd_utc: C.int32_t(entry.MJDUTC), tai_minus_utc_s: C.double(entry.TAIMinusUTCS)}
	})
	days := orbitMap(ut1, func(entry UT1Entry) C.SidereonUt1Entry {
		return C.SidereonUt1Entry{mjd_utc: C.int32_t(entry.MJDUTC), ut1_minus_utc_s: C.double(entry.UT1MinusUTCS)}
	})
	handle, err := ownedHandle("time tables", releaseTimeTables, func(out **C.SidereonTimeTables) C.enum_SidereonStatus {
		return C.sidereon_time_tables_new(firstRow(leap), C.size_t(len(leap)), firstRow(days), C.size_t(len(days)), out)
	})
	if err != nil {
		return nil, err
	}
	return &TimeTables{handle: handle}, nil
}

func (f *EOPFile) TimeTables(leapFile *EOPFile, options *EOPConversionOptions) (*TimeTables, error) {
	var tables *TimeTables
	err := withEOPFiles(f, leapFile, func(file, leap *C.SidereonEopFile) error {
		pointer, _ := cEOPConversionOptions(options)
		handle, err := ownedHandle("time tables", releaseTimeTables, func(out **C.SidereonTimeTables) C.enum_SidereonStatus {
			return C.sidereon_time_tables_from_eop(file, leap, pointer, out)
		})
		tables = &TimeTables{handle: handle}
		return err
	})
	if err != nil {
		return nil, err
	}
	return tables, nil
}

func (tables *TimeTables) LeapSecondInfo() (value NativeLeapSecondTableInfo, err error) {
	var out C.SidereonLeapSecondTableInfo
	err = tables.with(func(pointer *C.SidereonTimeTables) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_time_tables_leap_second_info(pointer, &out) })
	})
	if err != nil {
		return value, err
	}
	return leapSecondTableInfoFromC(out)
}

func (tables *TimeTables) UT1Coverage() (value NativeUT1CoverageInfo, err error) {
	var out C.SidereonUt1CoverageInfo
	err = tables.with(func(pointer *C.SidereonTimeTables) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_time_tables_ut1_coverage(pointer, &out) })
	})
	if err != nil {
		return value, err
	}
	return ut1CoverageInfoFromC(out)
}

func (tables *TimeTables) LeapSeconds() (entries []LeapSecondEntry, err error) {
	err = tables.with(func(pointer *C.SidereonTimeTables) error {
		rows, err := orbitReadRows("leap seconds", func(out *C.SidereonLeapSecondEntry, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_time_tables_leap_seconds(pointer, out, n, w, r)
		})
		entries = orbitMap(rows, func(row C.SidereonLeapSecondEntry) LeapSecondEntry {
			return LeapSecondEntry{MJDUTC: int32(row.mjd_utc), TAIMinusUTCS: float64(row.tai_minus_utc_s)}
		})
		return err
	})
	return entries, err
}

func ut1EntryFromC(row C.SidereonUt1Entry) UT1Entry {
	return UT1Entry{MJDUTC: int32(row.mjd_utc), UT1MinusUTCS: float64(row.ut1_minus_utc_s)}
}

func (tables *TimeTables) UT1Entries() (entries []UT1Entry, err error) {
	err = tables.with(func(pointer *C.SidereonTimeTables) error {
		rows, err := orbitReadRows("UT1 entries", func(out *C.SidereonUt1Entry, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_time_tables_ut1_entries(pointer, out, n, w, r)
		})
		entries = orbitMap(rows, ut1EntryFromC)
		return err
	})
	return entries, err
}

func timeScalesWithTables(tables *TimeTables, call func(*C.SidereonTimeTables, *C.SidereonTimeScales, *C.uint32_t) C.enum_SidereonStatus) (TimeScales, uint32, error) {
	var out C.SidereonTimeScales
	var degraded C.uint32_t
	err := withOptionalTables(tables, func(pointer *C.SidereonTimeTables) error {
		return statusCall(func() C.enum_SidereonStatus { return call(pointer, &out, &degraded) })
	})
	if err != nil {
		return TimeScales{}, 0, err
	}
	return cTimeScalesToGo(out), uint32(degraded), nil
}

func TimeScalesFromScaleWithTables(scale uint32, civil CivilDateTime, tables *TimeTables, permissiveUT1 bool) (TimeScales, uint32, error) {
	value, err := checkedClockCivil(civil)
	if err != nil {
		return TimeScales{}, 0, err
	}
	return timeScalesWithTables(tables, func(pointer *C.SidereonTimeTables, out *C.SidereonTimeScales, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_timescales_from_scale_with_tables(C.uint32_t(scale), value, pointer, C.bool(permissiveUT1), out, degraded)
	})
}

func TimeScalesFromInstantWithTables(instant NativeClockEpoch, tables *TimeTables, permissiveUT1 bool) (TimeScales, uint32, error) {
	value := clockEpochToC(instant)
	return timeScalesWithTables(tables, func(pointer *C.SidereonTimeTables, out *C.SidereonTimeScales, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_timescales_from_instant_with_tables(&value, pointer, C.bool(permissiveUT1), out, degraded)
	})
}

func TimeScalesFromUTCUnixTimeWithTables(seconds int64, nanoseconds uint32, tables *TimeTables, permissiveUT1 bool) (TimeScales, uint32, error) {
	return timeScalesWithTables(tables, func(pointer *C.SidereonTimeTables, out *C.SidereonTimeScales, degraded *C.uint32_t) C.enum_SidereonStatus {
		return C.sidereon_timescales_from_utc_unix_time_with_tables(C.int64_t(seconds), C.uint32_t(nanoseconds), pointer, C.bool(permissiveUT1), out, degraded)
	})
}

func TimeScalesCoordinateTimes(scales TimeScales) (CoordinateTimes, error) {
	input := cTimeScales(scales)
	var out C.SidereonCoordinateTimes
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_timescales_coordinate_times(&input, &out) })
	return CoordinateTimes{
		JDTCG: float64(out.jd_tcg), TCGFraction: float64(out.tcg_fraction), JDTCB: float64(out.jd_tcb), TCBFraction: float64(out.tcb_fraction),
	}, err
}

func convertedJulianDate(call func(*C.double) C.enum_SidereonStatus) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus { return call(&out) })
	return float64(out), err
}

func TCGFromTTJulianDate(jd float64) (float64, error) {
	return convertedJulianDate(func(out *C.double) C.enum_SidereonStatus { return C.sidereon_time_tt_to_tcg_jd(C.double(jd), out) })
}

func TTFromTCGJulianDate(jd float64) (float64, error) {
	return convertedJulianDate(func(out *C.double) C.enum_SidereonStatus { return C.sidereon_time_tcg_to_tt_jd(C.double(jd), out) })
}

func TCBFromTDBJulianDate(jd float64) (float64, error) {
	return convertedJulianDate(func(out *C.double) C.enum_SidereonStatus { return C.sidereon_time_tdb_to_tcb_jd(C.double(jd), out) })
}

func TDBFromTCBJulianDate(jd float64) (float64, error) {
	return convertedJulianDate(func(out *C.double) C.enum_SidereonStatus { return C.sidereon_time_tcb_to_tdb_jd(C.double(jd), out) })
}

//export sidereonGoTimeScales
func sidereonGoTimeScales(data unsafe.Pointer, scales *C.SidereonTimeScales) C.int32_t {
	call, value := callerFunctionOf(data), cTimeScalesToGo(*scales)
	return call.run(func() error { return call.function.(func(TimeScales) error)(value) })
}

func WithUT1Validity(scales TimeScales, permissiveUT1 bool, compute func(TimeScales) error) (uint32, error) {
	input := cTimeScales(scales)
	var degraded C.uint32_t
	err := withCallerFunction(compute, func(data unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_with_ut1_validity(&input, C.bool(permissiveUT1), C.go_time_scales(), data, &degraded)
		})
	})
	return uint32(degraded), err
}

func LabelStatesTime(labelJ2000S, timeJ2000S float64, hasScale bool, scale uint32) (bool, error) {
	var out C.bool
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_label_states_time(C.double(labelJ2000S), C.double(timeJ2000S), C.bool(hasScale), C.uint32_t(scale), &out)
	})
	return bool(out), err
}
