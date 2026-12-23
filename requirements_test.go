package main

import (
	"path/filepath"
	"testing"
)

func TestMinimumVersions(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":        "Requirements: [Go](https://go.dev/dl/) >= v1.9\nGo >= 1.10.1\nGo >= 1.11\nNode >= 20\n",
		"go.mod":           "module example\ngo 1.10.1 // minimum\n",
		"package.json":     `{"engines":{"node":">=18 || >=22"}}`,
		"web/AGENTS.md":    "- **Node.js**: >=22\nNode >= 22.0.0\nNode >= 22 || >= 24\n",
		"web/package.json": `{"engines":{"node":">=22.0.0"}}`,
	})
	expectIssues(t, dir, "README.md:1 version-mismatch")
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "web/package.json"), `{"engines":{"node":">=22.18.0"}}`)
	issues, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(issues) != 2 || issues[0].Path != "web/AGENTS.md" {
		t.Fatalf("%v %+v", err, issues)
	}
}
