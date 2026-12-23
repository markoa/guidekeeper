# Guidekeeper CLI

Run `guidekeeper` in the current directory or `guidekeeper ../my-project`
to check another directory. Inside a Git checkout, the scan starts at
the repository root and includes untracked files.

| Command | What it reports |
| --- | --- |
| `guidekeeper --diff origin/main` | New broken references on the branch, comparing the merge base with committed HEAD |
| `guidekeeper --affected HEAD` | References affected by staged, unstaged or untracked changes |
| `guidekeeper --broad` | Extra guesses about bare names, inline paths and tutorial commands |
| `guidekeeper --format json` | Findings in `issues`, timing in `elapsed_ms`, and semantic check results |

Use `--affected REF` for the working-tree behavior of Docdrift 0.4.0's
`--diff REF`. Use `--diff` for PRs. It ignores old issues when the line
number changes and detects breaks even when the guide stays untouched.

## Local scans

The scanner reads regular files up to 2,000,000 bytes. It skips symlinks.
Git supplies the tracked and non-ignored untracked file list. Without Git,
Guidekeeper walks the directory, skips `.git` and applies local `.gitignore`
patterns, including nested rules and negation. Global Git excludes and
`.git/info/exclude` only apply to Git's file list.

Checks favor explicit references such as `./src/app.go` and statements
like “`Open()` is defined in `./src/app.go`.” A bare name can mean many
things. Use `--broad` for manual review if you want to see those guesses.

## Optional review

```sh
guidekeeper --diff origin/main --semantic
```

This needs `OPENAI_API_KEY` when there are linked changes. It sends the
selected paragraphs and diffs to OpenAI in one request. With `--affected`,
that can include uncommitted and untracked content. Review the changes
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

This checkout includes a composite action that builds from source. To
check Guidekeeper itself, use these steps in a job with read access.

```yaml
- uses: actions/checkout@v4
  with:
    fetch-depth: 0
- uses: ./
  with:
    diff: origin/main
```

Leave out `diff` for a full scan. No key is needed for either static scan.
