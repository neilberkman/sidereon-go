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
	"sort"
	"unsafe"
)

// SBASIonoGrid owns a native SidereonSbasIonoGrid handle.
type SBASIonoGrid struct {
	_      noCopy
	handle *surfaceHandle
}

// RtkWideLaneFixedArcSolution owns a native SidereonRtkWideLaneFixedArcSolution handle.
type RtkWideLaneFixedArcSolution struct {
	_      noCopy
	handle *surfaceHandle
}

func newSBASIonoGrid(pointer *C.SidereonSbasIonoGrid) (*SBASIonoGrid, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_sbas_iono_grid_free((*C.SidereonSbasIonoGrid)(value))
	})
	if err != nil {
		return nil, err
	}
	return &SBASIonoGrid{handle: handle}, nil
}

func newRtkWideLaneFixedArcSolution(pointer *C.SidereonRtkWideLaneFixedArcSolution) (*RtkWideLaneFixedArcSolution, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_rtk_wide_lane_fixed_arc_solution_free((*C.SidereonRtkWideLaneFixedArcSolution)(value))
	})
	if err != nil {
		return nil, err
	}
	return &RtkWideLaneFixedArcSolution{handle: handle}, nil
}

type lockTarget struct {
	key  uintptr
	lock func(func(unsafe.Pointer) error) error
}

// withDeduplicatedLocks acquires read locks on all provided lock targets in
// ascending key order without re-entering any lock, passing the resolved native
// pointers in the same map keyed by lockTarget.key.
func withDeduplicatedLocks(targets []lockTarget, fn func(map[uintptr]unsafe.Pointer) error) error {
	unique := make([]lockTarget, 0, len(targets))
	seen := make(map[uintptr]bool, len(targets))
	for _, target := range targets {
		if target.key == 0 || seen[target.key] {
			continue
		}
		seen[target.key] = true
		unique = append(unique, target)
	}
	sort.Slice(unique, func(i, j int) bool { return unique[i].key < unique[j].key })
	resolved := make(map[uintptr]unsafe.Pointer, len(unique))
	var acquire func(int) error
	acquire = func(index int) error {
		if index == len(unique) {
			return fn(resolved)
		}
		target := unique[index]
		return target.lock(func(pointer unsafe.Pointer) error {
			resolved[target.key] = pointer
			return acquire(index + 1)
		})
	}
	return acquire(0)
}

func collectSourceLockTargets(src EphemerisSourceRef, targets *[]lockTarget) error {
	addPositioning := func(h *positioningHandle) error {
		if h == nil {
			return ErrClosed
		}
		*targets = append(*targets, lockTarget{key: uintptr(unsafe.Pointer(h)), lock: h.with})
		return nil
	}
	addResource := func(r *resource) error {
		if r == nil {
			return ErrClosed
		}
		*targets = append(*targets, lockTarget{key: uintptr(unsafe.Pointer(r)), lock: r.with})
		return nil
	}
	switch src.Kind {
	case EphemerisSourceKindSP3Value:
		if src.SP3 == nil {
			return ErrClosed
		}
		if err := addPositioning(src.SP3.handle); err != nil {
			return err
		}
	case EphemerisSourceKindBroadcastValue:
		if src.Broadcast == nil {
			return ErrClosed
		}
		if err := addResource(src.Broadcast.resource); err != nil {
			return err
		}
	case EphemerisSourceKindPreciseInterpolantValue:
		if src.PreciseInterpolant == nil {
			return ErrClosed
		}
		if err := addPositioning(src.PreciseInterpolant.handle); err != nil {
			return err
		}
	case EphemerisSourceKindPreciseArtifactValue:
		if src.PreciseArtifact == nil {
			return ErrClosed
		}
		if err := addPositioning(src.PreciseArtifact.handle); err != nil {
			return err
		}
	case EphemerisSourceKindSBASCorrectedValue:
		if src.Broadcast == nil || src.SBASStore == nil {
			return ErrClosed
		}
		if err := addResource(src.Broadcast.resource); err != nil {
			return err
		}
		if err := addResource(src.SBASStore.resource); err != nil {
			return err
		}
	case EphemerisSourceKindSSRCorrectedValue:
		if src.Broadcast == nil || src.SSRStore == nil {
			return ErrClosed
		}
		if err := addResource(src.Broadcast.resource); err != nil {
			return err
		}
		if err := addResource(src.SSRStore.resource); err != nil {
			return err
		}
	default:
		return invalidArgument("invalid ephemeris source kind")
	}
	if src.RINEXBroadcastContext != nil {
		if err := addResource(src.RINEXBroadcastContext.resource); err != nil {
			return err
		}
	}
	return nil
}

func buildSourceRefFromResolved(src EphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) (C.SidereonEphemerisSourceRef, error) {
	var ref C.SidereonEphemerisSourceRef
	switch src.Kind {
	case EphemerisSourceKindSP3Value:
		ptr := (*C.SidereonSp3)(resolved[uintptr(unsafe.Pointer(src.SP3.handle))])
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_sp3(ptr, &ref))
		}); err != nil {
			return ref, err
		}
	case EphemerisSourceKindBroadcastValue:
		ptr := (*C.SidereonBroadcastEphemeris)(resolved[uintptr(unsafe.Pointer(src.Broadcast.resource))])
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_broadcast(ptr, &ref))
		}); err != nil {
			return ref, err
		}
	case EphemerisSourceKindPreciseInterpolantValue:
		ptr := (*C.SidereonPreciseEphemerisInterpolant)(resolved[uintptr(unsafe.Pointer(src.PreciseInterpolant.handle))])
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_precise_interpolant(ptr, &ref))
		}); err != nil {
			return ref, err
		}
	case EphemerisSourceKindPreciseArtifactValue:
		ptr := (*C.SidereonPreciseInterpolantArtifact)(resolved[uintptr(unsafe.Pointer(src.PreciseArtifact.handle))])
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_precise_artifact(ptr, &ref))
		}); err != nil {
			return ref, err
		}
	case EphemerisSourceKindSBASCorrectedValue:
		if err := validateSBASSolveModeValue(src.SBASMode); err != nil {
			return ref, err
		}
		bcastPtr := (*C.SidereonBroadcastEphemeris)(resolved[uintptr(unsafe.Pointer(src.Broadcast.resource))])
		storePtr := (*C.SidereonSbasCorrectionStore)(resolved[uintptr(unsafe.Pointer(src.SBASStore.resource))])
		if err := withToken(src.SBASGeoSat, "SBAS geostationary satellite ID", func(geo *C.char) uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_sbas(bcastPtr, storePtr, geo, C.uint32_t(src.SBASMode), &ref))
		}); err != nil {
			return ref, err
		}
	case EphemerisSourceKindSSRCorrectedValue:
		if err := validateSSRMissingActionValue(src.SSRMissingAction); err != nil {
			return ref, err
		}
		if src.SSRSizePolicy > 1 {
			return ref, invalidArgument("invalid SSR correction size policy")
		}
		bcastPtr := (*C.SidereonBroadcastEphemeris)(resolved[uintptr(unsafe.Pointer(src.Broadcast.resource))])
		storePtr := (*C.SidereonSsrCorrectionStore)(resolved[uintptr(unsafe.Pointer(src.SSRStore.resource))])
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_ssr(
				bcastPtr, storePtr, C.double(src.SSRStalenessS),
				C.uint32_t(src.SSRMissingAction), C.bool(src.SSRAllowRegionalProvider),
				C.uint16_t(src.SSRRegionalProviderID), C.uint32_t(src.SSRSizePolicy), &ref,
			))
		}); err != nil {
			return ref, err
		}
	default:
		return ref, invalidArgument("invalid ephemeris source kind")
	}
	if src.RINEXBroadcastContext != nil {
		ctxPtr := (*C.SidereonBroadcastEphemeris)(resolved[uintptr(unsafe.Pointer(src.RINEXBroadcastContext.resource))])
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ref_set_rinex_broadcast_context(&ref, ctxPtr))
		}); err != nil {
			return ref, err
		}
	}
	return ref, nil
}

func keepSourceAlive(src EphemerisSourceRef) {
	runtime.KeepAlive(src.SP3)
	runtime.KeepAlive(src.Broadcast)
	runtime.KeepAlive(src.PreciseInterpolant)
	runtime.KeepAlive(src.PreciseArtifact)
	runtime.KeepAlive(src.SBASStore)
	runtime.KeepAlive(src.SSRStore)
	runtime.KeepAlive(src.RINEXBroadcastContext)
}

func withEphemerisSourceRef(src EphemerisSourceRef, extra []lockTarget, fn func(*C.SidereonEphemerisSourceRef, map[uintptr]unsafe.Pointer) error) error {
	targets := append([]lockTarget(nil), extra...)
	if err := collectSourceLockTargets(src, &targets); err != nil {
		return err
	}
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		ref, buildErr := buildSourceRefFromResolved(src, resolved)
		if buildErr != nil {
			return buildErr
		}
		return fn(&ref, resolved)
	})
	keepSourceAlive(src)
	return err
}

func withEphemerisSourceRefPair(first, second EphemerisSourceRef, extra []lockTarget, fn func(*C.SidereonEphemerisSourceRef, *C.SidereonEphemerisSourceRef, map[uintptr]unsafe.Pointer) error) error {
	targets := append([]lockTarget(nil), extra...)
	if err := collectSourceLockTargets(first, &targets); err != nil {
		return err
	}
	if err := collectSourceLockTargets(second, &targets); err != nil {
		return err
	}
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		refA, errA := buildSourceRefFromResolved(first, resolved)
		if errA != nil {
			return errA
		}
		refB, errB := buildSourceRefFromResolved(second, resolved)
		if errB != nil {
			return errB
		}
		return fn(&refA, &refB, resolved)
	})
	keepSourceAlive(first)
	keepSourceAlive(second)
	return err
}

func positionOptionalClockFromC(value C.SidereonEphemerisPositionOptionalClock) EphemerisPositionOptionalClock {
	return EphemerisPositionOptionalClock{
		HasState: bool(value.has_state),
		PositionECEFM: [3]float64{
			float64(value.position_ecef_m[0]),
			float64(value.position_ecef_m[1]),
			float64(value.position_ecef_m[2]),
		},
		HasClock: bool(value.has_clock),
		ClockS:   float64(value.clock_s),
		Degraded: bool(value.degraded),
	}
}

func EphemerisSourcePositionOptionalClockSelectedAtJ2000S(src EphemerisSourceRef, satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	var out C.SidereonEphemerisPositionOptionalClock
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_ephemeris_source_position_optional_clock_selected_at_j2000_s(
				ref, sat, C.double(tJ2000S), C.double(selectionJ2000S), &out,
			))
		})
	})
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

func (s *SP3) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if s == nil || s.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	var out C.SidereonEphemerisPositionOptionalClock
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_sp3_source_position_optional_clock_selected_at_j2000_s(
				(*C.SidereonSp3)(pointer), sat, C.double(tJ2000S), C.double(selectionJ2000S), &out,
			))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

func (b *BroadcastEphemeris) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if b == nil || b.resource == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	var out C.SidereonEphemerisPositionOptionalClock
	err := b.resource.with(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_broadcast_position_optional_clock_selected_at_j2000_s(
				(*C.SidereonBroadcastEphemeris)(pointer), sat, C.double(tJ2000S), C.double(selectionJ2000S), &out,
			))
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

func (i *PreciseEphemerisInterpolant) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if i == nil || i.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	var out C.SidereonEphemerisPositionOptionalClock
	err := i.handle.with(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_precise_interpolant_position_optional_clock_selected_at_j2000_s(
				(*C.SidereonPreciseEphemerisInterpolant)(pointer), sat, C.double(tJ2000S), C.double(selectionJ2000S), &out,
			))
		})
	})
	runtime.KeepAlive(i)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

func (a *PreciseInterpolantArtifact) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if a == nil || a.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	var out C.SidereonEphemerisPositionOptionalClock
	err := a.handle.with(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_precise_artifact_source_position_optional_clock_selected_at_j2000_s(
				(*C.SidereonPreciseInterpolantArtifact)(pointer), sat, C.double(tJ2000S), C.double(selectionJ2000S), &out,
			))
		})
	})
	runtime.KeepAlive(a)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

func (s *SBASCorrectionStore) PositionOptionalClockSelectedAtJ2000S(broadcast *BroadcastEphemeris, geo string, mode uint32, satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if s == nil || s.resource == nil || broadcast == nil || broadcast.resource == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	if err := validateSBASSolveModeValue(mode); err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	var out C.SidereonEphemerisPositionOptionalClock
	err := broadcast.resource.with(func(bcastPtr unsafe.Pointer) error {
		return s.resource.with(func(storePtr unsafe.Pointer) error {
			return withTokenError(geo, "SBAS geostationary satellite ID", func(geoC *C.char) error {
				return withToken(satellite, "satellite token", func(satC *C.char) uint32 {
					return uint32(C.sidereon_sbas_position_optional_clock_selected_at_j2000_s(
						(*C.SidereonBroadcastEphemeris)(bcastPtr),
						(*C.SidereonSbasCorrectionStore)(storePtr),
						geoC, C.uint32_t(mode), satC, C.double(tJ2000S), C.double(selectionJ2000S), &out,
					))
				})
			})
		})
	})
	runtime.KeepAlive(s)
	runtime.KeepAlive(broadcast)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

func (s *SSRCorrectionStore) PositionOptionalClockSelectedAtJ2000S(broadcast *BroadcastEphemeris, satellite string, tJ2000S, selectionJ2000S, stalenessS float64, missing uint32, allowRegional bool, regionalID uint16, sizePolicy uint32) (EphemerisPositionOptionalClock, error) {
	if s == nil || s.resource == nil || broadcast == nil || broadcast.resource == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	if err := validateSSRMissingActionValue(missing); err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	if sizePolicy > 1 {
		return EphemerisPositionOptionalClock{}, invalidArgument("invalid SSR correction size policy")
	}
	var out C.SidereonEphemerisPositionOptionalClock
	err := broadcast.resource.with(func(bcastPtr unsafe.Pointer) error {
		return s.resource.with(func(storePtr unsafe.Pointer) error {
			return withToken(satellite, "satellite token", func(satC *C.char) uint32 {
				return uint32(C.sidereon_ssr_position_optional_clock_selected_at_j2000_s(
					(*C.SidereonBroadcastEphemeris)(bcastPtr),
					(*C.SidereonSsrCorrectionStore)(storePtr),
					satC, C.double(tJ2000S), C.double(selectionJ2000S),
					C.double(stalenessS), C.uint32_t(missing),
					C.bool(allowRegional), C.uint16_t(regionalID), C.uint32_t(sizePolicy), &out,
				))
			})
		})
	})
	runtime.KeepAlive(s)
	runtime.KeepAlive(broadcast)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	return positionOptionalClockFromC(out), nil
}

// --- SBAS Ionospheric Grid ---

func NewSBASIonoGrid(iodi uint8, igps []NativeSBASIGPV2) (*SBASIonoGrid, error) {
	count, err := checkedNativeSize(len(igps))
	if err != nil {
		return nil, err
	}
	var cIgps []C.SidereonSbasIgpV2
	var ptr *C.SidereonSbasIgpV2
	if len(igps) != 0 {
		cIgps = make([]C.SidereonSbasIgpV2, len(igps))
		for i, row := range igps {
			cIgps[i] = C.SidereonSbasIgpV2{
				base: C.SidereonSbasIgp{
					lat_deg:              C.double(row.Base.LatDeg),
					lon_deg:              C.double(row.Base.LonDeg),
					vertical_delay_m:     C.double(row.Base.VerticalDelayM),
					has_give_variance_m2: C.bool(row.Base.HasGIVEVariance),
					give_variance_m2:     C.double(row.Base.GIVEVarianceM2),
				},
				t0_j2000_s: C.double(row.T0J2000S),
			}
		}
		ptr = &cIgps[0]
	}
	var out *C.SidereonSbasIonoGrid
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_sbas_iono_grid_from_igps(C.uint8_t(iodi), ptr, count, &out))
	})
	runtime.KeepAlive(cIgps)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_sbas_iono_grid_free(out) })
		}
		return nil, err
	}
	return newSBASIonoGrid(out)
}

func (s *SBASCorrectionStore) IonoGrid(geo string) (*SBASIonoGrid, bool, error) {
	if s == nil || s.resource == nil {
		return nil, false, ErrClosed
	}
	var present C.bool
	var out *C.SidereonSbasIonoGrid
	err := s.resource.with(func(pointer unsafe.Pointer) error {
		return withToken(geo, "SBAS geostationary satellite ID", func(geoC *C.char) uint32 {
			return uint32(C.sidereon_sbas_store_iono_grid((*C.SidereonSbasCorrectionStore)(pointer), geoC, &present, &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_sbas_iono_grid_free(out) })
		}
		return nil, false, err
	}
	if !bool(present) {
		if out != nil {
			withCThread(func() { C.sidereon_sbas_iono_grid_free(out) })
		}
		return nil, false, nil
	}
	grid, err := newSBASIonoGrid(out)
	return grid, true, err
}

func (g *SBASIonoGrid) Close() error {
	if g == nil || g.handle == nil {
		return nil
	}
	return g.handle.close()
}

func (g *SBASIonoGrid) IODI() (uint8, error) {
	if g == nil || g.handle == nil {
		return 0, ErrClosed
	}
	var out C.uint8_t
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_sbas_iono_grid_iodi((*C.SidereonSbasIonoGrid)(pointer), &out))
		})
	})
	runtime.KeepAlive(g)
	return uint8(out), err
}

func (g *SBASIonoGrid) IGPs() ([]NativeSBASIGPV2, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	var result []NativeSBASIGPV2
	var opErr error
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		withCThread(func() {
			var written, required C.size_t
			grid := (*C.SidereonSbasIonoGrid)(pointer)
			if opErr = statusErrorLocked(uint32(C.sidereon_sbas_iono_grid_igps(grid, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("SBAS iono grid IGPs", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSbasIgpV2{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSbasIgpV2, count)
			var outPtr *C.SidereonSbasIgpV2
			if count != 0 {
				outPtr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_sbas_iono_grid_igps(grid, outPtr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			writtenCount, e := validateTwoPassCounts("SBAS iono grid IGPs", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]NativeSBASIGPV2, writtenCount)
			for i := 0; i < writtenCount; i++ {
				result[i] = NativeSBASIGPV2{
					Base: NativeSBASIGP{
						LatDeg:          float64(rows[i].base.lat_deg),
						LonDeg:          float64(rows[i].base.lon_deg),
						VerticalDelayM:  float64(rows[i].base.vertical_delay_m),
						HasGIVEVariance: bool(rows[i].base.has_give_variance_m2),
						GIVEVarianceM2:  float64(rows[i].base.give_variance_m2),
					},
					T0J2000S: float64(rows[i].t0_j2000_s),
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(g)
	return result, err
}

func (g *SBASIonoGrid) SlantDelayM(receiver Geodetic, elevationRad, azimuthRad, frequencyHz float64) (float64, bool, error) {
	if g == nil || g.handle == nil {
		return 0, false, ErrClosed
	}
	geo := cGeo(receiver)
	var present C.bool
	var delay C.double
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_sbas_iono_grid_slant_delay_m(
				(*C.SidereonSbasIonoGrid)(pointer), &geo,
				C.double(elevationRad), C.double(azimuthRad), C.double(frequencyHz),
				&present, &delay,
			))
		})
	})
	runtime.KeepAlive(g)
	return float64(delay), bool(present), err
}

// --- SPP Inputs V3 & FDE V2 / WithSource ---

func SPPInputsV3Init() (SppInputsV3, error) {
	var raw C.SidereonSppInputsV3
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_spp_inputs_v3_init(&raw))
	})
	if err != nil {
		return SppInputsV3{}, err
	}
	return sppInputsV3FromC(raw)
}

// sppInputsV3FromC copies V3 inputs into Go values. The QZSS clock and
// troposphere model are returned in Base.Models; SBASIono is nil because a
// grid handle cannot be adopted from a borrowed pointer.
func sppInputsV3FromC(raw C.SidereonSppInputsV3) (SppInputsV3, error) {
	base, err := sppInputsV2FromC(raw.base)
	if err != nil {
		return SppInputsV3{}, err
	}
	models := NativeSPPModelOptions{
		QZSSClock:        uint32(raw.models.qzss_clock),
		TroposphereModel: uint32(raw.models.troposphere_model),
	}
	base.Models = models
	return SppInputsV3{
		Base:                  base,
		PseudorangeCode:       uint32(raw.base.base.pseudorange_code),
		GalileoNeQuickPresent: bool(raw.galileo_nequick.present),
		GalileoNeQuickAI0:     float64(raw.galileo_nequick.ai0),
		GalileoNeQuickAI1:     float64(raw.galileo_nequick.ai1),
		GalileoNeQuickAI2:     float64(raw.galileo_nequick.ai2),
	}, nil
}

func makeSppV3(value SppInputsV3, sbasGridPtr *C.SidereonSbasIonoGrid, alloc *cRtkAlloc) (*C.SidereonSppInputsV3, error) {
	bytes, err := checkedNativeAllocationSize(1, unsafe.Sizeof(C.SidereonSppInputsV3{}))
	if err != nil {
		return nil, err
	}
	memory, err := alloc.malloc(bytes, "SPP V3 inputs")
	if err != nil {
		return nil, err
	}
	dst := (*C.SidereonSppInputsV3)(memory)
	if err := fillSppV3(dst, value, sbasGridPtr, alloc); err != nil {
		return nil, err
	}
	return dst, nil
}

// fillSppV3 initializes dst and writes every field of value into it, with
// the SBAS grid pointer resolved under the caller's lock.
func fillSppV3(dst *C.SidereonSppInputsV3, value SppInputsV3, sbasGridPtr *C.SidereonSbasIonoGrid, alloc *cRtkAlloc) error {
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_spp_inputs_v3_init(dst))
	}); err != nil {
		return err
	}
	if err := fillSppV2(&dst.base, value.Base, alloc); err != nil {
		return err
	}
	dst.base.base.pseudorange_code = C.uint32_t(value.PseudorangeCode)
	modelsInput := value.Base.Models
	if value.Models != nil {
		modelsInput = *value.Models
	}
	models, err := makeSppModels(modelsInput)
	if err != nil {
		return err
	}
	dst.models = *models
	dst.galileo_nequick = C.SidereonGalileoNequickCoeffs{
		present: C.bool(value.GalileoNeQuickPresent),
		ai0:     C.double(value.GalileoNeQuickAI0),
		ai1:     C.double(value.GalileoNeQuickAI1),
		ai2:     C.double(value.GalileoNeQuickAI2),
	}
	dst.sbas_iono = sbasGridPtr
	return nil
}

func withOptionalSBASIonoGrid(grid *SBASIonoGrid, fn func(*C.SidereonSbasIonoGrid) error) error {
	if grid == nil {
		return fn(nil)
	}
	if grid.handle == nil {
		return ErrClosed
	}
	err := grid.handle.read(func(pointer unsafe.Pointer) error {
		return fn((*C.SidereonSbasIonoGrid)(pointer))
	})
	runtime.KeepAlive(grid)
	return err
}

func SolveSPPV3(src EphemerisSourceRef, input SppInputsV3, nequickGArithmetic uint32) (*SppSolutionHandle, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var out *C.SidereonSppSolution
	err := withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
			return statusCall(func() C.enum_SidereonStatus {
				if nequickGArithmetic != NequickGArithmeticExact {
					return C.sidereon_solve_spp_v3_with_nequick_g_arithmetic(ref, cInput, C.uint32_t(nequickGArithmetic), &out)
				}
				return C.sidereon_solve_spp_v3(ref, cInput, &out)
			})
		})
	})
	runtime.KeepAlive(input.Base.Base.Observations)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_spp_solution_free(out) })
		}
		return nil, err
	}
	return newSppHandle(out)
}

// applyFDEPolicy moves the limits of input's solve policy into the FDE options,
// where the native FDE solves read them, and refuses a coarse search, which
// they do not have.
func applyFDEPolicy(options *C.SidereonFdeOptions, input *SppInputsV3) error {
	if input.Base.Base.Validation != nil {
		input.Base.Policy = sppValidationPolicy(*input.Base.Base.Validation)
		input.Base.Base.Validation = nil
	}
	if input.Base.Policy.CoarseSearchEnabled {
		return invalidArgument("fault detection and exclusion takes no coarse search: policy.coarse_search_enabled must be false")
	}
	if input.Base.Policy.UseValidationOptions {
		var policy C.SidereonSppSolvePolicy
		if err := nativePolicy(input.Base.Policy, &policy); err != nil {
			return err
		}
		options.use_validation_options = policy.use_validation_options
		options.validation = policy.validation
		input.Base.Policy = NativeSPPSolvePolicy{}
	}
	return nil
}

func SolveFDESPPV2(sp3 *SP3, input SppInputsV3, options NativeFDEOptions, nequickGArithmetic uint32) (*FDESolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOptions, weightMemory, weightIDs, err := nativeFDEOptions(options)
	if err != nil {
		return nil, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	if err := applyFDEPolicy(&cOptions, &input); err != nil {
		return nil, err
	}
	var out *C.SidereonFdeSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return sp3.handle.with(func(pointer unsafe.Pointer) error {
			var opErr error
			withCThread(func() {
				if nequickGArithmetic != NequickGArithmeticExact {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_fde_solve_spp_v2_with_nequick_g_arithmetic((*C.SidereonSp3)(pointer), cInput, &cOptions, C.uint32_t(nequickGArithmetic), &out)))
				} else {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_fde_solve_spp_v2((*C.SidereonSp3)(pointer), cInput, &cOptions, &out)))
				}
				if opErr != nil && out != nil {
					C.sidereon_fde_solution_free(out)
					out = nil
				}
			})
			return opErr
		})
	})
	runtime.KeepAlive(sp3)
	if err != nil {
		return nil, err
	}
	return newFDESolution(out)
}

func SolveFDEBroadcastV2(b *BroadcastEphemeris, input SppInputsV3, options NativeFDEOptions, nequickGArithmetic uint32) (*FDESolution, error) {
	if b == nil || b.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOptions, weightMemory, weightIDs, err := nativeFDEOptions(options)
	if err != nil {
		return nil, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	if err := applyFDEPolicy(&cOptions, &input); err != nil {
		return nil, err
	}
	var out *C.SidereonFdeSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return b.resource.with(func(pointer unsafe.Pointer) error {
			var opErr error
			withCThread(func() {
				if nequickGArithmetic != NequickGArithmeticExact {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_fde_solve_broadcast_v2_with_nequick_g_arithmetic((*C.SidereonBroadcastEphemeris)(pointer), cInput, &cOptions, C.uint32_t(nequickGArithmetic), &out)))
				} else {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_fde_solve_broadcast_v2((*C.SidereonBroadcastEphemeris)(pointer), cInput, &cOptions, &out)))
				}
				if opErr != nil && out != nil {
					C.sidereon_fde_solution_free(out)
					out = nil
				}
			})
			return opErr
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return nil, err
	}
	return newFDESolution(out)
}

func SolveFDEWithSource(src EphemerisSourceRef, input SppInputsV3, options NativeFDEOptions, nequickGArithmetic uint32) (*FDESolution, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOptions, weightMemory, weightIDs, err := nativeFDEOptions(options)
	if err != nil {
		return nil, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	if err := applyFDEPolicy(&cOptions, &input); err != nil {
		return nil, err
	}
	var out *C.SidereonFdeSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
			var opErr error
			withCThread(func() {
				if nequickGArithmetic != NequickGArithmeticExact {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_fde_solve_with_source_with_nequick_g_arithmetic(ref, cInput, &cOptions, C.uint32_t(nequickGArithmetic), &out)))
				} else {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_fde_solve_with_source(ref, cInput, &cOptions, &out)))
				}
				if opErr != nil && out != nil {
					C.sidereon_fde_solution_free(out)
					out = nil
				}
			})
			return opErr
		})
	})
	if err != nil {
		return nil, err
	}
	return newFDESolution(out)
}

func SolveRobustFDESPPV2(sp3 *SP3, input SppInputsV3, robust NativeSPPRobustConfig, options NativeFDEOptions, nequickGArithmetic uint32) (*FDESolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cRobust C.SidereonSppRobustConfig
	if err := nativeRobust(robust, &cRobust); err != nil {
		return nil, err
	}
	cOptions, weightMemory, weightIDs, err := nativeFDEOptions(options)
	if err != nil {
		return nil, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	if err := applyFDEPolicy(&cOptions, &input); err != nil {
		return nil, err
	}
	var out *C.SidereonFdeSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return sp3.handle.with(func(pointer unsafe.Pointer) error {
			var opErr error
			withCThread(func() {
				if nequickGArithmetic != NequickGArithmeticExact {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_robust_fde_solve_spp_v2_with_nequick_g_arithmetic((*C.SidereonSp3)(pointer), cInput, &cRobust, &cOptions, C.uint32_t(nequickGArithmetic), &out)))
				} else {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_robust_fde_solve_spp_v2((*C.SidereonSp3)(pointer), cInput, &cRobust, &cOptions, &out)))
				}
				if opErr != nil && out != nil {
					C.sidereon_fde_solution_free(out)
					out = nil
				}
			})
			return opErr
		})
	})
	runtime.KeepAlive(sp3)
	if err != nil {
		return nil, err
	}
	return newFDESolution(out)
}

func SolveRobustFDEBroadcastV2(b *BroadcastEphemeris, input SppInputsV3, robust NativeSPPRobustConfig, options NativeFDEOptions, nequickGArithmetic uint32) (*FDESolution, error) {
	if b == nil || b.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cRobust C.SidereonSppRobustConfig
	if err := nativeRobust(robust, &cRobust); err != nil {
		return nil, err
	}
	cOptions, weightMemory, weightIDs, err := nativeFDEOptions(options)
	if err != nil {
		return nil, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	if err := applyFDEPolicy(&cOptions, &input); err != nil {
		return nil, err
	}
	var out *C.SidereonFdeSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return b.resource.with(func(pointer unsafe.Pointer) error {
			var opErr error
			withCThread(func() {
				if nequickGArithmetic != NequickGArithmeticExact {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_robust_fde_solve_broadcast_v2_with_nequick_g_arithmetic((*C.SidereonBroadcastEphemeris)(pointer), cInput, &cRobust, &cOptions, C.uint32_t(nequickGArithmetic), &out)))
				} else {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_robust_fde_solve_broadcast_v2((*C.SidereonBroadcastEphemeris)(pointer), cInput, &cRobust, &cOptions, &out)))
				}
				if opErr != nil && out != nil {
					C.sidereon_fde_solution_free(out)
					out = nil
				}
			})
			return opErr
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return nil, err
	}
	return newFDESolution(out)
}

func SolveRobustFDEWithSource(src EphemerisSourceRef, input SppInputsV3, robust NativeSPPRobustConfig, options NativeFDEOptions, nequickGArithmetic uint32) (*FDESolution, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cRobust C.SidereonSppRobustConfig
	if err := nativeRobust(robust, &cRobust); err != nil {
		return nil, err
	}
	cOptions, weightMemory, weightIDs, err := nativeFDEOptions(options)
	if err != nil {
		return nil, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	if err := applyFDEPolicy(&cOptions, &input); err != nil {
		return nil, err
	}
	var out *C.SidereonFdeSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
			var opErr error
			withCThread(func() {
				if nequickGArithmetic != NequickGArithmeticExact {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_robust_fde_solve_with_source_with_nequick_g_arithmetic(ref, cInput, &cRobust, &cOptions, C.uint32_t(nequickGArithmetic), &out)))
				} else {
					opErr = fdeStatusErrorLocked(uint32(C.sidereon_robust_fde_solve_with_source(ref, cInput, &cRobust, &cOptions, &out)))
				}
				if opErr != nil && out != nil {
					C.sidereon_fde_solution_free(out)
					out = nil
				}
			})
			return opErr
		})
	})
	if err != nil {
		return nil, err
	}
	return newFDESolution(out)
}

// --- RAIM for an arbitrary SPP solution handle ---

func (s *SppSolutionHandle) RAIM(pfa float64, weightsMode uint32, weights []NativeFDERaimWeight, systemsEnabled bool, systems int64) (NativeRaimResult, error) {
	if s == nil || s.handle == nil {
		return NativeRaimResult{}, ErrClosed
	}
	weightMemory, weightCount, weightIDs, err := makeFDERaimWeights(weights)
	if err != nil {
		return NativeRaimResult{}, err
	}
	defer C.free(weightMemory)
	defer freeCStrings(weightIDs)
	var weightPointer *C.SidereonFdeRaimWeight
	if weightMemory != nil {
		weightPointer = (*C.SidereonFdeRaimWeight)(weightMemory)
	}
	var result C.SidereonRaimResult
	err = s.handle.read(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			callErr = qualityStatusErrorLocked(uint32(C.sidereon_raim_for_solution(
				(*C.SidereonSppSolution)(pointer),
				C.double(pfa), C.uint32_t(weightsMode), weightPointer, weightCount,
				C.bool(systemsEnabled), C.int64_t(systems), &result,
			)))
		})
		return callErr
	})
	runtime.KeepAlive(s)
	if err != nil {
		return NativeRaimResult{}, err
	}
	return nativeRaimResult(result), nil
}

// --- Geometry Quality Classifier ---

func GeometryQualityThresholdsDefault() GeometryQualityThresholds {
	var raw C.SidereonGeometryQualityThresholds
	withCThread(func() {
		raw = C.sidereon_geometry_quality_thresholds_default()
	})
	return GeometryQualityThresholds{
		CondCutoff: float64(raw.cond_cutoff),
		GDOPCutoff: float64(raw.gdop_cutoff),
	}
}

func ClassifyGeometryQuality(rank, nParams int, redundancy int32, conditionNumber, gdop float64, hasValidPrior bool, thresholds *GeometryQualityThresholds) (GeometryQuality, error) {
	cRank, err := checkedNativeSize(rank)
	if err != nil {
		return GeometryQuality{}, fmt.Errorf("sidereon: geometry rank: %w", err)
	}
	cParams, err := checkedNativeSize(nParams)
	if err != nil {
		return GeometryQuality{}, fmt.Errorf("sidereon: geometry parameter count: %w", err)
	}
	var cThresh C.SidereonGeometryQualityThresholds
	var cThreshPtr *C.SidereonGeometryQualityThresholds
	if thresholds != nil {
		cThresh = C.SidereonGeometryQualityThresholds{
			cond_cutoff: C.double(thresholds.CondCutoff),
			gdop_cutoff: C.double(thresholds.GDOPCutoff),
		}
		cThreshPtr = &cThresh
	}
	var out C.SidereonGeometryQuality
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_geometry_quality_classify(
			cRank, cParams, C.int32_t(redundancy),
			C.double(conditionNumber), C.double(gdop), C.bool(hasValidPrior),
			cThreshPtr, &out,
		))
	})
	if err != nil {
		return GeometryQuality{}, err
	}
	return geometryFromC(out)
}

// --- Polymorphic PPP Auto-Init ---

func SolvePppAutoInitFloatWithSource(src EphemerisSourceRef, config PppFloatConfig, options PppAutoInitOptions, strategy *uint32) (*PppFloatSolution, error) {
	if strategy != nil && *strategy > PppAutoInitCanonicalValue {
		return nil, invalidArgument("invalid PPP auto-init strategy")
	}
	var output *C.SidereonPppFloatSolution
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		var opErr error
		withCThread(func() {
			arena := &pppArena{}
			defer arena.close()
			cConfig, convErr := cPppFloatConfig(config, arena, false)
			if convErr != nil {
				opErr = convErr
				return
			}
			cAuto := cPppAutoInit(options)
			var status C.enum_SidereonStatus
			if strategy == nil {
				status = C.sidereon_solve_ppp_auto_init_float_with_source(ref, &cConfig, &cAuto, &output)
			} else {
				status = C.sidereon_solve_ppp_auto_init_float_with_source_and_strategy(ref, &cConfig, &cAuto, C.uint32_t(*strategy), &output)
			}
			opErr = statusErrorLocked(uint32(status))
			if opErr != nil && output != nil {
				C.sidereon_ppp_float_solution_free(output)
				output = nil
			}
		})
		return opErr
	})
	if err != nil {
		return nil, err
	}
	return newPppFloatSolution(output)
}

func SolvePppAutoInitFixedWithSource(src EphemerisSourceRef, floatConfig PppFloatConfig, fixedConfig PppFixedConfig, options PppAutoInitOptions, strategy *uint32) (*PppFixedSolution, error) {
	if strategy != nil && *strategy > PppAutoInitCanonicalValue {
		return nil, invalidArgument("invalid PPP auto-init strategy")
	}
	var output *C.SidereonPppFixedSolution
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		var opErr error
		withCThread(func() {
			arena := &pppArena{}
			defer arena.close()
			cFloat, floatErr := cPppFloatConfig(floatConfig, arena, false)
			if floatErr != nil {
				opErr = floatErr
				return
			}
			cFixed, fixedErr := cPppFixedConfig(fixedConfig, arena)
			if fixedErr != nil {
				opErr = fixedErr
				return
			}
			cAuto := cPppAutoInit(options)
			var status C.enum_SidereonStatus
			if strategy == nil {
				status = C.sidereon_solve_ppp_auto_init_fixed_with_source(ref, &cFloat, &cFixed, &cAuto, &output)
			} else {
				status = C.sidereon_solve_ppp_auto_init_fixed_with_source_and_strategy(ref, &cFloat, &cFixed, &cAuto, C.uint32_t(*strategy), &output)
			}
			opErr = statusErrorLocked(uint32(status))
			if opErr != nil && output != nil {
				C.sidereon_ppp_fixed_solution_free(output)
				output = nil
			}
		})
		return opErr
	})
	if err != nil {
		return nil, err
	}
	return newPppFixedSolution(output)
}

// --- Polymorphic RINEX OBS SPP Assembly & Solve ---

func SPPInputsFromRINEXObsWithSource(obs *RinexObs, src EphemerisSourceRef, options *NativeRinexSPPOptions) (*RinexSPPInputs, error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOpts *C.SidereonRinexSppOptions
	var cModels *C.SidereonSppModelOptions
	var err error
	if options != nil {
		cOpts, err = makeRinexOptions(*options, alloc)
		if err != nil {
			return nil, err
		}
		if options.Models != (NativeSPPModelOptions{}) {
			cModels, err = makeSppModels(options.Models)
			if err != nil {
				return nil, err
			}
		}
	}
	var out *C.SidereonRinexSppInputs
	obsTarget := lockTarget{key: uintptr(unsafe.Pointer(obs.resource)), lock: obs.resource.with}
	err = withEphemerisSourceRef(src, []lockTarget{obsTarget}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		obsPtr := (*C.SidereonRinexObs)(resolved[obsTarget.key])
		return statusCall(func() C.enum_SidereonStatus {
			if cModels != nil {
				return C.sidereon_spp_inputs_from_rinex_obs_with_source_and_models(obsPtr, ref, cOpts, cModels, &out)
			}
			return C.sidereon_spp_inputs_from_rinex_obs_with_source(obsPtr, ref, cOpts, &out)
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_inputs_free(out) })
		}
		return nil, err
	}
	return newRinexSPPInputs(out)
}

func SolveSPPFromRINEXObsWithSource(src EphemerisSourceRef, obs *RinexObs, options *NativeRinexSPPOptions, withGeodetic bool, policy *NativeSPPSolvePolicy) (*RinexSPPSolutions, error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOpts *C.SidereonRinexSppOptions
	var cModels *C.SidereonSppModelOptions
	var cPolicy *C.SidereonSppSolvePolicy
	var err error
	if options != nil {
		cOpts, err = makeRinexOptions(*options, alloc)
		if err != nil {
			return nil, err
		}
		if options.Models != (NativeSPPModelOptions{}) {
			cModels, err = makeSppModels(options.Models)
			if err != nil {
				return nil, err
			}
		}
	}
	if policy != nil {
		var p C.SidereonSppSolvePolicy
		if err = nativePolicy(*policy, &p); err != nil {
			return nil, err
		}
		cPolicy = &p
	}
	var out *C.SidereonRinexSppSolutions
	obsTarget := lockTarget{key: uintptr(unsafe.Pointer(obs.resource)), lock: obs.resource.with}
	err = withEphemerisSourceRef(src, []lockTarget{obsTarget}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		obsPtr := (*C.SidereonRinexObs)(resolved[obsTarget.key])
		return statusCall(func() C.enum_SidereonStatus {
			if cModels != nil {
				return C.sidereon_solve_spp_from_rinex_obs_with_source_and_models(ref, obsPtr, cOpts, cModels, C.bool(withGeodetic), cPolicy, &out)
			}
			return C.sidereon_solve_spp_from_rinex_obs_with_source(ref, obsPtr, cOpts, C.bool(withGeodetic), cPolicy, &out)
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_solutions_free(out) })
		}
		return nil, err
	}
	return newRinexSPPSolutions(out)
}

func SPPInputsFromRINEXObsWithSourceV2(obs *RinexObs, src EphemerisSourceRef, options *NativeRinexSPPOptions, model *uint32) (*RinexSPPInputs, error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOpts *C.SidereonRinexSppOptionsV2
	if options != nil || model != nil {
		var modelCode uint32
		if model != nil {
			modelCode = *model
		}
		built, err := assemblyOptions(options, modelCode, alloc)
		if err != nil {
			return nil, err
		}
		cOpts = &built
	}
	var out *C.SidereonRinexSppInputs
	obsTarget := lockTarget{key: uintptr(unsafe.Pointer(obs.resource)), lock: obs.resource.with}
	err := withEphemerisSourceRef(src, []lockTarget{obsTarget}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		obsPtr := (*C.SidereonRinexObs)(resolved[obsTarget.key])
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_spp_inputs_from_rinex_obs_with_source_v2(obsPtr, ref, cOpts, &out)
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_inputs_free(out) })
		}
		return nil, err
	}
	return newRinexSPPInputs(out)
}

func SolveSPPFromRINEXObsWithSourceV2(src EphemerisSourceRef, obs *RinexObs, options *NativeRinexSPPOptions, model *uint32, withGeodetic bool, policy *NativeSPPSolvePolicy, nequickGArithmetic uint32) (*RinexSPPSolutions, error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOpts *C.SidereonRinexSppOptionsV2
	if options != nil || model != nil {
		var modelCode uint32
		if model != nil {
			modelCode = *model
		}
		built, err := assemblyOptions(options, modelCode, alloc)
		if err != nil {
			return nil, err
		}
		cOpts = &built
	}
	var cPolicy *C.SidereonSppSolvePolicy
	if policy != nil {
		var p C.SidereonSppSolvePolicy
		if err := nativePolicy(*policy, &p); err != nil {
			return nil, err
		}
		cPolicy = &p
	}
	var out *C.SidereonRinexSppSolutions
	obsTarget := lockTarget{key: uintptr(unsafe.Pointer(obs.resource)), lock: obs.resource.with}
	err := withEphemerisSourceRef(src, []lockTarget{obsTarget}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		obsPtr := (*C.SidereonRinexObs)(resolved[obsTarget.key])
		return statusCall(func() C.enum_SidereonStatus {
			if nequickGArithmetic != NequickGArithmeticExact {
				return C.sidereon_solve_spp_from_rinex_obs_with_source_v2_with_nequick_g_arithmetic(ref, obsPtr, cOpts, C.bool(withGeodetic), cPolicy, C.uint32_t(nequickGArithmetic), &out)
			}
			return C.sidereon_solve_spp_from_rinex_obs_with_source_v2(ref, obsPtr, cOpts, C.bool(withGeodetic), cPolicy, &out)
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_solutions_free(out) })
		}
		return nil, err
	}
	return newRinexSPPSolutions(out)
}

// --- Arc-Level Wide-Lane Fixed RTK ---

func rtkFloatMapEntriesFromC(ptr *C.SidereonRtkFloatMapEntry, count C.size_t, label string) ([]RtkFloatMapEntry, error) {
	n, err := sizeTToInt(count, label+" count")
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	if ptr == nil {
		return nil, fmt.Errorf("sidereon: native %s pointer is nil", label)
	}
	rows := unsafe.Slice(ptr, n)
	result := make([]RtkFloatMapEntry, n)
	for i := range rows {
		if rows[i].id == nil {
			return nil, fmt.Errorf("sidereon: native %s entry has nil id", label)
		}
		result[i] = RtkFloatMapEntry{ID: C.GoString(rows[i].id), Value: float64(rows[i].value)}
	}
	return result, nil
}

func rtkArcConfigFromC(value C.SidereonRtkArcConfig) (RtkArcConfigInput, error) {
	if value.reference_mode > 2 {
		return RtkArcConfigInput{}, invalidArgument("native RTK arc reference mode is out of range")
	}
	references, err := rtkReferenceEntriesFromC(value.reference_per_system, value.reference_per_system_count)
	if err != nil {
		return RtkArcConfigInput{}, err
	}
	model, err := rtkMeasurementModelFromC(value.model)
	if err != nil {
		return RtkArcConfigInput{}, err
	}
	wavelengths, err := rtkFloatMapEntriesFromC(value.wavelengths_m, value.wavelength_count, "RTK arc wavelengths")
	if err != nil {
		return RtkArcConfigInput{}, err
	}
	offsets, err := rtkFloatMapEntriesFromC(value.offsets_m, value.offset_count, "RTK arc offsets")
	if err != nil {
		return RtkArcConfigInput{}, err
	}
	updateOptions, err := rtkArcUpdateOptionsFromC(value.update_options)
	if err != nil {
		return RtkArcConfigInput{}, err
	}
	preprocessing, err := copyRtkPreprocessingFromC(value.preprocessing)
	if err != nil {
		return RtkArcConfigInput{}, err
	}
	return RtkArcConfigInput{
		BaseM:                [3]float64{float64(value.base_m[0]), float64(value.base_m[1]), float64(value.base_m[2])},
		ReferenceMode:        uint32(value.reference_mode),
		ReferenceSatellite:   cStringOrEmpty(value.reference_satellite),
		ReferencePerSystem:   references,
		Model:                model,
		BaselinePriorSigmaM:  float64(value.baseline_prior_sigma_m),
		AmbiguityPriorSigmaM: float64(value.ambiguity_prior_sigma_m),
		InitialBaselineM:     [3]float64{float64(value.initial_baseline_m[0]), float64(value.initial_baseline_m[1]), float64(value.initial_baseline_m[2])},
		Wavelengths:          wavelengths,
		Offsets:              offsets,
		UpdateOptions:        updateOptions,
		ReceiverAntenna:      updateOptions.ReceiverAntenna,
		Preprocessing:        preprocessing,
	}, nil
}

func rtkWideLaneConfigFromC(value C.SidereonRtkWideLaneArcConfig) (RtkWideLaneConfigInput, error) {
	if value.reference_mode > 2 {
		return RtkWideLaneConfigInput{}, invalidArgument("native RTK wide-lane reference mode is out of range")
	}
	references, err := rtkReferenceEntriesFromC(value.reference_per_system, value.reference_per_system_count)
	if err != nil {
		return RtkWideLaneConfigInput{}, err
	}
	minEpochs, err := sizeTToInt(value.options.min_epochs, "RTK wide-lane min epochs")
	if err != nil {
		return RtkWideLaneConfigInput{}, err
	}
	return RtkWideLaneConfigInput{
		BaseM:              [3]float64{float64(value.base_m[0]), float64(value.base_m[1]), float64(value.base_m[2])},
		ReferenceMode:      uint32(value.reference_mode),
		ReferenceSatellite: cStringOrEmpty(value.reference_satellite),
		ReferencePerSystem: references,
		Options: RtkWideLaneOptions{
			MinEpochs:       minEpochs,
			ToleranceCycles: float64(value.options.tolerance_cycles),
			SkipShort:       bool(value.options.skip_short_fragments),
		},
		HasCycleSlip:    bool(value.has_cycle_slip),
		CycleSlipPolicy: uint32(value.cycle_slip.policy),
		CycleSlipOptions: CycleSlipOptions{
			GFThresholdM:      float64(value.cycle_slip.options.gf_threshold_m),
			MWThresholdCycles: float64(value.cycle_slip.options.mw_threshold_cycles),
			MinArcGapS:        float64(value.cycle_slip.options.min_arc_gap_s),
		},
	}, nil
}

func rtkIonosphereFreeConfigFromC(value C.SidereonRtkIonosphereFreeArcConfig) (RtkIonosphereFreeConfigInput, error) {
	if value.reference_mode > 2 {
		return RtkIonosphereFreeConfigInput{}, invalidArgument("native RTK ionosphere-free reference mode is out of range")
	}
	references, err := rtkReferenceEntriesFromC(value.reference_per_system, value.reference_per_system_count)
	if err != nil {
		return RtkIonosphereFreeConfigInput{}, err
	}
	return RtkIonosphereFreeConfigInput{
		BaseM:              [3]float64{float64(value.base_m[0]), float64(value.base_m[1]), float64(value.base_m[2])},
		InitialBaselineM:   [3]float64{float64(value.initial_baseline_m[0]), float64(value.initial_baseline_m[1]), float64(value.initial_baseline_m[2])},
		ReferenceMode:      uint32(value.reference_mode),
		ReferenceSatellite: cStringOrEmpty(value.reference_satellite),
		ReferencePerSystem: references,
		ApplyTroposphere:   bool(value.apply_troposphere),
	}, nil
}

func RtkWideLaneFixedArcConfigInit() (RtkWideLaneFixedArcConfigInput, error) {
	var raw C.SidereonRtkWideLaneFixedArcConfig
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtk_wide_lane_fixed_arc_config_init(&raw))
	}); err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	wl, err := rtkWideLaneConfigFromC(raw.wide_lane)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	ifCfg, err := rtkIonosphereFreeConfigFromC(raw.ionosphere_free)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	staticArc, err := rtkArcConfigFromC(raw.static_config.arc)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	floatOpts, err := rtkFloatOptionsFromC(raw.static_config.float_options)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	fixedOpts, err := rtkFixedOptionsFromC(raw.static_config.fixed_options)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	resOpts, err := rtkResidualOptionsFromC(raw.static_config.residual_options)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	seqArc, err := rtkArcConfigFromC(raw.sequential_config)
	if err != nil {
		return RtkWideLaneFixedArcConfigInput{}, err
	}
	return RtkWideLaneFixedArcConfigInput{
		WideLane:       wl,
		IonosphereFree: ifCfg,
		SolveBranch:    uint32(raw.solve_branch),
		StaticConfig: RtkStaticArcConfigInput{
			Arc:             staticArc,
			FloatOptions:    floatOpts,
			FixedOptions:    fixedOpts,
			ResidualOptions: resOpts,
		},
		SequentialConfig: seqArc,
	}, nil
}

func copyRtkWideLaneFixedArcConfig(value RtkWideLaneFixedArcConfigInput, alloc *cRtkAlloc) (*C.SidereonRtkWideLaneFixedArcConfig, error) {
	if value.SolveBranch > RtkWideLaneFixedArcBranchSequentialValue {
		return nil, invalidArgument("RTK wide-lane fixed arc solve branch is out of range")
	}
	wl, err := copyRtkWideLaneConfig(value.WideLane, alloc)
	if err != nil {
		return nil, err
	}
	ifCfg, err := copyRtkIonosphereFreeConfig(value.IonosphereFree, alloc)
	if err != nil {
		return nil, err
	}
	// C reads only the configuration of the selected branch, so the other one is neither converted nor checked.
	var staticCfg C.SidereonRtkStaticArcConfig
	var seqCfg C.SidereonRtkArcConfig
	if value.SolveBranch == RtkWideLaneFixedArcBranchStaticValue {
		cfg, err := copyRtkStaticArcConfig(value.StaticConfig, alloc)
		if err != nil {
			return nil, err
		}
		staticCfg = *cfg
	} else {
		cfg, err := copyRtkArcConfig(value.SequentialConfig, alloc)
		if err != nil {
			return nil, err
		}
		seqCfg = *cfg
	}
	bytes, err := checkedNativeAllocationSize(1, unsafe.Sizeof(C.SidereonRtkWideLaneFixedArcConfig{}))
	if err != nil {
		return nil, err
	}
	memory, err := alloc.malloc(bytes, "RTK wide-lane fixed arc config")
	if err != nil {
		return nil, err
	}
	config := (*C.SidereonRtkWideLaneFixedArcConfig)(memory)
	*config = C.SidereonRtkWideLaneFixedArcConfig{
		abi_version:       C.SIDEREON_RTK_WIDE_LANE_FIXED_ARC_CONFIG_ABI_VERSION,
		wide_lane:         *wl,
		ionosphere_free:   *ifCfg,
		solve_branch:      C.uint32_t(value.SolveBranch),
		static_config:     staticCfg,
		sequential_config: seqCfg,
	}
	return config, nil
}

func SolveWideLaneFixedRtkArc(epochs []RtkDualFrequencyArcEpochInput, config RtkWideLaneFixedArcConfigInput) (*RtkWideLaneFixedArcSolution, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cEpochs, count, err := copyRtkDualFrequencyEpochs(epochs, alloc)
	if err != nil {
		return nil, err
	}
	cConfig, err := copyRtkWideLaneFixedArcConfig(config, alloc)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRtkWideLaneFixedArcSolution
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_solve_wide_lane_fixed_rtk_arc(cEpochs, count, cConfig, &out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_wide_lane_fixed_arc_solution_free(out) })
		}
		return nil, err
	}
	return newRtkWideLaneFixedArcSolution(out)
}

func SolveWideLaneFixedRtkArcV2(epochs []RtkDualFrequencyArcEpochInput, config RtkWideLaneFixedArcConfigInput) (*RtkWideLaneFixedArcSolution, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cConfig, err := copyRtkWideLaneFixedArcConfig(config, alloc)
	if err != nil {
		return nil, err
	}
	groups := make([][]*ExactEpoch, len(epochs))
	for i, epoch := range epochs {
		groups[i] = []*ExactEpoch{epoch.GapEpoch, epoch.PredictionEpoch}
	}
	var out *C.SidereonRtkWideLaneFixedArcSolution
	err = withRtkExactEpochGroups(groups, func(exactEpochs [][]*C.SidereonExactEpoch) error {
		cEpochs, count, convErr := copyRtkDualFrequencyEpochsV2(epochs, exactEpochs, alloc)
		if convErr != nil {
			return convErr
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_solve_wide_lane_fixed_rtk_arc_v2(cEpochs, count, cConfig, &out))
		})
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_wide_lane_fixed_arc_solution_free(out) })
		}
		return nil, err
	}
	return newRtkWideLaneFixedArcSolution(out)
}

func (s *RtkWideLaneFixedArcSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return s.handle.close()
}

func (s *RtkWideLaneFixedArcSolution) Branch() (uint32, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	var branch C.uint32_t
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_branch((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), &branch))
		})
	})
	runtime.KeepAlive(s)
	return uint32(branch), err
}

func (s *RtkWideLaneFixedArcSolution) Metadata() (RtkWideLaneFixedArcMetadata, error) {
	if s == nil || s.handle == nil {
		return RtkWideLaneFixedArcMetadata{}, ErrClosed
	}
	var raw C.SidereonRtkWideLaneFixedArcMetadata
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_metadata((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), &raw))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return RtkWideLaneFixedArcMetadata{}, err
	}
	wlCount, err := sizeTToInt(raw.wide_lane_ambiguity_count, "RTK wide-lane ambiguity count")
	if err != nil {
		return RtkWideLaneFixedArcMetadata{}, err
	}
	droppedCount, err := sizeTToInt(raw.dropped_cycle_slip_sat_count, "RTK dropped cycle-slip satellite count")
	if err != nil {
		return RtkWideLaneFixedArcMetadata{}, err
	}
	splitCount, err := sizeTToInt(raw.split_cycle_slip_arc_count, "RTK split cycle-slip arc count")
	if err != nil {
		return RtkWideLaneFixedArcMetadata{}, err
	}
	return RtkWideLaneFixedArcMetadata{
		IntegerMethod:            uint32(raw.integer_method),
		WideLaneFixed:            bool(raw.wide_lane_fixed),
		WideLaneAmbiguityCount:   wlCount,
		DroppedCycleSlipSatCount: droppedCount,
		SplitCycleSlipArcCount:   splitCount,
	}, nil
}

func (s *RtkWideLaneFixedArcSolution) WideLane() (*RtkWideLaneArcSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonRtkWideLaneArcSolution
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_wide_lane((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_wide_lane_arc_solution_free(out) })
		}
		return nil, err
	}
	return newRtkWideLaneArcSolution(out)
}

func (s *RtkWideLaneFixedArcSolution) IonosphereFree() (*RtkIonosphereFreeArcSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonRtkIonosphereFreeArcSolution
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_ionosphere_free((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_ionosphere_free_arc_solution_free(out) })
		}
		return nil, err
	}
	return newRtkIonosphereFreeArcSolution(out)
}

func (s *RtkWideLaneFixedArcSolution) Static() (*RtkStaticArcSolution, bool, error) {
	if s == nil || s.handle == nil {
		return nil, false, ErrClosed
	}
	var present C.bool
	var out *C.SidereonRtkStaticArcSolution
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_static((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), &present, &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_static_arc_solution_free(out) })
		}
		return nil, false, err
	}
	if !bool(present) {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_static_arc_solution_free(out) })
		}
		return nil, false, nil
	}
	sol, err := newRtkStaticArcSolution(out)
	return sol, true, err
}

func (s *RtkWideLaneFixedArcSolution) Sequential() (*RtkArcSolution, bool, error) {
	if s == nil || s.handle == nil {
		return nil, false, ErrClosed
	}
	var present C.bool
	var out *C.SidereonRtkArcSolution
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_sequential((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), &present, &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_arc_solution_free(out) })
		}
		return nil, false, err
	}
	if !bool(present) {
		if out != nil {
			withCThread(func() { C.sidereon_rtk_arc_solution_free(out) })
		}
		return nil, false, nil
	}
	sol, err := newRtkArcSolution(out)
	return sol, true, err
}

func (s *RtkWideLaneFixedArcSolution) WideLaneCycles() ([]RtkWideLaneCycleInput, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []RtkWideLaneCycleInput
	var opErr error
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		withCThread(func() {
			var written, required C.size_t
			sol := (*C.SidereonRtkWideLaneFixedArcSolution)(pointer)
			if opErr = statusErrorLocked(uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_wide_lane_cycles(sol, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("RTK wide-lane fixed arc cycles", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonRtkWideLaneCycle{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonRtkWideLaneCycle, count)
			var outPtr *C.SidereonRtkWideLaneCycle
			if count != 0 {
				outPtr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_rtk_wide_lane_fixed_arc_solution_wide_lane_cycles(sol, outPtr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			writtenCount, e := validateTwoPassCounts("RTK wide-lane fixed arc cycles", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]RtkWideLaneCycleInput, writtenCount)
			for i := 0; i < writtenCount; i++ {
				id, idErr := rtkFixedIDFromC(rows[i].id.bytes[:], "RTK wide-lane ambiguity ID")
				if idErr != nil {
					opErr = idErr
					return
				}
				result[i] = RtkWideLaneCycleInput{ID: id, Cycles: int64(rows[i].cycles)}
			}
		})
		return opErr
	})
	runtime.KeepAlive(s)
	return result, err
}

func (s *RtkWideLaneFixedArcSolution) DroppedCycleSlipSats() ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return copySurfaceTokens(s.handle, "RTK wide-lane fixed arc dropped cycle-slip satellites", func(pointer unsafe.Pointer, out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_wide_lane_fixed_arc_solution_dropped_cycle_slip_sats((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), out, length, written, required)
	})
}

func (s *RtkWideLaneFixedArcSolution) SplitCycleSlipArcs() ([]RtkArcSplitArc, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []RtkArcSplitArc
	var opErr error
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		withCThread(func() {
			result, opErr = copyRtkSplitArcs("RTK wide-lane fixed arc split cycle-slip arcs", func(out *C.SidereonRtkArcSplitArc, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtk_wide_lane_fixed_arc_solution_split_cycle_slip_arcs((*C.SidereonRtkWideLaneFixedArcSolution)(pointer), out, length, written, required)
			})
		})
		return opErr
	})
	runtime.KeepAlive(s)
	return result, err
}

func rtkFixedIDFromC(raw []C.char, label string) (string, error) {
	bytes := make([]byte, 0, len(raw))
	foundNUL := false
	for _, b := range raw {
		if b == 0 {
			foundNUL = true
			break
		}
		bytes = append(bytes, byte(b))
	}
	if !foundNUL {
		return "", errors.New("sidereon: native " + label + " is not null-terminated")
	}
	return string(bytes), nil
}
