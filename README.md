# Guidekeeper

Guidekeeper is a read-only static checker that compares your `AGENTS.md`,
Readme, and docs against your code and tells you when they fall out of sync.

## How it works

Guidekeeper runs in two layers.

The first layer is deterministic static analysis. It scans your agent
instruction files and docs, pulls our concrete references (eg. file paths,
globs, shell commands, function and error names) and checks them against your
repo and Git history.

The second layer is LLM-based and optional. It handles the stuff static analysis
can't see, such as rules that still mention existing files and functions, where
the behavior underneath has changed.

On a pull request, the static layer already knows which files changed and which
exact paragraphs in your docs about them. With `--semantic`, Guidekeeper sends
just the diff and those few paragraph to a model and asks: is this still true?

