# HTML-Validation Ignore Re-Triage Ritual (#216)

`scripts/check-html-valid.sh` validates the golden corpus with the Nu Html
Checker (vnu.jar). Local runs and CI use the SAME build: the version is pinned
in `scripts/vnu-version.txt` and the gate script refuses any jar that reports a
different one. Its ignore list is DOCUMENTED debt against that one snapshot,
and this doc owns the re-triage ritual for the day the pin moves.

## The ritual (on a validator bump)

The validator project publishes only a moving `latest` release, so CI downloads
it on every run while the pin holds the version. When upstream moves on, the
gate goes red BY DESIGN (a pin mismatch naming both versions) until the pin is
bumped. That red is the trigger for this ritual:

1. Run the raw report with the NEW build and attribute hits per ignore class:

   ```bash
   # Fetch the build CI now resolves, rebuild the corpus exactly like the
   # script does, then keep the raw log:
   curl -fsSLo /tmp/vnu-new.jar https://github.com/validator/validator/releases/latest/download/vnu.jar
   java -jar /tmp/vnu-new.jar --version
   WORK=$(mktemp -d)   # ... (see scripts/check-html-valid.sh corpus loop)
   find "$WORK" -name '*.html' -print0 | xargs -0 java -jar /tmp/vnu-new.jar > /tmp/vnu-report.txt 2>&1

   # Per-class hit counts: split IGNORE_RE on top-level '|' arms and
   # grep -cE each against the report.
   ```

2. Bump `scripts/vnu-version.txt` to the version the new jar reports (the pin
   mismatch message names it). The next local gate run downloads the new
   build; the old jar under `~/.cache/tc/` can be deleted.
3. **Zero-hit classes → prune** from `IGNORE_RE` (an ignore that matches
   nothing is noise; the class either left the corpus or the validator
   caught up). Prune in the SAME commit as the pin bump.
4. **New unignored errors → real fixes** (fix forward, never grow the list
   for a real spec violation) or a NEW documented class when it is
   validator staleness (state the reason inline, like the existing arms).
5. Update the per-class table below with the new counts and the vnu
   version/date.
6. Run the gate: `bash scripts/check-html-valid.sh` must end with
   `HTML validation clean: N golden files, M documented ignore classes.`
   Local and CI report the same thing because they run the same jar.

## Per-class ledger (2026-12-22, vnu 26.12.22 / pinned)

Raw errors: 130 over 371 goldens; ALL absorbed by the 3 arms (gate green).

| Arm (abbreviated)                                   | Hits today | Verdict                                                     |
| --------------------------------------------------- | ---------- | ----------------------------------------------------------- |
| `hx-*` attribute not allowed                        | 121        | KEEP, htmx dialect, validator lag                           |
| `interestfor` not allowed                           | 3          | KEEP, Interest Invokers (Chrome 134 / Firefox 141), vnu lag |
| `outside an @scope rule in a style element in body` | 6          | KEEP, view-transition pseudos in a body style fragment      |

Decision rule for prune candidates: an arm stays only while it has hits under
the pinned build. The 2026-12-16 bump from vnu 20.6.30 (the build the local
gate ran before the pin, bundled by the nixpkgs html5validator) pruned the
other 10 arms, all at 0 hits under 26.12.12.

Re-triaged on 2026-12-17 after the pin moved 26.12.12 → 26.12.17 (CI's HTML
job downloads the latest release, so the old pin failed every pull request
before it checked a file): 371 goldens, 130 raw errors, the same number as
under 26.12.12 — 124 attribute errors (the `hx-*` and `interestfor` arms) and
6 body-style rules — and the gate reports the same 3 ignore classes. No prune
candidate, so only `scripts/vnu-version.txt` moved.

Re-triaged on 2026-12-22 after the pin moved 26.12.17 → 26.12.22 (same trigger:
the HTML job failed on a documentation pull request before it checked a file):
371 goldens, 130 raw errors, 121 / 3 / 6 across the three arms, none unignored.
No prune candidate, so only `scripts/vnu-version.txt` moved again.
