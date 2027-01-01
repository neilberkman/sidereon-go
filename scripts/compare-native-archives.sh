#!/usr/bin/env bash
set -Eeuo pipefail

# Compare the seven archives and manifest.sha256 that
# "build-native-archives.sh --stage-dir DIR" wrote to DIR with the checked-in
# ones, byte for byte. Every difference is reported before the script fails.

[[ $# -eq 1 && -d "$1" ]] || { echo "usage: $0 STAGE_DIR" >&2; exit 2; }
STAGE_DIR=$(cd -- "$1" && pwd -P)
ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
LIB_DIR="$ROOT_DIR/internal/native/lib"
. "$ROOT_DIR/scripts/native-archive-profile.sh"
FILES=(
  darwin-arm64/libsidereon_darwin_arm64.a
  darwin-amd64/libsidereon_darwin_amd64.a
  linux-amd64-glibc/libsidereon_linux_amd64_glibc.a
  linux-arm64-glibc/libsidereon_linux_arm64_glibc.a
  linux-amd64-musl/libsidereon_linux_amd64_musl.a
  linux-arm64-musl/libsidereon_linux_arm64_musl.a
  windows-amd64-gnu/libsidereon_windows_amd64_gnu.a
  manifest.sha256
)

failed=0
for name in "${FILES[@]}"; do
  if [[ ! -f "$LIB_DIR/$name" ]]; then
    echo "compare-native-archives: $name is not checked in" >&2
    failed=1
  elif [[ ! -f "$STAGE_DIR/$name" ]]; then
    echo "compare-native-archives: $name was not rebuilt" >&2
    failed=1
  elif ! cmp "$STAGE_DIR/$name" "$LIB_DIR/$name" >&2; then
    failed=1
  else
    echo "compare-native-archives: $name is identical"
  fi
done

# An archive outside the list would not be compared.
for dir in "$STAGE_DIR" "$LIB_DIR"; do
  if [[ -f "$dir/manifest.sha256" ]]; then
    verify_archive_profile "$dir/manifest.sha256" || failed=1
  fi
  while IFS= read -r -d '' path; do
    [[ " ${FILES[*]} " == *" ${path#"$dir"/} "* ]] || {
      echo "compare-native-archives: unexpected file $path" >&2
      failed=1
    }
  done < <(find "$dir" -name '*.a' -print0)
done

[[ "$failed" -eq 0 ]] || { echo "compare-native-archives: the rebuilt archives differ from the checked-in ones" >&2; exit 1; }
echo "compare-native-archives: seven archives and the manifest are identical"
