package main

import (
	"path/filepath"
	"testing"
)

func TestGitHubLinks(t *testing.T) {
	const blob = "https://github.com/owner/project/blob/"
	dir := fixture(t, map[string]string{
		"docs/README.md": "<p>\n<a href=\"" + blob + "main/old.md\">Old</a>\n</p>\n\n" +
			"[section](" + blob + "main/intro.md#gone)\n" + blob + "main/index.webmanifest\n" +
			blob + "v1/deleted.md\nhttps://github.com/other/project/blob/main/file.md\n" +
			"`" + blob + "main/example.md`\n" + blob + "main/intro.md#old\n",
		"intro.md": "# Old", "docs/old.md": "unrelated",
	})
	expectIssues(t, dir)
	gitTest(t, dir, "init", "-qb", "feature")
	gitTest(t, dir, "remote", "add", "origin", "git@github.com:Owner/Project.git")
	commit(t, dir)
	gitTest(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	expectIssues(t, dir, "docs/README.md:2 dead-path", "docs/README.md:5 dead-section", "docs/README.md:6 dead-path")
	writeFile(t, filepath.Join(dir, "intro.md"), "# New")
	issues, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(issues) != 1 || issues[0].Line != 10 {
		t.Fatalf("%v %+v", err, issues)
	}
}

func TestGitHubLinkInAdmonition(t *testing.T) {
	const link = "[workflow](https://github.com/org/app/blob/main/ci.yml)"
	dir := fixture(t, map[string]string{"README.md": "    " + link + "\n\n!!! tip\n    More details\n\n    " + link + "\n"})
	gitTest(t, dir, "init", "-qb", "main")
	gitTest(t, dir, "remote", "add", "origin", "https://github.com/org/app.git")
	expectIssues(t, dir, "README.md:6 dead-path")
}

func TestGitHubDirectoryLinks(t *testing.T) {
	const tree = "https://github.com/org/app/tree/"
	dir := fixture(t, map[string]string{
		"README.md":               "[old](" + tree + "main/examples/missing)\n[exists](" + tree + "main/examples/actual)\n[tag](" + tree + "v1/examples/old)\n",
		"examples/actual/main.go": "",
	})
	gitTest(t, dir, "init", "-qb", "main")
	gitTest(t, dir, "remote", "add", "origin", "https://github.com/org/app.git")
	expectIssues(t, dir, "README.md:1 dead-path")
}
