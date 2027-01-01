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

The archive set uses the C release named in that file and its exact
`bindings/c/include/sidereon.h` as `internal/native/sidereon.h`.
`internal/native/lib/manifest.sha256` records the release target, the header
version and checksum, the C ref and its resolved commit, and the archive build
settings. Its seven rows record each archive's checksum, byte count, path
relative to `internal/native/lib/`, Rust target, libc, C ref and C commit.
Release preparation checks the next build's settings in a temporary copy.
Replace the manifest only together with the seven rebuilt archives.

## Moving to a new C release

The sidereon-c tag `vX.Y.Z` has to be public and its engine crates have to be
on crates.io. On Linux arm64, with a sidereon-c checkout at that tag, one
command writes every version, pin, count and reference value:

```sh
./scripts/prepare_release.py X.Y.Z --c-repo ../sidereon-c
```

The versions of the engine and of `trust-region-least-squares` come from the
engine crate that Cargo resolves. On another machine run it with
`--no-references`, and run it again with `--only-references` on Linux arm64.
`python3 scripts/prepare_release.py --help` lists the files it writes. It
prepares them in a temporary copy, so a failure there changes nothing, and it
reports success only after `check-release.sh` and its own check find no
statement of an older release. After an interruption run the same command
again. Read the new `CHANGELOG.md` section before the commit.

The archives need the pin and the header but not the reference values, so both
can run at the same time:

1. Run the command with `--no-references`, commit, push the branch, and dispatch
   the Native archives workflow on it with `verify_reproduction=false`.
2. Meanwhile run it with `--only-references` on Linux arm64 and commit the
   result. Until then `check-release.sh vX.Y.Z` refuses the old reference values.
3. Copy `manifest.sha256` and the seven archives into `internal/native/lib/`,
   preserving the platform folders named in the manifest, and commit them.
4. Run the release candidate checks below, then tag `vX.Y.Z`.

## Module size

The Go command and the module proxy refuse a module whose zip file or extracted
content is larger than 500 MiB (524,288,000 bytes). CI and the archive workflow
compare the module's files with that limit:

```sh
./scripts/check-module-size.sh
```

## Archives

The build uses fat LTO, one codegen unit per crate and `opt-level = 3` for
both the C interface and the engine. It builds the standard library from
source with panic unwinding and its usual sorting routines. It installs
`rust-src` and `llvm-tools` with the pinned Rust compiler. Its `llvm-objcopy` removes embedded
bitcode and unneeded symbols before each archive is checked. Mach-O local
symbols keep their entries with short names because relocations and dead code
removal depend on them. The `$tlv$init` suffix identifies thread-local initializers
and must survive renaming. COFF import records stay intact.

The builder disables incremental compilation and sets the compiler flags,
target triple and output directories for each archive. It ignores inherited
`CARGO_PROFILE_RELEASE_*`, `RUSTFLAGS`, `CARGO_ENCODED_RUSTFLAGS`,
`MACOSX_DEPLOYMENT_TARGET` and target linker settings. It also clears
`RUSTC_WRAPPER`, `RUSTC_WORKSPACE_WRAPPER`, `CARGO_BUILD_RUSTC_WRAPPER`
and `CARGO_BUILD_RUSTC_WORKSPACE_WRAPPER`.

Before compiling, the builder uses Python 3 to check the Cargo configuration
from the current directory, its parents, included files and `CARGO_HOME`.
It refuses the following settings because they can change the compiler,
its inputs or the paths recorded in the archives. Remove the reported
setting before rebuilding.

- `build.rustc-wrapper`, `build.rustc-workspace-wrapper`, `alias.zigbuild`,
  `target.*.linker` and per-target build script overrides.
- All `[profile.release]` settings, including package and build overrides,
  and all `[unstable]` settings.
- All `[env]` entries, even without `force`. Cargo can pass these to nested
  commands and build scripts. This includes `RUSTFLAGS`, `CARGO_INCREMENTAL`,
  wrappers and every name starting with `CARGO_PROFILE_RELEASE_`.
- `paths`, `[patch]`, `source.crates-io.replace-with` and `resolver.lockfile-path`.

Linux uses a section per function for both glibc and musl. The sections
share names (`-Z no-unique-section-names`) to reduce the ELF string tables.
Pass the archive directly to the final link so the linker can discard
individual sections by index. A partial link (`-r`) combines sections with
the same name and keeps unused functions.
On Linux arm64, tuning instruction scheduling for Neoverse N1 also speeds up
some calls on generic arm64 processors and requires no extra CPU features.

To discard unused functions on Linux, pass
`-ldflags='-extldflags=-Wl,--gc-sections'` to `go build`.
Go rejects the flag in package cgo directives. With glibc on Linux arm64, a Go
program using time conversion, SP3, SPP and RTK took 45,843,920 bytes with
`--no-gc-sections` and 34,801,376 with `--gc-sections`.
On macOS, `-dead_strip` works without separate
function sections. On Windows, separate sections would require a COFF BigObj
file that Go rejects in a cgo archive.

On macOS, run `./scripts/build-native-archives.sh` to produce the seven
archives and `internal/native/lib/manifest.sha256`. The script also runs on
Linux, for tests, but its archives differ there in their bytes, and the
reproduction check on a release tag builds on macOS. The Native archives
workflow's manual dispatch with `verify_reproduction=false` produces the
same files in `sidereon-go-native-archives`. Use the release candidate's Go
branch or commit as the checkout ref. The workflow resolves
`SIDEREON_RELEASE_VERSION` from the checked-out ref's pin and manifest and
fails if the manifest, header, C source pin, and requested tag disagree. The
header must already match the C tag. On pull requests and release tags the
workflow rebuilds the seven archives in one job and compares them and
`manifest.sha256` with the checked-in files byte for byte:

```sh
./scripts/build-native-archives.sh --verify
./scripts/build-native-archives.sh --stage-dir DIR
./scripts/compare-native-archives.sh DIR
```

For a release candidate, run the normal checks and both consumer checks:

```sh
./scripts/smoke-fixtures.sh
./scripts/test-native-archives.sh
./scripts/check-release.sh vX.Y.Z
./scripts/test-packed-module.sh
./scripts/test-vendored-module.py
```

The packed consumer uses the package files in the working tree, places it in a
temporary module outside the checkout, resolves it through a local module
replacement, and performs a numerical solve. It does not publish or contact a
module proxy. The archive verifier checks the complete seven-target set,
manifest, hashes, archive formats, source identity, and release metadata.
