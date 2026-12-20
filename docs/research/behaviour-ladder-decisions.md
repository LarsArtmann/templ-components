# Behaviour-ladder decisions — memo for the owner

_Date: 2026-12-16 · Status: recommendations, every row ⫱ until you answer_
_Source evidence: `docs/research/componentjs-analysis.md` §6–7,
`docs/datastar-runtime-facts.md` (probe-proven 2026-12-16),
`docs/planning/2026-12-16_19-51_behaviour-ladder-follow-through-PARETO-PLAN.md`._

## D1 — How do script components become transport-agnostic? (note §7.1 + §7.4)

**The bug.** A script-bearing component that first arrives in a Datastar patch
is inert: Datastar fragments carry no executable scripts and fire no htmx
events. Three hooks only re-arm on `htmx:afterSettle` (carousel track
binding, relative time, tooltip aria sync); the other singleton scripts only
run at page load.

> **Correction 2026-12-18.** The premise "fragments carry no executable
> scripts" was wrong: the pinned runtime re-creates every script that arrives
> (measured, `visualtest.TestDatastarFragmentScripts`). An arrived instance's
> own script is still not a dependable binder (blocked without the nonce under
> the demo's nonce-only CSP, skipped behind the page guard on every later
> instance, run twice in the inner and outer modes) and a patch fires no htmx
> event, so the decision stands. Current facts: `docs/datastar-runtime-facts.md`,
> "Scripts inside patches execute".

| Option                                    | What it is                                                                                                                    | Cost                                                                             |
| ----------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| A. Page-level re-activator via one writer | `utils.ScriptComponent` gains the guard, the load run and a patch re-arm in ONE place; the 29 singleton scripts migrate to it | Largest refactor; must keep goldens stable or regenerate them in the same commit |
| B. Attribute dialect per behaviour        | Components render `data-*` attributes instead of scripts (nine have proven forms)                                             | Doubles every behaviour's rendering (ADR-0035); per-component API decisions      |
| C. Neither, per-component hand fixes      | Each affected script adds its own listener                                                                                    | Three spellings become four; no guard possible                                   |

**Recommendation: A, then B only where scripts lose.** A fixes the correctness
bug for every script component at once, adds no new API, and composes the CSP
nonce contract once. B stays reserved for the behaviours where the probe
showed attributes beat scripts (the early-`error` race needs a `data-init`
check; plain dismiss needs nothing but one expression). Answering A does not
preclude B: the ladder ranks attributes above scripts, so each behaviour that
moves to B deletes its script from A's set.

## D2 — Attribute-dialect pilot (note §7.2)

**Recommendation: pilot on `feedback.Alert` dismiss only, behind an opt-in
prop** (`AttrDismiss bool`, zero value keeps the script path byte-identical),
with a pinned-bundle contract test and one e2e per transport. Image fallback
waits for the pilot's verdict: its `data-init` rescue expression is proven,
but it is the largest behaviour to double (props + error accounting). If the
pilot's markup cost and test burden are acceptable, the other seven proven
behaviours become one mechanical wave; if not, A alone stands and the dialect
is recorded as rejected with numbers.

## D3 — Branch and PR plan

This session's work sits on `fix/todo-521-lint-followup` beside three foreign
files (`cmd/tc/css.go`, `cmd/tc/css_test.go`, `docs/cli.md`, not mine, not
touched). **Recommendation: land or stash the `tc css` work first; then move
the behaviour-ladder work to its own branch off master** (`docs/`-only so far,
trivial to transplant), and open the PR from there. Riding a branch named for
another task keeps history confusing and couples two unmergeable buckets.

## D4 — ADR-0037 (light-DOM custom element module)

**Recommendation: ratify as "defined, idle".** The review found none of the 29
local-behaviour scripts needs a custom element today; the draft's value is the
documented fallback, not a module. Ratify with an explicit idle clause (build
only when a behaviour fails the ladder), so the draft stops looking like
pending work.

## D5 — `data-tc-component` identity stamp (note §7.5)

**Recommendation: defer.** No consumer or tool asks for component identity
today; the axe ledger's route-keyed entries work. Revisit when a debugger, a
per-component axe budget, or an e2e selector need it — the stamp rides the
ADR-0047 context shape then, as a v2-candidate API note.
