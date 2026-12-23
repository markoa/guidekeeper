# Checking Guidekeeper against Docdrift 0.4.0

The Go CLI at `55733b3` and the Python reference at
`900959725d07fdf03727515da2ab71d4a66e57f9` agreed on the findings below.
These results cover specific fixtures and snapshots. They don't measure
how often either tool misses a real documentation problem.

## 28 open source projects

| Check | Result for each CLI |
| --- | --- |
| Untouched snapshots | One shared false positive |
| Planted breaks, full scan | 84 of 84 caught |
| Planted breaks, diff scan | 84 of 84 caught |
| Unchanged controls | 0 of 140 flagged in either mode |

The archive didn't include the original 74-break harness. GitHub rejected
the 28 commit IDs in the parser sample, so we pinned [fresh revisions of
the same projects](benchmarks/projects.txt) and built a new comparison.

For each project, [the script](benchmarks/compare.py) scans a clean clone,
adds a guide with eight valid references, then changes three targets in
one commit. It moves a fixture file, renames a declaration in the project's
own source, and removes a fixture npm script. The guide stays untouched.
The five controls cover a path, a link, a script, a pytest target, and
the source file whose declaration changed.

The comparison checks exit status and the complete JSON issue list,
including file, line, rule, message, severity, and hint. It ignores timing.
Both tools reported [a link in urfave/cli](https://github.com/urfave/cli/blob/9a0fa374c6fae09887236a52febcdab968f4175e/docs/index.md#L38).
The target is a valid symlink to the root code of conduct. Both skip symlinks.

## Real cases

- **SuperPlane** had three missing targets on [d146bef](https://github.com/superplanehq/superplane/tree/d146bef405b1069a772cdf2f468ca7d017458acb)
  and [7f4c9e3](https://github.com/superplanehq/superplane/tree/7f4c9e3cf2927eacc1b2028c4c1ad88020f4ca4f).
  The [key rotation guide](https://github.com/superplanehq/superplane/blob/d146bef405b1069a772cdf2f468ca7d017458acb/docs/design/application-encryption-key-rotation.md#L193)
  points to a missing SQL query. The [billing draft](https://github.com/superplanehq/superplane/blob/d146bef405b1069a772cdf2f468ca7d017458acb/docs/prd/token-usage-and-billing.md#L5)
  links to missing Markdown and PDF slides.
- **Operately** had one stale [GraphQL directory reference](https://github.com/operately/operately/blob/fde47fe4d5e6efd8258e52d7357ce811ad5266c8/.github/copilot-instructions.md#L356)
  on both [fde47fe](https://github.com/operately/operately/tree/fde47fe4d5e6efd8258e52d7357ce811ad5266c8)
  and [e6bcb6a](https://github.com/operately/operately/tree/e6bcb6a17863d070cbf5b04c7aeccda4d1345e7e).
  Before [the test guide fix](https://github.com/operately/operately/compare/a1b202f59ddccf8858ba2c28be9832dad4be6daa...bec25258c037bf2462de8e50ae8824162ea57b7d),
  both scanners also reported `app/test/AGENTS.md` at line 125.
  The full count fell from two to one. Guidekeeper's `--diff HEAD^`
  reported zero new issues on the fix.
- **pyflow** matched the README example exactly. Between
  [c444393](https://github.com/ZJU-PL/pyflow/tree/c444393c5052ee356f5974b84992cf305cce4b3d)
  and [0128cfd](https://github.com/ZJU-PL/pyflow/blob/0128cfd98dccabf86b82d37e0ca956e1ed8852ba/AGENTS.md#L28),
  only the first pytest target moved. Git identified the [destination](https://github.com/ZJU-PL/pyflow/commit/99cbfc1880e2840fc916a1cd9c93ce90110259fc).
  The pre-move, corrected and removed instructions passed.
  Adding a pipe preserved the finding.

## Limits

- The advisory conflict heuristic caught **0 of 32** planted disagreements
  and flagged **0 of 32** compatible edits in the [Context Clash paired edits](https://github.com/aditi-p31/context-clash/blob/1c242699feffc0b4a5389aaf49c279fe2f097b90/benchmarks/paired-guide-edits.json).
  This was a replay of synthetic edits. A clean scan says little about
  whether two guides agree.
- A line range can still exist after its example moves. Static checks
  only verify the bounds.
- Semantic tests used a mock reviewer. They cover selection, input limits,
  invalid replies and missing credentials. No live provider call was made.
- All six Linux, macOS and Windows builds for amd64 and arm64 compiled
  with CGO disabled. Only macOS arm64 ran natively. The Action's shell
  step ran locally. Hosted CI and the other native builds remain unverified.

## Reproduce

Use a disposable installation of the reference archive with its Python
dependencies installed. The benchmark downloads public commits and only
edits temporary clones. It never runs commands from the guides.

```sh
go test ./...
go vet ./...
go test -race ./...
CGO_ENABLED=0 go build -o /tmp/guidekeeper .

python benchmarks/fixtures.py /tmp/guidekeeper /path/to/docdrift
python benchmarks/compare.py /tmp/guidekeeper "$(command -v docdrift)"
python /path/to/docdrift/benchmarks/replay_pyflow.py /path/to/pyflow
```

To replay pyflow with Guidekeeper, make a copy of the reference script.
In `scan()`, use `[*cli, "--format", "json", str(path)]` for the command
and run the copy with `--cli /tmp/guidekeeper`.

The reference suite passed all 18 tests. Fourteen call the CLI directly.
The [fixture adapter](benchmarks/fixtures.py) pairs all 25 calls. For
`--diff`, it removes findings already present at the base from Docdrift's
expected output. For example, when a file shrinks, Guidekeeper reports
only the line ranges that went out of bounds in that change.
