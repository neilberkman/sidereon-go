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
version and checksum, the C ref and its resolved commit, `codegen_units=1` and
`function_sections=no`. Its seven rows record each archive's checksum, byte
count, path relative to `internal/native/lib/`, Rust target, libc, C ref and
C commit. Archives are compiled with one codegen unit per crate
(`CARGO_PROFILE_RELEASE_CODEGEN_UNITS=1`) and without a
section for each function (`-Z function-sections=no`, which shrinks the Linux
archives) to keep the module within the size limit below. The release check
requires the header and archive provenance to agree.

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
