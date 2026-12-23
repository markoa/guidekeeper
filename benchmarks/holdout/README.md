# Held-out applications

These five checkouts are separate from the 45 apps used to plan fixes.
The reviews were written before any scan. Keep the case-level evidence
in this directory out of development and routine test updates.

The [first independent evaluation](evaluation.md) compares `92cc964`
with `bc0969b` and accounts for every report on the untouched apps.

Once a candidate is frozen, compare it with the baseline on the same
commits. From the repository root run

```sh
python3 benchmarks/check.py ./guidekeeper --suite holdout
```

This reports totals for the planted checks and the number of untouched
reports. Report volume alone cannot tell you whether a checker improved.
Use a separate evaluator to compare real claims against the frozen review.
The audit file has one JSON record per app. Each finding gives the file,
line, claim and evidence. If you use a case to design a fix, move the app
into the regular suite and replace it with a fresh holdout.
