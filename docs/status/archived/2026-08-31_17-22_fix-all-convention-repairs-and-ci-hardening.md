# Status Report — Fix-All: Convention Repairs & CI Hardening

**Date:** 2026-08-31 17:22 CEST
**Scope:** This session's "fix it all" continuation — closing every loose end from the 16:12 branch-consolidation report, plus honest ledger of what that cost.
**HEAD:** `master` @ `0df7044` (clean, pushed, CI + Website + deploy green)
**Format note:** `.md` per explicit user request (skill default is HTML; repo convention matches).

---

## a) FULLY DONE

1. ~~**`StatToneIsValid()` shipped** — map-driven off `statTileLookup` (new tone constants can't fall out of sync), plus `enums_test.go` table entries. The convention violation from the merged PR is closed.~~ done at `251bbd8`
2. ~~**Golden coverage pinned:** 10 new HTML goldens (5 tones + unknown-falls-back-blue + 4 outline button variants) via two new `golden.AssertSnapshots` sweeps.~~ done at `251bbd8`
3. ~~**First visual coverage for StatCard ever:** 6 PNGs (green tone light+dark, red tone, outline danger light+dark, outline warning) generated under the pinned Chromium/font environment and verified passing without `-update`.~~ done at `251bbd8`
4. ~~**Demo showcase:** new "Stat Card Tones" grid (all five tones with fitting icons) + outline variants row next to the filled buttons.~~ done at `251bbd8`
5. ~~**Docs inventory honest again:** FEATURES.md Button (9 variants) + StatCard (Tone) rows; SKILL.md catalogue row (config-dir skill turned out to symlink the repo copy — investigated before committing, not an intruder); drift-guard counts refreshed (52 IsValid, 72 goldens) in README/ROADMAP/website sections.ts.~~ done at `251bbd8`
6. ~~**Master-red alerting shipped:** `scripts/check-master-green.sh` + daily `Master Red Alert` workflow (05:23 UTC) opening/updating one tracking issue while CI or Website is red. Green path verified **live against the real repo** (local run + a `workflow_dispatch` run, 14s, success); red-path jq expressions fixture-tested.~~ done at `251bbd8`
7. ~~**`check-module-sync.sh` covers visualtest** (8 modules) — the exact drift class that aborted Visual Regression is now a <100ms guard.~~ done at `251bbd8`
8. ~~**`release.sh` hardened:** step 10b re-tidies root + 6 sub-modules + visualtest (GOWORK=off, mirroring CI), stages go.sum diffs into the re-add commit, and step 10c fails loudly unless a second tidy is a no-op — the same invariant CI enforces. The 9-day-red trap is structurally closed.~~ done at `251bbd8`
9. ~~**golangci-lint pinned to v2.13.2** in CI (was `@latest` — non-reproducible lint).~~ done at `251bbd8`
10. ~~**exhaustruct → exhaustruct_v5 migrated:** first run surfaced 24 findings, all correctly diagnosed as stale `//nolint:exhaustruct` directives orphaned by the linter rename (not real violations); renamed all 51 repo-wide; every module lints clean with zero new config exclusions and no deprecation warning.~~ done at `251bbd8`
11. ~~**AGENTS.md:** workspace-test blind spot documented (`go list ./...` from root lists ZERO sub-module packages — per-module GOWORK=off loop is the only complete local form), branch/PR merge convention recorded (rebase, `Fixes #N` autoclose keyword discipline, post-merge CHANGELOG warmth).~~ done at `251bbd8`
12. ~~**TODO_LIST harvested** per docs-health: 14 new open items (#109–#122) + 2 blocked (#123–#124), each with commit/code evidence; completed items dropped, not duplicated.~~ done at `251bbd8`
13. ~~**Issues #3 and #4 closed** — via `Fixes #3, fixes #4` in the convention-repair commit (the keyword lesson, applied).~~ done at `251bbd8`
14. ~~**Final state:** master green across CI (Build & Test, CSS Freshness, Lint, Visual Regression), Website (build, astro check, HTML validation, Deploy), alert workflow live-verified, zero open issues, zero open PRs, clean tree.~~ done at `251bbd8`

## b) PARTIALLY DONE

1. ~~**Visual golden coverage is representative, not exhaustive:** yellow/purple tones and success/info outline variants have no PNGs (tracked #109); Eyebrow/Scrollback still have zero visual coverage at all (#110).~~ done — visualtest/testdata/statcard
2. **Master-red alert red-path:** the issue-create/comment branch has never executed against real GitHub (only jq fixtures + live green path). First real red master is its first live red test.
3. ~~**CHANGELOG warmth applied selectively:** the component/coverage work got `[Unreleased]` entries; the tooling commits (alert workflow, release.sh, lint pin, docs counts, CSS) did not — defensible if the changelog is consumer-facing-only, but the rule as written says every commit. Needs a policy call (Q1).~~ **Won't implement — policy decided 09-09.**

## c) NOT STARTED

1. Everything in the harvested backlog: TODO #109–#124 (deflake visualtest CI step, fail-fast CI reorder, version-sync twin, website lockfile sweep, ci-repro.sh, CodeRabbit decision, release checklist, local pnpm fix, CSS false-negative investigation, Node-20 action bumps, branch protection #123, BuildFlow fixes #124).
2. ~~v1.12.0 release cut (`[Unreleased]` holds 2 Added + 2 Fixed; the hardened release.sh has never been exercised end-to-end on a real cut).~~ done — CHANGELOG v1.12.0
3. Local `-race` for sub-modules (CI covers it; local per-module loop ran without `-race`).

## d) TOTALLY FUCKED UP

1. ~~**I pushed red CI twice, from the exact failure class I had just written a status report about.** Two local verification blind spots: (a) the root-form `go test ./...` "full race suite" that silently tests ZERO sub-modules (TestDocsCountDrift failure invisible locally), and (b) a `nix run .#css` run that produced no diff where CI's recompile did. Each was caught by the guard it bypassed — the system worked, my methodology didn't. Cost: two extra push→watch→fix cycles and a root-cause investigation mid-flight. Now documented in AGENTS.md (CAUTION) and tracked (#120, #121) — but the honest fact is I declared "all green locally" twice when it wasn't equivalent to CI.~~ done (docs-health pass 2026-09-08)
2. ~~**The always-warm CHANGELOG rule was applied with a double standard** — I warmed it for component work, then landed four tooling commits with no entries. Same class of miss I called out in the PR review.~~ done (docs-health pass 2026-09-08)
3. ~~**`go install` was blocked by shell policy** mid-verification (actionlint for the new workflow YAML) — I leaned on CI instead of finding another path (e.g., nixpkgs actionlint). CI validated it, but "verify before pushing" degraded into "let CI verify".~~ done (docs-health pass 2026-09-08)

## e) WHAT WE SHOULD IMPROVE

**What did I forget?** CHANGELOG entries for tooling commits; exhaustive (vs representative) visual goldens; live red-path test of the alert; local `-race` for sub-modules; dispatch-verifying brand-new workflows before declaring them done (did it one day late, in this report's prep).

**What could I have done better?** Mirror CI's exact step order locally before pushing — the pieces existed (per-module loop, CSS recompile, drift guard) but I assembled them ad-hoc and skipped two. `scripts/ci-repro.sh` (#121) turns that lesson into a command. Diagnose-first instinct was right (exhaustruct findings → stale nolint names, not violations; symlink surprise → investigate before committing) — keep that.

**Did I lie?** No — but "verified locally, all green" was _technically true and materially incomplete_ twice. That's the most dangerous kind of true; the fix is methodological (complete local gate), not softer claims.

**Still improve:** alert cadence is daily — a master broken at 06:00 waits up to ~23h for its issue; every-6h costs nothing (Q3). New workflows should get a `workflow_dispatch` smoke-run in the same session that adds them. Race coverage belongs in the per-module local loop, not just CI.

## f) Next 50 (top items first; #refs = TODO_LIST ids)

1. ~~#120 — investigate the CSS-recompile local false negative (repeat would rely on CI to catch stale CSS).~~ **Won't implement — unreproducible monitor.**
2. ~~#121 — `scripts/ci-repro.sh`: cold-cache local CI step-order reproduction (would have prevented both red pushes).~~ done — scripts/ci-repro.sh
3. ~~Cut v1.12.0 with the hardened release.sh (needs your go — also its first end-to-end exercise; watch step 10b/10c).~~ done — CHANGELOG v1.12.0
4. ~~#109 — visual goldens: yellow/purple tones, success/info outline, light+dark.~~ done — visualtest/testdata/statcard
5. ~~#110 — Eyebrow + Scrollback visual goldens + composition snapshot.~~ done — visualtest/testdata/eyebrow
6. #123 — branch protection + required checks on master (owner decision). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
7. #113 — deflake visualtest CI step (GOPROXY fallback/retry) after the proxy INTERNAL_ERROR flake.
8. #111 — move CI "Verify no untracked changes" before Test (fail fast on go.sum drift). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
9. ~~#112 — visualtest into `check-version-sync.sh` (module-sync twin already covers it).~~ done — scripts/check-version-sync.sh
10. #114 — sweep website pnpm lockfile for more manifest/lockfile splits.
11. ~~#116 — CI guard: PR touching components without CHANGELOG `[Unreleased]` diff.~~ done — scripts/check-changelog-guard.sh
12. ~~#118 — `docs/release-checklist.md` from v1.9.0–v1.11.0 lessons.~~ done — docs/release-checklist.md
13. #117 — decide CodeRabbit (rate-limited both PR #5 runs; zero reviews happened). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
14. #119 — fix local pnpm (bun shim lacks `node:sqlite`).
15. ~~#122 — bump actions past Node-20 deprecation.~~ done — .github/workflows/ci.yaml
16. ~~#115 — document visualtest sibling-pin policy in `docs/modularization/README.md`.~~ done — docs/modularization/README.md
17. #124 — BuildFlow: stop re-appending `*_templ.go` to `.gitignore`.
18. #93/#108 — BuildFlow honest commit messages + eslint scoping (external repo).
19. Alert cadence: daily → every 6h if red-master tolerance demands (Q3).
20. Add `-race` to the local per-module loop documented in AGENTS.md. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
21. ~~Add "dispatch new workflows via `workflow_dispatch` in the landing session" to AGENTS.md CI conventions.~~ done (docs-health pass 2026-09-08)
22. Red-path E2E for the alert script against a disposable test repo (or a temporarily-fake workflow name).
23. ~~CHANGELOG policy decision → then backfill or consciously skip entries for the six tooling commits (Q1).~~ **Won't implement — policy decided 09-09.**
24. ~~`nix run .#verify` once on a clean tree as the single-command gate (never ran it end-to-end this session).~~ done (docs-health pass 2026-09-08)
25. ~~Full `nix run .#visual` locally once (only the 2-test subset ran; CI covered the rest).~~ done (docs-health pass 2026-09-08)
26. ~~#94–#105 — the pre-existing datastar/SSE backlog (BDD lenses, demo polish, contract audits).~~ done (docs-health pass 2026-09-08)
27. ~~#106 — Go 1.26.6 toolchain bump (3 stdlib CVEs; nixpkgs was pending).~~ done — flake.nix
28. #28/#29 — awesome-templ and templ.guide submissions (upstream approvals).
29. #80 — human-eyeball the AI-generated overlay PNGs.
30. ~~pkg.go.dev spot-check after v1.12.0 ships.~~ done (docs-health pass 2026-09-08)
31. StatCard eyebrow support evaluation (dnsblockd pattern) → ROADMAP candidate. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
32. PageHeaderProps.Eyebrow consideration → ROADMAP candidate. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
33. GitHub Release notes postscript policy for imperfect tags (v1.10.0).
34. ~~Verify tomorrow's 05:23 UTC cron actually fires (first scheduled run of the alert).~~ done (docs-health pass 2026-09-08)
35. ~~Consider `workflow_dispatch` + `schedule` on future maintenance workflows by default.~~ done (docs-health pass 2026-09-08)
36. ~~Sweep for other `.golangci.yml` daemon regressions after next daemon commit (known recurrence).~~ done (docs-health pass 2026-09-08)
37. Add a11y lens tests for StatCard tones (icon tile contrast in dark mode).
38. Golden sweep audit: any other component variants added in v1.8–v1.11 without goldens?
39. ~~Document the "keyword-immediately-before-#N" autoclose rule in a CONTRIBUTING/pr-template.~~ done — AGENTS.md
40. ~~Re-run `TestDocsCountDrift` shape after next component addition (the guard is only as good as the doc numbers).~~ done (docs-health pass 2026-09-08)
41. ~~Track first scheduled alert run outcome in TODO_LIST (append evidence).~~ done (docs-health pass 2026-09-08)
42. Consider hourly alert only-when-red escalation (issue comment throttling). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-31" row**
43. Evaluate required-check list for branch protection (which jobs: CI 4 + Website 2?).
44. Check whether `Master Red Alert` should also watch the `Dependency Graph` dynamic workflow.
45. ~~Next release: confirm step 10b tidy produces zero diff (idempotence gate holds on real cut).~~ done — scripts/release.sh
46. ~~Post-v1.12.0: re-run docs harvest (this report's (f) will need routing).~~ done — 09-03 harvest notes
47. #33/#34/#39 — deferred v1.0/v2.0 items (Validate methods, testutil migration, compound overlays).
48. ~~LSP stale golines diagnostic — restart gopls if it survives the session.~~ done (docs-health pass 2026-09-08)
49. ~~Add per-module `-race` + drift-guard to `nix run .#test` app definition (flake owns the complete gate).~~ done — flake.nix
50. ~~Session retrospectives keep finding "verification didn't mirror CI" — make ci-repro.sh the default pre-push habit, not a TODO.~~ done — scripts/ci-repro.sh

## g) Questions I cannot answer myself

1. ~~**CHANGELOG scope:** should maintainer-facing commits (CI workflows, lint config, release script, doc counts) also carry `[Unreleased]` entries under the always-warm rule, or is consumer-facing-only the correct line? (Determines whether I backfill entries for this session's six tooling commits.)~~ **Won't implement — policy decided 09-09.**
2. ~~**v1.12.0 timing:** cut it now — `[Unreleased]` holds the StatTone/outline features plus the recovery fixes, and it would be the first real exercise of the hardened release script — or accumulate more?~~ **Won't implement — cut v1.12.0.**
3. **Red-master tolerance for alert cadence:** is a daily 05:23 UTC check acceptable, or do you want every 6 hours (a broken master would surface within hours, not up to a day)?
