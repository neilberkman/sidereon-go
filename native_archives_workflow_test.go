package sidereon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func extractWorkflowResolveScripts(t *testing.T, workflow string) (archivesScript, reproduceScript string) {
	t.Helper()
	lines := strings.Split(workflow, "\n")
	var scripts []string
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "SIDEREON_RELEASE_VERSION:" || strings.Contains(lines[i], "SIDEREON_RELEASE_VERSION: ") {
			t.Fatalf("native-archives.yml hardcodes SIDEREON_RELEASE_VERSION at line %d: %s", i+1, lines[i])
		}
		if strings.TrimSpace(lines[i]) != "- name: Resolve release version" {
			continue
		}
		for i < len(lines) && strings.TrimSpace(lines[i]) != "run: |" {
			i++
		}
		if i >= len(lines) {
			t.Fatal("Resolve release version step has no run block")
		}
		i++
		var body []string
		for i < len(lines) {
			line := lines[i]
			if line != "" && !strings.HasPrefix(line, "          ") {
				break
			}
			body = append(body, strings.TrimPrefix(line, "          "))
			i++
		}
		scripts = append(scripts, strings.Join(body, "\n"))
	}
	if len(scripts) != 2 {
		t.Fatalf("found %d Resolve release version steps, want 2 (archives and reproduce)", len(scripts))
	}
	return scripts[0], scripts[1]
}

func runWorkflowResolveScript(t *testing.T, script, requestedRef, manifestVersion, cRef, headerVersion string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for _, rel := range []string{"internal/native/lib", "internal/native/include"} {
		if err := os.MkdirAll(filepath.Join(dir, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	manifest := "# sidereon-go static archive manifest\n# manifest_version=1\n# release_target=" + manifestVersion + "\n"
	if err := os.WriteFile(filepath.Join(dir, "internal/native/lib/manifest.sha256"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	refBody := "# Public C source version.\n" + cRef + "\n"
	if err := os.WriteFile(filepath.Join(dir, "internal/native/lib/sidereon-c.ref"), []byte(refBody), 0o644); err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(headerVersion, ".")
	if len(parts) != 3 {
		t.Fatalf("header version %q must have three parts", headerVersion)
	}
	header := fmt.Sprintf(
		"#define SIDEREON_VERSION_MAJOR %s\n#define SIDEREON_VERSION_MINOR %s\n#define SIDEREON_VERSION_PATCH %s\n#define SIDEREON_VERSION_STRING %q\n",
		parts[0], parts[1], parts[2], headerVersion,
	)
	if err := os.WriteFile(filepath.Join(dir, "internal/native/include/sidereon.h"), []byte(header), 0o644); err != nil {
		t.Fatal(err)
	}
	envFile := filepath.Join(dir, "github_env")
	if err := os.WriteFile(envFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "REQUESTED_REF="+requestedRef, "GITHUB_ENV="+envFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), err
	}
	gotEnv, readErr := os.ReadFile(envFile)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return strings.TrimSpace(string(gotEnv)), nil
}

func TestNativeArchivesWorkflowResolvesCheckedOutVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell workflow test requires bash")
	}
	raw, err := os.ReadFile(filepath.Join(".github", "workflows", "native-archives.yml"))
	if err != nil {
		t.Fatal(err)
	}
	archivesScript, reproduceScript := extractWorkflowResolveScripts(t, string(raw))
	const commitRef = "648efa9b7792b987728b3820e7552b2fbbdd96ac"

	validArchives := []struct {
		name            string
		requestedRef    string
		manifestVersion string
		cRef            string
		headerVersion   string
		wantEnv         string
	}{
		{"v4.3.0 commit-pinned tag", "v4.3.0", "4.3.0", commitRef, "4.3.0", "SIDEREON_RELEASE_VERSION=4.3.0"},
		{"v4.3.0 fully qualified tag ref", "refs/tags/v4.3.0", "4.3.0", commitRef, "4.3.0", "SIDEREON_RELEASE_VERSION=4.3.0"},
		{"v4.4.0 tagged release", "v4.4.0", "4.4.0", "v4.4.0", "4.4.0", "SIDEREON_RELEASE_VERSION=4.4.0"},
		{"release branch before archive refresh", "release/4.5.0", "4.4.0", "v4.5.0", "4.5.0", "SIDEREON_RELEASE_VERSION=4.5.0"},
		{"v4.5.0 after archive refresh", "v4.5.0", "4.5.0", "v4.5.0", "4.5.0", "SIDEREON_RELEASE_VERSION=4.5.0"},
	}
	for _, tc := range validArchives {
		t.Run("archives/"+tc.name, func(t *testing.T) {
			got, err := runWorkflowResolveScript(t, archivesScript, tc.requestedRef, tc.manifestVersion, tc.cRef, tc.headerVersion)
			if err != nil {
				t.Fatalf("unexpected failure: %v (%s)", err, got)
			}
			if got != tc.wantEnv {
				t.Fatalf("GITHUB_ENV = %q, want %q", got, tc.wantEnv)
			}
		})
	}

	invalidArchives := []struct {
		name            string
		requestedRef    string
		manifestVersion string
		cRef            string
		headerVersion   string
	}{
		{"commit-pinned tag disagrees with manifest", "v4.3.0", "4.4.0", commitRef, "4.3.0"},
		{"fully qualified tag disagrees with manifest", "refs/tags/v4.3.0", "4.4.0", commitRef, "4.3.0"},
		{"commit-pinned manifest disagrees with header", "release/4.3.0", "4.4.0", commitRef, "4.3.0"},
		{"release C ref disagrees with stale header", "release/4.5.0", "4.4.0", "v4.5.0", "4.4.0"},
		{"requested tag disagrees with C ref", "v4.4.0", "4.5.0", "v4.5.0", "4.5.0"},
		{"requested tag disagrees with stale manifest", "v4.5.0", "4.4.0", "v4.5.0", "4.5.0"},
		{"missing manifest release_target", "v4.3.0", "", commitRef, "4.3.0"},
	}
	for _, tc := range invalidArchives {
		t.Run("archives/reject/"+tc.name, func(t *testing.T) {
			if out, err := runWorkflowResolveScript(t, archivesScript, tc.requestedRef, tc.manifestVersion, tc.cRef, tc.headerVersion); err == nil {
				t.Fatalf("expected mismatch failure, succeeded with %q", out)
			}
		})
	}

	validReproduce := []struct {
		name            string
		requestedRef    string
		manifestVersion string
		cRef            string
		headerVersion   string
		wantEnv         string
	}{
		{"v4.3.0 reproduction", "v4.3.0", "4.3.0", commitRef, "4.3.0", "SIDEREON_RELEASE_VERSION=4.3.0"},
		{"v4.3.0 fully qualified reproduction", "refs/tags/v4.3.0", "4.3.0", commitRef, "4.3.0", "SIDEREON_RELEASE_VERSION=4.3.0"},
		{"v4.4.0 reproduction", "v4.4.0", "4.4.0", "v4.4.0", "4.4.0", "SIDEREON_RELEASE_VERSION=4.4.0"},
		{"v4.5.0 reproduction", "v4.5.0", "4.5.0", "v4.5.0", "4.5.0", "SIDEREON_RELEASE_VERSION=4.5.0"},
	}
	for _, tc := range validReproduce {
		t.Run("reproduce/"+tc.name, func(t *testing.T) {
			got, err := runWorkflowResolveScript(t, reproduceScript, tc.requestedRef, tc.manifestVersion, tc.cRef, tc.headerVersion)
			if err != nil {
				t.Fatalf("unexpected failure: %v (%s)", err, got)
			}
			if got != tc.wantEnv {
				t.Fatalf("GITHUB_ENV = %q, want %q", got, tc.wantEnv)
			}
		})
	}

	invalidReproduce := []struct {
		name            string
		requestedRef    string
		manifestVersion string
		cRef            string
		headerVersion   string
	}{
		{"stale manifest on release branch", "release/4.5.0", "4.4.0", "v4.5.0", "4.5.0"},
		{"manifest disagrees with requested tag", "v4.3.0", "4.4.0", commitRef, "4.3.0"},
		{"manifest disagrees with header", "main", "4.5.0", "v4.5.0", "4.4.0"},
	}
	for _, tc := range invalidReproduce {
		t.Run("reproduce/reject/"+tc.name, func(t *testing.T) {
			if out, err := runWorkflowResolveScript(t, reproduceScript, tc.requestedRef, tc.manifestVersion, tc.cRef, tc.headerVersion); err == nil {
				t.Fatalf("expected mismatch failure, succeeded with %q", out)
			}
		})
	}
}
