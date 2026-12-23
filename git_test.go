package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=" + os.DevNull, "-c", "commit.gpgSign=false", "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}

func commit(t *testing.T, dir string) string {
	t.Helper()
	gitTest(t, dir, "add", "-A")
	gitTest(t, dir, "commit", "-qm", "fixture")
	return gitTest(t, dir, "rev-parse", "HEAD")
}

func TestRenames(t *testing.T) {
	dir := fixture(t, map[string]string{
		"tests/ifds/a.py": "a", "tests/ifds/b.py": "b", "tests/cli/test_flow.py": "flow",
		"doc.md":    "doc",
		"AGENTS.md": "Use `pytest tests/ifds tests/cli/test_flow.py | tail -10`.\nRead `./doc.md`.",
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	expectIssues(t, dir)
	if err := os.Mkdir(filepath.Join(dir, "tests/analysis"), 0755); err != nil {
		t.Fatal(err)
	}
	gitTest(t, dir, "mv", "tests/ifds", "tests/analysis/ifds")
	gitTest(t, dir, "mv", "doc.md", "new.md")
	sha := commit(t, dir)
	got, err := scan(dir)
	if err != nil || len(got) != 2 || got[0].Hint != "moved to tests/analysis/ifds in "+sha[:8] || got[1].Hint != "moved to new.md in "+sha[:7] {
		t.Fatalf("%+v %v", got, err)
	}
	if gitTest(t, dir, "status", "--porcelain") != "" {
		t.Fatal("scan wrote to checkout")
	}
}
