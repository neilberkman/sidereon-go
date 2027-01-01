//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import "embed"

// Keep the licenses and accompanying sources in vendored copies of the module.
//
//go:embed LICENSES third_party_source
var _ embed.FS

// backendUnavailable reports no error when the native library is linked.
func backendUnavailable() error { return nil }

// panicIfBackendUnavailable does nothing when the native library is linked.
func panicIfBackendUnavailable(error) {}
