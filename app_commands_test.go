package main

import (
	"path/filepath"
	"testing"
)

func TestComposeServices(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":   "```bash\ndocker compose build # create images\ndocker compose up --no-deps -d api\ndocker compose up -d web\ndocker compose up -d $service\ndocker compose -f other.yml build\n```\n",
		"compose.yml": "services:\n  web:\n    image: web:latest\n",
	})
	expectIssues(t, dir, "README.md:2 compose-build", "README.md:3 dead-service")
	writeFile(t, filepath.Join(dir, "compose.override.yml"), "services:\n  api:\n    build: .\n")
	expectIssues(t, dir)
}

func TestWorkflowReferences(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":                     "Pinned as `LIB_COMMIT` in [release](.github/workflows/release.yml).\n",
		"AGENTS.md":                     "The `channel` choice input (`dev` | `stable`).\nThe `compile` job runs first.\nThe `publish` job runs last.\n",
		".github/workflows/release.yml": "on:\n  workflow_dispatch:\n    inputs:\n      channel:\n        type: choice\n        options: [stable, dev]\njobs:\n  publish: {}\n  compile: {}\nenv:\n  LIB_COMMIT: abc\n",
	})
	expectIssues(t, dir)
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, ".github/workflows/release.yml"), "on:\n  workflow_dispatch:\n    inputs:\n      channel:\n        type: choice\n        options: [stable, dev, beta]\njobs:\n  publish: {}\n")
	expectIssues(t, dir, "AGENTS.md:1 workflow-choices", "AGENTS.md:2 dead-job", "README.md:1 dead-workflow-name")
	if issues, err := inspect(dir, options{diff: "HEAD"}); err != nil || len(issues) != 3 {
		t.Fatalf("%v %+v", err, issues)
	}
}

func TestLiteralEnvReads(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":     "- `APP_DB_PASS`: database password\n- `APP_DB_USER`: name\n- `OTHER_API_KEY`: token\n- `APP_SESSION_SECRET`: cookie key\nAPP_USE_PROXY must be 1.\n",
		"src/config.ts": "const password = process.env.APP_DB_PASSWORD\nconst user = process.env.APP_DB_USER\nconst key = process.env.APP_AUTH_SESSION_SECRET\n",
		"app/setup.py":  "proxy = read_config_bool('APP_NET_USE_PROXY')",
	})
	expectIssues(t, dir, "README.md:1 dead-env", "README.md:4 dead-env", "README.md:5 dead-env")
	writeFile(t, filepath.Join(dir, "src/compat.ts"), "const key = process.env.APP_SESSION_SECRET")
	expectIssues(t, dir, "README.md:1 dead-env", "README.md:5 dead-env")
}

func TestRetiredScript(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":    "Run `pnpm run dev`.\nRun `npm run build`.\nRun `npm run lint`.",
		"package.json": `{"scripts":{"dev":"node -e \"console.warn('Command has been removed. Use another.')\"","build":"echo removed && make build","lint":"echo 'Deprecated flags were removed'"}}`,
	})
	expectIssues(t, dir, "AGENTS.md:1 retired-script")
}
