import subprocess
import tempfile
import unittest
from pathlib import Path


class ProductSourceTests(unittest.TestCase):
    def test_unverified_link(self):
        source = Path(__file__).with_name("products.c")
        result = subprocess.run(
            ["cc", "-std=c11", "-fsyntax-only", "-Iinternal/native/include", source],
            capture_output=True, text=True,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("verified core release required", result.stderr)

    def test_unverified_c_link(self):
        source = Path(__file__).with_name("products.c")
        result = subprocess.run([
            "cc", "-std=c11", "-fsyntax-only", "-Iinternal/native/include",
            '-DSIDEREON_CORE_VERSION="test"', source,
        ], capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("verified C revision required", result.stderr)

    def test_registry_releases(self):
        from products import REGISTRY, verify_sources

        dependency = "=1.2.3"
        solver = {"name": "trust-region-least-squares", "req": "^0.5.6"}
        packages = [
            {"name": "sidereon", "source": REGISTRY, "version": "1.2.3"},
            {"name": "sidereon-core", "source": REGISTRY, "version": "1.2.3",
             "dependencies": [{"name": "libm", "req": "=0.2.16"}, solver]},
            {"name": "trust-region-least-squares", "source": REGISTRY, "version": "0.5.6"},
        ]
        self.assertEqual(verify_sources(packages, dependency), "1.2.3")
        for name, field, value in [("sidereon-core", "version", "1.2.2"),
                                   ("sidereon", "source", "git+https://example.org/core"),
                                   ("trust-region-least-squares", "version", "0.5.5")]:
            with self.subTest(name=name, field=field):
                wrong = [dict(p, **{field: value}) if p["name"] == name else p for p in packages]
                with self.assertRaisesRegex(ValueError, name):
                    verify_sources(wrong, dependency)

    def test_pinned_git_revision(self):
        from products import verify_sources

        rev = "0123456789abcdef0123456789abcdef01234567"
        git_url = "https://github.com/neilberkman/sidereon"
        dependency = {"git": git_url, "rev": rev}
        source = f"git+{git_url}?rev={rev}#{rev}"
        packages = [
            {"name": "sidereon", "source": source, "version": "1.2.3"},
            {"name": "sidereon-core", "source": source, "version": "1.2.3"},
            {"name": "trust-region-least-squares", "source": source, "version": "0.5.6"},
        ]
        self.assertEqual(verify_sources(packages, dependency), "1.2.3")
        for name in ("sidereon", "sidereon-core", "trust-region-least-squares"):
            with self.subTest(name=name):
                wrong = [dict(p, source="git+https://example.org/other") if p["name"] == name else p for p in packages]
                with self.assertRaisesRegex(ValueError, name):
                    verify_sources(wrong, dependency)

    def test_wrong_c_revision(self):
        from products import archive_native_source

        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            manifest = workspace / "Cargo.toml"
            manifest.write_text("[workspace]\n")
            git = ["git", "-C", directory]
            subprocess.run([*git, "init", "-q"], check=True)
            subprocess.run([*git, "add", "Cargo.toml"], check=True)
            subprocess.run([
                *git, "-c", "user.name=Neil Berkman", "-c", "user.email=neil@xuku.com",
                "commit", "-qm", "Add workspace",
            ], check=True)
            with self.assertRaisesRegex(ValueError, "sidereon-c must be at"):
                archive_native_source(manifest, "a" * 40, workspace / "output")

    def test_c_build_inputs_come_from_pinned_commit(self):
        from products import archive_native_source

        with tempfile.TemporaryDirectory() as directory:
            workspace = Path(directory)
            manifest = workspace / "Cargo.toml"
            original = "[workspace]\n"
            manifest.write_text(original)
            git = ["git", "-C", directory]
            subprocess.run([*git, "init", "-q"], check=True)
            subprocess.run([*git, "add", "Cargo.toml"], check=True)
            subprocess.run([
                *git, "-c", "user.name=Neil Berkman", "-c", "user.email=neil@xuku.com",
                "commit", "-qm", "Add workspace",
            ], check=True)
            revision = subprocess.check_output([*git, "rev-parse", "HEAD"], text=True).strip()
            manifest.write_text("changed\n")
            (workspace / "untracked.rs").touch()
            destination = workspace / "output"
            archive_native_source(manifest, revision, destination)
            self.assertEqual((destination / "Cargo.toml").read_text(), original)
            self.assertFalse((destination / "untracked.rs").exists())
