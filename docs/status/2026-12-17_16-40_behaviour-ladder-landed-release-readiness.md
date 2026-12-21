# Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)

**Scope line.** This report closes the behaviour-ladder follow-through
(`docs/planning/2026-12-16_19-51_behaviour-ladder-follow-through-PARETO-PLAN.md`).
It describes branch `feat/behaviour-ladder-arrival` at `c6053c69` (13 commits on
`origin/master` `9871c2ab`, 84 files, +4777/−234). **Verified at report time:**
`scripts/ci-repro.sh --lint --css --website` at `c6053c69` reads
`VERDICT: PASS (exit 0)` (lint 0 issues in every module, CSS freshness, website
build and tidy check, art-dupl gate at the pinned binary); the full visual suite
(`nix run .#visual -- -count=1`, 468 s) passed every test except one site-route
golden (`site-index-dark-desktop`, 0.33 % of pixels in the band y 2532–2871) that
then passed four times in a row in isolation (`-count=3` after a single run), the
documented load-flake class; the ten new browser tests ran green in the same
suite. **Not verified:** Firefox and WebKit (M16 not run); the push and the PR
checks (this report is written before them); anything about the release cut
itself (owner decision, see the last section). **Tree state:** the isolated
worktree `/home/lars/.cache/worktrees/tc-behaviour-ladder` is clean; the main
checkout `/home/lars/projects/templ-components` holds only foreign residue now
(13 files, listed below).

---

## a) Fully done

| Item                                                                                                                                                                       | Evidence                                                                                                                                                                                                                           |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~Whole session landed as 8 new commits on a branch rebuilt from `origin/master`~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21) | ~~`git log --oneline origin/master..HEAD`: evidence, browser suites, writer, palette cleanup, runner + ratchet, docs, release notes, stylesheet~~                                                                                  |
| ~~Singleton-script writer (TODO 523/526)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                         | ~~`utils.SingletonScriptComponent`: page guard, nonce rules through the canonical writer, one shared MutationObserver replaying registered rebinders; the name is validated as an identifier at render time (`ErrSingletonName`)~~ |
| ~~Carousel, RelativeTime, Tooltip migrated; their htmx-only listeners dropped~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)    | ~~ratchets `TestSingletonScriptsArriveThroughTheWriter` + `TestHtmxSubscriptionRatchet`~~                                                                                                                                          |
| ~~Arrival proof for ALL THREE migrated scripts in a real browser~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                 | ~~`visualtest/arrival_e2e_test.go` (carousel bound, dots synced), `arrival_more_e2e_test.go` (arrived + stale `<time>` formatted, tooltip aria propagated, each within a 3 s bound that excludes the 30 s refresh interval)~~      |
| ~~Runtime facts pinned in the browser (TODO 530/531)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                             | ~~`datastar_behaviour_e2e_test.go` (+ its harness file), `htmx_nonce_e2e_test.go`~~                                                                                                                                                |
| ~~Real helpers and teardown (TODO 532)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                           | ~~`datastar_helpers_e2e_test.go`: the real `tcSearch` inside `data-show`/`data-text` with asserted scores; an interval action stops after a patch removes its element~~                                                            |
| ~~New consumer fact~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                              | ~~`data-model` does not exist in the pinned runtime (v1 renamed it `data-bind`); found by the helper test, source-checked in the bundle, recorded in the facts sheet and the release notes~~                                       |
| ~~Evidence, second probe pack, note, memo (TODO 529/533)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                         | ~~`docs/research/evidence/datastar-behaviour-probe/` (14 pages, runner, checksums, README), review §6.2/§6.3 + §7 status block~~                                                                                                   |
| ~~Clone-runnable probe (M18)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                     | ~~`scripts/runtime-probe.sh` (Chromium from env, PATH or a Nix shell); sixth plan-authoring checklist item; the daemon data point recorded~~                                                                                       |
| ~~Sleep ratchet (TODO 528)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                       | ~~`TestLiteralSleepRatchet`: the 19 literal-duration sleeps are a ceiling~~                                                                                                                                                        |
| ~~Dead `open-restore` listener deleted (half of TODO 525)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                        | ~~commit `11df201e`, 7 palette goldens regenerated, CHANGELOG `Removed`~~                                                                                                                                                          |
| ~~Docs for the writer~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                            | ~~JavaScript guide, transport-wiring arrival paragraph, DOMAIN_LANGUAGE (Singleton Script Writer, Rebinder), FEATURES row, skill index + catalogue + authoring guide + guard list~~                                                |
| ~~Bookkeeping~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                    | ~~TODO rows 528–533 closed with what shipped, 525/534 annotated; plan execution-status block; release notes draft extended; AGENTS.md at 217 lines with the isolated-worktree recipe~~                                             |
| ~~Main checkout cleaned of my duplicates~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                         | ~~`git status --short` there lists only the foreign files; a full backup of what was removed is `~/.cache/tc-behaviour-transfer/{mine.patch,untracked.tgz}`~~                                                                      |

## b) Partially done

1. **Publication.** The branch is local until pushed; the PR and its checks are **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   the next step (this report is committed first so the tip it names exists).
2. **The remaining singleton scripts (24 of 29)** stay on the old spelling. The **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   ratchet allows migrating them one by one; nothing is silently broken: they
   work at page load and under htmx exactly as before.
3. **M16 cross-engine** was not run. Every Datastar fact in the repository is **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   Chromium-proven only. It stays a findings lane (ADR-0048); row 534 says so.
4. **The `tc:<component>:<verb>` event convention** (TODO 525) is untouched: a **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   design decision with no consumer asking for it yet.
5. **Foreign residue in the main checkout** is preserved, not resolved: eight **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   `go.mod` files whose sibling pins equal the LOCAL release master
   (`c6d5ca68`, v1.30.0) while `origin/master` is at v1.29.0, `flake.lock`
   (same minute, 2026-12-16 23:44), the css-companion WIP
   (`cmd/tc/css.go`, `cmd/tc/css_test.go`, `docs/cli.md`, PR #112's scope) and
   a one-line `FEATURES.md` edit from 10:31 today that no session of mine made.

## c) Not started (owner-gated, by design)

- M23 to M27 attribute-dialect pilots and ADR-0037 ratify-or-drop: the memo
  (`docs/research/behaviour-ladder-decisions.md`, D1/D2) gates them on the
  owner; nothing was implemented against them. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**

## d) Totally fucked up

1. **The night's biggest loss was process, not code.** Roughly eleven hours of
   finished work sat uncommittable because another actor's pin sync broke the
   version guard, and I kept waiting on a watcher instead of moving to an
   isolated worktree at the first blocked commit. The move itself took four
   minutes once decided.
2. **I misread that residue for hours as a live release-prep session.** The
   go.mod files were last touched at 23:43 on 2026-12-16 by nothing that is
   running; "wait for it to land" was the wrong plan, and the watcher was
   theatre.
3. **The `data-model` fixture bug cost four browser runs** because I wrote the
   fixture from memory of pre-v1 Datastar and then chased the symptom (event
   types, scopes) before checking the bundle for the plugin name. The bundle
   grep would have been the first move.
4. **Two assertions were written from memory again** (the rank score "c:3" that
   is "c:4", and a duplicate `id="tip-trigger"` that made the assertion read the
   host element). Same lesson as the carousel dots, third time.
5. **The CSS freshness lane failed the first full verification** because I
   edited templates and Go sources without recompiling the demo stylesheet,
   although AGENTS.md says so in bold.
6. **The 375-line test file tripped the 350-line guard** at commit time, after
   the file had been "done" for a day; the limit was unknown to me and is now
   in AGENTS.md.
7. **The full visual suite showed one load flake** on the dark index golden
   under load. Not a regression (4 of 4 isolated passes), but the suite's
   flake budget is real and unowned.
8. **Earlier in the session (pre-compaction, kept for the record):** a `});`
   left behind in the carousel script, the `<head>` collector that read
   `document.body`, three failed dot-assertion runs, the `rg -rn` trap a third
   time.

## e) What we should improve

1. **Move to an isolated worktree at the FIRST blocked commit**, not after a
   night. The recipe is in AGENTS.md now; make it reflex.
2. **Check the counterparty bundle before theorising about a runtime.** One
   `grep -c model datastar.js` would have saved four browser runs.
3. **Recompile the demo stylesheet in the same change as any template or Go
   class edit**, and run `scripts/ci-repro.sh --css` before calling anything
   done.
4. **Keep new Go files under 350 lines from the start** (harness and tests in
   separate files).
5. **The e2e typing idiom for Datastar is "set the value, dispatch `input`"**
   (`data-bind`); `chromedp.SendKeys` types at the cursor. One line in the
   visualtest doc comment would stop the rediscovery.
6. **Site-route goldens need an automatic isolated retry** in the harness (one
   rerun before failing), or the flake budget stays a human cost on every full
   run.
7. **The foreign residue needs an owner decision** (below); two more sessions
   will trip on it the same way.

## f) Next, in order

1. Push `feat/behaviour-ladder-arrival`, open the PR, read all checks green **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   (`gh pr checks --watch`).
2. Merge with `gh pr merge <n> --rebase --delete-branch` once green (owner or **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   delegated).
3. Resolve the release state (next section), then cut v1.30.0 from the pushed **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   master tip.
4. Migrate `tableRowHref` (`display/shared.go`) onto the writer; shrink the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   htmx-subscription baseline to one file.
5. Migrate the kanban arrival hook; baseline empty. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
6. Migrate the forms and navigation singleton scripts (combobox, tags input, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   mobile menu, …), each with an arrival assertion where arrival matters.
7. Run M16 (30-minute box) or write the Chromium-only waiver into the facts **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   sheet; close TODO 534 either way.
8. Decide the `tc:<component>:<verb>` convention (TODO 525) with a consumer **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   use case in hand, or close it as "no demand".
9. Add the isolated retry to the site-route golden harness. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
10. Document the Datastar e2e typing idiom in the visualtest doc comment. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
11. Decide ADR-0037 (ratify as fallback or drop) together with the pilots. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
12. Pilot the dismiss behaviour behind opt-in `AttrDismiss` (M23) once the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
    owner opens the gate.
13. Remove the css-companion WIP from the main checkout into its own worktree **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
    (PR #112's branch already exists).
14. Reconcile local `master` with `origin/master` so no session re-derives the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
    v1.30.0 confusion.
15. After the release: bump the sibling pins in the consumer repos **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
    (go-ecosystem-upgrade), the owner's standing post-release step.

## g) Questions I cannot answer myself

1. **Merge authority:** may this branch be merged into master by the agent **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   once the PR checks are green (the documented flow), or do you want to merge
   it yourself?
2. **The local release state:** local `master` (`c6d5ca68`) carries the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   v1.30.0 release commit and seven LOCAL, unpushed tags, while
   `origin/master` has moved seven commits past that cut without it. By the
   repo's own rule the tag must sit on the pushed tip, so the cut has to be
   redone. Do you want the agent to prepare that (reset local master to
   `origin/master`, delete the seven unpushed local tags, re-run
   `release.sh`), or will you?
3. **The foreign `go.mod`/`flake.lock` sync of 2026-12-16 23:44 in the main **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 16-40 Behaviour-Ladder Landed, Release Readiness (2026-12-17 16:40)" row**
   checkout:** was that yours (a session syncing to the local release master)?
   If it is debris, the main checkout can be reset to `origin/master` once the
   branch is merged; if it was intentional, it needs its own commit.

---

## Release readiness (the honest picture)

**The branch is ready:** CI reproduction passes with every lane at `c6053c69`,
the browser suites pass, the changelog is warm, the version triple is
consistent (`utils.Version` 1.29.0, sibling pins v1.29.0, `[Unreleased]`
heading), and the release notes draft carries this branch's items.

**Master is not yet in a releasable state, and that predates this work:**

| Fact                                                                                                                            | State                                                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~Local `master` (worktree `tc-signal-chip-repair`)~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~`c6d5ca68` = `2d150cfc` + release commit `ec396d47` ("release: 1.30.0") + `c6d5ca68` (re-add replace directives)~~                               |
| ~~`origin/master`~~ done — context row of this report (not re-verified at archive 2026-12-21)                                   | ~~`9871c2ab` = `2d150cfc` + 7 later commits, WITHOUT the release commit; `utils.Version` 1.29.0~~                                                  |
| ~~Tags `v1.30.0` + 6 sub-modules~~ done — context row of this report (not re-verified at archive 2026-12-21)                    | ~~exist locally only (`git ls-remote --tags` shows none), all pointing at `ec396d47`~~                                                             |
| ~~The 2026-12-16 14:33 status report on master~~ done — context row of this report (not re-verified at archive 2026-12-21)      | ~~"v1.30.0 cut locally … push pending owner decision" and "If more PRs land before the push, re-cut or rebase so the tag sits on the pushed tip"~~ |

Seven commits landed after that cut, so by the repository's own rule the cut is
void and must be redone from the final tip (after this PR merges):

```bash
# in the worktree that holds master, after fetching:
git fetch origin
git switch master            # the tc-signal-chip-repair worktree
git reset --keep origin/master          # drop the stale local release commits (they are re-created by the script)
git tag -d v1.30.0 utils/v1.30.0 icons/v1.30.0 errorpage/v1.30.0 \
  charts/echarts/v1.30.0 datastar/v1.30.0 htmx/v1.30.0   # unpushed, so no proxy impact
nix shell nixpkgs#govulncheck -c nix develop -c scripts/release.sh 1.30.0 "<summary>"
git show v1.30.0 --stat       # review, then push master and the 7 tags by hand
```

`git reset --keep` refuses when the worktree has local changes in files the
reset touches; nothing is lost that the script does not regenerate (the release
commit is mechanical: version triple, changelog heading, replace-strip, pins).
Nothing of this was executed: the local master branch and its tags belong to
the owner's release session.
