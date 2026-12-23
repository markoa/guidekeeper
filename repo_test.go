package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		dest := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, dest, data)
	}
	return dir
}

func TestDocuments(t *testing.T) {
	t.Setenv("PATH", "")
	dir := fixture(t, map[string]string{
		"AGENTS.md": "", "app/CLAUDE.md": "", "docs/start.md": "", "docs/api/more.md": "", "app/README.md": "",
		".gitignore": "cache/\n*.tmp\n", "cache/AGENTS.md": "", "docs/.gitignore": "private*.md\n!private-ok.md\n",
		"docs/private.md": "", "docs/private-ok.md": "", "app/.cursor/rules/a.mdc": "",
	})
	check := func(want ...string) {
		t.Helper()
		err := workingTree(dir, false, func(r *repository) error {
			_, got, err := r.documents()
			if !slices.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	check("AGENTS.md", "app/.cursor/rules/a.mdc", "app/CLAUDE.md", "docs/api/more.md", "docs/private-ok.md", "docs/start.md")
	writeFile(t, filepath.Join(dir, "guidekeeper.toml"), `include = ["app/*.md"]`)
	check("app/CLAUDE.md", "app/README.md")
}
