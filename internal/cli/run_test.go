package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"goto/internal/cli"
)

func TestRunNavigateProjectDefault(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	projectPath := filepath.Join(base, "default", "proj")
	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"proj"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}
	got := strings.TrimSpace(stdout.String())
	if got != projectPath {
		t.Fatalf("expected path %q, got %q", projectPath, got)
	}
}

func TestRunNavigateWorkspace(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	wsPath := filepath.Join(base, "work")
	if err := os.MkdirAll(wsPath, 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"work"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}
	got := strings.TrimSpace(stdout.String())
	if got != wsPath {
		t.Fatalf("expected path %q, got %q", wsPath, got)
	}
}

func TestRunCreateProject(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"create", "proj"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}

	if _, err := os.Stat(filepath.Join(base, "default", "proj")); err != nil {
		t.Fatalf("project not created: %v", err)
	}
	if !strings.Contains(stdout.String(), "created default/proj") {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
}

func TestRunListWorkspaces(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	if err := os.MkdirAll(filepath.Join(base, "a"), 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(base, "b"), 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"list", "--workspaces"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 || lines[0] != "a" || lines[1] != "b" {
		t.Fatalf("unexpected workspaces: %q", stdout.String())
	}
}

func TestRunRemoveProject(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	projectPath := filepath.Join(base, "default", "proj")
	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("default/proj\n")
	code := cli.Run([]string{"rm", "proj"}, input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(projectPath); !os.IsNotExist(err) {
		t.Fatalf("project not removed: %v", err)
	}
	if !strings.Contains(stdout.String(), "removed default/proj") {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
}

func TestRunRemoveWorkspace(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	wsPath := filepath.Join(base, "work")
	if err := os.MkdirAll(wsPath, 0o755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("work\n")
	code := cli.Run([]string{"rm", "--workspace", "work"}, input, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(wsPath); !os.IsNotExist(err) {
		t.Fatalf("workspace not removed: %v", err)
	}
	if !strings.Contains(stdout.String(), "removed workspace \"work\"") {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
}

func TestRunInit(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"init"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d: %s", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "goto()") {
		t.Fatalf("expected function in init output")
	}
	if !strings.Contains(output, "complete -F _goto_complete goto") {
		t.Fatalf("expected bash completion registration")
	}
	if !strings.Contains(output, "compctl -K _goto_complete goto") {
		t.Fatalf("expected zsh completion registration")
	}
}

func TestRunCompleteNavigate(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	makeDir(t, filepath.Join(base, "default", "alpha"))
	makeDir(t, filepath.Join(base, "default", "beta"))
	makeDir(t, filepath.Join(base, "work"))

	completions := runComplete(t, []string{"1", "goto", ""})
	expectContains(t, completions, "alpha", "beta", "work", "create")
}

func TestRunCompleteWorkspaceFlag(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	makeDir(t, filepath.Join(base, "work"))

	completions := runComplete(t, []string{"2", "goto", "-w", ""})
	expectEquals(t, completions, []string{"work"})
}

func TestRunCompleteRmProjects(t *testing.T) {
	base := t.TempDir()
	t.Setenv("GOTO_BASE", base)

	makeDir(t, filepath.Join(base, "work", "proj"))

	completions := runComplete(t, []string{"4", "goto", "rm", "--workspace", "work", ""})
	expectContains(t, completions, "proj")
}

func runComplete(t *testing.T, args []string) []string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.Run(append([]string{"__complete"}, args...), strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("completion failed: %s", stderr.String())
	}
	out := strings.TrimSpace(stdout.String())
	if out == "" {
		return []string{}
	}
	return strings.Split(out, "\n")
}

func makeDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("failed to create %s: %v", path, err)
	}
}

func expectContains(t *testing.T, values []string, expected ...string) {
	t.Helper()
	set := make(map[string]struct{}, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}
	for _, item := range expected {
		if _, ok := set[item]; !ok {
			t.Fatalf("expected %q in %v", item, values)
		}
	}
}

func expectEquals(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}
