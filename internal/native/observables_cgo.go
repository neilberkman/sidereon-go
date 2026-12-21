//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

type NativeObservablesOptions struct {
	CarrierHz         float64
	LightTime, Sagnac bool
}
type NativeEmissionMediaOptions struct {
	CarrierHz                                   float64
	MinElevationEnabled                         bool
	MinElevationRad                             float64
	TroposphereEnabled                          bool
	PressureHPA, TemperatureK, RelativeHumidity float64
	IONEX                                       *Ionex
	IONEXPolicyEnabled                          bool
	IONEXPolicy                                 IonexSlantPolicy
	// V2 selects the versioned batch, which reads the fields below.
	V2                                   bool
	TropoMappingModel                    uint32
	TropoVMF1Ah, TropoVMF1Aw             float64
	IonosphereKind                       uint32
	KlobucharAlpha, KlobucharBeta        [4]float64
	GalileoNeQuickAI0, GalileoNeQuickAI1 float64
	GalileoNeQuickAI2                    float64
}
type NativeEmissionMediaRow struct {
	Position                [3]float64
	HasPosition             bool
	ClockS                  float64
	HasClock                bool
	IonosphereSlantDelayM   float64
	HasIonosphereSlantDelay bool
	TroposphereDelayM       float64
	HasTroposphereDelay     bool
	Status                  uint32
	ResultStatus            uint32
	Error                   *NativeObservableRowError
}

// NativeObservableRowError is a detached typed failure retained for one batch row.
type NativeObservableRowError struct {
	Index       uint64
	Status      uint32
	Payload     []byte
	Engine      *EngineError
	DecodeError error
}

// callObservableRows invokes one observable producer and snapshots its thread-local row errors before leaving the OS thread.
func callObservableRows(fn func() uint32, rowCount int) ([]NativeObservableRowError, error) {
	var rows []NativeObservableRowError
	err := withCThreadError(func() error {
		if err := statusErrorLocked(fn()); err != nil {
			return err
		}
		var snapshot *C.SidereonObservableRowErrors
		if err := statusErrorLocked(uint32(C.sidereon_observable_row_errors_snapshot(&snapshot))); err != nil {
			return err
		}
		if snapshot == nil {
			return errors.New("sidereon: native observable row error snapshot is null")
		}
		defer C.sidereon_observable_row_errors_free(snapshot)
		var count C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_observable_row_errors_count(snapshot, &count))); err != nil {
			return err
		}
		n, err := sizeTToInt(count, "observable row error count")
		if err != nil {
			return err
		}
		rows = make([]NativeObservableRowError, n)
		seen := make(map[uint64]struct{}, n)
		for i := range rows {
			index, err := cSize(i, "observable row error index")
			if err != nil {
				return err
			}
			var info C.SidereonObservableRowErrorInfo
			if err := statusErrorLocked(uint32(C.sidereon_observable_row_errors_info(snapshot, index, &info))); err != nil {
				return err
			}
			rowIndex := uint64(info.row_index)
			if rowIndex >= uint64(rowCount) {
				return errors.New("sidereon: native observable row error index exceeds batch length")
			}
			if _, ok := seen[rowIndex]; ok {
				return errors.New("sidereon: duplicate native observable row error index")
			}
			seen[rowIndex] = struct{}{}
			payload, err := copyNativeBytes("observable row error payload", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_observable_row_errors_payload(snapshot, index, out, length, written, required)
			})
			if err != nil {
				return err
			}
			want, err := sizeTToInt(info.payload_len, "observable row error payload length")
			if err != nil {
				return err
			}
			if len(payload) != want {
				return errors.New("sidereon: native observable row error payload length changed during copy")
			}
			engine, decodeErr := DecodeSchema1EnginePayload(EngineErrorFamilyObservables, payload)
			rows[i] = NativeObservableRowError{Index: rowIndex, Status: uint32(info.status), Payload: payload, Engine: engine, DecodeError: decodeErr}
		}
		return nil
	})
	return rows, err
}

func attachObservableRowErrors(rows []NativeObservableStateRow, errors []NativeObservableRowError) error {
	for i := range errors {
		rows[errors[i].Index].Error = &errors[i]
	}
	return nil
}

func ObservablesOptionsInit() (NativeObservablesOptions, error) {
	var v C.SidereonObservablesOptions
	err := callStatus(func() uint32 { return C.sidereon_observables_options_init(&v) })
	return NativeObservablesOptions{CarrierHz: float64(v.carrier_hz), LightTime: bool(v.light_time), Sagnac: bool(v.sagnac)}, err
}
func EmissionMediaOptionsInit() (NativeEmissionMediaOptions, error) {
	var v C.SidereonEmissionMediaOptions
	err := callStatus(func() uint32 { return C.sidereon_emission_media_options_init(&v) })
	return NativeEmissionMediaOptions{CarrierHz: float64(v.carrier_hz), MinElevationEnabled: bool(v.min_elevation_enabled), MinElevationRad: float64(v.min_elevation_rad), TroposphereEnabled: bool(v.troposphere_enabled), PressureHPA: float64(v.met.pressure_hpa), TemperatureK: float64(v.met.temperature_k), RelativeHumidity: float64(v.met.relative_humidity)}, err
}

// EmissionMediaOptionsV2Init returns the defaults of the versioned options,
// which add troposphere mapping and broadcast ionosphere models.
func EmissionMediaOptionsV2Init() (NativeEmissionMediaOptions, error) {
	var v C.SidereonEmissionMediaOptionsV2
	err := callStatus(func() uint32 { return C.sidereon_emission_media_options_v2_init(&v) })
	out := NativeEmissionMediaOptions{CarrierHz: float64(v.carrier_hz), MinElevationEnabled: bool(v.min_elevation_enabled), MinElevationRad: float64(v.min_elevation_rad), TroposphereEnabled: bool(v.troposphere_enabled), PressureHPA: float64(v.met.pressure_hpa), TemperatureK: float64(v.met.temperature_k), RelativeHumidity: float64(v.met.relative_humidity), IONEXPolicy: ionexPolicyFromC(v.ionex_policy), TropoMappingModel: uint32(v.tropo_mapping_model), TropoVMF1Ah: float64(v.tropo_vmf1_ah), TropoVMF1Aw: float64(v.tropo_vmf1_aw), IonosphereKind: uint32(v.ionosphere_kind), GalileoNeQuickAI0: float64(v.galileo_nequick_ai0), GalileoNeQuickAI1: float64(v.galileo_nequick_ai1), GalileoNeQuickAI2: float64(v.galileo_nequick_ai2)}
	for i := 0; i < 4; i++ {
		out.KlobucharAlpha[i] = float64(v.klobuchar_alpha[i])
		out.KlobucharBeta[i] = float64(v.klobuchar_beta[i])
	}
	return out, err
}

func ionexPolicyFromC(v C.SidereonIonexSlantPolicy) IonexSlantPolicy {
	return IonexSlantPolicy{Coverage: uint32(v.coverage), MissingNodes: uint32(v.missing_nodes), Mapping: uint32(v.mapping)}
}

func cEmissionV2(v NativeEmissionMediaOptions, ionex *C.SidereonIonex) C.SidereonEmissionMediaOptionsV2 {
	out := C.SidereonEmissionMediaOptionsV2{abi_version: C.SIDEREON_EMISSION_MEDIA_OPTIONS_V2_ABI, carrier_hz: C.double(v.CarrierHz), min_elevation_enabled: C.bool(v.MinElevationEnabled), min_elevation_rad: C.double(v.MinElevationRad), troposphere_enabled: C.bool(v.TroposphereEnabled), met: C.SidereonMet{pressure_hpa: C.double(v.PressureHPA), temperature_k: C.double(v.TemperatureK), relative_humidity: C.double(v.RelativeHumidity)}, tropo_mapping_model: C.uint32_t(v.TropoMappingModel), tropo_vmf1_ah: C.double(v.TropoVMF1Ah), tropo_vmf1_aw: C.double(v.TropoVMF1Aw), ionosphere_kind: C.uint32_t(v.IonosphereKind), galileo_nequick_ai0: C.double(v.GalileoNeQuickAI0), galileo_nequick_ai1: C.double(v.GalileoNeQuickAI1), galileo_nequick_ai2: C.double(v.GalileoNeQuickAI2), ionex: ionex, ionex_policy: ionexPolicyToC(v.IONEXPolicy)}
	for i := 0; i < 4; i++ {
		out.klobuchar_alpha[i] = C.double(v.KlobucharAlpha[i])
		out.klobuchar_beta[i] = C.double(v.KlobucharBeta[i])
	}
	return out
}

func MissingObservablePosition() ([3]float64, error) {
	var v [3]C.double
	err := callStatus(func() uint32 { return C.sidereon_observable_state_missing_position_ecef_m(&v[0], 3) })
	var out [3]float64
	for i := range out {
		out[i] = float64(v[i])
	}
	return out, err
}
func cEmission(v NativeEmissionMediaOptions, ionex *C.SidereonIonex) C.SidereonEmissionMediaOptions {
	out := C.SidereonEmissionMediaOptions{carrier_hz: C.double(v.CarrierHz), min_elevation_enabled: C.bool(v.MinElevationEnabled), min_elevation_rad: C.double(v.MinElevationRad), troposphere_enabled: C.bool(v.TroposphereEnabled), met: C.SidereonMet{pressure_hpa: C.double(v.PressureHPA), temperature_k: C.double(v.TemperatureK), relative_humidity: C.double(v.RelativeHumidity)}}
	out.ionex = ionex
	if ionex != nil && v.IONEXPolicyEnabled {
		out.ionex_policy_enabled = true
		out.ionex_policy = ionexPolicyToC(v.IONEXPolicy)
	}
	return out
}

func emissionBatchWith(primaryKey uintptr, withHandle func(func(unsafe.Pointer) error) error, satellites []string, epochs []float64, receiver [3]float64, opt *NativeEmissionMediaOptions, broadcast bool) ([]NativeEmissionMediaRow, error) {
	if len(satellites) != len(epochs) {
		return nil, errors.New("sidereon: satellites and epochs have different lengths")
	}
	targets := []lockTarget{{key: primaryKey, lock: withHandle}}
	var ionexKey uintptr
	if opt != nil {
		if !opt.V2 && opt.IONEXPolicyEnabled && opt.IONEX == nil {
			return nil, invalidArgument("emission-media IONEX policy requires an IONEX product")
		}
		if opt.IONEX != nil {
			if opt.IONEX.handle == nil {
				return nil, ErrClosed
			}
			ionexKey = uintptr(unsafe.Pointer(opt.IONEX.handle))
			targets = append(targets, lockTarget{key: ionexKey, lock: opt.IONEX.handle.with})
		}
	}
	var result []NativeEmissionMediaRow
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		bp := resolved[primaryKey]
		var ionexPtr *C.SidereonIonex
		if ionexKey != 0 {
			ionexPtr = (*C.SidereonIonex)(resolved[ionexKey])
		}
		var optMemory unsafe.Pointer
		var opp *C.SidereonEmissionMediaOptions
		var oppV2 *C.SidereonEmissionMediaOptionsV2
		if opt != nil && opt.V2 {
			var allocationErr error
			optMemory, allocationErr = checkedNativeMalloc(1, unsafe.Sizeof(C.SidereonEmissionMediaOptionsV2{}))
			if allocationErr != nil {
				return allocationErr
			}
			defer C.free(optMemory)
			oppV2 = (*C.SidereonEmissionMediaOptionsV2)(optMemory)
			*oppV2 = cEmissionV2(*opt, ionexPtr)
		} else if opt != nil {
			var allocationErr error
			optMemory, allocationErr = checkedNativeMalloc(1, unsafe.Sizeof(C.SidereonEmissionMediaOptions{}))
			if allocationErr != nil {
				return allocationErr
			}
			defer C.free(optMemory)
			opp = (*C.SidereonEmissionMediaOptions)(optMemory)
			*opp = cEmission(*opt, ionexPtr)
		}
		var satMem, epochMem unsafe.Pointer
		n := len(satellites)
		nativeCount, err := checkedNativeSize(n)
		if err != nil {
			return err
		}
		if n > 0 {
			satSize, err := checkedNativeAllocationSize(n, unsafe.Sizeof((*C.char)(nil)))
			if err != nil {
				return err
			}
			satMem = C.malloc(C.size_t(satSize))
			if satMem == nil {
				return errors.New("sidereon: unable to allocate native satellite pointers")
			}
			defer C.free(satMem)
			epochSize, err := checkedNativeAllocationSize(n, unsafe.Sizeof(C.double(0)))
			if err != nil {
				return err
			}
			epochMem = C.malloc(C.size_t(epochSize))
			if epochMem == nil {
				return errors.New("sidereon: unable to allocate native epochs")
			}
			defer C.free(epochMem)
		}
		satPtrs := unsafe.Slice((**C.char)(satMem), n)
		epochPtrs := unsafe.Slice((*C.double)(epochMem), n)
		allocated := make([]unsafe.Pointer, n)
		defer func() {
			for _, p := range allocated {
				if p != nil {
					C.free(p)
				}
			}
		}()
		for i, s := range satellites {
			if e := rejectEmbeddedNUL(s, "satellite token"); e != nil {
				return e
			}
			p := C.CString(s)
			if p == nil {
				return errors.New("sidereon: unable to allocate native satellite token")
			}
			allocated[i] = unsafe.Pointer(p)
			satPtrs[i] = p
			epochPtrs[i] = C.double(epochs[i])
		}
		var posMem, clockMem, ionoMem, tropoMem, hasPosMem, hasClockMem, hasIonoMem, hasTropoMem, statusMem, resultStatusMem unsafe.Pointer
		outputMemory := make([]unsafe.Pointer, 0, 10)
		defer func() {
			for _, pointer := range outputMemory {
				C.free(pointer)
			}
		}()
		if n > 0 {
			var err error
			if posMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.double(0))*3); err != nil {
				return err
			}
			outputMemory = append(outputMemory, posMem)
			if clockMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.double(0))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, clockMem)
			if ionoMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.double(0))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, ionoMem)
			if tropoMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.double(0))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, tropoMem)
			if hasPosMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.bool(false))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, hasPosMem)
			if hasClockMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.bool(false))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, hasClockMem)
			if hasIonoMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.bool(false))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, hasIonoMem)
			if hasTropoMem, err = checkedNativeMalloc(n, unsafe.Sizeof(C.bool(false))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, hasTropoMem)
			if statusMem, err = checkedNativeMalloc(n, unsafe.Sizeof(uint32(0))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, statusMem)
			if resultStatusMem, err = checkedNativeMalloc(n, unsafe.Sizeof(uint32(0))); err != nil {
				return err
			}
			outputMemory = append(outputMemory, resultStatusMem)
		}
		if n > 0 && (posMem == nil || clockMem == nil || ionoMem == nil || tropoMem == nil || hasPosMem == nil || hasClockMem == nil || hasIonoMem == nil || hasTropoMem == nil || statusMem == nil || resultStatusMem == nil) {
			return errors.New("sidereon: unable to allocate native emission output")
		}
		receiverMemory, allocationErr := checkedNativeMalloc(3, unsafe.Sizeof(C.double(0)))
		if allocationErr != nil {
			return allocationErr
		}
		defer C.free(receiverMemory)
		receiverValues := unsafe.Slice((*C.double)(receiverMemory), 3)
		for i := range receiverValues {
			receiverValues[i] = C.double(receiver[i])
		}
		var status C.enum_SidereonStatus
		rowErrors, callErr := callObservableRows(func() uint32 {
			if broadcast && oppV2 != nil {
				status = C.sidereon_broadcast_emission_media_batch_at_j2000_s_v2((*C.SidereonBroadcastEphemeris)(bp), (**C.char)(satMem), (*C.double)(epochMem), nativeCount, (*C.double)(receiverMemory), oppV2, (*C.double)(posMem), (*C.bool)(hasPosMem), (*C.double)(clockMem), (*C.bool)(hasClockMem), (*C.double)(ionoMem), (*C.bool)(hasIonoMem), (*C.double)(tropoMem), (*C.bool)(hasTropoMem), (*C.enum_SidereonEmissionMediaStatus)(statusMem), (*C.enum_SidereonStatus)(resultStatusMem))
			} else if oppV2 != nil {
				status = C.sidereon_sp3_emission_media_batch_at_j2000_s_v2((*C.SidereonSp3)(bp), (**C.char)(satMem), (*C.double)(epochMem), nativeCount, (*C.double)(receiverMemory), oppV2, (*C.double)(posMem), (*C.bool)(hasPosMem), (*C.double)(clockMem), (*C.bool)(hasClockMem), (*C.double)(ionoMem), (*C.bool)(hasIonoMem), (*C.double)(tropoMem), (*C.bool)(hasTropoMem), (*C.enum_SidereonEmissionMediaStatus)(statusMem), (*C.enum_SidereonStatus)(resultStatusMem))
			} else if broadcast {
				status = C.sidereon_broadcast_emission_media_batch_at_j2000_s((*C.SidereonBroadcastEphemeris)(bp), (**C.char)(satMem), (*C.double)(epochMem), nativeCount, (*C.double)(receiverMemory), opp, (*C.double)(posMem), (*C.bool)(hasPosMem), (*C.double)(clockMem), (*C.bool)(hasClockMem), (*C.double)(ionoMem), (*C.bool)(hasIonoMem), (*C.double)(tropoMem), (*C.bool)(hasTropoMem), (*C.enum_SidereonEmissionMediaStatus)(statusMem), (*C.enum_SidereonStatus)(resultStatusMem))
			} else {
				status = C.sidereon_sp3_emission_media_batch_at_j2000_s((*C.SidereonSp3)(bp), (**C.char)(satMem), (*C.double)(epochMem), nativeCount, (*C.double)(receiverMemory), opp, (*C.double)(posMem), (*C.bool)(hasPosMem), (*C.double)(clockMem), (*C.bool)(hasClockMem), (*C.double)(ionoMem), (*C.bool)(hasIonoMem), (*C.double)(tropoMem), (*C.bool)(hasTropoMem), (*C.enum_SidereonEmissionMediaStatus)(statusMem), (*C.enum_SidereonStatus)(resultStatusMem))
			}
			return uint32(status)
		}, n)
		if callErr != nil {
			return callErr
		}
		result = make([]NativeEmissionMediaRow, n)
		positionCount, err := checkedNativeProduct(n, 3, "emission-media position")
		if err != nil {
			return err
		}
		pv := unsafe.Slice((*C.double)(posMem), positionCount)
		cv := unsafe.Slice((*C.double)(clockMem), n)
		iv := unsafe.Slice((*C.double)(ionoMem), n)
		tv := unsafe.Slice((*C.double)(tropoMem), n)
		pp := unsafe.Slice((*C.bool)(hasPosMem), n)
		pc := unsafe.Slice((*C.bool)(hasClockMem), n)
		pi := unsafe.Slice((*C.bool)(hasIonoMem), n)
		pt := unsafe.Slice((*C.bool)(hasTropoMem), n)
		ps := unsafe.Slice((*uint32)(statusMem), n)
		pr := unsafe.Slice((*uint32)(resultStatusMem), n)
		for i := range result {
			for j := 0; j < 3; j++ {
				result[i].Position[j] = float64(pv[i*3+j])
			}
			result[i].HasPosition = bool(pp[i])
			result[i].ClockS = float64(cv[i])
			result[i].HasClock = bool(pc[i])
			result[i].IonosphereSlantDelayM = float64(iv[i])
			result[i].HasIonosphereSlantDelay = bool(pi[i])
			result[i].TroposphereDelayM = float64(tv[i])
			result[i].HasTroposphereDelay = bool(pt[i])
			if e := validateEmissionMediaStatusValue(ps[i]); e != nil {
				return e
			}
			result[i].Status = ps[i]
			result[i].ResultStatus = pr[i]
		}
		for i := range rowErrors {
			result[rowErrors[i].Index].Error = &rowErrors[i]
		}
		return nil
	})
	runtime.KeepAlive(satellites)
	runtime.KeepAlive(epochs)
	if opt != nil {
		runtime.KeepAlive(opt.IONEX)
	}
	return result, err
}

func checkedNativeMalloc(count int, elementSize uintptr) (unsafe.Pointer, error) {
	size, err := checkedNativeAllocationSize(count, elementSize)
	if err != nil {
		return nil, err
	}
	if size == 0 {
		return nil, nil
	}
	pointer := C.malloc(C.size_t(size))
	if pointer == nil {
		return nil, errors.New("sidereon: unable to allocate native emission output")
	}
	return pointer, nil
}

func emissionBatch(b *BroadcastEphemeris, satellites []string, epochs []float64, receiver [3]float64, opt *NativeEmissionMediaOptions) ([]NativeEmissionMediaRow, error) {
	if b == nil || b.resource == nil {
		return nil, ErrClosed
	}
	return emissionBatchWith(uintptr(unsafe.Pointer(b.resource)), b.resource.with, satellites, epochs, receiver, opt, true)
}

func (s *SP3) EmissionBatch(satellites []string, epochs []float64, receiver [3]float64, opt *NativeEmissionMediaOptions) ([]NativeEmissionMediaRow, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return emissionBatchWith(uintptr(unsafe.Pointer(s.handle)), s.handle.with, satellites, epochs, receiver, opt, false)
}
func (b *BroadcastEphemeris) EmissionBatch(satellites []string, epochs []float64, receiver [3]float64, opt *NativeEmissionMediaOptions) ([]NativeEmissionMediaRow, error) {
	return emissionBatch(b, satellites, epochs, receiver, opt)
}
