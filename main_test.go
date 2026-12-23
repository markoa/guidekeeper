package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBrokenPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PATH", "")

	writeFile(t, "AGENTS.md", "# Setup\n\nRead `./setup.md` and `./notes.md`.\n")
	writeFile(t, "notes.md", "Notes")

	var out, stderr bytes.Buffer
	if code := run(nil, &out, &stderr); code != 1 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	want := "AGENTS.md:3  dead-path       ./setup.md does not exist\n1 issue.\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}

	out.Reset()
	if code := run([]string{"--format", "json"}, &out, &stderr); code != 1 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	var result struct {
		Issues []issue `json:"issues"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	expected := issue{
		Path: "AGENTS.md", Line: 3, Code: "dead-path",
		Message: "./setup.md does not exist", Severity: "error",
	}
	if len(result.Issues) != 1 || result.Issues[0] != expected {
		t.Errorf("unexpected issues: %+v", result.Issues)
	}
}

func TestPlainDirectory(t *testing.T) {
	dir := t.TempDir()
	args := []string{"--format", "json", dir}
	var out, stderr bytes.Buffer
	checkClean := func() {
		t.Helper()
		out.Reset()
		if code := run(args, &out, &stderr); code != 0 || !bytes.Contains(out.Bytes(), []byte(`"issues":[]`)) {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &stderr)
		}
	}
	checkClean()

	if err := os.Mkdir(filepath.Join(dir, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "Read `src/app.go`. Import `net/http`.")
	if code := run(args, &out, &stderr); code != 1 {
		t.Fatalf("expected missing src/app.go, got exit %d", code)
	}
	writeFile(t, filepath.Join(dir, "src", "app.go"), "package app")
	checkClean()
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{filepath.Join(t.TempDir(), "missing")},
		{"--root", "."},
		{"--affected", "HEAD"},
		{"--broad"},
		{"--semantic"},
		{".", "."},
		{"--format", "json", ".", "."},
		{"--format", "xml"},
	} {
		var out, stderr bytes.Buffer
		if code := run(args, &out, &stderr); code != 2 || out.Len() != 0 || stderr.Len() == 0 {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, &out, &stderr)
		}
	}
}

func writeFile(t *testing.T, name, contents string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
}
