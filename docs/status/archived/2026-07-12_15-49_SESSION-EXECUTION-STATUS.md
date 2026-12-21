# Session Status Report — 2026-07-12 15:49

**Session goal:** Execute the entire TODO list from the Pareto hardening plan.
**Result:** 4 new components shipped, 5 bugs fixed, all tests pass, lint clean. But significant gaps remain in test depth and documentation.

---

## A) FULLY DONE (verified, committed, passing)

### 1. Five Audit Bug Fixes (Tier 1) — `07109d3`

| #  | Bug                                                                                      | File(s)                               | Fix                                                                                                                                               | Regression Test                                                                                                                    |
| -- | ---------------------------------------------------------------------------------------- | ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| 2a | Mobile menu `id`/`aria-controls` double-prefix (`tc-mobile-menu-tc-mobile-menu-<hex>`)   | `navigation/mobile_menu.templ`        | Removed redundant `"tc-mobile-menu-" +` prefix from both `id` and `aria-controls`                                                                 | `TestMobileMenuNoDoublePrefix`, `TestMobileMenuToggleNoDoublePrefix`                                                               |
| 2b | Breadcrumbs had no `CurrentPath` auto-detection (unlike NavLink/SidebarNav)              | `navigation/breadcrumbs.templ`        | Added `CurrentPath` field + `breadcrumbItemActive()` helper. Explicit `Active=true` takes priority, then empty Href, then `IsActive()` path match | `TestBreadcrumbsCurrentPathAutoDetect`, `TestBreadcrumbsCurrentPathNoMatch`, `TestBreadcrumbsExplicitActiveOverridesCurrentPath`   |
| 2c | ThemeToggle stale `aria-checked` after HTMX swap                                         | `layout/theme.templ`                  | Moved `syncToggleAria` forEach outside the singleton guard, wrapped script in IIFE so it runs on every render                                     | `TestThemeToggleSyncRunsOutsideSingletonGuard`, `TestThemeToggleScriptWrappedInIIFE`                                               |
| 2d | HTMX retry `.click()` fails for non-click triggers                                       | `htmx/error_handling.templ`           | Replaced `elt.click()` with `htmx.trigger(elt, eventName)` reading from `hx-trigger` attribute                                                    | `TestRetryUsesHtmxTriggerNotClick`                                                                                                 |
| 2e | RadioGroup `aria-invalid`/`aria-describedby` only on `<fieldset>`, not individual inputs | `forms/radio.go`, `forms/radio.templ` | Added `templ.Attributes` parameter to `radioItemProps()`, propagated `ErrorAttrs` to each radio input                                             | `TestRadioGroupErrorPropagatesAriaToInputs`, `TestRadioGroupHelpTextPropagatesAriaToInputs`, `TestRadioGroupNoErrorNoAriaOnInputs` |

**Also fixed:** Flaky `navigation/end_of_list_test.go` — `utils.Class()` reorders classes so ordered substring assertions fail. Changed to `AssertContainsAll`.

### 2. DataTable Component (Tier 2) — `07109d3`

- **File:** `display/table_data.templ` (189 lines)
- **What it does:** Composes `Table` internally. Takes `[]DataTableColumn` (Label, Sortable, SortKey), `ActiveSortColumn`, `ActiveSortDir`, `SortBaseURL`, generates correct sort-toggle URLs for each header. Optional `Pagination` and `EmptyState` `templ.Component` slots.
- **Tests:** 14 tests in `table_data_test.go` (basic render, sort URL generation, direction toggle, no SortBaseURL, empty state, pagination, custom params, flush, caption, helper unit tests)
- **Contract test:** Registered `DataTableProps{}`
- **Example test:** `ExampleDataTable()`
- **Coverage:** ~80%

### 3. FilterDropdown Component (Tier 3) — `07109d3`

- **File:** `forms/filter_dropdown.templ` (125 lines)
- **What it does:** Compact `<select>` for HTMX filter bars. Auto-submits via `hx-get`/`hx-target`/`hx-trigger="change"`. `Value` pre-selects current filter. `HxInclude` for multi-field forms. `HxTrigger` override (e.g., `change delay:500ms`).
- **Tests:** 12 tests (basic render, preselect, custom trigger, swap, include, indicator, help text, no label, dark mode, helper unit tests)
- **Contract test:** Registered `FilterDropdownProps{}`
- **Coverage:** ~64%

### 4. Slider Component (Tier 4) — `07109d3`

- **File:** `forms/slider.templ` (106 lines)
- **What it does:** Range input with Min/Max/Step/Value, `ShowValue` display, label/error/help text. Dark mode with `accent-blue-600 dark:accent-blue-400`.
- **Tests:** 8 tests
- **Contract test:** Registered `SliderProps{}`
- **Coverage:** ~62%

### 5. Rating Component (Tier 4) — `5f6b00f`

- **File:** `forms/rating.templ` (147 lines)
- **What it does:** Star rating using radio inputs (keyboard accessible). `RatingSize` enum (SM/MD/LG) with `RatingSizeIsValid()`. `ReadOnly` display mode renders static stars with `role="img"`. Configurable `Max` stars.
- **Tests:** 11 tests (interactive, read-only, max stars, default max, help text, label, dark mode, sizes, zero value, enum validation)
- **Contract test:** Registered `RatingProps{}`
- **Enum test:** Added `RatingSize` to `TestIsValidEnums`
- **Coverage:** ~59%

### 6. Demo `/forms` Route — `07109d3`

- **Files:** `examples/demo/forms_demo.templ`, `examples/demo/main.go` (route wiring)
- **What it does:** Standalone form showcase at `/forms` with ValidationSummary, Input (with error), InputGroup, Select, Textarea, RadioGroup, Toggle, Checkbox, Button, and an HTMX FilterDropdown filter bar.

### 7. ADR 0013: json/v2 Auto-Formatter Guard — `07109d3`

- **File:** `docs/adr/0013-jsonv2-auto-formatter-guard.md`
- Documents why only `errorpage` uses `encoding/json/v2`, how the pre-commit hook prevents accidental rewrites, and a prevention checklist.

### 8. Documentation Updates — `bb383c0`

- **CHANGELOG.md:** Full `[Unreleased]` section with all Added + Fixed entries
- **FEATURES.md:** Component counts (84→88), forms count (16→19), display count (26→27), generated files (64→69), IsValid count (34→35), added DataTable/FilterDropdown/Slider/Rating rows, updated DataTable/FilterDropdown from PLANNED to DONE, added RatingSize to enums table
- **ROADMAP.md:** Component count 84→88
- **SKILL.md:** Component count 84→88
- **Contract test comments:** NOT updated (see section D)

---

## B) PARTIALLY DONE

### 1. Test coverage for new components — incomplete

All 4 new components have **assertion tests only**. The SKILL.md mandates 8 test types per component:
`[x] golden  [x] a11y  [x] rtl  [x] bdd  [x] edge_cases  [x] example  [x] snapshot  [x] coverage`

| Component      | golden      | a11y        | rtl         | bdd         | edge        | example     | snapshot    | coverage\_\* |
| -------------- | ----------- | ----------- | ----------- | ----------- | ----------- | ----------- | ----------- | ------------ |
| DataTable      | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | done        | **MISSING** | **MISSING**  |
| FilterDropdown | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING**  |
| Slider         | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING**  |
| Rating         | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING** | **MISSING**  |

Only DataTable has an example test. The other 3 have no example test.

**Impact:** The SKILL.md says _"Assertion tests only is not acceptable"_ — we shipped 4 components that violate this rule.

### 2. Coverage push to 80%+ (Tier 3 task #5) — NOT STARTED

The plan called for coverage push on errorpage, feedback, forms, navigation. Current state:

- errorpage: 100% (already was)
- display: 72.7%
- feedback: 72.4%
- forms: 72.7%
- navigation: 72.6%
- htmx: 75.6%
- layout: 74.2%
- **Overall: 67.7%** — target was 80%+, not attempted

### 3. Contract test comments — stale

`internal/contract/component_props_test.go` has comments `// display (23)` and `// forms (13)` but actual counts are now display(25) and forms(16). Comments not updated.

### 4. AGENTS.md — NOT updated for new components

- Display says "26 UI components" (now 27)
- Forms says "16 components" (now 19)
- Generated files says "64" (now 69)
- No mention of DataTable, FilterDropdown, Slider, or Rating anywhere in AGENTS.md conventions

---

## C) NOT STARTED

These were in the plan but were not attempted:

| #                                                                                   | Task                                                                                                 | Why Not Started                                  |
| ----------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| ~~5a~~                                                                              | ~~Coverage: errorpage handler edge paths~~ done (docs-health pass 2026-09-08)                        | ~~errorpage already at 100%~~                    |
| ~~5b~~ done — feedback snapshot_test.go:204 + coverage_boost tests; ratchet 96.7/94 | ~~Coverage: feedback StepIndicator + LoadingOverlay~~                                                | ~~Skipped — lower priority than new components~~ |
| ~~5c~~ done — forms/combobox_test.go:10 + radio tests; coverage ratchet             | ~~Coverage: forms Combobox + RadioGroup rendering~~                                                  | ~~Skipped~~                                      |
| ~~5d~~ done — navigation/sidebar_nav_test.go:11 + breadcrumb tests; ratchet         | ~~Coverage: navigation SidebarNav + Breadcrumbs JSON-LD~~                                            | ~~Skipped~~                                      |
| ~~T9~~                                                                              | ~~Blocks/composition examples (dashboard, login, settings)~~ done — recipes/dashboard login settings | ~~Deferred tier~~                                |
| ~~T10~~                                                                             | ~~`Validate() error` on props structs~~ **Won't implement — only ErrorPageProps v1.0.0.**            | ~~v1.0 prerequisite~~                            |
| ~~T11~~ **NOT-DO — TODO_LIST.md:139 row 34 deferred post-v1.0.**                    | ~~Move test helpers to `internal/testutil/`~~                                                        | ~~v1.0 prerequisite~~                            |
| ~~T12~~                                                                             | ~~Self-host htmx as default (ADR 0007)~~ done — ADR-0022 v2.0                                        | ~~v1.0 breaking change~~                         |
| ~~T13~~                                                                             | ~~Semantic token layer `bg-tc-primary` (ADR 0008)~~ done — templ-components-theme.css                | ~~v1.0 theming~~                                 |
| ~~T14~~                                                                             | ~~Remove deprecated aliases~~ done — removed v1.0-v2.0                                               | ~~v1.0 cleanup~~                                 |
| ~~T15~~                                                                             | ~~Compound component pattern (Trigger/Content/Close)~~ **Won't implement — ADR-0023.**               | ~~v2.0~~                                         |
| ~~T16~~                                                                             | ~~Native `<dialog>` for Modal/Drawer~~ done — ADR-0014                                               | ~~v2.0~~                                         |
| ~~T17~~                                                                             | ~~Headless/unstyled variants~~ **Won't implement — ADR-0021.**                                       | ~~v2.0~~                                         |
| ~~T18~~                                                                             | ~~CLI tool (`templ-components add <component>`)~~ done — cmd/tc                                      | ~~v2.0~~                                         |
| ~~T19~~                                                                             | ~~Demo/showcase site~~ done — Cloud Run demo                                                         | ~~Blocked~~                                      |
| T20 **→ TODO_LIST #28 (awesome-templ PR open 2026-10-31)**                          | `awesome-templ` PR                                                                                   | Blocked                                          |
| ~~T21~~ done — TODO_LIST.md:19 #29 templ.guide listing MERGED                       | ~~`templ.guide` listing~~                                                                            | ~~Blocked~~                                      |
| ~~T22~~                                                                             | ~~SSH tag signing config~~ done — v0.18.0 signed tag                                                 | ~~Blocked~~                                      |
| ~~T23~~                                                                             | ~~Visual regression testing (Playwright)~~ done — visualtest/                                        | ~~Blocked~~                                      |
| ~~T24~~                                                                             | ~~Slider component~~ done at `0cc5393`                                                               | ~~**DONE** (moved up from Tier 4)~~              |
| ~~T25~~                                                                             | ~~Rating component~~ done at `0cc5393`                                                               | ~~**DONE** (moved up from Tier 4)~~              |
| ~~T26~~                                                                             | ~~TagsInput component~~ done — v0.17.0                                                               | ~~Not started~~                                  |
| ~~T27~~                                                                             | ~~ContextMenu component~~ done — v0.17.0                                                             | ~~Not started~~                                  |
| ~~T28~~                                                                             | ~~Carousel component~~ done — v0.17.0                                                                | ~~Not started~~                                  |
| ~~T29~~                                                                             | ~~HoverCard component~~ done — v0.17.0                                                               | ~~Not started~~                                  |
| ~~T30~~                                                                             | ~~Calendar component~~ done — v0.17.0                                                                | ~~Not started~~                                  |

---

## D) TOTALLY FUCKED UP / MESSED UP

### 1. Shipped 4 components without golden tests

Every other component in the library has golden file tests (`testdata/*.golden`). None of the 4 new components (DataTable, FilterDropdown, Slider, Rating) have golden tests. This is a **library-wide invariant** that was silently broken. Golden tests are the first line of defense against visual regressions — without them, a CSS class change could silently break rendering and no test would catch it.

### 2. Shipped 4 components without BDD tests

The library uses behavior-driven tests to specify user-visible behavior. None of the 4 new components have BDD tests. The existing assertion tests verify markup presence, not behavior.

### 3. Shipped 4 components without a11y tests

No dedicated accessibility tests for the new components. Rating has sr-only labels and radio-based interaction, but there's no test asserting `aria-label`, keyboard behavior, or screen-reader text. DataTable has sort columns but no test asserting `aria-sort` on the rendered output. Slider has no test for `aria-valuenow`/`aria-valuemin`/`aria-valuemax`.

### 4. AGENTS.md not updated

AGENTS.md is the **single richest source of context** for AI sessions. It still says 26 display components, 16 form components, 64 generated files. New components (DataTable, FilterDropdown, Slider, Rating) have zero mention. This means the next AI session will not know these components exist.

### 5. README.md not updated

README has zero mentions of DataTable, FilterDropdown, Slider, or Rating. Consumers reading the README won't know these components exist.

### 6. SKILL.md component catalogue not updated

SKILL.md count was updated (84→88) but the per-package catalogue tables still say "display — 26 components" and "forms — 16 components" and don't list any of the new components.

### 7. Contract test comment counts stale

`// display (23)` should be `(25)`, `// forms (13)` should be `(16)`. Low severity but sloppy.

### 8. `.gitignore` BuildFlow gotcha reappeared

The AGENTS.md warns: "BuildFlow pre-commit `templ-generate` step re-appends `*_templ.go` to `.gitignore`". After the session commits, `.gitignore` has `!*_templ.go` as the last entry which is correct, but this should be verified after every commit cycle. It happened to be correct this time but could break on the next.

---

## E) WHAT WE SHOULD IMPROVE

### Process improvements

1. ~~**Follow the SKILL.md testing checklist for every new component.** The checklist exists for a reason — golden, a11y, BDD, edge, example, snapshot, coverage. We skipped ALL of them for 4 components. This is the #1 process failure.~~ done (docs-health pass 2026-09-08)

2. ~~**Update AGENTS.md in the same commit as the component.** AGENTS.md drift is the most common doc-rot pattern. It should be part of the definition of done.~~ done (docs-health pass 2026-09-08)

3. ~~**Don't optimize for commit count.** We shipped 4 components in 3 commits but each component is only 60-80% done. Better to ship 2 fully-tested components than 4 half-tested ones.~~ done (docs-health pass 2026-09-08)

4. ~~**Run the full verify suite BEFORE declaring done.** We ran `go test` and `golangci-lint`, but never checked coverage deltas, golden file existence, or integration test coverage for new components.~~ done (docs-health pass 2026-09-08)

5. ~~**Coverage push should have been attempted.** It was Tier 3 in the plan but got deprioritized in favor of Tier 4 new components. The Pareto principle says coverage push (4%/64%) outranks new components (20%/80%).~~ **Won't implement — 80% abandoned.**

### Code quality improvements

6. ~~**DataTable empty-rows fallback renders an empty table.** When `Rows` is empty and no `EmptyState` is set, it falls through to render a table with headers but no body rows. This may be intentional (consumer sees the structure) but should be documented.~~ done (docs-health pass 2026-09-08)

7. ~~**FilterDropdown coverage is 63.6%** — the `HxSwap` conditional branch and the `HxInclude`/`HxIndicator` conditionals are tested but the template rendering path for groups/disabled options is not.~~ done — forms/coverage boost* test.go

8. ~~**Rating interactive mode renders stars in reverse order** (high to low) for CSS `peer-checked` to work (since `~` selector only matches subsequent siblings). This is correct but non-obvious — should be commented.~~ done (docs-health pass 2026-09-08)

9. ~~**Rating has `peer-checked:text-amber-400 dark:peer-checked:text-amber-400`** — both light and dark are amber-400. This is intentional (amber-400 is visible on both backgrounds) but the dark mode compliance test flagged it until we added the explicit `dark:` variant.~~ done (docs-health pass 2026-09-08)

10. ~~**Slider uses native `accent-blue-600 dark:accent-blue-400`** — this is the modern CSS approach and works in all current browsers, but older browsers (pre-2022) don't support `accent-color`. Acceptable tradeoff for a 2026 library.~~ done (docs-health pass 2026-09-08)

11. **Breadcrumb `CurrentPath` uses exact string match** (`href == currentPath`). It doesn't handle trailing slashes, query params, or path prefixes. NavLink has the same limitation. This is consistent but could confuse consumers who expect `/users/` to match `/users`.

12. **HTMX retry `htmx.trigger()`** — the fix reads `hx-trigger` attribute and extracts the first word. This works for simple triggers (`click`, `change`) but may break for compound triggers (`change delay:500ms` → fires `change`). The behavior is correct for the common case but edge cases with multiple triggers (`click, change`) would only fire the first one.

---

## F) Top 50 Things to Get Done Next

### Critical (test debt from this session)

1. ~~**Golden tests for DataTable** — `display/testdata/datatable_basic.golden`, `datatable_sorted.golden`, `datatable_empty.golden`~~ done — v0.17.0
2. ~~**Golden tests for FilterDropdown** — `forms/testdata/filter_dropdown_basic.golden`, `filter_dropdown_with_value.golden`~~ done — v0.17.0
3. ~~**Golden tests for Slider** — `forms/testdata/slider_basic.golden`, `slider_with_value.golden`~~ done — v0.17.0
4. ~~**Golden tests for Rating** — `forms/testdata/rating_interactive.golden`, `rating_readonly.golden`~~ done — v0.17.0
5. ~~**A11y tests for DataTable** — assert `aria-sort` on sortable columns, `role="table"` semantics~~ done — display/datatable a11y test.go
6. ~~**A11y tests for Rating** — assert `role="radiogroup"`, `aria-checked`, sr-only "3 out of 5" text~~ done — forms/new components a11y test.go
7. ~~**A11y tests for Slider** — assert `aria-valuenow`, `aria-valuemin`, `aria-valuemax`~~ done — forms/new components a11y test.go
8. ~~**A11y tests for FilterDropdown** — assert `aria-label` propagation, label-input association~~ done — forms/new components a11y test.go
9. **BDD test for DataTable** — "user clicks sortable column → sees sort indicator change"
10. ~~**BDD test for Rating** — "user selects 4 stars → 4th radio is checked"~~ done — forms/new components bdd test.go
11. ~~**BDD test for FilterDropdown** — "user changes filter → hx-get fires"~~ done — forms/new components bdd test.go
12. ~~**Edge case tests for DataTable** — empty columns, nil rows, negative sort direction~~ done — display/datatable edge test.go
13. ~~**Edge case tests for Rating** — Max=0, Value > Max, negative Value~~ done — forms/rating test.go
14. ~~**Edge case tests for Slider** — Min > Max, Step=0, Value outside range~~ done — forms/slider test.go
15. ~~**Edge case tests for FilterDropdown** — empty options, all disabled options~~ done — forms/filter dropdown test.go
16. ~~**Example tests for FilterDropdown, Slider, Rating** (DataTable has one)~~ done — forms/new components example test.go
17. ~~**Snapshot tests for all 4 new components**~~ done — forms/new components snapshot test.go
18. ~~**Coverage tests for DataTable** — `dataTableSortURL` edge cases, `dataTableTypedHeaders` with no SortBaseURL~~ done — display/datatable coverage test.go
19. ~~**Coverage tests for FilterDropdown** — template rendering with groups, disabled options~~ done — forms/coverage boost* test.go
20. ~~**Coverage tests for Rating** — `pluralStars`, `ratingStarLabelClass`, read-only with Max=0~~ done — forms/coverage boost* test.go
21. ~~**Coverage tests for Slider** — `sliderInputClass`, error rendering path~~ done — forms/coverage boost* test.go

### Documentation debt

22. ~~**Update AGENTS.md** — display 26→27, forms 16→19, generated 64→69, add DataTable/FilterDropdown/Slider/Rating to conventions list~~ done — AGENTS.md
23. ~~**Update SKILL.md component catalogue** — display 26→27, forms 16→19, add DataTable/FilterDropdown/Slider/Rating rows with signatures~~ done — skill/SKILL.md
24. ~~**Update README.md** — add new components to the component catalogue section~~ done — README.md
25. ~~**Update contract test comments** — `// display (23)` → `(25)`, `// forms (13)` → `(16)`~~ done — TestDocsCountDrift
26. **Add DataTable to integration test** — `integration/composition_test.go` should render DataTable in a cross-package composition

### Coverage push (Tier 3 task from plan)

27. ~~**Coverage: feedback StepIndicator** — vertical orientation, edge case with 0 steps~~ done — coverage boost* test.go
28. ~~**Coverage: feedback LoadingOverlay** — full-screen overlay rendering~~ done — coverage boost* test.go
29. ~~**Coverage: forms Combobox** — filtering, keyboard nav, disabled state~~ done — coverage boost* test.go
30. ~~**Coverage: navigation SidebarNav** — JSON-LD, current path detection~~ done — coverage boost* test.go
31. ~~**Coverage: navigation Breadcrumbs** — JSON-LD with BaseURL, custom separator~~ done — coverage boost* test.go
32. ~~**Coverage: htmx GlobalErrorHandling** — retry counter, error history, announcer~~ done — coverage boost* test.go

### New components (Tier 4 remaining)

33. ~~**TagsInput component** — multi-value tag input with add/remove, keyboard accessible~~ done — v0.17.0
34. ~~**HoverCard component** — hover-triggered floating panel (like Tooltip but with rich content)~~ done — v0.17.0
35. ~~**ContextMenu component** — right-click menu with keyboard navigation~~ done — v0.17.0
36. ~~**Carousel component** — image/content carousel with prev/next, autoplay, keyboard accessible~~ done — v0.17.0
37. ~~**Calendar component** — full calendar grid with date selection, month navigation~~ done — v0.17.0

### Polish and hardening

38. ~~**Demo: add DataTable, FilterDropdown, Slider, Rating to the main demo page** (`demo.templ`) — currently only on `/forms`~~ done — examples/demo
39. **Recipe: DataTable with server-side sort** — `docs/recipes/datatable-server-sort.md` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
40. ~~**Recipe: HTMX filter bar with FilterDropdown** — `docs/recipes/htmx-filter-bar.md` (currently just a stub)~~ done — recipes/horizontal-filter-bar.md
41. ~~**Integration test: CSP nonce on all new components** — `integration/csp_nonce_test.go` should render FilterDropdown (has no nonce currently, but verify)~~ **Won't implement — moot no inline script.**
42. ~~**Fuzz test: RatingSize, Slider Min/Max** — verify no panics on arbitrary input~~ done — forms/fuzz test.go
43. **Benchmark: DataTable sort URL generation** — ensure no allocation regression **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
44. **Breadcrumbs: handle trailing slash** — `/users/` should match `/users` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
45. **HTMX retry: handle compound triggers** — `change delay:500ms` should fire `change`, not `change delay:500ms` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
46. **DataTable: add `HxGet`/`HxTarget` for server-side sort via HTMX** — currently sort links cause full page navigation
47. **FilterDropdown: add `Groups` support** — like `SelectProps.Groups` for optgroup rendering
48. **Rating: add half-star support** — common pattern in e-commerce ratings
49. **Slider: add `ShowTicks` option** — display tick marks for discrete values **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
50. ~~**Bump version to 0.17.0** — cut a release with all new components + bug fixes~~ done — v0.17.0

---

## G) Top 2 Questions

### Q1: Should we cut a v0.17.0 release now, or wait until the test debt (golden/BDD/a11y) is paid off?

The 4 new components work and pass all existing tests, but they're missing the full test matrix that every other component in the library has. Releasing now means consumers get working components, but the library's quality standard drops. The alternative is to spend 2-3 hours adding golden/BDD/a11y tests first, then release. **My recommendation: wait.** The test debt is 21 tasks (#1-#21 above) and can be knocked out in a focused session. Shipping components without golden tests violates a documented library-wide invariant.

### Q2: Should we prioritize coverage push (getting 4 packages from ~72% to 80%+) or finishing more new components (TagsInput, HoverCard, etc.)?

The Pareto plan ranked coverage push at 4%/64% impact and new components at 20%/80%. But we already shipped 4 new components. The coverage push would harden existing code that consumers already depend on, while new components expand the surface area that needs hardening. **My recommendation: coverage push first.** Hardening what exists beats expanding what's untested.
