#!/usr/bin/env python3
"""Move the module to a published sidereon-c release.

    scripts/prepare_release.py X.Y.Z --c-repo ../sidereon-c

The tag vX.Y.Z of the C checkout and the engine crates it names on crates.io
have to exist. From the tag this writes

- internal/native/lib/sidereon-c.ref and internal/native/sidereon.h,
- the engine and C pins of scripts/orbital-fixtures, with its Cargo.lock,
- the engine files kept under third_party_source and LICENSES,
- all eight go.mod files and the native modules' versions, licenses, notices and sources,
- the version in README.md and THIRD-PARTY-NOTICES.md,
- the CHANGELOG.md heading and the sentence that names the versions,
- audit/ABI_IMPLEMENTATION_MAP.md and the counts of audit/API_REVIEW.md,
- the reference values under testdata.

Everything else reads the version from sidereon-c.ref, from the header, or from
the linked library. The reference values need Linux arm64 with the pinned
glibc; elsewhere pass --no-references, then run --only-references there.

All of this is prepared and checked in a temporary copy, so a failure there
leaves the module unchanged. The changed files then replace the old ones one by
one, sidereon-c.ref last. After an interruption run the same command again.

The native archives and their manifest come from the Native archives workflow
after this change is committed. docs/release-maintenance.md has the order.
"""

import argparse
import datetime
import json
import os
import platform
import re
import shutil
import subprocess
import sys
import tempfile
import tomllib
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import native_modules


ROOT = Path(__file__).resolve().parents[1]
REF = "internal/native/lib/sidereon-c.ref"
HEADER = "internal/native/sidereon.h"
FIXTURES = "scripts/orbital-fixtures"
CRATES = ("sidereon-c", "sidereon", "sidereon-core")
SOLVER = "trust-region-least-squares"
MANIFEST = "internal/native/lib/manifest.sha256"
VERSION = r"\d+\.\d+\.\d+"
# What README.md says about the release it belongs to.
README_STATEMENTS = (
    rf"go get sidereon\.dev/go/v\d+@v({VERSION})",
    rf"sidereon-c v({VERSION})",
    rf"sidereon-c/releases/tag/v({VERSION})",
    rf"Sidereon engine ({VERSION})",
    rf"`v({VERSION})` Go module uses",
    rf"`({VERSION})`\. Go semantic",
)
# Not needed to prepare a release: build output and the native archives.
IGNORED = shutil.ignore_patterns(
    ".git", ".native-build", ".cargo-home", ".gopath", ".gocache", "__pycache__", "target", "*.a")


def replace(text, pattern, replacement, what):
    """Replace every match and refuse a text that has none."""
    result, count = re.subn(pattern, lambda _: replacement, text, flags=re.M)
    if not count:
        raise ValueError(f"no {what} to replace")
    return result


def current_version(ref):
    versions = re.findall(r"^v(\d+\.\d+\.\d+)$", ref, re.M)
    if len(versions) != 1:
        raise ValueError(f"{REF} does not name one release")
    return versions[0]


def header_version(header):
    macros = dict(re.findall(r'^#define SIDEREON_VERSION_(\w+) "?([\d.]+)"?$', header, re.M))
    version = ".".join(macros[part] for part in ("MAJOR", "MINOR", "PATCH"))
    if macros["STRING"] != version:
        raise ValueError(f"header version macros disagree: {macros}")
    return version


def literal(version):
    return rf"(?<![\d.]){re.escape(version)}(?!\d|\.\d)"


def readme_versions(text):
    """The versions in the release statements of README.md."""
    found = [re.findall(statement, text) for statement in README_STATEMENTS]
    if missing := [s for s, versions in zip(README_STATEMENTS, found) if not versions]:
        raise ValueError(f"README.md has no text that matches {', '.join(missing)}")
    return {version for versions in found for version in versions}


def readme(text, new):
    for old in readme_versions(text) - {new}:
        text = re.sub(literal(old), new, text)
    return text


def notices(text, new, solver):
    for name in CRATES:
        text = replace(text, rf"^- `{name}` \d+\.\d+\.\d+ ", f"- `{name}` {new} ", f"{name} notice")
    return replace(text, rf"^- `{SOLVER}` \d+\.\d+\.\d+ ", f"- `{SOLVER}` {solver} ", f"{SOLVER} notice")


def missing_notices(text, lock):
    """Packages of the C library's Cargo.lock that the notices do not list."""
    return [f"{p['name']} {p['version']}" for p in tomllib.loads(lock)["package"]
            if not re.search(rf"`{re.escape(p['name'])}`(?: \| |\s+){re.escape(p['version'])}(?=[\s,])", text)]


def changelog(text, new, solver, date):
    if f"## [{new}]" in text:
        return text
    heading = (f"## [{new}] - {date}\n\n"
               f"This release uses sidereon-c v{new} and the Sidereon engine {new} (`sidereon`\n"
               f"{new}, `sidereon-core` {new} and `{SOLVER}` {solver}).")
    return replace(text, r"^## \[Unreleased\]$", heading, "Unreleased heading")


def engine_pin(text, new):
    return replace(text, r"^sidereon-core = .*$", f'sidereon-core = "={new}"', "sidereon-core dependency")


def solver_version(metadata):
    """The solver release that the engine's own manifest asks for."""
    core, = [p for p in metadata["packages"] if p["name"] == "sidereon-core"]
    requirement, = [d["req"] for d in core["dependencies"] if d["name"] == SOLVER]
    return requirement.lstrip("^=")


def run(root, *command, **environment):
    return subprocess.check_output(command, cwd=root, text=True, env={**os.environ, **environment})


def contents(root):
    """Path and content of every file that can take part in a release."""
    files = {}
    for directory, directories, names in os.walk(root):
        ignored = IGNORED(directory, directories + names)
        directories[:] = [name for name in directories if name not in ignored]
        for name in names:
            if name not in ignored:
                file = Path(directory, name)
                files[str(file.relative_to(root))] = file.read_bytes()
    return files


def prepare(root, version, c_repo, date):
    """Write everything except the reference values to the module at root."""
    def show(path):
        return subprocess.check_output(["git", "-C", c_repo, "show", f"v{version}:{path}"], text=True)

    def update(path, change, *arguments):
        (root / path).write_text(change((root / path).read_text(), *arguments))

    commit = subprocess.check_output(
        ["git", "-C", c_repo, "rev-parse", "--verify", f"refs/tags/v{version}^{{commit}}"], text=True).strip()
    header = show("bindings/c/include/sidereon.h")
    if header_version(header) != version:
        raise ValueError(f"the header of v{version} has version {header_version(header)}")

    ref = (root / REF).read_text()
    (root / REF).write_text(ref.replace(f"v{current_version(ref)}", f"v{version}"))
    (root / HEADER).write_text(header)
    (root / FIXTURES / "C_REVISION").write_text(commit + "\n")
    update(f"{FIXTURES}/Cargo.toml", engine_pin, version)
    metadata = json.loads(run(
        root, "cargo", "metadata", "--format-version=1", "--manifest-path", f"{FIXTURES}/Cargo.toml"))
    solver = solver_version(metadata)
    update("README.md", readme, version)
    update("THIRD-PARTY-NOTICES.md", notices, version, solver)
    update("CHANGELOG.md", changelog, version, solver, date)
    if missing := missing_notices((root / "THIRD-PARTY-NOTICES.md").read_text(), show("Cargo.lock")):
        raise ValueError(f"THIRD-PARTY-NOTICES.md does not list {', '.join(missing)}")

    engine, = [Path(p["manifest_path"]).parent for p in metadata["packages"] if p["name"] == "sidereon-core"]
    for directory, sources in (("third_party_source", [engine / "src"]), ("LICENSES", [engine / "LICENSES", engine])):
        for file in sorted((root / directory).rglob("*")):
            name = file.relative_to(root / directory)
            if file.is_file():
                # Compare names exactly: on a file system that ignores case,
                # Apache-2.0.txt would also open the engine's APACHE-2.0.txt.
                source = next((s / name for s in sources if s / name in set((s / name).parent.glob("*"))), None)
                if source:
                    file.write_bytes(source.read_bytes())
                else:
                    print(f"prepare-release: {directory}/{name} is not in the engine crate and stays as it is")
    native_modules.write_metadata(root, version)
    run(root, "scripts/check-abi-coverage.sh", "--write")


def write_references(root, version, c_repo):
    if current_version((root / REF).read_text()) != version:
        raise ValueError(f"{REF} is not at v{version}: run without --only-references first")
    commit = (root / FIXTURES / "C_REVISION").read_text().strip()
    orbital = root / "testdata/orbital"
    c_manifest = str(Path(c_repo) / "Cargo.toml")
    # The generators build offline, with the crates of the two lock files.
    for manifest in (c_manifest, f"{FIXTURES}/Cargo.toml"):
        run(root, "cargo", "fetch", "--locked", "--manifest-path", manifest)
    # Keep the engine builds for the next run, as a direct call of dynamics.py does.
    target = os.environ.get("CARGO_TARGET_DIR", str(ROOT / FIXTURES / "target"))
    with ThreadPoolExecutor() as pool:
        products = pool.submit(
            run, root, sys.executable, f"{FIXTURES}/products.py", c_manifest,
            "--tec-reference", str(root / "testdata/references/tec-sidereon-c.json"), CARGO_TARGET_DIR=target)
        dynamics = pool.submit(
            run, root, sys.executable, f"{FIXTURES}/dynamics.py", "--write-all", str(orbital), CARGO_TARGET_DIR=target)
        (orbital / "4.5/products.json").write_text(products.result())
        dynamics.result()
    print(f"prepare-release: reference values are from sidereon-c {commit}")


def candidate_manifest(root, manifest, version):
    """Preview the next build's settings while the previous archives are still in place."""
    profile = run(root, "sh", "-c", ". ./scripts/native-archive-profile.sh; archive_profile")
    keys = {line.split("=", 1)[0] for line in profile.splitlines()}
    lines = [line for line in manifest.splitlines() if line.split("=", 1)[0] not in keys]
    return replace("\n".join(lines) + "\n", rf"^# release_target={VERSION}$",
                   f"# release_target={version}\n{profile.rstrip()}", "archive release target")


def check(root, version, c_repo, references):
    """Refuse a module in which any statement of its release is not version.

    The reference values name the engine and C release too. They count only if
    references is set, because --no-references leaves the old ones.
    """
    def read(path):
        return (root / path).read_text()

    manifest = read(MANIFEST)
    released, = re.findall(rf"^# release_target=({VERSION})$", manifest, re.M)
    stated = {
        "README.md": readme_versions(read("README.md")),
        "THIRD-PARTY-NOTICES.md": set(re.findall(
            rf"^- `(?:{'|'.join(CRATES)})` ({VERSION}) ", read("THIRD-PARTY-NOTICES.md"), re.M)),
        "CHANGELOG.md": set(re.findall(rf"^## \[({re.escape(version)})\] - ", read("CHANGELOG.md"), re.M)),
        f"{FIXTURES}/Cargo.toml": set(re.findall(
            rf'^sidereon-core = "=({VERSION})"$', read(f"{FIXTURES}/Cargo.toml"), re.M)),
        f"{FIXTURES}/Cargo.lock": {p["version"] for p in tomllib.loads(read(f"{FIXTURES}/Cargo.lock"))["package"]
                                   if p["name"] == "sidereon-core"},
        "audit/ABI_IMPLEMENTATION_MAP.md": set(re.findall(
            rf"`sidereon-c` `v({VERSION})`", read("audit/ABI_IMPLEMENTATION_MAP.md"))),
    }
    if references:
        for file in sorted((root / "testdata/orbital").rglob("*.json")):
            if cores := re.findall(r'"core": "([^"]*)"', file.read_text()):
                stated[str(file.relative_to(root))] = {core.removeprefix("crates.io:sidereon-core@") for core in cores}
        tec = "testdata/references/tec-sidereon-c.json"
        stated[tec] = set(re.findall(r'^"source": "sidereon-c ([^"]*)",$', read(tec), re.M))
    if released != version and re.search(literal(released), read("README.md")):
        stated["README.md"].add(released)
    if wrong := [f"{path} ({', '.join(sorted(found)) or 'none'})" for path, found in stated.items()
                 if found != {version}]:
        raise ValueError(f"not at version {version}: {'; '.join(wrong)}")

    # Check the prospective build only in this copy. Keep the actual manifest
    # with the archives it describes until the new set is built.
    with tempfile.TemporaryDirectory() as directory:
        copy = Path(directory).resolve() / "module"
        shutil.copytree(root, copy, ignore=IGNORED, symlinks=True)
        (copy / MANIFEST).write_text(candidate_manifest(copy, manifest, version))
        options = [] if references else ["--without-references"]
        run(copy, "scripts/check-release.sh", "--preview-archives", *options, f"v{version}", SIDEREON_C_REPO=c_repo)


def publish(stage, before):
    """Replace the module's files that changed in the stage, the ref last."""
    changed = {path: new for path, new in contents(stage).items() if new != before.get(path)}
    for path in changed:
        file = ROOT / path
        if (file.read_bytes() if file.exists() else None) != before.get(path):
            raise ValueError(f"{path} was edited during this run; run again")
    for path in sorted(changed, key=lambda path: (path == REF, path)):
        file = ROOT / path
        file.parent.mkdir(parents=True, exist_ok=True)
        new = file.with_name(f".{file.name}.new")
        try:
            new.write_bytes(changed[path])
            shutil.copymode(stage / path, new)
            os.replace(new, file)
        finally:
            new.unlink(missing_ok=True)


def release(version, c_repo, date, versions, references):
    native_modules.check_native_paths(ROOT)
    c_repo = str(Path(c_repo).resolve())
    with tempfile.TemporaryDirectory() as directory:
        stage = Path(directory).resolve() / "module"
        shutil.copytree(ROOT, stage, ignore=IGNORED, symlinks=True)
        before = contents(stage)
        if versions:
            prepare(stage, version, c_repo, date)
        if references:
            write_references(stage, version, c_repo)
        check(stage, version, c_repo, references)
        publish(stage, before)
    check(ROOT, version, c_repo, references)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("version", help="X.Y.Z")
    parser.add_argument("--c-repo", required=True, help="sidereon-c checkout at the tag vX.Y.Z")
    parser.add_argument("--date", default=datetime.date.today().isoformat(), help="release date for CHANGELOG.md")
    part = parser.add_mutually_exclusive_group()
    part.add_argument("--no-references", action="store_true", help="leave the reference values under testdata")
    part.add_argument("--only-references", action="store_true", help="write only the reference values")
    options = parser.parse_args()
    version = options.version.removeprefix("v")
    if not re.fullmatch(r"\d+\.\d+\.\d+", version):
        parser.error("the version must be X.Y.Z")
    if not options.no_references and (platform.system(), platform.machine()) != ("Linux", "aarch64"):
        parser.error("the reference values need Linux arm64; pass --no-references here")
    release(version, options.c_repo, options.date, not options.only_references, not options.no_references)
    if options.no_references:
        print(f"prepare-release: {version} still needs its reference values; run --only-references on Linux arm64")
    else:
        print(f"prepare-release: {version} is ready to commit; the native archives are next")


if __name__ == "__main__":
    main()
