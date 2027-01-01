"""Pack one zip per Go module for size checks and offline consumer tests."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile

from native_modules import MAIN, PLATFORMS, ROOT, archives, check_native_paths, distribution_files, module


def make_proxy(proxy, *, limit=524288000, include_new=False):
    check_native_paths(ROOT)
    manifest = (ROOT / "internal/native/lib/manifest.sha256").read_text().splitlines()
    version = "v" + next(line.split("=")[1] for line in manifest if line.startswith("# release_target="))
    expected = {Path("native", path) for path in archives(ROOT)}
    directories = {Path("native", p): module(p) for p in PLATFORMS}
    directories[Path(".")] = MAIN
    files = {directory: [] for directory in directories}
    command = ["git", "ls-files", "-z", "--cached"]
    if include_new:
        command.extend(["--others", "--exclude-standard"])
    for name in subprocess.check_output(command, cwd=ROOT).decode().split("\0"):
        if not name or not (ROOT / name).is_file():
            continue
        path = Path(name)
        directory = next(d for d in path.parents if d in directories)
        if path.suffix == ".a":
            if path not in expected:
                raise ValueError(f"unexpected archive: {path}")
            expected.remove(path)
        files[directory].append(path.relative_to(directory))
    if expected:
        raise ValueError(f"missing archive: {min(expected)}")

    distribution = {p.as_posix(): (ROOT / p).read_bytes() for p in distribution_files(ROOT)}
    for directory, name in directories.items():
        source = ROOT / directory
        dest = proxy / name / "@v"
        dest.mkdir(parents=True)
        info = {"Version": version, "Time": "2000-01-01T00:00:00Z"}
        (dest / "list").write_text(version + "\n")
        (dest / f"{version}.info").write_text(json.dumps(info))
        shutil.copyfile(source / "go.mod", dest / f"{version}.mod")
        path = dest / f"{version}.zip"
        with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as package:
            for file in files[directory]:
                package.write(source / file, f"{name}@{version}/{file.as_posix()}")
            size = sum(entry.file_size for entry in package.infolist())
        with zipfile.ZipFile(path) as package:
            entries = set(package.namelist())
            for file, content in distribution.items():
                entry = f"{name}@{version}/{file}"
                if entry not in entries or package.read(entry) != content:
                    raise ValueError(f"missing or incorrect distribution file: {entry}")
        compressed = path.stat().st_size
        print(f"{name}: {compressed} zipped, {size} unpacked, limit {limit} bytes")
        if max(compressed, size) > limit:
            raise ValueError(f"{name} is over the limit of {limit} bytes")
    return version


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("limit", nargs="?", type=int, default=524288000)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as work:
        try:
            make_proxy(Path(work), limit=args.limit, include_new=True)
        except (ValueError, OSError) as error:
            parser.error(str(error))
