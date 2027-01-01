#!/usr/bin/env python3
"""Prepare and verify the native Go modules without a proxy or a module cache."""

import argparse
import base64
import hashlib
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
MAIN = "sidereon.dev/go/v4"
PLATFORMS = (
    "darwin-amd64", "darwin-arm64", "linux-amd64-glibc", "linux-amd64-musl",
    "linux-arm64-glibc", "linux-arm64-musl", "windows-amd64-gnu",
)


def module(platform):
    return f"sidereon.dev/go/native/{platform}/v4"


def distribution_files(root):
    """Every module ships these files, with the same paths and contents."""
    yield Path("LICENSE")
    yield Path("THIRD-PARTY-NOTICES.md")
    for directory in ("LICENSES", "third_party_source"):
        paths = sorted(p for p in (root / directory).rglob("*") if p.is_file())
        if not paths:
            raise ValueError(f"missing distribution files in {directory}")
        for path in paths:
            yield path.relative_to(root)


def check_native_paths(root):
    # Go omits symbolic links from module zips. Check before reading or
    # writing any metadata, including in a preview without archives.
    native = root / "native"
    if native.is_symlink():
        raise ValueError(f"symbolic link: {native}")
    for path in native.rglob("*"):
        if path.is_symlink():
            raise ValueError(f"symbolic link: {path}")


def metadata(root, version):
    """Files that can be prepared before the new archives exist."""
    requirements = "".join(f"\t{module(p)} v{version}\n" for p in PLATFORMS)
    mod = (root / "go.mod").read_text()
    mod, count = re.subn(r"^require \(\n(?:\tsidereon\.dev/go/native/[^\n]+\n)+\)$",
                         f"require (\n{requirements})", mod, flags=re.M)
    if (count != 1 or len(re.findall(r"^\s*require\b", mod, re.M)) != 1
            or re.search(r"^\s*(?:replace|exclude)\b", mod, re.M)):
        raise ValueError("expected one native requirement block and no replacements or exclusions")
    check_native_paths(root)
    yield Path("go.mod"), mod.encode()
    go, = re.findall(r"^go [0-9.]+$", mod, re.M)
    copies = {path: (root / path).read_bytes() for path in distribution_files(root)}
    for platform in PLATFORMS:
        directory = Path("native", platform)
        # This requirement keeps the eight versions together under minimal
        # version selection. There is no corresponding package import.
        native = f"module {module(platform)}\n\n{go}\n\nrequire {MAIN} v{version}\n"
        yield directory / "go.mod", native.encode()
        for path, content in copies.items():
            yield directory / path, content
        doc = directory / "doc.go"
        source, count = re.subn(r'^const Version = ".*"$', f'const Version = "{version}"',
                                (root / doc).read_text(), flags=re.M)
        if count != 1:
            raise ValueError(f"missing or duplicate Version in {doc}")
        yield doc, source.encode()


def write_metadata(root, version):
    # Validate every input before replacing the first file.
    for path, content in list(metadata(root, version)):
        file = root / path
        if not file.exists() or file.read_bytes() != content:
            file.parent.mkdir(parents=True, exist_ok=True)
            file.write_bytes(content)


def archive_name(platform):
    return "libsidereon_" + platform.replace("-", "_") + ".a"


def archives(root):
    """Require the same seven paths in the manifest and the platform modules."""
    manifest = (root / "internal/native/lib/manifest.sha256").read_text()
    rows = [line.split("\t") for line in manifest.splitlines() if line and not line.startswith("#")]
    expected = {f"{p}/{archive_name(p)}" for p in PLATFORMS}
    if len(rows) != len(expected) or any(len(row) != 7 for row in rows) or {row[2] for row in rows} != expected:
        raise ValueError("expected the seven platform archives in the manifest")
    return {row[2]: row[0] for row in rows}


def h1(files):
    """Go dirhash.Hash1 hashes sorted lines of 'hex digest  file name\n'."""
    digest = hashlib.sha256()
    for name, checksum in sorted(files):
        digest.update(f"{checksum}  {name}\n".encode())
    return "h1:" + base64.b64encode(digest.digest()).decode()


def sums(root, version):
    hashes = archives(root)
    common = {p.as_posix() for p in distribution_files(root)}
    lines = []
    for platform in PLATFORMS:
        name = module(platform)
        directory = root / "native" / platform
        archive = archive_name(platform)
        expected = common | {"go.mod", "doc.go", "link.go", archive}
        files = {p.relative_to(directory).as_posix(): p for p in directory.rglob("*") if not p.is_dir()}
        if files.keys() != expected or any(not f.is_file() for f in files.values()):
            raise ValueError(f"unexpected or missing files in {directory}")
        digests = {path: hashlib.sha256(file.read_bytes()).hexdigest() for path, file in files.items()}
        if digests[archive] != hashes[f"{platform}/{archive}"]:
            raise ValueError(f"{archive} differs from the manifest")
        full = h1((f"{name}@v{version}/{file}", digest) for file, digest in digests.items())
        mod = h1([("go.mod", digests["go.mod"])])
        lines.extend([f"{name} v{version} {full}\n", f"{name} v{version}/go.mod {mod}\n"])
    return "".join(lines)


def check(root, version, *, preview=False, write=False):
    go, = re.findall(r"^go [0-9.]+$", (root / "go.mod").read_text(), re.M)
    dirs = "".join(f"\t./native/{p}\n" for p in PLATFORMS)
    if (root / "go.work").read_text() != f"{go}\n\nuse (\n\t.\n{dirs})\n":
        raise ValueError("expected the main module and seven platform modules in go.work")
    for path, content in metadata(root, version):
        if not (root / path).is_file() or (root / path).read_bytes() != content:
            raise ValueError(f"{path} disagrees with v{version} or the distribution notices")
    if preview:
        return
    expected = sums(root, version)
    path = root / "go.sum"
    if write:
        path.write_text(expected)
    elif path.read_text() != expected:
        raise ValueError("go.sum differs from the native modules, run scripts/native_modules.py --write")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--write", action="store_true", help="update module metadata and go.sum from the installed archives")
    mode.add_argument("--preview", action="store_true", help="check metadata before building the archives")
    options = parser.parse_args()
    try:
        manifest = (ROOT / "internal/native/lib/manifest.sha256").read_text()
        target, = re.findall(r"^# release_target=(\d+\.\d+\.\d+)$", manifest, re.M)
        if options.write:
            header = (ROOT / "internal/native/sidereon.h").read_text()
            if f'#define SIDEREON_VERSION_STRING "{target}"' not in header.splitlines():
                raise ValueError("install the matching archives and manifest before updating the modules")
            write_metadata(ROOT, target)
        check(ROOT, target, preview=options.preview, write=options.write)
    except (OSError, ValueError) as error:
        parser.error(str(error))
