# Release maintenance

The Go module, C binding, and canonical engine use one lockstep version. For a
release ref `vX.Y.Z`, the C header macros, Go version claims, and bundled static
archives must all identify `X.Y.Z`. Run the release check from the repository
root:

```sh
./scripts/check-release.sh vX.Y.Z
```

The shared C source ref is the one-line file
`internal/native/lib/sidereon-c.ref`. Both the archive builder and release
check consume that file. Keep it to one non-empty line and do not add a second
source-ref setting.

The 4.6.0 archive set uses the sidereon-c `v4.6.0` release and its exact
`bindings/c/include/sidereon.h` as `internal/native/include/sidereon.h`.
The manifest records `release_target=4.6.0`, `header_version=4.6.0`,
`source_ref=v4.6.0`, `codegen_units=1`, the resolved C commit and the header
checksum. Its seven rows record each archive's checksum, byte count, Rust
target, libc, C ref and C commit. Archives are compiled with one codegen unit
per crate (`CARGO_PROFILE_RELEASE_CODEGEN_UNITS=1`) so the module stays within
the Go module proxy's 500 MiB source-tree limit. The release check requires
the header and archive provenance to agree.

On macOS, run `./scripts/build-native-archives.sh` to produce the seven
archives and `internal/native/lib/manifest.sha256`. The Native archives
workflow's manual dispatch with `verify_reproduction=false` produces the
same files in `sidereon-go-native-archives`. Use the release candidate's Go
branch or commit as the checkout ref. The workflow resolves
`SIDEREON_RELEASE_VERSION` from the checked-out ref's pin and manifest and
fails if the manifest, header, C source pin, and requested tag disagree. The
header must already match the C tag. The workflow checks byte-for-byte
reproduction on a Go release tag.

For a release candidate, run the normal checks and the packed consumer check:

```sh
./scripts/smoke-fixtures.sh
./scripts/test-native-archives.sh
./scripts/check-release.sh vX.Y.Z
./scripts/test-packed-module.sh
```

The packed consumer uses the package files in the working tree, places it in a
temporary module outside the checkout, resolves it through a local module
replacement, and performs a numerical solve. It does not publish or contact a
module proxy. The archive verifier checks the complete seven-target set,
manifest, hashes, archive formats, source identity, and release metadata.
