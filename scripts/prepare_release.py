#!/usr/bin/env python3
"""Move the module to a published sidereon-c release.

    scripts/prepare_release.py X.Y.Z --c-repo ../sidereon-c

The tag vX.Y.Z of the C checkout and the engine crates it names on crates.io
have to exist. From the tag this writes

- internal/native/lib/sidereon-c.ref and internal/native/include/sidereon.h,
- the engine and C pins of scripts/orbital-fixtures, with its Cargo.lock,
- the engine files kept under third_party_source and LICENSES,
- the version in README.md and THIRD-PARTY-NOTICES.md,
- the CHANGELOG.md heading and the sentence that names the versions,
- audit/ABI_IMPLEMENTATION_MAP.md and the counts of audit/API_REVIEW.md,
- the reference values under testdata.

Everything else reads the version from sidereon-c.ref, from the header, or from
the linked library. The reference values need Linux arm64 with the pinned
glibc; elsewhere pass --no-references, then run --only-references there.

The native archives and their manifest come from the Native archives workflow
after this change is committed. docs/release-maintenance.md has the order.
"""

import argparse
import datetime
import json
import platform
import re
import subprocess
import sys
import tomllib
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
REF = "internal/native/lib/sidereon-c.ref"
HEADER = "internal/native/include/sidereon.h"
FIXTURES = "scripts/orbital-fixtures"
CRATES = ("sidereon-c", "sidereon", "sidereon-core")
SOLVER = "trust-region-least-squares"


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


def readme(text, old, new):
    return replace(text, rf"(?<![\d.]){re.escape(old)}(?![\d]|\.\d)", new, f"version {old} in README.md")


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


def run(*command):
    return subprocess.check_output(command, cwd=ROOT, text=True)


def update(path, change, *arguments):
    file = ROOT / path
    file.write_text(change(file.read_text(), *arguments))


def prepare(version, c_repo, date):
    def show(path):
        return subprocess.check_output(["git", "-C", c_repo, "show", f"v{version}:{path}"], text=True)

    commit = subprocess.check_output(
        ["git", "-C", c_repo, "rev-parse", "--verify", f"refs/tags/v{version}^{{commit}}"], text=True).strip()
    header = show("bindings/c/include/sidereon.h")
    if header_version(header) != version:
        raise ValueError(f"the header of v{version} has version {header_version(header)}")
    ref = (ROOT / REF).read_text()
    old = current_version(ref)

    (ROOT / REF).write_text(ref.replace(f"v{old}", f"v{version}"))
    (ROOT / HEADER).write_text(header)
    (ROOT / FIXTURES / "C_REVISION").write_text(commit + "\n")
    update(f"{FIXTURES}/Cargo.toml", engine_pin, version)
    metadata = json.loads(run("cargo", "metadata", "--format-version=1", "--manifest-path", f"{FIXTURES}/Cargo.toml"))
    solver = solver_version(metadata)

    if old != version:
        update("README.md", readme, old, version)
    update("THIRD-PARTY-NOTICES.md", notices, version, solver)
    update("CHANGELOG.md", changelog, version, solver, date)
    if missing := missing_notices((ROOT / "THIRD-PARTY-NOTICES.md").read_text(), show("Cargo.lock")):
        raise ValueError(f"THIRD-PARTY-NOTICES.md does not list {', '.join(missing)}")

    engine, = [Path(p["manifest_path"]).parent for p in metadata["packages"] if p["name"] == "sidereon-core"]
    for directory, sources in (("third_party_source", [engine / "src"]), ("LICENSES", [engine / "LICENSES", engine])):
        for file in sorted((ROOT / directory).rglob("*")):
            name = file.relative_to(ROOT / directory)
            if file.is_file():
                # Compare names exactly: on a file system that ignores case,
                # Apache-2.0.txt would also open the engine's APACHE-2.0.txt.
                source = next((s / name for s in sources if s / name in set((s / name).parent.glob("*"))), None)
                if source:
                    file.write_bytes(source.read_bytes())
                else:
                    print(f"prepare-release: {directory}/{name} is not in the engine crate and stays as it is")
    run("scripts/check-abi-coverage.sh", "--write")


def write_references(version, c_repo):
    if current_version((ROOT / REF).read_text()) != version:
        raise ValueError(f"{REF} is not at v{version}: run without --only-references first")
    commit = (ROOT / FIXTURES / "C_REVISION").read_text().strip()
    orbital = ROOT / "testdata/orbital"
    products = run(sys.executable, f"{FIXTURES}/products.py", str(Path(c_repo).resolve() / "Cargo.toml"),
                   "--tec-reference", str(ROOT / "testdata/references/tec-sidereon-c.json"))
    (orbital / "4.5/products.json").write_text(products)
    run(sys.executable, f"{FIXTURES}/dynamics.py", "--write-all", str(orbital))
    print(f"prepare-release: reference values are from sidereon-c {commit}")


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
    if not options.only_references:
        prepare(version, options.c_repo, options.date)
    if not options.no_references:
        write_references(version, options.c_repo)
    print(f"prepare-release: {version} is ready to commit; the native archives are next")


if __name__ == "__main__":
    main()
