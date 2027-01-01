#!/usr/bin/env bash
# Test the packed, tracked module from an outside consumer module.
#
# Integration seam: the tracked consumer program assumes these root exports:
#   sidereon.LoadSP3([]byte) and sidereon.SolveSPP(*sidereon.SP3, sidereon.SPPConfig)
# Update only the consumer program if the implementation chooses different
# names. Keep the input as bytes and retain a real numerical solve.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"
export GOWORK=off

if [ ! -f go.mod ]; then
	echo "test-packed-module: go.mod is not present; the Go implementation change is required" >&2
	exit 1
fi

TEMP_PARENT=${TMPDIR:-/tmp}
TEMP_ROOT=$(mktemp -d "$TEMP_PARENT/sidereon-go-packed.XXXXXX")
trap 'rm -rf "$TEMP_ROOT"' EXIT HUP INT TERM

VERSION=v$(sed -n 's/^#define SIDEREON_VERSION_STRING "\(.*\)"$/\1/p' internal/native/sidereon.h)
PACKED=$TEMP_ROOT/module
CONSUMER=$TEMP_ROOT/consumer
mkdir -p "$PACKED" "$CONSUMER"

PACKED_GOFLAGS=${GOFLAGS:-}
if [ "$(go env GOOS)" = linux ]; then
	PACKED_GOFLAGS="${PACKED_GOFLAGS:+$PACKED_GOFLAGS }-tags=sidereon_linux_glibc"
fi

git ls-files --cached --others --exclude-standard -z | while IFS= read -r -d '' path; do
	[ -f "$path" ] && printf '%s\0' "$path"
done | tar --null -T - -cf - | tar -xf - -C "$PACKED"

go -C "$CONSUMER" mod init example.com/sidereon-consumer
go -C "$CONSUMER" mod edit -replace sidereon.dev/go/v4="$PACKED"
for platform in "$PACKED"/native/*; do
	go -C "$CONSUMER" mod edit -replace "sidereon.dev/go/native/${platform##*/}/v4=$platform"
done
GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=1 GOFLAGS="$PACKED_GOFLAGS" \
	go -C "$CONSUMER" get "sidereon.dev/go/v4@$VERSION"

cp "$PACKED/scripts/testdata/packed-consumer/main.go" "$CONSUMER/main.go"
cp "$PACKED/testdata/trimmed.sp3" "$CONSUMER/trimmed.sp3"

GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=1 GOFLAGS="$PACKED_GOFLAGS" \
	go -C "$CONSUMER" run .

REGRESSION=$CONSUMER/regression
mkdir -p "$REGRESSION/testdata"
cp "$PACKED/.github/public-module-consumer/public_consumer_test.go" "$REGRESSION/public_consumer_test.go"
cp "$PACKED/testdata/trimmed.sp3" "$REGRESSION/testdata/trimmed.sp3"
cp -R "$PACKED/testdata/sp3_accuracy_306" "$REGRESSION/testdata/"

GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=1 GOFLAGS="$PACKED_GOFLAGS" \
	SIDEREON_EXPECTED_VERSION="$VERSION" \
	go -C "$REGRESSION" test -v .
