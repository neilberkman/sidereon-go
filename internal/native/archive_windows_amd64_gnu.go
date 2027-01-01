//go:build cgo && windows && amd64 && !sidereon_use_system_lib

package native

import archive "sidereon.dev/go/native/windows-amd64-gnu/v4"

const archiveModule = "sidereon.dev/go/native/windows-amd64-gnu/v4"
const archiveVersion = archive.Version
