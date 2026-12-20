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

func cNMEAParseOptions(options *NMEAParseOptions) (*C.SidereonNmeaParseOptionsV1, C.SidereonNmeaParseOptionsV1) {
	if options == nil {
		return nil, C.SidereonNmeaParseOptionsV1{}
	}
	var raw C.SidereonNmeaParseOptionsV1
	if options.AllowProprietary {
		raw.allow_proprietary = 1
	}
	if options.RequireChecksum {
		raw.require_checksum = 1
	}
	return &raw, raw
}

func NMEAParseMessage(line []byte, options *NMEAParseOptions) ([]byte, error) {
	length, err := checkedNativeSize(len(line))
	if err != nil {
		return nil, err
	}
	var result []byte
	withCThread(func() {
		inputPtr, copyErr := copyNativeInput(line)
		if copyErr != nil {
			err = copyErr
			return
		}
		defer freeNativeInput(inputPtr)
		cOptsPtr, cOpts := cNMEAParseOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		result, err = copyNativeBytesLocked("NMEA message JSON", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_nmea_parse_message((*C.uint8_t)(inputPtr), length, cOptsPtr, out, n, written, required)
		})
	})
	runtime.KeepAlive(line)
	return result, err
}

func NMEARewriteMessage(line []byte, options *NMEAParseOptions) ([]byte, error) {
	length, err := checkedNativeSize(len(line))
	if err != nil {
		return nil, err
	}
	var result []byte
	withCThread(func() {
		inputPtr, copyErr := copyNativeInput(line)
		if copyErr != nil {
			err = copyErr
			return
		}
		defer freeNativeInput(inputPtr)
		cOptsPtr, cOpts := cNMEAParseOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		result, err = copyNativeBytesLocked("NMEA rewritten message", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_nmea_rewrite_message((*C.uint8_t)(inputPtr), length, cOptsPtr, out, n, written, required)
		})
	})
	runtime.KeepAlive(line)
	return result, err
}

func WriteNMEAVTG(options NMEAVTGWriteOptions) ([]byte, error) {
	if len(options.Talker) != 2 {
		return nil, invalidArgument("NMEA talker must contain exactly two bytes")
	}
	if err := rejectEmbeddedNUL(options.Talker, "NMEA talker"); err != nil {
		return nil, err
	}
	var input C.SidereonNmeaVtgOptionsV1
	input.talker[0] = C.char(options.Talker[0])
	input.talker[1] = C.char(options.Talker[1])
	input.talker[2] = 0
	input.faa_mode = C.uint8_t(options.FAAMode)
	if options.CourseTrueDeg != nil {
		input.present |= 1 << 0
		input.course_true_deg = C.double(*options.CourseTrueDeg)
	}
	if options.CourseMagneticDeg != nil {
		input.present |= 1 << 1
		input.course_magnetic_deg = C.double(*options.CourseMagneticDeg)
	}
	if options.SpeedKn != nil {
		input.present |= 1 << 2
		input.speed_kn = C.double(*options.SpeedKn)
	}
	if options.SpeedKMH != nil {
		input.present |= 1 << 3
		input.speed_kmh = C.double(*options.SpeedKMH)
	}
	return copyNativeBytes("NMEA VTG sentence", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_vtg(&input, out, n, written, required)
	})
}

func WriteNMEAGST(options NMEAGSTWriteOptions) ([]byte, error) {
	if len(options.Talker) != 2 {
		return nil, invalidArgument("NMEA talker must contain exactly two bytes")
	}
	if err := rejectEmbeddedNUL(options.Talker, "NMEA talker"); err != nil {
		return nil, err
	}
	var timePtr unsafe.Pointer
	if options.Time != nil {
		ptr, err := copyNativeCString(*options.Time, "NMEA GST time")
		if err != nil {
			return nil, err
		}
		timePtr = ptr
		defer freeNativeInput(timePtr)
	}
	var input C.SidereonNmeaGstOptionsV1
	input.talker[0] = C.char(options.Talker[0])
	input.talker[1] = C.char(options.Talker[1])
	input.talker[2] = 0
	input.time = (*C.char)(timePtr)
	if options.RMSRangeResidualM != nil {
		input.present |= 1 << 0
		input.rms_range_residual_m = C.double(*options.RMSRangeResidualM)
	}
	if options.SemiMajorErrorM != nil {
		input.present |= 1 << 1
		input.semi_major_error_m = C.double(*options.SemiMajorErrorM)
	}
	if options.SemiMinorErrorM != nil {
		input.present |= 1 << 2
		input.semi_minor_error_m = C.double(*options.SemiMinorErrorM)
	}
	if options.OrientationDeg != nil {
		input.present |= 1 << 3
		input.orientation_deg = C.double(*options.OrientationDeg)
	}
	if options.LatitudeSigmaM != nil {
		input.present |= 1 << 4
		input.latitude_sigma_m = C.double(*options.LatitudeSigmaM)
	}
	if options.LongitudeSigmaM != nil {
		input.present |= 1 << 5
		input.longitude_sigma_m = C.double(*options.LongitudeSigmaM)
	}
	if options.AltitudeSigmaM != nil {
		input.present |= 1 << 6
		input.altitude_sigma_m = C.double(*options.AltitudeSigmaM)
	}
	return copyNativeBytes("NMEA GST sentence", func(out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_gst(&input, out, n, written, required)
	})
}
