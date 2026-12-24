//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

type NMEAChunkSummary struct {
	SentenceCount       uint64
	CompletedEpochCount uint64
	SkipCount           uint64
	WarningCount        uint64
	RetainedLength      uint64
}

type NMEAGGAOptions struct {
	Talker             string
	UTCSecondsOfDay    float64
	Position           Geodetic
	Quality            uint32
	SatellitesUsed     uint8
	HDOP               float64
	CoordinateDecimals uint8
}

type NMEAAccumulator struct {
	handle *positioningHandle
}

func nmeaChunkSummaryFromC(value C.SidereonNmeaChunkSummary) NMEAChunkSummary {
	return NMEAChunkSummary{
		SentenceCount:       uint64(value.sentence_count),
		CompletedEpochCount: uint64(value.completed_epoch_count),
		SkipCount:           uint64(value.skip_count),
		WarningCount:        uint64(value.warning_count),
		RetainedLength:      uint64(value.retained_len),
	}
}

func NewNMEAAccumulator() (*NMEAAccumulator, error) {
	var pointer *C.SidereonNmeaAccumulator
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_nmea_accumulator_new(&pointer))
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_nmea_accumulator_free(pointer) })
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("NMEA accumulator")
	}
	return &NMEAAccumulator{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_nmea_accumulator_free((*C.SidereonNmeaAccumulator)(value))
	})}, nil
}

func (accumulator *NMEAAccumulator) Close() error {
	if accumulator == nil || accumulator.handle == nil {
		return nil
	}
	return accumulator.handle.close()
}

func (accumulator *NMEAAccumulator) Push(data []byte) (NMEAChunkSummary, error) {
	if accumulator == nil || accumulator.handle == nil {
		return NMEAChunkSummary{}, ErrClosed
	}
	length, err := checkedNativeSize(len(data))
	if err != nil {
		return NMEAChunkSummary{}, err
	}
	var output C.SidereonNmeaChunkSummary
	err = accumulator.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return withInputError(data, func(input *C.uint8_t, inputLength C.size_t) error {
			if inputLength != length {
				return errors.New("sidereon: inconsistent NMEA input length")
			}
			return callStatus(func() uint32 {
				return uint32(C.sidereon_nmea_accumulator_push((*C.SidereonNmeaAccumulator)(pointer), input, inputLength, &output))
			})
		})
	})
	runtime.KeepAlive(accumulator)
	runtime.KeepAlive(data)
	return nmeaChunkSummaryFromC(output), err
}

func (accumulator *NMEAAccumulator) Finish() (NMEAChunkSummary, error) {
	if accumulator == nil || accumulator.handle == nil {
		return NMEAChunkSummary{}, ErrClosed
	}
	var output C.SidereonNmeaChunkSummary
	err := accumulator.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_finish((*C.SidereonNmeaAccumulator)(pointer), &output))
		})
	})
	runtime.KeepAlive(accumulator)
	return nmeaChunkSummaryFromC(output), err
}

func (accumulator *NMEAAccumulator) Summary() (NMEASummary, error) {
	if accumulator == nil || accumulator.handle == nil {
		return NMEASummary{}, ErrClosed
	}
	var output C.SidereonNmeaSummary
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_summary((*C.SidereonNmeaAccumulator)(pointer), &output))
		})
	})
	runtime.KeepAlive(accumulator)
	return NMEASummary{
		SentenceCount: uint64(output.sentence_count),
		EpochCount:    uint64(output.epoch_count),
		SkipCount:     uint64(output.skip_count),
		WarningCount:  uint64(output.warning_count),
	}, err
}

func (accumulator *NMEAAccumulator) RetainedLength() (uint64, error) {
	if accumulator == nil || accumulator.handle == nil {
		return 0, ErrClosed
	}
	var output C.size_t
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_retained_len((*C.SidereonNmeaAccumulator)(pointer), &output))
		})
	})
	runtime.KeepAlive(accumulator)
	return uint64(output), err
}

func (accumulator *NMEAAccumulator) Epochs() ([]NMEAEpoch, error) {
	if accumulator == nil || accumulator.handle == nil {
		return nil, ErrClosed
	}
	var result []NMEAEpoch
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var written, required C.size_t
			status := C.sidereon_nmea_accumulator_epochs((*C.SidereonNmeaAccumulator)(pointer), nil, 0, &written, &required)
			if err := statusErrorLocked(uint32(status)); err != nil {
				return err
			}
			count, err := validateNativeQuery("NMEA accumulator epochs", uint64(written), uint64(required))
			if err != nil {
				return err
			}
			if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonNmeaEpochSummary{})); err != nil {
				return err
			}
			values := make([]C.SidereonNmeaEpochSummary, count)
			var output *C.SidereonNmeaEpochSummary
			if len(values) != 0 {
				output = &values[0]
			}
			status = C.sidereon_nmea_accumulator_epochs((*C.SidereonNmeaAccumulator)(pointer), output, C.size_t(len(values)), &written, &required)
			if err := statusErrorLocked(uint32(status)); err != nil {
				return err
			}
			writtenCount, err := validateNativeOutput("NMEA accumulator epochs", len(values), uint64(written), uint64(required))
			if err != nil {
				return err
			}
			result = make([]NMEAEpoch, writtenCount)
			for i := range result {
				result[i] = nmeaEpochFromC(&values[i])
			}
			return nil
		})
	})
	runtime.KeepAlive(accumulator)
	return result, err
}

// SentenceRecords returns detached JSON records for accepted sentences.
func (log *NMEALog) SentenceRecords() ([][]byte, error) {
	if log == nil || log.resource == nil {
		return nil, ErrClosed
	}
	var result [][]byte
	err := log.resource.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaRecordList
		if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_log_sentences((*C.SidereonNmeaLog)(pointer), &list)) }); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA sentence records")
		}
		defer C.sidereon_nmea_record_list_free(list)
		return copyNMEARecordList(list, &result)
	})
	runtime.KeepAlive(log)
	return result, err
}

func (accumulator *NMEAAccumulator) SentenceRecords() ([][]byte, error) {
	if accumulator == nil || accumulator.handle == nil {
		return nil, ErrClosed
	}
	var result [][]byte
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaRecordList
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_sentences((*C.SidereonNmeaAccumulator)(pointer), &list))
		}); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA sentence records")
		}
		defer C.sidereon_nmea_record_list_free(list)
		return copyNMEARecordList(list, &result)
	})
	runtime.KeepAlive(accumulator)
	return result, err
}

func (log *NMEALog) EpochRecords() ([][]byte, error) {
	if log == nil || log.resource == nil {
		return nil, ErrClosed
	}
	var result [][]byte
	err := log.resource.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaRecordList
		if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_log_epoch_records((*C.SidereonNmeaLog)(pointer), &list)) }); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA epoch records")
		}
		defer C.sidereon_nmea_record_list_free(list)
		return copyNMEARecordList(list, &result)
	})
	runtime.KeepAlive(log)
	return result, err
}

func (accumulator *NMEAAccumulator) EpochRecords() ([][]byte, error) {
	if accumulator == nil || accumulator.handle == nil {
		return nil, ErrClosed
	}
	var result [][]byte
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaRecordList
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_epoch_records((*C.SidereonNmeaAccumulator)(pointer), &list))
		}); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA epoch records")
		}
		defer C.sidereon_nmea_record_list_free(list)
		return copyNMEARecordList(list, &result)
	})
	runtime.KeepAlive(accumulator)
	return result, err
}

type NMEADiagnosticInfo struct {
	Source        uint32
	Kind          uint32
	HasEpochIndex bool
	EpochIndex    uint64
}

type NMEADiagnostic struct {
	Info    NMEADiagnosticInfo
	Payload []byte
}

func (log *NMEALog) Diagnostics() ([]NMEADiagnostic, error) {
	if log == nil || log.resource == nil {
		return nil, ErrClosed
	}
	var result []NMEADiagnostic
	err := log.resource.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaDiagnosticList
		if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_log_diagnostics((*C.SidereonNmeaLog)(pointer), &list)) }); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA diagnostics")
		}
		defer C.sidereon_nmea_diagnostic_list_free(list)
		return copyNMEADiagnosticList(list, &result)
	})
	runtime.KeepAlive(log)
	return result, err
}

func (accumulator *NMEAAccumulator) Diagnostics() ([]NMEADiagnostic, error) {
	if accumulator == nil || accumulator.handle == nil {
		return nil, ErrClosed
	}
	var result []NMEADiagnostic
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaDiagnosticList
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_diagnostics((*C.SidereonNmeaAccumulator)(pointer), &list))
		}); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA diagnostics")
		}
		defer C.sidereon_nmea_diagnostic_list_free(list)
		return copyNMEADiagnosticList(list, &result)
	})
	runtime.KeepAlive(accumulator)
	return result, err
}

func (log *NMEALog) EpochDiagnostics(index int) ([]NMEADiagnostic, error) {
	if log == nil || log.resource == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []NMEADiagnostic
	err := log.resource.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaDiagnosticList
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_log_epoch_diagnostics((*C.SidereonNmeaLog)(pointer), C.size_t(index), &list))
		}); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA epoch diagnostics")
		}
		defer C.sidereon_nmea_diagnostic_list_free(list)
		return copyNMEADiagnosticList(list, &result)
	})
	runtime.KeepAlive(log)
	return result, err
}

func (accumulator *NMEAAccumulator) EpochDiagnostics(index int) ([]NMEADiagnostic, error) {
	if accumulator == nil || accumulator.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []NMEADiagnostic
	err := accumulator.handle.with(func(pointer unsafe.Pointer) error {
		var list *C.SidereonNmeaDiagnosticList
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_nmea_accumulator_epoch_diagnostics((*C.SidereonNmeaAccumulator)(pointer), C.size_t(index), &list))
		}); err != nil {
			return err
		}
		if list == nil {
			return missingNativeHandle("NMEA epoch diagnostics")
		}
		defer C.sidereon_nmea_diagnostic_list_free(list)
		return copyNMEADiagnosticList(list, &result)
	})
	runtime.KeepAlive(accumulator)
	return result, err
}

func copyNMEARecordList(list *C.SidereonNmeaRecordList, output *[][]byte) error {
	var count C.size_t
	if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_record_list_count(list, &count)) }); err != nil {
		return err
	}
	n, err := sizeTToInt(count, "NMEA record count")
	if err != nil {
		return err
	}
	values := make([][]byte, n)
	for i := range values {
		index, err := cSize(i, "NMEA record index")
		if err != nil {
			return err
		}
		values[i], err = copyNativeBytes("NMEA record payload", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_nmea_record_list_get_payload(list, index, out, length, written, required)
		})
		if err != nil {
			return err
		}
	}
	*output = values
	return nil
}

func copyNMEADiagnosticList(list *C.SidereonNmeaDiagnosticList, output *[]NMEADiagnostic) error {
	var count C.size_t
	if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_diagnostic_list_count(list, &count)) }); err != nil {
		return err
	}
	n, err := sizeTToInt(count, "NMEA diagnostic count")
	if err != nil {
		return err
	}
	values := make([]NMEADiagnostic, n)
	for i := range values {
		index, err := cSize(i, "NMEA diagnostic index")
		if err != nil {
			return err
		}
		var info C.SidereonNmeaDiagnosticInfo
		if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_diagnostic_list_get_info(list, index, &info)) }); err != nil {
			return err
		}
		payload, err := copyNativeBytes("NMEA diagnostic payload", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_nmea_diagnostic_list_get_payload(list, index, out, length, written, required)
		})
		if err != nil {
			return err
		}
		expectedLength, err := sizeTToInt(info.payload_len, "NMEA diagnostic payload length")
		if err != nil {
			return err
		}
		if len(payload) != expectedLength {
			return errors.New("sidereon: native NMEA diagnostic payload length changed during copy")
		}
		values[i] = NMEADiagnostic{Info: NMEADiagnosticInfo{Source: uint32(info.source), Kind: uint32(info.kind), HasEpochIndex: bool(info.has_epoch_index), EpochIndex: uint64(info.epoch_index)}, Payload: payload}
	}
	*output = values
	return nil
}

func NMEAGGAOptionsInit() (NMEAGGAOptions, error) {
	var value C.SidereonNmeaGgaOptions
	if err := callStatus(func() uint32 { return uint32(C.sidereon_nmea_gga_options_init(&value)) }); err != nil {
		return NMEAGGAOptions{}, err
	}
	return NMEAGGAOptions{
		Talker:             string([]byte{byte(value.talker[0]), byte(value.talker[1])}),
		UTCSecondsOfDay:    float64(value.utc_seconds_of_day),
		Position:           Geodetic{LatitudeRad: float64(value.position.lat_rad), LongitudeRad: float64(value.position.lon_rad), HeightM: float64(value.position.height_m)},
		Quality:            uint32(value.quality),
		SatellitesUsed:     uint8(value.satellites_used),
		HDOP:               float64(value.hdop),
		CoordinateDecimals: uint8(value.coordinate_decimals),
	}, nil
}

func WriteNMEAGGA(options NMEAGGAOptions) ([]byte, error) {
	if len(options.Talker) != 2 {
		return nil, invalidArgument("NMEA talker must contain exactly two bytes")
	}
	if err := rejectEmbeddedNUL(options.Talker, "NMEA talker"); err != nil {
		return nil, err
	}
	var input C.SidereonNmeaGgaOptions
	input.talker[0] = C.char(options.Talker[0])
	input.talker[1] = C.char(options.Talker[1])
	input.talker[2] = 0
	input.utc_seconds_of_day = C.double(options.UTCSecondsOfDay)
	input.position = C.SidereonGeodetic{
		lat_rad:  C.double(options.Position.LatitudeRad),
		lon_rad:  C.double(options.Position.LongitudeRad),
		height_m: C.double(options.Position.HeightM),
	}
	input.quality = C.uint32_t(options.Quality)
	input.satellites_used = C.uint8_t(options.SatellitesUsed)
	input.hdop = C.double(options.HDOP)
	input.coordinate_decimals = C.uint8_t(options.CoordinateDecimals)
	return copyNativeBytes("NMEA GGA sentence", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_gga(&input, out, length, written, required)
	})
}
