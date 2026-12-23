# Validating Guidekeeper

## 50 more end-user apps

We pinned [45 apps](benchmarks/products.txt) and kept [five separate](benchmarks/holdout/README.md).
Three fresh reviewers split the apps between them and checked the docs
against the code. We saved their [reviews](benchmarks/product-audit.md)
in `bcff4a2` before scanning. We compared the offline checker at
`8872098` and `f48aa4b`. The reviewers sampled longer manuals.
The results measure this sample, which we also used to develop the checks.

### What we caught

The reviewers found 195 discrepancies in 41 apps. Of the 105 in files
scanned by default, the offline checker caught **29, up from four**.
All [25 selected cases](benchmarks/product-static.txt) now have a test
for the location, rule and evidence. No app code or model checks ran.

| Claim | Caught before | Caught now | Still missed | Outside the scan |
| --- | ---: | ---: | ---: | ---: |
| Settings, versions and defaults | 0 | 15 | 23 | 15 |
| App and API behavior | 0 | 0 | 36 | 20 |
| Commands and build steps | 0 | 6 | 16 | 27 |
| Paths and links | 4 | 8 | 1 | 28 |
| **Total** | **4** | **29** | **76** | **90** |

- [Koel](benchmarks/product-audit.md#koelkoel) recommends `pnpm run dev`.
  The script exists but only prints a removal notice. The checker also
  catches the old PHP and Node minimums.
- [Maybe](benchmarks/product-audit.md#maybe-financemaybe) recommends
  `docker compose build`. Its example only lists prebuilt images. It
  also tells users to restart a service called `app` that doesn't exist.
- [Spotube](benchmarks/product-audit.md#krtirthospotube) lists stable and
  nightly releases. The workflow also accepts beta. The checker found
  the stale job name and a missing variable in the linked workflow.
- [Discourse](benchmarks/product-audit.md#discoursediscourse) links to
  two missing `.gjs` files. Both are caught. A third link opens a real
  file, but the list of official plugins lives elsewhere. That still
  goes undetected, as does Maybe's claim that chat titles are optional.

We count a match only when the report identifies the same problem at
the reviewed location. Guidekeeper caught Uptime Kuma's old Node
minimum in the README. The reviewer cited the contributor guide,
where the same mistake went undetected.

The default scan covered 653 files in 43 apps. Firefly III's `readme.md`
and Fava's `README.rst` fell outside it. Replaying 47 extra Markdown
and MDX files in 29 apps covered 89 of the 90 outside claims. It caught
five more broken links in Standard Notes, Spree and Solidus. The remaining
claim was in reStructuredText. The replay now skips two placeholders in
Uptime Kuma and resolves a Wallabag image under Hugo's `static/` directory.

### Reports on untouched apps

| [Individual reports](benchmarks/reports.txt) | Before | After |
| --- | ---: | ---: |
| Confirmed | 29 | 60 |
| False alarms | 121 | 0 |
| Unverified | 2 | 2 |
| **Total** | **152** | **62** |

We kept all 29 confirmed findings. The 31 new reports cover the 25
target claims, five more copies of Koel's retired script and a second
`docker compose build` in Maybe. Two FreshRSS links still depend on
how the site handles punctuation and accents. We didn't build the site.

- **Maybe (67 false alarms).** Resolve Cursor's `mdc:` links from the
  workspace root. That finds 65 existing files. Two other references
  are examples. Nine genuinely broken links still fail.
- **Spree (34).** Skip inline paths in versioned plans and names of
  repositories to clone. Three broken Markdown links in the plans
  still fail.
- **wger (8).** Skip sibling checkouts and local settings marked as
  ignored by Git.
- **Six other apps (12).** Account for templates, generated paths,
  historical instructions and abbreviated paths.

Guidekeeper flags a missing environment variable only when it finds one
close alternative in a literal Python, JavaScript or TypeScript lookup.
It skips conflicting Gradle settings within a build, ambiguous Compose
files and workflow inputs declared in multiple workflows.

### Planted changes and holdout

In each of the 45 apps we added a valid guide, moved one file, removed
an npm script and renamed a real declaration. Full and `--diff` scans
each caught **135 of 135** changes. All 225 unchanged references stayed
quiet. Both scans suggested the new name in 43 apps. The previous 155
projects passed again, including all 33 earlier static audit cases.
Those suites still have nine known false alarms and nine unverified
reports.

Passing means the planted checks worked and the reports matched the
recorded expectations. The independent review measures what those
checks leave out.

We evaluated the [five holdouts](benchmarks/holdout/evaluation.md)
separately after freezing the checker. The baseline (`92cc964`) and
`bc0969b` produced identical reports. Both caught four of 25 reviewed
claims in default files. All 22 reports came from Thunderbird for Android.
Fourteen were real and eight were false alarms. Both versions missed the
same planted C++ rename in Strawberry.

## Real projects for every grammar

The [language suite](benchmarks/languages.txt) pins 107 projects across
71 grammars. Eighteen grammars have three projects each. The other 53
have one. Each row lists the grammar, GitHub repository, commit, branch,
declaration, line number and source path. Some declarations come from
the project's examples or tests.

### What the reviewers found

Three fresh reviewers checked all 107 projects before the first scan.
The [blind review](benchmarks/language-audit.md) lists what they checked
and links each discrepancy to the pinned revision. They found 149 distinct
problems across 66 projects. Of those, 54 were in files outside the
default scan, including contributor guides and reStructuredText manuals.

| In the 95 cases in default files | Before | After |
| --- | ---: | ---: |
| Matched | 7 | 12 |
| Missed | 88 | 83 |

The five new matches were two moved Swift files in Kingfisher, a stale
locale guide in date-fns, a missing GraphQL example directory and a
removed ESLint config in Apex Recipes. One of the 12 matches points to a
private diagram we couldn't verify outside Modular's public checkout.

Most misses need more context than an explicit file reference. NVM
lists four functions that don't exist without naming their source file.
Two others exist but do something different. In Cowboy, figuring out
whether `make proper` works requires following an include and evaluating
a condition. We didn't run project code or use `--semantic`.

### What Guidekeeper reported

The untouched scans went from **521 reports to 53**. Of the original
reports, 473 disappeared and 48 remain. Five new reports matched the
review. One claim can produce multiple reports. For example, sqlc links
two missing files on one line.

- **45 confirmed** by checking the target or heading in the checkout.
- **7 unverified** references to private docs in Modular.
- **1 false alarm** for an internal index in Modular's public export.

Escaped underscores in Terraform links accounted for 361 false alarms.
Other fixes cover generated doc pages, package-relative paths, Make
variables and paths used as link labels. The [pinned diagnostics](benchmarks/reports.txt)
also catch reports the reviewers missed. This is a regression suite.
The fixes were developed on these same projects.

### Renaming real declarations

For each project, the runner adds a guide that names the declaration and
its file. It checks the guide, renames the identifier throughout that one
file and leaves the guide untouched. Full and `--diff` scans must both
report the stale name and accept the unchanged path. The test doesn't
compile the mutated project.

The first run passed 87 cases. Four failures came from the test changing
a class name while leaving constructors under the old name. The other 16
exposed gaps in the checker, including paths with spaces, Kotlin classes
without bodies and syntax the grammars only partly recognize.

After the fixes, **107 of 107** renames were caught in both modes.
All valid references passed. Guidekeeper suggested 106 correct names
and no wrong ones. In p-limit, both `limitFunction2` and
`limitedFunction` were close enough that it withheld the suggestion.

The [original 48 projects](#planted-breaks-in-48-projects) passed again.
All 92 prior diagnostics were unchanged. Across both sets we checked 155
distinct repositories at `b50f27c` with the default offline checker.

## Language coverage

The [language tests](languages_test.go) cover 71 grammars with 88 small
source files. Each guide names one real declaration and one missing name.
A second test renames each declaration in the source alone. `--diff`
reported all 88 changes and suggested the new names. These examples test
simple renames. They don't cover every kind of declaration.

Of the 73 grammars with definition queries in gotreesitter v0.59.0, the
[license audit](https://github.com/odvcencio/gotreesitter/blob/v0.59.0/docs/licensing.md)
flags jq and Nim as copyleft. We excluded both. Caddy and disassembly
are also excluded. We checked the actual [embedded tables](benchmarks/grammars.py)
on Linux, macOS and Windows builds for amd64 and arm64. All six contained
exactly the 71 selected grammars. Only macOS arm64 ran natively.

On macOS arm64 with Go 1.26.6, the new binary measured 32.4 MiB with
debug info and 25.3 MiB stripped. The previous unstripped build was
24.2 MiB.

## False alarms after the audit

We compared `bfb0e6a` and `b52235f` on the same 48 untouched checkouts.
**30 of 38 false alarms disappeared. All 82 confirmed reports remained.**
No new reports appeared.

| Individual reports | Before | After |
| --- | ---: | ---: |
| Confirmed | 82 | 82 |
| False alarms | 38 | 8 |
| Unverified | 2 | 2 |
| Precision, excluding unverified reports | 68.3% | 91.1% |

The [original breakdown](#findings-in-the-untouched-apps) counts repeated
mentions. Ten reports came from three valid symlinks. One came from a
submodule. The remaining fixes covered five Python commands, four Go
references, three npm scripts, three build outputs, two historical script
mentions, one placeholder and one path attributed to a dependency.

All eight remaining false alarms come from [WeKan](https://github.com/wekan/wekan/blob/3b7b3e9f95e7f21953d81e07738ebe8e9bff74ab/AGENTS.md#L481).
Two guides repeat the same four paths. The surrounding paragraphs explain
that these paths belong to Omi. We kept checking paths like these because
local files can have the same names.

The [audit](benchmarks/audit.md) counts distinct problems. One problem can
produce several reports. We used these projects while developing the fixes,
so the precision estimate applies only to this sample.

## Static checks after the audit

Guidekeeper now catches **36 of 111** independently reviewed problems
in default files, up from 3. It caught all [33 selected cases](benchmarks/static.txt).
We used those examples to design the checks, so this measures regression
coverage. We still need fresh projects to estimate how well they generalize.

| What changed | Cases caught |
| --- | ---: |
| Links to missing Markdown sections | 12/12 |
| GitHub links to files in the same repo | 4/4 |
| Paths in prose, file trees and commands | 10/10 |
| Playwright projects and spec files | 2/2 |
| Node and Go minimum versions | 2/2 |
| Dependencies listed as installed | 1/1 |
| Literal Python environment defaults | 2/2 |

The checks are deliberately narrow. GitHub file links need a matching
origin and a known branch. Guidekeeper skips section checks for recognized
docs generators, computed Playwright project names, complex version ranges
and ambiguous Python defaults.

### New findings on untouched projects

We compared `8acec47` with `7371241` on the same commits, with the same
Git remotes and branch names. All previous findings remained. We reviewed
every added report and found **no new false alarms**.

| Suite | Before | After | Added | New false alarms |
| --- | ---: | ---: | ---: | ---: |
| 20 apps | 52 | 113 | 61 | 0 |
| 28 tools and libraries | 1 | 9 | 8 | 0 |

These are individual reports. One reviewed case in WeKan's driver guide
names four missing files. All four get separate reports. The scan also
found problems outside the review, including seven Vite links to old
changelog headings and a Vitest link to a moved fixture.

- We checked all 38 missing sections against GitHub's rendered headings at
  the pinned commits. Two links to [WeKan's armv6 section](https://github.com/wekan/wekan/blob/3b7b3e9f95e7f21953d81e07738ebe8e9bff74ab/docs/Platforms/FOSS/Container/Docker/CPU-platforms.md#armv6--wired-end-to-end-waiting-on-a-base-image)
  use one hyphen after `armv6`. GitHub uses two. This verification was
  separate from the offline checker.
- We checked 24 missing paths against tracked files and read the surrounding
  instructions. For example, PhotoPrism links to `assets/README.md` while
  the file is named `assets/README`.
- We checked the other seven reports against Playwright configuration,
  manifests and Python settings.

Of the 75 remaining misses in default files, 19 may be worth more
static checks.
The other 56 need context about intent or behavior.

## Independent audit

The figures below describe the original run before these checks were added.

Three fresh AI reviewers checked [20 apps](benchmarks/audit.md) without
seeing Guidekeeper's results. They compared the docs with the code at
the same commits. We committed the review in `282e057` before
scoring and ran the offline checker from `a8ee126` on untouched checkouts.

**Guidekeeper caught 3 of 111 discrepancies in files it reads by default.**
It found Joplin's contributor link and two WeKan sandbox paths. Repeated
mentions explain why those three problems produced 13 reports.

| Primary issue in a default file | Caught | Missed | Example |
| --- | ---: | ---: | --- |
| Paths and links | 3 | 33 | [WeKan](benchmarks/audit.md#wekan) links to headings that no longer exist. |
| APIs and app behavior | 0 | 31 | [Glance](benchmarks/audit.md#glance) reverses the input and return types of `formatTime`. |
| Commands, examples and workflows | 0 | 20 | [Immich](benchmarks/audit.md#immich) suggests a Playwright project and spec that are gone. |
| Versions and defaults | 0 | 17 | [Paperless-ngx](benchmarks/audit.md#paperless-ngx) documents two weeks for a cookie that lasts three. |
| Conflicting instructions | 0 | 7 | [Mealie](benchmarks/audit.md#mealie) allows a ready PR in one guide and requires a draft in another. |

The other **104 discrepancies** appeared in 61 files outside the default
list, including package READMEs and agent skills. Adding those files via
`include` caught three more broken links, in Excalidraw, Immich and Lemmy.
That brought the total to **6 of 215**. We chose those extra files from
the review, so this measures what adding the files alone could recover.

A match had to identify the same problem. For example, Guidekeeper flagged
[PhotoPrism](benchmarks/audit.md#photoprism) for a missing path on the
exact line where two guides disagree about where to put scratch code.
The conflict still counts as missed.

WeKan alone accounts for 12 cases involving stale section links.
The original link check dropped everything after `#` and skipped absolute
URLs, including links back to the same repo. The [command check](commands.go)
can confirm a script exists but cannot tell whether it still runs the
promised tests. The [conflict check](conflicts.go) compares a few tool
and version choices between guides at the same directory level.

These counts describe the discrepancies the reviewers found. They
sampled long manuals and may have missed other problems. We didn't
evaluate `--semantic`, which needs a change to review.

## Planted breaks in 48 projects

[The benchmark](benchmarks/check.py) scans [20 apps](benchmarks/apps.txt)
and [28 tools and libraries](benchmarks/tools.txt) at pinned commits.
It prints existing findings, then adds a guide with eight valid references.
It moves a file, appends `V2` to a function name in the project's source,
and removes an npm script. The guide stays untouched.

Full scans and `--diff` gave the same results for the planted changes.

| Check | Apps | Tools and libraries |
| --- | --- | --- |
| Breaks caught | 60 of 60 | 84 of 84 |
| Unchanged references flagged | 0 of 100 | 0 of 140 |
| Correct rename suggestions | 19 of 20 | 24 of 28 |
| Wrong rename suggestions | 0 | 0 |

Guidekeeper skipped five hints. These renames only test small spelling changes.
A pass also requires `--diff` to leave out all existing findings.

## Findings in the untouched apps

The original checker reported 52 findings across nine apps, counting repeated
instructions separately. **13 findings pointed to three stale paths.**
The benchmark checks one occurrence of each before planting any breaks.

- [Joplin](https://github.com/laurent22/joplin/blob/04730b9334d1057a8fbd9d4514585cdf227408ce/CLAUDE.md#L31) links to `CONTRIBUTING.md`.
  The file is named [CONTRIBUTING](https://github.com/laurent22/joplin/blob/04730b9334d1057a8fbd9d4514585cdf227408ce/CONTRIBUTING).
- [WeKan's AGENTS.md](https://github.com/wekan/wekan/blob/3b7b3e9f95e7f21953d81e07738ebe8e9bff74ab/AGENTS.md#L1124) and
  [CLAUDE.md](https://github.com/wekan/wekan/blob/3b7b3e9f95e7f21953d81e07738ebe8e9bff74ab/CLAUDE.md#L1124) refer to a sandbox
  README and launcher under `Sandboxes/vscodium/` six times each. The Linux
  files live under [Sandboxes/Linux/](https://github.com/wekan/wekan/tree/3b7b3e9f95e7f21953d81e07738ebe8e9bff74ab/docs/Security/Sandboxes/Linux).

A review of the guides and source files found **37 false alarms**.

| App | Count | What Guidekeeper missed |
| --- | ---: | --- |
| [WeKan](https://github.com/wekan/wekan/blob/3b7b3e9f95e7f21953d81e07738ebe8e9bff74ab/AGENTS.md#L481) | 10 | Eight paths belong to another repo. Two mentions describe a deleted script. |
| [Zulip](https://github.com/zulip/zulip/blob/2912e108818aed6e12e28d45fe17936aeecb0d02/AGENTS.md#L361) | 9 | Two valid symlinks account for all nine reports. |
| [Jitsi Meet](https://github.com/jitsi/jitsi-meet/blob/1990e3535d79ad3d246db0837dfdb5cb50c2c08c/CLAUDE.md#L133) | 5 | Three npm scripts run from `tests/`. One path is a placeholder and one belongs to another repo. |
| [PhotoPrism](https://github.com/photoprism/photoprism/blob/0b3d1d45a90a9788915078a9fcbe11e309237a94/internal/config/AGENTS.md#L14) | 4 | Three Go functions such as `pkg/fs.ConfigFilePath` and the pattern `internal/...` look like paths. |
| [Actual](https://github.com/actualbudget/actual/blob/b46933f2844d4baaa5a72386431a8a3f3fcf2f31/AGENTS.md#L390) | 3 | The guide lists build outputs to leave alone. |
| [Mealie](https://github.com/mealie-recipes/mealie/blob/0a33f31f87c353c7cb55c4295c664684522dea66/AGENTS.md#L108) and [Paperless-ngx](https://github.com/paperless-ngx/paperless-ngx/blob/c4b1c264c9e68609b7550378259f257a07f64c1f/AGENTS.md#L40) | 4 | `uv run` can invoke Python and installed tools such as pytest. |
| [Immich](https://github.com/immich-app/immich/blob/c1404a48f30751361513a640122b3201df9e4852/server/AGENTS.md#L24) | 2 | One path is a Git submodule. The other report is for `uv run pytest`. |

Two Immich links remain **unverified**. The [libraries](https://github.com/immich-app/immich/blob/c1404a48f30751361513a640122b3201df9e4852/docs/docs/features/command-line-interface.md#L164)
and [user settings](https://github.com/immich-app/immich/blob/c1404a48f30751361513a640122b3201df9e4852/docs/docs/features/partner-sharing.md#L3)
links fail as relative file paths. Both pages exist under the docs site
root. The benchmark skips the site build, so the rendered links remain untested.

The 28 tools and libraries had one finding, a false alarm for a valid
[symlink in urfave/cli](https://github.com/urfave/cli/blob/9a0fa374c6fae09887236a52febcdab968f4175e/docs/index.md#L38).

## Real cases

Earlier checks with Guidekeeper at `55733b3` found the following issues.

- **SuperPlane** had three missing targets on [d146bef](https://github.com/superplanehq/superplane/tree/d146bef405b1069a772cdf2f468ca7d017458acb)
  and [7f4c9e3](https://github.com/superplanehq/superplane/tree/7f4c9e3cf2927eacc1b2028c4c1ad88020f4ca4f).
  The [key rotation guide](https://github.com/superplanehq/superplane/blob/d146bef405b1069a772cdf2f468ca7d017458acb/docs/design/application-encryption-key-rotation.md#L193)
  points to a missing SQL query. The [billing draft](https://github.com/superplanehq/superplane/blob/d146bef405b1069a772cdf2f468ca7d017458acb/docs/prd/token-usage-and-billing.md#L5)
  links to missing Markdown and PDF slides.
- **Operately** had one stale [GraphQL directory reference](https://github.com/operately/operately/blob/fde47fe4d5e6efd8258e52d7357ce811ad5266c8/.github/copilot-instructions.md#L356)
  on both [fde47fe](https://github.com/operately/operately/tree/fde47fe4d5e6efd8258e52d7357ce811ad5266c8)
  and [e6bcb6a](https://github.com/operately/operately/tree/e6bcb6a17863d070cbf5b04c7aeccda4d1345e7e).
  Before [the test guide fix](https://github.com/operately/operately/compare/a1b202f59ddccf8858ba2c28be9832dad4be6daa...bec25258c037bf2462de8e50ae8824162ea57b7d),
  Guidekeeper also reported `app/test/AGENTS.md` at line 125.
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

Run the tests and four routine suites from the repo root. The benchmark uses
Python 3 and Git to fetch and edit temporary clones. It never runs project code.

```sh
make test
make vet
go test -race -tags "$(cat grammar.tags)" ./...
make build
python3 benchmarks/grammars.py ./guidekeeper
python3 benchmarks/check.py ./guidekeeper
```

The last command checks 200 projects. Select one suite with
`--suite tools`, `--suite apps`, `--suite languages` or `--suite products`.
Use `--cache DIR` to fetch from local clones named `owner__project`.
Run the [holdout](benchmarks/holdout/README.md) separately with
`--suite holdout` once the checker is frozen.

The benchmark pins the GitHub project, commit and default branch.
It checks [individual reports](benchmarks/reports.txt) by file, line, rule
and message. A missing confirmed or unverified report, a returning fixed
false alarm or an unclassified finding fails the run. Known false alarms
may disappear. The [33 earlier cases](benchmarks/static.txt) and
[25 newer ones](benchmarks/product-static.txt) are scored separately
so that repeated reports count once.

To repeat the 45-app replay, use a disposable checkout at each
[product pin](benchmarks/products.txt). Set `include` in `guidekeeper.toml`
to just the distinct `.md` and `.mdx` paths marked **Outside** for that
app in the [review](benchmarks/product-audit.md). Run
`guidekeeper --format json` and compare the file, line and claim.

For the earlier 20-app expanded scan, use a disposable checkout at the [pinned
commit](benchmarks/apps.txt). Set `include` in `guidekeeper.toml` to the
[default patterns](repo.go) plus each document under that app's **Other
files** heading. Run `guidekeeper --format json` there.
