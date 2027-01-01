//go:build cgo && darwin && arm64 && !sidereon_use_system_lib

package darwinarm64

// #cgo LDFLAGS: ${SRCDIR}/libsidereon_darwin_arm64.a
import "C"
