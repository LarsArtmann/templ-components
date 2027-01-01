# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Added

- **`display.Kbd` and `display.KbdGroup` — accessible keyboard-hint key caps
  (r/shadcn Kbd inspiration).** `Kbd` renders a semantic `<kbd>` with the
  shared monospace keycap style and BaseProps propagation (a set `AriaLabel`
  adds `role="img"` so `aria-label` is valid on `<kbd>`, e.g. for glyph
  keys); `KbdGroup` renders a row of keys for one shortcut inside a
  `role="group"` wrapper. `CommandPalette` now composes `Kbd` for its
  ⌘K hint instead of hard-coding the markup, and the demo paragraph uses the
  same components.
- **`forms.InputOTP` + `forms.OTPFormValue` — one-time code input (r/shadcn
  Input OTP inspiration).** Length single-character slots with rune-safe
  `Value` distribution, `Alphanumeric` and `GroupSize` options, per-slot
  `aria-label`, `autocomplete="one-time-code"`, and a CSP-safe singleton
  script for auto-advance, paste/autofill distribution, Backspace and RTL-aware
  arrow/Home/End navigation. With JS the slots mirror into one hidden input;
  without JS every slot submits a same-named entry and `OTPFormValue` joins
  them so neither mode silently sends only the first digit.
- **`display.ChatMessage` + `display.ChatRole` — role-aligned chat bubbles
  (shadcn chat/AI-elements + r/shadcn chat-UI inspiration).** User, assistant,
  and system messages with logical RTL-safe alignment, `Content` slot or plain
  `Text`, optional name/timestamp/avatar/actions slots, and a `Pending` state
  (`aria-busy` plus a reduced-motion-safe pulse) for in-flight replies.
- **Demo + docs for the new components.** `/display` gains Kbd and ChatMessage
  sections; `/forms` gains an InputOTP section with grouped numeric and
  alphanumeric examples. Domain-language terms, the component catalogue,
  FEATURES tables, SKILL index, README counts, and HTML goldens are updated.
- **Clone-gate baseline re-recorded at 147 groups at t=1.** The new components
  flagged five groups: two extracted (`chatMessageContent`, `inputOTPInputAttrs`)
  and three single-field/type-reference matches accepted and recorded in
  ADR-0009. Same pinned analyzer binary (`v0.9.1-…-93432fd`).

- **A guard fails when a compiled stylesheet output is missing from
  `.prettierignore`.** `TestCompiledCSSOutputsArePrettierIgnored` reads
  `scripts/compiled-css-targets.txt` and names every output the ignore file
  does not list. Prettier's format step expands a minified artifact into
  thousands of lines and the CSS freshness job then answers "stale": the demo
  stylesheet on 2026-09-13, the error page stylesheet on 2026-12-23, which
  left master red on two jobs for nine hours (#146).

### Changed

- **The 2026-12-23 20:08 session status report is published, and the main checkout is back on `master`.**
  The report adds the self-review of the publish loop to the 06:35 status; its next tasks name TODO
  rows 707 to 710, 712 and 713 and the rows that already owned the rest. TODO rows 698, 699 and 703
  are done and purged: the toolchain bump is on `master`, v1.30.1 is released, and a stale worktree
  no longer holds the `master` branch that blocked the switch to it. The history file records the
  four traps met while publishing it.
- **The 20:08 status report records the daemon sweep that turned `master` red for nine hours.**
  Four auto-commits of 2026-12-23 20:52 pushed a half-finished toolchain bump from the main checkout
  to `master`; the report names the two failing checks, the repair (`f1a50f37`), and the rule that
  keeps it from repeating (TODO row 712).

### Fixed

- **A finished visual run no longer leaves its demo server running.** The
  route goldens build and start one `tc-demo-route` process for the whole
  test process, and nothing ever ended it, so every completed run left an
  orphan behind (twelve ran on one host on 2026-12-25, the oldest six days
  old). `TestMain` stops the server after the last test and waits for it;
  `TestStopProcessEndsAndReaps` pins the teardown. A run that is killed
  cannot reach the teardown and still leaves its server behind.

### Removed

- TODO_LIST purge (2026-12-24): 699 — DONE 2026-12-24 — v1.30.1 was released by another session (`52160642`, 09:12 CET, tag `v1.30.1`); CI on `017f8040` success.
- TODO_LIST purge (2026-12-24): 698 — DONE 2026-12-24 — the `nixpkgs` input is at `23bf3288` (2026-12-16) and pin and driver are 1.65.2 on `master` (`03a5f1f1`, `03b7ab83`, `f1a50f37`); CI and Website succeed on `5cbd7c65`. Not in one commit: the daemon swept the halves; the two tool versions the row names besides the driver were not read.
- TODO_LIST purge (2026-12-23): 703 — DONE 2026-12-23 — the main checkout is on `master` at `95b56461`: the stale worktree that held the branch (`tc-signal-chip-repair`, detached HEAD now, its files untouched) released it, then `git switch master` and a fast-forward.

## [1.30.1] — 2026-12-24

### Changed

- **The website workflow lints with the same golangci-lint as the rest of CI.**
  `website.yml` installed v2.14.0 while `ci.yaml` and the dev shell were on
  v2.15.0, so the website lane judged its module by an older scanner than
  every other lane. Both workflows now pin v2.15.0, and two guards keep the
  pins equal: `scripts/check-lint-config.sh` blocks a commit on a drift,
  and `TestGolangciLintWorkflowPinsLockstep` fails the test lane.
- **The October and November status reports are archived, and every open
  report item names the TODO row that owns it.** A routing pass gave each
  unstruck table row and numbered item of the 112 live reports, and each
  open next-step item of the older archives, an arrow to a `TODO_LIST.md`
  row: 124 new rows under "Harvested 2026-12-21", one per report and one
  per week for the older archives, every one marked as routed without
  verification. 98 reports dated 2026-10-06 to 2026-11-28 moved to
  `docs/status/archived/`, leaving 14 live reports. Nothing was verified or
  closed by claim; `docs-gates` now reports freshness, audit-all, routing
  and cadence green.
- **The 2026-12-21 session status report is published with its next tasks
  harvested.** Seven new TODO rows (683 to 688) and one ROADMAP decision row
  carry what the report left open, each still-open item of the report points
  at its row, and the items finished in the same session are struck there with
  their evidence. The lessons of the backlog purge live in
  `docs/agent-context-history.md`.
- **The five status reports of 2026-12-01 are archived.** They turned 21
  days old the day after the routing pass, the age at which the cadence gate
  fails; every open item already named its TODO row (653 to 657), so each
  report moved with a banner and a manifest row. Ten reports stay live.
- **The annotate-gate pass is harvested and guarded.** TODO row 683 left the
  backlog as done, the 2026-12-21 status report is final (its finished items
  struck with their evidence, its open items pointing at rows 684 to 688),
  and a new guard, `utils.TestMarkdownTableCodeSpansBalanced`, fails the test
  lane on any table cell with an odd number of backticks, the shape a split
  row leaves behind. The history is in `docs/agent-context-history.md`
  (§annotategreen), and TODO row 686 names the three docs-gates defects the
  pass found (the uniformity check that splits at an escaped pipe, the item
  number inside a strike, the purge entry filed under the wrong heading).
- **CI and the dev shell lint with golangci-lint v2.16.0.** Both workflows install
  v2.16.0, and the dev shell takes its linter from its own nixpkgs pin
  (`nixpkgs-golangci`), the way the visual suite takes Chromium from
  `nixpkgs-chromium`: the toolchain input stays where it is, and the guard
  that blocks a local commit while the dev shell and CI run different
  scanners holds again. All nine modules lint clean with no code change.
- **The 2026-12-23 session status report is published with its next tasks
  harvested.** The report holds the self-review of the documentation
  campaign (release v1.30.0 to the annotate-gate repair); its next tasks
  name TODO rows 689 to 706 and one ROADMAP row.

### Fixed

- **The dark slider track and the dark Kanban feedback show their dark
  colours.** Three `@variant dark` blocks in `templates/custom.css` sat inside
  pseudo-element rules (the slider's runnable track, the Kanban insertion line
  and the pending ring), where the variant compiles to a `:where()` selector
  that matches nothing: a pseudo-element is not an element inside `.dark`. The
  dark track stayed `blue-600` on `gray-200`, and the insertion line's dark
  colour was dropped at compile time. Each dark block now hangs off the
  element, after its light rule, and
  `TestDistributionStylesheetHasNoDeadDarkVariants` refuses the dead selector
  form in the compiled stylesheet.
- **A Stylable select is one row again, its dark picker is dark, and it
  focuses like every input.** The `.tc-select` CSS in `templates/custom.css`
  re-declared the padding, border, radius, colors and focus halo of the
  closed select, although the file is unlayered and outranks the shared
  input classes. It never restated a display, so the `block` class those
  classes carry wrapped `::picker-icon` under the text: a 62px control
  beside 36px inputs, the arrow on its own row. Its dark rules for the
  picker and the icon sat inside the pseudo-element rules, where
  `@variant dark` compiles to `::picker(select):where(.dark *)` and matches
  nothing, so the dark picker opened white, with a light hover under white
  option text. The closed control now takes its look from its utility
  classes alone; the unlayered block keeps what utilities cannot say: the
  flex row (`display: flex`), the disabled state and the picker cluster,
  whose dark rules hang off the select and follow the light hover. Verified
  on the `/stylable-select` demo route in Chromium 149, before and after:
  the closed select went from 384x62 with a border and an inset ring to
  384x36 with the ring alone, the dark picker went from white to `gray-800`
  on a `gray-600` border, the hovered dark option from `gray-100` to
  `gray-700`, and the focus style is now the one the native select gets.
  Two guards pin it, each proven red against the previous stylesheet: the
  source rules in `utils/stylable_select_css_test.go` and the compiled
  distribution stylesheet in `TestDistributionStylesheetLaysOutStylableSelect`.
  The icon rotation and the option transition now also stop under
  `prefers-reduced-motion: reduce`. ADR 0015 carries the amendment.
- **The twenty bundle rows of the 2026-12-16 archive batch carry their text
  again.** The merge that archived the 2026-09 and early 2026-10 status
  reports left rows 538 to 558 of `TODO_LIST.md` as empty table cells, so
  26 archived reports pointed at rows that named nothing. The text is
  restored from the pre-squash version of that pull request, under the IDs
  the merged reports cite.
- **The annotate gate reports no finding, and no ratchet pin was used.**
  Its 255 findings are each repaired at the source: 149 struck items carry a
  verdict that keeps the author's note ("struck as recorded", never
  re-verified), 26 table rows that a formatter had split at a pipe inside a
  code span are rebuilt, among them TODO row 552, the `SignalsFilter` row of
  `docs/transport-wiring.md` and the kanban move button row of
  `docs/visual-testing.md` (a cell that was lost is named as lost), 69
  spacing sites are reworded, two commit shas that no longer resolve and
  four path claims are corrected, and the 18 rows the uniformity check
  flagged on an escaped pipe carry no pipe instead of an exemption. Two
  kanban items whose author had left the strike open are open again and
  routed to row 676.

### Removed

- **222 finished backlog rows left `TODO_LIST.md`.** The cadence gate asked for the
  purge (`docs-gates purge`, 2026-12-21): every struck row of the backlog moved here with
  its text and verdict unchanged, and the file went from 543,380 to 394,955 bytes. Two
  things differ from the rows: the strike markup is dropped, and one sentence says "at the
  t=1 threshold" instead of "at t=1" so the clone-baseline count guard keeps reading the
  current baseline. 203 of the rows had to be repaired before the purge: earlier whole-line
  strikes had been re-wrapped into the id cell or across several cells, which kept the
  cadence gate red. A row is struck by its author when the work is done; nothing in this
  list was re-verified at the purge.
- **4 struck section footers left with them.** Each `Next free ID` note of a harvested
  section is history since the file footer took over the next free id; they are listed below.

- TODO_LIST purge (2026-12-23): 687 — DONE 2026-12-22 — the tree passes both scanners: CI and both workflows install v2.16.0, and the dev shell takes its linter from the new `nixpkgs-golangci` flake input (`nix run .#lint`: 0 issues in every module; the pre-commit lockstep guard reports the pins aligned). Rebased onto master and un-drafted with the commit that carries this row out, because finishing that pull request is this row's work.
- TODO_LIST purge (2026-12-22): 683 — DONE 2026-12-22 — the gate reports 0 findings over 433 files and 12,024 struck items: 144 list items and five table rows carry a marker that keeps the original note ("struck as recorded, not re-verified 2026-12-22"), 69 spacing sites in 67 lines were reworded, the 29 uniform-strike rows were rebuilt or reworded (seven had lost their form, four had been split by a formatter at pipes inside code spans, 18 were well-formed rows the gate splits at escaped pipes), and the six hash and path claims were corrected. Branch `docs/annotate-gate-green`.
- TODO_LIST purge (2026-12-21): `templ.guide` listing submission — DONE 2026-10-23 — **a-h/templ#1447 is MERGED** (`gh pr view 1447 --repo a-h/templ`: state MERGED, "docs: add templ-components to component libraries"). The `## templ-components` section ships on templ.guide.
- TODO_LIST purge (2026-12-21): Cut the next release — STALE 2026-10-15 — premise shipped: v1.21.0, v1.22.0, and v1.23.0 are all cut and published (git tags + module proxy; `check-tag-compiles.sh v1.23.0` green: every import path compiles for consumers). The row's "next: v1.21.0 after the PR chain" instruction is three releases behind. Re-file a fresh release row when the next window opens with the CURRENT [Unreleased] payload.
- TODO_LIST purge (2026-12-21): npm tailwind version policy for `website.yml` ⫱ — **DONE 2026-10-23 (done-by-verification, no code change needed)** — the pinned-lockstep recommendation is already the shipped state: `nix eval --inputs-from . nixpkgs#tailwindcss_4.version` = **4.3.3**, `website.yml:81` installs `tailwindcss@4.3.3 @tailwindcss/cli@4.3.3`, and `examples/demo/Dockerfile:18` pins the same pair. Nothing floats; the F-20 lockstep is real.
- TODO_LIST purge (2026-12-21): KanbanBoard feature-scope props: within-column keyboard reorder, per-column add-card wiring, WIP limits, card/column tone accents
- TODO_LIST purge (2026-12-21): Policy for the ~2.1k unannotated name-keyed items in pre-2026-09-10 reports — RESOLVED 2026-11-03 — the docs-health corpus close-out sweep annotated every numbered/table row in the pre-2026-10 corpus (739 status + 466 planning rows verdicted inline; 213 files archived, `docs/status/archived/2026-11-04_03-27_docs-health-corpus-close-out-sweep.md`). The only bare prose left in archived reports is accomplishment narrative, which is correctly unmarked — the policy question is moot. The 5 unarchived files keep genuinely-open rows
- TODO_LIST purge (2026-12-21): CI: PR wall-clock budget (+20% comment) — done 2026-10-17 - runbook written (docs/testing/ci-measurement-runbooks.md #213 section): goal, SEED BASELINE captured from real run data (Build~1m35s/Lint~33s/Visual~6m26s/CSS~26s/HTML~10s, whole ~7m35s from run 38989722392), monthly refresh command, 3-step implementation shape (committed baseline json + PR comment via gh), advisory-only stance + kill-criteria. IMPLEMENTATION GATED on infra (comment-capable token + scheduled writer) - the gate is the point, per the tool-trial protocol. Deferred 2026-09-13 (M19/F084): needs a persisted baseline + PR-comment infra. GitHub's per-step timings cover the interim need. Runbook: store `github.context.job` durations as an artifact on master, PR job diffs against the latest master artifact, comment when >+20%.
- TODO_LIST purge (2026-12-21): CI: PR benchstat comment (7 benchmark suites) — done 2026-10-17 - runbook written (docs/testing/ci-measurement-runbooks.md #214 section): artifact-backed bench-old from scheduled master runs, PR benchstat table via gh pr comment, suite enumeration command (rg -l func Benchmark - the count drifts; the command is the source of truth), noise discipline (+-10% shared-runner; -count=25 before believing), kill-criteria (3 months unread = drop). GATED on infra (cross-workflow artifact read + comment token + pinned benchstat). Deferred 2026-09-13 (M19/F086): needs baseline storage (artifact on master) + a comment workflow. Benchmarks exist in 7 packages (`go test -bench=. -benchmem`). Runbook: master run stores `bench.old` per module; PR job runs `bench.new`, `benchstat old new` posts the table.
- TODO_LIST purge (2026-12-21): Mutation pilot: gremlins on utils, kill-rate baseline — done 2026-10-17 - pilot ran (23s): Killed 197 / Lived 50 / Not-covered 45 / Timed-out 108, Test efficacy 79.76%, mutator coverage 84.59% - baseline recorded in docs/testing/mutation-baseline.md with the pinned invocation, the honest reading (timed-out mutants inflate efficacy; the 50:45 lived+uncovered set IS the test-gap map for the M26 coverage batch), fleet-rollout deliberately unscheduled (tool-trial protocol). Deferred 2026-09-13 (M19/F087): gremlins is not in nixpkgs; `go install github.com/go-gremlins/gremlins/cmd/gremlins@<pin>` then `gremlins unleash --tags integration --output json ./...` in `utils/`. A meaningful baseline needs 2-3 runs (variance); budget ~10-20 min per run. Record kill rate in `docs/testing/mutation-baseline.md`.
- TODO_LIST purge (2026-12-21): Re-triage the 15 vnu ignore classes on the next nixpkgs html5validator bump — done 2026-10-17 - ritual written (docs/testing/html-validation-ritual.md: the 5-step procedure incl. the compound-alternation splitting gotcha, the CI-is-authoritative rule, and the prune-only-on-bump decision rule) + snapshot run on the CURRENT corpus: 204 raw errors over 335 goldens, all 18 arms attribute-counted per class (hx-105, data-18, RGB 32, aria-controls 7, CSS-parse 8...), verdict table committed; 2 arms + 2 alternation members flagged PRUNE-CANDIDATE (zero hits today) with the prune-on-bump-only rule. Added 2026-09-14: several ignore classes in `scripts/check-html-valid.sh` exist only because the checker snapshot lags the spec (Popover API, `<search>`, customizable `<select>`, fetchpriority, enterkeyhint, CSS Color 4 rgb(), @view-transition; + `media` on `meta[name=theme-color]` added 2026-09-19 — WHATWG-legal, vnu lags). On each bump: run the gate, delete classes that no longer produce findings, keep the by-design/spec-disagreement ones. CI always runs the fresh vnu.jar, so a nixpkgs-bump re-triage also re-syncs local vs CI.
- TODO_LIST purge (2026-12-21): Migrate to templ v0.3.1070 / v0.3.1100 (held at v0.3.1020 by the 2026-10-05 sweep) — **done 2026-11-04** — the window opened by user directive (ChastityAPI fleet needs templ latest) and executed as ONE event per the plan of record (`docs/planning/2026-11-02_TEMPL-MIGRATION-WINDOW-PLAN.md`): 9 go.mod pins + `doctor.go templGeneratedWith` + flake `templGen` derivation (true upstream v0.3.1100 tag build; nixpkgs no longer supplies the generator) in one commit → 147 `*_templ.go` regenerated (zero `ResolveAttributeValue` refs, per-module GOWORK=off builds green) → 13 HTML goldens + website page goldens re-recorded (upstream icon-label spacing accepted after per-diff review) → demo CSS recompiled → guards/docs/gate-script updated (`check-templ-gate.sh` now compares pin ↔ flake generator). Security payoff: templ ADR-0004 attribute sanitization (spread + URL attributes), JS template-literal escaping, mixed-case attribute tightening. Consumers must pair templ-components ≥ v1.27.0 with templ ≥ v0.3.1100. #368/#369 were NOT bundled — unblocked as standalone events (see rows).
- TODO_LIST purge (2026-12-21): Migrate the remaining ~48 raw `chromedp.Poll` sites onto `pollBool`/`pollTrue`/`pollText`; then ban raw Poll in visualtest (forbidigo or convention) — done — poll migration + raw-Poll ban guard
- TODO_LIST purge (2026-12-21): Website CI parity bundle: `go test ./...` step in `website.yml`; make `html-validate` blocking (or replace with a Go validator, deleting the Node step); post-deploy smoke step (site URL + demo `/health`); `ci-repro.sh --website` lane (npm install pair + build.sh + html-validate + website tests) — done — website.yml test step + blocking html-validate + post-deploy smoke + --website lane with tidy-check
- TODO_LIST purge (2026-12-21): Website module CI lint lane (+ fix findings, if any) — done — website lint lane in website.yml + ci-repro --website
- TODO_LIST purge (2026-12-21): CI lint robustness: drift-guard asserting ci.yaml's lint module set == ci-repro.sh's; make the Lint job continue past per-module failures + aggregate a summary — done — check-lint-modules.sh + per-module PASS/FAIL CI summary
- TODO_LIST purge (2026-12-21): SidebarNav component pixel goldens (light, dark, sections variant) — done — sidebar_nav goldens light/dark/sections
- TODO_LIST purge (2026-12-21): Browser-prove the permanently-dark opt-out tokens; write `docs/migration/` note for the sidebar default flip; dedupe the opt-out snippet (custom.css canonical) — done — TestSidebarNavClassicDarkOptOut + docs/migration/sidebar-theme-adaptive.md
- TODO_LIST purge (2026-12-21): Make `TestPrerenderMatchesLiveServer` deterministic (prerendered timestamps vs live fetch under load, minute-boundary flake) or retry-tolerant — done — wall-clock normalization shipped CHANGELOG v1.19.3
- TODO_LIST purge (2026-12-21): Sweep remaining sub-4.5:1 TEXT tone classes — done 2026-10-15 — audit with computed contrast: the library is CLEAN. Every semantic text site already carries -700 light shades (scrollback green/amber-700, trend 700s, outline buttons 700s — the earlier passes landed); red-600/blue-600 text sites PASS 4.5:1 (4.83/5.17 on white); chart legend text is gray with colored swatches; alert/stat/toast icons are aria-hidden decorative (3:1 bar, scoped out per this row). The row's cited example was stale (ScrollbackToneSuccess already green-700). One REAL failure found and fixed: the demo's htmx "up to date" text-xs used emerald-600 (3.3:1) → emerald-700. μ11.3 companion: `docs/planning/2026-10-15_warning-hue-decision-memo.md` (#428, → G1, default rec AMBER)
- TODO_LIST purge (2026-12-21): Extend the generated-file sync guard to the website module (`TestTemplGeneratedInSync` / `check-templ-sync.sh` assert `website/**_templ.go` imports match sources) — done — repo-wide bidirectional templ-sync (Go + shell)
- TODO_LIST purge (2026-12-21): `scripts/check-tc-sources-sync.sh`: diff each `cmd/tc/_sources/**/*.templ` against its library twin; wire into pre-commit Guard set + `TestPreCommitHookInstallsGuard` — done — check-tc-sources-sync.sh + hook/CI wiring
- TODO_LIST purge (2026-12-21): Compute `goldenStats` from `build.CountStats` in the website pages golden test — retire the last hand-typed count in the website surface — done — goldenStats derived from build.CountStats
- TODO_LIST purge (2026-12-21): Toggle component has NO visual goldens — done — 4 Toggle goldens (light/checked/dark/disabled)
- TODO_LIST purge (2026-12-21): Delete or consolidate orphaned `examples/demo/forms_demo.templ` (no Go references) — **Won't implement — premise stale — formsDemoPage is routed at /forms (examples/demo/main.go); not an orphan.**
- TODO_LIST purge (2026-12-21): `ci-repro.sh`: explicit verdict line + exit code to stdout (`tee`), optional `--quiet-diff` — done — VERDICT line + --quiet-diff
- TODO_LIST purge (2026-12-21): Verify the kanban demo section renders correctly under `?transport=datastar` / `?transport=htmx` single-transport views (screenshots) — done 2026-10-17 — premise corrected: the kanban page IGNORES `?transport=` (renders both boards, one per transport, always — the param is wire-only). Both transports are now pinned three ways: kanban route goldens light+dark (pixel), the 8-test `TestKanbanE2E*` suite under `nix run .#visual` (behavior: keyboard/drop/add-reset/pending/failure-revert on BOTH transports, 18.3s green), and the shots capture with the light-pin fix.
- TODO_LIST purge (2026-12-21): Cheap JS syntax gate (`node --check` on emitted component scripts) in CI, if node is guaranteed there — done — TestDemoInlineScriptsAreSyntaxValid: node --check over 91 scripts/13 routes
- TODO_LIST purge (2026-12-21): Docs: GlobalErrorHandling + inline kanban revert interplay (complementary, not double-reporting) in `docs/transport-wiring.md`; add the pending register + top-right-corner note to `docs/recipes/kanban-card-anatomy.md` — done — transport-wiring interplay paragraph + anatomy pending-register section
- TODO_LIST purge (2026-12-21): `docs/javascript-guide.md` decision ladder: the kanban pending register as the worked example of transport-event-driven UI state — done — js-guide worked example added
- TODO_LIST purge (2026-12-21): Extract the flaky-board pattern (stall/fail cards) into a reusable visualtest helper for future dual-transport stateful components — done 2026-10-17 — `visualtest/flaky.go` owns the contract (FlakySlowID/FlakyFailID conventions + FlakySlowDelay + the shared `FlakyFail` 500-revert branch, recipe documented for future stateful components); adopted in BOTH prior ad-hoc sites (kanban_e2e flakyMoveHandler + kanban_pending_visual server, the 2-caller rule); `FlakyFail` unit-pinned in flaky_test.go; TestKanbanE2E + TestKanbanPending + unit green in one run. Each site keeps its own stall shape (timed window vs stall-until-disconnect) — that difference is semantic, not duplication.
- TODO_LIST purge (2026-12-21): Hash-based `TestCSSFreshness` (mtime flaps under concurrent sessions produce false staleness) — done — TestCustomClassTokensCompiled (content check) + tc-btn-loading exemption
- TODO_LIST purge (2026-12-21): Demo endpoint security posture: rate-limit/abuse posture for the stateless `/errors/playground` GET form and the `/errors/*` routes — done 2026-10-17 - new "Demo endpoint security posture" section in docs/visual-testing.md (after the contract-markers cheat-sheet): stateless-GET render-only stance with handler-side field caps, the deliberate NO-in-app-rate-limit position (hosting layer owns abuse protection; the demo stays copy-able), the stateful-POST CSRF + same-origin contract, the CSP pin, and the executable HTTP contract pins (TestErrorRoutesServeStatusAndBody + TestErrorRoutesPlaygroundPinsQueryWiring). (docs/status/archived/2026-09-04_22-15_transport-wiring-sdk-session.md f30)
- TODO_LIST purge (2026-12-21): Verify sitemap `lastmod` values are meaningful post-build (not all build timestamp) — done — verified healthy — lastmod is git-derived per file, not build-stamped
- TODO_LIST purge (2026-12-21): `-count=1` convention for guard tests reading files outside their package (`go test` cache cannot see `os.ReadFile` inputs — TestGoDirectiveSkew false-green precedent) — done — convention documented in AGENTS M01 bullet
- TODO_LIST purge (2026-12-21): Update `docs/recipes/server-side-validation.md` to match `forms.ValidationError` (the demo migrated to the typed error model; the recipe never mentions it) — done — formState + summaryErrors glue added with forms.ValidationError
- TODO_LIST purge (2026-12-21): Make `SITE_SKIP_STARS=1` the DEFAULT for every non-production dist entry point; flag-gate the live-stars production build — done 2026-10-15 — build.sh inverted 2026-09-23 (SITE_LIVE_STARS=1 opt-in; CI Website job sets it for the deploy artifact); the LAST gap (bare `go run ./cmd/site` still defaulting to a live GitHub lookup) closed by flipping the binary default: `--skip-stars` now defaults true, new `--live-stars` opt-in flag, `--skip-stars=false` still forces live; siteshots serves an existing dist (no build, no lookup) so every entry point is deterministic-by-default now
- TODO_LIST purge (2026-12-21): Repeatable Lighthouse lane: `.#lighthouse` flake app (chromium + npx lighthouse + cleanUrls dist server) or a chromedp nav-timing budget test in visualtest — done 2026-10-17 — picked the chromedp shape (no npx/CHROME_PATH dance): `visualtest/nav_timing_test.go` grades 4 representative demo routes (index/display/forms/kanban) on REAL Chromium PerformanceObserver metrics — FCP, LCP, CLS, load-event-end vs generous budgets (1500/2500ms, 0.1 CLS, 5s) that exist to catch regressions, not to grade hosting. First-run numbers pinned in the log (FCP ~770-870ms, CLS ≤0.005, load ≤1.2s). Same headless Chromium + in-process server as the visual suite; runs with it.
- TODO_LIST purge (2026-12-21): Extract the cleanUrls dist-server helper; share with shots/docs — DONE 2026-09-23 — `visualtest/internal/distserver.Handler` now serves ogshot/shots/siteshots AND `site_routes_test.go` (packages moved from tools/internal to visualtest/internal so the whole module can import them)
- TODO_LIST purge (2026-12-21): Library audit: grep all `.templ` sources for `role="combobox"` on non-text inputs; decide whether an ARIA-in-HTML check belongs in the library guards — done 2026-10-05 — verdict CLEAN: both `role="combobox"` sites (forms.Combobox, forms.FilterDropdown) sit on `type="text"` inputs; the axe sweep's aria-allowed-role rule is the standing machine check
- TODO_LIST purge (2026-12-21): Update `docs/visual-testing.md` with the site route tier (8 route goldens, axe sweep, touch/zoom audits, `TestSiteSalesCopyButton`) + the skip-stars pin — done 2026-10-17 - the site tier section now carries the full 5-test inventory table (TestSiteRouteGoldens with the 2x2x2=8-golden arithmetic, TestAxeSweepSiteRoutes + ledger pointer, TestSiteTouchTargetAudit, TestSiteZoomReflowAudit, TestSiteSalesCopyButton), the skip-stars pin rewritten to the post-#271 reality (live lookups are opt-in via --live-stars/SITE_LIVE_STARS=1), and a Running-section note pointing at TestDemoNavTimingBudget. The site tier shipped 2026-09-19 but the doc predates it; `.#visual`'s `SITE_SKIP_STARS=1` determinism pin is undocumented there. (docs/status/archived/2026-09-04_22-15_transport-wiring-sdk-session.md f22)
- TODO_LIST purge (2026-12-21): Update templ-components SKILL.md site section: search scope invariant, sitemap lastmod convention, `topLevelPages` structure — done 2026-10-17 - the section was already fully written (topLevelPages, git-derived lastmod sources, markdown-only search scope); this pass verified all three claims against website/cmd/site and de-TODOed the section heading. The skill's website guidance predates the 2026-09-19 session's structural changes. (docs/status/archived/2026-09-04_22-15_transport-wiring-sdk-session.md f23)
- TODO_LIST purge (2026-12-21): Grep the repo for remaining `WriteString(literal + literal)` sites (gopls `writestring` analyzer is not a golangci-lint analyzer) — done 2026-10-05 — repo sweep found 5 sites, all split (3 in examples/demo `writeDatastarPatch`, 2 in website sitemap builder); demo + website suites green
- TODO_LIST purge (2026-12-21): Verify demo CSS freshness vs the T15 arbitrary-variant classes (`[&>details]:…` are site.css-scoped; demo scans `**/*.templ` repo-wide) — done 2026-10-06 — settled: the variant classes exist ONLY in `website/internal/pages/sales.templ` (site.css-scoped by design); zero demo `.templ` renders them, so demo app.css omitting them is correct, not stale
- TODO_LIST purge (2026-12-21): Document the warm-dark `dark:`-pair override pattern in `docs/theming.md` AND the website theming content page — done 2026-10-17 - new "The warm-dark dark:-pair override" section in BOTH docs/theming.md (after Dark mode) and website/content/docs/guides/theming.md: the explicit both-mode Class-literal pair, the complete-literal scanner rule with the safelist as sanctioned escape hatch, the arbitrary-child variant form, and the global-@theme-shade-pair pointer back to the adoption guide; website suite green (link check included). The pattern (explicit `dark:` overrides to beat library shell defaults; arbitrary-child variants as complete literals) is proven and recipe-documented but missing from both theming docs. (docs/status/archived/2026-09-04_22-15_transport-wiring-sdk-session.md f20/f48)
- TODO_LIST purge (2026-12-21): Post-deploy production spot-checks: Lighthouse on live prod (Firebase caching/CDN effects), sitemap `/` + `/sales` lastmod, stars badge live render, `website.yml` path-filter parity — done 2026-10-17 - FOUND AND FIXED A REAL PROD BUG: the live sitemap showed lastmod = deploy-day for ALL 20 pages; root cause proven by a depth-1 shallow-clone experiment (`git log -1 -- path` in a shallow repo answers EVERY path with the HEAD date), so the CI build has shipped uniform build-day lastmod forever; FIX: `fetch-depth: 0` on the Build Website checkout (actionlint + shellcheck green) - live heals on the next deploy. Other checks: stars badge live render VERIFIED (the page carries "4 Stars" - a real GitHub lookup; the badge is there, the first probe just searched the wrong label); Firebase HTML caching sane (`public, max-age=0, must-revalidate`); website.yml path-filter parity verified (website/** + examples/demo/** + workflow file); Lighthouse-on-live NOT executable in this env (no Lighthouse binary; the local nav-timing lane covers the local half) - the prod-representative check is deferred to the next driver-up env with network+chromium. Local dist numbers lack prod headers; the deploy is the first with lastmod + skip-stars split. (docs/status/archived/2026-09-04_22-15_transport-wiring-sdk-session.md f34/f42/f43/f44)
- TODO_LIST purge (2026-12-21): ogshot × `SITE_SKIP_STARS`: verify whether OG cards render the stars badge at all; document either way in the ogshot README — done — verified 2026-09-23: ogshot injects self-contained HTML (no stars fetch); noted in visualtest/tools/README.md
- TODO_LIST purge (2026-12-21): Serve self-hosted htmx only on pages that use it (sales/landing have zero `hx-` attrs; htmx 2.0.10 inline parse/eval costs ~0.5s TBT on static marketing pages) — done — layout.HTMXNone shipped CHANGELOG v1.19.3 (TestBaseHTMXNoneProvesHTMXOff)
- TODO_LIST purge (2026-12-21): `display.CodeBlock` — styled `<pre><code>` block (optional language label + integrated `CopyButton`) — **DONE 2026-10-30 (closed-by-verification, plan errata E2): SHIPPED** — `display/code_block.go` + `display/code_block.templ` on master with goldens + `tc` mirror; landed via #389 on 2026-10-10. Historical premise:
- TODO_LIST purge (2026-12-21): wire contract invariant tests: dialect drift-guard (htmx `hx-*` ↔ Datastar `data-on:*` attribute parity) + debounce-without-event invariant — done 2026-10-05 — TestTriggerModifiersRequireAnEventTrigger (4 cases × both dialects) + TestEveryActionFieldHasADialectContract (reflection drift-guard vs the dialect map), negative-control proven; fixed the found parity bug (orphan `__debounce`/`__throttle` on Datastar when no event trigger)
- TODO_LIST purge (2026-12-21): Add `forms.TagsInput` to `integration/csp_nonce_test.go`'s render set (TagsInput ships a singleton script; the "every inline-script component" sweep misses it) — done 2026-10-05 — subtest PASSes (non-SKIP); mirrored in TestNoEmptyNonceAttribute (nonce-omit-empty direction)
- TODO_LIST purge (2026-12-21): Errorpage demo/docs wiring tail: `/errors/playground` entry in the website error-pages guide, CopyCode demoed in the errorpage demo section, `WayOutAction`/`ErrorMaxWidth` documented in the guide — done 2026-10-05 — playground drives MaxWidth/CopyCode/WayOutAction (`TestErrorRoutesPlaygroundPinsQueryWiring`); guide gained "Recovery actions" + "Try it live"; recipe documents the recovery surface
- TODO_LIST purge (2026-12-21): Document the site's content convention (page data in `website/internal/pages/*.go` vs per-page templ; when to add which) — done 2026-10-05 — `website/internal/pages/doc.go` package contract + `website/README.md`
- TODO_LIST purge (2026-12-21): Ghost icon constants: `icons.ArrowPath` (`arrow-path`), `icons.Bars3` (`bars-3`), `icons.HandThumbUp` (`hand-thumb-up`) are exported `Name` constants with NO `iconPathData` entry — `icons.Icon()` renders the Question-mark fallback for them. Add path-data entries (alias the canonical icons the animation table already maps) or delete the constants — done — aliased via `iconAliases` + const↔pathData consistency guard
- TODO_LIST purge (2026-12-21): Re-baseline visualtest route goldens for `/` + `/sales` + siteshots eyeball of the rebuilt comparison matrix (mobile wrap) — chromedp v0.20.1 migration landed (a0c18c3c) and site content changed 2026-10-08 — done — goldens re-baselined in v1.21.0 + green read + eyeballed
- TODO_LIST purge (2026-12-21): Ship `llms.txt` from the website SSG: machine-readable catalog (components/icons/enums via `build.CountStats`, docs index via the search-index machinery) — shadcn-templ markets "AI-Ready"; our `/llms.txt` 404s (verified 2026-10-08) — shipped as `/llms.txt` from the SSG
- TODO_LIST purge (2026-12-21): Sweep ROADMAP/FEATURES/docs ideas files (100-IMPROVEMENT-IDEAS, STANDOUT-IDEAS, SUPERB-FOR-PERSONAL-USE, docs/*) for stale competitor claims (templUI/Alpine.js/goshipit counts) + add a re-verify cadence note to docs/comparison.md — swept 2026-10-08
- TODO_LIST purge (2026-12-21): Guard hand-typed doc numbers: TestDocsCountDrift patterns for README "Packages &#124; 20" + Tests row + UseCases "23 form components" + docs/comparison.md internals; pin website `statsDirs` to the canonical 9-package list in a build test; label the test-count definition beside the README row — all four guard patterns + statsDirs pin landed
- TODO_LIST purge (2026-12-21): README copy follow-ups: copy-editing pass; verify/soften the hero line "CSP-safe page" vs ThemeScript("") nonce exception; resolve nav-link intent (Why → /sales vs in-page anchor); GitHub render eyeball (mobile table overflow) — done — claims softened, nav intent resolved, anchors verified
- TODO_LIST purge (2026-12-21): README hero visual: regenerate a home screenshot ogshot-style with EVERGREEN text (old og/home.png bakes "94 components") + wire into README — pending owner answer (screenshot vs permanent code-block hero) — done — evergreen ogshot card is the hero (owner question resolved by execution)
- TODO_LIST purge (2026-12-21): Mirror docs/comparison.md as a rendered website docs page (today only a GitHub blob link from related-projects.md) — done — /comparison renders the repo doc single-sourced
- TODO_LIST purge (2026-12-21): ⚫ Reconcile the duplicate Toggle entries in CHANGELOG [Unreleased] (old translate-x wording + new inset-s wording coexist) — blocked on the parallel session that owns the entry — done — entries merged in the released section + duplicate-title guard added
- TODO_LIST purge (2026-12-21): Build `display.CommandPalette` — the only F109 FLIP (2026-10-08 re-check): CSP-safe `<dialog>`-based palette, client-side filter over server-rendered groups, selection via links or `wire.Action`, full testing ladder (spec → templ → props/enum → goldens → a11y sweep → e2e → docs counts → `tc` mirror) — done — shipped as display.CommandPalette with the full ladder
- TODO_LIST purge (2026-12-21): 386
- TODO_LIST purge (2026-12-21): 387 — DONE 2026-10-23 — `visualtest.AxeRuleID` types `AxeViolation.ID`; `md.HeadingID` types the website TOC heading ID (templ's `JoinURLErrs[T ~string]` accepts it, zero generated churn); `utils/golden` gained bounds-safe `lcsAt`; `visualtest` gained nil-safe `updateGoldens()` in place of five `*update` derefs. Branching-flow findings closed; website suite + visualtest compile + lints green.
- TODO_LIST purge (2026-12-21): 443
- TODO_LIST purge (2026-12-21): 995
- TODO_LIST purge (2026-12-21): 996
- TODO_LIST purge (2026-12-21): 998
- TODO_LIST purge (2026-12-21): 997
- TODO_LIST purge (2026-12-21): 521
- TODO_LIST purge (2026-12-21): 501
- TODO_LIST purge (2026-12-21): 520
- TODO_LIST purge (2026-12-21): ADR-sized decision: typed interval/intersect triggers in `wire.Event` — done — ADR-0043 typed triggers shipped ([Unreleased]: wire.Interval/Reveal/ThrottleMS/PreventDefault)
- TODO_LIST purge (2026-12-21): Catalogue survey: `SimpleNav` links as next transport-symmetric `Wire` candidate — done — NavLinkProps.Wire inherited by Nav/SimpleNav/MobileMenu, golden-pinned both dialects (nav_link_wire_test.go)
- TODO_LIST purge (2026-12-21): Demo niceties: file-backed kanban state, Dashboard-recipe kanban section — DONE 2026-10-23 — shipped in `[Unreleased]`: opt-in `KANBAN_STATE_FILE` persistence and the dashboard-recipe kanban section.
- TODO_LIST purge (2026-12-21): Route goldens: dark variants for all 7 demo routes (only dashboard_dark exists) — done — dark variants for all swept routes
- TODO_LIST purge (2026-12-21): Route goldens: 375px mobile captures for the 4 swept routes — done — mobile 375px captures (login/auth/forms/users)
- TODO_LIST purge (2026-12-21): Route goldens: RTL captures (sweep asserts overflow; pixels pin mirroring) — done — dashboard + forms RTL captures
- TODO_LIST purge (2026-12-21): Keyboard-only demo traversal (Tab-order UX) — done — automated half: TestKeyboardTraversalFocusVisibility (caught + fixed invisible search input)
- TODO_LIST purge (2026-12-21): Website: consumer-facing kanban guide page (docs-health BUILD) — the site has zero kanban docs; seed from the recipe — done — guides/kanban-board.md shipped + sidebar entry
- TODO_LIST purge (2026-12-21): e2e: cover the move endpoint 422 sorted-view rejection once a demo endpoint does sorted-position validation — done 2026-10-17 - the validation EXISTS now: moveErr/applyErr reject moves whose card the server state lacks OR whose target column is unknown (the silent no-op could even EAT a card from its source column), answer 422 errKanbanStaleView; index overflow stays a clamp (legitimate self-healing race). Pinned in the SHARED probe table (runKanbanContractProbes) so demo + e2e implementations cannot diverge: stale move after reset = 422 on BOTH /api/kanban/htmx and /api/kanban/datastar; both contract tests green. The contract is documented (ParseKanbanMove godoc + recipe) but neither demoed nor browser-proven. (f37)
- TODO_LIST purge (2026-12-21): Session-scoped CSRF token store for the demo (per-process token today) — done - the store SHIPPED 2026-09-23 (examples/demo/csrf_session.go: withDemoSession middleware mints a SameSite=Lax HttpOnly cookie per visitor, demoSessionTokenValid fails closed on empty/foreign sessions) and is wired at the mux root; the premise (per-process token today) was STALE. This pass verified the wiring, added the missing direct contract test (examples/demo/csrf_session_test.go: first-visit cookie mint incl. SameSite assertion + matching-validates / foreign-cookie-fails-closed / no-cookie-fails-closed), demo suite + lint green. Demo realism ceiling — only if consumers study the demo's security modeling. (2026-09-17 status §e8)
- TODO_LIST purge (2026-12-21): Mirror hardening: Go test that `MIRRORED_PKGS` (bash) == `mirroredPackages` (Go) + `*_types.go`↔`.templ` pair-completeness test + `tc add` smoke tests into `t.TempDir()` (eyebrow, auth_layout) — done — TestMirroredPackagesListsMatch + TestTypesFilesHaveTemplTwin + TestAddSmoke (cmd/tc)
- TODO_LIST purge (2026-12-21): Guard self-test `scripts/test-tc-sources-guard.sh`: 6 scenarios (clean/drift/new/orphan/rename/missing-pkg) in a detached temp worktree, idempotent ×2 — done — scripts/test-tc-sources-guard.sh (16 scenarios) + ci.yaml:113 CI lane
- TODO_LIST purge (2026-12-21): `packageDeps`/`packageImports` audit for the 22 rescued components; review `--list-deps` honesty for kanban/charts (`chart_geometry.go`!) — done — TestPackageDepsCoverPackageFiles (cmd/tc/deps_coverage_test.go)
- TODO_LIST purge (2026-12-21): Dup-gate enforcement (D1): verify art-dupl repo packagable → flake input or documented PATH → ADVISORY `art-dupl check` lane in `scripts/ci-repro.sh` → determinism double-run → AGENTS note — done — advisory art-dupl lane in scripts/ci-repro.sh:289-314 with binary version logged; green x2; AGENTS note
- TODO_LIST purge (2026-12-21): Doctrine verify: `nix run .#visual` kanban e2e (extracted `newKanbanReadyTab`) + `go build ./...` all 7 modules + website tests — done (verified 2026-10-17) — `nix run .#visual -- -run 'TestKanbanE2E' -count=1` → `ok visualtest 18.306s` (all 8 e2e tests: keyboard/drop/coarse-pointer/cross-board/announce/add-reset/pending/failure-revert); `go build ./...` green on root + all 8 sub-modules (incl. visualtest + website); website suite green (`GOWORK=off GOEXPERIMENT=jsonv2 go test ./...` this session).
- TODO_LIST purge (2026-12-21): Docs truth: sweep stale `tc new` → `tc init`/`tc add`; check website/FEATURES/README `tc add` coverage claims (derived counts only); CHANGELOG `### Fixed` reframe of the 22-file rescue — done 2026-10-06 — all three settled: living docs carry no stale `tc new` (AGENTS' single mention correctly narrates the never-shipped command; other hits are archived status/plan docs); README/FEATURES/website make no `tc add` coverage claims at all; the CHANGELOG `### Fixed` entry ships the 22-file rescue
- TODO_LIST purge (2026-12-21): Guard UX: `TC_SKIP_SYNC=1` opt-out (loud banner) + measured runtime (replace inherited "<100ms") + direction-1 error → `--fix` pointer + vestigial-pattern confirm — done (verified 2026-10-17) — all four behaviors live in `scripts/check-tc-sources-sync.sh`: skip banner verified by run (exit 0 + 4-line stderr banner), measured runtime prints on every finish path (`tc-sources guard runtime: 142ms`, replacing the inherited prose — no stale "<100ms" claims remain in AGENTS/docs), direction-1 failure prints "Run scripts/check-tc-sources-sync.sh --fix, review, and commit"; `scripts/test-tc-sources-guard.sh` passes 19/19 (drift/orphan/stray/unfixable matrices).
- TODO_LIST purge (2026-12-21): `starter/` dead-CSS: 3 of 5 starter files appear unconsumed by `tc init` (theme.css, styles.css, theme.out.css) — trace, then delete-or-wire ⫱ (sibling of #211) — done 2026-10-06 — trace complete (`tc init` writes only app.css + custom.css, `cmd/tc/main.go:291`); all three dead files deleted (styles.css + templ-components-theme.css tracked, the .out.css copy was gitignored litter); `TestCompiledCSSInventory` refused all three — CORRECTED same-day (b7a27880): the theme file was MISDIAGNOSED (the scaffold's app.css imports it, so every scaffolded project failed its first Tailwind compile); tc init scaffolds all three again (TestStarterCSSMatchesTemplates byte-parity with templates/ restored), the guard now refuses only styles.css + the .out.css litter (both untracked/ignored; the session tripwire flags their churn), and the live starter dir is {app.css, custom.css, templ-components-theme.css}
- TODO_LIST purge (2026-12-21): ADR-0009 refresh: current per-threshold counts + baseline-regeneration ritual link — done 2026-09-23 (122-group count, tool-version pin, re-record ritual, budget-doctrine retraction) — remainder: `art-dupl check` step in plan-authoring checklist remainder done 2026-09-23 (step 5 added)
- TODO_LIST purge (2026-12-21): ; then re-record this baseline — done 2026-09-23 locally under the pinned fork (122 groups, gate green ×2; ritual documented in ADR-0009)
- TODO_LIST purge (2026-12-21): DONE 2026-10-23 — verified: `tc ls` footer is runtime-derived (`cmd/tc/main.go` counts the embedded registry, no hand-typed value), the ci-repro guard-failure path prints the failing step and exits non-zero, the AGENTS post-daemon re-verify note is live, and the `--min-lines` keep verdict is recorded in ADR-0009. Original scope: small polish: `tc ls` footer "N components addable" (derived, guarded) + ci-repro guard-failure output review + AGENTS post-daemon re-verify note + — `--min-lines` keep-or-reject keep-default verdict recorded in ADR-0009 2026-09-23
- TODO_LIST purge (2026-12-21): Promote `art-dupl check` to a BLOCKING CI job ⫱ — DONE 2026-10-30 — `clone-gate` job live in ci.yaml (blocking, installs the baseline-pinned rev; per the C02 packet, owner ratification = the job landing green, veto = revert one workflow file); pin lockstep asserted by scripts/check-dupl-pin.sh in the Lint job + ci-repro --lint
- TODO_LIST purge (2026-12-21): Dup-gate drift guard: baseline entry count ↔ ADR-0009/AGENTS "accepted groups" claims (extend `utils.TestDocsCountDrift`) — DONE 2026-09-23 — `countBaselineEntries` pins CHANGELOG/ADR/AGENTS claims; caught the stale CHANGELOG 39 on its first run
- TODO_LIST purge (2026-12-21): Consolidate `TitleTag` (CardProps/EmptyStateProps/CollapsibleSectionProps) into a `HeadingTagType` enum + `IsValid` + table guards — DONE 2026-09-23 — defined type, literals still compile; counts bumped 62→63, FEATURES table row added
- TODO_LIST purge (2026-12-21): Remove the now-redundant `isValidHeadingTag` normalization in collapsible_section — DONE 2026-09-23 — headingTag's default branch covers it; goldens untouched
- TODO_LIST purge (2026-12-21): Name the calendar aria-label literals ("Previous month"/"Next month") as constants per goconst discipline — DONE 2026-09-23 (`calendarPrevMonthLabel`/`calendarNextMonthLabel` in calendar_nav.go)
- TODO_LIST purge (2026-12-21): ADR-0009: explicit entries for datastar↔htmx `normalize` script twins + list_note↔end_of_list semantic twins — DONE 2026-09-23 ("Accepted twin pairs" section)
- TODO_LIST purge (2026-12-21): ADR-0009 appendix: per-group verdict table for the t=2 (37 shown) + t=3 (6 shown) sets — done 2026-10-17 — appendix appended to ADR-0009: the historical 37+6 verdicts consolidated by reference to the prose sections, PLUS the current advisory sets under fork v0.9.1-20261016 (74 t=2 + 9 t=3 groups) dispositioned into 11 signature classes with one verdict each (all ACCEPT-structural/idiom/token-noise; zero new extraction decisions); the owed baseline re-record against the new analyzer is filed as #435.
- TODO_LIST purge (2026-12-21): Cross-reference comment (or shared fixture) for `calendarNavQuery` duplicated between the demo server and the e2e contract test — done — TWIN comments on both calendarNavQuery copies
- TODO_LIST purge (2026-12-21): `visualtest/tools/*/README` or doc comments pointing at `visualtest/internal` so future tools reuse instead of copy — done — visualtest/tools/README.md points at visualtest/internal
- TODO_LIST purge (2026-12-21): `--selftest` flag convention for capture tools (allocator + listener come-up) as their permanent smoke — done — -selftest flags on ogshot/shots/siteshoot mains (3 tools)
- TODO_LIST purge (2026-12-21): Re-run art-dupl at t=2/t=3 post-extraction; prune ADR entries whose groups vanished (ledger hygiene) — DONE 2026-09-23 — green at t=1/2/3; entries located by symbol, historical line numbers disclaimed in ADR
- TODO_LIST purge (2026-12-21): Sweep `.golangci.yml` varnamelen config: 2 forced `coord` renames — naming guidance vs lint-churn — done 2026-10-17 — VERDICT: guidance, keep. The forced rename was `for _, c := range coords` → `coord` (sparkline): the old `c` was ambiguous and the rename is self-documenting; the ignore-names list is already generous (28 established names) and stays a CLOSED set — the policy is now written into `.golangci.yml` as a comment (flagged cryptic vars get renamed to their domain name, never exempted). Lint green across all modules.
- TODO_LIST purge (2026-12-21): CI lane running the tc-sources guard self-test (#284's script) so guard regressions surface outside pre-commit — done — ci.yaml:113 runs scripts/test-tc-sources-guard.sh
- TODO_LIST purge (2026-12-21): Document the five new extraction helpers (sparklinePointCoords, headingTag, chartSeriesGroup, calendarMonthNavLink, visualtest/internal) in FEATURES/skill reuse lists — DONE 2026-09-23 (skill/SKILL.md "Shared internal helpers" table)
- TODO_LIST purge (2026-12-21): Forensics one-liner: why the paste-era binary discovered 575 files vs 548 — confirm the `_sources`-exclude divergence is the whole delta — done — ADR-0009 records the 657-file generation-skew verdict
- TODO_LIST purge (2026-12-21): Add evening-pass extraction render paths to demo smoke coverage if demo-visible (headingTag affects Card/EmptyState/CollapsibleSection demos) — done 2026-10-17 — VERDICT: condition FALSE, no change. `rg` proves examples/demo/ contains ZERO `HeadingTag`/`TitleTag` usage: demo pages render only the default h3 branch, which every route golden already pins pixel-level; the non-default branches (h1-h6) are pinned by display package goldens. A demo smoke `-contains` check would re-assert what two golden tiers already guarantee — coverage theater, not coverage.
- TODO_LIST purge (2026-12-21): Prune the `/tmp` gate-forensics logs into `docs/reviews/` appendix, or declare them accepted-loss in ADR-0009 — done — declared accepted-loss in ADR-0009
- TODO_LIST purge (2026-12-21): Evaluate `//art-dupl:accept` directives (fork feature) vs hash baseline for accepted residues (headingTag call pair) — done — evaluated, REJECTED: hash baseline wins (ADR-0009, directives NOT adopted)
- TODO_LIST purge (2026-12-21): art-dupl upstream: make `check` print actionable-vs-raw counts distinctly — FILED 2026-10-31 — LarsArtmann/art-dupl#12 (with the actionable-vs-baseline-vs-new split proposal)
- TODO_LIST purge (2026-12-21): art-dupl upstream: `--baseline-version-must-match` guard — FILED 2026-10-31 — LarsArtmann/art-dupl#13 (verified absent at HEAD `308d8d75`)
- TODO_LIST purge (2026-12-21): CHANGELOG exemption rule for private-internal refactors: decide + write into the release-convention section — DONE 2026-09-23 (rule in docs/release-checklist.md; dedup pass classified exempt; [Unreleased] warm + count-corrected) ⫱ resolved to the cheapest reversible default per plan g-q3a
- TODO_LIST purge (2026-12-21): `errorpage.FamilyFromStatus(status int) Family` — the inverse of `FamilyStatusCode` — done 2026-10-17 — shipped in `errorpage/styles.go` (409→Conflict, 429/503→Transient, 502/504→Infrastructure, 500/501/505+→Corruption, other 4xx→Rejection); exhaustive table + 100-599 sweep + status-level round-trip tests + Example; FEATURES row. **⫱G1 residue:** 500→Corruption follows the in-repo precedent (FromError unknown → Corruption); the cqrs dashboardui flavor (500→Infrastructure) is a ONE-LINE flip in `FamilyFromStatus`'s default branch + 3 test literals if the owner decides otherwise.
- TODO_LIST purge (2026-12-21): `AppShell` inline `--tc-sidebar-w` → a class instead of `style=` — done 2026-10-17 — `tc-sidebar-w-{sm,md,lg,auto}` classes in `templates/custom.css` + starter mirror, inline `style=` removed (tests assert `AssertNotContains "style="`), `TestInlineStyleCompliance` exemption deleted, compiled CSS recompiled (all 4 classes verified present), class inventory regenerated, adoption-guide CSP caveat updated. Green: `go test ./utils/ ./layout/ ./integration/`
- TODO_LIST purge (2026-12-21): `GridColsAutoFit`: emit a static class, or ship a `safelist.css` consumers `@import` — done 2026-10-17 — shipped `templates/safelist.css` (160–320px + 12–24rem ladder, 9 classes, live-compiled + verified on tailwindcss 4.3.3: all 9 emit through `@import`), `templates/app.css` imports it, `tc init` scaffolds it (file list + `TestStarterCSSMatchesTemplates` pair + byte-synced starter copy), guide section + FEATURES Grid row point at it. Arbitrary widths keep the consumer's own `@source inline(...)`.
- TODO_LIST purge (2026-12-21): `display.Table.BodyID` (+ `Body templ.Component` slot) for SSE live-row insertion — already shipped — BodyID + Body slot live in `display/table.templ` (pinned by table_test.go); CHANGELOG'd twice
- TODO_LIST purge (2026-12-21): `errorpage.ErrorHandler` wrapper: document the adoption path, or record the accepted divergence — done 2026-10-17 — decision: DOCUMENT the composition (wrapper stays minimal by design). "Choosing an adoption path" decision table added to the website error-pages guide: wrapper / `FromError`+own shell / per-status domain messages via prop overrides + `FamilyFromStatus` / HTMX fragment exchanges → real status + `htmx.GlobalErrorHandling` toast (never a full page). Website suite green incl. link check.
- TODO_LIST purge (2026-12-21): Guard test: library inline `style=` emissions stay within the documented exemption set — already shipped 2026-10-01 — `utils.TestInlineStyleCompliance` (commit c2d74c15); runs in the per-module utils test lane
- TODO_LIST purge (2026-12-21): _Next free ID: 335._ — (superseded 2026-10-15 — the file footer owns the next-free-ID; section footers are historical)
- TODO_LIST purge (2026-12-21): DONE — PR #30 `fix/nonce-omit-empty` whole (nonce feature + guards/sweep + #331 wire guards + #333 playground + #334 docs, plus the follow-on session commits: AGENTS diet to 377, session tripwire, #349/#337 strikes, tc-init theme scaffold, templ-pin guard + go-auto-upgrade skip) — REBASE onto post-#28 master first, then witness green lanes and merge
- TODO_LIST purge (2026-12-21): Session edit-survived tripwire: end-of-session `git diff <session-start-SHA>` review habit (or scripted) — done — `scripts/session-tripwire.sh` (dirty-tree gate, diff stat, re-tracked deletions, added-then-deleted churn, daemon/real-commit overlap flags)
- TODO_LIST purge (2026-12-21): Extend `docs/version-support.md` "What a floor bump looks like" — done 2026-10-17 — checklist grew from 4 to 8 items: all toolchain pins in ONE commit (go.work + every go.mod, nixpkgs-go, golangci-lint ≥ v2.14, CI go-version, demo Dockerfile image), BOTH golden families incl. the website's page goldens (the missed one), docs-floor prose sweep (TestDocsCountDrift counts), AGENTS floor line, and the post-release consumer-tag smoke (`check-tag-compiles.sh`)
- TODO_LIST purge (2026-12-21): Golden diff readability — done 2026-10-17 — `utils/golden` replacement pairs over 160 chars are windowed around their first difference (±80 chars, ellipsis + `…(+N chars)` markers) AND followed by a `~~~ word diff:` line isolating only changed tokens (LCS over whitespace tokens); short lines keep the exact historical format; pinned by `TestDiffLongLineReadability` + `TestDiffShortLinesStayVerbatim`
- TODO_LIST purge (2026-12-21): docs-health VERIFY sweep over "Open" TODO rows — swept 2026-10-15 — struck: #270 (premise shipped: v1.21–v1.23 published, tag-compiles green), #367 (OG card redesigned count-free — cannot go stale), #354 (verification bundle re-executed green at v1.23.0). Verified still-open: #211 (both compiled CSS artifacts still tracked distribution targets — release.sh compiles them, starter ships styles.css; the "deleted via #290" rumor is FALSE), #212/#329/#383 (owner-gated, blockers accurate). Rows #356/#271/#362 struck earlier the same day with provenance.
- TODO_LIST purge (2026-12-21): Spot-check `errorChips` escaping of the playground `code` param (XSS probe through templ text interpolation) + pin with a test — done 2026-10-06 — `TestErrorCodeChipEscaping`: raw `<script>` absent, all three interpolation sites entity-escaped
- TODO_LIST purge (2026-12-21): TagsInput's omit-empty strategy diverges from the nonce-omit-empty contract... — done 2026-10-06 — ALIGNED: the script now always renders with the omit-empty nonce rule (`nonce=""` impossible); old skip-behavior pins updated, `utils.ScriptComponent` named the canonical writer
- TODO_LIST purge (2026-12-21): Promote the demo zero-empty-nonce page sweep (AGENTS prose) to a real test across demo routes — done 2026-10-06 — `TestNoEmptyNonceAcrossDemoPages`: 28 routes, zero `nonce=""`
- TODO_LIST purge (2026-12-21): Fold the remaining bespoke script writers onto `utils.ScriptComponent` and regenerate their goldens — done 2026-10-06 — htmx ViewTransitions, forms TagsInput, AND forms DirtyGuard (found by the f21 audit) all folded; `view_transitions_{global,off}.golden`, `tags_input_basic.golden`, `dirty_guard_script.golden` regenerated (whitespace-only); layout/embed.go htmx-runtime injection deliberately NOT folded (framework runtime class, omit-empty already correct); htmx/forms/integration suites green
- TODO_LIST purge (2026-12-21): Manual commits are BLOCKED: BuildFlow pre-commit `license-check` (go-licenses) fails on every sub-module... — done 2026-10-06 — ROOT CAUSE was NOT the missing LICENSEs: go-licenses v1.6.0 classifies stdlib by the GOROOT baked into its binary; under `GOTOOLCHAIN=auto` the active toolchain's stdlib lives elsewhere, every stdlib package was misread as "no module info", and all 10 modules failed. A machine-local `~/.local/bin/go-licenses` wrapper re-exports the active `go env GOROOT` before exec (upstream fix tracked as #352). The 6 published sub-modules also got the root MIT LICENSE (proxy serves module subdirs without the parent file; pkg.go.dev showed Unknown). Gate proven: `buildflow -s license-check` 10/10 green + a full-hook commit without `--no-verify` (`bed8aeb9`)
- TODO_LIST purge (2026-12-21): #325 follow-through: document the SSE live-row pattern (Table `BodyID` + `Body` slot + `hx-swap-oob`/SSE append) as a recipe — done 2026-10-17 — `docs/recipes/sse-live-rows.md`: htmx-ext-sse listener facts verified against the extension docs (separate script from core, `hx-ext`+`sse-connect` same element, named-vs-message events, no catch-all), the `sse-swap`+`hx-target`+`beforeend` append into the `BodyID` tbody, the templ-fragment SSE endpoint, stable row ids + `hx-swap-oob` in-place patching, and the cap-the-DOM discipline; cross-linked from custom-table-rows.md + SKILL recipes table. Datastar twin points at datastar-integration.
- TODO_LIST purge (2026-12-21): Confirm the session-start `cmd/tc/_sources/starter/styles.css` modification was intentional, not daemon churn — done 2026-10-06 — it was churn: a daemon tailwind-build cycle re-minified a DEAD artifact (nothing consumes it; `tc init` scaffolds only app.css + custom.css). styles.css (and two sibling zombies, TODO #290) deleted; the inventory guard now refuses resurrection
- TODO_LIST purge (2026-12-21): `nix run .#shots` the `/errors/playground` page light+dark after #333 (form select + code chip + width enum visuals) — done 2026-10-17 — `errors_playground_{light,dark}` added to the visual ROUTE GOLDENS (permanent pixel pin, additive not re-baseline: first run wrote, full suite re-run green 137.9s) + `/errors/playground` joined the `.#shots` page list. **BONUS BUG FIX:** the shots tool's light captures were silently DARK (headless prefers-color-scheme:dark → ThemeScript pre-applied `.dark`; light/dark PNGs were byte-identical) — tool now pins light by class removal; verified captures differ.
- TODO_LIST purge (2026-12-21): DONE — Post-merge daemon re-verify: `nix run .#css` byte-stability + website typescript pin + CI status
- TODO_LIST purge (2026-12-21): Sweep living docs for other falsified/fulfilled "Go 1.27" predictions (grep `Go 1.27`) — installation.md was one of likely several — done — README build-flag callout + requirements, docs/cli.md, website installation.md, ADR-0013 realized-note
- TODO_LIST purge (2026-12-21): DONE — Land the CI-unblock chain: merge PR #28 (10/12 checks green at last read 2026-10-06 — `Deploy Website + Demo` + `Release tag completeness` failing; diagnose first) → closes #25/#23; rebase + merge #31 (release guard) → closes #27; #32 (HTMLDataAttrs) → closes #18; #33 (Grid docs) → closes #21; rebase #30 (nonce sweep — expect its PolledRegion commit to drop as duplicate; re-verify the 10 route PNGs) → closes #24; delete merged branches; witness green master tip (RITUAL)
- TODO_LIST purge (2026-12-21): Post-merge verification bundle — satisfied 2026-10-15 on master @ v1.23.0 — full per-module loop `-count=1` green (utils, icons, errorpage, charts/echarts, datastar, htmx + root); `check-tag-compiles.sh v1.23.0` green ("All import paths compile at v1.23.0. Consumers are safe."); `TestDocsCountDrift` green; datastar suite re-run green; the golangci-lint v2.14.0-pin parity note lives in AGENTS' lint section
- TODO_LIST purge (2026-12-21): Docs surface for the nonce/HTMLDataAttrs wave — done 2026-10-17 — FEATURES utils Functions table gained `ScriptAttrs`/`ScriptComponent` rows (exact signatures), `Base` row documents `HTMLDataAttrs` (`<html>` data-* attributes), PolledRegion row states the aria-live polite default + assertive ban pointer; SKILL.md consumer catalogue utils table matches; CHANGELOG omit-empty entry now carries the consumer migration note (assert the `<script` tag, not the dead attribute)
- TODO_LIST purge (2026-12-21): DONE 2026-10-17 — AGENTS.md carries the "Agent single-writer protocol (2026-10-17, #357)" section (scope claim, re-read before edit, no staging outside scope, cross-session findings via TODO rows). Original scope: Agent single-writer protocol: AGENTS.md section for the two-agent shared-worktree lesson (check for active sibling sessions before starting an issue; claim issues via assignee/label; what converged vs collided)
- TODO_LIST purge (2026-12-21): Nonce/CSP deepening decisions: #24 Phase 3 opt-in strict mode (error on empty Nonce); forbidigo/convention guard banning literal `nonce=""` emitter sites in library sources; decide `templ.GetNonce(ctx)` auto-detect when Nonce is empty (Alert does, others do not); sweep for uncovered `<style nonce>` emitters — done 2026-10-17 - decision memo docs/planning/2026-10-17_nonce-deepening-memo.md: (1) strict mode REJECT (omit-empty makes empty safe; render-path errors violate the zero-panic guarantee; reopen = dev-only middleware if a consumer asks); (2) forbidigo ban REJECT (output sweeps own the class; forbidigo fights generated code); (3) auto-detect RESOLVED by ADR-0047 (utils.ResolveNonce: prop > context > omit); (4) style-emitter audit CLEAN (zero <style> sites; ScriptAttrs doc covers the form). Items 1-2 carry reopen conditions for the owner. Follow-through options on the landed nonce contract. (13:13 §f27/f28/f30/f31)
- TODO_LIST purge (2026-12-21): Nonce test follow-throughs: extend `TestNoEmptyNonceAcrossDemoPages` to assert scripts carry `demoNonceConst`; cross-link the with-nonce <-> omit-empty integration sweeps in comments; CHANGELOG omit-empty entry cross-refs `ScriptAttrs` <-> `ScriptComponent`; fuzz `ScriptComponent` output — done 2026-10-17 - all four: (1) TestDemoScriptsCarryDemoNonce walks the shared demoSweepRoutes list asserting every nonce-carrying script/style carries demoNonceConst - and immediately caught a false positive worth pinning: the inlined htmx runtime contains its own `nonce="${config.inlineStyleNonce}"` SOURCE literal, so the sweep regex is scoped to tag-opens (scriptNonceRe + TestScriptNonceReScopesToTagOpens); (2) cross-links both directions (demo sweep comment <-> integration/csp_nonce_test.go); (3) CHANGELOG omit-empty entry now names both helpers; (4) FuzzScriptComponent (utils/script_fuzz_test.go): escaped-nonce, never-empty-attr, verbatim-body, no-panic contract - seeds + 10s campaign clean. Demo + integration + utils suites green. Small pins that lock the contract's edges. (13-12 §f17/f21/f26/f28)
- TODO_LIST purge (2026-12-21): Website error-pages tails: `/errors/404-page` "Try it live" link beside the playground; `api-reference.md` rows for `WayOutAction`/`ErrorMaxWidth`/`CopyCode`; `SecondaryWayOut` in the playground form (low); `TestPlaygroundWidthEnumContract` full value-set pin; confirm the axe sweep covers `/errors/playground` — done 2026-10-17 - ALL FIVE: (1) live-404 link added beside the playground link; (2) api-reference "ErrorPage way out, width, and code chip" subsection (WayOutAction struct + SecondaryWayOut + CopyCode + ErrorMaxWidth enum); (3) SecondaryWayOut form field + handler wiring (truncate 60, href=/error-pages); (4) the route table now pins ALL FOUR ErrorMaxWidth values through the real handler (lg/4xl added; xl/2xl/clamp existed) + a notContains case proving the empty secondary renders no ghost action; (5) errors_playground added to axeSweepRoutes - sweep green, 3 rules 0 blocking, no ledger entries needed. Demo suite + website suite green. The playground grew; the guide and pins trail it. (13-12 §f18/f19/f20/f27/f49)
- TODO_LIST purge (2026-12-21): Derive the demo hero count from CountStats at demo build + sweep for remaining hand-typed `componentCount`-style constants — done-by-verification 2026-10-15 — full runtime derivation is impossible for the Dockerized demo (CountStats needs a repo checkout the image does not ship) and a build-time codegen step would just move the same constant into a generated file guarded by the same test. The existing `demo_counts_test.go` guard makes the consts drift-PROOF against FEATURES.md + README.md (both machine-guarded themselves — one number everywhere, verified). Sweep 2026-10-15: the guarded `componentCount`/`packageCount` pair in demo.templ is the ONLY hand-typed count class (the htmx-demo "48_210+tick*137" is fake ticker data, not a library fact)
- TODO_LIST purge (2026-12-21): BuildFlow health warns: lychee exclude for `docs/feedback/archived`; `interrogate` missing from PATH (install or skip_step); rebuild the BuildFlow binary (preflight warns 3bb229e vs HEAD ec87f04) — done 2026-10-17 - all three: (1) the exclude landed UPSTREAM in BuildFlow (~/projects/BuildFlow): docs/feedback/archived added to lycheeDefaultExcludePaths in BOTH mirrored copies (tools/providers/detectors.go + discovery/doctor/checks/lychee_fp_risk.go, the parity test pins the lockstep) + scripts/link-audit.sh ARCHIVE_RE + header comment; all three lychee/parity test packages green; (2) interrogate skip_step in .buildflow.yml (Python-only tool, zero Python sources - not-applicable by construction, same logic as the pnpm-audit note); (3) binary rebuilt from BuildFlow HEAD via nix build + nix profile install - `buildflow doctor` now reports binary-freshness GREEN (built at HEAD 756cd1d), config verify green (49 steps full mode). BuildFlow daemon committed the upstream fix coherently. Preflight noise hides real warnings. (13:13 §f42/f43 + Tier2-40; 13-12 §f24)
- TODO_LIST purge (2026-12-21): Process-guard smalls: environment-level `rg -rn` guard (alias/wrapper rejecting `-rn` — 4th recurrence); record the recurrence as a cross-project lesson (crush-config `references/lessons.md`, by commit); AGENTS one-liner for the daemon binary-golden blind spot (daemon commits don't pick up PNG churn — commit manually) — done — global PreToolUse bash hook `hooks/rg-no-rn.sh` wired via crush-config `modules/home-manager/crush.nix` (`rgNoRnGuard` option; 8-case unit matrix green, nix render checks green; ACTIVATION pending the crush-config branch merge + home-manager rebuild); 5th-recurrence lesson recorded in crush-config `references/lessons.md` (daemon commit e63e932); AGENTS daemon-bullet gained the binary-golden blind-spot one-liner. Note: grep/sed `-rn` stay legal — only ripgrep is gated
- TODO_LIST purge (2026-12-21): MobileMenu renders its singleton script only when links exist - revisit gating — done 2026-10-17 - DECISION: keep the links-gating (no behavior change). The gating is coherent: nav.templ gates MobileMenuToggle on the SAME len(links) condition, so the composed Nav path can never ship a dead hamburger; a script without menu markup would be dead weight, and menu-without-script is impossible (same condition). The subtle-trap class is now PINNED: TestMobileMenuScriptMarkupCoRender asserts menu+script co-render with links, NEITHER without links, and a no-links Nav emits no toggle. navigation suite green. Script/markup co-rendering invariant; the gating is a subtle dead-JS trap. (13:13 §f47)
- TODO_LIST purge (2026-12-21): `tc doctor` floors text vs the new Go 1.27 floor + sweep `website/content/docs/**` for other stale floors/counts after the version-support update — done 2026-10-17 - verified current: checkGOEXPERIMENT speaks 1.27 everywhere (env / go.mod go+toolchain directive / "use Go 1.27+"), `tc doctor` runs green on its library-repo checks; repo-wide stale-floor sweep (1.2x mentions minus CSS/changelog noise) found ZERO stale version claims in website/content/docs, cmd/tc, and docs/cli.md; hand-typed count sweep found ZERO (landing counts are build.CountStats-derived per AGENTS; TestDocsCountDrift green). Note: the first sweep pass tripped the rg -r replace trap (AGENTS gotcha) and showed phantom "n" placeholders - a correct re-run disproved them. Four known sites fixed; `tc doctor` output and the long tail unverified. (13:13 §f48/f49)
- TODO_LIST purge (2026-12-21): Regenerate the stale OG home card — done-by-redesign — ogshot's card no longer carries ANY count ("Derived counts are avoided on purpose: a static PNG cannot track them", ogshot main.go). A count-free card cannot go stale; the artifact was last regenerated 2026-10-09
- TODO_LIST purge (2026-12-21): report/audit
- TODO_LIST purge (2026-12-21): Browser-verify wave-1 CSS changes: RTL captures of carousel/toggle/avatar/toast + textarea auto-grow spot check (plan F-17/F-27) — done — the chromedp v0.20.1 migration landed same evening and the FULL visual suite ran green (`nix run .#visual`, 169.8s: all demo route goldens ≤0.0174% mismatch, site routes re-baselined for the hero `bg-linear` + build change, axe sweep green); remaining scope moves to #372's direction-scoping e2e proof
- TODO_LIST purge (2026-12-21): Element-scoped `dir` resolution in the 3 RTL-aware JS handlers (menuKeyboardNavJS in `display/shared.go:384`, `display/tabs.templ:222`, `display/carousel.templ:159`): read `e.target.closest('[dir]')`, else `document.documentElement`, then `.getAttribute('dir')` instead of `documentElement` only — done — all three handlers ship `container.closest('[dir]')` (else `document.documentElement`) resolution, pinned by `display.TestRTLDirectionReadsAreSubtreeScoped` (implemented same day, 2026-10-08; e2e visual proof rides TODO #370)
- TODO_LIST purge (2026-12-21): Modernize the axe-sweep polling handshake (`visualtest/axe.go`) to chromedp v0.20's `EvalAwaitPromise` (wait for the axe-core promise instead of poll-sleep loops) — done 2026-10-17 — RunAxe now evaluates `axe.run(document, …)` with `chromedp.EvalAwaitPromise` and decodes by-value straight into `AxeResults`: the window-parked `__tcAxeJSON` payload, the poll-true wait, and the `"ERR:"` sentinel are gone; a rejected promise surfaces as `*chromedp.ExceptionError` wrapped as `errAxeRuntime`, other errors stay chromedp failures. Verified with the positive control + the /display sweep route on the new handshake.
- TODO_LIST purge (2026-12-21): `utils/format` helpers: `FormatBytes`/`FormatDuration`/`FormatPercent`/`StringOrDash`/`FormatCompactCount` + tests + bench — done — `utils/format` shipped (Bytes/CompactDuration/ClockDuration/Percent/StringOrDash/CompactCount, tests+bench ~40–90ns/op)
- TODO_LIST purge (2026-12-21): `display.CodeBlock` — BUILD NOW (supersedes the wait in #328; gate flipped) — done — CodeBlock + CompactID variant + integrated CopyButton, 7 goldens, tc mirror
- TODO_LIST purge (2026-12-21): `forms.FilterBar` — sticky auto-submit filter composition (Reset, noscript fallback, dual-transport) — done — FilterBar shipped (composite change trigger, Reset, noscript Apply, sticky opt-in, Wire) + FilterBar e2e both transports + recipe doc
- TODO_LIST purge (2026-12-21): `forms.FilterChips` — zero-JS link/query-param filter chips — done — FilterChips + `FilterToggleHref` query builder shipped, aria-current, role=group
- TODO_LIST purge (2026-12-21): `display.StatusDot`/LivePill — pulsing status dot + live pill — done — StatusTone enum (5 tones) + StatusDot + LivePill shipped, pulse ring motion-reduce safe
- TODO_LIST purge (2026-12-21): `display.DataState` — disabled → unavailable → empty → content ladder — done — DataStateState enum (4 rungs) composing EmptyState shipped
- TODO_LIST purge (2026-12-21): `forms.SegmentedControl` — single-select button group (link or submit mode) — done — radio mode (peer-checked labels) + link mode (aria-current) shipped, zero JS
- TODO_LIST purge (2026-12-21): `display.SegmentBar` — stacked proportion bar + legend, deterministic palette — done — flex-grow proportions + 8-pair label-keyed palette + legend, light+dark pixel goldens
- TODO_LIST purge (2026-12-21): `display.Lightbox` — native `<dialog>` image viewer (zoom/rotate optional) — done — Lightbox shipped (thumbnails/trigger, prev/next, rotate, zoom, captions, CSP-safe singleton) + browser e2e
- TODO_LIST purge (2026-12-21): Small batch: `layout.MetaRefresh` helper, `Table.StickyHeader`, `StatusBadgeWith` injectable mapper, `ImageProps` blur-up — done — all four shipped (MetaRefresh zero-JS refresh; StickyHeader thead pin; StatusBadgeMapper type + MapStatusToBadgeType; Image.Placeholder blur-up)
- TODO_LIST purge (2026-12-21): UPSTREAM (larsartmann/BuildFlow): templ-generate ownership walk must skip `_`/`.`-prefixed directories — it regenerated the `cmd/tc/_sources` mirror's `.templ` copies in place (root go.mod owns them; no `_`-dir skip in its file walk), and the daemon committed the 112 generated strays (three add/remove war cycles on 2026-10-10). Local defenses shipped same-day: `.gitignore` ban + guard `--fix` removal + `TestSourcesMirrorExcludesGenerated`. — done 2026-10-10 — BuildFlow `ShouldSkipDir` now prunes `_`-prefixed dirs (matches Go tooling AND templ's own `internal/skipdir`; the per-file `-f` path was the only actor bypassing templ's skip), pinned by `TestShouldSkipDir` + `TestTemplOwnedFiles_SkipsUnderscoreDirs` (both green; full BuildFlow suite green), GOTCHAS #236 documents the incident. Local defenses stay as belt-and-braces. Requires the REINSTALLED binary (`nix build . && nix run .#reinstall` in BuildFlow) — a stale binary keeps regenerating strays; the guard removes them at the next commit.
- TODO_LIST purge (2026-12-21): cqrs-htmx dashboardui: every CopyButton's clipboard script rendered `Nonce: ""` (dead under the module's nonce-locked CSP, 12+ sites) + the CSP sweep only scanned the overview page (vacuous pass) — done 2026-10-12 — nonce threaded through `copyButton`/`copyButtonComponent`/`defItemCopy` + 6 detail builders into all 13 call sites; goldens re-pinned (`nonce="test-nonce"`); `TestCSP_LibraryScriptsCarryNonce` now sweeps the time-travel detail page and FAILS if the copy singleton is absent. Regenerated with nixpkgs templ v0.3.1020 (the repo's canonical generator — go.mod's 1070 require is the runtime lib, NOT the generator; regenerating with 1070 flips whitespace in every golden)
- TODO_LIST purge (2026-12-21): GmbH: navBar passed `""` as ThemeToggle nonce and never set `SimpleNavProps.BaseProps.Nonce` — theme toggle AND library mobile-menu singleton dead under the server's nonce-locked CSP — done 2026-10-12 — `navBar(currentPath, nonce)` threads the nonce into both; probe: 2 live / 2 dead scripts before → 4 / 0 after; goldens re-pinned; "Darkestellung" typo → "Darstellung"
- TODO_LIST purge (2026-12-21): crm-exec-stage: `flashBanner` hand-rolls the success banner behind a STALE comment ("Alert hardcodes role=alert" — the library derives role from Type; sibling crm already uses Alert for both) — done 2026-10-12 — replaced with `tcutils.Ternary` Alert; `TestAlertRoleContract` inverted to pin the new contract (success→role=status, error→role=alert); 83/83 specs green (compile-verified under go 1.27.2 + tidy; tidy reverted — go.mod/go.sum stay as committed)
- TODO_LIST purge (2026-12-21): `display.Button`: add a children/content slot so HTMX spinners can live INSIDE a library Button — done 2026-10-12 — `ButtonProps.Children` replaces the default Icon+Text when set (classes/variants/Wire stay library-owned); byte-compatible rendering (all existing goldens unchanged); unit + golden tests + FEATURES/CHANGELOG; the whitespace-exact sub-template needed the text node joined to the icon block (naive extraction emitted a leading space that failed TestKanbanA11yActionSlot)
- TODO_LIST purge (2026-12-21): `display.Table`: row-level class/hover override for `Body`-slot rows — done 2026-10-12 — `TableRow.Class` merged onto the `<tr>` via a testable `tableRowClasses` helper (consumer classes last, tailwind-merge resolves); zero value byte-identical (existing goldens unchanged); deletes DiscordSync's dummy-Href hover-borrow hack
- TODO_LIST purge (2026-12-21): Nonce-passing discoverability + guard — done 2026-10-12 — `tc doctor` `checkNoncelessScripts` scans consumer `.templ` sources for `Nonce:""` literals and empty/fake positional nonces (ThemeScript/ThemeToggle/ToastContainer/MobileMenu); FAILS when a CSP is declared, informational otherwise; `docs/nonce-consumers.md` documents all 24 consuming components (notes + threading recipe), pinned to the scan list by `TestNonceConsumerDocsSync`; covered by `TestCheckNoncelessScripts`
- TODO_LIST purge (2026-12-21): 408
- TODO_LIST purge (2026-12-21): Cut the next templ-components release, then repin CV — done 2026-10-12 — released **v1.22.0** (not v1.21.1: the warm [Unreleased] held new public APIs — Lightbox/CommandPalette/FilterBar/etc. — so semver demanded a minor; the plan's v1.21.1 predated reading the changelog). Full `nix run .#verify` + `ci-repro --lint --website` VERDICT PASS at the exact commit; root + all sub-module tags SSH-signed and pushed; CV repinned (its 3 pre-existing test failures: 2 FIXED by the bump, 1 pre-existing)
- TODO_LIST purge (2026-12-21): 410
- TODO_LIST purge (2026-12-21): Verify packaging & cheap-win claims: nixpkgs `playwright-driver.browsers` etc. — VERIFIED 2026-10-17 (wave-5 M09 verdict, sibling work): the packaging claims hold where they matter - the flake crossbrowser app builds on nixpkgs playwright-driver.browsers and the spike ran 48 verified captures through it (tooling-evaluation.md section 1 facts table carries the per-claim verdicts with evidence); the cheap-win claims that failed verification are recorded as such in the same table. These are the plan's deliberately-unverified claims (f-1..f-5); the 1% spike depends on the packaging verdict. Plan M01.
- TODO_LIST purge (2026-12-21): Playwright 3-engine spike: Chromium+Firefox+WebKit full-page screenshots over the demo routes — DONE-VERIFIED 2026-10-17 (wave-5 M01 verdict on sibling work): 48 verified captures, 3 real CSP bugs caught that Chromium-only chromedp structurally missed (2 silent feature deaths); stylable-select fallback assert passes in ALL THREE engines; verdict in tooling-evaluation.md section M06: ADOPT as diagnostic lane, findings-class value proven, integration cost low - disposition TRIAL, budget-table row live in tool-trial-protocol.md, final adopt/reject ratification stays at G1 (#411). THE 1% (≈51% of value): proves-or-kills cross-engine coverage for a Chromium-only repo; findings list = adoption-thesis evidence. Plan M06.
- TODO_LIST purge (2026-12-21): Demo coverage map — done (sibling session) — VERIFIED 2026-10-17: `docs/testing/demo-coverage-map.md` maps all 16 `demoPageMeta` routes vs the 136 exported components; 124 demoed + 6 composition-covered (waived with evidence) + 6 true gaps each with keep/waive verdict + remedy (KEEP: datastar LoadingButton/PolledRegion twin-parity, StatusBadgeWith orphan; waive: MetaRefresh/Minimal/Script) + property-level gap table
- TODO_LIST purge (2026-12-21): Demo section for `forms.Select` `Stylable` — done (sibling session) — VERIFIED 2026-10-17: `/stylable-select` route wired in pages.go (`stylable_select_demo.templ`: stylable vs native pairs, optgroups, validation-error state); covered by `visualtest/route_golden_test.go` + auto axe sweep; CSS recompiled
- TODO_LIST purge (2026-12-21): Assert base-select Firefox fallback — done (sibling session) — VERIFIED 2026-10-17 against `tools/crossbrowser-spike/artifacts/m07-fallback/report.json` + screenshots: Chromium computes `appearance: base-select` (62px stylable rows), Firefox falls back to `appearance: auto` native rendering; BOTH engines `layoutOk: true` (no horizontal scroll) + `functionalPick: true`; assert lives in `tools/crossbrowser-spike/stylable-assert.mjs` (diagnostics lane, never gates)
- TODO_LIST purge (2026-12-21): IBM accessibility-checker spike over demo routes + finding-class diff vs the axe baseline ledger — done (sibling M08, verified 2026-10-17) — initial (`m08-achecker/`) + post-fix (`m08-achecker-final/`) reports over all 16 routes exist and cross-check against the §5.3 diff table in `docs/testing/tooling-evaluation.md` (post-fix per-route numbers /kanban 2, /forms 24, /wire 34 and rule totals input_label_visible 48 / label_name_visible 16 / style_color_misuse 16 all match report.json); 4 new-real classes fixed in-demo, 3 component seeds #421–#423 all struck DONE, verdict TRIAL with separate-ledger semantics ⫱G2 (M20) — the axe-baseline diff half resolved as "never shoehorn into axe_baseline.json".
- TODO_LIST purge (2026-12-21): Persist `docs/testing/tooling-evaluation.md` (verified facts + spike results) — DONE-VERIFIED 2026-10-17 (wave-5 M09 verdict): the doc exists (339 lines), carries the verified-facts table + per-spike result sections (M05-M07) + the M12 achecker verdict (cross-verified in wave 3), and survived its first cross-session consumer (the M12 verdict read its tables and they matched the artifacts). Verdicts must survive sessions — re-researching tool states is the recurring waste (f-33/f-34). Plan M09.
- TODO_LIST purge (2026-12-21): `nix run .#crossbrowser` flake app (wrap the M06 spike) + optional NON-blocking CI lane — DONE-VERIFIED 2026-10-17 (wave-5 M20 verdict on sibling work): flake app exists (flake.nix crossbrowser app, the package.json lockstep note inline), CI wiring exists (.github/workflows/crossbrowser.yml, dispatch + artifact upload) - delivered to the gate edge exactly as the TODO text describes; the pin-drift hazard it warned about MATERIALIZED (Dependabot 6477d6d3) and is now guarded (utils.TestCrossbrowserLockstep + the dependabot ignore rule). Lane remains findings-only, never gates. ⫱G1 after the M06 spike; lane stays non-blocking until the verdict; kill-criteria mandatory (see #420). Plan M13.
- TODO_LIST purge (2026-12-21): Tool-trial protocol (spike -> verdict -> ADR -> integrate OR log-rejection) + CI tooling budget table — DONE-VERIFIED 2026-10-17 (wave-5 M09 verdict): docs/testing/tool-trial-protocol.md carries the 5-step protocol AND the budget table (lane -> owner -> kill-criteria); the protocol has already governed real decisions (crossbrowser TRIAL disposition, achecker ledger at G2). Standing rule from the plan's guardrails: no new lane without a named owner and kill-criteria; dead tools (Lost Pixel) get logged, not retried. Plan M24.
- TODO_LIST purge (2026-12-21): `display.CopyButton`/CodeBlock: `role="status"` live region lives INSIDE the `<button>` — DONE 2026-10-15 — the component now renders a visually-hidden SIBLING live region (`<span data-tc-copy-status role="status" class="sr-only">`) outside the trigger; the copy script announces "Copied!" through it (cleared after 2s so repeats re-announce) and the label span carries no live semantics at all (the bare `aria-live="polite"` left after the role removal STILL tripped achecker). 6 goldens updated, BDD test pins sibling placement.
- TODO_LIST purge (2026-12-21): `layout.Split` renders an unlabeled `<aside>` — DONE 2026-10-15 — decision: `<div>` is the DEFAULT (plain layout column, honest zero value); `<aside>` is opt-in via the new `AsideLandmark: true`, and `AsideLabel` implies the landmark (aria-label on a roleless generic is invalid HTML-ARIA). No CSS hooks target `aside`, visuals unchanged; integration test opts into the landmark; CHANGELOG documents the semantic change. Demo Split keeps `<aside>` via `AsideLabel: "Related content"` (fixed in 1c7d20af).
- TODO_LIST purge (2026-12-21): `display.Table` keyboard-scrollable wrapper (`tabindex="0"`) lacks `role="region"` + accessible name — DONE — wrapper is `role="region"` named via `aria-label` from `AriaLabel` (fallback `Caption`); unnamed regions stay valid and rotor-invisible (verified in display/table.templ; CHANGELOG [Unreleased] Fixed entry).
- TODO_LIST purge (2026-12-21): Demo/library has ZERO `@media print` styling — DONE 2026-10-15 (edeb0407 + 6464be64) — `templates/custom.css` gained the minimal print layer (copy buttons/theme toggle/toasts/dismiss hidden, shadows+animations dropped, `.tc-prose` links print target URL, paper forced light), AppShell mobile-nav carries `print:hidden`, docs/theming.md teaches it, browser proof `TestPrintMediaHidesInteractiveChrome` + string guard `TestPrintLayerPresent`.
- TODO_LIST purge (2026-12-21): `utils/tone` Phase 0: canonical `Tone` (neutral/success/warning/danger/info/accent) + `Hue` axes, scanner-safe `Pair` (light+dark literals), ONE tone×surface table, adapters on the existing enums — zero visual change, non-breaking — DONE 2026-10-15 (wave 2; strike backfilled 2026-10-17) — `utils/tone` ships `tone.go`/`hue.go`/`pair.go`/`surfaces.go`/`color_class.go`/`hue_utility.go` with TestToneTableExhaustive + TestHueTableExhaustive + TestPairIncompleteAndJoin green; adapters live in display/tone_adapters.go + feedback/tone_adapters.go; the doc-sync guard (TestThemeBridgePaletteTableSync) pins the generated palette table. Consumed by #426/#427/#432/#433 (all done).
- TODO_LIST purge (2026-12-21): `ChartColor` typed constants + type the 9 raw `Color` string fields — done 2026-10-15 — `tone.ColorClass` (complete-literal contract) types all nine consumer-facing color props (Line/Pie/Segment/Bar×2/Spinner/ProgressBar/CircularProgress×2); the 8 palette constants are exported as `display.ChartColorBlue`…`ChartColorPink`; untyped literals keep compiling (string kind) — non-breaking. GOTCHA recorded: templ renders a typed string in `class={...}` lists as `--templ-css-class-unknown-type` — boundary `string()` conversions are load-bearing (goldens caught it)
- TODO_LIST purge (2026-12-21): Derive the dark-mode scan hue list from the tone/hue tables — done 2026-10-15 — `darkModeSemanticRe` is built from `tone.Hues()` minus gray at init; `TestDarkModeSemanticRegexCoversEveryHue` regression-proves every non-gray hue is flagged in text- and bg-form when `dark:` is missing; widened sweep over the repo found ZERO violations (the guard was blind, the code was clean)
- TODO_LIST purge (2026-12-21): Position enum unification — done 2026-10-15 — one `display.Position` (top/bottom/start/end + legacy physical left/right as REAL values, zero behavior change); `TooltipPosition`/`PopoverPosition`/`HoverCardPosition` are now type ALIASES (+ all legacy constants preserved); tooltip gained logical start/end entries (pixel-identical to left/right in LTR, mirrored in RTL, arrows included); `popoverPositionJS` resolves start/end via the anchor's computed direction before the existing clamp/flip math; Dropdown (an ALIGN axis, not placement) gained `DropdownPositionStart`/`End` with legacy Left/Right kept — `dropdownAlign` maps both spellings; counts 73/72 across 8 doc sites
- TODO_LIST purge (2026-12-21): StepIndicator: typed `StepState` — done 2026-10-15 — `StepState` (complete/current/pending) + `StepStateIsValid` + `stepState(idx, current)` derive; all three class fns and `stepCircle` restructured on the state with EXACT current strings (byte-identical goldens); accent (`bg-blue-600`) intentionally untouched — rides the ADR-0044 T1 v2 swap, now with one place to change
- TODO_LIST purge (2026-12-21): v2 color collapse batch — done 2026-10-17 (as an ADR-ready PLAN, execution still gated on v2/ADR-0039 + #428 owner decision) — `docs/planning/2026-10-17_v2-color-collapse-plan.md`: preconditions P1–P5 (probe GO, tone Phase 0 done, warning-hue G1 pending), Batch 0 tone-table decisions (FeedbackError→Danger + #428 hue), Batch 1 token emission (kills the 669 dark: pairs, probe-proven mechanism), Batch 2 maps→tone-table views (M07 adapters already prove equivalence), Batch 3 alias removal (M16 precedent), Batch 4 the ONE rebaseline + guard semantics swap + counts; risk table (scanner, tailwind-merge, consumer bridges)
- TODO_LIST purge (2026-12-21): Probe `@theme inline` + `.dark {}` token mode-flipping against pinned Tailwind 4.3.3 — done 2026-10-17 — VERDICT GO (for the v2 event): pinned 4.3.3 emits `background-color: var(--tc-solid)` for token utilities incl. the `/10` color-mix path; real-Chromium computed-style probe proves literal-pair vs token IDENTICAL in light AND dark (all three probe pairs) — permanent evidence `visualtest/theme_inline_probe_test.go` + fixtures `visualtest/testdata/theme-inline-probe/`; verdict + caveats (tailwind-merge, theming surface, golden churn) in `docs/planning/2026-10-17_theme-inline-probe.md`
- TODO_LIST purge (2026-12-21): Generate the theming docs from `utils/tone` — done 2026-10-17 — theme-bridge.md "Which colors does the library use?" table is now GENERATED from tone.Hues()/Tones()/For() between markers, guarded by `tone.TestThemeBridgePaletteTableSync` (regen: `go test ./utils/tone/ -update`); tc-token inventory pinned by `tone.TestThemeTokenLayerInventory` (4 semantic ramps × 50–950, set-equality both directions); amber/yellow + categorical-hue notes live OUTSIDE the generated block
- TODO_LIST purge (2026-12-21): 434
- TODO_LIST purge (2026-12-21): 435 — DONE 2026-10-23 — baseline re-recorded with the fork analyzer `v0.9.1-0.20261017225421-93432fd910fb-93432fd` (built at `93432fd9`): 150 groups at the t=1 threshold, two consecutive `check` runs green. Triage measured 73 groups at t=2 and 38 at t=3 (the row's 74/9 no longer reproduced); every group maps onto an existing signature class in the ADR-0009 appendix, so no new extraction decision. ADR-0009, AGENTS.md, and CHANGELOG counts updated. Advisory lane only — never gates.
- TODO_LIST purge (2026-12-21): 437 — DONE 2026-10-23 — the scroll container is now roleless and the native `<table>` owns the accessible name (`AriaLabel`, default "Heatmap"), eliminating the `aria_descendant_valid` violation instead of moving a leaf image role onto another container. 4 HTML goldens + the a11y test updated; CHANGELOG `Fixed` entry; route pixels unchanged. Original: `display.Heatmap`: `role="img"` sits on the `overflow-x-auto` scroll CONTAINER that also wraps the grid + labels (achecker `aria_descendant_valid` — img is a leaf role; 2026-10-17 re-scan found it, 1 element on /display). Same class as #434: move the role + composed label onto the inner grid graphic and let the container stay roleless, or restructure per the SegmentBar precedent. Markup-only change expected; route golden re-run + achecker re-scan to confirm.
- TODO_LIST purge (2026-12-21): Guard the coverage claim against prose drift — DONE 2026-10-23 — `scripts/coverage-baseline.txt` (counts + pct + `go_version` + commit) is the single source; `utils.TestCoverageBaselineMatchesProse` fails when AGENTS.md quotes a figure the baseline lacks or when the percentages stop following from the counts (proven failing by editing the prose). Every run writes `reports/coverage-library.txt` + `reports/coverage-merged.out` (gitignored, uploaded as the `coverage-report` CI artifact). `--record` regenerates; a measurement ≥0.1 pt away prints a re-record hint.
- TODO_LIST purge (2026-12-21): `--profile` + a negative test for the coverage gate — DONE 2026-10-23 — `--profile <merged>` reuses a stored profile (no compile), `--record` persists the baseline and the merged profile. `scripts/test-coverage-library-gate.sh` asserts exit 1 below the floor, exit 0 above, that `_templ.go` cannot lift the hand-written number, that `examples/` and `cmd/tc/` are excluded, and that bad arguments exit 2 (never a silent pass). Wired as pre-commit Guard 9, a `ci-repro.sh` step, and a CI step.
- TODO_LIST purge (2026-12-21): Root-cause the statement-count discrepancy — DONE 2026-10-23 — root cause: **Go patch releases assign different statement counts to identical coverage blocks**. Same utils module/commit, identical 650-block layout: go1.27.0 reports 766 statements, go1.27.3 reports 994. The dev shell and CI (`go-version-file: go.mod`) both run the latest 1.27.x patch; the bare `/etc/profiles` `go` was 1.27.0. The "pre-existing vs fresh" gap was a toolchain mismatch, not a stale profile. The baseline records `go_version` and warns on mismatch.
- TODO_LIST purge (2026-12-21): Pre-commit formatter/lint race — DONE locally 2026-10-23 — cause confirmed in BuildFlow `tools/providers/golangci_detect_repair.go:66`: golangci-lint depends only on `go-fix` + `workspace-build-verify`, both blocklisted in pre-commit, so nix-fmt/templ-fmt run concurrently with lint. Guard 10 runs `scripts/settle-staged-go-format.sh` before BuildFlow: it formats the STAGED BLOB (worktree untouched, unstaged edits cannot leak) via `git update-index --cacheinfo`. Hermetic self-test `scripts/test-settle-staged-go-format.sh` (index replacement, worktree containment, idempotence, non-Go passthrough) runs in the hook, `ci-repro.sh`, and CI. Upstream DAG fix → #442.
- TODO_LIST purge (2026-12-21): Triage `utils/format/format.go:39-48` ↔ `:157-166` — DONE 2026-11-01 — extracted the shared `compactUnits` scaler (sign + unit ramp + boundary bump); `Bytes`/`CompactCount` are now 3-line wrappers, behavior pinned by the existing boundary tests (1048575 → "1.0 MiB"). Plain helper, NOT generic: both callers take `int64`, a type parameter would add nothing (triage 2026-10-24 stands; owner-gate "not twice in one day" long expired)
- TODO_LIST purge (2026-12-21): Disposition the `--suggest-generics` candidates from the t=3 combined scan + review the `--show-suppressed` test-clone set (13 groups at t=5, invisible to the canonical gate) — CLOSED 2026-10-30, PREMISE CORRECTED 2026-10-31: the original closure claimed the `--suggest-generics`/`--show-suppressed` flags DO NOT EXIST at fork HEAD 308d8d75 (verified — `check --help` has no such flags); the row's premise came from a report naming unbuilt tooling. The threshold-delta groups it wanted reviewed were already class-covered (see #450's note: t=2 → 4, t=3 → 7 hash-new groups, all in ADR-0009 classes). A generics-suggestion FEATURE is upstream work (⚫ fork) — tracked via the C27 upstream list, not this repo
- TODO_LIST purge (2026-12-21): Durable analyzer supply: `scripts/pinned-art-dupl.sh` SHIPPED 2026-10-24 (e1's helper-script shape); ratify it as the answer or upgrade to a flake input (`nix run .#dupl`) — RATIFIED 2026-10-30 (ADR-0009 Status): helper-script shape is the answer; CI installs the same pinned rev directly (go install @93432fd910fb) so CI needs no fork checkout; lockstep guarded by scripts/check-dupl-pin.sh
- TODO_LIST purge (2026-12-21): Consider folding datastar's empty→default fallback into a wire-level option to delete the `polledIntervalValue` wrapper entirely — REJECTED 2026-10-30: the wrapper IS the policy boundary. `NormalizedInterval("") == ""` is the wire's correct generic semantic (empty Interval = no polling — load-bearing for htmx triggers); "a polled region always polls" is the PolledRegion COMPONENT's invariant, so the empty→default default belongs with its owner. A wire-level option would either change generic semantics (breaking) or relocate the same 3 lines into the leaf module. Net API surface: smaller with the wrapper
- TODO_LIST purge (2026-12-21): ci-repro advisory lane: log resolved-binary-version vs baseline `recordedAt` beside the verdict. — DONE 2026-10-30 — the lane now prints binary version + pinned rev + baseline recordedAt and WARNs when the resolved binary is not the pinned rev (hash-mismatch risk, ADR-0009). NOTE unchanged: group hashes are threshold-dependent; the canonical gate runs at t=1
- TODO_LIST purge (2026-12-21): sseload `start := time.Now()` pair — TRIAGED 2026-10-24: two DIFFERENT measurements (per-attempt reconnect latency vs post-drop health) sharing the timing idiom; surrounding stream/select boilerplate = accepted capture-tool class. No action.
- TODO_LIST purge (2026-12-21): `ci-repro --html` lane wrapping the W3C vnu gate — DONE 2026-10-30 — `ci-repro.sh --html` wraps html5validator (nix shell auto-wrap, VNU_JAR honored, hard-fails when unavailable); verified over the 336-golden corpus
- TODO_LIST purge (2026-12-21): `ci-repro` gains `nix flake check` + coverage-ratchet steps (loud skip when nix absent) — DONE 2026-10-30 — `--flake` lane added (loud SKIP when nix absent, never silent); the coverage ratchet (`coverage-library.sh --gate 94` + 70% raw floor) was already an UNCONDITIONAL core step, documented in the flag help
- TODO_LIST purge (2026-12-21): HoverCard → `popover="hint"` + `interestfor` behind feature detect; drop `role="tooltip"`; `aria-details`; keep CSS hover fallback — DONE 2026-11-04 — all five claims verified in source during the T4.7b FEATURES audit: trigger carries `aria-details` + `interestfor` (display/hover_card.templ:66-68), panel is `popover="hint"` (:74), `role="tooltip"` appears NOWHERE in the file (comments :19-21 explain why a hover card is not a tooltip), CSS `peer-hover`/`peer-focus-within` fallback retained (:79); the "feature detect" is satisfied declaratively — the popover attribute is inert where unsupported so the two paths never fight (:44-49). FEATURES HoverCard row updated to match reality (was still describing the pre-popover design: "CSS-only, role=dialog").
- TODO_LIST purge (2026-12-21): Dark-mode scan extensions: add `ring-offset-*` and `shadow-*` rules to `TestDarkModeCompliance` (scan for missing `dark:` pairs; `shadow-sm` on the Toggle thumb is the documented exception — allowlist it) — **done 2026-11-04** — color-carrying `ring-offset-*`/`shadow-*` forms joined the neutral+semantic regexes (derived from the tone table for hues, gray/white/black in neutral; `utils/darkmode_scan.go`); size classes (`shadow-lg`, `ring-offset-N`) are not colors and stay out of scope, so the Toggle thumb needed NO allowlist entry (`shadow-sm` never matches a color rule; its `bg-white` half keeps the existing exception). Pre-flight scan found ZERO library gaps — every existing color-carrying use already ships its dark twin (`dark:shadow-black/20`, `dark:focus:ring-offset-gray-900`). Proof: `TestDarkModeRingShadowColorRules` (flagged/never-flagged tables + real thumb line via the exception path).
- TODO_LIST purge (2026-12-21): Test/consistency bundle: `AssertContainsClass` helper, `FuzzCombobox`, tooltip custom-trigger-element test, Accordion long-content (>1000px) test, CountBadge `Max=0` edge case, RelativeTime `Intl.RelativeTimeFormat` locale assertion, combinatorial flag tests for 2+bool components, `feedback.Alert` script → `utils.ScriptComponent` — **done 2026-11-04, all 8 items (commit 082dd3d4 — daemon-attributed message, content verified):** `utils/test_helpers.go` AssertContainsClass + 5 subtests incl. errorRecorder negative proofs; `forms/fuzz_test.go` FuzzCombobox (4 markup seeds); `display/tooltip_test.go` TestTooltipCustomTriggerElements (button/link/input via templ.WithChildren); `display/golden_sweep_test.go` accordion_long_content case + testdata golden; `display/coverage_extra_test.go` CountBadge Max=0→"99+"; `display/relative_time_boundary_test.go` TestRelativeTimeJSLocaleContract; `display/flag_combinations_test.go` (Button Disabled×External×href exhaustive, Table flag singletons/all-off/all-on) + `feedback/flag_combinations_test.go` (Alert Dismissible×4 types, Toast Duration×Title); `feedback/alert.templ`+toast.templ migrated to utils.ScriptComponent. BONUS real bug fixed: utils.ScriptComponent now falls back to `templ.GetNonce(ctx)` (utils/script.go:51) — without it templ-middleware consumers would have shipped dead dismiss buttons. Lint tails from the daemon's hook bypass fixed in 6dcb93a9/279e5081.
- TODO_LIST purge (2026-12-21): README icons section gains `IconRTL`/`AnimatedIcon` — done 2026-11-04 (e24a43b7); README modern-web-standards section (dialog, stylable select, field-sizing, popover) done; "Last verified" date on README "By the Numbers" done; `docs/status/README.md` historical index (or accept the archived/ layout as the index) ⫱ OPEN; DOMAIN_LANGUAGE rows for wire/nonce vocabulary done (wire rows pre-existed; nonce omit-empty row added); AGENTS templ `//`-comment whitespace gotcha done; AGENTS json/v2 guard mentions (jsontext variant + test guard + CI lane) done; sweep `docs/research/datastar-integration-analysis.md` starfederation references → go-datastar done; verify FULLY_FUNCTIONAL claims in FEATURES against test evidence (recurring audit) 2026-11-04 cycle done (02e33a5b, 4 prose rows corrected + #468 struck) — recurs with each docs-health audit
- TODO_LIST purge (2026-12-21): Demo/docs-site tails: — `GridColsAutoFit` + `Card.Header` in the demo binary done 2026-11-04 — display_demo.templ gains a "Card Header Slot" section (named slot component + default-header comparison + snippet) and a Grid auto-fit block (`GridColsAutoFit` + `MinColWidth: "190px"`); canonical per-module generate sequence, demo CSS recompiled, demo smoke green, display route goldens re-recorded; `forms_demo.templ` rename decision → **DECIDED NO 2026-11-04** — `<pkg>_demo.templ` matches every sibling demo file and the astro-conversion premise is obsolete (the site is a separate Go SSG, not a converted demo); demo structured-data (ld+json) decision → **DECIDED NO 2026-11-04** — the demo is a component gallery, not a product/SEO surface; structured data belongs on the website's landing/sales pages if ever needed; docs code-block filename/title chrome + language labels (website/internal/md/md.go:111) done 2026-11-04 — chrome bar above every docs fence (title via goldmark brace attribute `{title="main.go"}`, language label, copy button moved into the chrome; site.css rebuilt around it), first fence titled in installation.md; md_test.go ships the md package's FIRST tests (lang label / escaped brace title / no-lang fence), pages golden updated, website module lint + tests green, Alert/LiveRegion script-writer consistency follow-up from the nonce sweep done 2026-11-04 (082dd3d4 — Alert+Toast on utils.ScriptComponent with nonce fallback)
- TODO_LIST purge (2026-12-21): re-process the 9 un-archived planning files — done 2026-11-04 — all 9 inventoried + verdicted (169 rows), `check-rows --strict` + `bare-rows` green, re-archived; ADR-0033 citations repointed (close-out report §Follow-through), ③ prose-item ledger for the 213 archived files done 2026-11-04 — `annotate.go prose-items` scanner shipped; 5,419 bare prose lines across 210/264 archived files classified R/S/R2 in the close-out report §Prose-item ledger (straggler spot-checks verified shipped/routed) ④ gate improvements: flag wholly-unstruck tables pre-archive + zero-bare-rows moved-file gate done 2026-11-04 — `check-rows --strict` UNTOUCHED flag + `bare-rows` subcommand shipped in docs-health annotate.go (self-test + fixtures green), ⑤ residue of the 5 kept-open status files (prerender micro-asks, sidebar /navigation route ask, debounce invariant) ⫱
- TODO_LIST purge (2026-12-21): Datastar pin bump → runtime 1.0.4 — **done 2026-11-17** — executed as PR #98 (squash-merged `15d836b8`, CI green): `go-datastar/static` v0.8.0 / runtime 1.0.4, pinnedBundleSHA256 + CSP tokens re-pinned, runtime-facts re-audited; per owner correction the version constants now live UPSTREAM in `static` (tagged `static/v0.8.0`) and the datastar module consumes them; issue #96 auto-closed. Original prep notes: diff bytes per docs/external-dependency-bumps.md, re-audit every runtime-facts fact, update pinnedBundleSHA256 + tokens (`@query`, `data-star-nonce` arrive; array-truncation + #1145 fixes), `DatastarVersion1_0_4` + `1_0_3` alias, full test+e2e re-run. RELEASE NOTES VERIFIED 2026-11-07 (v1.0.4 = 2026-09-21: @query action, aliased nonce attrs, Rocket freed to datastar-rocket.js, two #1205 cancellation-race fixes, #1145 object-signal deletion) — the bump is fully PREPARED but not executed
- TODO_LIST purge (2026-12-21): _Next free ID: 515._ — (superseded 2026-11-20 — the file footer owns the next-free-ID; section footers are historical)
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — shipped: `utils.SingletonScriptComponent` (writer: page guard + nonce rules + shared MutationObserver rebinder registry), Carousel/RelativeTime/Tooltip migrated onto it (their `htmx:afterSettle` listeners DROPPED — the observer covers htmx swaps AND Datastar patches), contract ratchet `internal/contract.TestSingletonScriptsArriveThroughTheWriter` + `TestHtmxSubscriptionRatchet` (baseline: kanban.go, shared.go table-row-href), and the §7.1 acceptance proof `visualtest.TestLibraryCarouselArrivesThroughDatastarPatch` (a real Carousel patched in over SSE gets its track bound and dots synced). §7.1 transport-agnostic arrival for the three `htmx:afterSettle`-only hooks — carousel track binding (`display/carousel_go.go:64`), relative time (`display/shared.go:267`), tooltip aria sync (`display/shared.go:437`) — plus a guard test that no script under `display/`, `forms/`, `navigation/` subscribes to an `htmx:` event. A script-bearing component that first arrives in a Datastar patch is inert today: Datastar fragments carry no executable scripts and fire no htmx events (review §6.3, e2e-proven). Corrected 2026-12-18: the pinned runtime DOES re-create a patch's scripts (`visualtest.TestDatastarFragmentScripts`, facts sheet "Scripts inside patches execute"); the arrival is unreliable because a fragment script without the nonce never runs under the demo's nonce-only CSP, a page-guarded body skips itself on later instances, the morph modes run it twice, and no htmx event fires. CommandPalette joined the migrated set (arrival and hotkey browser-proven, `visualtest/command_palette_arrival_e2e_test.go`)
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — shipped: the writer IS `utils.SingletonScriptComponent` (CHANGELOG [Unreleased]); guard tests above pin the migrated set and the htmx-subscription baseline; remaining 26 scripts migrate opportunistically — the ratchet only moves one way. §7.4 one singleton-script writer + guard test — 29 `window.tc*Attached` flags exist in three spellings around 86 listeners with 0 `removeEventListener`; `utils.ScriptComponent` knows nothing about the guard. The writer is where a transport-agnostic re-activation (row 523) and the CSP nonce contract compose once instead of 29 times
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 (ratchet form) — `visualtest.TestLiteralSleepRatchet` caps literal-duration `chromedp.Sleep` sites at the 19 that exist; a new one fails until it is a named constant and the baseline is lowered. Original row: §7.6 extend the e2e sleep guard to literal durations outside the named settle constants — e2e holds 34 literal-duration sleeps beside 198 polls; the guard today bans only raw `chromedp.Poll` (`visualtest/poll_guard_test.go`)
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — the evidence lives in the repository: 14 probe pages, `run.sh`, `RESULTS.txt`, `SHA256SUMS`, both bundle snapshots, `README.md`, gitignored regenerable outputs (`docs/research/evidence/datastar-behaviour-probe/`); the review, the facts sheet and the research README point at the repo copy. Original row:
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — `visualtest/datastar_behaviour_e2e_test.go` pins four scenarios in the browser on the pinned runtime (default and nonce-CSP mode with zero violations, a real native scroll driving the carousel signal, fail-stop at init, fail-stop containment inside a patch). Original row:
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — `visualtest/htmx_nonce_e2e_test.go` pins both halves in the browser (a server-stamped nonce survives the swap, an unstamped script is blocked, `htmx.config.inlineScriptNonce` hands the nonce to every script) and `docs/javascript-guide.md` carries the consumer paragraph. Original row:
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — `visualtest/datastar_helpers_e2e_test.go`: the REAL `tcSearch` matcher runs inside `data-show` and `data-text` expressions (five queries, including the quoted-exact and every-term rules with their scores) and an interval action measurably stops after a patch removes its element (teardown proven, was a bundle read). Dot sync on a REAL scroll is `arrival_e2e_test.go` + the behaviour suite; the relative-time formatter is proven by the writer's arrival replay (`arrival_more_e2e_test.go`), which supersedes a `data-init` expression. Side fact recorded: `data-model` does not exist in the pinned runtime (v1 renamed it `data-bind`). Original row:
- TODO_LIST purge (2026-12-21): DONE 2026-12-17 — second probe pack recorded (`ds-intl`, `ds-clip`, `ds-modal`, `ds-validity`, `ds-debounce` in `RESULTS.txt`); review §6.2 verdict rows updated: overlay `showModal()`, validity bridge (clear-first), copy, debounce, Intl and carousel real scroll are browser-proven, the clickable row stays a script. Original row:
- TODO_LIST purge (2026-12-21): _Next free ID: 538._ — (superseded 2026-12-19 — the cadence archive batch below took 538 to 558)
- TODO_LIST purge (2026-12-21): _Next free ID: 559._ — (superseded 2026-12-21 — the routing pass took 559 to 665)

## [1.30.0] — 2026-12-19

### Added

- **Singleton scripts re-activate on arrived content, on both transports.**
  `utils.SingletonScriptComponent` is the writer for component singleton
  scripts: it owns the page guard, the CSP nonce rules, and a shared
  MutationObserver that replays registered rebinders over every element
  subtree added to the page. A script-bearing component that first arrived
  inside a patch could render and stay unbound: an instance's own script is
  not a dependable binder (under the demo's nonce-only CSP a Datastar
  fragment script without the nonce never runs, a page-guarded body skips
  itself on every instance after the first, and the Datastar morph modes run
  a fragment script twice) and a Datastar patch fires no htmx event. The
  singleton's script must have run once before: an instance rendered with
  the page, or an arriving instance whose own script the CSP lets run. An
  instance that arrives before that, with a script the CSP blocks, is not
  bound.
  Carousel, RelativeTime (AutoRefresh), Tooltip (the aria-describedby
  propagation) and CommandPalette are migrated and drop their
  htmx:afterSettle-only listeners; a contract ratchet pins the migrated set
  and holds the remaining htmx subscriptions to a per-event baseline in the
  two listed files. A rebinder is handed the root of the arrived subtree and
  confines its work to it, so one large patch costs one pass per subtree,
  not a document scan per arrived element. New script-emitting components
  must use the writer (docs/javascript-guide).
- **Standalone error documents carry their own stylesheet.** `ErrorHandler`
  with `HTMLShell: true` and `WriteNotFound404Document` wrote a complete HTML
  document with no CSS in it, so the page a server actually emitted for an
  unhandled route or a failed dependency was unstyled (issue #106). The
  `errorpage` module now embeds a compiled stylesheet and writes it into the
  document head: default palette, light or dark by the OS color scheme,
  about 41 KB before compression. Nothing to configure. The nonce follows the
  omit-empty rule and the ADR-0047 context precedence, and the module's own
  scripts (`goBackScript`, `copyCodeScript`) resolve it the same way now, so
  a handler that relies on a context nonce gets a styled page with working
  scripts. Fragments rendered in a consumer shell are unchanged (ADR-0052).
- **`utils.InlineNonce`.** The one nonce resolver for a script or style
  element written into a page: explicit value, then request context, then
  none. The inline-script writers use it; document-shell writers should too.
- **`datastar.SelfHost`: the pinned Datastar runtime, rendered inline.**
  `SDKScriptProps{Src: datastar.SelfHost}` writes the pinned bundle (the
  bytes of `go-datastar/static`, the build the default CDN URL names) as a
  `<script type="module">` instead of loading a URL, so a page needs no CDN
  host in `script-src` and no request leaves it; the counterpart of
  `layout.HTMXSelfHost`. The nonce follows the omit-empty rule and the
  ADR-0047 context precedence. `Version` must be empty or the pinned
  version: any other value is a render error rather than a silently
  different runtime. The CDN default and a `Src` URL are unchanged.
- **`utils.ModuleScriptComponent`.** The canonical inline-script writer for
  ES modules: the same tag, nonce rule and refusals as `ScriptComponent`,
  as `<script type="module">`.
- **Both inline-script writers refuse two more bodies the verbatim wrap
  cannot hold.** A `</script` close tag in any letter case (the match was
  lowercase-only before, so an upper-case tag inside a bundled script broke
  out of the element), and an HTML comment opener followed by a `<script`
  tag: that pair puts the HTML tokenizer in a state where the element's own
  close tag no longer closes it, and the rest of the page lands inside the
  script. The second refusal is `utils.ErrScriptCommentOpener`; write the
  opener as `<!--` or drop it. Every verdict was replayed through headless
  Chromium; a body that renders today and did not break its element still
  renders.
- **`tc css sync` and `tc css check` carry the classes of a companion module,
  so a shell built with `github.com/larsartmann/go-appkit/appshell` is no
  longer silently unstyled.** That module keeps the classes of its widgets in
  an inventory inside its own module (`appshell-classes.txt`). A project
  that required it got the library's five files from `tc css sync` and a
  green `tc css check` while its Tailwind build never saw the shell's
  classes. When `go.mod` requires the companion, `tc css sync` now writes
  that inventory beside the library files, read from the module as the
  consumer's own `go.mod` resolves it (`go list -m`, so the sync needs `go`
  on PATH) and stamped with a first line that names the module and the
  pinned version, and prints the line the entry still needs,
  `@source "./appshell-classes.txt";`. `tc css check` verifies it in both
  layouts: synced, the copy exists, carries the version `go.mod` pins and is
  scanned by an entry; vendored, an entry scans the companion's vendor
  directory, with a `go mod vendor` hint when the entry names a directory
  that is not there. The check compares stamps, never the file's body, so
  after a companion bump the sync reports `refreshed` even when the bytes
  did not change; a hand-made copy of the module's file is reported
  `stamped`, as only the stamp line is added. `tc init` still scaffolds
  library files only, and a project that requires no companion gets
  byte-identical sync and check output. The check runs no `go` command. The
  lines for both layouts are in `docs/cli.md`; nine `Companion` tests in
  `cmd/tc` pin the behaviour, proven red with the companion table emptied.

### Changed

- **A singleton script body no longer carries a function wrapper of its own.**
  `utils.SingletonScriptComponent` writes every body inside one function
  scope, so nothing a body declares can become a page global; a body is
  plain statements. Carousel, RelativeTime, Tooltip and CommandPalette drop
  their hand-written wrappers. The writer is new in this release, so no
  consumer changes; a script run in node
  (`utils.TestSingletonScriptLeaksNoPageGlobal`) proves that only the
  writer's own names reach the page. The writer also gives a body a removal
  rebinder, `__tcRebindOnRemove(name, fn)`, which the shared observer calls
  with the parent an element was removed inside.
- **`docs/datastar-runtime-facts.md` corrects its fragment-script section.**
  It said a `<script>` inside a Datastar patch is inserted but never
  executes. Measured on the pinned bundle (one fresh tab per cell, pinned by
  `visualtest.TestDatastarFragmentScripts`) and read in its source: the
  runtime re-creates every script that arrives, so it runs whenever the
  page's CSP allows the element that carries it. The section now carries the
  table for a page without a CSP, for the demo's nonce-only CSP and for the
  runtime's own CSP mode, and the same correction is applied wherever the
  old claim was repeated.
- **Clone-gate baseline re-recorded at 144 accepted clone groups (threshold
  1).** The nonce attribute code shared by the errorpage document shell and
  the inline htmx writer is extracted into `utils.NonceAttribute`; two other
  flagged groups are accepted and recorded in ADR-0009. Same pinned analyzer
  binary.

- **A default `display.Grid` in auto-fit mode no longer emits a `style`
  attribute.** The one literal class now carries the 240px default as the
  fallback of its custom property (`minmax(var(--tc-grid-min,240px),1fr)`), so
  a grid without `MinColWidth` renders no `style=` at all and keeps its
  column width under a strict `style-src` policy. A consumer-set
  `MinColWidth` still travels as the `--tc-grid-min` custom property on the
  documented inline-style attribute; where a policy drops that attribute the
  grid now falls back to 240px instead of collapsing to one column. Such a
  consumer can pass the width as a literal class of its own instead
  (`[--tc-grid-min:<width>]` in `Class`). The emitted class changed, so
  rebuild your CSS after bumping.
- **HTML validation gate runs one pinned vnu.jar locally and in CI.** The
  local gate ran nixpkgs' html5validator, which bundles a 2020 build of the
  Nu Html Checker (vnu 20.6.30), while CI downloaded the current one, so the
  two gates judged the same markup by opposite rules: the old build demanded
  `aria-checked` on the `role="switch"` checkbox of `forms.Toggle` and
  rejected `autocorrect` on `<input>`, the current build forbids the first
  and accepts the second. Both gates now run the same build, pinned by
  version in `scripts/vnu-version.txt`: `scripts/check-html-valid.sh`
  downloads the jar once to `~/.cache/tc/`, refuses any jar that reports a
  different version (a `VNU_JAR` override included) and explains the fix
  when upstream moves on. It needs `java` on PATH (`nix shell
  nixpkgs#jdk`). The two ignore classes that papered over the skew are gone,
  and the list is re-triaged against the pinned build: only the `hx-*`,
  `interestfor` and `@scope` body-style rules still match, so the gate reports
  3 documented ignore classes instead of 21. Component markup is unchanged.

- **Inline scripts resolve the nonce from the request context.** The nine
  remaining emitters that read the nonce prop alone (`navigation.MobileMenu`,
  `layout.Script`, `htmx.GlobalErrorHandling`, the eager `htmx.PolledRegion`
  busy script, `forms.Combobox`, `display.Tabs`, the `datastar.LiveRegion`
  busy script, `datastar.SSEErrorHandling`, `echarts.SDKScript`) now resolve
  it like every `utils.ScriptComponent` writer (ADR-0047): an explicit prop
  wins, a nonce in the request context fills an empty one, and with neither
  the attribute is still omitted. A page that keeps its nonce in the context
  (middleware, a document shell such as `errorpage.ErrorHandler`) no longer
  ships a script without one, which a nonce CSP rejects. Renders without a
  context nonce are byte-identical.

- **Clone-gate baseline re-recorded at 144 groups at t=1.** The nonce sweep
  above moved the hash of an already accepted twin pair, the singleton
  scripts of `display.Tabs` and `forms.Combobox` (ADR-0009). The count did
  not move: the pair's stale hash left the baseline as the accepted one
  joined. Same pinned analyzer binary.

### Removed

- **CommandPalette no longer listens for an undocumented `open-restore` event**
  on its dialog. Nothing in the library ever dispatched it and no document
  mentioned it, so the listener was unreachable code. To open a palette from
  your own script, click its `[data-tc-palette-open]` trigger or dispatch
  `tc-palette-open` on the dialog; both run the palette's own opener, which
  resets the query and selects the first item before the dialog shows. A
  bare `showModal()` skips that reset and is not the palette's opener.

### Fixed

- **A palette opened with its Cmd/Ctrl+K hotkey now starts like one opened
  with the trigger, and the hotkey works on a palette that arrived in a
  patch.** The hotkey showed the dialog directly: the first Enter had no
  active item to activate until something was typed, and a reopen kept the
  previous query in the input. The hotkey, the trigger and a consumer's
  `tc-palette-open` event now run the same opener. The hotkey opens a closed
  palette and leaves an open one alone, so pressing it again while typing
  does not cost the query. The palette script is a singleton written through
  `utils.SingletonScriptComponent` (see Added): a palette that first arrives
  inside a Datastar patch or an htmx swap is bound by its rebinder, where its
  own script used to be the only binder and, under a nonce-only CSP, never
  ran. Browser-proven three ways: on a page with a nonce-only CSP and on one
  without, each with a palette present at page load, and on a page with a
  nonce-only CSP whose first palette arrives with the page's nonce on its
  own script. Each arm proves its premise first: whether the fragment's
  script ran and whether the singleton had. Not covered, because it does
  not work: a page whose first palette arrives with a script the CSP blocks.
- **A palette's built-in trigger opens its own palette.** On a page with two
  palettes a trigger opened both dialogs: each palette's script bound every
  trigger on the page to its own opener. The trigger now names its dialog
  (`data-tc-palette-open="<dialog id>"` and `aria-controls`) and calls that
  palette's opener. A consumer's own element carrying `data-tc-palette-open`
  without a value opens every bound palette, as it did on a single-palette
  page. Browser-proven with two palettes.
- **Enter in a palette activates only an option that is on screen.** When a
  patch replaced the options of an open palette, the palette's selection
  stayed on a node that had left the page: Enter was swallowed and nothing
  was activated. The arrival rebinder now re-selects the first visible option
  of an open palette whose selected option was replaced, and Enter and the
  arrow keys check the selection against the current options before they use
  it. Browser-proven with a patch that replaces the list while the palette is
  open.
- **Selecting an option with Enter closes the palette for good.** In a
  palette opened from its trigger button, Enter on an option closed the
  dialog and reopened it at once: closing a dialog returns focus to the
  control that opened it, and the keypress that follows the Enter keydown
  clicked that button. The rest of that one key press is now swallowed on
  the page; focus still returns to the trigger, and the next Enter is the
  button's own. Reproduced on master before this change and browser-proven
  after it.
- **`wire.Handler` presets `Content-Type: text/html; charset=utf-8` on a
  response that carries none.** The wrapped handler answers with an HTML
  fragment. Without a Content-Type Go sniffs the body, and a fragment that
  starts with an element outside the HTML sniff list (`<span>`, `<ul>`,
  `<form>`, `<section>`, `<nav>`, `<dialog>`) leaves as `text/plain`: htmx
  swapped it anyway (it overrides the MIME type), the Datastar runtime
  dropped the patch without an error, because it applies a non-stream
  response only when the Content-Type includes `text/html` (read from the
  pinned bundle and measured in headless Chromium). A handler that sets its
  own Content-Type keeps it. The constant is `wire.FragmentContentType`.
- **`icons.NameIsValid` accepts the alias names.** `icons.HandThumbUp`,
  `icons.ArrowPath` and `icons.Bars3` render like any other icon, but a
  validator built on `NameIsValid` rejected them as unknown: the predicate
  read only the path table, not the alias table that rendering resolves
  first. It now accepts exactly the names `Icon` renders as something other
  than the Question fallback, and a test walks every exported `Name` constant
  to keep it that way. `AllIconNames` is unchanged and still lists one
  canonical name per icon (the icon count is derived from it); its doc now
  says that alias names are valid inputs without being listed.
- **`display.SearchResults` is a named landmark.** Its root element now
  carries `role="region"` next to the `aria-label` it always rendered.
  An `aria-label` on a `<div>` without a role is invalid HTML (the
  attribute is prohibited on generic elements), which is what turned the
  W3C HTML validation gate red on master; screen readers also get a
  "Search results" region they can jump to by landmark. No visual change.
- **The CSP checklist names the right directive for `hx-on:click`.**
  `docs/javascript-guide.md` told htmx users to add `'unsafe-hashes'` or
  `'unsafe-inline'` for `hx-on:click`. htmx compiles that attribute with the
  `Function` constructor (read from the pinned 2.0.11 bundle), so it needs
  `'unsafe-eval'`; the hash source covers native inline handlers such as
  `onclick` only. Following the old line weakened a nonce CSP without making
  `hx-on` work. The Alpine clause is now separate and verified: the standard
  Alpine build compiles expressions with `Function` declarations (also
  `'unsafe-eval'`), and Alpine's official CSP build (`@alpinejs/csp`) is the
  no-eval alternative with a restricted expression language. The guide also
  gained the htmx fragment-script facts: a swapped-in script runs when your
  handler stamps it with the page nonce, and `htmx.config.inlineScriptNonce`
  must stay off (it hands the page nonce to every script in every response).
- **`tc css check` no longer passes a scan of another module's directory.**
  An entry whose only line into the vendor tree named another module
  (`@source "../vendor/github.com/a-h/templ";`, say) was taken as scanning
  the library, because any directory under a vendor tree whose
  `modules.txt` lists the library counted as the library's own; the page
  rendered unstyled behind a green gate. The library's directory is now the
  one `modules.txt` names for it, or one above it, so the check fails and
  names the line to add, and the vendor tree's version is no longer reported
  as matching when nothing of it is scanned.
- **An entry that scans a vendor tree missing from disk is told to run
  `go mod vendor`.** `@source "../vendor";` — the whole tree, or the
  namespace directory above the library — passed the library scan on the
  word of `modules.txt` alone while the module directories were gone, and
  with the vendor directory itself missing the check fell back to the synced
  layout's report and advised a sync. Both scans, the companion's included,
  now fail with `run ` + "`go mod vendor`" + ` before Tailwind`.
- **The zoom reflow and touch-target audits no longer read an unstyled page
  as a violation.** Both probes ran 200 ms after the body was ready, which
  says nothing about the stylesheet: under load Chromium now and then
  aborts the request for the demo stylesheet, and the reflow audit then
  reported 45-415px of horizontal overflow on a different route in each
  run. Both audits now wait for the load event and for a stylesheet with
  readable rules, block the Google Fonts CDN as every pixel path does, and
  load a page whose stylesheet request was aborted once more. A reflow
  finding names the layout state it was measured in.
- **A palette's selection stays honest while patches change it.** Three
  patch shapes left it wrong, each now proven in the browser
  (`visualtest/command_palette_patch_e2e_test.go`): an option that arrived
  inside a group the filter had hidden became the selection, so Enter
  could activate an option that was not on screen (an option is selectable
  only when neither it nor its group is hidden); a patch that replaced the
  input left the new input without `aria-activedescendant` until the next
  arrow key; and a patch that only removed the selected option left the
  input pointing at the option that left, because no element arrived for
  the rebinder (a removal rebinder now moves the selection to the first
  option on screen).
- **The trigger of a palette that left the page opens nothing.** A built-in
  trigger (`data-tc-palette-open="<dialog id>"`) whose dialog a patch had
  removed fell through to the untargeted broadcast and opened every other
  palette on the page.
- **A held Enter no longer reopens the palette it just closed.** Selecting
  an option with Enter closes the palette and returns the focus to its
  trigger, and the rest of that key press is swallowed so it cannot click
  the trigger. The swallow ended on the first key repeat of a held key, and
  the key press after that reopened the palette; it now lasts until the key
  is released. A key up of another key (Shift let go after a Shift+Enter)
  does not end it, and a fresh press of the same key ends it should its
  key up never reach the page.

## [1.29.0] — 2026-12-09

### Added

- **Per-part classes for muted text, and `display.MutedTextClass` exported.**
  `CardProps.SubtitleClass`, `PageHeaderProps.SubtitleClass`,
  `SectionHeadingProps.SubTitleClass` and `EmptyStateProps.DescriptionClass`
  are merged after the default muted-text classes (gray-500 / gray-400), so a
  consumer can pass a darker pair such as `text-gray-700 dark:text-gray-300`
  on light surfaces that are not near-white, where the default fails WCAG AA
  (4.31:1 on the light-gray console page this was reported from; axe flags
  the default on `bg-gray-200` as well and is clean with the override).
  Before, the only escapes were retheming every gray-500 on the page or a
  fragile descendant selector. The zero value renders byte-identically.
  Custom text composes the exported constant:
  `utils.Class(display.MutedTextClass, "mt-1")`.
- **The search pair: `forms.SearchInput`, `forms.SearchBox` and
  `display.SearchResults` (ADR-0051).** `SearchInput` is the bare
  `<input type="search">` that fits inside any existing form (it renders no
  `<form>`); `SearchBox` wraps it in a GET `<search>` form, so the query
  reaches the URL without JavaScript, with a noscript submit button, optional
  `PushURL`, and either server wiring or a static index. `SearchResults`
  owns the search states: the count line in a polite live region, the empty
  state with its clear action, the unavailable state and the truncated note
  ("showing the first N"). Zero debounce means `wire.DefaultDebounceMS` for
  both search inputs; `FilterInput` keeps its documented zero-means-none.
  Recipe: `docs/recipes/search.md`.
- **Highlighting as data: `utils.TextSegment`, `utils.MarkText` and
  `utils.MarkedText`.** A scorer splits a text into marked and unmarked runs
  and `MarkedText` renders every run escaped, one `<mark>` per match; nothing
  passes through `templ.Raw`.
- **One client-side matcher (`window.tcSearch`, `utils.SearchMatcherJS`).**
  A CSP-safe module scores every client-side search with the rule the Go
  engine in go-cqrs-lite `search/v4` uses: every term must match, a field
  equal to the term scores 3x its weight, a word prefix 2x, a substring 1x.
  It filters rendered rows (`SearchInput.Rows`), ranks a static index
  (`SearchInput.Index`, fetched once, stale responses discarded), highlights
  through the CSS Custom Highlight API with a `<mark>` fallback, and is now
  the filter of `display.CommandPalette` and `forms.Combobox`.
  `utils.TestSearchConformanceCorpus` replays the shared corpus against the
  real script in node.
- **`wire.Action.PushURL`.** Renders `hx-push-url="true"` under htmx; the
  Datastar dialect ignores it (pinned by the dialect contract test).

- **`wire.DefaultDebounceMS` and `wire.SearchTrigger`.** The search debounce
  is one named constant (300 ms) and the trigger of a wired search input one
  function: `input changed delay:300ms, search` under htmx, so an explicit
  Enter or a cleared field is never held back by the delay. It emits plain
  event names only — htmx compiles a filter such as `keyup[key=='Enter']`
  with `new Function`, which a CSP without `'unsafe-eval'` blocks.
  `wire.SearchInputAttributes` renders the whole input wiring (form-encoded
  input event, search trigger, stale-request guard) for both dialects.
- **`recipes.Imprint` and `recipes.PrivacyPolicy`: the two legal pages every
  published site owes its visitors.** `Imprint` renders the provider
  identification (responsible party card with address and contact channels as
  a definition grid, optional disclosure facts, and the closing liability
  sections); `PrivacyPolicy` renders the controller card plus the policy's
  sections, with the visitor's rights summarized as badges in the controller
  card's footer. Both share one scaffold: title block with eyebrow and
  last-updated stamp, contents list that appears automatically once the page
  has three or more entries (mobile `<details>` disclosure, desktop sticky
  aside, hidden from print), anchored sections, and English/German default
  label sets (`EnglishLegalLabels()`/`GermanLegalLabels()`). Section anchors
  derive from the consumer's `ID` or a slug of the heading and are made
  unique per page; consumer hrefs pass through templ's URL sanitizer, emails
  and phone numbers become `mailto:`/`tel:` links. The component carries no
  legal text — every disclosure is consumer-supplied. Proven by 31
  subtests across behaviour, a11y attributes, and edge cases, plus seven
  golden baselines and two standalone demo routes (`/recipes/imprint`,
  `/recipes/privacy`).

### Fixed

- **Every `tc-modal` dialog is centred again (`Modal`, `LoadingDialog`,
  `Lightbox`, `CommandPalette`).** The UA stylesheet centres a `<dialog>`
  with `margin: auto`; Tailwind v4's preflight resets that margin to zero and
  the `tc-modal` profile restored neither axis, so on a 1440 px viewport the
  default `Modal` sat 3 px from the left edge, `LoadingDialog` 26 px and the
  command palette 35 px. The profile now declares `margin-inline: auto`, and
  `LoadingDialog` trades its `mx-4` for `mx-auto`; on a 390 px viewport all
  three are centred with their gutters. Drawers are untouched (`tc-drawer`
  sets its own `margin-inline`).
- **`CommandPalette` hides a group that has no matching item.** The filter
  script already set `data-tc-palette-hidden="true"` on such groups, but only
  the items carried the matching `hidden` variant, so empty group headings
  stacked above the "no results" notice.
- **A wired input no longer lets a slow first response overwrite a later one.**
  `forms.FilterInput` (and the new search inputs) render
  `hx-sync="this:replace"` under htmx: a new request from the same input
  aborts the one still in flight, so typing "a", then "ab" can no longer end
  with the results for "a" (ADR-0051). The Datastar dialect is unchanged.
- **DataTable sort links dropped every other query parameter.** Clicking a
  column header on `/users?q=ada` linked to `/users?sort=name&dir=asc`: the
  search was silently cleared. The sort URL now starts from the base URL's
  existing query and only sets the sort and direction on top of it.
- **The command palette never marked its active option as selected.**
  `aria-selected="true"` was missing from the highlighted row, so a screen
  reader did not announce which row Enter would activate. Moving the
  highlight now sets it on the active option and `false` on the others.
- **Website docs-search results linked to `undefined`.** The result links
  were built from a `url` field the hits do not have (a hit is
  `{doc, score, section, terms}`); they now use `hit.doc.url`.
- The horizontal filter bar recipe and the `FilterDropdown.HxTrigger` doc
  name the real debounce (300 ms, `wire.DefaultDebounceMS`) instead of 400
  and 500 ms, and the recipe no longer suggests a `keyup` filter expression.
- The cross-browser spike's playwright pin and its lockstep guard name the
  version the locked nixpkgs driver provides again (1.64.1).

### Changed

- **HTMX 2.0.11 (was 2.0.10), and the embedded copy is now the real
  artifact.** `layout/static/htmx.min.js` holds the unmodified
  `dist/htmx.min.js` of htmx.org 2.0.11 (52 KB; the 2.0.10 file was a
  beautified copy of the minified build, 82 KB, matching no upstream
  release). The embed, the CDN URL `DefaultPageProps()` emits and its SRI
  hash are the same bytes now, so a page runs one htmx build whether it
  self-hosts or loads the CDN script. `layout.HTMXVersion2_0_11` is the new
  default; `layout.HTMXVersion2_0_10` stays exported with its SRI hash.
  Re-verified in the 2.0.11 bytes: the `responseHandling` defaults, the
  `htmx:afterRequest` success flag, queue-last while a request is in flight,
  the `[autofocus]` focus pass and the indicator/request class names are
  unchanged. A new guard (`TestPinnedHTMXBundleContract`) pins the bundle's
  sha256, its version marker and those tokens, so a future bump is a
  reviewed edit.
- **templ v0.3.1118 (was v0.3.1100), pin and generator in lockstep.** All
  nine `go.mod` pins, the flake's generator derivation and the `tc doctor`
  constant moved together. Upstream 0.3.1118 carries the x/net fix for HTML
  sanitization vulnerabilities and parser performance fixes; the generated
  code is byte-identical apart from its `// templ: version:` header. Consumers
  on templ v0.3.1100 keep compiling; the pin only floors what the module
  proxy resolves.
- **Clone-gate baseline re-recorded at 143 accepted clone groups (threshold 1).** The legal pages
  and the search pair surfaced 11 groups; 3 were real duplication and were
  removed (shared results tail, one compact field-label sub-template, single
  nil guard), 8 are one-line template fragments and signature tails accepted
  per ADR-0009 (137 → 143, same pinned fork binary `v0.9.1-…-93432fd`).
- The legal pages' related links carry hit-box padding so they meet the
  24px touch-target minimum.

## [1.28.0] — 2026-11-29

### Added

- **`datastar.SignalChip` and `datastar.SignalChipGroup`: signal-driven filter
  chips.** A toggle button that assigns a value to a Datastar signal on click
  and follows it: the pressed look, `aria-pressed`, and every chip bound to
  the same signal swap with no server round-trip. The server-rendered markup
  is the no-JS state (a selected chip also declares the signal's initial
  value, so the runtime does not undo it on load), and the three attribute
  spellings the pinned runtime parses are baked in: `data-on:click` (the dash
  spelling is an unknown plugin the runtime drops silently), an object-form
  `data-class`, and a string `data-attr:aria-pressed`. An unbindable signal
  name renders a static chip. Both looks keep WCAG AA text contrast (4.5:1)
  in light and dark mode, at rest and on hover: the pressed chip pairs its
  white label with accent 600 (700 on hover) in both themes, and the count
  badge is set apart by font weight instead of opacity. The chip's accent
  classes are accent-axis usage (ADR-0044). Runtime facts decoded from the
  bundle are recorded in `docs/datastar-runtime-facts.md`, pinned structurally
  by `datastar.TestPinnedRuntimeSignalChipContract`, and browser-proven by
  `visualtest.TestDatastarSignalChipBrowser` (state),
  `visualtest.TestDatastarSignalChipContrast` (measured contrast) and
  `visualtest.TestDatastarSignalChipDemo` (the new `/datastar` demo section).
- **Vendor-complete stylesheet delivery (ADR-0050).** `layout/embed.go`
  embeds `layout/styles/*.css`, byte twins of `templates/templ-components.css`,
  `custom.css`, `templ-components-theme.css` and `safelist.css`, so
  `go mod vendor` now ships the library's hand-written CSS next to its
  sources. After `go mod vendor`, two native Tailwind lines reach the whole
  library: `@source "../*/vendor/github.com/larsartmann/templ-components";`
  and an `@import` of its `layout/styles/templ-components.css`. No copy, no
  generator, nothing to drift.
- **`tc css sync` and `tc css check`.** For builds that compile CSS without a
  vendor tree, `tc css sync` writes the library's files at the version
  `go.mod` pins (class corpus, `templ-components.css`, `custom.css`, theme,
  safelist), each stamped with that version. `tc css check` is read-only and
  exits 1 on version skew, a stale vendor tree, or a Tailwind entry that
  reaches neither the library's classes nor its stylesheet. Run both as
  `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css …`
  (the flag makes it work in vendored projects). `tc init` now scaffolds the
  class corpus and the stylesheet too. Both layouts are compile-proven:
  `TestCSSVendoredLayoutCompilesWithTailwind`, `TestCSSSyncCompilesWithTailwind`.

### Fixed

- **The HTML-golden normalizer rewrote `data-class` expressions.** It matched
  `class="..."` anywhere, so it also matched inside longer attribute names
  and sorted the whitespace-separated tokens of a `data-class` object
  expression, which would have committed a mangled, order-insensitive
  baseline. It now matches only at an attribute-name boundary (`utils/golden`);
  every existing golden is unchanged.
- Master CI restore (2026-11-25, resumption): held the crossbrowser
  spike's `playwright-core` at the 1.64.1 nixpkgs anchor after an
  npm-install-signature rewrite re-bumped it to 1.65.1 (master red since
  2026-11-22), and completed the Tailwind 4.3.5 three-lane lockstep
  (Dockerfile pnpm + website.yml npm pins + recompiled
  `examples/demo/static/app.css`, banner-only diff) that the nixpkgs
  refresh had left half-moved.
- **Clone-gate baseline re-recorded at 137 groups at t=1.** One new
  group triaged accepted per ADR-0009 (85 single-line `templ.Component`
  type references across test files — intentional similarity, no
  extraction value); the re-record also shed 9 stale hashes dissolved
  by the 11-17→25 window's refactors (145 → 137, same pinned fork
  binary `v0.9.1-…-93432fd`).
- **Starter scaffolder drift.** `cmd/tc/_sources/starter/` was excluded
  from the mirror guard; its theme copy differed from `templates/`, so
  `tc init` scaffolded a stale theme. The starter is now a guarded twin set
  of `templates/` (`TestStarterFilesMatchTemplates`, both directions in
  `scripts/check-tc-sources-sync.sh`).
- **CSS setup docs taught a path that could not work.** README, the website
  installation and theming guides, and
  `docs/recipes/vendored-tailwind-scanning.md` led with `go mod vendor` plus
  an `@source` on the vendor tree, which could not deliver the hand-written
  CSS because `templates/` was never vendored, and claimed BuildFlow's
  `tailwind-build` writes the library files. They lead with the vendored
  layout now (which the vendor-complete change above makes complete);
  `templates/app.css` documented the `cmd/tc-css` command deleted in July.

## [1.27.2] — 2026-11-20

### Added / hardened

- **JSON-LD `</` break-out closed** (`84a3475f`): `breadcrumbJSONLD` escapes
  `</` to `</` (valid JSON) — json/v2 does NOT HTML-escape by default under
  `GOEXPERIMENT=jsonv2`, so a literal `</` in an item name could close the
  CSP-exempt ld+json block early. Navigation test pins no-`</`-survival with
  malicious names; the canonical `cmd/tc/_sources` copy now mirrors the
  generated package.
- **`utils.ScriptComponent` refuses a literal `</script>` in the script body**
  (render-time error naming the errLabel, pointing at the `</script>` escape
  form) — the caller-error class the v1.27.0 toast bug was one half of now
  fails loudly instead of shipping the element break-out. Contract test and
  fuzz seeds pin the refusal; SKILL.md documents it.
- **Release script gates** (`08fc8e27`+`335a522d`): `scripts/release.sh`
  refuses to run without a `.tq/daemon-pause` lease (the v1.10.0/v1.27.1
  mid-cut daemon-sweep incident shape) and runs a govulncheck pre-probe on
  the pristine tree BEFORE any version file is touched, naming the
  `GOTOOLCHAIN=goX.Y.Z` re-run remedy for stdlib findings.

## [1.27.1] — 2026-11-19

### The v1.27.0 templ-pairing incident — what shipped broken, how it was caught, how it was unwound

**What shipped broken.** The v1.27.0 migration executed the templ
v0.3.1100 pairing as one event — 9 go.mod pins, the doctor
`templGeneratedWith` constant, the flake `templGen` derivation, 147
regenerated `*_templ.go`, goldens re-recorded — and every guard the plan
enumerated was updated. What the release shipped anyway: `ci.yaml` was
still installing the templ **v0.3.1020** generator. The first full-CI
run after the release went red on **four lanes** because CI regenerated
every committed `*_templ.go` with the wrong binary. The consumer pairing
rule was never the failure; the repo's own CI was, and the migration's
enumeration of generator locations was incomplete — three updated, a
fourth (the workflow's install step) existed unguarded.

**How it was detected.** The existing tripwires worked exactly where
they looked — `utils.TestTemplVersionPin` (go.mod ↔ doctor constant) and
`scripts/check-templ-gate.sh` (pin ↔ flake generator) held — but neither
covered the workflow's generator pin. Detection came from the boring,
reliable channel: the first post-release full CI run, red on four lanes
at once. A follow-up fleet sweep confirmed the consumer-side rule held
everywhere (CV and media-atlas correctly pinned at v1.26.0/v0.3.1070;
dnsblockd, InboxClean, browser-history on v1.27.0/v0.3.1100; zero mixed
pairs).

**How it was unwound.** `fa577e41` (2026-11-06) — one commit, five root
causes:

- The `ci.yaml` generator pin bumped to v0.3.1100, **and** the pin guard
  extended to lock the workflow pin, so the fourth location can never
  drift silently again.
- Toggle's forbidden `aria-checked` on `input[type=checkbox]` and
  ToastContainer's stray duplicate `</script>` fixed for upstream vnu
  tightening.
- The navigation pagination mirror drift (daemon-era commits) refreshed
  via the sanctioned sync script.
- The pagination-clamp test flipped to the library-wide
  current-page-as-aria-current-span contract (APG: the current page is
  never a link); the clamped page is now proven non-linkable.
- The `echarts_dark` golden rebaselined after the post-release nixpkgs
  rendering bump — diff reviewed by eye before acceptance.

`d6ba51c0` re-added the replace directives the release strip had
removed — a normal post-release chore, listed only because it sat inside
the same red window.

**The lesson.** A one-event migration is only as complete as its
enumeration of pin locations — and "the generator appears in N places"
is a claim about the tree, not the plan. The guard now enumerates
instead of trusting the plan: the pin guard covers the CI workflow's
generator pin alongside the go.mod/doctor lockstep and the flake
derivation. Drift in any of them is red, not silent.

### Added

- **Wire actions gain the runtime's verified fetch options; Datastar grows
  typed reactive builders.** `wire.Action` adds `Headers` (htmx `hx-headers`
  as key-sorted JSON / Datastar `headers:` merged into the ONE options
  object), `Payload` (htmx `hx-vals` / Datastar `payload:` — the two runtimes
  read the string differently, documented per field), `SignalsFilter`
  (Datastar `filterSignals: {include: /…/}`, patterns regex-escaped; htmx
  ignore row), and `OpenWhenHidden` (Datastar `openWhenHidden: true`,
  opt-in-only so every existing rendering stays byte-identical) — each with
  `With*` value-receiver chainers, dialect-contract rows enforced by the
  reflection test, and both-dialect unit tests. The datastar module adds
  typed builders for the reactive plugins — `Show`, `Text`, `Bind`,
  `Signals` (JSON-value-borne), `Computed`, and a chainable `On` with
  `Prevent`/`Debounce`/`Throttle` — all degrading to nothing on empty inputs,
  `SignalName`-validated for attribute-suffix positions (lowercase grammar,
  `__` banned), fuzzed, and golden-pinned through templ's real attribute
  writer. A live demo section exercises the builders on the Datastar route.
- **Datastar CSP mode: documented, bundle-guarded, browser-proven, and one
  helper away from use.** Decoding the pinned runtime shows `eval` is only the
  DEFAULT: with `<html data-nonce="…">` plus the same nonce on the runtime
  script, every expression executes as a nonce'd inline script, so a
  nonce-based `script-src` needs no `'unsafe-eval'`. The new
  `layout.DatastarNonceAttrs(nonce)` builds that `<html>` attribute map
  (nil when empty, so the runtime-fatal `data-nonce=""` can never render);
  spread it into `PageProps.HTMLDataAttrs` and pass the same nonce to
  `datastar.SDKScriptProps.Nonce`. A full browser battery drives the library's
  real attribute flows — wire @get patches, raw signal assignment +
  `data-show`, wire debounce, indicator lifecycle, on-intersect, on-interval,
  wire form POST, LiveRegion SSE, and SSE error handling — under a strict
  nonce-only CSP with zero `securitypolicyviolation` events, and a two-arm
  probe measures the cost: ~5.0 µs/eval (eval mode) vs ~5.7 µs/eval (CSP
  mode). Mechanics, measured numbers, and the attribute-name-lowercasing
  gotcha live in `docs/datastar-runtime-facts.md` §CSP.
- **Form fields stack into one container for grid/flex parents.** Input,
  Select, Textarea, FileInput, Combobox, and DatePicker render label,
  control, error, and help as unwrapped siblings, so a `grid grid-cols-*`
  parent scatters the parts across cells and the control keeps none of the
  parent's spacing (#53). The new `Stacked` prop — on the six components and
  on `FormFieldWrapper` directly — wraps the field in a single `<div>`, one
  child per component with no consumer-side wrapper, while the default
  sibling shape stays byte-identical (all existing goldens unchanged).
- **CopyButton works inside swapped fragments.** The per-render singleton
  script never executes when the button arrives in htmx-swapped HTML —
  script elements inserted via innerHTML do not run (HTML parsing spec),
  nonce or not — so the click silently did nothing (#63). A new
  `CopyButtonScript(nonce)` mounts the delegation script once from the page
  shell, and `CopyButtonProps.NoScript` skips the per-render emission for
  fragment-mounted buttons (default unchanged, byte-identical goldens). The
  component doc comment states the contract.
- **Sparkline renders responsively and shows the zero reference.** The
  fixed-pixel attrs could not fill a fluid card, and min/max normalization
  made an all-negative series render as the mirror image of its all-positive
  twin with no zero reference (#60). `Responsive` renders a viewBox +
  `w-full h-auto` (Width/Height become the coordinate system,
  `vector-effect` keeps the stroke crisp), `ZeroAware` widens the domain to
  include 0, and `ShowZeroLine` draws the muted rule (implying ZeroAware;
  explicit Min/Max still win). Both modes are pinned by browser tests: the
  responsive svg stretches into a 600px parent while the fixed control stays
  at 120px, and the zero line separates signed series on screen.
- **Vertical BarChart renders signed series with a zero line.** Negative
  values hang below an automatically drawn zero baseline in the danger
  family (`NegativeBarColor`, default rose) instead of collapsing to a
  0px stub, and `ShowBaseline` adds the line to all-positive charts too
  (#59). `MaxBarWidth` caps per-column width on small series and centers
  the capped track instead of leaving it left-glued. The recipe
  (`docs/recipes/bar-chart.md`) documents all three.
- **Semantic color classes are resolution-guarded.** A new utils test walks
  every `.templ` class attribute, extracts literal `<utility>-<hue>-<shade>`
  tokens (the canonical tone hues plus the accent family), and asserts each
  resolves in the compiled demo CSS — Tailwind v4 emits a color utility only
  when its theme color resolves, so a stale compile or an undefined `@theme`
  family used to ship classes that styled nothing (the invisible accent
  focus ring class). Mutation-tested: a planted unemitted token fails with
  file attribution. Scan contract matches the tc-* token guard; dynamically
  composed strings stay out of scope (`scripts/ci-repro.sh --css` remains
  the authoritative full check).
- **Accessible clickable-rows recipe** (`docs/recipes/accessible-clickable-rows.md`).
  `TableRow.Href` is a pointer/keyboard convenience, not the accessible link
  — a `<tr>` cannot carry `role="link"`, so a screen reader never hears one.
  The recipe pairs every clickable row with a real `<a>` in a cell, shows the
  stretched-link variation with its tradeoffs (one per row, text selection,
  hover), and names the anti-patterns (#76 follow-up, TODO #501).
- **`tc doctor` reads the go.mod forms consumers actually write.** The templ
  pin check was a single-line-require matcher, so every block-form consumer
  (the gofmt default) read as "templ missing", and the Tailwind entry probe
  knew four filenames, so a working `assets/css/input.css` read as "no
  entry". Both false FAILs broke the documented exit-code contract (#35).
  The pin check is now a hand-parser (no `golang.org/x/mod`; block and
  single-line requires, `// indirect` suffixes, trailing comments, and
  replace/exclude noise all handled), and the entry check discovers by
  content — any `*.css` carrying `@source` within five directory levels,
  with the fast-path filename candidates kept and `tc doctor --css <path>`
  as the override. A `@source` entry that does not scan `**/*.templ` still
  fails with the per-file hint: that trap is what the check exists for.
- **The consumer skill stamps its released API.** `skill/SKILL.md` now opens
  with the last released version (`Released API: v1.27.0`) plus a
  package-qualification note (`FilterBar` is `forms.FilterBar`, not
  `display`), so a consumer pinned to an older tag can tell a missing
  release from a phantom component (#50). `utils.TestVersionMatchesSkillStamp`
  guards the stamp against drift and the release script bumps it alongside
  the other version files.
- **`display.ScrollbackLine` gains `ID` and `Class`.** A per-line hook makes
  fragment deep links into a transcript possible ("#turn-42" scrolls to the
  matched line) and lets a consumer highlight a match without re-rolling the
  render loop, which is what a consumer had to do before. Default rendering is
  unchanged: no id, and the same classes in the same order.
- **`display.ListNote` accepts a caller-written `Message`.** Every variant
  synthesizes its sentence from count semantics, which has no honest shape for
  a rolling window ("Showing the latest 5 of 12 status changes." — the
  truncated variant's "Narrow your search" is false advice on a searchless
  list). A custom message keeps the shared shell (classes, `role="status"`,
  id, attrs) and replaces only the sentence; empty keeps the variant behavior.
- **`feedback.LoadingProgress` — the loading bar, extracted so it cannot
  drift.** `LoadingOverlay` and `display.LoadingDialog` carried byte-identical
  progress-bar blocks (bar, percentage caption, indeterminate "Please wait…"
  hint, [0, 100] clamp, motion-reduce contract), which the clone gate flagged
  as a new group after the accent sweep. Both now render one shared component,
  so a change to the clamp range, the caption, or the reduced-motion handling
  lands once. Rendered markup is unchanged — every existing golden still
  passes — and the component is public because a determinate progress bar is
  useful outside a loading shell.

### Changed

- **Datastar runtime pin bumped v0.6.1 → v0.8.0 (Datastar 1.0.3 → 1.0.4),
  re-audited per the bump protocol, with the version constants moved
  upstream.** The 1.0.4 bundle is the first byte-changed runtime since v0.5.0
  (33538 → 33553 bytes): the error formatter was rewritten (multi-line
  `More info:`/`Context:` template), the empty-`data-nonce` init throw became
  the typed `NonceRequired` error, expression compilation gained an explicit
  `Blocked by CSP.` throw, and the `data-nonce` attribute name is now
  assembled at runtime — the CSP mechanism itself is unchanged (browser-proven
  facts carry over; every pinned token re-verified, the bundle guard's CSP
  token set updated to the byte-provable literals). Per the owner's call the
  named version constants now live where they belong:
  `go-datastar/static` v0.8.0 exports `Version1_0_4`/`Version1_0_3`/
  `Version1_0_2` + `VersionIsValid`, and this package's `DatastarVersion`
  constants derive from them (single source of truth — `DatastarVersion1_0_4`
  is the new pin, the older names are frozen deprecated aliases that keep
  compiling). Indirect pins in root + visualtest follow; standalone builds of
  all 9 modules verified. Closes the upstream-watch issue.
- **BREAKING (ships in v2.0.0 — ADR-0044 Phase 2 / ADR-0049): `feedback`
  brand-axis components emit `accent-*` token classes instead of `blue-*`.**
  CircularProgress, ProgressBar, StepIndicator, LoadingOverlay, and
  InlineLoading now render the accent family at the same shades — pixels are
  identical until you override. Alert/Toast keep their semantic palette
  classes (info stays blue, per ADR-0044 decision 3). Re-brand via one
  `@theme` block (`--color-accent-600: …`), defined as literal defaults in
  `templates/custom.css`; the accent family joined the dark-mode scanner
  and the class-inventory corpus. No v1.x release may be cut from a tree
  carrying this swap (ADR-0039 v2 gating). See
  `docs/adr/0049-design-token-axes.md`.
- **`feedback` styles now derive from the canonical tone table.** The
  four-entry `feedbackStyleMap` collapsed into `utils/tone.For(t.Tone())`
  (ADR-0049 §6, TODO #425/#431); output proven byte-identical by the
  rewritten `TestToneAdapterEquivalence` anchor.
- **`utils/tone` gains the surface/ink role model.** `SurfaceToken`
  (canvas/panel/raised) and `InkToken` (primary/secondary/muted) pin the
  ADR-0049 namespace contract ahead of the shell conversion; the Accent
  tone row now carries `accent-*` literals (inert until components emit
  them).
- **The demo overrides the accent family to its indigo brand.** With
  components now emitting `accent-*`, the demo's brand override moves from
  `blue-*` to a byte-identical `accent-*` row in `examples/demo/demo.css` —
  the route goldens stay pixel-stable and the `@theme` override contract
  the emission exists for is showcased end-to-end.
- **Clone-gate baseline reconciled at 145 groups at t=1** (ADR-0009): the
  accent pilot's re-record had accepted the dialog/loading twin pair as two
  finer groups, but the same PR's `LoadingProgress` extraction then deleted
  the duplicated block outright, and master's parallel issue-sweep re-record
  (#79) had meanwhile re-taken the set at 145 — the merged tip validates
  with 0 new clones against the same pinned binary. Also in this window:
  the display package joins the accent emission (Button primary/
  link, Badge primary, Tabs active, Avatar, Kanban hover/rings, BarChart
  default bars, LoadingDialog chrome, Lightbox, CommandPalette active,
  Carousel dots/rings, Table sort links, Card/Shared focus rings — 24
  brand-axis sites), with semantic info/tones staying palette per
  ADR-0044 decision 3.

### Fixed

- **Red master restored: the Tailwind 4.3.4 lockstep move was completed and
  the crossbrowser playwright pin re-anchored.** A daemon nixpkgs refresh
  (`flake.lock`, 2026-11-12) silently moved the dev shell's tailwindcss
  4.3.3 → 4.3.4 without the F-20 three-lane pin move, so CI's CSS
  Freshness lane flagged the committed demo CSS as stale; the same window
  half-bumped `tools/crossbrowser-spike`'s playwright-core to 1.65.0
  against the locked nixpkgs playwright-driver 1.64.1, failing
  `TestCrossbrowserLockstep` — between them they reddened Build & Test,
  CSS Freshness, and (via inherited merge refs) every open PR. The demo
  Dockerfile pnpm pins and the website workflow npm pins now carry 4.3.4,
  the demo CSS is recompiled (banner + one `@supports` `margin-trim` guard
  change; the full visual suite re-run green proves it pixel-inert), and
  the playwright-core pin is back at 1.64.1 to match the locked nixpkgs.
- **Datastar CSP docs told consumers to ship `'unsafe-eval'` when the pinned
  runtime ships a CSP mode.** `docs/datastar-runtime-facts.md` §CSP claimed
  `data-*` expressions require `'unsafe-eval'`; decoding the pinned v0.6.1
  bundle (Datastar 1.0.3) shows eval via `Function()` is only the DEFAULT —
  with `<html data-nonce="…">` the runtime executes expressions as nonce'd
  inline scripts, so `script-src 'nonce-…'` suffices without eval (an empty
  attribute throws loudly at init; Trusted Types enforcement gets a
  self-registered identity policy). The section now documents the mechanics,
  caveats, and the script-nonce ⇄ `data-nonce` pairing; a new "verified
  present, unmodeled" section catalogs the rest of the real runtime surface
  (`on-signal-patch`, `viewTransitionSelector`, `filterSignals`,
  `openWhenHidden`, `onlyIfMissing`, `setAll`/`toggleAll`/`peek`;
  `@query`/clipboard/Rocket explicitly absent); the `~12–15 KiB` bundle-size
  claims became the measured 33,538 raw bytes; and
  `TestPinnedRuntimeBundleContract` pins the new tokens so a future pin bump
  can never silently regress CSP mode or the unmodeled surface.
- **StatCard's htmx tile and clickable rows focus in the accent family.**
  The interactive-tile focus ring and the clickable-row outline were written
  against the pre-emission palette, so a keyboard user tabbing to an `HxGet`
  tile saw a blue ring while the identical linked tile focused accent, and a
  clickable row outlined blue between accent sort links. Both affordances
  were added by the same-window defects sweep, which copied the then-blue
  linked ring; the emission merge landed their neighbors but not them.
  Shade-preserving swaps, pinned by the row-href assertions and the
  `stat_card_htmx` golden.
- **Vertical `display.BarChart` no longer collapses to 0px bars.** The
  documented usage — `Orient: BarVertical` with `Height` set, nothing else —
  resolved every percentage bar height against an indefinite chain (the
  container's `items-end` kept the columns content-sized), so every bar
  measured 0px in a real browser while goldens, being string-level, passed.
  The container now stretches, columns take the full height, and an omitted
  `Height` defaults to `12rem` instead of an indefinite one (#48). A
  real-browser contract test measures the bars so the collapse cannot come
  back silently.
- **`display.Grid` auto-fit mode actually generates its CSS.** `MinColWidth`
  was concatenated into an arbitrary utility at render time
  (`[grid-template-columns:repeat(auto-fit,minmax(190px,1fr))]`), which
  Tailwind's source scanner cannot see — no rule was emitted, so every
  auto-fit grid silently collapsed to a single column in consumers. The class
  is now a complete literal reading `var(--tc-grid-min)`, and the width rides
  that custom property (documented inline-style exemption, like the chart and
  heatmap values).
- **`display.StatusDot` resizes as one dot.** The inner core and pulse ring
  hardcoded the 10px diameter while `BaseProps.Class` only stretched the
  wrapper, so a consumer sizing the dot got a small dot rattling around in an
  oversized box. The wrapper owns the size and the layers fill it (`h-full
  w-full`), so one class resizes everything.
- **Clone-gate baseline re-recorded at 145 groups at t=1.** The `Nav`
  menu-id helper's signature shares a one-line token shape with
  `DefaultNavProps` — a type-aware false positive, not duplicated logic — so
  it joins the accepted set, and the same re-record pruned four stale entries
  left by earlier tree movement. Documented in
  `docs/adr/0009-accepted-clones.md`.
- **Toggle switches validate as HTML again: the forbidden `aria-checked` is
  gone, together with its sync script.** The switch rendered `aria-checked` on
  `input type="checkbox"`, which ARIA in HTML forbids — a W3C
  golden-corpus-gate red on every push. State now rides the native `checked`
  property alone (HTML-AAM derives the switch state from it), so the singleton
  change/pageshow listener that re-synced the attribute — including the
  bfcache repair path — is deleted, and the browser e2e contract proves
  role + checked with zero JavaScript. Screen readers announce the switch
  exactly as before.
- **`ToastContainer` no longer renders a stray duplicate `</script>`.** The
  bootstrap script literal ended with its own closing tag inside the string
  that the script component then wraps, so every page using the container
  emitted an invalid stray end tag (the second W3C golden-corpus red). One
  script, one close.
- **The pagination clamp test now asserts the real (and correct) contract.**
  `CurrentPage beyond TotalPages clamps to last page` demanded a link to the
  clamped page while the component — like every nav in this library — renders
  the current page as an `aria-current` span (APG: the current page is never a
  link). The test now proves the clamped page renders as the current span and
  is not linkable; the pre-existing master red that blocked every PR's
  Build & Test lane is gone.
- **CI's templ generator pin caught up to the v0.3.1100 migration.** The
  2026-11-04 migration moved every go.mod pin and the flake generator but
  missed `ci.yaml`, so CI regenerated all committed `*_templ.go` with the old
  v0.3.1020 binary and failed on drift since. The workflow pin now matches,
  and `TestTemplVersionPin` gained a `ci workflow generator pin` case so this
  third location can never drift again. The stale
  `cmd/tc/_sources/navigation/pagination.templ` mirror (daemon-era source
  commit without the guard sync) is refreshed, un-redding the tc-sources
  guard self-test.
- **`Nav` no longer renders the same id twice, and its mobile-menu id is
  deterministic.** With `BaseProps.ID` set, the menu div reused the nav's own
  id — invalid HTML that left `getElementById()`/`aria-controls` resolving the
  wrong element. The menu id is now derived (`<id>-mobile-menu`). Without a
  caller id it comes from the nav's content instead of `crypto/rand`, so a
  page rendered twice is byte-identical and ETag revalidation can answer 304;
  a random id made every response unique, silently forcing a full re-download
  on every navigation and htmx poll.
- **Clickable table rows validate as HTML again.** `TableRow.Href` rendered
  `role="link"` on a `<tr>`, which ARIA in HTML forbids inside a real table —
  the Nu HTML checker rejected every page using it, and the htmx settle
  handler re-added the attribute. The role is gone; the row keeps
  `tabindex="0"` and Enter/Space activation, and it now carries a
  focus-visible outline, because browsers draw no default focus ring on a
  `<tr>` and a keyboard user could not see which row Enter would open.
- **`StatCard` tiles driven by `HxGet` are keyboard-operable.** The htmx
  branch rendered a plain `<div>` with `hx-get`, so a keyboard user could not
  activate the tile at all and assistive tech announced a static group. The
  tile now renders `role="button"`, `tabindex="0"`, the same focus ring and
  hover affordance as the linked variant, and a CSP-safe singleton script
  translates Enter/Space into the click htmx listens for (nested links and
  buttons keep their own activation).
- **`Badge` text no longer starts with a literal space.** The dot and the
  label sat on separate source lines, so templ emitted a space into the text
  content: copied badge text began with a space, and the gap came from a
  character rather than the dot's `me-1.5` utility. Both badge variants now
  render the dot and the label adjacent.

## [1.27.0] — 2026-11-04

### Changed

- **Docs-site code blocks gain a chrome bar.** Every fenced block on
  templcomponents.lars.software now renders a header strip with the
  language label, an optional filename/title (via the goldmark
  brace-attribute syntax, e.g. ```` ```bash {.title="terminal"} ````), and
  the copy button moved into the bar (it no longer overlaps the code).
  Titles are HTML-escaped fence metadata; the installation guide ships the
  first titled fence.

### Added

- **Dark-mode compliance scan now covers color-carrying `ring-offset-*` and
  `shadow-*` classes.** `TestDarkModeCompliance`/`TestDarkModeSemanticColors`
  (and `tc lint --dark`) flag `ring-offset-white|black|gray-N|hue-N` and
  `shadow-white|black/N|gray-N|hue-N/N` without a same-line `dark:` twin,
  for every hue derived from the canonical tone table. Size classes
  (`shadow-lg`, `ring-offset-2`) carry no color and stay out of scope — the
  documented Toggle-thumb exception needed no allowlist entry. A pre-flight
  scan of the whole library found zero gaps: every existing color-carrying
  use already ships its dark twin.

- **`AccordionProps.Exclusive` gives accordions the platform's native
  exclusive disclosure group.** Every `<details>` renders with a shared
  `name` derived from the accordion's ID (or a generated one, so two
  accordions on a page never collide): opening one item closes the others
  with zero JavaScript. Engines without named `details` degrade to the
  current independent behavior — every item stays operable.
- **Slider regains a live track fill on every engine.** Styling the track
  pseudo-elements had silently discarded the native filled portion: Firefox
  now paints it via `::-moz-range-progress` (pure CSS, tracks the thumb
  while dragging), and WebKit engines get a `progress()`/`attr()`-seeded
  gradient in `templates/custom.css` kept in step while dragging by a
  CSP-safe CSSOM singleton (`tcSliderSyncJS`, `--tc-slider-value`; inline
  style attributes are not required, so strict `style-src` policies hold).
  The WebKit rule is gated behind `@supports` on the very features it uses,
  and flips direction in RTL. Both new singleton scripts render BEFORE
  their component's markup: a trailing `<script>` would become its
  parent's last element child, and Tailwind's `space-y` utilities would
  then grant the formerly-last sibling a fresh 16px margin — a
  pixel-invisible feature is now also layout-invisible.
- **Autofilled fields now show a visible brand tint.** `input:autofill` /
  `:-webkit-autofill` shift the border and wash an inset box-shadow (engines
  refuse background-color overrides there) with dark-mode variants, so users
  can see what the browser filled — multiple indicators, never color alone.
  Firefox without `:autofill` keeps its native tint.

- **Count-table codegen (`tools/countgen`) deletes the same-commit count tax.** The
  FEATURES.md package table and Totals line, SKILL.md's catalogue lines plus all nine
  per-package headings (including errorpage's "+ 6 constructors"), and README.md's ten
  per-package catalogue headings are now WRITTEN from the
  tree (`go run ./tools/countgen/cmd/countgen -w`, TODO #996); `utils.TestDocsCountDrift`
  re-derives every number with its own code and remains the independent verifier — it
  gained guards for the previously unguarded cells (four SKILL headings, FEATURES table
  rows, the recipes clause). Byte-parity with the hand-maintained docs was proven before
  the switch (check mode reported zero drift; `-w` a no-op), and both layers were
  mutation-tested: a wrong count fails the generator AND the test. Semantics stay in
  `docs/count-definitions.md`; the enums total and utils' "0" row are deliberately
  hand-typed (no mechanical source).

- **`docs/house-style.md` codifies the two conventions that keep verification honest.**
  Deliberate empty `catch` blocks in build/website JS carry an intent comment (erraudit's
  prescribed remedy; three canonical examples cited), and piped verification commands use
  `set -o pipefail` / `${PIPESTATUS[0]}` because a pipe's exit code is its last command's —
  the exact misread that cost the 2026-08-14 CI-recovery session a false green.

- **`scripts/erraudit-sweep.sh` makes the error-model verdict one command.** Per module:
  an `erraudit fix` dry-run preview, an `errors.As` GATE that fails the sweep (auto-fixable,
  so a finding is never a judgment call), and an `errors.Is` advisory lane that never fails
  (sentinel matching is often correct — migrating it by reflex is the documented trap).
  `--fix` applies the previews after review. Self-tested against an injected `errors.As` on
  a scratch tree copy (RED names the file and line).

- **Dependency pin trains are now guarded by tests.** `TestGoErrorFamilyPinAlignment`
  and `TestTailwindMergePinAlignment` (`utils/version_train_test.go`) assert, per
  dependency, both the pin SURFACE (exactly the known set of go.mods may mention it) and
  the pin TRAIN (every mention carries the same version) — turning the MVS-masked skew
  class the go-error-family v0.11.0/v0.12.0 drift exposed into a sub-second test failure
  (TODO #995). templ keeps its stronger constant-anchored guard (`TestTemplVersionPin`).

- **`utils.Coalesce[T comparable](values ...T) T`** returns the first argument
  that is not the zero value for its type: the library's
  override-or-default idiom (`Ternary(x != "", x, fallback)`) as one
  precedence-reading call. `Coalesce(props.AriaLabel, props.Label, "Fallback")`
  replaces the nested-ternary chains that aria-label fallbacks used to need.

### Changed

- **templ v0.3.1100 migration — the TODO #335 window, closed.** The go.mod
  pin (all 9 modules), the flake generator (`templGen`, now built from the
  true upstream v0.3.1100 tag — nixpkgs' templ lags and its version string
  cannot be trusted), and all 147 committed `*_templ.go` files moved to
  v0.3.1100 as ONE event: regenerate + golden re-baseline + release, per
  `docs/planning/2026-11-02_TEMPL-MIGRATION-WINDOW-PLAN.md`. The new
  codegen emits `templruntime.NewAttributeExpression` /
  `JoinStringErrs` / `SanitizeAttributeName`;
  `templ.ResolveAttributeValue` (deleted upstream) has zero remaining
  references and every module builds standalone (`GOWORK=off`). The one
  hand-written API casualty, `utils/wire`'s attribute-render test helper,
  migrated to the new `templruntime.RenderAttributes(ctx, w, elementW,
  name, templ.Attributer)` shape. **Consumer pairing: templ-components ≥
  v1.27.0 requires templ ≥ v0.3.1100; releases ≤ v1.26.0 pair with templ ≤
  v0.3.1070.** `scripts/check-templ-gate.sh` now probes pin ↔ flake
  generator instead of pin ↔ nixpkgs.

### Security

- **Inherits templ v0.3.1100's ADR-0004 attribute sanitization by
  regenerating.** The removal of the old attribute helpers IS the fix
  delivery mechanism: generated code now sanitizes spread attributes and
  URL-valued attributes (`<iframe src>`), escapes template literals inside
  backtick-quoted JavaScript strings, and tightens mixed-case/dynamic
  attribute-name rules. Consumers obtain these fixes by pairing this
  release with templ ≥ v0.3.1100.

- **Alert and Toast dismiss scripts render through the canonical CSP script
  writer.** Both components hand-rolled their `<script>` tags as raw HTML
  with ad-hoc nonce handling; they now go through `utils.ScriptComponent`,
  so the omit-empty nonce rule, HTML-escaped nonce values, and the
  ADR-0047 nonce precedence are owned in one place. `ScriptComponent` also
  gained the missing fallback to `templ.WithNonce` context nonces (the
  mechanism templ-middleware consumers already wire), which the old Alert
  code honored and the canonical writer silently dropped — a consumer
  relying on templ's context nonce would have shipped dead dismiss
  buttons under a strict CSP. The emitters now also newline-pad their
  `<script>` content (regenerated goldens in `feedback`).

- **Pre-October status/planning corpus closed out: 213 reports annotated and archived.**
  The 2026-06→09 `docs/status/` and `docs/planning/` corpus (218 files) was verified
  against the current tree row-by-row: resolvable items carry inline verdicts
  (`done — evidence`, won't-implement, NOT-DO, or routed arrows to TODO_LIST #488–#497 /
  ROADMAP), and fully-resolved files moved to their `archived/` siblings. Five reports
  with genuinely-open rows stay in place. Manifest + method:
  `docs/status/2026-11-04_03-27_docs-health-corpus-close-out-sweep.md`. TODO_LIST #212's
  annotation-policy owner gate is resolved by the same sweep.

- **Override-or-default call sites now read as intent.** 26 templ render sites
  across display, forms, feedback, layout, navigation, and errorpage use
  `utils.Coalesce` instead of the `Ternary(x != "", x, fallback)` shape —
  three-level aria-label chains collapse to one call. Rendered output is
  byte-identical; no goldens or CSS change. Hand-rolled `if v, ok := m[k]`
  lookups in `grid` (default-key fallback) and `input`'s
  `enterKeyHintValue` now go through `utils.Lookup`. `utils/format`'s
  `Bytes` and `CompactCount` share one magnitude scaler (`compactUnits`)
  instead of twin 20-line bodies; the guarded class inventory regenerated
  with the source change.

- **Architecture audit artifacts (2026-11-01):** module boundary assessment
  (`docs/modularization/2026-11-01_ASSESSMENT.html` — all boundaries pass the
  Unix gates, Keep verdict), scored architecture review
  (`docs/architecture-understanding/2026-11-01_23-54_architecture-review.html`,
  composite 4.4/5), current + improved D2 diagrams, and the data-model review
  (`docs/reviews/2026-11-01_data-model-review.html`). Dev-tooling only: three
  empty `catch` blocks in build/website JS now document their
  localStorage-private-mode intent (erraudit's prescribed remedy).

### Fixed

- **Touch devices no longer viewport-zoom when focusing an input.** The
  library's inputs are 14px and iOS Safari zooms on focus below 16px; a
  `@media (pointer: coarse)` rule floors every text-entry control
  (input/textarea/select, including `select.tc-select`) at `max(1rem, 1em)`,
  deliberately unlayered so it beats Tailwind's utility layer without
  `!important`. Desktop keeps the 14px design.
- **`aria-invalid` now tracks `:user-invalid` for assistive technology.** The
  red border appears only after user interaction, but the pseudo-class has
  no ARIA equivalent and fires no event — so screen readers heard nothing.
  A `Form` singleton (`formValidityBridgeJS`) mirrors the pseudo-class into
  `aria-invalid` on blur/focus(capture)/input and only ever manages state it
  added itself (marked `data-tc-user-invalid`): server-set invalid state from
  `forms.ErrorAttrs` is never stripped by a client-side recovery.
- **Identifier inputs turn off OS text correction.** email/tel/url/number/
  search inputs — and text inputs whose autocomplete token marks them as
  identifiers (`username`, `one-time-code`) — now render
  `autocorrect="off" autocapitalize="off" spellcheck="false"`, so the
  keyboard stops rewriting `user@exampl…` mid-typing and flagging usernames
  as misspelled. Plain text and password keep their defaults.
- **`.tc-prose pre` declares `color-scheme: dark`.** Prose code blocks are
  the library's only always-dark surface, but without the declaration the
  UA painted scrollbars/form controls there in the light scheme;
  CodeBlock/Scrollback already adapt and are unchanged.

- **`countgen -w` now applies every drifted site, not just the last one per
  file.** The original Apply built each replacement from the pristine document
  and stored it in a per-file map, so with multiple drifted sites in one doc
  every rewrite except the final site's was silently dropped (only the
  zero-drift no-op path had been proven). Replacements now splice into a
  working copy from the end of the file backwards, and the tool gained its own
  synthetic-tree unit tests (derive parity, drift diagnosis, multi-match
  structural error, Apply idempotence, `numberWord` bounds). `numberWord` no
  longer panics on negative input.
- **errorpage now pins `go-error-family v0.12.0`, matching every other
  module.** The direct consumer still required v0.11.0 after the indirect
  consumers had moved, a skew that only a standalone (`GOWORK=off`) build of
  errorpage could observe. Verified at source before bumping: v0.11.0 →
  v0.12.0 changes no exported API (the sole delta is a nil-receiver-safe
  `(*Error).Unwrap`). Consumers are unaffected.

## [1.26.0] — 2026-10-31

### Fixed

- **Modals and drawers no longer let scroll gestures reach the page behind
  them.** `dialog:modal` gets `overscroll-behavior: contain`, and
  `dialog::backdrop` gets `overflow: hidden` plus the same containment —
  a backdrop is not a scroll container by default, so containment alone had
  no effect there. Previously a wheel/touch scroll that started over the
  backdrop (or inside a short dialog whose content fits) chained straight to
  the document, so the page scrolled under an open modal. Where the property
  is not enforced the dialog still contains its own overflowing content and
  `showModal()` still makes the page inert, so this is pure progressive
  enhancement.
- **`display.Image` no longer slows lazy images down.** Lazy images emitted
  `fetchpriority="low"`, which is an anti-pattern when combined with
  `loading="lazy"`: they already load at normal priority when they scroll
  into view, and the explicit hint delays them further. Lazy images now carry
  no fetch-priority hint; above-the-fold images (`Lazy: false`) keep
  `fetchpriority="high"` so the LCP image is still prioritised.
- **`feedback.LoadingOverlay` no longer pretends to be a modal dialog.** It
  rendered `role="dialog" aria-modal="true"` — semantics that promise focus
  containment and an inert page — over a plain positioned `<div>` that
  delivered neither: focus stayed free, the page behind stayed scrollable and
  interactive, and Escape did nothing. The static overlay now announces
  honestly instead (`role="status"` + `aria-busy="true"` on the card, no
  dialog roles), keeping its positioning, visuals, and the container-scoped
  `Class` override. When an operation genuinely blocks the page, the new
  `display.LoadingDialog` provides real modal semantics on the native
  `<dialog>` element.
- **Enter during IME composition no longer picks an option, adds a tag, or
  activates a search result.** The combobox, tags input, and command palette
  handled Enter unconditionally, so pressing it to commit a CJK or dead-key
  composition selected the highlighted option, created a stray tag, or
  activated the first result. All three now ignore keystrokes while
  `event.isComposing` (or the legacy keyCode 229) is set.
- **`display.Prose` no longer renders an empty container for templ
  trailing-block callers.** The component only rendered the
  `ProseProps.Children` field, but the documented call style is the templ
  trailing block (`@display.Prose(props) { ... }`), which does not populate
  that field — every consumer following the doc comment (including the demo's
  own Prose section, empty for weeks) shipped a hollow `<div class="tc-prose">`.
  Prose now falls back to its templ children when the field is unset; both
  call styles render.
- **`forms.Toggle` now announces itself as a switch.** The underlying
  checkbox carries `role="switch"` plus `aria-checked`, so screen readers
  report an on/off switch rather than a checked/unchecked checkbox. The state
  attribute is rendered from `Checked` and kept in sync by a single delegated
  listener (which also repairs state restored from bfcache or form history),
  because `aria-checked` becomes a required, author-maintained state once the
  role is overridden. Form submission and keyboard behaviour stay native, with
  no dependence on the Safari-only `switch` attribute.
- **Overlays no longer close when you click inside them.** Backdrop dismissal
  tested `event.target === dialog`, but the `<dialog>` is also the target for
  clicks on its own padding and on the gaps between its children, so an inside
  click could dismiss a Modal, Drawer, CommandPalette, or Lightbox. Dismissal
  now compares pointer position (`dialogBackdropOutsideJS` /
  `backdropDismissJS` in `display`), requires both the press and the release to
  land outside — so a text-selection drag ending on the backdrop no longer
  dismisses — and the native `closedby="any"` attribute is emitted alongside as
  the declarative form.
- **The demo's accordion panels actually show their answers now.** The demo
  passed the three answers as templ children (`<template data-content=...>`)
  while `Accordion` renders each item's `Content` field, so every panel opened
  empty — the showcase proved the toggle and nothing about the content. The
  answers now ride `AccordionItem.Content`.
- **Visual goldens are now deterministic instead of CDN-dependent.** The demo
  links Google-hosted Inter/JetBrains Mono/Space Grotesk with
  `font-display: swap`, so a capture raced the font swap: a run with the webfont
  already downloaded rendered different glyph metrics from a run without it, and
  route goldens flaked at roughly 1% pixel mismatch on a *different* subset of
  pages each time. The capture browser now fails every request to the Google
  Fonts CDN and waits for `document.fonts` to finish loading before the
  screenshot, in every pixel-comparison path (component goldens, demo routes,
  site routes). Deterministic rendering is the system-face rendering the pure
  `fontconfig` pin in the flake already provides. All 53 demo route goldens were
  re-recorded under the new rule.
- **Clone-gate baseline re-recorded at 149 groups at t=1.** The new overlay
  and accordion browser tests surfaced two clone groups, both accepted under
  ADR-0009 rather than extracted: the `forms` `InputProps` token accessors
  (`enterKeyHintValue` / `autocompleteValue`) share a signature tail while
  encoding different rules, and two three-line lower-bound clamps sit below the
  extraction floor in modules that cannot share code. A second re-record after
  the v1.26.0 wave re-baselined four more groups whose hashes had drifted with
  the tree (grid lookup pair, Base/Minimal meta blocks, duration-ladder steps,
  twin loading message blocks — all accepted), landing at 149. Gate green on
  consecutive runs with the pinned analyzer.
- **Theme toggles now stay in sync across browser tabs, and `layout.Minimal`
  follows the OS theme for native controls.** Changing the theme in one tab
  left every other tab of the site on the old theme until reload; the toggle
  now listens for `storage` events and re-applies the class, `color-scheme`,
  and toggle state in the other tabs, falling back to `prefers-color-scheme`
  when the stored key is removed. `layout.Minimal` (which has no theme script)
  now emits `<meta name="color-scheme" content="light dark">` like `Base`, so
  its scrollbars and form controls match the reader's OS theme. The
  no-JavaScript dark path (a CSS media-query fallback that would theme pages
  without the script) remains deliberately out — the toggle strategy is a
  scripted feature, and a silent CSS-side dark mode would fight the stored
  preference.

### Added

- **`forms.InputProps.Autocomplete`** with a typed `AutocompleteType` (23 tokens
  covering sign-in/sign-up credentials, address, and payment fields). Autofill
  was previously only reachable by smuggling the attribute through
  `BaseProps.Attrs`; unknown or unset tokens are dropped rather than emitted, so
  a typo cannot ship a form that looks autofill-ready while never filling.
- **`display.LoadingDialog` — a modal loading state on the native dialog
  shell.** The modal twin of the static `feedback.LoadingOverlay`, built on
  the same `<dialog>`-based shell as Modal and Drawer: focus is trapped, the
  page behind is inert, and Escape or a backdrop click dismisses it. Spinner,
  message, and an optional clamped progress bar; no header and no close
  button (a blocking operation has nothing to close). Auto-show with
  `Open: true`, toggle at runtime with the shared `data-tc-overlay-trigger`
  attribute or the dialog element's native methods.
- **HoverCard now ships the native hover-card stack as an enhancement
  layer.** The card panel is a `popover="hint"` popover and the trigger
  carries `interestfor`, so engines with the Popover and Interest Invokers
  APIs render it in the top layer on hover — escaping every
  `overflow: hidden`/z-index ancestor — while the shared positioning script
  anchors it to the trigger with viewport clamping and edge flipping. The
  attributes are inert in older engines, where the original pure-CSS
  hover/focus path remains the shipped default (a closed popover is
  `display: none`, so the two paths never fight). The card also drops its
  wrong `role="tooltip"` (a rich hover card is not a tooltip) in favor of an
  `aria-details` relation from the trigger.
- **Accordion panels now animate open and closed.** `details::details-content`
  transitions its block size, gated on `@supports selector(::details-content)`
  so browsers without the pseudo-element keep the native instant toggle, and
  disabled entirely under `prefers-reduced-motion`. The existing
  `interpolate-size` opt-in is what makes `auto` a valid animation endpoint.
  The rule is scoped to the component's own `data-tc-accordion` marker — a
  consumer's unrelated `<details>` keeps the platform's instant toggle.
- **Cross-document view transitions for the demo and the website.** Both are
  MPAs that opt every page in via their stylesheet (`@view-transition {
  navigation: auto }`), with a reduced-motion opt-out. Deliberately kept out of
  the consumer-facing `templates/custom.css`.
- **Toasts now render in the top layer.** JS-injected toasts become
  `popover="manual"` elements (shown with the native `showPopover()`),
  escaping every `overflow: hidden`/z-index ancestor, and their dismiss
  buttons carry `popovertarget` + `popovertargetaction="hide"` so the
  platform dismisses them; the `hide` event removes the element. Engines
  without the Popover API keep the previous behavior — the attributes are
  inert and the JS click path still removes the toast. The container's
  `aria-live="polite"` announcement contract is unchanged.
- **`ProgressBar` renders a native `<progress>` element.** The determinate
  bar was a `<div>` carrying a hand-rolled `role="progressbar"` +
  `aria-valuenow/min/max`; the native element IS the progress semantics, so
  the ARIA is gone (an accessible name remains required and is still
  rendered). `appearance: none` styling in `templates/custom.css` keeps the
  visual identical — the fill inherits the element's `Color` classes,
  dark-mode variants included — and a zero or negative `Total` falls back to
  a 100-part scale rendering an empty bar, as before. The indeterminate
  variant keeps its reduced-motion-safe custom animation.
- **`docs/research/2026-10-30_modern-web-guidance-audit.md`** — a
  guide-by-guide audit of the library against the 192-guide Modern Web
  Guidance library (44 guides checked against source), grading what shipped,
  ranking the remaining platform gaps, and recording the CLI's stale
  browser-support data as a caution for future sessions.

### Changed

- **One warning hue: semantic warnings now render amber, not yellow.** An
  `Alert` warning and a `Badge` warning could land on the same page in two
  different hues — feedback (Alert/Toast) and `Badge` warning shipped yellow
  while `StatusDot`, `ScrollbackLog`, `errorpage`, the outline warning
  button, and the StatCard warn arrow all shipped amber. The #428 decision
  (owner default: amber) unifies every SEMANTIC warning on amber —
  `utils/tone`'s `ToneWarning` surfaces, the feedback map, and the badge map
  — the hue with the stronger non-text contrast (amber-600 3.0:1 vs
  yellow-600 2.9:1 on white) and the ecosystem's warning convention. A
  pixel diff on affected components is expected and intentional. Categorical
  yellow is untouched: kanban lane dots and StatCard series colors remain
  hue choices (`HueYellow`), not warnings. Consumer theming note:
  `--color-amber-*` is now the warning ramp to override;
  `--color-yellow-*` keeps aliasing the warning tokens for compatibility.

## [1.25.1] — 2026-10-29

### Fixed

- **Dashboard graphics: five rendering bugs.** (1) `display.Sparkline`
  projected X coordinates by rounding the per-step advance, so the last
  point landed OUTSIDE the canvas whenever the width wasn't divisible by
  the point count (e.g. x=203 on a 200px sparkline; 7 points at width 100
  drew at x=102) — coordinates now round the per-point product, and the
  final point lands exactly on the right edge. (2) `display.BarChart`
  labels truncated by BYTE, splitting multibyte
  characters in half and emitting mojibake for international labels —
  truncation is rune-safe now. (3) `display.PieChart` suppressed every
  label for `ShowLabels: true` struct literals because the zero-value
  `LabelMode` failed the `PieChartLabelExternal` equality check; an
  unset mode now means the documented default (external), while
  `PieChartLabelNone` still opts out explicitly. (4) `display.LineChart` /
  `display.AreaChart` rendered out-of-domain Y ticks outside the plot
  area — below the x-axis (colliding with the x labels; one "0" tick even
  rendered below the viewBox entirely) and above the plot top (a "350"
  gridline no data could reach). The tick generator intentionally covers
  the data domain (property-pinned), so the axes now skip ticks outside
  the data range. (5) A smooth (`Style: LineChartStyleSmooth`) filled
  area drew its fill edge as a straight polyline under the curved stroke,
  visibly detaching the line from its own fill — the fill now follows the
  same Catmull-Rom path as the line (`display.BuildSmoothAreaPath`).
  The new builder's baseline closure was extracted into a shared
  `closeAreaPath` helper rather than accepted as a clone; the art-dupl
  re-record against the pinned analyzer took 150 groups at t=1 (the one
  new group is the pre-existing test-helper signature family joined by
  the smooth-fill regression test's extractor, accepted under
  ADR-0009's function-signature-tails class).

## [1.25.0] — 2026-10-29

### Added

- **`display.RelativeTimeProps.EmptyText`** (closes #52): when set and
  `Time` is the zero value, the component renders the placeholder text
  ("never") instead of date noise like "Jan 1, 0001". The empty render
  stays inside the `<time>` shell but omits the meaningless zero
  `datetime`, the default zero-date title, and `data-tc-relative` (the
  auto-refresh script would re-format the placeholder into date noise);
  an explicit `Title` is still honored. Unset, or with a non-zero `Time`,
  output is byte-identical to the previous behavior. Two consumers
  (go-credentials-store, pbx-lens) can now delete their local
  zero-guards.

### Changed

- **Deduplication pass: two more semantic clones extracted.** The Datastar
  `PolledRegion`'s interval normalization was a byte-level twin of
  `wire.NormalizedInterval` (duplicated regexes and duration-conversion
  rules that had to change in both places to stay consistent); it now
  delegates to the canonical helper, keeping only the empty-input default.
  `display`'s status-to-badge mapping lost its exported/unexported twin —
  `mapStatusToBadgeType` was a second name for the same lookup as
  `MapStatusToBadgeType`; internal callers use the exported function
  directly. The art-dupl baseline was re-recorded against the same pinned
  analyzer: 149 groups at t=1 accepted (one new signature-token pair
  accepted under ADR-0009's documented classes), two consecutive gate runs
  green.

- **The authoring skill is now a progressive-disclosure bundle.** `skill/SKILL.md`
  stays the entry point (now under 500 lines, down from 964) and the depth moved
  into four references: the complete component catalogue (including eight
  components the old tables omitted, among them the whole `charts/echarts`
  section), the consumer guide, the authoring guide, and the guard-test matrix.
  Stale claims were corrected along the way: the root-only scope of `nix run
  .#test`, the six-module lint loop, the tracked `.githooks` hook path, the 137
  generated files, and a `RightItems` example that could not compile.

### Fixed

- **Crossbrowser spike lockstep restored at playwright-core 1.64.1.** The
  2026-10-23 flake.lock refresh moved nixpkgs' playwright-driver to 1.64.1,
  but the follow-up pin "restore" aligned the spike and the lockstep-test
  constant to the old 1.63.0 — guard-green while the browsers the flake
  builds come from 1.64.1 (the drift fails at runtime with "Executable
  doesn't exist"). The lockfile and the guard constant now agree with the
  nix anchor.

## [1.24.0] — 2026-10-23

### Changed

- **Duplication-gate baseline re-recorded against the current analyzer (150
  groups at t=1).** The hash baseline is binary-pinned, and the fork detector
  moved past the generation that recorded the previous 124 groups, so every
  stored hash was incomparable and the advisory lane reported the whole tree
  as new. The full set was re-taken after confirming that the current
  advisory sets (73 groups at t=2, 38 at t=3) map onto the signature classes
  documented in ADR-0009, with no new extraction decision. Two consecutive
  `check` runs are green; the lane remains advisory.

- **Pre-commit hook settles staged Go formatting before lint.** BuildFlow's
  pre-commit DAG has no edge from `golangci-lint` to the formatter steps, so
  `nix-fmt`/`templ-fmt` could rewrite a staged `.go` file while lint was
  reading it (2026-10-23: six modules failed lint mid-format, then passed
  standalone). The hook now formats the staged blob before BuildFlow runs —
  never the worktree file, so unstaged edits cannot leak into a commit.

- **`templates/custom.css` gains the `.tc-prose` class family** (13 new
  element rules + dark overrides). Recompile your entry CSS after adopting;
  `tc init` starters are refreshed in lockstep.

### Fixed

- **`datastar.PolledRegion` timestamp contrast (WCAG 4.5:1).** The
  "Updated HH:MM:SS" footer rendered `text-gray-400` — 2.52:1 on white,
  a serious axe `color-contrast` finding that stayed latent until the
  new demo section gave the sweep a rendered instance (findings only
  surface for demo-rendered markup). Now `text-gray-500 dark:text-gray-400`
  per the neutral-text convention; package goldens + the `/datastar`
  route captures carry the pixel change.

- **`display.Heatmap` no longer puts a leaf image role around a table.**
  The scroll container carried `role="img"` while wrapping the whole grid
  and its row/column labels — an `aria_descendant_valid` violation (image
  is a leaf role) that hid the tabular structure from assistive tech. The
  container is now a plain scroll box and the native `<table>` owns the
  accessible name (`AriaLabel`, default "Heatmap"), so the matrix stays
  navigable cell by cell. Markup-only change; no pixel difference.

- **Invalid ARIA nesting in `display.SegmentBar`.** The `role="img"` sat on
  the component root, making the visible legend list a descendant of a leaf
  role — IBM achecker's `aria_descendant_valid` fired once per legend item
  on every page that embeds a SegmentBar (axe has no equivalent rule). The
  image role now wraps ONLY the bar graphic (still carrying the composed
  `aria-label`), and the legend renders as a real list sibling — screen
  readers read it as ordinary content instead of presentational junk.
  Markup-structure change only; zero CSS/visual change (the `/display` route
  golden is pixel-identical, the 4 package goldens carry the restructure).

- **`nix run .#shots` light captures were dark.** Headless Chromium defaults
  to `prefers-color-scheme: dark`, so the demo's ThemeScript applied `.dark`
  on load — the tool's "light" capture silently rendered DARK and the
  in-place dark toggle was a no-op (light and dark PNGs came out
  byte-identical). The tool now pins light explicitly (removes the `.dark`
  class before the first capture); verified captures differ in both themes.
  Also: `/errors/playground` joined the shots page list and the visual route
  goldens (`errors_playground_{light,dark}`), and kanban transport parity is
  pinned by the existing route goldens + the 8-test e2e suite (the
  `?transport=` param is wire-only; the kanban page always renders both
  boards).

- **Invalid ARIA nesting in `display.CopyButton` (and every `CodeBlock` that
  embeds it).** Live semantics lived INSIDE the `<button>`/`<a>` trigger —
  first as `role="status"`, and after the role was dropped, the bare
  `aria-live="polite"` label span STILL tripped achecker's
  `aria_descendant_valid` (28 hits across 9 demo routes; axe has no
  equivalent rule). The component now renders a visually-hidden sibling
  live region (`<span data-tc-copy-status role="status" class="sr-only">`)
  OUTSIDE the interactive element; the copy script announces "Copied!"
  through it (and clears it after 2s so repeat copies re-announce) while
  the visible label swap continues unchanged. The label span carries no
  live semantics anymore. Visual output is identical; markup and script
  bytes change (goldens updated).

- **`display.Table` scrollable wrapper now exposes `role="region"`.** The
  keyboard-scroll wrapper (`tabindex="0"`) had no role, tripping achecker's
  `element_tabbable_role_valid` scrollable-region best practice. The wrapper
  is now `role="region"`, named via `aria-label` from `AriaLabel` (falling
  back to `Caption`) when either is set; unnamed regions stay valid and simply
  do not appear in landmark rotors, matching prior behavior.

- **Stale demo stylesheet red CI after new component classes.** A `.templ`
  change that introduced new class strings (errorpage 404 search button)
  staled the committed demo CSS: the demo stylesheet scans every templ file,
  but neither the docs nor the pre-push ritual named that trigger, so CI's
  always-on CSS Freshness job caught it locally unchecked. The canonical
  ritual command now includes `--css`, the regeneration rule covers `.templ`
  class additions, and the artifact is regenerated.

- **CI drift gate accepts FileName-form-only churn in generated files.** The
  root `templ generate` writes repo-root-relative `templ.Error` FileName
  strings while per-module tooling commits module-relative ones; the
  "Verify no untracked changes" step now normalizes the FileName placeholder
  exactly like `scripts/ci-repro.sh` and still fails on any other drift.
  The gate script is actionlint/shellcheck-clean (CI's actionlint embeds
  shellcheck; local actionlint silently skips that pass without a shellcheck
  binary on PATH).

- **Website CI lint runs on golangci-lint v2.14.0** (was v2.13.2, which cannot
  read Go 1.27 stdlib export data — every `website.yml` lint run failed with
  typecheck errors).

- **`MetaRefresh` goldens are valid HTML, and the refresh content is
  spec-canonical.** The two snapshots rendered the bare `<meta http-equiv>`
  element, which the W3C golden-corpus gate wraps into `<body>` where the
  attribute is not allowed; they now render inside a full document's
  `<head>`. The component also emits the spec's spaced separator
  (`content="5; url=..."`, was `5;url=...`) — identical browser behavior,
  accepted by every validator snapshot.

- **Website RTL/motion compliance.** The marketing site's hand-written pages
  carried 6 physical-direction/deprecated-inset classes and 23
  transition/animation classes without reduced-motion fallbacks — the exact
  violations `tc lint` exists to catch, found by dogfooding it on
  `./website` (now clean on all four scanners).

### Added

- **`scripts/coverage-library.sh` — an honest coverage number for adoption.**
  Raw `go test -cover` includes templ's generated `*_templ.go`, where every
  element contributes an unreachable `WriteString` error branch; raw library
  coverage therefore plateaus near 73% no matter how thorough the tests are —
  generated code is 93.3% of the library's statements, so even 100%
  hand-written coverage caps raw at 72.9%. The new script measures the
  published modules only (demo app and `tc` CLI excluded) and reports both
  numbers, gating on the hand-written share (80% is the adoption threshold;
  CI uses a 94% ratchet floor), wired into `ci-repro.sh` and the CI coverage
  job. Current: **96.6% hand-written
  (1720/1780 statements)** vs 72.7% raw, recorded with go1.27.3 — the patch
  level matters, because go1.27.0 assigns different statement counts to the
  same coverage blocks. The figures are single-sourced in
  `scripts/coverage-baseline.txt` and guarded against prose drift; every run
  also writes `reports/coverage-library.txt` for the CI artifact. Branch tests
  for the chart helpers, tone adapters, error-page fallback writers, and
  scanner error paths landed with it.

- **Demo twin-parity for the Datastar loading/polling components + StatusBadgeWith.**
  The demo-coverage audit (#414) flagged three KEEP gaps: `datastar.LoadingButton`
  and `datastar.PolledRegion` had no live demo (the htmx twins were demoed, so the
  "both dialects, same shape" claim was string-proven only), and `display.StatusBadgeWith`
  had zero usage anywhere outside its own tests. The `/datastar` page now carries
  LoadingButton (indicator-driven busy state against a 1.5s mock endpoint) and
  PolledRegion (5s self-patching region that settles after 3 ticks, mirroring the
  htmx demo's shape), and the `/display` badges section demos the injectable-mapper
  pattern (extends the built-in map, unknown statuses render neutral).

- **Demo kanban: sorted-view rejection (422) + opt-in file-backed state.**
  The move endpoint no longer silently no-ops a move whose card or column
  the server state does not know — the old behavior even DELETED the card
  from its source column when the target column was unknown. Such moves
  now answer `422` (stale board view), the contract is pinned by the
  shared HTTP probes across BOTH transports and BOTH implementations (demo
  + e2e harness), and the demo contract cheat-sheet carries the new row.
  Separately, `KANBAN_STATE_FILE=<path>` opts the demo's boards into
  persisted state (loaded at wiring, saved atomically per mutation,
  corrupt-file-safe); the default stays memory-only so tests and route
  goldens remain deterministic. The dashboard recipe gained a
  kanban-board section showing the composition + server contract.

- **SSE live-rows recipe** (`docs/recipes/sse-live-rows.md`). The append-live-
  rows-over-Server-Sent-Events pattern the `Table` `BodyID` + `Body` API was
  built for, written down: the `htmx-ext-sse` listener (the extension is
  separate from `htmx.min.js` — a CSP nonce gotcha the docs now own), the
  `sse-swap` + `hx-target="#tbody"` + `hx-swap="beforeend"` append, the
  `event:`-named SSE endpoint rendering `<tr>` fragments, stable row ids with
  `hx-swap-oob` patching, and the cap-the-DOM escape hatch for unbounded
  feeds (plus the Datastar twin pointer).

- **Error-page adoption-path guidance.** The error-pages guide now carries a
  decision table for the four real integration shapes: the `ErrorHandler`
  wrapper (zero config), `FromError` + your own layout shell (domain chrome —
  the supported composition, not a divergence), per-status domain messages
  (`FromError`/`FamilyFromStatus` + prop overrides), and HTMX fragment
  exchanges (real status + `htmx.GlobalErrorHandling` toast, never a full
  page).

- **`errorpage.FamilyFromStatus(status int) Family`.** The inverse of
  `FamilyStatusCode` for consumers that only have an HTTP status (reverse
  proxies, upstream fetches) and until now hand-rolled the same switch.
  Canonical mapping: 409→Conflict, 429/503→Transient, 502/504→Infrastructure,
  500/501/505+→Corruption (matching the library-wide "unknown → Corruption"
  precedent), other 4xx→Rejection. The status-level round-trip holds for every
  family; the two forced collapses (Infrastructure→Transient at 503,
  Orchestration→Corruption at 500) are pinned by test.

- **Shipped `templates/safelist.css` for `GridColsAutoFit`.** The auto-fit
  grid's `grid-template-columns` class is assembled at runtime from
  `MinColWidth`, so Tailwind's scanner never sees it — consumers had to
  hand-maintain an `@source inline(...)` line. The library now ships the
  common ladder (160–320px, 12–24rem — 9 classes, live-compiled and verified
  on tailwindcss 4.3.3), `templates/app.css` imports it, and `tc init`
  scaffolds it. Arbitrary widths keep the hand-rolled line, documented in the
  Tailwind adoption guide.

- **CSP-safe AppShell sidebar width.** `SidebarWidth` no longer renders an
  inline `style="--tc-sidebar-w: …"` on the shell root — strict `style-src`
  CSPs dropped it silently, which is exactly how consumers lost their sidebar
  width. The width now rides a `tc-sidebar-w-{sm,md,lg,auto}` class from
  `templates/custom.css` (the `:root` fallback stays for bespoke widths), the
  class is only emitted when a `Sidebar` slot exists, and `layout/appshell.templ`
  left the inline-style exemption list (`utils.TestInlineStyleCompliance`).
  Zero behavior change otherwise; closes the consumer CSS workaround that
  motivated it.

- **Readable golden diffs.** `utils/golden` mismatch output now windows long
  replacement lines around their first difference and appends a word-level
  diff of just the changed tokens — templ renders one huge line per element,
  and the old full-line dump made a one-token change unreadable during
  goldens triage. Short lines keep the exact historical format.

- **Floor-bump checklist completed.** `docs/version-support.md` "What a
  floor bump looks like" now carries the steps the go-1.27 sweep missed on
  its first pass: all toolchain pins in one commit, BOTH golden families
  (including the website's), docs-floor prose sweep, and the post-release
  consumer-tag smoke probe.

- **`@theme inline` mode-flipping probe (verdict: GO for v2).** The strategy
  that retires the ~669 hand-maintained `dark:` pairs — one role class per
  surface backed by a `.dark`-overridden CSS variable wired through
  `@theme inline` — is now PROVEN pixel-identical on the pinned tailwindcss
  4.3.3: computed styles match the literal pair classes in both modes,
  including the opacity-modifier color-mix path. Permanent browser evidence:
  `visualtest/theme_inline_probe_test.go`; verdict and v2 checklist:
  `docs/planning/2026-10-17_theme-inline-probe.md`.

- **Generated palette table in the theme-bridge recipe.** "Which colors does
  the library use?" in `docs/recipes/scoped-theme-bridge.md` is now
  GENERATED from `utils/tone` (guarded by
  `tone.TestThemeBridgePaletteTableSync`, regenerate with `-update`), and the
  ADR-0008 token layer's tc-* inventory is pinned by
  `tone.TestThemeTokenLayerInventory` — retiring the last hand-maintained
  copies of the palette.

- **One shared `display.Position` enum for all floating components.**
  Tooltip, Popover, and HoverCard previously shipped three identical
  four-value position dialects (`TooltipPosition`, `PopoverPosition`,
  `HoverCardPosition`); they are now type aliases of a single
  `display.Position` (top/bottom/start/end plus the legacy physical
  left/right), so every spelling keeps compiling and behaving identically.
  New logical `PositionStart`/`PositionEnd` values place tooltips and
  popovers writing-direction aware: pixel-identical to left/right in LTR
  and correctly mirrored in RTL (the shared popover positioner script
  resolves them via the anchor's computed direction). `Dropdown` — whose
  axis is menu ALIGNMENT, not placement — gains `DropdownPositionStart`/
  `DropdownPositionEnd` alongside the legacy Left/Right spellings. Legacy
  physical spellings are unchanged and remain valid until v2.

- **Typed `feedback.StepState`** (complete/current/pending) replaces the
  int-index comparison triple inside StepIndicator; the derived states and
  every class string are byte-identical to before, and the accent-color
  derivation now has a single place to ride the v2 tone table swap
  (ADR-0044).

- **Typed chart/indicator colors: `tone.ColorClass` + exported
  `display.ChartColor*` constants.** The eight chart palette constants are
  now exported (`ChartColorBlue`…`ChartColorPink`) and typed
  `tone.ColorClass` — a complete light+dark literal by contract. All nine
  consumer-facing color props are typed the same way (`LineChartSeries`,
  `PieChartSlice`, `SegmentBarSegment`, `BarChartBar`, `BarChartProps.BarColor`,
  `Spinner`, `ProgressBar`, `CircularProgress.Color/.TrackColor`): untyped
  literals keep assigning (string kind, non-breaking), and the constants
  give autocomplete-proof color selection. This closes the silent-no-op
  typo class of report C2.

- **Dark-mode guard hue list is now DERIVED from `utils/tone`.** The
  semantic-color regex in the dark-mode scanner is built from `tone.Hues()`
  at init instead of a hand-typed five-hue list — the stale list had let
  emerald/rose/violet/cyan/pink/purple and `bg-yellow-*` classes without a
  `dark:` half escape `TestDarkModeSemanticColors` (report H3). A new
  regression test proves every non-gray hue is flagged in both `text-` and
  `bg-` form; the widened sweep found ZERO violations — the repo was
  genuinely clean, only the guard was blind.

- **`utils/tone`: the canonical color language (Phase 0, additive-only).**
  One `Tone` axis (neutral/success/warning/danger/info/accent) and one
  categorical `Hue` axis (13 hue families) replace "one concept modeled
  thirteen ways" as the library's shared vocabulary. Ships two literal
  tables — `tone.For(t)` surfaces (border/bg/text/icon/dot, anchored to the
  feedback dialect) and `tone.UtilitiesFor(hue)` class grammar (8 utility
  slots per hue) — plus adapters on the existing color enums
  (`StatusTone.Tone()/.DotHue()`, `KanbanTone.Hue()`, `StatTone.Hue()`,
  `TrendDirection.Tone()`, `ScrollbackTone.Tone()`, `BadgeType.Tone()`,
  `FeedbackType.Tone()`). ZERO visual change: every existing lookup map
  still renders, and equivalence tests prove the tables reproduce the
  shipped class strings byte-for-byte. The maps collapse into the tables at
  v2 (ADR-0039/0044). Counts bumped in lockstep: 71 typed enums (70
  IsValid), 19 packages.

- **`cmd/site` is deterministic by default: `--skip-stars` flips to true.**
  A bare `go run ./cmd/site` no longer does a live GitHub star lookup — the
  last dist entry point that could flake a route golden. Production deploys
  opt in with the new `--live-stars` flag (CI's Website job already sets
  `SITE_LIVE_STARS=1`, which `build.sh` now maps to it); `--skip-stars=false`
  still forces live for compatibility.

- **CI runner hygiene: concurrency groups + single-source Go version.** Every
  workflow now carries a concurrency group that cancels superseded runs on
  the same ref (rapid push series no longer queue N stale CI runs behind the
  newest — the runner-starvation class behind the 1h+ Build Website hangs).
  All five `setup-go` pins collapse from hand-typed `go-version: "1.27"` to
  `go-version-file: go.mod` — the root go.mod `go` directive, already
  lockstep-guarded by `TestGoDirectiveSkew`, is now the single source. The
  vnu.jar `/releases/latest` URL stays: verified at source (2026-09-14,
  comment in ci.yaml) that the validator project maintains `latest` as a
  moving tag by design — there is no version-numbered release to pin.

- **Print layer: `templates/custom.css` gains a minimal `@media print` block.**
  Interactive library chrome that cannot work on paper is hidden (copy
  buttons, theme toggle, toast container, dismiss buttons), shadows and
  animations are dropped, `.tc-prose` external links print their target URL,
  and paper is treated as light (`color-scheme: light` under `.dark`).
  `AppShell`'s mobile-nav wrapper now carries `print:hidden` (the sidebar
  already auto-hides because the printed page width sits below `lg:`).
  Site chrome (your header/nav/footer) stays your sheet's job — see the new
  "The global print layer" guidance in `docs/theming.md`. Recompile your
  entry CSS after adopting; `tc init` starters are refreshed in lockstep.

- **`layout.Split` aside column defaults to a plain `<div>`; the
  `<aside>` landmark is now opt-in.** An unlabeled `<aside>` shows up
  nameless in screen-reader landmark rotors (achecker
  `aria_complementary_labelled`), and the common Split use is a plain
  two-column layout, not complementary content. Zero value now renders a
  `<div>` layout column; set the new `AsideLandmark: true` (or name the
  column with the existing `AsideLabel`) to render a semantic `<aside>`
  complementary landmark — a label always implies the landmark element,
  because `aria-label` on a roleless generic is itself invalid HTML-ARIA.
  No CSS hooks target `aside`, so visuals are unchanged; consumers relying
  on the landmark element must opt in. The layout demo labels its Split
  aside (`AsideLabel: "Related content"`), which keeps rendering
  `<aside>`.

- **CSP-safe declarative overlay trigger: `data-tc-overlay-trigger` on Modal/Drawer.**
  Any element carrying `data-tc-overlay-trigger="<dialog-id>"` opens that overlay via
  the shared overlay script's document-level click delegation (singleton-guarded, one
  listener per page, safe with Modal + Drawer together). This replaces the inline
  `onclick="tcOpenOverlay(...)"` pattern, which strict nonce-based CSPs block
  (`script-src-attr`) — and which referenced an undefined wrapper name. The
  `tcOpenModal(id)`/`tcCloseModal(id)`/`tcOpenDrawer(id)`/`tcCloseDrawer(id)` programmatic
  wrappers are unchanged. See `docs/recipes/appshell-dashboard-layout.md` for the
  mobile-drawer wiring.

- **`errorpage.WriteNotFound404Document` — the 404 page as a standalone HTML
  document.** The `ErrorHandler` `HTMLShell` equivalent for the dedicated 404
  page: DOCTYPE, `<html lang>` (default `"en"`, parameter), `<head>` with
  charset/viewport/title, and the full 404 page — for consumers that serve the
  page without a layout component. The document shell embeds a
  `<meta name="robots" content="noindex">` unconditionally.

- **noindex hardening on every HTML error response.** All HTML writers
  (`WriteErrorPage`, `WriteNotFound404`, `WriteNotFound404Document`,
  `ErrorHandler` HTML/HTMLShell paths, and the render-failure fallback) now
  send `X-Robots-Tag: noindex` — defense-in-depth against soft-404
  misconfigurations that serve error markup under a 2xx status. JSON error
  responses stay header-free.

- **`NotFound404Props.GoBackText`** — the "Go back" button label is now
  overridable (default `"Go back"`), completing the all-strings-are-props i18n
  contract for the 404 page. See `docs/integrations/go-i18n.md` for the
  httputil Language + go-i18n bridge pattern.

- **`NotFound404Props.SearchSubmitLabel` + search submit button** — the 404
  search form now renders a right-aligned, icon-only submit button (36px hit
  target, RTL-logical positioning, motion-reduce safe, accessible name via
  `SearchSubmitLabel`, default `"Search"`) instead of relying on the Enter key
  alone.

- **`tc lint` — the library's compliance guards as a consumer CLI.** Four
  scanners (`--rtl`, `--dark`, `--motion`, `--icons`, `--all`) run the exact
  engines behind the library's guard tests (`ScanRTL`, `ScanDarkMode`,
  `ScanMotionReduce`, `ScanIconPaths` in `utils`) over any directory, print
  `file:line: rule: message` findings, and exit 1 on findings so CI and
  pre-commit hooks can gate on them. Per-line `tc-lint:ignore [rule ...]`
  allowlist markers suppress deliberate exceptions (bare marker = all rules
  on the line; prefer the narrow form). Documented in `docs/cli.md`.

- **Context-injected defaults (ADR-0047): `utils.ContextWithNonce` +
  `ResolveNonce` — precedence props > context > zero.** Middleware wraps the
  handler once with the request's CSP nonce; every script-emitting component
  resolves it automatically, and an explicit `Nonce` prop always wins.
  `utils.ScriptComponent` (the canonical writer behind every component
  singleton script) resolves per render — context-free renders are
  byte-identical, goldens unchanged.

- **`display.Prose` — a longform-content container.** One wrapper around
  rendered markdown/article HTML; the new `.tc-prose` family in
  `templates/custom.css` styles headings, lists, blockquotes, inline and
  block code, tables, and images via descendant selectors (theme-token
  colors with `.dark` overrides, logical/RTL-safe spacing, rem scale). Typed
  `ProseSize` (SM/MD/LG, zero value = MD) via a lookup map; `BaseProps`
  propagates ID/Class/Attrs. Tailwind utilities still beat the descendant
  rules, so per-element classes and the `tc-fluid-*` sizes compose on top.
  Consumers adopt by copying the refreshed `templates/custom.css` (or
  `tc init`) and recompiling.

## [1.23.0] — 2026-10-13

### Added

- **`TableRow.Class` — per-row styling for `display.Table`.** Extra
  classes merged onto the row's `<tr>` (consumer classes last,
  tailwind-merge resolves conflicts) so a hover treatment or status
  tint can target individual rows without flipping `Table.Hover` for
  the whole table or borrowing the clickable-row styling via a dummy
  `Href` (DiscordSync's documented `ds-row-hover` hack). Zero value
  renders unchanged; rows with `Class` but no `Href` emit no
  row-click script.
- **`ButtonProps.Children` — a content slot for rich button inner
  markup.** When set, it replaces the default Icon+Text content inside
  the button/link element, so an HTMX spinner plus a loading label can
  live INSIDE a library `Button` while the classes, variants, sizes,
  and `Wire`/HTMX attributes stay library-owned (cqrs-htmx adminui
  copied full Button class strings for exactly this; the slot deletes
  the workaround class). Zero value `nil` renders unchanged.

### Fixed

- **`CommandPalette` input has an accessible name.** The combobox rendered
  without `aria-label` or a bound `<label>`, failing form-label audits in
  consumers; it now mirrors the placeholder text (caught by DiscordSync's
  a11y suite during adoption).

## [1.22.0] — 2026-10-12

### Added

- **Three consumer-flag extractions (C9–C11).** `Table.StickyHeader` pins
  the header row inside scroll containers (`sticky top-0 z-10`; harmless
  no-op on short tables — DiscordSync's `listTableWithHeader`).
  `StatusBadgeWith(mapper, status)` renders StatusBadge through a
  consumer-supplied `StatusBadgeMapper` — inject your domain's status
  vocabulary; nil falls back to the built-in map, and `MapStatusToBadgeType`
  is exported for extend-not-replace mappers (dnsblockd's four local
  mappers are the demand). `ImageProps.Placeholder` is the zero-JS blur-up
  pattern: a tiny image renders blurred behind the main image and is covered
  the moment it paints — no JavaScript, no animation race (DiscordSync's
  ThumbHash thumbnails).
- **`display.Lightbox` — native-dialog image viewer.** Thumbnail or
  single-button triggers open a `<dialog>` (Escape, backdrop dismissal, focus
  trap, and top-layer rendering are all native) with prev/next wrap-around
  navigation, per-image captions, rotate (0/90/180/270), and zoom — driven by
  one CSP-safe singleton script (`tcOpenLightbox(id, index)` for consumer
  wiring; nonce-threaded, omit-empty compliant, joined to the integration
  nonce render table). Single-image viewers hide the nav controls.
  Browser-proven e2e: open, initial state, next+caption, rotate transform,
  wrap-around, close (TODO_LIST #396; plan C8).
- **`display.SegmentBar` — stacked proportion bar.** Language shares,
  evidence breakdowns, storage composition (mr-sync's language bars +
  nsfw-classifier's evidence proportions): segments sized by `flex-grow`
  (proportional, no percentage rounding gaps), a deterministic palette
  keyed by label (the shared chart palette as background class pairs;
  `Color` overrides), a dot+label+percent legend (`NoLegend` opts out), a
  composed `role="img"` aria-label (overridable), negative values clamped,
  and zero-total bars rendering nothing. The runtime flex-grow values are a
  documented inline-style exemption (same class as BarChart). 4 HTML
  goldens + render/helper tests + 2 pixel visual goldens (light/dark)
  (TODO_LIST #395; plan C7).
- **`forms.SegmentedControl` — segmented single-select group.** Two zero-JS
  modes: radio (a native `radiogroup` in forward DOM order with
  `peer-checked` segment styling — arrow keys move down the value order per
  the Rating rule — that submits with its enclosing form, e.g. `FilterBar`)
  and link (`aria-current` server-round-trip filtering, the FilterChips
  sibling with segmented visuals). `ActiveValue` selects; any item carrying
  an `Href` switches the whole control to link mode. Logical CSS properties
  only (RTL-safe). 3 goldens + render/RTL/mode tests (TODO_LIST #394; plan
  C6).
- **`forms.FilterChips` — zero-JS filter chips.** Link-based chips whose
  hrefs carry the filter state: query-param truth, crawler-friendly, no
  JavaScript anywhere (extracted from nsfw-classifier's `historyChip`).
  `FilterChip{Label, Href, Active}` with `aria-current="true"` on the active
  chip, a labelled `role="group"` container, motion-reduce-safe transitions,
  and the `FilterToggleHref(basePath, params, key, value)` builder — set or
  remove one param while preserving siblings, URL-escaped by construction,
  never mutating the caller's values. 2 goldens + render/href-builder tests
  (TODO_LIST #391; plan C3).
- **`display.StatusDot` + `display.LivePill` — status indicators.** The
  colored-dot family from three consumers' hand-rolled staleness/live pills
  (dnsblockd's connection states are the canonical shape): `StatusDot` is a
  10px dot with five semantic tones (`StatusTone`:
  neutral/success/warning/danger/info), an optional radiating pulse ring
  (Tailwind `animate-ping` with a motion-reduce fallback), and an optional
  sr-only `Label` — a dot that is the only status indicator must be
  announced; without a Label the dot is decorative (`aria-hidden`).
  `LivePill` is the dot+text pill ("Live", "Reconnecting…", "Paused").
  Unknown tones degrade to neutral. 6 goldens + render/tone/enum tests
  (TODO_LIST #392; plan C4).
- **`display.DataState` — the honesty ladder for data regions.** Four rungs
  from one component: `Content` (the zero value — renders children), `Empty`,
  `Unavailable` (query failed / retrying), and `Disabled` (feature off) —
  composing `EmptyState` with per-state default icons (`inbox`,
  `exclamation-triangle`, `no-symbol`; `Icon` overrides). Per-state copy
  lives on the props (`Title`/`Description`) because the honesty contract is
  per-card truth; unknown states fall back to content. Extracted from
  dnsblockd's per-card ladders (9 accepted-duplication markers across 4 view
  files). 4 goldens + render/enum tests (TODO_LIST #393; plan C5).
- **`forms.FilterBar` — horizontal auto-submit filter row.** The converged
  shape behind DiscordSync's `filterForm` (9 list pages) and dnsblockd's
  filter rows: a GET form whose child selects/checkboxes re-submit on
  change (the composite `from:find` trigger encodes the recipe's checkbox
  footgun), with a Reset link, a `<noscript>` Apply button for non-JS
  browsers, an htmx loading indicator, optional sticky top-bar shell, and
  URL pushing for shareable filtered views (`NoPushURL` opts out).
  Dual-transport via `Wire` (change event + form encoding defaults; the
  consumer's action is never mutated). Children are plain controls
  (`Select`, `Checkbox`, hidden inputs) — self-wiring children like
  `FilterInput` would nest forms. 7 HTML goldens + browser e2e proving
  auto-submit under BOTH transports (TODO_LIST #390; plan C2/C2T).
- **ADR-0045: CSS class delivery decided.** Module consumers get a
  release-generated class inventory (`templates/templ-components-classes.txt`,
  freshness-guarded, generated across all 7 modules by `release.sh`) as the
  blessed scan source — three adoption lines, environment- and
  toolchain-independent. Tracked-source `@source` stays blessed for
  monorepos; compiled whole-library CSS is rejected. Deciding evidence: of
  the three hand-rolled consumer mechanisms, the default-looking one
  (DiscordSync's vendor-dir `@source`) is inert under Tailwind v4.3 — v4.3
  never scans paths ignored by `.gitignore`, and their `vendor/` is gitignored — so
  their library utilities ride a stale compiled artifact. Implementation is
  T2 (TODO_LIST #399).
- **`layout.MetaRefresh` — zero-JS reload/redirect.** `<meta
  http-equiv="refresh">` helper following the `Script`/`Stylesheet` shape:
  reload the same page (`MetaRefresh(30, "")`) or navigate after a delay
  (`MetaRefresh(5, "/login?retry=1")`) without JavaScript — the
  retry/stale-session pattern (dnsblockd's login guard + allow-list retry
  pages). Negative delays clamp to 0. Tests + goldens.
- **`display.CodeBlock` — copyable code display.** Two variants from two
  verified demand signals (mr-sync's `commandLine` command row, DiscordSync's
  `copyIDRow` detail-page ID row): `CodeBlockBlock` (default) renders a
  `figure` with an optional language/label header and a scrollable
  `pre`/`code` body; `CodeBlockCompactID` renders the inline monospace
  "copy this ID" row. Both compose the existing `CopyButton` (CSP-safe
  singleton script, nonce-threaded; `NoCopy: true` opts out). Code is
  HTML-escaped by templ; unknown variants fall back to block. Golden sweep
  (7 baselines) + render/behavior tests (TODO_LIST #389; plan C1/C1T).
- **`utils/format` — display formatting helpers.** Six pure functions for
  dashboards, tables, and detail views, extracted from three consumers'
  hand-rolled helpers (extraction analysis 2026-10-10): `format.Bytes`
  (IEC units, `"1.5 KiB"`/`"42 MiB"`), `format.CompactDuration` (operator
  style `"42s"`/`"1m30s"`/`"12h30m"` — Go units without `Duration.String`'s
  trailing-zero padding), `format.ClockDuration` (`"3:45"`/`"1:02:03"`/
  `"2d 5h"`), `format.Percent` (0–1 ratio → `"87.3%"`; NaN/Inf degrade to
  `"—"`), `format.StringOrDash` (empty → `"—"`), and `format.CompactCount`
  (`"999"`/`"1.2k"`/`"3.4M"`/`"7.8T"`). Zero dependencies, graceful on
  zero/negative/NaN/overflow inputs — table-driven tests + benchmarks
  (~40–90ns/op).
- **ADR-0044: semantic accent tokens decided.** The library's 212 hardcoded
  `blue-*` accent sites (shades 50–900) will move to a dedicated
  `--color-accent-*` family defined in `templates/custom.css` (literal-blue
  defaults — independence by construction). Two-phase plan: Phase 1 (v1.x,
  non-breaking) completes the ADR-0008 semantic alias layer + documents the
  scoped-bridge recipe; Phase 2 (v2.0, implementation T1) swaps component
  classes so consumers delete their CSS override bridges (three of four
  audited consumers ship one — DiscordSync's `input.css:184` admits it
  verbatim). Token-ready rule effective now: no new hardcoded `blue-*`
  accent sites in new components.
- **`display.CommandPalette` — the ⌘K command palette.** A CSP-safe
  `<dialog>`-based palette (native focus trap, Escape, top layer, backdrop)
  with a search input that filters server-rendered groups client-side:
  non-matching rows hide, empty groups collapse, and an empty-state message
  appears when nothing matches. Items select via links (`CommandItem.Href`)
  or wire actions (`CommandItem.Wire` — htmx or Datastar through one
  `wire.Action`), with full keyboard support (arrow keys move the highlighted
  option via `aria-activedescendant`, Enter selects, Cmd/Ctrl+K opens when
  `Hotkey` is set). The only F109 flip from the 2026-10-08 demand re-check:
  shadcn-templ ships Command and two named internal consumers exist (website
  docs search, demo MPA navigation). Golden sweep + wire/structure tests +
  browser e2e for both selection flows (TODO_LIST #382).

- **`/llms.txt` — the site's machine-readable index for AI agents.** The
  lean llmstxt.org shape (H1, blockquote summary with the canonical counts,
  one link per docs page) generated from the same parsed docs metadata as
  the search index, so titles and URLs can never drift between the two.
  Linked from the site footer; pinned by `assertLLMS` in the site-build
  integrity test and a `build.LLMSIndex` fixture test. shadcn-templ markets
  "AI-Ready"; ours used to 404 (verified 2026-10-08, TODO_LIST #375).

- **Semantic token layer completed, shade-for-shade (ADR-0044 Phase 1).**
  `templates/templ-components-theme.css` now covers the FULL 50–950 ramp for
  primary/danger/success/warning (plus `yellow-*` bound to warning — badge
  tints use yellow, feedback uses amber), so a consumer override reaches
  every tint shade the library emits, not just 500/600/700. The rewrite also
  fixes a latent custom-property cycle: defaults are now Tailwind palette
  LITERALS instead of `var(--color-blue-600)` references, so an unmodified
  import renders identically to stock Tailwind and consumer palette remaps
  cannot leak through the tokens (verified by compiled-probe: override
  `--color-tc-primary-600` → `bg-blue-600` resolves through the rebind).
  New `docs/recipes/scoped-theme-bridge.md` documents the attribute-selector
  bridge pattern (what DiscordSync/dnsblockd/nsfw ship today), its failure
  modes, and the escape hatches. The v2 accent class swap stays gated
  (ADR-0039).

- **Class inventory file for module consumers (ADR-0045).** The library now
  ships `templates/templ-components-classes.txt` — a generated concatenation
  of every class-bearing source across all 7 modules. Consumers copy it next
  to their CSS entry and `@source "./templ-components-classes.txt"`; no more
  per-project vendor-`@source` machinery (silently inert under Tailwind v4.3
  whenever `vendor/` is gitignored), no module-cache paths in CSS, no
  per-consumer generators. Regenerated by `scripts/gen-class-inventory.sh`
  (wired into release.sh) and byte-guarded by
  `utils.TestClassInventoryFreshness` so it can never lag a release. The
  Tailwind adoption guide now leads with the three-line adoption; the `tc
  init` starter CSS no longer suggests the fragile vendor line.

### Fixed

- **Command palette input has an accessible name.** The palette's
  combobox search field carried placeholder text but neither a
  `label` nor an `aria-label`, so screen readers announced an unnamed
  input (caught by DiscordSync's form-label audit after adopting the
  palette). The input now renders `aria-label` mirroring the
  placeholder.

- **`tc add` scaffolder no longer ships stale generated files.** The
  scaffolder's embedded source mirror (`cmd/tc/_sources`) is for `.templ` +
  `*_types.go` sources only, but an external build tool kept regenerating the
  mirrored `.templ` copies in place and auto-committing the generated results
  (112 stray `*_templ.go` files in one snapshot, breaking every `cmd/tc`
  test via FileName-path drift). The mirror now bans generated files three
  ways: `.gitignore` refuses to stage them, the pre-commit mirror guard
  removes them in `--fix` mode, and a new `cmd/tc` test
  (`TestSourcesMirrorExcludesGenerated`) fails CI if any ever land. Also
  dropped the stale `ignore dist` directive from the website module (its
  build output contains no Go packages, and the directive tripped go.mod
  hygiene checks in clean checkouts).
- **SegmentBar legend + CodeBlock compact-ID color contrast (axe serious).**
  The 12px legend percents and the compact-ID code span used
  `text-gray-400 dark:text-gray-500` — 2.52:1 on white, below WCAG AA 4.5:1.
  Both now use the sanctioned `text-gray-500 dark:text-gray-400` pairing
  (4.73:1); caught by the axe sweep on the new `/display` sections.
- **Website footer reflow at 320px (WCAG 1.4.10).** The footer links row
  (`Documentation · GitHub · pkg.go.dev · llms.txt`) could not wrap and poked
  8px past a 320px viewport — the zoom-reflow audit's first site-tier catch.
  Both footer rows now `flex-wrap` centered on narrow screens.
- **Ghost icon constants render their canonical glyph.** `icons.ArrowPath`,
  `icons.Bars3`, and `icons.HandThumbUp` were exported `Name` constants with no
  `iconPathData` entry — passing one to `icons.Icon()` silently rendered the
  Question-mark fallback. The new `iconAliases` table points each duplicate-name
  constant at its canonical entry (`ArrowPath→Refresh`, `Bars3→Menu`,
  `HandThumbUp→ThumbUp`, plus `MapPin→Location` to complete the set), and
  `TestAllExportedNameConstsHavePathDataOrAreSpecial` fails any future exported
  const that lacks path data, an alias, or special status — the silent-wrong-glyph
  class is closed (TODO_LIST #371).

## [1.21.0] — 2026-10-08

### Added

- **`docs/comparison.md` — head-to-head comparison against the templ UI
  ecosystem.** Compares templ-components with shadcn-templ (fka templUI),
  goshipit, and the official templ examples: distribution models, component
  breadth, JS/CSP architecture, testing depth, and an honest "where each
  wins" section. All external facts date-stamped (verified 2026-10-08);
  linked from the README comparison table and the website's Related
  Projects page.

- **Documented the children/render-context limitation on `Grid`.** Grid
  receives its cells through templ's children slot, so rendering the
  component into a plain writer from Go (`Component.Render(ctx, &buf)`
  outside a templ tree) emits the shell with empty cells — valid HTML,
  silently missing content. The doc comment now says so and points at the
  fix (route the items through a templ template); the note covers every
  children-carrying component (issue #21).

- **`PageProps.HTMLDataAttrs` — root-level attributes on `<html>`.**
  Mirrors `BodyDataAttrs` for the root element: consumers integrating
  libraries that read configuration off `document.documentElement`
  (Datastar's opt-in `data-nonce` CSP mode, root feature flags) no longer
  fork `Base` or ship a boot-script workaround. Zero value renders
  byte-identical output (issue #18).

- **Release guard: zero-commit pseudo-version requires fail the cut.**
  `assert_release_tree` (release.sh step 8b) now rejects any go.mod that pins
  a templ-components sibling at `v…-00010101000000-000000000000` — the
  replace-generated placeholder that made the v1.20.0 tag unconsumable from
  the module proxy (issue #27). The bare `v0.0.0` placeholder used by
  internal-only consumers stays exempt; fixture cases pin all three shapes.

- **Nonce omit-empty rule.** Inline-script components no longer render
  `nonce=""` when no nonce is provided — the attribute is omitted entirely
  (`utils.ScriptAttrs`). An empty nonce was worse than useless: strict-CSP
  browsers reject such scripts anyway, and the empty attribute made that
  silent failure invisible. Pinned by the new integration sweep
  `TestNoEmptyNonceAttribute` (renders every script-emitting component with
  an unset nonce; mirrored against `TestAllInlineScriptsHaveNonce`). The two
  helpers that implement the rule are `utils.ScriptAttrs` (attribute map for
  hand-rolled tags) and `utils.ScriptComponent` (whole-script writer, below)
  — use them instead of re-rolling the branch.
  Migration: if your consumer test suite asserted the literal `nonce=""`
  string in rendered output, update it to assert the `<script` tag itself —
  the visible HTML diff is scripts no longer carrying the dead attribute.
- **`utils.ScriptComponent` — the canonical CSP-safe script writer.** One
  helper owns the omit-empty nonce rule, nonce escaping, and error wrapping
  for every component singleton script; `display` (10 writers),
  `charts/echarts` (2), `htmx` ViewTransitions, and `forms` (TagsInput,
  DirtyGuard) all render through it — the fold completed the unification
  (the layout self-hosted HTMX runtime injection is the documented exception:
  framework-runtime, not a singleton script), with goldens regenerated for
  the whitespace-only output changes.
- **TagsInput follows the omit-empty contract.** The tags-input script now
  always renders — with the nonce attribute omitted when none is provided —
  so non-CSP consumers get a working component instead of silent no-JS
  markup; nonce-carrying renders are byte-identical to before.
- **Demo `/errors/playground` exercises the full `ErrorPage` surface.**
  Query params now drive the card width (`MaxWidth`, clamped through
  `ErrorMaxWidthIsValid`, unknown → XL), `CopyCode` is always on (the
  clipboard button renders whenever a code is supplied), and every render
  carries the typed `WayOutAction` back to the error-pages component demo.
  `TestErrorRoutesPlaygroundPinsQueryWiring` pins the query contract.

### Changed

- **Canonical repo-root FileName paths in generated echarts + datastar
  templates.** `charts/echarts/echarts_templ.go` and
  `datastar/indicator_templ.go` carried module-dir-relative `templ.Error`
  FileName paths; regenerated with the pinned v0.3.1020 generator from the
  repo root so the tree matches a fresh root-level `templ generate`
  byte-for-byte (internal; no rendered-output change).

- **visualtest migrated to chromedp v0.20.1 (generic `Action[T]` API) +
  cdproto v0.157.9.** The dependency bump had broken the test module's
  compile (BuildFlow loop-detected 6 failed `go-mod-update` runs); ~40 test
  files now use the typed API — `chromedp.Do` for void chains, typed
  `Evaluate[T]` with new `evalInto`/`evalExprInto`/`evalVoid` helpers,
  `FullScreenshot(quality)` byte captures, `RunResponse` for navigation
  status, and `cdp.Call` for raw protocol commands (emulation, input,
  browser permissions). Public test helpers keep their signatures; no
  component code changed and the full visual suite (goldens, e2e, axe
  sweep) passes unchanged.

- **Tailwind v4 canonical forms across the library (v4.3.3 audit execution).**
  All positional insets migrated from the v4.2-deprecated `start-*`/`end-*`
  aliases to canonical `inset-s-*`/`inset-e-*` (11 sites: toast container,
  toggle thumb, input-group + 404-search addons, hover-card start/end positions,
  avatar status dots, carousel arrows — probe-verified output-identical).
  Gradients renamed `bg-gradient-to-*` → `bg-linear-to-*` (404 numeral, website
  hero). `forms.Textarea` `AutoGrow` now emits stock utilities
  (`field-sizing-content min-h-10 max-h-80`) instead of the custom `.tc-auto-grow`
  class; the carousel track uses stock `scrollbar-none` instead of
  `.tc-no-scrollbar`; the dead `.tc-snap-*` helpers are deleted. Every palette
  color in `templates/custom.css` now references `var(--color-*)` (+ Tailwind's
  `--alpha()` for translucent overlays) so consumer `@theme` overrides re-skin
  dialogs, selects, kanban indicators, and validation borders. Demo
  Dockerfile + website CI pin `tailwindcss@4.3.3` to match the nix dev shell.
  Guards: `TestCustomCSSThemeTokens` (zero raw palette literals),
  `TestRTLLogicalProperties` now bans the deprecated `start-`/`end-` forms,
  `scripts/check-html-report-classes.sh` verifies research-report class
  coverage.

- **`wire.Action` trigger modifiers now require an event trigger in BOTH
  dialects.** A Datastar action with `DebounceMS`/`ThrottleMS` but no event
  trigger used to render orphan `__debounce`/`__throttle` modifiers while
  htmx rendered nothing — the dialects disagreed and the Datastar output
  was runtime-inert. Orphan modifiers are now dropped (`PreventDefault`
  still attaches). Pinned by `TestTriggerModifiersRequireAnEventTrigger`
  (4 cases × both dialects) plus `TestEveryActionFieldHasADialectContract`,
  a reflection drift-guard that fails when a new `Action` field ships
  without a declared dialect contract.

### Fixed

- **RTL keyboard navigation resolved direction from `<html>` only.** Menu
  keyboard nav (Dropdown/ContextMenu), Tabs, and Carousel now resolve the
  direction from the nearest `[dir]` ancestor (document root as fallback), so
  RTL widgets embedded in LTR pages — and the inverse — map
  ArrowLeft/ArrowRight correctly. Markup and API unchanged; regression-pinned
  by `display.TestRTLDirectionReadsAreSubtreeScoped`. Pattern comparison vs
  shadcn-templ's DirectionProvider:
  `docs/research/direction-context-propagation.md`.

- **AppShell `Footer` now pins to the viewport bottom at every breakpoint.**
  The footer slot's `mt-auto` only worked at the grid breakpoint (lg+):
  below it the shell was a plain block, the content column never stretched,
  and short pages left the footer floating mid-screen. The shell wrapper is
  now a full-height flex column (`flex flex-col min-h-dvh`) with a
  `flex-1` content column at every width — the grid still takes over at the
  hamburger breakpoint (flex properties are inert on grid items), so
  desktop rendering is unchanged. The demo now rides this slot instead of
  nesting its provenance footer inside the content.

- **Kanban demo: each transport board gets its own full-width row.** The
  two demo boards (htmx + Datastar) sat side by side in half-width panels,
  cramming each 4-column board into heavy horizontal scrolling with
  cramped drag targets. Stacked full width, all columns are visible and
  the two transports read as clearly labeled, directly comparable rows.

- **README fact drift: competitor table, datastar count, package/test
  numbers.** The comparison table still described templUI as a separate
  current project using Alpine.js — templUI was renamed and reworked into
  shadcn-templ (vanilla JS, ~64 components + 27 blocks); the table now
  compares against shadcn-templ and a verified goshipit (52 components,
  DaisyUI + HTMX). The `datastar` catalog heading said 4 components after
  ADR-0042 grew the package to 6; "Packages 18" is now 20 (7 Go modules);
  the test counts now match measurement, scoped to the library modules the
  way the site's own `excludedModules` defines it (~1,600 test functions +
  ~1,650 subtests, website/visualtest tooling excluded). The website's
  Related Projects page carried the same stale
  templUI row and now points at the comparison doc.

- **Website sold the wrong counts: 125 components / 105 icons / 22 form
  components.** `build.CountStats` scanned `recipes` (compositions, counted
  separately everywhere else) and omitted `charts/echarts`, landing on 125
  while README, FEATURES, the demo hero, and the drift guard all pin 123;
  its icon counter read `icon_names.go` constants instead of renderable
  path data, selling 105 icons (3 of which — `ArrowPath`, `Bars3`,
  `HandThumbUp` — are ghost constants with no path data; TODO_LIST #371)
  against the canonical 102. Both counters now mirror
  `utils.TestDocsCountDrift`'s definitions (123 components across the 9
  primitive packages incl. charts/echarts; 101 path entries + Spinner), and
  the UseCases card says 23 form components. Site goldens re-baselined.

- **`Toggle`'s thumb (circle) actually slides when checked — with RTL-correct
  motion.** The translate class (`peer-checked:translate-x-N`) was rendered on
  the thumb span, nested INSIDE the track span — but Tailwind's
  `peer-checked` variant compiles to a sibling selector
  (`:is(:where(.peer):checked ~ *)`), so it never matched and the circle
  never moved (the track still turned blue, masking the bug in color-only
  checks). The checked thumb now rides the track via the Tailwind v4 child
  variant (`peer-checked:*:inset-s-N`, 4.5/5.5/6.5 by size — same LTR rest
  positions) animated with `transition-[inset-inline-start]`, which moves it
  logically so `dir="rtl"` mirrors the motion instead of pushing the thumb off
  the track's edge. Same failure class as `Rating`'s documented trap
  (peer-checked classes on nested elements never resolve);
  `TestToggleEmitsCompletePeerCheckedClasses` pins the complete literals and
  bans the bare form; the HTML + pixel goldens that had captured the broken
  state are re-baselined.
- **`tc init` scaffold compiles out of the box.** The starter `app.css`
  imported `./templ-components-theme.css`, a file `tc init` never copied —
  every scaffolded project failed its first Tailwind compile until the
  missing file was hand-copied from the library's `templates/` directory
  (broken since the v2.0 "semantic aliases included by default" flip).
  `tc init` now scaffolds all three files (`app.css`, `custom.css`,
  `templ-components-theme.css`), the starter stays a byte-mirror of
  `templates/` as the sync guard demands, and the copy instructions say
  "all three" instead of "both". Only the true compiled-artifact zombies
  (`styles.css`, `*.out.css`) remain banned from the starter.
- **Stale pre-1.27 build-flag docs corrected.** README's build callout and
  requirements, `docs/cli.md`, and the website installation guide still told
  consumers to set `GOEXPERIMENT=jsonv2` "until Go 1.27" — the floor moved
  to 1.27 in the 2026-10-05 sweep and json/v2 is stable there, so the flag
  is documented as older-toolchain-only. ADR-0013's retirement consequence
  gained a realized-dated note.
- **Go 1.27 sweep fallout.** After the module `go` directives moved to
  1.27.0, the website goldens (`sales.golden`, `docs-layout.golden`) and
  their fixture strings were regenerated, and the docs now state the real
  floor: `docs/invariants.md`, `docs/version-support.md`, the website
  invariants/version-support pages, and the installation guide's
  `encoding/json/v2` passage (stable without the experiment flag on
  Go 1.27+, still gated on 1.26.x).
- **The CSP nonce sweep covers `forms.TagsInput`.** TagsInput ships a
  singleton script but was missing from
  `TestAllInlineScriptsHaveNonce`'s "every inline-script component" render
  set (found twice, documented in TODO #332).
- **Site content convention documented.** `website/internal/pages/doc.go`
  carries the package contract (markdown vs templ decision rule, sidebar
  registration, derived counts, CSP `--update-csp` rule, absolute-link
  rule) and `website/README.md` sums it up with build/test commands.
- **Website error-pages guide + library recipe document the recovery
  surface.** The guide gained "Recovery actions and the code chip"
  (`WayOutAction`, `SecondaryWayOut`, `CopyCode`, `MaxWidth`, auto-Retry)
  and a "Try it live" pointer to the playground;
  `docs/recipes/error-pages.md` documents the same props with the
  empty-href-equals-history-back rule and the
  `applyRetrySuggestion` behavior (explicit caller way outs always win).
- **New guards: code-chip escaping, demo nonce sweep, demo hero count.**
  `TestErrorCodeChipEscaping` pins that every `Code` interpolation site
  (text, `data-tc-copy`, `aria-label`) renders entity-escaped — the
  playground feeds user-typed query params straight into the chip.
  `TestNoEmptyNonceAcrossDemoPages` sweeps all 28 rendered demo routes for
  the `nonce=""` dead-script class (the 2026-10-01 outage shape) as a real
  test instead of AGENTS prose. `TestDocsCountDrift` now also pins the demo
  hero's `componentCount` constant against the real exported-component
  count.
- **Datastar `PolledRegion` with an `AriaLabel` renders `role="region"`.**
  `aria-label` on a roleless generic `div` is invalid ARIA (the same class
  the HTML-validation gate fixed for KanbanBoard, Scrollback, and Carousel);
  the labelled polled region now exposes a proper region landmark. The
  change rode into a daemon commit unrecorded; it is pinned by
  `TestPolledRegionA11y` now.
- **Every published sub-module carries the MIT LICENSE.** The Go module
  proxy serves each module's subdirectory without the parent `LICENSE`, so
  `utils`, `icons`, `errorpage`, `charts/echarts`, `datastar`, and `htmx`
  reported Unknown licenses on pkg.go.dev and in every `go-licenses`
  consumer scan. Each published module root now has the root MIT text.

## [1.20.1] — 2026-10-05

## Fixed

- Root `go.mod` no longer pins `charts/echarts`, `errorpage`, `datastar`, `htmx` at zero pseudo-versions (`v1.20.0-00010101000000-000000000000`). Consumers ignore the local `replace` directives, so any full module-graph load (`go mod tidy` / `go mod download`) failed with `invalid version: unknown revision` — this broke every downstream hermetic build (e.g. go-taskqueue's Nix go-modules FOD) immediately after the v1.20.0 release.

## [1.20.0] — 2026-10-05

### Added

- **Datastar `PolledRegion` — the interval-polling twin of htmx's.**
  `data-on-interval__duration.<n>` with the shared `NormalizedInterval`
  guard (minutes/hours become seconds — both runtimes misparse `5m` as 5 ms),
  empty-URL inert, optional timestamp, `aria-live` politeness — the same
  props shape as `htmx.PolledRegion` so swapping dialects is a one-line
  change. Browser-proven by `visualtest/datastar_polled_region_e2e_test.go`.
- **Datastar `LoadingButton` — the busy-state label twin of htmx's.** Driven
  by the runtime's `data-indicator` signal + `data-show` swap: zero
  component JS, empty signal degrades inert. Composes with
  `datastar.Indicator`. Browser-proven by
  `visualtest/datastar_loading_button_e2e_test.go`.
- **Typed trigger language (ADR-0043): `wire.Action.Interval`, `Reveal`,
  `ThrottleMS`, `PreventDefault`.** Polling, viewport-reveal lazy-load,
  rate-limiting, and anchor-safe click prevention are now ONE spec rendered
  for both dialects — htmx `every <n>`/`revealed`/`intersect …`/`throttle:<n>ms`
  trigger tokens, Datastar `data-on-interval__duration.<n>` /
  `data-on-intersect[…modifiers]` / `__throttle.<n>ms` / `__prevent` — all
  bundle-decoded from the pinned v0.6.1 runtime. An interval/reveal-only
  Action stays a pure poller (no click trigger is added); `Reveal.Exit` is
  Datastar-only (htmx degrades to the entry trigger, documented); `Reveal`
  zero value fires once (htmx `revealed` = intersect once).
- **`display.Tabs` `Wire` — server-side tab switching (ADR-0036).** Each tab
  link carries the wired action with the URL's `{tab}` placeholder
  substituted (the Calendar MonthNav URL-template convention); htmx
  self-replaces the container with `outerHTML settle:0s` (the re-bind-window
  rationale proven on the Calendar arrows), Datastar targets via response
  headers or id-matching; an empty `Wire.Target` defaults to the container's
  own `#ID`; the anchor hash-hrefs stay as the no-JS fallback (the clone
  sets `PreventDefault`); `ClientSide` is ignored when wired — one switching
  model at a time. Both-dialect rendering tests + non-mutation pin + wired
  goldens; `SimpleNav` inherits wired links through the shared
  `NavLinkProps` (golden-pinned both dialects).
- **Per-patch View Transitions under Datastar:
  `wire.PatchTarget.UseViewTransitions`.** `wire.Handler` stamps
  `Datastar-Use-View-Transition: true` (bundle-decoded: the kebab-cased
  `useViewTransition` dataline read from the response header; the patch
  handler wraps the patch in `document.startViewTransition`). Patch-scoped
  by design — the deliberate contrast to htmx's global
  `htmx.ViewTransitions` flag.
- **`navigation.LoadMore` migrates to the typed trigger language.** The
  wired path now expresses self-replacement via `Action.Swap =
  PatchModeOuter` (rendered by the wire contract; the raw `hx-swap` hand
  render is gone) and `InfiniteScroll` via the typed `Reveal` — which means
  infinite scroll WORKS under Datastar now (`data-on-intersect__once`)
  instead of being silently ignored (the old "cannot express it" limitation
  is obsolete as of ADR-0043). The htmx path renders the same `revealed`
  shorthand as before; the raw (unwired) path is unchanged.
- **`wire` constructors and fluent builders: `wire.Get/Post/Put/Patch/Delete(url)`
  plus `With*` chainers** (`WithTransport/Event/Method/Target/Selector/Swap/
  ContentType/Debounce/Throttle/Interval/Reveal/PreventDefault`) and the
  shared host-default applier `WithFormDefaults(event)`. All value-receiver
  copy-returning — a consumer's `*Action` is never mutated (pinned by
  `TestBuildersReturnCopiesNeverMutate`) — and chains read left to right:
  `wire.Post("/api/save").WithTarget("#out").WithDebounce(300)`. Component
  packages dropped their per-package default-application copies
  (`forms.formWireAttributes` → shared `wireHosted`).
- **Dual-transport swap mode: `wire.Action.Swap` (htmx-side), with the
  Datastar merge mode owned by the response.** `Swap` reuses the server-side
  `PatchMode` vocabulary so one word describes the client request style
  (htmx `hx-swap`) and `wire.PatchTarget.Mode` (the response-header mode the
  Datastar runtime obeys). htmx renders `hx-swap`
  (`innerHTML`/`outerHTML`/`afterbegin`/…); under Datastar `Swap` renders
  nothing — the pinned runtime reads the merge mode EXCLUSIVELY from the
  `datastar-mode` response header (see the correction below). The zero value
  renders nothing (both dialects default to inner); `PatchModeRemove` joins
  the enum (the pinned runtime ships 8 modes, not 7). `display.KanbanBoard`
  expresses its self-replacement through `Swap` instead of a hand-rolled
  `hx-swap`. See ADR-0038 (third extension, corrected annotation).
- **The demo is a multi-page app at `https://templcomponents.lars.software/demo`.**
  The old single-page showcase (13 sections stacked into one ~29k-px scroll)
  is now one page per package behind a shared application shell — the demo
  dogfoods `layout.AppShell` + `navigation.SidebarNav` (desktop sidebar with
  section groups, `MobileMenu` below `lg`) + `display.PageHeader`. Routes:
  `/demo/` (filterable page directory), `/demo/{layout,display,feedback,forms,
  navigation,icons,htmx,datastar,wire,kanban,echarts,recipes,users,error-pages}`,
  plus the standalone recipe screens and error routes. Firebase Hosting now
  proxies `/demo/**` to the `templcomponents-demo` Cloud Run service
  (`website/firebase.json` rewrites), and the demo dual-mounts every route
  under `/demo` (raw run.app URLs keep working). The demo serves its own
  nonce-based CSP (jsDelivr for the ECharts/Datastar SDK scripts, Google
  Fonts, ui-avatars.com placeholders) — mirrored as a `/demo/**` header
  override in firebase.json so a proxy-applied site CSP cannot intersect it
  away. The website's "Live Demo" links (hero, 404) and the README link bar
  point at the new canonical URL. The CI post-deploy smoke now probes the
  canonical surface (`/demo`, `/demo/`, `/demo/display` status codes, shell
  marker, CSP nonce survival through the rewrite) instead of only the raw
  run.app `/health` endpoint.
- **New recipe: Bounding Unbounded Tables (`docs/recipes/bounding-tables.md`).**
  The decision tree for "table renders every row": cap + `ListNote`
  truncation notice (the default choice), `Pagination` for bounded sets, or
  `LoadMore` + `ListNoteRange` for cursor batches — never an unbounded DOM.
  Written from the go-cqrs-lite docserver deep-dive's open finding (four
  catalog tables with "no cap, note, or pagination — ListNote and Pagination
  sit unused"). Registered in the recipe index + skill.
- **`ListNote` `ListNoteRange` variant — cursor-paginated "Showing X–Y of Z."**
  The truncated and count-only variants both miss position semantics: X–Y is
  the 1-based span on the current page (`RangeFrom`/`RangeTo`), Z is the match
  count (`Total`). Always renders (a cursor journal has no "everything fits"
  signal — "Showing 193–216 of 237." on the last page is the honest
  seen-it-all hint); a non-positive range degrades to the count message.
  Closes the cqrs-htmx round-10 ask (`paginationInfo` there was the hand-rolled
  shape).
- **`PageHeader` `TitleComponent`/`SubtitleComponent` — templ components inside
  the heading.** Dashboards routinely need code elements, badges, and copy
  buttons inside the page title; 8 of 11 cqrs-htmx dashboardui page headers
  could not adopt while Title was string-only. A set component takes
  precedence over the string field, and the `<h1>`/`<p>` shells stay so the
  heading semantics never change. Closes the cqrs-htmx round-12 ask.
- **`CopyButton` `LabelClass` — a color-override hook for the label span.**
  Re-colored table ancestors still fought the fixed
  `text-gray-700 dark:text-gray-200` in edge themes; a non-empty `LabelClass`
  now replaces the span's color classes entirely (a `var(--…)`-based pair or
  any light+dark utility set), while `[data-tc-copy-text]` remains the
  attribute-level escape hatch for full restyling. Closes the cqrs-htmx
  round-10 ask.
- **`TestInlineStyleCompliance` — a guard pinning the library's inline `style=`
  CSP exemptions to the documented set** (`AppShell`'s `--tc-sidebar-w`;
  `BarChart`/`Heatmap`/`ProgressBar`/`LoadingOverlay` runtime widths/heights).
  A new component can no longer add an inline `style=` silently — the guard
  fails naming the file, and a stale allowlist entry is pruned. Paired with two
  additions to `docs/tailwind-v4-adoption-guide.md`: a "Runtime-assembled
  classes need a safelist" section (why `GridColsAutoFit`'s concatenated class
  is invisible to Tailwind's scanner, and the `@source inline(...)` fix) and a
  CSP FAQ caveat naming the components that emit inline styles.
- **Cross-consumer analysis (`nsfw-classifier`, `dnsblockd`, `cqrs-htmx`,
  all v1.19.4) harvested into `TODO_LIST.md`** — six verified follow-ups
  (#322–#327: a status→family helper, `AppShell` inline-var → class,
  `GridColsAutoFit` safelist/static-class, `Table.BodyID`, the `ErrorHandler`
  wrapper gap, and the inline-style guard). See
  `docs/status/2026-10-01_04-28_consumer-usage-analysis-templ-components-status.md`.

### Fixed

- **`datastar.PolledRegion`: a labeled region is now a landmark.** Setting
  `AriaLabel` emitted `aria-label` on a roleless `<div>` — invalid per the
  HTML spec (labels on generic containers are ignored by assistive tech)
  and flagged by the HTML-validation gate once the toolchain red stopped
  masking it. A labeled region now also carries `role="region"`
  (navigable landmark); unlabeled renders are byte-identical.

- **MAJOR CORRECTION (browser-proven): the pinned Datastar runtime ignores
  ALL client fetch options for patch targeting and merge mode —
  `wire.Action` no longer claims otherwise.** The earlier claim that
  `{selector: '…'}` targets patches and `{mode: '…'}` sets the merge style
  was a string-level misdecode of the pinned bundle: a full decode plus a
  live-Chromium probe (`TestWireE2ESwapModes`) showed the response handler's
  "options override headers" branch is dead code and the options destructure
  contains no `mode` at all — patch target and mode come EXCLUSIVELY from
  the `datastar-selector`/`datastar-mode` response headers (or SSE
  datalines). Consequences shipped in the same commit: `Action.Swap` and
  `Action.Selector` render htmx-side/ form-encoding-only respectively
  (godocs rewritten); `wire.Handler(PatchTarget)` is the only Datastar
  targeting surface (unchanged); the demo busy card was silently broken by
  the old belief (its Datastar button patched nothing) and now uses response
  headers, browser-proven by
  `TestDemoWireBusyCardBothTransports`; seven doc surfaces corrected
  (transport-wiring guide, runtime facts, ADR-0038/0042, FEATURES, AGENTS,
  skill, website docs). No in-repo consumer relied on the old behavior
  because it never worked — code that "looked right" was inert. Semantics
  are unchanged for everyone using `wire.Handler` as documented.
- **Datastar fetch options were emitted as separate objects and silently
  dropped after the first.** The pinned runtime's action dispatcher reads
  exactly ONE options argument, so `wire.Action` rendering `{selector: …}` and
  `{contentType: 'form'}` as two objects lost form encoding whenever a
  `Selector` was also set. All fetch options (selector, contentType) now
  merge into one object literal — bundle-verified, pinned by new swap/option
  tests and the extended `FuzzAction`.
- **Demo CSP regression: the MPA rewrite dropped the explicit nonce pass and
  shipped 50 component scripts with `nonce=""` — dead JS site-wide under the
  demo's CSP.** CopyButton (every page via the sidebar footer + code
  snippets), the Kanban move/drag JS, Tooltip/Popover/ContextMenu menu-nav
  scripts, Image fallback, DirtyGuard, HTMX GlobalErrorHandling, and the
  dismissible Alert/Toast scripts were all silently blocked by the
  `nonce-demo-nonce` CSP since the MPA deploy. Every demo content builder now
  passes `demoNonceConst` explicitly (13 call sites), verified by a page
  sweep asserting zero empty-nonce scripts across all 16 demo routes.
- **Color-contrast fixes surfaced by the demo's expanded axe sweep (fix
  forward, per the a11y gate policy).** Splitting the demo into per-package
  pages ended the old single-page contrast waiver and audited each page at
  the strict standard: `KanbanBoard` empty-column placeholder and `Scrollback`
  timestamps move from `text-gray-400` to `text-gray-600`/`text-gray-500`
  (light) — the old shade measured 2.4–2.5:1; `CountBadge` red badge uses
  `bg-red-600` in light mode (white digits now 4.8:1); error-page cause rows
  and labels darken on tinted cards; `InlineSuccess` and the outline Warning/
  Success buttons use `text-green-700`/`text-amber-700` in light mode
  (3.2:1 → 5:1); the `Nav` `Footer` bottom bar follows the standard
  `text-gray-500 dark:text-gray-400` muted pair. Also from the sweep's first
  strict pass: the demo shell footer's Documentation/GitHub links get the
  `p-1.5 -m-1.5` hit-box pattern (24px touch target, layout unchanged), the
  carousel emerald slide darkens to `bg-emerald-700` (white 18px-bold text was
  3.65:1), and the axe sweep now waits for staggered finite animations before
  auditing — mid-entrance frames composite translucent text and produce bogus
  contrast findings.
- **Documented-default-vs-zero-value split brain resolved (Grid/Split
  `ContainerAware`; `Container.Pad` fixed in code — see the breaking change
  below).** The v1→v2 migration doc claimed the `ContainerAware` literal
  default flipped to `true` in v2 ("you can omit it entirely") — it never
  did: the v1.8.2 flip changed `DefaultGridProps()`/`DefaultSplitProps()`
  only, and a bare `GridProps{Cols: ...}` literal has always rendered
  viewport breakpoints (verified against the v1.8.2 tag and a live render).
  Grid's struct comment ("Defaults to true (v2.0)"), FEATURES.md ("Since
  v2.0, Grid, Card, and Split default true" — doubly wrong: Card was
  reverted), AGENTS.md, and the skill all repeated the claim; all corrected
  to "opt-in at the literal level; the constructors set true". Root rule
  recorded in AGENTS.md: the struct-literal zero value MUST equal the
  documented default (found via the go-cqrs-lite docserver deep-dive,
  2026-10-01).

- **`Input`/`Select`/`Textarea`/`DatePicker`: horizontal padding restored.**
  The shared input base class set vertical padding only (`py-1.5`) — text and
  placeholders sat flush against the field's left and right edges (most visible
  on search inputs, where the placeholder touched the border). The `px-3`
  baseline is back (the standard Tailwind outline-input pairing: horizontal
  padding 2× vertical). `InputGroup` addon clearance (`ps-10`/`pe-10` via
  `InputGroupPaddingClass`) still wins over the baseline on its own side —
  tailwind-merge keeps both classes and the CSS cascade orders logical padding
  after `px-*` — so addon inputs are unchanged.

- **`TestGoWorkDirectiveMatchesRootGoMod` red on main: go directive strings
  aligned at `1.26.0` — and the canonical form is now workspace-wide `.0`
  (2026-10-03 correction).** The go1.26 toolchain ORDERS `1.26` BELOW
  `1.26.0`: a bare-`1.26` module next to `go.work` at bare `1.26` while
  another module sits at `.0` kills every workspace build, and `go mod
  tidy -diff` demands the `.0` form in some module graphs (visualtest's —
  the e2e demo-binary build silently required it). All go.mod files and
  go.work now read `go 1.26.0`; the skew guards compare major.minor-normalized
  so historical spellings stay green.

### Changed

- **BREAKING: `ContainerProps.Pad` → `NoPad` — the responsive gutter is now
  the zero value.** `Pad bool` documented "default true" but a struct
  literal's zero value is `false`, so every bare `ContainerProps{...}` literal
  silently lost the page gutter (`px-4 sm:px-6 lg:px-8`) unless the caller
  remembered `Pad: true` — including the component's own godoc example. The
  go-cqrs-lite docserver deep-dive (2026-10-01) burned its debugging budget
  on exactly this trap and called it "the single most valuable piece of
  knowledge" in the report. The flag is inverted: `NoPad bool` opts OUT of
  the gutter; the zero value and `DefaultContainerProps()` keep it. Both old
  spellings become compile errors — delete `Pad: true`, rename `Pad: false`
  → `NoPad: true` (migration doc updated). Pinned by a zero-value regression
  subtest in `layout/container_test.go`; in-repo users (AppShell, demo,
  SettingsLayout) simplified to plain literals.

- **New recipe: Error Pages (`docs/recipes/error-pages.md`).** The two
  error-page patterns proven in cqrs-htmx, written down at last: status→family
  mapping with per-code copy + family fallback (`adminui`), the
  HTMX-swap-vs-navigation branch, and the noindex minimal error-shell for
  layouts that cannot render on the error path (`dashboardui`). Registered in
  the recipe index. Closes the cqrs-htmx round-12 error-shell survey ask (M11).

- **Dependency sweep 2026-10-05: Go floor 1.26.0 → 1.27 workspace-wide; templ
  deliberately HELD at v0.3.1020.** All nine `go.mod` directives, `go.work`,
  and the flake's Go toolchain (`go_1_27`) moved to 1.27 together (the
  patch-floor form rejected `go get -u` once deps required ≥1.27 — chromedp
  cdproto in visualtest). `visualtest` picks up chromedp v0.16.0 + its pinned
  cdproto (isolated to that module by design); golangci-lint config/actions
  refreshed. templ v0.3.1070 was evaluated and rolled back: its ADR 0001
  whitespace semantics (`@icon()` adjacent to text now emits a separating
  space) change rendered HTML for every icon+label site, and nixpkgs ships
  only 0.3.1020 — the zero-diff generate invariant (shell templ == go.mod
  pin) pins the release until lockstep is possible (TODO #335). Goldens and
  generated code re-verified byte-stable under 0.3.1020.

## [1.19.4] — 2026-09-25

### Fixed

- **`visualtest/result` symlink untracked; nix `result*` output ignored at any
  depth.** The auto-commit daemon snapshotted a nix build-output symlink
  because `.gitignore` only covered the root `/result`; the dangling store
  reference broke downstream `mkPreparedSource` `noBrokenSymlinks` gates and
  poisoned the v1.19.3 tag tree — consumers should move to v1.19.4 or pin a
  rev ≥ `08253ce4`.

### Changed

- **`htmx.PolledRegion` normalizes hour-style poll intervals** (`1h`, `1.5h` →
  `3600s`, `5400s`). htmx's `parseInterval` only understands `ms`/`s`/`m`
  suffixes and bare numbers; `Every: "1h"` previously fell through to
  `parseFloat` and produced a 1-millisecond self-poll storm from a
  natural-looking typo. NOTE: this fix appears in the [1.19.3] notes below but
  the v1.19.3 TAG predates it — v1.19.4 is the first release whose tag tree
  contains it.
- Visual-regression determinism: the PolledRegion golden now renders with
  `ShowTimestamp = false` (a live wall-clock timestamp made the golden
  time-of-day-dependent); `visualtest/testdata/polledregion/light.png`
  re-baselined (174×86).

### Added

- ADR-0009: 2026-09-25 clone-group classification pass (5 clone groups
  classified accepted/fix; consequences inventory at 124 groups at t=1 per
  the 2026-09-25 re-record with the fork detector).
- AGENTS.md: sibling-pin tagging policy (sibling module pins ride the release
  version at cut; tracked `result*` symlinks are release blockers).

## [1.19.3] — 2026-09-24

### Added

- **`layout.HTMXNone` — ship a page with zero htmx bytes.** Set
  `PageProps.HTMXSrc = layout.HTMXNone` on pages that use no htmx-powered
  components (or wire everything through Datastar): Base then renders no
  htmx script, no CDN preconnect/dns-prefetch hints, and no SRI. Components
  degrade gracefully without the runtime — wired anchors/forms fall back to
  plain navigation.

### Changed

- **All `.templ` sources canonicalized with `templ fmt`** (39 files:
  library packages, demo, website). Formatting-only — regenerated
  `*_templ.go` output is semantically identical and every HTML golden
  passes untouched. This ends a formatter tug-of-war: BuildFlow's
  templ-fmt repair re-expanded any changed templ file, desyncing the
  `cmd/tc/_sources` mirror on every manual commit.

### Fixed

- **`htmx.PolledRegion` normalizes hour-style poll intervals.** htmx's
  `parseInterval` only understands `ms`/`s`/`m` suffixes and bare numbers;
  anything else falls through to `parseFloat`, so `Every: "1h"` produced a
  **1-millisecond** self-poll storm from a natural-looking typo. Hours
  (`1h`, `1.5h`) are now rendered as seconds (`3600s`, `5400s`); every
  other timing string passes through verbatim. Pinned by
  `TestPolledRegionEveryHoursNormalized`.

- **`htmx.PolledRegion` eager mode no longer causes an infinite
  self-refetch loop.** Eager used to prepend a `load` token to the
  auto-generated `hx-trigger` (`hx-trigger="load, every 10s"`). With the
  default `hx-swap="outerHTML"` the region replaces itself on every
  response, htmx processes each swapped-in element and fires `load` again —
  an unbounded request storm (the 2026-09-04 DiscordSync projection-health
  outage). Eager's first fetch is now fired by the singleton busy-cue
  script as a one-shot `htmx.ajax` call per initial-DOM region on
  `DOMContentLoaded`; `hx-trigger` is always `every Ns` (custom `Trigger`
  unchanged). Busy-cue clearing also handles successful self-replacement
  now: `htmx:afterSwap` clears the marker on the swapped-in element,
  `htmx:afterRequest` keeps covering error completions. Regions injected
  after the initial page load (partial swaps, boosted navigation) get no
  eager fetch and degrade to interval-only polling. Pinned by a render-level
  guard test across all eight swap styles and a browser E2E that counts
  endpoint hits (exactly one) against a response that re-renders the eager
  region.

- **`TestPrerenderMatchesLiveServer` no longer flakes on wall-clock
  stamps.** The prerender-vs-live comparison normalized CSRF tokens and
  auto-generated IDs but not server-rendered time: the demo page's build
  timestamp, the polled-region "Updated HH:MM:SS" stamp, and RelativeTime's
  second-precision `datetime` / minute-precision `title` attributes all
  differ whenever the two renders straddle a second (or minute) boundary —
  routine under `-race` on a loaded machine, so the test-race lane failed
  with "prerender drift on /". The normalizer now strips wall-clock-derived
  values inside `<time>` elements and the demo's two second-precision text
  stamps; structure and everything else still compare byte-for-byte.

- **`tc add` no longer rejects 22 real components with "unknown
  component".** The embedded source mirror was incomplete from birth: the
  kanban board, the SVG charts (Line/Area/Pie/Bar + Sparkline + Heatmap
  companions), Eyebrow, Scrollback, FilterInput, DirtyGuard, the
  auth-layout recipe, and nine `*_types.go` files had never been embedded,
  so the scaffolder could not ship them. The bidirectional mirror embeds
  every mirrorable file automatically (direction 2), and a completeness
  test plus CI self-test keep it that way.

- **`tc add` now ships every component: the scaffolder source mirror is
  bidirectional and self-healing.** `cmd/tc/_sources` (the byte-identical
  source copies `tc add` scaffolds from) is guarded as a complete mirror in
  BOTH directions: content drift is re-copied, newly added components are
  embedded automatically, and orphans whose library twin was deleted are
  removed — the pre-commit hook applies and stages these fixes loudly, so a
  commit can no longer carry stale or missing scaffolder sources. This
  immediately surfaced a real gap: 22 files had never been embedded —
  including the kanban board, the SVG charts, Eyebrow, Scrollback,
  FilterInput, DirtyGuard, and auth-layout surfaces plus nine `*_types.go`
  companions — so `tc add` rejected them with "unknown component" until now.

- **`art-dupl check` is the canonical duplication gate.** The accepted clone
  set (121 groups at t=1 under the pinned art-dupl binary, 2026-09-23 second-pass re-recording: component-idiom/templ-DSL clones, demo content,
  CLI-tool boilerplate) is recorded in a committed hash baseline
  (`.art-dupl-baseline.json`), so scans report only NEW duplication instead
  of re-listing every intentional clone. The baseline is binary-pinned: it is
  recorded and checked with the pinned art-dupl binary (121 groups at t=1
  after the 2026-09-23 second-pass re-recording; hashes are only comparable
  within one binary,
  so `scripts/ci-repro.sh` logs the binary version beside its advisory
  verdict). Seven genuine duplicates were extracted rather than baselined
  (`newKanbanReadyTab`, `fetchDemoHTML`, the sparkline coordinate projection,
  the capture-tools `browser`/`distserver` packages, `headingTag`,
  `chartSeriesGroup`, `calendarMonthNavLink`). See
  `docs/adr/0009-accepted-clones.md`.

## [1.19.2] — 2026-09-22

### Added

- **`PageProps.NoThemeScript` — opt out of the inline dark-mode preload
  script.** Base no longer emits the ThemeScript `<script>` in `<head>` when
  the flag is set: consumers running a strict CSP that allows no inline
  scripts can ship the same logic as a same-origin, render-blocking
  `<script src>` via HeadContent, or drop the script entirely when the page
  only follows `prefers-color-scheme` (the script is only needed for the
  toggle dark strategy). Zero value keeps the script — existing pages render
  byte-identically. Pinned by `TestBaseThemeScriptSuppression`.

## [1.19.1] — 2026-09-22

### Added

- **`ListNoteProps.Variant` — count-only semantics for range/list views.**
  `ListNoteCount` renders "Showing N items." (pluralized, unconditionally —
  including "Showing 0 items." for an empty-but-loaded range) with no total
  and no advice; the default `ListNoteTruncated` behavior ("Showing N of M.
  Narrow your search to see more.", only when truncated) is unchanged and
  the zero value stays compatible. Unknown variant values degrade to
  truncated semantics. (cqrs-htmx adoption ask a, TODO 230.)

### Documented

- **Hybrid rendering (strings.Builder) path for children-slot components.**
  `Grid` and `htmx.PolledRegion` godocs now state that `{ children... }`
  renders EMPTY when a component is rendered standalone from Go, and
  document the escape hatch: `templ.WithChildren(ctx, child)` populates the
  slot programmatically (verified empirically; both behaviors pinned by
  `TestGridHybridChildrenViaWithChildren` /
  `TestGridHybridChildrenEmptyWithoutWithChildren`). New recipe:
  `docs/recipes/hybrid-strings-builder-rendering.md`. (cqrs-htmx adoption
  ask b, TODO 231.)

### Fixed

- **`CopyButton` label no longer follows ancestor re-coloring.** The inner
  `span[data-tc-copy-text]` now carries an explicit default color
  (`text-gray-700 dark:text-gray-200`, matching the button's own palette),
  so consumers whose (possibly unlayered) table CSS re-colors surrounding
  elements no longer lose label contrast. To re-color the label, target
  `[data-tc-copy-text]` in CSS — the attribute remains the styling hook.
  (cqrs-htmx adoption ask c, TODO 232.)

## [1.19.0] — 2026-09-21

### Fixed

- **Popover/Dropdown panels no longer open at the viewport corner.** Two
  defects in the shared popover positioner: (1) its `toggle` listener
  registered on `document` WITHOUT capture — the Popover API's `toggle` event
  does not bubble, so the listener never fired and every anchored `[popover]`
  panel (Dropdown, Popover, ContextMenu) rendered at (0,0) until a
  scroll/resize re-positioned it; the listener now registers with
  `capture: true`. (2) A panel that was ALREADY open when the script executed
  (fast automation clicks, HTMX-swapped content) never got positioned — the
  script now self-heals by positioning every
  `[popover]:popover-open[data-tc-anchor]` at attach time. Both verified
  empirically (bubble-phase 0 events, capture-phase 1; visual suite green).

### Added

- **`DropdownProps.Trigger` — custom trigger content slot.** When set, the
  default label + chevron button is replaced by a functionally-wired
  `<button>` (keeps `popovertarget`, `aria-haspopup`, `data-dropdown-trigger`,
  `aria-label`) with NO default visual classes — the component owns the
  trigger's entire appearance (e.g. an avatar + email identity cluster).

- **Website pages are now HTML-validator-clean under the repo's W3C gate.**
  The Nu Html Checker gate (`scripts/check-html-valid.sh`) expanded to cover
  the website module's goldens, and the expansion caught three real defects:
  the landing hero's code block nested chroma's own `<pre>` inside the page's
  (the formatter now runs with `PreventSurroundingPre` + class-emitting mode
  and the fallback emits bare escaped text); the docs search input was
  `type="search"` while carrying `role="combobox"` (ARIA-in-HTML allows the
  combobox role only on text inputs — now `type="text"`, matching the APG
  pattern); and one documented ignore class covers vnu's spec lag
  (`media` on `meta[name=theme-color]` is WHATWG-legal).

- **The sales page renders its own card surfaces in dark mode.** The
  marketing sections carry warm site tokens (`--bg-card`, `--bg-card-solid`,
  `--border`), but the library's card shells own `dark:bg-gray-800/900`
  defaults that beat un-prefixed overrides — every surface now sets the
  explicit `dark:` pair via `Class` (tailwind-merge resolves the conflict),
  and the FAQ accordion styles its `<details>` children through a complete
  arbitrary-variant literal so the scanner compiles it. All 8 site route
  goldens regenerated.

- **The search index covers docs pages only — test-enforced.** The search
  build derives its URL allowlist from `pages.AllDocs()` and fails on any
  out-of-scope entry, so marketing pages (`/`, `/sales`) can never silently
  enter site search.

### Changed

- **Sitemap `lastmod` is real for `/` and `/sales`.** The sitemap writer
  computes each top-level page's lastmod from the newest commit across its
  actual source files (landing + hero for `/`, sales page for `/sales`);
  new top-level pages must register a lastmod source alongside their
  `topLevelPages` entry.

- **Docs pages load one fewer script.** `copy-code.js` was in the docs
  page script set but its `#copy-btn` hook only exists on the landing hero;
  docs copy buttons bind through `docs.js`. Site route goldens updated.

- **Site route goldens are deterministic.** `website/build.sh` accepts
  `--skip-stars` (env `SITE_SKIP_STARS=1`) and the `.#visual` flake app sets
  it, so regression captures no longer flake when the live GitHub stars
  badge changes height between builds; production builds keep the live
  badge.

## [1.18.1] — 2026-09-19

### Fixed

- **The production `utils` package no longer imports `testing`** — the
  render/assert test helpers (`Render`, `RenderAll`, `AssertContains`,
  `AssertNotContains`, `AssertEqual`, `AssertContainsAll`) took
  `*testing.T` parameters, so every consumer binary that imports `utils`
  linked the Go test framework (`testing.init` and friends; found in
  dnsblockd via `go tool nm`). The helpers now take a local `TestReporter`
  interface (`Helper/Fatalf/Errorf` — satisfied by `*testing.T`), keeping
  the API source-compatible for all existing test callers while the
  production import graph is test-free. `utils/golden` (a test-support
  package by name and contract) is unchanged.

### Changed

- **SVG glyphs now render from a single source (self-integration pass).** The
  library inlined the same path data in four places: Calendar hand-rolled its
  month-nav chevrons, TagsInput duplicated the X glyph in both its markup and
  its add/remove script, and the shared `DismissButton` (used by Alert and
  ErrorAlert) carried its own copy because utils cannot import icons. All
  four now flow from one definition: the close glyph lives as
  `utils/svg.PathXMark` (the shared leaf both `icons` and `utils` already
  depend on) with `icons.X`/`icons.Close` referencing it, Calendar renders
  `icons.ChevronLeft`/`ChevronRight`, and TagsInput injects the path via
  `icons.IconPathData`. Rendered output is byte-identical (all goldens pass
  unchanged); the TagsInput script now follows the raw-script pattern
  (`dirtyGuardScriptComponent`) because templ's `<script>` context sanitizes
  interpolations. New guard `utils.TestInlineIconPathCompliance` bans
  inlined `d="M..."` path data in library sources (canonical definitions in
  `icons/icon_paths.go` and `utils/svg` are the documented exemptions), and
  the icon-count drift guard now accepts constant-referencing path-map
  entries. `utils/svg/svg_test.go` moved to an external test package for the
  same reason the shared constant exists: utils now imports utils/svg, so an
  in-package svg test importing utils would form a cycle.

### Added

- **Website sales page (`/sales`).** A dedicated long-form pitch for
  templ-components — problem (the frontend tax), benefits, dogfood proof
  (derived StatCards, library Scrollback, CopyButton, and Accordion render
  the page itself), objection-handling FAQ, and a risk-reversing final CTA.
  The page is the first site page to use custom-CSS library components, which
  surfaced that the site stylesheet never imported `templates/custom.css`
  (the Scrollback/Accordion `.tc-*` rules were missing) — `site.css` now
  imports it, the same single-source-of-truth pattern the demo uses. Landing
  links it from the closing CTA; sitemap and CSP header updated.

- **Kanban optimistic move with an honest pending register (ADR-0041).** A
  wired `KanbanBoard` no longer freezes between drop and server response: the
  card moves in the DOM the moment the move is submitted (drop OR keyboard
  button, both transports), the target column's "No cards" placeholder hides,
  and both columns' count badges/aria-labels sync immediately. The moved card
  wears a pending register until the server's re-render lands — dimmed with a
  reduced-motion-safe spinner ring and `aria-busy="true"` — so "the client
  did this, the server hasn't confirmed it" is always visible. A failed move
  (4xx/5xx, network error) reverts honestly: the card snaps back to its exact
  original position, counts/aria-labels are recomputed from the DOM, the card
  flashes a red border for 4s, and a new sr-only `role="alert"` region
  announces "Moving X to Y failed. The board was restored." (no
  `aria-live="assertive"` — the repo's urgency policy). Success clears via
  three independent signals (htmx `afterRequest` success, Datastar
  `datastar-fetch` `finished`, and the swap poll — now budgeted 30s instead
  of 5s) so pending can never stick; every listener filters on
  `data-tc-kanban-form` so unrelated wired elements can't trigger a revert.
  No props/API change; wired-board goldens gain the count/empty hooks and the
  alert region. Browser-proven under both runtimes by
  `TestKanbanE2EPendingStateBothTransports` (a 1.2s-stalled move proves the
  optimistic state is observable before the response) and
  `TestKanbanE2EFailureRevertsBothTransports` (a 500 move proves the revert,
  flash, and alert). The demo move endpoints now wait 800ms on purpose so the
  pending register is perceivable on the live demo. Concurrency semantics are
  pinned by `TestKanbanJSConcurrentMoves` and verified in the vendored runtimes:
  htmx serializes same-element requests (an in-flight move is never aborted; a
  second submit queues as "last" and fires after completion), Datastar runs
  actions concurrently — the pending register stays consistent under both; the
  pending and failed states are additionally captured as deterministic PNG
  goldens (`TestKanbanPendingRegisterVisualStates`, frozen spinner ring +
  pinned light theme).

- **Correlation trace ID on error pages (bridge/oops integration).**
  `ErrorPageProps` and `ErrorDetailProps` gain a `Trace` field; the footer
  renders `Trace: <id>` (mono, muted) next to the timestamp, and the JSON
  error response gains an optional `trace` field. `FromError` populates it
  automatically from any error exposing `Trace() string` — including
  `go-error-family/bridge` errors, where samber/oops' trace ID is promoted
  from the embedded `OopsError`. Zero configuration for application
  developers.

- **Drift-immunity guards close the two blind spots that shipped this
  week's reds (M01 of the 2026-09-17 Pareto plan).** The generated-file sync
  guard now walks the WHOLE repo — every module including `website/` and
  `examples/demo/` — and checks import equality in BOTH directions
  (source↔generated), so a daemon-committed stale `*_templ.go` or a flipped
  import (the 16:28 `base_templ.go` incident, three times in four days)
  fails in <2s at commit time and in the CI Lint job instead of surfacing as
  a red workflow. A new lint module-set guard pins that `ci.yaml`,
  `scripts/ci-repro.sh`, and `scripts/pre-commit.sh` lint the SAME module +
  root-package set — the hand-copied lists that let the 2026-09-17 lint-lane
  drift pass locally for 3 runs. The CI `golangci-lint` step now lints every
  module with a per-module PASS/FAIL summary instead of stopping at the
  first failure. The tracked pre-commit hook was also found missing the
  replace-directives tripwire (it existed only in the dead `.git/hooks`
  copy); it is wired into the active hook now.

### Changed

- **The website's comparison matrix derives its counts from the codebase.**
  The "Typed props enums" cell is computed from `build.CountStats` at render
  time instead of a hand-typed literal (the literal had drifted from reality);
  the table physically cannot disagree with the library again.
- **SidebarNav is theme-adaptive (light sidebar in light mode).** The sidebar
  was permanently dark in both modes — a documented ADR-0011 exception that
  the dark-mode compliance tests had to exempt. It now follows the page
  theme: a white sidebar (white `--tc-sidebar-bg`, gray-200 end border,
  gray-700 item text, gray-100 hover) in light mode, the classic near-black
  sidebar in dark mode — dark-mode pixels are unchanged. Item, hover, and
  section colors are driven by new `--tc-sidebar-fg`, `--tc-sidebar-fg-hover`,
  `--tc-sidebar-item-hover-bg`, `--tc-sidebar-muted`,
  `--tc-sidebar-muted-hover`, and `--tc-sidebar-border` tokens (alongside the
  existing `--tc-sidebar-bg`), so the classic permanently-dark admin chrome
  stays a pure-CSS opt-out: set the variable block documented in
  `templates/custom.css` ("Shell theming tokens") to restore it. Brand/Footer
  slot content is consumer-owned and must be theme-adaptive too (e.g.
  `text-gray-900 dark:text-white`); the demo, the godoc example, and the
  `tc new` scaffolder source were updated accordingly. Closes the long-open
  "SidebarNav light mode option" backlog item (P3-47, 2026-07-08 dark-mode
  audit).
- **Demo recipe pages rebuilt into full, working screens.** All four
  `/recipes/*` demo routes now exercise their recipes end to end. The
  dashboard demo supplies the sidebar (`SidebarNav` with brand, sections,
  and user footer) and sticky search header that `Dashboard`'s AppShell
  scaffold expects, fills the stat grid with four toned `StatCard` components, and
  completes the 2×2 content grid (line chart, bar chart, table-in-card,
  activity feed). The settings demo replaces its one-sentence cards with
  three submittable form sections (inputs, select, textarea, toggles) that
  POST, redirect, and re-render with a success alert. The login demo now
  POSTs to the demo server — empty/invalid credentials render a
  `ValidationSummary` plus per-field errors, valid ones the success state —
  and showcases the previously unused OAuth divider slot. The auth demo's
  card copy matches its form ("Create your account" now comes with a
  register form and terms checkbox) and the branding panel gained a footer.
  The double `min-h-dvh` wrappers that pushed the login/auth cards below
  the fold are gone (the demo chrome overlays the recipe's own centering).

- **ErrorPage visual redesign.** The full-page error card is rebuilt around a
  neutral white shell (`rounded-2xl`, subtle shadow, dark-mode aware) with a
  family-colored accent bar, a 48px icon circle, and a metadata chip row that
  now renders `props.StatusCode` (`HTTP 503`) next to the error code and
  family badge. The title is promoted to a real page heading (`text-2xl
  font-bold tracking-tight`), the message to a leading paragraph, and the
  diagnostics (suggested fix with wrench icon, context table, cause chain) to
  neutral inset panels; the action button matches the NotFound404 button
  scale. Family color moved out of the card background into accents (bar,
  icon, chips, button), fixing the washed-out look in both themes. No public
  API changed — `StatusCode` was already validated, just never displayed.
  The new layout is pinned by a 4-capture regression shield
  (`errorpage/{light,dark}_{mobile,rtl}.png`): 375px mobile proves the chip
  row wraps and the meta footer fits, RTL proves chips, context table, and
  action button mirror via logical properties.

- **Standalone demo error routes at real status codes.** The demo now serves
  `/errors/{400,403,404,409,500,503,full,404-page}` — each route renders the
  real `ErrorPage`/`NotFound404` output through the demo's own layout shell
  and writes its actual HTTP status code, so `curl -i /errors/503` shows a
  genuine `503` instead of a 200 with an error-shaped body. The errorpage
  demo section became a link-card grid pointing at the routes (inline
  `ErrorAlert`/`ErrorDetail` sections stay), and a contract test
  (`TestErrorRoutesServeStatusAndBody`) pins status code + body for all 8
  routes. Route goldens (`errors_404_light`, `errors_full_light`,
  `errors_full_dark`) and axe audits cover the new surface.

- **Error-family matrix is complete: all 6 families render.**
  `TestGoldenSweepErrorFamilyMatrix` now covers Orchestration alongside the
  original five families, pinning the family-derived title, icon, accent
  color, Why/Fix copy, and chip for every family value — including the newly
  added `error_alert_family_orchestration` golden. The demo's errorpage
  section shows the Orchestration alert so all six are visible in the
  browser, not just in tests.

- **`ErrorDetail` and `ErrorAlert` gain a visual regression shield, and the
  handler's HTML-shell document is golden-pinned.** Four new captures
  (`errorpage/{detail,alert}_{light,dark}.png`) pin the inline error card and
  the family alert in both themes at their fullest props (code/family chips,
  suggested fix, context table, cause chain, trace footer, dismiss button) —
  previously they had string goldens only, so a layout or dark-mode color
  regression would have shipped silently. `TestGoldenHandlerHTMLShell` pins
  the exact `<!doctype html>` document `ErrorHandler` emits with
  `HTMLShell: true` (the wire format of a real error response), with a
  pinned timestamp for determinism.

- **`FromError` now derives `StatusCode` from the family.** A standalone
  `FromError(err)` render shows a real `HTTP nnn` chip (`503` for Transient,
  `409` for Conflict, …) — the same `FamilyStatusCode` mapping the HTTP
  handler writes to the response — so pages rendered without the handler no
  longer lack the status chip. `TestFromErrorStatusCodePerFamily` pins the
  family→status parity, including the corruption fallback for unknown
  errors.

- **Live ErrorPage playground in the demo, retry-aware handler, and
  assistive-tech grouping.** The demo gains `/errors/playground`: pick a
  family, status, title, and message in a stateless GET form and the route
  renders a real ErrorPage at the real HTTP status. `ErrorHandler` now
  suggests a `Retry` way out — a link back to the same path, so it truly
  re-fires the request — when the error reports itself retryable and the
  caller set no way out (JSON mode and `Override` suppress it). The
  suggested-fix card now references the context table via
  `aria-describedby`, so screen readers read the supporting detail as an
  extension of the fix (no dangling reference when no context exists). The
  card shell, lint noise (tagged switches, error naming), and
  `internal/contract` suites are unchanged.

- **Quality and tooling push for the errorpage package and the golden
  workflow.** `ParseFamily` is fuzz-proven (`FuzzParseFamily`, 1.25M
  executions clean: never panics, always resolves to a valid family with a
  real status code and a non-empty title), the whole-repo coverage picture
  was recomputed into FEATURES (root 70.2%, sub-modules 69.6–77.7%), and
  handler-level branches gained direct tests. Tooling: a `visual-update`
  flake app regenerates goldens under the pinned font/browser environment
  in one command, `golden -update` now logs which golden files actually
  CHANGED (visible with `-v`) so the same-edit count bumps are obvious, and
  the docs-count drift guard also pins the README's HTML-golden count —
  immediately catching a stale 251 there. The website gained an "Error
  Pages" guide (families, `FromError`/`ErrorHandler` quick start, JSON
  mode) and the link checker proved itself on it by catching a wrong
  anchor.

- **`ErrorPage` code chip can be copied with one click.** `CopyCode: true`
  renders a clipboard icon button next to the error code chip (CSP-safe,
  nonce'd, `aria-label`'d, reduced-motion safe), so users can lift the
  code into a support ticket without text-selection gymnastics on small
  screens. The script shares display.CopyButton's `data-tc-copy` contract
  and singleton guard, so a page carrying both components attaches exactly
  one listener regardless of load order (module boundaries prevent sharing
  the code — display is a dependent of errorpage, not vice versa). The
  ErrorPage/NotFound404 action-button scaffolding was also unified into a
  single shared class constant; rendering is byte-identical.

- **`ErrorPage` gains a secondary action slot, a typed action bundle, and a
  configurable card width.** `SecondaryWayOut` (+`SecondaryWayOutHref`)
  renders a family-tinted ghost button/link next to the primary way out —
  the escape hatch that isn't the primary recovery path ("Contact support"
  beside "Retry"); without an href it goes back in history like the
  primary's no-href variant. `WayOutAction{Text, Href}` is the typed bundle
  for the primary action, winning entirely over the legacy loose strings
  when set (no field mixing; zero visual change for existing callers).
  `MaxWidth` (`ErrorMaxWidthLG/XL/2XL/4XL`, XL default) widens the card for
  content-heavy errors. Goldens pin the secondary pair in both themes, the
  no-href go-back variant, and the 4xl card.

- **`ErrorDetail` gains a `Neutral` variant.** The inline error card has
  always rendered family-tinted (amber/orange/blue backgrounds), which can
  clash inside already-colored content — dashboards, tinted panels, side
  cards. `Variant: ErrorDetailNeutral` renders the redesigned ErrorPage's
  look instead: a neutral card shell with the family color carried by a
  4px accent bar, the icon, and the chips, with the message in neutral gray.
  Default stays `Tinted` (empty/unknown values render Tinted too — zero
  visual change for existing callers), pinned by `ErrorDetailVariantIsValid`
  plus HTML and pixel goldens in both themes.

- **Browser proof for the error pages' "Go back" button and a wire-level
  chips↔JSON parity guard.** A chromedp test navigates to a demo error
  route, clicks `data-tc-go-back`, and proves `history.back()` really
  returns to the referring page (retry-until-needle, since the navigation
  invalidates the JS execution context a plain poll races). Two contract
  tests pin the JSON error response's `trace` field (present for traced
  errors, key omitted entirely otherwise) and assert that for the SAME
  error the HTML chip row (`HTTP 409`, code chip, trace footer) and the
  JSON body (`409` status, `code`, `trace`) agree — API consumers and
  browser users must see the same facts about one failure.

- **`FromError` derives a title from the family when the error carries none.**
  Every `FromError`-driven page now renders a heading: when neither the error
  nor its type provides `ErrorTitle()`, a short neutral title is filled from
  the resolved family (`FamilyDefaultTitle` — "Temporary error" for
  Transient, "Request could not be completed" for Rejection, "Service
  unavailable" for Infrastructure, etc.), tone-matched to go-error-family's
  per-family Why/Fix copy. Explicit titles always win; unknown families get
  the most apologetic default so a page never renders headingless. Fixes the
  titleless renders every bridge consumer saw through the most common code
  path.
- **`FromError` prefers the oops-style user-safe message.** When an error
  exposes `Public() string` (promoted through `go-error-family/bridge`'s
  embedded `OopsError`), a non-empty value now wins over `Message()` and the
  raw `Error()` string — so internal details (user IDs, RBAC internals) no
  longer leak onto user-facing error pages. Falls through cleanly when
  `Public()` is empty.

### Fixed

- **The demo's sticky search box no longer collapses to zero width.** In a
  window narrower than ~1024px the section nav consumed the flex row and the
  "Filter sections…" input rendered at 0px wide while staying keyboard
  focusable — an invisible focus stop. The wrapper now takes a fixed
  `sm:w-60` (full width on mobile). Found by the new keyboard-traversal
  audit (`TestKeyboardTraversalFocusVisibility`), which Tabs through every
  demo route and fails if focus ever lands on an invisible or zero-size
  element.
- **Error-page small labels now meet WCAG contrast.** The 12px uppercase
  section labels on `ErrorPage`/`NotFound404` (Fix card, context table, cause
  code, timestamp, Trace id, "Popular pages") used light-mode `gray-400` —
  about 2.8:1 on white, far below the 4.5:1 minimum. They now render
  `gray-500` (4.83:1); dark-mode values are unchanged. Found by the axe
  sweep's first audit of the new standalone `/errors/*` demo routes, and the
  route goldens were re-captured for the new pixel truth.
- **Website CI drift repaired (daemon recurrence, 3rd incident of this class
  in 4 days).** The auto-commit daemon flipped the website module's generated
  import to `encoding/json/v2` against its `.templ` source (the 2026-09-14
  map-ordering hazard) and dropped the `go 1.26.7` pin from
  `website/go.mod`, red-ing the Website workflow at 16:28. Both restored,
  `go mod tidy` re-run, module build + tests + drift guards green. The
  generated-file sync guard still does not watch the website module
  (TODO_LIST #252).
- **Website no longer advertises a stale enum count.** The landing comparison
  table, the API-reference docs page, and the invariants guide all claimed 58
  typed string enums; the library ships 60. Counts corrected, and the
  docs-count drift guard now also verifies the website's hand-written prose
  so this class of drift fails CI instead of shipping.
- **Chart x-axis labels no longer collide with the y-axis.** `LineChart` and
  `AreaChart` x-axis labels were middle-anchored on their tick, so the first
  label crossed the axis line into the y-tick text ("Mon" overlapping "10")
  and the last could overflow the right edge. Boundary labels now anchor
  inward (start on the first tick, end on the last), middle labels are
  unchanged.
- **Adjacent `Toggle` components no longer merge onto one line.** The toggle's root
  `<label>` was `inline-flex` while `Checkbox` is block-level, so stacked
  toggles in a `space-y` form flowed together inline. The root is now
  `flex w-fit` (same rendered geometry in isolation, own line in a stack) —
  consistent with `Checkbox` and every other form control.
- **`LoginCard` constrains itself to a card width.** It wrapped the card in
  `Container(ContainerWidthSM)` — `max-w-3xl` (48rem), far too wide for a
  sign-in card, so standalone use rendered a stretched form. The container
  is now `max-w-sm`, matching `AuthLayout`'s own card column; consumers no
  longer need an extra `max-w-sm` wrapper.
- **Table scroll wrappers are keyboard-accessible.** The `overflow-x-auto`
  wrapper is focusable (`tabindex="0"`), so a table overflowing a narrow
  container can be scrolled with the keyboard (axe
  `scrollable-region-focusable`); same pattern as the Carousel track.
- **The axe sweep now audits light mode in light mode.** The sweep pinned
  the theme for dark audits only — headless Chromium defaults to
  `prefers-color-scheme: dark`, so every "light" route was actually audited
  in dark mode (the same harness bug the route goldens fixed). Both modes
  are now pinned explicitly via localStorage + class + `color-scheme`, and
  baseline entries that only existed for the mis-rendered pages are pruned.
- **Empty family badge no longer renders.** A zero-value or unknown `Family`
  used to emit an empty tinted `<span>`; the badge — and the whole chip row
  when everything is unset — now renders nothing, following the same
  graceful-degradation policy as `AvatarStatus` and `KanbanTone`.

### Changed

- **Cards are sharp by default.** The shared card shell (`display.Card`,
  `display.SimpleCard`, `display.StatCard`) no longer emits `rounded-lg` —
  all three render square corners with zero props. Restore rounding per card
  via `Class: "rounded-lg"` (consumer classes merge last and win), or opt
  into iOS-style continuous corners with `Class: "rounded-lg tc-squircle"` —
  a new `templates/custom.css` utility built on CSS `corner-shape`
  (Chrome/Edge 139+, Opera 123+, Samsung Internet 30; other browsers render
  the plain rounded corners). Documented as section 5 in
  `docs/migration/v1-to-v2.md`; the demo Cards section shows both looks.

## [1.18.0] — 2026-09-17

### Added

- **Cross-binding kanban contract parity test (anti-drift, TODO #227).** The
  demo binary (`examples/demo/kanban_demo.go`) and the e2e harness server
  (`visualtest/kanban_e2e_test.go`) implement the same
  add/reset/CSRF/same-origin contract twice — visualtest boots the demo as an
  external binary, so a shared builder is impossible. They now share ONE
  probe table instead: `runKanbanContractProbes` drives
  `TestDemoKanbanHTTPContracts` (real demo) and the new
  `TestKanbanE2EHTTPContractParity` (harness server) through identical
  probes; drift fails naming the side that diverged (verified by
  intentionally breaking the harness guard and watching the table catch it).
  The prober also gained a datastar-reset probe so shared package-global
  boards return to their initial layout. Cross-binding comments live in both
  implementations.

- **CI lint lane for the visualtest module (TODO #225).** The Lint job now
  runs `golangci-lint` in `visualtest/` alongside the other 7 modules —
  `visualtest/tools` was previously lint-enforced nowhere (a 180-line CLI
  needed 3 lint rounds and `tools/siteshots` carried findings). All 21
  standing findings fixed forward: siteshots (static error sentinel,
  `ListenConfig.Listen`, `Fprintf(os.Stdout, …)`, checked `server.Close`,
  named `screenshotQuality`/`navigationSettle` consts, justified gosec
  nolints), `demo_kanban_http_test` (`NewRequestWithContext`,
  `strings.Cut`, stale-nolint removal), golines formatting module-wide, and
  a documented `.golangci.yml` exclusion scoping gocognit/unparam to
  `_e2e_test.go` harness fixtures (mux-builder shape, not library code).
  Follow-ups from the lane's first CI contact: the shared kanban probe
  driver's nested HTTP closures were flattened into a
  `kanbanContractClient` (gocognit 26 → well under the limit — real
  decomposition, not a waiver), and `scripts/ci-repro.sh` gained the SAME
  visualtest lane so local CI reproduction can no longer pass while the
  real Lint job fails (the gap that let both escape).

- **`pollBool`/`pollTrue`/`pollText` e2e poll helpers (TODO #193).** The
  chromedp bool-into-string `Poll` mistake (bool predicate captured into
  `*string` → unmarshal always fails → caller retries forever) can no longer
  be written: `visualtest/poll.go` wraps predicates in `Boolean(...)` with a
  `*bool` capture and documents the string-returning shape. The flow tests
  (`demo_flows`, `focus_preservation`, `calendar_nav`) migrated onto the
  helpers, dropping the `? 'ok' : ''` ternary noise. Two dead symbols
  removed on sight (`uploadEchoMarker`, `regionExistsExpr`).

- **`ExampleKanbanBoard_columnTone` godoc example (TODO #221).** `KanbanTone`
  was discoverable only via the kanban-card-anatomy recipe; the column-status
  dot now has a compiling godoc example next to `columnAction`.

- **`docs/planning/TEMPLATE.md` (TODO #228).** The plan-authoring checklist
  (goldens-cover-this / wired⇒e2e / counts-bump-in-same-edit / demo-smoke
  gate) is now a copyable structural template, cross-linked from
  `docs/plan-authoring-checklist.md`.

- **Demo contract-marker cheat-sheet (TODO #226).** `docs/visual-testing.md`
  now pins the endpoint markers every session re-derives from source: PORT
  override, `/health` JSON, `data-tc-kanban*` selectors, the hidden move
  form's field names, the CSRF input markup, all kanban endpoints, and the
  403/404 failure statuses — each with its source file.

- **`visualtest` failure-artifact hygiene (TODO #202).** `TestMain` prunes
  `testdata/.fail/` at the START of every run: renamed goldens, aborted
  runs, and cross-session residue (including empty subdirectories) no longer
  linger and mislead the next debugging session — everything under `.fail/`
  after a run came from that run.

- **Kanban action/tone goldens joined the AI-vision flagged set (TODO
  #223).** `scripts/vision-review-goldens.sh` now includes
  `kanban/section_action_tone_{light,dark}.png` for the next vision pass.

- **Datastar package doc now states the scripts-are-inert runtime fact
  (TODO #200).** `datastar/doc.go` carries the innerHTML-semantics fact from
  `docs/datastar-runtime-facts.md`: patched fragments' `<script>` tags are
  never executed — server patches must drive client-side reactions through
  `data-*` attributes instead (unlike htmx, which re-evaluates scripts).

- **Demo kanban board models the secure path + board reset.** The move form
  now carries a server-issued CSRF token (`KanbanBoardProps.CSRFToken`,
  validated server-side — missing or wrong rejects with 403), the bodyless
  add/reset POSTs enforce same-origin (`Sec-Fetch-Site`/`Origin` — a token
  in the URL would leak into logs), an add to an unknown column returns 404
  instead of 200-nooping, and each board header gains a Reset button that
  restores the starting layout (new `POST /api/kanban/{htmx,datastar}/reset`
  endpoints). Wired-affordance browser proof closed the doctrine gap:
  `TestKanbanE2EAddAndResetBothTransports` clicks add + reset under both
  runtimes (and forced the fix that the add/reset buttons need
  `hx-target` + `hx-swap="outerHTML"`, else the whole-board response swaps
  into the button); `TestDemoKanbanHTTPContracts` pins the HTTP contracts.

- **`visualtest/tools/smoke` — reusable demo smoke CLI.** One request,
  asserted status + body markers, cause-and-fix error messages, exit 0/1 —
  replaces the throwaway `/tmp` smoke clients (raw curl/wget are banned in
  agent sessions here). Documented in `docs/visual-testing.md`.

- **`display.KanbanBoard` gains `KanbanColumn.Tone` — a column status dot.**
  `KanbanTone` (gray/blue/green/yellow/red/purple) mirrors the `StatTone`
  palette and renders a small `aria-hidden` dot before the column title —
  instant column semantics (todo=blue, done=green) with zero JavaScript.
  Unlike `StatTone`, the zero value is toneless (no dot), so existing boards
  render byte-identical output. Unknown values degrade gracefully to no dot.
  From the 2026-09-16 vibe-kanban source research (§4.2).

- **`display.KanbanBoard` gains `KanbanColumn.Action` — a per-column
  add-card slot.** The column header's standard affordance spot (the "+"),
  rendered after the count badge on wired AND read-only boards. The consumer
  owns the element and its transport: compose `display.Button` (its `Wire`
  field), a plain link, or any templ markup — the component adds zero
  JavaScript. nil (the zero value) omits the slot; boards without it render
  byte-identical output (existing goldens unchanged). From the 2026-09-16
  vibe-kanban source research (§4.1,
  `docs/research/vibe-kanban-analysis.md`); recipe:
  `docs/recipes/kanban-card-anatomy.md`.

- **`docs/recipes/kanban-card-anatomy.md` — rich kanban card content.** The
  battle-tested card anatomy (identity badges, 2+N tag overflow, assignee
  avatar stack, markdown-to-one-line description preview) transcribed onto
  `KanbanCard.Content` + `Badge`/`StatusBadge`/`Avatar`, plus the
  sorted-views move contract ("the index is advisory — reject same-column
  moves on server-sorted views") now documented on `KanbanBoardProps.Wire`
  and `ParseKanbanMove` godoc. Compiling proof:
  `ExampleKanbanBoard_cardAnatomy`.

- **`display.LineChart`/`display.AreaChart` gain a `MaxTicks` tick budget.**
  The Y-axis tick count was hardwired (`lineChartMaxTicks = 8` in
  `chart_geometry.go`), which renders cramped axes on small charts — the
  go-taskqueue dashboard's 560×200 metric sparklines were the motivating
  consumer. `MaxTicks` feeds the budget to `ComputeNiceTicks` (0/negative
  keeps the default 8); the final count stays approximate because ticks snap
  to human-readable 1/2/2.5/5 × 10ⁿ steps. Zero-value behavior is
  byte-identical to the previous output; goldens are unchanged.

- **ADR-0040: component-level module extraction is trigger-gated.** Kanban,
  Heatmap, and the native chart family stay `display` package components —
  the audit found no dependency to isolate (the only criterion behind every
  prior sub-module split) and zero demand for family-only adoption, while a
  new module permanently costs 12+ release/CI/sync touchpoints and a v2-gated
  breaking import-path change. Decision plus T1/T2/T3 extraction triggers in
  `docs/adr/0040-component-module-extraction-triggers.md`; full assessment in
  `docs/modularization/2026-09-14_component-module-boundaries.html`.

- **Adoption-driven layout pack (M22, F101–F104 — direct responses to the
  #156 consumer survey).**
  - **AppShell/SidebarNav theming tokens (F101):** new `--tc-sidebar-bg`,
    `--tc-header-bg`, `--tc-header-border` custom properties in
    `templates/custom.css` (dark-mode flip included). The shell header and
    SidebarNav now render through them — consumers rebrand the chrome with
    one variable each instead of forking classes. Defaults are
    pixel-identical to the previous hard-coded colors.
  - **`AppShellProps.Breakpoint` (F102):** typed MD/LG/XL enum (zero value
    keeps the historical `lg:`) selecting where the desktop sidebar appears
    and MobileNav hides — cqrs-htmx's mobile-first `max-md` shell maps to
    `Breakpoint: MD`. Complete per-breakpoint class literals (scanner-safe).
  - **`MinimalProps.HeadContent` (F103):** the Minimal twin of
    `PageProps.HeadContent` — renders verbatim into `<head>` after the SEO
    tags; nsfw-classifier's stated reason for keeping Minimal custom is gone.
  - **Adoption re-survey recorded (F104):** TODO_LIST #156 updated — both
    surveyed demand items shipped; nsfw-classifier vendors v1.13.0 (the
    upgrade unlocks wire.PreventDefault, NavLink/Calendar Wire, FocusOnSwap,
    and the a11y pack); cqrs-htmx's custom shell is now expressible via
    tokens + MobileNav.
- **Accessibility pack (M21, F095–F100).** Six slices, each browser- or
  sweep-verified:
  - **Touch-target audit + 8 real fixes (F097).** New
    `visualtest.TestTouchTargetAudit` measures every visible interactive
    element on all demo routes at a 375px viewport against the WCAG 2.2 AA
    24×24 minimum (44px logged; sr-only, native checkbox/radio, and
    text-only inline links exempt per the spec's own exceptions). The
    audit-first run found and fixed: NavLink 20px → 32px (`py-1.5`),
    Carousel indicator dots 8px → 24px hit box with the visual dot moved to
    an inner span (JS dot-sync updated to match), Toast dismiss 16px → 28px
    and TagsInput remove 12px → 24px (both via `p-1.5 -m-1.5` — hit box
    grows, layout does not), Table sort links 20px → 28px, the Slider input
    8px → 24px (h-6 box, thin visual track moved to the engine track
    pseudo-elements, thumb keeps accent-color), the TagsInput text field
    20px → 28px, and the demo's Documentation link 20px → 32px.
  - **Zoom-reflow audit (F099).** `visualtest.TestZoomReflowAudit` sweeps
    all demo routes at 200%/400% effective zoom (640/320px viewports)
    asserting zero horizontal overflow (WCAG 1.4.10) and reporting the
    worst offender on failure. All routes pass as-is — the reflow
    discipline held.
  - **forced-colors focus restore (F095).** Under Windows High Contrast,
    box-shadow (and thus every `focus-visible:ring-*` indicator) is forced
    to none — focus was invisible. `templates/custom.css` now restores a
    `2px Highlight` outline for focus-visible interactive elements inside
    `@media (forced-colors: active)` (zero-specificity `:where()`, consumer
    styles still win).
  - **prefers-contrast border hardening (F096).** One
    `@media (prefers-contrast: more)` rule remaps the two border gray
    tokens to stronger shades — every divider, ring, and input border
    hardens at once (WCAG 1.4.11). Text tokens deliberately untouched
    (that is the accepted contrast-debt class; same variables double as
    dark-mode backgrounds).
  - **aria-live politeness policy (F100).** New
    `docs/aria-live-politeness.md`: two tiers only — `role="alert"` for
    urgent page-integrated errors, polite for everything transient; toasts
    stay polite including error toasts (the assertive-interrupt/stacking
    rationale). Enforced by new `utils.TestAriaLivePoliteness`, a repo-wide
    sweep that fails on any `aria-live="assertive"` in library sources.
  - **Skip-to-content (F098) verified satisfied by `layout.Base`**: the
    skip link is the first focusable in `<body>`, sr-only until focused,
    targets `#main-content` with `tabindex="-1"`, i18n text — a separate
    component would be a zero-consumer ghost, so none was added.
- **Focus preservation across swaps (M20/F093, browser-proven).** New
  `navigation.LoadMoreProps.FocusOnSwap` renders `autofocus` on the button —
  htmx focuses swapped-in `[autofocus]` elements (verified against the
  embedded 2.0.10 runtime), so the REPLACEMENT Load-more button receives
  focus after the outerHTML self-swap instead of focus silently dropping to
  `<body>` and stranding keyboard/screen-reader users mid-list. Set it only
  on swap-response renders. New e2e
  (`visualtest/focus_preservation_e2e_test.go`) pins both contracts: the
  replacement button receives focus, and a SwapOOB trigger keeps focus while
  its response patches content elsewhere. The demo's load-more response now
  uses it.
- **Accessibility gate policy decided and documented (M05/F030):**
  `docs/testing/a11y-gate-policy.md` — the axe sweep is default-fail (never
  opt-in) on critical/serious demo-route violations, moderate/minor log only,
  and the `axe_baseline.json` ledger is documented debt (budgets preferred,
  entries pruned when stale). The first full-sweep read also surfaced two
  recipes routes (`recipes_login`, `recipes_auth`) hitting the already-accepted
  demo-theming contrast class (white on the demo's indigo-mapped blue-500,
  4.46:1); accepted in the ledger with the same owner-review tracking.
- **Replace-directives tripwire (`scripts/check-replace-directives.sh`).** The
  v1.17.0 release race (the release script's replace re-add step vanished under
  the auto-commit daemon, leaving all 5 dependent sub-modules without replace
  blocks and breaking per-module builds) is now machine-guarded: the exact
  expected replace set per module is pinned (missing, wrong-nested — e.g.
  charts/echarts needs `../../utils` — or unexpected sibling replaces all fail),
  wired into pre-commit before BuildFlow and CI, with the wiring itself asserted
  by `utils.TestPreCommitHookInstallsGuard`. Verified in both directions:
  green on the repaired tree, fires on a stripped/wrong/extra replace.
- **Depth-test pack (M20, 5 of 6 slices).** `display.RelativeTime` gets its
  first real test coverage: a 26-case boundary table with an injected clock
  (every fencepost 59s/60s…29d/30d, future-timestamp symmetry, absolute-date
  fallback) replacing an older table that called `time.Now()` twice — a
  micro-race at every bucket edge. `FuzzDecodeForm` (1.5M execs clean:
  nested structs, weird tags, malformed encodings, huge values must never
  panic the decoder), chart-geometry property tests (2k randomized domains:
  monotonic evenly-spaced ticks, domain coverage, count bounds, pixel-box
  containment), and golden-diff LCS edge cases (pure insert/delete,
  multi-hunk, empty-vs-content). F093 (focus-preservation e2e) deferred to
  the next session.
- **CI hygiene pack (M19).** Per-package coverage floors
  (`scripts/check-coverage-floors.sh` + `scripts/coverage-floors.txt`, wired
  as a CI step — floors start at current−2 and ratchet up only); Renovate
  config (`renovate.json5`: golang/actions/nix managers, automerge for
  lock+digest only — the templ pin and the closed dependency budget always
  need a human); the Visual Regression job gets its own 25-minute runner
  timeout + 14-day failure-artifact retention; and the test flake policy
  (`docs/testing/flake-policy.md`) with the `visualtest.RetryOnce` helper
  (retry exactly once, log both attempts, two failures = real bug). Three
  slices deferred with runbooks in TODO_LIST #213–#215 (wall-clock budget,
  benchstat comments, mutation pilot).

- **Convention check 4: consumer-set `BaseProps.ID` must render (`internal/contract.TestPropsIDRendersInOutput`).** Every Props-carrying component renders with a contract ID set; its presence in the output is asserted. The sweep (born from the Calendar ID bug) found and fixed FIVE more silent ID drops, all the same failure class — broken consumer CSS/ARIA/`hx-target` anchors:
  `display.ExternalLink` (anchor never carried `id`), `display.Sparkline` (svg),
  `display.BarChart` + `display.Heatmap` (neither the empty state nor the
  populated root carried `id` — an htmx empty→full re-render could not find its
  target), and `display.Carousel` (ID lived only in `data-tc-carousel`, now
  also rendered as `id`; BarChart/Heatmap roots now merge `props.Class` too).
- **HTML validation gate over the golden corpus (M17/F075).** New
  `scripts/check-html-valid.sh` (local: `nix shell nixpkgs#html5validator`;
  CI: vnu.jar job in ci.yaml) validates all 246 goldens with the W3C Nu Html
  Checker after wrapping fragments in a document scaffold. 14 documented
  ignore classes (vnu snapshot staleness: Popover API, `<search>`,
  customizable `<select>`; htmx/Datastar dialect attributes; CSS Color 4).
  The first run found and fixed two real markup bugs:
  `forms.Form` rendered `action=""` when no Action was set (invalid HTML —
  the attribute is now omitted, matching browser no-action semantics), and
  `forms.Toggle` nested `<div>` track/thumb inside `<label>` (labels permit
  only phrasing content — now `<span>`s; rendering identical because the
  label is a flex container).
- **`navigation.NavLinkProps.Wire` (#155).** NavLink-level transport wiring:
  a wired nav link keeps its `href` (no-JS fallback) and carries the
  `wire.Action`'s dialect attributes — htmx `hx-get` + `hx-target`, Datastar
  `data-on:click` — patching a region instead of navigating. The field rides
  `NavLinkProps`, so `Nav`, `SimpleNav`, `MobileMenu`, and `MobileNavLink`
  inherit it; consumer `Attrs` spread after the wire attributes and win
  conflicts. Wired demo card ("Wired nav links") + string/golden tests.

- **Website: strict CSP header pinned by content-hash, synced to
  `firebase.json` at build time.** The site generator hashes every inline
  script body (nonce-independent) and emits a
  `script-src 'self' 'sha256-…'` policy (plus `default-src 'self'`,
  `style-src 'self'`, `object-src 'none'`, `frame-ancestors 'none'`, …).
  Every build verifies the committed `firebase.json` header against the
  rendered pages and fails with a fix instruction when they drift;
  `go run ./cmd/site --update-csp` rewrites it. JSON-LD blocks are hashed
  too (harmlessly — browsers exempt data blocks). Found-and-fixed along the
  way: the 404 page rendered an inline script with an empty `nonce=""`.
- **Website: header docs search, zero dependencies.** The build emits a
  `search-index.json` (titles, heading anchors, plain-text bodies extracted
  from the rendered markdown); a CSP-safe vanilla-JS combobox in the header
  (also reachable inside the mobile menu) lazily fetches it and offers
  keyboard-navigable, `role="listbox"` results with highlighted snippets and
  per-section anchor links. Browser-proven via `visualtest/tools/siteshots`
  (search smoke check: 8 hits for "component").
- **Website module test suite** (previously zero tests): golden HTML for the
  landing page (with/without stars), 404, and a docs layout; unit tests for
  the stat counter (against a fixture repo), plain-text extraction, CSP
  hash/sync/check, and the link checker; plus a full site-build integrity
  test that renders the whole site into a temp dir and asserts page count,
  zero broken internal links/anchors, script nonce policy, search-index
  validity, and sitemap completeness.
- **`visualtest/tools/siteshots`**: full-page screenshot tool for the
  website's `dist/` — light/dark × desktop/mobile per route with the theme
  pinned via localStorage (headless Chromium reports
  `prefers-color-scheme: dark` by default), scroll-through so
  IntersectionObserver reveals fire, and the search smoke check. Run with
  `CHROMEDP_CHROME_PATH=… go run ./tools/siteshots` from `visualtest/`.
- **`forms.Calendar` month navigation via `MonthNav *wire.Action`.** The
  prev/next arrows carry a `wire.Action` whose URL uses `{year}`/`{month}`
  placeholders; the component substitutes the target month per arrow
  (December/January wrap the year), never mutates the consumer's action, and
  keeps `HrefPrev`/`HrefNext` as no-JS `href` fallbacks. Under htmx the
  arrows self-swap with `outerHTML settle:0s` so a rapid second click can
  never land on an unprocessed anchor (browser-proven); under Datastar the
  endpoint targets the region via `wire.Handler` response headers. Wired
  demo card on `/` ("Month navigation"), recipe in
  `docs/transport-wiring.md`, e2e in `visualtest/calendar_nav_e2e_test.go`.

### Fixed

- **Recipes identifier drift sweep, exhaustive (TODO #230).** All 36 recipe
  files audited per-identifier: every package-qualified symbol (194 unique)
  checked against the live package APIs via `go doc`. Three real drifts fixed:
  `polled-region.md` still used `display.Alert`/`AlertError` (moved to the
  `feedback` package with `FeedbackType` in the v2 behavior set),
  `custom-404-page.md` referenced `errorpage.NotFound404Link` (actual type:
  `NotFoundLink`), and `login.md` used `forms.FormMethodPost` (actual
  constant: `FormPost`). Remaining apparent misses were verified as external
  go-datastar SDK symbols, test-guard names, or underscore-suffixed constant
  truncations — not drift.

- **Toolchain-skew fix: root `go.mod` reverted to `go 1.26.7` (TODO #231).**
  A 2026-09-17 auto-commit daemon run bumped the root `go.mod` language
  version to 1.27.1 while `go.work`, all six sub-modules, and the nixpkgs
  toolchain pin stayed at 1.26.x — every manual `git commit` then failed in
  the pre-commit hook (`go-tool-run`/`gomod-check`: "module . requires go
  1.27.1 but go.work has go 1.26.7") while the daemon itself bypassed the
  hook, so only daemon commits could land. Reverted to 1.26.7 (the documented
  baseline). New drift guard `utils.TestGoDirectiveSkew` pins the invariant
  that no workspace module's `go` directive exceeds `go.work`'s — derived
  from go.work's `use` lines, so new modules are covered automatically. It
  runs wherever `go.work` exists (local dev, dev shells — naming EVERY
  offending module); in CI checkouts `go.work` is gitignored, so the guard
  skips there and the per-module build itself fails loudly on a bumped
  directive (its first CI contact errored on the missing file — now an
  explicit skip).

- **HTML-validation compliance pack: vnu's 2025 rules over the golden
  corpus.** The CI validator (vnu.jar downloaded at runtime) advanced past
  the snapshot the ignore list was written against — new quote style plus
  two new attribute rules — red-flagging markup that string tests passed.
  Component fixes (fix-forward, not ignores): `Dropdown`/`Popover` triggers
  no longer emit `aria-expanded` next to `popovertarget` (vnu prohibits the
  combination — the Popover API already exposes expansion state to assistive
  tech, so the attribute was redundant); the `KanbanBoard` column count
  label moved from a generic `<span>` (where ARIA ignores `aria-label`
  entirely) onto the column's `<ul>` as its accessible name;
  `Scrollback` labeled mode now renders `role="log"` so its `aria-label` is
  valid; the `Carousel` slide track gets `role="group"`. The validator's
  ignore regexes now match BOTH vnu quote styles (straight `"` and curly
  `“”`) — CI's runtime-downloaded jar and the nixpkgs-bundled older checker
  share one list. Local + CI-jar runs both clean over all 246 goldens.

- **Wired anchors: no more roleless `aria-label` arrows, and no Datastar
  patch-then-navigate double-fire.** The demo axe sweep (run via the full
  visual suite) flagged the Calendar MonthNav arrows as
  `aria-prohibited-attr` serious: an `<a>` without `href` carries no implicit
  role, so `aria-label="Previous month"` on it is prohibited — the arrows
  rendered href-less whenever `MonthNav` was set without `HrefPrev`/`HrefNext`.
  Calendar now ALWAYS gives the arrows an `href` (the explicit one, else the
  substituted MonthNav URL — free no-JS progressive enhancement), and a
  MonthNav action with an empty URL renders no arrow at all (inert, not
  broken). Decoding the pinned Datastar bundle for the fix surfaced a second
  live bug: `data-on:click` auto-preventDefaults ONLY form+submit, so any
  Datastar-wired anchor with an href — NavLink Wire shipped exactly that —
  would patch AND navigate. New `wire.Action.PreventDefault` renders the
  `data-on:<event>__prevent` modifier (also documented: `data-on:click.prevent`
  does NOT parse — the dotted suffix stays part of the event key and the
  action never fires); Calendar MonthNav and NavLink set it on cloned actions
  (consumer specs never mutated). htmx ignores the field — its engine already
  intercepts wired clicks.
- **Website CI no longer skips demo deploys.** The Astro→templ rewrite of
  `website.yml` dropped `examples/demo/**` from the push/PR path filters,
  so the demo Docker/Cloud-Run redeploy only fired when `website/` itself
  changed. The filter now covers both.
- **Website CI build is green again (red since the 2026-09-13 SSG rewrite).**
  `npm install -g @tailwindcss/cli` alone cannot compile the site:
  `tailwindcss` is a peer dependency of the CLI, and npm does not install
  peers of globally-installed packages, so every run since the rewrite died
  with `Can't resolve 'tailwindcss'` and the site (and demo) last deployed
  2026-09-10. The workflow now installs BOTH packages (same pair the demo
  Dockerfile installs for the same reason), restoring build + deploy.
- **Go-directive skew guard + utils lint are CI-clean.** The guard's first
  CI run exposed two defects the cutting session's local pass missed (the
  utils module was never linted: three `wsl_v5` whitespace findings; and
  the guard `t.Fatalf`'d on CI's absent gitignored `go.work` instead of
  skipping) — both fixed, closing the "green locally, red in CI" gap.
- **Website: docs sidebar leaked a literal `continue` text node and a
  broken `href="/"` pkg.go.dev link on every docs page.** templ v0.3.1020
  does not support a bare `continue` inside a template loop — it emits the
  word as text and falls through, so the `Slug == ""` branch re-rendered as
  a second (wrong) entry. Restructured to an `if / else if / else` chain.
- **Website: landing sections were invisible without JavaScript.** The
  scroll-reveal CSS hid `[data-animate]` sections by default, so visitors
  with JS disabled (or before the deferred script ran) got a blank page
  below the hero. The hiding is now gated on an `html.js` class that the
  deferred `animations.js` sets — content-first, reveal still works.
- **Website: the site build depended on the working directory.** `assets/`
  and `public/` were copied relative to CWD; they now resolve under
  `--repo-root`, so tests and non-website CWDs build a complete dist.
- **Website docs: stale facts.** API-reference per-package counts were
  months old (e.g. `display` 30→43, `icons` 102→105; `datastar` and
  `recipes` rows were missing entirely), and installation.md claimed a
  "5-module workspace" (it is 7) with leftover pnpm phrasing.
- **`forms.Calendar` dropped `props.ID` on its root element.** The root div
  only rendered `class`/`attrs`/`aria-label`, so a consumer-set ID silently
  vanished — making `hx-target="#my-id"` self-swap wiring impossible. Found
  by the MonthNav e2e (D3: string-proven ≠ browser-proven).

## [1.17.0] — 2026-09-13

### Changed

- **Website: full Astro → templ conversion.** templcomponents.lars.software is
  now generated by a Go static-site generator (`website/` module) that renders
  every page through templ-components itself — `layout.Base` (SEO head,
  canonical, JSON-LD, skip link, ThemeScript), `display.Button`,
  `layout.ThemeToggle`, the `icons` package, and `errorpage.NotFound404` for
  the 404 page. Docs moved from Starlight MDX to plain markdown rendered by
  goldmark + chroma with a sidebar/TOC/prev-next layout, git-based
  last-updated dates, and edit links. Better-than-before wins: hero counts
  are derived from the codebase at build time (the old page claimed stale
  94/102/37/9), fonts are self-hosted with preloads, highlighting CSS is
  regenerated per build (dual github/github-dark), sitemaps carry git
  lastmod, the newsletter popup no longer uses an inline `onsubmit`
  handler, and CI builds the site with Go + the Tailwind CLI instead of
  pnpm + Astro. Behavior parity preserved: same slugs, same localStorage
  theme keys, same Buttondown form, mobile nav, scroll-reveal, and
  motion-reduce fallbacks.

### Added

- **`tc doctor`** — one command diagnosing the top consumer traps: Tailwind
  `@source` scanning of `.templ` files, the `GOEXPERIMENT=jsonv2` flag (env
  or go.mod toolchain), templ pin vs the generator version, committed
  `*_templ.go` (library repo), and `core.hooksPath` adoption. Pass/fail
  table with fix hints, non-zero exit for CI.
- **Published guarantees.** `docs/invariants.md` lists every
  machine-checked consumer invariant (determinism, zero panics, class
  override, CSP, dark/motion/RTL compliance, version-sync, tag compiles)
  with its guard test; `docs/version-support.md` states the toolchain
  floors and the bump procedure. Both ship as website guides
  (Guarantees, Version Support).
- **Zero-panic + Class-override pinning tests.**
  `utils.TestZeroRuntimePanics` (panic( scanner over library sources with
  a reasoned allowlist) and `internal/contract.TestClassOverrideWins`
  (token-exact override assertions across 10 flagship families) turn the
  two headline guarantees into CI gates.
- **ADR-0039 drafted: v2 module-path migration timing** — recommendation:
  migrate at the first breaking change; the runbook (module lines, tag
  set, sync scripts, consumers) is pre-written. Owner decision pending.
- **Convention linter v1** (`internal/contract/conventions_test.go`): an
  AST sweep that machine-checks the three hand-enforced component
  conventions — every `*Props` embeds `utils.BaseProps` (4 reasoned
  exemptions), every IsValid enum is tested in its own package, and
  lookup maps never regress to bare `map[string]` keys — plus an
  IsValid-count ratchet (floor 58) and a Props-inventory coverage check
  that cross-checks the manual `componentTypes()` list against the AST.
  First run found 16 declared Props types missing from the interface
  inventory (all chart components, CollapsibleSection, ExternalLink,
  Footer, Minimal, the htmx pair, echarts pair) — all added.
- **Render-determinism + orphan-golden guards.**
  `internal/contract.TestRenderDeterminism` renders 14 flagship variants
  (lookup maps, chart geometry, tables, forms) twice and byte-compares —
  map-iteration or clock leakage between renders now fails CI, not just a
  golden file. `utils.TestNoOrphanGoldens` fails when a committed `.golden`
  file is no longer referenced by any test (verbatim or prefix-concat
  naming). `display.RelativeTimeProps` gains an optional `Now` field so
  relative timestamps are testable against a pinned clock.
- **Post-release consumer compile smoke** (`scripts/check-tag-compiles.sh` +
  the `Release smoke` CI workflow): a throwaway module runs `go get` on the pushed
  tag from the module proxy and builds every import path (root + all 6
  sub-modules), on every `v*` tag push and via manual dispatch — the
  "tag missing `*_templ.go`" catastrophe is now caught by CI before
  consumers, not by consumers. Verified end-to-end against the freshly
  pushed v1.17.0 (all 11 paths green).

- **`wire.DecodeForm[T]`** — server-side counterpart to form-encoded wire
  submissions. Decodes POST bodies and GET query parameters into any struct
  via `form:"name"` tags (string, int, int64, bool; HTML checkbox `"on"`
  handled), leaving absent fields at zero values and failing loudly on
  malformed values (`ErrUnsupportedFormField` for other kinds). First
  consumer: `display.ParseKanbanMove`, now a thin domain-validation layer on
  top — its documented "form body or query parameters" contract is finally
  true for GET too. Consumers writing their own wired handlers no longer
  hand-roll `ParseForm` + `PostForm.Get` chains: every demo endpoint and the
  visualtest forms-pack handlers now decode through `wire.DecodeForm`
  (typed request structs with `form:` tags), browser-proven on both
  transports by the full wire e2e suite.

- **`layout.Minimal` gains optional `SEO` head tags** — robots noindex,
  canonical, hreflang alternates, and JSON-LD, with identical semantics to
  `PageProps.SEO`. Both shells now emit the tags through one shared
  sub-template, so static/print documents (the Minimal use case) can opt
  into structured data without giving up the zero-dependency default (the
  zero value emits nothing). Unblocks the #156 adoption reason.
- **axe-core accessibility sweep over the live demo routes** (`visualtest`):
  the vendored axe-core 4.11.1 runtime (MPL-2.0) audits all 7 demo pages
  (light + dark for index/forms) in real Chromium, with a positive-control
  test proving the harness detects violations and a baseline ledger
  (`visualtest/testdata/axe_baseline.json`) that fails CI on any new
  critical/serious finding. Accepted palette-convention contrast debt is
  documented in the baseline.
- **Demo click-through e2e suite** (`visualtest/demo_flows_e2e_test.go`):
  browser-level proof of five headline demo flows against the real demo
  server — LoadMore through EndOfList, ConfirmDelete (native confirm
  auto-accepted), LoadingButton busy gate, multipart upload echo, and kanban
  move buttons on both htmx and Datastar boards. Every flow test bounds its
  tab context (2 min) so a wedged renderer fails the test instead of hanging
  the binary.
- **Demo route smoke test** (`visualtest/demo_smoke_test.go`): all 7 demo
  routes must render their unique page title with zero 500s in the server
  log, so CI's existing Visual Regression job now fails when the demo a
  consumer copies from is broken — previously nothing in CI exercised the
  demo server at all.
- **Compiled-CSS target list is single-sourced** in
  `scripts/compiled-css-targets.txt`: `scripts/release.sh` (recompile),
  `scripts/check-css-minified.sh` (minification), and
  `utils.TestCompiledCSSInventory` (tracked-set + existence guards) all read
  the same `<input> <output>` list — previously the list lived in bash AND Go
  and could drift independently. The minification guard now covers ALL three
  compiled targets (previously only `static/app.css`), and CONTRIBUTING.md
  states the rule: a committed artifact needs a named consumer.
- **Hook-adoption guard (Guard 0)**: `.githooks/pre-commit` now warns loudly
  when `git config core.hooksPath` is unset or points elsewhere (a clone
  running a stale `.git/hooks/` copy), with the one-line fix
  (`scripts/setup-hooks.sh`). README's contributing section names the step.

### Changed

- **Compiled-CSS resurrection loop closed.** The BuildFlow daemon re-added six
  deleted `.out.css` artifacts within hours of the cleanup (`504856b8` after
  `43f1522f`) — `utils.TestCompiledCSSInventory` caught it immediately.
  `.gitignore` now ignores `*.out.css` repo-wide except the one tracked
  distribution artifact, and the guard now asserts the **git-tracked** set
  (fail-loud on missing git; untracked daemon litter in the worktree is
  reported informationally), so daemon rebuilds can no longer re-stage zombie
  artifacts or false-fail the guard.

- **Pre-commit hooks are now tracked** in `.githooks/pre-commit` (fast guards
  + BuildFlow), activated per clone via `scripts/setup-hooks.sh`
  (`git config core.hooksPath .githooks`). Previously the hook lived only in
  `.git/hooks/` — untracked, silently absent for fresh clones.
  `scripts/pre-commit.sh` remains the full pre-push verify and is
  intentionally not wired into the hook.

- **`utils.TestDocsCountDrift` now guards every prose count** — icons
  (README heading said 106 while the same README said 102), HTML golden
  baselines (ROADMAP/FEATURES said 175; actual 242), FEATURES visual goldens
  (114 → 125), and AGENTS golden files (102 → 242) are all machine-checked
  against the tree. The informational `TestSkillComponentCount` ghost guard
  (computed counts, compared nothing, skipped on missing fixture) is deleted;
  `TestDocsCountDrift` covers SKILL.md totals, per-package headings, and
  icons for real. A new `TestVersionMatchesReadmeBadge` closes the
  hand-edited version-badge drift gap.

- **Lint baseline is now literally zero across all 8 linted modules.** The
  seven pre-existing findings (gocognit ×5 in oversized test functions,
  one `noctx` on `exec.Command`, one stale `nolint:goconst` directive) are
  fixed by refactoring — table-driven constructors test, extracted scan
  helpers, `exec.CommandContext` — so CI's "0 findings" claim is true again.

- **The two same-named `templ-components-theme.css` files now cross-reference
  each other in their headers.** The repo-root file (palette-override
  `@theme` example) and the `templates/` file (ADR-0008 semantic-token
  layer, release.sh compile input) are easy to confuse; each header now
  states what it is, what it is NOT, and where the sibling lives.

### Removed

- **Ten dead compiled-CSS artifacts deleted** (~208 KB of recurring
  daemon-recompile churn). The repo tracked compiled `.out.css` output for
  four theme presets, the `tc` CLI starter kit, a root theme file, a
  byte-identical duplicate of the demo stylesheet (`demo.out.css`), and a
  website stylesheet (`global.out.css`) — none had any in-repo consumer: the
  preset scaffolder (`tc new`) they were committed for never shipped, the
  CLI only reads `app.css`/`custom.css` from its embedded starter, the demo
  serves `static/app.css`, and the website compiles its own CSS via
  `@tailwindcss/vite`. The three legitimate compiled distribution targets
  remain (`examples/demo/static/app.css`, `templates/styles.css`,
  `templates/templ-components-theme.out.css`), `scripts/release.sh` now
  recompiles exactly those, and a new `utils.TestCompiledCSSInventory` guard
  fails the build if any stray `.out.css` re-enters the tree.

### Fixed

- **`display.KanbanBoard` no longer widens the page on phone-width viewports.**
  The board's fixed-width columns (~1200px intrinsic) propagated their
  min-content width through any grid/flex ancestor that lacked `min-w-0`,
  so on a 375px phone the whole document scrolled sideways instead of the
  board scrolling internally. The board root now carries `min-w-0` — found
  by the new mobile sweep, not by a human.
- **Labeled form controls are now always associated with their labels.**
  `forms.Input`, `Textarea`, `Select`, `DatePicker`, `FileInput`, `Checkbox`,
  `Radio`, `RadioGroup` options, `Rating` stars, `Slider`, `TagsInput`, and
  `Combobox` derive the control's DOM `id` from the field `Name` when no
  explicit `ID` is set, so the rendered `<label>` always points at its control.
  Previously, a labeled field rendered without an `ID` produced an unassociated
  label (or an invalid `for=""`) — a WCAG 1.3.1/4.1.2 failure that axe-core
  reports as a critical `label` violation. `FilterDropdown` additionally gains
  an accessible name fallback ("Filter") and `TagsInput` ("Add tag").
- **Form controls with `role="progressbar"`/`role="img"` are never unnamed.**
  `feedback.ProgressBar` now emits an accessible name (AriaLabel → Label →
  "Progress"), and `display.BarChart`/`Heatmap` fall back to "Bar chart" /
  "Heatmap" for their `role="img"` wrappers when no `AriaLabel` is set —
  fixing axe `aria-progressbar-name`/`role-img-alt` violations for consumers
  who skipped the label props.
- **`display.Tabs` emits `aria-controls` only for tabs that own a panel.**
  Content-less tab links previously referenced non-existent panel ids (axe
  `aria-valid-attr-value` critical).
- **`forms.Calendar` uses `role="group"` instead of an invalid bare
  `role="grid"`.** Grid semantics require row structure the day-picker does
  not have (axe `aria-required-children`/`aria-required-parent`).
- **`display.Carousel`'s scroll-snap track is keyboard-focusable** (`tabindex`
  + "Slides" label), satisfying axe `scrollable-region-focusable` for the
  horizontally scrolling element itself.
- **`display.StatCard` trend colors meet WCAG contrast in light mode**
  (`text-green-700`/`text-amber-700` instead of -600 shades that measured
  3.2:1 on white).
- **`charts/echarts.EChart` renders `role="img"` when an AriaLabel is set** —
  `aria-label` on a bare `<div>` is a prohibited attribute (axe
  `aria-prohibited-attr`).
- **Demo pages pass the axe sweep.** Raw demo inputs/selects gained labels,
  scrollable code blocks are focusable, and in-paragraph links are underlined.

- **Tooltip dismiss/re-show scripts no longer throw on document-targeted
  events.** The shared tooltip singleton's `keydown`/`mouseenter`/`focusin`
  listeners called `e.target.closest(...)` unguarded; a `mouseenter` fired on
  `document` itself (every time the pointer enters the window on a page with
  a tooltip) threw a console `TypeError`. All three now route through a
  target guard.

## [1.16.0] — 2026-09-09

### Added

- **`display.KanbanBoard` — dual-transport kanban board.** Horizontally
  scrolling columns of draggable cards with per-card keyboard move buttons
  ("move to previous/next column"), so the board is fully operable without a
  mouse. Both affordances submit one hidden form carrying the move contract
  (`card`, `column`, `index`) — wired through `KanbanBoardProps.Wire`
  (`wire.Action`), it moves cards under htmx (`hx-post`, self-targeting
  `outerHTML` swap) and Datastar (`@post` with form encoding, response-driven
  targeting via `wire.Handler`) from the same markup. The server decodes with
  `display.ParseKanbanMove`. Unwired boards render read-only. ARIA: region
  landmark, labelled columns, polite live-region announcements, card-count
  labels; CSP-safe singleton script; dark-mode + RTL aware; drag feedback CSS
  in `templates/custom.css`. Browser-proven under both runtimes by
  `visualtest/kanban_e2e_test.go`; demo section + `/api/kanban/*` endpoints in
  `examples/demo`.

### Fixed

- **KanbanBoard move buttons are always visible on touch devices.** The
  hover-revealed keyboard-move buttons (`opacity-0 group-hover:opacity-100`)
  were unreachable on coarse pointers — there is no hover on touch. A new
  `tc-kanban-buttons` wrapper groups them and an intentionally unlayered
  `@media (pointer: coarse)` rule in `templates/custom.css` keeps the group
  at full opacity (unlayered CSS beats Tailwind v4's `@layer utilities` in
  the cascade). Browser-proven by emulated-touch computed-style checks in
  `TestKanbanE2ECoarsePointerButtonsVisible`.

### Changed

- **New guard: hover-revealed controls must have a touch fallback.**
  `utils.TestCoarsePointerCompliance` scans every `.templ` file for
  functionality gated behind `group-hover:`/`peer-hover:` reveals
  (opacity or display) and requires either a `tc-*` hook class kept
  visible by an `@media (pointer: coarse)` rule in `templates/custom.css`
  (the pattern `KanbanBoard` shipped) or an explicit documented exemption
  (tooltips and hover cards: ADR-0017 progressive enhancement). The
  convention comment in `templates/custom.css` now states the rule.
- **KanbanBoard ignores cross-board drops and confirms completed moves.** A
  drop whose dragged card lives on a different board no longer submits —
  `dragover` does not claim the drop and `drop` returns early (each wired
  board owns its cards). Every submitted move now also announces
  "Moved <card> to <column>." into the board's live region once the
  re-rendered board lands: a swap-agnostic poll detects the response whether
  the runtime replaces the board element (htmx `outerHTML`) or morphs it in
  place (Datastar outer patches keep the element connected). Proven under
  both runtimes by `TestKanbanE2ECrossBoardDropIgnored` and
  `TestKanbanE2EAnnouncesMove`.

## [1.15.1] — 2026-09-08

### Changed

- **Error paths keep their context.** All 33 BuildFlow/erraudit findings resolved
  with zero suppressions: `errorpage` handlers log write failures via `slog.Warn`
  and the HTML-shell renderer checks its writes (byte-identical output); the demo
  prerenderer includes `outPath`/`outputDir` in wrapped errors; `visualtest`
  capture errors include `execPath`; the multipart upload demo reports
  `header.Size` instead of error-blind `Seek`; the wizard treats a garbage
  `step` field as an explicit restart-to-zero.

### Fixed

- **`visualtest/shots` binary untracked.** The 10MB compiled screenshot tool sat
  in git for months (go-structure-linter error); it is gitignored — rebuild with
  `nix run .#shots`.
- **`.golangci.yml` schema-valid again.** The invalid `exhaustruct_v5.exclude`
  block (dead: no `exec.Cmd{}` literals exist) made `golangci-lint config verify`
  fail; removed.
- **Docs link rot.** Replaced four dead URLs (web.dev popover/container-query
  articles, Tailwind container-queries page) with live MDN/Tailwind targets;
  `lychee.toml` now excludes private-repo 404 false positives.
- **Lint-noise configs.** `.codespellrc` (184 → 0 findings; all verified false
  positives: camelCase fragments, icon names, lockfile hashes, hyphenated house
  style) and `.markdownlint.json` (MD013 line-length off — the sole source of
  23k+ findings in this long-line/tables-heavy repo). One real typo fixed
  (STARTTED → STARTED in a status report).

### Docs

- **AGENTS.md trimmed to 368 lines** (structure-linter max: 377). Release-cut
  mechanics consolidated into `docs/release-checklist.md` (which already owned
  them); `.buildflow.yml` `skip_steps` for the two structurally-failing steps
  (`eslint-fix` — no root eslint config, TODO #108; `nix-build` — builds every
  flake system's checks, so cross-system platform mismatch is guaranteed).
  samber/lo adoption formally rejected (closed dependency budget).

## [1.15.0] — 2026-09-08

### Added

- **`icons.Render` — the extension point for consumer icon sets.** New
  `CustomIcon` value (ViewBox defaulting to 0 0 24 24, []string path
  data — strings.Split(IconPathJS(s), "|") compatible — Fill defaulting
  to currentColor, optional accessible Title that drops aria-hidden and
  adds role=img) renders arbitrary SVG icons with the same markup
  contract as the built-in catalogue. Empty path segments are skipped
  gracefully (no panic in render paths). Demand: the CV consumer
  maintains its own simple-icons brand set and hand-rolls three SVG
  scaffolds around it.
- **`layout.PageProps.SEO` — crawler/SEO head tags natively.** New
  `SEOMeta` struct (`NoIndex bool`, `Canonical string`,
  `Alternates []SEOAlternate`, `JSONLD string`) rendered by `layout.Base`:
  robots noindex, `<link rel="canonical">`, one
  `<link rel="alternate" hreflang>` per entry, and verbatim
  `<script type="application/ld+json">` (documented trust contract — the
  string bypasses templ's auto-escaping by design; marshal server-side).
  Zero value emits nothing, so existing pages stay byte-identical.
  Consumers no longer hand-roll these in `HeadContent` (demand: the CV
  project implements all four twice, `nsfw-classifier` cites missing head
  support in TODO #156). Guarded by `layout/base_seo_test.go`.
- **`display.CollapsibleSection`: built-in opt-in state persistence.** New
  `PersistState bool`: with `StorageKey` and `Nonce` set, the component
  ships a CSP-safe nonce'd singleton script that restores the saved
  open/closed state for every `details[data-collapsible]` on the page
  (re-applied after HTMX swaps) and writes back on toggle via a
  capture-phase listener (toggle does not bubble); localStorage wrapped
  in try/catch for Safari private mode. Default stays false — consumers
  with their own persistence script (the documented data-collapsible
  contract) are unaffected, and pages without a nonce never receive
  un-nonced inline JS. Demand: the CV consumer re-implements the
  persistence loop in its pipeline dashboard script.

### Fixed

- **`layout.AppShell`: no-sidebar shells no longer collapse.** The two-track
  grid template (`sidebar | content`) was emitted even when `Sidebar` was nil,
  so the single content column landed in the sidebar-width track — the
  dashboard recipe rendered squeezed to ~16rem. The grid template is now only
  emitted when a sidebar slot exists (`shellClassFor`). Caught by the new
  full-page demo screenshot audit; guarded by new unit tests asserting the
  two-track grid is emitted only when a sidebar slot exists.
- **`display.Heatmap`: cells render by default.** The component colors cells
  via `rgba(var(--ds-brand-rgb), alpha)` but `--ds-brand-rgb` was defined
  nowhere, so every cell was transparent (only the peak ring showed).
  `templates/custom.css` now defines `--ds-brand-rgb` / `--ds-brand`
  (violet-600 light / violet-500 dark — override either variable to rebrand).
- **`htmx.LoadingButton`: spinner hidden at rest.** The spinner was rendered
  un-gated and stayed visible next to the default text; it is now wrapped in
  `htmx-indicator` like the loading text, so only the default text shows
  until a request starts. The `tc-btn-loading` wrapper remains as the
  documented `hx-indicator` hook.
- **Visual harness: focus states now fire focus events.** The harness's
  focus action relied on programmatic `.focus()`, which current Chromium
  headless performs WITHOUT dispatching focus/focusin events — components
  that open on a delegated `focusin` (Combobox) never opened and the
  capture deadline-exceeded. The harness now dispatches `focus` + a
  bubbling `focusin` after the programmatic focus, and the open-state
  Combobox goldens are committed (`combobox/open_{light,dark}.png`).
- **Demo fixes:** removed a leftover "HELLO" debug line from the hero; the
  embedded AppShell demo now uses the MD sidebar width (its `w-64` SidebarNav
  overflowed the SM track) and opts out of `min-h-dvh` (the shell stretched
  ~900px inside the demo card); the two inline DateRange demo items render
  on separate lines; the index filter-bar Status select no longer spans the
  full page width inside `FormLayoutInline`; the auth recipe panel now reads
  its component count from the drift-guarded constant (was a stale "116");
  the Full Nav demo shows a brand.
- **`layout.AppShell`: no `--tc-sidebar-w` without a sidebar.** The width
  custom property is now emitted only when a Sidebar slot exists (matching
  the conditional two-track grid), so sidebar-less shells no longer leak a
  misleading token into consumer CSS.
- **Demo: `/api/save` feedback is visible.** The LoadingButton demo swapped
  with `hx-swap="none"`, making the "Saved." response invisible; it now
  targets a `role="status"` result span next to the button.
- **`tc` scaffolder: 35 stale embedded sources re-synced.** The new mirror
  guard found `_sources/` lagging the packages (tooltip aria script,
  appshell no-sidebar fix, and more) — the scaffolder had been serving
  outdated components.

### Added

- **`nix run .#shots` — sanctioned demo screenshot tool** (`visualtest/tools/shots`):
  full-page light+dark captures of every demo route via a fresh browser per
  page (a long-lived shared browser degrades across very tall captures).
  For manual visual inspection between releases; goldens stay owned by
  `nix run .#visual`.
- **External-dependency bump protocol (`docs/external-dependency-bumps.md`).**
  One page for `go-datastar/static` + `go-error-family` bumps:
  verify-at-source → subtree diff + sha256 → bump → re-audit vs the facts
  doc → contract guards. Linked from the AGENTS.md Datastar blockquote and
  `docs/recipes/datastar-integration.md`. Companion pieces: a bundle
  provenance block (pin, size, sha256, extraction commands) in
  `docs/datastar-runtime-facts.md`, a re-audit contract section in the
  `datastar` package doc, and `tc add <datastar component>` now drops a
  vendored `DATASTAR-BUMP-PROTOCOL.md` checklist next to the copied sources.
- **`htmx.PolledRegion`: aria-busy loading cue.** Eager regions render
  `aria-busy="true"` (+ `data-tc-polled-busy` marker), cleared by a
  CSP-safe singleton script on the first completed poll
  (`htmx:afterRequest` fires for success AND error) — parity with
  `datastar.LiveRegion`'s busy cue, so screen readers wait for the fresh
  content instead of announcing the stale initial render twice.
- **New drift guards** (all fast, deterministic):
  `TestGoWorkDirectiveMatchesRootGoMod` (go.work ↔ go.mod toolchain sync),
  `TestGoDatastarStaticPinSurface` (the static pin appears in exactly 3
  go.mods), `TestSourcesMatchPackageFiles` + `TestPackageImportsMatchSources`
  (the `tc` scaffolder's embedded `_sources/` must mirror the packages, and
  `--list-deps` prints a verified go.mod import checklist),
  `TestHeatmapBrandVarsDefined` + `TestNoUndefinedCSSVarReferences`
  (every `var(--token)` in library sources, custom.css, or golden renderings
  must be defined somewhere — the `--ds-brand-rgb` silent-failure class),
  `TestVisualFailArtifactsIgnored` (`.fail/` stays gitignored and
  untracked), and `TC_CSS_FRESHNESS_STRICT=1` makes the local
  `TestCSSFreshness` fail-capable.
- **Fuzz tests for the Datastar action-expression builders**
  (`FuzzGetActionExpr`, `FuzzActionExpr`): arbitrary URL + retry +
  cancellation input never panics and always emits a structurally valid
  expression (prefix/suffix shape + quote accounting).
- **`htmx` package doc: the `tc-btn-loading` hook is public.**
  `LoadingButton`'s wrapper class is documented as the stable `hx-indicator`
  scoping hook (with example) instead of an incidental implementation
  detail.
- **Upstream watch workflow: dry-run input + templ/golangci-lint jobs.**
  `workflow_dispatch` accepts `dry-run` (compare without creating issues) so
  the previously-never-run jq/proxy parsing can be exercised safely; the
  watcher now also tracks templ and golangci-lint releases with per-tool
  re-audit instructions (all three pins currently in sync). Local pin
  extraction + proxy queries validated end-to-end.
- **AppShell's first visual goldens** (`appshell/{light,dark,no_sidebar_light}.png`)
  plus a DOM-measure test asserting the SidebarNav (`w-64`) fits its MD
  grid track (the "SM track overflow" bug class, measured instead of
  estimated). **Heatmap dark golden** added, pinning the dark-mode
  `--ds-brand-rgb`/`--ds-brand` values.
- **`scripts/ci-repro.sh --lint` now runs actionlint** (same as CI's
  Actionlint step); `nix run .#shots` captures the `?transport=htmx` and
  `?transport=datastar` index variants; both tools documented in
  CONTRIBUTING.md + `docs/visual-testing.md`.
- **Demo contracts:** the index page must render the Datastar runtime
  `<script type="module">` with nonce, pinned CDN URL shape, and preconnect
  (`TestDemoIndexSDKScriptRender`); the Datastar LiveRegion copy explains
  the invisible 15s keep-alive comment frames.

## [1.14.0] — 2026-09-07

### Added

- **Multi-step wizard recipe + demo.** Server-owned step machine:
  `feedback.StepIndicator` + one step's wired form re-render into the
  region per request; each step validates before advancing (a client-sent
  step number is a hint, not authorization), errors never advance and
  travel as 200 OK fragments. Recipe:
  `docs/recipes/multi-step-forms.md`. Demo: the wire page's "Multi-step
  wizard" card (`/api/wire/wizard`).
- **`forms.DirtyGuard` + `FormProps.DirtyGuard` — unsaved-changes guard**
  (forms is now 23 components). Render the page-level script once; forms
  opt in with a flag. Any input/change marks the form dirty (capture-phase
  delegation, WeakSet-tracked); submitting — native or wired, both
  dialects dispatch submit — clears it; leaving with a dirty form raises
  the browser's native confirmation dialog (dialog text is browser-owned).
  Idempotent across HTMX swaps and Datastar patches (ADR-0005 singleton);
  CSP nonce carried. Demo: the wire page's dual-transport form is guarded.
- **`wire.Action.Selector` — client-side targeting under Datastar.**
  Renders the v1.0.3 `{selector: …}` fetch option (Datastar only — the
  htmx twin is `Target`), which patches the response into the matching
  element and overrides `Datastar-Selector` response-header targeting when
  both are present (bundle-verified: the option is checked first in the
  response dispatcher). Under `contentType: 'form'` it also selects which
  form serializes. Empty keeps response-header targeting authoritative
  (ADR-0036 narrowed by ADR-0038). Demo: the busy card now routes both
  dialects with zero response headers.
- **`forms.FormEnctype` — typed enctype for file uploads.** New
  `FormProps.Enctype` enum (`FormEnctypeUrlencoded` HTML default,
  `FormEnctypeMultipart` for `FileInput` uploads). The attribute renders
  only when multipart is selected (no redundant default churns consumer
  output). Both runtimes honor it: htmx serializes natively; the pinned
  Datastar bundle sends a FormData body exactly when enctype is multipart.
  Demo: the wire page's "File upload" card (`/api/wire/upload`, 200-OK
  error fragments, `MaxBytesReader` size cap). Recipe:
  `docs/recipes/file-upload.md`.
- **GET search-form pattern + demo.** `forms.Form` with
  `Method: forms.FormGet` plus a wired submit: htmx serializes the query
  string natively and Datastar's GET + `contentType: 'form'` carries fields
  as query parameters too — identical URLs against one endpoint. Demo: the
  wire page's "GET search form" card (`/api/wire/search`) with the
  re-render-on-response round-trip.
- **`FilterDropdown.Wire` — dual-transport auto-submit for the filter
  select.** When `Wire` is set (non-empty URL), the component owns the
  wiring in both dialects (`change` event + form encoding by default) and
  the legacy `HxGet`/`HxTarget`/`HxSwap`/`HxTrigger` fields are ignored
  (`HxInclude`/`HxIndicator` still render — htmx-dialect extras). The
  select wraps in a GET form with a `<noscript>` Apply button, so the
  no-JS path still applies the filter with a full page load while either
  runtime swaps the results region in place. Wrapper-form over
  signal-binding decided in `docs/transport-wiring.md` (`contentType:
  'form'` needs a `closest("form")`; the form also gives htmx whole-form
  serialization for multi-field filter bars for free).
- **`forms.FilterInput` — debounced dual-transport search input** (forms is
  now 22 components). A `<search>` landmark wrapping a GET form whose input
  auto-submits as the user types: htmx renders
  `hx-trigger="input changed delay:300ms"` + `hx-target`; Datastar renders
  the `data-on:input__debounce.300ms` modifier (spelling decoded from the
  pinned v1.0.3 bundle) with the form encoding path, so the query travels as
  a clean `?q=` parameter on either runtime against one `wire.Handler`
  endpoint. `DebounceMS` defaults to 300 (0 disables), `Value` preserves the
  query across re-renders, label + `aria-describedby` wiring built in, and
  the form still submits natively without JavaScript. Demo: the wire page's
  "Debounced filter" card + `/api/wire/filter`. Full lens: goldens (4),
  a11y, BDD, edge cases, godoc example, contract inventory.
- **`wire.Action.DebounceMS` — debounced triggers in both dialects.** htmx
  renders the `delay:<n>ms` trigger modifier (plus `changed` on value
  events — input/change/keyup — so an unchanged value never re-requests);
  Datastar appends `__debounce.<n>ms` to the event key. Zero (default)
  emits nothing. Under htmx it requires an explicit `Event`.
- **`forms.FormProps.NoValidate` — symmetric validation opt-out.** Renders
  the HTML `novalidate` attribute on the form. Under Datastar it lifts the
  pinned bundle's form-encoding `checkValidity` gate (the runtime only gates
  when the form lacks `novalidate`); under htmx it suppresses the native
  `reportValidity` UI — letting server-side validation own the error UX (see
  `docs/recipes/server-side-validation.md`). Composes with `Validate`
  (`hx-validate="true"`) and with `Wire`. Golden: `form_novalidate_with_wire`.

## [1.13.3] — 2026-09-07

### Added

- **Browser-proven dual-transport form submission + validation round-trip.**
  New Chromium e2e tests (`visualtest/wire_form_e2e_test.go`) prove
  `forms.FormProps.Wire` end-to-end against the real runtimes: fields fill +
  submit under both self-hosted htmx and the pinned Datastar bundle, invalid
  input re-renders the form fragment with `ValidationSummary` + inline field
  errors (values preserved), and the re-rendered form stays interactive for a
  corrected resubmit — on either transport, against one `wire.Handler`
  endpoint. Two verified runtime facts drove the design: htmx 2.0.10's
  default `responseHandling` does NOT swap 4xx/5xx responses
  (`{code:"[45]..", swap:false, error:true}` in the pinned bundle), and the
  pinned Datastar bundle dispatches a fetch lifecycle error event at
  status >= 400 — so error fragments travel as 200 OK for zero-config parity
  on both runtimes.
- **Demo: server-side validation round-trip on the dual-transport form.**
  `/api/wire/form` now validates (required name, domain-bearing email) and
  re-renders the form inside its swap region: invalid input gets the summary
  + inline errors + preserved values; valid input gets the success verdict
  plus a fresh form. Demo tests cover both transports' bodies and headers,
  and `form_validation_errors` pins the library-level error-fragment markup
  (aria-invalid, error ids, value echo) as a golden.
- **`wire.Action.ContentType` — form-field serialization for both transports.**
  The pinned Datastar v1.0.3 runtime accepts `{contentType: 'form'}` on fetch
  actions (verified against the embedded bundle — see the new facts in
  `docs/datastar-runtime-facts.md`): the enclosing form's fields serialize
  with an HTML5 validation gate, the submitter button's name/value appended,
  enctype-aware bodies (multipart for file uploads), and GET requests carrying
  fields as query parameters. `ContentTypeForm` renders that option under
  Datastar; htmx ignores the field (hx-* requests serialize forms natively).
  Guarded by new pinned tokens in `datastar.TestPinnedRuntimeBundleContract`
  (`contentType`, `FetchFormNotFound`, `FetchInvalidContentType`).
- **`forms.FormProps.Wire` — dual-transport form submission** (TODO #153's
  named survey candidate). The same `forms.Form` submits under htmx
  (`hx-post` + implicit submit trigger) or Datastar
  (`data-on:submit="@post(..., {contentType: 'form'})"`), with the form's
  fields — including the CSRF hidden input — traveling in both dialects.
  Form-level defaults: unspecified `Event` → `submit`, unspecified
  `ContentType` → form encoding (explicit `ContentTypeJSON` submits signals
  instead). `Action`/`Method` remain the no-JS fallback; `Wire.Target`
  renders for htmx only (Datastar targeting stays response-driven via
  `wire.Handler`). Empty `Wire.URL` wires nothing. Demo:
  `examples/demo/wire_demo.templ` "Dual-transport form" section +
  `/api/wire/form` endpoint, with both-dialect rendering and endpoint
  contract tests.

### Fixed

- Refreshed `datastar/go.sum` against the published `utils` v1.13.2 tag (the
  post-release tidy sweep had not run for the datastar module; per-module
  `GOWORK=off` testing failed setup until now).

## [1.13.2] — 2026-09-05

### Fixed

- **`datastar.DatastarVersion1_0_2` restored as a deprecated compile-compat
  alias.** The v1.13.1 rename to `DatastarVersion1_0_3` (forced by the
  name-matches-value truth pin when the runtime pin moved to 1.0.3) broke
  downstream modules at COMPILE time — `go-health-dashboard` v0.5.0
  references the old name, and MVS resolves its `templ-components/datastar`
  require to the highest version. The alias is a deliberate literal
  `"1.0.2"` (never derived from `static.Version`), so consumers keep
  compiling and keep rendering the 1.0.2 CDN runtime they asked for; the
  truth pin now guards the literal too. Downstream fix: move to
  `DatastarVersion1_0_3` (go-health-dashboard follow-up).

## [1.13.1] — 2026-09-05

### Fixed

- **Datastar runtime pin reconciled: `go-datastar/static` v0.4.0 → v0.5.0
  (Datastar 1.0.2 → 1.0.3).** The bump landed in a merge commit without the
  re-audit its guard tests demand, leaving the `datastar` package red
  (`TestDatastarScriptURL`, `TestGoldenSweepSDKScript`,
  `TestDatastarVersionConstantNameMatchesValue`,
  `TestPinnedRuntimeBundleContract`). Full re-audit performed against the
  new 33538-byte bundle (sha256 `5d6b7794…`): all pinned tokens survived
  (`datastar-patch-elements`/`-signals`, `datastar-fetch`, retry literals,
  `requestCancellation`); `datastar-sse-error` remains absent; retry
  defaults unchanged (1s ×2, 30s cap, 10 retries). One fact CHANGED:
  v1.0.3 fetch actions accept a client-side `selector` option (v1.0.2 had
  none) — recorded in `docs/datastar-runtime-facts.md`; `wire.Action`
  still renders `Target` htmx-only (ADR-0036 response-driven targeting
  stands). `DatastarVersion1_0_2` renamed to `DatastarVersion1_0_3` (the
  name-lies-about-value guard forced the rename), bundle sha256 pin
  updated, goldens regenerated.

- **`display.StatCard` dl group is now flat (completes the v1.13.0 axe
  fix).** The v1.13.0 restructure moved the dt into the dl's group div but
  kept the value row's own wrapper div inside it — and axe-core still
  flagged every card: `dlitem` requires the dd's ancestor chain to pass
  through only divs that are DIRECT dl children, so the nested wrapper
  re-violated the rule (verified live against axe 4.13 from a consumer's
  e2e gate). The group div now contains only the dt+dd pair; the Change
  badge (trend arrow + sr-only text) rides inside the dd as a styled span
  with `flex flex-wrap items-baseline` on the dd, which preserves the exact
  baseline alignment without the extra div. `TestStatCard_DLGroupContainsDtAndDd`
  now also rejects any nested div inside the group so the regression class
  is dead structurally, not just by eyeball; goldens updated (11 files).

- **`feedback.Alert` dismiss-script nonce regression (issue #9).** The
  dismissible Alert rendered its dismiss handler as
  `<script nonce="{ props.Nonce }">` unconditionally, so a render without
  an explicit nonce emitted `nonce=""` — which a strict CSP rejects as an
  unknown source, silently killing the dismiss button. The script now
  follows the omit-when-empty rule every other script follows, with one
  Alert-specific twist: when `props.Nonce` is empty it falls back to
  `templ.GetNonce(ctx)`, picking up the page nonce `layout.Base` places on
  the render context, and emits a bare `<script>` only when neither source
  provides one. A table-driven regression test pins all three paths (prop
  nonce wins, context fallback, neither omits the attribute); the
  dismissible golden updated. Fixes #9.
- **`datastar.LiveRegion` busy-script nonce regression (issue #7).** The
  auto-start busy script rendered `nonce=""` unconditionally, breaking
  no-nonce renders (a strict CSP rejects `nonce=""` as an unknown source)
  and ignoring the omit-when-empty rule every other script follows
  (`ThemeScript`, `ThemeToggle`, `SDKScript`). The script now omits the
  attribute entirely when `Nonce` is empty via a conditional
  `templ.Attributes` splat — single JS source, no if/else duplication — and
  carries the nonce untouched when provided. Two regression tests pin both
  branches (`TestLiveRegion_BusyScriptOmitsEmptyNonce`/
  `TestLiveRegion_BusyScriptCarriesNonce`); goldens updated. Fixes #7.

## [1.13.0] — 2026-09-04

### Added

- **`wire.Handler` — the both-transports endpoint middleware.** The header-branching recipe (branch on `Datastar-Request`, set `Datastar-Selector`/`Datastar-Mode`, pass everyone else through) is now a library function: wrap your fragment handler and it serves htmx, Datastar, and plain-browser callers. `PatchTarget{Selector, Mode}` names the region (typed `PatchMode` enum: inner/outer/prepend/append/before/after/replace, all seven verified against the pinned v1.0.2 bundle; empty Selector degrades to Datastar's id-matched patching), `IsDatastar`/`IsHTMX` expose the predicates for custom branching. The demo endpoint delegates to it, and a browser-level E2E proves the whole contract end-to-end.
- **Browser-level wire E2E + visual goldens (visualtest module).** Two chromedp tests drive real Chromium against a page composed from the production pieces — `layout.Base` (self-hosted htmx), `datastar.SDKScript` (pinned bundle served locally, readiness gated on the runtime's `datastar-ready` event), and wired `display.Button` components — clicking both buttons and asserting the fragment lands in `#wire-htmx-out` / `#wire-datastar-out` through `wire.Handler`. A `wire/dual_transport_{light,dark}` screenshot pair pins the section visually (91 visual goldens now).
- **Wired-Button golden snapshots + contract invariants.** Six golden snapshots pin the wired Button render (htmx full/post, datastar, custom event, empty-URL inert, link+wire), and the wire invariant pack pins the cross-dialect guarantees: empty URL → nil for every enum combination, the URL appears in BOTH dialects for every Method/Event/Target combo, Target never renders under Datastar, wire rendering never emits a `<script>` (CSP-safe by construction), plus `Attributes()` benchmarks and a Target-aware `FuzzAction`.
- **`utils/wire` — the transport-agnostic wiring contract: one `wire.Action` spec, both HTMX and Datastar attribute dialects (ADR-0036).** Consumers no longer hand-write dialect-specific attributes per component: `Action{Method, URL, Event, Target}.Attributes()` renders `hx-get`/`hx-target` under htmx (the zero-value Transport default, ADR-0030) or `data-on:click="@get('…')"` under Datastar, composable with every existing component through `BaseProps.Attrs` — `display.Button` additionally takes it directly via a new `Wire` field, so the identical props render under whichever runtime the page loaded. The contract encodes the verified runtime facts rather than guessing: Datastar v1.0.2 fetch actions accept no target option, so `Target` renders only for htmx and Datastar targeting is response-driven — the package exports the `Datastar-Request`/`Datastar-Selector`/`Datastar-Mode`/`HX-Request` header constants that let one HTTP handler serve both transports (the demo's `/api/wire/fragment` endpoint does exactly that, and its test pins the branching). Typed enums ship `TransportIsValid`/`MethodIsValid`/`EventIsValid` with table tests and a fuzz target; `docs/transport-wiring.md` documents the mapping table, the handler recipe, and the consumer-side light-DOM Web Components recipe (library surface unchanged — ADR-0033 stands).
- **Vulnerability gates: a release can no longer ship known-vulnerable dependencies unexamined.** The v1.12.0 push was followed within seconds by 4 HIGH GitHub alerts (`fast-uri`, website npm chain) and nobody had ever asked the question before cutting — so now three layers ask it: `release.sh` step 7 aborts the cut when govulncheck (pinned v1.7.0) finds a symbol-reachable vulnerability in the root module or any sub-module (missing binary fails loud with install instructions); CI's Build & Test runs the same gate on every push; and `scripts/ci-repro.sh --vuln` reproduces both locally, adding `pnpm audit --prod` over `website/` (the layer that actually carried the fast-uri exposure). Verified live: all modules clean, website audit clean after the fast-uri@3.1.7 bump.
- **The release tree assertions are now fixture-tested, and a regression to the SIGPIPE bug class fails CI.** The step-8b assertions that aborted the v1.12.0 cut move into `scripts/lib-release-assertions.sh` (release.sh sources the lib; behavior unchanged), and `scripts/test-release-assertions.sh` builds a throwaway git repo in under a second whose CHANGELOG fixture is 150KB with the heading at the top — the exact pipe geometry where `grep -q` dies of SIGPIPE under pipefail while `grep -c` reads on. Mutation-tested (original 4/4, `grep -q` mutant 2/4) and wired into CI's Lint job plus `ci-repro --lint` so the class is caught on every push, not on the next release attempt. The CI Actionlint step was also pinned to v1.7.12 (was `@latest`, the drift class the golangci-lint pin eliminated) and actionlint joined `nix run .#lint` via nixpkgs (same 1.7.12), closing the local untested-YAML gap (TODO #141's local half).

### Fixed

- **release.sh's vulnerability and tidy gates now survive their first live exercise.** The per-module govulncheck loop ran with `GOWORK=off`, which cannot resolve sibling requires already bumped to the unpushed release version — the gate aborted its first real cut (v1.13.0 attempt one died even earlier, at the icons build: a fresh release worktree lacked the gitignored `go.work` the script's workspace-mode verify phase assumes). govulncheck now runs in workspace mode like the build/test phase above it, and the step-10b tidy sweep no longer aborts the cut: `go mod tidy` ignores go.work entirely and sub-modules carry no replace directives at HEAD, so nothing — root included — can resolve unpushed siblings before the tags propagate. It warns-and-continues instead; the canonical go.sum refresh stays post-propagation, where the v1.12.0 lesson already put it.
- **`display.StatCard` definition-list structure (issue #6).** The label/value pair rendered as a `<dl>` whose group `<div>` wrapped only the `<dd>` while the `<dt>` sat outside the group — invalid `<dl>` content that axe-core flags as a serious `definition-list` violation, forcing every downstream accessibility audit to carry a custom tolerance. The group `<div>` now wraps both the `<dt>` and the `<dd>` (`flex flex-col mt-1` preserves the exact previous stacking: label above, value row below), which is the spec-valid dl grouping and retires the axe finding without any visual change. Structural regression test `TestStatCard_DLGroupContainsDtAndDd` pins the dt+dd-in-one-group contract; goldens updated. Fixes #6.
- **Post-release CI repair: master went red on all three jobs right after the v1.12.0 push.** Build & Test's "Verify no untracked changes" and Lint both traced to the v1.11.0 go.sum-drift class: the post-cut tidy sweep had run before the tags reached the module proxy, so the five published sub-modules' `go.sum` files still held v1.11.0 sibling checksums, and CI's tidy — which can now resolve v1.12.0 — produced a dirty tree plus missing-go.sum-entry lint errors in the icons module. All modules re-tidied against the propagated tags. Visual Regression failed on a separate race: the combined `eyebrow_scrollback_pageheader` capture fired mid-Scrollback-stagger (the entrance animation runs up to ~2.5s, but the settle guard only covered overlay captures with an 800ms element-scoped deadline). `waitAnimationsSettled` now runs on every capture and polls `document.getAnimations()` until every **finite** animation finishes (8s deadline, throttling headroom included) while skipping infinite ones — spinners and shimmer would otherwise burn the whole deadline on every capture; the harness timing test pins all four paths.
- **release.sh's pre-tag tree assertion could self-sabotage via SIGPIPE.** `git show <file> | grep -q` under `set -o pipefail` reports exit 141 once the file exceeds the 64KB pipe buffer — `grep -q` exits at the first match and closes the pipe while `git show` is still writing. The v1.12.0 cut tripped exactly this: CHANGELOG.md had grown to 155KB, the (perfectly correct) release commit was created, and the assertion aborted the cut before tagging. All three `git show | grep -q` assertions (CHANGELOG heading, FEATURES.md version, replace-leak sweep) now use `grep -c`, which reads the whole input so the pipeline exit reflects the match alone. Recovered cut: the release commit's tree was re-verified manually (version files agree, tagged go.mods replace-free), the 7 tags created on it, and replaces re-added with a no-op tidy sweep across all 8 modules.

## [1.12.0] — 2026-09-03

### Added

- **`display.StatCardProps.Tone` + typed `StatTone` enum — stat-card icon tiles can now carry semantic tones.** Dashboards routinely need green uptime, red failures, amber warnings, or purple custom metrics, and had to fork the whole component because the tile was hard-coded blue. `StatToneBlue` (the default), `StatToneGreen`, `StatToneYellow`, `StatToneRed`, `StatTonePurple` map onto tinted tile backgrounds with matching icon colors and dark-mode variants; empty and unknown values keep the blue default, pinned by a byte-identical test so existing call sites keep their exact previous HTML. Fixes #3.
- **`display.Button` outline variants (`ButtonOutlineDanger`/`ButtonOutlineWarning`/`ButtonOutlineSuccess`/`ButtonOutlineInfo`) — secondary colored actions no longer need local forks.** Row-level Undo, Restore, or Report-spam buttons that sit next to a filled primary action read wrong as filled chips and disappear as ghost buttons: the outline variants give them a neutral shell with a colored ring and text, matching the dark-mode and focus-visible treatment of the existing variants. Fixes #4.
- **Go toolchain bumped to 1.26.7 across the flake and all 8 modules — closes the GO-2026-5972/6089/6090 exposure.** The demo's `http.Server` reaches `net/http` and `crypto/tls` advisories fixed in 1.26.6, but the locked nixpkgs still packaged 1.26.5 and a wholesale input bump would have drifted `pkgs.templ` (breaking the v0.3.1020 generate pin) and `pkgs.golangci-lint` (breaking lint reproducibility). The flake now pins a dedicated `nixpkgs-go` input (same isolation pattern as `nixpkgs-chromium`), and the `go` directive moves to 1.26.7 in root, utils, icons, errorpage, charts/echarts, datastar, htmx, and visualtest. CI's `setup-go@1.26` resolves the same patch.
- **`scripts/ci-repro.sh` — pre-push reproduction of CI's exact step sequence.** The root-form workspace test run misses every sub-module (the documented `go list ./...` blind spot), so this script mirrors the Build & Test job step-for-step: generate, tracked-file check, tidy (visualtest included), tree verification, vet, build, race tests, per-module GOWORK=off isolation tests, the visualtest compile check (with proxy-flake retry), docs-health drift guard, coverage threshold, and example builds. `--lint`, `--css`, and `--visual` add the other jobs; `--cold` swaps in a throwaway GOCACHE. The coverage threshold check uses awk instead of CI's `bc` so it cannot silently pass on machines without bc.
- **`Upstream watch` workflow for `go-datastar/static` — a new upstream bundle now opens a tracking issue instead of relying on someone noticing.** A weekly scheduled job compares the pinned version in `datastar/go.mod` against the module proxy's `@latest` and opens a single non-duplicating issue (with the re-audit checklist against `docs/datastar-runtime-facts.md`) when they diverge; the bundle-byte contract test stays the hard backstop. Its first exercise arrived immediately: static v0.3.0/v0.4.0 published against the v0.2.0 pin (bumped the next day — see Changed).
- **CI guard: a PR that touches library component code must also diff CHANGELOG.md.** Mechanical enforcement of the always-warm `[Unreleased]` rule (PR #5 shipped component changes with an empty section). Runs via the PR files API — no git history fetch — and fails with the fix in the error message.
- **visualtest sibling-pin policy, enforced instead of tribal.** `scripts/check-version-sync.sh` (pre-commit + CI) now fails if any go.mod — visualtest included — pins a templ-components sibling at a version other than `utils.Version`; `release.sh` step 5b bumps visualtest's pins with everything else, and `visualtest/go.mod` carries local sibling replaces so post-tag re-tidying and release-commit CI resolve locally before the tags reach the proxy (the v1.11.0 nine-day-red class, closed structurally). Policy documented in `docs/modularization/README.md`.
- **`docs/release-checklist.md` — the v1.9.0–v1.11.0 release lessons distilled into one operational page.** What release.sh does, the incident each hardening step exists because of (verify-before-strip, single-EXIT-trap, re-add+tidy, tag lockstep, daemon races), the pre-push audit, and the 24-hour post-push watch.
- **datastar recipe: the server-side additions from the SSE audit.** The `NewResponseFromHTTP` one-liner, `stream.Heartbeat` for proxy keep-alive, a `datastar-fetch` analytics-hook section (`started`/`finished`/`error`/`retrying`/`retries-failed`, no `datastar-sse-error`), and a cross-link to `docs/datastar-runtime-facts.md`.
- **`cmd/tc` scaffolder now ships the datastar package** (LiveRegion, Indicator, SDKScript, SSEErrorHandling) with post-audit patterns by construction, plus the sibling-deps list for `--list-deps`.
- **Visual goldens: 16 new PNGs covering the last untested color surfaces.** StatCard yellow/purple tones, outline success/info buttons (light+dark), the datastar package's first pixel coverage (LiveRegion filled state, Indicator — SDKScript deliberately excluded as pixel-less), and Eyebrow + Scrollback light/dark plus an Eyebrow+PageHeader+Scrollback composition. Same agent-generated caveat as TODO #80 applies.
- **`Master Red Alert` — a red master now opens its own tracking issue instead of sitting unnoticed for days.** A daily scheduled workflow runs `scripts/check-master-green.sh` against the latest CI and Website runs and opens (then keeps commenting on) a single non-duplicating issue while either stays red — the v1.11.0 cut sat red for 9 days because nothing notified on a failing default branch. `check-module-sync.sh` now also covers the visualtest module (8 modules total): its stale sibling requires had been invisible to the guard and only surfaced as a Visual Regression abort.

### Changed

- **`go-datastar/static` pin bumped v0.2.0 → v0.4.0 — the upstream watch workflow's first exercise, resolved before its first cron run.** Verified at source before bumping: the embedded `datastar.js` bundle is byte-identical across static v0.2.0–v0.4.0 (same sha256) and `static.Version` still reports Datastar 1.0.2 — the only delta is the module's `go` directive (1.26.5 → 1.26.7, matching this repo's pins). `docs/datastar-runtime-facts.md` needed no fact changes, `DatastarVersion1_0_2` stays truthful, and `TestPinnedRuntimeBundleContract` passes unchanged. Pins updated in `datastar/go.mod` plus the indirect requires in root and `visualtest/go.mod`.
- **Datastar hardening: the bundle contract now pins bytes, not just tokens.** `TestPinnedRuntimeBundleContract` additionally pins the SHA-256 of the embedded `datastar.js` (`4df1f98a…`, byte-identical across static v0.2.0–v0.4.0), closing the gap where a byte-level runtime change passed silently as long as every pinned token survived. A new `TestDatastarVersionConstantNameMatchesValue` guards the literal behind `DatastarVersion1_0_2` so a future `static.Version` move cannot let the constant's name lie about its value. Both failures carry re-audit instructions pointing at `docs/datastar-runtime-facts.md`.

- **CI stays fail-fast on tree drift and stops flaking on the module proxy.** The `Go mod tidy (all modules)` step now includes visualtest (with local replaces, so it works offline), letting "Verify no untracked changes" catch the v1.11.0 go.sum-drift class in Build & Test instead of first failing in the separate Visual Regression job; and the visualtest compile step retries twice with backoff before failing (one `proxy.golang.org` INTERNAL_ERROR aborted run 33399151599 that a rerun passed). Also: first-party actions bumped past the Node-20 deprecation (checkout v7.0.1, setup-go v7.0.0, setup-node v7.0.0, upload-artifact v7.0.1, download-artifact v8.0.1 — SHAs verified against the GitHub API; the checkout v7 fork-PR blocking change does not apply to this repo's pull_request flows), and the stale "move Verify no untracked changes before Test" TODO premise was corrected — the step has preceded Test since the initial workflow commit.

### Fixed

- **Master CI recovery after v1.11.0: the sub-module `go.sum` files and the `visualtest` module were left at v1.10.0, keeping every pipeline red for 9 days.** The post-release "re-add replace directives" commit restored local replaces but not the checksum refresh, so CI's per-module `go mod tidy` produced a dirty tree (Build & Test "Verify no untracked changes") and the Visual Regression job aborted on stale visualtest requires. All modules tidied to v1.11.0, a golines violation in the new StatCard back-compat test reformatted, and the demo CSS recompiled for the new outline/tone classes.
- **Website workflow green again: the v1.9.0 release commit bumped `website/package.json` typescript to ^7.0.2 without updating the lockfile, so every `pnpm install --frozen-lockfile` since 2026-08-21 failed with `ERR_PNPM_OUTDATED_LOCKFILE`.** Reverted the manifest to the lockfile's ^6.0.3 pin — `astro check` needs TypeScript 6.x until it supports the 7.x native compiler.
- **Daemon regression defused pre-release (2026-09-03): commit 8a9bb87 re-flipped `website/package.json` typescript to ^7.0.2 and prettier-un-minified `examples/demo/static/app.css` (+4951 lines), leaving origin/master red on Build Website (stale lockfile: 6 manifest/lockfile mismatches, `ERR_PNPM_OUTDATED_LOCKFILE` under frozen-lockfile) and CSS Freshness.** Verified first that astro ^7.3.1 still cannot run `astro check` on TS 7 (crashes: the native compiler does not ship the programmatic API — upstream tracks support in withastro/roadmap#1321), then reverted typescript to ^6.0.3, re-synced `pnpm-lock.yaml` (astro ^7.3.1 plus 5 other pending manifest bumps are now actually frozen), and restored the byte-stable minified `app.css` (two consecutive `nix run .#css` compiles produce identical sha256). `astro check` (0 errors, 30 files) and the full website build (13 pages) verified locally.
- **Lint reproducibility: CI now pins golangci-lint to v2.13.2 (was `@latest`, so every upstream release could change lint behavior overnight — exactly how the exhaustruct deprecation drifted in), and the deprecated `exhaustruct` linter is migrated to `exhaustruct_v5`.** The migration initially surfaced 24 findings, all stale `//nolint:exhaustruct` directives that no longer matched the renamed linter; all 51 directives renamed, zero config exclusions added, all modules lint clean.
- **Post-merge convention repair for the StatTone PR: `StatToneIsValid()` was missing** (every closed-set enum must ship `IsValid` + a test entry in the same change — now map-driven off `statTileLookup` so new tones stay in sync). The golden sweep now pins all five tones plus the unknown-value blue fallback and all four outline button variants (10 new goldens), the demo showcases a Stat Card Tones grid and the outline variants alongside the filled buttons, and the FEATURES.md Button/StatCard rows reflect the new surfaces.
- **`datastar.LiveRegion` no longer emits `@get('   ')` for whitespace-only URLs.** A blank-but-not-empty URL passed the non-empty check and would fetch a garbage relative URL (or throw) on every page load; it now degrades to a plain container exactly like the empty case.
- **`writeDatastarPatch` preserves interior blank lines — `<pre>` content survives the SSE round-trip.** Blank lines used to be dropped (silently corrupting preformatted content); they are now emitted as empty-value datalines, which the pinned runtime joins back to newlines (verified against the bundle's parser bytes). CR/LF in selector/mode is replaced with spaces so a crafted selector cannot inject datalines, pinned by `FuzzWriteDatastarPatch` (2.3M execs) plus a blank-line regression test.
- **LiveRegion carries an `aria-busy` loading cue until its first patch.** Auto-started regions render `aria-busy="true"` plus a singleton-guarded, nonced script that clears it on the first `datastar-patch-*` event (or terminal failure), so screen readers get a loading state instead of silence and then announce the streamed content. Manual-start and empty-URL regions render no busy state. Goldens updated; BDD + a11y lenses added for the cue, the clearer script, and the global SSEErrorHandling announcer/toast paths.
- **Demo hardening from the headers-contract audit of every endpoint.** All HTMX fragment endpoints (`/api/items`, `/api/items/123`, `/api/save`, `/api/demo-stats`, `/api/users`) now send `Cache-Control: no-store` so a browser/proxy cache can never serve a stale fragment into a live swap, each contract (consumer hx-target/swap vs response) is pinned by `TestHTMXEndpointHeaders`, and the 2s-ticker SSE test plus the delayed save test are skipped in `-short` mode. The SSE stream also emits `: ping` keep-alive comment frames every 15s, and the SSEErrorHandling demo nonce comes from `demoBaseProps()` instead of a hardcoded string.
- **SDKScript preconnect contract pinned by tests.** CDN loading emits the `<link rel="preconnect">` to the CDN origin (custom CDNs included), self-hosted `Src` omits it (no third-party leak on fully self-hosted deployments), and the CDN+nonce combination is pinned by a golden.
- **Local pnpm root cause identified (`~/.local/bin/node` is a bun 1.3.13 shim that lacks `node:sqlite`); workaround verified.** Prepending a real node to PATH makes `pnpm install --frozen-lockfile` pass in `website/`, which also confirms the lockfile is in sync with the manifest (no remaining splits after the typescript fix). Durable fix (removing the shim) is recorded in TODO_LIST.md.

## [1.11.0] — 2026-08-22

### Added

- **`datastar.RequestCancellation` enum + `LiveRegionProps.Cancellation` — swapped regions can now abort their old stream.** When an HTMX swap replaces a LiveRegion (a filter change re-rendering it with a different stream URL), the runtime default lets the previous request survive element removal and keep re-patching the region with stale content that races the replacement's stream. `CancellationCleanup` renders `requestCancellation: 'cleanup'`, aborting the in-flight request the moment its element leaves the DOM. Combines with `Retry` for the resilient swapped-region form `@get(url, {retry: 'always', requestCancellation: 'cleanup'})`. `CancellationNone` (the default) keeps the bare expression; invalid values degrade to none; only non-default options are emitted. `TestPinnedRuntimeBundleContract` now also pins the `requestCancellation` token in the runtime bundle.

### Fixed

- **Release-cut integrity after the v1.10.0 daemon race.** `scripts/release.sh` now compiles all five compiled-CSS distribution targets before committing (the v1.10.0 tag shipped `templates/styles.css`, `examples/demo/demo.out.css`, and the website stylesheet one release stale; master was refreshed immediately after the cut), strips the root self-replace directive along with the sub-module ones, and asserts the release commit's tree — version files agree, go.mod files replace-free — before creating the immutable tags. Verified against proxy-fetched v1.10.0: `go get`, consumer builds, and the `cmd/tc` CLI all work despite the tag's blemishes.
- `visualtest` module: sibling requires bumped to v1.10.0, matching the release cut.

## [1.10.0] — 2026-08-22

### Added

- **`display.Eyebrow` — the overline label pattern lifted from the dnsblockd block-page UI.** A small uppercase monospace label rendered above a title (`Deploy #142 · production`), reading as status rather than decoration. Neutral gray by default; the consumer makes it the tonal signal of a page family via `BaseProps.Class` (`Class: "text-red-600 dark:text-red-400"`), matching the `@theme` remap theming model — no color props. Renders nothing when `Text` is empty. Pairs with `PageHeader`, card headers, and split-panel identity zones.
- **`display.Scrollback` — a terminal-style log block with a CSS-only staggered line entrance, generalized from the dnsblockd block page's signature DNS-trace element.** Each `ScrollbackLine` renders a timestamp column, a tone-colored tag column (`ScrollbackTone`: neutral/info/success/warning/danger, unknown values fall back to neutral), and free text in monospace. The entrance animation is pure CSS (`.tc-log-line` nth-child delays in `templates/custom.css`, capped at 8 entries with an `n+9` catch-all): zero JavaScript, `prefers-reduced-motion: reduce` shows all lines immediately, and `Stagger: false` (the zero value — `DefaultScrollbackProps()` opts in) renders instantly. Decorative by default (`aria-hidden="true"`); pass `AriaLabel` when the trace carries real information. Long unbroken tokens wrap via `overflow-wrap: anywhere`.
- **Tailwind scanning determinism docs** — `docs/tailwind-v4-adoption-guide.md` gained the `source(none)` + `@source not` + gitignored-vendor-path guidance proven in dnsblockd's Nix build, and a new recipe (`docs/recipes/vendored-tailwind-scanning.md`) documents the tracked class-inventory file pattern (`gen-library-classes.sh`) that makes vendored-library scanning environment-independent. `docs/recipes/split-identity-page.md` documents the two-zone identity/action page composition (Eyebrow + Scrollback + `layout.Split` + tone-driven accents) behind the dnsblockd block page.

## [1.9.0] — 2026-08-21

### Added

- **`datastar.RetryMode` enum + `LiveRegionProps.Retry` — streams can now self-heal across server restarts.** The pinned runtime's reconnection matrix (verified in the v1.0.2 bundle): a clean stream EOF reconnects **only** under `retry: 'always'`; HTTP ≥ 400 under `'always'`/`'error'`; thrown network errors under every mode; the failure counter resets on every successful connect. The default `'auto'` therefore leaves a LiveRegion permanently stale after a demo/server restart. `RetryAlways` renders `@get(url, {retry: 'always'})`; invalid modes degrade to `auto`; `RetryAuto`/empty keep the bare `@get(url)` form (goldens unchanged). The demo's LiveRegion now uses `RetryAlways`.
- **`datastar.TestPinnedRuntimeBundleContract` — bundle-content guard.** Asserts the embedded `static.Bytes()` contains every token the integration depends on (`datastar-fetch` lifecycle event, `datastar-patch-elements`/`-signals` SSE event names, the retry-mode literals). A `go-datastar/static` pin bump that renames any of them now fails CI instead of silently re-breaking `SSEErrorHandling`, `LiveRegion`, or the demo wire format — the exact failure class that left `SSEErrorHandling` inert since birth.

### Fixed

- **`datastar.LiveRegion` with an empty `URL` rendered `data-init="@get('')"` — the runtime throws `FetchNoUrlProvided` on every page load.** The twin of the Indicator empty-signal bug fixed in this audit (missed then, caught in retrospective): an empty URL now degrades to a plain container with no `data-init`, ready for manual wiring via `data-on:*`.

- **Datastar SSE integration audit: the demo stream never worked, and `SSEErrorHandling` listened for an event the runtime never dispatches.** All findings verified against the pinned Datastar v1.0.2 runtime bundle (`go-datastar/static` v0.2.0). Demo `/api/datastar/stream`: format strings emitted literal `
` text instead of newlines (the browser never dispatched a single event), the event name `datastar-merge-fragments` was removed in Datastar v1.0 (`datastar-patch-elements` + keyed `selector`/`mode`/`elements` datalines is the v1 wire format), the id-less fragment was dropped by the runtime's id-matching default, and the server's `WriteTimeout` killed the stream at 10s (the handler now clears the deadline per-connection via `http.NewResponseController`, streams until client disconnect, and sets `X-Accel-Buffering: no`). Demo `/api/datastar/action`: non-SSE HTML responses are patched via `Datastar-Selector`/`Datastar-Mode` response headers — the endpoint now sends them and its result is actually rendered. `datastar.SSEErrorHandling`: rewritten to listen to the real `datastar-fetch` lifecycle event (`error` with `argsRaw.status`, `retries-failed` after exhausted reconnects; transient `retrying` is console-only to avoid toast spam). `datastar.Indicator`: empty `Signal` rendered `data-show="$"` — the signals object is always truthy, pinning the spinner visible; it now degrades to hidden. `datastar.SDKScript`: now emits `<link rel="preconnect">` to the CDN origin (the `datastarCDNOrigin` helper existed but was never called). Docs (`datastar-integration.md` recipe, package godoc): examples showed `PatchElementsTempl` without `WithSelector` — the runtime throws `PatchElementsExpectedSelector` for non-default modes without one; the recipe also claimed no `'unsafe-eval'` is needed under CSP, but Datastar compiles `data-*` expressions with the `Function()` constructor, which CSP classifies as eval.

### Changed

- **Demo overhaul: every demo endpoint is live, every count is real.** The mock backend gained real endpoints for LoadMore (`/api/items`, batch → next-button → EndOfList), ConfirmDelete (`/api/items/123`, live `#item-123` target), LoadingButton (`/api/save`, 600ms delay), a self-replacing PolledRegion that settles after 3 ticks (no infinite polling), and a templ-rendered `/api/users` fragment. New pages: `/users` (server-driven DataTable + Pagination with sorting/filter round-trips) and `/recipes/auth` (AuthLayout with real forms components). Recipes dogfood the library (LineChart, Avatar, RelativeTime, forms.Form) instead of raw HTML strings. The hero now renders `utils.Version` dynamically and computes the icon count from `icons.AllIconNames()`; a new `TestHeroCountsMatchFeatures` drift-guard asserts demo counts against FEATURES.md.
- **FEATURES.md icon counts corrected (106 → 102).** `icons.AllIconNames()` returns 102 icons; the documented 106 was stale. Caught by the new demo drift-guard test.

## [1.8.4] - 2026-08-16

### Fixed

- **`errorpage`: `FamilyOrchestration` now has an explicit `familyStatusCodeMap` entry (500).** The map entry was missing — orchestration errors only returned 500 because `FamilyStatusCode`'s unknown-family fallback happened to be 500. The 500 now comes from data, not accident, and an end-to-end test guards the map entry's presence. Same gap fixed in `htmx.GlobalErrorHandling`'s family-aware toast map (`tcFamilyToastMap`): `'orchestration'` is now mapped to `'error'` explicitly instead of relying on the `|| 'error'` fallback. Stale doc comment ("five defined constants") corrected to six.
- **`display.Card`: `ContainerAware` reverted to default `false`.** The v2.0 default flip (shipped in v1.8.2) made every `Card` emit an `@container` wrapper whose `container-type: inline-size` containment suppresses intrinsic width — inside shrink-to-fit parents (flex rows, `inline-block`, auto-sized grid columns) cards collapsed to **zero width**. Caught by the visual regression suite (`visualtest/testdata/card/*` — golden 229px vs actual 32px). `Grid` and `Split` keep the `true` default (layout primitives used in definite-width contexts). Set `ContainerAware: true` explicitly to restore v1.8.2 behavior; give the wrapper a definite width when the parent is shrink-to-fit.

### Added

- **`display.StatCardProps.ValueID` and `display.TableProps.BodyID`.** Optional ids on the StatCard value `<dd>` and the Table `<tbody>`, so live-updating dashboards can address those nodes directly instead of querying the components' internal structure — a markup refactor inside the component can no longer break consumer scripts (dnsblockd's dashboard JS contract, consumer TODO T86).
- **`feedback.CircularProgress` component.** SVG-based circular progress indicator with typed size enum (sm/md/lg), optional percentage label, and value clamping. Follows the library's standard props/enum/golden-test pattern.
- **`display.SectionHeading` and `display.DateRange` components.** SectionHeading provides typed heading level (H1-H6) and text alignment (Left/Center/Right) with `break-after-avoid` for print. DateRange renders a date range with a "Present" fallback and typed date format enum.
- **Print-friendly display components.** `Card` now includes `print:shadow-none print:border-0 print:bg-transparent`. `Modal` and `Drawer` include `print:hidden`. `PageHeader` and `SectionHeading` include `break-after-avoid` on headings. Print-safe vs screen-only matrix documented in `docs/theming.md`.
- **`emerald` brand preset** (`templates/presets/emerald.css`). Emerald-green primary palette matching the LarsArtmann/CV project theme.
- **`PageProps.SkipLinkText`, `PageProps.OGType`, `PageProps.BodyDataAttrs`.** `SkipLinkText` overrides the default "Skip to main content" for i18n. `OGType` sets the Open Graph type (defaults to "website"). `BodyDataAttrs` adds extra attributes to the `<body>` element (e.g. `data-language`).
- **`utils.Class()` output now sorted alphabetically.** Fixes non-determinism from `Oudwins/tailwind-merge-go` map iteration, making golden tests stable across runs.

- **4 new icons: Book, CircleStack, DevicePhoneMobile, ArrowTrendingUp.** Expands the icon catalogue from 102 to 106 icons (105 path icons + Spinner). All use official Heroicons v2 path data with appropriate animation mappings (Book/CircleStack/ArrowTrendingUp→nod, DevicePhoneMobile→pulse).

- **Animated icons (heroicons-animated inspired).** `icons.AnimatedIcon(name, class)` and `icons.AnimatedIconWithAnimation(name, anim, class)` render any icon with a hover-triggered CSS animation. 11 animation presets (`AnimPulse`, `AnimBeat`, `AnimBounce`, `AnimWiggle`, `AnimSpin`, `AnimJump`, `AnimNod`, `AnimShake`, `AnimBlink`, `AnimWobble`, `AnimDraw`) covering all heroicons-animated patterns. Pure CSS (zero JavaScript), `prefers-reduced-motion` support, triggers on `:hover` and `:focus-within`. Every icon has an explicit default via `DefaultAnimation()` — Heart→pulse, Bell→wiggle, Settings→spin, Eye→blink, Beaker→wobble, Bolt→draw (self-draw via stroke-dashoffset), Refresh→spin, etc. Aliases (ArrowPath, Bars3, MapPin, HandThumbUp) resolve to their canonical icon's animation. CSS lives in `templates/custom.css` under `.tc-anim-*` classes.

- **Fluid typography via container query units.** Six `.tc-fluid-*` utility classes (`tc-fluid-display`, `tc-fluid-h1`–`tc-fluid-h4`, `tc-fluid-lead`) in `templates/custom.css` size text with `clamp(min, Ncqi + base, max)` — text scales smoothly with its container's width, not the viewport. Composes directly inside all 8 container-aware components. Baseline 2023, zero JavaScript. Recipe: `docs/recipes/fluid-typography.md`.
- **Container query leveraging strategy.** `docs/container-query-strategy.md` maps the full landscape: shipped foundation, container query length units, style queries (deferred until Baseline), the v2.0 default flip, named containers, and honest evaluation of new component candidates (5 evaluated, all rejected) and the `containerAwareWrapper` consolidation (declined).
- **Visual regression tests are now a hard CI gate.** The Visual Regression job detects skipped tests (e.g. missing Chromium) and fails the pipeline, preventing "vacuously green" runs where tests silently skip without a browser.
- **`TestCustomCSSUtilities` drift-guard.** New scanner in `utils/custom_css_test.go` asserts every `tc-*` CSS class used in `.templ` files is defined in `templates/custom.css` — catches silent CSS deletions and missing definitions before consumers hit visual regressions.
- **Datastar runtime version pinned via `go-datastar/static`.** `DatastarVersion1_0_2` is now derived from `static.Version` at compile time (`DatastarVersion(static.Version)`), making the embedded JS bundle and CDN URL structurally incapable of drifting. Zero transitive dependencies (`go-datastar/static` is a zero-require module). `TestDatastarVersionMatchesStatic` drift-guard test enforces the linkage.
- **`htmx` and `datastar` extracted as standalone Go sub-modules.** Both packages now have their own `go.mod` (Layer 1 in the DAG, depending only on `utils`), matching the `charts/echarts` and `icons` precedent. Consumers who want only HTMX or Datastar components no longer pull the root module's dependency graph. Test spinners replaced `feedback.Spinner` imports (circular dep elimination).

### Changed (v2.0 breaking changes — ADR-0022)

- **HTMX is now self-hosted by default via `//go:embed`.** `DefaultPageProps()` sets `HTMXSrc: HTMXSelfHost`, which embeds HTMX 2.0.10 inline and renders it as `<script nonce="...">`. No external CDN request. Consumers who prefer CDN loading set `HTMXSrc: ""` and provide `HTMXVersion`. **CSP impact:** the inline script requires `script-src 'nonce-...'` (or `'unsafe-inline'`) in the consumer's CSP policy. See `docs/migration/v1-to-v2.md`.
- **Container-aware default flipped to `true` for `Grid`, `Card`, and `Split`.** These three components now emit `@container` wrappers and use container-query breakpoints (`@sm:`/`@md:`/`@lg:`) by default instead of viewport breakpoints (`sm:`/`md:`/`lg:`). Set `ContainerAware: false` to restore viewport-breakpoint behavior. The other 5 container-aware components (`Nav`, `Pagination`, `Form`, `DefinitionGrid`, `SkeletonCardGrid`) remain opt-in (`false`).
- **`Grid.ContainerResponsive` renamed to `Grid.ContainerAware`** for consistency with all other container-aware components. Mechanical rename: replace `ContainerResponsive` with `ContainerAware` in all `GridProps` literals.
- **`AlertType`/`ToastType` aliases removed.** The backward-compat type aliases `type AlertType = FeedbackType` and `type ToastType = FeedbackType`, plus their constants (`AlertSuccess`/`Error`/`Warning`/`Info`, `ToastSuccess`/`Error`/`Warning`/`Info`), are removed. Use `FeedbackType` and `FeedbackSuccess`/`FeedbackError`/`FeedbackWarning`/`FeedbackInfo` directly. `AlertProps.Type` and `ToastProps.Type` are now typed `FeedbackType` (was `AlertType`/`ToastType`).

### Architecture

- **ADR-0034: Targeted 7-module workspace split.** The single-module library is now 7 Go modules coordinated by `go.work` (local dev) + `replace` directives (CI/consumers): `utils` (leaf: BaseProps, Class(), EnsureID, svg, cdn, golden), `icons` (102 SVG icons, icons-only adoption), `errorpage` (isolates `go-error-family`), `charts/echarts` (opt-in adapter), `htmx` (HTMX loading/error/OOB components), `datastar` (Datastar runtime + SSE LiveRegion), and root (all core UI + recipes + integration + demo + CLI). `internal/svg`, `internal/cdn`, `internal/golden` promoted to `utils/` sub-packages (Go's `internal/` rule blocks cross-module access). Import paths are unchanged for all externally-importable packages. Shared versioning: `scripts/release.sh` tags all 7 modules at release time. Per-module CI isolation tests verify standalone builds. Supersedes ADR-0020 (proposed per-package ~12-module split, deferred). See `docs/adr/0034-targeted-module-split.md`.
- **ADR-0033: Web Components permanently rejected.** Shadow DOM breaks the Tailwind-utility theming model; Custom Elements require JavaScript (violating the zero-JS principle); the cross-framework distribution problem WC solve doesn't exist for a Go-source library. The library achieves "use the platform" (the actual goal) via native APIs (`<dialog>`, Popover, `<details>`, scroll-snap, `@container`). Added to ROADMAP "Explicitly NOT Planned".

## [1.8.1] — 2026-08-09

### Added

- **`display.BarChart` richer per-bar metadata.** New `BarChartBar.Tooltip` (emits a native `title` attribute for hover tooltips on dense charts), `BarChartBar.ValueLabel` (overrides the auto-formatted value for composite labels like "123 (45%)" or "1.2 GB"), `BarChartProps.MinBarWidth` (Tailwind class, tightens vertical bars), and `BarChartProps.Gap` (Tailwind class, configurable vertical-bar spacing down to `gap-px`). All fall back to current behavior when unset.
- **`display.BarChart` fixed-height vertical charts.** New `BarChartProps.Height` (CSS value string, e.g. "8rem", "200px") applied as an inline `style="height:..."` on the vertical chart container. Fixes bars collapsing to zero height when the parent has no definite height. Horizontal charts are unaffected.
- **`navigation.SidebarNav` collapsible sections + header slot.** New `SidebarNavItem.Section` groups consecutive items under a collapsible `<details>` header (empty `Section` stays flat, preserving existing behavior); the section containing the active item auto-expands. New `SidebarNavProps.Header` slot renders between Brand and nav links for search inputs or filters.
- **Drift-guard extension: README.md + ROADMAP.md.** `TestDocsCountDrift` now asserts component/enum/visual-golden counts in README.md and ROADMAP.md, closing the gap that let the version badge and golden counts drift unnoticed for multiple releases.
- **Version-sync pre-commit guard.** New `scripts/check-version-sync.sh` extracts the version from `utils/version.go`, `CHANGELOG.md`, and `FEATURES.md` and blocks commits if they disagree (<50ms shell, mirrors `check-templ-sync.sh`). Wired into `.git/hooks/pre-commit` (Guard 3) and CI.
- **Actionlint in CI.** GitHub Actions workflow files are now linted with `actionlint` on every push/PR.
- **Fuzz tests for chart geometry.** `FuzzBuildSmoothPath` and `FuzzBuildAreaPath` join the existing chart fuzz suite, verifying the Catmull-Rom spline and area-path builders never panic on adversarial inputs (NaN, Inf, empty slices, extreme coordinates).
- **Unit test for ordered-substring guard predicate.** `TestIsOrderedTailwindSubstring` provides 16 table-driven cases (positive violations + negative non-violations), closing the meta-test gap where the drift guard itself was untested.

### Fixed

- **Visual test harness: parallel tab isolation.** `TestWaitAnimationSettled` subtests no longer share a single browser tab — each gets its own via `newTab(t)`, eliminating context-cancellation failures when parallel navigations clobbered each other.
- **Visual test harness: two-phase transition detection.** `waitAnimationSettled` now waits for `@starting-style` transitions to *register* (appear in `getAnimations()`) before waiting for them to *finish*, fixing the 99%+ false mismatch on drawers/popovers captured mid-slide under parallel load.
- **Visual test thresholds.** `TestPolledRegion` raised to 1% MaxMismatch (sub-pixel font rendering noise); `TestSpinner` raised to 8% (continuously rotating CSS animation catches random frames).

## [1.8.0] — 2026-08-08

### Added

- `charts/echarts` package added to `countExportedTemplFunctions` drift guard — `EChart` and `SDKScript` are now counted in the component total (110→112). The drift-guard regex is now flexible (`across \d+ packages`) so adding future packages doesn't break the test.
- Visual regression CI lane — `nix run .#visual` now runs in CI on every push/PR with Chromium provided by Nix (bit-identical renderer to golden PNGs). Previously visual tests only ran locally; CI silently skipped without a browser ("vacuously green" risk).
- `ChartPadding.Sanitize()` method clamps all padding fields to non-negative values before rendering. Negative padding previously produced negative plot dimensions, corrupting SVG path math.
- `SanitizeInnerRadius()` function clamps the PieChart `InnerRadius` to `[0, 1]`. Values outside this range previously produced broken arc paths. NaN is clamped to 0.
- `scripts/check-templ-sync.sh` — fast (<1s) pre-commit guard that catches `*_templ.go` drift before commit. Mirrors `check-lint-config.sh`, wired into `.git/hooks/pre-commit` and CI. Prevents the BuildFlow daemon from committing stale generated files.
- CSS freshness CI lane — recompiles demo CSS via `nix run .#css` and diffs against the committed file. Prevents stale CSS shipping (as happened in v1.7.0).
- Fuzz tests for chart geometry math: `FuzzScalePoints`, `FuzzComputeNiceTicks`, `FuzzComputeArcPath` — verify no panics on NaN/Inf/negative/extreme inputs (2M+ executions, zero failures).
- Visual regression tests for charts: LineChart, PieChart, DonutChart, AreaChart now have golden PNG baselines.
- Dark-mode visual variants for Combobox, Tooltip, Carousel, Skeleton, ErrorPage, NotFound404.
- Visual regression tests for v1.5–v1.6 components: BarChart, Heatmap, Sparkline, CollapsibleSection, ExternalLink, PolledRegion, DataTable.
- `TestWaitAnimationSettled` — dedicated test for the visual test harness covering polling, empty-animations, and timeout paths.
- Benchmarks for PieChart arc computation (`BenchmarkComputeSliceAngles`, `BenchmarkComputeArcPath`) and full LineChart render (`BenchmarkLineChartRender`).

### Changed

- Shared chart sub-templates extracted: `chartAxes`, `chartLegend`, `chartEmptyStateMsg` in `display/chart_shared.templ`. Eliminates ~80% template duplication between LineChart and AreaChart. `ChartRenderData` struct + `computeChartRenderData()` centralize the shared setup logic.
- Bumped `nixpkgs` and `treefmt-nix` flake inputs to latest upstream revisions (security patches, formatter improvements). Updated `github.com/chromedp/cdproto` in `visualtest/go.mod` to pick up the latest Chrome DevTools Protocol type definitions.
- Corrected all stale counts in README.md: enums (51/47/43 → 52), visual goldens (31 → 49), HTML goldens (102 → 175), components (107/98 → 112). The drift-guard test did not cover README, allowing silent drift.
- Merged orphaned `### Enums` section (GridGap alone) into the main display Enums table in FEATURES.md.
- Archived 6 fully-resolved historical docs (2 planning + 4 status) to `docs/{status,planning}/archived/` with resolution banners.

### Fixed

- `breadcrumbs_templ.go` out of sync (recurrence) — the generated file had drifted back to `encoding/json/v2` while the source uses `encoding/json` (stable). Regenerated to match (`TestTemplGeneratedInSync` now passes).
- Removed unused constant `pieChartLegendCharW` from `display/pie_chart.go` (dead code, verified via grep — zero references).
- Fixed "Catull-Rom" → "Catmull-Rom" typo in v1.7.0 CHANGELOG entry.
- **CSP nonce handling:** `datastar.SDKScript`, `layout.ThemeScript`, and `layout.ThemeToggle` no longer render an empty `nonce=""` attribute when no nonce is configured. Empty nonces are CSP no-ops and broke strict-CSP consumers (e.g. go-health-dashboard). The `nonce` attribute is now emitted only when a non-empty value is supplied. Golden baselines updated.

## [1.7.0] — 2026-08-04

### Added

- **`display.LineChart`** — pure-SVG line chart with axes, gridlines, multi-series support, data-point dots, legend, linear/smooth styles, and ARIA. Zero JavaScript. Part of the two-tier chart architecture (ADR-0031).
- **`display.PieChart`** — pure-SVG pie/donut chart with arc paths, external labels, legend, donut center label, custom colors, and ARIA. Zero JavaScript.
- **`display.AreaChart`** — pure-SVG area chart (line chart with filled areas), configurable fill opacity, multi-series, smooth curves.
- **`display.chart_geometry.go`** — shared SVG chart geometry helpers: `ScalePoints`, `BuildPolylinePath`, `BuildSmoothPath` (Catmull-Rom), `BuildAreaPath`, `ComputeNiceTicks`, `FormatTickValue`. The foundation for all native SVG chart components.
- **`charts/echarts`** — opt-in ECharts adapter package (`EChart`, `SDKScript`) with dark mode bridge. Accepts go-echarts `RenderSnippet()` output as strings — zero dependency on go-echarts. Follows the datastar opt-in precedent.
- **`LineChartStyle`** and **`PieChartLabelMode`** typed enums with `IsValid()` methods.
- Recipe docs: `docs/recipes/line-chart.md`, `pie-chart.md`, `area-chart.md`, `echarts-adapter.md`.
- ADR-0031: Two-Tier Chart Architecture (Native SVG + Opt-in ECharts).
- Golden snapshot tests for LineChart (10 baselines), PieChart (8 baselines), AreaChart (7 baselines).
- Demo showcase: SVG Charts section in `examples/demo/display_demo.templ`.
- **`recipes.AuthLayout`** — split-screen authentication layout with a card panel and branding panel. Supports reversed layout, panel features list, and panel footer.
- **`visualtest.Bool()`** — tri-state option helper for `Dark`/`RTL` fields. `*bool` semantics: nil=unset (default), `Bool(true)`=explicit dark/RTL, `Bool(false)`=explicit light/LTR. Prevents zero-value conflation.
- **`visualtest.ViewportMobile`**, **`ViewportTablet`**, **`ViewportDesktop`** — viewport preset constants for visual regression tests.
- **`visualtest.InteractionState.String()`** — debug-friendly string representation of interaction state.
- **HTMX golden snapshot tests** — 13 new golden baselines covering all HTMX components (LoadingIndicator, InlineLoadingOverlay, LoadingButton, CSRFToken, ConfirmDelete, SwapOOB, GlobalErrorHandling, ViewTransitions).
- **`nix run .#css`** — flake app that compiles Tailwind CSS with `--minify` for quick CSS rebuilds.
- **`tc version`** command and **`tc add --list-deps`** flag — CLI ergonomics for dependency inspection.
- **Popover edge-flipping** — dropdowns and popovers automatically flip to the opposite side when the preferred side clips off-screen.
- **`docs/testing-guide.md`** — comprehensive three-tier testing strategy documentation.
- **`docs/migration/skeletoncardgrid-api-change.md`** — migration guide for the SkeletonCardGrid Props API change.
- **`utils.TestNoOrderedTailwindSubstringsInTests`** — drift-guard that scans all test files for brittle ordered Tailwind substring assertions (e.g., `strings.Contains(out, "flex flex-col")`). Catches latent flakes from `utils.Class()` nondeterministic reordering.

### Changed

- **`visualtest.Options.Dark`/`RTL`** changed from `bool` to `*bool` — tri-state semantics prevent zero-value conflation between "unset" and "explicitly false". All visual tests updated to use `visualtest.Bool(true)`.
- **`visualtest` hover targeting** — `hoverAction` now descends to the first interactive child element instead of targeting `#tc-root` center, fixing hover-state screenshots.
- **treefmt aligned with gofumpt** — switched from `gofmt` to `gofumpt` to eliminate the latent formatter conflict with golangci-lint.
- **Chromium pinned via separate nixpkgs input** — added `nixpkgs-chromium` input decoupled from main `nixpkgs` so `nix flake update` doesn't shift pixel output in visual regression tests.

### Fixed

- **Modal/Drawer visual regression tests** — `<dialog Open=true>` doesn't promote to top-layer without `showModal()` JS. Fixed by using `FullViewport: true` + `WaitSelector: "dialog"`.
- **SkeletonCardGrid test assertion** — replaced brittle `strings.Contains(output, "rounded-lg border")` with `AssertNotContains`.
- **34 golangci-lint findings resolved** — renamed short variables in chart geometry, removed unused function, fixed whitespace and style violations.
- **`.envrc` missing `GOEXPERIMENT=jsonv2`** — the export was dropped, so every tool outside `nix develop` (gopls, BuildFlow, IDE, bare `go`) silently misbuilt the module. Restored (`TestEnvrcConsistency` now passes).
- **`breadcrumbs_templ.go` out of sync** — `navigation/breadcrumbs.templ` was switched to `encoding/json` (stable) but the generated file still imported `encoding/json/v2`. Regenerated `*_templ.go` to match (`TestTemplGeneratedInSync` now passes).
- **Visual overlay `MaxMismatch` calibration** — ran a 10× serialized calibration of all 8 overlay goldens (Dropdown/Popover/ContextMenu via `overlayOpen`; Modal/Drawer via `dialogOpen`) under the pinned Chromium; confirmed 0.0000% run-to-run mismatch (fully deterministic). Regenerated the stale `dropdown/open_dark` golden (was at a stable 0.7442% systematic diff — a stale golden the prior comment misattributed to anti-aliasing noise). Updated the `overlayOpen`/`dialogOpen` comments and `docs/visual-testing.md` with the rigorous data; the 1% threshold is validated as pure headroom for Chromium-version drift.
- **Visual test overlay race condition** — `dialogOpen` captures (Modal/Drawer) raced the `@starting-style` slide-in transition under parallel load: `WaitVisible("dialog")` returned before the 200ms transition completed, occasionally capturing the drawer off-screen (~90% false mismatch, ~20% full-suite flake rate). Added `waitAnimationSettled` to the harness, which polls `getAnimations()` until all CSS transitions finish before capture. Full suite now passes 8/8 under parallel load with 0.0000% overlay mismatch.

## [1.6.0] — 2026-07-30

### Added

- **`display.CollapsibleSection`** — native `<details>/<summary>` collapsible region with configurable heading level (h1-h6), open/closed default, optional `StorageKey` for localStorage persistence, and chevron rotation with motion-reduce and dark-mode support. Inspired by DiscordSync's `collapsibleSection` helper.
- **`display.Heatmap`** — CSS grid heatmap with row/column labels, opacity-based cell coloring, peak highlighting with ring, clickable cells, tooltip support, and empty state. No JavaScript, no SVG. Inspired by DiscordSync's `activityHourlyHeatmap` and `heatmapMatrix`.
- **`htmx.PolledRegionProps.Trigger`** — first-class `Trigger string` field that overrides the auto-generated `hx-trigger`, enabling custom SSE/WebSocket triggers without clobbering `Attrs`. Eliminates the DiscordSync wrapper hack.
- Recipe docs: `docs/recipes/collapsible-section.md`, `docs/recipes/heatmap.md`.
- ADRs: `0027-collapsible-section-native-details.md`, `0028-heatmap-css-table-opacity.md`, `0029-polled-region-trigger-field.md`.
- Golden snapshot tests (10 baselines), unit tests, a11y tests, and benchmarks for both new components.
- Demo showcase: CollapsibleSection and Heatmap sections in `examples/demo/display_demo.templ`.

### Changed

- Component count: 33 → 35 display components. Updated SKILL.md, README.md, FEATURES.md, AGENTS.md, website sections.ts.
- `display/FEATURES.md` version updated to 1.5.0 (was stale at 1.4.0).

### Fixed

- 8th BuildFlow `:=` shadowing regression in `visualtest/doc.go:76` (changing `=` to `:=`, shadowing package-level `sharedAllocCtx`/`allocCancel`).

## [1.5.0] — 2026-07-30

### Added

- **`htmx.PolledRegion`** — auto-refreshing HTMX region for dashboard stats. Polls a URL at a configurable interval, swaps content in place, includes optional eager-load, `aria-live` for screen readers, and a "Updated HH:MM:SS" freshness timestamp. Inspired by DiscordSync's `polledRegion` helper (the #1 dashboard pattern).
- **`display.Sparkline`** — tiny inline SVG line chart for trend visualization. Pure SVG (no JS), `currentColor` stroke, optional filled area, auto min/max bounds. Inspired by DiscordSync's `sparklineSVG`.
- **`display.BarChart`** — CSS-based horizontal/vertical bar chart. Per-bar colors, link labels, custom value formatting, empty-state message. No JavaScript, no SVG. Inspired by DiscordSync's 8+ hand-rolled bar chart variants.
- **`display.ExternalLink`** — safe-by-default off-site link with `target="_blank" rel="noopener noreferrer"`, external-arrow icon, and URL sanitization (plain string href, not `templ.SafeURL`). Inspired by DiscordSync's `externalLink` helper.
- **Golden HTML snapshot tests** for Sparkline, BarChart, ExternalLink, and PolledRegion — every component now has golden baselines matching the library's three-tier testing standard.
- **BDD, benchmark, and a11y tests** for all 4 new components — PolledRegion BDD in `htmx/bdd_test.go`, benchmarks in both packages, accessibility assertions in `display/a11y_new_test.go`.
- **Card and EmptyState `TitleTag` now supports h1–h6.** Previously limited to h2/h3; the switch now covers all semantic heading levels for correct a11y heading hierarchy.
- **PolledRegion `TimeFormat` field.** Configurable Go time format string for the timestamp footer (default: `"15:04:05"`). No more hardcoded format.
- **Recipe docs** for sparkline, bar-chart, polled-region, external-link.
- **ADRs** 0024 (PolledRegion design), 0025 (BarChart CSS vs SVG), 0026 (ExternalLink sanitization).
- **Carousel keyboard navigation.** The carousel region is now focusable (`tabindex="0"`) and responds to ArrowLeft/ArrowRight (prev/next slide), Home (first slide), and End (last slide). RTL-aware: ArrowLeft/Right are swapped in `dir="rtl"`. Follows WAI-ARIA carousel pattern.
- **MobileMenu keyboard support.** Escape closes the menu and returns focus to the toggle button. Opening the menu moves focus to the first focusable child. Extracted `tcMobileMenuSet(menu, btn, open)` shared helper for consistent open/close + focus management.
- **Dropdown keyboard enhancements.** Home (first item), End (last item), PageDown/PageUp (jump by quarter of the list) now move focus inside the menu. Disabled items (`[disabled]`) are skipped during navigation. First menuitem is auto-focused when the menu opens (via `toggle` event listener).
- **Tooltip Escape-to-dismiss.** Pressing Escape while a tooltip trigger has focus hides the tooltip via a `data-tc-tooltip-dismissed` attribute + CSS rule, while keeping focus on the trigger (preserving tab position). Hover or re-focus clears the dismissed state.
- **ContextMenu keyboard accessibility.** The context menu is now operable without a mouse: Shift+F10 and the dedicated ContextMenu key open it (positioned at the trigger element), and the menu supports full WAI-ARIA menu keyboard navigation (ArrowUp/Down with RTL-aware Left/Right, Home, End, focus-first-on-open). Menuitems gained `tabindex="-1"` (roving focus) and disabled items expose `aria-disabled="true"`. Escape and click-outside remain native via the Popover API.
- **Shared menu keyboard-navigation helper** (`display/shared.go`). Extracted the WAI-ARIA menu keydown handler (Arrow/Home/End/PageUp/PageDown + focus-first-on-toggle) into a single singleton script (`menuKeyboardNavScriptComponent`) shared by Dropdown and ContextMenu, replacing the Dropdown's inline duplicate. The nav selector now also skips `aria-disabled` items, not just `[disabled]`.
- **Carousel focus-visible outline.** The focusable carousel region now shows a visible focus ring (`focus-visible:ring-2`) so keyboard users can see where focus landed before navigating with arrow keys.

### Fixed

- **Sparkline Min/Max zero-sentinel bug.** Changed `Min`/`Max` from `float64` to `*float64`. Previously, a legitimate min/max of 0.0 was treated as "auto" (sentinel value). Now `nil` means auto-compute from data; a pointer to 0.0 explicitly sets the bound to zero.
- **Dropdown Enter/Space no longer breaks HTMX.** The custom JS handler used `window.location.href = item.href` for `<a>` menuitems, which triggered a full page load and bypassed HTMX's AJAX swap. Removed the handler entirely — native browser behavior activates links/buttons correctly, and HTMX intercepts native events as expected.
- **Rating arrow-key direction now matches value.** The interactive Rating rendered its radio inputs in reverse DOM order (5→1) for a CSS-only fill trick, which inverted radiogroup arrow-key behavior (ArrowDown/Right decreased the value). Switched to forward DOM order (1→N) with `flex-row-reverse` for the visual, so arrows increase the value per WAI-ARIA while the `peer-checked` fill still renders ★★★☆☆ correctly. Forward order is used only for the interactive branch; read-only rendering is unchanged.
- **Rating star fill now renders.** The `peer-checked` fill classes lived on the nested `<svg>` (not a sibling of the hidden `.peer` radio), so Tailwind's `~` combinator never matched and the selected star did not visually fill. Moved the color/checked/hover/focus classes to the `<label>` (the radio's sibling); the SVG inherits color via `currentColor`.

## [1.3.0] — 2026-07-28

### Added

- **Lint-config regression prevention (3-layer guard).** Root-caused the recurring `.golangci.yml` regression (5th occurrence) to the BuildFlow daemon committing stale working trees. Prevention: (1) `scripts/check-lint-config.sh` — <50ms standalone grep guard wired into `.git/hooks/pre-commit` BEFORE BuildFlow runs; (2) CI step "Lint-config guard" in `.github/workflows/ci.yaml` runs the script before `golangci-lint` even installs; (3) `TestGolangciDisabledLinters` in `utils/lint_config_test.go` catches in CI via `go test ./...`. Root cause and prevention layers documented in AGENTS.md.
- **Generated-file sync guard** (`utils/templ_sync_test.go`). `TestTemplGeneratedInSync` verifies every `*_templ.go` file's imports match its `.templ` source. Prevents stale generated artifacts (breadcrumbs drift: source had `encoding/json`, generated had `encoding/json/v2`). Runs in ~15ms across all 74 `.templ` files.
- **Container-query compliance scanner** (`utils/container_query_compliance_test.go`). `TestContainerQueryCompliance` scans `.templ` files for structural viewport breakpoints (`sm:grid-cols`, `md:flex`, `lg:hidden`) without a corresponding `ContainerAware` flag. Mirrors the proven `TestDarkModeCompliance`/`TestMotionReduceCompliance` pattern with an explicit exemption list.
- **Tailwind CSS Go-source scanning** (`utils/tailwind_source_test.go`). Added `@source "**/*.go"` to both `templates/app.css` (consumer template) and `examples/demo/demo.css`. Tailwind v4's content scanner now reads Go files for class lookup maps (`buttonVariantLookup`, `feedbackStyleMap`, `familyStyleMap`). Previously, errorpage family classes (amber/orange/purple) were silently missing from compiled CSS — `bg-amber-50` had 0 matches in the demo CSS. After fix: all shades present. Enforced by `TestTailwindGoSourceScanning`.
- **Shared Chromium process** (`visualtest/doc.go` + `visualtest/main_test.go`). Replaced per-test browser launches with a `sync.Once`-initialized shared allocator. Each test gets a new tab (~10ms) from the shared browser process. 15 visual tests now complete in ~2s total (was ~10s+ with per-test browsers). `TestMain` ensures cleanup.
- **Visual regression goldens expanded.** Added 16 new goldens across two passes: Modal (light/dark), Drawer (left-light/right-dark), Input (text-light/dark/error/disabled), Select (light/dark), RTL (button/card), Dropdown (light/dark), Popover, ContextMenu, plus Pagination/Breadcrumbs/Alert/Input snapshots. Total: **31 goldens** across 11 component types + RTL coverage.
- **Visual coverage metric** (`visualtest/coverage_test.go`). Reports golden-to-component ratio. Currently 31 goldens / 74 components = 41.9%.
- **Visual harness interaction states.** `StateClick` (click first interactive descendant), `StateContext` (right-click trigger), `FullViewport` (capture full page, not viewport-clipped — for overlays promoted to the top layer), and `WaitSelector` (wait for a selector before capture, e.g. an open menu). Enable capturing open-state of Popover API and `<dialog>` components (`visualtest/harness.go`, `visualtest/render.go`).
- **CSS staleness detection** (`utils/css_freshness_test.go`). Warns when committed `app.css` is older than the newest source file change.
- **GOWORK=off in devShell** + **`.envrc` (direnv)** for repo-wide `GOEXPERIMENT=jsonv2` + `GOWORK=off`. The devShell `shellHook` now sets both vars. `.envrc` ensures all tools (go, gopls, BuildFlow, IDE) inherit them without `nix develop`. Run `direnv allow` once after cloning.
- **Tailwind CSS compile step** added to `scripts/release.sh`. Now runs `tailwindcss --minify` after `templ generate` so the committed `app.css` is never stale at release time.
- **v2.0 migration design** (`docs/adr/0022-v2-default-flip-migration.md`) and **compound overlay API design** (`docs/adr/0023-compound-overlay-component-api.md`).
- **Visual regression testing framework.** New `visualtest/` module — a **separate Go module** (`visualtest/go.mod` with a local `replace` directive) so `chromedp` never pollutes the library's consumer dependency graph. Renders components in headless Chromium and diffs pixels against committed golden PNGs via `orisano/pixelmatch` (YIQ perceptual distance + anti-alias skip). Public API: `visualtest.AssertScreenshot(t, name, component, opts...)` with `Options{Dark, RTL, Viewport, MaxMismatch, Threshold, State}` (states: `StateHover`, `StateFocus`). Mirrors `internal/golden` DX: `-update` flag regenerates goldens, `.fail/` artifacts (actual + diff PNGs) auto-clean on pass. Wired into Nix (`nix run .#visual`) and CI (`.github/workflows/ci.yaml` `visual` job — Nix-based for renderer bit-parity, uploads diff artifacts on failure). Tests skip cleanly when no browser is available. See [`docs/visual-testing.md`](docs/visual-testing.md).
- **Container-aware components (ADR-0018 extension).** Extended the `ContainerAware` opt-in pattern to 5 more components so they adapt to their parent container's width instead of the viewport:
  - `layout.Split.ContainerAware` — main+aside collapses to stacked by container width (`@md:` variants)
  - `display.DefinitionGrid.ContainerAware` — term-detail card grid column count adapts (`@sm:`/`@lg:`)
  - `forms.Form.ContainerAware` — Grid layout label/value columns adapt (`@sm:`), ideal for forms in modals/drawers
  - `navigation.Pagination.ContainerAware` — mobile/desktop controls switch by container width (`@sm:` on nav root)
  - `feedback.SkeletonCardGrid` — converted from `count int` to `SkeletonCardGridProps{Count, ContainerAware}` for API consistency; loading skeletons now match `Grid.ContainerResponsive` behavior
  - All follow the exact ADR-0018 contract: opt-in flag, `@container` wrapper (or root class), lookup-map class swap, default-off backward compat. Tested per the established pattern.
- **Rename-safety test** (`errorpage/fromerror_safety_test.go`) — verifies every `errorfamily.Family` maps to a valid, distinct `Family` output (totality, correctness, injectivity), so a missing switch case fails loudly rather than silently rendering every error as Transient.
- **Environment & hook guards.** `TestEnvrcConsistency` asserts the tracked `.envrc` matches the expected `GOEXPERIMENT=jsonv2` + `GOWORK=off` content (catches the daemon re-ignoring it). `TestPreCommitHookInstallsGuard` asserts the pre-commit hook installs the required guards. `TestCSSFreshness` now fails in CI (`t.Errorf` when `CI` env) so a stale committed `app.css` red-lines CI instead of silently warning.

### Changed

- **`feedback.SkeletonCardGrid` signature changed (breaking).** `SkeletonCardGrid(count int)` is now `SkeletonCardGrid(SkeletonCardGridProps{Count, ContainerAware})` for API consistency with the container-aware pattern and the rest of the library. Migration: `SkeletonCardGrid(6)` → `SkeletonCardGrid(feedback.SkeletonCardGridProps{Count: 6})`. `DefaultSkeletonCardGridProps()` returns sensible defaults. This is a source-level breaking change in a post-v1.0 minor; it is accepted because `SkeletonCardGrid` has no known external consumers yet and the props struct is the forward-compatible shape. Consumers who upgrade will get a clear compile error at the call site.
- **Type-erasure fix in `FromErrorFamily`** (`errorpage/fromerror.go`) — replaced the `ParseFamily(f.String())` string round-trip with a typed `switch` on `errorfamily.Family`. Any future rename or addition of a family constant in go-error-family is now caught at compile time instead of silently collapsing to `FamilyTransient`. Added the `Orchestration` case plus a `FamilyOrchestration` constant and purple visual style in `familyStyleMap`.

### Fixed

- **`flake.nix` devShell now exports `GOEXPERIMENT=jsonv2` via `shellHook`.** Previously the devShell provided the tools but not the env var, so BuildFlow's `test-coverage` step (and any `go` subprocess outside the individual nix apps) ran without the experiment flag. This caused 5 packages to fail with `build constraints exclude all Go files in encoding/json/v2`: `errorpage`, `navigation`, `integration`, `internal/contract`, `examples/demo`. All nix apps already set the flag individually; this fix covers the gap for ad-hoc commands and third-party tools (BuildFlow) that run as subprocesses of the devShell.
- **`.golangci.yml` lint gate repaired (regression of the v0.19.0 fix).** The three linters documented in AGENTS.md as fundamentally incompatible with a templ library and "do NOT re-enable" (`ireturn`, `godoclint`, `testableexamples`) had re-entered the `enable:` list (along with the dead `ireturn:` settings block), causing `golangci-lint run` to exit 1 with 71 findings despite AGENTS.md and the v0.19.0 CHANGELOG claiming it exits 0. Removed all three from the enable list and deleted the dead `ireturn:` block. `golangci-lint run` now exits 0 as documented. **Added `TestGolangciDisabledLinters`** drift-guard test (`utils/lint_config_test.go`) — this was the **third recurrence** of the regression (the auto-commit daemon kept reverting the manual fix); the test now fails CI the moment any of the three linters re-enters the enable list, so it cannot recur a fourth time.
- **`.golangci.yml` disabled-linter regression removed again (6th recurrence, pre-v1.3.0).** The auto-commit daemon's commit `d1dd3da` ("align lint configuration") reformatted `.golangci.yml` and silently re-added `ireturn`, `godoclint`, `testableexamples` plus the dead `ireturn:` settings block to HEAD — the exact T1 regression, now committed rather than just a stale working tree. Removed all three and the dead block again pre-release; `scripts/check-lint-config.sh`, `TestGolangciDisabledLinters`, and the CI "Lint-config guard" step all would have blocked the v1.3.0 cut otherwise. `golangci-lint run` exits 0.
- **`visualtest` shared-allocator compile error fixed.** `ensureAllocator` used `:=` at `doc.go:76`, shadowing the package-level `sharedAllocCtx`/`allocCancel` with unused locals — a compile error ("declared and not used") that broke the separate `visualtest` module and blocked the BuildFlow pre-commit `govalid-generate` step. Changed to `=` so the assignment targets the package vars consumed by `newTab`/`ShutdownBrowser`, exactly as the comment above it already instructed. Root cause: the auto-commit daemon landed the buggy `:=` without building the `visualtest` sub-module (it only builds the root module).
- **Flaky `TestStackWithFeedbackComponents` root cause fixed.** The integration test asserted `strings.Contains(output, "flex flex-col")`, but `utils.Class()` wraps tailwind-merge-go which reorders Tailwind classes **nondeterministically** (output depends on LRU cache state) — the test failed ~13% of the time under `-race`. Replaced the ordered-substring assertion with `utils.AssertContainsAll(output, "flex", "flex-col", "space-y-4")` in `integration/appshell_composition_test.go`. Verified 0/40 failures under `-race` (was 4/30). Ordered-substring assertions on `utils.Class` output are latent flakes repo-wide (see TODO #81).

## [1.2.0] — 2026-07-23

### Fixed

- **Popover/Dropdown top-layer positioning bug (ADR-0017 revision).** The original Popover API migration assumed CSS class-based positioning (`top-full left-1/2`) would continue to anchor to the trigger. **This was wrong:** `popover="auto"` promotes the panel to the top layer where the UA stylesheet forces `position: fixed; inset: 0`, detaching it from the trigger's DOM subtree. CSS classes therefore resolved against the viewport, placing panels at the wrong location. Fixed via a shared singleton `popoverPositionJS` (in `display/shared.go`) that reads `getBoundingClientRect()` on `toggle` open and sets `style.left/top` with viewport clamping. Used by both `Popover` and `Dropdown`. `ContextMenu` already positioned via JS `inset` and was unaffected. ADR-0017 revised with a full explanation of the three approaches considered (Anchor Positioning, JS rect, hybrid) and why JS rect was chosen.
- **Tooltip `aria-describedby` propagation restored.** The v0.20.0 Popover migration deleted the singleton script that propagated `aria-describedby` from the non-focusable wrapper `<div>` to the first focusable child (button/link/input). Screen readers therefore stopped announcing tooltip text on focus. Fixed via `tooltipAriaJS` singleton that re-runs on load and `htmx:afterSettle`. Tooltip show/hide remains pure CSS.
- **`HTMXSrc` now suppresses CDN response-targets extension.** Setting `PageProps.HTMXSrc` to self-host htmx previously still loaded the response-targets extension from the CDN (default `HTMXResponseTargets: true`), defeating half the purpose of self-hosting. The condition now checks `props.HTMXSrc == ""` — self-host implies you manage extensions. Godoc on both fields updated.
- **`tc add` now warns about companion `.go` dependencies.** A `.templ` file references package-level helpers (class lookups, enums, sub-templates) defined in sibling `.go` files that are not embedded or copied. The CLI now prints a clear note after copy pointing the consumer to `go get` the full package for a working component.
- **Popover entrance/exit animations** via `@starting-style` + `allow-discrete` in `templates/custom.css`. Panels fade + scale in/out gracefully. Browsers without `allow-discrete` support snap instantly.

### Added

- **Demo routes for recipes** — `/recipes/dashboard`, `/recipes/settings`, `/recipes/login` in `examples/demo`. The three recipes are now visually showcaseable, not just documented.
- **`navigation.SidebarNav` — vertical sidebar navigation for admin panels and dashboards.** Renders a brand slot (top), nav links (each with an optional `icons.Name` icon), and a footer slot (bottom). `CurrentPath` auto-detects the active item via the shared `IsActive` matcher (unified with `NavLink`); explicit `Active=true` on an item takes priority. Permanently-dark surface for the persistent-sidebar pattern.
- **`DOMAIN_LANGUAGE.md` platform terms** — ContainerAware, Recipe, Semantic Token, Theme Preset, HTMXSrc, Popover API, tc CLI added to the glossary.
- **`ROADMAP.md` reconciled** — v1.0 marked SHIPPED, v1.1+ platform work documented, headless variants moved to Explicitly NOT Planned.

### Changed

- **`go-error-family` bumped to v0.8.0.** Internal dependency update — no API changes affect this library.
- **`.golangci.yml` — `depguard` linter removed.** The allow-list (stdlib + the three runtime deps) duplicated the module's existing import discipline with no additional safety; maintaining it added churn on every dependency change.

## [1.1.0] — 2026-07-21

### Added

- **`tc` CLI scaffolding tool.** New binary at `cmd/tc/` — install with `go install github.com/larsartmann/templ-components/cmd/tc@latest`. Three commands: `tc init` (scaffold `app.css` + `custom.css`), `tc ls` (list every component by package), `tc add <component> [--out DIR]` (copy a component's `.templ` + `_types.go` source to your project for customization). Embeds the library's `.templ` sources at build time via `go:embed`. New `docs/cli.md` documents the full usage. Non-breaking addition.
- **Two new ADRs**: [`0020-per-package-modules-split.md`](docs/adr/0020-per-package-modules-split.md) (modules split — **deferred until consumer demand**, full design documented) and [`0021-headless-variants-defer.md`](docs/adr/0021-headless-variants-defer.md) (headless variants — **deferred indefinitely**, three options evaluated and rejected).
- **CI lint scope narrowed** — `golangci-lint run` now takes an explicit package list (`./display/... ./forms/...` etc.) excluding `cmd/tc/`. The CLI tool uses different conventions (intentional path traversal for `--out`, globals for embed registry, Print to stdout) than library code. Documented in AGENTS.md lint section.

## [1.0.0] — 2026-07-21

### Removed (breaking — v1.0)

- **`display.ModalSizeFull`** — deprecated alias for `ModalSize2XL` (same `max-w-4xl` width). Replace with `display.ModalSize2XL`.
- **`display.DrawerFull`** — deprecated alias for `DrawerSize2XL` (same `max-w-2xl` width). Replace with `display.DrawerSize2XL`.
- **`errorpage.FamilyFromErrorFamily`** — deprecated alias for `FromErrorFamily`. Replace with `errorpage.FromErrorFamily`.
- **`forms.FormProps.Inline bool`** — deprecated legacy field. Replace with `Layout: forms.FormLayoutInline`.

See [`docs/migration/v0.22-to-v1.0.md`](docs/migration/v0.22-to-v1.0.md) for the full migration guide.

### Added

- **`errorpage.ErrorPageProps.Validate() error`** — verifies Family is valid, StatusCode (when set) is in `[400, 599]`, and the page has at least one of Title/Message/CauseChain. Opt-in; the renderer does not call it automatically. Call it explicitly in handlers where you want to catch programmer errors.
- **CI docs-health drift guard** — `.github/workflows/ci.yaml` now runs `go test ./utils/... -run TestDocsCountDrift` on every push and PR. Catches drift between component/generated/enum counts in FEATURES.md, AGENTS.md, SKILL.md, and website sections.ts.

### Changed

- **Default flip deferred to v2.0.** The planned v1.0 flip of HTMX self-host (CDN → self-host default) and semantic tokens (opt-in → default) is deferred to v2.0. Rationale: both shipped opt-in in v0.22.0 and a single minor cycle is insufficient deprecation time. Consumers upgrading to v1.0 see no change to default behavior.

## [0.22.0] — 2026-07-21

### Added

- **Semantic token layer (ADR-0008 implementation).** New `templates/templ-components-theme.css` aliases every Tailwind palette color used by the library (`blue-600`, `red-600`, `green-600`, etc.) to semantic tokens (`--color-tc-primary`, `--color-tc-danger`, `--color-tc-success`, etc.). `templates/app.css` now imports it by default. Consumers override one token (`--color-tc-primary: #4f46e5`) to re-skin every component — buttons, links, focus rings, toasts — without touching any `.templ source. New `docs/theming.md` documents the three-tier theming model (semantic tokens, direct palette override, per-component Class).
- **Theme presets.** Three starter CSS files in `templates/presets/`: `default.css` (library stock), `minimal.css` (muted slate/emerald palette, reduced saturation), `glass.css` (violet + frosted-glass surface helper). Import one from `app.css` to switch palette without redefining every token.
- **Self-host HTMX opt-in (ADR-0007 implementation).** New `PageProps.HTMXSrc string` field switches the htmx main script from the CDN URL to a self-hosted path (e.g. `/static/htmx.min.js`). When set: the CDN preconnect is skipped, no SRI hash is emitted (same-origin), and `HTMXVersion`/`HTMXCDN`/`HTMXUseSRI` are ignored for the main script. The response-targets extension still uses CDN unless `HTMXResponseTargets: false`. CDN remains the default — flip to self-host as default is planned for v1.0.

## [0.21.0] — 2026-07-21

### Added

- **`recipes/` composition package (ADR-0019).** Three screen-level components that compose existing primitives into complete layouts: `recipes.Dashboard` (AppShell + PageHeader + StatCard grid + chart slots), `recipes.SettingsLayout` (Container + Split + Card stack with section anchors), `recipes.LoginCard` (centered Card with form body + OAuth divider + footer). Every variable part is a `templ.Component` slot — recipes provide the scaffold only. Resolves TODO #31 ("blocks/composition examples," deferred since v0.12). New `docs/recipes/{dashboard,settings,login}.md` with copy-paste examples.
- **Container-aware components (ADR-0018).** `navigation.Nav.ContainerAware bool` makes the bar collapse to its hamburger menu based on its parent container width (`@container` + `@sm:`/`@lg:`) instead of the viewport. `display.Card.ContainerAware bool` swaps padding breakpoints `sm:` → `@sm:` the same way. Both default to `false` (viewport breakpoints) — zero behavior change unless opted in. Mirrors the existing `display.Grid.ContainerResponsive` pattern.
- Two new ADRs: [`0018-container-query-native-contract.md`](docs/adr/0018-container-query-native-contract.md) and [`0019-recipes-package.md`](docs/adr/0019-recipes-package.md).
- Component count: 98 → 101. Package count: 14 → 15 (recipes added). Generated file count: 87 → 90.

## [0.20.0] — 2026-07-21

### Changed

- **Popover API migration (ADR-0017).** `Dropdown`, `Popover`, and `ContextMenu` now use the native HTML `popover` attribute (`popover="auto"`) with declarative `popovertarget` invokers. This deletes ~70 lines of singleton JS across the three components and replaces custom click-outside / Escape / focus-management logic with native browser behavior (light-dismiss, top-layer rendering, focus restore). `Popover` is now **zero-JS** — entirely native. `Dropdown` keeps a thin singleton (~25 lines, down from ~50) for WAI-ARIA menu keyboard nav (ArrowUp/Down + RTL mapping) and first-item focus on open. `ContextMenu` keeps a thin singleton (~6 lines, down from ~12) for the `contextmenu` event → `showPopover()` call. Browser support: Popover API is Baseline 2024 (Chrome 114+, Safari 17+, Firefox 125+). See `docs/adr/0017-popover-api-migration.md` and `docs/research/popover-api.md`.

### Removed

- **`Tooltip` singleton script** — the `tooltipScriptComponent` / `tooltipJS` / `window.tcTooltipAttached` machinery in `display/shared.go` is deleted. `Tooltip` is now pure CSS (it already used `:hover` / `:focus-within`; the JS only added touch click-toggle, Escape-dismiss, and `aria-describedby` propagation). Trade-off: tooltips no longer toggle on touch-tap, and `aria-describedby` is no longer auto-propagated to focusable children — consumers should set `aria-describedby` directly on the focusable trigger element. Tooltips remain hover/focus-only on desktop, which matches their role as progressive enhancement. Documented in ADR-0017 and in the `TooltipProps` godoc.

## [0.19.0] — 2026-07-21

### Fixed

- **`.golangci.yml` lint gate repaired** — the three linters documented as "disabled" in AGENTS.md (`ireturn`, `godoclint`, `testableexamples`) were never actually removed from the `enable:` list, producing 68 findings that would have failed CI on the next push. Removed all three from the enable list and deleted the dead `ireturn:` settings block. `golangci-lint run` now exits 0 as the v0.18.1 CHANGELOG originally claimed.

### Added

- **`layout.AppShell` — the #1 admin dashboard pattern, now a first-class component.** Sidebar + sticky header + main content shell using `lg:grid lg:grid-cols-[var(--tc-sidebar-w)_minmax(0,1fr)] min-h-dvh`. The sidebar is `hidden lg:block`; an optional `MobileNav templ.Component` slot accepts any component (typically `display.Drawer`) for mobile navigation — keeping the `layout` package's deps minimal (`utils`, `icons` only; no `layout → display` import cycle). `SidebarWidth` typed enum (SM/MD/LG/Auto) drives the `--tc-sidebar-w` CSS variable. Renders _inside_ `Base`'s `<main>` — does NOT emit its own `<main>` or skip-link (nested `<main>` is invalid HTML; Base owns both per WCAG 2.4.1 Bypass Blocks). Recipe: `docs/recipes/appshell-dashboard-layout.md`.
- **`layout.Container` — centered max-width wrapper, replacing the `max-w-Nxl mx-auto px-4 sm:px-6 lg:px-8` snippet repeated in every consumer.** Typed `ContainerWidth` enum (SM/MD/LG/XL/Full/Prose) with `ContainerWidthIsValid()`. Optional responsive padding (`containerPadClass`). All class strings go through `utils.Class()` so consumer Tailwind overrides win.
- **`layout.Split` — 2-column content+aside for article+sidebar and detail+metadata layouts (the pattern flex cannot do well).** Typed `SplitRatio` (1To2/1To3/1To4) + `AsidePosition` (Start/End) with logical CSS positioning that mirrors automatically in RTL. Both columns get `min-w-0` as the flex/grid complement to `minmax(0,1fr)` (blowout guard). Aside uses `<aside>`; Main uses `<div>` (NOT `<main>` — Base owns the singleton main landmark).
- **`layout.Stack` — vertical rhythm with a typed `StackGap` enum (None/SM/MD/LG/XL).** Replaces the repeated `space-y-N` string pattern. Deliberately `flex flex-col`, NOT grid — Stack is a 1D layout and the grid-first rule (ADR-0016) reserves grid for genuine 2D layouts.
- **`navigation.Footer` multi-column mode** — `FooterProps.Columns []FooterColumn` renders `grid grid-cols-2 md:grid-cols-4 gap-8` with an optional brand block and `BottomBar templ.Component` slot (legal/copyright row). Fully backward-compatible: empty `Columns` renders the legacy single-row footer unchanged. `FooterLink` and `FooterColumn` types added.
- **`forms.Form` `Layout` enum (Stack/Inline/Grid)** — typed form layout selection. `FormLayoutGrid` emits `sm:grid-cols-[auto_minmax(0,1fr)]` for aligned settings forms (label column + input column). The legacy `Inline bool` field is preserved and soft-deprecated (`Layout` wins when both are set); removal targeted for v1.0. `FormLayoutIsValid()` included.
- **ADR-0016 — "grid = 2D, flex = 1D"** (`docs/adr/0016-grid-first-for-2d-layouts.md`) — codifies the library's layout-selection rule with a new-component checklist and the full flex-usage audit (48/48 existing flex usages retained as correctly 1D; 0 migrations). All flexible grid columns MUST use `minmax(0,1fr)`, never bare `1fr`.
- **`docs/recipes/grid-blowout-minmax.md`** — documents the grid-blowout bug (bare `1fr` + wide content = page-wide horizontal scroll), the `minmax(0,1fr)` fix, where the library enforces it, the `min-w-0` flex complement, and manual testing guidance.
- **`docs/research/css-subgrid.md`** — research note tracking CSS subgrid (Baseline since 2022-2023), what it would unlock (Card alignment, DefinitionList, Form fields, CSS tables), and the decision to track-only (no demand, API complexity, testing gap).
- **6 new typed enums + `IsValid()` methods + lookup maps**: `ContainerWidth`, `SidebarWidth`, `StackGap`, `SplitRatio`, `AsidePosition`, `FormLayout` — all following the existing `GridCols`/`GridGap` pattern. Component count 94→98; typed enum count 37→43; generated file count 82→87.

### Deprecated

- **`forms.FormProps.Inline bool`** — superseded by `FormProps.Layout` (`FormLayoutInline`). Still works (maps to `FormLayoutInline` when `Layout` is empty), but `Layout` wins when both are set. Removal targeted for v1.0. Pass `Layout: forms.FormLayoutInline` in new code.

- **`docs/recipes/horizontal-filter-bar.md` — two HTMX filter-bar footguns documented**, plus a production-grade pattern. Both bugs are silent (the filter bar looks correct until a user combines filters in a specific order) and were hit in production by DiscordSync (the heaviest `templ-components` consumer): (1) **Silent query-param drop** — HTMX serializes only controls that exist in the form, so a param your handler reads but that has no form control (e.g. `author_id` arriving via a row-click link rather than a visible `<select>`) is silently dropped the moment the user changes _any_ filter; fix is a hidden `<input>`. (2) **Checkbox trigger bug** — the natural `hx-trigger="change"` (or `change from:find select`) fires only for `<select>` changes, so a `filterCheckbox` toggle does nothing; fix is `change from:find select, change from:find input[type=checkbox]`. The new "Production-grade pattern" section shows the hardened `filterBar` shape (robust `hx-trigger`, `hx-disabled-elt` to prevent stacking changes on a pending request, a Reset link, and an `htmx-indicator` `Spinner`). Footgun #1 is fundamentally **not enforceable in a library component** — only the consumer knows which params their handler reads — so this is a doc fix rather than a new `forms.FilterForm` component (which would also duplicate the existing `forms.FilterDropdown` and contradict the recipe's "thin custom helper" guidance).

## [0.18.1] — 2026-07-18

### Fixed

- **`scripts/release.sh` — 3 release-integrity defects repaired** (identified in the v0.18.0 release postmortem, same-day fix). (1) Release commit body no longer duplicates the one-line summary as its first line — the body now carries the multi-paragraph release notes (`${RELEASE_NOTES}`), while the subject carries the summary. (2) Model attribution is no longer hardcoded to `MiniMax-M3` — now reads `${CRUSH_MODEL:-unknown}` so the `Assisted-by:` trailer is honest under any model. (3) The hostile stdin read loop (`while IFS= read -r line`) is gone — release notes now auto-extract from `CHANGELOG.md [Unreleased]` (the project's canonical source per the "[Unreleased] must be warm at all times" rule), - **`scripts/release.sh` — 3 more release defects repaired** (surfaced when cutting v0.18.1; the script failed verify and left the tree dirty). (4) `FEATURES.md` version was never bumped — the script bumped `utils.Version` and `CHANGELOG.md` but not `FEATURES.md`, despite AGENTS.md mandating all three move together and `utils.TestVersionMatchesFeatures` enforcing it; now bumps both `**Version:**` and `**Updated:**` date. (5) A failed `go test ./...` aborted via `set -e` with **no rollback**, leaving a dirty tree (only the changelog drift-guard had rollback); now an `EXIT` trap (`release_rollback`) restores all three version files on any failure between bump and commit. (6) Replaced the banned `git checkout --` with `git restore` (AGENTS.md prohibits `git checkout`). The drift-guard test now asserts 6 invariants (the original 3 plus these).
- **golangci-lint gate repaired** — commit 73395d9 expanded the linter set to 67 but never reconciled the config with the codebase, leaving `golangci-lint run` failing with 187 findings (CI would have gone red on the next push). Reconciled by: replacing the non-resolving `$module` depguard token with an explicit module + dependency allow-list (`a-h/templ`, `Oudwins/tailwind-merge-go`, `larsartmann/go-error-family`); extending `varnamelen` ignore-names with idiomatic Go short names (`w`/`r`/`tc`/`id`/`s`/`p`/`bp`/`cp` etc.) and excluding test files from the linter; adding HTTP status codes + unix file permissions to `mnd` ignored-numbers; disabling three linters fundamentally incompatible with a templ library (`ireturn` — every component returns the `templ.Component` interface by design; `godoclint` — demands a single godoc per package but the repo documents per-file; `testableexamples` — HTML-rendering `Example` funcs aren't deterministic); excluding `err113`/`makezero`/`gocheckcompilerdirectives` from test files; naming the `ComponentProps.SetBaseProps(props BaseProps)` interface parameter (`inamedparam`); and bumping `funlen` line limit 60→65 for the `ErrorHandler` dispatch. Result: `golangci-lint run` exits 0; the remaining 64 linters enforce cleanly.

### Added

- `scripts/release.sh --notes-file FILE` flag — accepts a path to a markdown file as the release-notes source, overriding the default CHANGELOG `[Unreleased]` extraction. Useful for scripted releases or when notes are authored separately.
- `utils/release_script_test.go` (`TestReleaseScriptInvariants`) — static-analysis drift guard that reads `scripts/release.sh` as text and asserts the 6 fixed invariants hold (body uses `${RELEASE_NOTES}` not `${RELEASE_SUMMARY}`; no hardcoded `MiniMax-M3`; no stdin read loop; `--notes-file` and `[Unreleased]` extraction present; `FEATURES.md` version bump present; `trap release_rollback EXIT` rollback installed; no banned `git checkout --`). Fails CI if any defect creeps back.
- `flake.nix` adopted `treefmt-nix` (mirrors `website/flake.nix`) — `nix fmt` formats `.nix` (nixfmt) + `.go` (gofmt + goimports); `nix flake check` runs the format verification as a CI gate. Generated `*_templ.go` files, `website/`, and `examples/demo/static/` are excluded to avoid churn against the generator. Replaces the former bare `formatter = pkgs.nixfmt;`. BuildFlow still owns the pre-commit hook.
- README Quick Start now documents the `GOEXPERIMENT=jsonv2` build flag required until Go 1.27 stabilizes it.

### Changed

- `.art-dupl-baseline.json` regenerated: the stale baseline recorded 17 clone groups from 2026-06-28, but the codebase now has 0 (refactored away). Regenerated to 0 groups so the `art-dupl check` "no new clones" CI gate reflects reality.
- `docs/icons-only-adoption.md` icon count corrected from 101 to 102 (101 path-icon `Name` constants + 1 animated Spinner; 5 discoverability aliases like `Close`→`X` resolve to canonical paths). Broken markdown list (orphaned Spinner bullet) also fixed.
- `TODO_LIST` #62 rescoped: "Add `Validate()` to top 5 props structs" was over-engineering — now scoped to `errorpage.ErrorPageProps` only (the one struct where invalid `StatusCode`/`Family` combos produce wrong HTTP responses; other props use graceful `utils.Lookup` fallback and need no `Validate`).
- v0.18.0 release postmortem annotated with `## Resolution (2026-07-18)` appendix answering the 3 open questions (Q1: don't rewrite published tag history; Q2: keep `Assisted-by:` but parameterize; Q3: CHANGELOG `[Unreleased]` is the canonical notes source) and recording what shipped.
- `AGENTS.md` Build & Test section: added Nix flake commands subsection documenting `nix fmt`, `nix flake check`, and the flake apps.

## [0.18.0] — 2026-07-18

Native `<dialog>` for Modal/Drawer, stylable `<select>`, auto-growing Textarea, responsive Image srcset, semantic `<search>` landmark, `hx-validate` on Form, and `content-visibility: auto` for large tables. All progressive enhancement — zero breaking changes.

### Changed

- **Custom CSS extracted to `templates/custom.css`.** Component-specific styles (dialog animations, stylable select, auto-grow textarea, scroll-snap, accordion chevron, accent-color) moved from inline in `templates/app.css` to a separate `templates/custom.css` file. Both `templates/app.css` (consumer entry point) and `examples/demo/demo.css` import it via `@import "./custom.css"`. Consumers must now copy both `app.css` and `custom.css` to their project.
- **Modal/Drawer migrated to native `<dialog>` element.** Replaces ~200 lines of custom focus-trap JS with browser-native `showModal()`/`close()`. Benefits: native focus trap, Escape-to-close, focus restore, top-layer rendering (no z-index wars), `::backdrop` dimming, automatic background `inert`. The `.tc-overlay`/`.tc-modal`/`.tc-drawer` CSS classes in `templates/custom.css` handle animations via `@starting-style` + `allow-discrete`. `tcOpenOverlay(id)`/`tcCloseOverlay(id)` wrappers kept for backward compatibility.

### Added

- `display.CardProps.TitleClass` and `HeaderClass` — consumer-supplied classes that override the default `<h3>` title and header wrapper classes respectively. Useful when the default header layout works but the typography or spacing needs adjustment without replacing the entire header via the `Header` slot.
- Demo site overhaul: new hero section with library stats, copy-to-clipboard install command, and documentation link; sticky section navigation with live section filtering; copy-paste Go code snippets for representative components; searchable icon gallery with empty-state feedback.
- `forms.SelectProps.Stylable` — opts into the modern customizable `<select>` API (`appearance: base-select`). Emits `<button><selectedcontent></selectedcontent></button>` structure for full CSS styling of the button, dropdown picker, options, checkmark, and arrow icon. Progressive enhancement: non-supporting browsers (Firefox, iOS Safari) ignore the structure and render a normal native `<select>`. Requires `.tc-select` CSS from `templates/custom.css`.
- `forms.TextareaProps.AutoGrow` (default `true`) — uses CSS `field-sizing: content` to auto-grow the textarea to fit content without JavaScript. Set `AutoGrow: false` to disable.
- `forms.TextareaProps.EnterKeyHint` + `forms.EnterKeyHintType` typed enum — sets the mobile keyboard's Enter key label. Constants: `EnterKeyHintSend` (chat), `EnterKeyHintDone`, `EnterKeyHintGo`, `EnterKeyHintNext`, `EnterKeyHintPrevious`, `EnterKeyHintSearch`, `EnterKeyHintEnter`. `EnterKeyHintTypeIsValid` included. `forms.InputProps.EnterKeyHint` uses the same enum — explicit override takes priority; otherwise auto-derived from `InputType` (email→next, search→search, etc.).
- `forms.FormProps.Validate` — when true, adds `hx-validate="true"` for HTML5 constraint validation before HTMX submit.
- `forms.Input` with `Type: InputSearch` now wraps the input in a `<search>` element — a semantic landmark for screen reader navigation. No API change needed; auto-detected from `InputType`.
- `display.ImageProps.SrcSet` and `Sizes` — typed fields for responsive image delivery (`srcset`/`sizes` attributes). Replaces the previous `Attrs` workaround documented in the old doc comment.
- `display.TableProps.LazyRows` — when true, applies `content-visibility: auto` to body rows. Browser skips rendering off-screen rows, giving 2-5x faster initial render for tables with 100+ rows.
- CSS for stylable `<select>` in `templates/app.css` — comprehensive `.tc-select` styles with light/dark mode, hover/focus states, custom dropdown arrow (`::picker-icon`), styled picker container (`::picker(select)`), option hover/selected states. Guarded by `@supports (appearance: base-select)`.
- Global `accent-color` in `templates/app.css` — all native form controls (checkboxes, radios, range inputs, progress bars) get the library's blue accent by default. Dark mode variant included. Override per-component with Tailwind `accent-*` utilities.

### Fixed

- `flake.nix` apps (`build`, `test`, `verify`, `coverage`) now export `GOEXPERIMENT=jsonv2` so the Nix-provided tooling matches the pre-commit hook and the library's `encoding/json/v2` usage.

## [0.17.0] — 2026-07-12

9 new components (DataTable, FilterDropdown, Slider, Rating, TagsInput, HoverCard, ContextMenu, Carousel, Calendar), 5 audit bug fixes, coverage tests, ADR 0013, demo /forms route.

### Added

- `display.DataTable` — data table with integrated sort management, optional pagination slot, and empty-state handling. Auto-generates sort-toggle URLs from `ActiveSortColumn`/`ActiveSortDir`/`SortBaseURL`. Composes `Table` internally.
- `forms.FilterDropdown` — compact select dropdown purpose-built for HTMX filter bars. Auto-submits via `hx-get`/`hx-target`/`hx-trigger` on change. `Value` pre-selects the current filter value.
- `forms.Slider` — labeled range input with Min/Max/Step, `ShowValue` display, error/help text. Dark mode compliant with `accent-blue` native styling.
- `forms.Rating` — star rating input using radio inputs for keyboard accessibility. `RatingSize` enum (SM/MD/LG), `ReadOnly` display mode, configurable `Max` stars. `RatingSizeIsValid` included.
- `forms.TagsInput` — tag input with add/remove via CSP-safe singleton JS. Hidden inputs for form submission. `MaxTags`/`AllowDuplicate` controls.
- `display.HoverCard` — CSS-only hover-activated card with 4 positions. Focus-within support, aria-describedby linkage. No JavaScript required.
- `display.ContextMenu` — right-click context menu with CSP-safe singleton JS. `role="menu"`/`role="menuitem"`, Escape and click-outside dismiss.
- `display.Carousel` — slide carousel with prev/next arrows and dot indicators. `aria-roledescription="carousel"`, singleton JS for slide control.
- `forms.Calendar` — month-view calendar with server-side navigation. Day links via `{year}`/`{month}`/`{day}` placeholder substitution. `MinDate`/`MaxDate` disabling.
- `display.HoverCardPositionIsValid` — typed enum validation for HoverCardPosition (top/bottom/start/end).
- `navigation.BreadcrumbsProps.CurrentPath` — auto-detects active breadcrumb from the current request path, matching the NavLink/SidebarNav pattern. Explicit `Active=true` takes priority.
- Demo `/forms` route — standalone form showcase at `http://localhost:8080/forms` with validation, all form components, and an HTMX filter bar example.
- ADR 0013: `encoding/json/v2` auto-formatter guard — documents why only `errorpage` uses v2 and how the pre-commit hook prevents accidental rewrites.

### Fixed

- `navigation.MobileMenu`/`MobileMenuToggle` double-prefix: `EnsureID("mobile-menu", ...)` already produces `tc-mobile-menu-<hex>`, but the template prepended `tc-mobile-menu-` again, producing `tc-mobile-menu-tc-mobile-menu-<hex>`. Removed the redundant prefix from both `aria-controls` and `id`.
- `layout.ThemeToggle` stale `aria-checked` after HTMX swap: the singleton guard prevented the `syncToggleAria` call from running on re-rendered buttons. Moved the sync call outside the guard so it runs on every render.
- `htmx.GlobalErrorHandling` retry used `.click()` instead of `htmx.trigger()`: non-click-triggered elements (e.g., `hx-trigger="change"`) wouldn't retry. Now reads the element's `hx-trigger` attribute and fires the matching event.
- `forms.RadioGroup` did not propagate `aria-invalid`/`aria-describedby` to individual radio `<input>` elements: screen readers couldn't announce the error state. Now passes error attributes through to each radio via `radioItemProps`.
- `navigation/end_of_list_test.go` ordered class assertion: `utils.Class()`/tailwind-merge reorders classes, causing a flaky test. Changed to `AssertContainsAll` for ordering-independent checks.

## [0.16.0] — 2026-07-12

Flush prop eliminates table-in-card double border; CellPadding typed enum adds compact density for admin dashboards; ADR 0012 documents the nesting convention.

### Added

- `display.TableProps.Flush` — when true, suppresses the Table wrapper div's border and rounded corners. Use when nesting a Table inside a `Card(CardPaddingNone)` to eliminate the double-border defect. The `overflow-x-auto` scroll wrapper is always retained.
- `display.TableCellPadding` typed enum (`TableCellPaddingComfortable` / `TableCellPaddingCompact`) + `TableCellPaddingIsValid`. Controls vertical density of header and body cells. Comfortable (px-4 py-3) is the default; Compact (px-4 py-2) suits data-heavy dashboards and admin panels.

### Fixed

- Table-in-Card double border: nesting `Table` inside `Card(CardPaddingNone)` previously rendered two concentric borders (one from each component). Set `Flush: true` on the Table to suppress its wrapper border — the card provides the outer border and the table sits flush against it.

## [0.15.0] — 2026-07-11

GridColsAutoFit + MinColWidth for container-responsive dashboard grids. Card.Header slot for custom card headers. CardPaddingNone fix for table-in-card. Dark mode packaging fixes: color-scheme: light dark, split @custom-variant into opt-in. Adoption guide rewrite with three dark mode paths, @theme palette override pattern, BaseProps.Class gotcha docs. Adopted encoding/json/v2 — consumers need GOEXPERIMENT=jsonv2. Also includes prior session features: TrendWarn, TableRow.Href, Select optgroups, EndOfList, theme-bridge recipe.

### Added

- `display.GridColsAutoFit` + `GridProps.MinColWidth` — CSS `auto-fit`/`minmax()` grid template for container-width-responsive layouts. Common dashboard pattern that previously required the `Class` escape hatch. Takes precedence over `ContainerResponsive` when both are set (auto-fit already responds to container width via CSS).
- `display.CardProps.Header` — `templ.Component` slot that replaces the entire default header section (title, subtitle, header action). Enables custom card headers without full `Body`-slot replacement. When nil, the default header renders as before.
- `docs/dark-mode-research.md` — first-principles analysis of dark mode mechanisms in Tailwind v4 + modern CSS. Documents three first-class consumer paths (OS-following, toggle, CSS-variable design system) with code examples and a comparison table.
- `docs/tailwind-v4-adoption-guide.md` — rewritten with "Setting Class on components" section (Go promoted-field struct literal gotcha), Go module cache `@source` path pattern, top-level "Theming" section with `@theme` palette override pattern, and "Default constructors" section.

### Fixed

- `templ-components-theme.css`: `color-scheme: light` → `color-scheme: light dark` on `:root` — native form controls (scrollbars, checkboxes, date pickers) were rendering light-only even in dark mode.
- `templ-components-theme.css`: `@custom-variant dark` moved to a clearly commented opt-in section. Previously, importing the theme file for color overrides silently forced class-based dark mode, overriding Tailwind v4's default `prefers-color-scheme` strategy.
- `display.CardProps.CardPaddingNone`: children/body now render directly inside the card shell without the wrapping padding `<div>`. Enables table-in-card layouts where `<table>` must be a direct child for `overflow-x-auto` to work correctly.
- `display.Grid` — `ContainerResponsive` no longer silently overrides `GridColsAutoFit`. When both are set, auto-fit takes precedence (it already responds to container width via CSS `minmax()`).
- `layout.ThemeScript` / `layout.ThemeToggle` godoc: clarified they are only needed for the toggle dark mode strategy, not for OS-following.

### Changed

- `display.GridColsIsValid` now recognizes `GridColsAutoFit` as a valid value.
- **Adopted `encoding/json/v2`** — the library now uses `encoding/json/v2` + `encoding/json/jsontext` in `errorpage`. Consumers must set `GOEXPERIMENT=jsonv2` (stable in Go 1.27). Deleted the `utils/jsonv2_guard_test.go` prohibition test and removed the pre-commit grep guard.
- `display.TrendWarn` — amber trend variant for StatCard (the #1 gap reported by DiscordSync, which previously mapped "warn" to `TrendDown` with an apology comment). Uses `text-amber-600 dark:text-amber-400` + right-pointing arrow icon, sr-only label "Holding at".
- `display.TableRow.Href` — clickable table rows. When set, the row gets `data-tc-row-href`, `role="link"`, `tabindex="0"`, `cursor-pointer`, and hover styling. A CSP-safe singleton script handles click navigation and keyboard support (Enter/Space). Clicks on interactive elements inside the row (links, buttons, inputs) are not hijacked. Replaces the `data-href` JS workaround used across 10+ pages in DiscordSync.
- `forms.SelectGroup` + `forms.SelectProps.Groups` — optgroup support for Select. When `Groups` is non-empty, options render as `<optgroup>` elements instead of a flat list. Each group's options go through the same `normalizeSelectOptions` normalization (Disabled+Selected clearing, single-Selected enforcement). Replaces the custom `channelGroupedSelect` in DiscordSync.
- `navigation.EndOfList` — "You've reached the end" indicator for the bottom of a list. Companion to `LoadMore` and `Pagination`. Customizable `Message`, `role="status"` for a11y, `text-gray-500 dark:text-gray-400` muted styling.
- `docs/recipes/theme-bridge.md` — documentation showing how consumers with custom semantic palettes (e.g. `bg-surface`, `bg-accent`) can remap standard Tailwind color tokens via `@theme` to use library components without forking. Replaces ~250 lines of reimplementation in SwettySwipperWeb.

## [0.14.0] — 2026-07-10

### Added

- `display.Popover` — new component: button-triggered floating panel with arbitrary content (children slot), 4 positions (`PopoverPositionTop/Bottom/Left/Right`), `role="dialog"`, `aria-haspopup`/`aria-controls`/`aria-labelledby` wiring, click-outside and Escape dismissal, CSP-safe singleton JS. The #1 most requested missing component across consumer feedback.
- `PopoverPosition` typed enum with `PopoverPositionIsValid()` + test coverage.

### Changed

- Icons coverage improved from 47.1% → 75.9% via `TestIconRTL` covering the shipped-but-untested `IconRTL` public API (all 100 path icons + spinner variant).

## [0.13.0] — 2026-07-10

### Fixed

- `htmx/InlineLoadingOverlay` — added `<span class="sr-only">Loading…</span>` for screen reader parity with `LoadingIndicator`.
- `forms/ValidationSummary` — error links now use raw `err.Field` instead of `SanitizeID(err.Field)`, so anchors match actual element IDs.
- `errorpage/FromError` — unknown errors now fall back to `FamilyCorruption` (→500) instead of `FamilyInfrastructure` (→503). An unknown error is more likely a bug than a temporary outage.
- `errorpage/ErrorPage` + `errorpage/NotFound404` — changed outer container from `<div role="region">` to `<main>` landmark (WCAG 2.4.1 Bypass Blocks).
- `forms/Form` — added `CSRFTokenName` field (defaults to `"csrf_token"`) so frameworks with different token names (Django `_csrf_token`, Rails `authenticity_token`, Spring `_csrf`) don't need to fork.

### Changed

- `navigation/Footer` — signature changed from `Footer(brandText string)` to `Footer(props FooterProps)`. `FooterProps` embeds `BaseProps` (Class/ID/Attrs/AriaLabel) matching every other component. **Breaking:** update callers to `Footer(FooterProps{BrandText: "MyApp"})`.
- Pre-commit hook (`scripts/pre-commit.sh`) — lint now uses `golangci-lint run ./...` (examples/ excluded via `.golangci.yml`), and includes a grep guard rejecting `encoding/json/v2` imports.
- AGENTS.md — renamed stale "Post-v0.9.0 Conventions" section to "Conventions"; fixed lint path typo (`./svg/...` → `./...`); corrected generated file count (61→62); added `encoding/json/v2` prohibition section.

## [0.12.1] — 2026-07-10

### Fixed

- `feedback/Toast` + `feedback/Alert` + `errorpage/ErrorAlert` — `tcToastColors`, `tcToastIcons`, and `DismissScript` were JSON-marshaled by templ's `ScriptContentOutsideStringLiteral` instead of emitted as raw JS. The `var` declarations became discarded string literals, so the variables were never declared. Fix: render entire `<script>` tags via `templ.Raw()` component, bypassing the JSON marshaling path entirely.

## [0.12.0] — 2026-07-09

### Fixed

- `navigation/Nav` — desktop link container now wraps gracefully when the number of links exceeds the viewport width. Changed from fixed `h-16` to `min-h-16 items-center` (grows to accommodate wrapped rows) and from `sm:space-x-8` to `sm:flex-wrap sm:gap-x-8 sm:gap-y-2` (wraps instead of overflowing off-screen). Works for any number of links on any screen width without JavaScript or horizontal scroll.

## [0.11.0] — 2026-07-09

### Added

### Added

- `templates/app.css` — ready-to-copy starter CSS entry-point with `@import "tailwindcss" source(none)`, project + vendored `@source` directives, `@custom-variant dark`, and commented `@theme`/`@import` blocks.
- BuildFlow `tailwind-build` provider — auto-discovers CSS entry-point files and compiles them via `tailwindcss` as part of BuildFlow's DAG, ordered after `go-mod-vendor` and `templ-generate`.
- `tailwindcss_4` added to templ-components devShell (`flake.nix`) so the binary is available without nix fallback.
- Documentation: README "Tailwind CSS Setup" section simplified to BuildFlow + starter template options. Adoption guide and migration guide updated.

### Fixed

- `errorpage/handler.go` — reverted accidental `encoding/json/v2` import to `encoding/json` (was introduced by an auto-formatter under GOEXPERIMENT=jsonv2; this repo does not use that flag).
- `navigation/breadcrumbs_templ.go` — corrected import from `encoding/json/v2` to `encoding/json` (same root cause).

### Changed

### Removed

## [0.10.0] — 2026-07-08

### Added

- Naming: `icons.Close` alias for `icons.X` (both map to `"x"`). Prefer `Close` in new code.
- RTL keyboard mapping for `display.Tabs` and `display.Dropdown` — ArrowLeft/Right swap when `dir="rtl"` is set on `<html>`.
- Demo: SkeletonCardGrid loading state showcase, anchor-linked TOC at top.
- Documentation: `docs/adr/0010-sub-template-extraction-pattern.md` (when to extract/when to keep duplication).
- Documentation: `docs/migration/v0.8-to-v0.9.md` migration guide.
- README: "Further reading" table cross-linking javascript-guide, motion-design, container-queries, recipes, and ADRs.
- README: `GridProps.Gap` + `ContainerResponsive` examples, `FormProps.Inline` filter bar example.
- `htmx.GlobalErrorHandling`: enhanced godoc example showing ToastContainer wiring.
- Benchmark suites for `forms` (Input, Select, Textarea, Combobox), `layout` (ThemeScript, ThemeToggle, Script, Minimal), `htmx` (LoadingIndicator, CSRFToken, SwapOOB), `icons` (Icon, IconWithStrokeWidth, IconPathData, IconPathJS), `utils` (Class, EnsureID, Ternary, Lookup).
- Fuzz tests for `forms.InputType`, `forms.FormMethod`, `display.ButtonHTMLType`.
- Motion-reduce compliance grep test (asserts every `transition-*`/`animate-*` in `.templ` files has `motion-reduce:` fallback).
- SKILL.md component count drift-guard test (informational, logs actual vs documented count).
- Golden package coverage boost: 70.5% → 81.8% (update-flag, mkdir, normalization edge cases, diff, lineAt).
- Dedicated sub-template tests for `errorHeader`, `actionLinkBody`, `goBackScript`, `skeletonContainer`, `definitionDetailContent`.
- `display.Tabs` auto-generates IDs for tabs that omit them (`ensureTabIDs`) and defaults `ActiveTabID` to the first tab when unset (`resolveActiveTabID`) — prevents invalid HTML and ensures WAI-ARIA keyboard-focus compliance.
- `display.Tooltip` JS propagates `aria-describedby` from wrapper to the focusable trigger element so screen readers announce tooltip text.
- `display.Accordion` uses CSS grid technique (`grid-rows-[1fr]`/`grid-rows-[0fr]`) instead of `max-h-96` — content of any height animates correctly without clipping.
- `errorpage.ErrorPageProps.StatusCode` — explicit HTTP status code override. When set (non-zero), takes precedence over the family-derived default. `NotFound()` sets 404, `Forbidden()` sets 403, `InternalError()` sets 500.
- `forms.RadioOption.Checked` — enables pre-selecting a radio option for edit forms.
- `forms.RadioProps.Required` — propagates `required` to individual radio inputs for native HTML5 validation.

### Fixed (htmx, errorpage, layout, forms, navigation)

- **`htmx.LoadingButton`**: `htmx-hide-during-request` was not a real CSS class — default text never hid during loading. Replaced with Tailwind arbitrary variant `[.htmx-request_&]:hidden`.
- **`htmx.InlineLoadingOverlay`**: static `aria-hidden="true"` was never toggled. Replaced with `role="status"` + `aria-live="polite"`.
- **`htmx` retry counter**: was set on `event.detail.elt` but cleared on `event.detail.target`. Now clears from the same element.
- **`htmx` error announcer**: `#tc-error-announcer` aria-live region was rendered but never populated. Now updated with error messages.
- **`htmx` missing catch-all**: no default `else` left `undefined` values for uncovered status codes. Added fallback.
- **`htmx.ConfirmDelete`**: `hx-confirm` was always rendered even when empty. Now conditional.
- **`htmx.SwapOOB`**: empty `Selector` produced malformed attribute. Now omits selector when empty.
- **`errorpage` status codes**: `NotFound()` returned 400 (should be 404), `Forbidden()` returned 400 (should be 403), `InternalError()` returned 503 (should be 500). Added `StatusCode` field.
- **`errorpage` a11y**: `role="region"` added to `ErrorPage`/`NotFound404` root divs. `ErrorAlert`: empty message guarded. `contextTable`: caption + `th scope`.
- **`layout.ThemeToggle`**: `querySelectorAll` syncs all instances. localStorage wrapped in try/catch.
- **`layout` FOUC**: `ThemeScript` moved before HTMX CDN scripts. Favicon type attribute removed. SRI integrity conditional.
- **`forms.RadioGroup`**: `Required` now propagates `required` to radio inputs for native validation.
- **`forms.InputGroup`**: right addon missing `pointer-events-none` — was blocking clicks.
- **`forms.FieldError`**: added `role="alert"`. Empty message guarded.
- **`navigation.LoadMore`**: `aria-label` moved from div to button.
- **`navigation` breadcrumb URL**: uses `net/url.Parse` instead of naive string check.

### Fixed (forms, feedback, display, navigation)

- **`forms.Toggle`**: `peer-checked:translate-*` classes were dynamically concatenated (`"peer-checked:" + translateClass`) at runtime, making them invisible to Tailwind's content scanner. The thumb did not slide when checked in production. Now stores complete variant-prefixed class literals (`peer-checked:translate-x-5`).
- **`navigation.Pagination`**: arrow button border-radius was dynamically concatenated (`"rounded-" + side + "-md"`), invisible to Tailwind's scanner. Now passes complete logical-property literals (`rounded-s-md`/`rounded-e-md`) that also auto-mirror in RTL.
- **`forms.Combobox` disabled hidden input**: the hidden submission input was not disabled when `Disabled: true`, so its value was still submitted (violating the HTML spec's disabled-exclusion contract). Now both visible and hidden inputs get `disabled`.
- **`forms.Combobox` stale hidden value**: typing in the text input without selecting an option left the hidden input's value stale (the pre-populated server value was silently submitted instead of the user's typed text). The `input` event handler now clears the hidden value when the user types.
- **`forms.Combobox` Enter blocking form submission**: `e.preventDefault()` was called unconditionally for Enter, even when no option was highlighted. This blocked form submission when pressing Enter in the combobox. Now Enter only prevents default when an option is actively highlighted.
- **`forms.Select` slice mutation**: `normalizeSelectOptions` mutated the caller's `[]SelectOption` in place, corrupting `Selected`/`Disabled` flags on re-render. Now returns a defensive copy.
- **`forms.Select` doc contradiction**: type comment said "Selected takes precedence (Disabled is cleared)" but code clears Selected. Documentation corrected to match the implementation (Selected is cleared).
- **`forms.Checkbox` invalid `for=""`**: a checkbox without an ID rendered `<label for="">` (invalid HTML that breaks label association). Now renders a `<span>` when no ID is present.
- **`feedback.Toast` auto-dismiss**: a toast with `Duration > 0` but no ID silently disabled auto-dismiss (the `setTimeout` was gated on `props.ID != ""`). Now auto-generates an ID via `EnsureID` so `DefaultToastProps()` (which sets Duration: 5000) auto-dismisses correctly.
- **`feedback.ProgressBar` aria-valuenow**: `aria-valuenow` used the raw `props.Current` value without clamping, producing values outside `[aria-valuemin, aria-valuemax]`. Now clamped to `[0, Total]`.
- **`display.Modal`/`display.Drawer` aria-hidden/inert sync**: the JS open/close functions only toggled CSS classes but never synced `aria-hidden` or `inert`. A JS-opened modal stayed `inert` (keyboard inaccessible) and `aria-hidden="true"` (screen reader invisible). Now `tcOpen` removes `inert` and sets `aria-hidden="false"`; `tcClose` adds `inert` and sets `aria-hidden="true"`.
- **`display.Dropdown` RTL dead code**: the RTL arrow-key ternary was inside a JS string literal (`e.key === '(document... ? ...)'`), making it dead code that never matched. Now computes `nextKey`/`prevKey` as variables outside the comparison.
- **`display.CopyButton` link navigation**: clicking the `<a>` variant followed the `href` before the "Copied!" feedback could show. Now calls `e.preventDefault()` so copy feedback is visible.

### Changed

- Deduplication sprint: 6 sub-template extractions across `errorpage`, `display`, and `feedback` packages — `errorHeader`, `goBackScript`, `actionLinkBody`, `skeletonContainer`, `definitionDetailContent`, and merged `overlayPanel` into `overlayShell`. Reduces production clone groups from t=8→4.
- Coverage boost: 152 new test functions across 6 packages (display, feedback, forms, navigation, errorpage, layout) targeting untested branches.
- Renamed `forms/radio_go.go` → `forms/radio.go` (misleading `_go.go` suffix).
- Renamed `forms/aria.go` parameter `errMsg` → `errorMessage` (descriptive, no abbreviation).
- Renamed `errorpage/fromerror.go` `cleanMessage` → `sanitizeErrorMessage` (precise verb).
- Standardized `layout/sri.go` naming: `htmxMainSRIDefault` → `sriHTMXMainDefault` (consistent with `sriHTMXMainByVersion`).
- Extracted `msgGoBack` constant in `errorpage/constructors.go` (goconst compliance — 0 lint issues).
- `goBackScript` and `overlayShellProps` reviewed for promotion/restructure — both documented with trigger conditions.
- ADR 0009 rewritten with rigorous per-clone justification for 6 remaining accepted clone groups.

### Removed

- Deleted stale `origin/modularize/strategic-split` remote branch (abandoned experiment, never merged).

## [0.9.1] — 2026-07-08

> **Note:** This version was never tagged. All changes were included in v0.10.0.
> Consumers should use `@v0.10.0` or later; `@v0.9.1` will return a 404 from the Go module proxy.

### Added

- Dark mode compliance tests: `utils.TestDarkModeCompliance` (neutral colors) and `utils.TestDarkModeSemanticColors` (semantic colors) — scanning all `.templ`/`.go` source files for missing `dark:` variants. Failing tests block CI.
- `color-scheme: light` on `:root` and `color-scheme: dark` on `.dark` in `templ-components-theme.css` — improves native form control rendering (scrollbars, checkboxes, radios, date pickers) in dark mode.
- Dark mode focus-ring and ring-offset variants on all interactive elements (`dark:focus:ring-*`, `dark:focus-visible:ring-*`, `dark:focus-visible:outline-*`, `dark:focus:ring-offset-gray-900`).
- Dark mode shadow variants on overlays and cards (`dark:shadow-black/20`).
- `progressbar.templ` modernized to use `max()`/`min()` builtins (Go 1.21+) instead of manual if-branch clamping.
- Doc comments updated with `dark:` variants in all example code.

### Fixed

- 30+ missing `dark:` variants fixed across all packages — buttons, avatars, badges, tabs, pagination, sidebar, breadcrumbs, mobile menu, theme toggle, toast dismiss, step indicator, error page families, form inputs, and more.
- `errorpage/handler.go` reverted from `encoding/json/v2` to `encoding/json` — `json/v2` requires `GOEXPERIMENT=jsonv2` which is not enabled in Go 1.26.4.

## [0.9.0] — 2026-07-06

### Added

- `display.GridProps.Gap`: typed `GridGap` enum (`GridGapSM`/`MD`/`LG`/`XL` → `gap-2`/`4`/`6`/`8`) with `gridGapLookup` map + `GridGapIsValid`. Replaces hardcoded `gap-4` in grid lookup maps — consumers can now control spacing. Defaults to `GridGapMD` (`gap-4`), backward compatible.
- `display.CopyButtonProps.Href`: when set, renders an `<a>` instead of a `<button>`. The link still copies to clipboard on click.
- `display.ImageProps.Rounded`: when `true`, adds `rounded-full` instead of `rounded-md`. Quick convenience for avatars and icons.
- `navigation.LoadMoreProps.InfiniteScroll`: when `true`, adds `hx-trigger="revealed"` for auto-loading when scrolled into view (infinite scroll pattern).
- `errorpage.NotFound404Props.LinksTitle`: configurable heading for the quick-links section. Defaults to "Popular pages".
- `errorpage.WriteNotFound404`: convenience HTTP handler that writes a `NotFound404` page with 404 status code.
- Demo app: 5 new showcase sections — sortable Table (`TypedHeaders`), inline Form filter bar (`FormProps.Inline`), container query Grid (`ContainerResponsive`), 404 page preview (`NotFound404`), Table.Body slot.
- Documentation: `ROADMAP.md` (v0.x/v1.0/v2.0+ direction), rewritten `CONTRIBUTING.md` (Nix setup, conventions, release flow), `docs/migration/v0.7-to-v0.8.md` (all changes with before/after examples).
- Benchmark suite for `errorpage` package (ErrorPage, NotFound404, ErrorDetail, ErrorAlert).

### Changed

- Contract test comment counts corrected (`display 18→23`, `navigation 6→7`).
- Grid lookup maps no longer include `gap-4` (gap is now a separate `Gap` field with its own lookup). `DefinitionGrid` updated to pass `gridGapClass(GridGapDefault)` explicitly.

## [0.8.0] — 2026-07-06

### Added

- `display.TableHeader` + `TypedHeaders []TableHeader`: sortable table columns with WAI-ARIA `aria-sort` (`ascending`/`descending`/`none`), clickable `<a>` sort links via `Href`, and visual ↑/↓ indicators. `TypedHeaders` takes precedence over `Headers []string` when set; backward compatible (empty `TypedHeaders` keeps existing header rendering). `SortDirection` enum (`None`/`Asc`/`Desc`) added to the display typed-enum set.
- `forms.FormProps.Inline`: horizontal form layout (`flex flex-wrap items-end gap-3`) instead of the default vertical stack (`space-y-6`). One-field toggle — useful for filter bars and compact toolbars. Follows the `RadioGroup.Inline` precedent.
- `navigation.Pagination`: `rel="canonical"` on the first-page link when ellipsis truncates it — tells search engines the first page is the canonical version of a paginated list. `activeSpanOrLink` sub-template gains an optional `rel` parameter.
- 14 new `IsValid()` methods across 5 packages, bringing every closed-set typed enum to full validation coverage (`AvatarStatus`, `DropdownItemKind`, `DropdownPosition`, `TabsVariant`, `OverlayKind`, `ButtonSize`, `ButtonHTMLType`, `StepIndicatorOrientation`, `ToggleSize`, `InputType`, `FormMethod`, `SwapStyle`, `icons.Name`, `SortDirection`). Every `IsValid` is now test-covered.
- `utils.TestVersionMatchesFeatures`: drift-guard test asserting `FEATURES.md` version matches `utils.Version` (mirrors the existing `TestVersionMatchesChangelog`).
- Recipe docs: [`docs/recipes/custom-table-rows.md`](docs/recipes/custom-table-rows.md) (Body slot + sortable `TypedHeaders`), [`docs/recipes/custom-404-page.md`](docs/recipes/custom-404-page.md) (`NotFound404` with custom links/search), [`docs/recipes/recipe-index.md`](docs/recipes/recipe-index.md) (index of all recipes).
- Recipe: [`docs/recipes/container-queries.md`](docs/recipes/container-queries.md) — when and how to use `ContainerResponsive` for parent-width-responsive grids.
- Reference: [`docs/motion-design.md`](docs/motion-design.md) — timing constants, duration guidelines, easing policy, and `motion-reduce` compliance rules.
- Reference: [`docs/javascript-guide.md`](docs/javascript-guide.md) — comprehensive JS patterns reference: decision ladder (native HTML → HTMX → singleton-guard → Alpine → Datastar → React islands), CSP compliance, templ's built-in JS features (`OnceHandle`, `JSFuncCall`, `JSONString`, `JSONScript`), TypeScript workflow, View Transitions API, event delegation, and anti-patterns.
- Audit: [`docs/audits/icon-rtl-mirroring.md`](docs/audits/icon-rtl-mirroring.md) — identifies 5 directional icons needing RTL mirroring, recommends `data-tc-dir-icon` + CSS approach, deferred to v1.0.
- ADR: [`docs/adr/0008-semantic-tokens.md`](docs/adr/0008-semantic-tokens.md) — semantic token layer (`bg-tc-primary`) migration plan, proposed and deferred to v1.0 with opt-in migration path.

### Changed

- **`display.StatCardProps.HxSwap` typed from `string` to `htmx.SwapStyle`** — consumers now pass typed constants (`htmx.SwapInnerHTML`) instead of raw strings, matching the pattern used by `SwapOOB`.
- **`ButtonHTMLType` converted from `map[X]bool` to `map[X]string` + `utils.Lookup`** — matches the convention used by all other enums (InputType, FormMethod, etc.).
- **`feedback.feedbackIconName` + `lookupFeedbackStyle` private helpers removed** — replaced with direct `utils.Lookup` calls, reducing custom boilerplate.
- **6 lookup maps converted from `map[string]string` to typed-key maps**: `cardPaddingLookup`, `avatarSizeLookup`, `avatarDotSizeLookup`, `badgeSizeLookup` (display); `spinnerSizeLookup`, `progressHeightLookup` (feedback). Eliminates all `string(v)` casts at call sites — invalid enum values are now caught at compile time rather than silently missing the map.
- `errorpage.CauseItem.Code` changed from raw `string` to the existing `Code` type (same package), closing a split brain where the `Code` type was defined but unused on this struct.
- `errorpage.FamilyStatusCode` simplified to use `utils.Lookup` instead of manual map+fallback.
- Motion constants (`transitionFast`, `transitionNormal`, `transitionColors`, `transitionTransform`) wired into `CopyButton` — previously only Modal and Drawer used them.
- SKILL.md authoring playbook updated with three new mandatory conventions: RTL logical properties, motion constants, and container queries.

### Fixed

- **Documentation/code split brain corrected**: AGENTS.md, flake.nix, and CHANGELOG v0.7.0 all falsely described a 6-module workspace with `go.work` — the modularization was prototyped on `modularize/strategic-split` but never merged. All three corrected to match the single-module reality.
- **`ModalSize2XL` and `DrawerSize2XL` both had value `"full"`** — identical to the deprecated `ModalSizeFull`/`DrawerFull` aliases. They resolved only by map-key accident (the alias's entry matched). Each now has its own value (`"2xl"`) with a dedicated map entry; the deprecated aliases keep `"full"` for backward compatibility.
- **Combobox WAI-ARIA compliance**: options now carry `aria-selected` (set to `"true"` on the active option alongside `data-selected`); Tab key now closes the listbox and clears `aria-activedescendant`/selection state instead of leaving stale focus. Extracted a shared `tcClearComboSelection()` helper across Escape/Enter/Tab/navigation paths.
- **Combobox `focusout` handler**: listbox now closes and `aria-activedescendant` clears when focus leaves the combobox container (mouse click outside, Tab away). Previously `aria-activedescendant` could remain stale if the outside-click handler didn't fire before blur.
- **Motion-reduce a11y gaps**: 7 `transition-colors` instances missing `motion-reduce` fallbacks fixed across `toast` (dismiss button ×2), `step_indicator`, `empty_state`, `file_input`, `errorpage` (action buttons ×2).
- `FEATURES.md` drift corrected: version `0.6.1` → `0.7.0`, removed phantom `BadgeType "Default"` value, removed already-fixed Tooltip "known issue", added `FeedbackType` to the feedback enum table (`AlertType`/`ToastType` are aliases).

## [0.7.0] — 2026-07-05

### Changed

- **RTL/i18n: all physical CSS properties migrated to logical**. Replaced `ml-`/`mr-` with `ms-`/`me-` (margin-inline-start/end), `pl-`/`pr-` with `ps-`/`pe-` (padding-inline-start/end), `left-0`/`right-0` with `start-0`/`end-0` (inset-inline-start/end), `text-left` with `text-start`, `border-l-`/`border-r-` with `border-s-`/`border-e-` across all `.templ` files. Zero behavioral change in LTR contexts (Tailwind logical utilities resolve identically). Makes the library RTL-ready for Arabic, Hebrew, Persian, and Urdu markets — consumers set `dir="rtl"` and components automatically mirror.
- **Multi-module workspace (prototyped, not shipped)**: a 6-module split was prototyped on `modularize/strategic-split` but not merged. `master` remains single-module. The split may be revisited post-v1.0.
- `go-error-family` remains a direct dependency of `errorpage` (not isolated to a sub-module since the split was not merged).

### Added

- `display.GridProps.ContainerResponsive`: when `true`, wraps the grid in an `@container` div and uses Tailwind container-query variants (`@sm:`, `@lg:`, etc.) instead of viewport breakpoints. The grid adapts to its parent container's width, not the browser viewport — useful for grids in sidebars, cards, or constrained layouts. Defaults to `false` (viewport breakpoints, current behavior). Requires Tailwind CSS v4 (container queries built into core).
- `display.CopyButton`: CSP-safe clipboard copy button with singleton event-delegation script. Copies text via `navigator.clipboard.writeText`, temporarily shows a "Copied!" label, reverts after 2s. Optional clipboard icon, fully accessible (type=button, focus ring, motion-reduce).
- `display.RelativeTime`: relative timestamp ("2 hours ago", "3 days ago") in a `<time datetime>` element. Server renders the initial text (pure Go formatting); `AutoRefresh` (defaults to `true`) injects a singleton script using native `Intl.RelativeTimeFormat` that live-updates every 30s and on `htmx:afterSettle`. Progressive enhancement — HTML carries the `datetime` attribute, JS just keeps the display fresh. Set `AutoRefresh: false` for static contexts (PDF, email).
- `display.CountBadge`: notification count overlay — renders children (e.g. a bell icon) with an absolutely-positioned count badge in the top-right corner. Overflow shows "N+" (default max 99). Zero count hides the badge entirely. Badge is `aria-hidden` (decorative — count is announced by the container's aria-label).
- `display.DefinitionGrid`: responsive grid of term-detail pairs in SimpleCard tiles. Composes through `Grid` + `SimpleCard` internally. Ideal for dashboard metrics and settings pages where many key-value pairs need to be scanned side by side.
- `display.Image`: `<img>` with lazy loading (`loading="lazy"` default), optional `width`/`height` for CLS prevention, and CSP-safe fallback source. The fallback swap uses a singleton error-capture listener (`data-tc-img-fallback` attribute) — no inline `onerror` handler.
- `navigation.LoadMore`: centered "Load more" button for cursor-based pagination. Uses `hx-get` + `hx-swap="outerHTML"` so the server response (next items + updated button) replaces this one in place. Cursor is appended as a query parameter.
- `display.CardProps.Body`: explicit `templ.Component` body slot for struct-based composition. When set, overrides children. Backward compatible — existing children-passing code is unaffected.
- `display.TableProps.Body`: explicit `templ.Component` body slot for custom `<tr>` rendering. When set, overrides `Rows` — ideal for templ loops where each row needs custom cell rendering. Follows the Card.Body pattern. Backward compatible.
- Recipe: [`docs/recipes/horizontal-filter-bar.md`](docs/recipes/horizontal-filter-bar.md) — horizontal HTMX filter bar pattern vs `forms.Form`, with copy-pasteable helper code.
- SKILL.md: "Components by use case" cross-reference table above the per-package catalogue. Consumer tip: track library component adoption in your project's AGENTS.md.
- `display.StatCardProps.HxGet`/`HxTarget`/`HxSwap`: typed HTMX fields on StatCard for HTMX-driven partial updates. When set, the corresponding `hx-*` attributes are rendered on both the `<a>` and `<div>` variants.
- Recipe: [`docs/recipes/cursor-pagination.md`](docs/recipes/cursor-pagination.md) — cursor-based pagination pattern with HTMX infinite scroll using `navigation.LoadMore`.
- ADR: [`docs/adr/0007-self-host-htmx-default.md`](docs/adr/0007-self-host-htmx-default.md) — decision to self-host htmx as default (CDN opt-in) in v1.0.

### Changed

- `display` package: 20 → 25 components (CopyButton, RelativeTime, CountBadge, DefinitionGrid, Image added).
- `navigation` package: 10 → 11 components (LoadMore added).
- README component count: 76 → 82. Display section updated with new component examples.
- Demo app: new "New Components (Session 7)" section showcasing all 6 new components + LoadMore.
- Registered all 7 new props types in `internal/contract/component_props_test.go` (the cross-package BaseProps contract inventory).
- `errorpage.NotFound404`: dedicated, visually striking 404 page with large gradient numeral hero, optional search form, quick-links card grid, and "Go home" / "Go back" actions. Welcoming navigation aid (not an alarming error). Accessible, CSP-safe, dark-mode aware. Composable via `NotFound404Props` + `NotFoundLink` types.

### Changed

- `layout.PageProps`: documented the two auto-injected `<head>` tags in godoc — `CSSPath` ("/app.css" default) and `HTMXVersion` (HTMXVersion2_0_10 default) — and how to suppress each by setting to "". `DefaultPageProps()` godoc now explicitly calls out these as the most common defaults to override when integrating with an existing asset pipeline. Addresses the "silent 404 / silent CDN tag" friction reported by two consumers.
- README layout section: new "Suppressing auto-injected `<head>` tags" subsection with copy-paste example for blanking `HTMXVersion` and `CSSPath`.
- README component catalogue: added `display.Grid` (count 19 → 20), `feedback.SkeletonCardGrid`, `StatCard.Href`, and `SimpleNav.RightItems` examples. Cross-linked the two new recipe docs.
- Registered `display.GridProps` in `internal/contract/component_props_test.go` (the cross-package BaseProps contract inventory).

### Internal

- Code review session 7: fixed stale count comments in component_props_test.go (display 18→23, nav 6→7), stale comment in fromerror.go, missing WayOutHref on 3 error constructors, extracted shared `scriptComponent()` helper (eliminates 4 near-identical functions), added `maxW2XL` named constant, fixed `allIconNames()` sorting, extracted `resolveCDNBase()` helper, removed competing package doc comments from 8 files
- Added `TestPinnedSRIMatchesCDN` network-gated test that fetches live CDN scripts and verifies pinned SRI hashes match the bytes (skips under `-short` and on network errors)
- Added `release.sh` pre-check: fails if `[Unreleased]` section body is empty
- Extracted `statCardInner` sub-template from `StatCard` so the linked (`<a>`) and unlinked (`<div>`) layouts share the icon/value/label body without duplication
- Added `TestSimpleNavForwardsRightItems`, `TestSimpleNavOmitsRightItemsWhenNil`, `TestStatCardRender/Href_*`, `TestGridResponsiveClasses`, `TestGridFallsBackForUnknownCols`, `TestGridRendersChildren`, `TestGridPropagatesBaseProps`, `TestScriptRender`, `TestSkeletonCardGridRender`
- Added golden tests for `Grid`, `StatCard.Href`, and `SkeletonCardGrid`
- Added BDD tests for `Grid` (responsive layout) and `StatCard.Href` (clickable filter)
- Added a11y tests for `Grid` (aria-label/ID propagation) and `StatCard.Href` (focus-visible ring)
- Added `ExampleGrid` godoc example
- Added `TestGridWithStatCards` and `TestStatCardWithHrefComposes` to integration composition suite
- Fixed `GridCols4`/`GridCols5` responsive ladders to include intermediate breakpoints (md) instead of jumping directly from 2 to the final count
- Modernized `ProgressBar` clamp from manual if-branch to `max(0, min(100, v))` (Go 1.21+ builtins)
- Updated `AGENTS.md`, `TODO_LIST.md`, `FEATURES.md` with session 6 conventions and component inventory
- Code review session 8: CopyButton `execCommand('copy')` fallback for non-secure HTTP contexts; `role="status"` + `aria-live="polite"` on label span; typed `OverlayKind` enum replaces untyped `closeKind`/`componentName` string fields on `overlayShellProps`; `formatRelativeTime` boundary tests; golden tests for StatCard HTMX (`div` + `a` variants) and Card.Body slot; 7 composition integration tests (CopyButton+Card, CountBadge overflow, Image+fallback, DefinitionGrid, Card.Body, Grid); benchmark tests for CopyButton, CountBadge, Image, RelativeTime, LoadMore; Image srcset/sizes documentation; replaced `formatInt` with `strconv.Itoa`; typed `Code` enum in errorpage; `IsValid()` methods for ButtonType, ModalSize, DrawerSize, DrawerSide, FeedbackType; SRI returns empty string for unknown HTMX versions
- Code review session 9: `templ.SafeURL()` XSS guard on Card.Href and Badge.Href; Image empty-src guard; `motion-reduce:animate-none` on Icon spinner, SkeletonGroup, ProgressBar indeterminate; HTMX nonce always rendered; stale FEATURES/README counts fixed; 9 more IsValid methods (BadgeType, BadgeSize, CardPadding, GridCols, TrendDirection, AvatarSize, SpinnerSize, ProgressBarSize, TooltipPosition, AvatarShape, SkeletonVariant); LoadMore uses `net/url` for cursor encoding (base64-safe); SimpleCard.Body slot; `layout.Stylesheet` helper; RTL rendering assertion tests; CSP nonce-presence assertion test across all inline-script components; dead transition constants removed; NotFound404Props registered in contract test

## [0.6.1] — 2026-07-04

### Added

- `PageProps.HTMXCDN`: overrides the CDN base URL for htmx scripts. Empty defaults to `https://cdn.jsdelivr.net/npm`. Both the htmx main script and the response-targets extension derive their URLs from this value, so consumers with a different CSP allow-list (e.g. `unpkg.com` or a self-hosted origin) no longer need to fork the library.

### Fixed

- htmx CDN switched from `unpkg.com` to `cdn.jsdelivr.net` — unpkg was not in any consumer's CSP allow-list, causing htmx scripts to be silently blocked by the browser
- `Favicon`: no `<link rel="icon">` tag is rendered when `Favicon` is empty, letting consumers provide their own favicon via `HeadContent` (e.g. a data URI that templ's URL sanitizer would otherwise reject)

### Internal

- Regenerated all `*_templ.go` files with standardized import grouping matching go.mod templ pin (v0.3.1020)
- Added cross-package `ComponentProps` contract test in `internal/contract`
- Added `scripts/release.sh` for automated one-commit releases

## [0.6.0] — 2026-06-29

### Added

- Tooltip touch-device support: click/tap toggles visibility, Escape and click-outside dismiss (idempotent JS body guarded by `window.tcTooltipAttached`, CSP-safe with nonce)
- Tooltip auto-generates an ID via `utils.EnsureID` when none is provided, so `aria-describedby` is always wired up
- Typed `HTMXVersion` enum (`HTMXVersion2_0_10`) replacing the bare string, matching the library's typed-constant convention
- `ThemeColor`/`DarkThemeColor` are now validated as CSS hex colors, falling back to `DefaultThemeColor`/`DefaultDarkThemeColor` for invalid values instead of emitting garbage into the `<meta>` tag
- Size constants (`AvatarSizeSM`/`MD`/`LG`, `BadgeSizeSM`, `SpinnerSM`, …) for programmatic size selection
- `Toggle`: `Required`, `Error`, and `HelpText` fields for form integration
- `ConfirmDelete` and `SwapOOB` now embed `BaseProps`, gaining `Class`/`ID`/`Attrs`/`AriaLabel`
- `ErrorHandlerConfig.Lang` to override the `<html lang>` attribute on error pages

### Changed

- **Breaking:** `forms.FormFieldWrapper` now takes a `FormFieldProps{ID, Label, Required, Error, HelpText}` struct instead of 5 positional parameters (affects `Input`, `Textarea`, `Select`, `FileInput`, `DatePicker`, `Combobox`)
- **Breaking:** `htmx.ConfirmDelete` now takes a `ConfirmDeleteProps{Delete, Target, Confirm}` struct instead of 3 positional strings
- **Breaking:** `htmx.SwapOOB` now takes a `SwapOOBProps{Selector, SwapStyle}` struct instead of positional parameters
- `errorpage` handler split into focused files; `WriteErrorPage` now derives the HTTP status from `props.Family` when `statusCode` is 0 (prevents status/family mismatch)
- `errorpage` renders to a buffer before writing the response, so a mid-stream templ failure can no longer emit a truncated HTML document at the wrong status code
- `Drawer` replaced inline `style="inset-y:0;left:0"` with Tailwind classes (`inset-y-0 left-0` / `right-0`) via `templ.KV` conditionals
- `PageProps.HTMXVersion` field type: `string` → `HTMXVersion`

### Fixed

- Library did not compile for consumers: four generated `*_templ.go` files (DefinitionList, ListNote, SidebarNav, PageHeader) were missing from the Git tag because a redundant `*_templ.go` line in `.gitignore` overrode the `!*_templ.go` unignore
- `Button`: invalid `aria-disabled:pointer-events-none` arbitrary variant (not real Tailwind) replaced with `pointer-events-none opacity-50` plus explicit `aria-disabled="true"` and `tabindex="-1"` for disabled links
- `Spinner`: now renders `role="img"` when `AriaLabel` is set, so the label is reachable (previously stayed `aria-hidden`)
- `Avatar`: status dot now renders in the initials/fallback branches, not just the image branch
- `errorpage.ExtractCauseChain` now handles `errors.Join` siblings (`Unwrap() []error`, Go 1.20+), not only single-error chains

### Internal

- Templ duplication reduced (19 → 17 clone groups at threshold 4) via shared `navLinkAnchor` sub-template, `emptyStateAction` helper, `mutedTextClass` constant, and `paginationPageItem`/`paginationEllipsisItem` sub-templates
- Duplicate default constants removed; `buttonVariantDefault`/`badgeStyleDefault` now derive from their lookup maps
- `internal/golden` test isolation fixed: package tests use `t.TempDir()` instead of a shared `testdata/` that raced under `t.Parallel`
- Accepted clones (`feedback/alert` ↔ `errorpage/erroralert` dismiss button; `Modal` ↔ `Drawer` panel body) documented with rationale comments

## [0.5.0] — 2026-06-28

### Added

- `display.ButtonHTMLType` enum: typed replacement for the raw `string` on `ButtonProps.Type` (button/submit/reset), with `buttonHTMLType()` normalizer that falls back to `"button"` for unknown values
- `forms.formMethod()` normalizer: validates `FormMethod` and falls back to `GET` (HTML spec default) for unknown values
- `utils.Version`: single source of truth for the library version string, with `TestVersionMatchesChangelog` drift-guard test
- GOTH stack ecosystem section in README (cross-links cqrs-htmx, go-cqrs-lite, go-error-family)

### Fixed

- `display.AvatarStatus`: unknown status values no longer render an invisible (colorless) dot — only `online` and `offline` render the status indicator
- `ButtonProps.Type`: previously a raw `string` emitted unvalidated to the DOM (`type="destroy-everything"` would render); now typed and validated
- `forms.Form`: invalid HTTP methods no longer render verbatim to the DOM
- CHANGELOG, FEATURES.md, CONTEXT.md, TODO_LIST.md: all metrics corrected to match actual code (73 components, 101 icons, 51 generated files)
- AGENTS.md: corrected false claims (generated file count 46→51, SanitizeID usage)

### Changed

- `ButtonProps.Type` field type: `string` → `ButtonHTMLType` (backward-compatible — untyped string constants still assign)
- `forms.FormProps.Method` rendering: now validated via `formMethod()` instead of raw `string()` cast
- Demo footer version: hardcoded string → `utils.Version` reference
- All 47 generated `*_templ.go` files: import grouping normalized by clean `templ generate` run

## [0.4.0] — 2026-06-27

### Added

- `display.PageHeader`: page header with Title, Subtitle, Breadcrumb, and Action component slots
- `display.DefinitionList`: two-column `<dl>` with typed `DefinitionItem` entries
- `display.ListNote`: "Showing N of M" truncation notice for truncated lists
- `navigation.SidebarNav`: vertical sidebar navigation with icons and active-route detection
- `display.StatCard.Icon` field: optional `icons.Name` rendered alongside the stat value
- `icons.IconPathData()`: exported function returning raw path data for consumers needing full `<svg>` wrapper control
- `icons.ArrowRightOnRectangle`, `icons.BuildingOffice2`, `icons.Key`: three new named icons
- `flake.nix`: reproducible devShell (go_1_26, gopls, golangci-lint, templ) and apps: `verify`, `test`, `lint`, `build`, `coverage`
- Golden snapshot tests for the `display` and `navigation` packages (`internal/golden.Assert`)
- `docs/adr-001-tailwind-v4-standard.md`, `docs/tailwind-v4-adoption-guide.md`, `docs/icons-only-adoption.md`: adoption and architecture docs

### Changed

- **Tailwind CSS v4+ adopted as the standard** for all LarsArtmann projects — no CSS-variable portability layer (see ADR-001)
- `display.Card` shell shadow: `shadow-sm` → `shadow-xs` (Tailwind v4 rename)
- `errorpage.ErrorPage` shadow: `shadow-sm` → `shadow-xs`
- `forms.Toggle` shadow: `shadow` → `shadow-sm`
- `display.Card` / `SimpleCard` share a `cardShellClass` constant for consistent styling

### Fixed

- README accuracy: corrected component count (69 → 73), icon count (99 → 101), CSS approach description ("Raw Tailwind only" → "Tailwind v4+ CSS-first"), test counts, and rewrote the theming section

## [0.3.0] — 2026-06-20

### Added

- `forms.DatePicker`: native HTML `<input type="date">` wrapper with min/max constraints, follows FormFieldWrapper pattern
- `forms.Combobox`: accessible autocomplete with client-side filtering, `role="combobox"` + `role="listbox"`, global singleton JS handler, auto-generated IDs via `utils.EnsureID`
- `utils.Lookup[K, V]`: generic map lookup with fallback — replaces the narrower `MapEnum`. Handles all map types including struct values and typed keys. Adopted at all 15 call sites, eliminating ~42 lines of duplicated boilerplate
- `utils.EnsureID(prefix, id)`: auto-generates unique IDs via `crypto/rand` (format `tc-<prefix>-<16hex>`) when a consumer omits `props.ID`
- `utils.RenderAll(t, components...)`: test helper for rendering multiple components into a concatenated string — supports integration tests
- `integration/composition_test.go`: cross-package composition tests verifying components render correctly together (full page, form with multiple inputs, modal with form content, CSP nonce consistency)
- Coverage boosters across all 10 packages — display, errorpage, feedback, forms, navigation, layout each gained dedicated coverage test files
- `display.overlayScriptComponent()`: shared overlay JS generator for Modal and Drawer — produces open/close functions, focus trap, focus save/restore, and CSP-safe `[data-tc-close]` click delegation from a single source of truth
- `navigation.SimpleNavProps` struct with `DefaultSimpleNavProps()` — replaces positional parameters, adds BaseProps embedding
- `forms.FormFieldWrapper()`: shared sub-template for Label + FieldError + helpText rendering, adopted by Input, Select, and Textarea
- `feedback.feedbackStyleMap` / `feedback.feedbackIconMap`: single source of truth for Alert and Toast styles — ensures identical appearance for the same severity
- `display.buttonVariantLookup` / `display.buttonSizeLookup`: map-based class lookups replacing switch statements
- `forms.toggleSizeMap` / `forms.toggleSizeSet`: map-based toggle size lookup replacing switch
- `errorpage.handler.go`: CSP-safe `data-tc-go-back` attribute replacing inline `onclick="history.back()"`

### Changed

- **BREAKING**: `utils.MapEnum[T ~string](m map[string]T, fallback T, key string) T` removed → replaced by `utils.Lookup[K, V](m map[K]V, key K, fallback V) V` — the old signature was too narrow, only handling string-keyed maps with string-like values. The new generic handles struct values and typed keys.
- **BREAKING**: `SimpleNav(brandText, brandHref, links, currentPath)` → `SimpleNav(SimpleNavProps)` — positional params replaced with props struct + BaseProps
- **BREAKING**: `forms.FormProps.Content templ.Component` removed — Form now uses `{ children... }` pattern matching Card, Modal, Drawer, InputGroup
- **BREAKING**: `navigation.PaginationProps.CurrentPage`, `TotalPages`, `MaxVisible` changed from `int` to `uint` — negative page numbers made unrepresentable at the type level
- **BREAKING**: `errorpage.BreadcrumbList` struct fields `Type` and `Context` swapped to match their JSON tags (`@type` and `@context`)
- Modal and Drawer: inline `onclick` handlers replaced with `data-tc-close` attribute + per-instance event delegation — CSP compliant (no `script-src-attr` needed)
- Alert and Toast: duplicate `alertStyleMap`/`alertIconMap` and `toastStyleMap`/`toastIconMap` consolidated into shared `feedbackStyleMap`/`feedbackIconMap`
- Input, Select, Textarea: now delegate field chrome rendering to `FormFieldWrapper` instead of manual Label+FieldError+helpText
- `errorpage.htmlEscape()` replaced with `html.EscapeString()` from stdlib
- `display.button_go.go`: two `switch` statements converted to map lookups with fallback constants
- `forms.toggle.templ`: `switch` converted to `toggleSizeMap` with `toggleSizeSet` struct
- `layout.ThemeToggle`: added `utils.Ternary` default for aria-label ("Toggle theme")
- `errorpage/styles.go`: `FamilyInfrastructure` changed from `slate-*` to `gray-*` for design system consistency
- `display/dropdown.templ`: stray leading whitespace on type declaration removed; `dark:hover:bg-slate-700` → `gray-700`
- `forms.InputType`: unknown types now fall back to "text" instead of panicking — matches HTML spec
- `icons.Name`: unknown icon names now fall back to the Question icon instead of crashing render
- `forms.RadioGroup`: `<fieldset>` now propagates `AriaLabel` from BaseProps (was silently dropped)
- `display.Avatar`: image branch wrapper `<div>` now propagates all BaseProps (ID, Class, AriaLabel, Attrs) — was only on inner `<img>`
- Modal, Drawer, Dropdown: empty `props.ID` now auto-generates a unique ID via `utils.EnsureID` instead of panicking
- `display.Accordion`: items with empty ID now auto-generate IDs instead of panicking
- `htmx.SwapOOB`: invalid swap styles now fall back to `outerHTML` instead of panicking
- `display.BadgeInfo`: changed from `indigo-*` to `blue-*` to match the library's primary color and `FeedbackInfo`

### Fixed

- Modal/Drawer CSP violations: 4 inline `onclick` handlers generated `script-src-attr 'unsafe-inline'` requirement — replaced with nonce'd event delegation
- Modal/Drawer HTMX regression: `data-tc-close` click listeners used per-element binding that broke on HTMX DOM swaps — replaced with event delegation on overlay container
- Toast icon split brain: server-rendered toasts showed XCircle for errors, client-side tcShowToast showed ExclamationTriangle — unified to use `feedbackIconMap` as single source of truth
- `navigation.BreadcrumbList` struct field naming lie: `Type`/`Context` were swapped relative to their JSON tags
- `forms/validation.templ`: pluralization `"error(s)"` → proper `"%d error%s"` with Ternary
- Removed dead code: `utils.AssertContainsClass` — identical to `AssertContains`, zero callers

## [0.2.0] — 2026-06-08

### Added

- `display.Drawer`: accessible side panel component with left/right slide, focus trap, Escape key, backdrop click, configurable size (SM/MD/LG/XL/Full)
- `forms.ValidationSummary`: accessible error summary with icon, error count, linked field errors, `role="alert"`
- 25 new Heroicons (98 path icons + 1 Spinner = 99 total): ArchiveBox, ArrowPath, Bars3, Beaker, Bolt, BugAnt, Calculator, Cube, FaceSmile, Fire, FolderOpen, Gift, HandThumbUp, Hashtag, PuzzlePiece, RocketLaunch, Server, Signal, Squares2x2, AcademicCap, ArrowDownOnSquare, ArrowUpOnSquare, BellSlash, Camera, NoSymbol
- `internal/golden`: golden file comparison package with CSS class normalization for deterministic snapshot testing
- Coverage tests for display (Drawer) and forms (ValidationSummary) packages
- CI coverage threshold raised from 60% to 70%
- `feedback/progress.templ` split into `progressbar.templ` + `step_indicator.templ` for code organization
- `errorpage` package: 3 components for presenting structured errors on the web
  - `ErrorPage`: full-page error view with Wix-style What/Why/Fix/WayOut layout
  - `ErrorDetail`: inline error detail card with context table, cause chain, and suggested fix
  - `ErrorAlert`: family-aware alert banner with dismiss support
  - 5 error families (Rejection, Conflict, Transient, Corruption, Infrastructure) with distinct color/icon/tone
  - `FamilyStatusCode()`: maps Family → HTTP status code (400/409/503/500/503)
  - `ContextMap()`: converts map[string]string → []ContextPair
  - `ExtractCauseChain()`: walks Unwrap() chain to build CauseItem slice
  - `ParseFamily(string) Family`: case-insensitive string→Family conversion
  - `FamilyFromErrorFamily(errorfamily.Family) Family`: converts go-error-family int enum to errorpage string
  - `FamilyIsValid(Family) bool`, `FamilyIcon(Family) icons.Name`: validation and icon lookup
- `utils.DismissScript()`: shared dismiss JS extracted from feedback package (single source of truth)
- DismissScript call pattern unified: both feedback and errorpage call `utils.DismissScript()` directly (removed `feedback.dismissScript()` private wrapper)
- `errorpage/handler.go`: `http.Handler` integration for serving error pages
  - `ErrorHandler(err, cfg)`: returns `http.Handler` with correct HTTP status, Content-Type, and family-aware rendering
  - `FromError(err)`: type-safe conversion — uses `errors.AsType[errorfamily.Classified]()` for go-error-family, falls back to string-based interface, extracts Why/Fix from `Family.DefaultWhy()`/`DefaultFix()`
  - 6 pre-built constructors: `NotFound()`, `Forbidden()`, `BadRequest(msg)`, `Conflict(msg)`, `ServiceUnavailable()`, `InternalError()` with code constants
  - `WriteError()` and `WriteErrorPage()` convenience wrappers for `http.ResponseWriter`
  - `ErrorHandlerConfig.Override` callback for per-error customization
  - `ErrorHandlerConfig.HTMLShell`: wraps error page in valid HTML document (DOCTYPE/html/head/title/body)
  - `ErrorHandlerConfig.JSON`: renders JSON error response (family/code/message/title/why/fix) for API/HTMX endpoints
  - Render errors logged via `slog.Error` instead of silently discarded
- `errorpage/shared.templ`: 6 shared sub-templates extracted (familyIcon, fixCard, causeList, contextTable, timestampFooter, familyBadge) — eliminated 9 duplicated HTML patterns
- HTMX `GlobalErrorHandling`: family-aware error parsing — structured JSON responses with `family` field now map to appropriate toast types instead of generic status-code logic
- HTMX `ErrorHandlingConfig`: configurable error handling — `MaxErrorHistory`, `MaxRetries`, `RetryDelayMS` with `DefaultErrorHandlingConfig()`. Includes `tc-error-announcer` div with `aria-live="polite"` for screen reader announcements
- `icons.IconWithStrokeWidth(name, class, strokeWidth)`: custom stroke-width variant of Icon (default uses 1.5)
- `icons.allIconNames()`: auto-generated from `iconPathData` map — no manual list to maintain
- `icons.iconPaths()`: validates no empty segments from stray `|` separators (panics on malformed data)
- `navigation.Pagination`: `rel="prev"`/`rel="next"` on arrow links for SEO, ellipsis rendering when visible range is truncated
- `navigation.Breadcrumbs`: `Separator` field for custom separators, `JSONLD` field enables JSON-LD structured data
- `display.DropdownItemKind`: typed enum (`DropdownItemLink`, `DropdownItemButton`) with backward compat via `IsLink()` fallback
- `layout.DefaultThemeColor` / `layout.DefaultDarkThemeColor`: named constants replacing magic hex values
- `forms.normalizeSelectOptions()`: resolves Disabled+Selected contradiction (clears Selected when both are true)
- `display.SimpleCard`: composes through `Card` internally instead of duplicating shell CSS

### Changed

- **BREAKING**: `Spinner(size SpinnerSize, colorClass string)` → `Spinner(SpinnerProps)` with BaseProps support (ID, Class, AriaLabel, Attrs), Size, Color fields
- **BREAKING**: `ConflictError(msg)` renamed to `Conflict(msg)` for naming consistency with other constructors
- **BREAKING**: `GlobalErrorHandling(nonce string)` → `GlobalErrorHandling(cfg ErrorHandlingConfig)` — configurable error handling with struct
- **BREAKING**: `DropdownItem` now has `Kind DropdownItemKind` field; backward compat via `IsLink()` fallback to Href discrimination
- **BREAKING**: `FromError()` now uses `errors.AsType[errorfamily.Classified]()` — requires `github.com/larsartmann/go-error-family` v0.2.0
- Added `github.com/larsartmann/go-error-family` v0.2.0 as dependency for type-safe error family bridging
- Render errors in `ErrorHandler`/`WriteErrorPage` now logged via `slog.Error` instead of silently discarded
- DismissScript call pattern unified: removed `feedback.dismissScript()` wrapper, all callers use `utils.DismissScript()` directly
- **BREAKING**: `Tab.Active bool` removed from `Tab` struct → `TabsProps.ActiveTabID string` on parent. Prevents zero/multiple active tabs
- Test deduplication: eliminated all 19 clone groups across 7 packages using extracted helpers, table-driven tests, and merged duplicates
- Coverage improvements: display 71.8%→72.7%, forms 70.8%→72.0%, navigation 72.2%→73.2%
- Added comprehensive edge case tests for error boundaries (nil/empty inputs, invalid enum fallbacks)
- Added benchmarks for hot render paths: Class merge, Badge, Card, Table, Modal, Dropdown
- Standardized error messages in `validateDropdownID()` and `validateModalID()` to use `fmt.Errorf()`
- Fixed 5 pre-existing goconst lint warnings in `forms/bdd_test.go` by extracting test constants
- Removed stale `MergeAttrs`, `Deref`, `DerefOr`, `BoolString` references from FEATURES.md (removed in v0.2)
- **BREAKING**: `BadgeDefault` constant removed → use `BadgeNeutral`. `DefaultBadgeProps()` now returns `BadgeNeutral`
- **BREAKING**: `ErrorAttrs(id, errMsg)` → `ErrorAttrs(id, errMsg, helpTextID)` — now links both error and help text IDs in `aria-describedby`
- **BREAKING**: `Minimal(title, locale string)` → `Minimal(MinimalProps)` for consistency with `Base`
- **BREAKING**: `LoadingIndicator()` → `LoadingIndicator(spinner templ.Component)` — decoupled from feedback package
- **BREAKING**: `InlineLoadingOverlay(id)` → `InlineLoadingOverlay(id, spinner templ.Component)`
- **BREAKING**: `LoadingButton(default, loading)` → `LoadingButton(default, loading, spinner templ.Component)`
- Badge color/dot maps consolidated into single `badgeStyleMap` with `badgeStyle` struct
- Tooltip position functions consolidated into `tooltipPositionMap` with `tooltipPositionStyles` struct
- Card shell CSS (`bg-white dark:bg-slate-800 border...`) extracted to `cardShellClass` constant
- HTMX CDN URL construction extracted to `htmxCDNURL()` helper
- Error handling JS magic numbers extracted to named constants (`MAX_ERROR_HISTORY`, `MAX_RETRIES`, `RETRY_DELAY_MS`)
- Toast icon paths now generated from Go `iconPathData` via `icons.IconPathJS()` — fixes copy-paste bug where error and warning had identical paths
- Avatar status dot now scales with avatar size (XS→1.5, SM→2, MD→2.5, LG→3, XL→3.5)
- `Exclamation` icon constant deprecated — use `ExclamationCircle` instead
- `icons.IconAttrs()` removed (was dead code — never called outside tests)
- ProgressBar a11y test moved from display to feedback package
- `TestIconCount` now dynamically checks `allIconNames` count matches `iconPathData` (+1 Spinner)

### Fixed

- NavLinkProps `Attrs` field shadowing `BaseProps.Attrs` — consumer attrs were silently dropped
- Dropdown JS XSS vulnerability — raw `props.ID` interpolated into JS. Now uses `strconv.Quote()`
- Accordion state coupling — `hidden` attribute prevented JS toggle from working on server-closed items. Now uses `data-open` attribute
- Modal/Dropdown empty ID produces broken ARIA attributes — now panics with clear error message
- Dropdown `sanitizeJSIdent` and `dropdownInitScript` unused functions removed
- Toast JS `error` and `warning` had identical SVG path data (copy-paste bug)

### Added

- `validateDropdownID()` and `validateModalID()` for required ID validation at render time
- Pre-commit hook replaced with project's own script
- `.golangci.yml` excludes examples from lint
- `icons.IconPathJS()` exported helper for JS icon path generation
- `toastJSIconPaths()` generates toast icon map from Go icon data (single source of truth)
- `htmxCDNURL()` helper for HTMX CDN URL construction
- `MinimalProps` struct and `DefaultMinimalProps()` for minimal layout
- ADR 0001: Two Icon Systems documentation
- `ErrorAttrs` now supports `helpTextID` parameter for dual `aria-describedby` references
- `avatarDotSizeClass()` for proportional status dot sizing

## [0.1.0] - 2026-01-01

### Added

- Initial release with 56 components, 44 types, 42 icons
- Display: Card, Badge, Modal, Table, Tabs, Avatar, Tooltip, Accordion, Dropdown, Empty State
- Feedback: Alert, Toast, Spinner, Progress Bar, Step Indicator, Skeleton, Loading
- Forms: Input, Select, Textarea, Checkbox, Label
- Navigation: Nav, Breadcrumbs, Pagination, Mobile Menu
- HTMX: Loading indicators, error handling, CSRF, OOB swap, confirm delete
- Layout: Base HTML, theme toggle, dark mode support
- Icons: 42 named SVG icons
