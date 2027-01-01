#!/usr/bin/env python3
"""Run the packed consumer from vendor, with no module cache or network fallback."""

import filecmp
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile


ROOT = Path(__file__).resolve().parents[1]
MODULE = "sidereon.dev/go/v4"
LIB = Path("internal/native/lib")


def make_proxy(proxy, version):
    """Serve the tracked files as a module zip for the Go command to validate."""
    directory = proxy / MODULE / "@v"
    directory.mkdir(parents=True)
    info = {"Version": version, "Time": "2000-01-01T00:00:00Z"}
    (directory / f"{version}.info").write_text(json.dumps(info))
    shutil.copyfile(ROOT / "go.mod", directory / f"{version}.mod")
    files = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT).decode().split("\0")
    with zipfile.ZipFile(directory / f"{version}.zip", "w", zipfile.ZIP_DEFLATED, compresslevel=1) as module:
        for name in filter(None, files):
            module.write(ROOT / name, f"{MODULE}@{version}/{name}")


def check_files(vendored, manifest):
    paths = [Path("internal/native/sidereon.h"), Path("LICENSE"), Path("THIRD-PARTY-NOTICES.md")]
    for directory in ("LICENSES", "third_party_source"):
        paths.extend(p.relative_to(ROOT) for p in (ROOT / directory).rglob("*") if p.is_file())
    archives = [LIB / line.split("\t")[2] for line in manifest if line and not line.startswith("#")]
    if len(set(archives)) != 7:
        raise ValueError("expected seven distinct archives in the manifest")
    for path in paths + archives:
        if not filecmp.cmp(ROOT / path, vendored / path, shallow=False):
            raise ValueError(f"vendored file differs from the module: {path}")


def test_vendor(work):
    manifest = (ROOT / LIB / "manifest.sha256").read_text().splitlines()
    version = "v" + next(line.split("=")[1] for line in manifest if line.startswith("# release_target="))
    proxy = work / "proxy"
    make_proxy(proxy, version)
    consumer = work / "consumer"
    consumer.mkdir()
    shutil.copyfile(ROOT / "scripts/testdata/packed-consumer/main.go", consumer / "main.go")
    shutil.copyfile(ROOT / "testdata/trimmed.sp3", consumer / "trimmed.sp3")

    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", CGO_ENABLED="1", GOFLAGS="-modcacherw",
               GOMODCACHE=str(work / "cache"), GOPROXY=proxy.as_uri(), GONOPROXY="none", GOSUMDB="off")

    def go(*args):
        subprocess.run(["go", *args], cwd=consumer, env=env, check=True)

    go("mod", "init", "example.com/consumer")
    go("mod", "edit", f"-require={MODULE}@{version}")
    go("mod", "download", MODULE)
    go("mod", "vendor")
    check_files(consumer / "vendor" / MODULE, manifest)

    env.update(GOFLAGS="-mod=vendor", GOPROXY="off", GOMODCACHE=str(work / "empty"))
    go("build", "-tags=sidereon_linux_glibc", "-o", "solve", ".")
    subprocess.run(["./solve"], cwd=consumer, env=env, check=True)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        test_vendor(Path(tmp).resolve())
