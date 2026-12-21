> **Live remainder:** archived 2026-12-21 by the cadence ritual (routing pass, nothing re-verified).
> Every unstruck table row and numbered item of this report carries a routed arrow to TODO_LIST.md
> row 657 ("Harvested 2026-12-21", the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row); items the report struck itself keep their
> verdict, and nothing else was re-verified. Triage that row once, then strike it.

# Status: four open issues fixed in the working tree, uncommitted — 2026-12-01 16:17

**Scope line.** One session, branch `integrate/open-work`, HEAD `04c16eca`. The
user showed four open issues (#102, #93, #100, #105) and asked to break them
down, execute and verify step by step. 238 paths changed in the working tree,
none committed, nothing pushed, no issue closed, no branch deleted (all need
an explicit word). Machine load from other sessions was 70–216 on 32 cores
for the entire session; that shaped what could be proven.

Not read or touched: `feat/layout-seo-meta`, the stale `search-pair` and
`wip/legal-pages` branches, the release process, anything outside the four
issues and their pin sites.

---

## a) FULLY DONE

1. **#105 — htmx 2.0.11, embedded copy is now the real artifact.**
   `layout/static/htmx.min.js` holds the unmodified `dist/htmx.min.js` of
   htmx.org 2.0.11 (52 KB, sha256 `d6fdc75f…0f717`). The old file was a
   beautified copy of the minified build (82 KB) that matched no upstream
   release. `layout.HTMXVersion2_0_11` is the new default;
   `HTMXVersion2_0_10` stays exported with its own SRI hash
   (`sriHTMXMain2_0_10`). Verified at source: npm registry `latest` = 2.0.11;
   both SRI hashes reproduce against the live CDN; embedded bytes equal the
   CDN bytes (`TestEmbeddedHTMXMatchesCDNBytes`).
2. **#105 — the pin.** New `layout/htmx_bundle_test.go`:
   `TestPinnedHTMXBundleContract` pins sha256, the `version:"…"` marker, the
   responseHandling ladder, the events the library listens for, the
   indicator/request class names, two structural regexes, and the absence of
   `</script`; `TestPinnedHTMXVersionAlignment` ties embed, CDN default and
   SRI table together. `sri_net_test.go` refactored onto one
   `fetchCDNScript` helper and now covers the legacy version too.
3. **#105 — runtime facts re-verified in the 2.0.11 bytes**, not the release
   notes: responseHandling defaults, no `aria-busy`, `afterRequest` from load
   and error paths with `successful`, queue-last while in flight, the
   `[autofocus]` focus pass, every `htmx:*` event and `hx-*` attribute the
   library emits still exists. Fact-bearing comments and docs updated
   (kanban, loadmore, transport-wiring, datastar facts, server-side
   validation, version-support and its website twin, migration guide, AGENTS,
   FEATURES, CONTEXT, CONTRIBUTING).
4. **#93 — per-part classes.** `CardProps.SubtitleClass`,
   `PageHeaderProps.SubtitleClass`, `SectionHeadingProps.SubTitleClass`,
   `EmptyStateProps.DescriptionClass`, merged last (the `TitleClass`
   convention), and `display.MutedTextClass` exported. Default render is
   byte-identical: every pre-existing golden matched untouched.
5. **#93 — proof.** Four new goldens, `display/muted_text_test.go`, and a
   browser test `visualtest/muted_text_contrast_e2e_test.go`: on `bg-gray-200`
   in light mode axe flags the default (positive control) and reports zero
   blocking violations with the override. Passed.
6. **#100 — templ v0.3.1118 as one event.** Nine `go.mod` pins via `go get` +
   per-module `tidy` (clean `-diff`); flake `templGen` rev, source hash
   (method validated by reproducing the committed 1100 hash) and vendorHash;
   generator built from the true tag (`templ version` = v0.3.1118); all 153
   generated files regenerated; `cmd/tc/doctor.go` constant; CI workflow
   install; demo Dockerfile; docs. `check-templ-gate.sh`: GATE CLOSED.
   Generated code differs only in the `// templ: version:` header.
7. **Clone gate.** It caught a real consequence of my edit (a one-line
   `{ props.Subtitle }` group whose hash changed). Triaged as the accepted
   class, ADR-0009 pass entry written, baseline re-recorded with the pinned
   binary at `93432fd910fb`: still 143 groups, `Found total 0`.
8. **Lanes green:** root `go test ./...` (twice, after each issue); per-module
   `GOWORK=off` loop for six modules; visualtest vet; website suite; full
   `nix run .#lint` (seven modules + actionlint, 0 issues); CSS lane
   (recompile produced no change); docs counts (369 → 373 goldens in five
   files, width-preserving table edits); class inventory, starter twin,
   sources mirror, countgen.
9. **Browser:** 34 htmx-dependent e2e tests passed serially on 2.0.11
   (kanban both transports, pending register, failure revert, focus
   preservation, wire forms, polled region, LoadMore, toasts). A later full
   suite run completed with every pixel golden passing, including the
   `htmx` demo route.
10. **Bookkeeping:** CHANGELOG `[Unreleased]` (two Added/Changed entries),
    TODO row 518 (upstream watcher has no htmx probe), TODO row 483 radar
    refreshed.

## b) PARTIALLY DONE

1. **`TestDemoNavTimingBudget` is unproven, not failed-and-fixed.** Full run: **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   first paint 1712 ms against a 1500 ms on one route. Isolated rerun: a
   different route, a missing paint entry. Different failure each time at
   load ~150 says contention, but I have no clean-machine run to show green.
   I did not touch the budget. Remaining: one full `nix run .#visual` on a
   quiet machine.
2. **`scripts/ci-repro.sh` never printed a VERDICT.** It stops at "Verify no **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   untracked changes" on an uncommitted tree by design. Its first three
   steps passed (generate on 1118, all generated files tracked, tidy); I ran
   the other lanes individually instead. Remaining: run it at the commit.
3. **Demo prose `htmx:beforeOnError`** (an event htmx has never dispatched in **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   any 2.x build) — I fixed it, then reverted it: regenerating its two route
   goldens hit the harness's fixed 20 s capture deadline twice under load. A
   known-stale sentence remains on the demo page. Remaining: redo on a quiet
   machine, then `-update` the two `htmx_*` goldens.
4. **Upstream-watch coverage for htmx** — identified, written as TODO 518, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   not implemented: the workflow assumes Go proxy sources and I could only
   validate new YAML by pushing.
5. **`SimpleEmptyState`** takes a bare string; any override is a breaking **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   signature change. Left alone deliberately; #93 stays honest about it.

## c) NOT STARTED

1. Commit, push, close #93/#100/#105, then #102 after master is green. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
2. Branch cleanup (`wip/legal-pages`, `search-pair`, `feat/layout-seo-meta`, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   `integrate/open-work`), both local and remote.
3. Release vehicle for this work (one release or split). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
4. Moving daemon commit `04c16eca` (six status reports) onto `master`; it **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
   landed on `integrate/open-work` only.
5. `<hx-partial>` (new in 2.0.11) as a component/recipe opportunity. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
6. htmx 4.x audit (the v4 checklist's trigger fired 2026-11-07). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
7. Any look inside the 17 unmerged commits of `feat/layout-seo-meta`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**

## d) TOTALLY FUCKED UP

Nothing was destroyed; no data lost. Honest mistakes, by severity:

1. **I edited a tracked demo page for a cosmetic prose fix while the browser
   suite could not regenerate goldens.** That left the tree with two stale
   pixel goldens until I noticed the route mismatch in a full run and
   reverted. Should have known better than to touch a golden-covered page
   under load 150. Cost: one wasted 10-minute run and a revert.
2. **Ran the full visual suite concurrently with lint and nix builds.** It
   was killed by the 10-minute default timeout at load 110, and I lost a run
   to it. The repo's own note says never run `ci-repro` next to `visual`; I
   ran lint and a Go build next to it instead.
3. **Two sloppy first drafts.** `display/muted_text_test.go` was written
   with leftover struct fields, a typo and a mismatched margin; the visualtest
   file built `children` and never passed them to `Base` (caught by `go vet`
   and fixed), and hand-rolled `itoa`. All fixed before any test run counted.
4. **Three attempts at the markdown table edit** before I read the table's
   padding style correctly (first script looked for padding after the final
   pipe; second stripped last-cell padding and churned 54 rows). Restored
   from copies each time; final diffs are content-only.
5. **A deletion command was blocked by the hook** (`rm -f` of generated files
   before regeneration). Unnecessary anyway; `templ generate` overwrites.
6. **`rg` skipped hidden dirs**, so my first pin-site search missed
   `.github/workflows/ci.yaml`; `TestTemplVersionPin` caught it.
7. **Claimed a count before checking it**: wrote "4.3:1" and "eight days old"
   in CHANGELOG/TODO from memory; both corrected (4.31:1 from the issue;
   four weeks).
8. **Status was asserted from a summary at the start of the session** rather
   than re-verified; the daemon commit `04c16eca` only surfaced at the end.

## e) WHAT WE SHOULD IMPROVE

1. **`ci-repro.sh` should offer a `--no-git-gate` lane set** for uncommitted
   trees, so local verification does not depend on a commit.
2. **Visual harness capture deadline should be overridable by env** (today a
   hardcoded 20 s in `visualtest/harness.go:367`); under load every failure
   reads as a capture timeout and nothing can be regenerated.
3. **`TestDemoNavTimingBudget` should skip or mark itself inconclusive** when
   host load exceeds a threshold; a wall-clock budget on a shared box is a
   coin flip.
4. **Golden-covered demo pages should be off-limits for drive-by prose
   fixes** unless goldens are regenerated in the same step (my mistake, the
   repo already half-says this).
5. **Upstream watcher needs npm sources** (TODO 518); two of three pinned
   counterparty artifacts are JS, not Go modules.
6. **htmx bump checklist**: grep `verified.*2\.0\.\d+` style phrases as a
   second pass; the fact-bearing comments were the risky surface, not the
   version string.
7. **templ bump recipe** is now in AGENTS.md line 89 (typed placeholder hash,
   build the generator derivation alone); a script would be better.
8. **The daemon commits during active sessions**; a session should check
   `git log` before asserting branch state, not only `git status`.

## f) Next tasks (harvest-ready, NOT written to TODO_LIST except #1)

| #                                                                                                                                                            | Task                                                                                                                          | Impact | Effort | Category |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | -------- |
| 1 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Upstream watch: npm probes for `htmx.org` + `htmx-ext-response-targets` (TODO 518)                                            | High   | S      | Feature  |
| 2 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Full `nix run .#visual` on a quiet machine; read `TestDemoNavTimingBudget` green                                              | High   | S      | Quality  |
| 3 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Fix demo prose `htmx:beforeOnError`, regenerate `htmx_light`/`htmx_dark` goldens                                              | Low    | S      | Docs     |
| 4 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Commit this tree; run `scripts/ci-repro.sh --lint --css --website --tidy` at the commit; read VERDICT                         | High   | S      | Process  |
| 5 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Push master; watch CI; close #93, #100, #105; close #102 when green                                                           | High   | S      | Process  |
| 6 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Decide release vehicle (1.29.0: legal pages + search + htmx 2.0.11 + templ 1118 + muted-text classes)                         | Medium | S      | Process  |
| 7 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | `ci-repro.sh`: lane set that skips the git gate for uncommitted trees                                                         | Medium | S      | Tooling  |
| 8 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Visual harness: env override for `captureTimeout`                                                                             | Medium | S      | Tooling  |
| 9 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**  | Nav timing budget: load-aware skip or inconclusive marker                                                                     | Medium | S      | Quality  |
| 10 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Cherry-pick `04c16eca` (status reports) onto master or accept the divergence                                                  | Low    | S      | Process  |
| 11 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Delete stale branches local+remote (`wip/legal-pages`, `search-pair`, `feat/layout-seo-meta`) after confirming nothing wanted | Medium | S      | Process  |
| 12 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Audit the 17 unmerged `feat/layout-seo-meta` commits line by line                                                             | Medium | M      | Process  |
| 13 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Remove worktree `tc-search` (untracked copy of a file master already has)                                                     | Low    | S      | Process  |
| 14 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Pin the HTML checker used by `ci-repro.sh`/`check-html-valid.sh` (5 false errors on untouched master with the unpinned build) | Medium | S      | CI       |
| 15 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | `<hx-partial>` evaluation: a multi-target swap recipe on 2.0.11                                                               | Low    | M      | Feature  |
| 16 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | `SimpleEmptyState`: props-based variant with a class field (v2 candidate)                                                     | Low    | S      | Feature  |
| 17 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | README code example: show `SubtitleClass` next to `TitleClass`/`HeaderClass`                                                  | Low    | S      | Docs     |
| 18 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Add `DescriptionClass`/`SubtitleClass` to the demo display page so the override has a visible example                         | Low    | S      | Demo     |
| 19 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Extract a `scripts/templ-bump.sh` from the AGENTS.md recipe (hashes, go get, regenerate, gate)                                | Medium | M      | Tooling  |
| 20 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | htmx 4.x audit per the migration checklist (trigger fired 2026-11-07)                                                         | Medium | L      | Feature  |
| 21 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Consumer pairing note in `docs/version-support.md`: releases from this change pin templ ≥ v0.3.1118                           | Low    | S      | Docs     |
| 22 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | `TC` docs: record that the embed was a beautified artifact for two releases (so nobody hunts for a lost build)                | Low    | S      | Docs     |
| 23 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Run `scripts/erraudit-sweep.sh` on the new test files                                                                         | Low    | S      | Quality  |
| 24 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | `docs/guard-tests.md` in the skill: add `TestPinnedHTMXBundleContract` to the guard matrix                                    | Low    | S      | Docs     |
| 25 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Website: rebuild + redeploy so `version-support` and `api-reference` show the new pins                                        | Low    | S      | Website  |
| 26 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Re-run `scripts/coverage-library.sh --gate 94` (new code paths: bundle guard, per-part classes)                               | Medium | S      | Quality  |
| 27 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Tidy Probe workflow: confirm the per-module tidy result (testify dropped as indirect in two modules) is what CI expects       | Medium | S      | CI       |
| 28 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Chase the `test@example.com` author identity writer (six cherry-picked commits carried it last session)                       | Medium | M      | Process  |
| 29 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Review TODO 512 (consumer sweep for new pins) now that templ moved again                                                      | Medium | M      | Process  |
| 30 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row** | Cross-browser diagnostics run (`nix run .#crossbrowser`) on the new htmx bundle, findings lane                                | Low    | M      | Quality  |

## g) Questions I cannot answer myself

1. **May I commit this tree and push `master`** (then close #93/#100/#105 and #102 once CI is green)? Everything is verified except the load-dependent browser items. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
2. **One release (1.29.0) for legal pages + search pair + htmx 2.0.11 + templ 1118 + muted-text classes, or split?** The htmx and templ bumps change what every consumer ships; the features are additive. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**
3. **Should `master` take daemon commit `04c16eca`** (the six status reports) and the three stale branches be deleted, or do you want to review `feat/layout-seo-meta`'s 17 commits first? **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 16-17 Status: four open issues fixed in the working tree, uncommitted — 2026" row**

_Waiting for instructions._
