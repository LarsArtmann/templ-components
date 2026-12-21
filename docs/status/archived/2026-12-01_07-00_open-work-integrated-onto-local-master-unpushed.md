> **Live remainder:** archived 2026-12-21 by the cadence ritual (routing pass, nothing re-verified).
> Every unstruck table row and numbered item of this report carries a routed arrow to TODO_LIST.md
> row 656 ("Harvested 2026-12-21", the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row); items the report struck itself keep their
> verdict, and nothing else was re-verified. Triage that row once, then strike it.

# Status 2026-12-01 07:00 — open work integrated onto local master (17 commits, unpushed); every lane green except two pre-existing environmental caveats

**Scope line.** This report covers one session: "merge all open work into master and finish it". Pinned
HEAD at report time (`git rev-parse --short HEAD`, main checkout, branch `integrate/open-work`, which is
the same commit as local `master`): `9d6854a8`. Local `master` is 17 commits ahead of `origin/master`
(`d20c9aab`) and **nothing was pushed**. Verified with: `scripts/ci-repro.sh --lint --css --website
--html --tidy` run inside `nix develop` (three runs; every lane through the erraudit gate passed, the
HTML lane is the caveat below), `nix run .#visual -- -count=1 -parallel 4` (full suite, exit 0, 337 s),
`/tmp/art-dupl-fork check -c .art-dupl.json -t 1 --type-aware` (built at the pinned rev via
`scripts/pinned-art-dupl.sh`'s recipe: `Found total 0`, baseline 143), `nix eval --inputs-from .
nixpkgs#playwright-driver.version` (`"1.64.1"`), `git log`, `git diff master...<branch>` per branch,
`gh pr list`, `gh run view 46570006723`. NOT verified: the HTML-validation lane with CI's actual
`vnu.jar` (CI downloads it at runtime; locally only the two nix checkers ran, and they disagree — see
d); CI itself on the new tip (unpushed, so no run exists); the visual suite at default parallelism
inside `ci-repro` (failed twice on this loaded machine, passed in isolation and at `-parallel 4`); the
`--vuln` and `--flake` lanes (not requested, not run); the website deploy; a release cut (none made);
anything under `skill/` beyond the one table row and the count cells `countgen` wrote. The main
checkout still holds five untracked `docs/status/*.md` files from sibling sessions; this report makes
six.

## Headline

Everything open is either on local `master` or deliberately not merged. The two red master CI lanes
(clone gate, site-index goldens) are fixed. The legal-page branch was a trap (release-reverting
residue under a feature message) and was un-mixed before landing. Three defects only a real browser
run could find were fixed. One push is all that remains for the merge itself.

## a) FULLY DONE

| Item                                                                                                                                                                                                                                                                                                                                                                                                                                              | How it was proven                                                                                                                                                                                                             |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~Inventory of open work: 4 local branches, 3 worktrees, 2 open PRs, 1 remote-only branch, red master CI~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                                                | ~~`git branch -vv`, `git worktree list`, `gh pr list`, `gh run view`~~                                                                                                                                                        |
| ~~Legal pages (`recipes.Imprint`, `recipes.PrivacyPolicy`) landed WITHOUT the release residue: 1 commit `60d064bb` (rewritten to a new sha by the author repair, see below)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                             | ~~Commit applied with `cherry-pick -n`, every residue path restored to `master`, docs re-edited by hand, artifacts regenerated from master's toolchain; root + module tests green; hook passed (findings gate green)~~        |
| ~~Oversized files split instead of baselined: `recipes/legal_pages_test.go` 682 → three files (247/241/207 lines); `examples/demo/recipes_demo.go` 370 → 248 + `legal_demo.go` 130~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                      | ~~`buildflow -s file-size-check` no longer names them; hook green without bypass~~                                                                                                                                            |
| ~~Search pair landed: 6 commits cherry-picked (`4cca47f7`..`8be4db5d` on the branch) + the untracked `visualtest/search_e2e_test.go` from the `tc-search` worktree~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                      | ~~`git diff HEAD search-pair -- forms utils display website docs/adr` shows only intended differences (master's newer `utils/golden`, version constant, lockstep constant)~~                                                  |
| ~~Stray junk in the search branch (`notes.txt` = "not go", `sample.go`) excluded~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                                                                        | ~~`git show --stat HEAD~N` has no such files~~                                                                                                                                                                                |
| ~~Dependabot PR #103 (chromedp v0.23.0 → v0.24.0, cdproto v0.160.0 → v0.160.11) cherry-picked as `9e92d885`~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                                             | ~~visualtest builds, vets, lints, `go mod tidy -diff` empty; full visual suite green against the bump~~                                                                                                                       |
| ~~PR #104 (playwright pin 1.64.1) superseded: pin landed with the search pair; lockstep guard constant set to the version the locked nixpkgs driver provides~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                            | ~~`TestCrossbrowserLockstep` green; `nix eval` → `"1.64.1"`; both PRs closed with a comment (`gh pr list` open count = 0)~~                                                                                                   |
| ~~Master clone gate fixed: 3 real duplications removed (shared results tail in `display/search_results.templ`; one `compactLabel` sub-template replacing four inline label blocks in `forms`; single nil guard in `forms.searchInputAttributes`), chip-row label fallbacks shrunk to `utils.Coalesce`, 8 one-line groups accepted with a written triage~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21) | ~~art-dupl `check`: `Found total 0`, baseline re-recorded 137 → 143 with the pinned binary; ADR-0009 pass entry + AGENTS.md count updated; `TestDocsCountDrift` green~~                                                       |
| ~~Site-index goldens refreshed (stale derived counts), route goldens refreshed for forms/wire/recipes/index, 4 new pixel goldens for `/recipes/imprint` and `/recipes/privacy`, website goldens refreshed (140 → 143)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                   | ~~Diff images inspected for recipes (two new cards + reflowed error playground), echarts (mid-animation capture), dashboard (avatars not yet loaded); pure-noise rewrites of auth/datastar/htmx/site-sales restored to HEAD~~ |
| ~~Browser-audit defects fixed: legal pages' related links 20 px → hit-box padding (touch-target audit); search demo `<li>` without a list (axe `listitem`); command-palette e2e premise (hint "wire flow" matched the query "e")~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                        | ~~`TestTouchTargetAudit`, `TestAxeSweepDemoRoutes`, `TestCommandPalette*` green; palette test now dumps option state on failure~~                                                                                             |
| ~~Lint findings in new code fixed (golines, wsl, staticcheck, exhaustruct/nolint placement, errchkjson, prealloc, modernize)~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                            | ~~`golangci-lint run` 0 issues on root and all six sub-modules; visualtest 0 issues~~                                                                                                                                         |
| ~~Count-bearing docs reconciled: 143 components, 6 recipe screens, 144 generated files, 369 HTML goldens, 210 pixel goldens, ~1,950 subtests, 143 clone groups~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                          | ~~`TestDocsCountDrift`, `TestClassInventoryFreshness`, `TestStarterFilesMatchTemplates` green~~                                                                                                                               |
| ~~CHANGELOG `[Unreleased]` warm: legal pages, search pair, wire fixes, lockstep, clone baseline, touch-target fix~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                                       | ~~`ci-repro` changelog warmth guard passed~~                                                                                                                                                                                  |
| ~~Single-writer protocol rule (6) "never pause on a mixed tree" + incident narrative `#mixed-tree-sweep`~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                                                | ~~`docs/agent-context-history.md` appended; AGENTS.md within its size gate (hook green)~~                                                                                                                                     |
| ~~Six cherry-picked commits carried the broken identity `test <test@example.com>`; repaired to the repo identity before anything left the machine~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                       | ~~`git log --format='%an %ae' d20c9aab..master` → 16× Lars Artmann + 1× dependabot[bot]; tree byte-identical before/after (`git diff --stat` empty)~~                                                                         |
| ~~Local `master` fast-forwarded to the integrated tip; master worktree clean~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)                                                                                                                                                                                                                                                                            | ~~`git -C ~/.cache/worktrees/tc-signal-chip-repair status -sb` → `master...origin/master [ahead 17]`~~                                                                                                                        |

## b) PARTIALLY DONE

1. **"Merge into master" is local only.** 17 commits sit on local `master`; `origin/master` is **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   unchanged at `d20c9aab`. The push was not made because it was not requested. Until it lands,
   `origin/wip/legal-pages` is still the trap branch and GitHub still shows master red.
2. **Visual verification is green under a condition.** The full suite passes at `-parallel 4` and in **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   isolation; twice inside the default-parallelism `ci-repro` run it hit capture timeouts (axe sweep
   150 s deadlines) and two animation/load-timing routes (echarts light 4.07 % mid-animation bars,
   dashboard dark 0.2 % avatars). Machine load from other sessions (load average 20–29 on 32 cores
   during the runs) is the likely cause; not proven beyond the isolation re-runs.
3. **The HTML-validation lane.** `scripts/ci-repro.sh --html` fails locally with 5 errors **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   (`toggle_*` "missing aria-checked", `input_stacked_full`/`form_validation_errors` "autocorrect not
   allowed"). Reproduced byte-for-byte on **untouched master** with the same unpinned checker
   (`nix shell nixpkgs#html5validator`); with the dev-shell's pinned checker BOTH master and the new
   tip pass 4/4. So: not caused by this session, not fixed either. CI's `vnu.jar` accepted master, so
   the lane should be green on CI, but that is a prediction, not a result.
4. **Branch hygiene.** Nothing deleted. `wip/legal-pages` (local + origin), `search-pair` (local + **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   `tc-search` worktree), `signal-chip-repair` (local + `tc-signal-chip-repair` worktree, which
   holds the `master` checkout), `feat/layout-seo-meta` (origin), and the new `integrate/open-work`
   (main checkout) all still exist.
5. **`ci-repro` VERDICT line never reached.** The script exits at the HTML lane before printing **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   `VERDICT: PASS (exit 0)`; the verdict for this tree is assembled lane-by-lane from three runs plus
   the standalone visual run, not from one clean script exit.

## c) NOT STARTED

- Push of `master`; CI observation on the new tip. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
- Release cut (1.29.0). `[Unreleased]` is warm; `scripts/release.sh` not run. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
- Deleting the superseded/stale branches and worktrees. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
- Resolving the five foreign untracked status reports in the main checkout. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
- The 25 items the 05:13 sibling report listed for the skills.sh review pipeline (out of scope). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
- `--vuln` and `--flake` lanes of `ci-repro`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
- TODO_LIST/ROADMAP harvest of this report's section f. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**

## d) TOTALLY FUCKED UP!

1. **`ce967782` on `origin/wip/legal-pages` is still live.** A commit whose message names one feature
   and whose content would revert the published v1.28.0 release, hook bypassed, author process still
   unknown. Un-mixed locally; the remote branch itself is untouched and still a trap for anyone who
   opens a PR from it.
2. **The identity bug that produced `test <test@example.com>` is not root-caused.** The commits were
   repaired on this branch; whatever wrote that identity (the release self-test, per master commit
   `55b25f12`) can do it again.
3. **HTML checker skew is unresolved.** Three checkers (dev-shell pinned, `nixpkgs` channel, CI's
   runtime `vnu.jar`) disagree about the same corpus; `ci-repro --html` is therefore red on a clean
   master, which means the "run ci-repro before pushing" ritual cannot currently produce a PASS.
4. **The visual suite is timing-fragile under load.** Animation and image-load capture timing turns
   into 4 % mismatches and 150 s deadlines when the box is busy. This will bite CI too whenever a
   runner is slow.
5. **Master was red for five days before this session** (since `b6073c31`, 2026-11-26) with the
   clone gate and visual lane failing on every push; nobody treated it as blocking.

## e) WHAT WE SHOULD IMPROVE

- **What I forgot / could have done better (honest list):**
  1. I ran `templ generate` from the repo root with `go.work` active TWICE, corrupting every
     submodule's generated `FileName` paths both times — the exact class AGENTS.md warns about. I
     repaired it each time by regenerating from inside each module, but it cost two full test cycles.
     Rule for me: never run root `templ generate` here; run the per-module loop only.
  2. I resolved the first count-doc conflicts by keeping the WRONG side (ours) before redoing it; and
     I built the merged CHANGELOG with line-number `sed`/`awk` splices, which produced three
     intermediate broken states (double blank, missing bullet line, an empty-variable `sed r` command
     that appended a block after every line of a 4,889-line file). I caught all three by re-reading,
     but a templated or patch-based resolution would have been safer.
  3. I truncated `command_palette_e2e_test.go` by slicing at a comment marker instead of a function
     boundary, and used python heredocs on Go test files — which AGENTS.md forbids for exactly this
     reason. Recovered from `git show HEAD:`, verified by diff against HEAD.
  4. `nix run .#visual -- -update` rewrote every sub-threshold golden too; I restored the pure-noise
     ones by hand afterwards. Better: pass `-run` scoped to the known-changed routes, or have the
     test only rewrite goldens that actually mismatch.
  5. I trusted "the search pair was browser-proven" from its commit message. It was not: three
     browser-level defects existed. Lesson: a branch's own claims are not verification; the first
     integrated visual run is.
  6. I staged the legal commit's generated `app.css` only on the second attempt because a stale
     cherry-pick sequencer state was left behind by a failed `--continue`. I should have checked
     `git status` for "cherry-pick in progress" after every failed continue.
  7. I did not add the `recipes/imprint`/`privacy` routes to the OTHER five manual route lists
     (axe, smoke, js-syntax, csp-nonce, shots) — the trap commit did that and I kept it, but I never
     checked that a guard keeps those lists in sync with `route_golden_test.go`; the 05:13 report's
     "five manual enumerations" smell stands.
  8. I did not record a TODO row for the HTML-checker skew or the visual load-fragility; they live
     only in this report and the prior message.
  9. The dependabot cherry-pick kept dependabot as author with its generic title — fine, but the
     commit that carries it says nothing about why it was safe (the visual suite run).
  10. I reported "every ci-repro lane passes" in the chat summary while the script itself never
      printed its VERDICT line. The claim is true lane-by-lane but the phrasing overstated the
      ritual's completion.
- **Process improvements for the repo:**
  1. Make the HTML lane pin its checker (the flake's locked nixpkgs, or the same `vnu.jar` CI uses)
     so local and CI cannot disagree.
  2. Make the visual harness wait for chart animations and image loads before capture (the fonts CDN
     block already exists; extend it to `img` `decode()` and ECharts `finished`).
  3. Guard the five manual route lists against `demoPageMeta` so a new route cannot be in one list
     and not another.
  4. Root-cause the `test@example.com` identity writer (already item 11 in the sibling report).
  5. Close or rename `wip/legal-pages` on origin so the trap cannot be merged by accident.
  6. Consider making `tc-signal-chip-repair`'s worktree stop holding the `master` checkout, so a
     session can check out master in the main tree.

## f) Next tasks (ranked by impact; 30 items)

1. **Push `master`** (`git push origin master`) after your go-ahead, then watch CI on `9d6854a8`; if **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   the visual job flakes on animation timing, re-run the job before touching goldens.
2. **Delete `origin/wip/legal-pages`** (with `--force-with-lease` semantics it is just a branch **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   delete; the feature is on master) so the trap commit stops being reachable by PR.
3. **Cut 1.29.0** with `scripts/release.sh` (needs govulncheck on PATH): legal pages + search pair is **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   a feature release; `[Unreleased]` is warm.
4. **Pin the HTML checker** used by `scripts/ci-repro.sh --html` and `scripts/check-html-valid.sh` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   to one derivation; document the choice next to the ignore list.
5. Decide the two real HTML findings on their merits, independent of the checker skew: add **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   `aria-checked` to the Toggle input (cheap, correct for `role="switch"`), and either keep
   `autocorrect="off"` with a documented ignore or drop it.
6. **Make visual capture deterministic**: await image decode and chart animation completion in **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   `visualtest/harness.go`; then re-run the suite three times under load to prove it.
7. **TODO row + ROADMAP note** for: HTML checker skew, visual load-fragility, the five manual route **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   lists.
8. **Guard the route lists**: one test asserting axe/smoke/js-syntax/csp-nonce/shots lists equal the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   golden-route list derived from `demoPageMeta`.
9. Delete local `search-pair`, `signal-chip-repair`, `integrate/open-work`; remove the `tc-search` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   and `tc-signal-chip-repair` worktrees once nothing holds `master`.
10. Delete `origin/feat/layout-seo-meta` (superseded; 1,860 daemon auto-commits, 4 real commits all **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    landed by other paths).
11. **Root-cause the `test@example.com` writer** (sibling report item 11): audit **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    `scripts/release.sh` and `scripts/test-release-assertions.sh` for `git config`/`symbolic-ref`
    writes.
12. Resolve the five foreign untracked status reports in the main checkout (commit per owning **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    session or archive), so the daemon cannot sweep them into the next feature commit.
13. `buildflow baseline` ratchet: pay down the 54 baselined oversized Go files (sibling report items **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    7 and 19); the two legal-page files are already off that path.
14. Pay down the 5 red docs-gates muted by `rule_accepts` (sibling report item 8). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
15. Fix the dangling `docs/adr-001-tailwind-v4-standard.md` link in AGENTS.md (sibling item 13). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
16. Fix the `scripts/fleet-css-check.sh` rule citation (sibling item 14). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
17. actionlint warning `.github/workflows/tidy-probe.yml:62` (sibling item 21). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
18. Reconcile the docs' "Tailwind 4.3.3" claim with the pinned 4.3.5 binary (sibling item 30). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
19. `buildflow doctor` stale nix hash and golangci cache permission (sibling item 20). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
20. Remove the tracked 1 MB spike PNG or move it to LFS (sibling item 18). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
21. `TODO #443`: align the dev-shell golangci-lint pin with CI's `v2.14.0` (this session fixed two **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    findings that only the newer lint surfaced).
22. Adopt `recipes.Imprint`/`PrivacyPolicy` on the templ-based sites that owe an imprint (the legal
    report's "fleet adoption" item; 8 sites named there). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
23. Write a search recipe for the website (`docs/recipes/search.md` exists; confirm it is linked from **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    the site's docs index and from `skill/references/consumer-guide.md`).
24. Add `SearchInput`/`SearchBox`/`SearchResults` to the website component matrix if that table is **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    not fully generated by `countgen` (not checked this session).
25. Add a route golden for `/forms` at mobile width covering the search section (the existing **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    `forms_mobile` golden predates it; it passed under threshold but was not inspected).
26. Re-check the `htmx`/`datastar` route goldens' 0.02 % residual noise under the bumped chromedp **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    after CI runs (they passed; just confirm the noise does not grow).
27. Verify on CI that the `site-index-*` goldens match the runner's render (they were re-baselined on **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    this machine; CI's Chromium is the same pinned derivation, but unproven).
28. Fold the palette e2e "dump option state on failure" pattern into the other palette/combobox e2e **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    tests so their failures are diagnosable too.
29. Revisit `art-dupl` acceptance: 8 of the new groups are 1–2-line template fragments; if the fork **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    analyzer could ignore templ element lines under N tokens, the baseline would stop growing with
    every feature (BuildFlow/art-dupl repo work, not this repo).
30. Update `docs/visual-testing.md` with the two capture-timing flake classes seen today (bars **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
    mid-animation, avatars unloaded) so the next session recognizes them instantly.

## g) Questions I can not answer myself

1. **May I push local `master` (`9d6854a8`, 17 commits) to `origin/master` now?** You asked to merge **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   into master; I treated "push" as a separate, unrequested action per the harness rule. Everything
   is verified locally; the only thing a push changes is who runs CI first.
2. **May I delete `origin/wip/legal-pages` and `origin/feat/layout-seo-meta`?** Both are fully **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   superseded (the first is a trap, the second has no unique content), but deleting remote branches
   is irreversible from my side and the first still contains three status reports from other
   sessions that were never committed anywhere else.
3. **Is the search pair meant to ship in the same release as the legal pages (1.29.0), or do you **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 07-00 Status 2026-12-01 07:00 — open work integrated onto local master (17 c" row**
   want the legal pages cut first as a smaller release?** Both are on master now and the CHANGELOG
   is warm either way; this is a product decision, not a technical one.

_Written 2026-12-01 07:00 CET. This file is untracked in the main checkout and will be swept by the
next automatic commit unless you tell me to commit it on its own branch. WAITING FOR INSTRUCTIONS._
