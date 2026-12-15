//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// backendUnavailable returns the error that calls needing the native library
// report in a build without it.
func backendUnavailable() error { return native.Unavailable() }

// panicIfBackendUnavailable panics with err when err reports that the native
// library is unavailable. Calls without an error result use it, so that a
// build without the library never returns a value the engine did not compute.
func panicIfBackendUnavailable(err error) {
	if errors.Is(err, native.ErrUnavailable) {
		panic(err)
	}
}
