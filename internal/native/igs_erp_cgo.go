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

type IGSERP struct {
	handle *positioningHandle
}

func igsERPFromPointer(pointer *C.SidereonIgsErp) (*IGSERP, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native IGS ERP constructor returned no handle")
	}
	return &IGSERP{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_igs_erp_free((*C.SidereonIgsErp)(value))
	})}, nil
}

func ParseIGSERP(data []byte) (*IGSERP, error) {
	var pointer *C.SidereonIgsErp
	err := withInputError(data, func(input *C.uint8_t, length C.size_t) error {
		callErr := statusErrorLocked(uint32(C.sidereon_igs_erp_parse(input, length, &pointer)))
		if callErr != nil && pointer != nil {
			C.sidereon_igs_erp_free(pointer)
			pointer = nil
		}
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return igsERPFromPointer(pointer)
}

func (e *IGSERP) Close() error {
	if e == nil || e.handle == nil {
		return nil
	}
	return e.handle.close()
}

func (e *IGSERP) EvaluateAtUTCMJD(mjdUTC float64, options *IGSERPEvalOptions) (IGSERPValue, error) {
	if e == nil || e.handle == nil {
		return IGSERPValue{}, ErrClosed
	}
	var out C.SidereonIgsErpValue
	err := e.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_igs_erp_evaluate_at_utc_mjd((*C.SidereonIgsErp)(pointer), C.double(mjdUTC), igsERPEvalOptionsC(options), &out))
		})
	})
	runtime.KeepAlive(e)
	return igsERPValueFromC(out), err
}

func igsERPEvalOptionsC(options *IGSERPEvalOptions) *C.SidereonIgsErpEvalOptionsV1 {
	if options == nil {
		return nil
	}
	out := new(C.SidereonIgsErpEvalOptionsV1)
	if options.RestoreZonalTides {
		out.restore_zonal_tides = 1
	}
	if options.Extrapolate {
		out.extrapolate = 1
	}
	return out
}

func igsERPValueFromC(out C.SidereonIgsErpValue) IGSERPValue {
	return IGSERPValue{
		MJDUTC:             float64(out.mjd_utc),
		XpRad:              float64(out.xp_rad),
		YpRad:              float64(out.yp_rad),
		UT1MinusUTCS:       float64(out.ut1_minus_utc_s),
		UT1MinusTAIS:       float64(out.ut1_minus_tai_s),
		LODSD:              float64(out.lod_s_d),
		XprRadD:            float64(out.xpr_rad_d),
		YprRadD:            float64(out.ypr_rad_d),
		HasXpr:             out.has_xpr != 0,
		HasYpr:             out.has_ypr != 0,
		Extrapolated:       out.extrapolated != 0,
		ZonalTidesRestored: out.zonal_tides_restored != 0,
	}
}

func (e *IGSERP) RecordsJSON() ([]byte, error) {
	if e == nil || e.handle == nil {
		return nil, ErrClosed
	}
	var result []byte
	err := e.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		result, callErr = copyNativeBytes("IGS ERP records JSON", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_igs_erp_records_json((*C.SidereonIgsErp)(pointer), out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(e)
	return result, err
}

func (e *IGSERP) ToIERS2010Provider(restoreZonalTides bool, missingCelestialPole uint32) (*IERS2010EarthOrientationProvider, error) {
	if e == nil || e.handle == nil {
		return nil, ErrClosed
	}
	var restore C.uint8_t
	if restoreZonalTides {
		restore = 1
	}
	var provider *C.SidereonIers2010EarthOrientationProvider
	err := e.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_igs_erp_to_iers2010_provider_with_policy((*C.SidereonIgsErp)(pointer), restore, C.uint32_t(missingCelestialPole), &provider))
		})
	})
	runtime.KeepAlive(e)
	return newOrbitIERS2010EarthOrientationProvider(provider, err)
}
