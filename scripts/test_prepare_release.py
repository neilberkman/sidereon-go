import re
import sys
import unittest
from pathlib import Path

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
        text = release.readme(read("README.md"), self.old, "9.8.7")
        self.assertNotRegex(text, rf"(?<![\d.]){re.escape(self.old)}(?!\d)")
        self.assertIn("go get sidereon.dev/go/v4@v9.8.7", text)
        self.assertIn("releases/tag/v9.8.7", text)
        self.assertIn("`v9.8.7` Go module uses", text)
        with self.assertRaisesRegex(ValueError, "no version"):
            release.readme(text, self.old, "9.8.7")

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


if __name__ == "__main__":
    unittest.main()
