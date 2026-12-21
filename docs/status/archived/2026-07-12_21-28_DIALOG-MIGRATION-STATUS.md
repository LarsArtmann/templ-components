# Status Report: `<dialog>` Migration for Modal & Drawer

**Date:** 2026-07-12 21:28
**Session Goal:** Migrate Modal and Drawer from custom JS overlay system to native `<dialog>` + `showModal()`

---

## a) FULLY DONE

### `<dialog>` migration — complete and verified

| Step                   | What                                                                                                                                                                                                                                                                                                                 | Status |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| CSS foundation         | Dialog reset, `::backdrop` animation, modal scale profile, drawer slide profile, `@starting-style` entrance, `allow-discrete` exit, motion-reduce override, `prefers-reduced-transparency`                                                                                                                           | ✅     |
| shared.go rewrite      | Removed ~190 lines of JS generation (`overlayCloseJS`, `overlayOpenJS`, `overlayTrapJS`, `overlayJS`, `overlayPanelConfig`, `modalPanelConfig`, `drawerPanelConfig`, `jsClassArgs`, `focusableSelector`). Added `overlayDialogJS` (~20 lines). Removed `strings` import. `overlayShellProps` simplified 11→8 fields. | ✅     |
| shared.templ rewrite   | `<div role="dialog">` → `<dialog>`. Removed backdrop `<div>`. Removed `overlayPanel` sub-template (inlined into dialog). `dialogHeader` unchanged.                                                                                                                                                                   | ✅     |
| modal.templ            | Merged panel classes into single `dialogClass`. Added `tc-modal` CSS hook.                                                                                                                                                                                                                                           | ✅     |
| drawer.templ           | Same. Added `tc-drawer` hook + `side` field → `data-side` attribute. Removed `transitionTransform`, `start-0`/`end-0`/`translate-x-*` (CSS handles all).                                                                                                                                                             | ✅     |
| Test updates (6 files) | `modal_test.go`, `coverage_test.go`, `a11y_test.go`, `bdd_test.go`, `edge_cases_test.go`, `rtl_test.go` — all assertions updated for `<dialog>` element, `data-tc-open`, `data-side`                                                                                                                                 | ✅     |
| Integration CSP test   | Added Modal + Drawer entries to `TestAllInlineScriptsHaveNonce`                                                                                                                                                                                                                                                      | ✅     |
| AGENTS.md              | Updated 4 entries: modal focus save/restore → native dialog, drawer description, overlayShellProps field count, overlay JS sync note                                                                                                                                                                                 | ✅     |
| Full verify            | `templ generate + go build + go test + golangci-lint` — all pass, 0 issues                                                                                                                                                                                                                                           | ✅     |

**Net result: 348 insertions, 531 deletions across 15 files.** ~180 lines of JavaScript eliminated from the library.

### What the browser now handles natively (previously custom JS):

- Focus trapping (Tab cycling between first/last focusable)
- Escape key dismissal
- Focus save and restore (return focus to trigger element)
- Top-layer rendering (no z-index management)
- `::backdrop` dimming layer (no custom backdrop div)
- `inert` on rest of page (native to `showModal()`)
- `aria-hidden` lifecycle (native to `<dialog>`)

---

## b) PARTIALLY DONE

Nothing partially done. The migration is either complete or not started.

---

## c) NOT STARTED

### Critical miss: CHANGELOG `[Unreleased]` is EMPTY

The AGENTS.md rule states: "Keep `[Unreleased]` warm at all times." I forgot to add the changelog entry. The release script will refuse to cut a version with an empty `[Unreleased]`.

### Other not-started items from the broader plan

These are from the 16-task Pareto plan in `docs/planning/2026-07-12_19-00_MODERN-BROWSER-INTEGRATION.md`, not from this session's scope. Listed for completeness:

1. ~~Tests for the other 14 browser enhancements (image `decoding`/`fetchpriority`, input `enterkeyhint`/`inputmode`, etc.)~~ done — modern standards test.go
2. ~~`field-sizing: content` integration into Textarea component~~ done — custom.css tc-auto-grow
3. ~~`SrcSet`/`Sizes` fields on ImageProps~~ done — image srcset.golden
4. ~~`hx-validate` on Form component~~ done — FormProps.Validate
5. ~~`<search>` element wrapper for search inputs~~ done — InputSearch search element
6. ~~`content-visibility: auto` on Table body rows~~ done — table lazy rows.golden
7. ~~ADR for Popover API blocked on Anchor Positioning~~ **Won't implement — superseded ADR-0017.**
8. Speculation Rules helper component
9. ~~Custom Select styling with `appearance-none`~~ done — SelectProps.Stylable
10. MobileMenu Popover API migration
11. Consumer migration guide for browser features

---

## d) TOTALLY FUCKED UP

**Nothing is fucked up.** All code compiles, all tests pass, lint is clean. But there are things I should have caught (see section e).

---

## e) WHAT WE SHOULD IMPROVE

### Things I noticed but didn't fix during this session

1. ~~**CHANGELOG `[Unreleased]` is empty** — I violated a documented rule. Should have added the entry immediately after the migration.~~ done — CHANGELOG v0.18.0

2. ~~**Popover still uses `role="dialog"` with custom JS** — `display/popover.templ` still has 40 lines of JS for open/close + click-outside + Escape. It could potentially benefit from the `<dialog>` element too, though it's a different UX pattern (positioned relative to trigger, not centered). The Popover API + Anchor Positioning migration was correctly rejected (not Baseline yet), but `<dialog>` could still simplify it.~~ done — ADR-0017

3. ~~**Dropdown has 53 lines of custom JS** — Same pattern as the old overlay: open/close, click-outside, arrow-key nav. Not a `<dialog>` candidate (positioned relative to trigger), but a future Popover API migration target.~~ done — ADR-0017

4. ~~**ContextMenu has custom JS** — Same category as Dropdown.~~ done — ADR-0017

5. ~~**No golden test for Modal or Drawer** — There are golden files for badge, card, table, image, popover, but NOT for modal/drawer. A golden file would catch unexpected HTML structure changes in CI. The existing string-contains tests verify attributes but don't catch structural regressions.~~ done — display/testdata modal.golden

6. ~~**`OverlayKindIsValid` enum test still exists** — The `OverlayKind` type and its validation are still valid (used for `componentName()` routing), but the enum is now less meaningful since both kinds produce `<dialog>` elements. Not broken, just worth noting the enum's purpose shifted.~~ done (docs-health pass 2026-09-08)

7. ~~**Drawer CSS uses `100dvh`** — Dynamic viewport height is Baseline since 2023, but `dvh` can cause content jumps on mobile when the address bar shows/hides. The previous implementation used `h-full` (100% of parent). This is a behavior change for consumers. Worth documenting.~~ done (docs-health pass 2026-09-08)

8. ~~**`<dialog>` not-open is `display: none`** — Previously, modal/drawer content was in the DOM with `opacity-0` (visible to crawlers, readable by screen readers in some configs, queryable by JS). Now, closed dialogs are `display: none` (invisible to everything until `showModal()`). This is BETTER for most cases but a behavior change. Not documented in CHANGELOG or AGENTS.md.~~ done (docs-health pass 2026-09-08)

9. ~~**The `tcOpenModal(id)` / `tcCloseModal(id)` JS functions use `window.*` assignment** — These are globally scoped. If a consumer has their own `tcOpenModal`, it gets overwritten. The singleton guard prevents double-definition from multiple component instances, but not from consumer code. Low risk but worth noting.~~ done (docs-health pass 2026-09-08)

10. ~~**CSS `.tc-overlay` class name namespace** — I introduced `.tc-overlay`, `.tc-modal`, `.tc-drawer` as CSS class hooks. These are in `templates/app.css` (consumer-facing starter file). If a consumer doesn't copy these CSS rules, the dialogs will have no animations (snap open/close) and no backdrop dimming. The `::backdrop` is styled via CSS, not via the dialog element's default. This is a coupling: the Go component depends on CSS classes that live in a starter template. This matches the existing `.tc-*` pattern (`.tc-auto-grow`, `.tc-snap-x`, etc.) but should be documented.~~ done (docs-health pass 2026-09-08)

11. ~~**I didn't test with HTMX swap scenarios** — The singleton guard (`window.tcOverlayModalAttached`) prevents double-binding, but the IIFE runs per-instance. If HTMX swaps in a new `<dialog>` with `data-tc-open="true"`, the new IIFE correctly calls `showModal()`. But if HTMX swaps in a dialog WITHOUT `data-tc-open`, and the old dialog was already open via JS... the old one stays open and the new one is closed. This is correct server-driven behavior but I only verified via Go tests, not actual HTMX.~~ done — visualtest e2e

12. ~~**`overlayShellProps.side` field uses `DrawerSide` type** — This couples `overlayShellProps` to `DrawerSide` even when used for Modal (zero value). Not broken, but slightly leaky abstraction. Could use `string` and let Drawer pass `string(props.Side)`.~~ done (docs-health pass 2026-09-08)

---

## f) Up to 50 Things We Should Get Done Next

### Immediate (this session's loose ends)

1. ~~**Add CHANGELOG `[Unreleased]` entry** for the `<dialog>` migration~~ done — CHANGELOG v0.18.0
2. ~~**Add golden test files** for Modal (`testdata/modal.golden`) and Drawer (`testdata/drawer.golden`)~~ done — display/testdata modal.golden
3. ~~**Document `100dvh` behavior change** in AGENTS.md (drawer height)~~ done — AGENTS.md
4. ~~**Document `display: none` behavior change** in AGENTS.md (closed dialog visibility)~~ done — AGENTS.md
5. ~~**Document `.tc-overlay`/`.tc-modal`/`.tc-drawer` CSS dependency** in AGENTS.md~~ done — AGENTS.md
6. ~~**Run the SKILL.md drift-guard test** to check if component docs need updating~~ done — TestSkillComponentCount
7. ~~**Update SKILL.md** Modal/Drawer descriptions to mention `<dialog>`~~ done — skill/SKILL.md

### Browser modernization plan (from the 16-task Pareto plan)

8. ~~**Write tests for all 14 shipped browser enhancements** (image, input, layout, htmx)~~ done — modern standards test.go
9. ~~**Integrate `field-sizing: content` into Textarea** — add `AutoGrow bool` field~~ done — custom.css tc-auto-grow
10. ~~**Add `SrcSet` and `Sizes` fields to ImageProps**~~ done — image srcset.golden
11. ~~**Add `hx-validate` to Form component**~~ done — FormProps.Validate
12. ~~**Wrap search inputs in `<search>` element** — `Search bool` on InputProps~~ done — forms/input.templ
13. ~~**Apply `content-visibility: auto` to Table body rows** — `VirtualScroll bool`~~ done — table lazy rows.golden
14. ~~**Write ADR 0014: Popover API blocked on Anchor Positioning**~~ **Won't implement — superseded ADR-0017.**
15. ~~**Add `EnterKeyHint` field to TextareaProps**~~ done — EnterKeyHintType
16. **Add Speculation Rules helper component** (`htmx.SpeculationRules`) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
17. ~~**Style Select with `appearance-none` + custom arrow**~~ done — SelectProps.Stylable
18. **Migrate MobileMenu to Popover API** (blocked on Anchor Positioning Baseline) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
19. **Write consumer migration guide** for browser features **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
20. **CSS Anchor Positioning spike + prototype** **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
21. ~~**`light-dark()` architectural assessment ADR**~~ **Won't implement — rejected revisit 2027.**

### Further `<dialog>` / overlay improvements

22. ~~**Investigate `<dialog>` migration for Popover component** — it has 40 lines of JS~~ **Won't implement — superseded ADR-0017.**
23. ~~**Investigate `<dialog>` migration for Dropdown** — it has 53 lines of JS~~ done — ADR-0017
24. ~~**Investigate `<dialog>` migration for ContextMenu**~~ done — ADR-0017
25. **Add HTMX `hx-on` support for dialog close events** — consumers may need to run server calls on close
26. **Test `<dialog>` with HTMX boosted links** — does `showModal()` survive `hx-boost`?
27. **Add `autofocus` support to Modal/Drawer** — `<dialog>` supports `autofocus` natively **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
28. **Consider `dialog method="dialog"` for non-modal dialogs** — dismissable without JS
29. **Add `returnValue` support** — `dialog.close(returnValue)` for form dialogs **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
30. **Test nested dialogs** — `<dialog>` inside `<dialog>` (settings dialog inside a modal)
31. **Add CSS `:has()` selector for dialog-open body scroll lock** — `body:has(dialog[open]) { overflow: hidden; }`
32. **Document that `<dialog>` + `<form method="dialog">` enables form-close-on-submit** without any JS

### Testing & quality

33. **Add browser-based E2E test** — Playwright/Cypress test for actual `showModal()` behavior
34. **Add test for backdrop-click-to-close** — currently only tested via Go string assertion, not browser **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
35. **Add test for focus trap** — verify Tab cycles within dialog (native, but should verify)
36. **Add test for focus restore** — verify focus returns to trigger after close **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
37. **Add test for Escape-to-close** — verify native Escape behavior works
38. ~~**Add test for `prefers-reduced-motion`** — verify animations disabled~~ done — templates/custom.css
39. **Add test for `prefers-reduced-transparency`** — verify backdrop opacity increases **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
40. ~~**Add test for RTL drawer** — verify `margin-inline` positioning mirrors correctly~~ done — display/rtl test.go
41. **Add test for forced-colors mode** — verify dialog border visibility **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
42. **Benchmark dialog render performance** vs old overlay div approach **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
43. **Add fuzz test for `overlayDialogJS`** — verify no JS injection via ID
44. **Add test for multiple modals on same page** — singleton guard + multiple IIFEs

### Documentation & developer experience

45. **Update `docs/javascript-guide.md`** — add `<dialog>` as the top rung of the decision ladder
46. ~~**Update `docs/research/modern-browser-capabilities.md`** — mark `<dialog>` as DONE~~ done — modern-browser-capabilities.md
47. ~~**Write ADR for `<dialog>` migration** — document why we chose `<dialog>` over Popover API~~ done — ADR-0014
48. ~~**Update `README.md` component catalogue** — Modal/Drawer now native dialog~~ done — README.md
49. **Add `docs/recipes/dialog-forms.md`** — pattern for forms inside `<dialog>` with `method="dialog"` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "Archived report residue, week of 2026-07-06" row**
50. **Create consumer migration note** — `<dialog>` changes: closed = `display:none`, `showModal()` required, `::backdrop` styling in CSS

---

## g) Top 2 Questions I Cannot Answer Myself

### 1. Should Popover/Dropdown/ContextMenu also migrate to `<dialog>`?

Popover (40 lines JS), Dropdown (53 lines JS), and ContextMenu all have the same custom overlay pattern. `<dialog>` would give them free focus trapping, Escape, and top-layer. BUT these components are trigger-relative (positioned next to a button), and `<dialog>` centers in the viewport by default. Without CSS Anchor Positioning (not Baseline), we'd need JS `getBoundingClientRect()` for positioning — which is what the Popover API migration was rejected for. The question: **is a viewport-centered dropdown acceptable, or must it stay trigger-relative?** This is a UX/product decision I can't make.

### 2. Should the `.tc-overlay`/`.tc-modal`/`.tc-drawer` CSS live in `templates/app.css` or be injected by the Go component?

Currently, the dialog animations and `::backdrop` styling live in `templates/app.css` (a consumer-copied starter file). If a consumer doesn't copy these rules, dialogs open with no animation and no backdrop dimming. Two options:

- **A) Keep in app.css** — matches existing `.tc-*` pattern, consumer controls styling, but creates a hidden dependency
- **B) Inject via `layout.Style()` component** — component self-contains its CSS, but adds a `<style>` tag per page and breaks the "CSS lives in CSS files" principle

This is an architectural decision about the library's CSS distribution model. I can't resolve it without understanding the consumer preference.
