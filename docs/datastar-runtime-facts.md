# Datastar Runtime Facts

Extracted from the pinned runtime bundle (`go-datastar/static` v0.2.0, Datastar
v1.0.2) during the 2026-08-21 SSE integration audit. Re-verified 2026-09-02 at
pin v0.4.0: the embedded `datastar.js` is byte-identical (same sha256) across
static v0.2.0–v0.4.0 — every fact below still applies. These contradict several
plausible-but-wrong assumptions that caused shipped bugs — re-verify against
the bundle if the version pin ever bumps. Enforcement lives in tests:
`examples/demo/sse_test.go` (wire format),
`datastar/sse_error_handling_test.go` (lifecycle event names), and
`datastar/bundle_guard_test.go` (pinned bundle bytes and plugin structure).

## Bundle provenance (re-audit reproducibility)

| Field   | Value                                                              |
| ------- | ------------------------------------------------------------------ |
| Module  | `github.com/larsartmann/go-datastar/static`                        |
| Pin     | `v0.8.0` (`datastar/go.mod`; bumped from v0.7.0, 2026-11-17)       |
| Runtime | Datastar `1.0.4` (`static.Version`)                                |
| Bundle  | `datastar.js`, 33553 bytes                                         |
| sha256  | `727844adfc825ee651fb93c544a2a739986f9a21820a94524b35f0cac470cf91` |

The v0.6.1 → v0.7.0 bump (2026-11-17) shipped the first byte-changed bundle
since v0.5.0: Datastar 1.0.3 → 1.0.4 (33538 → 33553 bytes). The subtree diff
scopes to three functional deltas on top of wholesale minifier identifier
renames: (1) the error formatter was rewritten (errors now render as a
multi-line `More info: <url>\nContext: <json>` template inside the Error
message rather than URL params only); (2) the empty-`data-nonce` init throw
became the typed `NonceRequired` error (was a literal message string);
(3) expression compilation gained an explicit `Blocked by CSP.` throw when
the nonce'd probe script fails to attach, replacing the generic undefined
compile result. The CSP MECHANISM is unchanged (data-nonce read once at
init, attribute removed, trustedTypes identity policy, nonce'd inline
scripts) — but the `data-nonce` attribute name is now ASSEMBLED at runtime
(`j("nonce")` → `data-${...}`), so the bare `data-nonce` literal is no
longer byte-present and the bundle guard now pins `"nonce"`,
`NonceRequired`, `Blocked by CSP.`, `trustedTypes`, and `createPolicy`
instead. Every functional token from the 1.0.3 audit was re-verified
present. The v0.7.0 → v0.8.0 bump (same day) is Go-API-only upstream
(named `Version1_0_X` constants + `VersionIsValid`): BYTE-IDENTICAL bundle,
same sha256.

The v0.5.0 → v0.6.1 bump (2026-10-02) had shipped a BYTE-IDENTICAL bundle
(same sha256, re-verified by hand at re-audit time) — a version-metadata-only
release upstream. Every fact on this page carried over unchanged.

The hash is machine-enforced by `datastar.TestPinnedRuntimeBundleContract`
(`datastar/bundle_guard_test.go`) — any byte-level bundle change fails CI until
the pin is consciously re-audited. Extract the exact bytes a re-audit must
inspect with:

```bash
BUNDLE="$(go env GOMODCACHE)/github.com/larsartmann/go-datastar/static@v0.8.0/datastar.js"
sha256sum "$BUNDLE"   # must match the table above
cp "$BUNDLE" /tmp/datastar-pinned.js
# Diff against the PREVIOUS pin to scope the bump re-audit (adjust versions):
OLD="$(go env GOMODCACHE)/github.com/larsartmann/go-datastar/static@v0.6.1/datastar.js"
diff "$OLD" /tmp/datastar-pinned.js | head -100
```

`static.Bytes()` in Go returns the same bytes, so a throwaway
`go run` that prints `static.Bytes()` is equivalent when hand-navigating the
module cache is impractical. Follow `docs/external-dependency-bumps.md` for the
full bump protocol (verify-at-source → subtree diff → bump → re-audit →
contract guards).

## v1.0.3 re-audit (2026-09-05, `go-datastar/static` v0.5.0)

The bundle CHANGED (sha256 `4df1f98a…` → `5d6b7794…`, 56330 → 33538 bytes —
upstream minification refactor). Every fact below was re-verified against the
new bundle unless marked otherwise:

- **Unchanged**: only `datastar-patch-elements`/`datastar-patch-signals` have
  registered handlers; `datastar-sse-error` and the pre-v1.0 `datastar-merge-*`
  names remain absent; `PatchElementsExpectedSelector` /
  `PatchElementsNoTargetsFound` enforcement intact; attribute syntax unchanged.
- **Unchanged (machinery verified)**: retry defaults in the bundle's fetch
  options destructure (`retryInterval=1000`, `retryScaler=2`, `retryMaxWait=30000`,
  `retryMaxCount=10`, `retry='auto'`). The reconnect matrix itself
  (which mode reconnects on clean EOF) was verified behaviorally on v1.0.2 and
  the machinery is byte-present in v1.0.3; no behavioral counter-evidence found.
- **CORRECTED (2026-10-02) — client fetch options do NOT reach patch
  targeting; the earlier "options override the headers" reading was a
  misdecode.** The fetch options destructure does include `selector`
  (v1.0.3+), but the bundle reads it in exactly ONE place: the
  form-encoding branch (`selector ? querySelector(sel) :
  closest("form")`). The response handler builds the patch datalines
  (`selector`/`mode`/`namespace`/`useViewTransition`) EXCLUSIVELY from the
  `datastar-*` response headers — the code path that looked like a
  per-field options-override reads a state key that DOES NOT EXIST in the
  fetch state object (minified `$`, destructured but never assigned), so
  the override branch never runs. Browser-proven 2026-10-02: a
  `@get('/x', {selector: '#region'})` left a header-less patch inert, and
  a client `{mode: 'inner'}` could not stop a `Datastar-Mode: append`
  header from appending. Consequence for the library:
  `wire.Action.Selector` renders ONLY under `ContentTypeForm` (form
  lookup); `wire.Action.Swap` renders nothing under Datastar —
  `wire.Handler(PatchTarget)` response headers own target and mode.
- **NEW (2026-10-02) — a fetch action reads EXACTLY ONE options object**: the
  expression `@get(url, opts)` is rewritten to `__action("get", evt, url, opts)`
  and the dispatcher invokes the action as `apply(ctx, url, opts)` (minified
  bundle: `w({el,evt,error,cleanups}, ...u)` where `w = the action's apply`). A
  SECOND object argument is therefore **ignored**. Consequence for the library:
  `wire.Action` must merge every fetch option into ONE object literal; the
  earlier shape emitted `{selector}` and `{contentType}` as separate objects,
  silently dropping form encoding whenever a `Selector` was also set. Fixed in
  `wire.datastarActionExpr`.
- **CORRECTED (2026-10-02) — `mode` is a SERVER-side dataline only.** The
  8-value set
  `['remove','outer','inner','replace','prepend','append','before','after']`
  is real (bundle's `datastar-patch-elements` handler:
  `if(!$n.includes(r))throw PatchElementsInvalidMode`), but the value
  arrives via the `datastar-mode` response header (or an SSE dataline) —
  there is NO client `{mode}` fetch option (absent from the runtime's
  option destructure; ignored if sent). Only `outer` and `replace` do NOT
  require a selector; every other mode throws
  `PatchElementsExpectedSelector` unless the patch event carries a selector
  (the `datastar-selector` response header). No selector +
  `outer`/`replace` = **id-matched patching**: each fragment root child
  patches `getElementById(root.id)` (html/body/head special-cased).
  Library consumption: `wire.PatchMode` stays the shared server vocabulary
  (`wire.PatchTarget.Mode`); `wire.Action.Swap` is the htmx client-side
  half of the vocabulary.
- **NEW (2026-10-03, decoded from the pinned v0.6.1 bundle) — View
  Transitions are a per-patch RESPONSE option, not an attribute or fetch
  option.** The non-SSE HTML response converter reads the
  `datastar-use-view-transition` header (the kebab-case of the dataline
  name `useViewTransition` — headers map to datalines 1:1 through the same
  kebab-case function as selector/mode) into the patch event's
  `useViewTransition` dataline, which the patch handler coerces through a
  boolean check and feeds to `document.startViewTransition`. There is NO
  `data-*` attribute spelling. Library consumption:
  `wire.PatchTarget.UseViewTransitions` → `wire.Handler` stamps
  `Datastar-Use-View-Transition: true`. Two sibling datalines ride the same
  converter but are NOT modeled (`namespace`, default `html`) — add only on
  demand.
- **NO-GO (2026-10-03, bundle-verified) — the runtime ships NO confirm
  machinery.** Zero `confirm` tokens in the v0.6.1 bundle (still zero in the
  1.0.4 bundle, re-verified 2026-11-17): there is no
  `hx-confirm` twin, no confirm plugin, nothing for the library to bind.
  `htmx.ConfirmDelete` stays htmx-only; Datastar callers own confirmation
  consumer-side (e.g. a `data-on:click__prevent` handler re-firing the
  action after its own dialog resolves).
- **NEW (2026-09-07) — fetch actions accept `contentType: 'form'`** for
  whole-form serialization (consumed by `wire.ContentTypeForm` /
  `forms.FormProps.Wire`):
  - Default is `contentType: 'json'` (signals object as JSON body; on
    body-less GET requests the JSON rides in a `?datastar=<json>` query
    param). Any other value throws `FetchInvalidContentType`.
  - Under `'form'` the action serializes the action element's
    `closest("form")` (or the form matched by the `selector` option — the
    option's ONLY read site); no enclosing form throws `FetchFormNotFound`.
  - **HTML5 constraint validation gates the request**: unless the form has
    `novalidate`, an invalid form calls `checkValidity` + `reportValidity`
    and the fetch never fires.
  - The **submitter button's** `name`/`value` is appended (the
    `SubmitEvent.submitter` when the action element is the form, else an
    `input[type=submit]`/`button[type=submit]` the browser would submit).
  - `enctype="multipart/form-data"` sends a `FormData` body (file uploads
    work); anything else sends `application/x-www-form-urlencoded`.
  - GET requests carry the form fields as query parameters instead of a body.
  - The `data-on` plugin **auto-calls `preventDefault()` when the element is
    a `HTMLFormElement` and the event is `submit`** — so
    `data-on:submit="@post('/x', {contentType: 'form'})"` on a `<form>`
    suppresses the native full-page submission with no explicit modifier.
  - **(2026-09-14, decoded from the pinned bundle) — that auto-prevent is
    form+submit ONLY**: an `<a href>` wired with `data-on:click="@get(...)"`
    patches AND navigates (the handler runs `preventDefault` only for the
    `__prevent`/`__stop` modifier groups or the form+submit case). Wired
    anchors whose href is a no-JS fallback must render
    `data-on:click__prevent` — that is exactly what `wire.Action.PreventDefault`
    emits (NavLink, Calendar MonthNav). It is the semantic twin of htmx's
    automatic interception of `hx-*` clicks, which is why the htmx dialect
    ignores the field.
  - **NEW (2026-09-07, decoded from the pinned bundle) — `data-on` modifier
    spelling**: the attribute-name parser splits the name on `__` (the first
    segment is `plugin:event`, each further segment is one modifier group),
    and each group splits on `.` into `name.arg1.arg2…`. A debounced search
    input is therefore `data-on:input__debounce.300ms`. Durations parse as
    `500ms` / `2s` / bare `300` (first arg wins). Verified flags: `debounce`
    (trailing by default; `leading` opt-in, `notrailing` opt-out),
    `throttle` (leading by default; `trailing` opt-in, `noleading` opt-out),
    `delay.<dur>`, `window`, `document`, `capture`, `passive`, `once`,
    `outside`, `prevent`, `stop`, `viewtransition`, and `case.<x>`
    (event-name casing; `on` defaults to kebab). Trigger syntax stays
    dialect-specific per ADR-0036's scope rule regardless.
  - **(2026-09-14, decoded from the pinned bundle) — modifier groups only
    parse after `__`, never as a dotted suffix on the event key**:
    `data-on:click.prevent` leaves `.prevent` glued to the event name, so the
    plugin registers a listener for the nonexistent event `"click.prevent"`
    and the action NEVER fires. The correct spelling is
    `data-on:click__prevent`. The parser (`Mn` in the minified bundle) splits
    the attribute name on `__`, then splits only those trailing segments on
    `.` into modifier groups; a dot-suffix on the first segment stays part of
    the event key.
  - **(2026-09-08, e2e-discovered) — `data-on:load` on a plain `<div>` never
    fires**: `load` is a window/asset event, not an element event — a
    non-bubbling `load` on a bare div simply does not exist, so the action
    never runs (30s e2e timeout with zero dispatched `datastar-fetch` events).
    Use a real user event (`data-on:click` on a `<button>`) or
    `data-on:load__window`. Browser-proven by
    `visualtest/datastar_runtime_e2e_test.go` (`TestDatastarSSEErrorHandlingBrowser`).
  - **NEW (2026-09-07, e2e-proven) — fetch error status dispatches a
    lifecycle error event**: the fetch options include an error hook that
    fires when `response.status >= 400` (dispatches the `datastar-fetch`
    error with the status). Combined with htmx 2.0.11's default
    `responseHandling` (`{code: "[45]..", swap: false, error: true}` — 4xx/5xx
    responses DO NOT swap), server-side validation errors must travel as
    **200 OK + error fragment** for zero-config parity on both runtimes. The
    422 variant needs client configuration in each runtime; see
    `docs/recipes/server-side-validation.md`.
  - **NEW (2026-09-07, e2e-proven) — patched-in `data-on:submit` forms keep
    working**: the runtime's MutationObserver initializes `data-*` attributes
    on nodes patched in by `datastar-patch-elements`, so a re-rendered form
    (validation errors round-trip) submits again without any manual
    re-initialization. Browser-proven by
    `visualtest/wire_form_e2e_test.go` (`TestWireE2EFormValidationRoundTrip`).
  - **NEW (2026-09-07, e2e-proven) — inner-mode patches MORPH, preserving
    form values across DIFFERENT forms**: when a patch replaces a region
    containing a form with a re-rendered DIFFERENT form (e.g. a wizard
    advancing from an email field to a name field), the runtime morphs the
    subtree and the previously typed value leaks into the positionally
    corresponding NEW input (observed: email value appearing as the name
    field's submission). Consequences for consumers: (a) a wizard's server
    step machine must treat "unexpectedly non-empty" fields as plausible
    input, not an invariant violation; (b) e2e flows that rely on an empty
    field must CLEAR it explicitly before submitting. Browser-proven by
    request-body capture in `visualtest/wire_forms_pack_e2e_test.go`
    (`TestWireE2EWizardStepsAdvances`).

  - **NEW (2026-10-02, decoded from the pinned bundle) — `data-on-interval`
    is the native polling trigger**: the `on-interval` plugin requires the
    expression value (`value:"must"`), denies a key suffix, defaults to
    **1000ms** (`r=1e3`), and parses the `duration` modifier as
    `500ms` / `10s` (×1000) / bare number (parseFloat, ms) — first element of
    the mod set wins. **`leading` must be an element INSIDE the duration mod
    set** (`data-on-interval__duration.5s.leading` → fires once immediately
    before the interval starts; the check is `ce(durationSet, "leading")`, so
    a separate `__leading` group would never be read). Each tick is wrapped
    in the runtime's busy markers (`O()`/`P()` around the expression) and the
    plugin returns a `clearInterval` cleanup (runtime-managed teardown).
    Consumed by `datastar.PolledRegion` (ADR-0042) and `wire`'s typed interval
    trigger (TODO #178).
  - **NEW (2026-10-02, decoded from the pinned bundle) — `data-on-intersect`
    is the native reveal trigger**: the `on-intersect` plugin (expression
    required, key denied) drives an `IntersectionObserver` with modifiers
    `full` (threshold 1), `half` (0.5), `threshold.<0-100>` (percent ÷ 100),
    `exit` (fire when LEAVING the viewport), and `once` (disconnect after the
    first fire). htmx's twin is `hx-trigger="revealed"` (intersect +
    once + threshold 0). Consumed by `wire`'s typed reveal trigger (TODO #178).

Full audit context: `docs/research/2026-08-21_go-sse-go-datastar-deep-dive.html`.

## Wire format (server → client SSE)

- **SSE event types**: only `datastar-patch-elements` and
  `datastar-patch-signals` have registered handlers. The pre-v1.0 names
  (`datastar-merge-fragments`, `datastar-merge-signals`) are **silently
  ignored**.
- **Datalines are keyed per line**: the client splits each `data:` line on the
  FIRST space (`selector #x`, `mode inner`, `elements <html>`). Values for a
  repeated key are joined with `\n`, so multi-line HTML must repeat the
  `elements` prefix on every line.
- **Event termination**: real newlines per line + a blank line terminate the
  event. A literal `\n` (backslash-n text) in the format string means the
  browser **never dispatches** the event — this exact bug shipped.
- **Default `outer` mode matches by id**: without a `selector` dataline,
  incoming root elements are looked up via `getElementById`; id-less fragments
  are dropped with a `PatchElementsNoTargetsFound` console warning.
- **Non-default modes REQUIRE a selector** — otherwise the runtime throws
  `PatchElementsExpectedSelector`.
- **Non-SSE HTML responses** are patched via response headers: the body is the
  elements payload, `Datastar-Selector` picks the target, `Datastar-Mode` the
  merge mode.

## Lifecycle observability

- Everything flows through the document-level `datastar-fetch` CustomEvent:
  `detail = {type, el, argsRaw}`, type ∈ `started`, `finished`, `error`
  (HTTP ≥ 400; status in `argsRaw.status`), `retrying`, `retries-failed`
  (reconnects exhausted; defaults: 10 retries, 1s ×2 exponential backoff,
  30s cap).
- **There is NO `datastar-sse-error` event** — listening for it is dead code.
- Reconnection matrix for `@get`/`@post`/... actions (verified in the bundle's
  fetch plugin): clean stream EOF reconnects **only** under `retry: 'always'`;
  HTTP ≥ 400 under `'always'` or `'error'`; thrown network errors under every
  mode. The failure counter resets on every successful (200) connect, so
  `'always'` self-heals indefinitely across individual server restarts
  (defaults: 10 retries, 1s ×2 exponential backoff, 30s cap).
  `datastar.LiveRegionProps.Retry` maps to this argument
  (`RetryAlways` → `@get(url, {retry: 'always'})`).
- Enforced by `datastar.TestPinnedRuntimeBundleContract` (bundle byte-content
  guard) — a pin bump that renames any of these tokens fails CI.

## CSP

**CORRECTED (2026-11-07, decoded from the pinned v0.6.1 bundle): the section
below previously claimed `'unsafe-eval'` is required. It is not — eval is the
DEFAULT mode; the runtime ships an opt-in CSP mode at this very pin.**

- **Default (no `data-nonce` attribute):** `data-*` expressions compile via
  the `Function()` constructor → CSP classifies it as eval → `script-src`
  needs `'unsafe-eval'`. `'unsafe-inline'` is NOT needed (external module
  script + nonced inline scripts).
- **CSP mode (opt-in):** the runtime reads `data-nonce` from
  `document.documentElement` ONCE at init (1.0.3 minified: `wt="data-nonce"`,
  `tt=getAttribute(wt)`; 1.0.4 assembles the name at runtime —
  `Nt=j("nonce")` → `data-${"nonce"}`, same semantics):
  - Attribute present + nonempty → CSP mode: every runtime-created expression
    script executes as an INLINE script carrying that nonce (`el.nonce = …`),
    so `script-src 'nonce-…'` suffices — **no `'unsafe-eval'`**.
  - Attribute present but EMPTY throws at init: 1.0.3 rendered the literal
    message `"Datastar CSP requires a nonempty html data-nonce."`; 1.0.4
    throws the typed `NonceRequired` error instead (loud either way, the
    string constant is gone from the bundle).
  - NEW in 1.0.4: if the nonce'd compile-probe script fails to attach (the
    expression compiler got `undefined` back), the runtime now throws an
    explicit `Blocked by CSP.` error instead of surfacing a generic
    undefined-compile failure — sharper diagnostics for misconfigured
    strict-CSP setups.
  - The attribute is stripped from the DOM at init (`removeAttribute`) — it is
    an activation flag, not a persistent value.
  - Under Trusted Types enforcement the runtime self-registers a permissive
    identity policy named `datastar` (`trustedTypes.createPolicy`) — relevant
    to any `require-trusted-types-for 'script'` audit.
  - CSP mode changes the script-creation mechanism only: same plugins, same
    attribute set, no feature gate in this code path.
  - The `data-star-nonce` alias does NOT exist at this pin either
    (re-verified 2026-11-17 at Datastar 1.0.4: zero occurrences; the runtime
    assembles only `data-nonce`).
- **Caveats (measured + proven, 2026-11-07):**
  - **Browser-proven GO:** the library's full attribute set works under a
    strict nonce-only CSP (no `'unsafe-eval'`) — wire @get patches, raw
    signal assignment + `data-show`, wire debounce, indicator lifecycle,
    `on-intersect`, `on-interval`, wire `ContentTypeForm` POST, LiveRegion
    SSE streams, and the SSEErrorHandling 500 path all pass with ZERO
    `securitypolicyviolation` events (`visualtest.TestDatastarCSPModeBrowser`,
    the plan-G1 gate).
  - **Eval cost:** median 5.0 µs/evaluation in eval mode vs 5.7 µs/eval in
    CSP mode (300 synchronous expression dispatches × 3 rounds, one trivial
    assignment expression, single machine — `visualtest.
    TestDatastarCSPEvalCostProbe`). ~14% relative overhead, same order of
    magnitude: negligible at normal interaction frequencies; only
    ultra-high-frequency expression workloads would notice.
  - **Attribute names lowercase (gotcha, spike-discovered):** the HTML parser
    lowercases attribute NAMES, so a camelCase signal declared as an
    attribute-name suffix (`data-signals-cspVisible`) becomes signal
    `cspvisible` while `$cspVisible` in the expression keeps its case — a
    silent mismatch. Use lowercase signal names in attribute suffixes
    (`data-signals-cspvisible`, `data-indicator:cspbusy`), or carry camelCase
    keys in VALUE-borne syntax (`data-signals="{'cspVisible': false}"`).
  - Guarded by `TestPinnedRuntimeBundleContract` (`data-nonce`,
    `trustedTypes`, …) — a pin bump that drops the CSP machinery fails CI.
- **Consumer pairing (what CSP mode needs):** the SAME nonce in TWO places —
  `datastar.SDKScriptProps.Nonce` (the runtime `<script>` tag) AND
  `<html data-nonce="…">` (the activation flag), built with
  `layout.DatastarNonceAttrs(nonce)` into `PageProps.HTMLDataAttrs` (nil when
  empty, so `data-nonce=""` — which throws the runtime at init — can never
  render). One without the other is broken: script without flag → eval
  attempt → CSP violation; flag without nonced script → the runtime itself is
  blocked by CSP.
- **Inline runtime (`SDKScriptProps{Src: SelfHost}`):** the pinned bundle is
  written as `<script type="module">` through `utils.ModuleScriptComponent`,
  so the tag takes the same nonce (prop, else context) and no CDN host is
  needed in `script-src`. The bundle carries no `</script`, no `<!--` and no
  read of its own script position (fetch URLs resolve against
  `document.baseURI`), so the inline copy runs exactly as the external one;
  `TestPinnedBundleIsInlineSafe` pins those three properties. `Version` must
  be empty or the pinned one (`ErrSelfHostVersionMismatch`). `'unsafe-eval'`
  is still required: the inline position does not change how expressions
  compile.

## Verified present, unmodeled (v1.0.3 pin)

Surface that IS in the pinned bundle but has no library API yet. Token
presence is byte-provable; full attribute names assemble at runtime (plugin
registrations are `name:"…"` literals; `data-`/`data-on-` prefixes are added
in code), so the absence of a complete attribute literal proves nothing. The
tokens below are the provable ones (all in `TestPinnedRuntimeBundleContract`):

- **CSP-mode activation** — `data-nonce` on `<html>` (see §CSP above).
- **SSE datalines** — `viewTransitionSelector` (per-patch view-transition
  scoping; sibling of `useViewTransition` in the same response converter,
  browser probe pending) and `namespace` (patch namespace, default `html`).
- **Fetch options** (verbatim destructure from the pin):
  `filterSignals: { include: /.*/, exclude: /(^|\.)_/ }` — by default signals
  whose name contains a `_` segment are LOCAL and excluded from request
  bodies (the runtime's built-in local/backend signal split);
  `openWhenHidden` (per-action default: off for `@get`, on for writes);
  `payload`; `headers` (merged into the outgoing fetch call,
  `Object.assign`-verified); `requestCancellation: 'auto'`; `retry: 'auto'`;
  `retryInterval: 1e3`.
- **Signal-patch dataline** — `onlyIfMissing`.
- **Listener plugin** — registered `name:"on-signal-patch"` (attribute
  `data-on-signal-patch`): client-side reactions to server signal patches.
  Composition note: SSEErrorHandling does NOT observe signal patches — its
  listener is scoped to `datastar-fetch` lifecycle events only, so a
  signal-patch stream that never opens a fetch action (pure SSE via
  EventSource) reports no errors through it; consumers wanting error
  observability on signal-only streams combine both (fetch-based streams
  already fire the lifecycle events — see the signals recipe).
- **Utility actions/plugins** — `setAll`, `toggleAll` (action registry,
  `V({name:"setAll",apply…})`) and `peek` (`name:"peek"`).
- **Explicitly ABSENT at this pin** — the `@query`/QUERY action (upstream
  v1.0.4+), `clipboard` (Pro plugin), the `data-star-nonce` alias
  (v1.0.4+), and any Rocket token. Modeling any of the above is future work
  (2026-11-07 plan:
  `docs/planning/2026-11-07_08-21_DATASTAR-CLIENT-SUPERB-PARETO-PLAN.md`).
  Release-calendar years upstream-verified 2026-11-07 (GitHub releases
  API): v1.0.0 2026-04-16, v1.0.1 2026-04-20, v1.0.2 2026-06-02,
  v1.0.3 2026-08-27 (notes announce the opt-in CSP mode, #1142),
  v1.0.4 2026-09-21 (`@query`, aliased nonce attributes, both #1205
  cancellation-race fixes). Rocket verdict: upstream's Rocket is a beta
  JavaScript web-component API in the separate FREE
  `datastar-rocket.js` bundle (extracted from Pro at v1.0.4) — out of
  scope for this library per ADR-0033 (Web Components permanently
  rejected).

## Attribute syntax

- `data-<plugin>:<key>` (split on the first colon) is correct:
  `data-init` (no key), `data-on:click`, `data-indicator:<signal>`,
  `data-show="$<signal>"`.
- Bare `$` is the signals object itself and is **always truthy** — never emit
  `data-show="$"` (the empty-signal Indicator bug).
- **An unknown plugin name is dropped SILENTLY** (decoded from the pinned
  1.0.4 bundle, 2026-11-27): the attribute walk derives `pluginName` and
  `key` from the name, looks the plugin up in the registration map, and
  applies it only when a registration is found. There is no else branch, no
  log line, no error event. `data-on-click="..."` therefore names an unknown
  plugin `on-click` and is inert markup (this exact spelling shipped in a
  consumer). The only correct spelling is `data-on:click`.
- **`data-model` does not exist in the pinned runtime** (the string `model`
  is absent from the 1.0.4 bundle; v1 renamed the plugin to `bind`). An
  `<input data-model="q">` is inert markup under that silent-drop rule: the
  signal never changes. The v1 spelling is `data-bind="q"` (or the keyed form
  `data-bind:q`), proven in the browser on 2026-12-17 — the same input driven
  through `data-bind` updates the signal and every `data-show`/`data-text`
  expression that reads it (`visualtest/datastar_helpers_e2e_test.go`). Pre-v1
  documentation and examples that say `data-model` are the trap.
- **`data-class` takes an OBJECT of class names to booleans** (same audit):
  with no key the plugin evaluates the expression, iterates the result with
  `for...in`, and splits each key on whitespace; a truthy key adds its
  classes, a falsy one removes them. A plain class STRING is iterated
  character by character (each index becomes a class). Both looks of a
  toggle therefore travel in one expression:
  `data-class="{ 'a b': $x==='y', 'c d': $x!=='y' }"`. With a key
  (`data-class:hidden="$x"`) the expression is a boolean and the key names
  the class.
- **`data-attr:<name>` with a boolean value leaves the attribute invalid or
  absent** (same audit): `true` sets the attribute to an EMPTY value and
  `false` removes it; only a string is written as-is. A state attribute such
  as `aria-pressed` must be driven by a string expression:
  `data-attr:aria-pressed="$x==='y' ? 'true' : 'false'"`.
- **An undeclared signal reads as an empty string** (same audit): reading
  `$name` through the signals object creates the signal with value `''`. A
  server-rendered selected state that is keyed on a comparison with a
  non-empty value is therefore undone at init unless the value is declared
  first. A key-less `data-signals` object is evaluated and merged into the
  signal store at init, which is how a server-rendered component seeds its
  initial state (`datastar.SignalChip`).
- **In an expression the element is `el`, the event `evt`, the signals `$`**
  (headless-Chromium probe of the pinned bundle, 2026-12-16; probe pages,
  `run.sh` and bundle checksums committed under
  `docs/research/evidence/datastar-behaviour-probe/`; parameters read
  from the bundle). `$el` is not the element: it reads as a signal named `el`
  and fails at run time with `$.el.closest is not a function`. Property
  READS on `$el` do not throw (only calls do). `this` is undefined inside
  expressions: an arrival `data-init` written as `this.dataset.ran=…`
  threw ("Cannot set properties of undefined") and fail-stopped the rest
  of the injected fragment; the element is only ever `el`.
- **Attributes activate on arrival** (same probe): an element inserted with
  `innerHTML` after the runtime was ready got its `data-init`, `data-on:click`,
  per-element `data-on:scroll` and `data-text` applied with no page code.
- **A throwing expression is fail-stop** (same probe): one that throws during
  the initial walk leaves every later element of the document, and every later
  patch, unactivated; one that throws inside a patch is contained to that
  patch (a later patch still activates).
- **A listener is attached when the runtime processes the element, not when
  the parser reads it** (same probe): an `error` that fires before the runtime
  is ready never reaches `data-on:error`, so an arrival-time event needs a
  `data-init` check as well. A plain `data-on:error` fallback re-runs on the
  fallback's own failure; `data-on:error__once` bounds it.
- **The `#name` ref spelling failed to compile** in a `data-text` value
  expression (same probe); the signal form (`data-on:input` plus
  `data-text="$signal"`) works.
- Pinned structurally by `datastar.TestPinnedRuntimeSignalChipContract` and
  browser-proven by `visualtest.TestDatastarSignalChipBrowser`, which also
  proves the dash spelling stays dead.

## Scripts inside patches execute

**Correction 2026-12-18.** This section used to say that a `<script>` inside a
patch is inserted but never executes (innerHTML semantics). Measured on the
pinned v0.8.0 bundle, one fresh tab per cell
(`visualtest.TestDatastarFragmentScripts`), and read in the bundle: after
parsing a fragment the runtime re-creates every script that was not present
at page load (it copies the attributes and the text into a fresh element and
replaces the node), so a patch script executes whenever the page's CSP allows
the element that carries it. The same table holds for an SSE event and for a
non-stream response.

| Page regime                                                                                      | Fragment script   | append, prepend, before, after, replace  | inner, outer             |
| ------------------------------------------------------------------------------------------------ | ----------------- | ---------------------------------------- | ------------------------ |
| No CSP                                                                                           | any               | runs once                                | runs twice               |
| `script-src 'nonce-…' 'unsafe-eval'`, no `data-nonce` (the demo and website regime)              | without the nonce | blocked, one `script-src-elem` violation | blocked, two violations  |
| same                                                                                             | with the nonce    | runs once                                | runs once, one violation |
| `script-src 'nonce-…'` with `<html data-nonce>` (the runtime's own CSP mode, no `'unsafe-eval'`) | without the nonce | runs once                                | runs once, one violation |
| same                                                                                             | with the nonce    | runs once                                | runs twice               |

The second run in the morph modes is the runtime re-creating a node the
browser has already executed. After a script runs the browser empties its
`nonce` attribute, so that copy no longer carries the nonce: in the
nonce-only regime without `data-nonce` it is what the lone violation reports.
In the runtime's own CSP mode the runtime stamps the page nonce on every
script it creates, which is why a nonce-less fragment script runs there.

**A non-stream response is applied only when its Content-Type includes
`text/html`.** The bundle dispatches on it: `text/html` is an element patch,
`application/json` a signals patch, `text/javascript` a script to run, and
anything else is read as an event stream and yields nothing. Go sniffs a body
that does not start with one of the HTML signatures (`<!DOCTYPE`, `<html`,
`<head>`, `<script>`, `<iframe>`, `<h1`, `<div>`, `<font>`, `<table>`, `<a`,
`<style>`, `<title>`, `<b>`, `<body>`, `<br>`, `<p>`, `<!--`) as
`text/plain`, so a fragment that starts with `<span>`, `<ul>`, `<form>`,
`<section>`, `<nav>`, `<dialog>`, ... is dropped without an error.
`wire.Handler` therefore presets `Content-Type: text/html; charset=utf-8` on a
response that carries none (`wire.FragmentContentType`). htmx is immune: it
overrides the MIME type of every response and never reads it back, and it
swaps the same `text/plain` fragment.

**What this means for this library:**

- An arrived instance's own `<script>` is not a reliable binder. Whether it
  runs depends on the page's CSP (a nonce-less one is blocked in the demo
  regime), and a page-guarded body skips itself on every instance after the
  first by design. The arrival contract of `utils.SingletonScriptComponent`
  (one rebinder per page, replayed over every added subtree) binds an arrived
  component in every regime, with or without a CSP, once the singleton's
  script has run once on the page: from an instance rendered with the page,
  or from an arriving instance whose own script the CSP lets run.
- Never put a nonce'd script into a fragment unless its body is page-guarded:
  under the demo regime it runs (twice in the morph modes on a page without a
  CSP), and an unguarded body binds its listeners again on every arrival.
- No htmx event fires for a Datastar patch, so an `htmx:afterSettle` rebinder
  alone never sees one.
- htmx executes a script in swapped content once by default (`allowScriptTags`).
