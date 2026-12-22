//go:build cgo

// Package nativeheap reads how much memory the C allocator has handed out.
// Only tests import it, so it is not part of any program that uses the module.
package nativeheap

/*
#include <stddef.h>
#include <stdlib.h>
#if defined(__APPLE__)
#include <malloc/malloc.h>
#elif defined(__GLIBC__)
#if __GLIBC_PREREQ(2, 33)
#include <malloc.h>
#define HAVE_MALLINFO2
#endif
#endif

static size_t heap_in_use(void) {
#if defined(__APPLE__)
	malloc_statistics_t statistics;
	malloc_zone_statistics(NULL, &statistics);
	return statistics.size_in_use;
#elif defined(HAVE_MALLINFO2)
	struct mallinfo2 info = mallinfo2();
	return info.uordblks + info.hblkhd;
#else
	return 0;
#endif
}
*/
import "C"

// InUse returns the bytes that malloc has handed out and not taken back, and
// false where the C library does not report them.
func InUse() (uint64, bool) {
	size := uint64(C.heap_in_use())
	return size, size != 0
}
