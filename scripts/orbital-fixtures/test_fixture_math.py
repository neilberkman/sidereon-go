import hashlib
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from fixture_math import run_fixture


class FixtureMathTests(unittest.TestCase):
    def test_wrong_library(self):
        with tempfile.TemporaryDirectory() as directory:
            libm = Path(directory) / "libm.so.6"
            libm.write_bytes(b"different math library")
            with (patch("platform.system", return_value="Linux"),
                  patch("platform.machine", return_value="aarch64"),
                  patch("subprocess.check_output", return_value=f"libm.so.6 => {libm} (0x1)\n") as run):
                with self.assertRaisesRegex(ValueError, "glibc libm SHA-256"):
                    run_fixture("fixture")
                run.assert_called_once()

    def test_verified_library_is_preloaded_and_recorded(self):
        with tempfile.TemporaryDirectory() as directory:
            libm = Path(directory) / "libm.so.6"
            libm.write_bytes(b"pinned math library")
            digest = hashlib.sha256(libm.read_bytes()).hexdigest()
            with (patch("platform.system", return_value="Linux"),
                  patch("platform.machine", return_value="aarch64"),
                  patch("fixture_math.LIBM_SHA256", digest),
                  patch.dict(os.environ, {"LD_PRELOAD": "another.so", "GLIBC_TUNABLES": "other"}),
                  patch("subprocess.check_output", side_effect=[
                      f"libm.so.6 => {libm} (0x1)\n", b'{\n  "bits": "0x3ff0000000000000"\n}\n',
                  ]) as run):
                result = run_fixture("fixture", "--reference-models")
            self.assertNotIn("LD_PRELOAD", run.call_args_list[0].kwargs["env"])
            self.assertNotIn("GLIBC_TUNABLES", run.call_args.kwargs["env"])
            self.assertEqual(str(libm), run.call_args.kwargs["env"]["LD_PRELOAD"])
            self.assertEqual(["fixture", "--reference-models"], run.call_args.args[0])
            self.assertIn(f'"math_library": "linux-aarch64:glibc-libm@sha256:{digest}"'.encode(), result)
            self.assertIn(b'"bits": "0x3ff0000000000000"', result)
