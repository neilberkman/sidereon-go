//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import (
	"errors"
	"unsafe"
)

func (h *positioningHandle) isClosed() bool {
	return errors.Is(h.with(func(unsafe.Pointer) error { return nil }), ErrClosed)
}

func (value *TLE) Closed() bool                     { return value.handle.isClosed() }
func (value *SP3) Closed() bool                     { return value.handle.isClosed() }
func (value *SPK) Closed() bool                     { return value.handle.isClosed() }
func (value *Ionex) Closed() bool                   { return value.handle.isClosed() }
func (value *GNSSAttitudeLaw) Closed() bool         { return value.handle.isClosed() }
func (value *OrbitAttitudeTrajectory) Closed() bool { return value.handle.isClosed() }
func (value *Sgp4Satellite) Closed() bool           { return value.handle.isClosed() }
func (value *OMM) Closed() bool                     { return value.handle.isClosed() }
func (value *SBASIonoGrid) Closed() bool            { return (*positioningHandle)(value.handle).isClosed() }
func (value *ExactEpoch) Closed() bool              { return value.handle.isClosed() }
func (value *SsrPhaseContinuityToken) Closed() bool { return value.handle.isClosed() }
func (value *ForceModel) Closed() bool              { return value.handle.isClosed() }
