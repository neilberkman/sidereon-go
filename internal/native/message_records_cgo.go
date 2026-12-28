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

func messageSnapshot(handle *positioningHandle, call func(unsafe.Pointer, *C.uint8_t, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) (data []byte, err error) {
	err = handle.with(func(pointer unsafe.Pointer) (err error) {
		data, err = copyNativeBytes("message JSON", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return call(pointer, out, length, written, required)
		})
		return err
	})
	runtime.KeepAlive(handle)
	return data, err
}

// SnapshotJSON copies the complete CDM as JSON.
func (m *Cdm) SnapshotJSON() ([]byte, error) {
	return messageSnapshot(m.handle, func(pointer unsafe.Pointer, out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_cdm_snapshot_json((*C.SidereonCdm)(pointer), out, length, written, required)
	})
}

// CdmFromSnapshotJSON makes a CDM from JSON.
func CdmFromSnapshotJSON(data []byte) (*Cdm, error) {
	text, length := bytePointer(data)
	handle, err := ownedHandle("CDM from values", func(pointer unsafe.Pointer) { C.sidereon_cdm_free((*C.SidereonCdm)(pointer)) }, func(out **C.SidereonCdm) C.enum_SidereonStatus {
		return C.sidereon_cdm_from_snapshot_json(text, length, out)
	})
	if err != nil {
		return nil, err
	}
	return &Cdm{handle: handle}, nil
}

// SnapshotJSON copies the complete OEM as JSON.
func (m *OEM) SnapshotJSON() ([]byte, error) {
	return messageSnapshot(m.handle, func(pointer unsafe.Pointer, out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_oem_snapshot_json((*C.SidereonOem)(pointer), out, length, written, required)
	})
}

// OEMFromSnapshotJSON makes a OEM from JSON.
func OEMFromSnapshotJSON(data []byte) (*OEM, error) {
	text, length := bytePointer(data)
	handle, err := ownedHandle("OEM from values", func(pointer unsafe.Pointer) { C.sidereon_oem_free((*C.SidereonOem)(pointer)) }, func(out **C.SidereonOem) C.enum_SidereonStatus {
		return C.sidereon_oem_from_snapshot_json(text, length, out)
	})
	if err != nil {
		return nil, err
	}
	return &OEM{handle: handle}, nil
}

// SnapshotJSON copies the complete OPM as JSON.
func (m *OPM) SnapshotJSON() ([]byte, error) {
	return messageSnapshot(m.handle, func(pointer unsafe.Pointer, out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_opm_snapshot_json((*C.SidereonOpm)(pointer), out, length, written, required)
	})
}

// OPMFromSnapshotJSON makes a OPM from JSON.
func OPMFromSnapshotJSON(data []byte) (*OPM, error) {
	text, length := bytePointer(data)
	handle, err := ownedHandle("OPM from values", func(pointer unsafe.Pointer) { C.sidereon_opm_free((*C.SidereonOpm)(pointer)) }, func(out **C.SidereonOpm) C.enum_SidereonStatus {
		return C.sidereon_opm_from_snapshot_json(text, length, out)
	})
	if err != nil {
		return nil, err
	}
	return &OPM{handle: handle}, nil
}

// RelativeState reads the relative state of the CDM.
func (m *Cdm) RelativeState() (CDMRelativeState, error) {
	var raw C.SidereonCdmRelativeState
	err := m.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_cdm_relative_state((*C.SidereonCdm)(pointer), &raw) })
	})
	runtime.KeepAlive(m)
	return CDMRelativeState{
		MissDistanceM: float64(raw.miss_distance_m), RelativeSpeedMPerS: float64(raw.relative_speed_m_s),
		PositionRTNM: vector3FromC(raw.position_rtn_m), VelocityRTNMPerS: vector3FromC(raw.velocity_rtn_m_s),
	}, err
}

func messageStateFromC(raw C.SidereonOrbitMessageState) OrbitMessageState {
	return OrbitMessageState{
		PositionKm: vector3FromC(raw.position_km), VelocityKmPerS: vector3FromC(raw.velocity_km_s),
		HasAcceleration: bool(raw.has_acceleration), AccelerationKmPerS2: vector3FromC(raw.acceleration_km_s2),
	}
}

func matrix6FromC(raw C.SidereonCovarianceMatrix6) (out [6][6]float64) {
	for i, row := range raw.values {
		for j, value := range row {
			out[i][j] = float64(value)
		}
	}
	return out
}

// SegmentStates copies the states of a segment.
func (o *OEM) SegmentStates(segment int) ([]OrbitMessageState, error) {
	index, err := cSize(segment, "OEM segment")
	if err != nil {
		return nil, err
	}
	var states []OrbitMessageState
	err = o.handle.with(func(pointer unsafe.Pointer) error {
		rows, err := orbitReadRows("OEM states", func(out *C.SidereonOrbitMessageState, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_oem_segment_states((*C.SidereonOem)(pointer), index, out, length, written, required)
		})
		states = orbitMap(rows, messageStateFromC)
		return err
	})
	runtime.KeepAlive(o)
	return states, err
}

// SegmentCovariances copies the covariances of a segment.
func (o *OEM) SegmentCovariances(segment int) ([][6][6]float64, error) {
	index, err := cSize(segment, "OEM segment")
	if err != nil {
		return nil, err
	}
	var covariances [][6][6]float64
	err = o.handle.with(func(pointer unsafe.Pointer) error {
		rows, err := orbitReadRows("OEM covariances", func(out *C.SidereonCovarianceMatrix6, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_oem_segment_covariances((*C.SidereonOem)(pointer), index, out, length, written, required)
		})
		covariances = orbitMap(rows, matrix6FromC)
		return err
	})
	runtime.KeepAlive(o)
	return covariances, err
}

// State reads the state of the OPM.
func (o *OPM) State() (OrbitMessageState, error) {
	var raw C.SidereonOrbitMessageState
	err := o.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_opm_state((*C.SidereonOpm)(pointer), &raw) })
	})
	runtime.KeepAlive(o)
	return messageStateFromC(raw), err
}

// Covariance reads the covariance of the OPM and whether the message has one.
func (o *OPM) Covariance() ([6][6]float64, bool, error) {
	var raw C.SidereonCovarianceMatrix6
	var present C.bool
	err := o.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_opm_covariance((*C.SidereonOpm)(pointer), &present, &raw)
		})
	})
	runtime.KeepAlive(o)
	return matrix6FromC(raw), bool(present), err
}
