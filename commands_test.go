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
