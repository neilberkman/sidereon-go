//go:build cgo && linux && arm64 && !sidereon_use_system_lib && sidereon_linux_musl && !sidereon_linux_glibc

package linuxarm64musl

// #cgo LDFLAGS: ${SRCDIR}/libsidereon_linux_arm64_musl.a -lgcc_eh -lutil -lrt -lpthread -lm -ldl
import "C"
