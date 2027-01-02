// Package darwinarm64 holds the Sidereon static archive for darwin/arm64.
package darwinarm64

import "embed"

// Keep the licenses and accompanying sources in vendored copies.
//
//go:embed LICENSES third_party_source
var _ embed.FS

// Version is the Sidereon release supplied by this archive.
const Version = "4.19.0"
