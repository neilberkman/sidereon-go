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

func allocateIonexReceiverHeights(count int, get func(int) *float64) (unsafe.Pointer, *C.SidereonIonexReceiverHeight, bool, error) {
	hasHeight := false
	for index := 0; index < count; index++ {
		if get(index) != nil {
			hasHeight = true
			break
		}
	}
	if !hasHeight || count == 0 {
		return nil, nil, false, nil
	}
	bytes, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonIonexReceiverHeight{}))
	if err != nil {
		return nil, nil, false, err
	}
	mem := C.calloc(1, C.size_t(bytes))
	if mem == nil {
		return nil, nil, false, errors.New("sidereon: unable to allocate IONEX receiver heights")
	}
	out := unsafe.Slice((*C.SidereonIonexReceiverHeight)(mem), count)
	for index := 0; index < count; index++ {
		if height := get(index); height != nil {
			out[index] = C.SidereonIonexReceiverHeight{
				present:  1,
				height_m: C.double(*height),
			}
		}
	}
	return mem, &out[0], true, nil
}

func (i *Ionex) SlantDelays(requests []IonexSlantRequest) ([]float64, error) {
	if i == nil || i.handle == nil {
		return nil, ErrClosed
	}
	count, err := checkedNativeSize(len(requests))
	if err != nil {
		return nil, err
	}
	values := make([]float64, len(requests))
	var requestMemory, outputMemory unsafe.Pointer
	if len(requests) != 0 {
		requestBytes, err := checkedNativeAllocationSize(len(requests), unsafe.Sizeof(C.SidereonIonexSlantRequest{}))
		if err != nil {
			return nil, err
		}
		requestMemory = C.calloc(1, C.size_t(requestBytes))
		if requestMemory == nil {
			return nil, errors.New("sidereon: unable to allocate IONEX slant requests")
		}
		defer C.free(requestMemory)
		out := unsafe.Slice((*C.SidereonIonexSlantRequest)(requestMemory), len(requests))
		for index, value := range requests {
			out[index] = C.SidereonIonexSlantRequest{lat_deg: C.double(value.LatDeg), lon_deg: C.double(value.LonDeg), azimuth_deg: C.double(value.AzimuthDeg), elevation_deg: C.double(value.ElevationDeg), epoch_j2000_s: C.int64_t(value.EpochJ2000S), frequency_hz: C.double(value.FrequencyHz)}
		}
		outputBytes, err := checkedNativeAllocationSize(len(requests), unsafe.Sizeof(C.double(0)))
		if err != nil {
			return nil, err
		}
		outputMemory = C.calloc(1, C.size_t(outputBytes))
		if outputMemory == nil {
			return nil, errors.New("sidereon: unable to allocate IONEX slant delays")
		}
		defer C.free(outputMemory)
	}
	heightMemory, heightPtr, hasHeights, err := allocateIonexReceiverHeights(len(requests), func(index int) *float64 {
		return requests[index].ReceiverHeightM
	})
	if err != nil {
		return nil, err
	}
	if heightMemory != nil {
		defer C.free(heightMemory)
	}
	err = i.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var status C.enum_SidereonStatus
			if hasHeights {
				status = C.sidereon_ionex_slant_delays_v2((*C.SidereonIonex)(pointer), (*C.SidereonIonexSlantRequest)(requestMemory), count, heightPtr, (*C.double)(outputMemory))
			} else {
				status = C.sidereon_ionex_slant_delays((*C.SidereonIonex)(pointer), (*C.SidereonIonexSlantRequest)(requestMemory), count, (*C.double)(outputMemory))
			}
			callErr := statusErrorLocked(uint32(status))
			if len(values) > 0 {
				out := unsafe.Slice((*C.double)(outputMemory), len(values))
				for index := range values {
					values[index] = float64(out[index])
				}
			}
			return callErr
		})
	})
	runtime.KeepAlive(requests)
	runtime.KeepAlive(i)
	return values, err
}

func (i *Ionex) SlantDelayResults(requests []IonexSlantRequest, policy IonexSlantPolicy) (IonexSlantResultList, error) {
	if i == nil || i.handle == nil {
		return IonexSlantResultList{}, ErrClosed
	}
	count, err := checkedNativeSize(len(requests))
	if err != nil {
		return IonexSlantResultList{}, err
	}
	var requestMemory unsafe.Pointer
	if len(requests) != 0 {
		requestBytes, err := checkedNativeAllocationSize(len(requests), unsafe.Sizeof(C.SidereonIonexSlantRequest{}))
		if err != nil {
			return IonexSlantResultList{}, err
		}
		requestMemory = C.calloc(1, C.size_t(requestBytes))
		if requestMemory == nil {
			return IonexSlantResultList{}, errors.New("sidereon: unable to allocate IONEX slant requests")
		}
		defer C.free(requestMemory)
		out := unsafe.Slice((*C.SidereonIonexSlantRequest)(requestMemory), len(requests))
		for index, value := range requests {
			out[index] = C.SidereonIonexSlantRequest{lat_deg: C.double(value.LatDeg), lon_deg: C.double(value.LonDeg), azimuth_deg: C.double(value.AzimuthDeg), elevation_deg: C.double(value.ElevationDeg), epoch_j2000_s: C.int64_t(value.EpochJ2000S), frequency_hz: C.double(value.FrequencyHz)}
		}
	}
	heightMemory, heightPtr, hasHeights, err := allocateIonexReceiverHeights(len(requests), func(index int) *float64 {
		return requests[index].ReceiverHeightM
	})
	if err != nil {
		return IonexSlantResultList{}, err
	}
	if heightMemory != nil {
		defer C.free(heightMemory)
	}
	var rows []IonexSlantRow
	err = i.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var list *C.SidereonIonexSlantResultList
			var status C.enum_SidereonStatus
			if hasHeights {
				status = C.sidereon_ionex_slant_delay_results_v2((*C.SidereonIonex)(pointer), (*C.SidereonIonexSlantRequest)(requestMemory), count, heightPtr, ionexPolicyToC(policy), &list)
			} else {
				status = C.sidereon_ionex_slant_delay_results((*C.SidereonIonex)(pointer), (*C.SidereonIonexSlantRequest)(requestMemory), count, ionexPolicyToC(policy), &list)
			}
			if err := statusErrorLocked(uint32(status)); err != nil {
				return err
			}
			if list == nil {
				return missingNativeHandle("IONEX slant result list")
			}
			defer C.sidereon_ionex_slant_result_list_free(list)
			var listCount C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_ionex_slant_result_list_count(list, &listCount))); err != nil {
				return err
			}
			n, err := sizeTToInt(listCount, "IONEX slant result count")
			if err != nil {
				return err
			}
			if n != len(requests) {
				return errors.New("sidereon: native IONEX slant result count differs from input")
			}
			rows = make([]IonexSlantRow, n)
			for j := range rows {
				index, err := cSize(j, "IONEX slant row index")
				if err != nil {
					return err
				}
				var raw C.SidereonIonexSlantRowResult
				if err := statusErrorLocked(uint32(C.sidereon_ionex_slant_result_get_row(list, index, &raw))); err != nil {
					return err
				}
				message, err := copyNativeBytes("IONEX slant row message", func(out *C.uint8_t, l C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ionex_slant_result_get_message(list, index, out, l, w, r)
				})
				if err != nil {
					return err
				}
				mapping, err := copyNativeBytes("IONEX slant mapping code", func(out *C.uint8_t, l C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ionex_slant_result_get_mapping_code(list, index, out, l, w, r)
				})
				if err != nil {
					return err
				}
				rows[j] = IonexSlantRow{
					IsOK:        bool(raw.is_ok),
					Status:      uint32(raw.status),
					Evaluation:  ionexEvaluationFromC(raw.evaluation),
					Error:       slantErrorFromC(raw.error),
					Message:     string(message),
					MappingCode: string(mapping),
				}
			}
			return nil
		})
	})
	runtime.KeepAlive(requests)
	runtime.KeepAlive(i)
	return IonexSlantResultList{Rows: rows}, err
}
