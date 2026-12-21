# Status Report — merge-and-release prep: master green again, branch audited, `datastar.SelfHost` in flight

**Written:** 2026-12-11 07:41 CET (`date`) · **Session start:** 2026-12-10 ~23:10 CET ·
**Branch:** `integrate/open-work` · **HEAD at report time:** `a154425f` (quoted from `git rev-parse --short HEAD` at 07:41 CET, before the SelfHost slice was committed).

## Scope line

**Goal of the session:** the owner asked to "get ready to merge it all and create a new
release" over 7 open issues and 1 open PR, then asked for this report and a stop.

**Verified in this session (command → result):**

- `gh pr view 111` → `MERGED`, `mergedAt=2026-12-11T02:57:14Z`, `mergeCommit=36f10b30`.
- `gh pr checks 111` (before the merge) → every check `pass`: Build & Test, Lint, Visual
  Regression, HTML validation, CSS Freshness, Clone gate, CHANGELOG warmth, CodeRabbit,
  GitGuardian, DontMergeMeYet.
- `gh run list --branch master` at 07:41 CET → on `36f10b30`: `CI` success, `Tidy Probe`
  success, `Master Red Alert` success.
- `GOTOOLCHAIN=go1.27.5 govulncheck ./...` (root, then `GOWORK=off` per module, plus
  visualtest and website) → "No vulnerabilities found." in all nine modules.
- The same command family on the default toolchain (go1.27.4) → 4 reachable stdlib CVEs
  (GO-2026-7037, -7038, -7039, -7052), read from the CI log of run 48680530561.
- `nix eval --inputs-from . nixpkgs#go_1_27.version` → `"1.27.4"`;
  `…#playwright-driver.version` → `"1.64.1"`;
  `nix eval github:NixOS/nixpkgs/nixos-unstable#go_1_27.version` → `"1.27.4"`.
- `GOTOOLCHAIN=go1.27.5 go version` → `go1.27.5` (the module proxy serves it).
- Local complete loop on the Grid change before commit `0c94b31e` (root `go test ./...`,
  the per-module `GOWORK=off` loop for utils, icons, errorpage, charts/echarts, datastar,
  htmx, `go vet` in visualtest) → no failures.
- `cd icons && GOWORK=off go test ./...` → `ok`; `golangci-lint run ./...` → `0 issues.`
  (after one `gocognit` refactor).
- On the uncommitted SelfHost slice: `cd datastar && GOWORK=off go test ./...` → `ok`;
  `go test ./integration/... -run 'TestNoEmptyNonceAttribute|TestAllInlineScriptsHaveNonce'`
  → `ok`.
- `git diff --cached --stat origin/master` after staging the revert → empty (tree
  byte-identical to the old master tip `ff4581a7`).

**NOT verified in this session:**

- Visual regression on this branch's own changes. The Visual Regression job ran green
  three times on PR #111, which does **not** contain the Grid change. No `nix run .#visual`
  was run on `integrate/open-work` at any point.
- The website module after the Grid and icons changes
  (`cd website && GOWORK=off GOEXPERIMENT=jsonv2 go test ./...`) — not run.
- `scripts/ci-repro.sh` in any form — not run on the branch.
- Lint of the `integration` package edits for SelfHost — not run.
- Why `TestRouteCaptureIsDeterministic` failed on PR #109 (run 48386566063) — not
  investigated; flake versus a real chromedp 0.24.6 behaviour change is unknown.
- Issue #106 (errorpage CSS) — design reading only, nothing built or tested.
- The Website workflow on the new master tip — path filters did not trigger it for the
  hotfix push; it last ran green on `ff4581a7`.

---

## Self-review (what did I forget, what could be better)

**Forgot / did wrong, all caught in-session:**

1. Pushed the first hotfix after running only the root module's tests. The class-inventory
   guard lives in the `utils` submodule and failed CI (`TestClassInventoryFreshness`). I
   knew the per-module loop was the only complete local form and skipped it for a
   "display-only" change. Cost: one CI cycle.
2. Let a hook flake produce a mislabeled commit. The pre-commit hook failed on machine
   load, the staged files stayed in the index, and my next commit swept the icons fix into
   a `docs(drafts)` commit (`d8d355db`). Caught by reading `git show --stat`, undone with
   `git reset --soft` before any push, recommitted as `1eb16d3c` and `a154425f`.
3. Wrote a test with a placeholder body (`utils/script_module_test.go`) and replaced it
   with the real one one edit later. Never committed.
4. Wrote two assertions that compared a 33 KB string with `AssertEqual`, so two failing
   runs dumped the whole Datastar bundle into the logs before I switched to
   length-and-head messages.
5. Expected `utils.Render` to keep the trailing newline; it trims. Two more failing runs.
6. Checked the result of the pre-commit hook through an output filter that hid the actual
   failing step, then had to re-run the hook unfiltered to learn it was load starvation.

**Could have done better:**

- Audit an unreviewed branch before building on it. I found the two broken commits only
  because I read the diff; had I opened the PR first, CI would not have caught the Slider
  regression either, because the commit rewrote the tests to match it.
- Open a PR at branch creation. Nothing ever ran in CI on `integrate/open-work`.
- Fix lint findings before switching tasks. The SelfHost slice was left with four
  mechanical lint findings when the report was requested.

**Can still improve:** the items in section (e).

---

## a) FULLY DONE

| #                                                                                              | What                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Evidence                                                                                   |
| ---------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| ~~1~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**Master is green again.** PR #111 merged with rebase: `display.SearchResults` got `role="region"` (its `aria-label` on a roleless `div` is invalid HTML and failed the HTML validation gate), the class inventory carries the new line, and the Build & Test job's `setup-go` step runs with `check-latest: true`.~~                                                                                                                                                                                   | ~~`8c2acebe`, `3417760c`, `36f10b30` on master; CI success on `36f10b30`~~                 |
| ~~2~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**Go patch releases now reach the vuln gate.** The bare `go 1.27` directive plus setup-go's default kept the runner's cached go1.27.4, under which four stdlib CVEs were reachable.~~                                                                                                                                                                                                                                                                                                                   | ~~`govulncheck` clean on go1.27.5 for nine modules; Build & Test `pass` 4m15s on PR #111~~ |
| ~~3~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**Issue #102 closed** ("master CI is red") with a closing comment naming both causes.~~                                                                                                                                                                                                                                                                                                                                                                                                                 | ~~`gh issue close 102` → `✓ Closed`~~                                                      |
| ~~4~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**Issues #93, #100, #105 closed** — all three shipped in v1.29.0 (`b43dbbb3`): per-part muted-text classes and exported `display.MutedTextClass`; htmx 2.0.11 embedded and pinned by `layout/htmx_bundle_test.go`; templ pinned at v0.3.1118 in all 9 `go.mod` files and the flake generator.~~                                                                                                                                                                                                         | ~~Comments posted; `utils.TestTemplVersionPin` + `TestDocsCountDrift` → `ok`~~             |
| ~~5~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**The two unverified branch commits were reverted.** `32d06317` hand-composed Grid's auto-fit class (invisible to Tailwind's scanner, and `minmax(,1fr)` for the default width), replaced Slider's nonce'd track-fill script with a component that renders nothing in either branch, and rewrote the tests to assert the script's absence. `dbd4fcb5` bumped playwright-core to 1.65.2 while nixpkgs `playwright-driver` is 1.64.1, and `32d06317` raised the lockstep constant to silence the guard.~~ | ~~`10d72730`; staged tree equal to `origin/master`~~                                       |
| ~~6~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**Grid auto-fit: the default no longer needs an inline style.** The one literal class carries `var(--tc-grid-min,240px)`; a default auto-fit grid emits no `style=`; a consumer-set `MinColWidth` keeps the documented exemption and falls back to 240px instead of collapsing when a policy drops it. Goldens, class corpus, demo CSS and the starter stylesheet recompiled.~~                                                                                                                         | ~~`0c94b31e`; complete local loop green~~                                                  |
| ~~7~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**`icons.NameIsValid` accepts the alias names** (`HandThumbUp`, `ArrowPath`, `Bars3`). A test now parses `icon_names.go` and walks every exported `Name` constant. `AllIconNames` deliberately unchanged (one canonical name per icon; it is where the "102 icons" count comes from) and documented.~~                                                                                                                                                                                                  | ~~`1eb16d3c`; icons tests `ok`, lint `0 issues`~~                                          |
| ~~8~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**CHANGELOG `[Unreleased]` is warm on the branch** (Changed + Fixed entries for items 6 and 7).~~                                                                                                                                                                                                                                                                                                                                                                                                       | ~~`0c94b31e`, `1eb16d3c`~~                                                                 |
| ~~9~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21)  | ~~**GitHub texts kept in the repo:** closing comments for #93, #100, #105, #102 and the body of PR #111, each passing the voice checker.~~                                                                                                                                                                                                                                                                                                                                                                | ~~`a154425f`~~                                                                             |
| ~~10~~ done — recorded under FULLY DONE in this report (not re-verified at archive 2026-12-21) | ~~**Branch pushed.**~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | ~~`origin/integrate/open-work` = `a154425f` at 07:41 CET~~                                 |

## b) PARTIALLY DONE

### b1. Issue #108 — `datastar.SelfHost` (pinned runtime, inline)

**Works now (uncommitted in the working tree at report time):**

- `datastar.SelfHost` sentinel for `SDKScriptProps.Src`; `SDKScript` renders the bytes of
  `go-datastar/static` as `<script type="module">` through the new
  `utils.ModuleScriptComponent`; no preconnect; nonce omitted when empty; nonce taken from
  the request context (ADR-0047); `Version` other than the pinned one is a render error
  wrapping the new `ErrSelfHostVersionMismatch`.
- `utils.ScriptComponent` now refuses a `</script` close tag in any letter case (it
  matched lowercase only before, the tokenizer is case-insensitive).
- Tests: datastar module `ok`; the two integration nonce guards `ok` with a SelfHost entry
  each; a test names the bundle property the inline path relies on (no `</script`, no
  `<!--`).
- CHANGELOG entries written (Added).

**Open:**

- Four lint findings when the report was requested (`err113` in `datastar/sdk_script.go`,
  two `gci` import orders, two `golines` long lines). A sentinel error and
  `golangci-lint fmt` were applied; the re-lint and the commit were **still running** when
  this report was written.
- `templates/templ-components-classes.txt` regenerated by the freshness test but not
  re-verified; the `cmd/tc/_sources/datastar/sdk_script.*` mirror not synced.
- Docs: `datastar/doc.go` self-hosting section, `docs/datastar-runtime-facts.md`,
  `FEATURES.md` SDKScript row, `skill/references/component-catalogue.md`,
  `skill/SKILL.md`, `docs/DOMAIN_LANGUAGE.md`.
- No browser proof that Datastar runs from the inline module under the demo's nonce CSP.

**Blocker:** none. **Effort to finish:** S–M.

### b2. PR #109 (dependabot: chromedp v0.24.0 → v0.24.6, cdproto v0.160.11 → v0.161.2 in visualtest)

- `@dependabot rebase` was posted at 02:59 CET. At 07:41 CET the head was still
  `25d254f6` from 2026-12-09 and no new CI run existed, so its checks are stale against
  the old red base (`mergeStateStatus=UNSTABLE`).
- Its Visual Regression job failed once on `TestRouteCaptureIsDeterminism`
  (`route capture is NOT deterministic: sha256 first=e555fe3d… second=a5ac3527…`). Not
  investigated.

**Blocker:** a fresh `pull_request` event. **Effort:** S, plus one visual run.

### b3. Release v1.30.0

- Prerequisite reached: master is green.
- Not cut. The release script's vuln gate cannot pass in the dev shell (nixpkgs
  `go_1_27` = 1.27.4 there); the planned invocation is
  `GOTOOLCHAIN=go1.27.5 nix develop -c scripts/release.sh 1.30.0 "<summary>"`.

**Blocker:** b1, b2, the branch's own CI. **Effort:** M.

### b4. Go 1.27.5 toolchain floor

- CI side done (`check-latest: true` on Build & Test). Not done: the other `setup-go`
  steps (Lint, tidy-probe, release-smoke, website), a TODO row for the nixpkgs bump once
  `nixos-unstable` carries 1.27.5, and a release-checklist note about `GOTOOLCHAIN`.

## c) NOT STARTED

| Item                                                                                                                                                                                                                                                                                             | Why not                                                                                                                                                                                                                                                                            | Still wanted?                |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------- |
| Issue #106 — standalone error documents ship no CSS (embed a compiled `errorpage.css`) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**                                                 | Two design questions first (see g2). Reading done: ADR-0045 rejects compiled whole-library CSS for consumer pages; the library-owned document shell is a different surface, but a precompiled stylesheet fixes the default palette and needs `prefers-color-scheme` for dark mode. | Owner call                   |
| Merge master into `integrate/open-work` and resolve the `[Unreleased]` CHANGELOG conflict (hotfix `### Fixed` entry vs branch entries) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Waits for b1                                                                                                                                                                                                                                                                       | Yes                          |
| `scripts/ci-repro.sh --lint --css --website --html` and `nix run .#visual` on the branch **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**                                               | Not reached                                                                                                                                                                                                                                                                        | Yes — required before any PR |
| PR for `integrate/open-work`, green checks, merge **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**                                                                                      | Not reached                                                                                                                                                                                                                                                                        | Yes                          |
| Closing #107 and #108 after the merge **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**                                                                                                  | They are fixed on an unmerged branch                                                                                                                                                                                                                                               | Yes                          |
| Release v1.30.0: `scripts/release.sh`, `git show v1.30.0`, `scripts/check-release-tags.sh`, the four fast guards, CSS byte-stability **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**   | Not reached                                                                                                                                                                                                                                                                        | Yes                          |
| Post-release 24-hour watch (tidy sweep after proxy propagation, GitHub Release page, dependabot alerts) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**                                | Not reached                                                                                                                                                                                                                                                                        | Yes                          |
| Branch and worktree cleanup (`search-pair`, `signal-chip-repair`, remote `search-stale-guard`, `ci/setup-node-v7.2.0`) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**                 | Not touched; not asked                                                                                                                                                                                                                                                             | Optional                     |
| Review of PR #112 (css companion commands), opened during the session by another session in the `tc-css-companion` worktree **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**            | Not mine; single-writer protocol                                                                                                                                                                                                                                                   | Owner's queue                |

## d) TOTALLY FUCKED UP

| #                                                                               | What                                                                                                                                                                                                                                                                                                           | Severity                                                        | Root cause                                                                                                                 | State                                                                                     |
| ------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| ~~1~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**The branch shipped with two commits that had never run in CI, and one of them was a regression dressed as a feature.** `32d06317` re-introduced the exact bug class of issue #61 (runtime-composed arbitrary class) and deleted a working script.~~                                                        | ~~High for anyone who had merged the branch~~                   | ~~An unreviewed session commit with no PR, so no CI; the tests were rewritten to match the regression~~                    | ~~**Fixed** by `10d72730`~~                                                               |
| ~~2~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**The cross-browser lockstep guard does not check what its name says.** `TestCrossbrowserLockstep` compares two npm files with a Go constant and never the nixpkgs driver, so a session "repaired" a red test by raising the constant. `nix run .#crossbrowser` would fail on a browser revision mismatch.~~ | ~~Medium (diagnostic tool only, never a gate)~~                 | ~~Guard design~~                                                                                                           | ~~**Fixed for now** by the revert; the guard itself is still weak~~                       |
| ~~3~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**Every CI run was red on a toolchain CVE that had nothing to do with the code.** go1.27.5 was published 2026-12-10; setup-go kept the cached 1.27.4.~~                                                                                                                                                      | ~~Blocked all PRs and the release gate~~                        | ~~`go-version-file: go.mod` with a bare directive plus setup-go's `check-latest` default~~                                 | ~~**Fixed** for Build & Test (`36f10b30`); other jobs still float with the runner image~~ |
| ~~4~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**The dev shell cannot pass the release vuln gate.** `nixos-unstable` still ships `go_1_27` 1.27.4.~~                                                                                                                                                                                                        | ~~Blocks `scripts/release.sh` as written~~                      | ~~Channel lag after the nixpkgs merge of 2026-12-08~~                                                                      | ~~Open; workaround is `GOTOOLCHAIN=go1.27.5`~~                                            |
| ~~5~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**Pre-commit hook is unreliable under load.** BuildFlow failed twice on "starvation" and "gomod-freshness: context deadline exceeded" with a load average of 107–202 on 32 cores; an unfiltered run of the same hook returned 0. It also caused the mislabeled commit in the self-review.~~                  | ~~Medium: wastes 2–5 minutes per commit and mislabels history~~ | ~~60-second hook budget versus machine load (one `llama-server`, several concurrent Crush sessions, `clickhouse-server`)~~ | ~~Open~~                                                                                  |
| ~~6~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**`AllIconNames` lists `map-pin` and `location` as two icons of the same glyph.** `MapPin` has its own path entry that is dead because the alias resolves first. The sold "102 icons" count includes one duplicate.~~                                                                                        | ~~Low~~                                                         | ~~Historical alias plus a redundant path entry~~                                                                           | ~~Open; changing it moves a machine-guarded count~~                                       |
| ~~7~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**`.github/workflows/tidy-probe.yml:62` writes git objects with no committer identity.** BuildFlow warns on every commit: on a fresh runner this fails and silently drops the job's output.~~                                                                                                                | ~~Low–Medium~~                                                  | ~~Workflow never sets `git config user.name/email`~~                                                                       | ~~Open, pre-existing~~                                                                    |
| ~~8~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~**dependabot did not act on a rebase request for over four hours**, leaving PR #109 with stale checks.~~                                                                                                                                                                                                     | ~~Low~~                                                         | ~~Unknown~~                                                                                                                | ~~Open~~                                                                                  |

## e) WHAT WE SHOULD IMPROVE

| #                                                                                | Pattern                                                          | Impact                                                                        | Suggested fix                                                                                                                                                                                                                       |
| -------------------------------------------------------------------------------- | ---------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~1~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~Root-only `go test ./...` before a push~~                      | ~~One red CI cycle per slip~~                                                 | ~~Always run the per-module loop; for a one-line fix `scripts/ci-repro.sh` without flags is ~5 minutes~~                                                                                                                            |
| ~~2~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~A branch without a PR gets no CI~~                             | ~~Regressions can sit on a branch for days~~                                  | ~~Open a draft PR when the branch is created~~                                                                                                                                                                                      |
| ~~3~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~`TestCrossbrowserLockstep` never looks at nixpkgs~~            | ~~The guard can be silenced by editing a constant~~                           | ~~When `nix` is on PATH, compare against `nix eval --inputs-from . nixpkgs#playwright-driver.version`; skip otherwise. Or move the check into the Tidy Probe workflow~~                                                             |
| ~~4~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~setup-go patch level floats with the runner image~~            | ~~Every stdlib CVE release turns CI red until the image updates~~             | ~~`check-latest: true` on every `setup-go` step, one patch level across jobs~~                                                                                                                                                      |
| ~~5~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~Dev-shell Go lags `nixos-unstable`~~                           | ~~`release.sh` aborts on its vuln gate~~                                      | ~~Print a hint in `release.sh` when govulncheck reports stdlib findings; add the checklist line~~                                                                                                                                   |
| ~~6~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~Comparing multi-kilobyte strings in tests~~                    | ~~Failure logs become unreadable~~                                            | ~~Assert on length and a head slice, or on a sha256~~                                                                                                                                                                               |
| ~~7~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~Hand-rolled `<script>` writers~~                               | ~~The refusal and nonce rules drift~~                                         | ~~`layout/embed.go` (`htmxSelfHostComponent`) still hand-rolls; moving it to `utils.ScriptComponent` would give the default htmx path the ADR-0047 nonce precedence too. That is a behaviour change and deserves its own decision~~ |
| ~~8~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~Removing a component from a guard list can hide a regression~~ | ~~The Slider script vanished while the integration list was edited to match~~ | ~~Nothing to automate; worth a review rule: a diff that deletes an entry from `TestNoEmptyNonceAttribute` needs a one-line reason in the commit body~~                                                                              |
| ~~9~~ done — context row of this report (not re-verified at archive 2026-12-21)  | ~~Hook budget under load~~                                       | ~~Blocks good commits and mislabels history~~                                 | ~~Retry the pre-commit lane once on starvation, or raise its budget (BuildFlow repo)~~                                                                                                                                              |
| ~~10~~ done — context row of this report (not re-verified at archive 2026-12-21) | ~~Tracked GitHub drafts (`docs/drafts/`)~~                       | ~~Worked well this session~~                                                  | ~~Keep doing it~~                                                                                                                                                                                                                   |

## f) Next tasks (ranked by impact)

| #                                                                                                                                                            | Task                                                                                                                                                                                                    | Impact   | Effort | Category      |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| 1 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | Confirm the SelfHost re-lint is clean, regenerate and verify the class inventory, sync the `cmd/tc/_sources` datastar mirror, commit the slice                                                          | Critical | S      | Feature       |
| 2 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | Docs for #108: `datastar/doc.go`, `docs/datastar-runtime-facts.md`, `FEATURES.md` SDKScript row, skill catalogue and `SKILL.md`, `DOMAIN_LANGUAGE.md`                                                   | High     | S      | Documentation |
| 3 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | Merge master `36f10b30` into `integrate/open-work`; resolve the `[Unreleased]` conflict into Added / Changed / Fixed                                                                                    | Critical | S      | Cleanup       |
| 4 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | `scripts/ci-repro.sh --lint --css --website --html` on the branch                                                                                                                                       | Critical | M      | Quality       |
| 5 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | `nix run .#visual` on the branch (first visual run on the Grid change)                                                                                                                                  | Critical | M      | Quality       |
| 6 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | `cd website && GOWORK=off GOEXPERIMENT=jsonv2 go test ./...` on the branch                                                                                                                              | High     | S      | Quality       |
| 7 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | Open the PR for `integrate/open-work`, get all checks green, `gh pr merge --rebase --delete-branch`                                                                                                     | Critical | M      | Release       |
| 8 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | Close #107 and #108 with evidence comments after the merge                                                                                                                                              | High     | S      | Housekeeping  |
| 9 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**  | Cut v1.30.0 with `GOTOOLCHAIN=go1.27.5 nix develop -c scripts/release.sh 1.30.0 "<summary>"`; then `git show v1.30.0`, `scripts/check-release-tags.sh 1.30.0`, the four fast guards, CSS byte-stability | Critical | M      | Release       |
| 10 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Decide and execute the release push (house rule: the human pushes)                                                                                                                                      | Critical | S      | Release       |
| 11 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | 24-hour watch: tidy sweep once the proxy serves v1.30.0, GitHub Release page, dependabot alerts                                                                                                         | High     | M      | Release       |
| 12 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | PR #109: force a fresh CI run, diagnose `TestRouteCaptureIsDeterministic` in the nix visual env on the PR head versus master, merge or close                                                            | High     | S–M    | Dependency    |
| 13 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Issue #106 once g2 is answered                                                                                                                                                                          | High     | L      | Feature       |
| 14 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | TODO row + release-checklist note: dev shell on go1.27.4 until `nixos-unstable` carries 1.27.5; bump the nixpkgs input then                                                                             | High     | S      | Documentation |
| 15 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Browser proof for `datastar.SelfHost` (runtime executes from the inline module under the demo nonce CSP)                                                                                                | Medium   | M      | Quality       |
| 16 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | `check-latest: true` on the remaining `setup-go` steps (Lint, tidy-probe, release-smoke, website)                                                                                                       | Medium   | S      | CI            |
| 17 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Strengthen `TestCrossbrowserLockstep` against the nixpkgs driver                                                                                                                                        | Medium   | S      | Quality       |
| 18 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Set a committer identity in `tidy-probe.yml`                                                                                                                                                            | Medium   | S      | CI            |
| 19 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Record the setup-go lesson in `docs/agent-context-history.md` (AGENTS.md is at its line budget)                                                                                                         | Medium   | S      | Documentation |
| 20 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | HARVEST this table into `TODO_LIST.md` / `ROADMAP.md`                                                                                                                                                   | Medium   | M      | Documentation |
| 21 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Decide the MapPin / Location duplicate (drop the dead path entry and accept the count change, or document it)                                                                                           | Low      | M      | Cleanup       |
| 22 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Move `htmxSelfHostComponent` onto `utils.ScriptComponent` (deliberate behaviour change)                                                                                                                 | Medium   | M      | Refactor      |
| 23 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | `release.sh`: hint `GOTOOLCHAIN=go1.27.x` when govulncheck reports stdlib findings                                                                                                                      | Medium   | S      | Tooling       |
| 24 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | BuildFlow pre-commit: retry once on starvation (BuildFlow repo)                                                                                                                                         | Medium   | S      | Tooling       |
| 25 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Delete merged branches: local `search-pair`, `signal-chip-repair`, remote `search-stale-guard`, `ci/setup-node-v7.2.0`                                                                                  | Low      | S      | Cleanup       |
| 26 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Demo toggle showing `datastar.SelfHost` next to the CDN loader                                                                                                                                          | Low      | M      | Demo          |
| 27 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Check `docs/comparison.md` and the website matrix for a "Datastar self-hosting" row                                                                                                                     | Low      | S      | Documentation |
| 28 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Consumer smoke that `go mod vendor` ships the pinned bundle for `datastar.SelfHost`                                                                                                                     | Medium   | S      | Quality       |
| 29 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row** | Review PR #112 (another session's css companion commands)                                                                                                                                               | High     | M      | Owner queue   |

Section (f) is HARVEST input for `TODO_LIST.md`; it was not harvested because the session
was told to stop after this report.

## g) Questions I cannot answer myself

1. **Release push.** The checklist says "never push without the human". Should I stop **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**
   after creating the release commit and the tags locally, or am I allowed to run
   `git push origin master --follow-tags` once everything is verified? My plan was to stop
   before the push.
2. **Scope of this release.** #106 and #108 were AI-drafted proposals you had not **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**
   reviewed. Should #106 (errorpage CSS) ship in v1.30.0, or wait for the next release?
   For #106 the real trade-off is: a precompiled stylesheet means every standalone error
   page uses the library's default palette and follows `prefers-color-scheme`, and it adds
   a fourth tracked compiled artifact with its own freshness lane.
3. **The daemon during the release cut.** It pushes master and tags unasked. Once the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-11 07-41 Status Report — merge-and-release prep: master green again, branch aud" row**
   release commit and tags exist locally, it can publish them before you have looked at
   `git show v1.30.0`. Do you want it paused for the cut, or is an automatic push of a
   verified release acceptable?

---

_Written by Crush (glm-5.4) at the owner's request, mid-task. The session stopped here and
waits for instructions._
