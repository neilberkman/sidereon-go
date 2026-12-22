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

type GeodesicEllipsoid struct {
	handle *positioningHandle
}

type GeodesicPolygon struct {
	handle *positioningHandle
}

func geodesicEllipsoidFromPointer(pointer *C.SidereonGeodesicEllipsoid) (*GeodesicEllipsoid, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native geodesic ellipsoid constructor returned no handle")
	}
	return &GeodesicEllipsoid{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_geodesic_ellipsoid_free((*C.SidereonGeodesicEllipsoid)(value))
	})}, nil
}

func geodesicPolygonFromPointer(pointer *C.SidereonGeodesicPolygon) (*GeodesicPolygon, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native geodesic polygon constructor returned no handle")
	}
	return &GeodesicPolygon{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_geodesic_polygon_free((*C.SidereonGeodesicPolygon)(value))
	})}, nil
}

func NewGeodesicEllipsoid(radiusM, flattening float64) (*GeodesicEllipsoid, error) {
	var pointer *C.SidereonGeodesicEllipsoid
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_geodesic_ellipsoid_new(C.double(radiusM), C.double(flattening), &pointer))
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_geodesic_ellipsoid_free(pointer) })
		}
		return nil, err
	}
	return geodesicEllipsoidFromPointer(pointer)
}

func (e *GeodesicEllipsoid) Close() error {
	if e == nil || e.handle == nil {
		return nil
	}
	return e.handle.close()
}

func (e *GeodesicEllipsoid) Direct(latDeg, lonDeg, azimuthDeg, distanceM float64) ([8]float64, error) {
	if e == nil || e.handle == nil {
		return [8]float64{}, ErrClosed
	}
	var out C.SidereonGeodesicDirectDetailedResult
	err := e.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_ellipsoid_direct((*C.SidereonGeodesicEllipsoid)(pointer), C.double(latDeg), C.double(lonDeg), C.double(azimuthDeg), C.double(distanceM), &out))
		})
	})
	runtime.KeepAlive(e)
	return [8]float64{
		float64(out.lat2_deg), float64(out.lon2_deg), float64(out.azi2_deg), float64(out.s12_m),
		float64(out.a12_deg), float64(out.m12_m), float64(out.scale12), float64(out.scale21),
	}, err
}

func (e *GeodesicEllipsoid) Inverse(lat1Deg, lon1Deg, lat2Deg, lon2Deg float64) ([7]float64, error) {
	if e == nil || e.handle == nil {
		return [7]float64{}, ErrClosed
	}
	var out C.SidereonGeodesicInverseDetailedResult
	err := e.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_ellipsoid_inverse((*C.SidereonGeodesicEllipsoid)(pointer), C.double(lat1Deg), C.double(lon1Deg), C.double(lat2Deg), C.double(lon2Deg), &out))
		})
	})
	runtime.KeepAlive(e)
	return [7]float64{
		float64(out.s12_m), float64(out.azi1_deg), float64(out.azi2_deg),
		float64(out.a12_deg), float64(out.m12_m), float64(out.scale12), float64(out.scale21),
	}, err
}

func NewGeodesicPolygon(ellipsoid *GeodesicEllipsoid, polyline bool) (*GeodesicPolygon, error) {
	var polyFlag C.uint8_t
	if polyline {
		polyFlag = 1
	}
	var pointer *C.SidereonGeodesicPolygon
	call := func(ellPtr *C.SidereonGeodesicEllipsoid) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_new(ellPtr, polyFlag, &pointer))
		})
	}
	var err error
	if ellipsoid == nil {
		err = call(nil)
	} else if ellipsoid.handle == nil {
		return nil, ErrClosed
	} else {
		err = ellipsoid.handle.with(func(p unsafe.Pointer) error {
			return call((*C.SidereonGeodesicEllipsoid)(p))
		})
		runtime.KeepAlive(ellipsoid)
	}
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_geodesic_polygon_free(pointer) })
		}
		return nil, err
	}
	return geodesicPolygonFromPointer(pointer)
}

func (p *GeodesicPolygon) Close() error {
	if p == nil || p.handle == nil {
		return nil
	}
	return p.handle.close()
}

func (p *GeodesicPolygon) AddPoint(latDeg, lonDeg float64) error {
	if p == nil || p.handle == nil {
		return ErrClosed
	}
	err := p.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_add_point((*C.SidereonGeodesicPolygon)(pointer), C.double(latDeg), C.double(lonDeg)))
		})
	})
	runtime.KeepAlive(p)
	return err
}

func (p *GeodesicPolygon) AddEdge(azimuthDeg, distanceM float64) error {
	if p == nil || p.handle == nil {
		return ErrClosed
	}
	err := p.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_add_edge((*C.SidereonGeodesicPolygon)(pointer), C.double(azimuthDeg), C.double(distanceM)))
		})
	})
	runtime.KeepAlive(p)
	return err
}

func cGeodesicPolygonOptions(options *GeodesicPolygonOptions) (*C.SidereonGeodesicPolygonOptionsV1, C.SidereonGeodesicPolygonOptionsV1) {
	if options == nil {
		return nil, C.SidereonGeodesicPolygonOptionsV1{}
	}
	var raw C.SidereonGeodesicPolygonOptionsV1
	if options.Reverse {
		raw.reverse = 1
	}
	if options.SignedArea {
		raw.signed_area = 1
	}
	return &raw, raw
}

func geodesicPolygonResultFromC(raw C.SidereonGeodesicPolygonResult) GeodesicPolygonResult {
	return GeodesicPolygonResult{
		Vertices:   uint64(raw.vertices),
		PerimeterM: float64(raw.perimeter_m),
		HasArea:    raw.has_area != 0,
		AreaM2:     float64(raw.area_m2),
	}
}

func (p *GeodesicPolygon) Compute(options *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	if p == nil || p.handle == nil {
		return GeodesicPolygonResult{}, ErrClosed
	}
	var out C.SidereonGeodesicPolygonResult
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		cOptsPtr, cOpts := cGeodesicPolygonOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_compute((*C.SidereonGeodesicPolygon)(pointer), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(p)
	return geodesicPolygonResultFromC(out), err
}

func (p *GeodesicPolygon) TestPoint(latDeg, lonDeg float64, options *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	if p == nil || p.handle == nil {
		return GeodesicPolygonResult{}, ErrClosed
	}
	var out C.SidereonGeodesicPolygonResult
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		cOptsPtr, cOpts := cGeodesicPolygonOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_test_point((*C.SidereonGeodesicPolygon)(pointer), C.double(latDeg), C.double(lonDeg), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(p)
	return geodesicPolygonResultFromC(out), err
}

func (p *GeodesicPolygon) TestEdge(azimuthDeg, distanceM float64, options *GeodesicPolygonOptions) (GeodesicPolygonResult, error) {
	if p == nil || p.handle == nil {
		return GeodesicPolygonResult{}, ErrClosed
	}
	var out C.SidereonGeodesicPolygonResult
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		cOptsPtr, cOpts := cGeodesicPolygonOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_test_edge((*C.SidereonGeodesicPolygon)(pointer), C.double(azimuthDeg), C.double(distanceM), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(p)
	return geodesicPolygonResultFromC(out), err
}

func allocCGeodesicRing(vertices [][2]float64, allocs *[]unsafe.Pointer) (C.SidereonGeodesicRing, error) {
	count, err := checkedNativeSize(len(vertices))
	if err != nil {
		return C.SidereonGeodesicRing{}, err
	}
	if len(vertices) == 0 {
		return C.SidereonGeodesicRing{vertices_deg: nil, count: 0}, nil
	}
	size, err := checkedNativeAllocationSize(len(vertices), unsafe.Sizeof([2]C.double{}))
	if err != nil {
		return C.SidereonGeodesicRing{}, err
	}
	mem := C.calloc(1, C.size_t(size))
	if mem == nil {
		return C.SidereonGeodesicRing{}, errors.New("sidereon: unable to allocate geodesic ring vertices")
	}
	*allocs = append(*allocs, mem)
	dst := unsafe.Slice((*[2]C.double)(mem), len(vertices))
	for i, v := range vertices {
		dst[i] = [2]C.double{C.double(v[0]), C.double(v[1])}
	}
	return C.SidereonGeodesicRing{
		vertices_deg: (*[2]C.double)(mem),
		count:        count,
	}, nil
}

func GeodesicPolygonWithHolesAreaPerimeter(ellipsoid *GeodesicEllipsoid, exterior [][2]float64, holes [][][2]float64, options *GeodesicPolygonOptions) (GeodesicPolygonWithHolesResult, error) {
	holeCount, err := checkedNativeSize(len(holes))
	if err != nil {
		return GeodesicPolygonWithHolesResult{}, err
	}
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	cExterior, err := allocCGeodesicRing(exterior, &allocs)
	if err != nil {
		return GeodesicPolygonWithHolesResult{}, err
	}
	var cHolesPtr *C.SidereonGeodesicRing
	if len(holes) != 0 {
		size, sizeErr := checkedNativeAllocationSize(len(holes), unsafe.Sizeof(C.SidereonGeodesicRing{}))
		if sizeErr != nil {
			return GeodesicPolygonWithHolesResult{}, sizeErr
		}
		mem := C.calloc(1, C.size_t(size))
		if mem == nil {
			return GeodesicPolygonWithHolesResult{}, errors.New("sidereon: unable to allocate geodesic hole rings")
		}
		allocs = append(allocs, mem)
		dst := unsafe.Slice((*C.SidereonGeodesicRing)(mem), len(holes))
		for i, ring := range holes {
			cRing, ringErr := allocCGeodesicRing(ring, &allocs)
			if ringErr != nil {
				return GeodesicPolygonWithHolesResult{}, ringErr
			}
			dst[i] = cRing
		}
		cHolesPtr = &dst[0]
	}
	var out C.SidereonGeodesicPolygonWithHolesResult
	call := func(ellPtr *C.SidereonGeodesicEllipsoid) error {
		cOptsPtr, cOpts := cGeodesicPolygonOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_geodesic_polygon_with_holes_area_perimeter(ellPtr, cExterior, cHolesPtr, holeCount, cOptsPtr, &out))
		})
	}
	if ellipsoid == nil {
		err = call(nil)
	} else if ellipsoid.handle == nil {
		return GeodesicPolygonWithHolesResult{}, ErrClosed
	} else {
		err = ellipsoid.handle.with(func(p unsafe.Pointer) error {
			return call((*C.SidereonGeodesicEllipsoid)(p))
		})
		runtime.KeepAlive(ellipsoid)
	}
	return GeodesicPolygonWithHolesResult{
		ExteriorAreaM2: float64(out.exterior_area_m2),
		HolesAreaM2:    float64(out.holes_area_m2),
		AreaM2:         float64(out.area_m2),
		PerimeterM:     float64(out.perimeter_m),
		HoleCount:      uint64(out.hole_count),
	}, err
}
