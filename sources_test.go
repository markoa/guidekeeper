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
