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

type EOPFile struct {
	handle *positioningHandle
}

type EOPPolarMotionProvider struct {
	handle *positioningHandle
}

func eopFileFromPointer(pointer *C.SidereonEopFile) (*EOPFile, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native EOP file constructor returned no handle")
	}
	return &EOPFile{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_eop_file_free((*C.SidereonEopFile)(value))
	})}, nil
}

func eopPolarMotionProviderFromPointer(pointer *C.SidereonEopPolarMotionProvider) (*EOPPolarMotionProvider, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native polar-motion provider constructor returned no handle")
	}
	return &EOPPolarMotionProvider{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_eop_polar_motion_provider_free((*C.SidereonEopPolarMotionProvider)(value))
	})}, nil
}

func statusEOPFileErrorLocked(status uint32) error {
	err := statusErrorLocked(status)
	if err == nil {
		return nil
	}
	var primary *StatusError
	if !errors.As(err, &primary) {
		return err
	}
	raw := C.sidereon_last_eop_file_error()
	if uint32(raw.kind) != EOPFileErrorNoneValue {
		primary.EOPFile = &EOPFileError{
			Kind:    uint32(raw.kind),
			Line:    uint64(raw.line),
			Message: primary.Detail,
		}
	}
	return err
}

func DefaultEOPConversionOptions() (EOPConversionOptions, error) {
	var raw C.SidereonEopConversionOptionsV1
	withCThread(func() {
		raw = C.sidereon_eop_conversion_options_v1_default()
	})
	return EOPConversionOptions{
		PreferBulletinB:          raw.prefer_bulletin_b != 0,
		IncludePredictions:       raw.include_predictions != 0,
		UsePoleRates:             raw.use_pole_rates != 0,
		SkipMissingLOD:           raw.skip_missing_lod != 0,
		SkipMissingCelestialPole: raw.skip_missing_celestial_pole != 0,
	}, nil
}

func cEOPConversionOptions(options *EOPConversionOptions) (*C.SidereonEopConversionOptionsV1, C.SidereonEopConversionOptionsV1) {
	if options == nil {
		return nil, C.SidereonEopConversionOptionsV1{}
	}
	var raw C.SidereonEopConversionOptionsV1
	if options.PreferBulletinB {
		raw.prefer_bulletin_b = 1
	}
	if options.IncludePredictions {
		raw.include_predictions = 1
	}
	if options.UsePoleRates {
		raw.use_pole_rates = 1
	}
	if options.SkipMissingLOD {
		raw.skip_missing_lod = 1
	}
	if options.SkipMissingCelestialPole {
		raw.skip_missing_celestial_pole = 1
	}
	return &raw, raw
}

func ParseEOPFile(data []byte, format uint32) (*EOPFile, error) {
	var pointer *C.SidereonEopFile
	err := withInputError(data, func(input *C.uint8_t, length C.size_t) error {
		callErr := statusEOPFileErrorLocked(uint32(C.sidereon_eop_file_parse(input, length, C.uint32_t(format), &pointer)))
		if callErr != nil && pointer != nil {
			C.sidereon_eop_file_free(pointer)
			pointer = nil
		}
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return eopFileFromPointer(pointer)
}

func (f *EOPFile) Close() error {
	if f == nil || f.handle == nil {
		return nil
	}
	return f.handle.close()
}

func (f *EOPFile) InfoJSON() ([]byte, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	var result []byte
	err := f.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		result, callErr = copyNativeBytes("EOP file info JSON", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_eop_file_info_json((*C.SidereonEopFile)(pointer), out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(f)
	return result, err
}

func (f *EOPFile) RowJSON(index int) ([]byte, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	cIndex, err := cSize(index, "EOP file row index")
	if err != nil {
		return nil, err
	}
	var result []byte
	err = f.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		result, callErr = copyNativeBytes("EOP file row JSON", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_eop_file_row_json((*C.SidereonEopFile)(pointer), cIndex, out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(f)
	return result, err
}

func (f *EOPFile) TAIMinusUTCAtMJD(mjdUTC float64) (float64, bool, error) {
	if f == nil || f.handle == nil {
		return 0, false, ErrClosed
	}
	var out C.double
	var hasValue C.uint8_t
	err := f.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eop_tai_minus_utc_at_mjd((*C.SidereonEopFile)(pointer), C.double(mjdUTC), &out, &hasValue))
		})
	})
	runtime.KeepAlive(f)
	return float64(out), hasValue != 0, err
}

func withEOPFiles(file, leapFile *EOPFile, fn func(filePtr, leapPtr *C.SidereonEopFile) error) error {
	if file == nil || file.handle == nil {
		return ErrClosed
	}
	inputs := []nativeHandleInput{{positioning: file.handle}}
	hasLeap := false
	if leapFile != nil {
		if leapFile.handle == nil {
			return ErrClosed
		}
		hasLeap = true
		inputs = append(inputs, nativeHandleInput{positioning: leapFile.handle})
	}
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		var leapPtr *C.SidereonEopFile
		if hasLeap {
			leapPtr = (*C.SidereonEopFile)(pointers[1])
		}
		return fn((*C.SidereonEopFile)(pointers[0]), leapPtr)
	})
	runtime.KeepAlive(file)
	runtime.KeepAlive(leapFile)
	return err
}

func (f *EOPFile) ToIERS2010Provider(leapFile *EOPFile, options *EOPConversionOptions) (*IERS2010EarthOrientationProvider, error) {
	var pointer *C.SidereonIers2010EarthOrientationProvider
	err := withEOPFiles(f, leapFile, func(filePtr, leapPtr *C.SidereonEopFile) error {
		cOptsPtr, cOpts := cEOPConversionOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		var callErr error
		withCThread(func() {
			callErr = statusEOPFileErrorLocked(uint32(C.sidereon_eop_to_iers2010_provider(filePtr, leapPtr, cOptsPtr, &pointer)))
			if callErr != nil && pointer != nil {
				C.sidereon_iers2010_earth_orientation_provider_free(pointer)
				pointer = nil
			}
		})
		return callErr
	})
	return newOrbitIERS2010EarthOrientationProvider(pointer, err)
}

func (f *EOPFile) ToPolarMotionProvider(leapFile *EOPFile, options *EOPConversionOptions) (*EOPPolarMotionProvider, error) {
	var pointer *C.SidereonEopPolarMotionProvider
	err := withEOPFiles(f, leapFile, func(filePtr, leapPtr *C.SidereonEopFile) error {
		cOptsPtr, cOpts := cEOPConversionOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		var callErr error
		withCThread(func() {
			callErr = statusEOPFileErrorLocked(uint32(C.sidereon_eop_to_polar_motion_provider(filePtr, leapPtr, cOptsPtr, &pointer)))
			if callErr != nil && pointer != nil {
				C.sidereon_eop_polar_motion_provider_free(pointer)
				pointer = nil
			}
		})
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return eopPolarMotionProviderFromPointer(pointer)
}

func (p *EOPPolarMotionProvider) Close() error {
	if p == nil || p.handle == nil {
		return nil
	}
	return p.handle.close()
}

func (p *EOPPolarMotionProvider) OrientationAtTDBSeconds(epochTDBSeconds float64) (EarthOrientation, error) {
	if p == nil || p.handle == nil {
		return EarthOrientation{}, ErrClosed
	}
	var out C.SidereonEarthOrientation
	err := p.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eop_polar_motion_provider_orientation_at_tdb_seconds((*C.SidereonEopPolarMotionProvider)(pointer), C.double(epochTDBSeconds), &out))
		})
	})
	runtime.KeepAlive(p)
	return orbitEarthOrientationFromC(out), err
}

func TimeScalesFromScaleWithEOP(scale uint32, civil CivilDateTime, file, leapFile *EOPFile, options *EOPConversionOptions) (TimeScales, error) {
	cCivil, err := checkedClockCivil(civil)
	if err != nil {
		return TimeScales{}, err
	}
	var out C.SidereonTimeScales
	err = withEOPFiles(file, leapFile, func(filePtr, leapPtr *C.SidereonEopFile) error {
		cOptsPtr, cOpts := cEOPConversionOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		var callErr error
		withCThread(func() {
			callErr = statusEOPFileErrorLocked(uint32(C.sidereon_timescales_from_scale_with_eop(C.uint32_t(scale), cCivil, filePtr, leapPtr, cOptsPtr, &out)))
		})
		return callErr
	})
	return orbitTimeScalesFromC(out), err
}

func DataEarthOrientationProductJSON(code string) ([]byte, error) {
	var result []byte
	err := withStringError(code, func(cCode *C.char) error {
		var callErr error
		result, callErr = copyNativeBytesLocked("Earth orientation product JSON", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_data_earth_orientation_product_json(cCode, out, n, written, required)
		})
		return callErr
	})
	return result, err
}
