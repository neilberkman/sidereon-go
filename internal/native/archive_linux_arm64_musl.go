//go:build cgo && linux && arm64 && !sidereon_use_system_lib && sidereon_linux_musl && !sidereon_linux_glibc

package native

import archive "sidereon.dev/go/native/linux-arm64-musl/v4"

const archiveModule = "sidereon.dev/go/native/linux-arm64-musl/v4"
const archiveVersion = archive.Version
