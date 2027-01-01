//go:build cgo && !sidereon_use_system_lib && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && ((sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func init() {
	// A duplicate false key means the native module and header disagree.
	// Fix any local replacements and refresh vendor with go mod vendor.
	_ = map[bool]struct{}{false: {}, archiveVersion == headerVersion: {}}

	// A local copy can contain an older archive even if its Go files match.
	if got := linkedVersion(); got != headerVersion {
		panic("sidereon: " + archiveModule + " has linked archive v" + got + ", expected v" + headerVersion +
			". Remove any stale replacement, run go get sidereon.dev/go/v4@v" + headerVersion +
			" and refresh vendor with go mod vendor if used.")
	}
}
