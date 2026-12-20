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
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/layout"
)

// TestRelativeTimeAndTooltipArriveThroughDatastarPatch extends the carousel
// arrival proof to the other two scripts on the singleton-script writer.
// Both arrive inside one real SSE patch, rendered WITHOUT the page nonce. On
// this page (no CSP) the fragment's scripts run, but the page guard keeps
// their bodies from binding a second instance, so only the rebinder binds
// what arrived: the RelativeTime live-updater must format the arrived
// <time> elements (including a stale-text stand-in, the state a long-cached
// fragment or a client-side morph leaves behind), and the Tooltip aria
// propagation must copy aria-describedby onto the arrived trigger button.
func TestRelativeTimeAndTooltipArriveThroughDatastarPatch(t *testing.T) {
	ctx, cancel := newTab(t)
	defer cancel()

	nonce := "ds-arrival-nonce"
	moment := time.Now().Add(-2 * time.Hour)

	srv := arrivalAuxServer(t, nonce, moment)
	defer srv.Close()

	step := func(label string, actions ...chromedp.Action[chromedp.Void]) {
		t.Helper()

		if err := chromedp.Do(ctx, actions...); err != nil {
			var diag string

			_ = chromedp.Do(ctx, evalExprInto(
				`JSON.stringify({rt:!!window.tcRelativeTimeAttached,tip:!!window.tcTooltipAriaAttached,`+
					`arr:!!document.getElementById('arrived'),`+
					`stale:(document.getElementById('stale')||{}).textContent,`+
					`desc:(document.getElementById('tip-trigger')||{getAttribute:function(){return 'none'}}).getAttribute('aria-describedby'),`+
					`viol:(window.__cspViolations||[]).length})`, &diag))

			t.Fatalf("%s: %v; diag=%s", label, err, diag)
		}
	}

	step("navigate", chromedp.Navigate(srv.URL+"/"))
	step(
		"scripts-bound",
		pollTrue(
			`window.__dsReady === true && window.tcRelativeTimeAttached === true && window.tcTooltipAriaAttached === true`,
		),
	)
	step("click-add", chromedp.Click("#add", chromedp.NodeVisible))
	step("patch-arrived", pollTrue(`!!document.getElementById('arrived')`))
	// The 3 s bounds keep the 30 s refresh interval out of the proof: only the
	// arrival replay can format the patch's elements that fast.
	step(
		"stale-time-formatted",
		pollTrue(
			`document.getElementById('stale').textContent === '2 hours ago'`,
			chromedp.WithPollingTimeout(3*time.Second),
		),
	)
	step(
		"arrived-time-formatted",
		pollTrue(
			`document.getElementById('arrived-time').textContent === '2 hours ago'`,
			chromedp.WithPollingTimeout(3*time.Second),
		),
	)
	step(
		"tooltip-aria-propagated",
		pollTrue(`document.getElementById('tip-trigger').getAttribute('aria-describedby') === `+
			`document.getElementById('arrived-tip').getAttribute('aria-describedby')`, chromedp.WithPollingTimeout(3*time.Second)),
	)

	var viol string
	if err := chromedp.Do(ctx, evalExprInto(`JSON.stringify(window.__cspViolations||[])`, &viol)); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if viol != "[]" {
		t.Errorf("unexpected CSP violations: %s", viol)
	}
}

// arrivalAuxServer serves the host page (a live RelativeTime and a Tooltip,
// both nonce'd, so both singleton scripts run) and an /api/add SSE endpoint
// that patches in a RelativeTime, a stale-text <time> stand-in and a Tooltip
// with NO nonce.
func arrivalAuxServer(t *testing.T, nonce string, moment time.Time) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	twoHoursAgo := func(id, scriptNonce string) templ.Component {
		// The constructor, not a struct literal: AutoRefresh is true only
		// through DefaultRelativeTimeProps (the documented zero value is off).
		props := display.DefaultRelativeTimeProps()
		props.Time = moment
		props.ID = id
		props.Nonce = scriptNonce

		return display.RelativeTime(props)
	}

	tooltip := func(id, triggerID, scriptNonce string) templ.Component {
		props := display.DefaultTooltipProps()
		props.ID = id
		props.Nonce = scriptNonce
		props.Text = "Arrived tip"

		// Tooltip takes its trigger through the templ children context.
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			children := templ.Raw(`<button type="button" id="` + triggerID + `">Hover me</button>`)

			return display.Tooltip(props).Render(templ.WithChildren(context.Background(), children), w)
		})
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

		_, _ = io.WriteString(&b, `<div id="arrived">`)

		for _, component := range []templ.Component{
			twoHoursAgo("arrived-time", ""),
			templ.Raw(`<time id="stale" data-tc-relative datetime="` + moment.Format(time.RFC3339) + `">not formatted</time>`),
			tooltip("arrived-tip", "tip-trigger", ""),
		} {
			if err := component.Render(context.Background(), &b); err != nil {
				t.Errorf("render arrived component: %v", err)
			}
		}

		_, _ = io.WriteString(&b, `</div>`)

		writeSSEPatch(w, "body", "append", b.String())

		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		props := layout.DefaultPageProps()
		props.Title = "Arrival e2e (relative time, tooltip)"
		props.CSSPath = "/app.css"
		props.Nonce = nonce
		props.HeadContent = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(
				w,
				`<script nonce="`+nonce+`">window.__cspViolations=[];document.addEventListener('securitypolicyviolation',function(e){window.__cspViolations.push(e.effectiveDirective);});`+
					`window.__dsReady=false;document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>`,
			)

			return err
		})

		body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, component := range []templ.Component{
				datastar.SDKScript(datastar.SDKScriptProps{Nonce: nonce, Src: "/datastar.js"}),
				twoHoursAgo("host-time", nonce),
				tooltip("host-tip", "host-tip-trigger", nonce),
				templ.Raw(`<button id="add" type="button" data-on:click="@get('/api/add')">add</button>`),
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
