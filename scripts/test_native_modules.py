import hashlib
import json
import os
import shutil
import subprocess
import tempfile
import unittest
import zipfile
from pathlib import Path

from native_modules import MAIN, PLATFORMS, ROOT, archive_name, check, module, write_metadata


class NativeModulesTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = root = Path(directory.name)
        for file in ("LICENSE", "THIRD-PARTY-NOTICES.md", "go.mod", "go.work"):
            shutil.copyfile(ROOT / file, root / file)
        for directory in ("LICENSES", "third_party_source"):
            shutil.copytree(ROOT / directory, root / directory)
        rows = []
        for platform in PLATFORMS:
            folder = Path("native", platform)
            (root / folder).mkdir(parents=True)
            for file in ("go.mod", "doc.go", "link.go"):
                shutil.copyfile(ROOT / folder / file, root / folder / file)
            archive = archive_name(platform)
            data = platform.encode()
            (root / folder / archive).write_bytes(data)
            rows.append(f"{hashlib.sha256(data).hexdigest()}\t{len(data)}\t{platform}/{archive}\ttarget\tlibc\tref\tcommit")
        manifest = root / "internal/native/lib/manifest.sha256"
        manifest.parent.mkdir(parents=True)
        manifest.write_text("\n".join(rows) + "\n")
        self.version = "4.987.6"
        write_metadata(root, self.version)
        check(root, self.version, write=True)

    def test_module_set(self):
        check(self.root, self.version)
        for path, old, new in (
            ("go.mod", self.version, "4.0.0"),
            ("go.mod", "retract", "replace example.org/lib => ./lib\nretract"),
            ("go.work", "./native", "./missing"),
            ("native/darwin-amd64/go.mod", "amd64", "arm64"),
            ("native/darwin-arm64/go.mod", self.version, "4.0.0"),
            ("native/darwin-arm64/go.mod", f"require {MAIN} v{self.version}\n", ""),
            ("native/darwin-arm64/doc.go", self.version, "4.0.0"),
            ("native/linux-arm64-musl/LICENSE", "MIT", "missing"),
            ("native/linux-arm64-musl/LICENSES/Apache-2.0.txt", "Apache", "missing"),
            ("native/linux-arm64-glibc/third_party_source/tides/mod.rs", "IERS", "missing"),
            ("native/windows-amd64-gnu/THIRD-PARTY-NOTICES.md", "Sidereon", "missing"),
        ):
            with self.subTest(path=path):
                file = self.root / path
                text = file.read_text()
                self.assertIn(old, text)
                file.write_text(text.replace(old, new, 1))
                with self.assertRaises(ValueError):
                    check(self.root, self.version, preview=True)
                file.write_text(text)

    def test_symbolic_links(self):
        platform = self.root / "native" / PLATFORMS[0]
        for path in (self.root / "native", platform, platform / "LICENSES",
                     platform / "third_party_source/tides/mod.rs", platform / archive_name(PLATFORMS[0])):
            with self.subTest(path=path):
                target = self.root / "original"
                path.rename(target)
                path.symlink_to(target)
                try:
                    for operation in (check, write_metadata):
                        with self.assertRaisesRegex(ValueError, "symbolic link"):
                            operation(self.root, self.version)
                finally:
                    path.unlink()
                    target.rename(path)

    def test_checksums_cover_the_complete_module(self):
        path = self.root / "go.sum"
        before = path.read_text()
        self.assertEqual(len(before.splitlines()), 14)
        folder = self.root / "native" / PLATFORMS[0]
        link = folder / "link.go"
        link.write_text(link.read_text() + "\n")
        with self.assertRaisesRegex(ValueError, "go.sum"):
            check(self.root, self.version)
        check(self.root, self.version, write=True)
        after = path.read_text()
        self.assertNotEqual(before.splitlines()[0], after.splitlines()[0])
        self.assertEqual(before.splitlines()[1:], after.splitlines()[1:])
        (folder / archive_name(PLATFORMS[0])).write_bytes(b"wrong")
        with self.assertRaisesRegex(ValueError, "manifest"):
            check(self.root, self.version, write=True)
        self.assertEqual(after, path.read_text())

    def test_unexpected_archive(self):
        (self.root / "native" / PLATFORMS[0] / "other.a").write_bytes(b"extra")
        with self.assertRaisesRegex(ValueError, "unexpected"):
            check(self.root, self.version, write=True)

    def test_version_selection(self):
        # Exercise the generated go.mod files with small, importable packages.
        # The vendored consumer separately compiles the full archives.
        proxy = self.root / "proxy"
        consumer = self.root / "consumer"
        consumer.mkdir()
        (consumer / "go.mod").write_text("module example.org/app\n\ngo 1.24\n")
        (consumer / "app.go").write_text(f'package app\nimport _ "{MAIN}"\n')
        native = [module(p) for p in PLATFORMS]
        imports = "".join(f'import _ "{name}"\n' for name in native)
        env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOPRIVATE="",
                   GONOPROXY="", GOPROXY=proxy.as_uri(), GOSUMDB="off", GOMODCACHE=str(self.root / "cache"))

        def go(*args):
            result = subprocess.run(["go", *args], cwd=consumer, env=env, text=True, capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            return result.stdout

        self.addCleanup(go, "clean", "-modcache")

        def add_to_proxy(version, names):
            write_metadata(self.root, version)
            for name in names:
                dest = proxy / name / "@v"
                dest.mkdir(parents=True, exist_ok=True)
                directory = self.root if name == MAIN else self.root / "native" / name.split("/")[-2]
                v = "v" + version
                info = {"Version": v, "Time": "2000-01-01T00:00:00Z"}
                (dest / f"{v}.info").write_text(json.dumps(info))
                shutil.copyfile(directory / "go.mod", dest / f"{v}.mod")
                with (dest / "list").open("a") as versions:
                    versions.write(v + "\n")
                with zipfile.ZipFile(dest / f"{v}.zip", "w") as z:
                    z.write(directory / "go.mod", f"{name}@{v}/go.mod")
                    z.writestr(f"{name}@{v}/doc.go", "package archive\n" + (imports if name == MAIN else ""))

        def select(version, *args):
            go("get", *args)
            go("mod", "tidy")
            selected = go("list", "-m", "all").splitlines()
            self.assertCountEqual(selected, ["example.org/app"] + [f"{name} v{version}" for name in [MAIN, *native]])

        base, patch, minor = "4.987.0", "4.987.1", "4.988.0"
        add_to_proxy(base, [MAIN, *native])
        select(base, f"{MAIN}@v{base}")
        add_to_proxy(patch, native[:1])
        add_to_proxy(minor, native[:1])
        select(base, "-u=patch")
        select(base, "-u", "./...")
        select(base, f"{MAIN}@latest")
        add_to_proxy(patch, [MAIN, *native[1:]])
        add_to_proxy(minor, [MAIN, *native[1:]])
        select(patch, "-u=patch")
        select(minor, "-u", "./...")
        select(base, f"{MAIN}@v{base}")
