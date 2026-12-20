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
	"fmt"
	"runtime"
	"unsafe"
)

func MediaPredictOptionsV1Init() (NativeMediaPredictOptions, error) {
	var raw C.SidereonMediaPredictOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_media_predict_options_v1_init(&raw))
	})
	if err != nil {
		return NativeMediaPredictOptions{}, err
	}
	var alpha, beta [4]float64
	for i := 0; i < 4; i++ {
		alpha[i] = float64(raw.klobuchar_alpha[i])
		beta[i] = float64(raw.klobuchar_beta[i])
	}
	return NativeMediaPredictOptions{
		Prediction: NativeObservablesOptions{
			CarrierHz: float64(raw.prediction.carrier_hz),
			LightTime: bool(raw.prediction.light_time),
			Sagnac:    bool(raw.prediction.sagnac),
		},
		TroposphereEnabled: bool(raw.troposphere_enabled),
		Met: Met{
			PressureHPa:      float64(raw.met.pressure_hpa),
			TemperatureK:     float64(raw.met.temperature_k),
			RelativeHumidity: float64(raw.met.relative_humidity),
		},
		TropoMappingModel: uint32(raw.tropo_mapping_model),
		TropoVMF1Ah:       float64(raw.tropo_vmf1_ah),
		TropoVMF1Aw:       float64(raw.tropo_vmf1_aw),
		IonosphereKind:    uint32(raw.ionosphere_kind),
		KlobucharAlpha:    alpha,
		KlobucharBeta:     beta,
		GalileoNeQuickAI0: float64(raw.galileo_nequick_ai0),
		GalileoNeQuickAI1: float64(raw.galileo_nequick_ai1),
		GalileoNeQuickAI2: float64(raw.galileo_nequick_ai2),
		IONEXPolicy: IonexSlantPolicy{
			Coverage:     uint32(raw.ionex_policy.coverage),
			MissingNodes: uint32(raw.ionex_policy.missing_nodes),
			Mapping:      uint32(raw.ionex_policy.mapping),
		},
	}, nil
}

func mediaPredictedObservablesFromC(value C.SidereonMediaPredictedObservables) NativeMediaPredictedObservables {
	return NativeMediaPredictedObservables{
		Prediction: predictedObservablesFromC(value.prediction),
		RangeM:     float64(value.range_m),
		Media: NativeAppliedMediaCorrections{
			TroposphereM: float64(value.media.troposphere_m),
			IonosphereM:  float64(value.media.ionosphere_m),
			TotalM:       float64(value.media.total_m),
		},
	}
}

func mediaOptionsNeedIONEX(options *NativeMediaPredictOptions) bool {
	if options == nil {
		return false
	}
	return options.IonosphereKind == ObservableIonosphereKindIONEXValue ||
		options.IonosphereKind == ObservableIonosphereKindIONEXWithPolicyValue
}

func mediaPredictOptionsToC(options NativeMediaPredictOptions, ionexPtr *C.SidereonIonex) C.SidereonMediaPredictOptionsV1 {
	var out C.SidereonMediaPredictOptionsV1
	out.abi_version = C.SIDEREON_MEDIA_PREDICT_OPTIONS_V1_ABI
	out.prediction = cObservablesOptions(options.Prediction)
	out.troposphere_enabled = C.bool(options.TroposphereEnabled)
	out.met = C.SidereonMet{
		pressure_hpa:      C.double(options.Met.PressureHPa),
		temperature_k:     C.double(options.Met.TemperatureK),
		relative_humidity: C.double(options.Met.RelativeHumidity),
	}
	out.tropo_mapping_model = C.uint32_t(options.TropoMappingModel)
	out.tropo_vmf1_ah = C.double(options.TropoVMF1Ah)
	out.tropo_vmf1_aw = C.double(options.TropoVMF1Aw)
	out.ionosphere_kind = C.uint32_t(options.IonosphereKind)
	for i := 0; i < 4; i++ {
		out.klobuchar_alpha[i] = C.double(options.KlobucharAlpha[i])
		out.klobuchar_beta[i] = C.double(options.KlobucharBeta[i])
	}
	out.galileo_nequick_ai0 = C.double(options.GalileoNeQuickAI0)
	out.galileo_nequick_ai1 = C.double(options.GalileoNeQuickAI1)
	out.galileo_nequick_ai2 = C.double(options.GalileoNeQuickAI2)
	out.ionex = ionexPtr
	out.ionex_policy = ionexPolicyToC(options.IONEXPolicy)
	return out
}

func withPredictRequestsC(requests []NativePredictRequest, fn func(*C.SidereonPredictRequest, C.size_t) error) error {
	count, err := checkedNativeSize(len(requests))
	if err != nil {
		return err
	}
	if len(requests) == 0 {
		return fn(nil, 0)
	}
	requestMemory, err := checkedNativeMalloc(len(requests), unsafe.Sizeof(C.SidereonPredictRequest{}))
	if err != nil {
		return err
	}
	defer C.free(requestMemory)
	allocated := make([]unsafe.Pointer, len(requests))
	defer func() {
		for _, ptr := range allocated {
			if ptr != nil {
				C.free(ptr)
			}
		}
	}()
	cRequests := unsafe.Slice((*C.SidereonPredictRequest)(requestMemory), len(requests))
	for i, request := range requests {
		if err := rejectEmbeddedNUL(request.SatelliteID, "satellite token"); err != nil {
			return err
		}
		satC := C.CString(request.SatelliteID)
		if satC == nil {
			return errors.New("sidereon: unable to allocate native satellite token")
		}
		allocated[i] = unsafe.Pointer(satC)
		cRequests[i].sat_id = satC
		for axis := range request.ReceiverECEF {
			cRequests[i].receiver_ecef_m[axis] = C.double(request.ReceiverECEF[axis])
		}
		cRequests[i].t_rx_j2000_s = C.double(request.TRxJ2000S)
	}
	return fn(&cRequests[0], count)
}

func withNativeMediaPredictOptionsC(options *NativeMediaPredictOptions, ionexPtr *C.SidereonIonex, fn func(*C.SidereonMediaPredictOptionsV1) error) error {
	if options == nil {
		return fn(nil)
	}
	mem, err := checkedNativeMalloc(1, unsafe.Sizeof(C.SidereonMediaPredictOptionsV1{}))
	if err != nil {
		return err
	}
	defer C.free(mem)
	ptr := (*C.SidereonMediaPredictOptionsV1)(mem)
	*ptr = mediaPredictOptionsToC(*options, ionexPtr)
	return fn(ptr)
}

func predictMediaBatchExec(requests []NativePredictRequest, options *NativeMediaPredictOptions, ionexPtr *C.SidereonIonex, call func(*C.SidereonPredictRequest, C.size_t, *C.SidereonMediaPredictOptionsV1, *C.SidereonMediaPredictedObservables, *C.bool) uint32) ([]NativeMediaPredictedObservableRow, error) {
	for _, item := range []struct {
		count int
		size  uintptr
		name  string
	}{
		{len(requests), unsafe.Sizeof(C.SidereonMediaPredictedObservables{}), "media observable batch outputs"},
		{len(requests), unsafe.Sizeof(C.bool(false)), "media observable batch status flags"},
	} {
		if _, err := checkedNativeAllocationSize(item.count, item.size); err != nil {
			return nil, fmt.Errorf("sidereon: %s: %w", item.name, err)
		}
	}
	var result []NativeMediaPredictedObservableRow
	err := withPredictRequestsC(requests, func(reqPtr *C.SidereonPredictRequest, count C.size_t) error {
		return withNativeMediaPredictOptionsC(options, ionexPtr, func(optPtr *C.SidereonMediaPredictOptionsV1) error {
			values := make([]C.SidereonMediaPredictedObservables, len(requests))
			okValues := make([]C.bool, len(requests))
			var valuePtr *C.SidereonMediaPredictedObservables
			var okPtr *C.bool
			if len(requests) != 0 {
				valuePtr = &values[0]
				okPtr = &okValues[0]
			}
			rowErrors, callErr := callObservableRows(func() uint32 {
				return call(reqPtr, count, optPtr, valuePtr, okPtr)
			}, len(requests))
			if callErr != nil {
				return callErr
			}
			result = make([]NativeMediaPredictedObservableRow, len(requests))
			for i := range values {
				result[i] = NativeMediaPredictedObservableRow{
					Observables: mediaPredictedObservablesFromC(values[i]),
					OK:          bool(okValues[i]),
				}
			}
			for i := range rowErrors {
				result[rowErrors[i].Index].Error = &rowErrors[i]
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *SP3) PredictObservablesBatchWithMedia(requests []NativePredictRequest, options *NativeMediaPredictOptions) ([]NativeMediaPredictedObservableRow, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	sp3Key := uintptr(unsafe.Pointer(s.handle))
	targets := []lockTarget{{key: sp3Key, lock: s.handle.with}}
	var ionexKey uintptr
	if mediaOptionsNeedIONEX(options) && options.IONEX != nil {
		if options.IONEX.handle == nil {
			return nil, ErrClosed
		}
		ionexKey = uintptr(unsafe.Pointer(options.IONEX.handle))
		targets = append(targets, lockTarget{key: ionexKey, lock: options.IONEX.handle.with})
	}
	var result []NativeMediaPredictedObservableRow
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		sp3Ptr := (*C.SidereonSp3)(resolved[sp3Key])
		var ionexPtr *C.SidereonIonex
		if ionexKey != 0 {
			ionexPtr = (*C.SidereonIonex)(resolved[ionexKey])
		}
		var execErr error
		result, execErr = predictMediaBatchExec(requests, options, ionexPtr, func(reqPtr *C.SidereonPredictRequest, count C.size_t, optPtr *C.SidereonMediaPredictOptionsV1, valuePtr *C.SidereonMediaPredictedObservables, okPtr *C.bool) uint32 {
			return uint32(C.sidereon_sp3_observables_batch_with_media(sp3Ptr, reqPtr, count, optPtr, valuePtr, okPtr))
		})
		return execErr
	})
	runtime.KeepAlive(s)
	runtime.KeepAlive(requests)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	return result, err
}

func (b *BroadcastEphemeris) PredictObservablesBatchWithMedia(requests []NativePredictRequest, options *NativeMediaPredictOptions) ([]NativeMediaPredictedObservableRow, error) {
	if b == nil || b.resource == nil {
		return nil, ErrClosed
	}
	bcastKey := uintptr(unsafe.Pointer(b.resource))
	targets := []lockTarget{{key: bcastKey, lock: b.resource.with}}
	var ionexKey uintptr
	if mediaOptionsNeedIONEX(options) && options.IONEX != nil {
		if options.IONEX.handle == nil {
			return nil, ErrClosed
		}
		ionexKey = uintptr(unsafe.Pointer(options.IONEX.handle))
		targets = append(targets, lockTarget{key: ionexKey, lock: options.IONEX.handle.with})
	}
	var result []NativeMediaPredictedObservableRow
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		bcastPtr := (*C.SidereonBroadcastEphemeris)(resolved[bcastKey])
		var ionexPtr *C.SidereonIonex
		if ionexKey != 0 {
			ionexPtr = (*C.SidereonIonex)(resolved[ionexKey])
		}
		var execErr error
		result, execErr = predictMediaBatchExec(requests, options, ionexPtr, func(reqPtr *C.SidereonPredictRequest, count C.size_t, optPtr *C.SidereonMediaPredictOptionsV1, valuePtr *C.SidereonMediaPredictedObservables, okPtr *C.bool) uint32 {
			return uint32(C.sidereon_broadcast_observables_batch_with_media(bcastPtr, reqPtr, count, optPtr, valuePtr, okPtr))
		})
		return execErr
	})
	runtime.KeepAlive(b)
	runtime.KeepAlive(requests)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	return result, err
}

func EphemerisSourcePredictObservablesBatch(src EphemerisSourceRef, requests []NativePredictRequest, options *NativeObservablesOptions) ([]NativePredictedObservableRow, error) {
	for _, item := range []struct {
		count int
		size  uintptr
		name  string
	}{
		{len(requests), unsafe.Sizeof(C.SidereonPredictedObservables{}), "ephemeris source observable batch outputs"},
		{len(requests), unsafe.Sizeof(C.bool(false)), "ephemeris source observable batch status flags"},
	} {
		if _, err := checkedNativeAllocationSize(item.count, item.size); err != nil {
			return nil, fmt.Errorf("sidereon: %s: %w", item.name, err)
		}
	}
	var result []NativePredictedObservableRow
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withPredictRequestsC(requests, func(reqPtr *C.SidereonPredictRequest, count C.size_t) error {
			var optionsMemory unsafe.Pointer
			var optionsPointer *C.SidereonObservablesOptions
			if options != nil {
				var err error
				optionsMemory, err = checkedNativeMalloc(1, unsafe.Sizeof(C.SidereonObservablesOptions{}))
				if err != nil {
					return err
				}
				defer C.free(optionsMemory)
				optionsPointer = (*C.SidereonObservablesOptions)(optionsMemory)
				*optionsPointer = cObservablesOptions(*options)
			}
			values := make([]C.SidereonPredictedObservables, len(requests))
			okValues := make([]C.bool, len(requests))
			var valuePtr *C.SidereonPredictedObservables
			var okPtr *C.bool
			if len(requests) != 0 {
				valuePtr = &values[0]
				okPtr = &okValues[0]
			}
			rowErrors, callErr := callObservableRows(func() uint32 {
				return uint32(C.sidereon_ephemeris_source_observables_batch(ref, reqPtr, count, optionsPointer, valuePtr, okPtr))
			}, len(requests))
			if callErr != nil {
				return callErr
			}
			result = make([]NativePredictedObservableRow, len(requests))
			for i := range values {
				result[i] = NativePredictedObservableRow{
					Observables: predictedObservablesFromC(values[i]),
					OK:          bool(okValues[i]),
				}
			}
			for i := range rowErrors {
				result[rowErrors[i].Index].Error = &rowErrors[i]
			}
			return nil
		})
	})
	runtime.KeepAlive(requests)
	return result, err
}

func EphemerisSourcePredictObservablesBatchWithMedia(src EphemerisSourceRef, requests []NativePredictRequest, options *NativeMediaPredictOptions) ([]NativeMediaPredictedObservableRow, error) {
	var extra []lockTarget
	var ionexKey uintptr
	if mediaOptionsNeedIONEX(options) && options.IONEX != nil {
		if options.IONEX.handle == nil {
			return nil, ErrClosed
		}
		ionexKey = uintptr(unsafe.Pointer(options.IONEX.handle))
		extra = append(extra, lockTarget{key: ionexKey, lock: options.IONEX.handle.with})
	}
	var result []NativeMediaPredictedObservableRow
	err := withEphemerisSourceRef(src, extra, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		var ionexPtr *C.SidereonIonex
		if ionexKey != 0 {
			ionexPtr = (*C.SidereonIonex)(resolved[ionexKey])
		}
		var execErr error
		result, execErr = predictMediaBatchExec(requests, options, ionexPtr, func(reqPtr *C.SidereonPredictRequest, count C.size_t, optPtr *C.SidereonMediaPredictOptionsV1, valuePtr *C.SidereonMediaPredictedObservables, okPtr *C.bool) uint32 {
			return uint32(C.sidereon_ephemeris_source_observables_batch_with_media(ref, reqPtr, count, optPtr, valuePtr, okPtr))
		})
		return execErr
	})
	runtime.KeepAlive(requests)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	return result, err
}
