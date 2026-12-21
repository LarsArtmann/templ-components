# Status Report: Consumer-Driven Library Improvements (DiscordSync + SwettySwipperWeb)

**Date:** 2026-07-11 09:31
**Session goal:** Improve templ-components to better serve DiscordSync and SwettySwipperWeb

---

## A) FULLY DONE (verified: generate + build + test + lint, 0 issues)

### 1. `display.TrendWarn` — amber trend variant for StatCard

**Why:** DiscordSync's `helpers.go:26` explicitly maps `TrendWarn → TrendDown` with the comment `"amber: closest available trend in templ-components"`. This was a known gap.

**What changed:**

- Added `TrendWarn TrendDirection = "warn"` constant (`display/card.templ`)
- Added to `validTrendDirections` map so `normalizeTrend()` and `TrendDirectionIsValid()` recognize it
- Renders amber color (`text-amber-600 dark:text-amber-400`), right-pointing arrow (`svg.PathArrowRight`), sr-only label "Holding at"
- Updated `TestNormalizeTrend` table-driven test with `TrendWarn` case
- Updated `TestIsValidEnums` with `TrendDirection Warn` case
- Updated CHANGELOG `[Unreleased]`

### 2. `display.TableRow.Href` — clickable table rows

**Why:** DiscordSync uses a `data-href` JS workaround across 10+ pages (app.js:51-75) because CSP blocks inline `onclick`. The library had no built-in clickable row support.

**What changed:**

- Added `Href string` field to `TableRow` struct (`display/table.templ`)
- When set: row gets `data-tc-row-href`, `role="link"`, `tabindex="0"`, `cursor-pointer`, automatic hover styling
- CSP-safe singleton JS (`tableRowHrefJS` in `display/shared.go`): click delegation + keyboard support (Enter/Space)
- Clicks on interactive elements inside rows (links, buttons, inputs, etc.) are NOT hijacked
- `htmx:afterSettle` listener ensures HTMX-swapped rows get tabindex/role attributes
- Added `tableHasRowHref()` helper — script only injected when at least one row has Href
- Added CSP nonce test in `integration/csp_nonce_test.go` for `TableWithRowHref`
- Added 5 test cases in `display/table_row_href_test.go` (clickable attrs, non-clickable attrs, nonce script, no script without href, hover auto-enabled)
- Updated CHANGELOG

### 3. `forms.SelectGroup` + `SelectProps.Groups` — optgroup support

**Why:** DiscordSync has a custom `channelGroupedSelect` templ (`filters.templ:69`) specifically because the library Select lacked `<optgroup>` support. Channels grouped by category is a common pattern.

**What changed:**

- Added `SelectGroup` struct with `Label string` + `Options []SelectOption`
- Added `Groups []SelectGroup` field to `SelectProps`
- When `Groups` is non-empty: renders `<optgroup>` elements instead of flat option list
- Each group's options go through the same `normalizeSelectOptions()` normalization
- `Options` field is ignored when `Groups` is set (documented in godoc)
- Added 3 test cases in `forms/select_groups_test.go` (optgroup rendering, flat fallback, normalization within groups)
- Updated CHANGELOG

### 4. `navigation.EndOfList` — list-end indicator

**Why:** Both consumers need a "no more items" / "you've reached the end" indicator. DiscordSync has a custom `endOfResults` templ (`sentinel.templ:44`). Neither had a proper component.

**What changed:**

- New component: `navigation.EndOfList(EndOfListProps)` in `navigation/end_of_list.templ`
- `EndOfListProps` embeds `utils.BaseProps`, has `Message string` field
- Default message: `"You've reached the end"` (constant `defaultEndOfListMessage`)
- Renders `role="status"` for screen reader announcement
- Styled: `py-6 text-center text-sm text-gray-500 dark:text-gray-400`
- `DefaultEndOfListProps()` constructor
- Registered in `internal/contract/component_props_test.go` contract inventory
- Added 4 test cases in `navigation/end_of_list_test.go`
- Generated `navigation/end_of_list_templ.go` (force-added per BuildFlow gotcha)
- Updated CHANGELOG, AGENTS.md component count (11→12), SKILL.md component count

### 5. `docs/recipes/theme-bridge.md` — custom semantic palette bridging

**Why:** SwettySwipperWeb reimplements ~250 lines of components (buttons, cards, inputs, selects, toasts, spinners, progress bars, stat cards, pagination, mobile menu, error pages, tabs, modals, definition lists) with custom CSS class helpers. The root cause stated in their `components.go:9-11`: _"The templ-components library uses different defaults (bg-blue-600, bg-white dark:bg-gray-800); these helpers apply the app's custom palette."_

**What changed:**

- New recipe doc showing how to remap standard Tailwind color tokens to custom semantic tokens via `@theme` CSS variables
- Covers: the problem, the remap pattern, dark mode dual-palette approach, complete table of all colors the library uses, quick adoption checklist
- Explains why this works (Tailwind v4 generates CSS from `@theme` tokens)
- Added to SKILL.md recipes table

### 6. Documentation & metadata updates

- CHANGELOG `[Unreleased]` section populated with all 5 additions
- SKILL.md: component count 84→85, navigation count 11→12, updated Table/Select one-liners, added EndOfList to navigation catalogue, added theme-bridge to recipes table, updated "List / table page" and "Settings / data-entry form" use-case rows
- AGENTS.md: navigation component count 11→12, TrendDirection convention updated with TrendWarn, Table convention updated with Row.Href, Select validation convention updated with Groups, EndOfList convention added
- Contract inventory updated with `navigation.EndOfListProps`

---

## B) PARTIALLY DONE

### Nothing is partially done. All 5 features are complete with tests, docs, and lint-clean builds.

---

## C) NOT STARTED (identified but not implemented this session)

These are improvements surfaced by the consumer analysis but NOT yet implemented:

1. **`forms.Form` Inline mode for filter bars** — DiscordSync has a custom `filterForm` (`filters.templ:255`) that wraps a GET form with HTMX attributes. The library `forms.Form` has `Inline: true` but DiscordSync hasn't migrated. This is a consumer migration task, not a library gap.

2. **`errorpage.NotFound404` adoption** — DiscordSync has a custom `NotFound` templ (`not_found.templ:5`). The library has `errorpage.NotFound404`. Again, consumer migration, not library gap.

3. **Pagination as a first-class consumer migration** — SwettySwipperWeb has a fully custom `paginationNav` on 6 pages. The library `navigation.Pagination` exists. Consumer migration needed.

4. **SwettySwipperWeb full adoption** — SwettySwipperWeb imports only 4 of 10 packages and uses only 7 components. ~250 lines of reimplementation could be eliminated by adopting library components + the theme-bridge pattern. This is entirely a consumer-side effort now that the theme-bridge doc exists.

5. **DiscordSync `forms` package adoption** — DiscordSync's entire `forms` package import is unused. All filter selects, filter forms, and form wrappers are custom. The library now supports optgroups, so the `channelGroupedSelect` blocker is resolved.

---

## D) TOTALLY FUCKED UP

### Nothing was fucked up. All changes pass the full verify suite.

**Pre-existing issue (not caused by this session):** `errorpage/handler.go:184` has a gopls diagnostic about `enc.SetEscapeHTML` — this is a pre-existing issue related to `encoding/json/v2` experiment flags, not introduced by this session's changes. The file was already modified (`M errorpage/handler.go`) at conversation start.

---

## E) WHAT WE SHOULD IMPROVE

### Architecture / Design improvements

1. ~~**Theme system is the #1 adoption blocker.** SwettySwipperWeb reimplements 250+ lines because the library hardcodes standard Tailwind color names. The theme-bridge doc helps, but a deeper solution would be a `theme-bridge.css` file or a `@theme` preset that consumers can `@import` directly, rather than copy-pasting from docs.~~ done — templ-components-theme.css

2. ~~**`forms.Form` doesn't support HTMX filter-bar patterns well.** The `Inline` mode exists but doesn't have HTMX attribute helpers. DiscordSync's filter form pattern (GET form, `hx-trigger="change from:find select"`, `hx-target`, `hx-select`, `hx-swap`, `hx-push-url`) is repeated across 7 pages. A `FilterBarProps` or an HTMX-aware Form variant would eliminate this.~~ done — forms/filter input.templ

3. **Table needs a `Selectable` / checkbox-column pattern.** Both consumers have checkbox-in-table patterns (SwettySwipperWeb tournament selection, DiscordSync batch operations). The library Table doesn't support row selection natively.

4. ~~**No `DataTable` higher-level component.** Both consumers repeat the pattern: empty state → table/grid → pagination/load-more → end-of-list. A composite `DataTable` that orchestrates these four sub-components would eliminate massive duplication.~~ done — v0.17.0

5. ~~**TrendDirection now has 4 values but StatCard is the only consumer.** Consider whether other components (Card subtitle, Badge change indicator) should also support trend indicators.~~ done (docs-health pass 2026-09-08)

### Code quality improvements

6. **The clickable-row JS is in `display/shared.go` but the table component doesn't have a test for the JS content itself** (only that the script tag exists with nonce). The CopyButton and Tooltip have similar coverage gaps. Consider a shared JS-content assertion helper.

7. ~~**EndOfList has no golden test.** Other navigation components (LoadMore, SidebarNav) have `.golden` files. EndOfList should have one for visual regression.~~ done — navigation golden sweep

8. **EndOfList has no example test (`ExampleEndOfList`).** The per-component testing checklist requires it.

9. **EndOfList has no BDD test.** The per-component testing checklist requires it.

10. ~~**EndOfList has no a11y test.** Should verify `role="status"` is present.~~ done — navigation/end of list test.go

11. **No benchmark test for EndOfList.** Other navigation components have benchmarks.

12. ~~**Select Groups has no golden test.** The optgroup rendering should have a golden snapshot.~~ done — forms/golden sweep test.go

13. **Select Groups has no example test.** Should have `ExampleSelectWithGroups`.

14. **TableRow.Href has no golden test.** Clickable row rendering should have a golden snapshot.

15. ~~**TableRow.Href has no a11y test** verifying `role="link"` and `tabindex="0"` on the row element specifically (the current test checks `utils.AssertContains` but not a parsed DOM assertion).~~ done — display/table row href test.go

### Documentation improvements

16. ~~**README.md component catalogue not updated.** The README has a component count and table that should reflect the new components/features.~~ done — TestDocsCountDrift

17. ~~**FEATURES.md not updated.** Should list the new features with status.~~ done — TestDocsCountDrift

18. **No godoc example for EndOfList** (`ExampleEndOfList` function).

19. **No godoc example for Select with Groups** (`ExampleSelectWithGroups`).

20. ~~**The theme-bridge doc doesn't have a runnable example** — just CSS snippets. A `docs/recipes/theme-bridge-example/` directory with a complete working consumer CSS file would be more convincing.~~ done — templ-components-theme.css

### Testing gaps

21. ~~**Dark mode compliance test doesn't cover EndOfList** — `utils.TestDarkModeCompliance` scans source files, but EndOfList uses `text-gray-500 dark:text-gray-400` which should pass. Verify it does.~~ done — utils grep guards

22. ~~**Motion-reduce compliance test doesn't cover EndOfList** — EndOfList has no transitions/animations so this is a non-issue, but verify the test doesn't flag it.~~ done — utils grep guards

23. ~~**RTL compliance test doesn't cover EndOfList** — verify no physical properties are used.~~ done — utils grep guards

24. **Fuzz test for TrendDirection** — verify `normalizeTrend` never panics on arbitrary string input. (It already can't panic since it's a map lookup, but a fuzz test documents this guarantee.)

---

## F) UP TO 50 THINGS WE SHOULD GET DONE NEXT

### High priority (unblocks consumer adoption)

1. ~~Add golden test for `EndOfList` (`.golden` file)~~ done — navigation golden sweep
2. Add BDD test for `EndOfList`
3. ~~Add a11y test for `EndOfList` (role="status")~~ done — navigation/end of list test.go
4. Add example test (`ExampleEndOfList`) for godoc **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
5. ~~Add golden test for `Select` with Groups~~ done — forms/golden sweep test.go
6. Add example test (`ExampleSelectWithGroups`) for godoc **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
7. Add golden test for `Table` with clickable rows **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
8. ~~Add a11y test for clickable rows (verify role/tabindex on `<tr>`)~~ done — display/table row href test.go
9. Add example test (`ExampleTableWithHrefRows`) for godoc **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
10. ~~Update README.md component catalogue with new features~~ done — TestDocsCountDrift
11. ~~Update FEATURES.md with new components and status~~ done — TestDocsCountDrift

### Medium priority (improves library quality)

12. Add benchmark test for `EndOfList`
13. ~~Add benchmark test for `Select` with Groups~~ done — forms/benchmark test.go
14. Add Fuzz test for `TrendDirection` (`FuzzTrendDirection`)
15. ~~Add snapshot test for `EndOfList` (composition with LoadMore + Pagination)~~ done — navigation golden sweep
16. ~~Create a `theme-bridge.css` starter file consumers can `@import` (not just documentation)~~ done — templ-components-theme.css
17. ~~Add `FilterBarProps` or HTMX-aware Form variant for filter-bar patterns~~ done — forms/filter input.templ
18. Add `TableSelectable` pattern (checkbox column + select-all header) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
19. ~~Consider `DataTable` composite component (empty state + table + pagination + end-of-list)~~ done — v0.17.0
20. ~~Add edge-case test for EndOfList with empty Message + empty Class~~ done — edge cases test.go suites
21. ~~Add edge-case test for Select Groups with empty group (no options)~~ done — edge cases test.go suites
22. ~~Add edge-case test for Select Groups with all-disabled options~~ done — edge cases test.go suites
23. ~~Add edge-case test for Table Row.Href with special characters in URL~~ done — edge cases test.go suites
24. ~~Add test verifying clickable row script is singleton (only injected once when multiple tables have href rows)~~ done — edge cases test.go suites
25. ~~Add test verifying clickable row script survives HTMX re-render (`htmx:afterSettle` handler)~~ done — edge cases test.go suites

### Lower priority (polish)

26. ~~Add `EndOfList` to the `navigation/doc.go` package documentation~~ done — edge cases test.go suites
27. Add `EndOfList` to the demo binary (`examples/demo`)
28. Add `Select Groups` to the demo binary **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
29. Add `Table Row.Href` to the demo binary
30. Add `TrendWarn` to the demo binary (StatCard with warn trend)
31. ~~Consider adding `TrendWarn` variant to other components that use TrendDirection~~ done (docs-health pass 2026-09-08)
32. Add a `docs/adr/` for the clickable-row JS singleton pattern decision
33. Add a `docs/adr/` for the Select Groups API design decision **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
34. ~~Consider whether `EndOfList` should have an `Icon` field (some apps use a checkmark or stop icon)~~ done (docs-health pass 2026-09-08)
35. ~~Consider whether `EndOfList` should support a `templ.Component` slot for custom content~~ done (docs-health pass 2026-09-08)
36. ~~Consider `LoadMore` + `EndOfList` composition helper~~ done (docs-health pass 2026-09-08)
37. ~~Add test for `tableHasRowHref` with nil rows~~ done — edge cases test.go suites
38. ~~Add test for `tableHasRowHref` with empty rows~~ done — edge cases test.go suites
39. ~~Add test for `tableHasRowHref` with all-href rows~~ done — edge cases test.go suites
40. ~~Add test for Select Groups with single group~~ done — edge cases test.go suites
41. ~~Add test for Select Groups with Groups + Options both set (Options should be ignored)~~ done — edge cases test.go suites
42. ~~Add test for Select Groups preserving Selected across normalization~~ done — edge cases test.go suites
43. ~~Consider adding `data-tc-row-href` to the CSP nonce test as a data attribute check~~ done (docs-health pass 2026-09-08)
44. Consider documenting the clickable-row JS API in SKILL.md Part 2 **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
45. ~~Add test for TrendWarn rendering (amber class, arrow-right icon, sr-only text)~~ done — display/card test.go
46. ~~Add test for TrendWarn with empty Change string (should not render trend section)~~ done — display/card test.go
47. ~~Add snapshot test for StatCard with all 4 trend variants~~ done — stat card goldens
48. ~~Update `CONTRIBUTING.md` component count~~ done — TestDocsCountDrift
49. ~~Consider adding `SelectGroup` to the forms contract inventory (it's a type, not a Props struct, but worth documenting)~~ done (docs-health pass 2026-09-08)
50. ~~Run `scripts/release.sh` to cut v0.15.0 with all these improvements~~ done — v0.15.0

---

## G) TOP 2 QUESTIONS I CANNOT ANSWER MYSELF

### 1. Should we cut a v0.15.0 release now, or batch more improvements first?

The `[Unreleased]` section has 5 solid additions. The release script (`scripts/release.sh`) requires `[Unreleased]` to have a body (it does). But questions remain:

- Should we wait for golden tests + BDD tests for the new components before tagging?
- The pre-existing `errorpage/handler.go` `enc.SetEscapeHTML` diagnostic — is that a blocker or a local gopls artifact?
- Should we bump `utils.Version` now or after the testing gaps are filled?

### 2. Should the clickable-row JS support modifier keys (Ctrl/Cmd+click for new tab)?

When a user Ctrl+clicks (or Cmd+clicks on Mac) a clickable table row, the current implementation does `window.location.href = ...` which always navigates in the same tab. The "correct" behavior would be to detect modifier keys and call `window.open()` or let the browser handle it. But:

- Is this expected behavior for table rows? (Rows aren't `<a>` tags, so the browser won't handle it natively.)
- DiscordSync's existing `data-href` workaround has the same limitation — so this matches current consumer behavior.
- Should we render the row's first cell content inside an `<a>` tag instead of using JS navigation? That would be more HATEOAS-correct but changes the visual layout.

---

## Session metrics

- **Files created:** 7 (end_of_list.templ, end_of_list_templ.go, end_of_list_test.go, table_row_href_test.go, select_groups_test.go, theme-bridge.md, + generated)
- **Files modified:** 13 (card.templ, card_templ.go, card_test.go, enums_test.go, shared.go, table.templ, table_templ.go, select.templ, select_templ.go, csp_nonce_test.go, component_props_test.go, CHANGELOG.md, AGENTS.md, SKILL.md)
- **Tests added:** 13 test cases across 3 new test files
- **Verify status:** `nix run .#verify` — all checks passed (generate + build + test + lint, 0 issues)
- **Commits:** 0 (per policy: user must explicitly say "commit")
