package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/utils"
)

// These tests close the two stand-in gaps of the behaviour probes: the probe
// pages called page-level helper look-alikes from Datastar expressions, and
// cleanup on removal was a bundle read. Here the REAL library matcher
// (window.tcSearch, utils.SearchMatcherScript) is called from `data-show` and
// `data-text` expressions, and an interval action's teardown is measured on
// the pinned runtime after the element is removed by a patch.

// visibleRows is evaluated in the page: the text of every .row that is not
// display:none, joined with "|".
const helperVisibleRows = `[].filter.call(document.querySelectorAll('.row'),function(r){return getComputedStyle(r).display!=='none'})` +
	`.map(function(r){return r.textContent}).join('|')`

func TestRealSearchMatcherInsideDatastarExpressions(t *testing.T) {
	ctx, cancel := newTab(t)
	defer cancel()

	srv := helpersServer(t, nil)
	defer srv.Close()

	type queryCase struct {
		typed  string
		rows   string
		ranked string
	}

	cases := []queryCase{
		{typed: "", rows: "Alpha widget|Beta gadget|Alpha gadget", ranked: "a:0 b:0 c:0"},
		{typed: "alpha", rows: "Alpha widget|Alpha gadget", ranked: "a:2 c:2"},
		{typed: "alpha gadget", rows: "Alpha gadget", ranked: "c:4"},
		{typed: "zzz", rows: "", ranked: ""},
		{typed: `"Alpha Widget"`, rows: "Alpha widget", ranked: "a:3"},
	}

	step := func(label string, actions ...chromedp.Action[chromedp.Void]) {
		t.Helper()

		if err := chromedp.Do(ctx, actions...); err != nil {
			var pageRows, pageRanked string

			_ = chromedp.Do(ctx,
				evalExprInto(helperVisibleRows, &pageRows),
				evalExprInto(`document.getElementById('rank').textContent`, &pageRanked),
			)

			t.Fatalf("%s: %v; rows=%q ranked=%q", label, err, pageRows, pageRanked)
		}
	}

	step("navigate", chromedp.Navigate(srv.URL+"/"))
	step("runtime-ready", pollTrue(`window.__dsReady === true && !!window.tcSearch`))

	for _, tc := range cases {
		// Each query reaches the runtime through the input event the
		// data-bind attribute listens to (v1 renamed data-model to data-bind;
		// the repo's established Datastar typing idiom sets the value and
		// dispatches the event).
		step("set "+tc.typed, evalVoid(`(function(){var i=document.getElementById('query-input');i.value=`+
			strconv.Quote(tc.typed)+`;i.dispatchEvent(new Event('input',{bubbles:true}));})()`))

		step("rows "+tc.typed, pollTrue(helperVisibleRows+" === "+strconv.Quote(tc.rows)))
		step("ranked "+tc.typed, pollTrue(
			`document.getElementById('rank').textContent === `+strconv.Quote(tc.ranked)))
	}
}

func TestIntervalTeardownStopsWhenTheElementIsRemoved(t *testing.T) {
	ctx, cancel := newTab(t)
	defer cancel()

	srv := helpersServer(t, func(w io.Writer) {
		writeSSEPatch(w, "#tick", "remove", "")
	})
	defer srv.Close()

	step := func(label string, actions ...chromedp.Action[chromedp.Void]) {
		t.Helper()

		if err := chromedp.Do(ctx, actions...); err != nil {
			var diag string

			_ = chromedp.Do(ctx, evalExprInto(
				`JSON.stringify({tick:!!document.getElementById('tick'),ticks:document.getElementById('tick-count').textContent})`,
				&diag,
			))
			t.Fatalf("%s: %v; diag=%s", label, err, diag)
		}
	}

	step("navigate", chromedp.Navigate(srv.URL+"/"))
	step("runtime-ready", pollTrue(`window.__dsReady === true`))
	step("interval-runs", pollTrue(`Number(document.getElementById('tick-count').textContent) >= 6`))
	step("click-remove", chromedp.Click("#rm", chromedp.NodeVisible))
	step("element-removed", pollTrue(`!document.getElementById('tick')`))

	var before float64
	if err := chromedp.Do(
		ctx,
		evalExprInto(
			`window.__tcUntil = performance.now() + 600, Number(document.getElementById('tick-count').textContent)`,
			&before,
		),
	); err != nil {
		t.Fatalf("read ticks: %v", err)
	}

	step("window-elapsed", pollTrue(`performance.now() >= window.__tcUntil`))

	var after float64
	if err := chromedp.Do(
		ctx,
		evalExprInto(`Number(document.getElementById('tick-count').textContent)`, &after),
	); err != nil {
		t.Fatalf("read ticks after: %v", err)
	}

	// The interval fires every 50 ms (about 12 ticks in the window). One tick
	// may have been in flight when the patch removed the element; anything
	// beyond that means the runtime never tore the action down.
	if grew := after - before; grew > 1 {
		t.Errorf("interval kept running after its element was removed: ticks grew by %.0f in 600 ms", grew)
	}
}

// helpersServer serves the helper page: the real search matcher, the pinned
// Datastar runtime, and (optionally) an /api/remove endpoint whose patch
// removes the interval element.
func helpersServer(t *testing.T, removePatch func(io.Writer)) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	const nonce = "ds-helpers-nonce"

	mux := http.NewServeMux()

	mux.HandleFunc("/datastar.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(static.Bytes())
	})

	mux.HandleFunc("/app.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write(css)
	})

	if removePatch != nil {
		mux.HandleFunc("/api/remove", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")

			removePatch(w)

			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		props := layout.DefaultPageProps()
		props.Title = "Helpers e2e"
		props.CSSPath = "/app.css"
		props.Nonce = nonce
		props.HeadContent = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w,
				`<script nonce="`+nonce+`">window.__dsReady=false;`+
					`document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>`); err != nil {
				return err
			}

			return utils.SearchMatcherScript(nonce).Render(ctx, w)
		})

		body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, component := range []templ.Component{
				datastar.SDKScript(datastar.SDKScriptProps{Nonce: nonce, Src: "/datastar.js"}),
				templ.Raw(`<div data-signals="{'q': '', 'ticks': 0}">
<input id="query-input" data-bind="q" aria-label="Query">
<div id="rows">
<p class="row" data-show="tcSearch.matches($q,['Alpha widget'])">Alpha widget</p>
<p class="row" data-show="tcSearch.matches($q,['Beta gadget'])">Beta gadget</p>
<p class="row" data-show="tcSearch.matches($q,['Alpha gadget'])">Alpha gadget</p>
</div>
<output id="rank" data-text="tcSearch.rank($q,[{name:'t',weight:1}],[{id:'a',fields:{t:'Alpha widget'}},{id:'b',fields:{t:'Beta gadget'}},{id:'c',fields:{t:'Alpha gadget'}}]).map(function(h){return h.id+':'+h.score}).join(' ')"></output>
<div id="tick" data-on-interval__duration.50ms="$ticks = $ticks + 1"></div>
<output id="tick-count" data-text="$ticks"></output>
<button id="rm" type="button" data-on:click="@get('/api/remove')">remove</button>
</div>`),
			} {
				if err := component.Render(ctx, w); err != nil {
					return err
				}
			}

			return nil
		})

		if err := layout.Base(props).Render(templ.WithChildren(ctx, body), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}
