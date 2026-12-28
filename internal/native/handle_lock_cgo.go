//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <stdint.h>

#if defined(_MSC_VER)
static __declspec(thread) char go_thread_mark;
#else
static __thread char go_thread_mark;
#endif

static inline uintptr_t go_thread_id(void) { return (uintptr_t)&go_thread_mark; }
*/
import "C"

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

// handleLock is the lock of a native handle. A function of the caller runs on the locked
// thread of the call that runs it. A use of a handle from inside the function that finds
// the handle held by that call takes it without waiting, or is refused if one of the two
// changes the handle: waiting would never end.
type handleLock struct{ sync.RWMutex }

// handleHold is one use of a handle, which release ends.
type handleHold struct {
	lock      *handleLock
	thread    *callerThread
	exclusive bool
}

// callerThread is what the calls with a function of the caller on one thread hold. Only
// the goroutine that is locked to the thread uses it.
type callerThread struct {
	calls []*callerCall
	held  map[*handleLock]*heldLock
}

// callerCall is the stack at the start of a call with a function of the caller.
type callerCall struct {
	stack [32]uintptr
	depth int
}

type heldLock struct {
	call      *callerCall
	count     int
	exclusive bool
}

var (
	// callerCalls counts the running calls with a function of the caller. While it is
	// zero, no lock looks for its thread.
	callerCalls   atomic.Int64
	callerThreads sync.Map // of the thread id to *callerThread
)

// withFunctionOfCaller runs a call that runs a function of the caller. It has to enclose
// every use of a handle by that call.
func withFunctionOfCaller(call func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	callerCalls.Add(1)
	defer callerCalls.Add(-1)
	id := uintptr(C.go_thread_id())
	value, nested := callerThreads.Load(id)
	if !nested {
		value = &callerThread{held: map[*handleLock]*heldLock{}}
		callerThreads.Store(id, value)
		defer callerThreads.Delete(id)
	}
	thread, started := value.(*callerThread), new(callerCall)
	started.depth = runtime.Callers(2, started.stack[:])
	thread.calls = append(thread.calls, started)
	defer func() { thread.calls = thread.calls[:len(thread.calls)-1] }()
	return call()
}

// hold waits for the handle and holds it, shared or exclusively. While callerCalls is zero
// a plain lock does the same, which the shared use of every short call takes.
func (lock *handleLock) hold(exclusive bool) (handleHold, error) {
	hold := handleHold{lock: lock, exclusive: exclusive}
	if callerCalls.Load() != 0 {
		// Without the lock the goroutine can move to another thread at any time, and the
		// marks it looked up would be those of another goroutine.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if value, ok := callerThreads.Load(uintptr(C.go_thread_id())); ok {
			hold.thread = value.(*callerThread)
			if held := hold.thread.held[lock]; held != nil {
				if held.exclusive || exclusive {
					return handleHold{}, handleInUse(held)
				}
				held.count++
				return hold, nil
			}
		}
	}
	if exclusive {
		lock.Lock()
	} else {
		lock.RLock()
	}
	if hold.thread != nil {
		calls := hold.thread.calls
		hold.thread.held[lock] = &heldLock{call: calls[len(calls)-1], count: 1, exclusive: exclusive}
	}
	return hold, nil
}

func (hold handleHold) release() {
	if hold.thread != nil {
		held := hold.thread.held[hold.lock]
		if held.count--; held.count > 0 {
			return
		}
		delete(hold.thread.held, hold.lock)
	}
	if hold.exclusive {
		hold.lock.Unlock()
	} else {
		hold.lock.RUnlock()
	}
}

// ErrHandleInUse is part of the error of a use of a handle from inside a function that a
// call runs, if the call or the use changes the handle.
var ErrHandleInUse = errors.New("sidereon: handle is in use")

// handleInUse names the refused use, the call that holds the handle and the handle, which
// is the receiver of the one that changes it.
func handleInUse(held *heldLock) error {
	var stack [32]uintptr
	inner := publicCallOf(stack[:runtime.Callers(2, stack[:])])
	outer := publicCallOf(held.call.stack[:held.call.depth])
	owner := inner
	if held.exclusive {
		owner = outer
	}
	handle, _, method := strings.Cut(owner, ".")
	if !method {
		handle = "handle"
	}
	return fmt.Errorf("%w: %s holds the %s while it runs the function that calls %s", ErrHandleInUse, outer, handle, inner)
}

// publicCallOf returns the innermost exported function of the package on a stack, such as
// "SP3.State".
func publicCallOf(stack []uintptr) string {
	const internal = "/internal/native."
	frames, prefix := runtime.CallersFrames(stack), ""
	for {
		frame, more := frames.Next()
		if path, _, ok := strings.Cut(frame.Function, internal); ok {
			prefix = path + "."
		} else if name, ok := strings.CutPrefix(frame.Function, prefix); ok && prefix != "" {
			name = strings.NewReplacer("(*", "", ")", "", "[...]", "").Replace(name)
			parts := strings.Split(name, ".")
			if len(parts) > 1 && !exportedName(parts[1]) {
				parts = parts[:1] // A closure of a function.
			}
			if exportedName(parts[0]) {
				return strings.Join(parts[:min(len(parts), 2)], ".")
			}
		}
		if !more {
			return "a call"
		}
	}
}

func exportedName(name string) bool { return name != "" && name[0] >= 'A' && name[0] <= 'Z' }
