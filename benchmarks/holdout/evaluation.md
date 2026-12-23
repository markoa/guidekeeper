# Five-app holdout evaluation

**Both versions caught four of the 25 reviewed problems in default files.**
They produced identical reports on every checkout. All 22 came from
Thunderbird for Android. Fourteen were real problems and eight were
false alarms. The new static checks made no difference on this sample.

We built the original baseline (`92cc964`) and the current checker
(`bc0969b`) from clean archives. The [pins](projects.txt) and
[independent reviews](audit.jsonl) were unchanged since `bcff4a2`,
before the first scan. We used the offline checker throughout.

| App | Caught | Missed | Outside default scan | Confirmed reports | False alarms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Strawberry | 0 | 6 | 0 | 0 | 0 |
| Plausible | 0 | 1 | 1 | 0 | 0 |
| Paisa | 0 | 8 | 0 | 0 | 0 |
| Thunderbird for Android | 4 | 4 | 7 | 14 | 8 |
| Mindustry | 0 | 2 | 0 | 0 | 0 |
| **Total** | **4** | **21** | **8** | **14** | **8** |

The first three columns count the reviewers' 33 claims. The last two
count everything the checker reported. Ten real problems were absent
from the review. They count toward precision (14/22), but adding them
to the review after seeing the output would bias the comparison.
A match requires the same issue at the reviewed location. Reviewers
sampled the docs, so the totals can't tell us how much drift remains
undiscovered.

## What Guidekeeper caught

These four broken Thunderbird links matched the review.

- [docs/architecture/feature-flags.md:91](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/feature-flags.md#L91) — The debug settings path omits `ui/` before `featureflag/`.
- [docs/architecture/module-structure.md:11](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/module-structure.md#L11) — ADR 0009 is in `docs/engineering/adr/`.
- [docs/engineering/adr/0002-ui-wrap-material-components-in-atomic-design-system.md:19](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/engineering/adr/0002-ui-wrap-material-components-in-atomic-design-system.md#L19) — The Atomic Design System guide is in `docs/architecture/`.
- [docs/engineering/rfcs/0008-portable-profile-data-format.md:5](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/engineering/rfcs/0008-portable-profile-data-format.md#L5) — The linked portable profile technical design is missing.

Guidekeeper also found three stale file references and seven broken
heading links in Thunderbird.

- [docs/contributing/code-quality-guide.md:124](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/contributing/code-quality-guide.md#L124) — The old Spotless script is missing. The plugin now lives in `SpotlessPlugin.kt`.
- [docs/contributing/contribution-workflow.md:216](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/contributing/contribution-workflow.md#L216) — The PR description link points to a missing page. The section is in the linking document at line 220.
- [docs/developer/foldable-device-support.md:61](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/developer/foldable-device-support.md#L61) — `MainActivity.kt` is now in `app-common/`.
- [docs/about.md:8](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/about.md#L8) — `#download` should be `#-download`.
- [docs/about.md:9](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/about.md#L9) — `#contributing` should be `#-contributing`.
- [docs/architecture/README.md:121](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/README.md#L121) — `#effects` should be `#-effects`.
- [docs/architecture/module-organization.md:232](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/module-organization.md#L232) — `#module-structure` should be `#-module-structure`.
- [docs/architecture/ui-architecture.md:263](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/ui-architecture.md#L263) — `#-results` should be `#-results-outcomes`.
- [docs/contributing/git-commit-guide.md:111](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/contributing/git-commit-guide.md#L111) — No heading has the ID `-conventional-commits`.
- [docs/release/developer-checklist.md:18](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/release/developer-checklist.md#L18) — No heading has the ID `-changing-translations-in-the-repo`.

## False alarms

We rendered the five target pages in a temporary book using
[Thunderbird's specified mdBook version](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/install.sh#L9), 0.5.2. We used the
original Markdown and standard HTML renderer without Thunderbird's
theme or external preprocessors. These five IDs exist in the HTML.
The leading hyphen comes from the space after a heading's emoji.

- [docs/architecture/README.md:63](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/README.md#L63) — `#-internal-module`
- [docs/architecture/README.md:117](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/README.md#L117) — `#-screens`
- [docs/architecture/ui-architecture.md:254](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/ui-architecture.md#L254) — `#-view`
- [docs/contributing/contribution-workflow.md:149](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/contributing/contribution-workflow.md#L149) — `#-commit-message-format`
- [docs/contributing/git-commit-guide.md:26](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/contributing/git-commit-guide.md#L26) — `#-commit-types`

The three other reports refer to sample filenames in document templates.

- [docs/engineering/rfcs/0000-rfc-template.md:4](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/engineering/rfcs/0000-rfc-template.md#L4) — The RFC template uses `../technical-designs/NNNN-title.md`.
- [docs/engineering/technical-designs/0000-technical-design-template.md:4](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/engineering/technical-designs/0000-technical-design-template.md#L4) — The technical design template uses `../rfcs/NNNN-title.md`.
- [docs/engineering/technical-designs/0000-technical-design-template.md:5](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/engineering/technical-designs/0000-technical-design-template.md#L5) — The same template uses `../adr/NNNN-title.md`.

## What Guidekeeper missed

These are the 21 reviewed claims in default files. The [frozen review](audit.jsonl)
lists the supporting files and line numbers for each one.

### Strawberry

- [README.md:100](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/README.md#L100) — The README gives Qt 6.4 as the minimum. Windows builds require 6.8.
- [README.md:100](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/README.md#L100) — The same line lists D-Bus as required. CMake treats it as optional.
- [CLAUDE.md:7](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/CLAUDE.md#L7) — The guide says C++17. CMake requires C++20.
- [CLAUDE.md:18](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/CLAUDE.md#L18) — The guide assumes Qt Creator build directories already exist in a fresh checkout.
- [CLAUDE.md:56](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/CLAUDE.md#L56) — Device enumeration uses `*audiodevicelister.cpp` files. There are no `*devicefinder.cpp` files.
- [CLAUDE.md:74](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/CLAUDE.md#L74) — CMake uses conditional source lists. The described `optional_source` helper is absent.

### Plausible

- [README.md:44](https://github.com/plausible/analytics/blob/3716c609063755236239479e92321ab0ef5f147b/README.md#L44) — The README groups 404 tracking with codeless toggles. The settings page lists it under manual setup.

### Paisa

- [docs/reference/config.md:123](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L123) — The retirement schema requires `swr`. The guide says it defaults to 4.
- [docs/reference/config.md:126](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L126) — Omitting the expense filters matches no accounts. The guide promises `Expenses:*`.
- [docs/reference/config.md:139](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L139) — The schema also requires `savings`. The guide promises `Assets:*`.
- [docs/reference/config.md:143](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L143) — The expense calculation averages two years. The guide says three.
- [docs/reference/config.md:161](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L161) — `payment_per_period` is an investment amount. The guide calls it a rate of return.
- [docs/reference/config.md:225](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L225) — The commodity list omits `sif`.
- [docs/reference/config.md:228](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L228) — The provider list omits three accepted Finbodhi providers.
- [docs/reference/config.md:233](https://github.com/ananthakumaran/paisa/blob/d56504ee00b08bb528d0225020b1b550a1cc0ea0/docs/reference/config.md#L233) — The tax category list omits `equity`.

### Thunderbird for Android

- [docs/architecture/feature-flags.md:9](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/feature-flags.md#L9) — Local flags can apply to daily and beta builds too.
- [docs/architecture/feature-flags.md:159](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/feature-flags.md#L159) — The catalog key is `overrides`. The guide uses `override`.
- [docs/architecture/theme-system.md:616](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/architecture/theme-system.md#L616) — The documented wallpaper color option is absent from the theme implementation.
- [docs/release/RELEASE.md:349](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/docs/release/RELEASE.md#L349) — The release symlink is `metadata`. The guide calls it `app-metadata`, the directory containing the targets.

### Mindustry

- [README.md:48](https://github.com/Anuken/Mindustry/blob/40da0047a1b78bd11d384ca5ea82e5722b84e0b5/README.md#L48) — The README describes the debug APK as unsigned. The custom signing configuration only affects release builds.
- [README.md:65](https://github.com/Anuken/Mindustry/blob/40da0047a1b78bd11d384ca5ea82e5722b84e0b5/README.md#L65) — The guide says all entities use definitions in `UnitTypes`. `EffectState` has its own definition.

## Outside the default scan

Both versions caught two more claims when we set `include` to the
seven nested READMEs below in disposable checkouts. Six reports cover
those two claims because one broken link appears five times.

- [core/ui/compose/testing/README.md:3](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/core/ui/compose/testing/README.md#L3) — **Caught on replay.** The Compose testing README links to the removed theme module.
- [feature/notification/README.md:108](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/feature/notification/README.md#L108) — **Caught on replay.** The notification table points to the old `ThemeColors.kt` path on lines 108–112.
- [tracker/README.md:45](https://github.com/plausible/analytics/blob/3716c609063755236239479e92321ab0ef5f147b/tracker/README.md#L45) — **Missed on replay.** Plausible's CI requires the label prefix `tracker-release:`. The guide uses a space.
- [app-k9mail/README.md:9](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/app-k9mail/README.md#L9) — **Missed on replay.** The K-9 metadata directory moved.
- [cli/html-cleaner-cli/README.md:15](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/cli/html-cleaner-cli/README.md#L15) — **Missed on replay.** The HTML cleaner script is in `scripts/`.
- [cli/html-cleaner-cli/README.md:17](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/cli/html-cleaner-cli/README.md#L17) — **Missed on replay.** The HTML cleaner code moved from the app to a library.
- [core/ui/legacy/README.md:13](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/core/ui/legacy/README.md#L13) — **Missed on replay.** The theme directory is gone.
- [core/ui/legacy/designsystem/README.md:13](https://github.com/thunderbird/thunderbird-android/blob/fb74f0127de26d34b8ce0ea5897ed500ec32c389/core/ui/legacy/designsystem/README.md#L13) — **Missed on replay.** The relative link to the Compose design system is one level short.

## Planted changes

Both full and `--diff` scans caught five file moves, five removed npm
scripts and four symbol renames. Both versions returned a failing
benchmark status for the same missed rename in Strawberry.

We renamed [`ThreadTask`](https://github.com/strawberrymusicplayer/strawberry/blob/2bc1a0c9403271bfde380847dfe4634443634fe3/src/engine/gstthreadtaskpool.cpp#L38) to `ThreadTaskV2`. The C++ parser
returned a partial tree. The checker found the new name but also found
`RunThreadTask`. Their similarity scores were 0.909 and 0.870. The
[ambiguity check](../../symbols.go#L182) requires a lead of 0.05.
With a partial parse and no clear replacement, Guidekeeper stays quiet.

To repeat the planted checks, build each revision with `make build` and
run `python3 benchmarks/check.py /path/to/guidekeeper --suite holdout`
from the checkout containing this report. The runner prints aggregate
results. The comparisons above use the JSON reports on untouched pins.
Keep these cases out of routine development. If an app informs a fix,
replace it before using the set to evaluate a future version.
