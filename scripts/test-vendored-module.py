#!/usr/bin/env python3
"""Run the packed consumer from vendor, with no module cache or network fallback."""

import filecmp
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

from module_proxy import make_proxy
from native_modules import MAIN, PLATFORMS, ROOT, distribution_files, module


def check_files(vendor):
    for path in [Path("internal/native/sidereon.h"), *distribution_files(ROOT)]:
        if not filecmp.cmp(ROOT / path, vendor / MAIN / path, shallow=False):
            raise ValueError(f"vendored file differs from the module: {path}")
    for platform in PLATFORMS:
        source = ROOT / "native" / platform
        for path in source.rglob("*"):
            if path.is_file() and path.name != "go.mod":
                copy = vendor / module(platform) / path.relative_to(source)
                if not filecmp.cmp(path, copy, shallow=False):
                    raise ValueError(f"vendored file differs from the module: {path}")


def test_vendor(work):
    proxy = work / "proxy"
    version = make_proxy(proxy)
    consumer = work / "consumer"
    consumer.mkdir()
    shutil.copyfile(ROOT / "scripts/testdata/packed-consumer/main.go", consumer / "main.go")
    shutil.copyfile(ROOT / "testdata/trimmed.sp3", consumer / "trimmed.sp3")
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", CGO_ENABLED="1", GOFLAGS="",
               GOMODCACHE=str(work / "cache"), GOPROXY=proxy.as_uri(), GOPRIVATE="", GONOPROXY="", GOSUMDB="off")

    def go(*args):
        subprocess.run(["go", *args], cwd=consumer, env=env, check=True)

    try:
        go("mod", "init", "example.com/consumer")
        go("mod", "edit", f"-require={MAIN}@{version}")
        go("mod", "tidy")
        go("mod", "verify")
        # The consumer starts with no checksums. Go hashes the proxy zips independently.
        native = [line for line in (consumer / "go.sum").read_text().splitlines()
                  if line.startswith("sidereon.dev/go/native/")]
        if native != (ROOT / "go.sum").read_text().splitlines():
            raise ValueError("proxy checksums differ from go.sum")
        go("mod", "vendor")
        check_files(consumer / "vendor")
    finally:
        go("clean", "-modcache")

    env.update(GOFLAGS="-mod=vendor", GOPROXY="off", GOMODCACHE=str(work / "empty"))
    go("build", "-tags=sidereon_linux_glibc", "-o", "solve", ".")
    subprocess.run(["./solve"], cwd=consumer, env=env, check=True)

    # Inconsistent vendored Go files must fail during compilation.
    os_name, arch = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], cwd=consumer, env=env, text=True).split()
    platform = f"{os_name}-{arch}" + {"linux": "-glibc", "windows": "-gnu"}.get(os_name, "")
    doc = consumer / "vendor" / module(platform) / "doc.go"
    other = version[1:] + "-other"
    doc.write_text(doc.read_text().replace(f'const Version = "{version[1:]}"', f'const Version = "{other}"'))
    result = subprocess.run(["go", "build", "-tags=sidereon_linux_glibc", "-o", "mismatch", "."],
                            cwd=consumer, env=env, text=True, capture_output=True)
    if result.returncode == 0 or "duplicate key false" not in result.stderr:
        raise ValueError(f"expected a native version error at build time, got {result.stderr}")

    # Now the Go files and header agree, but the linked archive is stale.
    header = consumer / "vendor" / MAIN / "internal/native/sidereon.h"
    header.write_text(header.read_text().replace(f'"{version[1:]}"', f'"{other}"'))
    go("build", "-tags=sidereon_linux_glibc", "-o", "mismatch", ".")
    result = subprocess.run(["./mismatch"], cwd=consumer, env=env, text=True, capture_output=True)
    expected = [module(platform), f"linked archive {version}", f"go get {MAIN}@v{other}", "go mod vendor"]
    if result.returncode == 0 or not all(text in result.stderr for text in expected):
        raise ValueError(f"expected a linked archive error at startup, got {result.stderr}")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        test_vendor(Path(tmp).resolve())
