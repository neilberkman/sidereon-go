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

// tecOwned is the shared lifetime of the owned TEC result handles.
type tecOwned struct {
	_        noCopy
	resource *resource
	cleanup  runtime.Cleanup
}

func (h *tecOwned) closeOwned() error {
	if h == nil || h.resource == nil {
		return nil
	}
	if err := h.resource.close(); err != nil {
		return err
	}
	h.cleanup.Stop()
	return nil
}

func (h *tecOwned) with(fn func(unsafe.Pointer) error) error {
	if h == nil || h.resource == nil {
		return ErrClosed
	}
	err := h.resource.with(fn)
	runtime.KeepAlive(h)
	return err
}

// tecOwnedPair locks both handles in the module's canonical address order, so
// comparisons in either argument order cannot block each other while a close
// is pending on both handles.
func tecOwnedPair(left, right *tecOwned, fn func(a, b unsafe.Pointer) error) error {
	if left == nil || right == nil || left.resource == nil || right.resource == nil {
		return ErrClosed
	}
	err := withNativeHandles([]nativeHandleInput{{resource: left.resource}, {resource: right.resource}}, func(pointers []unsafe.Pointer) error {
		return fn(pointers[0], pointers[1])
	})
	runtime.KeepAlive(left)
	runtime.KeepAlive(right)
	return err
}

func tecEqual(call func(*C.bool) C.enum_SidereonStatus) (bool, error) {
	var out C.bool
	err := callStatus(func() uint32 { return uint32(call(&out)) })
	return bool(out), err
}

func tecDouble(call func(*C.double) C.enum_SidereonStatus) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 { return uint32(call(&out)) })
	return float64(out), err
}

func tecText(label string, call nativeBytesCall) (string, error) {
	b, err := copyNativeBytes(label, call)
	return string(b), err
}

func cTecConfig(c TecConfig) C.SidereonTecConfig {
	return C.SidereonTecConfig{shell_height_m: C.double(c.ShellHeightM), earth_radius_m: C.double(c.EarthRadiusM)}
}

// cTecDualObservation copies the two identifiers into C strings. The returned
// release function must run after the last native read of the value.
func cTecDualObservation(o PppDualFrequencyObservation) (C.SidereonPppDualFrequencyObservation, func(), error) {
	satellite, err := cString(o.SatelliteID)
	if err != nil {
		return C.SidereonPppDualFrequencyObservation{}, func() {}, err
	}
	ambiguity, err := cString(o.AmbiguityID)
	if err != nil {
		C.free(unsafe.Pointer(satellite))
		return C.SidereonPppDualFrequencyObservation{}, func() {}, err
	}
	value := C.SidereonPppDualFrequencyObservation{
		satellite_id: satellite, ambiguity_id: ambiguity,
		p1_m: C.double(o.P1M), p2_m: C.double(o.P2M), phi1_cyc: C.double(o.Phi1Cycles), phi2_cyc: C.double(o.Phi2Cycles),
		f1_hz: C.double(o.F1Hz), f2_hz: C.double(o.F2Hz),
		has_lli1: C.bool(o.HasLLI1), lli1: C.int64_t(o.LLI1), has_lli2: C.bool(o.HasLLI2), lli2: C.int64_t(o.LLI2),
	}
	return value, func() { C.free(unsafe.Pointer(satellite)); C.free(unsafe.Pointer(ambiguity)) }, nil
}

type tecArena struct{ releases []func() }

func (a *tecArena) free() {
	for _, release := range a.releases {
		release()
	}
	a.releases = nil
}

func (a *tecArena) observation(o TecObservation) (C.SidereonTecObservation, error) {
	raw, release, err := cTecDualObservation(o.Observation)
	if err != nil {
		return C.SidereonTecObservation{}, err
	}
	a.releases = append(a.releases, release)
	return C.SidereonTecObservation{observation: raw, elevation_rad: C.double(o.ElevationRad), azimuth_rad: C.double(o.AzimuthRad)}, nil
}

func (a *tecArena) epoch(e TecEpoch) (C.SidereonTecEpoch, error) {
	out := C.SidereonTecEpoch{time_s: C.double(e.TimeS), receiver_latitude_rad: C.double(e.ReceiverLatitudeRad), receiver_longitude_rad: C.double(e.ReceiverLongitudeRad)}
	count := len(e.Observations)
	if count == 0 {
		return out, nil
	}
	if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonTecObservation{})); err != nil {
		return out, err
	}
	block := C.calloc(C.size_t(count), C.size_t(unsafe.Sizeof(C.SidereonTecObservation{})))
	if block == nil {
		return out, invalidArgument("unable to allocate TEC epoch observations")
	}
	a.releases = append(a.releases, func() { C.free(block) })
	rows := unsafe.Slice((*C.SidereonTecObservation)(block), count)
	for i, row := range e.Observations {
		value, err := a.observation(row)
		if err != nil {
			return out, err
		}
		rows[i] = value
	}
	out.observations = (*C.SidereonTecObservation)(block)
	out.observation_count = C.size_t(count)
	return out, nil
}

// TecErrorKindCount is the number of refusal kinds the vendored header declares.
const TecErrorKindCount = uint32(C.SIDEREON_TEC_ERROR_KIND_INSUFFICIENT_ARC_SAMPLES) + 1

// TecErrorText returns the engine text of one TEC refusal kind. The native
// entry takes the kind as a C enum, so a value the header does not declare is
// refused here and never crosses the boundary.
func TecErrorText(kind uint32) (string, error) {
	if kind >= TecErrorKindCount {
		return "", invalidArgument("TEC error kind is not a declared value")
	}
	return tecText("TEC error text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_tec_error_text(C.enum_SidereonTecErrorKind(kind), out, n, w, r)
	})
}

func TecConfigDefault() (TecConfig, error) {
	var out C.SidereonTecConfig
	err := callStatus(func() uint32 { return uint32(C.sidereon_tec_config_default(&out)) })
	return TecConfig{ShellHeightM: float64(out.shell_height_m), EarthRadiusM: float64(out.earth_radius_m)}, err
}

func TecConfigValidate(c TecConfig) error {
	return callStatus(func() uint32 { return uint32(C.sidereon_tec_config_validate(cTecConfig(c))) })
}

func TecCodeGeometryFreeM(o PppDualFrequencyObservation) (float64, error) {
	raw, release, err := cTecDualObservation(o)
	if err != nil {
		return 0, err
	}
	defer release()
	return tecDouble(func(out *C.double) C.enum_SidereonStatus { return C.sidereon_tec_code_geometry_free_m(&raw, out) })
}

func TecPhaseGeometryFreeM(o PppDualFrequencyObservation) (float64, error) {
	raw, release, err := cTecDualObservation(o)
	if err != nil {
		return 0, err
	}
	defer release()
	return tecDouble(func(out *C.double) C.enum_SidereonStatus { return C.sidereon_tec_phase_geometry_free_m(&raw, out) })
}

func TecSlantFromCodeGeometryFreeM(value, f1Hz, f2Hz float64) (float64, error) {
	return tecDouble(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_tec_slant_from_code_geometry_free_m(C.double(value), C.double(f1Hz), C.double(f2Hz), out)
	})
}

func TecSlantFromPhaseGeometryFreeM(value, f1Hz, f2Hz float64) (float64, error) {
	return tecDouble(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_tec_slant_from_phase_geometry_free_m(C.double(value), C.double(f1Hz), C.double(f2Hz), out)
	})
}

func TecThinShellMappingFunction(elevationRad float64, c TecConfig) (float64, error) {
	return tecDouble(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_tec_thin_shell_mapping_function(C.double(elevationRad), cTecConfig(c), out)
	})
}

func TecVerticalFromSlant(slantTECU, elevationRad float64, c TecConfig) (float64, error) {
	return tecDouble(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_tec_vertical_from_slant(C.double(slantTECU), C.double(elevationRad), cTecConfig(c), out)
	})
}

func publicTecPiercePoint(p C.SidereonTecIonosphericPiercePoint) TecPiercePoint {
	return TecPiercePoint{LatitudeRad: float64(p.latitude_rad), LongitudeRad: float64(p.longitude_rad), LatitudeDeg: float64(p.latitude_deg), LongitudeDeg: float64(p.longitude_deg), EarthCentralAngleRad: float64(p.earth_central_angle_rad), ShellHeightM: float64(p.shell_height_m)}
}

func TecIonosphericPiercePoint(latitudeRad, longitudeRad, elevationRad, azimuthRad float64, c TecConfig) (TecPiercePoint, error) {
	var out C.SidereonTecIonosphericPiercePoint
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tec_ionospheric_pierce_point(C.double(latitudeRad), C.double(longitudeRad), C.double(elevationRad), C.double(azimuthRad), cTecConfig(c), &out))
	})
	if err != nil {
		return TecPiercePoint{}, err
	}
	return publicTecPiercePoint(out), nil
}

func TecObservationEqual(left, right TecObservation) (bool, error) {
	var arena tecArena
	defer arena.free()
	a, err := arena.observation(left)
	if err != nil {
		return false, err
	}
	b, err := arena.observation(right)
	if err != nil {
		return false, err
	}
	return tecEqual(func(out *C.bool) C.enum_SidereonStatus { return C.sidereon_tec_observation_equal(&a, &b, out) })
}

func TecEpochEqual(left, right TecEpoch) (bool, error) {
	var arena tecArena
	defer arena.free()
	a, err := arena.epoch(left)
	if err != nil {
		return false, err
	}
	b, err := arena.epoch(right)
	if err != nil {
		return false, err
	}
	return tecEqual(func(out *C.bool) C.enum_SidereonStatus { return C.sidereon_tec_epoch_equal(&a, &b, out) })
}

// TecCodeSlantEstimate owns one code-derived slant estimate.
type TecCodeSlantEstimate struct{ tecOwned }

func EstimateTecCodeSlant(o PppDualFrequencyObservation) (*TecCodeSlantEstimate, error) {
	raw, release, err := cTecDualObservation(o)
	if err != nil {
		return nil, err
	}
	defer release()
	var pointer *C.SidereonTecCodeSlantEstimate
	if err := callStatus(func() uint32 { return uint32(C.sidereon_tec_estimate_code_slant(&raw, &pointer)) }); err != nil {
		if pointer != nil {
			C.sidereon_tec_code_slant_estimate_free(pointer)
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("TEC code slant estimate")
	}
	h := &TecCodeSlantEstimate{}
	h.resource = &resource{ptr: unsafe.Pointer(pointer), release: func(p unsafe.Pointer) {
		C.sidereon_tec_code_slant_estimate_free((*C.SidereonTecCodeSlantEstimate)(p))
	}}
	h.cleanup = runtime.AddCleanup(h, cleanupResource, h.resource)
	return h, nil
}

func (h *TecCodeSlantEstimate) owned() *tecOwned {
	if h == nil {
		return nil
	}
	return &h.tecOwned
}

func (h *TecCodeSlantEstimate) Close() error { return h.owned().closeOwned() }

func (h *TecCodeSlantEstimate) Info() (TecSlantInfo, error) {
	var out C.SidereonTecCodeSlantEstimateInfo
	err := h.owned().with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tec_code_slant_estimate_info((*C.SidereonTecCodeSlantEstimate)(p), &out))
		})
	})
	if err != nil {
		return TecSlantInfo{}, err
	}
	return TecSlantInfo{GeometryFreeM: float64(out.code_geometry_free_m), SlantTECU: float64(out.slant_tec_tecu)}, nil
}

func (h *TecCodeSlantEstimate) SatelliteID() (value string, err error) {
	err = h.owned().with(func(p unsafe.Pointer) error {
		value, err = tecText("TEC code slant estimate satellite identifier", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tec_code_slant_estimate_satellite_id((*C.SidereonTecCodeSlantEstimate)(p), out, n, w, r)
		})
		return err
	})
	return value, err
}

func (h *TecCodeSlantEstimate) AmbiguityID() (value string, err error) {
	err = h.owned().with(func(p unsafe.Pointer) error {
		value, err = tecText("TEC code slant estimate ambiguity identifier", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tec_code_slant_estimate_ambiguity_id((*C.SidereonTecCodeSlantEstimate)(p), out, n, w, r)
		})
		return err
	})
	return value, err
}

func (h *TecCodeSlantEstimate) Equal(other *TecCodeSlantEstimate) (equal bool, err error) {
	err = tecOwnedPair(h.owned(), other.owned(), func(a, b unsafe.Pointer) error {
		equal, err = tecEqual(func(out *C.bool) C.enum_SidereonStatus {
			return C.sidereon_tec_code_slant_estimate_equal((*C.SidereonTecCodeSlantEstimate)(a), (*C.SidereonTecCodeSlantEstimate)(b), out)
		})
		return err
	})
	return equal, err
}

// TecPhaseSlantEstimate owns one phase-derived slant estimate.
type TecPhaseSlantEstimate struct{ tecOwned }

func EstimateTecPhaseSlant(o PppDualFrequencyObservation) (*TecPhaseSlantEstimate, error) {
	raw, release, err := cTecDualObservation(o)
	if err != nil {
		return nil, err
	}
	defer release()
	var pointer *C.SidereonTecPhaseSlantEstimate
	if err := callStatus(func() uint32 { return uint32(C.sidereon_tec_estimate_phase_slant(&raw, &pointer)) }); err != nil {
		if pointer != nil {
			C.sidereon_tec_phase_slant_estimate_free(pointer)
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("TEC phase slant estimate")
	}
	h := &TecPhaseSlantEstimate{}
	h.resource = &resource{ptr: unsafe.Pointer(pointer), release: func(p unsafe.Pointer) {
		C.sidereon_tec_phase_slant_estimate_free((*C.SidereonTecPhaseSlantEstimate)(p))
	}}
	h.cleanup = runtime.AddCleanup(h, cleanupResource, h.resource)
	return h, nil
}

func (h *TecPhaseSlantEstimate) owned() *tecOwned {
	if h == nil {
		return nil
	}
	return &h.tecOwned
}

func (h *TecPhaseSlantEstimate) Close() error { return h.owned().closeOwned() }

func (h *TecPhaseSlantEstimate) Info() (TecSlantInfo, error) {
	var out C.SidereonTecPhaseSlantEstimateInfo
	err := h.owned().with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tec_phase_slant_estimate_info((*C.SidereonTecPhaseSlantEstimate)(p), &out))
		})
	})
	if err != nil {
		return TecSlantInfo{}, err
	}
	return TecSlantInfo{GeometryFreeM: float64(out.phase_geometry_free_m), SlantTECU: float64(out.slant_tec_tecu)}, nil
}

func (h *TecPhaseSlantEstimate) SatelliteID() (value string, err error) {
	err = h.owned().with(func(p unsafe.Pointer) error {
		value, err = tecText("TEC phase slant estimate satellite identifier", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tec_phase_slant_estimate_satellite_id((*C.SidereonTecPhaseSlantEstimate)(p), out, n, w, r)
		})
		return err
	})
	return value, err
}

func (h *TecPhaseSlantEstimate) AmbiguityID() (value string, err error) {
	err = h.owned().with(func(p unsafe.Pointer) error {
		value, err = tecText("TEC phase slant estimate ambiguity identifier", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tec_phase_slant_estimate_ambiguity_id((*C.SidereonTecPhaseSlantEstimate)(p), out, n, w, r)
		})
		return err
	})
	return value, err
}

func (h *TecPhaseSlantEstimate) Equal(other *TecPhaseSlantEstimate) (equal bool, err error) {
	err = tecOwnedPair(h.owned(), other.owned(), func(a, b unsafe.Pointer) error {
		equal, err = tecEqual(func(out *C.bool) C.enum_SidereonStatus {
			return C.sidereon_tec_phase_slant_estimate_equal((*C.SidereonTecPhaseSlantEstimate)(a), (*C.SidereonTecPhaseSlantEstimate)(b), out)
		})
		return err
	})
	return equal, err
}

// TecLevelingResult owns one leveled arc.
type TecLevelingResult struct{ tecOwned }

func LevelTecSlantArc(samples []TecLevelingSample, c TecConfig) (*TecLevelingResult, error) {
	if _, err := checkedNativeAllocationSize(len(samples)+1, unsafe.Sizeof(C.SidereonTecLevelingSample{})); err != nil {
		return nil, err
	}
	// One spare element keeps the pointer non-NULL for an empty arc, which the
	// engine refuses by its own rule.
	rows := make([]C.SidereonTecLevelingSample, len(samples)+1)
	for i, s := range samples {
		rows[i] = C.SidereonTecLevelingSample{code_slant_tec_tecu: C.double(s.CodeSlantTECU), phase_slant_tec_tecu: C.double(s.PhaseSlantTECU), elevation_rad: C.double(s.ElevationRad)}
	}
	var pointer *C.SidereonTecLevelingResult
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_tec_level_slant_arc(&rows[0], C.size_t(len(samples)), cTecConfig(c), &pointer))
	}); err != nil {
		if pointer != nil {
			C.sidereon_tec_leveling_result_free(pointer)
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("TEC leveling result")
	}
	h := &TecLevelingResult{}
	h.resource = &resource{ptr: unsafe.Pointer(pointer), release: func(p unsafe.Pointer) {
		C.sidereon_tec_leveling_result_free((*C.SidereonTecLevelingResult)(p))
	}}
	h.cleanup = runtime.AddCleanup(h, cleanupResource, h.resource)
	return h, nil
}

func (h *TecLevelingResult) owned() *tecOwned {
	if h == nil {
		return nil
	}
	return &h.tecOwned
}

func (h *TecLevelingResult) Close() error { return h.owned().closeOwned() }

// Info returns the phase bias in TECU and the sample count.
func (h *TecLevelingResult) Info() (float64, int, error) {
	var bias C.double
	var count C.size_t
	err := h.owned().with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tec_leveling_result_info((*C.SidereonTecLevelingResult)(p), &bias, &count))
		})
	})
	if err != nil {
		return 0, 0, err
	}
	n, err := sizeTToInt(count, "TEC leveling sample count")
	return float64(bias), n, err
}

func (h *TecLevelingResult) Samples() ([]TecLeveledSample, error) {
	var out []TecLeveledSample
	err := h.owned().with(func(p unsafe.Pointer) error {
		result := (*C.SidereonTecLevelingResult)(p)
		return withCThreadError(func() error {
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_tec_leveling_result_samples(result, nil, 0, &written, &required))); err != nil {
				return err
			}
			count, err := validateNativeQuery("TEC leveled samples", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonTecLeveledSample{})); err != nil {
				return err
			}
			out = make([]TecLeveledSample, count)
			if count == 0 {
				return nil
			}
			rows := make([]C.SidereonTecLeveledSample, count)
			written, required = 0, 0
			if err := statusErrorLocked(uint32(C.sidereon_tec_leveling_result_samples(result, &rows[0], C.size_t(count), &written, &required))); err != nil {
				return err
			}
			if _, err := validateTwoPassCounts("TEC leveled samples", count, count, uint64(written), uint64(required)); err != nil {
				return err
			}
			for i, row := range rows {
				out[i] = TecLeveledSample{CodeSlantTECU: float64(row.code_slant_tec_tecu), PhaseSlantTECU: float64(row.phase_slant_tec_tecu), LeveledSlantTECU: float64(row.leveled_slant_tec_tecu), MappingFunction: float64(row.mapping_function), VerticalTECU: float64(row.vertical_tec_tecu)}
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (h *TecLevelingResult) Equal(other *TecLevelingResult) (equal bool, err error) {
	err = tecOwnedPair(h.owned(), other.owned(), func(a, b unsafe.Pointer) error {
		equal, err = tecEqual(func(out *C.bool) C.enum_SidereonStatus {
			return C.sidereon_tec_leveling_result_equal((*C.SidereonTecLevelingResult)(a), (*C.SidereonTecLevelingResult)(b), out)
		})
		return err
	})
	return equal, err
}

// TecEstimate owns the arcs of one stream estimate.
type TecEstimate struct{ tecOwned }

func EstimateTec(epochs []TecEpoch, c TecConfig) (*TecEstimate, error) {
	var arena tecArena
	defer arena.free()
	if _, err := checkedNativeAllocationSize(len(epochs)+1, unsafe.Sizeof(C.SidereonTecEpoch{})); err != nil {
		return nil, err
	}
	// One spare element keeps the pointer non-NULL for an empty stream, which
	// the engine refuses by its own rule.
	rows := make([]C.SidereonTecEpoch, len(epochs)+1)
	for i, e := range epochs {
		value, err := arena.epoch(e)
		if err != nil {
			return nil, err
		}
		rows[i] = value
	}
	var pointer *C.SidereonTecEstimate
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_tec_estimate(&rows[0], C.size_t(len(epochs)), cTecConfig(c), &pointer))
	}); err != nil {
		if pointer != nil {
			C.sidereon_tec_estimate_free(pointer)
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("TEC estimate")
	}
	h := &TecEstimate{}
	h.resource = &resource{ptr: unsafe.Pointer(pointer), release: func(p unsafe.Pointer) {
		C.sidereon_tec_estimate_free((*C.SidereonTecEstimate)(p))
	}}
	h.cleanup = runtime.AddCleanup(h, cleanupResource, h.resource)
	return h, nil
}

func (h *TecEstimate) owned() *tecOwned {
	if h == nil {
		return nil
	}
	return &h.tecOwned
}

func (h *TecEstimate) Close() error { return h.owned().closeOwned() }

func (h *TecEstimate) ArcCount() (int, error) {
	var count C.size_t
	err := h.owned().with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_tec_estimate_arc_count((*C.SidereonTecEstimate)(p), &count)) })
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "TEC estimate arc count")
}

// ArcInfo returns one arc's phase bias in TECU and its sample count.
func (h *TecEstimate) ArcInfo(arc int) (float64, int, error) {
	index, err := cSize(arc, "TEC estimate arc index")
	if err != nil {
		return 0, 0, err
	}
	var bias C.double
	var count C.size_t
	err = h.owned().with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tec_estimate_arc_info((*C.SidereonTecEstimate)(p), index, &bias, &count))
		})
	})
	if err != nil {
		return 0, 0, err
	}
	n, err := sizeTToInt(count, "TEC estimate arc sample count")
	return float64(bias), n, err
}

func (h *TecEstimate) ArcSatelliteID(arc int) (value string, err error) {
	index, err := cSize(arc, "TEC estimate arc index")
	if err != nil {
		return "", err
	}
	err = h.owned().with(func(p unsafe.Pointer) error {
		value, err = tecText("TEC estimate arc satellite identifier", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tec_estimate_arc_satellite_id((*C.SidereonTecEstimate)(p), index, out, n, w, r)
		})
		return err
	})
	return value, err
}

func (h *TecEstimate) ArcAmbiguityID(arc int) (value string, err error) {
	index, err := cSize(arc, "TEC estimate arc index")
	if err != nil {
		return "", err
	}
	err = h.owned().with(func(p unsafe.Pointer) error {
		value, err = tecText("TEC estimate arc ambiguity identifier", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tec_estimate_arc_ambiguity_id((*C.SidereonTecEstimate)(p), index, out, n, w, r)
		})
		return err
	})
	return value, err
}

func (h *TecEstimate) Sample(arc, sample int) (TecEstimateSample, error) {
	arcIndex, err := cSize(arc, "TEC estimate arc index")
	if err != nil {
		return TecEstimateSample{}, err
	}
	sampleIndex, err := cSize(sample, "TEC estimate sample index")
	if err != nil {
		return TecEstimateSample{}, err
	}
	var out C.SidereonTecEstimateSample
	err = h.owned().with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tec_estimate_sample((*C.SidereonTecEstimate)(p), arcIndex, sampleIndex, &out))
		})
	})
	if err != nil {
		return TecEstimateSample{}, err
	}
	return TecEstimateSample{
		TimeS: float64(out.time_s), ElevationRad: float64(out.elevation_rad), AzimuthRad: float64(out.azimuth_rad),
		CodeGeometryFreeM: float64(out.code_geometry_free_m), PhaseGeometryFreeM: float64(out.phase_geometry_free_m),
		CodeSlantTECU: float64(out.code_slant_tec_tecu), PhaseSlantTECU: float64(out.phase_slant_tec_tecu), LeveledSlantTECU: float64(out.leveled_slant_tec_tecu),
		MappingFunction: float64(out.mapping_function), VerticalTECU: float64(out.vertical_tec_tecu),
		PiercePoint: publicTecPiercePoint(out.pierce_point),
	}, nil
}

func (h *TecEstimate) Equal(other *TecEstimate) (equal bool, err error) {
	err = tecOwnedPair(h.owned(), other.owned(), func(a, b unsafe.Pointer) error {
		equal, err = tecEqual(func(out *C.bool) C.enum_SidereonStatus {
			return C.sidereon_tec_estimate_equal((*C.SidereonTecEstimate)(a), (*C.SidereonTecEstimate)(b), out)
		})
		return err
	})
	return equal, err
}
