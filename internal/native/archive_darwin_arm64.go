//go:build cgo && darwin && arm64 && !sidereon_use_system_lib

package native

import archive "sidereon.dev/go/native/darwin-arm64/v4"

const archiveModule = "sidereon.dev/go/native/darwin-arm64/v4"
const archiveVersion = archive.Version
