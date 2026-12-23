# Guidekeeper

Guidekeeper checks your `AGENTS.md`, README, and docs against the code in your
repo. It tells you which lines need attention when a file moves, a script
goes away, or a function gets a new name.

Suppose your `AGENTS.md` tells contributors to run

```sh
pytest tests/ifds tests/cli/test_dataflow.py
```

You move the first test suite into `tests/analysis`. The tests pass.
Who remembers to update `AGENTS.md`?

```text
$ guidekeeper
AGENTS.md:28  dead-test-path  pytest target tests/ifds does not exist
                              moved to tests/analysis/ifds in 99cbfc18
1 issue.
```

That's a [real example from pyflow](https://github.com/ZJU-PL/pyflow/blob/0128cfd98dccabf86b82d37e0ca956e1ed8852ba/AGENTS.md#L28).
The second path still works, so Guidekeeper leaves it alone.

## Try it

From this checkout, with Go 1.24 or later, run

```sh
go install .
```

Then run `guidekeeper` in the directory you want to check, or point it at
one with `guidekeeper --root ../my-project`.

Guidekeeper reads files locally. It never runs the commands in your docs,
changes your files, or sends your code anywhere. The binary works without
Go or Git. With Git installed, it can also suggest where a file went.

## Check a pull request

```sh
guidekeeper --diff origin/main
```

This catches a move even if you never touched the guide. It checks two
snapshots, your last common commit with `origin/main` and your branch's
`HEAD`, and reports only new problems. An old broken link stays out of the
way, even if you added a paragraph above it.

You need Git and enough history to find the common commit. In GitHub
Actions, set `fetch-depth: 0` on the checkout step. To check uncommitted
changes too, run `guidekeeper` without `--diff`.

## What gets checked?

In agent instructions, Guidekeeper checks paths and globs in backticks,
Markdown imports like `@docs/setup.md`, and commands in backticks or shell
blocks.

| If you write | Guidekeeper looks for |
| --- | --- |
| `./src/session.go:12-20` | A file with lines 12 through 20 |
| `src/**/*.ts` | At least one matching file |
| `npm run test:unit` | A script named `test:unit` in the nearest `package.json` |
| `make test` or `just test` | A target in a Makefile or a recipe in a justfile |
| `cargo run --bin server` | A declared or automatically discovered binary |
| `uv run serve` | A script in `pyproject.toml` |
| `pytest tests/api test_cli.py::test_help` | The directory and the file |

It also understands `pnpm run`, `yarn run`, `bun run`, `python -m pytest`,
and `uv run pytest`.

In **all** the docs it reads, Guidekeeper checks local Markdown links
and statements that name both a declaration and its file. For example,

```md
The function `OpenSession()` is defined in `./src/session.go`.
```

Guidekeeper uses Tree-sitter to look for `OpenSession` in that file.
A function with the same name in another package won't fool it. This
works for Go, JavaScript, TypeScript (including TSX), Python, and Rust.

A passing check means the references it could verify still resolve.
It can't tell whether the function still does what you say it does.
It skips ambiguous references, shell variables, and tutorial commands
in ordinary Markdown.

## Which files?

By default, Guidekeeper reads the root `README.md`, Markdown under `docs/`,
and these files anywhere in the tree

- `AGENTS.md` and `CLAUDE.md`
- `COPILOT_INSTRUCTIONS.md` and `.github/copilot-instructions.md`
- `.cursor/rules/**`, including the globs in rule headers

To pick your own files, put a `guidekeeper.toml` at the root.
`include` replaces the defaults.

```toml
include = ["**/AGENTS.md", "README.md", "handbook/**/*.md"]
ignore_symbols = ["GeneratedClient"]
```

## Output

Use `--format json` for a list of findings under `issues`. Each finding
includes the file, line, rule code, severity, message, and any rename hint.

Guidekeeper exits with **0** for a clean scan, **1** for broken references,
and **2** if the scan couldn't run. Disagreements between guides, like
“Use Jest” and “Use Vitest”, are advisory and never fail the build.

## License

[MIT](LICENSE)
