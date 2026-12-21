> **Live remainder:** archived 2026-12-21 by the cadence ritual (routing pass, nothing re-verified).
> Every unstruck table row and numbered item of this report carries a routed arrow to TODO_LIST.md
> row 655 ("Harvested 2026-12-21", the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row); items the report struck itself keep their
> verdict, and nothing else was re-verified. Triage that row once, then strike it.

# Status 2026-12-01 05:13 — daemon commit `ce967782` bundled legal pages WITH pre-v1.28.0 residue onto `origin/wip/legal-pages`; skills.sh snapshots 392/417 valid; review not started

**Scope line.** This report covers this session's second half: the downloader's final report and the git state
after the 04:51 report. Verified with: `date`; in `~/.cache/skills-tw-review`: `ls snap | wc -l` (415),
`wc -l urls.tsv` (417), a loop running `jq -e '.files | type == "array" and length > 0'` over all 415 files
(23 invalid → 392 valid), `ls tree batches review` (0 / 1 / 0); in the repo: `git status -sb`,
`git rev-parse --short HEAD`, `git log d20c9aab..HEAD`, `git diff --stat d20c9aab HEAD` (102 files, +6367/−98),
`git show HEAD:<file>` for `utils/version.go`, `skill/SKILL.md`, `go.mod`, `git ls-remote --heads origin`.
NOT verified: who authored `ce967782` (auto-commit daemon vs. a sibling agent session; both write as
`Lars Artmann <git@lars.software>`); whether `ce967782` passed the hook or bypassed it; CI state of any branch;
the content of the 392 snapshots (nothing read); the 32 git-ignored entries in the main checkout.
HEAD at report time (`git rev-parse --short HEAD`, main checkout, branch `wip/legal-pages`, tracking
`origin/wip/legal-pages`, clean): `ce967782`. `origin/master` unchanged at `d20c9aab`.

## Headline: the risk named at 04:51 materialized at 05:03

The 04:51 report said "nobody should `git add -A` here". At 05:03 a single commit,
**`ce967782` "feat: add Imprint and PrivacyPolicy legal-page recipes"**, landed all 102 pending files in one
commit on `wip/legal-pages` and was **pushed to `origin/wip/legal-pages`**. It contains:

| Bucket                                                                                                        | Files (sampled, verified)                                                                                                                                                                                            | Consequence if this branch merges                                                                     |
| ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| ~~Legal-pages feature (intended)~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~`recipes/legal_pages*`, goldens, `docs/recipes/legal-pages.md`, demo recipe files, `skill/SKILL.md` catalogue row~~                                                                                                | ~~wanted~~                                                                                            |
| ~~**Pre-v1.28.0 release residue**~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~`utils/version.go` → `const Version = "1.27.2"`; `skill/SKILL.md` stamp `v1.27.2`; root `go.mod` with 7 replace directives re-added; CHANGELOG/FEATURES/README/ROADMAP/AGENTS.md at 1.27.2; all 7 `go.mod` files~~ | ~~**reverts the published v1.28.0 release** (its tags are live: root + 6 sub-modules at `d9fe2155`)~~ |
| ~~Script self-tests reverted~~ done — context row of this report (not re-verified at archive 2026-12-21)      | ~~`scripts/test-release-assertions.sh` (−5), `scripts/test-settle-staged-go-format.sh` (−5)~~                                                                                                                        | ~~undoes part of master commit `55b25f12`~~                                                           |
| ~~Regenerated artifacts~~ done — context row of this report (not re-verified at archive 2026-12-21)           | ~~~40 route goldens, `templates/styles.css`, `examples/demo/static/app.css`, two class lists (+745 each), 3 `_templ.go`~~                                                                                            | ~~unverified against master's toolchain~~                                                             |
| ~~Status reports~~ done — context row of this report (not re-verified at archive 2026-12-21)                  | ~~three files under `docs/status/` incl. both of today's~~                                                                                                                                                           | ~~committed by someone else than the author, as predicted~~                                           |

Nothing is lost and `master` is untouched, so **no release damage**. But the branch's commit message lies about
its content, and a PR from it as-is would revert v1.28.0. `.buildflow-baseline.json` and `.buildflow.yml` are
unchanged in `ce967782` (verified: empty diff), so the hook would have rejected the two new oversized files
(`recipes/legal_pages_test.go`, `examples/demo/recipes_demo.go`) unless bypassed — unknown.

## a) FULLY DONE

- Git plumbing repaired and proven (carried from the 04:51 report): `core.bare=false`, HEAD on a real branch,
  hook gate exit 69 → 0, commit `d20c9aab` through the full hook, pushed to `origin/master`.
- **Downloader finished**: all 417 URLs attempted in order; 415 files on disk; **392 valid** (verified by my own
  `jq` loop over every file, matching the subagent's count exactly).
- Snapshot workspace persisted outside `/tmp` (survived the earlier reboot).

## b) PARTIALLY DONE

- **Snapshot corpus: 392 / 417 (94%).** 25 gaps in two classes: **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
  - 2 never downloaded, DNS failure for `skills.sh` (`nextlevelbuilder/…/ckmui-styling`, `secondsky/claude-skills/tailwind-v4-shadcn`).
  - 23 downloaded but with an empty `files` array after three attempts: 11 from `smithery.ai`, 2 `skills.volces.com`, `modelscope.cn`, `craftwork.design`, `ui.nuxt.com`, `nordhealth.design`, `uinaf`, `sjunepark`, 3 `blockmatic-icebox`, plus the two I already planned to fetch via `gh api`: `evilmartians/agent-skills/tailwind-best-practices` and `makerjackie/tailwind-design-system`.
- **Main checkout is clean** (0 uncommitted entries) but only because everything was committed into one mixed commit. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**

## c) NOT STARTED

- Explode + dedupe (`extract.py`) → `tree/` has 0 entries; lane split (`batch.py`) → `batches/` holds only `BRIEF.md`; reviewer fan-out → `review/` has 0 files.
- Reading, verifying, adopting or writing anything into `skill/`. No repo file under `skill/` was edited by this session (the `skill/` diff in `ce967782` is the legal-pages session's catalogue row plus the stale stamp). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
- Backfill of the 25 missing snapshots. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
- Un-mixing `ce967782`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
- Baseline follow-ups from the 04:51 report (TODO row, CHANGELOG, AGENTS.md note, CI check of `d20c9aab`). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**

## d) TOTALLY FUCKED UP

1. **`origin/wip/legal-pages` = `ce967782` is a trap branch.** Legal pages + release-reverting residue + foreign status reports, under a message that describes only the first. Do not open a PR from it.
2. **The stale stamp inside it** (`Released API: **v1.27.2`) and the 7 replace directives will fail `TestVersionMatches*`/`check-replace-directives.sh` on any branch built from it — the branch is red by construction, on top of being wrong.
3. **`docs-gates` rule_accepts** mute five real red gates repo-wide (unchanged since 04:51).
4. **Unknown writer of `core.bare = true`** (unchanged).
5. **gopls broken in the main checkout** (114 diagnostics, go-mod cache permission) (unchanged).

## What I forgot / could have done better

1. **I named the risk and then did nothing to reduce it.** At 04:51 I knew the 95 entries mixed three buckets and that a daemon commits everything. I could have moved the residue out of harm's way without committing (e.g. `git stash push` of just the residue files, or copying them aside and restoring those tracked files to `master`), or at least asked you the question BEFORE the daemon acted. I asked at 04:51; the commit came at 05:03. Twelve minutes.
2. **I created the branch the daemon committed onto.** Before my fix, the checkout was unborn and the daemon could not commit there at all. `bare = false` + a real branch is what let `ce967782` happen. The fix was right; the sequencing (repair the tree first, then un-bare) would have been better.
3. **Branch name `wip/legal-pages`** signalled "one feature" to whatever automated process reads names; a neutral name or no upstream tracking might have changed nothing, but I chose a misleading one.
4. **I trusted my own "not committed; the daemon picks it up" line** for the status reports and did not consider that the daemon would sweep the 94 other entries with them.
5. **I did not verify the subagent's downloader result at 04:5x** when its report arrived; I relayed it. It turned out correct (392), but I only confirmed that now.
6. **Still no TODO row / CHANGELOG / AGENTS.md note** for the baseline I introduced.
7. **No CI check** of `d20c9aab` so far.

## e) WHAT WE SHOULD IMPROVE

- **Un-mix `ce967782` before anything else touches that branch**: split into (1) legal-pages feature, (2) discard residue, (3) goldens/artifacts only after re-verification on master's toolchain. Since it is already pushed, the clean route is a fresh branch off `master` with only bucket (1) cherry-picked/applied, then close `wip/legal-pages`.
- **Never leave a mixed working tree in a daemon-watched checkout.** Either commit per-bucket immediately (when authorized) or move foreign residue out of the tree. Add this to `AGENTS.md` "Agent single-writer protocol".
- **The daemon should not be able to commit onto a branch with a dirty, multi-owner tree.** If the 05:03 commit was the daemon, this is the incident class `docs/agent-context-history.md#agents-md-size` already describes; if it was a sibling agent, that session swept files outside its scope, which the single-writer protocol forbids.
- **Status reports should not be committed by someone else's sweep.** Put them on their own branch or commit them yourself right after writing.
- **Skills.sh pipeline**: 392 valid is enough to start; backfill the 25 in parallel rather than blocking. The 11 `smithery.ai` and other non-GitHub hosts may need a different download route (their skill pages) or be dropped as low-value.
- **Baseline follow-through**: TODO row with the 54 files; docs-health pass to retire the 5 rule_accepts.

## f) Next tasks (ranked by impact; 30 items)

1. Un-mix `ce967782`: new branch off `master` carrying ONLY the legal-pages files; verify it builds and its tests pass; close `origin/wip/legal-pages` with `--force-with-lease` + your approval or leave it as an archive branch and say so in its name. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
2. Confirm the residue is truly redundant: `git diff master ce967782 -- utils/version.go go.mod */go.mod CHANGELOG.md` must show ONLY reversions; nothing unique may be lost. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
3. Identify the author process of `ce967782` (daemon log vs. sibling session) and record it in `docs/agent-context-history.md`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
4. Add the "mixed tree in a daemon-watched checkout" rule to `AGENTS.md` single-writer protocol (≤ 220 lines). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
5. Split or baseline `recipes/legal_pages_test.go` and `examples/demo/recipes_demo.go` so the legal-pages branch passes the hook. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
6. CI check of `d20c9aab` (all lanes) and of the eventual legal-pages PR. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
7. TODO row: pay down `.buildflow-baseline.json` (54 oversized Go files), ratchet down only. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
8. `docs-health` pass over the 5 red docs-gates, then `buildflow baseline remove docs-gates:<rule>` per green gate. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
9. CHANGELOG `[Unreleased]`: baseline entry. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
10. `AGENTS.md` BuildFlow bullet: baseline + ratchet rule. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
11. Find the writer of `core.bare = true`; audit `scripts/release.sh` and the release self-tests for `git config`/`symbolic-ref` and the `test@example.com` identity. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
12. Fix `~/.cache/go-mod/cache` ownership; restart gopls in the main checkout. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
13. Fix dangling `docs/adr-001-tailwind-v4-standard.md` link in `AGENTS.md`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
14. Fix `scripts/fleet-css-check.sh` "SKILL.md rule 2" citation (the rule is #3). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
15. Resolve the `search-pair` worktree (`~/.cache/worktrees/tc-search`); note ADR 0051 (search-pair) is now ALSO inside `ce967782`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
16. Verify at BuildFlow source that docs-gates finding IDs embed the worktree path; file upstream if confirmed. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
17. Fleet sweep: other `~/projects/*` repos frozen by BuildFlow `a0d6341` exit 69. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
18. Remove the tracked 1 MB spike PNG or move to LFS; drop its baseline entry. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
19. Split the 5 largest baselined Go files (`wire_demo_test.go` 1156 lines, `csp_mode_e2e_test.go` 625, `display/shared.go` 521, `site_routes_test.go` 473, `conventions_test.go` 409). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
20. `buildflow doctor` stale nix hash (`nix-hash-fix`); golangci cache probe permission. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
21. actionlint warning `.github/workflows/tidy-probe.yml:62` (no committer identity): fix before it is promoted to error. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
22. Skills.sh: backfill `evilmartians/agent-skills` and `makerjackie` via `gh api`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
23. Skills.sh: retry the 2 DNS failures once; fetch the 23 non-GitHub hosts from their skill pages or drop them as low-value and record the decision. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
24. Skills.sh: run `extract.py` (explode + near-dedupe) and `batch.py` (lanes core/ui/framework); inspect batch count and sizes. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
25. Skills.sh: dispatch reviewers in waves of 6–8 (`zai/glm-5.3-flash`, write access only to `review/batch-NN.md`); after each wave verify no repo file changed. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
26. Skills.sh: re-read the shortlist first-hand (lombiq, Evil Martians, ofershap, sergiodxa, huxy2023, a-tokyo, josiahsiegel, bmcszk go-htmx, gopherguides, flpbalada, hebrew-rtl). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
27. Skills.sh: consolidate `review/*.md` into a candidate matrix; collect doubtful claims separately. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
28. Skills.sh: probe every adopted claim with `probe/probe.sh` (pinned `tailwindcss v4.3.5`); record outputs. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
29. Skills.sh: write `skill/references/tailwind-v4.md` + pointer lines in SKILL.md, consumer-guide, authoring-guide; then run `TestDocsCountDrift` and `TestVersionMatchesSkillStamp`. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
30. Reconcile the docs' "Tailwind 4.3.3" claim with the pinned `v4.3.5` binary. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**

## g) Questions I can not answer myself

1. **May I rewrite `origin/wip/legal-pages` (replace `ce967782` with a legal-pages-only commit on a fresh branch off `master`, then force-with-lease or delete the old branch)?** It is already on the remote, so this needs explicit approval. If not, should the branch stay as an archive? **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
2. **Was `ce967782` the auto-commit daemon or one of your other agent sessions?** I cannot tell from the commit (author is you in both cases; the message is specific, which argues against the daemon). The answer decides whether item 3 is a daemon incident or a single-writer breach. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**
3. **Skills.sh review: is a 392-skill corpus enough to start (backfilling the 25 in parallel), and may reviewer subagents use `curl` for the public skills.sh API, or must every fetch go through the `download` tool?** **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-01 05-13 Status 2026-12-01 05:13 — daemon commit ce967782 bundled legal pages W" row**

_Written 2026-12-01 05:13 CET. This file is untracked in the main checkout and will be swept by the next automatic commit unless you tell me to commit it on its own branch. WAITING FOR INSTRUCTIONS._
