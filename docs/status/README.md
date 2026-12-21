# Docs-Health Status Index — `docs/status/`

**Updated:** 2026-12-21 | **Maintainer ritual:** docs-health AUDIT (see the 2026-11-04 corpus
close-out sweep + self-review reports for method and gates).

This directory holds point-in-time session status reports. Historical value, not living docs.

## Layout

| Path                                                                           | Contents                                                                                                                                                                                                                                                                                                                                                                                                          |
| ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `2026-12-*.md`                                                                 | Live reports (10 files; oldest `2026-12-11`, newest `2026-12-21`) — the 2026-09 to 2026-11 reports are archived (cadence ritual, batches 1 to 5); newest first                                                                                                                                                                                                                                                    |
| `archived/2026-11-04_03-27_docs-health-corpus-close-out-sweep.md`              | 2026-0* corpus close-out sweep report + 204-file archive manifest + postmortem                                                                                                                                                                                                                                                                                                                                    |
| `archived/2026-11-04_03-35_docs-health-corpus-sweep-status-and-self-review.md` | Sweep self-review: done/partial/gaps, defect list, next-50                                                                                                                                                                                                                                                                                                                                                        |
| `archived/` (331 report files + `ARCHIVE-MANIFEST.md`)                         | Archived reports — the 2026-11-04 and 2026-12-16 batches carry an inline verdict on every numbered and table row; the 2026-12-21 batch (98 reports) carries a routed arrow to its TODO_LIST row or a recorded-as-stated verdict, nothing re-verified. Closed history; links inside are quoted as written (lychee-excluded by policy).; the five 2026-12-01 reports moved the day after that pass (cadence ritual) |

## Kept-open reports

None as of 2026-12-21 — the five kept-open 2026-09 reports were archived by the cadence ritual (their open rows are routed into `TODO_LIST.md` / `ROADMAP.md`; see `archived/ARCHIVE-MANIFEST.md`).

## Convention

- New reports: `YYYY-MM-DD_HH-MM_name.md`, newest insight first, honest gaps section mandatory.
- Annotate, never rewrite: bare rows in struck tables are OPEN items by design; verdicts are
  `done — evidence` / `**Won't implement…**` / `**NOT-DO…**` / `**→ routed TODO_LIST #N**`.
- Fully-resolved reports move to `archived/` AFTER `annotate.go check-rows` passes AND a
  bare-data-row scan (wholly-unstruck tables are invisible to check-rows — the 2026-11-04 lesson).
- Forward-looking items are harvested into `TODO_LIST.md` with provenance; the report itself
  never becomes the backlog.
