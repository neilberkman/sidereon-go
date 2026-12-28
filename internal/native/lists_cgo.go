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

// searchedRowsLocked reads a list for which every call of C computes all rows. The first
// call has room for 64; a second one follows only for more.
func searchedRowsLocked[T any](label string, call func(*T, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]T, error) {
	const room = 64
	rows := make([]T, room)
	var written, required C.size_t
	err := statusErrorLocked(uint32(call(&rows[0], room, &written, &required)))
	if required > room {
		return copyRowsLocked(label, call)
	}
	if err != nil {
		return nil, err
	}
	got, err := validateTwoPassCounts(label, room, int(required), uint64(written), uint64(required))
	if err != nil {
		return nil, err
	}
	return rows[:got], nil
}

// allocRows returns C memory for the rows of a list, all bytes zero. No rows give nil.
func allocRows[T any](alloc *cRtkAlloc, count int, label string) ([]T, error) {
	var zero T
	bytes, err := checkedNativeAllocationSize(count, unsafe.Sizeof(zero))
	if err != nil || count == 0 {
		return nil, err
	}
	memory, err := alloc.malloc(bytes, label)
	if err != nil {
		return nil, err
	}
	return unsafe.Slice((*T)(memory), count), nil
}

// firstRow returns the address of a list for C, NULL for one without rows.
func firstRow[T any](rows []T) *T {
	if len(rows) == 0 {
		return nil
	}
	return &rows[0]
}

// doublesToC returns a list of numbers for C.
func doublesToC(values []float64) []C.double {
	out := make([]C.double, len(values))
	for i, value := range values {
		out[i] = C.double(value)
	}
	return out
}

// tokensToC copies satellite tokens into C memory.
func tokensToC(alloc *cRtkAlloc, values []string, label string) (**C.char, C.size_t, error) {
	rows, err := allocRows[*C.char](alloc, len(values), label)
	if err != nil {
		return nil, 0, err
	}
	for i, value := range values {
		if len(value) >= 16 {
			return nil, 0, errTokenTooLong
		}
		if rows[i], err = alloc.cstring(value, label); err != nil {
			return nil, 0, err
		}
	}
	return firstRow(rows), C.size_t(len(values)), nil
}

func tokensFromC(rows []C.SidereonSatelliteToken) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = tokenFromC(row)
	}
	return out
}
