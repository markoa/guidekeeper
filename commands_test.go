package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommands(t *testing.T) {
	dir := fixture(t, map[string]string{
		"package.json":     `{"scripts":{"test":"touch BAD"}}`,
		"app/package.json": `{"scripts":{"ci":"true"}}`,
		"app/CLAUDE.md":    "`pnpm run ci` and `yarn run test`.",
		"Makefile":         "test clean: dep\n\ttouch BAD\n", "justfile": "lint file='default':\n    touch BAD\n",
		"Cargo.toml":  "[package]\nname='demo'\n[[bin]]\nname='api'",
		"src/main.rs": "", "src/bin/tool.rs": "", "src/bin/cli/main.rs": "",
		"pyproject.toml": "[project.scripts]\nserve='server:main'\n[tool.poetry.scripts]\ndocs='build:main'",
		"AGENTS.md": "~~~bash\n$ make clean\n$ just lint\ncargo run --bin demo\nuv run serve\n$ make absent\n" +
			"cargo run --bin api\ncargo run --bin tool\ncargo run --bin cli\nuv run docs\nnpm run test\n~~~\nRun `bun run lint`.\n",
		"README.md": "Example `npm run missing`.",
	})
	expectIssues(t, dir, "AGENTS.md:6 dead-command", "AGENTS.md:13 dead-command", "app/CLAUDE.md:1 dead-command")
	if _, err := os.Stat(filepath.Join(dir, "BAD")); !os.IsNotExist(err) {
		t.Fatal("command executed")
	}
}

func TestAmbiguousManifests(t *testing.T) {
	expectIssues(t, fixture(t, map[string]string{
		"Makefile": "include defs.mk\n", "package.json": "{",
		"AGENTS.md": "`make deploy` and `npm run serve` and `just build`.",
	}))
}

func TestUVExecutables(t *testing.T) {
	dir := fixture(t, map[string]string{
		"pyproject.toml": `[project]
dependencies = ["ruff>=0.1", "my-toolkit"]
[project.optional-dependencies]
preview = ["prek[extra] ~= 0.4"]
[dependency-groups]
dev = [{include-group = "tests"}, "pytest-asyncio"]
tests = ["pytest==9.0"]
`,
		"AGENTS.md": "~~~bash\nuv run python app.py\nuv run python3.12 -m pytest tests/missing.py\nuv run pytest\nuv run ruff\nuv run prek\nuv run my-tool\nuv run deploy\n~~~",
	})
	expectIssues(t, dir, "AGENTS.md:3 dead-test-path", "AGENTS.md:7 dead-command", "AGENTS.md:8 dead-command")
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "pyproject.toml"), "[dependency-groups]\ndev=['pytest-asyncio','ruff','prek']")
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(got) != 1 || got[0].Line != 4 || got[0].Code != "dead-command" {
		t.Fatalf("%v %+v", err, got)
	}
}

func TestExplicitScriptLocations(t *testing.T) {
	dir := fixture(t, map[string]string{
		"package.json":       `{"scripts":{"test:unit":"","test-old":""}}`,
		"tests/package.json": `{"scripts":{"test-dev":"","local":""}}`,
		"AGENTS.md":          "`npm run test-dev` and `npm run test:unit`\n`npm run test-old`\n`npm run local`\n\nThe `npm run test-*` scripts are in `tests/package.json`.",
		"web/AGENTS.md":      "`npm run test-dev`",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-command", "AGENTS.md:3 dead-command", "web/AGENTS.md:1 dead-command")
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "tests/package.json"), `{"scripts":{}}`)
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(got) != 1 || got[0].Line != 1 || got[0].Message != "npm target/script 'test-dev' not found in tests/package.json" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestMakeVariableTargets(t *testing.T) {
	dir := fixture(t, map[string]string{
		"Makefile":  "SHELLS := sh bash\nTESTS := $(addprefix test-,$(SHELLS))\n$(TESTS):\n\t@echo $@\n",
		"AGENTS.md": "Run `make test-sh` and `make test-bash`.\n",
	})
	expectIssues(t, dir)
}
