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
	"time"
	"unsafe"
)

type ExactPassList struct{ handle *positioningHandle }
type TLEBatchExactPasses struct{ handle *positioningHandle }
type ConstellationExactPasses struct{ handle *positioningHandle }

func releaseExactPassList(pointer unsafe.Pointer) {
	C.sidereon_exact_pass_list_free((*C.SidereonExactPassList)(pointer))
}

func releaseTLEBatchExactPasses(pointer unsafe.Pointer) {
	C.sidereon_tle_batch_exact_passes_free((*C.SidereonTleBatchExactPasses)(pointer))
}

func releaseConstellationExactPasses(pointer unsafe.Pointer) {
	C.sidereon_satellite_constellation_exact_passes_free((*C.SidereonSatelliteConstellationExactPasses)(pointer))
}

func cExactPassOptions(value ExactPassOptions) C.SidereonExactPassOptionsV1 {
	return C.SidereonExactPassOptionsV1{
		abi_version:        C.SIDEREON_EXACT_PASS_OPTIONS_V1_ABI,
		elevation_mask_deg: C.double(value.ElevationMaskDeg),
		step_seconds:       C.double(value.StepSeconds),
		time_tolerance_s:   C.double(value.TimeToleranceSeconds),
		permissive_ut1:     C.bool(value.PermissiveUT1),
	}
}

func cLookAngleOptions(value LookAngleOptions) C.SidereonLookAngleOptionsV1 {
	return C.SidereonLookAngleOptionsV1{
		abi_version:    C.SIDEREON_LOOK_ANGLE_OPTIONS_V1_ABI,
		permissive_ut1: C.bool(value.PermissiveUT1),
	}
}

func cTropoMappingOptions(value TropoMappingOptions) C.SidereonTropoMappingOptionsV1 {
	return C.SidereonTropoMappingOptionsV1{
		abi_version: C.SIDEREON_TROPO_MAPPING_OPTIONS_V1_ABI,
		model:       C.uint32_t(value.Model),
		vmf1_ah:     C.double(value.VMF1Ah),
		vmf1_aw:     C.double(value.VMF1Aw),
	}
}

func exactSatellitePassFromC(value C.SidereonExactSatellitePass) ExactSatellitePass {
	return ExactSatellitePass{
		AOS:             clockEpochFromC(value.aos),
		LOS:             clockEpochFromC(value.los),
		Culmination:     clockEpochFromC(value.culmination),
		MaxElevationDeg: float64(value.max_elevation_deg),
	}
}

func satellitePassFromC(value C.SidereonSatellitePass) SatellitePass {
	return SatellitePass{
		AOS:             time.UnixMicro(int64(value.aos_unix_us)).UTC(),
		LOS:             time.UnixMicro(int64(value.los_unix_us)).UTC(),
		Culmination:     time.UnixMicro(int64(value.culmination_unix_us)).UTC(),
		MaxElevationDeg: float64(value.max_elevation_deg),
		DurationS:       float64(value.duration_s),
	}
}

func allocClockEpochsC(instants []NativeClockEpoch) (unsafe.Pointer, *C.SidereonClockEpoch, error) {
	if _, err := checkedNativeSize(len(instants)); err != nil {
		return nil, nil, err
	}
	if len(instants) == 0 {
		return nil, nil, nil
	}
	mem, err := allocNativeArray(len(instants), unsafe.Sizeof(C.SidereonClockEpoch{}))
	if err != nil {
		return nil, nil, err
	}
	slice := unsafe.Slice((*C.SidereonClockEpoch)(mem), len(instants))
	for i, inst := range instants {
		slice[i] = clockEpochToC(inst)
	}
	return mem, &slice[0], nil
}

func DefaultExactPassOptions() (ExactPassOptions, error) {
	var out C.SidereonExactPassOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_exact_pass_options_v1_init(&out))
	})
	return ExactPassOptions{
		ElevationMaskDeg:     float64(out.elevation_mask_deg),
		StepSeconds:          float64(out.step_seconds),
		TimeToleranceSeconds: float64(out.time_tolerance_s),
		PermissiveUT1:        bool(out.permissive_ut1),
	}, err
}

func DefaultLookAngleOptions() (LookAngleOptions, error) {
	var out C.SidereonLookAngleOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_look_angle_options_v1_init(&out))
	})
	return LookAngleOptions{
		PermissiveUT1: bool(out.permissive_ut1),
	}, err
}

func (t *TLE) FindExactPasses(station GroundStation, start, end time.Time, options *PassFinderOptions) (*ExactPassList, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	startUnixUS, err := UnixMicroseconds(start)
	if err != nil {
		return nil, err
	}
	endUnixUS, err := UnixMicroseconds(end)
	if err != nil {
		return nil, err
	}
	stationC := cGroundStation(station)
	var optionsC C.SidereonPassFinderOptions
	var optionsPtr *C.SidereonPassFinderOptions
	if options != nil {
		optionsC = cPassFinderOptions(*options)
		optionsPtr = &optionsC
	}
	var out *C.SidereonExactPassList
	err = t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_find_exact_passes(
				(*C.SidereonTle)(pointer), &stationC,
				C.int64_t(startUnixUS), C.int64_t(endUnixUS),
				optionsPtr, &out,
			))
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_exact_pass_list_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("exact pass search")
	}
	return &ExactPassList{handle: newPositioningHandle(unsafe.Pointer(out), releaseExactPassList)}, nil
}

func (t *TLE) FindExactPassesWithValidity(station GroundStation, start, end time.Time, options *ExactPassOptions) (*ExactPassList, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	startUnixUS, err := UnixMicroseconds(start)
	if err != nil {
		return nil, err
	}
	endUnixUS, err := UnixMicroseconds(end)
	if err != nil {
		return nil, err
	}
	stationC := cGroundStation(station)
	var optionsC C.SidereonExactPassOptionsV1
	var optionsPtr *C.SidereonExactPassOptionsV1
	if options != nil {
		optionsC = cExactPassOptions(*options)
		optionsPtr = &optionsC
	}
	var out *C.SidereonExactPassList
	err = t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_find_exact_passes_with_validity(
				(*C.SidereonTle)(pointer), &stationC,
				C.int64_t(startUnixUS), C.int64_t(endUnixUS),
				optionsPtr, &out,
			))
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_exact_pass_list_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("exact pass search with validity")
	}
	return &ExactPassList{handle: newPositioningHandle(unsafe.Pointer(out), releaseExactPassList)}, nil
}

func (p *ExactPassList) Close() error {
	if p == nil || p.handle == nil {
		return nil
	}
	return p.handle.close()
}

func (p *ExactPassList) Count() (int, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_exact_pass_list_count((*C.SidereonExactPassList)(pointer), &count))
		})
	})
	runtime.KeepAlive(p)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "exact pass count")
}

func (p *ExactPassList) Values() ([]ExactSatellitePass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	var raw []C.SidereonExactSatellitePass
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_exact_pass_list_values(
				(*C.SidereonExactPassList)(pointer), nil, 0, &written, &required,
			))); err != nil {
				return err
			}
			expected, err := validateNativeQuery("exact pass rows", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			mem, err := allocNativeArray(expected, unsafe.Sizeof(C.SidereonExactSatellitePass{}))
			if err != nil {
				return err
			}
			if mem != nil {
				defer C.free(mem)
			}
			buf := unsafe.Slice((*C.SidereonExactSatellitePass)(mem), expected)
			var outPtr *C.SidereonExactSatellitePass
			if expected > 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_exact_pass_list_values(
				(*C.SidereonExactPassList)(pointer), outPtr, C.size_t(expected), &written, &required,
			))); err != nil {
				return err
			}
			count, err := validateTwoPassCounts("exact pass rows", expected, expected, uint64(written), uint64(required))
			if err != nil {
				return err
			}
			raw = append([]C.SidereonExactSatellitePass(nil), buf[:count]...)
			return nil
		})
	})
	runtime.KeepAlive(p)
	if err != nil {
		return nil, err
	}
	out := make([]ExactSatellitePass, len(raw))
	for i, item := range raw {
		out[i] = exactSatellitePassFromC(item)
	}
	return out, nil
}

func (p *ExactPassList) ToUTCPasses() ([]SatellitePass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	var raw []C.SidereonSatellitePass
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_exact_pass_list_to_utc_passes(
				(*C.SidereonExactPassList)(pointer), nil, 0, &written, &required,
			))); err != nil {
				return err
			}
			expected, err := validateNativeQuery("exact UTC pass rows", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			mem, err := allocNativeArray(expected, unsafe.Sizeof(C.SidereonSatellitePass{}))
			if err != nil {
				return err
			}
			if mem != nil {
				defer C.free(mem)
			}
			buf := unsafe.Slice((*C.SidereonSatellitePass)(mem), expected)
			var outPtr *C.SidereonSatellitePass
			if expected > 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_exact_pass_list_to_utc_passes(
				(*C.SidereonExactPassList)(pointer), outPtr, C.size_t(expected), &written, &required,
			))); err != nil {
				return err
			}
			count, err := validateTwoPassCounts("exact UTC pass rows", expected, expected, uint64(written), uint64(required))
			if err != nil {
				return err
			}
			raw = append([]C.SidereonSatellitePass(nil), buf[:count]...)
			return nil
		})
	})
	runtime.KeepAlive(p)
	if err != nil {
		return nil, err
	}
	out := make([]SatellitePass, len(raw))
	for i, item := range raw {
		out[i] = satellitePassFromC(item)
	}
	return out, nil
}

func (p *ExactPassList) UT1Degraded() (uint32, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	var degraded C.uint32_t
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_exact_pass_list_ut1_degraded((*C.SidereonExactPassList)(pointer), &degraded))
		})
	})
	runtime.KeepAlive(p)
	return uint32(degraded), err
}

func BatchTLEFindExactPasses(pairs []TLEPair, station GroundStation, start, end time.Time, opsmode uint32, parallel bool, options *ExactPassOptions) (*TLEBatchExactPasses, error) {
	startUnixUS, err := UnixMicroseconds(start)
	if err != nil {
		return nil, err
	}
	endUnixUS, err := UnixMicroseconds(end)
	if err != nil {
		return nil, err
	}
	pairCopy := append([]TLEPair(nil), pairs...)
	memory, allocations, err := cTLEPairs(pairCopy)
	if err != nil {
		return nil, err
	}
	defer func() {
		if memory != nil {
			C.free(memory)
		}
		for _, alloc := range allocations {
			if alloc != nil {
				C.free(alloc)
			}
		}
	}()
	stationC := cGroundStation(station)
	var optionsC C.SidereonExactPassOptionsV1
	var optionsPtr *C.SidereonExactPassOptionsV1
	if options != nil {
		optionsC = cExactPassOptions(*options)
		optionsPtr = &optionsC
	}
	var out *C.SidereonTleBatchExactPasses
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_tle_batch_find_exact_passes(
			(*C.SidereonTlePair)(memory), C.size_t(len(pairCopy)),
			&stationC, C.int64_t(startUnixUS), C.int64_t(endUnixUS),
			C.uint32_t(opsmode), C.bool(parallel), optionsPtr, &out,
		))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_tle_batch_exact_passes_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("TLE batch exact passes")
	}
	return &TLEBatchExactPasses{handle: newPositioningHandle(unsafe.Pointer(out), releaseTLEBatchExactPasses)}, nil
}

func (b *TLEBatchExactPasses) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return b.handle.close()
}

func (b *TLEBatchExactPasses) SatelliteCount() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := b.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_batch_exact_passes_satellite_count((*C.SidereonTleBatchExactPasses)(pointer), &count))
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "batch exact passes satellite count")
}

func (b *TLEBatchExactPasses) PassCount(satelliteIndex int) (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	idx, err := cSize(satelliteIndex, "satellite index")
	if err != nil {
		return 0, err
	}
	var count C.size_t
	err = b.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_batch_exact_passes_pass_count((*C.SidereonTleBatchExactPasses)(pointer), idx, &count))
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "batch exact passes count")
}

func (b *TLEBatchExactPasses) Values(satelliteIndex int) ([]ExactSatellitePass, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	idx, err := cSize(satelliteIndex, "satellite index")
	if err != nil {
		return nil, err
	}
	var raw []C.SidereonExactSatellitePass
	err = b.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_tle_batch_exact_passes_values(
				(*C.SidereonTleBatchExactPasses)(pointer), idx, nil, 0, &written, &required,
			))); err != nil {
				return err
			}
			expected, err := validateNativeQuery("batch exact pass rows", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			mem, err := allocNativeArray(expected, unsafe.Sizeof(C.SidereonExactSatellitePass{}))
			if err != nil {
				return err
			}
			if mem != nil {
				defer C.free(mem)
			}
			buf := unsafe.Slice((*C.SidereonExactSatellitePass)(mem), expected)
			var outPtr *C.SidereonExactSatellitePass
			if expected > 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_tle_batch_exact_passes_values(
				(*C.SidereonTleBatchExactPasses)(pointer), idx, outPtr, C.size_t(expected), &written, &required,
			))); err != nil {
				return err
			}
			count, err := validateTwoPassCounts("batch exact pass rows", expected, expected, uint64(written), uint64(required))
			if err != nil {
				return err
			}
			raw = append([]C.SidereonExactSatellitePass(nil), buf[:count]...)
			return nil
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return nil, err
	}
	out := make([]ExactSatellitePass, len(raw))
	for i, item := range raw {
		out[i] = exactSatellitePassFromC(item)
	}
	return out, nil
}

func (b *TLEBatchExactPasses) ToUTCPasses(satelliteIndex int) ([]SatellitePass, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	idx, err := cSize(satelliteIndex, "satellite index")
	if err != nil {
		return nil, err
	}
	var raw []C.SidereonSatellitePass
	err = b.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_tle_batch_exact_passes_to_utc_passes(
				(*C.SidereonTleBatchExactPasses)(pointer), idx, nil, 0, &written, &required,
			))); err != nil {
				return err
			}
			expected, err := validateNativeQuery("batch exact UTC pass rows", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			mem, err := allocNativeArray(expected, unsafe.Sizeof(C.SidereonSatellitePass{}))
			if err != nil {
				return err
			}
			if mem != nil {
				defer C.free(mem)
			}
			buf := unsafe.Slice((*C.SidereonSatellitePass)(mem), expected)
			var outPtr *C.SidereonSatellitePass
			if expected > 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_tle_batch_exact_passes_to_utc_passes(
				(*C.SidereonTleBatchExactPasses)(pointer), idx, outPtr, C.size_t(expected), &written, &required,
			))); err != nil {
				return err
			}
			count, err := validateTwoPassCounts("batch exact UTC pass rows", expected, expected, uint64(written), uint64(required))
			if err != nil {
				return err
			}
			raw = append([]C.SidereonSatellitePass(nil), buf[:count]...)
			return nil
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return nil, err
	}
	out := make([]SatellitePass, len(raw))
	for i, item := range raw {
		out[i] = satellitePassFromC(item)
	}
	return out, nil
}

func (b *TLEBatchExactPasses) UT1Degraded(satelliteIndex int) (uint32, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	idx, err := cSize(satelliteIndex, "satellite index")
	if err != nil {
		return 0, err
	}
	var degraded C.uint32_t
	err = b.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_batch_exact_passes_ut1_degraded((*C.SidereonTleBatchExactPasses)(pointer), idx, &degraded))
		})
	})
	runtime.KeepAlive(b)
	return uint32(degraded), err
}

func (b *TLEBatchExactPasses) ErrorPayload(satelliteIndex int) ([]byte, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	return satelliteIndexedErrorPayload(b.handle, satelliteIndex, "batch exact pass error payload", func(pointer unsafe.Pointer, index C.size_t, out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_tle_batch_exact_passes_error_payload((*C.SidereonTleBatchExactPasses)(pointer), index, out, length, written, required)
	})
}

func (s *SatelliteConstellation) ExactPasses(station GroundStation, startUnixUS, endUnixUS int64, options *ExactPassOptions) (*ConstellationExactPasses, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	st := cGroundStation(station)
	var optC C.SidereonExactPassOptionsV1
	var optPtr *C.SidereonExactPassOptionsV1
	if options != nil {
		optC = cExactPassOptions(*options)
		optPtr = &optC
	}
	var out *C.SidereonSatelliteConstellationExactPasses
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_constellation_exact_passes(
				(*C.SidereonSatelliteConstellation)(pointer), &st,
				C.int64_t(startUnixUS), C.int64_t(endUnixUS), optPtr, &out,
			))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_constellation_exact_passes_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("constellation exact passes")
	}
	return &ConstellationExactPasses{handle: newPositioningHandle(unsafe.Pointer(out), releaseConstellationExactPasses)}, nil
}

func (p *ConstellationExactPasses) Close() error {
	if p == nil || p.handle == nil {
		return nil
	}
	return p.handle.close()
}

func (p *ConstellationExactPasses) Count() (int, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_constellation_exact_passes_count((*C.SidereonSatelliteConstellationExactPasses)(pointer), &count))
		})
	})
	runtime.KeepAlive(p)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "constellation exact pass count")
}

func (p *ConstellationExactPasses) Values() ([]FleetExactPass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	var raw []C.SidereonFleetExactPass
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_satellite_constellation_exact_passes_values(
				(*C.SidereonSatelliteConstellationExactPasses)(pointer), nil, 0, &written, &required,
			))); err != nil {
				return err
			}
			expected, err := validateNativeQuery("constellation exact pass rows", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			mem, err := allocNativeArray(expected, unsafe.Sizeof(C.SidereonFleetExactPass{}))
			if err != nil {
				return err
			}
			if mem != nil {
				defer C.free(mem)
			}
			buf := unsafe.Slice((*C.SidereonFleetExactPass)(mem), expected)
			var outPtr *C.SidereonFleetExactPass
			if expected > 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_satellite_constellation_exact_passes_values(
				(*C.SidereonSatelliteConstellationExactPasses)(pointer), outPtr, C.size_t(expected), &written, &required,
			))); err != nil {
				return err
			}
			count, err := validateTwoPassCounts("constellation exact pass rows", expected, expected, uint64(written), uint64(required))
			if err != nil {
				return err
			}
			raw = append([]C.SidereonFleetExactPass(nil), buf[:count]...)
			return nil
		})
	})
	runtime.KeepAlive(p)
	if err != nil {
		return nil, err
	}
	out := make([]FleetExactPass, len(raw))
	for i, item := range raw {
		satIdx, err := sizeTToInt(item.satellite_index, "fleet exact pass satellite index")
		if err != nil {
			return nil, err
		}
		out[i] = FleetExactPass{
			SatelliteIndex: satIdx,
			Pass:           exactSatellitePassFromC(item.pass),
		}
	}
	return out, nil
}

func (p *ConstellationExactPasses) ToUTCPasses() ([]FleetPass, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	var raw []C.SidereonFleetPass
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_satellite_constellation_exact_passes_to_utc_passes(
				(*C.SidereonSatelliteConstellationExactPasses)(pointer), nil, 0, &written, &required,
			))); err != nil {
				return err
			}
			expected, err := validateNativeQuery("constellation exact UTC pass rows", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			mem, err := allocNativeArray(expected, unsafe.Sizeof(C.SidereonFleetPass{}))
			if err != nil {
				return err
			}
			if mem != nil {
				defer C.free(mem)
			}
			buf := unsafe.Slice((*C.SidereonFleetPass)(mem), expected)
			var outPtr *C.SidereonFleetPass
			if expected > 0 {
				outPtr = &buf[0]
			}
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_satellite_constellation_exact_passes_to_utc_passes(
				(*C.SidereonSatelliteConstellationExactPasses)(pointer), outPtr, C.size_t(expected), &written, &required,
			))); err != nil {
				return err
			}
			count, err := validateTwoPassCounts("constellation exact UTC pass rows", expected, expected, uint64(written), uint64(required))
			if err != nil {
				return err
			}
			raw = append([]C.SidereonFleetPass(nil), buf[:count]...)
			return nil
		})
	})
	runtime.KeepAlive(p)
	if err != nil {
		return nil, err
	}
	out := make([]FleetPass, len(raw))
	for i, item := range raw {
		satIdx, err := sizeTToInt(item.satellite_index, "fleet UTC pass satellite index")
		if err != nil {
			return nil, err
		}
		out[i] = FleetPass{
			SatelliteIndex: satIdx,
			Pass:           satellitePassFromC(item.pass),
		}
	}
	return out, nil
}

func (p *ConstellationExactPasses) UT1Degraded(satelliteIndex int) (uint32, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	idx, err := cSize(satelliteIndex, "satellite index")
	if err != nil {
		return 0, err
	}
	var degraded C.uint32_t
	err = p.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_constellation_exact_passes_ut1_degraded((*C.SidereonSatelliteConstellationExactPasses)(pointer), idx, &degraded))
		})
	})
	runtime.KeepAlive(p)
	return uint32(degraded), err
}

func (p *ConstellationExactPasses) ErrorPayload(satelliteIndex int) ([]byte, error) {
	if p == nil || p.handle == nil {
		return nil, ErrClosed
	}
	return satelliteIndexedErrorPayload(p.handle, satelliteIndex, "constellation exact pass error payload", func(pointer unsafe.Pointer, index C.size_t, out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_satellite_constellation_exact_passes_error_payload((*C.SidereonSatelliteConstellationExactPasses)(pointer), index, out, length, written, required)
	})
}

func (s *SatelliteConstellation) LookAnglesAtInstants(station GroundStation, instants []NativeClockEpoch, parallel bool, options *LookAngleOptions) (*ConstellationLookAngleArcs, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	st := cGroundStation(station)
	mem, ptr, err := allocClockEpochsC(instants)
	if err != nil {
		return nil, err
	}
	if mem != nil {
		defer C.free(mem)
	}
	var optC C.SidereonLookAngleOptionsV1
	var optPtr *C.SidereonLookAngleOptionsV1
	if options != nil {
		optC = cLookAngleOptions(*options)
		optPtr = &optC
	}
	var out *C.SidereonSatelliteConstellationLookAngles
	err = s.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_constellation_look_angle_arcs_at_instants(
				(*C.SidereonSatelliteConstellation)(pointer), &st,
				ptr, C.size_t(len(instants)), C.bool(parallel), optPtr, &out,
			))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_constellation_look_angles_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("constellation look angles at instants")
	}
	return &ConstellationLookAngleArcs{handle: newPositioningHandle(unsafe.Pointer(out), releaseArcs)}, nil
}

func (a *ConstellationLookAngleArcs) UT1Degraded(satelliteIndex int) (uint32, error) {
	if a == nil || a.handle == nil {
		return 0, ErrClosed
	}
	idx, err := cSize(satelliteIndex, "satellite index")
	if err != nil {
		return 0, err
	}
	var degraded C.uint32_t
	err = a.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_constellation_look_angles_ut1_degraded((*C.SidereonSatelliteConstellationLookAngles)(pointer), idx, &degraded))
		})
	})
	runtime.KeepAlive(a)
	return uint32(degraded), err
}

func (t *TLE) LookAngleAtInstant(station GroundStation, instant NativeClockEpoch) (LookAngle, error) {
	if t == nil || t.handle == nil {
		return LookAngle{}, ErrClosed
	}
	stationC := cGroundStation(station)
	epochC := clockEpochToC(instant)
	var out C.SidereonLookAngle
	err := t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_look_angle_at_instant((*C.SidereonTle)(pointer), &stationC, &epochC, &out))
		})
	})
	runtime.KeepAlive(t)
	return LookAngle{AzimuthDeg: float64(out.azimuth_deg), ElevationDeg: float64(out.elevation_deg), RangeKm: float64(out.range_km)}, err
}

func (t *TLE) LookAngleAtInstantWithValidity(station GroundStation, instant NativeClockEpoch, options *LookAngleOptions) (LookAngle, uint32, error) {
	if t == nil || t.handle == nil {
		return LookAngle{}, 0, ErrClosed
	}
	stationC := cGroundStation(station)
	epochC := clockEpochToC(instant)
	var optC C.SidereonLookAngleOptionsV1
	var optPtr *C.SidereonLookAngleOptionsV1
	if options != nil {
		optC = cLookAngleOptions(*options)
		optPtr = &optC
	}
	var out C.SidereonLookAngle
	var degraded C.uint32_t
	err := t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_look_angle_at_instant_with_validity((*C.SidereonTle)(pointer), &stationC, &epochC, optPtr, &out, &degraded))
		})
	})
	runtime.KeepAlive(t)
	return LookAngle{AzimuthDeg: float64(out.azimuth_deg), ElevationDeg: float64(out.elevation_deg), RangeKm: float64(out.range_km)}, uint32(degraded), err
}

func (t *TLE) LookAnglesAtInstants(station GroundStation, instants []NativeClockEpoch) (*LookAngles, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	stationC := cGroundStation(station)
	mem, ptr, err := allocClockEpochsC(instants)
	if err != nil {
		return nil, err
	}
	if mem != nil {
		defer C.free(mem)
	}
	var out *C.SidereonLookAngles
	err = t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_look_angles_at_instants((*C.SidereonTle)(pointer), &stationC, ptr, C.size_t(len(instants)), &out))
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_look_angles_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("look angles at instants")
	}
	return &LookAngles{handle: newPositioningHandle(unsafe.Pointer(out), releaseLookAngles)}, nil
}

func (t *TLE) LookAnglesAtInstantsWithValidity(station GroundStation, instants []NativeClockEpoch, options *LookAngleOptions) (*LookAngles, uint32, error) {
	if t == nil || t.handle == nil {
		return nil, 0, ErrClosed
	}
	stationC := cGroundStation(station)
	mem, ptr, err := allocClockEpochsC(instants)
	if err != nil {
		return nil, 0, err
	}
	if mem != nil {
		defer C.free(mem)
	}
	var optC C.SidereonLookAngleOptionsV1
	var optPtr *C.SidereonLookAngleOptionsV1
	if options != nil {
		optC = cLookAngleOptions(*options)
		optPtr = &optC
	}
	var degraded C.uint32_t
	var out *C.SidereonLookAngles
	err = t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tle_look_angles_at_instants_with_validity((*C.SidereonTle)(pointer), &stationC, ptr, C.size_t(len(instants)), optPtr, &degraded, &out))
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_look_angles_free(out) })
		}
		return nil, 0, err
	}
	if out == nil {
		return nil, 0, missingNativeHandle("look angles at instants with validity")
	}
	return &LookAngles{handle: newPositioningHandle(unsafe.Pointer(out), releaseLookAngles)}, uint32(degraded), nil
}

func BatchTLELookAnglesAtInstants(pairs []TLEPair, station GroundStation, instants []NativeClockEpoch, opsmode uint32, parallel bool) (*TLEBatchLookAngles, error) {
	if _, err := checkedBatchShape(len(pairs), len(instants)); err != nil {
		return nil, err
	}
	pairCopy := append([]TLEPair(nil), pairs...)
	memory, allocations, err := cTLEPairs(pairCopy)
	if err != nil {
		return nil, err
	}
	defer func() {
		if memory != nil {
			C.free(memory)
		}
		for _, alloc := range allocations {
			if alloc != nil {
				C.free(alloc)
			}
		}
	}()
	epochMem, epochPtr, err := allocClockEpochsC(instants)
	if err != nil {
		return nil, err
	}
	if epochMem != nil {
		defer C.free(epochMem)
	}
	stationC := cGroundStation(station)
	var out *C.SidereonTleBatchLookAngles
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_tle_batch_look_angles_at_instants(
			(*C.SidereonTlePair)(memory), C.size_t(len(pairCopy)),
			&stationC, epochPtr, C.size_t(len(instants)),
			C.uint32_t(opsmode), C.bool(parallel), &out,
		))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_tle_batch_look_angles_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("TLE batch look angles at instants")
	}
	return &TLEBatchLookAngles{handle: newPositioningHandle(unsafe.Pointer(out), releaseTLEBatchLookAngles)}, nil
}

func BatchTLELookAnglesAtInstantsWithValidity(pairs []TLEPair, station GroundStation, instants []NativeClockEpoch, opsmode uint32, parallel bool, options *LookAngleOptions) (*TLEBatchLookAngles, uint32, error) {
	if _, err := checkedBatchShape(len(pairs), len(instants)); err != nil {
		return nil, 0, err
	}
	pairCopy := append([]TLEPair(nil), pairs...)
	memory, allocations, err := cTLEPairs(pairCopy)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		if memory != nil {
			C.free(memory)
		}
		for _, alloc := range allocations {
			if alloc != nil {
				C.free(alloc)
			}
		}
	}()
	epochMem, epochPtr, err := allocClockEpochsC(instants)
	if err != nil {
		return nil, 0, err
	}
	if epochMem != nil {
		defer C.free(epochMem)
	}
	stationC := cGroundStation(station)
	var optC C.SidereonLookAngleOptionsV1
	var optPtr *C.SidereonLookAngleOptionsV1
	if options != nil {
		optC = cLookAngleOptions(*options)
		optPtr = &optC
	}
	var degraded C.uint32_t
	var out *C.SidereonTleBatchLookAngles
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_tle_batch_look_angles_at_instants_with_validity(
			(*C.SidereonTlePair)(memory), C.size_t(len(pairCopy)),
			&stationC, epochPtr, C.size_t(len(instants)),
			C.uint32_t(opsmode), C.bool(parallel), optPtr, &degraded, &out,
		))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_tle_batch_look_angles_free(out) })
		}
		return nil, 0, err
	}
	if out == nil {
		return nil, 0, missingNativeHandle("TLE batch look angles at instants with validity")
	}
	return &TLEBatchLookAngles{handle: newPositioningHandle(unsafe.Pointer(out), releaseTLEBatchLookAngles)}, uint32(degraded), nil
}

func PassInstantToUTCEpoch(instant NativeClockEpoch) (RTKLIBEpoch, error) {
	epochC := clockEpochToC(instant)
	var out C.SidereonRtklibEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_pass_instant_to_utc_epoch(&epochC, &out))
	})
	return rtklibEpochFromC(out), err
}

func DefaultTropoMappingOptions() (TropoMappingOptions, error) {
	var out C.SidereonTropoMappingOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_mapping_options_v1_init(&out))
	})
	return TropoMappingOptions{
		Model:  uint32(out.model),
		VMF1Ah: float64(out.vmf1_ah),
		VMF1Aw: float64(out.vmf1_aw),
	}, err
}

func TropoMappingFactorsAtRTKLIBEpoch(elevationRad float64, receiver Geodetic, epoch RTKLIBEpoch, options *TropoMappingOptions) (MappingFactors, error) {
	var optC C.SidereonTropoMappingOptionsV1
	var optPtr *C.SidereonTropoMappingOptionsV1
	if options != nil {
		optC = cTropoMappingOptions(*options)
		optPtr = &optC
	}
	var out C.SidereonMappingFactors
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_mapping_factors_at_rtklib_epoch(
			C.double(elevationRad), cGeodetic(receiver), rtklibEpochToC(epoch), optPtr, &out,
		))
	})
	return MappingFactors{Dry: float64(out.dry), Wet: float64(out.wet)}, err
}

func TropoMappingFactorsCheckedAtRTKLIBEpoch(elevationRad float64, receiver Geodetic, epoch RTKLIBEpoch, options *TropoMappingOptions) (MappingFactors, TropoMappingError, error) {
	var optC C.SidereonTropoMappingOptionsV1
	var optPtr *C.SidereonTropoMappingOptionsV1
	if options != nil {
		optC = cTropoMappingOptions(*options)
		optPtr = &optC
	}
	var out C.SidereonMappingFactors
	var detail C.SidereonTropoMappingError
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_mapping_factors_checked_at_rtklib_epoch(
			C.double(elevationRad), cGeodetic(receiver), rtklibEpochToC(epoch), optPtr, &out, &detail,
		))
	})
	return MappingFactors{Dry: float64(out.dry), Wet: float64(out.wet)}, TropoMappingError{
		Kind:            uint32(detail.kind),
		ElevationRad:    float64(detail.elevation_rad),
		MinElevationRad: float64(detail.min_elevation_rad),
	}, err
}

func TropoSlantDelayAtRTKLIBEpoch(elevationRad float64, receiver Geodetic, met Met, epoch RTKLIBEpoch) (float64, error) {
	metC := cMet(met)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_slant_delay_at_rtklib_epoch(
			C.double(elevationRad), cGeodetic(receiver), &metC, rtklibEpochToC(epoch), &out,
		))
	})
	return float64(out), err
}

func (i *Ionex) SlantDelayAtRTKLIBEpoch(receiver Geodetic, elevationRad, azimuthRad float64, epoch RTKLIBEpoch, frequencyHz float64) (float64, IonexEpochError, error) {
	if i == nil || i.handle == nil {
		return 0, IonexEpochError{}, ErrClosed
	}
	var delay C.double
	var epochErr C.SidereonIonexEpochError
	err := i.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ionex_slant_delay_at_rtklib_epoch(
				(*C.SidereonIonex)(pointer), cGeodetic(receiver),
				C.double(elevationRad), C.double(azimuthRad),
				rtklibEpochToC(epoch), C.double(frequencyHz),
				&delay, &epochErr,
			))
		})
	})
	runtime.KeepAlive(i)
	return float64(delay), epochErrorFromC(epochErr), err
}

func (i *Ionex) SlantDelayWithPolicyAtRTKLIBEpoch(receiver Geodetic, elevationRad, azimuthRad float64, epoch RTKLIBEpoch, frequencyHz float64, policy IonexSlantPolicy) (IonexSlantDelayEvaluation, IonexSlantError, IonexEpochError, error) {
	if i == nil || i.handle == nil {
		return IonexSlantDelayEvaluation{}, IonexSlantError{}, IonexEpochError{}, ErrClosed
	}
	var out C.SidereonIonexSlantDelayEvaluation
	var slantErr C.SidereonIonexSlantError
	var epochErr C.SidereonIonexEpochError
	err := i.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ionex_slant_delay_with_policy_at_rtklib_epoch(
				(*C.SidereonIonex)(pointer), cGeodetic(receiver),
				C.double(elevationRad), C.double(azimuthRad),
				rtklibEpochToC(epoch), C.double(frequencyHz),
				ionexPolicyToC(policy), &out, &slantErr, &epochErr,
			))
		})
	})
	runtime.KeepAlive(i)
	return ionexEvaluationFromC(out), slantErrorFromC(slantErr), epochErrorFromC(epochErr), err
}
