//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// RtcmStreamAssembler owns a decoder that takes a stream in pieces.
type RtcmStreamAssembler struct {
	_      noCopy
	handle *positioningHandle
}

// NewRtcmStreamAssembler starts decoding a stream.
func NewRtcmStreamAssembler(policy uint32) (*RtcmStreamAssembler, error) {
	var out *C.SidereonRtcmStreamAssembler
	if err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_rtcm_stream_assembler_new(C.uint32_t(policy), &out)
	}); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("RTCM stream assembler")
	}
	return &RtcmStreamAssembler{handle: newPositioningHandle(unsafe.Pointer(out), func(value unsafe.Pointer) {
		withCThread(func() { C.sidereon_rtcm_stream_assembler_free((*C.SidereonRtcmStreamAssembler)(value)) })
	})}, nil
}

// Close releases the decoder.
func (a *RtcmStreamAssembler) Close() error {
	if a == nil || a.handle == nil {
		return nil
	}
	return a.handle.close()
}

func (a *RtcmStreamAssembler) decode(call func(*C.SidereonRtcmStreamAssembler, **C.SidereonRtcmMessages, *C.size_t) C.enum_SidereonStatus) (*RtcmMessages, int, error) {
	if a == nil || a.handle == nil {
		return nil, 0, ErrClosed
	}
	var out *C.SidereonRtcmMessages
	var refused C.size_t
	err := a.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			return rtcmErrorLocked(uint32(call((*C.SidereonRtcmStreamAssembler)(pointer), &out, &refused)))
		})
	})
	runtime.KeepAlive(a)
	if err != nil {
		return nil, 0, err
	}
	messages, err := newRtcmMessages(out)
	if err != nil {
		return nil, 0, err
	}
	count, err := sizeTToInt(refused, "refused RTCM frame count")
	if err != nil {
		_ = messages.Close()
		return nil, 0, err
	}
	return messages, count, nil
}

// Push adds the next bytes of the stream.
func (a *RtcmStreamAssembler) Push(data []byte) (*RtcmMessages, int, error) {
	bytes, length := bytePointer(data)
	return a.decode(func(assembler *C.SidereonRtcmStreamAssembler, out **C.SidereonRtcmMessages, refused *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtcm_stream_assembler_push(assembler, bytes, length, out, refused)
	})
}

// Finish ends the stream.
func (a *RtcmStreamAssembler) Finish() (*RtcmMessages, int, error) {
	return a.decode(func(assembler *C.SidereonRtcmStreamAssembler, out **C.SidereonRtcmMessages, refused *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtcm_stream_assembler_finish(assembler, out, refused)
	})
}

// RetainedLength returns the number of bytes kept for the next piece.
func (a *RtcmStreamAssembler) RetainedLength() (int, error) {
	if a == nil || a.handle == nil {
		return 0, ErrClosed
	}
	var out C.size_t
	err := a.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_rtcm_stream_assembler_retained_len((*C.SidereonRtcmStreamAssembler)(pointer), &out)
		})
	})
	runtime.KeepAlive(a)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "retained RTCM length")
}

// Diagnostics copies what was passed over so far.
func (a *RtcmStreamAssembler) Diagnostics() (*RtcmDiagnostics, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonRtcmStreamDiagnostics
	err := a.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_rtcm_stream_assembler_diagnostics((*C.SidereonRtcmStreamAssembler)(pointer), &out)
		})
	})
	runtime.KeepAlive(a)
	if err != nil {
		return nil, err
	}
	return newRtcmDiagnostics(out)
}

// EncodeRTCMFrameWithReserved writes a frame with the bits before its length.
func EncodeRTCMFrameWithReserved(body []byte, reserved uint8) ([]byte, error) {
	bytes, length := bytePointer(body)
	var out []byte
	err := withCThreadError(func() (err error) {
		out, err = copyNativeBytesLockedWithStatus("RTCM frame", func(frame *C.uint8_t, size C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtcm_encode_frame_with_reserved(bytes, length, C.uint8_t(reserved), frame, size, written, required)
		}, rtcmErrorLocked)
		return err
	})
	return out, err
}

// Reserved returns the bits before the length of a frame.
func (f *RtcmFrames) Reserved(index int) (uint8, error) {
	if index < 0 {
		return 0, errNegativeIndex
	}
	if f == nil || f.resource == nil {
		return 0, ErrClosed
	}
	var out C.uint8_t
	err := f.resource.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_rtcm_frame_reserved((*C.SidereonRtcmFrames)(pointer), C.size_t(index), &out)
		})
	})
	runtime.KeepAlive(f)
	return uint8(out), err
}

// BroadcastRecord makes the broadcast record of an ephemeris message.
func (m *RtcmMessages) BroadcastRecord(index int, fullWeek *uint32) (NativeBroadcastRecord, error) {
	if index < 0 {
		return NativeBroadcastRecord{}, errNegativeIndex
	}
	if m == nil || m.resource == nil {
		return NativeBroadcastRecord{}, ErrClosed
	}
	var week C.uint32_t
	if fullWeek != nil {
		week = C.uint32_t(*fullWeek)
	}
	var out C.SidereonBroadcastRecord
	err := m.resource.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			return rtcmErrorLocked(uint32(C.sidereon_rtcm_message_to_broadcast_record((*C.SidereonRtcmMessages)(pointer), C.size_t(index), C.bool(fullWeek != nil), week, &out)))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return NativeBroadcastRecord{}, err
	}
	return broadcastRecordFromC(out), nil
}

// RTCMGLONASSBiasesM converts the biases of a 1230 message to metres.
func RTCMGLONASSBiasesM(value NativeRTCMGLONASSCodePhaseBiases) (RTCMGLONASSCodePhaseBiasesM, error) {
	fields := C.SidereonRtcmGlonassCodePhaseBiases{
		reference_station_id: C.uint16_t(value.ReferenceStationID), aligned: C.bool(value.Aligned), reserved: C.uint8_t(value.Reserved),
		has_l1_ca: C.bool(value.HasL1CA), l1_ca: C.int16_t(value.L1CA), has_l1_p: C.bool(value.HasL1P), l1_p: C.int16_t(value.L1P),
		has_l2_ca: C.bool(value.HasL2CA), l2_ca: C.int16_t(value.L2CA), has_l2_p: C.bool(value.HasL2P), l2_p: C.int16_t(value.L2P),
		trailing_bit_count: C.size_t(len(value.TrailingBits)),
	}
	var out C.SidereonRtcmGlonassCodePhaseBiasesM
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_rtcm_glonass_code_phase_biases_m(&fields, &out) })
	return RTCMGLONASSCodePhaseBiasesM{
		HasL1CAM: bool(out.has_l1_ca_m), L1CAM: float64(out.l1_ca_m), HasL1PM: bool(out.has_l1_p_m), L1PM: float64(out.l1_p_m),
		HasL2CAM: bool(out.has_l2_ca_m), L2CAM: float64(out.l2_ca_m), HasL2PM: bool(out.has_l2_p_m), L2PM: float64(out.l2_p_m),
	}, err
}

// EvaluateSSRVTEC evaluates the VTEC message at index as it is.
func (m *RtcmMessages) EvaluateSSRVTEC(index int, receiverECEFM, satelliteECEFM [3]float64, gpsSecondsOfDay, frequencyHz float64) (RTCMSSRVTECEvaluation, error) {
	if index < 0 {
		return RTCMSSRVTECEvaluation{}, errNegativeIndex
	}
	if m == nil || m.resource == nil {
		return RTCMSSRVTECEvaluation{}, ErrClosed
	}
	receiver, satellite := vector3C(receiverECEFM), vector3C(satelliteECEFM)
	var out C.SidereonRtcmSsrVtecEvaluation
	var layers []C.SidereonSsrVtecLayerEvaluation
	err := m.resource.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() (err error) {
			layers, err = copyRowsLocked("VTEC layers", func(rows *C.SidereonSsrVtecLayerEvaluation, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtcm_ssr_vtec_evaluate((*C.SidereonRtcmMessages)(pointer), C.size_t(index), &receiver[0], &satellite[0], C.double(gpsSecondsOfDay), C.double(frequencyHz), &out, rows, length, written, required)
			})
			return err
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return RTCMSSRVTECEvaluation{}, err
	}
	result := RTCMSSRVTECEvaluation{STECTECU: float64(out.stec_tecu), PseudorangeDelayM: float64(out.pseudorange_delay_m), PhaseRangeAdvanceM: float64(out.phase_range_advance_m), Layers: make([]SSRVTECMessageLayer, len(layers))}
	for i, layer := range layers {
		result.Layers[i] = SSRVTECMessageLayer{
			PierceLatitudeRad: float64(layer.pierce_latitude_rad), PierceLongitudeRad: float64(layer.pierce_longitude_rad), SunFixedLongitudeRad: float64(layer.sun_fixed_longitude_rad),
			VTECTECU: float64(layer.vtec_tecu), MappingFactor: float64(layer.mapping_factor), STECTECU: float64(layer.stec_tecu),
		}
	}
	return result, nil
}
