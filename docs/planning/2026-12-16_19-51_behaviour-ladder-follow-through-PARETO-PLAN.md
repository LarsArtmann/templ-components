# Pareto Plan: behaviour-ladder follow-through (2026-12-16 19:51)

**Scope.** This plan ranks the 44 next tasks of
`docs/status/2026-12-16_19-38_componentjs-review-proven-nothing-committed-tree-mixed.md`
(section f). They are the open work of the ComponentJS review, the owner's
behaviour ladder and the htmx/Datastar browser probe. The rest of
`TODO_LIST.md` is out of scope. Tree at `5abb88ae`, branch
`fix/todo-521-lint-followup`.

**Verified at plan time:** `git status` (eight modified files of mine, two
untracked, three foreign files: `cmd/tc/css.go`, `cmd/tc/css_test.go`,
`docs/cli.md`). **Not verified:** that each task is still open was checked
against the status report written 13 minutes earlier, not against the code.

## Errata to the task list

- Task 1 (commit) is now instructed by the owner and splits into four commits,
  one per bucket; the three foreign files stay unstaged.
- Task 4 (branch plan), 26 (pilot decision), 33 (`data-tc-component` stamp)
  and 39 (ADR-0037) are owner decisions. They collapse into one decision memo
  (M19); nothing downstream of them starts before the answer.
- Task 18 (drop "machine-local" from the note) is folded into M4, because it
  can only land together with the evidence.

## Pareto breakdown

| Tier                                              | Share of tasks | Result | Tasks                                                                                                                                                                          |
| ------------------------------------------------- | -------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1%: lands what exists                             | 3 of 27        | 51%    | M1 commit and push; M2 stance sweep; M3 harvest                                                                                                                                |
| 4%: makes the "proven" labels reproducible        | 6 of 27        | 64%    | M4 evidence in repo; M5 `inlineScriptNonce` warning; M7 Datastar browser test; M10 Alpine fix; M17 doc housekeeping; M19 decision memo                                         |
| 20%: closes every evidence and documentation gap  | 13 of 27       | 80%    | M6 ci-repro; M8 CSP-mode test; M9 htmx test; M11 arrival facts; M12 real helpers; M13 real scroll; M14 probe pack A; M15 probe pack B; M16 cross-engine; M18 runner and daemon |
| Other 80%: behaviour changes behind the decisions | 14 of 27       | 100%   | M20 to M27 (arrival hooks, writer, events, sleep guard, five pilots, visual rerun)                                                                                             |

The 1% tier is small because the work is written; it is worth half the result
because until it is committed none of it exists for anyone else.

## Execution graph

```mermaid
flowchart LR
  subgraph T1[1%: 51%]
    M1[M1 commit and push]
    M2[M2 stance sweep]
    M3[M3 harvest]
  end
  subgraph T4[4%: 64%]
    M4[M4 evidence in repo]
    M5[M5 inlineScriptNonce warning]
    M7[M7 Datastar browser test]
    M10[M10 Alpine fix]
    M17[M17 doc housekeeping]
    M19[M19 decision memo]
  end
  subgraph T20[20%: 80%]
    M6[M6 ci-repro]
    M8[M8 CSP-mode test]
    M9[M9 htmx test]
    M11[M11 arrival facts]
    M12[M12 real helpers]
    M13[M13 real scroll]
    M14[M14 probe pack A]
    M15[M15 probe pack B]
    M16[M16 cross-engine]
    M18[M18 runner and daemon]
  end
  subgraph T80[other 80%]
    D{Owner decisions}
    M20[M20 arrival hooks]
    M21[M21 script writer]
    M22[M22 events and sleep guard]
    M23[M23 dismiss pilot]
    M24[M24 image fallback pilot]
    M25[M25 tabs and slider]
    M26[M26 filter and relative time]
    M27[M27 theme and visual rerun]
  end
  M1 --> M4 --> M7 --> M8
  M1 --> M6
  M4 --> M14 --> M15 --> M13
  M4 --> M12
  M7 --> M9 --> M16
  M1 --> M19 --> D
  D --> M23 --> M25 --> M26 --> M27
  D --> M24 --> M27
  D --> M20 --> M21 --> M22
  M22 --> M6
```

## Comprehensive plan (30 to 100 minutes per task)

## Execution status (2026-12-17)

Branch `feat/behaviour-ladder-arrival` (rebuilt from `origin/master` in an isolated worktree;
the old branch `fix/todo-521-lint-followup` stays where it was).

| State                    | Milestones                                                                                                                                              |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| DONE                     | M1, M2, M3, M4, M5, M7, M8, M9, M10, M11, M13, M14, M15, M19, M20, M21, M12                                                                             |
| DONE in part             | M17 (research index dated, status README stamped; the duplicate `### Fixed` heading was fixed on master before this plan ran)                           |
| DONE                     | M18 (`scripts/runtime-probe.sh`, the sixth plan-authoring checklist item, the daemon data point recorded in the status reports)                         |
| NOT RUN                  | M16 (Chromium-only proof; time-box it or record the waiver)                                                                                             |
| PARTIAL                  | M22 (`open-restore` listener deleted, the §7.6 sleep ratchet shipped as `TestLiteralSleepRatchet`; only the `tc:<component>:<verb>` convention is open) |
| OWNER-GATED, not started | M23 to M27 (`docs/research/behaviour-ladder-decisions.md` D1/D2)                                                                                        |

M20 and M21 landed as one mechanism: `utils.SingletonScriptComponent` (page guard, nonce rules,
one shared MutationObserver replaying registered rebinders), with Carousel, RelativeTime and
Tooltip migrated and all three browser-proven on Datastar arrival (`visualtest/arrival_e2e_test.go`,
`arrival_more_e2e_test.go`). M6 (`scripts/ci-repro.sh --lint --css --website` at the pushed tip)
runs last.

Sorted by importance, impact, effort, customer value. Effort S under 1 h, M 1 to 2 h.
Value: C consumer sees it, K keeps the repo honest, I internal.

| #   | Task                                                                                                       | Min | Impact   | Effort | Value | Tier  |
| --- | ---------------------------------------------------------------------------------------------------------- | --- | -------- | ------ | ----- | ----- |
| M1  | Commit and push four buckets: review docs, proven facts and CSP fix, status report, this plan              | 40  | Critical | S      | K     | 1%    |
| M2  | Replace the six stale "permanently rejected" sentences with the ranking; grep guard shows zero left        | 45  | High     | S      | K     | 1%    |
| M3  | Harvest note §7 and the open M-tasks into `TODO_LIST.md` with provenance                                   | 40  | High     | S      | I     | 1%    |
| M4  | Commit probe evidence under `docs/research/evidence/`; update the note's Method line                       | 35  | High     | S      | K     | 4%    |
| M19 | Decision memo: §7.2 pilot, branch plan, ADR-0037, `data-tc-component` stamp                                | 40  | High     | S      | I     | 4%    |
| M5  | `docs/javascript-guide.md`: fragment scripts need no `htmx.config.inlineScriptNonce`; why it must stay off | 30  | High     | S      | C     | 4%    |
| M7  | Datastar browser test, default mode: `el` not `$el`, arrival, fail-stop, early `error` race, `__once`      | 90  | High     | M      | K     | 4%    |
| M17 | Doc housekeeping: duplicate `### Fixed` heading, `docs/status/README.md`, research index date              | 30  | Low      | S      | K     | 4%    |
| M10 | Verify Alpine.js CSP requirement at its source; fix the checklist line; changelog line                     | 30  | Medium   | S      | C     | 4%    |
| M8  | The M7 test in CSP mode beside `visualtest/csp_mode_e2e_test.go`                                           | 60  | High     | M      | K     | 20%   |
| M6  | `scripts/ci-repro.sh --lint --css --website` at the pushed commit                                          | 60  | High     | M      | K     | 20%   |
| M12 | Real `tcSearch` and relative-time helper inside expressions; teardown spy proof                            | 100 | High     | M      | K     | 20%   |
| M11 | htmx arrival facts and Datastar fail-stop in the recipes and `docs/transport-wiring.md`                    | 45  | Medium   | S      | C     | 20%   |
| M13 | Carousel dot sync with a real scroll in the visualtest harness                                             | 60  | Medium   | M      | K     | 20%   |
| M14 | Probe pack A: `Intl`, clipboard call, `showModal()`; one scenario per page                                 | 45  | Medium   | S      | K     | 20%   |
| M15 | Probe pack B: validity bridge, debounce modifier, menu and row shapes                                      | 45  | Medium   | S      | K     | 20%   |
| M9  | htmx browser test: stamped nonce survives, unstamped blocked, config nonce hazard                          | 70  | Medium   | M      | K     | 20%   |
| M18 | Probe runner under `scripts/`, checklist line, daemon investigation                                        | 70  | Medium   | M      | I     | 20%   |
| M16 | Cross-engine check of the five Datastar facts on Firefox and WebKit                                        | 60  | Medium   | M      | K     | 20%   |
| M20 | §7.1 transport-agnostic arrival hooks plus guard test and goldens (after M19)                              | 100 | High     | M      | C     | other |
| M21 | §7.4 one singleton-script writer plus guard test (after M19)                                               | 100 | High     | M      | C     | other |
| M22 | §7.3 `tc:<component>:<verb>` convention, `open-restore`; §7.6 sleep guard (after M19)                      | 100 | Medium   | M      | C     | other |
| M23 | Dismiss pilot with pinned-bundle guard (after M19)                                                         | 60  | High     | M      | C     | other |
| M24 | Image fallback pilot: `__once` plus `data-init` rescue (after M19)                                         | 80  | High     | M      | C     | other |
| M25 | Tabs pilot, then slider sync (after M23)                                                                   | 100 | Medium   | M      | C     | other |
| M26 | Filter lists, then relative time (after M23)                                                               | 100 | Medium   | M      | C     | other |
| M27 | Theme toggle pilot, then `nix run .#visual` over everything (after M24 to M26)                             | 100 | Low      | M      | C     | other |

Total: about 33 hours.

## Detailed breakdown (at most 12 minutes per task)

Sorted the same way. `min` is the estimate.

| ID    | Task                                                                               | min | Impact   | Effort | Value |
| ----- | ---------------------------------------------------------------------------------- | --- | -------- | ------ | ----- |
| M1.1  | `git status`; confirm the three foreign files are unstaged                         | 3   | Critical | S      | K     |
| M1.2  | Commit bucket 1: review note, research index, ADR notes, `AGENTS.md`, `SKILL.md`   | 10  | Critical | S      | K     |
| M1.3  | Commit bucket 2: facts doc, CSP checklist, changelog entry                         | 8   | Critical | S      | C     |
| M1.4  | Commit bucket 3: status report                                                     | 6   | Critical | S      | K     |
| M1.5  | Commit bucket 4: this plan; `git push`; read `git status -sb`                      | 10  | Critical | S      | K     |
| M2.1  | Read the six lines listed in the status report                                     | 6   | High     | S      | K     |
| M2.2  | `docs/DOMAIN_LANGUAGE.md` Web Components row: state the ranking                    | 8   | High     | S      | K     |
| M2.3  | `docs/research/what-we-are-missing.md`: three mentions                             | 10  | High     | S      | K     |
| M2.4  | ADR-0037 `:25` and ADR-0036 `:28`: keep history, add the ranking                   | 10  | High     | S      | K     |
| M2.5  | `rg -i "permanently rejected"` shows only the history file; dprint check           | 5   | High     | S      | K     |
| M2.6  | Commit with a detailed message                                                     | 6   | High     | S      | K     |
| M3.1  | Re-read `TODO_LIST.md` head and table format                                       | 5   | High     | S      | I     |
| M3.2  | Six rows for note §7.1 to §7.6 with provenance                                     | 12  | High     | S      | I     |
| M3.3  | Rows for evidence, browser tests and doc tasks not covered by §7                   | 12  | High     | S      | I     |
| M3.4  | Mark the four owner decisions in one row                                           | 6   | High     | S      | I     |
| M3.5  | Run the docs count guard; commit                                                   | 5   | High     | S      | I     |
| M4.1  | Create `docs/research/evidence/datastar-behaviour-probe/`                          | 3   | High     | S      | K     |
| M4.2  | Copy nine pages and `run.sh`; fix the paths inside `run.sh` to the repo location   | 8   | High     | S      | K     |
| M4.3  | Copy `RESULTS.txt`; add a README with both sha256 lines and the Chromium version   | 8   | High     | S      | K     |
| M4.4  | Note Method line and scope paragraph: point at the repo path, drop "machine-local" | 6   | High     | S      | K     |
| M4.5  | Facts doc: same pointer; dprint check; commit                                      | 10  | High     | S      | K     |
| M19.1 | List the four decisions with the evidence each rests on                            | 10  | High     | S      | I     |
| M19.2 | Write the memo with one recommended option per decision                            | 12  | High     | S      | I     |
| M19.3 | Add the memo to `docs/research/README.md`; commit                                  | 8   | High     | S      | I     |
| M19.4 | Ask the owner the three questions                                                  | 5   | High     | S      | I     |
| M5.1  | Read the htmx section of `docs/javascript-guide.md`                                | 6   | High     | S      | C     |
| M5.2  | Write the paragraph: stamped nonce survives, never set the config                  | 10  | High     | S      | C     |
| M5.3  | Changelog line; dprint; commit                                                     | 8   | High     | S      | C     |
| M7.1  | Read `visualtest/csp_mode_e2e_test.go` setup and helpers                           | 12  | High     | M      | K     |
| M7.2  | Test: `$el.closest` throws, `el.closest` works                                     | 10  | High     | M      | K     |
| M7.3  | Test: `innerHTML` arrival activates `data-init`, `data-on:click`, `data-text`      | 12  | High     | M      | K     |
| M7.4  | Test: throwing init at load stops later elements and patches                       | 12  | High     | M      | K     |
| M7.5  | Test: throwing expression inside a patch is contained                              | 10  | High     | M      | K     |
| M7.6  | Test: early `error` missed, `data-init` rescue works, valid image untouched        | 12  | High     | M      | K     |
| M7.7  | Test: `__once` bounds repeat errors                                                | 8   | High     | M      | K     |
| M7.8  | Run in the visual env; commit                                                      | 12  | High     | M      | K     |
| M17.1 | Merge the two `### Fixed` headings in `CHANGELOG.md`                               | 6   | Low      | S      | K     |
| M17.2 | `docs/status/README.md`: stamp and a row for December reports                      | 8   | Low      | S      | K     |
| M17.3 | Research index: date the entry, point at the legend                                | 6   | Low      | S      | K     |
| M17.4 | dprint check; commit                                                               | 5   | Low      | S      | K     |
| M10.1 | Fetch Alpine's CSP documentation page                                              | 6   | Medium   | S      | C     |
| M10.2 | Correct the checklist line and the gotcha paragraph                                | 8   | Medium   | S      | C     |
| M10.3 | Changelog line; commit                                                             | 8   | Medium   | S      | C     |
| M8.1  | Read the CSP fixture setup in the existing CSP test                                | 10  | High     | M      | K     |
| M8.2  | `data-nonce` page with the five scenarios                                          | 12  | High     | M      | K     |
| M8.3  | Assertions: results equal, no `script-src` violation                               | 12  | High     | M      | K     |
| M8.4  | Run; commit                                                                        | 10  | High     | M      | K     |
| M6.1  | Confirm clean tree at the pushed tip, no `result*` link                            | 4   | High     | M      | K     |
| M6.2  | `scripts/ci-repro.sh --lint --css --website` (waits on the hook-free window)       | 40  | High     | M      | K     |
| M6.3  | Read `VERDICT`; fix or record any red lane                                         | 12  | High     | M      | K     |
| M12.1 | Load the real matcher script into a page; `data-show="__tcSearch(...)"`-shape call | 12  | High     | M      | K     |
| M12.2 | Assert the filter result against the Go scorer on the conformance corpus           | 12  | High     | M      | K     |
| M12.3 | Relative-time: `data-init` and interval calling the library formatter              | 12  | High     | M      | K     |
| M12.4 | Teardown spy: listener removed after element removal                               | 12  | High     | M      | K     |
| M12.5 | Record results in the facts doc; downgrade what failed; commit                     | 12  | High     | M      | K     |
| M11.1 | htmx arrival facts into the htmx recipe or `docs/transport-wiring.md`              | 12  | Medium   | S      | C     |
| M11.2 | Datastar fail-stop note into the Datastar integration recipe                       | 12  | Medium   | S      | C     |
| M11.3 | dprint; commit                                                                     | 6   | Medium   | S      | C     |
| M13.1 | Carousel fixture in the visual harness                                             | 12  | Medium   | M      | K     |
| M13.2 | Real `scrollLeft` change through chromedp; await the debounced update              | 12  | Medium   | M      | K     |
| M13.3 | Assert dot index and class; try `scrollend`; record; commit                        | 12  | Medium   | M      | K     |
| M14.1 | Page: `Intl.RelativeTimeFormat` in an expression                                   | 8   | Medium   | S      | K     |
| M14.2 | Page: `navigator.clipboard.writeText` from an expression                           | 8   | Medium   | S      | K     |
| M14.3 | Page: `el.showModal()` from `data-on:click`                                        | 8   | Medium   | S      | K     |
| M14.4 | Update note §6.2 rows; commit                                                      | 10  | Medium   | S      | K     |
| M15.1 | Page: `data-on:blur__capture` reading `el.validity`                                | 10  | Medium   | S      | K     |
| M15.2 | Page: `data-on:input__debounce.150ms`                                              | 8   | Medium   | S      | K     |
| M15.3 | Pages: mobile menu and clickable row shapes                                        | 12  | Medium   | S      | K     |
| M15.4 | Update note §6.2 rows; commit                                                      | 10  | Medium   | S      | K     |
| M9.1  | htmx fixture with the embedded bundle and a nonce CSP                              | 12  | Medium   | M      | K     |
| M9.2  | Assert stamped nonce script runs; unstamped is blocked                             | 12  | Medium   | M      | K     |
| M9.3  | Assert `htmx:load` targets (`BODY`, inserted node)                                 | 8   | Medium   | M      | K     |
| M9.4  | Assert the config nonce hazard; commit                                             | 10  | Medium   | M      | K     |
| M18.1 | `scripts/runtime-probe.sh`: headless `--dump-dom`, decoded and deduped output      | 12  | Medium   | M      | I     |
| M18.2 | One line in `docs/plan-authoring-checklist.md`                                     | 6   | Medium   | M      | I     |
| M18.3 | Daemon: check whether it runs, and what it logs                                    | 12  | Medium   | M      | I     |
| M18.4 | Record the finding in `AGENTS.md` history doc if new; commit                       | 10  | Medium   | M      | I     |
| M16.1 | Playwright run of the Datastar pages on Firefox                                    | 12  | Medium   | M      | K     |
| M16.2 | Same on WebKit; record differences in the facts doc; commit                        | 12  | Medium   | M      | K     |
| M20.1 | Carousel: capture-phase `scroll` delegation; drop the `htmx:` subscription         | 12  | High     | M      | C     |
| M20.2 | Relative time and tooltip aria: shared observer or `data-init` hooks               | 12  | High     | M      | C     |
| M20.3 | Guard test: no `htmx:` subscription under `display/`, `forms/`, `navigation/`      | 12  | High     | M      | C     |
| M20.4 | Goldens and e2e; changelog; commit                                                 | 12  | High     | M      | C     |
| M21.1 | Design the writer signature on `utils.ScriptComponent`                             | 12  | High     | M      | C     |
| M21.2 | Migrate the 29 flags, three spellings, package by package                          | 12  | High     | M      | C     |
| M21.3 | Guard test: every script is guarded                                                | 12  | High     | M      | C     |
| M21.4 | Goldens; changelog; commit                                                         | 12  | High     | M      | C     |
| M22.1 | Event convention doc and one dispatched event                                      | 12  | Medium   | M      | C     |
| M22.2 | `open-restore`: delete or document                                                 | 6   | Medium   | M      | C     |
| M22.3 | Sleep guard: literal durations outside the named constants                         | 12  | Medium   | M      | C     |
| M22.4 | Commit                                                                             | 6   | Medium   | M      | C     |
| M23.1 | Dismiss attribute rendering behind the existing props shape                        | 12  | High     | M      | C     |
| M23.2 | Guard test for the attribute spelling against the pinned bundle                    | 12  | High     | M      | C     |
| M23.3 | e2e on both transports; changelog; commit                                          | 12  | High     | M      | C     |
| M24.1 | Image fallback: `data-on:error__once` plus the `data-init` rescue                  | 12  | High     | M      | C     |
| M24.2 | e2e: early error, late error, valid image                                          | 12  | High     | M      | C     |
| M24.3 | Keep the script path; changelog; commit                                            | 10  | High     | M      | C     |
| M25.1 | Tabs attributes and e2e                                                            | 12  | Medium   | M      | C     |
| M25.2 | Slider sync, signal form                                                           | 10  | Medium   | M      | C     |
| M25.3 | Goldens; changelog; commit                                                         | 12  | Medium   | M      | C     |
| M26.1 | Filter lists: debounced input and `data-show`                                      | 12  | Medium   | M      | C     |
| M26.2 | Relative time attributes                                                           | 10  | Medium   | M      | C     |
| M26.3 | e2e; changelog; commit                                                             | 12  | Medium   | M      | C     |
| M27.1 | Theme class toggle attributes                                                      | 12  | Low      | M      | C     |
| M27.2 | `nix run .#visual` over the whole tree                                             | 12  | Low      | M      | C     |
| M27.3 | Triage goldens; commit                                                             | 12  | Low      | M      | C     |

The rows show the first slice of each task; each task repeats its last rows
(`run`, `record`, `commit`) until its minute budget is spent.

## What not to do

- No pilot starts before M19 is answered.
- No edit to the three foreign files; no `git add -A`.
- No new attribute rendering without a pinned-bundle guard test.
- No widening into the rest of `TODO_LIST.md`.
