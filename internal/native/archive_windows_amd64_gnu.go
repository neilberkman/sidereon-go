//go:build cgo && windows && amd64 && !sidereon_use_system_lib

package native

// #cgo LDFLAGS: ${SRCDIR}/lib/windows-amd64-gnu/libsidereon_windows_amd64_gnu.a -lgcc_eh -lws2_32 -luserenv -lbcrypt -lntdll
import "C"

import _ "sidereon.dev/go/v4/internal/native/lib/windows-amd64-gnu"
