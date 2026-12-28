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

func dafFileRecordFromC(out C.SidereonDafFileRecord) DAFFileRecord {
	return DAFFileRecord{
		IDWord: cCharsToString(out.id_word[:]), FileType: cCharsToString(out.file_type[:]),
		DoubleComponents: int32(out.double_components), IntegerComponents: int32(out.integer_components),
		InternalName:  cCharsToString(out.internal_name[:]),
		ForwardRecord: int32(out.forward_record), BackwardRecord: int32(out.backward_record), FreeAddress: int32(out.free_address),
		ByteOrder: uint32(out.byte_order), BinaryFormat: cCharsToString(out.binary_format[:]),
	}
}

func (s *SPK) with(call func(*C.SidereonSpk) error) error {
	if s == nil {
		return ErrClosed
	}
	err := s.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonSpk)(pointer)) })
	runtime.KeepAlive(s)
	return err
}

func (s *SPK) FileRecord() (DAFFileRecord, error) {
	var out C.SidereonDafFileRecord
	err := s.with(func(kernel *C.SidereonSpk) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_spk_file_record(kernel, &out) })
	})
	return dafFileRecordFromC(out), err
}

func (s *SPK) Segments() (segments []SPKSegment, err error) {
	err = s.with(func(kernel *C.SidereonSpk) error {
		rows, err := orbitReadRows("SPK segments", func(out *C.SidereonSpkSegmentDescriptor, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_spk_segments(kernel, out, n, w, r)
		})
		segments = orbitMap(rows, func(row C.SidereonSpkSegmentDescriptor) SPKSegment {
			return SPKSegment{
				Name: cCharsToString(row.name[:]), StartET: float64(row.start_et), StopET: float64(row.stop_et),
				Target: int32(row.target), Center: int32(row.center), Frame: int32(row.frame), DataType: int32(row.data_type),
				StartAddress: int32(row.start_address), EndAddress: int32(row.end_address),
			}
		})
		return err
	})
	return segments, err
}

func spkStateFromC(out C.SidereonSpkState) SPKState {
	return SPKState{
		Target: int32(out.target), Center: int32(out.center), HasVelocity: true, HasVelocityKmPerS: true, Frame: int32(out.frame),
		PositionKm: vector3FromC(out.position_km), VelocityKmPerS: vector3FromC(out.velocity_km_s),
	}
}

func SPKSegmentState(data []byte, byteOrder uint32, segment SPKSegment, etSecondsTDB float64) (SPKState, error) {
	row := C.SidereonSpkSegmentDescriptor{
		start_et: C.double(segment.StartET), stop_et: C.double(segment.StopET), target: C.int32_t(segment.Target), center: C.int32_t(segment.Center),
		frame: C.int32_t(segment.Frame), data_type: C.int32_t(segment.DataType), start_address: C.int32_t(segment.StartAddress), end_address: C.int32_t(segment.EndAddress),
	}
	input, length := bytePointer(data)
	var out C.SidereonSpkState
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_spk_segment_state(input, length, C.uint32_t(byteOrder), &row, C.double(etSecondsTDB), &out)
	})
	runtime.KeepAlive(data)
	return spkStateFromC(out), err
}

func SPKInertialFrameName(frame int32) (string, error) {
	name, err := copyNativeBytes("inertial frame name", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_spk_inertial_frame_name(C.int32_t(frame), out, n, w, r)
	})
	return string(name), err
}

func SPKInertialFrameRotation(from, to int32) ([3][3]float64, error) {
	return matrixCall(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_spk_inertial_frame_rotation(C.int32_t(from), C.int32_t(to), out)
	})
}

// SPKKernels owns several kernels with their order.
type SPKKernels struct {
	handle *positioningHandle
}

func NewSPKKernels() (*SPKKernels, error) {
	handle, err := ownedHandle("SPK kernels", func(pointer unsafe.Pointer) {
		C.sidereon_spk_kernels_free((*C.SidereonSpkKernels)(pointer))
	}, func(out **C.SidereonSpkKernels) C.enum_SidereonStatus { return C.sidereon_spk_kernels_new(out) })
	if err != nil {
		return nil, err
	}
	return &SPKKernels{handle: handle}, nil
}

func (kernels *SPKKernels) Close() error {
	if kernels == nil {
		return nil
	}
	return kernels.handle.close()
}

func (kernels *SPKKernels) with(call func(*C.SidereonSpkKernels) error) error {
	if kernels == nil {
		return ErrClosed
	}
	err := kernels.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonSpkKernels)(pointer)) })
	runtime.KeepAlive(kernels)
	return err
}

// change is with for a call that no other one may overlap.
func (kernels *SPKKernels) change(call func(*C.SidereonSpkKernels) error) error {
	if kernels == nil {
		return ErrClosed
	}
	err := kernels.handle.withExclusive(func(pointer unsafe.Pointer) error { return call((*C.SidereonSpkKernels)(pointer)) })
	runtime.KeepAlive(kernels)
	return err
}

func (kernels *SPKKernels) Push(spk *SPK) error {
	return kernels.change(func(set *C.SidereonSpkKernels) error {
		return spk.with(func(kernel *C.SidereonSpk) error {
			return statusCall(func() C.enum_SidereonStatus { return C.sidereon_spk_kernels_push(set, kernel) })
		})
	})
}

func (kernels *SPKKernels) PushBytes(data []byte) error {
	input, length := bytePointer(data)
	err := kernels.change(func(set *C.SidereonSpkKernels) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_spk_kernels_push_bytes(set, input, length) })
	})
	runtime.KeepAlive(data)
	return err
}

func (kernels *SPKKernels) Len() (int, error) {
	var out C.size_t
	err := kernels.with(func(set *C.SidereonSpkKernels) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_spk_kernels_len(set, &out) })
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "number of kernels")
}

func (kernels *SPKKernels) State(target, center int32, etSecondsTDB float64, frame *int32) (SPKState, error) {
	var out C.SidereonSpkState
	err := kernels.with(func(set *C.SidereonSpkKernels) error {
		return statusCall(func() C.enum_SidereonStatus {
			if frame != nil {
				return C.sidereon_spk_kernels_state_in_frame(set, C.int32_t(target), C.int32_t(center), C.double(etSecondsTDB), C.int32_t(*frame), &out)
			}
			return C.sidereon_spk_kernels_state(set, C.int32_t(target), C.int32_t(center), C.double(etSecondsTDB), &out)
		})
	})
	return spkStateFromC(out), err
}
