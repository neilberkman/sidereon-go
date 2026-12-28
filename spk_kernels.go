package sidereon

import (
	"os"

	"sidereon.dev/go/v4/internal/native"
)

// FileRecord returns the metadata of the first record of the kernel.
func (s *SPK) FileRecord() (DAFFileRecord, error) {
	if s == nil || s.handle == nil {
		return DAFFileRecord{}, ErrClosed
	}
	value, err := s.handle.FileRecord()
	return publicDAFFileRecord(value), publicError(err)
}

// SPKSegment describes one segment of a kernel: the states of a body relative to another
// over a span of time.
type SPKSegment struct {
	// Name is the name of the segment.
	Name string
	// StartET and StopET are the ends of the span in TDB seconds past J2000.
	StartET, StopET float64
	// Target and Center are the NAIF identifiers of the bodies.
	Target, Center int32
	// Frame is the NAIF identifier of the reference frame.
	Frame int32
	// DataType is the SPK data type.
	DataType int32
	// StartAddress and EndAddress are the one-based addresses of the first and the last
	// word of the data.
	StartAddress, EndAddress int32
}

// Segments returns the segments of the kernel in the order of the file.
func (s *SPK) Segments() ([]SPKSegment, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.Segments()
	return orbitMap(values, func(value native.SPKSegment) SPKSegment { return SPKSegment(value) }), publicError(err)
}

func publicSPKState(value native.SPKState, err error) (SPKState, error) {
	if err != nil {
		return SPKState{}, publicError(err)
	}
	return SPKState(value), nil
}

// SPKSegmentState evaluates one segment at TDB seconds past J2000. data has the bytes of
// the whole kernel, byteOrder is that of its file record, and segment is one of
// SPK.Segments. The state is that of the target relative to the center in the frame of
// the segment.
func SPKSegmentState(data []byte, byteOrder DAFByteOrder, segment SPKSegment, etSecondsTDB float64) (SPKState, error) {
	return publicSPKState(native.SPKSegmentState(data, uint32(byteOrder), native.SPKSegment(segment), etSecondsTDB))
}

// SPKInertialFrameName returns the name of a NAIF inertial frame from 1 to 21.
func SPKInertialFrameName(frame int32) (string, error) {
	value, err := native.SPKInertialFrameName(frame)
	return value, publicError(err)
}

// SPKInertialFrameRotation returns the rotation from one NAIF inertial frame to another,
// each from 1 to 21.
func SPKInertialFrameRotation(from, to int32) (Matrix3, error) {
	value, err := native.SPKInertialFrameRotation(from, to)
	return Matrix3(value), publicError(err)
}

// SPKKernels is a set of kernels with the order in which they were added. It joins the
// segments of different kernels, and of two segments for one body and time it uses that
// of the later kernel. Methods may run concurrently; a method that adds a kernel waits for
// the others. Close is idempotent. The value must not be copied after first use.
type SPKKernels struct {
	_      noCopy
	handle *native.SPKKernels
}

// NewSPKKernels makes a set with copies of kernels in their order. The kernels stay with
// the caller.
func NewSPKKernels(kernels ...*SPK) (*SPKKernels, error) {
	if err := refuseClosed("kernels", kernels); err != nil {
		return nil, err
	}
	handle, err := native.NewSPKKernels()
	if err != nil {
		return nil, publicError(err)
	}
	set := &SPKKernels{handle: handle}
	for _, kernel := range kernels {
		if err := set.Push(kernel); err != nil {
			return nil, joinPublicErrors(err, set.Close())
		}
	}
	return set, nil
}

// Close releases the set and is idempotent.
func (kernels *SPKKernels) Close() error {
	if kernels == nil || kernels.handle == nil {
		return nil
	}
	return publicError(kernels.handle.Close())
}

// Push adds a copy of a kernel, which takes precedence over those before it.
func (kernels *SPKKernels) Push(kernel *SPK) error {
	if kernels == nil || kernels.handle == nil || kernel == nil || kernel.handle == nil {
		return ErrClosed
	}
	return publicError(kernels.handle.Push(kernel.handle))
}

// PushBytes adds the kernel of the bytes of a file, as Push. Bytes that are no kernel
// leave the set as it is.
func (kernels *SPKKernels) PushBytes(data []byte) error {
	if kernels == nil || kernels.handle == nil {
		return ErrClosed
	}
	return publicError(kernels.handle.PushBytes(data))
}

// Load adds the kernel of a file, as Push.
func (kernels *SPKKernels) Load(path string) error {
	if kernels == nil || kernels.handle == nil {
		return ErrClosed
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return kernels.PushBytes(data)
}

// Len returns the number of kernels.
func (kernels *SPKKernels) Len() (int, error) {
	if kernels == nil || kernels.handle == nil {
		return 0, ErrClosed
	}
	value, err := kernels.handle.Len()
	return value, publicError(err)
}

// State returns the state of a body relative to another at TDB seconds past J2000, as
// SPK.State.
func (kernels *SPKKernels) State(target, center int32, etSecondsTDB float64) (SPKState, error) {
	if kernels == nil || kernels.handle == nil {
		return SPKState{}, ErrClosed
	}
	return publicSPKState(kernels.handle.State(target, center, etSecondsTDB, nil))
}

// StateInFrame is State in a NAIF frame, as SPK.StateInFrame.
func (kernels *SPKKernels) StateInFrame(target, center int32, etSecondsTDB float64, frame int32) (SPKState, error) {
	if kernels == nil || kernels.handle == nil {
		return SPKState{}, ErrClosed
	}
	return publicSPKState(kernels.handle.State(target, center, etSecondsTDB, &frame))
}
