Title: feat: self-hosted Datastar runtime and styled standalone error documents

## Problem

Three open issues, one release in front of them:

- #108: `layout.HTMXSelfHost` renders htmx inline, but Datastar had no equivalent, so a Datastar page always needed a CDN host in `script-src`.
- #106: `ErrorHandler` with `HTMLShell: true` and `WriteNotFound404Document` wrote a complete HTML document with no CSS. The 404 a server actually emitted was unstyled.
- #107: `icons.NameIsValid` and `AllIconNames` rejected three alias names that `Icon` rendered. Already fixed on master; this branch merges it in.

## What changed

| Change                                                                                                                                                                         | Where                                                      | Issue    |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------- | -------- |
| `datastar.SelfHost`: the pinned `go-datastar/static` bundle rendered as an inline `<script type="module">`                                                                     | `datastar/sdk_script.templ`, `utils.ModuleScriptComponent` | #108     |
| Standalone error documents embed a compiled stylesheet (`errorpage/static/shell.css`, 41 KB) and write it into the head; default palette, light or dark by the OS color scheme | `errorpage/handler.go`, `errorpage/shell.css`, ADR-0052    | #106     |
| `utils.InlineNonce`: the nonce resolver for script and style elements (explicit, then request context, then none)                                                              | `utils/script.go`                                          | ADR-0047 |
| The errorpage go-back and copy scripts resolve the nonce through the context too                                                                                               | `errorpage/shared.templ`                                   | ADR-0047 |
| CSS Freshness job recompiles the errorpage stylesheet and diffs it                                                                                                             | `.github/workflows/ci.yaml`, `scripts/ci-repro.sh`         | #106     |

No API was removed or changed. `SDKScriptProps{Src: datastar.SelfHost}` is additive; a `Version` other than empty or the pinned one is a render error rather than a silently wrong URL.

## Verification

- `scripts/ci-repro.sh --lint --css --website --html` at the branch tip: `VERDICT: PASS`
- `nix run .#visual` at the branch tip: pass
- Browser proofs: `TestDatastarSelfHostRunsInlineUnderCSP` (inline runtime drives a click, no off-origin request), `TestErrorDocumentsAreStyledUnderNonceCSP` (both documents under `style-src 'nonce-…'`, light and dark)
- Lint: `golangci-lint run` 0 issues in `utils`, `datastar`, `errorpage`

## Not in this PR

- A served `<link>` variant of the error stylesheet for `style-src 'self'` policies: TODO 519
- ADR-0047 adoption in the seven remaining direct `utils.ScriptAttrs` emitters: TODO 520
- golangci-lint v2.16.0 (#113): after the release

Closes #107, closes #108, closes #106

💘 Generated with Crush
