"""Write product references using the native workspace specified by its manifest."""

import argparse
import json
import subprocess
import sys
import tarfile
import tempfile
import tomllib
from pathlib import Path

from fixture_math import run_fixture


REGISTRY = "registry+https://github.com/rust-lang/crates.io-index"


def verify_sources(packages, core_pin):
    if isinstance(core_pin, str):
        core_version = core_pin.removeprefix("=")
        if core_version == core_pin:
            raise ValueError("sidereon-core requires an exact registry version")
        # The engine's own manifest names the solver release it was built with.
        core = next(p for p in packages if p["name"] == "sidereon-core")
        solver, = [d["req"].lstrip("^=") for d in core["dependencies"] if d["name"] == "trust-region-least-squares"]
        releases = {"sidereon": core_version, "sidereon-core": core_version,
                    "trust-region-least-squares": solver}
        for name, version in releases.items():
            resolved = [(p["version"], p["source"]) for p in packages if p["name"] == name]
            if resolved != [(version, REGISTRY)]:
                raise ValueError(f"{name} must resolve to crates.io {version}, got {resolved}")
        return core_version
    if isinstance(core_pin, dict) and {"git", "rev"}.issubset(core_pin):
        git_url = core_pin["git"]
        rev = core_pin["rev"]
        expected_source = f"git+{git_url}?rev={rev}#{rev}"
        core_matches = [p for p in packages if p["name"] == "sidereon-core"]
        if len(core_matches) != 1 or core_matches[0]["source"] != expected_source:
            raise ValueError(f"sidereon-core must resolve to {expected_source}, got {core_matches}")
        core_version = core_matches[0]["version"]
        for name in ("sidereon", "sidereon-core", "trust-region-least-squares"):
            resolved = [p["source"] for p in packages if p["name"] == name]
            if resolved != [expected_source]:
                raise ValueError(f"{name} must resolve to {expected_source}, got {resolved}")
        return core_version
    raise ValueError("sidereon-core requires an exact registry version or pinned git revision")


def archive_native_source(manifest, revision, destination):
    manifest = Path(manifest).resolve()
    git = ["git", "-C", manifest.parent]
    workspace = Path(subprocess.check_output(
        [*git, "rev-parse", "--show-toplevel"], text=True,
    ).strip())
    if manifest != workspace / "Cargo.toml":
        raise ValueError("expected the sidereon-c workspace manifest")
    actual = subprocess.check_output([*git, "rev-parse", "HEAD"], text=True).strip()
    if actual != revision:
        raise ValueError(f"sidereon-c must be at {revision}, got {actual}")
    with tempfile.TemporaryFile() as archive:
        subprocess.run([*git, "archive", "--format=tar", revision], stdout=archive, check=True)
        archive.seek(0)
        with tarfile.open(fileobj=archive) as source:
            source.extractall(destination, filter="data")


def build_archive(manifest, pin):
    flags = ["--offline", "--locked", "--manifest-path", manifest]
    metadata = json.loads(subprocess.check_output(
        ["cargo", "metadata", "--format-version=1", *flags]
    ))
    packages = metadata["packages"]
    core_version = verify_sources(packages, pin)
    native, = [p for p in packages if p["name"] == "sidereon-c" and p["source"] is None
               and Path(p["manifest_path"]) == manifest.parent / "bindings/c/Cargo.toml"]
    if native["version"] != core_version:
        raise ValueError(f"sidereon-c must be {core_version}, got {native['version']}")
    build = subprocess.check_output([
        "cargo", "build", *flags, "--release", "-p", "sidereon-c",
        "--message-format=json-render-diagnostics",
    ])
    artifacts = [json.loads(line) for line in build.splitlines()]
    built = {a["package_id"] for a in artifacts if a["reason"] == "compiler-artifact"}
    for package in packages:
        if package["name"] in ("sidereon", "sidereon-core", "trust-region-least-squares") and package["id"] not in built:
            raise ValueError(f"missing build artifact for {package['name']}")
    archive, = [
        path for item in artifacts
        if item["reason"] == "compiler-artifact" and item["package_id"] == native["id"]
        for path in item["filenames"] if path.endswith("/libsidereon.a")
    ]
    return archive, core_version


def generate(manifest, tec_reference=None):
    fixtures = Path(__file__).resolve().parent
    with (fixtures / "Cargo.toml").open("rb") as file:
        pin = tomllib.load(file)["dependencies"]["sidereon-core"]
    c_revision = (fixtures / "C_REVISION").read_text().strip()
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory).resolve()
        workspace = root / "source"
        archive_native_source(manifest, c_revision, workspace)
        archive, core_version = build_archive(workspace / "Cargo.toml", pin)
        binary = root / "products"
        subprocess.run([
            "cc", "-std=c11", "-Wall", "-Wextra", "-Werror", "-ffp-contract=off",
            f"-I{workspace / 'bindings/c/include'}", f'-DSIDEREON_CORE_VERSION="{core_version}"',
            f'-DSIDEREON_C_REVISION="{c_revision}"',
            fixtures / "products.c", archive, "-lm", "-ldl", "-lpthread", "-o", binary,
        ], check=True)
        sys.stdout.buffer.write(run_fixture(binary))
        if tec_reference:
            binary = root / "tec"
            subprocess.run([
                "cc", "-std=c11", "-O0", "-ffp-contract=off", f"-I{workspace / 'bindings/c/include'}",
                fixtures.parent / "generate-tec-reference.c", archive, "-lm", "-ldl", "-lpthread", "-o", binary,
            ], check=True)
            Path(tec_reference).write_bytes(subprocess.check_output([binary]))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("manifest", help="Cargo.toml of a sidereon-c checkout at C_REVISION")
    parser.add_argument("--tec-reference", help="also write the TEC reference values to this file")
    options = parser.parse_args()
    generate(options.manifest, options.tec_reference)
