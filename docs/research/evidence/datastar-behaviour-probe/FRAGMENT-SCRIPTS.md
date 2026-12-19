# Fragment scripts: what a `<script>` inside a patch does

_Added 2026-12-18. Method: headless Chromium through the visual harness, one
fresh tab per cell, and a read of both pinned bundles (sha256 equal to
`SHA256SUMS`: `go-datastar/static` v0.8.0, runtime 1.0.4; htmx 2.0.11). The
permanent form is `visualtest/datastar_fragment_script_e2e_test.go`
(`nix run .#visual -- -run TestDatastarFragmentScripts`), which pins every
cell below and nothing else; the recorded fact sheet is
`docs/datastar-runtime-facts.md`, "Scripts inside patches execute"._

## Why this note exists

Until 2026-12-18 the fact sheet said a `<script>` inside a Datastar patch is
inserted but never executes. That was inferred from the HTML spec (a script
inserted through `innerHTML` is inert) and never measured. The runtime does
not use `innerHTML` for a patch: it parses the fragment, then re-creates every
script that was not present at page load.

## Source (bundle v0.8.0, minified, quoted verbatim)

Script re-creation after a patch:

```js
St=new WeakSet;for(let e of p.querySelectorAll("script"))St.add(e);
var gn=e=>{let t=e instanceof HTMLScriptElement?[e]:e.querySelectorAll("script");
for(let n of t)if(!St.has(n)){let r=p.createElement("script");
for(let{name:s,value:i}of n.attributes)r.setAttribute(s,i);Re(r,n.text),n.replaceWith(r),St.add(r)}}
```

The nonce the runtime stamps in its own CSP mode:

```js
var Nt=j("nonce"),Ot=p.documentElement,rt=Ot.getAttribute(Nt),st=rt!==null
var Re=(e,t)=>{st&&(e.nonce=rt),e.text=Ae?Ae.createScript(t):t}
```

Response dispatch of a non-stream fetch (so a `text/plain` body is read as an
event stream and yields nothing):

```js
let ae=y.headers.get("Content-Type");
if(ae?.includes("text/html"))return await G("datastar-patch-elements",y,"elements",h,"selector","mode",...)
if(ae?.includes("application/json"))return await G("datastar-patch-signals",y,"signals",h,"onlyIfMissing")
if(ae?.includes("text/javascript")){...}
if(await Hn(y.body,kn(...)))
```

htmx 2.0.11 never reads the response content type and forces the MIME type:
`g.overrideMimeType("text/html")`. It re-creates a script in swapped content
(`allowScriptTags`, on by default), copying its attributes.

## Measured table

Cell = executions of the fragment script, `applied` = the fragment's element
landed in the document, violations = `securitypolicyviolation` directives.

| Page | Fragment script | append | prepend | before | after | replace | inner | outer |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| no CSP | without nonce | 1 | 1 | 1 | 1 | 1 | 2 | 2 |
| no CSP | with nonce | 1 | 1 | 1 | 1 | 1 | 2 | 2 |
| `script-src 'nonce-N' 'unsafe-eval'` (no `data-nonce`) | without nonce | 0, 1 violation | 0, 1 | 0, 1 | 0, 1 | 0, 1 | 0, 2 | 0, 2 |
| same | with nonce | 1 | 1 | 1 | 1 | 1 | 1, 1 violation | 1, 1 violation |
| `script-src 'nonce-N'` with `<html data-nonce>` | without nonce | 1 | 1 | 1 | 1 | 1 | 1, 1 violation | 1, 1 violation |
| same | with nonce | 1 | 1 | 1 | 1 | 1 | 2 | 2 |

Every applied cell landed its element; no cell without a CSP reported a
violation. Every row was measured in full once (the measuring run,
2026-12-18); the test pins the twelve plain cells (the eleven measured rows
and a late append whose response takes 1.5 s, which pins the completion
signal below) and two modes of each CSP row.

A cell is read after its request's own completion signal, never a fixed time
after the click: the Datastar runtime reports the finished fetch of the
triggering element (`datastar-fetch`, `detail.type === 'finished'`, after the
response was processed), htmx settles the swap (`htmx:afterSettle`). Then a
400 ms settle delay lets the events that follow a patch land (a fragment
script's execution and the CSP violation it may raise are queued as tasks).
Without the signal a cell whose response is slower than the delay reads
`runs = 0, applied = false`, which is also the expected result of the dropped
cells, so those passed before their response had arrived.

Framing and content type (page without a CSP, script without a nonce):

| Response | append | inner | applied |
| --- | --- | --- | --- |
| SSE `datastar-patch-elements` event | 1 | 2 | yes |
| raw body, `Datastar-Selector`/`Datastar-Mode` headers, `Content-Type: text/html` | 1 | 2 | yes |
| raw body, the headers, no Content-Type (Go sniffs `text/plain`) | 0 | 0 | no |
| the same through `wire.Handler` | | 2 | yes |

htmx, `hx-swap="innerHTML"`, the same `text/plain` body: swapped, script run
once.

## Consequences recorded in the fact sheet

- The second run in the morph modes is the runtime re-creating a node the
  browser has already executed; after a script runs the browser empties its
  `nonce` attribute, so the copy is what the lone violation reports in the
  nonce-only regime without `data-nonce`.
- An instance's own script is not a dependable binder. The singleton-script
  writer's rebinder binds an arrived component in every regime, once the
  singleton's script has run once on the page: an instance rendered with the
  page, or an arriving instance whose own script the CSP lets run. An
  instance that arrives before that, with a script the CSP blocks, is not
  bound.
- A non-stream patch response must carry a `text/html` Content-Type; Go
  sniffs a body that starts with an element outside the HTML sniff list as
  `text/plain`, so `wire.Handler` presets it.

## Reproduce

```bash
nix run .#visual -- -count=1 -run 'TestDatastarFragmentScripts' -v
```

To measure a new cell, add a row to `fragmentScriptCells`, list it in
`fragmentScriptWant` with a placeholder, and read the failure message: it
prints the measured `runs`, `applied` and violations.
