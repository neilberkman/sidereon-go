//go:build cgo && linux && arm64 && !sidereon_use_system_lib && sidereon_linux_glibc && !sidereon_linux_musl

package linuxarm64glibc

// #cgo LDFLAGS: ${SRCDIR}/libsidereon_linux_arm64_glibc.a -lgcc_eh -lutil -lrt -lpthread -lm -ldl
import "C"
