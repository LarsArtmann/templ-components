package visualtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The htmx fragment-script E2E pins the CSP facts read from the pinned
// 2.0.11 bundle (hx-csp.html probe, 2026-12-16):
//
//   - htmx re-creates every <script> it swaps in and copies the element's own
//     attributes, so a script the handler stamps with the page nonce runs
//   - an unstamped inline script is blocked by a nonce-only CSP
//   - setting htmx.config.inlineScriptNonce hands the page nonce to EVERY
//     script in EVERY response (the hazard docs/javascript-guide.md warns
//     about) — pinned here so a future htmx bump that changes this is loud
//   - htmx:load fires once for <body> at init and once per inserted
//     top-level element after a swap
//
// Run via `nix run .#visual`; tests skip gracefully without a browser.

func htmxBundledSource(t *testing.T) []byte {
	t.Helper()

	_, file, _, _ := runtime.Caller(0) //nolint:dogsled // pc and line intentionally discarded
	path := filepath.Join(filepath.Dir(file), "..", "layout", "static", "htmx.min.js")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read pinned htmx bundle: %v", err)
	}

	return data
}

func htmxNonce(t *testing.T) string {
	t.Helper()

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("generate nonce: %v", err)
	}

	return hex.EncodeToString(buf)
}

type htmxNonceHits struct {
	swap atomic.Int64
}

// htmxNonceServer serves a nonce-CSP page with the pinned htmx bundle and an
// endpoint whose fragment carries a stamped script, an unstamped script and a
// fragment-level htmx:load listener target. inlineConfigNonce controls the
// htmx.config.inlineScriptNonce hazard arm.
func htmxNonceServer(t *testing.T, inlineConfigNonce bool) (*httptest.Server, *htmxNonceHits) {
	t.Helper()

	nonce := htmxNonce(t)
	hits := &htmxNonceHits{}
	src := htmxBundledSource(t)

	configScript := ""
	if inlineConfigNonce {
		configScript = `<script nonce="` + nonce + `">htmx.config.inlineScriptNonce='"` + nonce + `"'.slice(1,-1);</script>`
	}

	page := []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8">` +
		`<script nonce="` + nonce + `" src="/htmx.js"></script></head><body>` +
		`<script nonce="` + nonce + `">window.__cspViolations=[];document.addEventListener('securitypolicyviolation',function(e){window.__cspViolations.push(e.effectiveDirective+' '+(e.sample||'').slice(0,60));});` +
		`window.__loads=[];document.body.addEventListener('htmx:load',function(e){window.__loads.push((e.target.id||e.target.tagName));});</script>` +
		configScript +
		`<div id="host">initial</div>` +
		`<button id="go" hx-get="/fragment" hx-target="#host" hx-swap="innerHTML">go</button>` +
		`</body></html>`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/htmx.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = w.Write(src)
		case "/fragment":
			hits.swap.Add(1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			// stamped: carries the page nonce itself; unstamped: must be
			// blocked by the CSP; loader: records the fragment-level
			// htmx:load dispatch.
			_, _ = w.Write([]byte(
				`<div id="frag">frag</div>` +
					`<script id="stamped" nonce="` + nonce + `">window.__stampedRan=true;</script>` +
					`<script id="unstamped">window.__unstampedListed=true;</script>` +
					`<script id="loader" nonce="` + nonce + `">window.__fragLoaded=true;</script>`))
		default:
			w.Header().Set("Content-Security-Policy",
				"default-src 'none'; script-src 'nonce-"+nonce+"' 'report-sample'; style-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		}
	}))
	t.Cleanup(srv.Close)

	return srv, hits
}

func TestHtmxFragmentScriptNonceCSP(t *testing.T) {
	t.Parallel()

	srv, hits := htmxNonceServer(t, false)

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		pollTrue(`!!window.htmx`),
		chromedp.Click("#go", chromedp.NodeVisible),
		pollTrue(`document.getElementById('frag') !== null`),
		chromedp.Sleep(400*time.Millisecond),
	); err != nil {
		t.Fatalf("drive: %v", err)
	}

	var (
		stampedRan  string
		fragLoaded  string
		violations  string
		loadTargets string
	)
	if err := chromedp.Do(ctx,
		evalExprInto(`String(window.__stampedRan === true)`, &stampedRan),
		evalExprInto(`String(window.__fragLoaded === true)`, &fragLoaded),
		evalExprInto(`JSON.stringify(window.__cspViolations)`, &violations),
		evalExprInto(`JSON.stringify(window.__loads)`, &loadTargets),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if hits.swap.Load() != 1 {
		t.Errorf("fragment endpoint hit %d times, want 1", hits.swap.Load())
	}

	if stampedRan != "true" {
		t.Errorf("a server-stamped nonce on a swapped-in script must survive the swap and run")
	}

	if fragLoaded != "true" {
		t.Errorf("the stamped script inside the fragment did not run (fragment htmx:load listener dead)")
	}

	if loadTargets == "" || loadTargets == "null" {
		t.Errorf("no htmx:load targets recorded: %s", loadTargets)
	}

	if violations == "[]" {
		t.Errorf(
			"expected the unstamped inline script to be BLOCKED (no script-src violation recorded: %s)",
			violations,
		)
	}
}

func TestHtmxInlineScriptNonceHazard(t *testing.T) {
	t.Parallel()

	srv, _ := htmxNonceServer(t, true)

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		pollTrue(`!!window.htmx && window.htmx.config.inlineScriptNonce !== ""`),
		chromedp.Click("#go", chromedp.NodeVisible),
		pollTrue(`document.getElementById('frag') !== null`),
		chromedp.Sleep(400*time.Millisecond),
	); err != nil {
		t.Fatalf("drive: %v", err)
	}

	var unstampedRan string
	if err := chromedp.Do(ctx,
		evalExprInto(`String(window.__unstampedListed === true)`, &unstampedRan),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if unstampedRan != "true" {
		t.Errorf("with htmx.config.inlineScriptNonce set, even the UNSTAMPED script must run (the documented hazard)")
	}
}
