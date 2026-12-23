# Guidekeeper

Guidekeeper is a read-only static checker that compares your `AGENTS.md`,
Readme, and docs against your code and tells you when they fall out of sync.

## How it works

Guidekeeper runs in two layers.

The first layer is deterministic static analysis. It scans your agent
instruction files and docs, pulls out concrete references (e.g., file paths,
globs, shell commands, function and error names) and checks them against your
repo and Git history.

The second layer is LLM-based and optional. It handles the stuff static analysis
can't see, such as rules that still mention existing files and functions, where
the behavior underneath has changed.

On a pull request, the static layer already knows which files changed and which
paragraphs in your docs mention them. With `--semantic`, Guidekeeper sends
the relevant diffs and paragraphs to [OpenAI](USAGE.md#optional-review)
and asks whether the instructions still hold.

## An example

Suppose your `AGENTS.md` tells agents to run
`pytest tests/ifds tests/cli/test_dataflow.py` (this is a
[real example from pyflow](https://github.com/ZJU-PL/pyflow/blob/0128cfd98dccabf86b82d37e0ca956e1ed8852ba/AGENTS.md#L28)).
A commit moves the first test suite into `tests/analysis` and the tests pass.
Who remembers to update `AGENTS.md`?

```text
$ guidekeeper
AGENTS.md:28  dead-test-path  pytest target tests/ifds does not exist
                              moved to tests/analysis/ifds in 99cbfc18
1 issue.
```

Fix the command in `AGENTS.md` and the check passes.

```sh
pytest tests/analysis/ifds tests/cli/test_dataflow.py
```

## Try it

[Download Guidekeeper](https://github.com/markoa/guidekeeper/releases/latest)
and put the binary on your `PATH`. To build from source, run `make install`
from this checkout with Go 1.24 or later.
Then run `guidekeeper` in your repo, or point it at another directory with
`guidekeeper ../my-project`.

Static checks run offline and never execute commands from your docs.
Git is optional unless you want to trace file moves or use `--diff`.

## Configuration

By default, Guidekeeper reads the root `README.md`, Markdown files under
`docs/`, and the following files anywhere in the repo.

- `AGENTS.md` and `CLAUDE.md`
- `COPILOT_INSTRUCTIONS.md` and `.github/copilot-instructions.md`
- `.cursor/rules/**`, including the globs in rule headers

Set `include` in a root-level `guidekeeper.toml` to replace the default file list.

```toml
include = ["**/AGENTS.md", "README.md", "handbook/**/*.md"]
ignore_symbols = ["GeneratedClient"]
```

## Check your changes

```sh
guidekeeper --diff HEAD         # Uncommitted changes
guidekeeper --diff origin/main  # The whole branch, including local changes
```

Guidekeeper reports only new problems, even if you never touched the guide.
It compares your working tree with the last commit your branch and the
given ref have in common.

For pull requests, add these steps to a [GitHub Actions job](USAGE.md#github-actions).

```yaml
- uses: actions/checkout@v7
  with:
    fetch-depth: 0
- uses: markoa/guidekeeper@v0.1.0
  with:
    diff: ${{ github.event.pull_request.base.sha }}
```

## Output

Use `--format json` for machine-readable output.

Guidekeeper exits with **0** for a clean scan, **1** for broken references,
or **2** if the scan couldn't run. Advisory warnings don't affect the exit code.

## License

[MIT](LICENSE)
