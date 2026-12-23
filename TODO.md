# Guidekeeper

## First Go version

- [x] Write down how the CLI should work in the README.
- [x] Run the Python reference tests and build the Go parser prototype.
- [x] Check a path in `AGENTS.md` from a plain directory. Report the file
      and line in text and JSON. Test exit codes 0, 1, and 2.
- [x] Check Markdown links, imports, globs, and line ranges. Cover nested
      guides, ignore rules, generated files, placeholders, and symlinks.
- [x] Read literal commands from guides and check the nearest manifest.
- [x] Check each literal pytest target without running the tests.
- [x] Check declarations in named files with Tree-sitter.
- [x] Report conflicting instructions as advice only.
- [x] Suggest destinations for files and test directories moved in Git.
- [x] Compare findings with the Python checker on shared fixtures and
      the pinned pyflow, Operately, and SuperPlane revisions.
- [x] Compare the merge base with HEAD. Catch code-only breaks and leave
      existing problems out of the report.
- [x] Support broad scans and working-tree comparisons.
- [x] Add opt-in semantic checks for passages linked to a change.
- [x] Run the README examples and record what was tested and what was missed.

## Later

- [ ] Test native builds on Linux, macOS, and Windows, on amd64 and arm64.
- [ ] Package releases with checksums and offer a pinned GitHub Action.
