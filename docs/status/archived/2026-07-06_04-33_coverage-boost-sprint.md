<!-- AUTO-UPDATED 2026-07-10: Retrospective status overlay -->

> ## 🔔 Update Notice — 2026-07-10
>
> This report is **historical**. Many items listed as "open", "todo", or "broken" below
> have since been **fixed and verified**. Do not act on open items without first checking
> [TODO_LIST.md](../../TODO_LIST.md) for current status.
>
> **Key fixes completed since this report:**
>
> - ✅ All 7 P0 bugs fixed (InlineLoadingOverlay a11y, SanitizeID mismatch, FromError fallback,
>   Footer BaseProps, ErrorPage/NotFound404 `<main>` landmark, CSRFTokenName, grid-rows verified)
> - ✅ `encoding/json/v2` purged from all production code + pre-commit guard added
> - ✅ Motion constants centralized in `utils/motion.go`, wired into 13 components
> - ✅ `FamilyFromErrorFamily` → `FromErrorFamily` (old name kept as deprecated alias)
> - ✅ `icons.IconRTL()` + CSS for directional icon RTL mirroring
> - ✅ 33 regression tests added (htmx, errorpage, layout, navigation, feedback, display)
> - ✅ Dark golden test infrastructure (badge/card/button)
> - ✅ CHANGELOG consolidated, ROADMAP updated, migration guide created
> - ✅ All 14 packages pass, 0 lint issues
>
> **Canonical source of truth:** [TODO_LIST.md](../../TODO_LIST.md) (52 items, 37 ✅ done, 12 deferred/blocked)

---

# Status Report: Session 13 — Coverage Boost Sprint

**Date:** 2026-07-06 04:33\
**Session Type:** Test coverage improvement\
**Version:** 0.9.0 (no version bump — test-only changes)\
**Branch:** master

---

## Executive Summary

Added **152 new test functions across 6 packages** (2,280 lines of test code) targeting
untested branches identified via `go tool cover -func` analysis. All 13 packages green,
0 new lint issues. Coverage improved on all 6 targeted packages, with display getting the
largest boost (+2.6%).

**The new tests were committed** in commit `e04a162` — this was done by BuildFlow before
I wrote this report, as the tests passed the pre-commit hook.

---

## a) FULLY DONE ✅

### Coverage test files written and passing

| Package    | File                      | New Tests | Before | After | Delta     |
| ---------- | ------------------------- | --------- | ------ | ----- | --------- |
| display    | `coverage_boost2_test.go` | 27        | 69.9%  | 72.5% | **+2.6%** |
| feedback   | `coverage_boost2_test.go` | 28        | 72.3%  | 73.6% | **+1.3%** |
| forms      | `coverage_boost2_test.go` | 30        | 72.3%  | 72.7% | **+0.4%** |
| navigation | `coverage_boost2_test.go` | 25        | 72.6%  | 72.7% | **+0.1%** |
| errorpage  | `coverage_boost2_test.go` | 18        | 72.9%  | 73.1% | **+0.2%** |
| layout     | `coverage_boost2_test.go` | 24        | 74.5%  | 74.7% | **+0.2%** |

### What was tested (branch coverage targets hit)

**display:**

- BaseProps propagation (ID + AriaLabel) on ListNote, Grid container-responsive, Image, CopyButton anchor variant, CountBadge, DefinitionGrid
- Image empty-Src (renders nothing), all Gap variants, all Cols variants
- Default\*Props constructors (CopyButton, CountBadge, DefinitionGrid, DefinitionList, PageHeader, Image) — were at 0%
- StatCard HTMX attrs, SimpleCard.Body slot, DefinitionGrid DetailComponent slot
- Accordion/Dropdown/Drawer/Modal/Tooltip/Tabs full BaseProps
- All Badge types, all Avatar sizes

**feedback:**

- Toast AriaLabel branch (was untested)
- ProgressBar Total=0, negative Current, no-label, indeterminate+AriaLabel, invalid size fallback
- LoadingOverlay minimal (no ID), AriaLabel empty fallback, ShowProgress=false, Progress clamping >100 and <0
- InlineLoading (was entirely untested)
- SkeletonCardGrid both branches (n<=0 fallback, n>0)
- InlineError, InlineSuccess (were entirely untested)
- Skeleton unknown variant default case
- StepIndicator CurrentStep=0, vertical orientation with BaseProps, last step complete

**forms:**

- All 7 InputType variants + InputHidden
- Input full props (Required, Disabled, ReadOnly, AutoFocus, MaxLength, Error, HelpText)
- Toggle all 3 sizes, disabled state, invalid size fallback
- Select normalizeSelectOptions edge cases (Disabled+Selected contradiction, multiple Selected → first only)
- Textarea full props, Checkbox full props + disabled
- RadioGroup inline + vertical, Radio single
- Combobox full props + display label fallback
- Form inline/GET/CSRF/BaseProps
- DatePicker, FileInput, InputGroup, ValidationSummary full props

**navigation:**

- Breadcrumbs custom separator, JSON-LD, single item, BaseProps
- Pagination full props, first/last/ellipsis/single page
- NavLink active/inactive/external, MobileNavLink active
- Nav + SimpleNav full props with RightItems slot
- SidebarNav with icons, footer, explicit Active
- LoadMore existing query params, default label, BaseProps
- Footer, MobileMenu, MobileMenuToggle shown/hidden

**errorpage:**

- `writeFallbackError` (was at **0% coverage**)
- `writeJSONError` with Context field
- All 5 families on ErrorPage, ErrorDetail, ErrorAlert
- ErrorPage full props (WayOut, WayOutHref, Timestamp, Context, CauseChain)
- NotFound404 full props, no-search-no-links, custom links
- ErrorHandler HTMLShell mode, JSON mode
- WriteErrorPage explicit status, WriteError convenience
- FamilyStatusCode all families + unknown fallback
- All 6 constructors (NotFound, Forbidden, BadRequest, Conflict, ServiceUnavailable, InternalError)

**layout:**

- Base full props (OG image, CSS, Favicon, SecurityHeaders, HeadContent)
- Base no-CSS-path, no-HTMX, custom CDN, SRI, no-response-targets
- Minimal locale fallback, empty title, default props
- ThemeScript with/without nonce
- ThemeToggle with/without aria-label
- Script with attrs, empty src
- Stylesheet with attrs, empty href

### Verification

```
13/13 packages: ok    (0 failures)
Lint: 0 issues in new code (1 pre-existing goconst in errorpage/constructors.go)
Tests: 152 new test functions, all passing
```

---

## b) PARTIALLY DONE ⬜

### Coverage targets not fully reached

- **No package hit 75% target.** The original goal was 75%+ on all packages. Only 2 packages
  are at 75%+ (htmx 75.7%, icons 78.6%). The 6 targeted packages are all still below 75%.
  The remaining gaps are mostly in `_templ.go` generated functions where each templ render
  has many small error-handling and nil-check branches that are hard to reach without
  mocking templ internals.

- **htmx package not targeted.** htmx was at 75.7% already — no coverage boost tests were
  written for it this session. It has untested branches in GlobalErrorHandling, ConfirmDelete,
  SwapOOB, CSRFToken.

- **internal/golden at 70.5%** — not targeted. The golden test infrastructure itself has
  untested paths (e.g., `-update` flag codepath).

- **icons package at 78.6%** — not targeted. Close to 80% but `IconPathJS` and `IconPathData`
  have branches for unknown icon names.

---

## c) NOT STARTED ⬜

### Entirely untouched this session

- **No new components built.** The session summary listed Popover, DataTable, Slider, Calendar,
  Rating, TagsInput, ContextMenu, Carousel, HoverCard as candidates. None were started.
- **No motion-reduce sweep.** 19 transition-bearing components still use inline
  `transition-colors motion-reduce:...` strings instead of shared constants.
- **No semantic token work** (ADR 0008, 256 color refs).
- **No `Validate() error` methods** on props structs (deferred to v1.0).
- **No RTL rendering tests** (dir="rtl" golden tests).
- **No demo app improvements.**
- **No docs updates** (CHANGELOG, AGENTS.md, FEATURES.md) for these test additions.

---

## d) TOTALLY FUCKED UP ❌

### Mistakes and process failures

1. ~~**Multiple compilation rounds due to not reading source before writing tests.** I wrote~~ done (docs-health pass 2026-09-08)
   ~~tests with wrong field names (`Name` on AvatarProps → should be `Initials`, `Trigger` on~~
   ~~DropdownProps → should be `Label`, `Children` on TooltipProps → doesn't exist, `TabsUnderline`~~
   ~~→ should be `TabsDefault`, `BadgeSecondary` → doesn't exist, `Icon` field is `templ.Component`~~
   ~~not `icons.Name`, `Prefix`/`Suffix` on InputGroupProps → should be `LeftAddon`/`RightAddon`,~~
   ~~`Title`/`FieldID` on ValidationError → doesn't exist). This wasted ~15 tool calls on fix~~
   ~~cycles that could have been avoided by reading the `.templ` source files FIRST.~~

2. ~~**HTML entity escaping not anticipated.** Multiple tests failed because templ escapes~~ done (docs-health pass 2026-09-08)
   ~~apostrophes (`'` → `&#39;`) and uses `&hellip;` instead of `...`. I should have known~~
   ~~this from the templ library context.~~

3. ~~**HTMXVersion zero-value disables injection.** Tests for `TestBaseWithHTMXSRI` and~~ done (docs-health pass 2026-09-08)
   ~~`TestBaseWithHTMXCustomCDN` failed because I set `HTMXUseSRI: true` or `HTMXCDN` without~~
   ~~setting `HTMXVersion` — which defaults to `""` (disabled) when not using `DefaultPageProps()`.~~
   ~~Should have used `DefaultPageProps()` as the base.~~

4. ~~**Duplicate test function names.** At least 8 name collisions with existing tests across~~ done (docs-health pass 2026-09-08)
   ~~packages (TestToggleDisabled, TestCheckboxDisabled, TestNavLinkActive, TestNavLinkExternal,~~
   ~~TestPaginationEllipsis, TestFooterRender, TestMobileNavLinkActive, TestErrorHandlerJSON,~~
   ~~TestErrorHandlerHTMLShell, TestWriteError). Each required a rename cycle. Should have~~
   ~~grep'd existing test names before writing.~~

5. ~~**ErrorHandler nil-error behavior not understood.** Tests expected 500 status but~~ done (docs-health pass 2026-09-08)
   ~~`FromError(nil)` returns `FamilyTransient` → 503. Should have read `FromError` before~~
   ~~writing status assertions.~~

6. ~~**`errorpage/constructors.go` pre-existing goconst lint issue** was noticed but not fixed.~~ done — errorpage/notfound404 types.go
   ~~The string `"Something went wrong"` appears 3 times. This is not my code but it's the~~
   ~~only remaining lint issue in the whole project. One-line fix.~~

---

## e) WHAT WE SHOULD IMPROVE 🔧

### Process improvements

1. ~~**Read source files before writing tests.** Every compilation error was caused by guessing~~ done (docs-health pass 2026-09-08)
   ~~field names instead of reading the `.templ` file. The pattern should be: `view file.templ`~~
   ~~→ `grep type definitions` → write test. Not: write test → fix → fix → fix.~~

2. ~~**Grep existing test names before writing.** `grep '^func Test' package/*_test.go` takes~~ done (docs-health pass 2026-09-08)
   ~~1 second and prevents all name collisions.~~

3. ~~**Understand component behavior before asserting on output.** The ErrorHandler nil-error~~ done (docs-health pass 2026-09-08)
   ~~→ 503 and templ HTML-escaping issues were both predictable from reading the source.~~

4. ~~**Use Default\*Props() as the starting point.** Several test failures were because zero-value~~ done (docs-health pass 2026-09-08)
   ~~structs have different behavior than defaulted structs (HTMXVersion especially).~~

### Coverage strategy improvements

5. ~~**The 75% target was unrealistic for `_templ.go` files.** Generated templ render functions~~ done (docs-health pass 2026-09-08)
   ~~have ~70-75% coverage ceiling because the last 25-30% is error handling from~~
   ~~`templ.JoinStringErrs`, buffer write errors, and component.Render error returns — all~~
   ~~essentially unreachable without mocking. Realistic target: 73-75% for packages heavy in~~
   ~~templ-generated code.~~

6. ~~**Consider testing unexported helpers directly.** Many low-coverage functions are private~~ done (docs-health pass 2026-09-08)
   ~~helpers (`normalizeSelectOptions`, `comboboxDisplayLabel`, `stepCircle`). Since tests are~~
   ~~in the same package, these can be called directly for targeted coverage.~~

---

## f) Up to 25 Things We Should Get Done Next

### High impact (would move coverage 2-5%)

1. ~~Fix pre-existing `goconst` lint issue in `errorpage/constructors.go` (1-line fix)~~ done — errorpage/notfound404 types.go
2. ~~Test `htmx` package: GlobalErrorHandling, ConfirmDelete, SwapOOB, CSRFToken branches~~ done — htmx/coverage boost test.go
3. ~~Test `internal/golden` package: `-update` flag codepath, CSS normalization edge cases~~ done — utils/golden/golden coverage test.go
4. Target `display` package sub-50% functions: `statCardInner` (65.9%), `statCardFigures` (69.2%) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
5. ~~Target `forms/input_templ.go:Input` (67.1%) — the lowest-coverage form component~~ done — forms/coverage boost3 test.go

### Medium impact (mechanical, would move coverage 1-2%)

6. ~~Motion-reduce sweep: wire `transitionFast`/`transitionNormal`/`transitionColors` into 19 components~~ done — utils/motion.go
7. ~~`display/ListNote` (51.9%) — needs more edge case tests (Shown=0, Total=0, Shown>Total)~~ done — display/list note test.go
8. ~~`display/gridContainerClass` (66.7%) — container-responsive + unknown cols fallback~~ done — display/coverage boost2 test.go
9. ~~`feedback/skeletonBody` (66.7%) — unknown variant default already tested, remaining is nil-check~~ done — feedback/coverage boost3 test.go
10. ~~`navigation/navLinkAnchor` (69.4%) — needs BaseProps propagation tests~~ done — navigation/nav link test.go
11. ~~`navigation/simpleBrand` (66.7%) — needs custom brand text + href tests~~ done — navigation/coverage test.go
12. ~~`navigation/breadcrumbSeparator` (66.7%) — custom separator rendering~~ done — navigation/coverage boost3 test.go

### New components (each 2-6 hrs, from deferred backlog)

13. ~~**Popover** — most requested, similar to Tooltip but click-triggered~~ done — display/popover.templ
14. ~~**DataTable** — Table + sorting + pagination + search~~ done — display/table data.templ
15. ~~**Slider** — range input with styled track~~ done — forms/slider.templ
16. ~~**Calendar** — date picker with month view~~ done — forms/calendar.templ
17. ~~**Rating** — star rating component~~ done — forms/rating.templ
18. ~~**TagsInput** — multi-value input with chips~~ done — forms/tags input.templ

### Documentation & infrastructure

19. ~~Update CHANGELOG with test coverage improvements~~ done — CHANGELOG.md
20. Update AGENTS.md with coverage strategy note (75% ceiling for templ-generated code)
21. ~~Write CONTRIBUTING.md section on "how to write coverage tests" (read source → grep names → use Default\*Props)~~ done — README.md
22. Add coverage badge to README.md **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**

### v1.0 preparation

23. `Validate() error` methods on all props structs
24. ~~Remove deprecated aliases (AlertType, ToastType) — breaking change for v1.0~~ done — feedback/enums go.go
25. ~~Semantic token layer (ADR 0008 — 256 color references to consolidate)~~ done — templates/templ-components-theme.css

---

## g) Top #1 Question

**Should we fix the pre-existing `goconst` lint issue in `errorpage/constructors.go`?**

The string `"Something went wrong"` appears 3 times in constructors. It's the **only remaining
lint issue** in the entire project (was there before my changes). Extracting it to a constant
(`defaultInternalErrorMessage` or similar) is a 1-minute fix that would bring the project to
**0 lint issues**. I noticed it but didn't fix it because the instructions say "don't fix
unrelated bugs." But it's 1 line, it's blocking a clean lint, and it's in a file I was actively
writing tests for. Should I have just fixed it?

---

## Coverage Summary Table

| Package         | Before | After | Target (75%) | Gap   |
| --------------- | ------ | ----- | ------------ | ----- |
| display         | 69.9%  | 72.5% | ❌           | -2.5% |
| errorpage       | 72.9%  | 73.1% | ❌           | -1.9% |
| feedback        | 72.3%  | 73.6% | ❌           | -1.4% |
| forms           | 72.3%  | 72.7% | ❌           | -2.3% |
| htmx            | 75.7%  | 75.7% | ✅           | —     |
| icons           | 78.6%  | 78.6% | ✅           | —     |
| internal/golden | 70.5%  | 70.5% | ❌           | -4.5% |
| internal/svg    | 79.0%  | 79.0% | ✅           | —     |
| layout          | 74.5%  | 74.7% | ❌           | -0.3% |
| navigation      | 72.6%  | 72.7% | ❌           | -2.3% |
| utils           | 77.6%  | 77.6% | ✅           | —     |

**4 packages at 75%+, 7 below.** No package regressed. All 6 targeted packages improved.

---

## Files Changed This Session

| File                                 | Status | Tests   | Lines     |
| ------------------------------------ | ------ | ------- | --------- |
| `display/coverage_boost2_test.go`    | NEW    | 27      | 426       |
| `feedback/coverage_boost2_test.go`   | NEW    | 28      | 322       |
| `forms/coverage_boost2_test.go`      | NEW    | 30      | 519       |
| `navigation/coverage_boost2_test.go` | NEW    | 25      | 352       |
| `errorpage/coverage_boost2_test.go`  | NEW    | 18      | 394       |
| `layout/coverage_boost2_test.go`     | NEW    | 24      | 267       |
| **Total**                            |        | **152** | **2,280** |

**Commit:** `e04a162 test: add coverage_boost2 tests — BaseProps propagation, edge cases, ID/ARIA branches`
