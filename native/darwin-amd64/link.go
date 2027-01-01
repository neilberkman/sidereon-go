//go:build cgo && darwin && amd64 && !sidereon_use_system_lib

package darwinamd64

// #cgo LDFLAGS: ${SRCDIR}/libsidereon_darwin_amd64.a
import "C"
