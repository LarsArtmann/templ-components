# Datastar/htmx behaviour probe (2026-12-16)

Browser evidence for the facts recorded in
[`docs/datastar-runtime-facts.md`](../../../datastar-runtime-facts.md) and
[`docs/research/componentjs-analysis.md`](../../componentjs-analysis.md) §6.
Nine `file://` probe pages run the pinned runtime bundles in headless Chromium
and append one result line each to a `<pre id="out">` block. The
fragment-script measurements of 2026-12-18 are in
[`FRAGMENT-SCRIPTS.md`](FRAGMENT-SCRIPTS.md); their permanent form is the
browser test `visualtest.TestDatastarFragmentScripts`, not a probe page.

## Run

From the repository root (any clone; resolves Chromium from the environment,
from PATH, or from a Nix shell):

```bash
scripts/runtime-probe.sh ds-probe.html
```

From this directory, with your own Chromium:

```bash
bash run.sh ds-probe.html out.dom.html
```

`run.sh` dumps the DOM after a 4 s virtual-time budget and prints the decoded
`OUT` lines (repeated lines collapsed to `[xN, last shown]`). Set `CHROMIUM`
to override the binary; the committed runs used Chromium
158.0.8127.36 (`--headless --no-sandbox --disable-gpu
--allow-file-access-from-files`). Results are regenerable: every page prints
its own verdict, and `RESULTS.txt` is the committed record of the 2026-12-16
runs (`PROBE-DATE.txt` carries the timestamp).

## Pages

| Page               | Scenario                                                                                                              |
| ------------------ | --------------------------------------------------------------------------------------------------------------------- |
| `ds-probe.html`    | baseline: readiness, `el` vs `$el`, helper call, `typeof navigator`, dash-spelling control                            |
| `ds-probe2.html`   | arrival via `innerHTML`, per-element `data-on:scroll` (synthetic event), `data-text`, `#ref` failure                  |
| `ds-probe3.html`   | early `error` race, `data-init` rescue, `__once` bound, dismiss expression, interval                                  |
| `ds-abort.html`    | throwing `data-init` at page load: later elements unactivated                                                         |
| `ds-abort2.html`   | throwing expression inside a patch: contained; a later patch still activates                                          |
| `ds-csp.html`      | the proven forms again under the `data-nonce` CSP mode (no `'unsafe-eval'`)                                           |
| `ds-earlyfix.html` | early-error race detail                                                                                               |
| `ds-imgfix.html`   | image fallback rescue and error-event accounting                                                                      |
| `ds-intl.html`     | `Intl.RelativeTimeFormat` and `Intl.NumberFormat` called from expressions (second pack)                               |
| `ds-clip.html`     | async API from an expression: `navigator.clipboard.writeText`, settled and rejected branches                          |
| `ds-modal.html`    | `el.showModal()` and `el.closest('dialog').close()` from a click expression                                           |
| `ds-validity.html` | `blur__capture` validity bridge: the naive one-liner latches, the clear-first idiom works                             |
| `ds-debounce.html` | `data-on:input__debounce.150ms` collapses two events 50 ms apart                                                      |
| `hx-csp.html`      | htmx 2.0.11: `htmx:load` targets, stamped nonce survives a swap, unstamped script blocked, `inlineScriptNonce` hazard |

## Bundle snapshots

`datastar.js` and `htmx.min.js` are snapshots of the pinned bundles this repo
ships (`go-datastar/static` v0.8.0 runtime 1.0.4 and
`layout/static/htmx.min.js`, htmx 2.0.11), copied so the pages run from a
clone without a module cache. They are evidence, not build inputs: nothing in
the repo imports them. Verify before trusting a result:

```bash
sha256sum -c SHA256SUMS
```

## Limits

Native scroll events do not fire in this headless mode; scroll scenarios use
a synthetic `Event('scroll')`. The library-side proof with a REAL native scroll
is `visualtest/datastar_behaviour_e2e_test.go` (run with `nix run .#visual`).
Page-level helpers are stand-ins for the library's real `tcSearch` matcher and
relative-time formatter. `run.sh` writes `*.dom.html` and `*.dom.html.stderr`
beside the pages; those outputs are regenerable and gitignored. One scenario per page: a
throwing expression aborts the runtime's initial walk and spoils every later
scenario on the page (that behaviour is itself a recorded fact).
