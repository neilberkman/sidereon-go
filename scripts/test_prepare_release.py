import contextlib
import io
import os
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import unittest
from pathlib import Path
from unittest import mock

import prepare_release as release


ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / release.FIXTURES))

import dynamics


def read(path):
    return (ROOT / path).read_text()


class PrepareReleaseTests(unittest.TestCase):
    def setUp(self):
        self.old = release.current_version(read(release.REF))

    def test_header_version(self):
        header = read(release.HEADER)
        self.assertRegex(release.header_version(header), r"^\d+\.\d+\.\d+$")
        with self.assertRaisesRegex(ValueError, "disagree"):
            release.header_version(re.sub(r"(VERSION_PATCH) \d+", r"\1 97", header))

    def test_readme(self):
        text = release.readme(read("README.md"), "9.8.7")
        self.assertNotRegex(text, rf"(?<![\d.]){re.escape(self.old)}(?!\d)")
        self.assertIn("go get sidereon.dev/go/v4@v9.8.7", text)
        self.assertIn("releases/tag/v9.8.7", text)
        self.assertIn("`v9.8.7` Go module uses", text)
        self.assertEqual(release.readme(text, "9.8.7"), text)
        mixed = read("README.md").replace(f"go/v4@v{self.old}", "go/v4@v4.0.1", 1)
        self.assertEqual(release.readme(mixed, "9.8.7"), text)
        with self.assertRaisesRegex(ValueError, "no text that matches"):
            release.readme(text.replace("Go module uses", "module has"), "9.8.7")

    def test_notices(self):
        text = release.notices(read("THIRD-PARTY-NOTICES.md"), "9.8.7", "0.5.6")
        for line in ("- `sidereon-c` 9.8.7 ", "- `sidereon` 9.8.7 ", "- `sidereon-core` 9.8.7 ",
                     "- `trust-region-least-squares` 0.5.6 "):
            self.assertEqual(text.count(line), 1)
        lock = ('[[package]]\nname = "sidereon"\nversion = "9.8.7"\n'
                '[[package]]\nname = "libm"\nversion = "0.0.1"\n')
        self.assertEqual(release.missing_notices(text, lock), ["libm 0.0.1"])

    def test_changelog(self):
        text = release.changelog("# Changelog\n\n## [Unreleased]\n\n### Added\n", "9.8.7", "0.5.6", "2030-01-02")
        self.assertIn("## [9.8.7] - 2030-01-02\n\nThis release uses sidereon-c v9.8.7", text)
        self.assertIn("`trust-region-least-squares` 0.5.6).\n\n### Added", text)
        self.assertEqual(release.changelog(text, "9.8.7", "0.5.6", "2030-01-03"), text)

    def test_engine_pin(self):
        text = release.engine_pin(read(f"{release.FIXTURES}/Cargo.toml"), "9.8.7")
        self.assertIn('\nsidereon-core = "=9.8.7"\n', text)

    def test_archive_profile(self):
        previous = "# release_target=4.0.0\n# function_sections=no\n# lto=off\n# codegen_units=1\n"
        candidate = release.candidate_manifest(ROOT, previous, "4.1.0")
        self.assertIn("# release_target=4.1.0\n", candidate)
        self.assertEqual(release.candidate_manifest(ROOT, candidate, "4.1.0"), candidate)
        self.assertNotIn("# function_sections=no\n", candidate)
        self.assertNotIn("# lto=off\n", candidate)
        for line in ("standard_library=source:std,panic_unwind", "embed_bitcode=no", "lto=fat",
                     "codegen_units=1", "binding_opt_level=3", "function_sections=darwin:no,linux:yes,windows:no",
                     "linux_unique_section_names=no", "linux_arm64_tune_cpu=neoverse-n1",
                     "strip=rust-1.98.1/llvm-objcopy darwin:compact-locals linux:strip-unneeded windows:strip-unneeded"):
            self.assertEqual(candidate.count(f"# {line}\n"), 1)

    def test_solver_version(self):
        core = {"name": "sidereon-core", "dependencies": [
            {"name": "libm", "req": "=0.2.16"}, {"name": release.SOLVER, "req": "^0.5.6"}]}
        self.assertEqual(release.solver_version({"packages": [{"name": "libm"}, core]}), "0.5.6")

    def test_references(self):
        tests = "".join(file.read_text() for file in ROOT.glob("*_test.go"))
        for section in (None, *dynamics.SECTIONS):
            file = ROOT / "testdata/orbital" / dynamics.reference_file(section)
            self.assertTrue(file.parent.is_dir(), file)
            self.assertTrue(file.name in tests, file)

    def test_no_other_file_states_the_version(self):
        for path in ("docs/release-maintenance.md", "sidereon_test.go", "tec_cgo_test.go",
                     "scripts/build-native-archives.sh", "scripts/test-packed-module.sh", "scripts/check-release.sh",
                     "scripts/orbital-fixtures/src/main.rs", "scripts/orbital-fixtures/products.py",
                     ".github/workflows/ci.yml", ".github/workflows/native-archives.yml",
                     ".github/workflows/public-module.yml"):
            self.assertFalse(self.old in read(path), path)


# Stands for `cargo fetch`, and for `cargo metadata`: resolves the engine that
# Cargo.toml asks for.
CARGO = """#!{python}
import json, pathlib, re, sys
if sys.argv[1] == "fetch":
    sys.exit(not pathlib.Path(sys.argv[-1]).with_name("Cargo.lock").exists())
manifest = pathlib.Path(sys.argv[sys.argv.index("--manifest-path") + 1])
version = re.search(r'sidereon-core = "=(.*)"', manifest.read_text())[1]
manifest.with_name("Cargo.lock").write_text(
    f'version = 4\\n\\n[[package]]\\nname = "sidereon-core"\\nversion = "{{version}}"\\n')
print(json.dumps({{"packages": [{{"name": "sidereon-core", "manifest_path": "{engine}/Cargo.toml",
    "dependencies": [{{"name": "trust-region-least-squares", "req": "^0.98.7"}}]}}]}}))
"""

ABI = """#!/bin/sh
printf 'declarations of `sidereon-c` `%s`\\n' "$(tail -n 1 internal/native/lib/sidereon-c.ref)" >audit/ABI_IMPLEMENTATION_MAP.md
"""

PRODUCTS = r"""import pathlib, sys
revision = pathlib.Path(__file__).with_name("C_REVISION").read_text()
version = pathlib.Path("internal/native/lib/sidereon-c.ref").read_text().split("v")[-1].strip()
pathlib.Path(sys.argv[3]).write_text(f'{{\n"source": "sidereon-c {version}",\n"revision": "{revision.strip()}"\n}}\n')
print(f'{{"core": "crates.io:sidereon-core@{version}"}}')
"""

DYNAMICS = """import pathlib, re, sys
manifest = pathlib.Path(__file__).with_name("Cargo.toml").read_text()
version = re.search(r'sidereon-core = "=(.*)"', manifest)[1]
for name in ("dynamics", "precise_positioning", "reference_models"):
    (pathlib.Path(sys.argv[2]) / f"4.5/{name}.json").write_text(
        f'{{"core": "crates.io:sidereon-core@{version}"}}')
"""


class Interrupted(BaseException):
    """Like KeyboardInterrupt, not an Exception."""


class InterruptedRunTests(unittest.TestCase):
    """Runs of the whole script on a copy, with stubs for the slow programs."""

    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.directory = Path(directory.name).resolve()
        self.old = release.current_version(read(release.REF))
        self.new = f"{self.old.split('.')[0]}.987.6"

        self.source = self.directory / "source"
        # The Go sources and the large inputs of the tests take no part here.
        shutil.copytree(ROOT, self.source, symlinks=True, ignore=lambda directory, names: (
            release.IGNORED(directory, names) | (shutil.ignore_patterns("*.go", "*.gz", "4.7")(directory, names) - {"doc.go"})))
        for path, text in (("scripts/check-abi-coverage.sh", ABI), (f"{release.FIXTURES}/products.py", PRODUCTS),
                           (f"{release.FIXTURES}/dynamics.py", DYNAMICS)):
            (self.source / path).write_text(text)
        changelog = self.source / "CHANGELOG.md"
        if "## [Unreleased]" not in changelog.read_text():
            changelog.write_text("## [Unreleased]\n\n" + changelog.read_text())

        engine = self.directory / "engine"
        (engine / "LICENSES").mkdir(parents=True)
        (engine / "LICENSES/Apache-2.0.txt").write_text("text of the new engine\n")
        (engine / "src/tides").mkdir(parents=True)
        (engine / "src/tides/mod.rs").write_text("updated tide source\n")
        programs = self.directory / "bin"
        programs.mkdir()
        (programs / "cargo").write_text(CARGO.format(python=sys.executable, engine=engine))
        (programs / "cargo").chmod(0o755)

        self.c_repo = self.directory / "sidereon-c"
        header = self.c_repo / "bindings/c/include/sidereon.h"
        header.parent.mkdir(parents=True)
        major, minor, patch = self.new.split(".")
        text = "".join(re.findall(r"^#define SIDEREON_VERSION_.*\n", read(release.HEADER), re.M))
        for name, value in (("MAJOR", major), ("MINOR", minor), ("PATCH", patch), ("STRING", f'"{self.new}"')):
            text = re.sub(rf"(#define SIDEREON_VERSION_{name}) .*", lambda m: f"{m[1]} {value}", text)
        header.write_text(text)
        (self.c_repo / "Cargo.lock").write_text(f'[[package]]\nname = "sidereon-c"\nversion = "{self.new}"\n')
        git = ["git", "-C", str(self.c_repo), "-c", "user.name=test", "-c", "user.email=test@example.com",
               "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"]
        for command in (["init", "-q"], ["add", "."], ["commit", "-q", "-m", "test"],
                        ["update-ref", f"refs/tags/v{self.new}", "HEAD"]):
            subprocess.run([*git, *command], check=True)

        for patcher in (mock.patch.dict(os.environ, PATH=f"{programs}{os.pathsep}{os.environ['PATH']}"),
                        mock.patch.object(release.platform, "system", lambda: "Linux"),
                        mock.patch.object(release.platform, "machine", lambda: "aarch64")):
            patcher.start()
            self.addCleanup(patcher.stop)

    def module(self):
        root = self.directory / "module"
        shutil.rmtree(root, ignore_errors=True)
        shutil.copytree(self.source, root)
        return root

    def prepare(self, root, *options, stop_at=None):
        """Run the script, interrupted before the numbered step if one is given.

        A step is one program that it starts or one file that it replaces.
        Returns the output and the kinds of the steps that were done.
        """
        steps = []
        lock = threading.Lock()

        def step(kind, function):
            def call(*arguments, **keywords):
                with lock:
                    if len(steps) == stop_at:
                        raise Interrupted
                    steps.append(kind)
                return function(*arguments, **keywords)
            return call

        output = io.StringIO()
        arguments = ["prepare_release.py", self.new, "--c-repo", str(self.c_repo), "--date", "2030-01-02", *options]
        with (mock.patch.object(release, "ROOT", root), mock.patch.object(sys, "argv", arguments),
              mock.patch.object(release.subprocess, "check_output", step("program", subprocess.check_output)),
              mock.patch.object(release.os, "replace", step("file", os.replace)),
              contextlib.redirect_stdout(output)):
            try:
                release.main()
            except Interrupted:
                pass
        return output.getvalue(), steps

    def test_interrupted_at_every_step(self):
        ready = f"prepare-release: {self.new} is ready to commit"
        root = self.module()
        before = release.contents(root)
        output, steps = self.prepare(root)
        self.assertIn(ready, output)
        complete = release.contents(root)
        changed = {path for path in complete if complete[path] != before.get(path)}
        self.assertEqual(len(changed), steps.count("file"))
        self.assertLessEqual({
            release.REF, release.HEADER, "go.mod", "native/darwin-arm64/doc.go",
            "native/darwin-arm64/go.mod", "native/darwin-amd64/third_party_source/tides/mod.rs",
            "native/linux-arm64-glibc/LICENSES/Apache-2.0.txt",
            "native/linux-amd64-musl/THIRD-PARTY-NOTICES.md", "README.md", "THIRD-PARTY-NOTICES.md", "CHANGELOG.md",
            "audit/ABI_IMPLEMENTATION_MAP.md", f"{release.FIXTURES}/C_REVISION", f"{release.FIXTURES}/Cargo.toml",
            f"{release.FIXTURES}/Cargo.lock", "testdata/references/tec-sidereon-c.json",
            "testdata/orbital/4.5/products.json", "testdata/orbital/4.5/dynamics.json"}, changed)
        self.assertEqual(complete[release.REF], before[release.REF].replace(self.old.encode(), self.new.encode()))
        self.assertNotRegex(complete["README.md"].decode(), release.literal(self.old))

        for stop in range(len(steps)):
            with self.subTest(stop=stop, step=steps[stop]):
                root = self.module()
                output, done = self.prepare(root, stop_at=stop)
                self.assertEqual(done, steps[:stop])
                self.assertNotIn(ready, output)
                if "file" not in done:
                    self.assertEqual(release.contents(root), before)
                output, _ = self.prepare(root)
                self.assertIn(ready, output)
                self.assertEqual(release.contents(root), complete)

    def check_release(self, root):
        """Run check-release.sh as if the archives of the new release were built."""
        manifest = root / release.MANIFEST
        text = manifest.read_text()
        manifest.write_text(release.candidate_manifest(root, text, self.new))
        try:
            return subprocess.run(
                [root / "scripts/check-release.sh", "--preview-archives", f"v{self.new}"], text=True, capture_output=True,
                env={**os.environ, "SIDEREON_C_REPO": str(self.c_repo)})
        finally:
            manifest.write_text(text)

    def test_release_refuses_wrong_archive_settings(self):
        root = self.module()
        self.prepare(root)
        manifest = root / release.MANIFEST
        self.assertEqual(manifest.read_text(), read(release.MANIFEST))
        valid = release.candidate_manifest(root, manifest.read_text(), self.new)
        for key in ("lto", "function_sections", "binding_opt_level", "strip", "codegen_units",
                    "embed_bitcode", "standard_library", "linux_unique_section_names",
                    "linux_arm64_tune_cpu"):
            entry = next(line + "\n" for line in valid.splitlines() if line.startswith(f"# {key}="))
            for replacement in ("", f"# {key}=wrong\n", entry * 2):
                with self.subTest(key=key, replacement=replacement):
                    manifest.write_text(valid.replace(entry, replacement))
                    check = subprocess.run([root / "scripts/check-release.sh", f"v{self.new}"],
                                           text=True, capture_output=True)
                    self.assertEqual(check.returncode, 2)
                    self.assertIn(entry.rstrip(), check.stderr)

    def test_verify_refuses_duplicate_metadata_and_wrong_versions(self):
        root = self.module()
        manifest = root / release.MANIFEST
        original = manifest.read_text()

        def refused(text, message):
            manifest.write_text(text)
            check = subprocess.run([root / "scripts/build-native-archives.sh", "--verify"],
                                   text=True, capture_output=True)
            self.assertNotEqual(check.returncode, 0)
            self.assertIn(message, check.stderr)

        for key in ("release_target", "source_commit", "columns", "rustc"):
            with self.subTest(duplicate=key):
                line = next(line for line in original.splitlines() if line.startswith(f"# {key}="))
                refused(original + line + "\n", f"duplicate metadata: # {key}")
        for key in ("cargo", "rustc", "cargo_zigbuild", "zig"):
            with self.subTest(version=key):
                wrong = re.sub(rf"^(# {key}=\D*\d+\.\d+\.\d+)", r"\g<1>0", original, flags=re.M)
                refused(wrong, f"wrong {key} version")

    def test_references_in_a_second_run(self):
        root = self.module()
        self.prepare(root)
        complete = release.contents(root)
        self.assertEqual(self.check_release(root).returncode, 0)
        for path in ("testdata/orbital/4.5/products.json", "testdata/orbital/4.5/dynamics.json",
                     "testdata/orbital/4.5/precise_positioning.json", "testdata/orbital/4.5/reference_models.json",
                     "testdata/references/tec-sidereon-c.json"):
            with self.subTest(path=path):
                text = (root / path).read_text()
                (root / path).write_text(text.replace(self.new, self.old))
                refused = self.check_release(root)
                self.assertEqual(refused.returncode, 1)
                self.assertIn(f"check-release: {path} is from", refused.stderr)
                (root / path).write_text(text)
        root = self.module()
        with self.assertRaisesRegex(ValueError, "run without --only-references first"):
            self.prepare(root, "--only-references")
        output, _ = self.prepare(root, "--no-references")
        self.assertIn("still needs its reference values", output)
        self.assertNotIn("ready", output)
        self.assertNotEqual(release.contents(root), complete)
        refused = self.check_release(root)
        self.assertEqual(refused.returncode, 1)
        self.assertIn("--only-references", refused.stderr)
        output, _ = self.prepare(root, "--only-references")
        self.assertIn(f"{self.new} is ready to commit", output)
        self.assertEqual(release.contents(root), complete)

    def test_old_version_is_refused(self):
        root = self.module()
        self.prepare(root)
        c_repo = str(self.c_repo)
        # The archives can still be those of the release before self.old.
        archives = re.search(r"release_target=(.*)", read(release.MANIFEST))[1]
        release.check(root, self.new, c_repo, True)
        for path, new, old in (
                ("README.md", f"go/v4@v{self.new}", f"go/v4@v{self.old}"),
                ("README.md", "# ", f"Before {archives}\n\n# "),
                ("THIRD-PARTY-NOTICES.md", f"`sidereon-core` {self.new}", f"`sidereon-core` {self.old}"),
                ("CHANGELOG.md", f"## [{self.new}]", "## [Unreleased]"),
                (f"{release.FIXTURES}/Cargo.toml", f"={self.new}", f"={self.old}"),
                (f"{release.FIXTURES}/Cargo.lock", self.new, self.old),
                ("audit/ABI_IMPLEMENTATION_MAP.md", self.new, self.old),
                ("testdata/orbital/4.5/dynamics.json", self.new, self.old),
                ("testdata/references/tec-sidereon-c.json", self.new, self.old)):
            with self.subTest(path=path, old=old):
                text = (root / path).read_text()
                self.assertIn(new, text)
                (root / path).write_text(text.replace(new, old, 1))
                with self.assertRaisesRegex(ValueError, re.escape(f"not at version {self.new}: {path}")):
                    release.check(root, self.new, c_repo, True)
                (root / path).write_text(text)
        shutil.copy(ROOT / release.REF, root / release.REF)
        with self.assertRaises(subprocess.CalledProcessError):
            release.check(root, self.new, c_repo, True)

    def test_edit_during_the_run_is_kept(self):
        root = self.module()
        check = release.check

        def edit(*arguments):
            check(*arguments)
            (root / "README.md").write_text("edited\n")

        with mock.patch.object(release, "check", edit), self.assertRaisesRegex(ValueError, "README.md was edited"):
            self.prepare(root)
        self.assertEqual((root / "README.md").read_text(), "edited\n")
        self.assertEqual((root / release.REF).read_text(), read(release.REF))


if __name__ == "__main__":
    unittest.main()
