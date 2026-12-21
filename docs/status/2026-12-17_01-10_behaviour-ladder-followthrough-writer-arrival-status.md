# Behaviour-Ladder Follow-Through — Session Status (2026-12-17)

**Session:** continuation of the ComponentJS behaviour-ladder review follow-through
(plan: `docs/planning/2026-12-16_19-51_behaviour-ladder-follow-through-PARETO-PLAN.md`,
M1–M27). **Branch:** `fix/todo-521-lint-followup`.

## Done this session (verified)

### Browser-proven probe facts (evidence dir + note + facts doc)

- **`this` is undefined inside Datastar expressions** — an arrival
  `data-init` written as `this.dataset.ran=…` threw ("Cannot set properties
  of undefined") and FAIL-STOPPED the rest of the injected fragment. The
  element is only ever `el`. Facts doc + RESULTS.txt carry it; the e2e
  fixture asserts the containment.
- `$el.closest` property READ does not throw; only the CALL throws
  (`$.el.closest is not a function`) — the throw-assertion uses the call form
  and reads the console, not the output element (data-text with an undeclared
  signal re-renders the output empty, so output text is not a throw signal).
- Second probe pack (5 pages, `ds-intl/ds-clip/ds-modal/ds-validity/ds-debounce`):
  `Intl.RelativeTimeFormat`/`NumberFormat` work in expressions;
  `showModal()`/`el.closest('dialog').close()` work from `data-on:click`;
  the validity bridge REQUIRES the clear-first idiom (the naive
  `setCustomValidity(validity.valid ? '' : msg)` LATCHES);
  `data-on:input__debounce.150ms` collapses two events 50 ms apart;
  `navigator.clipboard.writeText` settles on file:// and the rejection branch
  sets the signal (`err:NotAllowedError` in headless — harness permission, not
  an expression limit).
- Note §6.2 rows updated to the new verdicts (overlay trigger, validity
  bridge, filter debounce, relative time, copy, carousel real-scroll,
  clickable row stays script); §6.3 count now "eleven with the core
  expression proven".

### e2e suites (visualtest, all green under `nix run .#visual`)

- `datastar_behaviour_e2e_test.go` — 4 tests: attributes default + CSP arm
  (real native scroll drives the carousel signal to "1"; zero CSP violations
  under nonce-only `style-src`), fail-stop at init (later patches stay
  unactivated), fail-stop containment in patch.
- `htmx_nonce_e2e_test.go` — 2 tests: fragment scripts run under
  nonce-only CSP and stamp through the page nonce (nonce'd collector must
  live AFTER `<body>` opens — a `<head>` collector sees `document.body` as
  null); the `htmx.config.inlineScriptNonce` hazard is browser-proven (config
  must be set AFTER the htmx script tag, an unstamped inline script in the
  fragment executes when the config is set).
- `arrival_e2e_test.go` — the §7.1 acceptance proof (below).

### The singleton-script writer (TODO #523/#526 shipped)

- `utils.SingletonScriptComponent(nonce, name, body, errLabel)`: page guard,
  CSP nonce rules, and a shared MutationObserver that replays registered
  rebinders (`__tcRebindRegister(name, fn)`) over every added subtree —
  transport-agnostic arrival for script-bearing components (a Datastar patch
  fragment carries no executable script and fires no htmx event). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- Carousel, RelativeTime (AutoRefresh), Tooltip (aria sync) migrated; their
  `htmx:afterSettle`-only listeners DROPPED. Rebinders are idempotent
  (relative-time formatting, hasAttribute-guarded aria propagation,
  dataset-guarded track binding). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- Contract ratchets: `TestSingletonScriptsArriveThroughTheWriter` (migrated
  set grows, never shrinks) and `TestHtmxSubscriptionRatchet` (no new htmx
  subscriptions under display/forms/navigation/feedback; baseline: kanban.go,
  shared.go table-row-href). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- `visualtest.TestLibraryCarouselArrivesThroughDatastarPatch`: a REAL
  `display.Carousel` patched in over a real SSE `datastar-patch-elements`
  stream gets its track bound and dots synced on a native scroll. Full
  acceptance for the pre-writer inert-fragment gap. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- Writer unit tests + utils guard; display goldens regenerated (2 tooltip
  files); `templates/templ-components-classes.txt` + `cmd/tc/_sources`
  twins re-synced; CHANGELOG [Unreleased] + docs/javascript-guide updated. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**

## Honest gaps (open rows)

- **M16 cross-engine check not run** — the pinned-runtime probe facts are
  Chromium-only; Playwright 3-engine sweep stays a findings lane (ADR-0048).
  Side-find: the crossbrowser spike pins were found rewritten to
  playwright-core 1.66.0 (lockstep guard failed); restored to 1.64.1 —
  origin unknown (no session claims it; the guard message names "an npm
  install"). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- **M12 tcSearch/relative-time helper probes** not run (page-level helpers in
  expressions still stand-in-proven only for the matcher shape). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- **M22–M27 pilots remain ⫱ owner-gated** per the memo (D1/D2): attribute
  dialect pilots (dismiss behind opt-in `AttrDismiss`, image fallback,
  tabs/slider, filter/relative-time, theme) do not start before the tiers
  above are green; ADR-0037 stays "defined, idle" (D4) pending the owner's
  ratify/drop call. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**
- Remaining 26 singleton scripts stay on the old spelling; the ratchet only
  moves one way. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-12-17 01-10 Behaviour-Ladder Follow-Through — Session Status (2026-12-17)" row**

## Verification

- Root `go build ./...` + `go test ./...` green; per-module loop (utils,
  icons, errorpage, datastar, htmx) green; cmd/tc mirror guards green;
  contract + display + utils writer tests green; visualtest suites green.
- Commits were BLOCKED most of the session by the concurrent release-prep
  churn (sibling pins at v1.30.0 while `utils.Version` stays 1.29.0 — the
  version-triple guard refuses every commit; foreign work, untouched). The
  buckets stage and commit the moment it lands.

## Daemon note (2026-12-17 01:40)

The auto-commit daemon made ZERO commits from 21:38 to 01:40 while ~72 files
sat dirty — the same version-triple guard that blocks my commits blocks the
daemon's pre-commit path too. Consequence when the churn lands: the daemon
may resume and race the staged buckets; commit immediately after the guard
unblocks and re-verify `git log` trailers afterward.
