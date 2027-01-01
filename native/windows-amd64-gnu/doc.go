// Package windowsamd64gnu holds the Sidereon static archive for windows/amd64 (gnu).
package windowsamd64gnu

import "embed"

// Keep the licenses and accompanying sources in vendored copies.
//
//go:embed LICENSES third_party_source
var _ embed.FS

// Version is the Sidereon release supplied by this archive.
const Version = "4.18.0"
