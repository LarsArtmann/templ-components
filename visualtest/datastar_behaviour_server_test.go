package visualtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/larsartmann/go-datastar/static"
)

// The Datastar behaviour E2E suite pins the facts the research probes
// established on 2026-12-16 (docs/research/evidence/datastar-behaviour-probe/
// and docs/datastar-runtime-facts.md §"Expression function parameters"):
//
//   - in an expression the element is `el`; `$el` is a signal lookup and throws
//   - attributes activate on arrival (innerHTML after the runtime is ready)
//   - a throwing data-init at page load is fail-stop for every later element
//     AND every later patch; inside a patch it stays in that patch (a later
//     separate patch still activates)
//   - an `error` raised before the runtime is ready never reaches
//     data-on:error; the data-init rescue covers it; `__once` bounds repeats
//   - a real scrollLeft change (native scroll event) drives the carousel-index
//     expression
//
// Each route carries ONE failure class: a throwing expression aborts the
// runtime's initial walk and would spoil every later scenario on the page —
// itself one of the pinned facts. The default-mode test is the control arm;
// the CSP-mode test runs the same page under a nonce-only CSP with the html
// data-nonce activation attribute and no 'unsafe-eval'.
//
// Run via `nix run .#visual`; tests skip gracefully without a browser.

const behaviourRuntimeDelay = 300 * time.Millisecond

// lateSubtreeTemplate is the subtree the fail-stop test and its control arm
// insert once the page has loaded: a data-init wrapper around a wired button.
// Inside a <template> it is inert, so the runtime's initial walk never sees
// it; the test decides when it arrives.
const lateSubtreeTemplate = `<template id="late-tpl"><div id="good3" data-init="el.dataset.ran='y'">` +
	`<button id="good3btn" data-on:click="document.getElementById('good3out').textContent='clicked'"></button>` +
	`<span id="good3out"></span></div></template>`

// behaviourResultSettleDelay lets the clean page's own timers finish before
// its results are read: the 250 ms arrival step and the 500 ms carousel
// readback.
const behaviourResultSettleDelay = 700 * time.Millisecond

// behaviourPNG is a 1x1 transparent PNG.
var behaviourPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
	0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
	0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

func nonceAttr(strict bool, nonce string) string {
	if strict {
		return `nonce="` + nonce + `" `
	}

	return ""
}

func styleNonceAttr(strict bool, nonce string) string {
	if strict {
		return ` nonce="` + nonce + `"`
	}

	return ""
}

func inlineScript(strict bool, nonce, body string) string {
	return `<script ` + nonceAttr(strict, nonce) + `>` + body + `</script>`
}

// datastarBehaviourServer serves one scenario route. kind is one of "clean"
// (behaviour assertions), "abort" (fail-stop at page-load init),
// "patchabort" (fail-stop containment inside a patch). strict adds the
// nonce-only CSP header, html data-nonce and nonce'd inline scripts.
func datastarBehaviourServer(t *testing.T, strict bool, kind string) *httptest.Server {
	t.Helper()

	nonce := cspSpikeNonce(t)

	prepare := inlineScript(strict, nonce,
		`window.__cspViolations=[];`+
			`document.addEventListener('securitypolicyviolation',function(e){window.__cspViolations.push(e.effectiveDirective+' '+(e.sample||'').slice(0,80));});`+
			`window.__errCount=0;`+
			`document.addEventListener('error',function(e){if(e.target&&e.target.id==='imgonce')window.__errCount++;},true);`+
			`window.__pageErrors=[];window.addEventListener('error',function(e){window.__pageErrors.push(String((e.error&&e.error.message)||e.message).slice(0,120));});`+
			`window.__console=[];`+
			`['error','warn'].forEach(function(m){var o=console[m].bind(console);console[m]=function(){window.__console.push(m+': '+Array.prototype.map.call(arguments,String).join(' ').slice(0,140));o.apply(console,arguments);};});`+
			`window.__res={readySeen:false};`+
			`window.__dsReady=false;`+
			`document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});`)

	htmlOpen := `<!doctype html><html lang="en"`
	if strict {
		htmlOpen += ` data-nonce="` + nonce + `"`
	}

	htmlOpen += `><head><meta charset="utf-8">` + prepare +
		`<style` + styleNonceAttr(strict, nonce) + `>#car,#cartrack{width:100px}#cartrack{overflow-x:auto;display:flex}#cartrack>div{flex:0 0 100px;height:10px}</style>` +
		`<script type="module" ` + nonceAttr(strict, nonce) + `src="/datastar.js"></script></head><body>`

	cspHeader := ""
	if strict {
		cspHeader = "default-src 'none'; script-src 'nonce-" + nonce +
			"' 'report-sample'; style-src 'self' 'nonce-" + nonce + "'; connect-src 'self'; img-src 'self' data:; " +
			"base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	}

	body := ""

	switch kind {
	case "clean":
		body = lateSubtreeTemplate +
			`<button id="elthrow" data-on:click="$r = $el.closest('body').tagName"><output id="throwout" data-text="$r">init</output></button>` +
			`<button id="elhit" data-on:click="el.dataset.hit='yes'">hit</button>` +
			`<div id="host"></div>` +
			`<img id="imgs" src="/img/broken" alt="" data-on:error="el.src='/img/ok'">` +
			`<img id="imgr" src="/img/broken" alt="" data-init="(!el.naturalWidth && el.complete) && (el.src='/img/ok')">` +
			`<div id="car" data-signals="{idx: -1}">` +
			`<div id="cartrack" data-on:scroll__debounce.100ms="$idx = Math.round(el.scrollLeft / el.offsetWidth)">` +
			`<div>a</div><div>b</div></div>` +
			`<output id="carout" data-text="$idx">?</output></div>` +
			inlineScript(
				strict,
				nonce,
				`document.addEventListener('datastar-ready',function(){
setTimeout(function(){
var r=window.__res;r.readySeen=true;
try{var t=document.getElementById('elthrow');t.click();}catch(e){r.elThrowDriverErr=String(e&&e.message).slice(0,80);}
var h=document.getElementById('elhit');
try{h.click();}catch(e){r.elHitDriverErr=String(e&&e.message).slice(0,80);}
r.elHitWorks=h.dataset.hit==='yes';
r.throwoutStillInit=document.getElementById('throwout').textContent.trim()==='init';
var host=document.getElementById('host');
host.innerHTML='<div id="arr" data-init="el.dataset.ran=\'y\'"><button id="arrbtn" data-on:click="document.getElementById(\'arrout\').textContent=\'clicked\'"></button></div><output id="arrout">init</output><img id="imgonce" src="/img/broken" alt="" data-on:error__once="el.src=\'/img/broken2\'">';
setTimeout(function(){
r.arrivalInit=document.getElementById('arr').dataset.ran==='y';
document.getElementById('arrbtn').click();
r.arrivalClick=document.getElementById('arrout').textContent==='clicked';
r.imgMissed=document.getElementById('imgs').getAttribute('src')==='/img/broken';
r.imgRescued=document.getElementById('imgr').src.endsWith('/img/ok');
var tr=document.getElementById('cartrack');
tr.scrollLeft=100;
setTimeout(function(){r.carouselIdx=document.getElementById('carout').textContent.trim();},500);
},250);
},200);});`,
			)
	case "abort":
		// The init failure signals the page itself: `__boom()` marks the
		// <html> element and THEN throws, so `data-boom` is the explicit
		// record that the runtime's initial walk failed. The late subtree
		// stays inert in a <template> until the TEST inserts it after that
		// record. A page timer cannot do that: /datastar.js answers after
		// behaviourRuntimeDelay, so a timer would insert the subtree before
		// the runtime's first walk and exercise that walk, not an arrival
		// after the failure (PR #129 and #130 reviews).
		body = `<div id="boom" data-init="__boom()"></div>` +
			`<div id="good" data-init="el.dataset.ran='y'"></div>` +
			lateSubtreeTemplate +
			inlineScript(strict, nonce,
				`window.__boom=function(){document.documentElement.dataset.boom='y';throw new Error('boom-init');};`)
	case "patchabort":
		body = `<div id="ph1">ph1</div><div id="ph2">ph2</div>` +
			`<button id="patchbad" data-on:click="@get('/api/patch-bad')">pb</button>` +
			`<button id="patchok" data-on:click="@get('/api/patch-clean-2')">pc</button>` +
			inlineScript(strict, nonce, `document.addEventListener('datastar-ready',function(){
setTimeout(function(){
document.getElementById('patchbad').click();
setTimeout(function(){document.getElementById('patchok').click();},250);
},200);});`)
	}

	page := []byte(htmlOpen + body + `</body></html>`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/datastar.js":
			time.Sleep(behaviourRuntimeDelay)
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = w.Write(static.Bytes())
		case "/img/ok":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(behaviourPNG)
		case "/img/broken", "/img/broken2":
			http.Error(w, "gone", http.StatusNotFound)
		case "/api/patch-bad":
			w.Header().Set("Datastar-Selector", "#ph1")
			w.Header().Set("Datastar-Mode", "inner")
			_, _ = w.Write(
				[]byte(
					`<div data-init="throw new Error('patch-boom')"></div><div id="good2" data-init="el.dataset.ran='y'"></div>`,
				),
			)
		case "/api/patch-clean-1":
			w.Header().Set("Datastar-Selector", "#ph1")
			w.Header().Set("Datastar-Mode", "inner")
			_, _ = w.Write([]byte(`<div id="good3" data-init="el.dataset.ran='y'"></div>`))
		case "/api/patch-clean-2":
			w.Header().Set("Datastar-Selector", "#ph2")
			w.Header().Set("Datastar-Mode", "inner")
			_, _ = w.Write([]byte(`<div id="good4" data-init="el.dataset.ran='y'"></div>`))
		default:
			if cspHeader != "" {
				w.Header().Set("Content-Security-Policy", cspHeader)
			}

			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		}
	}))
	t.Cleanup(srv.Close)

	return srv
}

func assertBehaviourClean(t *testing.T, srv *httptest.Server) {
	t.Helper()

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		pollTrue(`window.__res.elHitWorks === true`),
		pollTrue(`window.__res.arrivalClick === true`),
		pollTrue(`String(window.__res.carouselIdx) === '1'`),
		pollTrue(`JSON.stringify(window.__console).includes('closest is not a function')`),
		chromedp.Sleep(behaviourResultSettleDelay),
	); err != nil {
		var diag string

		_ = chromedp.Do(
			ctx,
			evalExprInto(
				`JSON.stringify({res:window.__res,errs:window.__pageErrors,con:window.__console,csp:window.__cspViolations,ready:String(window.__dsReady)})`,
				&diag,
			),
		)
		t.Fatalf("drive clean page: %v; diag=%s", err, diag)
	}

	var (
		elHitWorks    string
		arrivalInit   string
		imgMissed     string
		imgRescued    string
		onceCount     string
		windowConsole string
		cspViol       string
	)
	if err := chromedp.Do(ctx,
		evalExprInto(`String(window.__res.elHitWorks)`, &elHitWorks),
		evalExprInto(`String(window.__res.arrivalInit)`, &arrivalInit),
		evalExprInto(`String(window.__res.imgMissed)`, &imgMissed),
		evalExprInto(`String(window.__res.imgRescued)`, &imgRescued),
		evalExprInto(`String(window.__errCount)`, &onceCount),
		evalExprInto(`JSON.stringify(window.__console)`, &windowConsole),
		evalExprInto(`JSON.stringify(window.__cspViolations)`, &cspViol),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if elHitWorks != "true" {
		t.Errorf("el handler did not run after the $el throw (elHitWorks=%s)", elHitWorks)
	}

	if arrivalInit != "true" {
		t.Errorf("data-init did not activate on an element arriving via innerHTML after ready")
	}

	if imgMissed != "true" {
		t.Errorf("data-on:error must MISS an error raised before the runtime was ready")
	}

	if imgRescued != "true" {
		t.Errorf("data-init rescue must fix the already-broken image")
	}

	if onceCount != "2" {
		t.Errorf("__once must bound imgonce to exactly 2 error events (initial + fallback), got %s", onceCount)
	}

	if !strings.Contains(windowConsole, "closest is not a function") {
		t.Errorf("calling $el.closest must throw at click time, console: %s", windowConsole)
	}

	if cspViol != "[]" {
		t.Errorf("unexpected CSP violations: %s", cspViol)
	}
}
