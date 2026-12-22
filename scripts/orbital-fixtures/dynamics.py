"""Write orbital dynamics or model references with the pinned math library."""

import argparse
import gzip
import json
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from fixture_math import run_fixture


# Each section of the fixture binary and the directory of its reference file
# under testdata/orbital. Without a section the binary writes the dynamics.
SECTIONS = {
    "reference-models": "4.5",
    "precise-positioning": "4.5",
    "body-frames": "4.7",
    "modern-nav": "4.7",
    "dgnss": "4.7",
    "emission-media": "4.7",
    "request-options": "4.7",
    "orbit-models": "4.7",
    "nequick-arithmetic": "4.7",
    "spk-segments": "4.7",
}


def reference_file(section):
    """The file of a section, or of the dynamics for None, under testdata/orbital."""
    if section is None:
        return "4.5/dynamics.json"
    return f"{SECTIONS[section]}/{section.replace('-', '_')}.json"


def build():
    manifest = Path(__file__).with_name("Cargo.toml")
    build = subprocess.check_output([
        "cargo", "build", "--offline", "--locked", "--manifest-path", manifest,
        "--bin", "sidereon-orbital-fixtures", "--message-format=json-render-diagnostics",
    ])
    artifacts = [json.loads(line) for line in build.splitlines()]
    binary, = [a["executable"] for a in artifacts
               if a["reason"] == "compiler-artifact" and a.get("executable")]
    return binary


def reference(binary, section):
    if section is None:
        return run_fixture(binary)
    if section != "spk-segments":
        return run_fixture(binary, f"--{section}")
    spk = Path(__file__).resolve().parents[2] / "testdata" / "spk"
    with tempfile.TemporaryDirectory() as directory:
        for name in ("segment_types.bsp", "segment_types_big.bsp"):
            with gzip.open(spk / f"{name}.gz", "rb") as source:
                (Path(directory) / name).write_bytes(source.read())
        return run_fixture(binary, "--spk-segments", directory)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    selection = parser.add_mutually_exclusive_group()
    for name in SECTIONS:
        selection.add_argument(f"--{name}", dest="section", action="store_const", const=name)
    selection.add_argument("--write-all", metavar="DIRECTORY", type=Path,
                           help="write the dynamics and every section to their files under testdata/orbital")
    options = parser.parse_args()
    binary = build()
    if options.write_all:
        sections = (None, *SECTIONS)
        with ThreadPoolExecutor(4) as pool:
            for section, output in zip(sections, pool.map(lambda section: reference(binary, section), sections)):
                (options.write_all / reference_file(section)).write_bytes(output)
        return
    sys.stdout.buffer.write(reference(binary, options.section))


if __name__ == "__main__":
    main()
