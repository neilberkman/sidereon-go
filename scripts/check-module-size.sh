#!/usr/bin/env bash
# Compare the module's files with the limit of the Go command and the module
# proxy. Both refuse a module whose zip file, or whose extracted content, is
# larger than 500 MiB (MaxZipFile in golang.org/x/mod/zip).
set -euo pipefail
export LC_ALL=C

LIMIT=${1:-524288000}
[[ "$LIMIT" =~ ^[0-9]+$ ]] || { printf 'usage: %s [limit in bytes]\n' "$0" >&2; exit 2; }
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
cd "$ROOT"

for archive in $(awk -F '\t' '!/^#/ { print $3 }' internal/native/lib/manifest.sha256); do
	[[ -f "internal/native/lib/$archive" ]] || { printf 'module size: %s is missing\n' "$archive" >&2; exit 1; }
done

# The extracted content is at least as large as the zip file's compressed
# entries, so its size is the one to compare.
size=$(git ls-files --cached --others --exclude-standard -z \
	| while IFS= read -r -d '' path; do [[ ! -f "$path" ]] || printf '%s\0' "$path"; done \
	| xargs -0 wc -c | awk '$2 != "total" { sum += $1 } END { printf "%.0f", sum }')
if ((size > LIMIT)); then
	printf 'module size: %s bytes is over the limit of %s bytes\n' "$size" "$LIMIT" >&2
	exit 1
fi
printf 'module size: %s bytes, %s below the limit of %s bytes\n' \
	"$size" "$((LIMIT - size))" "$LIMIT"
