"""Write orbital dynamics or model references with the pinned math library."""

import argparse
import json
import subprocess
import sys
from pathlib import Path

from fixture_math import run_fixture


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--reference-models", action="store_true")
    selection.add_argument("--precise-positioning", action="store_true")
    options = parser.parse_args()
    manifest = Path(__file__).with_name("Cargo.toml")
    build = subprocess.check_output([
        "cargo", "build", "--offline", "--locked", "--manifest-path", manifest,
        "--bin", "sidereon-orbital-fixtures", "--message-format=json-render-diagnostics",
    ])
    artifacts = [json.loads(line) for line in build.splitlines()]
    binary, = [a["executable"] for a in artifacts
               if a["reason"] == "compiler-artifact" and a.get("executable")]
    args = [flag for flag, chosen in (("--reference-models", options.reference_models),
                                      ("--precise-positioning", options.precise_positioning)) if chosen]
    sys.stdout.buffer.write(run_fixture(binary, *args))


if __name__ == "__main__":
    main()
