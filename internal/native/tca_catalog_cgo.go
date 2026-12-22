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

type TCACatalogScreeningReport struct {
	handle *positioningHandle
}

func tcaCatalogReportFromPointer(pointer *C.SidereonTcaCatalogScreeningReport) (*TCACatalogScreeningReport, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native TCA catalog screening report constructor returned no handle")
	}
	return &TCACatalogScreeningReport{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_tca_catalog_report_free((*C.SidereonTcaCatalogScreeningReport)(value))
	})}, nil
}

func DefaultTCACatalogScreeningOptions() (TCACatalogScreeningOptions, error) {
	var raw C.SidereonTcaCatalogScreeningOptionsV1
	withCThread(func() {
		raw = C.sidereon_tca_catalog_screening_options_v1_default()
	})
	return TCACatalogScreeningOptions{
		Finder: TCAFinderOptions{
			CoarseStepSeconds:    float64(raw.finder.coarse_step_seconds),
			TimeToleranceSeconds: float64(raw.finder.time_tolerance_seconds),
		},
		MaxGridMemoryBytes: uint64(raw.max_grid_memory_bytes),
		Parallel:           raw.parallel != 0,
	}, nil
}

func ScreenTCACatalog(catalog []TCACatalogEntry, startJDWhole, startJDFraction, endJDWhole, endJDFraction, missDistanceThresholdKm float64, options *TCACatalogScreeningOptions) (*TCACatalogScreeningReport, error) {
	count, err := checkedNativeSize(len(catalog))
	if err != nil {
		return nil, err
	}
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	var rowsPtr *C.SidereonTcaCatalogEntry
	if len(catalog) != 0 {
		size, sizeErr := checkedNativeAllocationSize(len(catalog), unsafe.Sizeof(C.SidereonTcaCatalogEntry{}))
		if sizeErr != nil {
			return nil, sizeErr
		}
		mem := C.calloc(1, C.size_t(size))
		if mem == nil {
			return nil, errors.New("sidereon: unable to allocate TCA catalog entries")
		}
		allocs = append(allocs, mem)
		dst := unsafe.Slice((*C.SidereonTcaCatalogEntry)(mem), len(catalog))
		for i, entry := range catalog {
			namePtr, nameErr := copyNativeCString(entry.Name, "TCA catalog entry name")
			if nameErr != nil {
				return nil, nameErr
			}
			allocs = append(allocs, namePtr)
			line1Ptr, line1Err := copyNativeCString(entry.Line1, "TCA catalog entry line1")
			if line1Err != nil {
				return nil, line1Err
			}
			allocs = append(allocs, line1Ptr)
			line2Ptr, line2Err := copyNativeCString(entry.Line2, "TCA catalog entry line2")
			if line2Err != nil {
				return nil, line2Err
			}
			allocs = append(allocs, line2Ptr)
			dst[i] = C.SidereonTcaCatalogEntry{
				name:    (*C.char)(namePtr),
				line1:   (*C.char)(line1Ptr),
				line2:   (*C.char)(line2Ptr),
				opsmode: C.uint32_t(entry.OpsMode),
			}
		}
		rowsPtr = &dst[0]
	}
	var cOptsPtr *C.SidereonTcaCatalogScreeningOptionsV1
	var cOpts C.SidereonTcaCatalogScreeningOptionsV1
	if options != nil {
		var par C.uint8_t
		if options.Parallel {
			par = 1
		}
		cOpts = C.SidereonTcaCatalogScreeningOptionsV1{
			finder: C.SidereonTcaFinderOptions{
				coarse_step_seconds:    C.double(options.Finder.CoarseStepSeconds),
				time_tolerance_seconds: C.double(options.Finder.TimeToleranceSeconds),
			},
			max_grid_memory_bytes: C.uint64_t(options.MaxGridMemoryBytes),
			parallel:              par,
		}
		cOptsPtr = &cOpts
	}
	var pointer *C.SidereonTcaCatalogScreeningReport
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_screen_tca_catalog(
			rowsPtr,
			count,
			C.double(startJDWhole),
			C.double(startJDFraction),
			C.double(endJDWhole),
			C.double(endJDFraction),
			C.double(missDistanceThresholdKm),
			cOptsPtr,
			&pointer,
		))
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_tca_catalog_report_free(pointer) })
		}
		return nil, err
	}
	return tcaCatalogReportFromPointer(pointer)
}

func (r *TCACatalogScreeningReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}

func (r *TCACatalogScreeningReport) Hits() ([]TCACatalogHit, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var out []TCACatalogHit
	err := r.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			var written, required C.size_t
			if callErr = statusErrorLocked(uint32(C.sidereon_tca_catalog_report_hits((*C.SidereonTcaCatalogScreeningReport)(pointer), nil, 0, &written, &required))); callErr != nil {
				return
			}
			requiredInt, convErr := sizeTToInt(required, "TCA catalog hit count")
			if convErr != nil {
				callErr = convErr
				return
			}
			if _, convErr = writtenToInt(written, 0, "TCA catalog hits query written count"); convErr != nil {
				callErr = convErr
				return
			}
			if requiredInt == 0 {
				out = []TCACatalogHit{}
				return
			}
			if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonTcaCatalogHit{})); allocErr != nil {
				callErr = allocErr
				return
			}
			buf := make([]C.SidereonTcaCatalogHit, requiredInt)
			written, required = 0, 0
			if callErr = statusErrorLocked(uint32(C.sidereon_tca_catalog_report_hits((*C.SidereonTcaCatalogScreeningReport)(pointer), &buf[0], C.size_t(len(buf)), &written, &required))); callErr != nil {
				return
			}
			count, countErr := validateTwoPassCounts("TCA catalog hits", len(buf), requiredInt, uint64(written), uint64(required))
			if countErr != nil {
				callErr = countErr
				return
			}
			out = make([]TCACatalogHit, count)
			for i := 0; i < count; i++ {
				out[i] = TCACatalogHit{
					PrimaryIndex:   uint64(buf[i].primary_index),
					SecondaryIndex: uint64(buf[i].secondary_index),
					Candidate:      tcaCandidateFromC(buf[i].candidate),
				}
			}
		})
		return callErr
	})
	runtime.KeepAlive(r)
	return out, err
}

func (r *TCACatalogScreeningReport) HitName(hitIndex int, secondary bool) (string, error) {
	if r == nil || r.handle == nil {
		return "", ErrClosed
	}
	cIndex, err := cSize(hitIndex, "TCA catalog hit index")
	if err != nil {
		return "", err
	}
	var secFlag C.uint8_t
	if secondary {
		secFlag = 1
	}
	var bytes []byte
	err = r.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		bytes, callErr = copyNativeBytes("TCA catalog hit name", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tca_catalog_report_hit_name((*C.SidereonTcaCatalogScreeningReport)(pointer), cIndex, secFlag, out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(r)
	return string(bytes), err
}

func (r *TCACatalogScreeningReport) ErrorsJSON() ([]byte, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var bytes []byte
	err := r.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		bytes, callErr = copyNativeBytes("TCA catalog errors JSON", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_tca_catalog_report_errors_json((*C.SidereonTcaCatalogScreeningReport)(pointer), out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(r)
	return bytes, err
}

func (r *TCACatalogScreeningReport) StageCounts() (TCACatalogStageCounts, error) {
	if r == nil || r.handle == nil {
		return TCACatalogStageCounts{}, ErrClosed
	}
	var out C.SidereonTcaCatalogStageCounts
	err := r.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_tca_catalog_report_stage_counts((*C.SidereonTcaCatalogScreeningReport)(pointer), &out))
		})
	})
	runtime.KeepAlive(r)
	return TCACatalogStageCounts{
		PairsTotal:             uint64(out.pairs_total),
		DiscardedRadial:        uint64(out.discarded_radial),
		DiscardedOrbitGeometry: uint64(out.discarded_orbit_geometry),
		DiscardedTimeWindow:    uint64(out.discarded_time_window),
		DiscardedGrid:          uint64(out.discarded_grid),
		SearchedPairs:          uint64(out.searched_pairs),
		UnboundedSatellites:    uint64(out.unbounded_satellites),
		TimeTiles:              uint64(out.time_tiles),
	}, err
}
