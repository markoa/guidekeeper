package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestAdvisory(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":     "Use Vitest\nUse Node 22\nUse npm or yarn",
		"CLAUDE.md":     "Use Jest\nUse Node.js 22.3\nUse pnpm",
		"app/AGENTS.md": "Use pytest",
	})
	expectIssues(t, dir, "CLAUDE.md:1 conflict")
	var out bytes.Buffer
	if code := run([]string{"--root", dir}, &out, &out); code != 0 || !strings.Contains(out.String(), "conflict (advisory)") {
		t.Fatalf("exit %d: %s", code, &out)
	}
}
