//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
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
func checkedNativeMalloc(count int, elementSize uintptr) (unsafe.Pointer, error) {
	size, err := checkedNativeAllocationSize(count, elementSize)
	if err != nil {
		return nil, err
	}
	if size == 0 {
		return nil, nil
	}
	pointer := C.calloc(1, C.size_t(size))
	if pointer == nil {
		return nil, errors.New("sidereon: unable to allocate native emission output")
	}
	return pointer, nil
}
