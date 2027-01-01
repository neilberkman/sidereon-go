//go:build cgo && linux && amd64 && !sidereon_use_system_lib && sidereon_linux_glibc && !sidereon_linux_musl

package native

// #cgo LDFLAGS: ${SRCDIR}/lib/linux-amd64-glibc/libsidereon_linux_amd64_glibc.a -lgcc_eh -lutil -lrt -lpthread -lm -ldl
import "C"

import _ "sidereon.dev/go/v4/internal/native/lib/linux-amd64-glibc"
