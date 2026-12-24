//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

type Sp3OrbitLimits struct {
	ID                string
	MinSemiMajorAxisM float64
	MaxEccentricity   float64
}

// Sp3OrbitResidualTolerance holds the constants of the tolerance that follows
// the orbit.
type Sp3OrbitResidualTolerance struct {
	BaseM, BoundFactor, MaximumM float64
	Limits                       []Sp3OrbitLimits
	BuiltInLimits                bool
}

type Sp3ContinuityOptions struct {
	SpeedBoundKind        uint32
	OrbitClass            uint32
	ExplicitMaxSpeedMPS   float64
	ResidualToleranceKind uint8
	ResidualToleranceM    float64
	GapThresholdFactor    float64
	OrbitTolerance        *Sp3OrbitResidualTolerance
}

func sp3ContinuityOptionsFromC(v C.SidereonSp3ContinuityOptions) Sp3ContinuityOptions {
	return Sp3ContinuityOptions{SpeedBoundKind: uint32(v.speed_bound_kind), OrbitClass: uint32(v.orbit_class), ExplicitMaxSpeedMPS: float64(v.explicit_max_speed_m_s), ResidualToleranceKind: uint8(v.residual_tolerance_enabled), ResidualToleranceM: float64(v.residual_tolerance_m), GapThresholdFactor: float64(v.gap_threshold_factor)}
}

func sp3ContinuityOptionsToC(v Sp3ContinuityOptions) C.SidereonSp3ContinuityOptions {
	return C.SidereonSp3ContinuityOptions{speed_bound_kind: C.uint32_t(v.SpeedBoundKind), orbit_class: C.uint32_t(v.OrbitClass), explicit_max_speed_m_s: C.double(v.ExplicitMaxSpeedMPS), residual_tolerance_enabled: C.uint8_t(v.ResidualToleranceKind), residual_tolerance_m: C.double(v.ResidualToleranceM), gap_threshold_factor: C.double(v.GapThresholdFactor)}
}

func DefaultSp3ContinuityOptions(orbitClass uint32) (result Sp3ContinuityOptions, err error) {
	var options C.SidereonSp3ContinuityOptions
	err = callStatusWithSp3Diagnostics(func() uint32 {
		return uint32(C.sidereon_sp3_continuity_options_for_orbit_class(C.uint32_t(orbitClass), &options))
	})
	if err == nil {
		result = sp3ContinuityOptionsFromC(options)
	}
	return result, err
}

func Sp3OrbitResidualToleranceInit() (Sp3OrbitResidualTolerance, error) {
	var value C.SidereonSp3OrbitResidualTolerance
	err := callStatus(func() uint32 { return uint32(C.sidereon_sp3_orbit_residual_tolerance_init(&value)) })
	return Sp3OrbitResidualTolerance{BaseM: float64(value.base_m), BoundFactor: float64(value.bound_factor), MaximumM: float64(value.maximum_m), BuiltInLimits: bool(value.built_in_limits)}, err
}

// sp3OrbitTolerance copies the constants to C memory; nil has the defaults.
func sp3OrbitTolerance(value *Sp3OrbitResidualTolerance, alloc *cRtkAlloc) (*C.SidereonSp3OrbitResidualTolerance, error) {
	if value == nil {
		return nil, nil
	}
	memory, err := alloc.malloc(unsafe.Sizeof(C.SidereonSp3OrbitResidualTolerance{}), "SP3 orbit residual tolerance")
	if err != nil {
		return nil, err
	}
	out := (*C.SidereonSp3OrbitResidualTolerance)(memory)
	if err := callStatus(func() uint32 { return uint32(C.sidereon_sp3_orbit_residual_tolerance_init(out)) }); err != nil {
		return nil, err
	}
	out.base_m, out.bound_factor, out.maximum_m = C.double(value.BaseM), C.double(value.BoundFactor), C.double(value.MaximumM)
	out.built_in_limits = C.bool(value.BuiltInLimits)
	if len(value.Limits) == 0 {
		return out, nil
	}
	size, err := checkedNativeAllocationSize(len(value.Limits), unsafe.Sizeof(C.SidereonSp3OrbitLimits{}))
	if err != nil {
		return nil, err
	}
	memory, err = alloc.malloc(size, "SP3 orbit limits")
	if err != nil {
		return nil, err
	}
	rows := unsafe.Slice((*C.SidereonSp3OrbitLimits)(memory), len(value.Limits))
	for i, limits := range value.Limits {
		rows[i] = C.SidereonSp3OrbitLimits{min_semi_major_axis_m: C.double(limits.MinSemiMajorAxisM), max_eccentricity: C.double(limits.MaxEccentricity)}
		if err := rejectEmbeddedNUL(limits.ID, "SP3 orbit limits ID"); err != nil {
			return nil, err
		}
		if len(limits.ID) >= len(rows[i].id.bytes) {
			return nil, invalidArgument("SP3 orbit limits ID is too long")
		}
		for j := range len(limits.ID) {
			rows[i].id.bytes[j] = C.char(limits.ID[j])
		}
	}
	out.limits, out.limit_count = &rows[0], C.size_t(len(rows))
	return out, nil
}

func (s *SP3) ContinuityReportJSON(options Sp3ContinuityOptions) (result []byte, err error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	cOptions := sp3ContinuityOptionsToC(options)
	alloc := new(cRtkAlloc)
	defer alloc.close()
	tolerance, err := sp3OrbitTolerance(options.OrbitTolerance, alloc)
	if err != nil {
		return nil, err
	}
	err = s.handle.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			var e error
			result, e = copyNativeBytesLockedWithStatus("SP3 continuity report", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_sp3_continuity_report_json_v2((*C.SidereonSp3)(p), &cOptions, tolerance, out, n, w, r)
			}, statusSp3ErrorLocked)
			return e
		})
	})
	runtime.KeepAlive(s)
	return result, err
}

func (s *SP3) ContinuityVerdictJSONWithPolicy(options Sp3ContinuityOptions, from, through float64) (result []byte, err error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	cOptions := sp3ContinuityOptionsToC(options)
	alloc := new(cRtkAlloc)
	defer alloc.close()
	tolerance, err := sp3OrbitTolerance(options.OrbitTolerance, alloc)
	if err != nil {
		return nil, err
	}
	err = s.handle.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			var e error
			result, e = copyNativeBytesLockedWithStatus("SP3 continuity verdict", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_sp3_continuity_verdict_json_v2((*C.SidereonSp3)(p), &cOptions, tolerance, C.double(from), C.double(through), out, n, w, r)
			}, statusSp3ErrorLocked)
			return e
		})
	})
	runtime.KeepAlive(s)
	return result, err
}
