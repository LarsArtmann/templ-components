# ADR 0009: Accepted Code Duplication

## Status

Accepted. **Gate enforcement is BLOCKING since 2026-10-30** (TODO #295
promoted after two consecutive green advisory runs): the `clone-gate` CI job
installs art-dupl at the baseline-pinned rev and fails on any group outside
the baseline. The analyzer supply is RATIFIED as `scripts/pinned-art-dupl.sh`
(TODO #447) — local twin of the CI install, same rev, asserted in lockstep by
`scripts/check-dupl-pin.sh` (run in the Lint job + `ci-repro --lint`). The lane in `scripts/ci-repro.sh` is BLOCKING since 2026-12-16: it is the
pre-push mirror and logs
the binary version beside the baseline `recordedAt` (TODO #450). Re-record
ritual after a deliberate analyzer bump: triage new groups → update this ADR →
re-record with the SAME binary → update `PINNED_REV` + the CI install rev in
ONE commit.

## Context

The `templ-components` library is checked via `art-dupl --semantic`. After
systematic extraction passes (commits `4c2b00e`, `7671XXX`, and this session),
the following sub-templates were created to eliminate harmful duplication:

- `utils.DismissButton(bgClass, textClass)` — shared dismiss control for Alert + ErrorAlert
- `errorpage.errorBody(...)` — shared badge + title + message block
- `errorpage.errorHeader(...)` — shared flex-row icon + content header for ErrorDetail + ErrorPage
- `errorpage.goBackScript(nonce)` — shared history.back() JS for ErrorPage + NotFound404
- `errorpage.actionLinkBody(text)` — shared action link body (text + ArrowRight icon)
- `display.overlayPanel(...)` — shared panel body (merged into overlayShell)
- `display.overlayShell(...)` — now owns the complete overlay: shell + backdrop + panel + script
- `display.copyButtonContent(icon, label)` — shared icon + status span for CopyButton branches
- `display.definitionDetailContent(item)` — shared DetailComponent-or-Detail fallback
- `feedback.skeletonContainer(layoutClass, label)` — shared aria shell for SkeletonGroup + SkeletonCardGrid

Despite these extractions, `art-dupl` still reports clones at lower thresholds.
Each is examined below. The goal is **zero harmful duplication** — not zero
report lines.

## Accepted Production Clones

### 1. `display/card.templ:246-254` vs `errorpage/shared.templ:54-62` — flex-row icon + content (t=8)

`errorHeader` already consolidates ErrorDetail and ErrorPage into one template.
StatCard's `statCardInner` remains structurally similar because it uses:

- **`items-center`** (StatCard vertically centers icon vs. ErrorDetail's `items-start`)
- **`<dl class="min-w-0 flex-1">`** (semantic HTML — `statCardFigures` renders `<dt>`/`<dd>` pairs; cannot use `<div>`)
- **`flex h-12 w-12 ... bg-blue-50`** (hardcoded icon box vs. family-styled icon container)

An `IconRow` helper would need 8+ parameters (alignment, gap, icon container
class, icon body, content element tag, content class, content body) — more
indirection than the 8 duplicated lines justify.

**Why not lazy**: The extraction was attempted with `IconRow` in `utils/` and
rejected because the `<dl>` vs `<div>` semantic requirement and different
alignment made the call sites longer than the inline code.

### 2. `display/copy_button.templ:63-78` vs `:79-94` — `<a>` vs `<button>` (t=8)

Both branches must carry `data-tc-copy`, `data-tc-copy-label`, `id`, `class`,
`aria-label`, and `props.Attrs` directly on the interactive element — the
singleton copy script uses `closest('[data-tc-copy]')` on the document.

The `copyButtonContent(icon, label)` sub-template already factors out the
inner icon + status span. The outer attribute declarations must remain inline
because templ requires attributes on the element they decorate.

**Why not lazy**: Templ's DSL has no mechanism to push attributes from a
wrapper element onto a child `<a>` or `<button>`. This is a structural
constraint of the framework, not a missed extraction.

### 3. `errorpage/erroralert.templ:28-34` vs `errorpage/shared.templ:122-130` — badge row (t=7)

Both render `<div class="flex items-center gap-2">` + optional content +
`@familyBadge`. The "optional content" differs completely:

- ErrorAlert: an `<h3>` title with `style.Text` classes
- codeAndFamilyBadge: a `<code>` element with `style.AccentBG` + `style.AccentText`

Extracting a `badgeRow(leftContent, family, style)` template would add a third
template layer for a 1-line flex-row idiom (`flex items-center gap-2`).

**Why not lazy**: The duplicated portion is a single `<div class="flex items-center gap-2">`
line — the most common Tailwind flexbox one-liner. The content inside is
genuinely different (heading vs code element).

### 4. `display/table.templ:199-215` vs `navigation/breadcrumbs.templ:116-133` — for-loop (t=7)

Both iterate over a slice and render list items. Table renders `<tr>` → `<td>`
cells with a content/text fallback. Breadcrumbs renders `<li>` items with a
separator + link/span.

The shared pattern is `for i, item := range props.Items { <element>...</element> }`
— Go's only iteration syntax. The HTML elements, content logic, and CSS
classes are completely different.

**Why not lazy**: These are different HTML list structures (`<tbody>` vs `<ol>`)
serving different domains (data table vs navigation). They share Go's for-loop
syntax, not business logic.

### 5. `errorpage/notfound404.templ:62-70` vs `feedback/alert.templ:81-85` — icon + text (t=7)

NotFound404 renders a `<button data-tc-go-back>` with an icon + text span.
Alert's `inlineMessage` renders a `<div role="..." aria-live="polite">` with an
icon + text span.

The shared tokens are "element with attributes + child icon + child text span"
— the fundamental icon-with-label pattern used everywhere in UI design.

**Why not lazy**: The elements (`<button>` vs `<div>`), accessibility patterns
(`data-tc-go-back` vs `role`/`aria-live`), and purposes (navigation action vs
status announcement) are completely different.

### 6. `display/shared.templ:45-53` / `feedback/loading.templ:147-150` / `icons/icon.templ:23-26` — element with child component (t=6)

At t=6, art-dupl matches "HTML element with attributes + single child
component call". The three occurrences:

- shared.templ: `<button>` close button calling `@icons.Icon(icons.X, ...)`
- loading.templ: `<div>` skeleton wrapper calling `@skeletonBody(variant)`
- icon.templ: `<svg>` spinner wrapper calling `@svg.SpinnerSVG()`

These are different elements (button, div, svg) with different purposes (close
control, loading placeholder, animated spinner).

**Why not lazy**: This is the fundamental template composition primitive — an
element wrapping a child component. It cannot be extracted further without
inventing a generic "element with child" wrapper that takes the tag name as
a string, which would bypass templ's type safety.

### 7. `display/drawer.templ:16-29` vs `display/modal.templ:15-27` — overlay component signature (t=10)

Both compute `id := utils.EnsureID("drawer"|"modal", props.ID)` then call
`@overlayShell(overlayShellProps{...})` with the same field set
(`id, open, title, ariaLabel, kind, nonce, dialogClass, side, attrs`).
The bodies differ only in: (a) the EnsureID prefix string and (b) the
`dialogClass` Tailwind classes (Drawer adds `tc-drawer ... shadow-xl ...
overflow-y-auto`, Modal adds `tc-modal ... rounded-lg ... overflow-hidden`).

**Why not lazy**: Each overlay component must choose its own EnsureID prefix
("drawer" vs "modal") because the prefix is part of the auto-generated ID and
must be unique across components. Templ's DSL scopes variables per-component,
so the EnsureID call cannot be hoisted into a shared helper without leaking
the prefix as a parameter — which is exactly the situation we already have.
The `dialogClass` field is the only other differentiator and is already a
parameter. Any further extraction would either require passing the prefix as a
parameter (net-zero LOC savings) or split `overlayShell` into two
near-identical templates (worse duplication than the current 14 lines).

### 8. `layout/container.templ:39-55` vs `layout/stack.templ:19-31` — block container (t=10)

Both render a `<div>` with the standard `id/aria-label/attrs` attribute
pattern wrapped around `utils.Class(..., props.Class)`. The class composition
differs:

- Container: `"mx-auto w-full " + containerWidthClass(props.Width) + ternary(Pad, padClass, "")`
- Stack: `"flex flex-col" + stackGapClass(props.Gap)`

Plus `layout/split.templ:106-117` (`splitInner`) shares the same attribute
pattern.

**Why not lazy**: The `utils.Class` calls differ in arguments (3 different
class compositions). Extracting a `blockContainer(classFn)` wrapper would
require a closure parameter for class composition, which templ's call syntax
doesn't support for sub-templates. Inline is the idiomatic form for this
class-of-component.

### 9. `layout/base.templ:134-135` vs `:246-247` — locale fallback (t=2)

Both `Base` and `Minimal` call `{{ locale := resolveLocale(props.Locale) }}` to
default to "en" before rendering `<html lang={ locale }>`.

**Why not lazy**: Each templ component has its own Go scope — the locale
variable must be computed in each template's `{{ ... }}` block. The
`resolveLocale` helper already centralizes the fallback logic; only the
1-line assignment remains at each call site. This is the templ DSL's variable
scoping rule, not duplication of logic.

### 10. `navigation/nav_link.templ:89-90` vs `:97-98` — IsActive call (t=2)

Both `NavLink` and `MobileNavLink` compute `isActive := IsActive(props.Href, currentPath)`
before calling `@navLinkAnchor(props, isActive, navLinkClasses(isActive))` /
`mobileNavLinkClass(isActive)`.

**Why not lazy**: Each component must compute its own `isActive` because it
passes the value to a component-specific class builder (`navLinkClasses` vs
`mobileNavLinkClass`). Templ's variable scoping requires the assignment in
each component. The shared logic lives in `IsActive`; only the variable
binding is duplicated.

### 11. `forms/label.templ:69-72` vs `forms/toggle.templ:101-104` — FieldError call (t=4)

Both render `@FieldError(props.ID, props.Error)` followed by an
`if props.HelpText != ""` block.

**Why not lazy**: The `FieldError` template already short-circuits on empty
messages. The 1-line call is the entire deduped contract. Extracting a
`fieldFeedback(error, helpText, id)` sub-template would add a layer for what
is now a direct call plus a 3-line `if` block that differs in context
(label.templ has children between Label and FieldError; toggle.templ has the
toggle switch inside a `<label>`).

### 12. `errorpage/errorpage.templ:54-56` vs `errorpage/notfound404.templ:94-96` — goBackScript conditional (t=3)

Both conditionally render `@goBackScript(props.Nonce)` but the condition differs:

- ErrorPage: `if props.WayOut != "" && props.WayOutHref == ""`
- NotFound404: `if props.ShowGoBack`

**Why not lazy**: The conditions are different domain logic. Unifying them
would require either adding a `showGoBack` flag to ErrorPage (breaks existing
API) or always rendering the script (small but unnecessary byte cost).
The 1-line shared script call is already minimal.

### 13. `errorpage/shared.templ:117-120` vs `navigation/pagination.templ:125-126` — badge span (t=3)

The two occurrences are unrelated `<span>` elements:

- `familyBadge`: `<span class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium ...">`
- `paginationArrowIcon`: `<span class="sr-only">{ srText }</span>`

**Why not lazy**: Different elements with completely different purposes
(family-colored badge vs. screen-reader-only text). The shared token is the
opening `<span>` tag — unavoidable in any templ component.

### 14. `display/bar_chart.go:94-107` vs `display/heatmap.go:84-99` — chart max with override (t=5)

Both compute `chartMaxWithOverride(override, func() float64 { ... iterate data ... })`.

**Status**: Already extracted (this session). The remaining 5-token match is
the identical wrapper-call signature; the inner iteration differs (BarChart
iterates `bars`, Heatmap iterates `rows → cells`). No further extraction
possible without a generic iterator protocol.

### 15. `display/sparkline.go:55-78` vs `:82-123` — sparkline validation (t=10)

Both `sparklinePoints` and `sparklineAreaPath` start with the same validation
block and per-point coordinate calculation.

**Status**: Fully extracted. The 2026-09-22 first pass pulled the geometry
setup into `sparklineGeometry`; the evening pass moved the identical
per-point projection loop into `sparklinePointCoords`, consumed by both
`sparklinePoints` and `sparklineAreaPath`. This group no longer appears in
scans.

### 16. `charts/echarts/echarts.templ:9-13` vs `datastar/sdk_script.templ:13-15` — SDKScript signatures (t=5)

Both define `templ SDKScript(props SDKScriptProps)` rendering a single
`<script>` tag with `src`, `nonce`, and optional `id`/`attrs`.

**Why not lazy**: Different packages (`echarts` vs `datastar`) with different
`SDKScriptProps` types — they cannot import each other. The shared structure
is the templ SDK pattern (function + props + script tag) which is the
universal runtime-loader pattern, not duplicated logic.

### 17. `display/empty_state.templ:112-115` vs `examples/demo/layout_demo.templ:136-139` — centered div (t=4)

Both render a `<div class="...">` with centered text content. Classes differ
completely: `<div class="text-center py-8">` (empty state) vs
`<div class="rounded-md border border-gray-200 dark:border-gray-700 ...">`
(demo card).

**Why not lazy**: Different purposes (empty state placeholder vs demo card
container). The shared token is the opening `<div>` tag — unavoidable.

### 22. Capture-tool `-selftest` flag wiring (added 2026-09-23, backlog #305 residue)

`visualtest/tools/ogshot/main.go` vs `visualtest/tools/siteshots/main.go` —
the `-dist`/`-selftest` flag registration + `RequireChromium` →
`distserver.Selftest` → `browser.OK` sequence is line-for-line identical in
both mains. This is CLI-entry boilerplate in the same accepted class as the
tools' defer/flag chains (entries 18-20): the flags must register before
`flag.Parse()` in `main`, so a helper would need a flag-registering builder
API to save ~10 lines — more indirection than savings. The dist selftest
LOGIC itself IS extracted (`distserver.Selftest`); only the wiring repeats.

## Accepted Demo Clones

### 18. `examples/demo/datastar_demo.templ`, `display_demo.templ`, `feedback_demo.templ`, `forms_section.templ`, `htmx_demo.templ`, `navigation_demo.templ` — `@demoSection` and `@demoCodeSnippet` calls (t=20+ clones across 8 groups)

All demo files use `@demoSection("Title", "anchor")` and
`@demoCodeSnippet("Go",`...`)` to structure their UI. The titles, anchors,
and code snippets all differ — the shared token is the function call shape.

**Why not lazy**: These are demo-only constructs (the demo binary is excluded
from lint per `.golangci.yml`). Each demo page demonstrates a distinct
component; consolidating the section/snippet call shape would harm readability
of the demo source. ADR-0009 §7-9 already accepts this category.

### 19. `examples/demo/display_demo.templ:144-166` — Tabs demo pair (t=8)

Two consecutive `@demoSection("Tabs" / "Tabs (Pills variant)")` calls
showcasing the same component in different variants.

**Why not lazy**: Demo content (per ADR-0009 §7-9).

### 20. `examples/demo/navigation_demo.templ:56-60` — LoadMore demo pair (t=3)

Two consecutive `@demoSection("LoadMore" / "LoadMore (Infinite Scroll)")` calls.

**Why not lazy**: Demo content.

### 21. `<script nonce=...>` patterns across 7 files (t=5)

`errorpage/shared.templ:153-160`, `examples/demo/demo.templ:168-183`,
`examples/demo/icons_demo.templ:49-75`, `forms/combobox.templ:131-282`,
`htmx/error_handling.templ:51-179`, `layout/theme.templ:16-27`, `:51-83`.

All 7 occurrences are distinct scripts with distinct bodies; the shared token
is the opening `<script nonce=...>` tag.

**Why not lazy**: Per ADR-0009 §6 — different elements/purposes sharing the
fundamental inline-script CSP pattern. Scripts cannot share JS state across
files; the CSP nonce pattern is universal.

## Accepted twin pairs (added 2026-09-23, TODO #300)

Two clone shapes surfaced by the 2026-09-23 re-read were classified as
intentional twins (same structural shape, different domains — extraction
would couple unrelated packages):

- **datastar `SSEErrorHandlingConfig.normalize()` ↔ htmx `normalizeSwapStyle`**
  (`datastar/sse_error_handling.templ` vs `htmx/helpers.templ`). Both are
  "fold unknown/zero input to a safe default" helpers, but one applies config
  defaults and the other validates a typed enum against a allowlist. A shared
  helper would need generics + a lookup-table abstraction to save ~6 lines
  and would couple the two transport modules (they share NO code today by
  design — ADR-0030 keeps Datastar opt-in with zero transitive deps).
- **display `ListNote` (`listNoteMessage`/`listNoteShell`) ↔ navigation
  `EndOfList`** (`display/list_note_templ.go` vs
  `navigation/end_of_list_templ.go`). Both render a small status notice at
  the end of a list with a default message + consumer override. Extraction
  into a shared package is blocked by the module DAG (display and navigation
  are siblings; a new leaf would be over-modularization per ADR-0040), and
  the two differ in variant surface (ListNote has info/warn/error tones,
  EndOfList is a single neutral variant).

## 2026-09-22 Evening Pass — Five Further Extractions

A full re-read of the t=1/2/3 reports (complete summary lines present) found
five more harmful clones and extracted them:

- `display.sparklinePointCoords` — the x/y projection loop duplicated between
  `sparklinePoints` and `sparklineAreaPath`. Entry 15 below called the
  sparkline match "already extracted"; the per-point math itself is NOW
  shared too (single source of truth for the projection).
- `display.headingTag` — the 6-case TitleTag switch duplicated across Card,
  EmptyState, and CollapsibleSection. Templ has no dynamic element names, so
  the switch is the heading-level selection; it now lives in exactly one
  place (`display/shared.templ`).
- `display.chartSeriesGroup` + `chartSeriesRenderOpts` — the per-series SVG
  block (area fill, stroke path, dots) duplicated between LineChart and
  AreaChart. Stroke, dash, and dot rendering can no longer drift between the
  two chart types.
- `forms.calendarMonthNavLink` — the mirrored prev/next month-navigation
  anchors in `forms/calendar.templ` (href fallback + spread transport
  attributes + aria-label + chevron icon).
- `visualtest/internal/browser.ExecPath` +
  `visualtest/internal/distserver.Handler` — `chromePath()` was
  copy-pasted across three capture tools (ogshot, shots, siteshots) and the
  Firebase cleanUrls HTTP handler across two of them. The URL-resolution
  contract and the CHROMEDP_CHROME_PATH lookup now have one home each.

### Accepted residue: the `headingTag` call-shape pair

`display/card.templ` and `display/empty_state.templ` now both call
`@headingTag(props.TitleTag, <class>, props.Title)`; the two 2-line call
sites token-match. **Why not lazy**: the call sites must exist at each
component and differ in class composition (Card merges `TitleClass`,
EmptyState hardcodes its spacing). This is the extraction working as
intended, not duplication to remove.

## 2026-09-23 Pass — `iconTile` Extraction (website)

A fresh-eyes re-read of the t=3 report found the website's 44px accent
icon tile (`w-11 h-11 rounded-lg bg-accent-dim border border-border-accent
flex items-center justify-center text-accent` + `h-5 w-5` icon) copy-pasted
across three card grids: `sales.templ` (benefits), `sections.templ`
(FeatureGrid, UseCasesSection). The tile body is now a single sub-template,
`website/internal/pages.iconTile(icon, extraClass)`, with per-site spacing
and hover behavior passed as `extraClass`. The class literal can no longer
drift between the three grids.

### Accepted residue: the `iconTile` call-shape triple

The three call sites `@iconTile(x.Icon, "<extraClass>")` token-match as a
3-clone group. **Why not lazy**: same class as the `headingTag` call-shape
pair above — call sites must exist at each card and differ in `extraClass`
(spacing + hover classes). The extraction working as intended.

### Accepted residue: the `heroMetric` strip (`website/internal/pages/hero.templ:98-104`)

The hero renders four `@heroMetric(value, label)` calls separated by a
divider `<div class="w-px h-10 bg-border shrink-0"></div>`; the scanner's
sliding window reports the metric+divider pair twice (self-overlapping
ranges 98-102 / 100-104). **Why not lazy**: the metric-strip idiom — the
values come from four different `build.Stats` fields and the labels all
differ; a range loop with a conditional divider would add cleverness to
save ~3 lines of markup. Call-shape repetition, not shared logic.

### Accepted residue: card-grid skeleton + CTA button pair (`website/internal/pages/sections.templ`)

Two groups surfaced by the same re-read (the iconTile extraction
re-fragmented the file's clone boundaries):

- **FeatureGrid ↔ UseCasesSection section skeleton** (78-90 vs 192-204):
  both are `@sectionHeader` + grid + per-item iconTile card. Extraction
  would need 7+ parameters (3 header strings, grid class, unified item
  type, card class, tile class, title class, desc class) for a 9-line
  skeleton, and the two grids are intentionally different designs
  (spacious group-hover feature cards vs compact centered use-case cards).
  **Why not lazy**: more parameters than duplicated lines.
- **CTA primary/secondary button pair** (213-217 vs 217-221): the classic
  hero CTA idiom — two `<a>` buttons side by side differing in href, style
  variant, label, and icon. **Why not lazy**: idiomatic button pair, not
  shared logic.

Baseline re-recorded after this triage with the nix-installed art-dupl
0.7.0-81ce00b (hash-verified compatible: it matched all 122 pre-existing
baseline hashes before the re-record).

## 2026-09-23 Second Pass — Chart Shell + DefinitionGrid Extractions

A full t=2 re-read (35 actionable groups, complete HTML report) found two
more harmful clones and extracted them:

- `display.lineAreaChartSVG` + `resolveLineAreaChartInputs` +
  `chartDefault{Width,Height,EmptyMsg}` — LineChart and AreaChart duplicated
  their entire component body (~30 lines): per-chart copies of the SAME
  default constants (600/300/"No data" in both), the same zero-fold
  resolution block, and the same SVG shell (viewBox, a11y attrs, axes,
  series loop, legend, empty state). The defaults, the fold, and the shell
  now live in exactly one place each (`chart_geometry.go` /
  `chart_shared.templ`); each component is a resolve call + one shell call
  with its own `chartSeriesRenderOpts`. Goldens byte-identical.
- `display.definitionGridInner` — DefinitionGrid duplicated its whole grid
  div + item-card loop (~35 lines) between the ContainerAware and viewport
  branches; only the `@container` wrapper differed. The branches are now
  one shared sub-template call each. Goldens byte-identical.

### Accepted residue: the LineChart/AreaChart call-shape pair

`display/area_chart.templ` and `display/line_chart.templ` still token-match
on their remaining bodies: the `resolveLineAreaChartInputs` call, the
15-argument `computeChartRenderData` call, and the `lineAreaChartSVG` call.
**Why not lazy**: same class as the `headingTag` call-shape pair — the
argument lists must be spelled out per component because the props types
differ (AreaChartProps carries FillOpacity). Collapsing them would need a
16-parameter function or 15 interface getters, more code than the clone.
The logic is single-sourced; only the wiring repeats.

### Accepted after inspection (t=2 pass)

- **`<h1>` page-title classes** (page_header ↔ errorpage): matched on a
  shared prefix only; the literals differ (`mt-5`, `break-after-avoid`) and
  live in different modules. Per-context heading styles, not a constant.
- **`layout.Base` ↔ `layout.Minimal` head preamble** (base.templ:222-235 vs
  350-360): the shared lines are the universal HTML5 preamble (DOCTYPE,
  charset, viewport, title); Base and Minimal are intentionally different
  document shells. Not duplicated logic.
- **DefinitionList ↔ DefinitionGrid `<dt>` classes**: table-cell style
  (`whitespace-nowrap`) vs card style (`text-xs uppercase tracking-wide`).
  Different visual treatments by design; the grid side is now single-
  sourced inside `definitionGridInner` anyway.
- **`return true / default: return false` switch tails** (20 occurrences):
  the mandated per-enum `IsValid()` pattern (60+ enums) — each switch body
  is enum-specific; only the 2-statement tail is shared. Unextractable
  idiom, not a maintenance burden.
- **Bar chart vertical vs horizontal bar** (bar_chart.templ:81 vs 121):
  same bar concept on different axes (height vs width, different track
  classes); ~5 lines each, structural if-branch per orientation.
- Remaining t=2 groups are 4-token sliding-window pairs (meta-tag guards,
  `{ children... }` fallbacks, icon/text guard openings) — below the
  extraction floor, absorbed by the baseline.

## 2026-09-25 Pass — Test-Tooling Idiom Groups (5 new over the 121-group baseline)

Surfaced by `art-dupl check` after the v1.19.3 PolledRegion eager-fix session
added tests and capture-tool wiring. All five groups are Go test/tooling
idioms; none touch production component code, and none warranted extraction
beyond what already exists.

### Accepted: `testing.Short()` skip-guard pair

`layout/sri_net_test.go` (TestPinnedSRIMatchesCDN) vs `visualtest/demo.go`
(StartDemoServer) — the stdlib `-short` guard idiom
(`if testing.Short() { t.Skip(...) }`). The skip reason is per-test prose
(CDN SRI check vs demo e2e server), and a `skipIfShort(t)` helper would hide
that reason behind a call while saving only 3 universally recognized lines.

### Accepted: ephemeral loopback-listener pair

`visualtest/demo.go` (`reserveFreePort`) vs `visualtest/tools/siteshots/main.go`
(`serveDist`) — the stdlib `net.ListenConfig.Listen(ctx, "tcp", "127.0.0.1:0")`
ephemeral-port idiom. `reserveFreePort` already IS the shared helper inside
the visualtest module; the siteshots copy lives in a deliberately standalone
single-file CLI tool (`visualtest/tools/*` mains cannot import the test
module without a dependency inversion). Error handling differs by design
(`t.Fatalf` vs returned error).

### Accepted: `t.Helper()` marker-line pair

`utils/test_helpers.go` (RenderAll) vs `utils/wire/wire_test.go`
(renderAttributes) — the 1-line `t.Helper()` marker plus function preamble.
Pure stdlib-idiom noise: exactly the 1-line class the 2026-09-22 session
report predicted would be baselined rather than silenced via `--min-lines`
(raising min-lines would also hide real 2–3-line structural clones).

### Accepted: T/B render-helper twin pair

`utils/test_helpers.go` (`Render`, takes `t TestReporter`, returns the
trimmed string) vs `utils/benchmark_test.go` (`RenderToBuffer`, takes
`b *testing.B`, deliberately DISCARDS the result so the benchmark measures
rendering, not result retention). A shared `testing.TB` generic would erase
the return-for-assertion vs discard-for-measurement distinction that makes
each call site's intent readable.

### Accepted: capture-tool `main()` bootstrap pair

`visualtest/tools/ogshot/main.go` vs `visualtest/tools/siteshots/main.go` —
~20 lines of standalone-tool `main()`: per-tool flag declarations, Parse,
the `-selftest` gate, `run`/`log.Fatal`. The shared behavior is already
extracted into `visualtest/internal/browser` (ExecPath, RequireChromium, OK)
and `visualtest/internal/distserver`; what remains is each tool's own CLI
surface. Same class as entry 22 (capture-tool `-selftest` wiring).

## 2026-11-25 Pass — `templ.Component` Type-Reference Group (1 new; 145 → 137)

Surfaced by `art-dupl check` on master after the 2026-11-17→25 window
(v1.27.2 + the architecture-deepening era) grew the member count past
the grouping threshold. One new group of **85 single-line members**,
every one a `| templ.Component` type reference (interface-assertion and
signature declarations) across `charts/echarts/dark_mode_bridge.go`,
`display/*_test.go`, the visualtest wire e2e/visual pack tests, and
`website/internal/pages/highlight.go`. There is no shared logic to
extract: each line is the same type declaration at a deliberate call
site. Same intentional-similarity class as the test-idiom groups above.

The re-record also shed **9 stale hashes**: groups the 8-day window's
refactors dissolved (members changed or vanished), so the pinned
analyzer's current detection set is 137 groups — the new canonical
count. Recorded with the same pinned binary the CI lane installs
(`v0.9.1-…-93432fd` via `scripts/pinned-art-dupl.sh`); `check` verified
zero new groups immediately after.

## 2026-12-01 Pass — open-work merge (8 new; 137 → 143)

The integration of the legal-page recipes and the search pair onto master
surfaced 11 "new" groups. Three were real duplication and were removed
outright rather than accepted: the items-or-children slot rendered twice in
`display/search_results.templ` (the idle and results states now share one
tail), the four inline compact `<label>` blocks across `forms`
(`filter_dropdown`, `filter_input`, `search_input` now call one
`compactLabel` sub-template), and the duplicated nil guard in
`forms.searchInputAttributes`. The chip-row label fallback in
`datastar.SignalChipGroup` and `forms.FilterChips` also shrank from four
lines to one `utils.Coalesce` call each.

The remaining 8 are ACCEPT, none an extraction candidate:

- **Signature tails** (the appendix's false-positive class): `...string`
  variadic tails (`display/table.templ`, `utils/utils.go`,
  `website/cmd/site/main.go`) and `parts ...string) []byte` vs
  `terms ...string) []TextSegment`.
- **One-to-two-line template fragments**: `<q>{ props.Query }</q>` and
  `props.ClearText` inside one `search_results.templ`;
  `page.labels.Contents` twice in one `legal_pages.templ`; `<span>` label
  wrappers in `feedback/progressbar.templ` vs `recipes/legal_pages.templ`;
  `li.Name` vs `party.Name`.
- **Cross-module one-liners**: the two `label := utils.Coalesce(...)`
  lines above, which cannot share code (datastar and forms are different
  modules) and name different constants.

The re-record against the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`) took **143 groups** — it shed two
stale hashes (the dissolved compact-label pair among them) and added the
eight above. Gate green (`Found total 0`).

## 2026-12-01 Pass — htmx 2.0.11, muted-text part classes, templ v0.3.1118 (0 new; 143 → 143)

The per-part muted-text classes (`SubtitleClass`, `SubTitleClass`,
`DescriptionClass`) changed the class expression that precedes
`{ props.Subtitle }` in `display/card.templ` and `display/page_header.templ`,
so the two-token group those two files shared with
`recipes/settings_layout.templ` hash-changed and surfaced as "new". It is the
same accepted class as before (a one-line text interpolation across three
files; nothing to extract), now three tokens. The new test files joined
existing accepted groups (table-driven assert scaffolding). No real
duplication was introduced.

Re-recorded with the same pinned binary (`93432fd910fb`): **143 groups**,
gate green (`Found total 0`).

## Excluded: `cmd/tc/_sources/**` (embedded scaffolder copies)

`cmd/tc/_sources/` contains byte-identical COPIES of the library's `.templ`
and `*_types.go` sources, embedded via `//go:embed` so `tc add` can scaffold
real component code into consumer projects. The copy is intentional and
mirror-guarded in BOTH directions:

- `scripts/check-tc-sources-sync.sh` — fast pre-commit guard; auto-fixes
  (re-copies drift, embeds new components, removes orphans) and stages the
  result, so a commit can no longer carry stale or missing scaffolder sources
- `cmd/tc TestSourcesMatchPackageFiles` (direction 1: embedded → library)
- `cmd/tc TestSourcesShipEveryMirrorableFile` (direction 2: library → embedded)
- `utils/templ_sync_test.go`

Because a copy must, by definition, duplicate its twin, these clones can
never be "extracted" — the fix for drift is re-syncing, not deduplication.
`.art-dupl.json` therefore excludes `cmd/tc/_sources/**` from scans
(same treatment as vendored or generated code).

## Baseline: the canonical dedup gate (`art-dupl check`)

Manual dedup passes re-report every accepted clone above, which buries NEW
duplication in noise. The accepted set is therefore recorded as a hash-based
baseline (hashes survive line-number drift):

```bash
# Canonical gate — reports ONLY clones not yet accepted (expect: 0):
art-dupl check -c .art-dupl.json -t 1 --type-aware

# After consciously accepting NEW duplication (update this ADR first!):
art-dupl baseline -c .art-dupl.json -t 1 --type-aware
```

The two files are DIFFERENT artifacts: `.art-dupl.json` is the CONFIG (scan
paths, excludes like `cmd/tc/_sources/**`, thresholds), human-edited;
`.art-dupl-baseline.json` is the BASELINE (accepted clone-group hashes +
`recordedAt`), machine-written by `art-dupl baseline` and never hand-edited.
The baseline file is `.art-dupl-baseline.json` (committed).

**TOOL-VERSION PIN (2026-09-22, learned the hard way): baseline hashes are
only comparable within one art-dupl binary.** The 39-entry baseline recorded
earlier on 2026-09-22 came from an earlier detector generation (its scan
also still counted the `cmd/tc/_sources` copies — 575 files). Current
binaries — the nix-installed 0.7.0 AND the fork at v0.7.0-74 — detect a
larger set (548 files, ~122 actionable groups after actionability filtering,
224 filtered) and matched ZERO of those 39 hashes, so `check` reported
every group as "new". The baseline was RE-RECORDED with the fork build:

```bash
# in github.com/LarsArtmann/art-dupl (GOTOOLCHAIN=auto — needs go 1.27.1):
go build -o /tmp/art-dupl-fork ./cmd/art-dupl
/tmp/art-dupl-fork baseline -c .art-dupl.json -t 1 --type-aware
/tmp/art-dupl-fork check   -c .art-dupl.json -t 1 --type-aware   # expect: green
```

After any art-dupl update that changes detection: run the scan, triage every
new group (extract it or document it in this ADR), then re-record. Until
upstream ships stable fingerprints (#293), the baseline is a living artifact
tied to its recording binary, and the advisory CI lane must log the binary
version beside its verdict.

**ADVISORY INVOCATION VERDICT (2026-09-23, TODO #294).** The gate runs with
`-t 1` (report every duplicated pair, however small) and art-dupl's DEFAULT
min-lines — deliberately NOT a raised `--min-lines`. Raising min-lines would
silence 2–3-line clones, which are exactly the shape that hid the five
evening-pass extractions (heading/span one-liners, FieldError call pairs);
the noise those lines add is absorbed by the committed baseline instead of
by threshold tuning. `--type-aware` stays on: token-only matching
re-classified structural clones as noise during the 09-22 forensics. The
baseline absorbs verbosity; thresholds stay sensitive. Re-read 2026-09-23
(under the 0.7.0-81ce00b analyzer): green at `-t 1`, `-t 2`, and `-t 3`
against the then-committed baseline. **CORRECTED 2026-10-24 (fork
v0.9.1-…-93432fd): group hashes are threshold-dependent — a baseline recorded
at `-t 1` mechanically CANNOT compare green at higher thresholds** (`check -t 2`
reports 4 hash-new groups, `-t 3` reports 7, against the 145-group t=1
baseline). All 11 fall into two dispositioned appendix classes
(signature-token/signature-tails; parallel lookup-helper signature pairs) —
zero new extraction decisions — so the canonical gate is `-t 1` ONLY; higher
thresholds are TRIAGE scans whose output is judged against the appendix
classes, never hash-compared.

**BINARY SUPPLY (decided 2026-09-23): documented-PATH resolution, flake pin
deliberately deferred.** The advisory lane in `scripts/ci-repro.sh` resolves
its binary as `$ART_DUPL_BIN` → `/tmp/art-dupl-fork` → `command -v
art-dupl`, echoes `art-dupl --version` beside its verdict, and SKIPS (never
fails) when none is found. A `/tmp` binary is volatile by design — the lane
degrades to a visible skip, which is acceptable for an advisory gate. A flake
input (`nix run .#dupl`) would make the pin hermetic but couples this repo's
flake to the fork's go-1.27.1 toolchain requirement; revisit when the fork's
detector stabilizes or upstream ships stable fingerprints (#292/#293).

**ACCEPT MARKERS vs HASH BASELINE (evaluated 2026-09-23, backlog #314):
hash baseline wins; `//art-dupl:accept` source directives are NOT adopted.**
The fork supports per-site accept directives, and the baseline tooling even
notes that it "includes all groups regardless of //art-dupl:accept
directives". Directives were rejected because (a) they would sprinkle dedup
policy through ~122 component sources — noise for every consumer reading
vendored code, and fork-specific syntax at that; (b) the committed baseline
already centralizes the accepted set next to its justification (this ADR);
(c) directives churn on every edit of an accepted block, while baseline
hashes only change when the clone actually changes shape. Baseline + ADR
remains the single source of truth.

**FILE-COUNT FORENSICS (closed 2026-09-23, backlog #310): the
`_sources`-exclude divergence is NOT the whole 575→548 delta.** Today's
`cmd/tc/_sources` holds 109 mirrorable files (100 `.templ` + 9 `*_types.go`
— the 2026-09-22 rescue grew it), so a scan without the exclude would see
~657 files, not 575. The paste-era 575 therefore ALSO reflected a different
detector/file-filter generation, consistent with the tool-version pin above:
that baseline's zero-hash-match failure was a generation skew, not a
duplication regression. The morning generation is non-reproducible and its
numbers are historical only.

**GATE-FORENSICS /TMP LOGS (backlog #313): accepted loss (2026-09-23).** The
raw scan/classification logs from the 09-22 gate repair lived in `/tmp` and
were purged before they could be pruned into `docs/reviews/`. The durable
conclusions are recorded in this ADR and the 2026-09-22/23 status reports;
the logs themselves are not recoverable and are declared accepted loss.

Baseline counts at the 2026-09-23 second-pass re-recording (nix art-dupl
0.7.0-81ce00b; superseding the 2026-09-22 evening recording of 122 groups
under fork v0.7.0-74-ge7456139): 121 groups (t=1) — component-idiom/templ-DSL clones
(heading/span/children-slot one-liners, enum IsValid guards, meta/link head
tags), demo-binary content, throwaway CLI-tool boilerplate
(`visualtest/tools/*` defer/flag chains), and website page content. The
kanban e2e bootstrap (`visualtest/kanban_e2e_test.go`, 5×) and the demo-page
fetch scaffold (`examples/demo/wire_demo_test.go`, 5×) were EXTRACTED in the
first 2026-09-22 pass (`newKanbanReadyTab`, `fetchDemoHTML`) instead of
being baselined; the evening pass extracted the five groups listed above
instead of baselining them.

## Decision

These clones remain because each extraction attempt either:

1. Was already performed in one of the 2026-09-22 passes (see the extraction
   lists at the top and in the evening-pass section) or prior passes
2. Would add more indirection than lines saved (entries 7, 8, 11)
3. Is a structural constraint of the templ DSL (entries 9, 10, 13, 16, 17)
4. Is in the demo binary (not production code) (entries 18-20)
5. Is the universal runtime/CSP pattern across packages (entries 16, 21)

The first 2026-09-22 session closed with "deduplication budget exhausted";
the evening pass disproved that — five clean extractions were still hiding
in the complete report (several only visible at t≥2 with full summary
lines). The corrected stance: remaining report lines are ACCEPTED as
documented above, but no pass may declare the budget closed — future passes
re-judge each group against the ADR-0010 criteria (2+ callers, 5+ lines,
clear domain name, fewer parameters than duplicated lines) instead of
blanket-accepting or blanket-extracting.

## 2026-11-06 Re-record — accent-pilot hash drift (design-token-axes S03)

The blocking CI clone gate flagged 2 "new" groups on the
`feat/design-token-axes` PR — the SAME `display/loading_dialog.templ` ↔
`feedback/loading.templ` twin-loading-surfaces pair accepted on 2026-11-02,
re-detected at finer granularity: the accent class swap perturbed the
surrounding-block hashes, so the accepted group went stale and the pair
re-surfaced as two sub-groups (the `clamped := max(0, min(100, …))` line and
the gray message `<p>` block). Same verdict, same reasoning: twin loading
surfaces in different packages, intentionally parallel. Both ACCEPT. The
re-record against the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`, rebuilt at the pinned rev per the
fork recipe) took **146 groups** — the accent pilot's own dedup (the
styles collapse and the class swaps) removed five stale groups while the
dialog/loading pair re-entered as two finer groups (net −3 from 149).

POST-MERGE UPDATE (same day): the same PR then extracted
`feedback.LoadingProgress`, which deleted the duplicated loading-bar block
outright — the two re-accepted sub-groups evaporated — while master's
parallel issue-sweep re-record (#79) had meanwhile re-taken the set at 145.
The merged tip validates against the same pinned binary at **145 groups,
0 new**; the Consequences figure below reflects that final state.

## Consequences

- The canonical check is `art-dupl check -c .art-dupl.json -t 1 --type-aware`
  — it fails ONLY on clones not in the accepted baseline (currently 144
  groups at t=1, per the 2026-12-20 re-record with the same fork
  detector `v0.9.1-0.20261017225421-93432fd910fb`; the 2026-11-06 merged
  re-record was 145 groups, the 2026-10-23 full re-take 150 groups). The
  analyzer-generation
  change made the prior 124 hashes incomparable (check reported every
  current group as new), so the re-record re-took the whole set AFTER the
  class triage below; the current advisory sets (73 groups at t=2, 38 at
  t=3) fit the existing signature classes and added no extraction decision.
  The 2026-09-25 record (124 groups) stays as historical narrative under
  the prior detector generation.
- Historical full-scan counts (DETECTOR-GENERATION-SPECIFIC — numbers are
  only comparable within one detector generation and are kept as historical
  narrative, never as a target): the pre-baseline detector generation
  reported `-t 8` ~6 groups, `-t 7` ~10, `-t 5` ~14, `-t 1` ~39; the current
  generation reports ~850 raw / ~122 actionable at `-t 1` — the jump is a
  detector change, not a duplication regression. Line numbers cited in the
  entries above are likewise historical (pre-extraction) and intentionally
  not maintained; entries are located by symbol/file, not by line.
- New components should use existing extractions (`errorHeader`, `overlayShell`,
  `skeletonContainer`, `DismissButton`, `definitionDetailContent`,
  `chartMaxWithOverride`, `sparklineGeometry`, `sparklinePointCoords`,
  `headingTag`, `chartSeriesGroup`, `calendarMonthNavLink`,
  `wire.NormalizedInterval`,
  `visualtest/internal/browser.ExecPath`, `visualtest/internal/distserver.Handler`,
  `cdn.ResolveBase`, `cdn.Origin`, `resolveLocale`) where applicable
- Every remaining actionable clone is structural, templ-DSL-bound, or
  demo/website-binary noise per the entries above; future passes re-judge
  with the ADR-0010 criteria rather than treating this ledger as final
- The 2 stale hashes from the 2026-09-25 re-record (121 → 124), identified
  by diffing the 86d2a434 baseline against the re-recorded one (M16/F67):
  `08ed8746e1591811` (visualtest/tools/siteshots/main.go × visualtest/demo.go,
  4 tokens) and `4bf17f1ebe07500e` (visualtest/tools/ogshot/main.go ×
  visualtest/tools/siteshots/main.go, 12 tokens). Both lived in the
  visualtest tools triangle; the v1.19.3-era test-harness edits (ogshot/
  siteshots binary work) reshaped those files so the clone hashes no longer
  match — the replacement group `51d0dc005bb0df35` covers the same
  oghot/siteshots pair post-edit. Living-artifact case: the CODE moved, the
  acceptance did not change.

## Appendix — Per-Group Verdict Table (t=2/t=3 sets) (2026-10-17, #301)

The 2026-09-23 triage dispositioned the then-current threshold sets (t=2:
37 shown, t=3: 6 shown under art-dupl 0.7.0-81ce00b) in the prose sections
above ("2026-09-23 Second Pass", "Accepted after inspection", the 2026-09-25
pass). This appendix consolidates those verdicts AND covers the CURRENT
advisory-scan sets, because the fork has moved on: art-dupl
v0.9.1-0.20261016 (fork main) reports 74 t=2 + 9 t=3 groups not in the
0.7.0-81ce00b baseline. Every current group falls into one of the signature
classes below — each class carries ONE verdict, applied to all its members;
no current group required a new extraction decision.

| Signature class (token shape)                                                                 | Current members (representative)                                                             | Verdict                             | Basis                                                                                                            |
| --------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Structural if-branch guards (`if state != StepStatePending`, `if item.Icon != ""`)            | feedback/step_indicator ×2, display/dropdown ×3                                              | ACCEPT — structural                 | Map-vs-if rule (decision tree): maps for data, if-branches for markup choice                                     |
| Parallel lookup-helper signature pairs (`func gridClass` / `gridContainerClass`)              | display/grid ×2, display/scrollback IsValid+class pair, website stepClasses/stepBadgeClasses | ACCEPT — mandated pattern           | Typed-enum lookup convention (`utils.Lookup` + IsValid per enum, repo convention section)                        |
| Wire field/attr declarations (`*wire.Action` fields, `formWireAttributes`/`navLinkWireAttrs`) | display/tabs, forms/form, forms/filter_input, navigation/nav_link                            | ACCEPT — type-token noise           | Shares only the TYPE name + field name; each wires a different component                                         |
| `templ.Attributes` return-type group (17 members)                                             | datastar/_, display/kanban, forms/_, utils/wire/*, utils/script, website sections            | ACCEPT — signature-token group      | One-line function signatures sharing a return type; zero shared logic                                            |
| datastar↔htmx `{ children... }` fallback twins                                                | datastar/polled_region ↔ htmx/polled_region                                                  | ACCEPT — documented twins           | "Accepted twin pairs" section (2026-09-23, #300)                                                                 |
| ContainerAware helper family (`containerAware bool) string`)                                  | display/card, forms/form, layout/split ×2, layout/bdd_test                                   | ACCEPT — documented family          | ADR-0018 pattern; per-component class tables are intentionally separate                                          |
| `resolveLocale` in-file pair                                                                  | layout/base.templ:229/357                                                                    | ACCEPT — ledger entry #9            | Existing entry; Base vs Minimal shell preamble                                                                   |
| Capture-tool bootstrap (`net.ListenConfig` vars)                                              | visualtest/demo.go ↔ tools/siteshots                                                         | ACCEPT — tooling idiom              | 2026-09-25 pass; browser/distserver helpers own the shared shape                                                 |
| Function-signature tails (17-member `name string,` / `…string) bool` group)                   | cmd/tc, display, htmx, navigation, utils, visualtest, internal/contract                      | ACCEPT — signature-token noise      | Shares parameter-list tokens only; bodies unrelated                                                              |
| StatTone type-switch receivers (`(v StatTone)` / `(tone StatTone)`)                           | display/card ×2                                                                              | ACCEPT — method-receiver tokens     | Receiver naming, not duplicated logic                                                                            |
| `@copyButtonContent` call pair                                                                | display/copy_button ×2                                                                       | ACCEPT — documented call-shape pair | Same class as headingTag pair: props types differ, per-component argument lists are the honest form              |
| `StatusBadgeMapper` type ↔ `MapStatusToBadgeType` signature (`string) BadgeType`)             | display/status_badge ×2                                                                      | ACCEPT — signature-tails class      | 2026-10-24 dedup pass (see dated DONE entry): type decl + func signature share the token tail; zero shared logic |

Historical note: the 37+6 sets of 2026-09-23 were judged group-by-group in
the prose sections (two harmful clones found and extracted: line/area-chart
shell + definitionGridInner; the rest categorized as above or below the
extraction floor). Nothing in the current sets reopens those verdicts.

**DONE 2026-10-23 (TODO #435):** the baseline was re-recorded against the
fork analyzer (`v0.9.1-0.20261017225421-93432fd910fb-93432fd`, built from
`~/projects/art-dupl` at `93432fd9`). The analyzer-generation change made
the prior 124 hashes incomparable, so the full set was re-taken: 150 groups
at t=1, after confirming that the current advisory sets (73 groups at t=2,
38 at t=3) map onto the signature classes above with no new extraction
decision. Two consecutive `check` runs after the record are green. The
lane remains advisory and never gates.

**DONE 2026-10-24 (dedup pass):** two more semantic clones extracted, both
from a t=5 re-judgement of the accepted set against the ADR-0010 criteria.
(1) `datastar.polledIntervalValue` was a byte-level twin of
`wire.NormalizedInterval` — duplicated regexes and duration-conversion
rules whose comments cross-referenced each other as "the htmx twin"; it
now delegates to the canonical helper, keeping only the empty→default
fallback. (2) `display`'s status-to-badge mapping collapsed its
exported/unexported twin: `mapStatusToBadgeType` deleted, internal callers
(`StatusBadge`, `resolveStatusBadgeType`) use `MapStatusToBadgeType`
directly. The re-record against the SAME pinned analyzer (built via
`git worktree add` at `93432fd910fb` — the fork checkout has since moved
to `16ee684c`, so a pinned worktree is how cross-binary compare stays
valid) took 149 groups. The ONE new group is the `StatusBadgeMapper` type
↔ `MapStatusToBadgeType` signature pair (`string) BadgeType`) — ACCEPT
under the function-signature-tails class (now also a verdict-table row).
Gate green ×2; the lane remains advisory and never gates. **t=2/t=3
re-verification (2026-10-24):** not mechanically green (see the corrected
claim above) — 4 + 7 hash-new groups, every one class-covered by the
appendix (signature-token tails; lookup-helper signature pairs).

**DONE 2026-10-29 (dashboard chart bug-fix pass):** fixing the five chart
rendering bugs surfaced one genuinely harmful twin and one accepted-family
membership. (1) EXTRACTED: the new `BuildSmoothAreaPath` duplicated
`BuildAreaPath`'s baseline-closure tail byte-for-byte; the closure now lives
in one shared `closeAreaPath` helper both builders call, so the straight and
smooth area closures can never drift apart again. (2) ACCEPT: the new
`areaPathD` test helper (extracts the filled area's `d` attribute in the
smooth-fill regression test) joined the pre-existing 15-member
function-signature-tails family — one string-ish parameter, domain-specific
bodies (path helpers, validators, `strings.Cut` wrappers); no shared
implementation to extract. The re-record against the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`) took 150 groups. Gate green ×2;
the lane remains advisory and never gates.

**DONE 2026-10-30 (Modern Web Guidance test pass):** two new groups, both
ACCEPT, neither an extraction candidate. (1) `forms` lookup helpers
`enterKeyHintValue` / `autocompleteValue` — both are `X(props InputProps)
string` token accessors, but they encode different rules (fallback chain from
`InputType` vs. validity gate that drops unknown tokens); their shared shape is
the signature-token tail class, not an implementation. (2) Two three-line
lower-bound clamps (`bar_chart` percentage clamp; the e2e viewport-point
clamp in a test helper) — below the extraction floor and in modules that
cannot share code (library vs. test-only module). The re-record against the
SAME pinned binary (`v0.9.1-0.20261017225421-93432fd910fb`) took 151 groups
(one prior group's hash moved with the edits). Gate green ×2; the lane remains
advisory and never gates.

**DONE 2026-11-02 (post-v1.26.0 baseline-hash triage):** the blocking CI clone
gate flagged 4 "new" groups — none of them new code, and none in countgen
(the 2026-11-02 ritual's guess). All four were hash drift from the tree
movement since the 2026-10-30 record (C19–C27 wave, v1.26.0 cuts): (1)
`display/grid.templ` `gridClass` vs `gridContainerClass` — the canonical
ADR-0018 parallel-lookup pair; (2) `layout/base.templ` meta-charset blocks in
Base vs Minimal — deliberately self-contained shells; (3)
`utils/format/format.go` two `value /= float64(step)` ladder steps inside one
`CompactDuration` algorithm — extraction would obscure the ladder; (4)
`display/loading_dialog.templ` vs `feedback/loading.templ` message blocks —
twin loading surfaces in different packages. All 4 ACCEPT. The re-record
against the SAME pinned binary (`v0.9.1-0.20261017225421-93432fd910fb`, built
at the pinned rev per the fork recipe) took **149 groups** — the drift cost
6 stale hashes and added 4 new ones (net −2). Gate green ×2 (`Found total 0`).

**DONE 2026-11-06 (issue-sweep re-record, #75/#55/#54/#76/#49/#36):** the gate
flagged ONE new group — `DefaultNavProps`'s signature line vs the new
`navMobileMenuID`'s (`... NavProps {`), a signature-token false positive the
appendix already classes as "signature tails", not duplicated logic. ACCEPT.
The re-record against the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`) took **145 groups** — it pruned four
stale entries left by the tree movement since the 2026-11-02 record and added
the one above. Gate green (`Found total 0`). The same session's
`badgeContent` extraction (dot + label rendered from one source line) and the
`statCardInteractiveClass` helper removed duplication outright, which is why
the accepted set shrank rather than grew.

**DONE 2026-12-15 (release-prep re-record, #106/#107/#108):** the blocking
gate flagged 3 groups on the integration PR (#114). (1) The nonce attribute
builders of `errorpage.shellStyleTag` and `layout.htmxSelfHostComponent`:
EXTRACT, not accepted: both call `utils.NonceAttribute(nonce)` now, the
omit-empty rule in one place. (2) `errorpage/shared.templ` `goBackScript` vs
`copyCodeScript`: the two singleton scripts were already an accepted pair
(see Context); their hash moved when both took `utils.InlineNonce(ctx,
nonce)` (ADR-0047 adoption). ACCEPT. (3) `icons/animation.go` vs
`icons/icon_names.go`, the three-line alias map lookup both run before
resolving an icon name (#107): one lookup, two callers in different files.
ACCEPT. Re-recorded with the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`): **144 groups** (143 + 2 accepted - 1 extracted).

**DONE 2026-12-15 (TODO 520 nonce sweep):** the blocking gate flagged ONE
new group on PR #118 — `display/tabs.templ:207-244` vs
`forms/combobox.templ:134-291`: the `tcTabsAttached` and `tcComboboxAttached`
singleton scripts, a pre-existing accepted twin pair (the singleton-script
class of entry 21) whose hash moved when both opening lines became
`utils.ScriptAttrs(utils.InlineNonce(ctx, props.Nonce))` (ADR-0047
adoption). ACCEPT. Re-recorded with the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`): **144 groups** (144 - 1 stale hash
of the same pair + 1 accepted; the count did not move). Gate green
(`Found total 0`).

**DONE 2026-12-20 (rich options on `Combobox` and the stylable `Select`):**
the blocking gate flagged FOUR groups once the rich-options work (option
media, description and badge on both components) had landed. (1)
`forms/combobox.templ:310-318` vs `forms/select.templ:233-241`,
`comboboxOptionMedia` vs `selectOptionMedia`, the nine-line avatar-or-icon
leading visual: EXTRACT, not accepted: both components call one
`optionMedia(imageSrc, initials, icon)` in `forms/select.templ` now. The
same pass made the rich rows valid HTML (`div` wrappers: `display.Avatar`
is a block element, and the Nu Html Checker rejects it inside the former
`<span>`). (2) `forms/combobox.templ` 75/80 and (3) `forms/select.templ`
51/71: two single function-signature lines per file that both name the
file's option type (`comboboxOptionHasMedia`/`comboboxAllOptions`,
`normalizeSelectOptions`/`selectOptionHasRich`), matched by type-aware
hashing at t=1; they share no logic. ACCEPT. (4) `forms/select.templ`
168-180 vs 185-197: the `<option>` render loop inside `<optgroup>` and the
plain loop below it, two same-file callers (ADR-0010: same-file callers
are not extracted). ACCEPT. The same rewrite RESOLVED three earlier
accepted groups, which left the set: the tabs/combobox singleton-script
pair (the singleton-script class of entry 21), a combobox-internal pair,
and the `forms/select.templ` + `forms/filter_dropdown.templ` triple.
Re-recorded with the SAME pinned binary
(`v0.9.1-0.20261017225421-93432fd910fb`): **144 groups** (three resolved,
three accepted; the count did not move). Gate green (`Found total 0`).
