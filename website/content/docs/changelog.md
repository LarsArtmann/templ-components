---
title: Changelog
description: Release history and breaking changes.
---

All notable changes are documented in the [GitHub releases](https://github.com/larsartmann/templ-components/releases) and in the [CHANGELOG.md](https://github.com/larsartmann/templ-components/blob/master/CHANGELOG.md) file in the repository.

## v1.30.0

- **`datastar.SelfHost`: the pinned Datastar runtime, rendered inline.** `datastar.SDKScriptProps{Src: datastar.SelfHost}` writes the pinned runtime bundle as a `<script type="module">` instead of loading a CDN URL, so a page needs no CDN host in `script-src` and no request leaves it; the `Nonce` prop satisfies a nonce-based CSP. The Datastar twin of `layout.HTMXSelfHost`. Details: [Transport Wiring](/guides/transport-wiring).
- **Standalone error documents carry their own stylesheet.** `errorpage.ErrorHandler` with `HTMLShell: true` and `errorpage.WriteNotFound404Document` embed a compiled stylesheet and write it into the document head: the default palette, light or dark by the OS color scheme, no consumer CSS build needed. Details: [Error Pages](/guides/error-pages).

## Recent Highlights

### Native `<dialog>` for Modal/Drawer

Replaced ~200 lines of custom focus-trap JS with browser-native `showModal()`/`close()`. Native focus trap, Escape-to-close, focus restore, top-layer rendering.

### Stylable Select

`SelectProps.Stylable: true` opts into the modern customizable `<select>` API. Progressive enhancement — non-supporting browsers render native select.

### Auto-Growing Textarea

`TextareaProps.AutoGrow` (default `true`) uses CSS `field-sizing: content`. No JavaScript needed.

### View Transitions

`htmx.ViewTransitions(ViewTransitionsProps{Global: true})` enables native View Transitions for HTMX swaps.
