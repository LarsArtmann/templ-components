package visualtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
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
			// style-src allows inline styles on purpose: htmx injects its
			// default indicator <style> without a nonce, and under
			// `style-src 'self'` that unrelated violation would satisfy any
			// "a violation was recorded" check.
			w.Header().Set("Content-Security-Policy",
				"default-src 'none'; script-src 'nonce-"+nonce+"' 'report-sample'; style-src 'self' 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'")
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
		stampedRan     string
		fragLoaded     string
		unstampedRan   string
		violationsJSON string
		loadsJSON      string
	)
	if err := chromedp.Do(ctx,
		evalExprInto(`String(window.__stampedRan === true)`, &stampedRan),
		evalExprInto(`String(window.__fragLoaded === true)`, &fragLoaded),
		evalExprInto(`String(window.__unstampedListed === true)`, &unstampedRan),
		evalExprInto(`JSON.stringify(window.__cspViolations)`, &violationsJSON),
		evalExprInto(`JSON.stringify(window.__loads)`, &loadsJSON),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	var violations, loads []string

	if err := json.Unmarshal([]byte(violationsJSON), &violations); err != nil {
		t.Fatalf("decode CSP violations %q: %v", violationsJSON, err)
	}

	if err := json.Unmarshal([]byte(loadsJSON), &loads); err != nil {
		t.Fatalf("decode htmx:load targets %q: %v", loadsJSON, err)
	}

	if hits.swap.Load() != 1 {
		t.Errorf("fragment endpoint hit %d times, want 1", hits.swap.Load())
	}

	if stampedRan != "true" {
		t.Errorf("a server-stamped nonce on a swapped-in script must survive the swap and run")
	}

	if fragLoaded != "true" {
		t.Errorf("a second stamped script in the same fragment must run as well (first stamped ran: %s)", stampedRan)
	}

	// The initial <body> event and the inserted fragment's own event are two
	// different targets. A recorded `[]` used to pass the old "not empty"
	// check, so a runtime that stopped dispatching htmx:load stayed green.
	if !slices.Contains(loads, "BODY") {
		t.Errorf("htmx:load must fire once for <body> at init, recorded targets: %v", loads)
	}

	if !slices.Contains(loads, "frag") {
		t.Errorf("htmx:load must fire for the inserted fragment, recorded targets: %v", loads)
	}

	// Blocked means BOTH: the script did not run, and the browser reported a
	// script-src violation for that script. The hazard arm of this file
	// (inlineScriptNonce set) is the negative control: there the same script
	// runs, so "did not run" below is a real distinction.
	if unstampedRan == "true" {
		t.Errorf("an unstamped inline script RAN under a nonce-only script-src")
	}

	if !slices.ContainsFunc(violations, func(v string) bool {
		return strings.HasPrefix(v, "script-src") && strings.Contains(v, "__unstampedListed")
	}) {
		t.Errorf(
			"expected a script-src violation for the unstamped inline script, recorded: %v (ran: %s)",
			violations, unstampedRan,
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
