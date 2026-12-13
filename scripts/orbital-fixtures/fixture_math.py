"""Run fixture executables with the pinned reference math library."""

import hashlib
import os
import platform
import subprocess
from pathlib import Path


# glibc 2.44-2.fc45 for AArch64.
LIBM_SHA256 = "9f289abe6574516159267b261ee619a1952320c3b6a8fd152c3edc874c4c929a"


def run_fixture(binary, *args):
    if (platform.system(), platform.machine()) != ("Linux", "aarch64"):
        raise ValueError("fixture generation requires Linux AArch64 glibc")

    env = {key: value for key, value in os.environ.items()
           if not key.startswith("LD_") and key != "GLIBC_TUNABLES"}
    env["LC_ALL"] = "C"
    dependencies = subprocess.check_output(["ldd", binary], env=env, text=True)
    libm, = [Path(fields[2]).resolve(strict=True)
             for line in dependencies.splitlines() if (fields := line.split())[:2] == ["libm.so.6", "=>"]]
    with libm.open("rb") as file:
        digest = hashlib.file_digest(file, "sha256").hexdigest()
    if digest != LIBM_SHA256:
        raise ValueError(f"glibc libm SHA-256 must be {LIBM_SHA256}, got {digest}")

    output = subprocess.check_output([binary, *args], env=env | {"LD_PRELOAD": str(libm)})
    if not output.startswith(b"{\n"):
        raise ValueError("expected a formatted JSON fixture object")
    # Preserve the generator's exact decimal and hexadecimal representations.
    source = f'  "math_library": "linux-aarch64:glibc-libm@sha256:{digest}",\n'
    return output[:2] + source.encode("ascii") + output[2:]
