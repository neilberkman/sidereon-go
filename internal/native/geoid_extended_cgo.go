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

func optionalNativeCString(value, name string, allocs *[]unsafe.Pointer) (*C.char, error) {
	if value == "" {
		return nil, nil
	}
	ptr, err := copyNativeCString(value, name)
	if err != nil {
		return nil, err
	}
	*allocs = append(*allocs, ptr)
	return (*C.char)(ptr), nil
}

func freeNativeAllocs(allocs []unsafe.Pointer) {
	for _, ptr := range allocs {
		freeNativeInput(ptr)
	}
}

func buildCGeoidReference(ref *GeoidReference, allocs *[]unsafe.Pointer) (*C.SidereonGeoidReferenceV1, error) {
	if ref == nil {
		return nil, nil
	}
	frame, err := optionalNativeCString(ref.ReferenceFrame, "geoid reference frame", allocs)
	if err != nil {
		return nil, err
	}
	datum, err := optionalNativeCString(ref.VerticalDatum, "geoid vertical datum", allocs)
	if err != nil {
		return nil, err
	}
	modelName, err := optionalNativeCString(ref.ModelName, "geoid model name", allocs)
	if err != nil {
		return nil, err
	}
	modelYear, err := optionalNativeCString(ref.ModelYear, "geoid model year", allocs)
	if err != nil {
		return nil, err
	}
	ellipsoid, err := optionalNativeCString(ref.ReferenceEllipsoid, "geoid reference ellipsoid", allocs)
	if err != nil {
		return nil, err
	}
	tide, err := optionalNativeCString(ref.TideSystem, "geoid tide system", allocs)
	if err != nil {
		return nil, err
	}
	epsg, err := optionalNativeCString(ref.EPSGCode, "geoid EPSG code", allocs)
	if err != nil {
		return nil, err
	}
	prescribed := C.int32_t(-1)
	if ref.PrescribedInterpolation != nil {
		if *ref.PrescribedInterpolation > 0x7fffffff {
			return nil, invalidArgument("invalid geoid prescribed interpolation")
		}
		prescribed = C.int32_t(*ref.PrescribedInterpolation)
	}
	raw := C.calloc(1, C.size_t(unsafe.Sizeof(C.SidereonGeoidReferenceV1{})))
	if raw == nil {
		return nil, errors.New("sidereon: unable to allocate geoid reference")
	}
	*allocs = append(*allocs, raw)
	out := (*C.SidereonGeoidReferenceV1)(raw)
	*out = C.SidereonGeoidReferenceV1{
		reference_frame:          frame,
		vertical_datum:           datum,
		model_name:               modelName,
		model_year:               modelYear,
		reference_ellipsoid:      ellipsoid,
		tide_system:              tide,
		epsg_code:                epsg,
		prescribed_interpolation: prescribed,
	}
	return out, nil
}

func GeoidGridFromPROJGTX(data []byte, unit uint32) (*GeoidGrid, error) {
	return geoidGridFromBytes(data, func(input *C.uint8_t, length C.size_t, out **C.SidereonGeoidGrid) uint32 {
		return uint32(C.sidereon_geoid_grid_from_proj_gtx(input, length, C.uint32_t(unit), out))
	})
}

func GeoidGridFromNGSBin(data []byte, reference *GeoidReference) (*GeoidGrid, error) {
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	cRef, err := buildCGeoidReference(reference, &allocs)
	if err != nil {
		return nil, err
	}
	return geoidGridFromBytes(data, func(input *C.uint8_t, length C.size_t, out **C.SidereonGeoidGrid) uint32 {
		return uint32(C.sidereon_geoid_grid_from_ngs_bin(input, length, cRef, out))
	})
}

func GeoidGridFromISG(data []byte) (*GeoidGrid, error) {
	return geoidGridFromBytes(data, func(input *C.uint8_t, length C.size_t, out **C.SidereonGeoidGrid) uint32 {
		return uint32(C.sidereon_geoid_grid_from_isg(input, length, out))
	})
}

func GeoidGridFromSamples(spec GeoidGridSpec, values []float64) (*GeoidGrid, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil {
		return nil, err
	}
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	cRef, err := buildCGeoidReference(spec.Reference, &allocs)
	if err != nil {
		return nil, err
	}
	var valuesPtr *C.double
	if len(values) != 0 {
		size, sizeErr := checkedNativeAllocationSize(len(values), unsafe.Sizeof(C.double(0)))
		if sizeErr != nil {
			return nil, sizeErr
		}
		mem := C.calloc(1, C.size_t(size))
		if mem == nil {
			return nil, errors.New("sidereon: unable to allocate geoid sample values")
		}
		allocs = append(allocs, mem)
		dst := unsafe.Slice((*C.double)(mem), len(values))
		for i, v := range values {
			dst[i] = C.double(v)
		}
		valuesPtr = &dst[0]
	}
	var hasNoData C.uint8_t
	if spec.HasNoData {
		hasNoData = 1
	}
	cSpec := C.SidereonGeoidGridSpecV1{
		lat_min_deg:  C.double(spec.LatMinDeg),
		lon_min_deg:  C.double(spec.LonMinDeg),
		dlat_deg:     C.double(spec.DLatDeg),
		dlon_deg:     C.double(spec.DLonDeg),
		n_lat:        C.uint32_t(spec.NLat),
		n_lon:        C.uint32_t(spec.NLon),
		registration: C.uint32_t(spec.Registration),
		row_order:    C.uint32_t(spec.RowOrder),
		unit:         C.uint32_t(spec.Unit),
		has_nodata:   hasNoData,
		nodata:       C.double(spec.NoData),
		reference:    cRef,
	}
	var pointer *C.SidereonGeoidGrid
	var callErr error
	withCThread(func() {
		callErr = statusGeoidErrorLocked(uint32(C.sidereon_geoid_grid_from_samples(&cSpec, valuesPtr, count, &pointer)))
		if callErr != nil && pointer != nil {
			C.sidereon_geoid_grid_free(pointer)
			pointer = nil
		}
	})
	runtime.KeepAlive(values)
	if callErr != nil {
		return nil, callErr
	}
	if pointer == nil {
		return nil, errors.New("sidereon: native geoid grid constructor returned no handle")
	}
	return &GeoidGrid{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_geoid_grid_free((*C.SidereonGeoidGrid)(value))
	})}, nil
}

func (g *GeoidGrid) SetReference(reference *GeoidReference) error {
	if g == nil || g.handle == nil {
		return ErrClosed
	}
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	cRef, err := buildCGeoidReference(reference, &allocs)
	if err != nil {
		return err
	}
	err = g.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geoid_grid_set_reference((*C.SidereonGeoidGrid)(pointer), cRef))
		})
	})
	runtime.KeepAlive(g)
	return err
}

func (g *GeoidGrid) CheckFrameCompatibility(coordinateFrame string) error {
	if g == nil || g.handle == nil {
		return ErrClosed
	}
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	frame, err := optionalNativeCString(coordinateFrame, "geoid coordinate frame", &allocs)
	if err != nil {
		return err
	}
	err = g.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geoid_grid_check_frame_compatibility((*C.SidereonGeoidGrid)(pointer), frame))
		})
	})
	runtime.KeepAlive(g)
	return err
}

func (g *GeoidGrid) Reference() (GeoidReference, error) {
	if g == nil || g.handle == nil {
		return GeoidReference{}, ErrClosed
	}
	var out GeoidReference
	err := g.handle.with(func(pointer unsafe.Pointer) error {
		grid := (*C.SidereonGeoidGrid)(pointer)
		var callErr error
		withCThread(func() {
			readField := func(field uint32) (string, error) {
				raw, err := copyNativeBytesLocked("geoid reference text", func(buf *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_geoid_grid_reference_text(grid, C.uint32_t(field), buf, n, written, required)
				})
				return string(raw), err
			}
			if out.ReferenceFrame, callErr = readField(GeoidReferenceFieldReferenceFrameValue); callErr != nil {
				return
			}
			if out.VerticalDatum, callErr = readField(GeoidReferenceFieldVerticalDatumValue); callErr != nil {
				return
			}
			if out.ModelName, callErr = readField(GeoidReferenceFieldModelNameValue); callErr != nil {
				return
			}
			if out.ModelYear, callErr = readField(GeoidReferenceFieldModelYearValue); callErr != nil {
				return
			}
			if out.ReferenceEllipsoid, callErr = readField(GeoidReferenceFieldReferenceEllipsoidValue); callErr != nil {
				return
			}
			if out.TideSystem, callErr = readField(GeoidReferenceFieldTideSystemValue); callErr != nil {
				return
			}
			if out.EPSGCode, callErr = readField(GeoidReferenceFieldEPSGCodeValue); callErr != nil {
				return
			}
			var raw C.int32_t
			if callErr = statusErrorLocked(uint32(C.sidereon_geoid_grid_prescribed_interpolation(grid, &raw))); callErr != nil {
				return
			}
			if raw >= 0 {
				v := uint32(raw)
				out.PrescribedInterpolation = &v
			}
		})
		return callErr
	})
	runtime.KeepAlive(g)
	if err != nil {
		return GeoidReference{}, err
	}
	return out, nil
}

func (g *GeoidGrid) ReferenceText(field uint32) (string, error) {
	if g == nil || g.handle == nil {
		return "", ErrClosed
	}
	var bytes []byte
	err := g.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		bytes, callErr = copyNativeBytes("geoid reference text", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_geoid_grid_reference_text((*C.SidereonGeoidGrid)(pointer), C.uint32_t(field), out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(g)
	return string(bytes), err
}

func (g *GeoidGrid) PrescribedInterpolation() (uint32, bool, error) {
	if g == nil || g.handle == nil {
		return 0, false, ErrClosed
	}
	var raw C.int32_t
	err := g.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geoid_grid_prescribed_interpolation((*C.SidereonGeoidGrid)(pointer), &raw))
		})
	})
	runtime.KeepAlive(g)
	if err != nil {
		return 0, false, err
	}
	if raw < 0 {
		return 0, false, nil
	}
	return uint32(raw), true, nil
}

func (g *GeoidGrid) Query(query GeoidQuery) (GeoidQueryResult, error) {
	if g == nil || g.handle == nil {
		return GeoidQueryResult{}, ErrClosed
	}
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	frame, err := optionalNativeCString(query.CoordinateFrame, "geoid coordinate frame", &allocs)
	if err != nil {
		return GeoidQueryResult{}, err
	}
	var degFlag, allowGapFlag C.uint8_t
	if query.Degrees {
		degFlag = 1
	}
	if query.AllowGap {
		allowGapFlag = 1
	}
	cQuery := C.SidereonGeoidQueryV1{
		kind:             C.uint32_t(query.Kind),
		method:           C.uint32_t(query.Method),
		latitude:         C.double(query.Latitude),
		longitude:        C.double(query.Longitude),
		height_m:         C.double(query.HeightM),
		coordinate_frame: frame,
		degrees:          degFlag,
		allow_gap:        allowGapFlag,
	}
	var out C.SidereonGeoidQueryResult
	err = g.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geoid_grid_query((*C.SidereonGeoidGrid)(pointer), &cQuery, &out))
		})
	})
	runtime.KeepAlive(g)
	if err != nil {
		return GeoidQueryResult{}, err
	}
	return GeoidQueryResult{
		HasValue: out.has_value != 0,
		ValueM:   float64(out.value_m),
	}, nil
}
