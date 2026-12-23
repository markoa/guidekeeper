package main

import "testing"

func TestSourceReferences(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":  "`/.missing`, `/.gitignore`\n`/.dockerenv`",
		".gitignore": "", "app/src/api/current.py": "", "scripts/setup.sh": "",
		"docs/start.md": "Edit `app/src/api/old.py` and `app/src/old/api`.\nRuns post-create script (`install.sh`)\n" +
			"Runs post-create script (`setup.sh`)\nCreate `app/src/api/new.py`\nFor example, `app/src/api/foo.py`.\n" +
			"`app/src/api/old.py` was deleted.\n`app/src/api/soon.py` (new)\n`other/src/api/app.py`\n`app/new/app.py`",
		"docs/changelog.md": "`app/src/api/gone.py`",
	})
	expectIssues(t, dir, "AGENTS.md:1 dead-path", "docs/start.md:1 dead-path", "docs/start.md:1 dead-path", "docs/start.md:2 dead-path")
}

func TestGuidePathContext(t *testing.T) {
	dir := fixture(t, map[string]string{
		"pkg/live.go": "",
		"AGENTS.md": "- `pkg/*/dist` - Built output\n- `pkg/*/src` - Source\n" +
			"Create a directory under `pkg/[feature-name]/`.\nCheck `pkg/[a-z]/`.\n" +
			"It used to run the now-deleted `pkg/old.sh`. Run `pkg/new.sh` instead.\n" +
			"See `pkg/help.md`, deleted and re-fetched freely.\n",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-glob", "AGENTS.md:4 dead-glob", "AGENTS.md:5 dead-path", "AGENTS.md:6 dead-path")
}

func TestDependencyAttribution(t *testing.T) {
	dir := fixture(t, map[string]string{
		"package.json": `{"dependencies":{"other-package":"1.0.0"}}`,
		"doc/guide.md": "",
		"AGENTS.md": "See `doc/api.md` in other-package.\nSee `doc/local.md` in this repository.\n" +
			"See `doc/missing.md` in unknown-package.\nRead `doc/out.md`, then run tests in other-package.\n" +
			"See `./doc/api.md` in other-package.\n",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-path", "AGENTS.md:3 dead-path", "AGENTS.md:4 dead-path", "AGENTS.md:5 dead-path")
}
