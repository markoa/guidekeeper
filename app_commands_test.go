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

func TestAmbiguousAppClaims(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":                 "## Background workers\nThe `cleanup` job runs every day.\n\n## GitHub Actions\nThe `kind` choice input (`A` | `B`).\n",
		".github/workflows/one.yml": "on:\n  workflow_dispatch:\n    inputs:\n      kind: {type: choice, options: [A, B, C]}\njobs:\n  publish: {}\n",
		".github/workflows/two.yml": "on:\n  workflow_dispatch:\n    inputs:\n      kind: {type: choice, options: [A, B]}\njobs:\n  deploy: {}\n",
		"README.md":                 "`APP_DB_KEY`: password\n\n```sh\ndocker compose up -d worker\n```\n",
		"main.ts":                   "const key = process.env.APP_MAIN_DB_KEY || process.env.APP_ALT_DB_KEY",
		"compose.yml":               "include: [workers.yml]\nservices:\n  web: {image: web}\n",
	})
	expectIssues(t, dir)
}

func TestAppCodeOnlyDiff(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":        "`APP_DB_PASS`: credential\n\n```sh\ndocker compose up -d web\n```\n",
		"app.ts":           "const key = process.env.APP_DB_PASS",
		"compose.yaml":     "services:\n  web: {image: web}\n",
		"AGENTS.md":        "No committed `*Test*.kt` files.\n- JVM target: `11`\n",
		"build.gradle.kts": "jvmTarget.set(JvmTarget.JVM_11)",
	})
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "TmpTest.kt"), "")
	expectIssues(t, dir)
	writeFile(t, filepath.Join(dir, "compose.yaml"), "services:\n  server: {image: web}\n")
	writeFile(t, filepath.Join(dir, "app.ts"), "const key = process.env.APP_DB_PASSWORD")
	writeFile(t, filepath.Join(dir, "build.gradle.kts"), "jvmTarget.set(JvmTarget.JVM_17)")
	gitTest(t, dir, "add", "TmpTest.kt")
	expectIssues(t, dir, "AGENTS.md:1 unexpected-glob", "AGENTS.md:2 version-mismatch", "README.md:1 dead-env", "README.md:4 dead-service")
	if issues, err := inspect(dir, options{diff: "HEAD"}); err != nil || len(issues) != 4 {
		t.Fatalf("%v %+v", err, issues)
	}
}
