"""Write orbital dynamics or model references with the pinned math library."""

import argparse
import gzip
import json
import subprocess
import sys
import tempfile
from pathlib import Path

from fixture_math import run_fixture


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument("--reference-models", action="store_true")
    selection.add_argument("--precise-positioning", action="store_true")
    selection.add_argument("--body-frames", action="store_true")
    selection.add_argument("--modern-nav", action="store_true")
    selection.add_argument("--dgnss", action="store_true")
    selection.add_argument("--emission-media", action="store_true")
    selection.add_argument("--request-options", action="store_true")
    selection.add_argument("--orbit-models", action="store_true")
    selection.add_argument("--nequick-arithmetic", action="store_true")
    selection.add_argument("--spk-segments", action="store_true")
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
                                      ("--precise-positioning", options.precise_positioning),
                                      ("--body-frames", options.body_frames),
                                      ("--modern-nav", options.modern_nav),
                                      ("--dgnss", options.dgnss),
                                      ("--emission-media", options.emission_media),
                                      ("--request-options", options.request_options),
                                      ("--orbit-models", options.orbit_models),
                                      ("--nequick-arithmetic", options.nequick_arithmetic)) if chosen]
    if options.spk_segments:
        spk = Path(__file__).resolve().parents[2] / "testdata" / "spk"
        with tempfile.TemporaryDirectory() as directory:
            for name in ("segment_types.bsp", "segment_types_big.bsp"):
                with gzip.open(spk / f"{name}.gz", "rb") as source:
                    (Path(directory) / name).write_bytes(source.read())
            sys.stdout.buffer.write(run_fixture(binary, "--spk-segments", directory))
        return
    sys.stdout.buffer.write(run_fixture(binary, *args))


if __name__ == "__main__":
    main()
