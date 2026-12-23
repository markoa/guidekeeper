package main

import "testing"

func TestCursorWorkspaceLinks(t *testing.T) {
	dir := fixture(t, map[string]string{
		".cursor/rules/style.mdc": "[ok](mdc:lib/a.rb) [gone](mdc:lib/b.rb)\nExample: [demo](mdc:lib/demo.rb)\n[local](./other.md)\n",
		"lib/a.rb":                "", "lib/other.md": "",
	})
	expectIssues(t, dir, ".cursor/rules/style.mdc:1 dead-path", ".cursor/rules/style.mdc:3 dead-path")
}

func TestHistoricalAndExternalPaths(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md": "Read `../sibling` and `./missing`.\n" +
			"No longer registered in `src/a.py`. See `src/b.py`.\n" +
			"There is no\n`src/old.py`. Both were removed.\n" +
			"Clones of `src/other` and `src/tool`.\n" +
			"`src/*_local.py` is gitignored for local overrides.\n" +
			"Decodes the secret → `src/key.jks`.\n" +
			"Files in `lib/src/` include `src/one.py` and `src/two.py`.\n" +
			"Use `src/PROVIDER_NAME.js` or `src/REAL_FILE.js`.\n",
		"src/live.py": "", "lib/src/one.py": "",
		"docs/plans/2.1-release.md": "**Status:** In progress\n\nMove `lib/src/missing.py`. [see](dead.md)",
		"docs/current.md":           "See `lib/src/missing.py`.",
		"src/README.md":             "",
	})
	expectIssues(t, dir, "AGENTS.md:1 dead-path", "AGENTS.md:2 dead-path", "AGENTS.md:8 dead-path", "AGENTS.md:9 dead-path", "docs/current.md:1 dead-path", "docs/plans/2.1-release.md:3 dead-path")
}

func TestFileClaimsInAppDocs(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md": "See `.devcontainer/Server Files/run.sh`.\n" +
			"Run `src/build.sh --release`, `./tool file.txt` and `bin/lint path/to/doc.md` or `tools/test-backend suite/tests/check.py`.\n" +
			"\n```sh\nbin/qunit src/old-test.gjs\nbin/qunit src/new-test.gjs\n```\n",
		".devcontainer/default.json": "", "bin/lint": "", "tools/test-backend": "", "src/new-test.gjs": "", "bin/qunit": "",
		"AGENTS.md":          "No committed `*Test*.kt` files.\nNo committed `*Test*.js` files.\n",
		"app/src/OneTest.kt": "",
	})
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	expectIssues(t, dir, "AGENTS.md:1 unexpected-glob", "README.md:1 dead-path", "README.md:5 dead-path")
}

func TestExpandedAppDocs(t *testing.T) {
	dir := fixture(t, map[string]string{
		"guidekeeper.toml":           "include = ['CONTRIBUTING.md', 'doc/content/**/*.md']",
		"CONTRIBUTING.md":            "Add `server/plugins/PLUGIN_NAME.js` and edit `server/plugins/config.js`.",
		"server/plugins/current.js":  "",
		"doc/hugo.yaml":              "title: Test docs",
		"doc/content/admin/setup.md": "![ok](../../img/setup.png) ![missing](../../img/other.png)",
		"doc/static/img/setup.png":   "",
	})
	expectIssues(t, dir, "CONTRIBUTING.md:1 dead-path", "doc/content/admin/setup.md:1 dead-path")
}
