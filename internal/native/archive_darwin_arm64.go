//go:build cgo && darwin && arm64 && !sidereon_use_system_lib

package native

// #cgo LDFLAGS: ${SRCDIR}/lib/darwin-arm64/libsidereon_darwin_arm64.a
import "C"

import _ "sidereon.dev/go/v4/internal/native/lib/darwin-arm64"
