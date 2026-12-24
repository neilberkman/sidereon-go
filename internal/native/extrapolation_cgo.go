//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// #include "sidereon.h"
import "C"

import (
	"runtime"
	"unsafe"
)

func setExtrapolation(handle *positioningHandle, call func(unsafe.Pointer) C.enum_SidereonStatus) error {
	if handle == nil {
		return ErrClosed
	}
	return handle.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 { return uint32(call(pointer)) })
	})
}

func (s *SP3) SetExtrapolation(extrapolate bool) error {
	if s == nil {
		return ErrClosed
	}
	err := setExtrapolation(s.handle, func(pointer unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_sp3_set_extrapolation((*C.SidereonSp3)(pointer), C.bool(extrapolate))
	})
	runtime.KeepAlive(s)
	return err
}

func (s *PreciseEphemerisSamples) SetExtrapolation(extrapolate bool) error {
	if s == nil {
		return ErrClosed
	}
	err := setExtrapolation(s.handle, func(pointer unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_precise_ephemeris_samples_set_extrapolation((*C.SidereonPreciseEphemerisSamples)(pointer), C.bool(extrapolate))
	})
	runtime.KeepAlive(s)
	return err
}

func (s *PreciseEphemerisInterpolant) SetExtrapolation(extrapolate bool) error {
	if s == nil {
		return ErrClosed
	}
	err := setExtrapolation(s.handle, func(pointer unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_precise_ephemeris_interpolant_set_extrapolation((*C.SidereonPreciseEphemerisInterpolant)(pointer), C.bool(extrapolate))
	})
	runtime.KeepAlive(s)
	return err
}

func (s *PreciseInterpolantArtifact) SetExtrapolation(extrapolate bool) error {
	if s == nil {
		return ErrClosed
	}
	err := setExtrapolation(s.handle, func(pointer unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_precise_interpolant_artifact_set_extrapolation((*C.SidereonPreciseInterpolantArtifact)(pointer), C.bool(extrapolate))
	})
	runtime.KeepAlive(s)
	return err
}

func EphemerisExtrapolatesAtJ2000S(source EphemerisSourceRef, satellite string, tJ2000S float64) (bool, error) {
	var out C.bool
	err := withEphemerisSourceRef(source, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(token *C.char) uint32 {
			return uint32(C.sidereon_ephemeris_extrapolates_at_j2000_s(ref, token, C.double(tJ2000S), &out))
		})
	})
	return bool(out), err
}

func sppExtrapolatedSatellitesLocked(solution *C.SidereonSppSolution) ([]string, error) {
	return extrapolatedSatellites(copyNativeTokensLocked("SPP extrapolated satellite IDs", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_spp_solution_extrapolated_sat_ids(solution, out, length, written, required)
	}))
}

func velocityExtrapolatedSatellitesLocked(solution *C.SidereonVelocitySolution) ([]string, error) {
	return extrapolatedSatellites(copyNativeTokensLocked("velocity extrapolated satellite IDs", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_velocity_solution_extrapolated_sat_ids(solution, out, length, written, required)
	}))
}

// extrapolatedSatellites returns nil for no satellite.
func extrapolatedSatellites(satellites []string, err error) ([]string, error) {
	if len(satellites) == 0 {
		return nil, err
	}
	return satellites, err
}

func (s *VelocitySolution) ExtrapolatedSatelliteIDs() ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []string
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() (err error) {
			result, err = velocityExtrapolatedSatellitesLocked((*C.SidereonVelocitySolution)(pointer))
			return err
		})
	})
	runtime.KeepAlive(s)
	return result, err
}
