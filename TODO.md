# Guidekeeper

## Before shipping v0.1.0

- [x] [Compare the frozen checker with the original baseline](benchmarks/holdout/evaluation.md)
      on all five holdout apps. Check the blind reviews and verify every report.
- [ ] Review the diagnostics a developer sees locally and in a pull
      request. Make sure each one points to the problem and explains
      what to check.
- [ ] Try a clean install and a minimal GitHub Actions workflow in a
      fresh repository. Verify that a code-only change breaks the check
      and correcting the guide makes it pass.
- [ ] Show one real example in the README, from stale instruction to
      fix. Keep the opening and the quick start short.
- [ ] Package the release with checksums and a pinned GitHub Action.
      Test the release artifacts before publishing v0.1.0.

## After shipping

- [ ] Try Guidekeeper on SuperPlane and Operately for a few weeks.
      Record which PR findings led to a fix, which were noise and what
      reviewers caught that Guidekeeper missed.

## First Go version

- [x] Write down how the CLI should work in the README.
- [x] Check a path in `AGENTS.md` from a plain directory. Report the file
      and line in text and JSON. Test exit codes 0, 1, and 2.
- [x] Check Markdown links, imports, globs, and line ranges. Cover nested
      guides, ignore rules, generated files, placeholders, and symlinks.
- [x] Read literal commands from guides and check the nearest manifest.
- [x] Check each literal pytest target without running the tests.
- [x] Check declarations in named files with Tree-sitter.
- [x] Report conflicting instructions as advice only.
- [x] Suggest destinations for files and test directories moved in Git.
- [x] Check real projects and test planted breaks in full and diff scans.
- [x] Compare the merge base with the working tree. Catch code-only
      breaks and leave existing problems out of the report.
- [x] Suggest similar declarations in the file named by the guide.
- [x] Add opt-in semantic checks for passages linked to a change.
- [x] Run the README examples and record what was tested and what was missed.

## Language coverage

- [x] Enable the 71 grammars with definition queries that pass the
      dependency's license filter. Exclude jq and Nim from the 73 candidates.
- [x] Check definitions and rename suggestions in guides and PRs.
      Skip ambiguous files. Require stronger evidence for partial parses.
- [x] Test each grammar with a real declaration and a missing name.
- [x] Strip debug info from distribution builds and verify the embedded
      grammar set, including the GitHub Action.
- [x] Rerun the 48 pinned projects and [compare results](VALIDATION.md#language-coverage) with the baseline.

### Real projects for every grammar

- [x] Pin a new open-source project for every grammar and several for
      widely used languages.
- [x] Have fresh reviewers check guides and docs against each checkout
      before running Guidekeeper. Record the evidence and scope.
- [x] Compare the untouched scans with the independent review. Separate
      real misses, false alarms and files outside the default scan.
- [x] Rename real declarations and check valid references, new errors and
      rename hints in full and PR scans.
- [x] Investigate failures, add regression tests and [rerun all 155 projects](VALIDATION.md#real-projects-for-every-grammar).

### Follow up on the [blind review](benchmarks/language-audit.md)

- [ ] Check inventories of shell functions against a named script. NVM
      lists four missing functions and misstates what two others do.
- [ ] Check build targets behind local Make includes and Bazel labels.
      Cover Cowboy and Modular without running their build tools.
- [ ] Test whether the semantic checker can spot behavior changes in
      examples such as Beehave’s traversal order and cJSON’s number limit.
- [ ] Distinguish an intentionally private index from a broken link in
      Modular's exported guides. Recheck the seven uncertain reports.

## App benchmarks

- [x] Add 20 apps and [review existing findings](VALIDATION.md#findings-in-the-untouched-apps).
- [x] [Audit the same apps independently](VALIDATION.md#independent-audit)
      and separate missed checks from files outside the default scan.

### 50 more end-user applications

- [x] Pin 45 apps for comparison and five for a separate holdout. Cover
      desktop, mobile, web, finance, commerce, collaboration and games.
- [x] Have fresh reviewers trace claims to the pinned source before
      scanning. Check app behavior as well as setup and contributor docs.
- [x] Run the offline benchmarks. Keep the holdout out of the routine suite
      and out of decisions about which checks to build.
- [x] [Record matches, misses, out-of-scope claims and false alarms](VALIDATION.md#50-more-end-user-apps)
      for the 45 comparison apps.

### Static checks from the [45-app review](benchmarks/product-audit.md)

- [x] Pin the [25 selected misses](benchmarks/product-static.txt) and
      reject the 121 false alarms before changing the checker. Protect
      all 29 confirmed and two uncertain findings.
- [x] Fix Cursor links, examples, historical paths, proposals, generated
      files and references to other checkouts. Keep broken links visible.
- [x] Check five path claims, including test commands and negative globs.
- [x] Compare nine version claims with package and build settings.
- [x] Check three renamed environment variables and one retired script.
- [x] Check two Compose commands, two development settings and three
      workflow claims against the files they describe.
- [x] [Rerun the 200 routine projects](VALIDATION.md#50-more-end-user-apps).
      Review new findings individually and keep the five holdouts separate.

### Remaining app cases

- [ ] Evaluate the 25 borderline cases before adding framework-specific
      parsers. Start with literal settings and CLI argument declarations.
- [ ] Test semantic review on the other 51 misses. Start with API and
      permission claims in Maybe and FreshRSS. Track files outside the
      default scan separately.

### 33 static cases from the [independent review](benchmarks/audit.md)

- [x] Check 12 WeKan links to missing sections. Cover duplicate headings,
      explicit anchors, links within a page and links between pages.
- [x] Resolve four GitHub file links against the checkout. Check the
      repository and branch before treating the target as local.
- [x] Check ten file references in code spans, file trees and commands.
      Cover missing source files, directories, dotfiles and scripts.
- [x] Check two Playwright references, a named project and a test file.
- [x] Compare Node and Go minimum versions with the nearest manifest.
- [x] Check the dependencies a guide says are in package.json.
- [x] Compare two documented environment defaults with literal values in code.
- [x] Test valid examples and code-only changes. Rerun all 48 projects,
      review every new finding and [count false alarms separately](VALIDATION.md#new-findings-on-untouched-projects).

### Reduce false alarms on the pinned projects

- [x] Protect all 82 confirmed reports before changing the checker.
      Track the 38 false alarms and two unverified links separately.
- [x] Recognize ten references to valid symlinks and one submodule
      without reading outside the checkout.
- [x] Recognize Python and declared tools in five `uv run` commands.
- [x] Check three Go identifiers and one `...` package pattern.
- [x] Resolve three npm commands in the directory the guide specifies.
- [x] Recognize three build outputs and one directory placeholder.
- [x] Distinguish two historical mentions of a deleted script and one
      file explicitly attributed to another project.
- [x] Rerun all 48 projects and [compare individual findings](VALIDATION.md#false-alarms-after-the-audit) in addition
      to the planted breaks and unchanged references.

### Further checks

- [ ] Test the new checks on fresh projects before estimating precision
      beyond the 48 repos used to tune them.
- [ ] Evaluate the other 19 borderline cases before adding specialized
      parsers. Include Go build tags and CLI option declarations.
- [ ] Use the 56 remaining cases to test semantic review of behavior,
      workflows, conditional defaults and conflicting instructions.
- [ ] Test semantic review on the eight remaining WeKan references to
      Omi files. The guide switches repositories across paragraphs.

## Semantic conflict detection

Can an agent follow both instructions while doing the same task?

- [ ] With `--semantic`, compare new or edited instructions with rules in
      other guides, even when no code changed. Include plain prose.
- [ ] Replay the [app audit](benchmarks/audit.md) cases involving
      conflicting instructions. Cover Mealie's draft PR rule and
      Home Assistant's exceptions to the PR template.
- [ ] Use directory scope and rule globs to find instructions that apply
      to the same files. Keep headings, conditions and exceptions with
      each rule. Send only the relevant passages to the model.
- [ ] Ask the model to describe a task where following one rule would
      violate the other. Skip uncertain cases and intentional overrides.
      For example, a ban on editing during a build still allows reading.
- [ ] Verify both source locations and show them alongside a short
      explanation. Keep warnings advisory and avoid repeating a conflict
      already caught by the static checks.
- [ ] Replay the [Context Clash pairs](VALIDATION.md#limits). Count an
      exact hit only when both lines match. Track missed conflicts, false
      alarms and skipped pairs separately. The static checker caught
      0 of 32 conflicts and flagged 0 of 32 compatible edits.

## Later

- [ ] Test native builds on Linux, macOS, and Windows, on amd64 and arm64.
