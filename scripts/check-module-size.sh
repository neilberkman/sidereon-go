#!/usr/bin/env bash
# Check the Go proxy limit on both the zip and its contents for each module.
set -euo pipefail
exec python3 "$(dirname "${BASH_SOURCE[0]}")/module_proxy.py" "$@"
