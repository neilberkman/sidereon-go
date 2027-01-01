//go:build cgo && darwin && amd64 && !sidereon_use_system_lib

package native

// #cgo LDFLAGS: ${SRCDIR}/lib/darwin-amd64/libsidereon_darwin_amd64.a
import "C"

import _ "sidereon.dev/go/v4/internal/native/lib/darwin-amd64"
