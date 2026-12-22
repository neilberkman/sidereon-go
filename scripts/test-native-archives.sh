#!/usr/bin/env bash
set -Eeuo pipefail
SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
"$SCRIPT_DIR/build-native-archives.sh" --verify
exec "$SCRIPT_DIR/check-module-size.sh"
