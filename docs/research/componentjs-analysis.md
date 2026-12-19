# Research: What templ-components can learn from rse/componentjs

_Date: 2026-12-16_
_Subject: `github.com/larsartmann/templ-components` vs `rse/componentjs`: adopt / avoid analysis, the owner's behaviour ladder, and an htmx/Datastar native-behaviour review_
_Method: read ComponentJS at `HEAD` (README, `doc/component-api-*.txt`, `src/core`, `src/plugin`, `tst/demo`; last push 2023-07-20, 85 stars, MPL-2.0). templ-components numbers are greps of this tree at `5abb88ae`. Behaviour claims are read from source and from the pinned runtime bundles; claims marked **proven** ran in headless Chromium 158 against the pinned bundles on 2026-12-16 (probe pages, `run.sh`, results and bundle checksums committed under [`evidence/datastar-behaviour-probe/`](evidence/datastar-behaviour-probe/README.md))._

## 1. What ComponentJS is

A client-side component **runtime** for single-page apps, written by Ralf S. Engelschall from 2009: a
stateful component tree with its own lifecycle state machine, event bus, service registry, sockets,
validated presentation model, class/trait system, promise polyfill and debugger. It is toolkit-agnostic
(jQuery, ExtJS and Vue adapters are plugins) and dormant since 2023.

It is the opposite bet to this library: a parallel object model that owns state and lifecycle, where
templ-components renders stateless HTML and lets the platform own lifecycle (`<dialog>`, popover,
`<details>`). Most of it is machinery the browser now ships natively, so the first result of the
comparison is confirmation of [ADR-0033](../adr/0033-web-components-rejection.md)'s direction. Four
gaps remain, found by checking each mechanism against this tree.

## 2. The mechanisms that matter

Source: `doc/component-api-*.txt` and `src/core/component-3-patt-*.js`.

- **State machine** (`9-states`): a stack of states (`created`, `configured`, `prepared`,
  `materialized`, `visible`, `enabled`), each with a paired enter/leave method (`create`/`destroy`,
  `setup`/`teardown`, `prepare`/`cleanup`, `render`/`release`, `show`/`hide`, `enable`/`disable`).
  Transitions are driven by tree membership, publish `ComponentJS:state:<state>:enter|leave`, and can
  be awaited. A semaphore `guard` holds a state until N asynchronous operations finish.
- **Spools** (`A-spools`): every allocating call (`subscribe`, `observe`, `plug`, `register`, `socket`)
  takes a `spool` name; leaving the state runs the matching releases in reverse order.
- **Events and services** (`F-events`, `G-services`): four phases (capturing, targeting, spreading,
  bubbling), result folding, `firstonly`, `exclusive`; services are events with a return value.
- **Properties and sockets** (`C-properties`, `D-sockets`): properties resolve up the ancestor chain and
  can target a descendant path; a child plugs its view into the nearest ancestor's socket, so a view
  never knows which slot it fills.
- **TestDrive and debugger** (`H-testdrive`, `3-debugging`): named, parameterised, time-bounded use
  cases; `poll(check, wait)`; a live tree view coloured by state and role.

## 3. What to adopt (ranked)

1. **Lifecycle belongs to the tree, not to a framework event.**
   - Today the 29 singleton scripts (`window.tc*Attached` flags) activate at page load and again on
     `htmx:afterSettle` only: carousel track binding (`display/carousel_go.go:64`), relative-time
     formatting (`display/shared.go:267`), tooltip `aria-describedby` propagation
     (`display/shared.go:437`).
   - A Datastar patch neither executes the fragment's scripts
     (`docs/datastar-runtime-facts.md` §"Fragments carry no executable scripts") nor fires htmx
     events, and no page-level bundle is exported for those scripts. A script-bearing component that
     first arrives in a patch is therefore inert (a carousel whose arrows do nothing); a later one
     scrolls but its dots never update, because its track is never bound.
     **Correction 2026-12-18:** the first clause was wrong. The pinned Datastar
     runtime re-creates every script that arrives in a patch (measured,
     `visualtest.TestDatastarFragmentScripts`), so the fragment's script does
     run unless the page's CSP blocks it; the binding still must not depend on
     it, for the reasons in `docs/datastar-runtime-facts.md`, "Scripts inside
     patches execute".
   - Kanban already subscribes to both transports (`display/kanban.go:413-424`).
2. **Every state transition publishes an event.**
   - No `CustomEvent` is dispatched anywhere; the only `dispatchEvent` calls re-fire native `input`
     (`utils/search_matcher.go:143,148`). Behaviours are observed by polling the DOM: the kanban
     post-swap announcement polls every 100 ms for up to 300 tries (`display/kanban.go:276-285`).
   - With no convention, a private hook drifted in: the command palette listens for `open-restore`
     (`display/command_palette.go:140`), which nothing dispatches, documents or tests (no dispatcher
     in the file's git history either).
   - Candidate: one bubbling `tc:<component>:<verb>` event with `detail` per observable behaviour, and
     a cancelable form only where a veto is meaningful.
3. **Spool: one registry, each allocation declares its release.**
   - 29 singleton flags are hand-copied in three spellings around 86 listeners (0
     `removeEventListener`); `utils.ScriptComponent` knows nothing about the guard.
   - Candidate: one singleton-script writer so the guard exists once and a guard test can prove every
     script is guarded. Lands naturally with item 1.
4. **The debugger maps tree to DOM; TestDrive addresses components and awaits conditions.**
   - 174 distinct `data-tc-*` attributes are all behaviour hooks, with no component identity, so the
     axe ledger can only be keyed by route (`visualtest/testdata/axe_baseline.json`).
   - E2E tests hold 34 literal-duration sleeps beside 198 polls; the guard bans only raw
     `chromedp.Poll` (`visualtest/poll_guard_test.go`).
   - Candidate (owner call): an opt-in `data-tc-component` stamp through the ADR-0047 context shape,
     and a guard on literal sleeps outside the named settle constants.

## 4. What not to adopt

| ComponentJS mechanism        | Platform twin this library already uses                        |
| ---------------------------- | -------------------------------------------------------------- |
| Component tree, path lookup  | DOM tree, `closest()` / `querySelector()`                      |
| Events, services             | Native capture/bubble, `CustomEvent`                           |
| Sockets                      | `templ.Component` children, Popover top layer                  |
| State machine                | `<dialog>`, popover, `<details>` states, the Busy Cue          |
| Inherited, scoped properties | CSS custom-property inheritance, context defaults (ADR-0047)   |
| Validation DSL, class system | Go types, props structs, `tc lint`, `tc doctor`                |
| Promise polyfill, selectors  | Promises, `querySelector`                                      |
| Debugger                     | DevTools (the identity stamp of §3.4 is the one missing piece) |

The validation DSL is the JS workaround for missing types; this library's fail-loud half is
compile-time. The late Vue adapter is the cautionary half of the lesson: a runtime that must grow an
adapter for each new framework loses to the platform.

## 5. The owner's behaviour ladder (2026-12-16)

Owner stance, recorded the day it was given: native (modern) web tags are **highly** preferred over
(custom) Web Components; if needed, Web Components are "not the worst thing to build on top of"; and
before going there, review whether Datastar and/or HTMX already do it in a more "HTML" way.

That turns "Web Components are off the table" into a ranking. For every client behaviour, in order:

0. **Native tag or CSS.** No transport, no script.
1. **The transport's own attributes.** `hx-*` on htmx pages, `data-*` on Datastar pages.
2. **Library singleton script.** The transport-neutral fallback that exists today.
3. **Light-DOM custom element** ([ADR-0037](../adr/0037-light-dom-web-components-module.md), draft).
   Only when 0 to 2 cannot express the behaviour. Shadow DOM stays rejected.

## 6. Transport-native review: do htmx or Datastar already do this in HTML?

Scope: the 29 local-behaviour scripts, with carriage and activation first. Attribute names and
modifiers are read from the pinned bundles; the forms marked **proven** ran in a headless-Chromium
probe (Datastar 1.0.4, `datastar.js` sha256 `727844ad`; htmx 2.0.11 from `layout/static`); every
other form is a desk reading.

### 6.1 Carriage and activation

| Question                             | htmx 2.0.11 (`layout/static/htmx.min.js`)                                                                                                                                                                                                  | Datastar 1.0.4 (`go-datastar/static` v0.8.0)                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| How does behaviour reach the page?   | Inline `<script>` in the fragment. Core re-creates and runs `<script>` in swapped content (`allowScriptTags`, on by default); it copies every attribute, so a server-stamped nonce survives (**proven** under a nonce CSP).                | Attributes. `<script>` in a patch is inserted and never executes (`docs/datastar-runtime-facts.md` §"Fragments carry no executable scripts").                                                                                                                                                                                                                                                                                                                             |
| Arrival signal                       | `htmx:load` on each inserted top-level element and once on `<body>` at init (**proven**); `htmx:afterSettle` after a swap; `hx-trigger="load"` for arrival-as-request, swapped-in content included (htmx docs and source).                 | The runtime's own `MutationObserver` activates `data-*` on any element at any time; `data-init` runs an expression on arrival.                                                                                                                                                                                                                                                                                                                                            |
| Local behaviour without a round-trip | None that is CSP-safe: the bundle compiles `hx-on:*` with `new Function("event", code)`, so it needs `'unsafe-eval'`; `'unsafe-hashes'` covers native inline handlers only. `htmx.config.allowEval` off disables it.                       | `data-on:<any DOM event>` per element, `data-class`, `data-attr`, `data-style`, `data-text`, `data-show`, `data-ref`, `data-signals`, `data-computed`, `data-effect`.                                                                                                                                                                                                                                                                                                     |
| Teardown                             | Delegated listeners need none; per-element listeners die with the element.                                                                                                                                                                 | Each attribute plugin returns a cleanup the runtime calls on removal (the `on` plugin removes its listener).                                                                                                                                                                                                                                                                                                                                                              |
| Decoded `data-on` modifiers          | n/a                                                                                                                                                                                                                                        | `capture`, `passive`, `once`, `outside`, `window`, `document`, `prevent`, `stop`, `delay`, `debounce` (`leading`, `notrailing`), `throttle` (`noleading`, `trailing`), `viewtransition`.                                                                                                                                                                                                                                                                                  |
| Cost                                 | Scripts ride with markup, as this library already does. Never switch on `htmx.config.inlineScriptNonce`: it stamps the page nonce on every script in every response (**proven**), which opens a nonce CSP to whatever a response reflects. | Expressions are JS: `'unsafe-eval'` by default, the opt-in `data-nonce` CSP mode otherwise (**proven** without `'unsafe-eval'`). An unknown plugin name is dropped **silently** (`data-on-click` is inert). In an expression the element is `el`; `$el` names a signal and fails at run time. An expression that throws during the initial walk leaves every later element and every later patch unactivated; inside a patch the damage stays in that patch (**proven**). |
| Registered plugins at this pin       | n/a                                                                                                                                                                                                                                        | `on`, `on-intersect`, `on-interval`, `on-signal-patch`, `init`, `signals`, `json-signals`, `computed`, `effect`, `class`, `attr`, `style`, `text`, `show`, `bind`, `ref`, `indicator`, `ignore`; actions `setAll`, `toggleAll`, `peek`.                                                                                                                                                                                                                                   |

Reading: this library's carriage is the htmx-native one. Under Datastar it is the non-native one:
the library speaks Datastar's attribute language for fetch exchanges (`wire`, ADR-0036) but not for
local behaviour. So of the two transports, Datastar already has the "more HTML" way, and it carries
the ComponentJS spool for free (runtime-managed cleanup). htmx has it only as server round-trips.
Official htmx extensions are separate scripts the library does not ship (htmx.org and the
`htmx-extensions` repository, checked 2026-12-16): `response-targets`, `head-support`, `path-params`,
`multi-swap`, `class-tools`, `remove-me`, `loading-states`, `method-override`, `idiomorph` (the
`hx-swap="morph"` strategy), `morphdom-swap`, `alpine-morph`. Only `class-tools` and `remove-me` touch
local behaviour, both on timers, so none changes the reading.

### 6.2 Per-behaviour map

`yes` = a form exists today; `proven` = the attribute form ran in the browser probe (a stand-in
stands in for the page-level helper); `candidate` = looks expressible, not probed; `none` = nothing
found. Rows group scripts by behaviour.

| Behaviour (singleton flag)                                                                                                             | Native tag or CSS                                                                                                 | htmx core                                                                               | Datastar 1.0.4                                                                                                                                                                                                                                                                                                                           | Reading                                        |
| -------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------- |
| Dismiss (`tcDismissAttached`, `utils/utils.go:109`)                                                                                    | none                                                                                                              | none                                                                                    | proven: `data-on:click="el.closest('[role=alert]').remove()"`                                                                                                                                                                                                                                                                            | Datastar attribute                             |
| Image fallback (`tcImageFallbackAttached`, `display/shared.go:225`)                                                                    | none (inline `onerror` is blocked by CSP)                                                                         | none                                                                                    | proven with a race: `data-on:error__once` sets the fallback `src`; an `error` raised before the runtime is ready (8 ms against 104 ms in the probe) is missed, so add a `data-init` check of `el.complete` and `el.naturalWidth`                                                                                                         | cheapest Datastar pilot                        |
| Carousel (`tcCarouselAttached`, `display/carousel_go.go:10`)                                                                           | scroll-snap already does the swipe; arrows and dots need JS in `docs/browser-support.md`                          | none                                                                                    | proven in part: `data-on:scroll__debounce` with `Math.round(el.scrollLeft / el.offsetWidth)` and `data-class` on the dots (synthetic scroll event in the probe; a REAL native scroll now drives the same expression in `visualtest/datastar_behaviour_e2e_test.go`); arrows and keys are candidates                                      | neutral script stays; attributes later         |
| Relative time (`tcRelativeTimeAttached`, `display/shared.go:250`)                                                                      | none                                                                                                              | server owns it: `htmx.PolledRegion` re-renders the `<time>` fragment                    | proven: `data-init` plus `data-on-interval__duration` calling a page-level formatter (a stand-in; `Intl.RelativeTimeFormat` itself is now proven inside an expression — ds-intl.html)                                                                                                                                                    | htmx has the HTML way                          |
| Clickable row and htmx tile (`display/shared.go:284`, `:322`)                                                                          | stretched link, already a documented variation with stated costs (`docs/recipes/accessible-clickable-rows.md:59`) | n/a                                                                                     | stays script: navigation as an expression would need `window.location.href`, which the library bans in keyboard code; the native `<a>` path ranks first                                                                                                                                                                                  | native first: a real `<a>` or `<button>`       |
| Overlay trigger (`tcOverlayTriggerAttached`, `display/shared.go:110`)                                                                  | `commandfor` + `command="show-modal"` (TODO #473)                                                                 | none                                                                                    | proven: `data-on:click` calling `showModal()` opens and `el.closest('dialog').close()` closes (ds-modal.html)                                                                                                                                                                                                                            | native, already planned                        |
| Popover position and tooltip clamp (`display/shared.go:341`)                                                                           | CSS Anchor Positioning (`docs/research/popover-api.md`); the code comment names it the long-term fix              | n/a                                                                                     | n/a                                                                                                                                                                                                                                                                                                                                      | native, already the stated plan                |
| Tooltip `aria-describedby` sync (`display/shared.go:437`); validity bridge (`forms/form.templ:266`)                                    | none: ARIA state has no CSS or HTML twin                                                                          | none                                                                                    | tooltip sync proven: `data-init="__syncAria(el)"` on an arrived element; validity bridge proven with the clear-first idiom: `data-on:blur__capture` fires on a dispatched blur and `setCustomValidity('')` must run before re-evaluating — the naive `setCustomValidity(validity.valid ? '' : msg)` one-liner latches (ds-validity.html) | script stays as the neutral path               |
| Tabs (`tcTabsAttached`, `display/tabs.templ:209`)                                                                                      | none for the ARIA tabs pattern                                                                                    | tabs as links plus `hx-get`, `hx-target`, `hx-push-url` (no link mode today)            | proven: `data-on:click` setting a signal, `data-attr:aria-selected`, `data-show`                                                                                                                                                                                                                                                         | htmx has the HTML way if a link mode is wanted |
| Mobile menu (`tcMobileMenuAttached`, `navigation/mobile_menu.templ:69`)                                                                | Popover API (`docs/research/modern-browser-capabilities.md:138`); focus handling is the open question (TODO #489) | none                                                                                    | candidate: `data-on:click` plus `data-show` (the toggle is the proven class-toggle shape; Escape handling still needs the script)                                                                                                                                                                                                        | native candidate                               |
| Filter lists: palette, combobox, search rows (`display/command_palette.go`, `forms/combobox.templ:136`, `utils/search_matcher.go:100`) | none                                                                                                              | server search: `hx-get` with `input changed delay:` and `hx-sync` (SearchBox does this) | proven: `data-on:input` plus `data-show` calling a page-level matcher with a signal argument (a stand-in for `tcSearch`); the debounce modifier is proven — `data-on:input__debounce.150ms` collapses two events 50 ms apart into one firing (ds-debounce.html)                                                                          | both transports have a way                     |
| Copy (`tcCopyAttached`, `display/shared.go:175`)                                                                                       | none: no declarative clipboard                                                                                    | none                                                                                    | candidate proven to the harness limit: `navigator.clipboard.writeText` settles and the rejection branch sets the signal ("err:NotAllowedError" in headless — a permission denial, not an expression limit); the free runtime has no clipboard action (Pro)                                                                               | script stays                                   |
| Theme toggle (`tcThemeToggleAttached`, `layout/theme.templ:81`)                                                                        | none for the pre-paint script                                                                                     | theme from a cookie, toggled by `hx-post` (a different model)                           | proven: `data-on:click` plus `data-class:dark` on `<body>`; persistence needs Pro `data-persist`                                                                                                                                                                                                                                         | script stays                                   |
| Dirty guard (`tcDirtyGuardAttached`)                                                                                                   | none: `beforeunload` has no declarative form                                                                      | none                                                                                    | none                                                                                                                                                                                                                                                                                                                                     | script stays                                   |
| Kanban drag-and-drop (`tcKanbanAttached`, `display/kanban.go:151`)                                                                     | none                                                                                                              | none                                                                                    | the events are expressible; the pending register is a program                                                                                                                                                                                                                                                                            | script stays                                   |
| Busy cues (`tcPolledBusyAttached`, `tcLiveBusyAttached`)                                                                               | none                                                                                                              | `hx-indicator`, `hx-disabled-elt`                                                       | `data-indicator` sets a signal during the element's fetch; pair with `data-attr:aria-busy`                                                                                                                                                                                                                                               | listeners are already transport-native         |
| Transport error handling (`htmx/error_handling.templ`, `datastar/sse_error_handling.templ`)                                            | n/a                                                                                                               | native events                                                                           | native events                                                                                                                                                                                                                                                                                                                            | already native                                 |
| Remaining (context menu, menu key nav, lightbox, slider sync, tags input, collapsible persist, go back, ECharts dark bridge)           | go back is a plain link to a known URL                                                                            | tags input: the server owns the list (one POST per tag, fragment re-render)             | slider sync proven: `data-on:input` plus `data-text` on a signal; the `#ref` spelling failed to compile in `data-text`                                                                                                                                                                                                                   | the rest stay scripts                          |

### 6.3 Result

- **Nothing in the 29 scripts needs a custom element today.** Every behaviour sits on rung 0, 1 or
  2. A custom element becomes worth its cost only if the Datastar attribute dialect is rejected and a
  behaviour still needs per-element attach-and-teardown on arrival.
- **Five groups have a native-tag path**, three of them already planned: overlay trigger (TODO #473),
  popover position and tooltip clamp (anchor positioning), clickable row and tile (a real link),
  mobile menu (popover), go back (a link).
- **Five have an htmx path** as a server round-trip: relative time, tabs, search, tags input, busy
  cues.
- **About fourteen have a Datastar attribute form**, eleven with the core expression proven in the
  probe or the e2e suite: dismiss, image fallback, carousel dot sync (a real native scroll now
  drives the same expression in `visualtest/datastar_behaviour_e2e_test.go`), relative time
  (`Intl.RelativeTimeFormat` proven), tooltip aria sync, validity bridge (clear-first idiom), tabs,
  filter lists (debounce proven), theme class, slider sync, overlay trigger (`showModal()`).
  That is the rung that also closes the arrival gap of §3.1: the runtime activated attributes on an
  element inserted after it was ready (**proven**).
- **Five stay scripts** on every rung: copy, dirty guard, kanban, the theme pre-paint script, the
  validity bridge.
- **Cost of the Datastar dialect:** a second rendering of every local behaviour (the doubling
  ADR-0035 warns about), JS expressions in attributes (`'unsafe-eval'` or the `data-nonce` mode),
  silent dropping of unknown plugin names, and a throwing expression that stops activation for the
  rest of the page, so each attribute needs the pinned-bundle guards the `wire` dialect already has.

## 7. Follow-through candidates (not executed)

> **Status 2026-12-17** (plan:
> `docs/planning/2026-12-16_19-51_behaviour-ladder-follow-through-PARETO-PLAN.md`): items 1 and
> 4 are DONE, by one mechanism instead of the two sketched here.
> `utils.SingletonScriptComponent` is the writer: it owns the page guard, the nonce rules and
> ONE shared MutationObserver that replays registered rebinders over every subtree added to the
> page. Carousel, RelativeTime and Tooltip (aria sync) are migrated and dropped their
> `htmx:afterSettle`-only listeners; `internal/contract.TestSingletonScriptsArriveThroughTheWriter`
> and `TestHtmxSubscriptionRatchet` are the guards;
> `visualtest.TestLibraryCarouselArrivesThroughDatastarPatch` is the browser proof. That also
> settles item 2 for script-bearing components: no script-node re-activator and no nonce copying
> are needed, because an arrived fragment carries no executable script at all. Items 3, 5 and 6
> and the attribute-dialect pilots stay open and owner-gated
> (`docs/research/behaviour-ladder-decisions.md`).
>
> **Correction 2026-12-18.** "An arrived fragment carries no executable script at all" was wrong
> (the runtime re-creates every script that arrives; measured, `visualtest.TestDatastarFragmentScripts`).
> The conclusion stands for another reason: an arrived instance's own script is not a dependable
> binder (blocked without the nonce under the demo's nonce-only CSP, skipped behind the page guard
> on every later instance, run twice in the inner and outer modes), so the rebinder is the binding
> path, and it exists only after the singleton's script has run once on the page (an instance
> rendered with the page, or an arriving instance whose own script the CSP lets run). Current
> facts: `docs/datastar-runtime-facts.md`, "Scripts inside patches execute".

1. Make the three `htmx:afterSettle`-only arrival hooks transport-agnostic: capture-phase
   `scroll`/`scrollend` delegation for the carousel (no per-track binding), one shared observer or
   `data-init` hooks for relative time and tooltip aria. Guard: no script under `display/`,
   `forms/`, `navigation/` subscribes to an `htmx:` event.
2. Decide the Datastar first-arrival case: a page-level re-activator for arrived script nodes (what
   htmx does on swap; it must copy the server-stamped nonce and never add one, the
   `inlineScriptNonce` lesson), or the attribute dialect piloted on the two cheapest behaviours
   (image fallback and dismiss, both proven above).
3. Event convention `tc:<component>:<verb>`; delete or document `open-restore`
   (`display/command_palette.go:140`).
4. One singleton-script writer, plus its guard test.
5. Opt-in `data-tc-component` stamp (owner call).
6. Extend the e2e sleep guard to literal durations outside the named settle constants.
