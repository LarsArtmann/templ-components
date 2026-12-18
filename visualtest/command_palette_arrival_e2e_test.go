package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/display"
)

// TestCommandPaletteArrivesThroughDatastarPatch extends the arrival proof to
// the command palette. A second palette arrives inside a real SSE patch and
// is rendered WITHOUT the page nonce. The page-level hotkey handler only
// dispatches an event on the dialog, so an unbound palette stays closed: the
// rebinder of the palette script already on the page must bind what arrived.
// Under the demo's nonce-only CSP (no html data-nonce) the fragment's own
// script never runs; on the page without CSP it runs, but the page guard
// keeps a second instance's body from running again. Each arm first proves
// that premise with a marker script in the same fragment. Then the hotkey opens the arrived palette
// with its first option active, typing narrows its list, Enter activates the
// highlighted option (which closes the palette), and the palette's own
// trigger button opens it again.
func TestCommandPaletteArrivesThroughDatastarPatch(t *testing.T) {
	const nonce = "ds-palette-nonce"

	for _, tc := range []struct {
		name string
		csp  bool
	}{
		{name: "nonce-only CSP", csp: true},
		{name: "no CSP", csp: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := paletteArrivalServer(t, nonce, tc.csp)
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
			step(
				"scripts-bound",
				pollTrue(`window.__dsReady === true && window.tcPaletteAttached === true`),
			)
			step("click-add", chromedp.Click("#add", chromedp.NodeVisible))
			step("patch-arrived", pollTrue(`!!document.getElementById('arrived-palette')`))

			// The premise of the arm: the fragment's marker script ran only
			// where the CSP allows it.
			markerRan := "0"
			if !tc.csp {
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

// paletteArrivalServer serves the host page (one palette with a nonce, so the
// palette singleton script runs) and an /api/add SSE endpoint that patches in
// a marker script and a second palette, both WITHOUT the nonce. With csp the
// page carries a nonce-only Content-Security-Policy, so neither runs.
func paletteArrivalServer(t *testing.T, nonce string, csp bool) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	palette := func(id string, hotkey bool, scriptNonce string) templ.Component {
		props := display.DefaultCommandPaletteProps()
		props.ID = id
		props.Nonce = scriptNonce
		props.Hotkey = hotkey
		props.TriggerLabel = "Commands"
		props.Groups = []display.CommandGroup{{
			Label: "Commands",
			Items: []display.CommandItem{
				{Label: "Alpha command"},
				{Label: "Beta command"},
				{Label: "Gamma command"},
			},
		}}

		return display.CommandPalette(props)
	}

	host := &strings.Builder{}
	if err := palette("host-palette", false, nonce).Render(context.Background(), host); err != nil {
		t.Fatalf("render host palette: %v", err)
	}

	arrived := &strings.Builder{}
	if err := palette("arrived-palette", true, "").Render(context.Background(), arrived); err != nil {
		t.Fatalf("render arrived palette: %v", err)
	}

	page := `<!doctype html><html lang="en"><head><meta charset="utf-8">` +
		`<script nonce="` + nonce + `">window.__cspViolations=[];` +
		`document.addEventListener('securitypolicyviolation',function(e){window.__cspViolations.push(e.effectiveDirective);});` +
		`window.__arrivedScriptRan=0;` +
		`window.__dsReady=false;document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>` +
		`<link rel="stylesheet" href="/app.css">` +
		`<script type="module" nonce="` + nonce + `" src="/datastar.js"></script></head><body>` +
		host.String() +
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

		writeSSEPatch(w, "body", "append",
			`<div id="arrived"><script>window.__arrivedScriptRan++;</script>`+arrived.String()+`</div>`)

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
