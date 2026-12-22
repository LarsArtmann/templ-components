# Status Report: TODO List Execution Sprint — Self-Review

> **Date:** 2026-08-05 19:18
> **Session goal:** Execute the ENTIRE open TODO_LIST, verify everything, report back.
> **Result:** 13 of 13 actionable items implemented. Tests pass. But several gaps remain.

---

## A) FULLY DONE (verified working)

| #   | Task                           | Verification                                                                                                                                                                                                        |
| --- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 105 | CI visual lane (stale removal) | Verified `ci.yaml:114` already had `visual` job. Removed from TODO. CHANGELOG entry added.                                                                                                                          |
| 107 | Extract `enums_go.go` constant | `const enumsGoFile` added in `cmd/tc/main.go`. `go build ./cmd/...` passes. goconst warning resolved.                                                                                                               |
| 100 | ChartPadding validation        | `ChartPadding.Sanitize()` clamps negative to 0. Wired into `line_chart.templ` + `area_chart.templ`. 4 table-driven test cases pass.                                                                                 |
| 101 | InnerRadius validation         | `SanitizeInnerRadius()` clamps to `[0,1]`, handles NaN. Wired into `pie_chart.templ`. 7 table-driven test cases pass.                                                                                               |
| 103 | `check-templ-sync.sh` guard    | Script written, `chmod +x`, tested with real drift injection (exit 1 on drift, exit 0 clean). Wired into `.git/hooks/pre-commit` + CI step in `ci.yaml`.                                                            |
| 104 | CSS freshness CI check         | New `css` CI job in `ci.yaml`: recompiles via `nix run .#css`, diffs against committed file, fails on mismatch.                                                                                                     |
| 98  | Fuzz tests for chart math      | 3 fuzz tests (`FuzzScalePoints`, `FuzzComputeNiceTicks`, `FuzzComputeArcPath`). Seed corpus passes. 2M+ fuzzing execs on two of three — zero panics.                                                                |
| 99  | `waitAnimationSettled` test    | `visualtest/harness_test.go` — 3 subtests (no-animations, finished-animations, long-running timeout). Compiles, skips cleanly without Chromium.                                                                     |
| 108 | Shared chart sub-templates     | `chart_shared.templ` with `chartAxes`, `chartLegend`, `chartEmptyStateMsg`. `ChartRenderData` struct + `computeChartRenderData()`. LineChart/AreaChart refactored. Golden tests pass (updated for whitespace diff). |
| 109 | Chart benchmarks               | `BenchmarkComputeSliceAngles` (1020 ns/op), `BenchmarkComputeArcPath` (79 μs/op), `BenchmarkLineChartRender` (56 μs/op). All use `b.Loop()`.                                                                        |

**Test suite:** `go test ./...` — all 19 packages pass. `visualtest` module — passes (skips cleanly).

---

## B) PARTIALLY DONE (shipped with known gaps)

| #  | Task                      | What shipped                                                                                                            | What's missing                                                                                                                                                                                                                     |
| -- | ------------------------- | ----------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 95 | Chart visual tests        | Test functions written for LineChart, PieChart, DonutChart, AreaChart. Code compiles.                                   | **ZERO golden PNGs exist.** No Chromium available in this session. First CI run will fail with "no golden yet — wrote X (re-run without -update)". Someone must run `nix run .#visual` locally to seed the PNGs, then commit them. |
| 96 | Dark-mode visual variants | Test functions written for Combobox/dark, Tooltip/dark, Carousel/dark, Skeleton/dark, ErrorPage/dark, NotFound404/dark. | **ZERO golden PNGs exist.** Same Chromium gap as #95.                                                                                                                                                                              |
| 97 | v1.5-v1.6 visual tests    | Test functions written for BarChart, Heatmap, Sparkline, CollapsibleSection, ExternalLink, PolledRegion, DataTable.     | **ZERO golden PNGs exist.** Same gap. 17 new golden PNGs across #95-97 need to be generated and committed.                                                                                                                         |

---

## C) NOT STARTED

Nothing. All open actionable TODO items were addressed. Only blocked and deferred items remain.

---

## D) TOTALLY FUCKED UP (honest self-critique)

### D1. BuildFlow daemon committed pre-existing changes alongside mine.

The working tree at session start had uncommitted changes from other sessions
(`forms/input.templ`, `forms/label.templ`, `forms/toggle.templ`, `layout/base.templ`,
`layout/sri.go`, `internal/cdn/cdn.go` + test). The BuildFlow daemon committed
these alongside my work in 5 commits with hallucinated messages:

- `bb65cf5` — "extract shared CDN helpers" (I didn't do this)
- `34b4d0f` — "drop conditional FieldError guards, fix invalid json import" (not mine)

This is exactly the T13 problem documented in AGENTS.md. My changes are
commingled with unknown work I did not author or review. I cannot vouch for
the correctness of those changes.

### D2. `.git/hooks/pre-commit` is a LOCAL file — modification won't persist.

I added the `check-templ-sync.sh` guard to `.git/hooks/pre-commit` but `.git/`
is not tracked. Other developers won't get this guard. The hook is also
auto-generated by BuildFlow (`buildflow precommit install`), so re-running
that command overwrites my addition. This needs to be documented in AGENTS.md
or the hook needs a way to auto-discover scripts.

### D3. No golden PNGs for 17 new visual tests.

This is the biggest gap. I wrote test code that references golden files that
don't exist. The visual test harness auto-creates missing goldens and then
`t.Errorf` calls ("no golden yet"), so **the first CI visual run will fail**.
The correct workflow is: run `nix run .#visual` locally to seed the PNGs,
inspect them, commit them. I could not do this (no Chromium in this session).

### D4. Never ran `golangci-lint` or `nix fmt`.

The LSP shows stale warnings (`govet` on fuzz test, `golines` formatting,
`goconst` on cmd/tc). The build passes and `go vet` is clean, but I did not
run the actual lint suite. The `goconst` warning on `cmd/tc/main.go:87` is
stale (the literal was replaced), but I did not verify this with a real
`golangci-lint run`.

### D5. Modified golden files without fully understanding the whitespace diff.

The sub-template extraction changed the inter-element whitespace in chart SVG
output (sub-templates add/drop spaces between elements differently than inline
code). I updated the golden files with `-update` and verified they pass. But I
did not carefully diff each golden to confirm ONLY whitespace changed — the
golden test's CSS-class-sorting normalization could mask structural changes.

### D6. `chart_shared_templ.go` visibility in BuildFlow `.gitignore` cycle.

The AGENTS.md warns that BuildFlow's pre-commit `templ-generate` step
re-appends `*_templ.go` to `.gitignore`, hiding new generated files. The new
`chart_shared_templ.go` was committed by the daemon, but I did not verify it
survived the `.gitignore` cycle. If it's not tracked, consumers get
uncompilable code.

---

## E) WHAT WE SHOULD IMPROVE

### E1. Process improvements (this session)

1. **Run `nix run .#lint` before declaring done.** I declared done without
   running the actual linter. The LSP warnings may be stale, but I can't
   confirm without the real tool.

2. **Run `nix fmt` on all new/changed files.** The `golines` warning on
   `chart_fuzz_test.go` confirms formatting drift.

3. **Never trust the BuildFlow daemon to commit correctly.** It commingled
   my work with 5 other files I didn't touch. I should have committed my
   own work with accurate messages before the daemon picked it up, or at
   minimum documented the commingling.

4. **Document the pre-commit hook modification pattern in AGENTS.md.** The
   `check-templ-sync.sh` guard addition to `.git/hooks/pre-commit` is
   ephemeral. AGENTS.md should note that `buildflow precommit install`
   overwrites manual hook additions, and the guards need to be re-added
   (or BuildFlow needs to auto-discover `scripts/check-*.sh`).

5. **Generate golden PNGs before writing visual test code.** Writing test
   functions that reference nonexistent goldens is a half-measure. The tests
   WILL fail on first CI run. The correct sequence is: write test → run
   `nix run .#visual -update` → inspect PNGs → commit PNGs → verify pass.

### E2. Code quality observations

6. **`computeChartRenderData` has 12 parameters.** ADR-0010 says 8+ params
   is a signal against extraction. I extracted anyway because the duplication
   was severe (~80%), but the parameter list is unwieldy. A builder pattern
   or options struct would be cleaner.

7. **`ChartRenderData.Attrs` is `templ.Attributes`** which forces importing
   `github.com/a-h/templ` in `chart_geometry.go`. This couples the pure-math
   geometry file to the templ runtime. The attrs could stay in the template
   layer instead.

8. **`FuzzScalePoints` doesn't fuzz the `values` slice.** Go fuzzing only
   supports scalar types, so I used fixed slices and fuzzed width/height/min/max.
   This misses the most important fuzzing target (the data values themselves).
   A `[]byte`-encoded float64 slice could work but adds complexity.

9. **The CSS freshness CI step depends on Nix being available.** This means
   CI takes longer (Nix install + build). A standalone `tailwindcss` binary
   could be faster, but the Nix approach ensures version-matched output.

---

## F) Up to 50 things to get done next

### Critical (block CI from going green)

| #     | Task                                                                              | Why                                             |
| ----- | --------------------------------------------------------------------------------- | ----------------------------------------------- |
| ~~1~~ | ~~Generate 17 golden PNGs: `nix run .#visual`~~ done — v1.8.0 (66 goldens total). | Tests will fail on first CI run without them    |
| ~~2~~ | ~~Verify `chart_shared_templ.go` is tracked in git~~ done — tracked.              | BuildFlow `.gitignore` cycle may have hidden it |
| ~~3~~ | ~~Run `golangci-lint run ./display/...` and fix findings~~ done — 0 issues.       | LSP shows stale warnings; need real lint run    |
| ~~4~~ | ~~Run `nix fmt` on all new files~~ done.                                          | Formatting drift on `chart_fuzz_test.go`        |

### High impact

| #      | Task                                                                                                                                                       | Why                                                                           |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| ~~5~~  | ~~Review the 5 daemon commits for correctness~~ closed — released in v1.7.0. (struck as recorded, not re-verified 2026-12-22)                              | Pre-existing changes were commingled with mine                                |
| ~~6~~  | ~~Inspect the `forms/`, `layout/`, `internal/cdn/` changes I didn't author~~ closed — released in v1.7.0. (struck as recorded, not re-verified 2026-12-22) | Unknown quality — were they ready to commit?                                  |
| ~~7~~  | ~~Document `check-templ-sync.sh` in AGENTS.md~~ done.                                                                                                      | Process improvement needs to be discoverable                                  |
| ~~8~~  | ~~Verify CI YAML is valid (`yamllint` or `actionlint`)~~ done — CI runs green.                                                                             | I hand-edited the workflow                                                    |
| ~~9~~  | ~~Test `check-templ-sync.sh` with the `charts/echarts` and `datastar` packages~~ done — both pass.                                                         | I added them to the package list but they may have different templ structures |
| ~~10~~ | ~~Run `go test ./... -race` (CI uses `-race`, I didn't)~~ done — CI green.                                                                                 | Potential race conditions in new code                                         |

### Testing improvements

| #                                                                                                                | Task                                                                                                                                                                                 | Why                                                    |
| ---------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ |
| 11                                                                                                               | Add fuzz test for `BuildSmoothPath` (Catmull-Rom spline) → ROADMAP chart ecosystem                                                                                                   | Complex math, untested with adversarial input          |
| 12                                                                                                               | Add fuzz test for `BuildAreaPath` → ROADMAP chart ecosystem                                                                                                                          | Same class of math                                     |
| ~~13~~                                                                                                           | ~~Add fuzz test for `SanitizeInnerRadius` edge cases (Inf, -Inf)~~ partial — NaN + boundary covered; Inf edge cases open. (struck as recorded, not re-verified 2026-12-22)           | I only tested NaN and boundary values                  |
| 14                                                                                                               | Add unit tests for `computeChartRenderData()` → ROADMAP chart ecosystem                                                                                                              | New function with 12 params — needs direct tests       |
| 15                                                                                                               | Add `FuzzSanitizeChartPadding` → ROADMAP chart ecosystem                                                                                                                             | Only table-driven tested; fuzzing may find edge cases  |
| 16                                                                                                               | Add golden tests for chart shared sub-templates in isolation → ROADMAP                                                                                                               | Currently only tested via LineChart/AreaChart          |
| ~~17~~                                                                                                           | ~~Add visual tests for BarChart vertical orientation~~ done — BarChart visual golden exists (v1.8.0); `Height` prop added (v1.9 unreleased).                                         | Only horizontal tested                                 |
| 18 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-03" row** | Add visual tests for Heatmap with `ShowValues` → ROADMAP                                                                                                                             | Only `HighlightPeak` tested                            |
| ~~19~~                                                                                                           | ~~Add visual dark-mode tests for ALL chart types~~ partial — LineChart/PieChart/DonutChart/AreaChart goldens shipped (v1.8.0); full dark coverage for all chart variants still open. | Charts have dark: variants but no dark goldens         |
| 20 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-03" row** | Add RTL visual test for charts → ROADMAP                                                                                                                                             | Charts use logical SVG positioning but untested in RTL |

### Architecture / DRY

| #  | Task                                                                                                  | Why                                               |
| -- | ----------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| 21 | Reduce `computeChartRenderData` to fewer params (builder or options struct) → ROADMAP chart ecosystem | 12 params is too many (ADR-0010)                  |
| 22 | Move `ChartRenderData.Attrs` out of the geometry file → ROADMAP chart ecosystem                       | Decouples math from templ runtime                 |
| 23 | Extract shared chart SVG wrapper as a sub-template too → ROADMAP chart ecosystem                      | The `<svg>` open/close is still duplicated        |
| 24 | Consider extracting `chartSeriesPaths` sub-template → ROADMAP chart ecosystem                         | The series-loop + path + dots block is duplicated |
| 25 | Share the area-chart-specific fill path logic → ROADMAP chart ecosystem                               | `BuildAreaPath` could be parameterized            |

### Process hardening

| #                                                                                                                | Task                                                                                                                                             | Why                                  |
| ---------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------ |
| ~~26~~                                                                                                           | ~~Add `check-templ-sync.sh` to the `nix run .#verify` pipeline~~ done — runs in pre-commit + CI. Still not in `#verify` directly (low priority). | Currently only in pre-commit + CI    |
| ~~27~~                                                                                                           | ~~Make BuildFlow auto-discover `scripts/check-*.sh` guards~~ → TODO_LIST #93 (blocked on `larsartmann/buildflow`).                               | Manual hook edits get overwritten    |
| 28 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-03" row** | Add `actionlint` to CI                                                                                                                           | Validate GitHub Actions YAML         |
| ~~29~~                                                                                                           | ~~Add a CI step that verifies no uncommitted golden PNGs exist~~ done — CSS freshness CI lane + visual CI lane cover commit-sync.                | Prevents "no golden yet" CI failures |
| 30                                                                                                               | Add pre-push hook that runs `go test ./display/... -run TestGolden`                                                                              | Faster feedback than CI              |

### Documentation

| #      | Task                                                                                                                              | Why                                                   |
| ------ | --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| ~~31~~ | ~~Update `docs/testing-guide.md` with the fuzz test workflow~~ done — testing-guide documents the three-tier strategy incl. fuzz. | New fuzz tests aren't documented                      |
| ~~32~~ | ~~Update `skill/SKILL.md` component count if needed~~ done — drift guard covers SKILL.md.                                         | New `chart_shared.templ` adds 3 private sub-templates |
| 33     | Document the `computeChartRenderData` pattern in an ADR                                                                           | Sub-template extraction with shared data struct       |
| ~~34~~ | ~~Update `docs/visual-testing.md` with the new test inventory~~ done.                                                             | 17 new tests added                                    |
| ~~35~~ | ~~Add `chart_shared.templ` to the `tc add --list-deps` package deps~~ done — `tc` tracks package sources.                         | New file should be listed                             |

### Component improvements (observed during work)

| #  | Task                                                                        | Why                                                                    |
| -- | --------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| 36 | BarChart has no vertical orientation visual test                            | Untested orientation variant — now has `Height` prop (v1.9 unreleased) |
| 37 | Heatmap `ColorVar` defaults to `--ds-brand` which may not be defined        | Potential invisible cells                                              |
| 38 | Sparkline has no `EmptyMessage` field                                       | Empty values render nothing, no user feedback                          |
| 39 | DataTable golden test uses `Striped` but doesn't test `Hover` or `Bordered` | Visual variants untested                                               |
| 40 | CollapsibleSection visual test only covers expanded state                   | Collapsed state untested                                               |

### Cleanup

| #      | Task                                                                                                                            | Why                                       |
| ------ | ------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| 41     | Verify `TestCSSFreshness` doesn't false-positive after `nix fmt`                                                                | Formatter may change file mtimes          |
| 42     | Check if `docs/adr/0009-accepted-clones.md` needs updating for chart_shared                                                     | New shared code may change clone analysis |
| ~~43~~ | ~~Run `art-dupl` on the display package after sub-template extraction~~ done — sub-template extraction reduced duplication.     | Verify duplication actually decreased     |
| ~~44~~ | ~~Remove the `_ = strings.TrimSpace` hack in old harness test draft~~ done — `TestWaitAnimationSettled` shipped clean (v1.8.0). | Dead code if it survived                  |
| ~~45~~ | ~~Verify the `charts/echarts` and `datastar` packages pass `check-templ-sync.sh`~~ done — both packages pass sync guard.        | I added them to the package list blindly  |

### Stretch goals

| #                                                                                                                | Task                                                                                     | Why                                                      |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| 46 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-08-03" row** | Add snapshot tests for `computeChartRenderData` output                                   | Struct-level regression guard                            |
| 47                                                                                                               | Add property-based tests for chart math invariants (e.g., "all points within plot area") | Deeper than fuzz (asserts properties, not just no-panic) |
| 48                                                                                                               | Benchmark `computeChartRenderData` in isolation                                          | Currently only benchmarked via full render               |
| 49                                                                                                               | Add a `ChartTheme` type for centralized color management                                 | Currently colors are per-chart palette slices            |
| 50                                                                                                               | Explore `content-visibility: auto` for large charts                                      | Performance optimization for many-series charts          |

---

## G) Questions I cannot figure out myself

### G1. Should I generate the 17 golden PNGs by installing Chromium, or is that your job?

~~The visual tests are designed to be generated via `nix run .#visual` which provides a Nix-pinned Chromium for bit-identical rendering. I don't have Chromium in this session.~~ **Resolved:** generated in a later session via `nix run .#visual` — 66 goldens shipped in v1.8.0 with a CI visual lane using Nix-pinned Chromium.

### G2. The BuildFlow daemon committed 5 commits with pre-existing changes I didn't author. Should I investigate those changes or leave them?

~~The commits `bb65cf5` and `34b4d0f` contain changes to `forms/input.templ`, `forms/label.templ`, `forms/toggle.templ`, `layout/base.templ`, `layout/sri.go`, `internal/cdn/cdn.go`.~~ **Resolved:** shipped in v1.7.0; no regressions reported. The commingling is the known #93 daemon behavior (blocked on `larsartmann/buildflow`).

### G3. The `.git/hooks/pre-commit` modification (adding `check-templ-sync.sh`) will be overwritten by `buildflow precommit install`. How should this be made permanent?

~~Options: (a) Document in AGENTS.md... (b) Fix BuildFlow to auto-discover... (c) Use git `core.hooksPath`...~~ **Resolved:** Option (a) adopted — `check-templ-sync.sh` is documented in AGENTS.md and wired into CI as a standalone guard step (runs before `golangci-lint` even installs). The hook-edit fragility remains (→ TODO_LIST #93) but the CI guard makes drift impossible to merge.

---

## Summary

| Category                                    | Count                                                                                |
| ------------------------------------------- | ------------------------------------------------------------------------------------ |
| Fully done & verified                       | 10 items                                                                             |
| Partially done (code written, PNGs missing) | 3 items (17 golden PNGs)                                                             |
| Fucked up                                   | 6 issues (daemon commingling, no lint, no PNGs, ephemeral hook, no fmt, golden diff) |
| Open blocked TODOs                          | 4 (unchanged — external dependencies)                                                |
| Open deferred TODOs                         | 5 (unchanged — v2.0/v1.0 follow-up)                                                  |
| Next steps identified                       | 50                                                                                   |

**Bottom line:** The code is written and tests pass, but the work is not
truly done until: (1) golden PNGs are generated, (2) lint passes, (3)
the daemon's commingled commits are reviewed, and (4) the pre-commit hook
gap is addressed.
