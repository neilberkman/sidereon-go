// Package enginefiles finds the interface folder of the pinned Sidereon engine:
// its list of features and its shared test cases.
package enginefiles

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// DirVariable names the environment variable with the folder of the crate
// sidereon-core. When it is set, nothing is downloaded.
const DirVariable = "SIDEREON_CORE_DIR"

const (
	refFile        = "internal/native/lib/sidereon-c.ref"
	registrySource = "registry+https://github.com/rust-lang/crates.io-index"
	maximumBytes   = 256 << 20
)

// Source names the servers and the cache folder. The tests replace them.
type Source struct {
	// LockURL is the address of Cargo.lock with %s for the revision.
	LockURL string
	// CrateURL is the address of the crate with %[1]s for the version.
	CrateURL string
	// CacheDir holds the unpacked files.
	CacheDir string
}

// DefaultSource returns the public servers and the cache folder of the user.
func DefaultSource() (Source, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return Source{}, fmt.Errorf("cache folder: %w", err)
	}
	return Source{
		LockURL:  "https://raw.githubusercontent.com/neilberkman/sidereon-c/%s/Cargo.lock",
		CrateURL: "https://static.crates.io/crates/sidereon-core/sidereon-core-%[1]s.crate",
		CacheDir: filepath.Join(cache, "sidereon-go"),
	}, nil
}

// Dir returns the interface folder of the engine that the module at root uses.
// The folder of the crate in SIDEREON_CORE_DIR comes first. Otherwise the crate
// is downloaded once, checked against the checksum in the Cargo.lock of the
// pinned C revision, and kept in the cache folder. Later calls for the same
// revision need no network.
func Dir(root string) (string, error) {
	if crate := os.Getenv(DirVariable); crate != "" {
		return interfaceDir(crate, DirVariable)
	}
	source, err := DefaultSource()
	if err != nil {
		return "", err
	}
	return source.Dir(root)
}

// Dir returns the interface folder of the pinned crate from the cache folder,
// and downloads the crate when it is not there.
func (s Source) Dir(root string) (string, error) {
	ref, err := readRef(filepath.Join(root, filepath.FromSlash(refFile)))
	if err != nil {
		return "", err
	}
	pin := filepath.Join(s.CacheDir, "sidereon-c-"+ref+".txt")
	version, checksum, known := readPin(pin)
	if !known {
		lock, err := download(fmt.Sprintf(s.LockURL, ref))
		if err != nil {
			return "", err
		}
		version, checksum, err = lockedCrate(string(lock))
		if err != nil {
			return "", fmt.Errorf("reading Cargo.lock of sidereon-c %s: %w", ref, err)
		}
	}
	name := "sidereon-core-" + version
	target := filepath.Join(s.CacheDir, name+"-"+checksum)
	if _, err := os.Stat(target); errors.Is(err, fs.ErrNotExist) {
		crate, err := download(fmt.Sprintf(s.CrateURL, version))
		if err != nil {
			return "", err
		}
		if sum := sha256.Sum256(crate); hex.EncodeToString(sum[:]) != checksum {
			return "", fmt.Errorf("%s has the SHA-256 %x, Cargo.lock states %s", name, sum, checksum)
		}
		if err := unpack(crate, name, target); err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
	} else if err != nil {
		return "", err
	}
	if !known {
		if err := writePin(pin, version, checksum); err != nil {
			return "", err
		}
	}
	return interfaceDir(target, name)
}

// readPin reads the version and the checksum of the crate that a C revision
// uses. A missing or damaged file counts as not known.
func readPin(file string) (version, checksum string, known bool) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", "", false
	}
	version, checksum, _ = strings.Cut(strings.TrimSpace(string(content)), " ")
	return version, checksum, versionPattern.MatchString(version) && checksumPattern.MatchString(checksum)
}

// writePin gives the file its name last, so that a file with this name is complete.
func writePin(file, version, checksum string) (err error) {
	work, err := os.CreateTemp(filepath.Dir(file), "pin-")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(work.Name()))
		}
	}()
	_, err = fmt.Fprintf(work, "%s %s\n", version, checksum)
	if err = errors.Join(err, work.Close()); err != nil {
		return err
	}
	return os.Rename(work.Name(), file)
}

func interfaceDir(crate, origin string) (string, error) {
	dir := filepath.Join(crate, "interface")
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("%s has no interface folder: %w", origin, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a folder", dir)
	}
	return dir, nil
}

var refPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func readRef(file string) (string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	ref := ""
	for line := range strings.Lines(string(content)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if ref != "" {
			return "", fmt.Errorf("%s has more than one revision", file)
		}
		ref = line
	}
	if !refPattern.MatchString(ref) {
		return "", fmt.Errorf("%s has no usable revision: %q", file, ref)
	}
	return ref, nil
}

var (
	versionPattern  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)
	checksumPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// lockedCrate reads version and checksum of sidereon-core from a Cargo.lock.
func lockedCrate(lock string) (version, checksum string, err error) {
	found := 0
	for _, block := range strings.Split(strings.ReplaceAll(lock, "\r\n", "\n"), "[[package]]")[1:] {
		fields := map[string]string{}
		for line := range strings.Lines(block) {
			if key, value, ok := strings.Cut(strings.TrimSpace(line), " = "); ok {
				fields[key] = strings.Trim(value, `"`)
			}
		}
		if fields["name"] != "sidereon-core" {
			continue
		}
		found++
		if fields["source"] != registrySource {
			return "", "", fmt.Errorf("sidereon-core comes from %q, not from crates.io; set %s to the folder of the crate", fields["source"], DirVariable)
		}
		version, checksum = fields["version"], fields["checksum"]
	}
	if found != 1 {
		return "", "", fmt.Errorf("%d entries for sidereon-core, want one", found)
	}
	if !versionPattern.MatchString(version) || !checksumPattern.MatchString(checksum) {
		return "", "", fmt.Errorf("sidereon-core has the version %q and the checksum %q", version, checksum)
	}
	return version, checksum, nil
}

func download(address string) (content []byte, err error) {
	client := http.Client{Timeout: 5 * time.Minute}
	response, err := client.Get(address)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", address, response.Status)
	}
	content, err = io.ReadAll(io.LimitReader(response.Body, maximumBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if len(content) > maximumBytes {
		return nil, fmt.Errorf("%s has more than %d bytes", address, maximumBytes)
	}
	return content, nil
}

// unpack writes the interface folder of the crate to target. The folder gets its
// name last, so that a folder with this name is complete.
func unpack(crate []byte, name, target string) (err error) {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(target), "unpack-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()
	compressed, err := gzip.NewReader(bytes.NewReader(crate))
	if err != nil {
		return err
	}
	archive := tar.NewReader(io.LimitReader(compressed, maximumBytes))
	prefix := name + "/interface/"
	complete := filepath.Join(work, "crate")
	if err := os.Mkdir(complete, 0o755); err != nil {
		return err
	}
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg || !strings.HasPrefix(header.Name, prefix) {
			continue
		}
		relative := strings.TrimPrefix(header.Name, name+"/")
		if path.Clean(relative) != relative || !filepath.IsLocal(filepath.FromSlash(relative)) {
			return fmt.Errorf("unusable file name %q", header.Name)
		}
		file := filepath.Join(complete, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		content, err := io.ReadAll(archive)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file, content, 0o644); err != nil {
			return err
		}
	}
	if err := os.Rename(complete, target); err != nil {
		// Another process can have finished first with the same files.
		if _, statErr := os.Stat(target); statErr != nil {
			return err
		}
	}
	return nil
}
