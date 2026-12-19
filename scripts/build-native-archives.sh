#!/usr/bin/env bash
set -Eeuo pipefail
IFS=$'\n\t'

# Build the seven public sidereon-c static libraries consumed by sidereon-go.
# The checked-in source selector is internal/native/lib/sidereon-c.ref. For a
# clean pre-release source snapshot, pass both --source-dir and --source-ref;
# the ref must be the exact commit in that local checkout.
#
# Target matrix:
#   darwin/arm64       aarch64-apple-darwin
#   darwin/amd64       x86_64-apple-darwin
#   linux/amd64 glibc  x86_64-unknown-linux-gnu, glibc floor 2.17
#   linux/arm64 glibc  aarch64-unknown-linux-gnu, glibc floor 2.17
#   linux/amd64 musl   x86_64-unknown-linux-musl
#   linux/arm64 musl   aarch64-unknown-linux-musl
#   windows/amd64 GNU  x86_64-pc-windows-gnu
#
# cargo-zigbuild supplies the linker/sysroot for glibc-floor, musl, and Windows
# GNU builds. The host libc is never used to select a Linux target libc.

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
ROOT_DIR=$(cd "$SCRIPT_DIR/.." && pwd -P)
LIB_DIR="$ROOT_DIR/internal/native/lib"
BUILD_ROOT="${NATIVE_BUILD_ROOT:-$ROOT_DIR/.native-build}"
TARGET_DIR="${CARGO_TARGET_DIR:-$BUILD_ROOT/target}"
C_REF_FILE="$LIB_DIR/sidereon-c.ref"

[[ -f "$C_REF_FILE" ]] || { echo "native archive error: missing $C_REF_FILE" >&2; exit 1; }
SIDEREON_C_REF=$(awk '
  /^[[:space:]]*(#|$)/ { next }
  { value=$0; count++ }
  END { if (count != 1) exit 1; print value }
' "$C_REF_FILE") || { echo "native archive error: $C_REF_FILE must contain exactly one source ref" >&2; exit 1; }
SIDEREON_C_REF=$(printf '%s' "$SIDEREON_C_REF" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
SIDEREON_C_REPOSITORY="${SIDEREON_C_REPOSITORY:-https://github.com/neilberkman/sidereon-c.git}"
SIDEREON_C_SOURCE="${SIDEREON_C_SOURCE:-}"
RELEASE_VERSION="${SIDEREON_RELEASE_VERSION:-4.5.1}"
GLIBC_FLOOR="${SIDEREON_GLIBC_FLOOR:-2.17}"
CARGO_ZIGBUILD_VERSION="0.23.3"

ZIG="$HOME/.local/share/mise/installs/zig/0.15.2/bin/zig"
CARGO_ZIGBUILD_ZIG_COMMAND="$ZIG"
CARGO_ZIGBUILD_ZIG_COMMAND_ARGS=""
CARGO_ZIGBUILD_ZIG_VERSION="0.15.2"

# Keep the requested tool precedence. CARGO_HOME/bin is appended so an
# installed cargo-zigbuild is found without displacing the required paths.
export PATH="/opt/homebrew/bin:$HOME/.cargo/bin:$HOME/.local/share/mise/installs/zig/0.15.2/bin:${CARGO_HOME:-$ROOT_DIR/.cargo-home}/bin:$PATH"
export CARGO_HOME="${CARGO_HOME:-$ROOT_DIR/.cargo-home}"
CARGO="${CARGO:-$(command -v cargo || true)}"
RUSTC="${RUSTC:-$(command -v rustc || true)}"
RUSTUP="${RUSTUP:-$(command -v rustup || true)}"
export GOPATH="${GOPATH:-$ROOT_DIR/.gopath}"
export GOMODCACHE="${GOMODCACHE:-$GOPATH/pkg/mod}"
export GOCACHE="${GOCACHE:-$ROOT_DIR/.gocache}"
export TMPDIR="${TMPDIR:-/tmp}"
export CARGO_TARGET_DIR="$TARGET_DIR"
export ZIG_LOCAL_CACHE_DIR="$BUILD_ROOT/zig-local-cache"
export ZIG_GLOBAL_CACHE_DIR="$BUILD_ROOT/zig-global-cache"
export CARGO_ZIGBUILD_CACHE_DIR="$BUILD_ROOT/cargo-zigbuild-cache"
export CARGO_ZIGBUILD_ZIG_COMMAND CARGO_ZIGBUILD_ZIG_COMMAND_ARGS CARGO_ZIGBUILD_ZIG_VERSION
export RUSTC
# The archive release toolchain is fixed; a caller's shell selection must not
# silently change the compiler used for the seven published artifacts.
export RUSTUP_TOOLCHAIN="1.98.1"

MODE="build"
REPRODUCE_ARCHIVE=""
CLI_SOURCE_DIR=""
CLI_SOURCE_REF=""
# A release build normally follows the checked-in ref file. Before that ref is
# published, an operator may pin a clean local checkout by directory and full
# commit hash. Requiring both values prevents an unpublished hash from being
# fetched from the public remote by mistake.
while [[ $# -gt 0 ]]; do
  case "$1" in
    --verify)
      [[ "$MODE" == "build" ]] || { echo "native archive error: conflicting modes" >&2; exit 2; }
      MODE="verify"
      shift
      ;;
    --reproduce-archive)
      [[ "$MODE" == "build" && $# -ge 2 && -n "$2" ]] || { echo "native archive error: --reproduce-archive requires one archive and no other mode" >&2; exit 2; }
      MODE="reproduce"
      REPRODUCE_ARCHIVE="$2"
      shift 2
      ;;
    --source-dir)
      [[ $# -ge 2 && -n "$2" ]] || { echo "native archive error: --source-dir requires a path" >&2; exit 2; }
      CLI_SOURCE_DIR="$2"
      shift 2
      ;;
    --source-ref)
      [[ $# -ge 2 && -n "$2" ]] || { echo "native archive error: --source-ref requires a commit hash" >&2; exit 2; }
      CLI_SOURCE_REF="$2"
      shift 2
      ;;
    *)
      echo "usage: $0 [--verify | --reproduce-archive NAME] [--source-dir PATH --source-ref COMMIT]" >&2
      exit 2
      ;;
  esac
done
if [[ -n "$CLI_SOURCE_DIR" || -n "$CLI_SOURCE_REF" ]]; then
  if [[ -z "$CLI_SOURCE_DIR" || -z "$CLI_SOURCE_REF" ]]; then
    echo "native archive error: --source-dir and --source-ref must be supplied together" >&2
    exit 2
  fi
  if [[ ! "$CLI_SOURCE_REF" =~ ^[0-9a-fA-F]{40}$ ]]; then
    echo "native archive error: --source-ref must be a full 40-character commit hash" >&2
    exit 2
  fi
  if [[ ! -d "$CLI_SOURCE_DIR" ]]; then
    echo "native archive error: --source-dir is not a directory: $CLI_SOURCE_DIR" >&2
    exit 2
  fi
  SIDEREON_C_SOURCE="$CLI_SOURCE_DIR"
  SIDEREON_C_REF=$(printf '%s' "$CLI_SOURCE_REF" | tr '[:upper:]' '[:lower:]')
fi

die() {
  echo "native archive error: $*" >&2
  exit 1
}

note() {
  echo "native archive: $*"
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

file_size() {
  wc -c < "$1" | tr -d '[:space:]'
}

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

require_hash_command() {
  command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 || die "sha256sum or shasum is required"
}

header_macro() {
  local header=$1
  local macro=$2
  awk -v wanted="$macro" '
    $1 == "#define" && $2 == wanted { value = $3; count++ }
    END { if (count != 1) exit 1; print value }
  ' "$header"
}

header_version() {
  local header=$1
  local major minor patch string
  major=$(header_macro "$header" SIDEREON_VERSION_MAJOR) || die "missing SIDEREON_VERSION_MAJOR in $header"
  minor=$(header_macro "$header" SIDEREON_VERSION_MINOR) || die "missing SIDEREON_VERSION_MINOR in $header"
  patch=$(header_macro "$header" SIDEREON_VERSION_PATCH) || die "missing SIDEREON_VERSION_PATCH in $header"
  string=$(header_macro "$header" SIDEREON_VERSION_STRING) || die "missing SIDEREON_VERSION_STRING in $header"
  string=${string#\"}
  string=${string%\"}
  [[ "$string" == "$major.$minor.$patch" ]] || die "header version macros disagree in $header"
  printf '%s.%s.%s\n' "$major" "$minor" "$patch"
}

prepare_section_checker() {
  [[ -n "${SECTION_CHECKER:-}" ]] && return
  require_command go
  mkdir -p "$BUILD_ROOT"
  SECTION_CHECKER="$BUILD_ROOT/check-native-archive"
  CGO_ENABLED=0 go -C "$ROOT_DIR" build -o "$SECTION_CHECKER" ./internal/checkarchive
}

validate_archive() {
  local archive=$1
  [[ -f "$archive" && ! -L "$archive" ]] || die "missing or non-regular archive: $archive"
  prepare_section_checker
  "$SECTION_CHECKER" "$archive" || die "LLVM bitcode/LTO or invalid object in archive: $archive"
  local size magic members
  size=$(file_size "$archive")
  [[ "$size" =~ ^[0-9]+$ && "$size" -ge 1024 ]] || die "archive is empty or implausibly small: $archive ($size bytes)"
  magic=$(dd if="$archive" bs=1 count=8 2>/dev/null | od -An -t x1 | tr -d '[:space:]')
  [[ "$magic" == "213c617263683e0a" ]] || die "archive has no ar magic: $archive"
  members=$(ar -t "$archive" 2>/dev/null | wc -l | tr -d '[:space:]')
  [[ "$members" =~ ^[0-9]+$ && "$members" -gt 0 ]] || die "archive has no readable ar members: $archive"
  # The point of this check is that no path from the machine that built the
  # archive ends up in a published binary. Upstream Rust bakes its own builder
  # paths into the precompiled standard library it ships (compiler-builtins
  # carries /Users/runner/work/rust/rust/... from rust-lang's CI), and those
  # cannot be remapped from here, so they are allowed by name. Anything else
  # that looks like a home directory is a leak from this machine.
  local leaked
  leaked=$(strings "$archive" \
    | grep -Eo '(/Volumes/[^[:space:]"]*|/private/var/[^[:space:]"]*|/home/[^/[:space:]]+/[^[:space:]"]*|/Users/[^/[:space:]]+/[^[:space:]"]*)' \
    | grep -vE '^/Users/runner/work/rust/' \
    | sort -u | head -5 || true)
  if [[ -n "$leaked" ]]; then
    die "archive contains an absolute host path: $archive: $(printf '%s' "$leaked" | tr '\n' ' ')"
  fi
}

source_is_public() {
  local source=$1
  local remote
  remote=$(git -C "$source" config --get remote.origin.url || true)
  [[ -z "$remote" ]] && return 0
  case "$remote" in
    https://github.com/neilberkman/sidereon-c|https://github.com/neilberkman/sidereon-c.git|git@github.com:neilberkman/sidereon-c.git|ssh://git@github.com/neilberkman/sidereon-c.git)
      ;;
    *)
      die "source remote is not the public sidereon-c repository: $remote"
      ;;
  esac
}

verify_source() {
  local source=$1
  [[ -d "$source/.git" || -f "$source/.git" ]] || die "source is not a Git checkout: $source"
  [[ -z "$(git -C "$source" status --porcelain --untracked-files=all)" ]] || die "source checkout is not clean: $source"
  source_is_public "$source"
  local commit expected
  commit=$(git -C "$source" rev-parse --verify HEAD^{commit}) || die "cannot resolve source HEAD"
  expected=$(git -C "$source" rev-parse --verify "${SIDEREON_C_REF}^{commit}" 2>/dev/null) || die "source does not contain ref $SIDEREON_C_REF"
  [[ "$commit" == "$expected" ]] || die "source HEAD $commit does not match $SIDEREON_C_REF ($expected)"
  if [[ "$SIDEREON_C_REF" =~ ^[0-9a-fA-F]{40}$ ]]; then
    local lower_ref
    lower_ref=$(printf '%s' "$SIDEREON_C_REF" | tr '[:upper:]' '[:lower:]')
    [[ "$commit" == "$lower_ref" ]] || die "hash source ref is not the checked out commit"
  fi
  printf '%s\n' "$commit"
}

checkout_source() {
  if [[ -n "$SIDEREON_C_SOURCE" ]]; then
    SOURCE_DIR=$(cd "$SIDEREON_C_SOURCE" && pwd -P)
    return
  fi
  require_command git
  mkdir -p "$BUILD_ROOT"
  local parent source
  parent=$(mktemp -d "$TMPDIR/sidereon-c.XXXXXX")
  source="$parent/source"
  SOURCE_TEMP_PARENT="$parent"
  git clone --quiet "$SIDEREON_C_REPOSITORY" "$source"
  git -C "$source" checkout --quiet --detach "$SIDEREON_C_REF"
  SOURCE_DIR="$source"
}

manifest_meta() {
  local key=$1
  awk -F= -v wanted="# $key" '$1 == wanted { sub(/^# [^=]+=/, ""); print; exit }' "$LIB_DIR/manifest.sha256"
}

expected_archive_names() {
  printf '%s\n' \
    libsidereon_darwin_arm64.a \
    libsidereon_darwin_amd64.a \
    libsidereon_linux_amd64_glibc.a \
    libsidereon_linux_arm64_glibc.a \
    libsidereon_linux_amd64_musl.a \
    libsidereon_linux_arm64_musl.a \
    libsidereon_windows_amd64_gnu.a
}

expected_archive_metadata() {
  case "$1" in
    libsidereon_darwin_arm64.a) printf '%s\t%s\n' aarch64-apple-darwin none ;;
    libsidereon_darwin_amd64.a) printf '%s\t%s\n' x86_64-apple-darwin none ;;
    libsidereon_linux_amd64_glibc.a) printf '%s\t%s\n' x86_64-unknown-linux-gnu glibc ;;
    libsidereon_linux_arm64_glibc.a) printf '%s\t%s\n' aarch64-unknown-linux-gnu glibc ;;
    libsidereon_linux_amd64_musl.a) printf '%s\t%s\n' x86_64-unknown-linux-musl musl ;;
    libsidereon_linux_arm64_musl.a) printf '%s\t%s\n' aarch64-unknown-linux-musl musl ;;
    libsidereon_windows_amd64_gnu.a) printf '%s\t%s\n' x86_64-pc-windows-gnu gnu ;;
    *) die "unknown archive name: $1" ;;
  esac
}

verify_manifest_rows() {
  local manifest=$1
  local rows
  rows=$(awk -F '\t' '$0 !~ /^#/ && NF > 0 { count++ } END { print count + 0 }' "$manifest")
  [[ "$rows" == 7 ]] || die "manifest has $rows archive rows; expected 7"

  local name row hash size archive target libc ref commit actual_size actual_hash expected_target expected_libc
  while IFS= read -r name; do
    row=$(awk -F '\t' -v wanted="$name" '$0 !~ /^#/ && $3 == wanted { print; exit }' "$manifest")
    [[ -n "$row" ]] || die "manifest is missing $name"
    IFS=$'\t' read -r hash size archive target libc ref commit <<< "$row"
    [[ "$archive" == "$name" ]] || die "manifest archive column mismatch for $name"
    [[ "$hash" =~ ^[0-9a-f]{64}$ ]] || die "invalid SHA-256 for $name"
    [[ "$size" =~ ^[0-9]+$ && "$size" -ge 1024 ]] || die "invalid size for $name"
    [[ "$ref" == "$(manifest_meta source_ref)" ]] || die "source ref mismatch in $name"
    [[ "$commit" == "$(manifest_meta source_commit)" ]] || die "source commit mismatch in $name"
    IFS=$'\t' read -r expected_target expected_libc <<< "$(expected_archive_metadata "$name")"
    [[ "$target" == "$expected_target" && "$libc" == "$expected_libc" ]] || die "target metadata mismatch for $name"
    validate_archive "$LIB_DIR/$name"
    actual_size=$(file_size "$LIB_DIR/$name")
    actual_hash=$(sha256 "$LIB_DIR/$name")
    [[ "$actual_size" == "$size" ]] || die "size mismatch for $name: manifest $size, actual $actual_size"
    [[ "$actual_hash" == "$hash" ]] || die "SHA-256 mismatch for $name"
    note "verified $name ($actual_size bytes, $actual_hash)"
  done < <(expected_archive_names)

  local path base known
  for path in "$LIB_DIR"/*.a; do
    [[ -e "$path" ]] || continue
    base=${path##*/}
    known=$(expected_archive_names | awk -v wanted="$base" '$0 == wanted { print; exit }')
    [[ "$known" == "$base" ]] || die "unexpected archive in $LIB_DIR: $base"
  done
}

verify_version_rules() {
  local manifest=$1
  local ref version commit release
  ref=$(manifest_meta source_ref)
  version=$(manifest_meta header_version)
  commit=$(manifest_meta source_commit)
  release=$(manifest_meta release_target)
  [[ "$(manifest_meta manifest_version)" == 1 ]] || die "unsupported manifest version"
  [[ "$ref" =~ ^(v[0-9]+\.[0-9]+\.[0-9]+|[0-9a-f]{40})$ ]] || die "invalid source_ref in manifest: $ref"
  [[ "$commit" =~ ^[0-9a-f]{40}$ ]] || die "invalid source_commit in manifest: $commit"
  [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "invalid header_version in manifest: $version"
  [[ "$release" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "invalid release_target in manifest: $release"
  [[ "$(manifest_meta source_header_sha256)" =~ ^[0-9a-f]{64}$ ]] || die "invalid source header SHA-256"
  [[ "$ref" == "$SIDEREON_C_REF" ]] || die "manifest source_ref $ref disagrees with $C_REF_FILE"
  if [[ "$ref" =~ ^v([0-9]+\.[0-9]+\.[0-9]+)$ ]]; then
    [[ "$version" == "${BASH_REMATCH[1]}" ]] || die "tag $ref requires matching header macros; found $version"
    [[ "$release" == "${BASH_REMATCH[1]}" ]] || die "tag $ref requires matching release_target; found $release"
    note "release tag $ref has matching header version $version"
  else
    note "pre-release source ref $ref has pinned header version $version; release target is $release"
  fi
}

verify_only() {
  require_command ar
  [[ -f "$LIB_DIR/manifest.sha256" ]] || die "missing $LIB_DIR/manifest.sha256"
  local manifest=$LIB_DIR/manifest.sha256
  verify_version_rules "$manifest"
  local vendored_header="$ROOT_DIR/internal/native/include/sidereon.h"
  [[ -f "$vendored_header" && ! -L "$vendored_header" ]] || die "missing or non-regular vendored header: $vendored_header"
  [[ "$(sha256 "$vendored_header")" == "$(manifest_meta source_header_sha256)" ]] || die "vendored header digest differs from manifest"
  [[ "$(header_version "$vendored_header")" == "$(manifest_meta header_version)" ]] || die "vendored header version differs from manifest"
  [[ "$(manifest_meta glibc_floor)" == "$GLIBC_FLOOR" ]] || die "glibc floor mismatch"
  verify_manifest_rows "$manifest"
  note "target completeness, archive format, hashes, and version/ref rules passed"
}

build_one() {
  local os=$1 arch=$2 libc=$3 target=$4 mode=$5 zig_target=$6 output_name=$7
  note "building $output_name for $target${zig_target:+ (zig target $zig_target)}"
  local std_home="$BUILD_ROOT/std-rustup"
  if [[ -z "${STD_SYSROOT:-}" ]]; then
    RUSTUP_HOME="$std_home" "$RUSTUP" set auto-self-update disable
    RUSTUP_HOME="$std_home" "$RUSTUP" toolchain install 1.98.1 --profile minimal --component rust-src \
      --target aarch64-apple-darwin --target x86_64-apple-darwin \
      --target x86_64-unknown-linux-gnu --target aarch64-unknown-linux-gnu \
      --target x86_64-unknown-linux-musl --target aarch64-unknown-linux-musl --target x86_64-pc-windows-gnu
    STD_SYSROOT=$(RUSTUP_HOME="$std_home" "$RUSTUP" run 1.98.1 rustc --print sysroot)
  fi
  # Distributed std contains LLVM IR. Rebuild it as machine code for every target.
  (
    export RUSTUP_HOME="$std_home" RUSTC="$STD_SYSROOT/bin/rustc" RUSTC_BOOTSTRAP=1
    export CARGO_PROFILE_RELEASE_LTO=off
    # One codegen unit per crate: each unit otherwise carries its own copies of generic code, and the
    # seven archives must fit the Go module proxy's 500 MiB limit. Float semantics do not depend on it.
    export CARGO_PROFILE_RELEASE_CODEGEN_UNITS=1
    export RUSTFLAGS="$RUSTFLAGS -C embed-bitcode=no -C lto=off --remap-path-prefix=$STD_SYSROOT=__rust_sysroot__"
    if [[ "$mode" == "zig" ]]; then
      "$STD_SYSROOT/bin/cargo" zigbuild -Z build-std=std,panic_unwind \
        --manifest-path "$SOURCE_DIR/bindings/c/Cargo.toml" --package sidereon-c --locked --release --target "$zig_target"
    else
      "$STD_SYSROOT/bin/cargo" build -Z build-std=std,panic_unwind \
        --manifest-path "$SOURCE_DIR/bindings/c/Cargo.toml" --package sidereon-c --locked --release --target "$target"
    fi
  )

  local candidate
  for candidate in \
    "$TARGET_DIR/$target/release/libsidereon.a" \
    "$TARGET_DIR/$zig_target/release/libsidereon.a"; do
    if [[ -f "$candidate" ]]; then
      validate_archive "$candidate"
      cp "$candidate" "$STAGING_DIR/$output_name"
      chmod 0644 "$STAGING_DIR/$output_name"
      validate_archive "$STAGING_DIR/$output_name"
      return
    fi
  done
  die "static archive was not produced for $target"
}

render_manifest() {
  local archive_dir=$1 output_manifest=$2
  local cargo_version rustc_version zig_version os arch libc rust_target build_mode zig_target archive_name
  cargo_version=$("$CARGO" --version)
  rustc_version=$("$RUSTC" --version)
  zig_version=$("$CARGO_ZIGBUILD_ZIG_COMMAND" version)
  {
    printf '# sidereon-go static archive manifest\n'
    printf '# manifest_version=1\n'
    printf '# release_target=%s\n' "$RELEASE_VERSION"
    printf '# source_ref=%s\n' "$SIDEREON_C_REF"
    printf '# source_commit=%s\n' "$SOURCE_COMMIT"
    printf '# header_version=%s\n' "$HEADER_VERSION"
    printf '# source_header_sha256=%s\n' "$HEADER_SHA256"
    printf '# glibc_floor=%s\n' "$GLIBC_FLOOR"
    printf '# standard_library=source:std,panic_unwind\n'
    printf '# embed_bitcode=no\n'
    printf '# lto=off\n'
    printf '# codegen_units=1\n'
    printf '# cargo=%s\n' "$cargo_version"
    printf '# rustc=%s\n' "$rustc_version"
    printf '# cargo_zigbuild=%s\n' "$cargo_zigbuild_version"
    printf '# zig=%s\n' "$zig_version"
    printf '# columns=sha256 bytes archive rust_target libc source_ref source_commit\n'
    while IFS='|' read -r os arch libc rust_target build_mode zig_target archive_name; do
      local archive_hash archive_size
      archive_hash=$(sha256 "$archive_dir/$archive_name")
      archive_size=$(file_size "$archive_dir/$archive_name")
      printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
        "$archive_hash" "$archive_size" "$archive_name" "$rust_target" "$libc" "$SIDEREON_C_REF" "$SOURCE_COMMIT"
    done <<'TARGETS'
darwin|arm64|none|aarch64-apple-darwin|cargo||libsidereon_darwin_arm64.a
darwin|amd64|none|x86_64-apple-darwin|cargo||libsidereon_darwin_amd64.a
linux|amd64|glibc|x86_64-unknown-linux-gnu|zig||libsidereon_linux_amd64_glibc.a
linux|arm64|glibc|aarch64-unknown-linux-gnu|zig||libsidereon_linux_arm64_glibc.a
linux|amd64|musl|x86_64-unknown-linux-musl|zig|x86_64-unknown-linux-musl|libsidereon_linux_amd64_musl.a
linux|arm64|musl|aarch64-unknown-linux-musl|zig|aarch64-unknown-linux-musl|libsidereon_linux_arm64_musl.a
windows|amd64|gnu|x86_64-pc-windows-gnu|zig|x86_64-pc-windows-gnu|libsidereon_windows_amd64_gnu.a
TARGETS
  } > "$output_manifest"
}

build_all() {
  require_command awk
  require_command ar
  require_command cp
  require_command dd
  require_command grep
  require_command git
  require_command od
  require_command strings
  require_command tr
  require_hash_command
  [[ -x "$CARGO" ]] || die "usable Rust cargo not found at $CARGO"
  [[ -x "$RUSTC" ]] || die "usable Rust compiler not found at $RUSTC"
  [[ -x "$RUSTUP" ]] || die "rustup not found at $RUSTUP"
  [[ -x "$ZIG" ]] || die "Zig 0.15.2 not found at $ZIG"
  [[ "$CARGO_ZIGBUILD_ZIG_COMMAND" == "$ZIG" && -z "$CARGO_ZIGBUILD_ZIG_COMMAND_ARGS" ]] || die "cargo-zigbuild must use the pinned Zig command without arguments"
  [[ -x "$CARGO_ZIGBUILD_ZIG_COMMAND" ]] || die "cargo-zigbuild Zig command is not executable: $CARGO_ZIGBUILD_ZIG_COMMAND"
  local zig_version
  zig_version=$("$CARGO_ZIGBUILD_ZIG_COMMAND" version)
  [[ "$zig_version" == "$CARGO_ZIGBUILD_ZIG_VERSION" ]] || die "unexpected Zig version at $CARGO_ZIGBUILD_ZIG_COMMAND: $zig_version"
  local cargo_version rustc_version
  cargo_version=$("$CARGO" --version)
  rustc_version=$("$RUSTC" --version)
  [[ "$cargo_version" =~ ^cargo[[:space:]]1\.98\.1([[:space:]]|$) ]] || die "Rust Cargo 1.98.1 is required; found: $cargo_version"
  [[ "$rustc_version" =~ ^rustc[[:space:]]1\.98\.1([[:space:]]|$) ]] || die "Rust compiler 1.98.1 is required; found: $rustc_version"

  if [[ "$MODE" == "reproduce" ]]; then
    verify_only
    [[ "$(manifest_meta release_target)" == "$RELEASE_VERSION" ]] || die "release target differs from manifest"
  fi

  mkdir -p "$BUILD_ROOT" "$TARGET_DIR" "$LIB_DIR" "$GOPATH" "$GOMODCACHE" "$GOCACHE" "$ZIG_LOCAL_CACHE_DIR" "$ZIG_GLOBAL_CACHE_DIR" "$CARGO_ZIGBUILD_CACHE_DIR"
  SOURCE_TEMP_PARENT=""
  checkout_source
  trap 'if [[ -n "${SOURCE_TEMP_PARENT:-}" ]]; then rm -rf "$SOURCE_TEMP_PARENT"; fi' EXIT
  SOURCE_COMMIT=$(verify_source "$SOURCE_DIR")
  SOURCE_HEADER="$SOURCE_DIR/bindings/c/include/sidereon.h"
  [[ -f "$SOURCE_HEADER" ]] || die "pinned source header is missing: $SOURCE_HEADER"
  HEADER_VERSION=$(header_version "$SOURCE_HEADER")
  HEADER_SHA256=$(sha256 "$SOURCE_HEADER")
  if [[ "$MODE" == "reproduce" ]]; then
    [[ "$SOURCE_COMMIT" == "$(manifest_meta source_commit)" ]] || die "source commit differs from manifest"
    [[ "$HEADER_SHA256" == "$(manifest_meta source_header_sha256)" ]] || die "source header differs from manifest"
    [[ "$HEADER_VERSION" == "$(manifest_meta header_version)" ]] || die "source header version differs from manifest"
  fi

  VENDORED_HEADER="${SIDEREON_VENDORED_HEADER:-$ROOT_DIR/internal/native/include/sidereon.h}"
  if [[ -e "$VENDORED_HEADER" ]]; then
    [[ -f "$VENDORED_HEADER" && ! -L "$VENDORED_HEADER" ]] || die "vendored header is not a regular file: $VENDORED_HEADER"
    cmp -s "$SOURCE_HEADER" "$VENDORED_HEADER" || die "vendored header differs from pinned source header"
    note "vendored header matches pinned source exactly"
  else
    note "no Go vendored header is present; checked the pinned source header at $HEADER_VERSION"
  fi

  if [[ "$SIDEREON_C_REF" =~ ^v([0-9]+\.[0-9]+\.[0-9]+)$ ]]; then
    [[ "$HEADER_VERSION" == "${BASH_REMATCH[1]}" ]] || die "tag $SIDEREON_C_REF requires matching header macros; found $HEADER_VERSION"
    [[ "$RELEASE_VERSION" == "${BASH_REMATCH[1]}" ]] || die "tag $SIDEREON_C_REF requires matching release_target; found $RELEASE_VERSION"
    note "release tag $SIDEREON_C_REF has matching header version $HEADER_VERSION"
  else
    note "pre-release source ref $SIDEREON_C_REF reports header version $HEADER_VERSION; release target remains $RELEASE_VERSION"
  fi

  # Keep source and registry paths out of archives so two clean builds do not
  # record workstation-specific locations in Rust panic/debug strings.
  local remap_flags
  # rustc selects the last matching remap. Put broader paths first so a
  # Cargo home nested inside the Go checkout has the same canonical prefix
  # as a Cargo home outside it. Source paths take precedence over both.
  remap_flags="--remap-path-prefix=$ROOT_DIR=__sidereon_go__ --remap-path-prefix=$CARGO_HOME=__cargo_home__ --remap-path-prefix=$SOURCE_DIR=__sidereon_c__"
  # This builder owns global rustc flags. Ignore inherited flags that can
  # replace these remaps or select a host-specific linker. Explicit target
  # triples and release mode remain selected per archive below.
  unset RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
  export RUSTFLAGS="$remap_flags"

  if ! command -v cargo-zigbuild >/dev/null 2>&1; then
    note "installing cargo-zigbuild $CARGO_ZIGBUILD_VERSION into $CARGO_HOME"
    "$CARGO" install --locked --version "$CARGO_ZIGBUILD_VERSION" cargo-zigbuild
  fi
  require_command cargo-zigbuild
  local cargo_zigbuild_version
  cargo_zigbuild_version=$(cargo-zigbuild --version)
  [[ "$cargo_zigbuild_version" =~ ^cargo-zigbuild[[:space:]]+0\.23\.3([[:space:]]|$) ]] || die "cargo-zigbuild 0.23.3 is required; found: $cargo_zigbuild_version"

  local installed target
  for target in \
    aarch64-apple-darwin \
    x86_64-apple-darwin \
    x86_64-unknown-linux-gnu \
    aarch64-unknown-linux-gnu \
    x86_64-unknown-linux-musl \
    aarch64-unknown-linux-musl \
    x86_64-pc-windows-gnu; do
    if [[ "$MODE" == "reproduce" ]]; then
      local selected_target selected_libc
      IFS=$'\t' read -r selected_target selected_libc <<< "$(expected_archive_metadata "$REPRODUCE_ARCHIVE")"
      [[ "$target" == "$selected_target" ]] || continue
    fi
    installed=$($RUSTUP target list --installed | awk -v wanted="$target" '$1 == wanted { print; exit }')
    if [[ "$installed" != "$target" ]]; then
      note "installing Rust target $target"
      "$RUSTUP" target add "$target"
    fi
  done

  STAGING_DIR=$(mktemp -d "$BUILD_ROOT/staging.XXXXXX")
  trap 'if [[ -n "${SOURCE_TEMP_PARENT:-}" ]]; then rm -rf "$SOURCE_TEMP_PARENT"; fi; if [[ -n "${STAGING_DIR:-}" ]]; then rm -rf "$STAGING_DIR"; fi' EXIT

  # os|arch|libc|Rust target|build mode|cargo-zigbuild target|archive name
  local row os arch libc rust_target build_mode zig_target archive_name
  while IFS='|' read -r os arch libc rust_target build_mode zig_target archive_name; do
    if [[ "$MODE" == "reproduce" && "$archive_name" != "$REPRODUCE_ARCHIVE" ]]; then
      continue
    fi
    if [[ "$libc" == "glibc" ]]; then
      zig_target="$rust_target.$GLIBC_FLOOR"
    fi
    build_one "$os" "$arch" "$libc" "$rust_target" "$build_mode" "$zig_target" "$archive_name"
  done <<'TARGETS'
darwin|arm64|none|aarch64-apple-darwin|cargo||libsidereon_darwin_arm64.a
darwin|amd64|none|x86_64-apple-darwin|cargo||libsidereon_darwin_amd64.a
linux|amd64|glibc|x86_64-unknown-linux-gnu|zig||libsidereon_linux_amd64_glibc.a
linux|arm64|glibc|aarch64-unknown-linux-gnu|zig||libsidereon_linux_arm64_glibc.a
linux|amd64|musl|x86_64-unknown-linux-musl|zig|x86_64-unknown-linux-musl|libsidereon_linux_amd64_musl.a
linux|arm64|musl|aarch64-unknown-linux-musl|zig|aarch64-unknown-linux-musl|libsidereon_linux_arm64_musl.a
windows|amd64|gnu|x86_64-pc-windows-gnu|zig|x86_64-pc-windows-gnu|libsidereon_windows_amd64_gnu.a
TARGETS

  if [[ "$MODE" == "reproduce" ]]; then
    cmp -s "$STAGING_DIR/$REPRODUCE_ARCHIVE" "$LIB_DIR/$REPRODUCE_ARCHIVE" || die "reproduced archive differs: $REPRODUCE_ARCHIVE"
    render_manifest "$LIB_DIR" "$STAGING_DIR/manifest.sha256"
    cmp -s "$STAGING_DIR/manifest.sha256" "$LIB_DIR/manifest.sha256" || die "reproduced manifest differs"
    note "reproduced $REPRODUCE_ARCHIVE and manifest byte-for-byte ($(sha256 "$STAGING_DIR/$REPRODUCE_ARCHIVE"))"
    return
  fi

  render_manifest "$STAGING_DIR" "$STAGING_DIR/manifest.sha256"

  # Check the staging paths before the final copies. The manifest verifier is
  # parameterized by LIB_DIR, so temporarily point it at the staging set.
  local final_lib_dir=$LIB_DIR
  LIB_DIR=$STAGING_DIR
  verify_manifest_rows "$STAGING_DIR/manifest.sha256"
  LIB_DIR=$final_lib_dir
  local name
  while IFS= read -r name; do
    cp "$STAGING_DIR/$name" "$LIB_DIR/$name"
    chmod 0644 "$LIB_DIR/$name"
  done < <(expected_archive_names)
  cp "$STAGING_DIR/manifest.sha256" "$LIB_DIR/manifest.sha256"
  chmod 0644 "$LIB_DIR/manifest.sha256"
  verify_only
  note "wrote seven archives and manifest under $LIB_DIR"
}

if [[ "$MODE" == "reproduce" ]]; then
  expected_archive_metadata "$REPRODUCE_ARCHIVE" >/dev/null
fi

if [[ "$MODE" == "verify" ]]; then
  require_command awk
  require_command ar
  require_command dd
  require_command grep
  require_command od
  require_command strings
  require_command tr
  require_hash_command
  verify_only
else
  build_all
fi
