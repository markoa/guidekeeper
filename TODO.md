# Guidekeeper

## First Go version

- [x] Write down how the CLI should work in the README.
- [x] Run the Python reference tests and build the Go parser prototype.
- [ ] Check a path in `AGENTS.md` from a plain directory. Report the file
      and line in text and JSON. Test exit codes 0, 1, and 2.
- [ ] Check Markdown links, imports, globs, and line ranges. Cover nested
      guides, ignore rules, generated files, placeholders, and symlinks.
- [ ] Read literal commands from guides and check the nearest manifest.
- [ ] Check each literal pytest target without running the tests.
- [ ] Check declarations in named files with Tree-sitter.
- [ ] Report conflicting instructions as advice only.
- [ ] Suggest destinations for files and test directories moved in Git.
- [ ] Compare findings with the Python checker on shared fixtures and
      the pinned pyflow, Operately, and SuperPlane revisions.
- [ ] Compare the merge base with HEAD. Catch code-only breaks and leave
      existing problems out of the report.
- [ ] Run the README examples and record what was tested and what was missed.

## Later

- [ ] Test native builds on Linux, macOS, and Windows, on amd64 and arm64.
- [ ] Package releases with checksums and offer a pinned GitHub Action.
- [ ] Add opt-in semantic checks for passages linked to a change.
