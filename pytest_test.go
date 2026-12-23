package main

import (
	"slices"
	"testing"
)

func TestPytest(t *testing.T) {
	dir := fixture(t, map[string]string{
		"tests/cli/test_dataflow.py": "raise RuntimeError('must not import')",
		"AGENTS.md": "| IFDS | `pytest tests/ifds tests/cli/test_dataflow.py | tail -10` |\n" +
			"~~~sh\npython3 -m pytest -q -k 'fake/match' --ignore tests/optional tests/cli/test_dataflow.py::test_name; exit 1\n" +
			"uv run pytest --pyargs external.module\npytest --unknown-option path/is/unknown tests/unknown\n" +
			"pytest $DYNAMIC \"$OTHER/tests\"\nuv run -- pytest -m smoke tests/missing.py::test_a | tail -5\n~~~\n",
	})
	expectIssues(t, dir, "AGENTS.md:1 dead-test-path", "AGENTS.md:7 dead-test-path")
}

func TestPytestArguments(t *testing.T) {
	args := pytestTargets(`uv run python3.12 -m pytest --tb=short -vv "tests/space here" 'tests/b.py::case' && pytest more/tests`)
	if !slices.Equal(args, []string{"tests/space here", "tests/b.py"}) {
		t.Fatalf("got %v", args)
	}
}
