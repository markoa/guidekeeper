package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinkDestinations(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":     "[valid](docs/alias.md)\n[cycle](docs/loop.md)\n[missing](docs/gone.md)\n[outside](docs/out.md)",
		"guide.md":      "[never scanned](missing.md)",
		"docs/file.txt": "here",
	})
	for link, target := range map[string]string{"alias.md": "second.md", "second.md": "../guide.md", "loop.md": "loop.md", "gone.md": "../gone.md", "out.md": "../../outside.md"} {
		if err := os.Symlink(target, filepath.Join(dir, "docs", link)); err != nil {
			t.Skip(err)
		}
	}
	want := []string{"README.md:2 dead-path", "README.md:3 dead-path", "README.md:4 dead-path"}
	expectIssues(t, dir, want...)
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	expectIssues(t, dir, want...)
	gitTest(t, dir, "rm", "guide.md")
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(got) != 1 || got[0].Line != 1 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestSubmoduleReference(t *testing.T) {
	dir := fixture(t, map[string]string{"AGENTS.md": "Read `./assets` and `./assets/missing.md`."})
	gitTest(t, dir, "init", "-q")
	sha := commit(t, dir)
	gitTest(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+sha+",assets")
	gitTest(t, dir, "commit", "-qm", "add gitlink")
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	expectIssues(t, dir, "AGENTS.md:1 dead-path")
	gitTest(t, dir, "rm", "--cached", "assets")
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(got) != 1 || got[0].Message != "./assets does not exist" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestLinksInProjectDocs(t *testing.T) {
	dir := fixture(t, map[string]string{
		"docs/guide.md": "[page](page.html) [sample](sample.html) [api](api.tsx)\n" +
			"[outside](../../v1/README.md) [generated](@API_BASE@/v2/index.html)\n" +
			"[missing](wrong.html) [bad](missing.tsx)\n",
		"docs/page.rst": "", "docs/sample.fsx": "", "docs/api.tsx.md": "",
		".github/copilot-instructions.md": "[release](.github/skills/release.md)\n",
		".github/skills/release.md":       "",
		"pkg/AGENTS.md":                   "[`../incorrect.go`](actual.go)\n[`./actual.go`](missing.go)\n",
		"pkg/actual.go":                   "",
	})
	expectIssues(t, dir, "docs/guide.md:3 dead-path", "docs/guide.md:3 dead-path", "pkg/AGENTS.md:2 dead-path")
}
