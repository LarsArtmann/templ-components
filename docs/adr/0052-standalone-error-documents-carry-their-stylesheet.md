# ADR 0052: Standalone Error Documents Carry Their Own Stylesheet

## Date

2026-12-15

## Status

Accepted (decision). Additive: two handlers change their output, no API changes.
Scoped exception to ADR-0045 section 3 and ADR-0050, which both reject compiled
whole-library CSS as a consumer delivery path.

## Context

`errorpage` writes two complete HTML documents itself: `ErrorHandler` with
`HTMLShell: true`, and `WriteNotFound404Document`. Both exist for the case where
nothing else can render a page shell (the layout's own dependencies failed, or an
unhandled route has no page to sit in). Their markup is Tailwind-styled like every
other component, but the document head carried no stylesheet and no hook for one:
the page a consumer's server actually emitted was unstyled (issue #106). The demo
worked around it by rendering the error pages inside its own layout, and the
recipe documented a hand-written shell that links the app stylesheet.

The library's CSS doctrine does not help here. ADR-0045 makes the consumer's
Tailwind build the single source of CSS truth through a scan corpus, and ADR-0050
ships the stylesheet inputs through the vendor tree. Both assume a consumer build
that compiles CSS for the page. A standalone error document has none by
definition: it is rendered by a handler at request time, from markup and styles the
library owns end to end.

## Decision

**The module embeds the compiled stylesheet of its own documents and writes it
into the document head.**

1. **One entry, one artifact.** `errorpage/shell.css` is a Tailwind v4 entry with
   `source(none)` and explicit `@source` lines over `errorpage/` and `icons/`. It
   compiles to `errorpage/static/shell.css` (about 41 KB minified), registered in
   `scripts/compiled-css-targets.txt` like every other compiled artifact, so
   `release.sh` recompiles it at cut time and the minification guard covers it.

2. **Inlined, not linked.** `embed.go` embeds the compiled file and
   `renderDocumentShell` writes `<style>` into the head. There is nothing to serve
   and nothing to configure: a handler that worked yesterday renders a styled page
   today. The nonce follows the omit-empty rule and the ADR-0047 precedence
   (`utils.InlineNonce`), the same resolver the page's scripts use, so a nonce-based
   `style-src` policy passes the element and an `'unsafe-inline'` one is not broken
   by an empty `nonce=""`.

3. **The OS color scheme is the theme.** No theme script runs in the shell, so the
   `dark` variant is `prefers-color-scheme`, and `color-scheme: light dark` on the
   root keeps form controls in step. A consumer who wants the app's chosen theme
   keeps rendering the fragment in the app shell.

4. **Not a delivery path.** The stylesheet is unexported and exists only inside
   these two documents. Fragments (`ErrorPage`, `NotFound404`, `ErrorAlert`,
   `ErrorDetail`) rendered in a consumer shell are unchanged and keep taking their
   styles from the consumer's build. ADR-0045 section 3 and ADR-0050 stand.

Rejected alternatives:

- Link the consumer's stylesheet from the shell. It needs a new configuration
  field on two handlers, still fails when the stylesheet route is down (the very
  situation an error page is for), and leaves the default unstyled.
- Serve the embedded file from a handler and link it. Strict `style-src 'self'`
  policies would prefer it, but it needs a mount point and a way to name it in
  both handlers. Recorded as a follow-up (TODO list) for the first consumer that
  needs it.
- Close as by-design with a recipe. Leaves the default path broken.

## Consequences

- Every standalone error response grows by the stylesheet (about 41 KB before
  compression, about 7 KB gzipped). Error responses are a small share of traffic,
  and the previous state was a broken page.
- A class change in `errorpage/` or `icons/` must recompile `errorpage/static/shell.css`
  in the same commit, like the demo stylesheet. `TestShellStylesheetIsFresh`
  recompiles and compares wherever `tailwindcss` is on PATH; the CSS Freshness job
  runs it, and `release.sh` recompiles every registered target.
- The two document goldens elide the stylesheet body (`elideShellStylesheet`), so a
  recompile never re-baselines them.
- `errorpage`'s own scripts (`goBackScript`, `copyCodeScript`) now resolve the nonce
  through the context as well, so the document's style and its scripts agree. The
  other direct `utils.ScriptAttrs` emitters in the library are still prop-only;
  adopting ADR-0047 there is a separate sweep.
