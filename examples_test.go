package main

import "testing"

func TestAnchoredExamples(t *testing.T) {
	const tree = "```\n.\n├── src/\n│   ├── old.ts\n│   └── now.ts\n└── package.json\n```\n"
	const deps = "```json\n{\"dependencies\":{\"bar\":\"1\",\"foo\":\"2\"}}\n```\n"
	const run = "```bash\nnode check.js\n```\n"
	dir := fixture(t, map[string]string{
		"docs/README.md":  tree + "\nPackages are included in `package.json`:\n\n" + deps + "\nUse the provided test script:\n\n" + run,
		"docs/src/now.ts": "", "src/old.ts": "", "docs/package.json": `{"devDependencies":{"foo":"2"}}`,
		"package.json":      `{"dependencies":{"bar":"1"}}`,
		"docs/demo.md":      "Sample package.json\n\n" + deps + "\nCreate your own script:\n\n" + run,
		"docs/demo/tree.md": tree,
	})
	expectIssues(t, dir, "docs/README.md:4 dead-path", "docs/README.md:9 missing-dependency", "docs/README.md:18 dead-path")
	issues, err := scan(dir)
	if err != nil || issues[1].Message != "docs/package.json does not declare bar" {
		t.Fatalf("%v %+v", err, issues)
	}
}
