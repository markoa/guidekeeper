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

func TestPullRequest(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md": "Read `./already.md`.\nRead `./guide.md`.\n`run()` is defined in `./src/app.py`.\nRun `npm run test`.",
		"guide.md":  "original", "src/app.py": "def run(): pass\n", "package.json": `{"scripts":{"test":"ok"}}`,
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	gitTest(t, dir, "branch", "topic")
	writeFile(t, filepath.Join(dir, "already.md"), "fixed on main only")
	commit(t, dir)
	gitTest(t, dir, "checkout", "-q", "topic")
	gitTest(t, dir, "mv", "guide.md", "new.md")
	writeFile(t, filepath.Join(dir, "src/app.py"), "def changed(): pass\n")
	writeFile(t, filepath.Join(dir, "package.json"), "{}")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "uncommitted")
	opts := options{diff: "main"}
	got, err := inspect(dir, opts)
	if err != nil || len(got) != 3 || got[0].Hint == "" || got[1].Code != "dead-symbol" || got[2].Code != "dead-command" {
		t.Fatalf("%+v %v", got, err)
	}
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "# More\n\nRead `./already.md`.\nRead `./new.md`.")
	commit(t, dir)
	got, err = inspect(dir, opts)
	if err != nil || len(got) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := inspect(dir, options{diff: "--help"}); err == nil {
		t.Fatal("invalid ref accepted")
	}
}

func TestAffectedWorkingTree(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md": "Read `./old.md`.\n\n`run()` is defined in `./app.py`.\n\nSee `./app.py:2`.\n",
		"app.py":    "def run():\n    pass\n",
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "app.py"), "def replacement(): pass\n")
	issues, err := inspect(dir, options{affected: "HEAD"})
	if err != nil || len(issues) != 2 || issues[0].Code != "dead-symbol" || issues[1].Code != "dead-location" {
		t.Fatalf("%+v %v", issues, err)
	}
}

func TestPullRequestDeletesWholeDirectory(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":  "Read `src/app.go`.\nSee `./notes.md:10`.\n",
		"src/app.go": "package app\n", "notes.md": "short\n",
	})
	gitTest(t, dir, "init", "-qb", "main")
	base := commit(t, dir)
	gitTest(t, dir, "mv", "src", "lib")
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "Read `src/app.go`.\nSee `./notes.md:20`.\n")
	commit(t, dir)
	issues, err := inspect(dir, options{diff: base})
	if err != nil || len(issues) != 2 || issues[0].Code != "dead-path" || issues[1].Code != "dead-location" {
		t.Fatalf("%+v %v", issues, err)
	}
}
