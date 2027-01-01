# Release maintenance

The eight Go modules, C library and engine use one version. For a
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
relative to `native/`, Rust target, libc, C ref and C commit.
Release preparation checks the next build's settings in a temporary copy.
Replace the manifest only together with the seven rebuilt archives and `go.sum`.

## Working in a checkout

The root `go.work` includes the main module and all seven platform modules.
Leave it enabled for builds, tests, vet and fuzzing before publication.
Remove `-mod=mod` from `GOFLAGS` in a workspace.
On Linux set `GOFLAGS=-tags=sidereon_linux_glibc` or use the musl tag.
The workspace uses the checked-in archives. Keep replacements out of every
`go.mod`. With an empty cache, `go list -m all`, `go mod verify`,
`go mod tidy` and `go work sync` need a proxy with the new version.
Workspace commands can write the main module's `go.mod` hash to
`go.work.sum`. Keep that file local. To test a fork,
replace the main module in the consumer. To test a local archive too,
replace its `sidereon.dev/go/native/<platform>/v4` module separately.

Each platform module requires the main module at its own version. This
keeps upgrades and downgrades together without a package import cycle.
Run `go mod tidy` only in the main module. In a platform module it removes
the requirement because no Go file imports the main package.
The build checks the selected module version against the C header.
Startup checks the version reported by the linked archive.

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
3. From the artifact, copy `internal/native/lib/manifest.sha256` and the
   seven `native/<platform>/*.a` files to those paths in the checkout.
   Run `./scripts/native_modules.py --write` and commit `go.sum` with them.
   A local full archive build does this automatically.
4. Run the release candidate checks below before tagging.

Preparation sets the seven direct requirements in path order and the
matching requirement in each platform module. It copies `LICENSE`,
`THIRD-PARTY-NOTICES.md`, `LICENSES/` and `third_party_source/` from the
root into every module. The preview check leaves the
previous archive checksums alone. After the build, `native_modules.py`
checks each archive against the manifest and computes the two Go hashes
per module offline. Go's `h1` covers the sorted file names under
`module@version/` and their SHA-256 digests. The separate module file
hash uses just `go.mod`. The vendored consumer checks all fourteen entries
against the Go command using a fresh file proxy. It checks the notices,
licenses and sources in each zip and again in `vendor/`.

## Publishing all eight modules

Make the discovery pages live first. Check `?go-get=1` at `sidereon.dev/go`,
`/go/v4` and all seven `/go/native/<platform>/v4` paths. Each native page
and the prefix page must name `sidereon.dev/go` as the repository root.

Create `native/<platform>/vX.Y.Z` for each platform and `vX.Y.Z` for the
main module on the same accepted commit. Push all eight explicit tag refs
together with `git push --atomic`. The workflows match only root `v*` tags.
[GitHub skips tag events for pushes of more than three tags](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#push).
Dispatch CI and Native archives once each on the root tag with `ref=vX.Y.Z`
and set `verify_reproduction=true` for Native archives.

Check the seven native modules first and then the main module through
`proxy.golang.org`. Verify each version's `.info` commit, `.mod`, zip and
checksums. Dispatch Public module consumer once on the root tag with
`version=vX.Y.Z`. Wait for all three runs before announcing the release.
If a module is missing, stop and check the remote refs. Retry propagation
of the same commit. Never move a published tag. If published bytes need
correction, release a new patch of the full set.

## Module size

The Go command and the module proxy refuse a module whose zip file or extracted
content is larger than 500 MiB (524,288,000 bytes). CI and the archive workflow
compare both sizes for each module with that limit:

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
temporary module outside the checkout, resolves all eight modules through
local replacements, and performs a numerical solve. It does not publish or contact a
module proxy. The archive verifier checks the complete seven-target set,
manifest, hashes, archive formats, source identity, and release metadata.
