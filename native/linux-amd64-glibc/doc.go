// Package linuxamd64glibc holds the Sidereon static archive for linux/amd64 (glibc).
package linuxamd64glibc

import "embed"

// Keep the licenses and accompanying sources in vendored copies.
//
//go:embed LICENSES third_party_source
var _ embed.FS

// Version is the Sidereon release supplied by this archive.
const Version = "4.18.0"
