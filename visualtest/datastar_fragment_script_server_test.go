package visualtest

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/utils/wire"
)

// The fragment-script fixture serves what TestDatastarFragmentScripts
// (datastar_fragment_script_e2e_test.go) measures: the page regimes, an htmx
// page, and one patch route per cell in two variants.

// fragmentScriptCell is one patch route. Each route exists in two variants:
// the fragment script without a nonce, and with the page nonce.
type fragmentScriptCell struct {
	// name names the route and its trigger buttons.
	name string
	// mode is the Datastar patch mode.
	mode string
	// framing is how the response is written: "sse" is one SSE event; "html"
	// is a raw body with the routing headers and Content-Type text/html;
	// "plain" is the same body without a Content-Type (Go sniffs it);
	// "handler" is "plain" through wire.Handler.
	framing string
	// delay holds the response back longer than any fixed wait would cover:
	// the cell proves that the page is read after the request's own
	// completion signal and not a fixed time after the click.
	delay time.Duration
}

// fragmentScriptLateDelay is longer than fragmentScriptSettleDelay by far.
const fragmentScriptLateDelay = 1500 * time.Millisecond

// fragmentScriptCells is the route table.
var fragmentScriptCells = []fragmentScriptCell{
	{name: "sse-append", mode: "append", framing: "sse"},
	{name: "sse-prepend", mode: "prepend", framing: "sse"},
	{name: "sse-before", mode: "before", framing: "sse"},
	{name: "sse-after", mode: "after", framing: "sse"},
	{name: "sse-replace", mode: "replace", framing: "sse"},
	{name: "sse-inner", mode: "inner", framing: "sse"},
	{name: "sse-outer", mode: "outer", framing: "sse"},
	{name: "html-append", mode: "append", framing: "html"},
	{name: "html-inner", mode: "inner", framing: "html"},
	{name: "plain-inner", mode: "inner", framing: "plain"},
	{name: "handler-inner", mode: "inner", framing: "handler"},
	{name: "late-sse-append", mode: "append", framing: "sse", delay: fragmentScriptLateDelay},
}

// fragmentScriptVariants are the two route variants; prefix is the id prefix
// of the button that triggers them.
var fragmentScriptVariants = []struct{ name, prefix string }{
	{name: "nonce-less", prefix: "c-"},
	{name: "nonce", prefix: "cn-"},
}

// fragmentScriptPages are the page regimes. strict selects the nonce-only CSP
// header; dataNonce adds the html data-nonce attribute and drops 'unsafe-eval'.
var fragmentScriptPages = []struct {
	name      string
	strict    bool
	dataNonce bool
}{
	{name: "plain"},
	{name: "csp-nonce-eval", strict: true},
	{name: "csp-data-nonce", strict: true, dataNonce: true},
}

// fragmentScriptPatch answers one cell. withNonce puts the page nonce on the
// fragment script.
func fragmentScriptPatch(cell fragmentScriptCell, nonce string, withNonce bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		script := "<script>window.__runs++;</script>"
		if withNonce {
			script = `<script nonce="` + nonce + `">window.__runs++;</script>`
		}

		body := `<span id="probe">p</span>` + script
		if cell.mode == "outer" || cell.mode == "replace" {
			body = `<div id="host">` + body + `</div>`
		}

		switch cell.framing {
		case "sse":
			writeSSEPatch(w, "#host", cell.mode, body)
		case "html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")

			fallthrough
		case "plain":
			w.Header().Set(wire.HeaderDatastarSelector, "#host")
			w.Header().Set(wire.HeaderDatastarMode, cell.mode)
			_, _ = w.Write([]byte(body))
		default:
			_, _ = w.Write([]byte(body))
		}
	})
}

// fragmentScriptServer serves the page regimes and an htmx page, plus the
// patch routes of every cell in both variants.
func fragmentScriptServer(t *testing.T) *httptest.Server {
	t.Helper()

	nonce := cspSpikeNonce(t)

	htmxRuntime, err := os.ReadFile("../layout/static/htmx.min.js")
	if err != nil {
		t.Fatalf("read the embedded htmx runtime: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/datastar.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(static.Bytes())
	})

	mux.HandleFunc("/htmx.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(htmxRuntime)
	})

	for _, cell := range fragmentScriptCells {
		for _, variant := range fragmentScriptVariants {
			withNonce := variant.name == "nonce"
			route := "/api/" + variant.prefix + cell.name

			// The wrapped routes are the only ones without routing headers
			// and Content-Type of their own: wire.Handler presets both.
			handler := fragmentScriptPatch(cell, nonce, withNonce)
			if cell.framing == "handler" {
				handler = wire.Handler(
					wire.PatchTarget{Selector: "#host", Mode: wire.PatchMode(cell.mode)},
					handler,
				)
			}

			if cell.delay > 0 {
				inner := handler
				handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					time.Sleep(cell.delay)
					inner.ServeHTTP(w, r)
				})
			}

			mux.Handle(route, handler)
		}
	}

	for _, page := range fragmentScriptPages {
		mux.HandleFunc("/"+page.name, fragmentScriptPage(nonce, page))
	}

	mux.HandleFunc("/htmx", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8">` +
			`<script>window.__runs=0;window.__settled=0;` +
			`document.addEventListener('htmx:afterSettle',function(){window.__settled++;});</script>` +
			`<script src="/htmx.js"></script></head><body>` +
			`<div id="host"></div><button id="go" hx-get="/api/c-plain-inner" hx-target="#host" hx-swap="innerHTML">x</button>` +
			`</body></html>`))
	})

	return httptest.NewServer(mux)
}

// fragmentScriptPage is the handler of one page regime: a region every patch
// targets, one trigger button per route variant, and the runtime.
func fragmentScriptPage(nonce string, page struct {
	name      string
	strict    bool
	dataNonce bool
},
) http.HandlerFunc {
	htmlAttrs := ""
	if page.dataNonce {
		htmlAttrs = ` data-nonce="` + nonce + `"`
	}

	scriptNonce := ""
	if page.strict {
		scriptNonce = ` nonce="` + nonce + `"`
	}

	var body strings.Builder

	fmt.Fprintf(&body, `<!doctype html><html lang="en"%s><head><meta charset="utf-8">`, htmlAttrs)
	fmt.Fprintf(&body, `<script%s>window.__runs=0;window.__viol=[];window.__dsReady=false;`, scriptNonce)
	body.WriteString(
		`document.addEventListener('securitypolicyviolation',function(e){window.__viol.push(e.effectiveDirective);});`,
	)
	body.WriteString(
		`document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});`,
	)
	// The runtime reports every fetch on the document; the finished one names
	// the element that triggered it, which is the cell's own completion signal.
	body.WriteString(
		`window.__finished=[];document.addEventListener('datastar-fetch',function(e){` +
			`if(e.detail&&e.detail.type==='finished')window.__finished.push(e.detail.el?e.detail.el.id:'');});</script>`,
	)
	fmt.Fprintf(
		&body,
		`<script type="module"%s src="/datastar.js"></script></head><body><div id="host"></div>`,
		scriptNonce,
	)

	for _, cell := range fragmentScriptCells {
		for _, variant := range fragmentScriptVariants {
			fmt.Fprintf(
				&body,
				`<button id="%s%s" data-on:click="@get('/api/%s%s')">x</button>`,
				variant.prefix,
				cell.name,
				variant.prefix,
				cell.name,
			)
		}
	}

	body.WriteString(`</body></html>`)

	csp := ""
	if page.strict {
		csp = "default-src 'none'; script-src 'nonce-" + nonce + "'"
		if !page.dataNonce {
			csp += " 'unsafe-eval'"
		}

		csp += "; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	}

	return func(w http.ResponseWriter, _ *http.Request) {
		if csp != "" {
			w.Header().Set("Content-Security-Policy", csp)
		}

		_, _ = w.Write([]byte(body.String()))
	}
}
