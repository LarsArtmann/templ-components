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
	"github.com/larsartmann/templ-components/forms"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/utils/wire"
)

// searchRaceE2EPage is the stale-response page: one wired SearchBox whose
// answers land in #race-out.
func searchRaceE2EPage() templ.Component {
	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := forms.SearchBox(forms.SearchBoxProps{
			ID: "race-box", Nonce: "e2e-nonce",
			Label: "Search (server)", Name: "q", Debounce: 20,
			Wire: &wire.Action{URL: "/race", Target: "#race-out"},
		}).Render(ctx, w); err != nil {
			return err
		}

		_, err := io.WriteString(w, `<div id="race-out">idle</div>`)

		return err
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(layout.DefaultPageProps()).Render(templ.WithChildren(ctx, body), w)
	})
}

// searchRaceE2EServer answers one query slowly and every other one at once.
func searchRaceE2EServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = searchRaceE2EPage().Render(r.Context(), w)
	})

	mux.HandleFunc("/race", func(w http.ResponseWriter, r *http.Request) {
		answer := "answer for " + r.URL.Query().Get("q")
		if strings.Contains(answer, "slow") {
			time.Sleep(900 * time.Millisecond)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<div id="race-out">`+answer+`</div>`)
	})

	return httptest.NewServer(mux)
}

// TestSearchStaleResponseE2E proves the stale-request guard end to end
// (A21.2): while a slow first request is still running, a later request is
// answered at once. Without the guard htmx holds the later request behind
// the slow one, so the fast answer arrives only after the delay.
func TestSearchStaleResponseE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := searchRaceE2EServer()
	t.Cleanup(srv.Close)

	ctx, cancel := newTab(t)
	t.Cleanup(cancel)

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	t.Cleanup(tabCancel)

	input := chromedp.CSS("#race-box")
	out := `document.getElementById('race-out').textContent`

	var got string

	if err := chromedp.Do(
		tabCtx,
		chromedp.Navigate(srv.URL),
		chromedp.WaitVisible(input),
		chromedp.SendKeys(input, "slow"),
		chromedp.Sleep(120*time.Millisecond),
		clearSearchInput("race-box"),
		chromedp.SendKeys(input, "fast"),
		pollTrue(
			out+`==='answer for fast'`,
			chromedp.WithPollingTimeout(600*time.Millisecond),
			chromedp.WithPollingInterval(50*time.Millisecond),
		),
		chromedp.Sleep(1500*time.Millisecond),
		evalExprInto(out, &got),
	); err != nil {
		t.Fatalf("the fast answer did not arrive ahead of the slow one: %v (last output %q)", err, got)
	}

	if got != "answer for fast" {
		t.Fatalf("the slow answer overwrote the later one: %q", got)
	}
}
