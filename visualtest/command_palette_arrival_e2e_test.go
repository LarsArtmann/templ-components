package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/larsartmann/go-datastar/static"
)

// TestCommandPaletteArrivesThroughDatastarPatch extends the arrival proof to
// the command palette. A palette arrives inside a real SSE patch, and the
// test drives it the way a user would: the hotkey opens it with its first
// option active, typing narrows its list, Enter activates the highlighted
// option (which closes the palette), and the palette's own trigger opens it
// again. The page-level hotkey handler only dispatches an event on the
// dialog, so an unbound palette stays closed. Three ways the singleton can
// be in place when the palette arrives:
//
//   - nonce-only CSP, a palette with the page: its nonce'd script ran there.
//     The arrived palette is rendered WITHOUT the nonce, so under that CSP
//     (no html data-nonce) its own script and a marker script in the same
//     fragment never run: the rebinder of the script already on the page
//     must bind what arrived.
//   - no CSP, a palette with the page: the fragment's scripts run, but the
//     page guard keeps a second instance's body from running again.
//   - nonce-only CSP, no palette with the page: the FIRST palette arrives
//     with the page's nonce on its own script, which runs on arrival and
//     registers the rebinder.
//
// Each arm first proves its premise with the marker script and the presence
// or absence of the singleton flag. Not covered, because it does not work: a
// page whose first palette arrives with a script the CSP blocks has no
// binder (display/command_palette.go).
func TestCommandPaletteArrivesThroughDatastarPatch(t *testing.T) {
	const nonce = "ds-palette-nonce"

	for _, tc := range []struct {
		name         string
		csp          bool
		host         bool
		arrivedNonce string
	}{
		{name: "nonce-only CSP, singleton on the page", csp: true, host: true},
		{name: "no CSP, singleton on the page", host: true},
		{name: "nonce-only CSP, first palette arrives with the nonce", csp: true, arrivedNonce: nonce},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := paletteArrivalServer(t, nonce, tc.csp, tc.host, tc.arrivedNonce)
			defer srv.Close()

			ctx, cancel := newTab(t)
			defer cancel()

			ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
			defer cancelTimeout()

			step := func(label string, actions ...chromedp.Action[chromedp.Void]) {
				t.Helper()

				if err := chromedp.Do(ctx, actions...); err != nil {
					var diag string

					_ = chromedp.Do(ctx, evalExprInto(
						`JSON.stringify({ds:!!window.__dsReady,script:!!window.tcPaletteAttached,`+
							`arr:!!document.getElementById('arrived-palette'),`+
							`open:String((document.getElementById('arrived-palette')||{open:'absent'}).open),`+
							`marker:String(window.__arrivedScriptRan),viol:window.__cspViolations})`, &diag))

					t.Fatalf("%s: %v; diag=%s", label, err, diag)
				}
			}

			arrivedOpen := `document.getElementById('arrived-palette').open === true`
			activeID := `(document.querySelector('#arrived-palette [data-tc-palette-active="true"]')||{id:'none'}).id`

			step("navigate", chromedp.Navigate(srv.URL+"/"))
			step("runtime-ready", pollTrue(`window.__dsReady === true`))

			if tc.host {
				step("singleton-ran-on-the-page", pollTrue(`window.tcPaletteAttached === true`))
			} else {
				step("singleton-has-not-run-yet", pollTrue(`window.tcPaletteAttached === undefined`))
			}

			step("click-add", chromedp.Click("#add", chromedp.NodeVisible))
			step("patch-arrived", pollTrue(`!!document.getElementById('arrived-palette')`))

			// The premise of the arm: the fragment's marker script ran only
			// where the CSP allows the element that carries it.
			markerRan := "0"
			if !tc.csp || tc.arrivedNonce != "" {
				markerRan = "1"
			}

			step("fragment-script-premise", pollTrue(`String(window.__arrivedScriptRan) === '`+markerRan+`'`))

			step("hotkey", chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl)))
			step("hotkey-opens-arrived-palette", pollTrue(arrivedOpen, chromedp.WithPollingTimeout(3*time.Second)))
			step("first-option-active", pollTrue(activeID+` === 'arrived-palette-item-0'`))

			step("type", chromedp.SendKeys("#arrived-palette-input", "gamma"))
			step(
				"filter-narrows",
				pollTrue(
					`JSON.stringify(Array.prototype.map.call(document.querySelectorAll('#arrived-palette [data-tc-palette-item]'),`+
						`function(o){return o.getAttribute('data-tc-palette-hidden');})) === '["true","true","false"]'`,
				),
			)
			step("filter-selects-match", pollTrue(activeID+` === 'arrived-palette-item-2'`))

			// A capture-phase recorder on document sees the click the Enter
			// key triggers, whatever the item itself does with it.
			step(
				"arm-recorder",
				evalVoid(`(function(){window.__enterClick='';`+
					`document.addEventListener('click',function(e){`+
					`if(e.target.closest&&e.target.closest('#arrived-palette [data-tc-palette-item]'))window.__enterClick=e.target.id;`+
					`},true);return true;})()`),
			)
			step("enter", chromedp.SendKeys("#arrived-palette-input", "\r"))
			step("enter-activates", pollTrue(`window.__enterClick === 'arrived-palette-item-2'`))
			step("closed-after-activation", pollTrue(`document.getElementById('arrived-palette').open === false`))

			step("trigger", chromedp.Click("#arrived [data-tc-palette-open]", chromedp.NodeVisible))
			step("trigger-opens-arrived-palette", pollTrue(arrivedOpen, chromedp.WithPollingTimeout(3*time.Second)))
		})
	}
}

// paletteArrivalServer serves the host page and an /api/add SSE endpoint
// that patches a marker script and the palette into the body. The arrived
// palette and the marker carry arrivedNonce: empty, they carry no nonce.
// With csp the page carries a nonce-only Content-Security-Policy, so a
// script without the nonce never runs. With host the page holds a palette
// whose script carries the page nonce, so the singleton ran before the
// arrival; without it the arrived palette is the page's first.
func paletteArrivalServer(t *testing.T, nonce string, csp, host bool, arrivedNonce string) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	items := []string{"Alpha command", "Beta command", "Gamma command"}

	hostHTML := ""
	if host {
		hostHTML = paletteTestHTML(t, "host-palette", nonce, false, items...)
	}

	arrived := paletteTestHTML(t, "arrived-palette", arrivedNonce, true, items...)

	openTag := "<script>"
	if arrivedNonce != "" {
		openTag = `<script nonce="` + arrivedNonce + `">`
	}

	marker := openTag + `window.__arrivedScriptRan++;</script>`

	page := `<!doctype html><html lang="en"><head><meta charset="utf-8">` +
		`<script nonce="` + nonce + `">window.__cspViolations=[];` +
		`document.addEventListener('securitypolicyviolation',function(e){window.__cspViolations.push(e.effectiveDirective);});` +
		`window.__arrivedScriptRan=0;` +
		`window.__dsReady=false;document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>` +
		`<link rel="stylesheet" href="/app.css">` +
		`<script type="module" nonce="` + nonce + `" src="/datastar.js"></script></head><body>` +
		hostHTML +
		`<button id="add" type="button" data-on:click="@get('/api/add')">add</button></body></html>`

	mux := http.NewServeMux()

	mux.HandleFunc("/datastar.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(static.Bytes())
	})

	mux.HandleFunc("/app.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write(css)
	})

	mux.HandleFunc("/api/add", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")

		writeSSEPatch(w, "body", "append", `<div id="arrived">`+marker+arrived+`</div>`)

		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		if csp {
			w.Header().
				Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"' 'unsafe-eval'; "+
					"style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		}

		_, _ = io.WriteString(w, page)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}
