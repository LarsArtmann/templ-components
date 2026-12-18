package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/layout"
)

// TestLibraryCarouselArrivesThroughDatastarPatch is the §7.1 acceptance proof
// for the singleton-script writer: a Carousel that FIRST arrives inside a
// Datastar patch must be fully functional. A Datastar patch fires no htmx
// event, and an arrived instance's own script is not a dependable binder
// (whether it runs depends on the page's CSP, and a page-guarded body skips
// itself on every instance after the first), so the writer's
// MutationObserver replay (registered through __tcRebindRegister) must bind
// the arrived tracks: scrolling syncs the dots. The component renders
// through the real display.Carousel with its real Nonce and the pinned
// runtime bundle; the patch arrives over a real SSE datastar-patch-elements
// stream.
func TestLibraryCarouselArrivesThroughDatastarPatch(t *testing.T) {
	ctx, cancel := newTab(t)
	defer cancel()

	nonce := "ds-arrival-nonce"

	srv := arrivalServer(t, nonce)
	defer srv.Close()

	step := func(label string, actions ...chromedp.Action[chromedp.Void]) {
		t.Helper()

		if err := chromedp.Do(ctx, actions...); err != nil {
			var diag string

			_ = chromedp.Do(ctx, evalExprInto(
				`JSON.stringify({ready:!!window.__dsReady,att:!!window.tcCarouselAttached,`+
					`add:!!document.getElementById('add'),arr:!!document.getElementById('arrived'),`+
					`t:(function(){var x=document.querySelector('#arrived [data-tc-carousel-track]');return x?x.scrollLeft+'/'+x.scrollWidth+'/'+x.offsetWidth:'none';})(),`+
					`d:[].map.call(document.querySelectorAll('#arrived [data-tc-carousel-dot]'),function(y){return (y.firstElementChild||y).className.slice(0,26);}),`+
					`viol:(window.__cspViolations||[]).length,con:(window.__console||[]).slice(-2)})`, &diag))

			t.Fatalf("%s: %v; diag=%s", label, err, diag)
		}
	}

	step("navigate", chromedp.Navigate(srv.URL+"/"))
	step("runtime-ready", pollTrue(`window.__dsReady === true`))
	step("script-bound", pollTrue(`window.tcCarouselAttached === true`))
	// The body keeps its own function scope: a leaked `var activeDot` would
	// have collided with the consumer page's top-level `const activeDot` (a
	// SyntaxError before any listener was installed) and would show up here.
	step(
		"no-page-globals",
		pollTrue(
			`typeof window.activeDot === 'undefined' && typeof window.idleDot === 'undefined'`+
				` && typeof window.tcBindTracks === 'undefined' && typeof window.tcUpdateDots === 'undefined'`,
		),
	)
	step("click-add", chromedp.Click("#add", chromedp.NodeVisible))
	step("patch-arrived", pollTrue(`!!document.getElementById('arrived')`))
	step("track-bound", pollTrue(`document.querySelector('#arrived [data-tc-carousel-track]').dataset.tcBound === '1'`))
	step(
		"scroll",
		evalVoid(
			`(function(){var t=document.querySelector('#arrived [data-tc-carousel-track]');t.scrollLeft=t.offsetWidth;})()`,
		),
	)
	step("dots-sync", pollTrue(`(function(){var dots=document.querySelectorAll('#arrived [data-tc-carousel-dot]');`+
		`if(!dots.length)return false;`+
		`var cls=function(d){return (d.firstElementChild||d).className;};`+
		`return (dots[1]&&cls(dots[1]).indexOf('bg-accent-600')>-1)||(cls(dots[0]).indexOf('bg-accent-600')<0);})()`))

	var (
		registry string
		viol     string
	)
	if err := chromedp.Do(ctx,
		evalExprInto(`JSON.stringify(Object.keys(window.__tcRebind||{}))`, &registry),
		evalExprInto(`JSON.stringify(window.__cspViolations||[])`, &viol),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if !strings.Contains(registry, "Carousel") {
		t.Errorf("the carousel rebinder must be registered, registry: %s", registry)
	}

	if viol != "[]" {
		t.Errorf("unexpected CSP violations: %s", viol)
	}
}

// arrivalServer serves the initial page (carousel A, nonce'd writer script,
// pinned Datastar runtime) and an /api/add SSE endpoint that patches in a
// second, real carousel with no script of its own.
func arrivalServer(t *testing.T, nonce string) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	renderCarousel := func(id string, scriptNonce string) templ.Component {
		props := display.DefaultCarouselProps()
		props.ID = id
		props.Nonce = scriptNonce
		props.ShowIndicators = true
		props.Slides = []display.CarouselSlide{
			{Content: templ.Raw(`<div style="height:80px">one</div>`)},
			{Content: templ.Raw(`<div style="height:80px">two</div>`)},
		}

		return display.Carousel(props)
	}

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

		var b strings.Builder
		if err := renderCarousel("arrived", "").Render(context.Background(), &b); err != nil {
			t.Errorf("render arrived carousel: %v", err)
		}

		writeSSEPatch(w, "body", "append", b.String())

		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		props := layout.DefaultPageProps()
		props.Title = "Arrival e2e"
		props.CSSPath = "/app.css"
		props.Nonce = nonce
		props.HeadContent = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(
				w,
				`<script nonce="`+nonce+`">const activeDot='consumer';const idleDot='consumer';`+
					`window.__cspViolations=[];document.addEventListener('securitypolicyviolation',function(e){window.__cspViolations.push(e.effectiveDirective);});`+
					`window.__dsReady=false;document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>`,
			)

			return err
		})

		body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, component := range []templ.Component{
				datastar.SDKScript(datastar.SDKScriptProps{Nonce: nonce, Src: "/datastar.js"}),
				renderCarousel("host", nonce),
				templ.Raw(`<button id="add" type="button" data-on:click="@get('/api/add')">add</button>`),
			} {
				if err := component.Render(ctx, w); err != nil {
					return err
				}
			}

			return nil
		})

		page := layout.Base(props)
		if err := page.Render(templ.WithChildren(ctx, body), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}
