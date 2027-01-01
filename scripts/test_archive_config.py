import json
import subprocess
import sys
import unittest
from pathlib import Path

from check_archive_config import conflicts


class ArchiveConfigTests(unittest.TestCase):
    def test_wrappers_and_environment(self):
        for key in ("rustc-wrapper", "rustc-workspace-wrapper"):
            self.assertEqual(list(conflicts({"build": {key: "wrapper"}})), [f"build.{key}"])
        for name in ("RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "CARGO_BUILD_RUSTC_WRAPPER",
                     "CARGO_BUILD_RUSTC_WORKSPACE_WRAPPER", "CARGO_PROFILE_RELEASE_LABEL",
                     "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS", "CARGO_INCREMENTAL", "MACOSX_DEPLOYMENT_TARGET"):
            for value in ("override", {"value": "override", "force": True}):
                with self.subTest(name=name, value=value):
                    self.assertEqual(list(conflicts({"env": {name: value}})), [f"env.{name}"])

    def test_report_keys_without_values(self):
        config = {
            "profile": {"release": {"package": {"sidereon-c": {"opt-level": "secret"}},
                                    "build-override": {"debug": True}}},
            "target": {'cfg(target_os = "linux")': {"linker": "secret"},
                       "aarch64-apple-darwin": {"library": {"rustc-cfg": ["secret"]}, "empty": {}}},
            "env": {"RUSTFLAGS": {"value": "secret"}},
            "unstable": {"build-std-features": ["secret"]},
            "source": {"crates-io": {"replace-with": "secret"}},
            "patch": {"crates-io": {"sidereon": {"path": "secret"}}},
            "paths": ["secret"],
            "resolver": {"lockfile-path": "secret"},
            "alias": {"zigbuild": "secret"},
        }
        check = subprocess.run([sys.executable, Path(__file__).with_name("check_archive_config.py")],
                               input=json.dumps(config), text=True, capture_output=True)
        self.assertNotEqual(check.returncode, 0)
        self.assertNotIn("secret", check.stdout + check.stderr)
        for key in ("profile.release.package.sidereon-c.opt-level", "profile.release.build-override.debug",
                    'target.cfg(target_os = "linux").linker', "target.aarch64-apple-darwin.library.rustc-cfg",
                    "target.aarch64-apple-darwin.empty", "env.RUSTFLAGS", "unstable.build-std-features",
                    "source.crates-io.replace-with",
                    "patch.crates-io.sidereon.path", "paths", "resolver.lockfile-path", "alias.zigbuild"):
            self.assertIn(f"conflicting Cargo setting {key}\n", check.stderr)

    def test_overridden_and_unrelated_settings(self):
        config = {
            "build": {"incremental": True, "rustflags": ["-Copt-level=0"], "target-dir": "other",
                      "build-dir": "cache", "jobs": 1, "target": "other", "rustc": "other"},
            "target": {"aarch64-apple-darwin": {"rustflags": ["-Copt-level=0"], "runner": "runner"}},
            "profile": {"dev": {"debug": True}},
            "net": {"offline": True},
        }
        self.assertEqual(list(conflicts(config)), [])
