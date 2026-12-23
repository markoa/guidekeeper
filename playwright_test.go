package main

import (
	"path/filepath"
	"testing"
)

func TestPlaywright(t *testing.T) {
	dir := fixture(t, map[string]string{
		"playwright.config.js":     "export default {projects:[{name:'other'}]}",
		"e2e/playwright.config.ts": "const config = {projects: [{name: 'web', use: {...devices.chrome}}, {name:'api'}]}",
		"e2e/AGENTS.md": "Playwright projects are `web` (`src/web/`), `api`, and `ui`.\n" +
			"`pnpm exec playwright test --project=web src/web/gone.e2e-spec.ts`\n" +
			"`playwright test --config custom.ts --project=custom`\n" +
			"```bash\nnpx playwright test --project web src/web/kept.spec.ts\n```\n",
		"e2e/src/web/kept.spec.ts": "",
	})
	expectIssues(t, dir, "e2e/AGENTS.md:1 dead-project", "e2e/AGENTS.md:2 dead-test-path")
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "e2e/playwright.config.ts"), "export default {projects:[{name:'api'}]}")
	issues, err := inspect(dir, options{diff: "HEAD"})
	if err != nil || len(issues) != 3 || issues[2].Line != 5 {
		t.Fatalf("%v %+v", err, issues)
	}
}

func TestUnknownPlaywrightProjects(t *testing.T) {
	for _, expr := range []string{"buildProjects()", "[...others]", "[{name:env.NAME}]", "[{...base, name:'web'}]", "[{name:'web'}, generated]"} {
		if names := playwrightProjects("config.ts", []byte("const config={projects:"+expr+"}")); names != nil {
			t.Errorf("%s: %v", expr, names)
		}
	}
}
