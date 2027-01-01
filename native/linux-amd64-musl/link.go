//go:build cgo && linux && amd64 && !sidereon_use_system_lib && sidereon_linux_musl && !sidereon_linux_glibc

package linuxamd64musl

// #cgo LDFLAGS: ${SRCDIR}/libsidereon_linux_amd64_musl.a -lgcc_eh -lutil -lrt -lpthread -lm -ldl
import "C"
