//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

type HorizonMask struct {
	handle *positioningHandle
}

func horizonMaskFromPointer(pointer *C.SidereonHorizonMask) (*HorizonMask, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native horizon mask constructor returned no handle")
	}
	return &HorizonMask{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_horizon_mask_free((*C.SidereonHorizonMask)(value))
	})}, nil
}

func statusHorizonMaskErrorLocked(status uint32) error {
	err := statusErrorLocked(status)
	if err == nil {
		return nil
	}
	var primary *StatusError
	if !errors.As(err, &primary) {
		return err
	}
	kind := uint32(C.sidereon_last_horizon_mask_error_kind())
	if kind != HorizonMaskErrorNoneValue {
		primary.HorizonMask = &HorizonMaskError{Kind: kind, Message: primary.Detail}
		if kind == HorizonMaskErrorTerrainValue || kind == HorizonMaskErrorStationElevationUnavailableValue {
			value, diagErr := lastTerrainLookupErrorLocked()
			if diagErr == nil && value.Kind != TerrainLookupErrorNoneValue {
				primary.TerrainLookup = &value
			}
		}
	}
	return err
}

func DefaultHorizonMaskOptions() (HorizonMaskOptions, error) {
	var raw C.SidereonHorizonMaskOptionsV1
	withCThread(func() {
		raw = C.sidereon_horizon_mask_options_v1_default()
	})
	return HorizonMaskOptions{
		AzimuthStepDeg: float64(raw.azimuth_step_deg),
		MinRangeM:      float64(raw.min_range_m),
		MaxRangeM:      float64(raw.max_range_m),
		RangeStepM:     float64(raw.range_step_m),
		AntennaHeightM: float64(raw.antenna_height_m),
		Interpolation:  uint32(raw.interpolation),
		Coverage:       uint32(raw.coverage),
	}, nil
}

func cHorizonStation(station HorizonStation) C.SidereonHorizonStation {
	return C.SidereonHorizonStation{
		kind: C.uint32_t(station.Kind),
		coordinates: [3]C.double{
			C.double(station.Coordinates[0]),
			C.double(station.Coordinates[1]),
			C.double(station.Coordinates[2]),
		},
	}
}

func horizonSectorFromC(raw C.SidereonHorizonSector) HorizonSector {
	return HorizonSector{
		AzimuthRad:       float64(raw.azimuth_rad),
		AzimuthDeg:       float64(raw.azimuth_deg),
		Status:           uint32(raw.status),
		ElevationRad:     float64(raw.elevation_rad),
		RangeM:           float64(raw.range_m),
		HorizontalRangeM: float64(raw.horizontal_range_m),
		LatIndex:         int32(raw.lat_index),
		LonIndex:         int32(raw.lon_index),
	}
}

func buildHorizonMask(
	terrainHandle *positioningHandle,
	terrainExclusive bool,
	station HorizonStation,
	options *HorizonMaskOptions,
	call func(terrainPtr unsafe.Pointer, cStation C.SidereonHorizonStation, cOptions *C.SidereonHorizonMaskOptionsV1, out **C.SidereonHorizonMask) uint32,
) (*HorizonMask, error) {
	if terrainHandle == nil {
		return nil, ErrClosed
	}
	inputs := []nativeHandleInput{{positioning: terrainHandle, exclusive: terrainExclusive}}
	geoidIdx := -1
	egmIdx := -1
	if options != nil {
		if options.GeoidGrid != nil {
			if options.GeoidGrid.handle == nil {
				return nil, ErrClosed
			}
			geoidIdx = len(inputs)
			inputs = append(inputs, nativeHandleInput{positioning: options.GeoidGrid.handle})
		}
		if options.EGM96FifteenMinute != nil {
			if options.EGM96FifteenMinute.handle == nil {
				return nil, ErrClosed
			}
			egmIdx = len(inputs)
			inputs = append(inputs, nativeHandleInput{positioning: options.EGM96FifteenMinute.handle})
		}
	}
	var pointer *C.SidereonHorizonMask
	cStation := cHorizonStation(station)
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		var cOptionsPtr *C.SidereonHorizonMaskOptionsV1
		var cOptions C.SidereonHorizonMaskOptionsV1
		if options != nil {
			cOptions = C.SidereonHorizonMaskOptionsV1{
				azimuth_step_deg: C.double(options.AzimuthStepDeg),
				min_range_m:      C.double(options.MinRangeM),
				max_range_m:      C.double(options.MaxRangeM),
				range_step_m:     C.double(options.RangeStepM),
				antenna_height_m: C.double(options.AntennaHeightM),
				interpolation:    C.uint32_t(options.Interpolation),
				coverage:         C.uint32_t(options.Coverage),
			}
			if geoidIdx >= 0 {
				cOptions.geoid_grid = (*C.SidereonGeoidGrid)(pointers[geoidIdx])
			}
			if egmIdx >= 0 {
				cOptions.egm96_fifteen_minute = (*C.SidereonEgm96FifteenMinuteGeoid)(pointers[egmIdx])
			}
			cOptionsPtr = &cOptions
		}
		var callErr error
		withCThread(func() {
			callErr = statusHorizonMaskErrorLocked(call(pointers[0], cStation, cOptionsPtr, &pointer))
			if callErr != nil && pointer != nil {
				C.sidereon_horizon_mask_free(pointer)
				pointer = nil
			}
		})
		return callErr
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_horizon_mask_free(pointer) })
		}
		return nil, err
	}
	return horizonMaskFromPointer(pointer)
}

func TerrainHorizonFromDTED(terrain *DtedTerrain, station HorizonStation, options *HorizonMaskOptions) (*HorizonMask, error) {
	if terrain == nil {
		return nil, ErrClosed
	}
	result, err := buildHorizonMask(terrain.handle, true, station, options, func(ptr unsafe.Pointer, cStation C.SidereonHorizonStation, cOptions *C.SidereonHorizonMaskOptionsV1, out **C.SidereonHorizonMask) uint32 {
		return uint32(C.sidereon_terrain_horizon_from_dted((*C.SidereonDtedTerrain)(ptr), cStation, cOptions, out))
	})
	runtime.KeepAlive(terrain)
	runtime.KeepAlive(options)
	return result, err
}

func TerrainHorizonFromMmap(terrain *MmapTerrain, station HorizonStation, options *HorizonMaskOptions) (*HorizonMask, error) {
	if terrain == nil {
		return nil, ErrClosed
	}
	result, err := buildHorizonMask(terrain.handle, false, station, options, func(ptr unsafe.Pointer, cStation C.SidereonHorizonStation, cOptions *C.SidereonHorizonMaskOptionsV1, out **C.SidereonHorizonMask) uint32 {
		return uint32(C.sidereon_terrain_horizon_from_mmap((*C.SidereonMmapTerrain)(ptr), cStation, cOptions, out))
	})
	runtime.KeepAlive(terrain)
	runtime.KeepAlive(options)
	return result, err
}

func (m *HorizonMask) Close() error {
	if m == nil || m.handle == nil {
		return nil
	}
	return m.handle.close()
}

func (m *HorizonMask) Sectors() ([]HorizonSector, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var out []HorizonSector
	err := m.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			var written, required C.size_t
			if callErr = statusErrorLocked(uint32(C.sidereon_horizon_mask_sectors((*C.SidereonHorizonMask)(pointer), nil, 0, &written, &required))); callErr != nil {
				return
			}
			requiredInt, convErr := sizeTToInt(required, "horizon mask sector count")
			if convErr != nil {
				callErr = convErr
				return
			}
			if _, convErr = writtenToInt(written, 0, "horizon mask query written count"); convErr != nil {
				callErr = convErr
				return
			}
			if requiredInt == 0 {
				out = []HorizonSector{}
				return
			}
			if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonHorizonSector{})); allocErr != nil {
				callErr = allocErr
				return
			}
			buf := make([]C.SidereonHorizonSector, requiredInt)
			written, required = 0, 0
			if callErr = statusErrorLocked(uint32(C.sidereon_horizon_mask_sectors((*C.SidereonHorizonMask)(pointer), &buf[0], C.size_t(len(buf)), &written, &required))); callErr != nil {
				return
			}
			count, countErr := validateTwoPassCounts("horizon mask sectors", len(buf), requiredInt, uint64(written), uint64(required))
			if countErr != nil {
				callErr = countErr
				return
			}
			out = make([]HorizonSector, count)
			for i := 0; i < count; i++ {
				out[i] = horizonSectorFromC(buf[i])
			}
		})
		return callErr
	})
	runtime.KeepAlive(m)
	return out, err
}

func (m *HorizonMask) SectorAtAzimuth(azimuth float64, degrees bool) (HorizonSector, error) {
	if m == nil || m.handle == nil {
		return HorizonSector{}, ErrClosed
	}
	var degFlag C.uint8_t
	if degrees {
		degFlag = 1
	}
	var raw C.SidereonHorizonSector
	err := m.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			callErr = statusHorizonMaskErrorLocked(uint32(C.sidereon_horizon_mask_sector_at_azimuth((*C.SidereonHorizonMask)(pointer), C.double(azimuth), degFlag, &raw)))
		})
		return callErr
	})
	runtime.KeepAlive(m)
	if err != nil {
		return HorizonSector{}, err
	}
	return horizonSectorFromC(raw), nil
}

func (m *HorizonMask) Verdict(azimuth, elevation float64, degrees bool) (uint32, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	var degFlag C.uint8_t
	if degrees {
		degFlag = 1
	}
	var raw C.SidereonHorizonVerdict
	err := m.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			callErr = statusHorizonMaskErrorLocked(uint32(C.sidereon_horizon_mask_verdict((*C.SidereonHorizonMask)(pointer), C.double(azimuth), C.double(elevation), degFlag, &raw)))
		})
		return callErr
	})
	runtime.KeepAlive(m)
	return uint32(raw), err
}

func (m *HorizonMask) VerdictForTarget(targetM [3]float64) (uint32, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	var raw C.SidereonHorizonVerdict
	err := m.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			callErr = statusHorizonMaskErrorLocked(uint32(C.sidereon_horizon_mask_verdict_for_target((*C.SidereonHorizonMask)(pointer), C.double(targetM[0]), C.double(targetM[1]), C.double(targetM[2]), &raw)))
		})
		return callErr
	})
	runtime.KeepAlive(m)
	return uint32(raw), err
}
