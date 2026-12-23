package main

import (
	"path/filepath"
	"testing"
)

func TestGoReferences(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":       "Use `pkg/fs.Read` in `pkg/...`.\nSee `pkg/fs.ReadAll`.\nSee `assets/...`.\nSee `pkg/fs.Open`.",
		"pkg/fs/file.go":  "package fs\nfunc Read() {}\nfunc (v T) Open() {}",
		"assets/logo.svg": "",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-path", "AGENTS.md:3 dead-path", "AGENTS.md:4 dead-path")
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "pkg/fs/file.go"), "package fs\n// func Read() {}")
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(got) != 1 || got[0].Line != 1 {
		t.Fatalf("%+v %v", got, err)
	}
}
