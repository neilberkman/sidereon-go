package sidereon

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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
	if err := os.MkdirAll(filepath.Join(dir, "internal/native/lib"), 0o755); err != nil {
		t.Fatal(err)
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
	if err := os.WriteFile(filepath.Join(dir, "internal/native/sidereon.h"), []byte(header), 0o644); err != nil {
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

func extractJobRunsOn(t *testing.T, workflow, jobName string) string {
	t.Helper()
	lines := strings.Split(workflow, "\n")
	inJobs := false
	inTargetJob := false
	for _, line := range lines {
		if line == "jobs:" {
			inJobs = true
			continue
		}
		if !inJobs {
			continue
		}
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") && strings.HasSuffix(strings.TrimSpace(line), ":") {
			name := strings.TrimSuffix(strings.TrimSpace(line), ":")
			inTargetJob = name == jobName
			continue
		}
		if inTargetJob && strings.HasPrefix(line, "    runs-on:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "    runs-on:"))
		}
	}
	t.Fatalf("job %q has no runs-on entry", jobName)
	return ""
}

// evalGHAExpr evaluates the subset of GitHub Actions expression syntax used in
// runs-on declarations (string literals, dotted context paths, ==, &&, ||,
// grouping parentheses, and fromJSON).
func evalGHAExpr(t *testing.T, raw string, ctx map[string]string) any {
	t.Helper()
	expr := strings.TrimSpace(raw)
	if !strings.HasPrefix(expr, "${{") || !strings.HasSuffix(expr, "}}") {
		return expr
	}
	expr = strings.TrimSpace(expr[3 : len(expr)-2])
	p := &ghaExprParser{src: expr, ctx: ctx, t: t}
	val := p.parseOr()
	p.skipSpace()
	if p.pos != len(p.src) {
		t.Fatalf("unexpected trailing expression tokens at %q in %q", p.src[p.pos:], raw)
	}
	return val
}

type ghaExprParser struct {
	src string
	pos int
	ctx map[string]string
	t   *testing.T
}

func (p *ghaExprParser) skipSpace() {
	for p.pos < len(p.src) && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t' || p.src[p.pos] == '\n') {
		p.pos++
	}
}

func (p *ghaExprParser) consume(tok string) bool {
	p.skipSpace()
	if strings.HasPrefix(p.src[p.pos:], tok) {
		p.pos += len(tok)
		return true
	}
	return false
}

func ghaTruthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x != ""
	case []any:
		return true
	default:
		return x != nil
	}
}

func (p *ghaExprParser) parseOr() any {
	left := p.parseAnd()
	for p.consume("||") {
		right := p.parseAnd()
		if !ghaTruthy(left) {
			left = right
		}
	}
	return left
}

func (p *ghaExprParser) parseAnd() any {
	left := p.parseEq()
	for p.consume("&&") {
		right := p.parseEq()
		if ghaTruthy(left) {
			left = right
		}
	}
	return left
}

func (p *ghaExprParser) parseEq() any {
	left := p.parsePrimary()
	if p.consume("==") {
		right := p.parsePrimary()
		return fmt.Sprint(left) == fmt.Sprint(right)
	}
	return left
}

func (p *ghaExprParser) parsePrimary() any {
	p.skipSpace()
	if p.consume("(") {
		val := p.parseOr()
		if !p.consume(")") {
			p.t.Fatalf("unclosed '(' in expression %q", p.src)
		}
		return val
	}
	if p.pos < len(p.src) && p.src[p.pos] == '\'' {
		return p.parseString()
	}
	start := p.pos
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '.' || c == '-' {
			p.pos++
			continue
		}
		break
	}
	ident := p.src[start:p.pos]
	if ident == "" {
		p.t.Fatalf("expected token at %q in %q", p.src[p.pos:], p.src)
	}
	if ident == "fromJSON" {
		if !p.consume("(") {
			p.t.Fatalf("expected '(' after fromJSON in %q", p.src)
		}
		arg := p.parseOr()
		if !p.consume(")") {
			p.t.Fatalf("expected ')' after fromJSON argument in %q", p.src)
		}
		s, ok := arg.(string)
		if !ok {
			p.t.Fatalf("fromJSON argument must be string, got %T", arg)
		}
		var out any
		if err := json.Unmarshal([]byte(s), &out); err != nil {
			p.t.Fatalf("fromJSON(%q) failed: %v", s, err)
		}
		return out
	}
	return p.ctx[ident]
}

func (p *ghaExprParser) parseString() string {
	p.pos++ // opening quote
	var b strings.Builder
	for p.pos < len(p.src) {
		if p.src[p.pos] == '\'' {
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '\'' {
				b.WriteByte('\'')
				p.pos += 2
				continue
			}
			p.pos++
			return b.String()
		}
		b.WriteByte(p.src[p.pos])
		p.pos++
	}
	p.t.Fatalf("unterminated string literal in %q", p.src)
	return ""
}

func TestWorkflowRunnerSelectionAndHygiene(t *testing.T) {
	nativeRaw, err := os.ReadFile(filepath.Join(".github", "workflows", "native-archives.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ciRaw, err := os.ReadFile(filepath.Join(".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	// Windows checkouts can carry CRLF line endings; the line parsing below expects LF.
	nativeYML := strings.ReplaceAll(string(nativeRaw), "\r\n", "\n")
	ciYML := strings.ReplaceAll(string(ciRaw), "\r\n", "\n")

	wantSelfHosted := []any{"self-hosted", "sidereon-mini"}
	const repo = "neilberkman/sidereon-go"

	nativeCases := []struct {
		name     string
		event    string
		headRepo string
		want     any
	}{
		{"push", "push", "", wantSelfHosted},
		{"workflow_dispatch", "workflow_dispatch", "", wantSelfHosted},
		{"same-repo pull_request", "pull_request", repo, wantSelfHosted},
		{"fork pull_request", "pull_request", "contributor/sidereon-go", "macos-15"},
		{"deleted-fork pull_request", "pull_request", "", "macos-15"},
	}

	for _, job := range []string{"archives", "reproduce"} {
		expr := extractJobRunsOn(t, nativeYML, job)
		for _, tc := range nativeCases {
			t.Run("native-archives/"+job+"/"+tc.name, func(t *testing.T) {
				ctx := map[string]string{
					"github.event_name":                             tc.event,
					"github.repository":                             repo,
					"github.event.pull_request.head.repo.full_name": tc.headRepo,
				}
				got := evalGHAExpr(t, expr, ctx)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("runs-on = %#v, want %#v", got, tc.want)
				}
			})
		}
	}

	ciExpr := extractJobRunsOn(t, ciYML, "ordinary")
	ciCases := []struct {
		name     string
		os       string
		event    string
		headRepo string
		want     any
	}{
		{"macos-15 push", "macos-15", "push", "", wantSelfHosted},
		{"macos-15 workflow_dispatch", "macos-15", "workflow_dispatch", "", wantSelfHosted},
		{"macos-15 same-repo PR", "macos-15", "pull_request", repo, wantSelfHosted},
		{"macos-15 fork PR", "macos-15", "pull_request", "contributor/sidereon-go", "macos-15"},
		{"macos-15 deleted-fork PR", "macos-15", "pull_request", "", "macos-15"},
		{"macos-15-intel push", "macos-15-intel", "push", "", "macos-15-intel"},
		{"macos-15-intel workflow_dispatch", "macos-15-intel", "workflow_dispatch", "", "macos-15-intel"},
		{"macos-15-intel same-repo PR", "macos-15-intel", "pull_request", repo, "macos-15-intel"},
		{"macos-15-intel fork PR", "macos-15-intel", "pull_request", "contributor/sidereon-go", "macos-15-intel"},
		{"ubuntu-24.04 push", "ubuntu-24.04", "push", "", "ubuntu-24.04"},
		{"ubuntu-24.04 fork PR", "ubuntu-24.04", "pull_request", "contributor/sidereon-go", "ubuntu-24.04"},
	}
	for _, tc := range ciCases {
		t.Run("ci/ordinary/"+tc.name, func(t *testing.T) {
			ctx := map[string]string{
				"matrix.os":         tc.os,
				"github.event_name": tc.event,
				"github.repository": repo,
				"github.event.pull_request.head.repo.full_name": tc.headRepo,
			}
			got := evalGHAExpr(t, ciExpr, ctx)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("runs-on = %#v, want %#v", got, tc.want)
			}
		})
	}

	// Self-hosted hygiene checks: no sudo, no workspace-nested tool/build caches,
	// and explicit pre-checkout build-directory cleanup.
	for name, body := range map[string]string{"native-archives.yml": nativeYML, "ci.yml": ciYML} {
		if strings.Contains(body, "sudo ") || strings.Contains(body, "\tsudo") {
			t.Fatalf("%s must not require sudo", name)
		}
		if strings.Contains(body, "${{ github.workspace }}/.") {
			t.Fatalf("%s must place build/tool caches under runner.temp rather than github.workspace", name)
		}
		if !strings.Contains(body, "- name: Clean build directories") {
			t.Fatalf("%s must clean build directories before checkout", name)
		}
	}
}

func extractTopLevelConcurrency(t *testing.T, workflow string) (groupExpr, cancelExpr string) {
	t.Helper()
	lines := strings.Split(workflow, "\n")
	inConcurrency := false
	for _, line := range lines {
		if line == "concurrency:" {
			inConcurrency = true
			continue
		}
		if !inConcurrency {
			continue
		}
		if line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#") {
			break
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "group:") {
			groupExpr = strings.TrimSpace(strings.TrimPrefix(trimmed, "group:"))
		} else if strings.HasPrefix(trimmed, "cancel-in-progress:") {
			cancelExpr = strings.TrimSpace(strings.TrimPrefix(trimmed, "cancel-in-progress:"))
		}
	}
	if groupExpr == "" || cancelExpr == "" {
		t.Fatalf("missing top-level concurrency block (group=%q cancel=%q)", groupExpr, cancelExpr)
	}
	return groupExpr, cancelExpr
}

func evalGHATemplate(t *testing.T, tpl string, ctx map[string]string) string {
	t.Helper()
	var b strings.Builder
	rest := tpl
	for {
		start := strings.Index(rest, "${{")
		if start < 0 {
			b.WriteString(rest)
			return b.String()
		}
		b.WriteString(rest[:start])
		rest = rest[start:]
		end := strings.Index(rest, "}}")
		if end < 0 {
			t.Fatalf("unclosed expression in %q", tpl)
		}
		val := evalGHAExpr(t, rest[:end+2], ctx)
		_, _ = fmt.Fprint(&b, val)
		rest = rest[end+2:]
	}
}

func TestWorkflowConcurrency(t *testing.T) {
	const wantGroup = "ci-${{ github.workflow }}-${{ github.event_name }}-${{ github.event_name == 'workflow_dispatch' && github.run_id || github.ref }}"
	const wantCancel = "${{ github.event_name == 'pull_request' || (github.event_name == 'push' && github.ref == 'refs/heads/main') }}"
	for _, tc := range []struct {
		file     string
		workflow string
	}{
		{"ci.yml", "CI"},
		{"native-archives.yml", "Native archives"},
	} {
		raw, err := os.ReadFile(filepath.Join(".github", "workflows", tc.file))
		if err != nil {
			t.Fatal(err)
		}
		body := strings.ReplaceAll(string(raw), "\r\n", "\n")
		groupExpr, cancelExpr := extractTopLevelConcurrency(t, body)
		if groupExpr != wantGroup {
			t.Fatalf("%s concurrency group = %q, want %q", tc.file, groupExpr, wantGroup)
		}
		if cancelExpr != wantCancel {
			t.Fatalf("%s concurrency cancel-in-progress = %q, want %q", tc.file, cancelExpr, wantCancel)
		}
		cases := []struct {
			name       string
			event      string
			ref        string
			inputRef   string
			runID      string
			wantGroup  string
			wantCancel bool
		}{
			{"pull_request", "pull_request", "refs/pull/42/merge", "", "1001", "ci-" + tc.workflow + "-pull_request-refs/pull/42/merge", true},
			{"push main", "push", "refs/heads/main", "", "1002", "ci-" + tc.workflow + "-push-refs/heads/main", true},
			{"push feature branch", "push", "refs/heads/feat/4.7.0", "", "1003", "ci-" + tc.workflow + "-push-refs/heads/feat/4.7.0", false},
			{"push release tag", "push", "refs/tags/v4.7.0", "", "1004", "ci-" + tc.workflow + "-push-refs/tags/v4.7.0", false},
			{"workflow_call release tag", "workflow_call", "refs/tags/v4.7.0", "", "1005", "ci-" + tc.workflow + "-workflow_call-refs/tags/v4.7.0", false},
			{"workflow_dispatch tag on main run 1", "workflow_dispatch", "refs/heads/main", "v4.7.0", "2001", "ci-" + tc.workflow + "-workflow_dispatch-2001", false},
			{"workflow_dispatch tag on main run 2", "workflow_dispatch", "refs/heads/main", "v4.7.0", "2002", "ci-" + tc.workflow + "-workflow_dispatch-2002", false},
			{"workflow_dispatch main default", "workflow_dispatch", "refs/heads/main", "", "2003", "ci-" + tc.workflow + "-workflow_dispatch-2003", false},
		}
		for _, c := range cases {
			t.Run(tc.file+"/"+c.name, func(t *testing.T) {
				ctx := map[string]string{
					"github.workflow":   tc.workflow,
					"github.event_name": c.event,
					"github.ref":        c.ref,
					"github.run_id":     c.runID,
					"inputs.ref":        c.inputRef,
				}
				if gotGroup := evalGHATemplate(t, groupExpr, ctx); gotGroup != c.wantGroup {
					t.Fatalf("group = %q, want %q", gotGroup, c.wantGroup)
				}
				got := evalGHAExpr(t, cancelExpr, ctx)
				gotBool, ok := got.(bool)
				if !ok {
					t.Fatalf("cancel-in-progress evaluated to %T (%#v), want bool", got, got)
				}
				if gotBool != c.wantCancel {
					t.Fatalf("cancel-in-progress = %v, want %v", gotBool, c.wantCancel)
				}
			})
		}
		// Distinct workflow_dispatch run IDs must land in distinct concurrency groups even with identical ref and inputs.ref.
		groupA := evalGHATemplate(t, groupExpr, map[string]string{
			"github.workflow":   tc.workflow,
			"github.event_name": "workflow_dispatch",
			"github.ref":        "refs/heads/main",
			"github.run_id":     "3001",
			"inputs.ref":        "v4.7.0",
		})
		groupB := evalGHATemplate(t, groupExpr, map[string]string{
			"github.workflow":   tc.workflow,
			"github.event_name": "workflow_dispatch",
			"github.ref":        "refs/heads/main",
			"github.run_id":     "3002",
			"inputs.ref":        "v4.7.0",
		})
		if groupA == groupB {
			t.Fatalf("%s workflow_dispatch runs with distinct run_id collided in group %q", tc.file, groupA)
		}
	}
}

func TestBuildNativeArchivesScriptOptions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script test requires bash")
	}
	script := filepath.Join("scripts", "build-native-archives.sh")
	if out, err := exec.Command("bash", "-n", script).CombinedOutput(); err != nil {
		t.Fatalf("bash -n %s failed: %v\n%s", script, err, out)
	}

	rejectCases := []struct {
		name string
		env  []string
		args []string
	}{
		{"zero jobs", []string{"SIDEREON_ARCHIVE_JOBS=0"}, nil},
		{"negative jobs", []string{"SIDEREON_ARCHIVE_JOBS=-2"}, nil},
		{"non-numeric jobs", []string{"SIDEREON_ARCHIVE_JOBS=four"}, nil},
		{"targets without stage-dir", nil, []string{"--targets", "linux-amd64-glibc/libsidereon_linux_amd64_glibc.a"}},
		{"targets with verify", nil, []string{"--verify", "--targets", "linux-amd64-glibc/libsidereon_linux_amd64_glibc.a", "--stage-dir", t.TempDir()}},
		{"unknown target", nil, []string{"--targets", "libsidereon_unknown.a", "--stage-dir", t.TempDir()}},
		{"duplicate target", nil, []string{"--targets", "libsidereon_linux_amd64_glibc.a,libsidereon_linux_amd64_glibc.a", "--stage-dir", t.TempDir()}},
		{"duplicate by path", nil, []string{"--targets", "libsidereon_linux_amd64_glibc.a,linux-amd64-glibc/libsidereon_linux_amd64_glibc.a", "--stage-dir", t.TempDir()}},
	}
	for _, tc := range rejectCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", append([]string{script}, tc.args...)...)
			cmd.Env = append(os.Environ(), tc.env...)
			if out, err := cmd.CombinedOutput(); err == nil {
				t.Fatalf("expected failure for %s, succeeded with:\n%s", tc.name, out)
			}
		})
	}
}

func TestCompareNativeArchives(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script test requires bash")
	}
	script, err := os.ReadFile(filepath.Join("scripts", "compare-native-archives.sh"))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := os.ReadFile(filepath.Join("scripts", "native-archive-profile.sh"))
	if err != nil {
		t.Fatal(err)
	}
	settings, err := exec.Command("sh", "-c", ". ./scripts/native-archive-profile.sh; archive_profile").Output()
	if err != nil {
		t.Fatal(err)
	}
	files := []string{
		"darwin-arm64/libsidereon_darwin_arm64.a", "darwin-amd64/libsidereon_darwin_amd64.a",
		"linux-amd64-glibc/libsidereon_linux_amd64_glibc.a", "linux-arm64-glibc/libsidereon_linux_arm64_glibc.a",
		"linux-amd64-musl/libsidereon_linux_amd64_musl.a", "linux-arm64-musl/libsidereon_linux_arm64_musl.a",
		"windows-amd64-gnu/libsidereon_windows_amd64_gnu.a", "manifest.sha256",
	}
	write := func(path string, content []byte, mode os.FileMode) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, mode); err != nil {
			t.Fatal(err)
		}
	}
	content := func(name string) []byte {
		data := "content of " + name
		if name == "manifest.sha256" {
			data = string(settings) + data
		}
		return []byte(data)
	}
	// compare runs the script on two equal sets after change.
	compare := func(change func(lib, stage string)) (string, error) {
		root := t.TempDir()
		lib, stage := filepath.Join(root, "native"), filepath.Join(root, "stage")
		write(filepath.Join(root, "scripts", "compare.sh"), script, 0o755)
		write(filepath.Join(root, "scripts", "native-archive-profile.sh"), profile, 0o644)
		for _, name := range files {
			write(filepath.Join(lib, name), content(name), 0o644)
			write(filepath.Join(stage, name), content(name), 0o644)
		}
		change(lib, stage)
		// The staged set is self-contained. The checked-in manifest stays
		// in the main module next to the C source pin.
		meta := filepath.Join(root, "internal", "native", "lib")
		if err := os.MkdirAll(meta, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(filepath.Join(lib, "manifest.sha256"), filepath.Join(meta, "manifest.sha256")); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		out, err := exec.Command("bash", filepath.Join(root, "scripts", "compare.sh"), stage+"/").CombinedOutput()
		return string(out), err
	}
	if out, err := compare(func(_, _ string) {}); err != nil {
		t.Fatalf("equal sets: %v\n%s", err, out)
	}
	refuse := func(label, name string, change func(lib, stage string)) {
		t.Helper()
		out, err := compare(change)
		if err == nil || !strings.Contains(out, name) {
			t.Fatalf("%s %s: error %v\n%s", label, name, err, out)
		}
	}
	for _, name := range files {
		altered := content(name)
		altered[len(altered)-1] ^= 1
		refuse("changed byte in checked-in", name, func(lib, _ string) { write(filepath.Join(lib, name), altered, 0o644) })
		refuse("changed byte in rebuilt", name, func(_, stage string) { write(filepath.Join(stage, name), altered, 0o644) })
		refuse("byte appended to", name, func(lib, _ string) {
			write(filepath.Join(lib, name), append(content(name), 'x'), 0o644)
		})
		for i, label := range []string{"not checked in", "not rebuilt"} {
			refuse(label, name, func(lib, stage string) {
				if err := os.Remove(filepath.Join([]string{lib, stage}[i], name)); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	refuse("unexpected", "libsidereon_other.a", func(lib, _ string) {
		write(filepath.Join(lib, "libsidereon_other.a"), nil, 0o644)
	})
	refuse("symbolic link", "darwin-arm64", func(lib, _ string) {
		platform := filepath.Join(lib, "darwin-arm64")
		target := filepath.Join(t.TempDir(), "archive")
		if err := os.Rename(platform, target); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, platform); err != nil {
			t.Fatal(err)
		}
	})
	refuse("wrong platform", filepath.Base(files[0]), func(_, stage string) {
		write(filepath.Join(stage, "darwin-amd64", filepath.Base(files[0])), nil, 0o644)
	})
	refuse("same stale settings", "lto=fat", func(lib, stage string) {
		stale := strings.Replace(string(settings), "lto=fat", "lto=off", 1)
		for _, dir := range []string{lib, stage} {
			write(filepath.Join(dir, "manifest.sha256"), []byte(stale), 0o644)
		}
	})
}

func TestWorkflowTriggersAndReproduction(t *testing.T) {
	read := func(name string) string {
		raw, err := os.ReadFile(filepath.Join(".github", "workflows", name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(raw), "\r\n", "\n")
	}
	if !strings.Contains(read("ci.yml"), "on:\n  push:\n    branches: [main]\n    tags: ['v*']\n  pull_request:\n") {
		t.Fatal("ci.yml must run on pushes to main and release tags only, and on every pull request")
	}
	for _, name := range []string{"native-archives.yml", "public-module.yml"} {
		_, after, ok := strings.Cut(read(name), "  push:\n    tags:\n      - 'v*'\n")
		if !ok || strings.HasPrefix(after, "    ") {
			t.Fatalf("%s must limit tag pushes to v* at the repository root", name)
		}
	}
	_, reproduce, found := strings.Cut(read("native-archives.yml"), "\n  reproduce:\n")
	if !found || strings.Contains(reproduce, "matrix") {
		t.Fatal("native-archives.yml must have one reproduce job for all archives")
	}
	position := 0
	for _, command := range []string{
		"run: ./scripts/build-native-archives.sh --verify\n",
		"run: ./scripts/build-native-archives.sh --stage-dir \"$NATIVE_BUILD_ROOT/reproduced\"\n",
		"run: ./scripts/compare-native-archives.sh \"$NATIVE_BUILD_ROOT/reproduced\"\n",
	} {
		next := strings.Index(reproduce[position:], command)
		if next < 0 {
			t.Fatalf("the reproduce job lacks, in this order: %s", command)
		}
		position += next
	}
}
