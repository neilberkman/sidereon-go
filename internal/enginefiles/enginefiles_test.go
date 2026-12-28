package enginefiles

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func crateArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	archive := tar.NewWriter(compressed)
	for name, content := range files {
		if err := archive.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func lockFile(source, version, checksum string) string {
	return fmt.Sprintf("version = 4\n\n[[package]]\nname = \"serde\"\nversion = \"1.0.0\"\n\n[[package]]\nname = \"sidereon-core\"\nversion = %q\nsource = %q\nchecksum = %q\n", version, source, checksum)
}

func moduleRoot(t *testing.T, ref string) string {
	t.Helper()
	root := t.TempDir()
	file := filepath.Join(root, filepath.FromSlash(refFile))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(ref), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestDirDownloadsThePinnedCrateOnce(t *testing.T) {
	crate := crateArchive(t, map[string]string{
		"sidereon-core-9.8.7/interface/features.tsv":     "list",
		"sidereon-core-9.8.7/interface/cases/a/one.json": "{}",
		"sidereon-core-9.8.7/src/lib.rs":                 "code",
	})
	good := fmt.Sprintf("%x", sha256.Sum256(crate))
	lock, locks, crates := lockFile(registrySource, "9.8.7", good), 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v9.8.7/Cargo.lock":
			locks++
			_, _ = w.Write([]byte(lock))
		case "/9.8.7.crate":
			crates++
			_, _ = w.Write(crate)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	source := Source{LockURL: server.URL + "/%s/Cargo.lock", CrateURL: server.URL + "/%[1]s.crate", CacheDir: t.TempDir()}
	root := moduleRoot(t, "# revision\nv9.8.7\n")
	for range 2 {
		dir, err := source.Dir(root)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]string{"features.tsv": "list", "cases/a/one.json": "{}"} {
			if content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name))); err != nil || string(content) != want {
				t.Fatalf("%s = %q, %v", name, content, err)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "..", "src")); err == nil {
			t.Fatal("the sources of the crate were unpacked")
		}
	}
	if locks != 1 || crates != 1 {
		t.Fatalf("Cargo.lock was downloaded %d times, the crate %d times", locks, crates)
	}
	pin := filepath.Join(source.CacheDir, "sidereon-c-v9.8.7.txt")
	if err := os.WriteFile(pin, []byte("9.8.7 damaged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := source.Dir(root); err != nil || locks != 2 || crates != 1 {
		t.Fatalf("after a damaged file: %v, Cargo.lock %d times, the crate %d times", err, locks, crates)
	}
	offline := source
	offline.LockURL, offline.CrateURL = "http://127.0.0.1:0/%s", "http://127.0.0.1:0/%[1]s"
	if _, err := offline.Dir(root); err != nil {
		t.Fatalf("without a server: %v", err)
	}

	for name, test := range map[string]struct{ lock, ref, message string }{
		"checksum":         {lockFile(registrySource, "9.8.7", strings.Repeat("0", 64)), "v9.8.7", "SHA-256"},
		"missing crate":    {lockFile(registrySource, "9.8.6", good), "v9.8.7", "404"},
		"missing revision": {lock, "v1.0.0", "404"},
		"other source":     {lockFile("git+https://example.org/x", "9.8.7", good), "v9.8.7", DirVariable},
		"no entry":         {"version = 4\n", "v9.8.7", "0 entries"},
		"no checksum":      {lockFile(registrySource, "9.8.7", ""), "v9.8.7", "checksum"},
		"no revision":      {lock, "# none\n", "no usable revision"},
		"two revisions":    {lock, "a\nb\n", "more than one"},
	} {
		lock = test.lock
		source.CacheDir = t.TempDir()
		if dir, err := source.Dir(moduleRoot(t, test.ref)); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%s: folder %q, error %v, want %q", name, dir, err, test.message)
		}
	}
}

func TestDirRefusesUnusableCrates(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no interface folder": {"sidereon-core-1.0.0/src/lib.rs": "x"},
		"name outside":        {"sidereon-core-1.0.0/interface/../../../x": "x"},
	} {
		target := filepath.Join(t.TempDir(), "crate")
		err := unpack(crateArchive(t, files), "sidereon-core-1.0.0", target)
		if err == nil {
			_, err = interfaceDir(target, "crate")
		}
		if err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestDirTakesTheStatedFolder(t *testing.T) {
	crate := t.TempDir()
	t.Setenv(DirVariable, crate)
	if _, err := Dir("unused"); err == nil || !strings.Contains(err.Error(), DirVariable) {
		t.Fatalf("folder without interface: %v", err)
	}
	if err := os.Mkdir(filepath.Join(crate, "interface"), 0o755); err != nil {
		t.Fatal(err)
	}
	if dir, err := Dir("unused"); err != nil || dir != filepath.Join(crate, "interface") {
		t.Fatalf("folder = %q, %v", dir, err)
	}
}
