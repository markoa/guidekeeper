# Guidekeeper CLI

Run `guidekeeper` in the current directory or `guidekeeper ../my-project`
to check another directory. Inside a Git checkout, the scan starts at
the repository root and includes untracked files.

| Command | What it reports |
| --- | --- |
| `guidekeeper --diff HEAD` | New problems in uncommitted changes |
| `guidekeeper --diff origin/main` | New problems on the branch, including uncommitted changes |
| `guidekeeper --format json` | Findings in `issues`, timing in `elapsed_ms`, and semantic check results |

`--diff REF` compares the merge base of `HEAD` and `REF` with your files
on disk. It includes staged and unstaged changes and non-ignored untracked
files. It ignores old issues when the line number changes and detects
breaks even when the guide stays untouched.

## Local scans

The scanner reads regular files up to 2,000,000 bytes. A symlink that
resolves inside the checkout can satisfy a path reference. Guidekeeper
doesn't scan documents through symlinks or descend into Git submodules.

Git supplies the tracked and non-ignored untracked file list. Without Git,
Guidekeeper walks the directory, skips `.git` and applies local `.gitignore`
patterns, including nested rules and negation. Global Git excludes and
`.git/info/exclude` only apply to Git's file list.

For a statement like “`OpenSession()` is defined in `./session.go`,”
Guidekeeper checks declarations in that file. If the name is missing,
it suggests a similar name when there's one clear match. It skips names
listed in `ignore_symbols`. A bare mention like `OpenSession()` stays quiet.

## Supported languages

Guidekeeper uses [71 Tree-sitter grammars](grammar.tags) to check named
declarations. The [language tests](languages_test.go) show an example for
each grammar. Support varies by syntax. For example, a guide can say
“`Accounts.create_user/1` is defined in `lib/accounts.ex`.” Guidekeeper
looks for `create_user` in that file. It doesn't check the module or arity.

If the parser recovers only part of a file, Guidekeeper reports a rename
only when it finds one close replacement and the old name is absent even
as text. It skips files it can't parse and ambiguous `.m` files that could
be Objective-C or MATLAB.
Path and link checks still run. Command checks depend on the build tool.

## Building from source

Use `make build` for a local binary or `make install` to put it on Go's
install path. Both strip debug info. For a build with debugging symbols,
run this from the checkout in a POSIX shell.

```sh
go build -tags "$(cat grammar.tags)" .
```

The CLI entry point requires the subset and license flags in
`grammar.tags`. Plain `go build .` and `go install .` omit those flags.

## Optional review

```sh
guidekeeper --diff origin/main --semantic
```

This needs `OPENAI_API_KEY` when there are linked changes. It sends the
selected paragraphs and diffs to OpenAI in one request. This can include
uncommitted and untracked content. Review the changes
first and only enable this on code you can share. Keep keys out of
untrusted pull request jobs.

The defaults in `guidekeeper.toml` are

```toml
[semantic]
provider = "openai"
model = "gpt-5-mini"
max_paragraphs = 15
```

Oversized paragraphs and diffs are skipped. JSON reports the counts in
`semantic_omitted`. Model findings and disagreements between guides are
advisory. A provider failure retains static results and exits with code 2.

## GitHub Actions

Save this workflow as `.github/workflows/guidekeeper.yml`. The Action
builds Guidekeeper from source and checks for new problems on each pull request.

```yaml
name: Guidekeeper
on: pull_request
permissions:
  contents: read
jobs:
  docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0
      - uses: markoa/guidekeeper@v0.1.0
        with:
          diff: ${{ github.event.pull_request.base.sha }}
```

Leave out `diff` for a full scan. No key is needed for either static scan.
