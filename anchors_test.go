package main

import (
	"path/filepath"
	"testing"
)

func TestSectionLinks(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md": "# Getting *Started*!\n\n[here](#getting-started) [dup](#getting-started-1)\n\n# Getting Started\n\n" +
			"[old](#gone) [intro](docs/intro.md#%C3%A9t%C3%A9) [other](docs/intro.md#custom)\n" +
			"[anchor](docs/intro.md#named) [code](docs/intro.md#sample) [pdf](file.pdf#page=1)\n",
		"docs/intro.md": "# Été\n\n<a name=\"named\"></a>\n\n## Intro {#custom}\n\n```md\n# Sample\n```",
		"file.pdf":      "x",
	})
	expectIssues(t, dir, "README.md:7 dead-section", "README.md:8 dead-section")
}

func TestSectionRenameInDiff(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md": "[old](docs/guide.md#stale) [help](docs/guide.md#setup)", "docs/guide.md": "Setup\n-----\n",
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "docs/guide.md"), "# Installation")
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(got) != 1 || got[0].Message != "section #setup not found in docs/guide.md" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestGeneratedAndLiteralSections(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":      "<h3>Project Sponsors</h3>\n\n[real](#project-sponsors) `[sample](#example)` [route](docs/manual.md#rendered)",
		"docs/manual.md": "# Hello", "mkdocs.yml": "site_name: Example",
	})
	expectIssues(t, dir)
}

func TestEscapedFragments(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md": "<a name=\"input_id\"></a> [id](#input\\_id) [missing](#old\\_id)\n",
	})
	expectIssues(t, dir, "README.md:1 dead-section")
}
