"""Write product references using the native workspace specified by its manifest."""

import json
import subprocess
import sys
import tarfile
import tempfile
import tomllib
from pathlib import Path

from fixture_math import run_fixture


def verify_sources(packages, dependency):
    rev = dependency["rev"]
    expected = f"git+{dependency['git']}?rev={rev}#{rev}"
    for name in ("sidereon", "sidereon-core"):
        sources = [p["source"] for p in packages if p["name"] == name]
        if sources != [expected]:
            raise ValueError(f"{name} must resolve to {expected}, got {sources}")
    return rev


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
    revision = verify_sources(packages, pin)
    native, = [p["id"] for p in packages if p["name"] == "sidereon-c"
               and p["source"] is None
               and Path(p["manifest_path"]) == manifest.parent / "bindings/c/Cargo.toml"]
    build = subprocess.check_output([
        "cargo", "build", *flags, "--release", "-p", "sidereon-c",
        "--message-format=json-render-diagnostics",
    ])
    artifacts = [json.loads(line) for line in build.splitlines()]
    built = {a["package_id"] for a in artifacts if a["reason"] == "compiler-artifact"}
    for package in packages:
        if package["name"] in ("sidereon", "sidereon-core") and package["id"] not in built:
            raise ValueError(f"missing build artifact for {package['name']}")
    archive, = [
        path for item in artifacts
        if item["reason"] == "compiler-artifact" and item["package_id"] == native
        for path in item["filenames"] if path.endswith("/libsidereon.a")
    ]
    return archive, revision


def generate(manifest):
    fixtures = Path(__file__).resolve().parent
    with (fixtures / "Cargo.toml").open("rb") as file:
        pin = tomllib.load(file)["dependencies"]["sidereon-core"]
    c_revision = (fixtures / "C_REVISION").read_text().strip()
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory).resolve()
        workspace = root / "source"
        archive_native_source(manifest, c_revision, workspace)
        archive, revision = build_archive(workspace / "Cargo.toml", pin)
        binary = root / "products"
        subprocess.run([
            "cc", "-std=c11", "-Wall", "-Wextra", "-Werror", "-ffp-contract=off",
            "-Iinternal/native/include", f'-DSIDEREON_CORE_REVISION="{revision}"',
            f'-DSIDEREON_C_REVISION="{c_revision}"',
            fixtures / "products.c", archive, "-lm", "-ldl", "-lpthread", "-o", binary,
        ], check=True)
        sys.stdout.buffer.write(run_fixture(binary))


if __name__ == "__main__":
    generate(sys.argv[1])
