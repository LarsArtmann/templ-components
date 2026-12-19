# Tailwind CSS v4+ Adoption Guide

**The standard for all LarsArtmann projects.** Tailwind v4+ (latest), CSS-first
config, no Node.js runtime, no DaisyUI. Small custom `.css` only where Tailwind
doesn't cover something.

---

## Why Tailwind v4+?

| Benefit                 | Details                                                                                                                                          |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| **No Node.js required** | Build step is a single Go-callable or standalone binary (`@tailwindcss/cli`). No `package.json`, no `node_modules`.                              |
| **CSS-first config**    | No `tailwind.config.js`. Everything lives in CSS via `@import "tailwindcss"` and `@theme`.                                                       |
| **`@source` scanning**  | Point Tailwind at any directory — including vendored Go modules — and it extracts class names from `.templ`, `.go`, `.html` files automatically. |
| **`@theme` overrides**  | Recolor the entire design system by overriding `--color-*` variables. One line changes every `bg-blue-600` globally.                             |
| **Dark mode**           | `dark:` variants follow `prefers-color-scheme` by default (zero-config). Optional `@custom-variant` for toggle strategy.                         |
| **Zero runtime JS**     | Pure CSS output. No Alpine.js, no DaisyUI JS, no hydration. Server-rendered HTML just works.                                                     |

---

## Setup (recommended)

The library lives in your Go module tree, and Tailwind can read it from there.
Run `go mod vendor` before Tailwind, then point two native lines at the vendor
tree (ADR-0050):

```css
/* app.css */
@import "tailwindcss" source(none);

/* Your own templates. Every path below is relative to THIS file. */
@source "../internal/**/*.templ";
@source "../internal/**/*.go";

/* The library: every class its components can emit ... */
@source "../vendor/github.com/larsartmann/templ-components";
/* ... and its hand-written CSS, which `go mod vendor` ships in layout/styles/. */
@import "../vendor/github.com/larsartmann/templ-components/layout/styles/templ-components.css";

@custom-variant dark (&:where(.dark, .dark *));
```

That is the whole setup. Nothing is copied and nothing is generated, so nothing
can go stale: `go get -u` followed by `go mod vendor` moves the markup and the
CSS together, in every environment that has the vendor tree (a fresh clone, CI,
a Nix sandbox with a vendor hash).

Gate it in CI:

```bash
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check
```

`tc css check` is read-only. It exits 1 when `go.mod` and the vendor tree
disagree on the library version (a bump without a re-vendor), when no Tailwind
entry scans the library or imports its stylesheet, or, in the synced layout
below, when a synced file is missing or drifted. A missing stylesheet raises
nothing on its own: the page just renders unstyled.

`GOFLAGS=-mod=mod` matters: `cmd/tc` is never part of a `vendor/` tree, so a
vendored project cannot run it in the default vendor mode.

### No vendor tree where your CSS is compiled: the synced layout

Some builds compile CSS in a sandbox that has no Go toolchain, no module cache
and no vendor tree. There the library's files have to be plain files in your
repository. `tc css sync` writes them at the version your `go.mod` pins:

```bash
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync
```

| File                           | What it is                                                                     |
| ------------------------------ | ------------------------------------------------------------------------------ |
| `templ-components-classes.txt` | Class corpus: every utility class the library can emit, for Tailwind's scanner |
| `templ-components.css`         | The library stylesheet; imports the three files below                          |
| `custom.css`                   | Component CSS (dialog animations, stylable select, ...)                        |
| `templ-components-theme.css`   | Semantic color aliases (`tc-primary`, `tc-danger`, ...)                        |
| `safelist.css`                 | `GridColsAutoFit` classes the scanner cannot see                               |

```css
@source "./templ-components-classes.txt";
@import "./templ-components.css";
```

Re-run the sync after every library bump: `go get` updates the Go code only.
Each synced file carries a first-line stamp naming the version it came from,
so the next sync refreshes it without asking. A differing copy WITHOUT a stamp
may hold your own rules and is kept: move those rules to a stylesheet of your
own, then re-run with `--force`. `tc init` scaffolds a starter `app.css` for
this layout together with the five files. A project that requires a companion
module gets one inventory more per module from `tc css sync`
(`appshell-classes.txt` for `github.com/larsartmann/go-appkit/appshell`) and
the `@source` line that scans it; `docs/cli.md` has the commands.

### Compile: BuildFlow or the CLI

[BuildFlow](https://github.com/larsartmann/buildflow)'s `tailwind-build` provider
runs the compile as part of its DAG
(`go-mod-vendor → templ-generate → tailwind-build`): every CSS file that
imports `tailwindcss` is compiled in place. The vendor tree is there by
construction, so the vendored layout needs nothing else. Without BuildFlow, run
`tailwindcss -i app.css -o styles.css --minify`.

---

## Manual setup (5 minutes)

### 1. Install the Tailwind CLI

```bash
# Option A: Standalone binary (no Node.js)
curl -sSLO https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-linux-x64
chmod +x tailwindcss-linux-x64
mv tailwindcss-linux-x64 ~/.local/bin/tailwindcss

# Option B: pnpm dlx (if you already have Node.js)
# Replace `tailwindcss` with `pnpm dlx @tailwindcss/cli` in all commands below:
pnpm dlx @tailwindcss/cli -i app.css -o static/app.css --minify

# Option C: Nix flake (recommended for LarsArtmann projects)
# Add pkgs.tailwindcss_4 to your devShell, then use `tailwindcss` directly.
```

### 2. Create your CSS entry point

```css
/* app.css */
@import "tailwindcss";

/* templ-components: run `go mod vendor` first. One line scans its sources,
   the other imports its hand-written CSS. */
@source "../vendor/github.com/larsartmann/templ-components";
@import "../vendor/github.com/larsartmann/templ-components/layout/styles/templ-components.css";

/* Your own templates */
@source "./**/*.templ";

/* Class-based dark mode toggle */
@custom-variant dark (&:where(.dark, .dark *));

/* Override the primary brand color */
@theme {
  --color-blue-600: #4f46e5; /* indigo-600 instead of blue-600 */
  --color-blue-500: #6366f1; /* indigo-500 */
}

/* Small custom CSS where Tailwind doesn't cover something */
@layer utilities {
  .scrollbar-thin {
    scrollbar-width: thin;
    scrollbar-color: var(--color-gray-400) transparent;
  }
}
```

**Plugins (v4 `@plugin`):** first-party plugins load in every lane. Probed
2026-10-15 with `@tailwindcss/typography`: the nix standalone binary
(`pkgs.tailwindcss_4`, no Node.js, no node_modules) compiles it, and the
output matches the `@tailwindcss/cli` node lane semantically (formatting-only
diff). Third-party (non-first-party) `@plugin` packages are unprobed; prefer
the Node CLI lane for those.

### 3. Build

```bash
# One-shot build
tailwindcss -i app.css -o static/app.css --minify

# Watch mode (during development)
tailwindcss -i app.css -o static/app.css --watch
```

### 4. Include in your HTML

```html
<link rel="stylesheet" href="/static/app.css" />
```

---

## Making Tailwind see templ-components

Tailwind generates CSS only for class names its scanner sees, and the library's
sources live in the Go module tree: outside automatic detection, which scans
the project directory and skips gitignored paths. Two native mechanisms reach
it, one per build topology, and `tc css check` verifies either:

| Your CSS is compiled where ...                      | Classes come from                                             | Hand-written CSS comes from                                |
| --------------------------------------------------- | ------------------------------------------------------------- | ---------------------------------------------------------- |
| `go mod vendor` ran (vendor tree present)           | `@source` on the vendor tree: the real `.templ`/`.go` sources | `@import` of `vendor/…/layout/styles/templ-components.css` |
| no Go toolchain, module cache or vendor tree exists | `@source` on the synced class corpus                          | `@import` of the synced `templ-components.css`             |

The vendored layout needs no tool because the library is vendor-complete: Go
ships a dependency's package directories and the files they embed, and
`layout/embed.go` embeds `layout/styles/`, so the stylesheet travels with the
sources (`templates/` alone is neither, which is why it never reached a vendor
tree before ADR-0050).

The class corpus (`templates/templ-components-classes.txt`, ADR-0045) is the
scanned text of every class-bearing library source across all 7 modules,
regenerated at every release and freshness-guarded in CI. It exists for the
second row only.

### Why not the module cache?

An `@source` or `@import` with an absolute module-cache path works on one
machine and fails or goes stale on the next, because the path contains the
version. A Nix sandbox has no cache at that location. Either vendor, or sync.

### Variant: tracked-source `@source` (monorepos)

If the library is **checked out and committed inside** your Tailwind scan root
(monorepo, committed submodule), scanning the checkout is the same thing as
scanning a vendor tree. This is what the library's own demo does
(`@source "../../**/*.templ"`). The hand-written CSS still has to be imported,
from the checkout (`@import "../../templates/templ-components.css"`). The
requirement is one word: **tracked**.

> **Troubleshooting:** If components render unstyled (no colors, no spacing),
> run `tc css check`: it names the stale vendor tree, the missing stylesheet
> import, or the entry that reaches nothing, and prints the line to add. Every
> `@source` and `@import` path is relative to the CSS file that contains it,
> never to the directory you run `tailwindcss` from.

---

## Deterministic scanning (recommended for CI and Nix builds)

By default Tailwind's automatic source detection scans your **entire working
directory** (respecting `.gitignore` where one exists). That makes the scan set
depend on the build environment: a Nix sandbox has no `.gitignore`, a fresh
clone has one, and a developer's scratch files leak classes into the output.
For reproducible CSS, disable auto-detection and declare everything:

```css
/* source(none) disables automatic directory detection */
@import "tailwindcss" source(none);

/* Scan your own views explicitly (relative to this CSS file) */
@source ".";

/* Never scan generated templ Go files: they mirror the .templ sources, and
   their generated identifiers leak utility-looking tokens that inflate the
   output with dead CSS. */
@source not "**/*_templ.go";

/* Never scan the CSS outputs themselves: scanning them feeds the previous
   build's class inventory back into the next one, hiding removed classes. */
@source not "app.min.css";
@source not "styles.css";
```

Rules of thumb:

1. **`source(none)` + explicit `@source`** = the same CSS everywhere (dev, CI,
   Nix sandbox, Docker).
2. **Always exclude `*_templ.go`** — the `.templ` sources contain every class
   already; the generated files only add noise.
3. **Always exclude your own CSS outputs** — otherwise removed classes never
   leave the build.
4. **Re-vendor before the CSS build and after every library bump.** The
   vendored layout reads `vendor/github.com/larsartmann/templ-components`, which
   exists only after `go mod vendor`; a stale tree ships the previous version's
   markup and CSS. `tc css check` fails on both.
5. **Safelist any class the library assembles at runtime** — see the next
   section.

---

## Runtime-assembled classes need a safelist

Tailwind extracts class names by scanning **source text**. A class the library
builds by string concatenation does not exist as text in any `.templ` source, so
the scanner never sees it and its CSS is never generated — the element renders
unstyled **even though the utility class appears in the served HTML**.

One component has this property: `display.Grid` with
`Cols: display.GridColsAutoFit`. It emits

```text
[grid-template-columns:repeat(auto-fit,minmax(<MinColWidth>,1fr))]
```

where `<MinColWidth>` is `props.MinColWidth` (empty falls back to `240px`). That
literal exists only in the rendered page, never in a source file, so consumers
who use `GridColsAutoFit` MUST safelist the exact literal they pass.

**The library ships the common widths.** `templates/safelist.css` safelists the
160–320px (5 steps) and 12–24rem (4 steps) ladder via one `@source inline(...)`
line; `templates/app.css` imports it (verified compiled with tailwindcss 4.3.3 —
all 9 classes emit), and `tc init` scaffolds it. If your `MinColWidth` is on
that ladder you need nothing else; for any other value keep your own line:

```css
@source inline("[grid-template-columns:repeat(auto-fit,minmax(190px,1fr))]");
```

`@source inline(...)` accepts Tailwind's brace expansion, so a small set of
widths fits on one line:

```css
@source inline("[grid-template-columns:repeat(auto-fit,minmax({160px,190px,240px},1fr))]");
```

> **Prefer a fixed variant when you can.** `GridCols1..GridCols6` and the
> `GridColsAuto` (container-query) variants produce static class names that are
> scanned automatically and need no safelist. Reach for `GridColsAutoFit` only
> when the grid must respond to its own container width, and safelist the width
> you pass.

---

## Setting Class on components

All component props embed `utils.BaseProps`, which provides the `Class`, `Attrs`,
`ID`, and `AriaLabel` fields. In Go, **promoted fields cannot be set in struct
literals** — you must use the embedded struct name:

```go
// This does NOT compile — Class is promoted from BaseProps:
// display.GridProps{Cols: display.GridCols3, Class: "gap-8"}

// Correct — set Class through the embedded BaseProps:
display.GridProps{
    BaseProps: utils.BaseProps{Class: "gap-8"},
    Cols:      display.GridCols3,
}
```

This is a Go language limitation, not a library design choice. Once you know the
pattern, it's consistent across every component.

---

## Theming

### Override the palette with `@theme`

All templ-components emit standard Tailwind classes (`bg-blue-600`, `text-gray-900`).
Override colors globally via `@theme`:

```css
@theme {
  /* Your brand color replaces blue everywhere */
  --color-blue-600: #0ea5e9; /* sky-500 */
  --color-blue-500: #38bdf8; /* sky-400 */

  /* Dark mode surface adjustments */
  --color-gray-900: #0f172a; /* slate-900 */
  --color-gray-800: #1e293b; /* slate-800 */
}
```

One `@theme` block changes every `bg-blue-600` across every component — no Go code
changes needed.

### Override one shade pair (the "warm dark" pattern)

The library's dark-mode convention is fixed pairs: light `bg-blue-600` /
dark `bg-blue-500`, light `text-blue-600` / dark `text-blue-400`. To retune
ONLY dark mode (e.g. a warmer, less electric dark variant) override BOTH
sides of the pair, or the mode switch becomes visible on that component:

```css
@theme {
  --color-blue-600: #2563eb; /* light: keep */
  --color-blue-500: #7c9ef5; /* dark: warmer blue instead of default */
}
```

Gotcha: Tailwind v4 resolves `dark:bg-blue-500` against the SAME
`--color-blue-500` variable in both modes — there is no separate
`--color-dark-blue-500`. Pair-awareness (which shades co-occur across the
library's `-600`/`-500`/`-400` conventions) is what makes a per-mode override
land correctly; override a shade used by both modes and BOTH modes change.

### Map to your CSS-variable design system

If your project uses CSS custom properties (e.g., `var(--surface)`, `var(--text)`),
map the library's palette to your tokens:

```css
@theme {
  --color-white: var(--surface);
  --color-gray-50: var(--surface-2);
  --color-gray-100: var(--border);
  --color-gray-200: var(--border);
  --color-gray-400: var(--text-muted);
  --color-gray-500: var(--text-muted);
  --color-gray-700: var(--border-dark);
  --color-gray-800: var(--surface-dark);
  --color-gray-900: var(--bg);
}
```

Now every `bg-white`, `text-gray-*`, `border-gray-*`, `dark:bg-gray-*` in every
library component resolves to your variables. Both sides of each `dark:` pair
resolve to the same consumer variable, so mode-switching is automatic — no `.bg-white`
bridge hacks, no strategy mismatch. See [Dark Mode & Theming Research](dark-mode-research.md)
"Path 3" for the full worked example.

### Semantic aliases

For semantic aliases (`bg-tc-primary`, `text-tc-danger`), use the included
`templ-components-theme.css`:

```css
@import "tailwindcss";
@import "./templ-components-theme.css";
```

For a step-by-step recipe on mapping custom semantic palettes to library tokens,
see [Theme Bridge Recipe](recipes/theme-bridge.md).

All templ-components emit standard Tailwind classes (`bg-blue-600`, `text-gray-900`).
Override colors globally via `@theme`:

```css
@theme {
  /* Your brand color replaces blue everywhere */
  --color-blue-600: #0ea5e9; /* sky-500 */
  --color-blue-500: #38bdf8; /* sky-400 */

  /* Dark mode surface adjustments */
  --color-gray-900: #0f172a; /* slate-900 */
  --color-gray-800: #1e293b; /* slate-800 */
}
```

For semantic aliases (`bg-tc-primary`, `text-tc-danger`), use the included
`templ-components-theme.css`:

```css
@import "tailwindcss";
@import "./templ-components-theme.css";
```

---

## Migrating from a custom CSS design system

If your project has a hand-rolled CSS design system (like cqrs-htmx/adminui's
706-line `admin.css`), here's the migration path:

### Phase 1: Wrap tokens in `@theme` (1 hour)

Map your CSS custom properties to Tailwind's `--color-*` namespace:

```css
@theme {
  /* Map admin.css --accent to Tailwind's blue-600 */
  --color-blue-600: var(--accent);
  /* Map --bg, --surface, --border to gray scale */
  --color-gray-50: var(--surface-2);
  --color-gray-100: var(--border);
  --color-gray-900: var(--text);
}
```

### Phase 2: Replace utility classes progressively (ongoing)

Swap custom classes (`card`, `btn`, `badge`) for templ-components or raw Tailwind
utilities. Each component migrated deletes a chunk of custom CSS.

### Phase 3: Delete the custom CSS (when done)

Once all components use Tailwind, the hand-rolled design system is dead weight.
Delete it.

---

## Dark mode strategies

templ-components components emit `dark:` variants on all color classes. Tailwind
v4's **default** `dark:` variant follows `prefers-color-scheme` (zero-config).
There are three ways to handle dark mode:

### Path 1: OS-following (zero config)

The simplest option. Tailwind v4's default `dark:` variant follows the user's OS
setting. No configuration, no JavaScript:

```css
/* app.css — that's it */
@import "tailwindcss";
@source "../vendor/github.com/larsartmann/templ-components";
@import "../vendor/github.com/larsartmann/templ-components/layout/styles/templ-components.css";

:root {
  color-scheme: light dark;
}
```

Every `dark:bg-gray-800` in every library component activates automatically.
Add `color-scheme: light dark` on `:root` so native form controls render correctly.

### Path 2: Toggle (user-controlled)

For apps that want a dark/light toggle button:

```css
@import "tailwindcss";
@source "../vendor/github.com/larsartmann/templ-components";
@import "../vendor/github.com/larsartmann/templ-components/layout/styles/templ-components.css";

/* Override the dark variant to use a class instead of media query */
@custom-variant dark (&:where(.dark, .dark *));

:root {
  color-scheme: light dark;
}
.dark {
  color-scheme: dark;
}
```

Use `layout.ThemeScript()` (FOUC-prevention inline script) + `layout.ThemeToggle()`
(the toggle button). Both are only needed for this path.

### Path 3: CSS-variable design system

For projects with an existing CSS custom property design system. Map the library's
palette to your variables via `@theme` (see [Theming](#theming) section above).
Both sides of each `dark:` pair resolve to your variables, so mode-switching is
automatic regardless of strategy.

### Comparison

| Path                       | Config needed                                     | JavaScript           | Best for                        |
| -------------------------- | ------------------------------------------------- | -------------------- | ------------------------------- |
| OS-following               | `@import` only                                    | None                 | Blogs, docs, internal tools     |
| Toggle                     | `@custom-variant` + `ThemeScript` + `ThemeToggle` | ThemeScript (inline) | SaaS, dashboards, user-pickable |
| CSS-variable design system | `@theme` palette override                         | None (or your own)   | Existing design systems         |

> **`prefers-color-scheme` consumers:** Without a `.dark` class in the DOM,
> component-internal `dark:` variants that reference non-surface colors (e.g.,
> `dark:text-gray-300`) won't activate. Surface colors can be bridged via the
> `@theme` palette override (Path 3). Full `dark:` activation requires either
> the `.dark` class (Path 2) or OS-following (Path 1, which is the Tailwind
> default — just don't add `@custom-variant`).

For a deep analysis of all dark mode mechanisms in Tailwind v4 + modern CSS,
see [Dark Mode & Theming Research](dark-mode-research.md).

---

## Default constructors

Most components provide a `DefaultXxxProps()` constructor for the "I just want
the defaults with one field changed" pattern:

```go
props := display.DefaultGridProps()
props.Cols = display.GridCols4
props.BaseProps.Class = "gap-8"
```

Available constructors include `display.DefaultGridProps()`,
`display.DefaultCardProps()`, `display.DefaultEmptyStateProps()`,
`feedback.DefaultSpinnerProps()`, and more. Check each component's package for
the full list.

---

## FAQ

**Do I need Node.js?** No. The standalone Tailwind CLI binary works without Node.

**Can I use DaisyUI?** No. DaisyUI adds a component layer that conflicts with
templ-components. Use templ-components instead.

**Can I use arbitrary values?** Yes. `w-[248px]`, `grid-cols-[auto_1fr]`,
`text-[13px]` — all standard Tailwind v4.

**How do I handle dark mode?** See the [Dark mode strategies](#dark-mode-strategies)
section above. The simplest option is zero-config (`prefers-color-scheme`), or use
`@custom-variant dark` + `layout.ThemeScript()` + `layout.ThemeToggle()` for a
user-controlled toggle.

**What about CSP?** Tailwind's own output is a pure CSS file — no inline
`<style>`, no `eval()`. Include the built `.css` via `<link>` and Tailwind
itself is CSP-clean.

> **Caveat — a few components emit inline `style=` attributes for runtime
> values:** `feedback.ProgressBar` and `feedback.LoadingOverlay` (bar width),
> `display.BarChart` (bar height/width), `display.Grid` in auto-fit mode
> with a consumer-set `MinColWidth` (`--tc-grid-min`; a runtime-composed class
> would be invisible to the scanner, so the class stays literal and the width
> rides the custom property — the 240px default is the fallback inside that
> class and needs no style attribute), `display.Heatmap` (cell background), and
> `display.SegmentBar` (segment proportions). A strict policy
> of `style-src 'self'` or `style-src 'nonce-…'` **blocks** those attributes, so
> the dynamic value silently does not apply. If you use any of these under a
> strict `style-src`, allow `style-src-attr 'unsafe-inline'` (scoped to style
> attributes only), or override the value from your own stylesheet.
> (`layout.AppShell` used to be on this list for its `--tc-sidebar-w` custom
> property; the width now rides a `tc-sidebar-w-*` class from
> `templates/custom.css`, which no CSP drops.)

**Where does custom CSS go?** In your main CSS file, after `@import "tailwindcss"`.
Use `@layer utilities { ... }` or `@layer components { ... }` for organization.

## Tailwind capability coverage

What the library uses per Tailwind release tier (audit: `docs/research/2026-10-08_tailwindcss-deep-dive.html`,
capability ledger in its appendix):

- **v4.0 CSS-first foundation (fully adopted):** `@import "tailwindcss" source(none)` +
  explicit `@source` scanning of `.templ` AND `.go` files (class lookup maps live in Go —
  a default scan would miss them; guarded by `utils.TestTailwindGoSourceScanning`), CSS-first
  `@theme` theming, class-strategy dark mode via `@custom-variant dark`, container queries
  (`@container` + `@sm:/@md:/@lg:`), `@starting-style`/`allow-discrete` overlay animation,
  Popover API overlays, `content-visibility` table virtualization.
- **v4.1+ logical properties (fully adopted):** all directional CSS uses logical utilities
  (`ms-`, `me-`, `ps-`, `pe-`, `inset-s-*`, `inset-e-*`, `border-s-`, `border-e-`,
  `text-start`). Naming trap: bare `start-0`/`end-full` are v4.2-DEPRECATED aliases of
  `inset-s-*`/`inset-e-*` — identical logical output today, but a future major can drop
  the aliases; stay on the canonical forms. The repo guard `utils.TestRTLLogicalProperties`
  bans both classes. Motion on logical insets must be logical too
  (`transition-[inset-inline-start]`, not `translate-x`).
- **v4.2+ state variants (available to consumers):** the library's validation styling uses
  native `:user-valid`/`:user-invalid` selectors in `custom.css` (borders flip only after
  the user interacts — see `templates/custom.css` "user-valid/user-invalid" block). Tailwind's
  `user-valid:`/`user-invalid:` VARIANTS (v4.1+) are available for consumers who prefer
  utility-level styling, e.g. `class="border-gray-300 user-valid:border-green-600
  user-invalid:border-red-600"` on any `forms` input; both approaches compose with the same
  `@theme` color overrides.
- **v4.3 scrollbar utilities (adopted):** `scrollbar-none` replaces the retired
  `.tc-no-scrollbar` helper (carousel track).

**Version pinning:** the nix dev shell (`pkgs.tailwindcss_4`), the demo Dockerfile, and the
website CI lane all pin the SAME version (4.3.3) — bump all three in one commit (see
AGENTS.md "Tailwind lane pin checklist").

## Verifying class compilation (probe protocol)

Before shipping any claim about whether a Tailwind class (or variant form)
compiles — and what CSS it produces — verify against the PINNED binary with a
minimal probe. This caught two wrong assumptions on 2026-10-08 alone (the
`start-`/`end-` "physical" claim was false, and `@source inline` was the only
working safelist syntax).

From the repo ROOT (the nix dev shell resolves the flake by searching upward;
a subdirectory works too, but paths below assume root):

```bash
cat > /tmp/probe.css << 'CSS'
@import "tailwindcss" source(none);
@source inline("start-0 end-full inset-s-0 peer-checked:*:inset-s-5.5 transition-[inset-inline-start]");
CSS
nix develop -c tailwindcss -i /tmp/probe.css -o /tmp/out.css
grep -A2 'inset-inline\|translate' /tmp/out.css
```

Rules learned the hard way:

- `@source inline("…")` is the ONLY safelist form that worked; `@source
  "path"` requires quoting and fought back. It accepts variant-prefixed
  literals (`peer-checked:*:inset-s-5.5`) and arbitrary properties
  (`transition-[inset-inline-start]`).
- One class per claim: probe the exact literal you ship — variants change
  the emitted selector shape (`peer-checked:*:` compiles to a sibling
  selector `:is(:where(.peer):checked ~ *) > *`).
- Read the OUTPUT CSS, not the class name: `start-0` and `inset-s-0` emit
  byte-identical `inset-inline-start` rules (deprecated aliases), while
  `bg-gradient-to-*` and `bg-linear-to-*` differ in interpolation hint.
