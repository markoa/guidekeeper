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

func TestRepositoryLayouts(t *testing.T) {
	dir := fixture(t, map[string]string{
		"lib/main.go":          "",
		"nested/lib/client.go": "",
		"nested/doc/AGENTS.md": "See `lib/client.go`.\nRead `./lib/client.go`.\nRead `lib/wrong.go`.\n" +
			"[secret](docs/private/api.md)\n`docs/private/` (excluded from the public export)\n" +
			"[public](docs/public/api.md)\n",
		"docs/guide.md": "## Planned\n\n[example](example.go)\n\n## Current\n\n[required](active.go)\n",
		"AGENTS.md":     "[secret](docs/private/api.md)\n",
	})
	expectIssues(t, dir, "AGENTS.md:1 dead-path", "docs/guide.md:7 dead-path",
		"nested/doc/AGENTS.md:2 dead-path", "nested/doc/AGENTS.md:3 dead-path", "nested/doc/AGENTS.md:6 dead-path")
}

func TestDocumentationSourcePaths(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md": "Read `Sources/UI/Button+Image.swift` and `Sources/UI/Client.cs`.\n" +
			"See [.eslintignore](/.eslintignore) and [home](/home).\n" +
			"See `Sources/UI/Current.swift`. Example `Sources/UI/Other.swift`.\n",
		"Sources/UI/Current.swift":     "",
		"AGENTS.md":                    "See the instructions `core/docs/contribute.md`.\n",
		"pkgs/core/docs/contribute.md": "",
	})
	expectIssues(t, dir, "AGENTS.md:1 dead-path", "README.md:1 dead-path", "README.md:1 dead-path", "README.md:2 dead-path")
}

func TestNonliteralAgentPaths(t *testing.T) {
	dir := fixture(t, map[string]string{
		"docs/AGENTS.md": "Run `./build` from the repository root.\n" +
			"Add `pkg/tests/YourExample/`. Go packages use `pkg/...`.\n" +
			"Don't attempt to create tests in the `./tmp` directory.\n" +
			"## Naming history\n\nThe old name was `pkg/before`.\n\n## Build\n\nRead `pkg/current`.\n" +
			"Run `./build`.\n",
		"pkg/index.js": "", "build": "",
	})
	expectIssues(t, dir, "docs/AGENTS.md:10 dead-path", "docs/AGENTS.md:11 dead-path")
}

func TestOutputAndNewPathAcrossLineBreaks(t *testing.T) {
	dir := fixture(t, map[string]string{
		"tests/test.go": "", "build/tasks.sh": "",
		"AGENTS.md": "Add a new\n`tests/sample.go` before running `tests/old.go`.\n\n" +
			"The runner writes one\nXML file per test under `build/results`. Read `build/help.md`.\n",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-path", "AGENTS.md:5 dead-path")
}
