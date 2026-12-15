package visualtest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/layout"
)

const selfHostNonce = "selfhost-nonce"

// selfHostPage is one page on the self-hosted runtime and nothing else: no
// htmx, no CDN script. The click flips a signal and data-show reveals the
// output, which only happens when the inline module executed.
func selfHostPage() templ.Component {
	content := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := datastar.SDKScript(datastar.SDKScriptProps{
			Src:   datastar.SelfHost,
			Nonce: selfHostNonce,
		}).Render(ctx, w); err != nil {
			return err
		}

		_, err := io.WriteString(w,
			`<main><button id="go" type="button" data-on:click="$seen = true">Go</button>`+
				`<span id="out" data-show="$seen">shown</span></main>`)

		return err
	})

	props := layout.DefaultPageProps()
	props.Title = "Datastar self-hosted runtime"
	props.HTMXSrc = layout.HTMXNone

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(props).Render(templ.WithChildren(ctx, content), w)
	})
}

// selfHostServer serves the page under a policy that names no CDN host: the
// inline module passes only through its nonce, and any external script would
// be blocked, so a working page proves the runtime needs nothing off-origin.
// 'unsafe-eval' stays, because the runtime compiles expressions with the
// Function constructor.
func selfHostServer(t *testing.T) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/app.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(css)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; script-src 'nonce-"+selfHostNonce+"' 'unsafe-eval'; "+
				"style-src 'self' 'unsafe-inline'; connect-src 'self'")

		if err := selfHostPage().Render(context.Background(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

// TestDatastarSelfHostRunsInlineUnderCSP browser-proves datastar.SelfHost:
// string tests can pin the module tag around the pinned bundle, only a
// browser shows that the inline copy executes and drives expressions.
func TestDatastarSelfHostRunsInlineUnderCSP(t *testing.T) {
	server := selfHostServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	var (
		mu       sync.Mutex
		requests []string
	)

	if err := chromedp.Listen(ctx, func(ev any) {
		if req, ok := ev.(*network.EventRequestWillBeSent); ok {
			mu.Lock()
			defer mu.Unlock()

			requests = append(requests, req.Request.URL)
		}
	}); err != nil {
		t.Fatalf("visualtest[datastar-selfhost]: listen for network events: %v", err)
	}

	enableNetwork := chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, network.Enable, network.EnableParams{})

		return err
	})

	if err := chromedp.Do(ctx,
		enableNetwork,
		chromedp.Navigate(server.URL),
		chromedp.WaitReady("body"),
	); err != nil {
		t.Fatalf("visualtest[datastar-selfhost]: navigate: %v", err)
	}

	// The Base shell carries its own theme script, so the count targets the
	// module: exactly one, inline, and no script anywhere loads from a URL.
	inlineModuleOnly := `document.querySelectorAll('script[src]').length === 0 ` +
		`&& document.querySelectorAll('script[type="module"]').length === 1`
	if err := chromedp.Do(ctx, pollTrue(inlineModuleOnly, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("visualtest[datastar-selfhost]: the page must carry one inline module and no external script: %v", err)
	}

	// The click is repeated inside the predicate: the runtime binds the
	// listener shortly after the module executes, so one early click could
	// land before it exists.
	clickAndRead := `(() => {document.getElementById('go').click(); ` +
		`return getComputedStyle(document.getElementById('out')).display !== 'none';})()`
	if err := chromedp.Do(ctx, pollTrue(clickAndRead, chromedp.WithPollingTimeout(10*time.Second))); err != nil {
		t.Fatalf("visualtest[datastar-selfhost]: the inline runtime did not react to the click: %v", err)
	}

	mu.Lock()
	leaked := make([]string, 0, len(requests))

	for _, url := range requests {
		if !strings.HasPrefix(url, server.URL+"/") && !strings.HasPrefix(url, "data:") {
			leaked = append(leaked, url)
		}
	}

	mu.Unlock()

	if len(leaked) > 0 {
		t.Errorf("visualtest[datastar-selfhost]: a self-hosted page must not request anything off-origin: %s",
			strings.Join(leaked, ", "))
	}
}

// TestDatastarSelfHostPageRenders keeps the browser fixture honest without a
// browser: the page renders, carries the nonce on its module tag and loads no
// external runtime, so the browser proof above cannot pass on a fixture that
// silently lost its script.
func TestDatastarSelfHostPageRenders(t *testing.T) {
	t.Parallel()

	var page bytes.Buffer

	if err := selfHostPage().Render(t.Context(), &page); err != nil {
		t.Fatalf("render: %v", err)
	}

	if want := `<script type="module" nonce="` + selfHostNonce + `">`; !strings.Contains(page.String(), want) {
		t.Errorf("module tag with the nonce not rendered")
	}

	if strings.Contains(page.String(), `<script type="module" src=`) || strings.Contains(page.String(), "jsdelivr") {
		t.Errorf("a self-hosted page must load no external runtime")
	}
}
