# Transport Wiring Guide — one `wire.Action`, htmx & Datastar

`utils/wire` is a transport-agnostic wiring contract (ADR-0036, extended by
[ADR-0038](adr/0038-common-subset-extensions.md) with `ContentType` and
`DebounceMS`): you describe
a client-initiated hypermedia exchange **once**, and the package renders it as
the attribute dialect of the runtime your page loaded. It composes with every
component in this library, because every component spreads `BaseProps.Attrs`
— and `display.Button`, `navigation.LoadMore`, and `forms.Form` additionally
accept a `Wire` field directly.

## The model: two orthogonal axes

```
Component (templ, pure HTML)
  ├─ transport axis:   htmx (default) │ Datastar      ← wire.Action
  └─ element axis:     native element │ custom element ← consumer's choice
```

- **Transport** = which client runtime performs the exchange. Mutually
  exclusive per element, chosen per wiring.
- **Element model** = what hosts the markup. Orthogonal: both runtimes work
  inside native elements and inside light-DOM custom elements alike.
- Shadow DOM is not an option here at all (ADR-0033) — it cannot receive the
  consumer's Tailwind classes.

## Quick start

```go
import "github.com/larsartmann/templ-components/utils/wire"
```

Same props, either runtime — only the Transport differs:

```go
// htmx (Transport zero value resolves to htmx per ADR-0030)
@display.Button(display.ButtonProps{
    Text: "Load",
    Wire: &wire.Action{URL: "/api/fragment", Target: "#out"},
})

// Datastar
@display.Button(display.ButtonProps{
    Text: "Load",
    Wire: &wire.Action{Transport: wire.TransportDatastar, URL: "/api/fragment"},
})
```

Any component, even without a `Wire` field — spread the attributes yourself:

```go
@forms.Input(forms.InputProps{
    Name:  "email",
    Attrs: wire.Action{URL: "/api/validate", Event: wire.EventChange}.Attributes(),
})
```

### Zero values and validation

| Field            | Zero value behavior                                                                                                                                                                                                 |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Transport`      | `""` → htmx (library default)                                                                                                                                                                                       |
| `Method`         | `""` → GET — in both dialects (`hx-get` / `@get`). Mutations MUST set `Method` explicitly (`MethodPost`); an omitted Method silently turns a write into a read                                                      |
| `Event`          | `""` → htmx: attribute omitted (element defaults: click/submit/change); Datastar: `click`                                                                                                                           |
| `URL`            | `""` → renders nothing (inert)                                                                                                                                                                                      |
| `ContentType`    | `""` → Datastar signals as JSON (runtime default); `ContentTypeForm` serializes the enclosing form's fields; htmx ignores it                                                                                        |
| `Selector`       | `""` → renders nothing (closest form); a selector renders `{selector: '…'}` under Datastar ContentTypeForm ONLY — it picks which form serializes; it does NOT target patches (corrected 2026-10-02)                 |
| `Swap`           | `""` → renders nothing in either dialect (both default to inner); a `PatchMode` renders `hx-swap` under htmx; under Datastar it renders nothing — the mode is response-header driven                                |
| `Headers`        | `nil` → renders nothing; htmx renders `hx-headers` (key-sorted JSON); Datastar merges the same JSON into the ONE fetch options object (`headers:`)                                                                  |
| `Payload`        | `""` → renders nothing; htmx renders `hx-vals` (JSON object of params), Datastar renders the `payload:` option (raw body) — the two runtimes read the string DIFFERENTLY, author for your dialect                   |
| `SignalsFilter`  | `nil` → the runtime default: every signal except the ones whose path segment starts with an underscore (the rest of the cell was cut when a formatter split this row at a pipe inside its code; rebuilt 2026-12-22) |
| `OpenWhenHidden` | `false` → renders nothing (runtime per-method default: false for `@get`, true for writes); OPT-IN ONLY — `true` renders `openWhenHidden: true` under Datastar; htmx ignores it                                      |
| unknowns         | `TransportIsValid`/`MethodIsValid`/`EventIsValid`/`ContentTypeIsValid`/`PatchModeIsValid` exist; rendering falls back to defaults                                                                                   |

## Dialect mapping

| `wire.Action`                  | htmx rendering                             | Datastar rendering                                                                                      |
| ------------------------------ | ------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| `Method` + `URL`               | `hx-get="/api/fragment"`                   | `data-on:click="@get('/api/fragment')"`                                                                 |
| `Event: EventSubmit`           | `hx-trigger="submit"`                      | event key: `data-on:submit="…"`                                                                         |
| `Target: "#out"`               | `hx-target="#out"`                         | _not rendered_ — see below                                                                              |
| `Selector: "#out"`             | _not rendered_                             | `{selector: '#out'}` — only under `ContentTypeForm`: picks which form serializes; never targets patches |
| `Swap: PatchModeOuter`         | `hx-swap="outerHTML"`                      | _not rendered_ — the `Datastar-Mode` response header owns the mode (wire.Handler/PatchTarget)           |
| `ContentType: ContentTypeForm` | _not rendered_ (native form serialization) | `{contentType: 'form'}` appended — serializes the enclosing form                                        |
| `URL: ""`                      | nothing                                    | nothing                                                                                                 |

Datastar fetch options travel in **ONE object literal** — the runtime dispatcher
reads exactly one options argument, so `Selector` + `ContentTypeForm`
render as `@post('/x', {selector: '#out', contentType: 'form'})`.
Emitting them as separate objects (the pre-2026-10-02 shape) silently dropped
every option after the first.

### Why Target is htmx-only (the #1 FAQ)

The pinned Datastar v1.0.2 runtime (`go-datastar/static` v0.4.0) accepts **no
`target` option** on `@get`/`@post`/… — verified against the embedded bundle
(see `docs/datastar-runtime-facts.md`). Datastar targeting is response-driven:

1. **Non-SSE HTML responses**: the runtime reads `Datastar-Selector` and
   `Datastar-Mode` **response headers** and patches that region.
2. **SSE responses**: the `datastar-patch-elements` event datalines carry the
   selector/mode.
3. **No selector at all**: default `outer` mode matches the fragment root by
   its `id` — give the fragment root the target's id and nothing else is
   needed.

So the handler owns the target under Datastar. `wire` gives you the constants
to do that cleanly:

## One handler, both transports

The library packages the branching for you: wrap your fragment handler in
`wire.Handler` and it becomes a both-transports endpoint.

```go
mux.Handle("/api/fragment", wire.Handler(wire.PatchTarget{
    Selector: "#out",
    Mode:     wire.PatchModeInner, // zero value resolves to inner
}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    noStore(w)
    componentOr500(w, r, fragment(time.Now().Format("15:04:05")))
})))
```

`wire.Handler` inspects the request headers: a Datastar caller (marked by
`Datastar-Request`) receives `Datastar-Selector`/`Datastar-Mode` response
headers targeting the `PatchTarget` — Datastar decides where to patch from the
response. htmx and plain callers pass through untouched: htmx targets
client-side via `hx-target`, and a plain navigation just renders the fragment.
An empty `PatchTarget.Selector` degrades to Datastar's default id-matched
patching. `PatchTarget.UseViewTransitions` additionally stamps
`Datastar-Use-View-Transition: true` — the runtime reads it into the
`useViewTransition` patch dataline and wraps that patch in the browser's View
Transitions API (bundle-decoded from the pinned v0.6.1 bundle; the header is
the kebab-cased dataline name). It is patch-scoped — per request — the
deliberate contrast to htmx's global `htmx.ViewTransitions` flag. For custom
branching, the building blocks are exported too:

```go
if wire.IsDatastar(r) {
    w.Header().Set(wire.HeaderDatastarSelector, "#out")
    w.Header().Set(wire.HeaderDatastarMode, "inner")
}
```

| Constant                               | Direction | Meaning                                           |
| -------------------------------------- | --------- | ------------------------------------------------- |
| `wire.HeaderHXRequest`                 | request   | set by htmx on every AJAX request                 |
| `wire.HeaderDatastarRequest`           | request   | set by Datastar on every fetch action             |
| `wire.HeaderDatastarSelector`          | response  | names the patch region for non-SSE HTML responses |
| `wire.HeaderDatastarMode`              | response  | merge mode (`inner`, `outer`, …)                  |
| `wire.HeaderDatastarUseViewTransition` | response  | wraps the patch in the View Transitions API       |

The demo implements this end-to-end: `examples/demo/wire_demo.templ` renders
the same Action under both transports, `/api/wire/fragment` serves both, and
`examples/demo/wire_demo_test.go` pins the branching contract.

### Decoding form submissions: `wire.DecodeForm[T]`

Both dialects submit form-encoded data the same way, so the decoding side is
shared too. `wire.DecodeForm[T]` fills any struct from the request's POST
body or GET query parameters using `form:"name"` tags — the same field names
your wired component sends:

```go
type Move struct {
    Card   string `form:"card"`
    Column string `form:"column"`
    Index  int    `form:"index"`
}

move, err := wire.DecodeForm[Move](r)
```

Absent or empty fields keep their zero values; a malformed value fails with
an error naming the field; unsupported kinds fail with
`wire.ErrUnsupportedFormField`. Supported kinds: `string`, `int`, `int64`,
`bool` (HTML checkbox `"on"` counts as true). Domain rules — required fields,
ranges — stay with you. `display.ParseKanbanMove` is the in-repo example:
decode first, then apply the board's own validation.

A complete handler with error handling (the shape every demo endpoint uses):

```go
type Signup struct {
    Name  string `form:"name"`
    Email string `form:"email"`
    MarketingOK bool `form:"marketing"` // checkbox: "on" => true
}

mux.Handle("POST /signup", wire.Handler(wire.PatchTarget{
    Selector: "#signup-out",
    Mode:     wire.PatchModeInner,
}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    signup, err := wire.DecodeForm[Signup](r)
    if err != nil {
        http.Error(w, "invalid form body", http.StatusBadRequest)
        return
    }
    // Domain validation on the decoded struct — trims, required fields,
    // formats are yours; the decoder did the typing.
    ...
})))
```

The same call decodes GET query parameters (`wire.DecodeForm[Filter](r)` with
`form:"q"` reads `?q=…`) — body values take precedence when both exist, per
`http.Request.ParseForm` semantics.

## Busy, polling, and reveal signaling (research notes, 2026-09-04)

How the two runtimes communicate "work in progress" — verified against the
pinned bundles, so you don't have to:

- **htmx 2.0.11 (the self-hosted bundle here) sets no `aria-busy`.** The
  embedded bundle contains no aria attributes at all. Loading state is CSS:
  the `htmx-request` class on the requesting element plus
  `htmx-indicator`-style visibility rules. The `htmx` module's components
  (`LoadingButton`, `InlineLoadingOverlay` with `role="status"`,
  `LoadingIndicator`) are the accessible surface — use them, they announce.
- **Datastar signals busy through its engine.** `datastar.Indicator` wires a
  fetch-in-progress signal to any spinner, and `datastar.LiveRegion` emits
  `aria-busy` on its live region while streaming (its busy script).
- **Decision: docs, not a helper.** The signaling models (CSS classes vs
  signals) are too different for a common `wire` helper without inventing a
  third abstraction. Each transport module already ships the accessible
  component for its model.
- **Server-pushed live values without HTML** ride the Datastar signals
  channel instead of a wire action: the server streams
  `datastar-patch-signals` SSE events and `data-text` bindings re-render —
  recipe: `docs/recipes/datastar-signals-live-data.md` (wire-format claims
  bundle-verified; the library's request half stays `wire` per ADR-0036).

**Interval and intersect triggers are typed, first-class, and cross-dialect
(ADR-0043, shipped 2026-10-02).** The earlier research note ("stay out of the
contract for now") is superseded: `wire.Action.Interval` renders
`hx-trigger="every 10s"` ↔ `data-on-interval__duration.10s`, and
`wire.Action.Reveal` renders `revealed`/`intersect …` ↔
`data-on-intersect__…`. Durations are normalized for you — neither runtime's
parser understands `m`/`h` (both read them as milliseconds), so
`wire.NormalizedInterval` converts `2m` → `120s` before rendering; pass it
through for hand-built attributes too. The two sources compose: htmx merges
event + reveal + interval into one comma-separated `hx-trigger`, Datastar
renders one attribute per source, and a trigger-only Action (no `Event`)
never fires on click.

```go
// Poll a stats region every 10 seconds, either runtime:
@wire.Action{URL: "/api/stats", Interval: "10s"}.Attributes()

// Lazy-load more results when the button scrolls into view (fire once):
@wire.Action{URL: "/api/more", Reveal: &wire.Reveal{}}.Attributes()
```

**Form-submit parity, updated 2026-09-07.** `wire.EventSubmit` renders
`hx-trigger="submit"` / `data-on:submit` fine, and whole-**form** submission
is now symmetric: the pinned Datastar v1.0.3 runtime accepts
`{contentType: 'form'}` on fetch actions, which serializes the enclosing
form's fields (with an HTML5 validation gate, the submitter button's
name/value, and enctype-aware bodies — see
`docs/datastar-runtime-facts.md`). `wire.Action.ContentType` models that
option, and `forms.FormProps.Wire` applies it by default. What stays
asymmetric is **per-field value binding**: htmx includes the triggering
element's (or form's) fields natively, while a Datastar action with a static
URL needs bound signals
(`data-bind:value` + an interpolated expression like
`@get('/api/validate?value=' + encodeURIComponent($value || ''))`). The demo's
server-validation block (`/api/wire/validate`) shows both: the typed contract
under htmx, the `Attrs` escape hatch under Datastar.

## Dual-transport forms

`forms.Form` ships a `Wire` field (the TODO #153 survey candidate): the same
form submits under either runtime, with the form's fields — including the
CSRF hidden input — traveling in both dialects.

```go
@forms.Form(forms.FormProps{
    Method: forms.FormPost, // no-JS fallback
    Wire:   &wire.Action{Transport: wire.TransportDatastar, Method: wire.MethodPost, URL: "/api/save"},
}) {
    @forms.Input(forms.InputProps{Name: "email", Type: forms.InputEmail, Label: "Email"})
    @display.Button(display.ButtonProps{Text: "Save", Type: display.ButtonHTMLSubmit})
}
```

| Aspect             | htmx dialect                                                                        | Datastar dialect (`ContentTypeForm`, applied by Form)                                           |
| ------------------ | ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| Rendering          | `hx-post="/api/save" hx-trigger="submit"` (implicit trigger)                        | `data-on:submit="@post('/api/save', {contentType: 'form'})"`                                    |
| Field values       | native serialization (urlencoded; multipart with `enctype`)                         | same — FormData → urlencoded (or multipart with `enctype`)                                      |
| HTML5 validation   | `Validate: true` adds `hx-validate="true"`; `NoValidate: true` renders `novalidate` | automatic (`checkValidity` gate); `NoValidate: true` renders `novalidate`, which skips the gate |
| Submitter button   | name/value included                                                                 | name/value appended by the runtime                                                              |
| Response targeting | `Wire.Target` → `hx-target` (default swaps into the form)                           | response-driven (`wire.Handler`) — the client cannot target patches (corrected 2026-10-02)      |

The form-level defaults: an unspecified `Event` becomes `submit`, an
unspecified `ContentType` becomes `ContentTypeForm` (set `ContentTypeJSON`
explicitly to submit signals instead — then no form fields travel). `Method`
follows wire's zero-value contract (GET) — set `MethodPost` for mutating
submissions. The demo implements this end-to-end in
`examples/demo/wire_demo.templ` (`/api/wire/form`).

### Server-side validation round-trip

The #1 forms use case — submit → validate → inline errors — is proven
dual-transport in Chromium (`visualtest/wire_form_e2e_test.go`) and
documented as a copy-pasteable recipe:
**[`docs/recipes/server-side-validation.md`](recipes/server-side-validation.md)**.
The essentials: render the form INSIDE its swap region, wrap the handler in
`wire.Handler`, re-render the form with `ValidationSummary` + `Input.Error`
(values preserved) on invalid input, and answer **200 OK even for errors** —
htmx 2.0.11's default `responseHandling` does not swap 4xx/5xx, and the
pinned Datastar bundle dispatches a fetch error event at status >= 400
(both verified against the runtime bundles).

One timing note for test automation: htmx wires swapped-in nodes during its
~20ms settle phase; a client that clicks a freshly swapped submit button
inside that window falls through to a native submit. Humans cannot click
that fast — e2e drivers must wait for the swap to settle first.

### Patch targeting under Datastar: response-driven, no client option

There is NO client-side targeting under Datastar (corrected 2026-10-02;
browser-proven — the earlier "`{selector}` overrides the header" claim was a
static-decode misread): the runtime builds patch target and mode
EXCLUSIVELY from the `Datastar-Selector` / `Datastar-Mode` response
headers (or SSE datalines), and a header-less response still patches by
id-match when the fragment root carries the target's `id` (outer default).
`wire.Action.Selector` therefore renders only under `ContentTypeForm`,
where it picks which form serializes — for patch targeting use
`wire.Handler(PatchTarget)` server-side (ADR-0036, unchanged;
[ADR-0038](adr/0038-common-subset-extensions.md) Correction section).

### Swap / merge mode: `Wire.Swap` (htmx client-side) + `PatchTarget.Mode` (Datastar server-side)

`wire.Action.Swap` describes how the response is merged into the target region.
It reuses the server-side `PatchMode` enum — the SAME type as
`wire.PatchTarget.Mode` — but its effect is transport-asymmetric like
`Target`: under htmx it renders `hx-swap` client-side; under Datastar it
renders NOTHING — the runtime reads the merge mode exclusively from the
`Datastar-Mode` response header, so `wire.Handler(PatchTarget.Mode)` owns
it. The zero value renders nothing in either dialect, because htmx's
default swap and `wire.Handler`'s default mode are both "inner".

```templ
// htmx → hx-swap="outerHTML"
@display.Button(display.ButtonProps{
    Text: "Replace",
    Wire: &wire.Action{URL: "/api/fragment", Target: "#out", Swap: wire.PatchModeOuter},
})

// Datastar → mode owned by the handler:
//   wire.Handler(wire.PatchTarget{Selector: "#out", Mode: wire.PatchModeOuter}, ...)
@display.Button(display.ButtonProps{
    Text: "Replace",
    Wire: &wire.Action{Transport: wire.TransportDatastar, URL: "/api/fragment"},
})
```

Mode mapping (see `docs/datastar-runtime-facts.md` for the bundle evidence):

| `PatchMode` | htmx `hx-swap` | Datastar `{mode}` |
| ----------- | -------------- | ----------------- |
| `Inner`     | `innerHTML`    | `inner`           |
| `Outer`     | `outerHTML`    | `outer`           |
| `Before`    | `beforebegin`  | `before`          |
| `Prepend`   | `afterbegin`   | `prepend`         |
| `Append`    | `beforeend`    | `append`          |
| `After`     | `afterend`     | `after`           |
| `Remove`    | `delete`       | `remove`          |
| `Replace`   | `outerHTML`*   | `replace`         |

\* `replace` is Datastar-only (a morphing `replaceWith`); htmx gets the closest
style. Dialect-only swap MODIFIERS (`settle:0s`, Datastar `namespace`) are not
modeled — components that need them (e.g. the Calendar MonthNav arrows, whose
`settle:0s` keeps rapid arrow clicks from landing in htmx's re-bind window) keep
the raw attribute. Under Datastar, every mode except `outer`/`replace` requires a
selector (the runtime throws otherwise) — set `Wire.Selector` or rely on
`wire.Handler`'s `Datastar-Selector` response header.

### Auto-submit filter components (FilterInput, FilterDropdown)

`forms.FilterInput` (debounced search) and `FilterDropdown.Wire`
(dual-transport select) share one design decision, made here in writing:
**when the component is wired, it wraps its field in a GET form rather than
binding Datastar signals.** The wrapper form wins because:

1. The pinned bundle's `contentType: 'form'` path serializes
   `closest("form")` — without an enclosing form a standalone field cannot
   use form encoding, and the signals default would force servers to parse
   `?datastar=<json>` instead of a clean `?q=<value>`.
2. htmx includes the closest form's values for free, so multi-field filter
   bars serialize all controls under both transports with zero extra
   attributes (the same job `HxInclude` does by hand).
3. The no-JS fallback is a plain GET form — `FilterInput` submits natively
   on Enter; `FilterDropdown` renders a `<noscript>` Apply button.

The alternative (binding the value to a signal and string-building the URL
in the expression) was rejected: expression-concatenated URLs are an
injection surface and cannot be validated as complete literals.

### Busy state on wired submits

Perceived performance: acknowledge the submit instantly. Each runtime has a
native busy mechanism; both compose with `wire` because busy styling is
orthogonal to the wiring attributes.

- **htmx** — wrap `htmx.LoadingButton(defaultText, loadingText, spinner)` in
  the button element that carries the `hx-*` attributes. While the request
  runs, htmx puts `.htmx-request` on that element, hiding the default label
  (`[.htmx-request_&]:hidden`) and revealing the loading label + spinner
  (`.htmx-indicator`). The wired `forms.Form` case is the same: the form
  carries `.htmx-request`, so a `LoadingButton` inside the form reacts
  automatically.
- **Datastar** — set an indicator signal on the trigger and toggle it
  elsewhere: `data-indicator:saving` on the wired `display.Button` (via
  `BaseProps.Attrs` — it composes with `Wire`), plus
  `@datastar.Indicator(datastar.IndicatorProps{Signal: "saving"})` anywhere
  on the page. The Indicator renders `role="status" aria-live="polite"`, so
  screen readers announce the busy state.

Both patterns are live in the demo's "Busy state" card (the endpoint sleeps
800ms so the state is visible): `examples/demo/wire_demo.templ`.

### GET search forms

Search-as-a-GET needs no special API: `forms.Form` with
`Method: forms.FormGet` and a wired submit. Under htmx the fields ride the
query string natively; under Datastar a GET fetch with
`contentType: 'form'` carries the fields as **query parameters too**
(bundle-verified) — identical URLs, one endpoint:

```templ
@forms.Form(forms.FormProps{
	Method: forms.FormGet,
	Action: "/search", // no-JS fallback
	Wire:   &wire.Action{Method: wire.MethodGet, URL: "/api/wire/search", Target: "#results"},
}) {
	@forms.Input(forms.InputProps{Name: "q", Type: forms.InputSearch, Label: "Search"})
	@display.Button(display.ButtonProps{Text: "Search", Type: display.ButtonHTMLSubmit})
}
```

Both runtimes produce `/api/wire/search?q=<value>` — pinned by the demo's
"GET search form" card and its tests (`TestWireSearchEndpoint`,
`TestWireDemoUploadAndSearchCards`). File uploads follow the same
form-encoding path with multipart — see
**[`docs/recipes/file-upload.md`](recipes/file-upload.md)**.

## Month navigation (Calendar MonthNav)

`forms.Calendar` navigates months without a page load via
`CalendarProps.MonthNav` — a `wire.Action` whose URL carries
`{year}`/`{month}` placeholders. The component clones the action per arrow
(never mutating yours), substitutes the prev/next target month — including
the December→January year wrap — and renders the dialect attributes on the
anchor. The arrows ALWAYS carry an `href`: your `HrefPrev`/`HrefNext` when
set, otherwise the substituted MonthNav URL itself (progressive enhancement:
without JS the arrow navigates to the same endpoint the runtime patches;
with JS, htmx intercepts the click and Datastar's `__prevent` modifier
cancels the navigation).

```templ
@forms.Calendar(forms.CalendarProps{
	BaseProps: utils.BaseProps{ID: "cal"},
	Year:      2026,
	Month:     time.July,
	MonthNav: &wire.Action{
		URL:    "/api/calendar?year={year}&month={month}",
		Target: "#cal", // htmx-only; Datastar targeting is response-driven
	},
})
```

The endpoint re-renders the WHOLE calendar and decodes the query with
`wire.DecodeForm[T]`:

```go
type calendarQuery struct {
	Year  int `form:"year"`
	Month int `form:"month"`
}

mux.Handle("GET /api/calendar", wire.Handler(wire.PatchTarget{
	Selector: "#cal",
	Mode:     wire.PatchModeOuter, // match the htmx outerHTML self-swap
}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	query, err := wire.DecodeForm[calendarQuery](r)
	if err != nil { /* 400 */ }

	forms.Calendar(calendarProps(query.Year, time.Month(query.Month))).Render(r.Context(), w)
})))
```

Two hard-won details (browser-proven, `visualtest/calendar_nav_e2e_test.go`):

- **The htmx arrows self-swap with `outerHTML settle:0s`.** htmx processes
  swapped-in elements in its settle phase, ~20ms after insertion by default.
  Month arrows are clicked in quick bursts, and a click landing inside that
  window hits an anchor with no listener bound — it silently no-ops.
  `settle:0s` runs the processing in the same JS task as the swap, closing
  the window entirely. Any component that re-renders its own triggers should
  do the same.
- **`Target` must point at the calendar's own id** (`props.ID` — which the
  component now actually renders on its root; it used to be dropped
  silently). Without it the outerHTML self-swap replaces the wrong node.
  Under Datastar the same effect comes from `wire.Handler`'s
  `PatchTarget{Selector, PatchModeOuter}` response headers.
- **An aria-labelled arrow without `href` is an accessibility violation —
  and a Datastar anchor with `href` double-fires without `__prevent`**
  (both found 2026-09-14, by the demo axe sweep + bundle decoding). An
  `<a>` with no href carries no implicit role, so `aria-label="Previous
  month"` on it is `aria-prohibited-attr` (axe serious). The component
  therefore synthesizes the href from the MonthNav URL (see above) and sets
  `wire.Action.PreventDefault` on its clone: the Datastar runtime
  auto-preventDefaults only form+submit, so a wired anchor would otherwise
  patch AND navigate. NavLink applies the same clone-plus-prevent to its
  `Wire` action. Any component wiring an anchor should follow this pattern.

## Dual-transport kanban board

`display.KanbanBoard` is the move-heavy extreme of the same idea: cards
move between columns under either runtime, and the component — not the
consumer — owns the plumbing. Every move (HTML5 drag-and-drop OR the
per-card "move to previous/next column" keyboard buttons) fills three
hidden inputs (`card`, `column`, `index`) in a hidden form and calls
`requestSubmit()`; the `Wire` attributes on that form do the rest.

```go
@display.KanbanBoard(display.KanbanBoardProps{
    Columns: []display.KanbanColumn{
        {ID: "todo", Title: "To do", Cards: []display.KanbanCard{{ID: "c1", Title: "Write docs"}}},
        {ID: "done", Title: "Done"},
    },
    Wire: &wire.Action{URL: "/api/kanban/move"},
})
```

The component applies the form defaults itself (POST, `submit`, form
encoding) and, under htmx, self-targets its own id with
`hx-swap="outerHTML"` — so the documented response is always "the freshly
rendered board element":

```go
mux.Handle("POST /api/kanban/move", wire.Handler(wire.PatchTarget{
    Selector: "#<board id>",       // matches the htmx hx-target
    Mode:     wire.PatchModeOuter, // matches the htmx hx-swap
}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    move, err := display.ParseKanbanMove(r) // card, column, index (0 = top)
    if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
    applyMove(move)                          // your persistence
    render(w, r, board())                    // re-render the SAME board id
})))
```

Facts worth knowing:

- **Card/column IDs are consumer-owned and must be stable** across
  re-renders — they ARE the move contract. Cards or columns without an ID
  render fine but do not participate in moves.
- **Insertion index is 0-based, 0 = top.** The drag script computes it from
  the pointer position between cards and adjusts for the dragged card's own
  removal when reordering within a column; the keyboard buttons append to
  the end of the adjacent column. A no-op drop (same position) never fires
  a request.
- **Without `Wire` (or with an empty URL) the board is a read-only view** —
  no drag handles, no buttons, no script.
- **Browser-proven**: `visualtest/kanban_e2e_test.go` clicks the keyboard
  buttons AND dispatches synthetic drag events under both real runtimes
  against one `wire.Handler` endpoint set.
- **Multi-board pages are safe**: a drop whose dragged card lives on a
  DIFFERENT board is ignored — `dragover` does not claim the drop and
  `drop` returns early, so no request is ever submitted. Each wired board
  owns its cards; cross-board moves are a consumer composition (two
  boards, two handlers), not a component feature. Proven by
  `TestKanbanE2ECrossBoardDropIgnored`.
- **Screen-reader confirmation**: every submitted move announces
  "Moving X to Y." immediately and "Moved X to Y." once the re-rendered
  board lands. The completion uses a swap-agnostic poll (the re-rendered
  live region arrives empty) so it works under htmx's outerHTML
  replacement AND Datastar's in-place outer patches. Proven by
  `TestKanbanE2EAnnouncesMove`.
- **Optimistic moves with an honest pending register (ADR-0041)**: the
  card moves in the DOM the moment a move is submitted - before the
  request resolves - and wears `tc-kanban-pending` (dim + reduced-motion-safe
  spinner ring) with `aria-busy="true"` until the server's re-render
  replaces the board. The target column's "No cards" placeholder hides and
  both columns' count badges (`data-tc-kanban-count`) and `aria-label` values
  sync optimistically, so the board reads consistently during the flight.
  A failed move (4xx/5xx, network error) reverts: the card snaps back to
  its exact original position, counts/aria-labels are recomputed from the
  DOM, the card flashes `tc-kanban-move-failed` for 4s, and an sr-only
  `role="alert"` region announces the revert. Success clears via htmx's
  `htmx:afterRequest` (`successful === true`), Datastar's
  `datastar-fetch` `finished` lifecycle type, and the swap poll - three
  independent signals, so pending can never stick. Proven by
  `TestKanbanE2EPendingStateBothTransports` and
  `TestKanbanE2EFailureRevertsBothTransports`.
- **Touch devices**: the hover-revealed keyboard move buttons stay visible
  under `pointer: coarse` (an intentionally unlayered CSS rule in
  `templates/custom.css` beats Tailwind v4's utilities layer in the
  cascade) — they are the touch and keyboard path. Native drag-and-drop
  needs a pointer device; a polyfilled touch-drag story is a documented
  non-goal (the dependency budget is closed).
- **Interplay with `htmx.GlobalErrorHandling`**: if you render the global
  error handler on the same page as a wired kanban board, both listen to
  `htmx:responseError` / `htmx:sendError` on `document` — by design, and
  the composition is safe, but know what each does:
  - **4xx**: the global handler does not retry (retry logic is gated to
    `>= 500` / network), it only toasts + updates the `tc-error-announcer`.
    The kanban listener reverts the board. Result: inline revert + a global
    toast describing the same failure.
  - **5xx / network**: the global handler ALSO schedules up to
    `MaxRetries` re-triggers of the move form (backoff
    `RetryDelayMS × attempt`). The kanban listener reverts on the FIRST
    failure signal, so the board is restored before the retry fires (delay
    > = 1s); a retried move that succeeds runs from clean, restored DOM and
    > pushes its own fresh pending entry. If retries exhaust, you get the
    > global toast AND an already-reverted board.
  - The revert path is guarded by the pending register, so extra failure
    events (retry attempts that fail again) no-op instead of
    double-reverting.

## Practical notes (audited 2026-09-07)

- **Button vs `Form.Wire`**: prefer `FormProps.Wire` (submit on the form).
  A `display.Button` with its own `Wire` inside a wired form double-fires —
  the button's click request AND the form's submit request. Keep buttons
  plain (`Type: display.ButtonHTMLSubmit`) inside wired forms; give a
  button its own `Wire` only when it acts alone (the busy-card demo).
- **Enter key**: in a wired form, Enter fires `submit` — the same event the
  wiring handles — so both runtimes intercept it (Datastar auto-preventDefaults
  form submits). In filter components (form wraps the input but the wiring
  rides `input`/`change` events), Enter still performs the no-JS full-page
  GET to `Action`; that is correct HATEOAS degradation, not a bug.
- **Rate limiting**: every wired request is an ordinary HTTP request — rate
  limit wired endpoints like any JSON endpoint. Debounced inputs
  (`DebounceMS`) reduce request volume but are a UX affordance, not abuse
  protection. The demo endpoints ship `noStore` + size caps
  (`http.MaxBytesReader`); production endpoints add auth + quotas.
- **CSP**: Datastar's expression evaluation classifies as eval — pages
  serving Datastar need `script-src 'unsafe-eval'` (see
  `docs/datastar-runtime-facts.md`); htmx needs no eval. All library JS is
  nonce-carried and CSP-safe either way.
- **Scripts in swapped content (htmx)**: htmx re-creates every `<script>` it
  swaps in, copying the element's own attributes — a script your handler
  stamps with the page nonce runs after the swap (proven on the pinned
  2.0.11 bundle). htmx queues an `htmx:load` event per inserted element (and
  once for `<body>` at init), so per-element init code hooks `htmx:load`;
  `hx-trigger="load"` on an element inside swapped content fires on arrival.
  Never set `htmx.config.inlineScriptNonce`: it stamps the page nonce onto
  every script in every response, including third-party content. See the
  CSP checklist in `docs/javascript-guide.md`.
- **Script-bearing components in arrived content (both transports):** an
  instance's own singleton script is not a reliable binder when it FIRST
  arrives in a patch. Both runtimes re-create a script that arrives (htmx on
  swap, Datastar on every patch, twice in its inner and outer modes), but
  under the demo's nonce-only CSP a fragment script without the nonce never
  runs, a page-guarded body skips itself on every instance after the first,
  and a Datastar patch fires no htmx event. Library singleton scripts are
  written through `utils.SingletonScriptComponent`: the script registers a
  rebinder, and one shared MutationObserver replays it over every subtree
  added to the page. The rebinder exists only after that script has run once
  on the page: an instance rendered with the page, or an arriving instance
  whose own script the CSP lets run. Carousel, RelativeTime (AutoRefresh), Tooltip and
  CommandPalette are on it (browser-proven:
  `visualtest/arrival_e2e_test.go`, `visualtest/command_palette_arrival_e2e_test.go`);
  the remaining scripts migrate under a ratchet
  (`internal/contract/singleton_script_test.go`). The measured table is
  `docs/datastar-runtime-facts.md`, "Scripts inside patches execute".
- **Nav links**: `NavLinkProps.Wire` wires an individual nav link — the
  anchor keeps its `href` as the no-JS fallback and patches a region instead
  of navigating (the component clones the action and sets
  `wire.Action.PreventDefault`, so the Datastar dialect renders
  `data-on:click__prevent` and never double-fires patch + navigation). The
  field rides `NavLinkProps`, so `Nav`, `SimpleNav`,
  `MobileMenu`, and `MobileNavLink` all inherit it. Consumer `Attrs` spread
  after the wire attributes and win on conflicts.
- **Combobox / TagsInput round-trip**: both render hidden inputs inside the
  component (Combobox: one mirrored input; TagsInput: one per value), so
  form encoding carries their values under both runtimes; both re-render
  from props (`Value` / `Values`) so server round-trips preserve state.
  Verified in the component tests — no extra wiring needed.
- **Calendar / DatePicker**: `Calendar` month navigation works both ways —
  plain links (`HrefPrev`/`HrefNext`/day hrefs, no-JS) or the `MonthNav`
  `wire.Action` for partial-page navigation (see "Month navigation" below).
  `DatePicker` remains a native `<input type="date">` with no wiring surface.

## Deliberate scope boundaries

`wire` covers only the dialects' common subset. Transport-specific machinery
stays in its module, where it already exists:

| Need                         | Use instead                                                                                                                                                                                                          |
| ---------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Polling / reveal / lazy load | `htmx.PolledRegion`, `navigation.LoadMore` (typed `Reveal` covers both dialects, ADR-0043)                                                                                                                           |
| Out-of-band swaps            | `htmx.SwapOOB`                                                                                                                                                                                                       |
| Confirm dialogs              | `htmx.ConfirmDelete` (`hx-confirm`) — htmx-ONLY: the pinned Datastar runtime ships no confirm machinery (bundle-verified 2026-10-03, zero confirm tokens in v0.6.1); Datastar callers own confirmation consumer-side |
| Loading indicators           | `htmx.InlineLoadingOverlay`, `datastar.Indicator`                                                                                                                                                                    |
| SSE streams / signals        | `datastar.LiveRegion`, `datastar.Get/Post/...` with retry options                                                                                                                                                    |
| View transitions             | `htmx.ViewTransitions` (global config); per-patch under Datastar via `PatchTarget.UseViewTransitions` (the `Datastar-Use-View-Transition` response header)                                                           |
| Focus after self-swaps       | `LoadMoreProps.FocusOnSwap` (autofocus; see below)                                                                                                                                                                   |

**Focus across swaps (M20/F093, browser-proven
`visualtest/focus_preservation_e2e_test.go`):** a self-replacing trigger
(LoadMore's outerHTML self-swap) REMOVES the focused element — without help,
focus drops to `<body>` and keyboard/screen-reader users lose their place.
The htmx runtime focuses swapped-in `[autofocus]` elements (verified in the
embedded 2.0.11 source), so `LoadMoreProps.FocusOnSwap` renders `autofocus`
on the button. Set it ONLY on the swap-RESPONSE render (the replacement
button) — an initial-page autofocus steals focus at document parse. Triggers
that are NOT themselves swapped (e.g. a SwapOOB trigger patching content
elsewhere) keep focus natively; the e2e pins both contracts. Datastar has no
autofocus handling in patched content — its focus/announcement story is the
`LiveRegion`.

If you need htmx trigger-engine power beyond a plain event (`hx-trigger="click
delay:1s"`, `from:`, `once:`), pass raw attributes via `Attrs` — that is the
designed escape hatch, not a wire gap.

## Web Components: the consumer-side recipe (ADR-0033 stands)

The library ships **no** custom elements — Shadow DOM would break Tailwind
theming, and the zero-JS identity is a feature (ADR-0033). But if _you_ want
custom elements in your app, light-DOM custom elements compose with
everything in this library with zero library changes:

```html
<tc-stat-card label="Requests" value="1,204" trend="up"></tc-stat-card>
```

```js
// CSP: serve from an external module or inline with a nonce.
class TcStatCard extends HTMLElement {
  static get observedAttributes() { return ["label", "value", "trend"]; }
  attributeChangedCallback() { this.#render(); }
  connectedCallback() { this.#render(); }
  #render() {
    // Light DOM: children and rendered markup stay in the document —
    // Tailwind classes apply, htmx swaps and Datastar patches inside work.
    this.innerHTML = `
      <div class="rounded-lg border p-4">
        <p class="text-sm text-gray-500">${this.getAttribute("label")}</p>
        <p class="text-2xl font-bold">${this.getAttribute("value")}</p>
      </div>`;
  }
}
customElements.define("tc-stat-card", TcStatCard);
```

Why this works when "Web Components" usually would not:

- **Light DOM, no `attachShadow`** — the element's content participates in the
  document stylesheet, so your compiled Tailwind (including `@theme` token
  overrides) styles it like any other markup.
- **htmx-compatible** — swaps into or out of the element's light-DOM children
  do not desync anything (there is no parallel shadow tree); `wire.Action`
  attributes on elements _inside_ the custom element fire normally.
- **Datastar-compatible** — the runtime observes `data-*` attributes in the
  whole document (including inside custom elements) via MutationObserver.

Constraints to respect (same list as ADR-0033, minus the ones light DOM fixes):

- You own the JS: custom elements upgrade via script, so these islands are
  never zero-JS. Serve the definition with a CSP nonce or as an external file.
- `innerHTML` from attribute strings is your responsibility — escape
  consumer-provided strings before interpolation.
- Anything needing styling isolation must not reach for Shadow DOM; use
  scoped class names or container queries (`@container`) instead.

If demand ever justifies a wrapper _module_ (ADR-0033's narrow exception), it
would look exactly like this recipe packaged as Go — light-DOM hosts only,
never Shadow DOM — and would need its own superseding ADR.

## Testing notes

- `utils/wire` ships table tests for every enum and dialect path, a render
  test through `templ.RenderAttributes` (proves `data-on:<event>` colon keys
  survive the attribute writer), invariant tests pinning the cross-dialect
  guarantees (empty URL inert, URL present in both dialects, no target under
  Datastar, no script emission), and a fuzz target (`FuzzAction`) asserting
  no panic and no empty-valued attributes on arbitrary input.
- Attribute values are HTML-entity encoded in source (`'` → `&#39;`) and
  decode back in the DOM — assert on the decoded meaning in DOM-level tests,
  or on the encoded form in string tests (see `TestActionAttributesRender`).
- Browser-level proof lives in `visualtest/wire_e2e_test.go`: real Chromium,
  both runtimes, one `wire.Handler` endpoint. Copy it when wiring new
  components.
- Migrating an existing htmx page? `docs/recipes/transport-migration.md` is
  the step-by-step recipe, including the what-does-NOT-migrate table.
