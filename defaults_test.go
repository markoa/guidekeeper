package main

import "testing"

func TestPythonDefaults(t *testing.T) {
	dir := fixture(t, map[string]string{
		"docs/options.md": "- `SCOPES` - Login. Default is `read`.\n- `DYNAMIC` - Default is `read`.\n- `AMBIGUOUS` - Default is `read`.\n- `OTHER` - Default is `read`.\n\n" +
			"### `TIMEOUT`\n\nValues: `Float` | Default = 60.0\n\n### `RETRY`\n\nValues: `Float` | Default = 2.0\n",
		"app/settings/base.py": `if enabled:
    SCOPES = os.getenv("SCOPES", "read write")
TIMEOUT = float(os.environ.get('TIMEOUT', 120))
RETRY = int(os.getenv("RETRY", 2))
DYNAMIC = os.getenv("DYNAMIC", get_default())
AMBIGUOUS = os.getenv("AMBIGUOUS", "write")
OTHER = os.getenv("APP_OTHER", "write")
`,
		"config.py": `AMBIGUOUS = os.getenv("AMBIGUOUS", "post")`,
	})
	expectIssues(t, dir, "docs/options.md:1 default-mismatch", "docs/options.md:8 default-mismatch")
}
