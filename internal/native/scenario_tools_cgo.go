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

// withScenarioSource runs call with the ephemeris source, NULL for nil, and with the
// ionosphere product, NULL for nil.
func withScenarioSource(source *EphemerisSourceRef, ionex *Ionex, call func(*C.SidereonEphemerisSourceRef, *C.SidereonIonex) error) error {
	var inputs []nativeHandleInput
	if ionex != nil {
		inputs = append(inputs, nativeHandleInput{positioning: ionex.handle})
	}
	run := func(ref *C.SidereonEphemerisSourceRef, pointers []unsafe.Pointer) error {
		var product *C.SidereonIonex
		if ionex != nil {
			product = (*C.SidereonIonex)(pointers[0])
		}
		return call(ref, product)
	}
	var err error
	if source == nil {
		err = withNativeHandles(inputs, func(pointers []unsafe.Pointer) error { return run(nil, pointers) })
	} else {
		err = withSourceAndHandles(*source, inputs, run)
	}
	runtime.KeepAlive(ionex)
	return err
}

func ScenarioSimulateJSONWithSource(data []byte, source *EphemerisSourceRef, ionex *Ionex, maxEpochs uint64) (*ScenarioSimulation, error) {
	input, length := bytePointer(data)
	var handle *positioningHandle
	err := withScenarioSource(source, ionex, func(ref *C.SidereonEphemerisSourceRef, product *C.SidereonIonex) error {
		var err error
		handle, err = ownedHandle("scenario simulation", releaseScenarioSimulation, func(out **C.SidereonScenarioSimulation) C.enum_SidereonStatus {
			return C.sidereon_scenario_simulate_json_with_source(input, length, ref, product, C.uint64_t(maxEpochs), out)
		})
		return err
	})
	runtime.KeepAlive(data)
	if err != nil {
		if handle != nil {
			_ = handle.close()
		}
		return nil, err
	}
	return &ScenarioSimulation{handle: handle}, nil
}

func ScenarioSourceFingerprint(data []byte, source EphemerisSourceRef, ionex *Ionex, maxEpochs uint64) (text string, err error) {
	input, length := bytePointer(data)
	err = withScenarioSource(&source, ionex, func(ref *C.SidereonEphemerisSourceRef, product *C.SidereonIonex) error {
		var err error
		text, err = orbitText("digest of a source", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_scenario_source_fingerprint(input, length, ref, product, C.uint64_t(maxEpochs), out, n, w, r)
		})
		return err
	})
	runtime.KeepAlive(data)
	return text, err
}

func (product *Ionex) ContentFingerprint() (text string, err error) {
	if product == nil {
		return "", ErrClosed
	}
	err = product.handle.with(func(pointer unsafe.Pointer) error {
		var err error
		text, err = orbitText("digest of an IONEX product", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ionex_content_fingerprint((*C.SidereonIonex)(pointer), out, n, w, r)
		})
		return err
	})
	runtime.KeepAlive(product)
	return text, err
}

func ScenarioValidateJSON(data []byte) error {
	input, length := bytePointer(data)
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_scenario_validate_json(input, length) })
	runtime.KeepAlive(data)
	return err
}

func ScenarioEpochsFromJSON(data []byte, maxEpochs uint64) ([]float64, error) {
	input, length := bytePointer(data)
	rows, err := orbitReadRows("scenario epochs", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_scenario_epochs_from_json(input, length, C.uint64_t(maxEpochs), out, n, w, r)
	})
	runtime.KeepAlive(data)
	return doublesFromC(rows), err
}

func ScenarioSatellitesFromJSON(data []byte) ([]string, error) {
	input, length := bytePointer(data)
	rows, err := orbitReadRows("scenario satellites", func(out *C.SidereonSatelliteToken, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_scenario_satellites_from_json(input, length, out, n, w, r)
	})
	runtime.KeepAlive(data)
	return tokensFromC(rows), err
}

func (s *ScenarioSimulation) with(call func(*C.SidereonScenarioSimulation) error) error {
	if s == nil {
		return ErrClosed
	}
	err := s.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonScenarioSimulation)(pointer)) })
	runtime.KeepAlive(s)
	return err
}

func (s *ScenarioSimulation) EpochPseudoranges(epochIndex int) (values []NativeRinexObsPseudorange, err error) {
	index, err := cSize(epochIndex, "epoch_index")
	if err != nil {
		return nil, err
	}
	err = s.with(func(simulation *C.SidereonScenarioSimulation) error {
		rows, err := orbitReadRows("scenario pseudoranges", func(out *C.SidereonRinexObsPseudorange, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_scenario_epoch_pseudoranges(simulation, index, out, n, w, r)
		})
		values = orbitMap(rows, func(row C.SidereonRinexObsPseudorange) NativeRinexObsPseudorange {
			return NativeRinexObsPseudorange{SatelliteID: tokenFromC(row.sat_id), PseudorangeM: float64(row.pseudorange_m)}
		})
		return err
	})
	return values, err
}

func (s *ScenarioSimulation) RINEXObservation() (*RinexObs, error) {
	var pointer *C.SidereonRinexObs
	err := s.with(func(simulation *C.SidereonScenarioSimulation) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_scenario_to_rinex_obs(simulation, &pointer) })
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_rinex_obs_free(pointer) })
		}
		return nil, err
	}
	return newRinexObs(pointer)
}
