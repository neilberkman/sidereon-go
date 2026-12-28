//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <stdint.h>
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

// callerFunction keeps what a function of the caller reports during one call of C.
type callerFunction struct {
	function any
	err      error
	panicked bool
	value    any
}

// run calls fn, which calls the function. A panic must not pass through C, and after an
// error or a panic the function is not called again. It returns the number for C.
func (call *callerFunction) run(fn func() error) C.int32_t {
	if call.err != nil || call.panicked {
		return 1
	}
	call.panicked = true
	func() {
		defer func() {
			if call.panicked {
				call.value = recover()
			}
		}()
		call.err = fn()
		call.panicked = false
	}()
	if call.err != nil || call.panicked {
		return 1
	}
	return 0
}

// callerFunctionOf returns the call that user_data stands for.
func callerFunctionOf(data unsafe.Pointer) *callerFunction {
	return cgo.Handle(*(*C.uintptr_t)(data)).Value().(*callerFunction)
}

// withCallerFunction runs call with the user_data of a function of the caller. The error
// of the function takes the place of that of the call, and its panic is raised again.
func withCallerFunction(function any, call func(userData unsafe.Pointer) error) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	memory, err := allocRows[C.uintptr_t](alloc, 1, "function of the caller")
	if err != nil {
		return err
	}
	state := &callerFunction{function: function}
	handle := cgo.NewHandle(state)
	defer handle.Delete()
	memory[0] = C.uintptr_t(handle)
	err = withFunctionOfCaller(func() error { return call(unsafe.Pointer(&memory[0])) })
	if state.panicked {
		panic(state.value)
	}
	if state.err != nil {
		return state.err
	}
	return err
}
