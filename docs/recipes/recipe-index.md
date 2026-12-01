# Recipe Index

Practical guides for common templ-components patterns.

| Recipe                                                        | What you learn                                                                                |
| ------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| [AppShell Dashboard Layout](appshell-dashboard-layout.md)     | Sidebar + header + main app shell in 5 lines — the #1 admin layout pattern                    |
| [Grid Blowout Prevention](grid-blowout-minmax.md)             | Why every grid column uses `minmax(0,1fr)` not bare `1fr` — the #1 grid footgun               |
| [Table Inside Card](table-in-card.md)                         | Flush + compact padding for table-in-card layouts (the admin dashboard pattern)               |
| [Custom Table Rows](custom-table-rows.md)                     | Table.Body slot for custom `<tr>` rendering + TypedHeaders for sortable columns               |
| [Accessible Clickable Rows](accessible-clickable-rows.md)     | `Row.Href` is a convenience, not the link — pair every clickable row with a real `<a>`        |
| [Bounding Unbounded Tables](bounding-tables.md)               | Cap + ListNote truncation notice, or Pagination/LoadMore — never render every row             |
| [Custom 404 Page](custom-404-page.md)                         | NotFound404 component with custom links, search, and HTTP handler integration                 |
| [Error Pages](error-pages.md)                                 | Family-aware error pages: status→family mapping, per-code copy, HTMX branch, noindex shell    |
| [Cursor Pagination](cursor-pagination.md)                     | Cursor-based "Load more" pattern with HTMX infinite scroll                                    |
| [Horizontal Filter Bar](horizontal-filter-bar.md)             | Compact horizontal filter form with Form.Inline (or Form Layout: Grid)                        |
| [Container Queries](container-queries.md)                     | The 8 `ContainerAware` components and the `@container` wrapper contract                       |
| [Fluid Typography](fluid-typography.md)                       | `.tc-fluid-*` classes: text that scales with its container via `cqi` units                    |
| [HTMX Error Feedback](server-rendered-htmx-error-feedback.md) | Server-rendered toast/error pipeline for HTMX responses                                       |
| [Server-Side Validation](server-side-validation.md)           | Dual-transport form validation round-trip (200-OK error fragments)                            |
| [File Uploads](file-upload.md)                                | Multipart uploads over wire — `Enctype` + `FileInput` + one handler, both dialects            |
| [Multi-Step Forms](multi-step-forms.md)                       | Server-owned wizard state machine — `StepIndicator` + per-step wired fragments, both dialects |
| [Split Identity Page](split-identity-page.md)                 | Two-zone status page (identity + actions) with Eyebrow + Scrollback                           |
| [Legal Pages](legal-pages.md)                                 | Imprint + Privacy Policy screens from one `ResponsibleParty` — contents list, anchors, i18n   |
| [Vendored Tailwind Scanning](vendored-tailwind-scanning.md)   | Deterministic `@source` scanning for vendored consumers (class-inventory file)                |
| [Dogfooded Marketing Page](dogfood-marketing-page.md)         | The site sells the library through the library — derived counts, self-render, dark overrides  |
