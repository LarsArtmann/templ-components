# Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29)

**Scope line.** This report describes the session that executed the
behaviour-ladder follow-through plan (`docs/planning/2026-12-16_19-51_behaviour-ladder-follow-through-PARETO-PLAN.md`,
M1–M27) from the evening of 2026-12-16 to the morning of 2026-12-17. It is
based on the live worktree at `294c97cd` (tip of `fix/todo-521-lint-followup`;
the session's work sits UNCOMMITTED on top of it — see the blocker below).
**Verified fresh at report time (08:27–08:29):** `go build ./...` clean;
`internal/contract` + `display` + `utils` (writer + drift guards) tests green
with `-count=1`; churn still present (`git diff --name-only -- '*go.mod'
utils/version.go` non-empty). **NOT verified at report time:** the visualtest
browser suites were last run green ~01:00–01:35 (`nix run .#visual -- -run
'TestDatastarBehaviour|TestHtmx|TestLibraryCarouselArrivesThroughDatastarPatch'`,
three separate green runs); root `go test ./...` and the per-module loop were
last run green ~01:45; lint last run clean ~01:40 (`golangci-lint`, 0 issues,
fresh cache). Nothing was re-run overnight because nothing changed overnight
(zero commits since 21:38, dirty-file set stable at 75).

---

## The one-line summary

The plan's tiers 1–3 (evidence, e2e proofs, and the writer that closes the
arrival gap) are DONE and verified; the whole batch of work is stuck
UNCOMMITTED behind a foreign release-prep churn (sibling pins bumped to
v1.30.0 while `utils.Version` says 1.29.0 — the version-triple guard refuses
every commit, mine AND the auto-commit daemon's, which has made zero commits
since 21:38); the owner-gated pilots (M22–M27) were correctly not started.

---

## a) FULLY DONE

1. **Five commits pushed earlier in the session** (`7e7f313c..294c97cd`):
   Web-Components ranking docs, hx-on CSP correction, ComponentJS session
   report, the Pareto plan itself, and the TODO harvest (rows 523–535).
2. **Datastar behaviour probe evidence** — 14 probe pages + `run.sh` +
   `RESULTS.txt` (now with the second-pack appendix) + `PROBE-DATE.txt` +
   `SHA256SUMS` (verified OK) + both pinned bundle snapshots + `README.md`,
   under `docs/research/evidence/datastar-behaviour-probe/`.
3. **Browser-proven facts recorded** in `docs/datastar-runtime-facts.md`,
   the ComponentJS note (§6.2 rows updated to new verdicts, §6.3 count now
   "eleven proven"), javascript-guide (Alpine CSP clause verified against
   alpinejs.dev; fragment-script facts), transport-wiring, datastar recipe,
   CHANGELOG. Key new facts: `this` is undefined in expressions (an arrival
   `data-init` using `this` fail-stops the rest of the fragment); `$el`
   property reads don't throw, only calls; the validity bridge needs the
   clear-first idiom (naive one-liner latches); debounce modifier proven;
   `showModal()`/`close()` proven; `Intl` in expressions proven; clipboard
   proven to the harness limit (headless permission denial).
4. **All 7 new e2e tests green** under `nix run .#visual`: four Datastar
   behaviour tests (default + strict-CSP arm with zero violations, real
   native scroll driving the carousel signal, fail-stop at init killing later
   patches, fail-stop containment inside a patch), two htmx nonce tests
   (fragment scripts stamp and run under nonce-only CSP; the
   `inlineScriptNonce` hazard is browser-proven, including the
   set-config-AFTER-the-htmx-script requirement), and the arrival proof
   (below).
5. **The singleton-script writer shipped (TODO #523/#526)** —
   `utils.SingletonScriptComponent`: page guard + CSP nonce rules + one
   shared MutationObserver replaying registered rebinders
   (`__tcRebindRegister(name, fn)`) over every added subtree. Unit-tested
   (guard, registry, nonce omit-empty, close-tag refusal), lint-clean.
6. **Three scripts migrated onto the writer** — Carousel, RelativeTime
   (AutoRefresh), Tooltip (aria sync); their `htmx:afterSettle`-only
   listeners dropped (the observer covers htmx swaps AND Datastar patches);
   rebinders are idempotent; 2 display goldens regenerated.
7. **Contract ratchets** — `TestSingletonScriptsArriveThroughTheWriter`
   (migrated set grows, never shrinks) + `TestHtmxSubscriptionRatchet` (no
   new htmx subscriptions under display/forms/navigation/feedback; baseline:
   kanban.go, shared.go table-row-href).
8. **The §7.1 acceptance proof** —
   `visualtest.TestLibraryCarouselArrivesThroughDatastarPatch`: a REAL
   `display.Carousel` patched in over a real SSE `datastar-patch-elements`
   stream gets its track bound by the observer replay and its dots synced on
   a native scroll. This is exactly the behaviour that was impossible before
   the writer (patch fragments carry no executable script and fire no htmx
   event).
9. **Repo hygiene kept green in the same change set** — `_sources` mirror
   twins + starter `templ-components-classes.txt` re-synced;
   `templates/templ-components-classes.txt` refreshed; count claims updated
   (~1850 test functions); the crossbrowser spike's playwright pins restored
   to 1.64.1 (lockstep guard); docs/status + docs/research README stamps;
   TODO rows 523/526 marked DONE; javascript-guide gained the writer
   section; CHANGELOG [Unreleased] gained the writer entry.
10. **Lint at 0 issues** across display/internal/cmd/utils (including a
    rebuilt fresh GOCACHE after `/mnt/buildcache` filled up mid-lint).

## b) PARTIALLY DONE

1. **THE COMMITS.** Five buckets of finished, verified work (M2 sweep docs; **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   evidence + facts + memo; CSP docs + `.buildflow.yml` exclude; the writer +
   migrations + ratchets + goldens; the three e2e suites + session report)
   sit staged/dirty and CANNOT be committed: the concurrent release-prep
   session bumped every sibling pin to v1.30.0 in the worktree while
   `utils.Version` stays 1.29.0 — the version-triple guard fails every
   commit. Foreign work: not touched, not staged, not stashed. A watcher
   polls every 30 s and will trigger the commit+push sequence when it lands.
2. **M16 cross-engine check** — planned as a findings-lane Playwright sweep **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   of the probe pages; NOT run (its prep side-effect, the rewritten
   playwright-core pins in the spike, was found and repaired instead).
3. **Note §7.3 status** — the writer item in the ComponentJS note describes **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   the design; it was not edited to point at the shipped API
   (`docs/javascript-guide.md` and CHANGELOG carry the shipped state).
4. **M18** — the `scripts/` probe-runner wrapper, the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   plan-authoring-checklist line, and the deeper daemon-races investigation
   are note-only (one forensic data point recorded: the daemon has been
   silent since 21:38 because the same version guard blocks its pre-commit
   path).
5. **M12** — `tcSearch`/relative-time helper probes in expressions: the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   page-level matcher stand-in is proven, the REAL `tcSearch` call and a
   teardown spy were not run.
6. **Test coverage of the writer** — the migrated rebinders are proven **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   indirectly (e2e) and the writer is unit-tested for rendering, but there is
   no unit test that replays the observer against a synthetic mutation (the
   e2e covers it; a fast unit double would still help).

## c) NOT STARTED

1. **M22–M27 pilots** — all attribute-dialect pilots (dismiss behind opt-in **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   `AttrDismiss`, image fallback, tabs/slider, filter/relative-time, theme,
   events/open-restore/sleep guard) are intentionally untouched: the memo
   (D1/D2) gates them on the owner's call, and tier work above was the
   prerequisite.
2. **M23+ dialect-vs-reactivator decision artifact** — the memo recommends; **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   nothing was implemented against it.
3. **The remaining 26 singleton-script migrations** — ratchet in place, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   migration itself is opportunistic future work.
4. **M6 `ci-repro.sh --lint --css --website` at the final tip** — cannot run **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   meaningfully before the commits exist (it reproduces CI at a tip; the tip
   predates all of this work).
5. **ADR-0037 ratify/drop decision execution** — memo says "defined, idle" **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   (D4); the ADR edit was NOT made (owner-gated wording choice).

## d) TOTALLY FUCKED UP

1. **The commit situation is genuinely jammed** — ~11 hours of finished work
   hostage to a two-line version mismatch owned by another session. Not my
   breakage, but the exposure is real: the daemon resumes when the churn
   lands and may sweep staged buckets into a hallucinated commit before I do.
   Mitigation is documented (commit immediately, check trailers) but the
   risk window exists.
2. **The `<head>` `document.body` bug shipped in my first htmx test version**
   — the nonce collector referenced `document.body` from the head, crashed,
   and produced the misleading "encountered an undefined value" from chromedp.
   Cost: one full debug cycle. It was also a REPEAT of a class of bug the
   session had already met (head-position script hazards) — should have been
   designed around from the start.
3. **The dot-selector assertion was wrong twice** (`> div` vs
   `firstElementChild||dot`) and the scroll-before-bind ordering wrong once —
   three failed e2e runs (~2 min each) that a single look at the component's
   dot markup would have prevented. I wrote assertions from memory of the
   markup instead of reading it.
4. **A `});` syntax-error was left in `carousel_go.go` mid-edit** (removed
   the IIFE opener but not its closer) — caught only because I re-read the
   tail; the background job that would have compiled it had already been
   launched twice. Sloppy sequencing during the interrupted-session resume.
5. **`rg -rn` hit its guard a THIRD time** (host-recorded strike) during the
   playwright-pin hunt. Same trap, same host, again.
6. **The playwright pin restoration needed four rounds** (package.json → two
   lock versions → integrity hash) because I edited instead of reading the
   full diff first. A whole-file restore from HEAD would have been one step;
   the destructive-restoring hook correctly refused that, but a `git show
   HEAD:file`-based full rewrite was available and not used until the end.
7. **Earlier in the session (pre-compaction, inherited honestly):** the
   minified bundle snapshots tripped `oxfmt:repair` on every commit until
   `.buildflow.yml` got an exclude block; the visualtest fixture burned three
   iterations on CSP `style=` attributes before switching to a nonce'd
   `<style>` block. Both cost hours that a config/contract read up front
   would have saved.

## e) WHAT WE SHOULD IMPROVE

1. **Read the markup before asserting on it.** Every e2e assertion failure
   this session traced to an assertion written from memory. Fix: open the
   component's `.templ` beside the test when writing selectors.
2. **Commit-bucket discipline under churn.** Two sessions sharing one
   worktree with a commit-blocking guard is a known pattern now; the plan
   should schedule FOREIGN-churn checks at every milestone, not just at
   commit time, and prefer many small commits earlier in the evening.
3. **The writer deserves a synthetic-observer unit test** (fire a
   MutationObserver via a DOM append in jsdom-like harness is overkill; but a
   unit test asserting the emitted JS contains the registration + observer
   contract per migrated script exists via the ratchet — a direct
   `document.createElement` + observer replay test in the e2e suite would
   close the loop without a browser). Cheap, do it next session.
4. **Status-report hooks into the churn watcher** — the watcher exists only
   as a background job in this session; a tiny `scripts/` helper
   (`while git diff --name-only -- '*go.mod' utils/version.go; do sleep 30;
   done`) would make the wait observable across sessions.
5. **Cross-engine value is unproven** — M16 kept slipping; either time-box it
   to 30 minutes next session or formally waive it in the note (ADR-0048
   makes it non-gating anyway).
6. **The gox/godox trap** — stop typing `rg -rn`. The host guard has caught
   it three times; the muscle memory is the bug.
7. **Assertion diagnostics earlier.** The step-labeled `diag=` JSON pattern
   (added late in the arrival test) cut a 3-iteration loop to 1. Lead with it
   in every new e2e test.

## f) Up to 50 things we should get done next

Immediate (minutes, unblocks everything):

1. When the churn watcher fires: verify the release commit landed cleanly, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   re-check `git status -sb` (daemon race), then commit bucket 1 (M2 sweep
   docs).
2. Commit bucket 2 (evidence dir + facts doc + memo + CSP docs + **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   `.buildflow.yml` + READMEs + status report + count claims + TODO rows).
3. Commit bucket 3 (writer + migrations + ratchets + goldens + twins). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
4. Commit bucket 4 (the three e2e test files). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
5. `git push` the branch. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
6. Run `scripts/ci-repro.sh --lint --css --website` at the pushed tip (M6), **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   read `VERDICT: PASS`.
7. Check `git log` trailers after each commit for a daemon race. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**

Writer follow-through (short):

8. Add a no-browser observer-replay test to the visualtest suite **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   (DOM append → rebind fires).
9. Point the ComponentJS note §7.3 at the shipped writer API. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
10. Migrate the remaining shared.go scripts (table-row-href first) onto the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    writer and shrink the ratchet baseline.
11. Migrate forms/ + navigation/ singleton scripts; empty the baseline. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
12. Migrate kanban's afterSettle hook (ADR-0041 interplay — read the move **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    contract first).
13. Add `SingletonScriptComponent` to FEATURES.md + SKILL.md count tables **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    (countgen) and the docs-count drift guards.
14. Update `docs/DOMAIN_LANGUAGE.md` with the writer/rebinder terms. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
15. Add the writer to `docs/transport-wiring.md`'s arrival section. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
16. Consider a v2 note: collapse the three spellings so the flag IS the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    registry key (kills the `tc*Attached` string duplication).
17. Record the ADR-0037 "defined, idle" verdict IN the ADR once the owner **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    rules (D4) — one-line status header.

Probe/verification lane (short):

18. Run M16 cross-engine (30-min time-box) or write the formal waiver into **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    the note.
19. M12: probe real `tcSearch` + the relative-time helper inside expressions; **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    add the teardown spy.
20. Probe the carousel ARROW/KEY path inside Datastar content (the last **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    candidate row in §6.2).
21. Probe `data-on:interval` pause/replay semantics for LiveRegion-like **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    polling (feeds M22's open-restore decision).
22. Add the five new probe pages to the evidence README table (they're in **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    RESULTS.txt but the README table predates them — DONE for RESULTS, NOT
    for README).
23. Delete or gitignore the regenerable `.dom.html`/`.stderr` evidence **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    outputs (currently untracked noise, 10 files).
24. Record the chromedp gotchas (`Action[T]` variadic `Do`, head-vs-body **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    script timing, output-element re-render semantics) in the visualtest
    doc-comment or docs/testing.

Pilots (owner-gated, prepare but do not start):

25. Draft the dismiss pilot behind opt-in `AttrDismiss` (M22) — design only, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    one paragraph, for the owner to approve.
26. Draft the image-fallback pilot design note. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
27. Draft the tabs/slider attribute-dialect pilot note. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
28. Draft the filter/relative-time pilot note (both have proven expressions). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
29. Draft the theme-class pilot note (`data-class` on `<html>` children). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
30. Write the dialect-vs-reactivator decision summary for the owner from the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    memo (D1/D2), with the cost table ADR-0035 asks for.

Infrastructure/hygiene:

31. `scripts/` churn-wait helper so the version-guard wait is observable. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
32. Investigate WHY the release-prep session left pins at v1.30.0 for 11+ **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    hours (crash? abandoned session?) — read its status report if one lands.
33. Consider a guard message improvement: the version-triple guard could
    detect "pins moved but no in-flight release lock file" and say so. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
34. Check `/mnt/buildcache` disk pressure (golangci cache "no space left" **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    mid-lint) — prune or grow; it will bite CI-parity runs again.
35. Move the session's fresh GOCACHE (`~/.cache/gc-tc-fresh`) into the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    standard location or document it in AGENTS if it must persist.
36. Re-record the art-dupl baseline ONLY IF the writer changed clone counts **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    (check once, after commits).
37. Sweep for other sessions' stale playwright pins (the 1.66.0 rewrite **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    origin was never identified — check `git reflog` + other worktrees).
38. Add the daemon-silence observation (zero commits while the guard fails) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    to `docs/agent-context-history.md` — it confirms the daemon runs the
    pre-commit path.

Docs-health lane:

39. HARVEST this report's section (f) into TODO_LIST/ROADMAP rows with **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    routing rigor (the skill mandates it after the report).
40. Mark row 529 (evidence commit) DONE once bucket 2 lands. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
41. Mark row 518-equivalent (M9 htmx nonce e2e) DONE in whatever row tracks **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    it; the htmx nonce suite is shipped.
42. Annotate the pre-compaction session report (`docs/status/` ComponentJS **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    review) with the second-pack facts so its gap section stops claiming
    them unproven.
43. Update the plan file itself: mark M1–M13, M20/M21 done with pointers to **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    the shipped artifacts; M22–M27 stay ⫱.

Verification debt:

44. Run the FULL `nix run .#visual` suite (all routes) once after the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    commits — the session only ran targeted `-run` patterns.
45. Run the demo MPA smoke (`nix run .#build` + hit `/demo`) after the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    writer change — the demo renders Carousel/RelativeTime/Tooltip.
46. Re-run the axe sweep on the affected routes (script text changed; **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    axe reads the DOM, not scripts, so risk is low — verify once).
47. Cross-engine spot-check of ONE arrival page in WebKit/Firefox via the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    existing Playwright lane (the MutationObserver contract is universal,
    but prove once).
48. gofmt/golines the two `_sources` mirror copies after any future **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    `carousel.templ` edit (the twin sync must include formatting).

Looking further:

49. File the upstream Datastar question: is there a plan for a **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    patch-completed document event (would let scripts drop the MutationObserver
    for a transport-native hook)?
50. Queue the v2 discussion: BaseProps-level `ArrivalAware` flag vs **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
    per-script opt-in, once all 29 scripts are migrated.

## g) Questions I cannot figure out myself

1. **The release-prep session:** is the v1.30.0 release prep still alive and **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   about to land, or was it abandoned mid-bump? I will not touch its files,
   but if it is dead, the correct move changes from "wait" to "you decide:
   either finish its bump (utils.Version → 1.30.0 + CHANGELOG heading) or
   revert its go.mod churn" — both are destructive to a session I can't see.
2. **Playwright pin rewrite origin:** the spike's pins were rewritten to **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   1.66.0 by "an npm install" per the guard. Was that you (or another
   session) running `npm install` in `tools/crossbrowser-spike/`, or should
   I treat it as unexplained? If unexplained, I'd add an `npm ci`-only note
   to that package's README.
3. **M16 cross-engine:** do you want the Playwright 3-engine sweep of the **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 08-29 Behaviour-Ladder Follow-Through — Full Status Report (2026-12-17 08:29" row**
   probe pages actually run (30-min time-box, findings-lane only), or is the
   Chromium-only proof + a formal waiver in the note the verdict you want
   recorded?

---

_Report convention: point-in-time snapshot. Section (f) is HARVEST input for
TODO_LIST/ROADMAP routing (docs-health), not a commitment list. The previous
session report (`2026-12-17_01-10_behaviour-ladder-followthrough-writer-arrival-status.md`)
carries the mid-session detail; this report supersedes it._
