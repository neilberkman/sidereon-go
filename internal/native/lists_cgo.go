//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import "unsafe"

// copyRowsLocked performs the list contract of the C library on the caller's
// locked thread: a call for the number, then one with a buffer of that size.
func copyRowsLocked[T any](label string, call func(*T, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]T, error) {
	var written, required C.size_t
	if err := statusErrorLocked(uint32(call(nil, 0, &written, &required))); err != nil {
		return nil, err
	}
	count, err := validateNativeQuery(label, uint64(written), uint64(required))
	if err != nil {
		return nil, err
	}
	var zero T
	if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(zero)); err != nil {
		return nil, err
	}
	rows := make([]T, count)
	if count == 0 {
		return rows, nil
	}
	written, required = 0, 0
	if err := statusErrorLocked(uint32(call(&rows[0], C.size_t(count), &written, &required))); err != nil {
		return nil, err
	}
	got, err := validateTwoPassCounts(label, count, count, uint64(written), uint64(required))
	if err != nil {
		return nil, err
	}
	return rows[:got], nil
}
