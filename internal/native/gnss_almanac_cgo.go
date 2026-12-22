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

type GNSSAlmanac struct {
	handle *positioningHandle
}

func gnssAlmanacFromPointer(pointer *C.SidereonGnssAlmanac) (*GNSSAlmanac, error) {
	if pointer == nil {
		return nil, errors.New("sidereon: native GNSS almanac constructor returned no handle")
	}
	return &GNSSAlmanac{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_gnss_almanac_free((*C.SidereonGnssAlmanac)(value))
	})}, nil
}

func gnssAlmanacRecordToC(v GNSSAlmanacRecord) C.SidereonGnssAlmanacRecord {
	return C.SidereonGnssAlmanacRecord{
		system:                  C.uint32_t(v.System),
		satellite_prn:           C.uint8_t(v.SatellitePRN),
		file_prn:                C.uint16_t(v.FilePRN),
		svn:                     C.int32_t(v.SVN),
		ura:                     C.int32_t(v.URA),
		satellite_config:        C.int32_t(v.SatelliteConfig),
		health:                  C.uint8_t(v.Health),
		week:                    C.uint32_t(v.Week),
		raw_week:                C.uint32_t(v.RawWeek),
		toa_s:                   C.double(v.TOAS),
		eccentricity:            C.double(v.Eccentricity),
		inclination_rad:         C.double(v.InclinationRad),
		omega_dot_rad_s:         C.double(v.OmegaDotRadS),
		sqrt_a_m_sqrt:           C.double(v.SqrtAMSqrt),
		omega0_rad:              C.double(v.Omega0Rad),
		argument_of_perigee_rad: C.double(v.ArgumentOfPerigeeRad),
		mean_anomaly_rad:        C.double(v.MeanAnomalyRad),
		af0_s:                   C.double(v.Af0S),
		af1_s_s:                 C.double(v.Af1SS),
	}
}

func gnssAlmanacRecordFromC(v C.SidereonGnssAlmanacRecord) GNSSAlmanacRecord {
	return GNSSAlmanacRecord{
		System:               uint32(v.system),
		SatellitePRN:         uint8(v.satellite_prn),
		FilePRN:              uint16(v.file_prn),
		SVN:                  int32(v.svn),
		URA:                  int32(v.ura),
		SatelliteConfig:      int32(v.satellite_config),
		Health:               uint8(v.health),
		Week:                 uint32(v.week),
		RawWeek:              uint32(v.raw_week),
		TOAS:                 float64(v.toa_s),
		Eccentricity:         float64(v.eccentricity),
		InclinationRad:       float64(v.inclination_rad),
		OmegaDotRadS:         float64(v.omega_dot_rad_s),
		SqrtAMSqrt:           float64(v.sqrt_a_m_sqrt),
		Omega0Rad:            float64(v.omega0_rad),
		ArgumentOfPerigeeRad: float64(v.argument_of_perigee_rad),
		MeanAnomalyRad:       float64(v.mean_anomaly_rad),
		Af0S:                 float64(v.af0_s),
		Af1SS:                float64(v.af1_s_s),
	}
}

func ParseGNSSAlmanac(data []byte, format uint32, referenceWeek uint32, options *GNSSAlmanacParseOptions) (*GNSSAlmanac, error) {
	var pointer *C.SidereonGnssAlmanac
	err := withInputError(data, func(input *C.uint8_t, length C.size_t) error {
		var cOptsPtr *C.SidereonGnssAlmanacParseOptionsV1
		var cOpts C.SidereonGnssAlmanacParseOptionsV1
		if options != nil {
			var qzssFlag C.uint8_t
			if options.AutoDetectQZSSPRNs {
				qzssFlag = 1
			}
			cOpts = C.SidereonGnssAlmanacParseOptionsV1{
				default_system:        C.uint32_t(options.DefaultSystem),
				auto_detect_qzss_prns: qzssFlag,
				rollover_modulus:      C.uint32_t(options.RolloverModulus),
			}
			cOptsPtr = &cOpts
		}
		callErr := statusErrorLocked(uint32(C.sidereon_gnss_almanac_parse(input, length, C.uint32_t(format), C.uint32_t(referenceWeek), cOptsPtr, &pointer)))
		if callErr != nil && pointer != nil {
			C.sidereon_gnss_almanac_free(pointer)
			pointer = nil
		}
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return gnssAlmanacFromPointer(pointer)
}

func NewGNSSAlmanac(format uint32, records []GNSSAlmanacRecord) (*GNSSAlmanac, error) {
	count, err := checkedNativeSize(len(records))
	if err != nil {
		return nil, err
	}
	var mem unsafe.Pointer
	var ptr *C.SidereonGnssAlmanacRecord
	if len(records) != 0 {
		size, sizeErr := checkedNativeAllocationSize(len(records), unsafe.Sizeof(C.SidereonGnssAlmanacRecord{}))
		if sizeErr != nil {
			return nil, sizeErr
		}
		mem = C.calloc(1, C.size_t(size))
		if mem == nil {
			return nil, errors.New("sidereon: unable to allocate GNSS almanac records")
		}
		defer C.free(mem)
		dst := unsafe.Slice((*C.SidereonGnssAlmanacRecord)(mem), len(records))
		for i, r := range records {
			dst[i] = gnssAlmanacRecordToC(r)
		}
		ptr = &dst[0]
	}
	var pointer *C.SidereonGnssAlmanac
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_gnss_almanac_new(C.uint32_t(format), ptr, count, &pointer))
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_gnss_almanac_free(pointer) })
		}
		return nil, err
	}
	return gnssAlmanacFromPointer(pointer)
}

func (a *GNSSAlmanac) Close() error {
	if a == nil || a.handle == nil {
		return nil
	}
	return a.handle.close()
}

func (a *GNSSAlmanac) Records() ([]GNSSAlmanacRecord, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	var out []GNSSAlmanacRecord
	err := a.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			var written, required C.size_t
			if callErr = statusErrorLocked(uint32(C.sidereon_gnss_almanac_records((*C.SidereonGnssAlmanac)(pointer), nil, 0, &written, &required))); callErr != nil {
				return
			}
			requiredInt, convErr := sizeTToInt(required, "GNSS almanac record count")
			if convErr != nil {
				callErr = convErr
				return
			}
			if _, convErr = writtenToInt(written, 0, "GNSS almanac query written count"); convErr != nil {
				callErr = convErr
				return
			}
			if requiredInt == 0 {
				out = []GNSSAlmanacRecord{}
				return
			}
			if _, allocErr := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonGnssAlmanacRecord{})); allocErr != nil {
				callErr = allocErr
				return
			}
			buf := make([]C.SidereonGnssAlmanacRecord, requiredInt)
			written, required = 0, 0
			if callErr = statusErrorLocked(uint32(C.sidereon_gnss_almanac_records((*C.SidereonGnssAlmanac)(pointer), &buf[0], C.size_t(len(buf)), &written, &required))); callErr != nil {
				return
			}
			count, countErr := validateTwoPassCounts("GNSS almanac records", len(buf), requiredInt, uint64(written), uint64(required))
			if countErr != nil {
				callErr = countErr
				return
			}
			out = make([]GNSSAlmanacRecord, count)
			for i := 0; i < count; i++ {
				out[i] = gnssAlmanacRecordFromC(buf[i])
			}
		})
		return callErr
	})
	runtime.KeepAlive(a)
	return out, err
}

func (a *GNSSAlmanac) Write(format uint32, weekModulo1024 bool, title *string) ([]byte, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	var titlePtr unsafe.Pointer
	if title != nil {
		ptr, err := copyNativeCString(*title, "GNSS almanac title")
		if err != nil {
			return nil, err
		}
		titlePtr = ptr
		defer freeNativeInput(titlePtr)
	}
	var weekMod C.uint8_t
	if weekModulo1024 {
		weekMod = 1
	}
	var result []byte
	err := a.handle.with(func(pointer unsafe.Pointer) error {
		var callErr error
		result, callErr = copyNativeBytes("GNSS almanac serialization", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_gnss_almanac_write((*C.SidereonGnssAlmanac)(pointer), C.uint32_t(format), weekMod, (*C.char)(titlePtr), out, n, written, required)
		})
		return callErr
	})
	runtime.KeepAlive(a)
	return result, err
}

func (a *GNSSAlmanac) SatelliteStateAt(index int, epoch NativeClockEpoch) (GNSSAlmanacState, error) {
	if a == nil || a.handle == nil {
		return GNSSAlmanacState{}, ErrClosed
	}
	cIndex, err := cSize(index, "GNSS almanac record index")
	if err != nil {
		return GNSSAlmanacState{}, err
	}
	cEpoch := clockEpochToC(epoch)
	var out C.SidereonGnssAlmanacState
	err = a.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_gnss_almanac_satellite_state_at((*C.SidereonGnssAlmanac)(pointer), cIndex, &cEpoch, &out))
		})
	})
	runtime.KeepAlive(a)
	return GNSSAlmanacState{
		PositionECEFM: [3]float64{
			float64(out.position_ecef_m[0]),
			float64(out.position_ecef_m[1]),
			float64(out.position_ecef_m[2]),
		},
		ClockBiasS: float64(out.clock_bias_s),
		TkS:        float64(out.tk_s),
	}, err
}
