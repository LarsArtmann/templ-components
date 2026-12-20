package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/navigation"
)

// Shared fixtures and helpers of the LoadMore infinite-scroll browser E2E
// suite (loadmore_infinite_scroll_e2e_test.go and its inner-scroller pair):
// the region ids, the hit counter, the counting htmx fixture server, the
// fixture-open step, the trigger attribute reader, and the reveal
// assertions every transport is held to. Visual environment only: nix run
// .#visual, or CHROMEDP_CHROME_PATH set.

const (
	// loadMoreRevealRegion is the LoadMore wrapper id on both synthetic
	// pages. Under Datastar it is also the patch target: the component
	// contract says to set ID explicitly so the server can address it.
	loadMoreRevealRegion = "items-more"

	// loadMoreRevealEndpoint is the cursor endpoint both fixtures serve.
	loadMoreRevealEndpoint = "/api/items"

	// loadMoreRevealMarker is the element id both fixtures answer with; its
	// arrival in the DOM proves the reveal fetched.
	loadMoreRevealMarker = "items-loaded"

	// loadMoreRevealQuiet is how long a reveal trigger must stay silent:
	// while its element sits below the fold, and again after it fired once.
	loadMoreRevealQuiet = time.Second
)

// loadMoreRevealSpacer pushes the trigger below any viewport: two full
// viewports of empty space above the LoadMore wrapper.
const loadMoreRevealSpacer = `<div style="height:200vh"></div>`

// loadMoreRevealFragment is the unwired answer. hx-target="this" with
// hx-swap="outerHTML" puts it exactly where the button was.
const loadMoreRevealFragment = `<p id="` + loadMoreRevealMarker + `">Loaded</p>`

// loadMoreRevealCounter is the server-side evidence of one fixture endpoint.
type loadMoreRevealCounter struct {
	// hits counts every request the endpoint answered.
	hits atomic.Int32
	// marked counts the requests that carried the Datastar runtime's request
	// marker: exactly those are the ones wire.Handler targets by headers.
	marked atomic.Int32
}

// loadMoreRevealHTMXProps is the unwired component every htmx fixture
// renders: InfiniteScroll with no Wire, so the reveal is the runtime's own
// hx-trigger="revealed".
func loadMoreRevealHTMXProps() navigation.LoadMoreProps {
	return navigation.LoadMoreProps{
		ID:             loadMoreRevealRegion,
		Endpoint:       loadMoreRevealEndpoint,
		Cursor:         "1",
		InfiniteScroll: true,
	}
}

// loadMoreRevealPageServer serves an htmx fixture page next to the counting
// GET /api/items endpoint the unwired fixtures share: it counts its hits
// and answers with the fragment that replaces the button.
func loadMoreRevealPageServer(t *testing.T, page func() templ.Component) (*httptest.Server, *loadMoreRevealCounter) {
	t.Helper()

	counter := &loadMoreRevealCounter{}

	mux := http.NewServeMux()

	mux.HandleFunc("GET "+loadMoreRevealEndpoint, func(w http.ResponseWriter, _ *http.Request) {
		counter.hits.Add(1)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if _, err := io.WriteString(w, loadMoreRevealFragment); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if err := page().Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv, counter
}

// openLoadMoreHTMXFixture loads an htmx fixture page in the tab and waits
// until the runtime processed the DOM. The page shell inlines htmx, so a
// complete readyState means its DOMContentLoaded pass ran: the reveal check
// is armed and an idle check taken afterwards is a real negative.
func openLoadMoreHTMXFixture(ctx context.Context, t *testing.T, url string) {
	t.Helper()

	var htmxReady bool

	if err := chromedp.Do(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body"),
		pollBool(
			`document.readyState==='complete' && window.htmx!==undefined`,
			&htmxReady,
			chromedp.WithPollingTimeout(demoFlowTimeout),
		),
	); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: load the htmx fixture %s: %v", url, err)
	}
}

// readLoadMoreTriggerAttribute returns the value the region's trigger button
// carries for the attribute name, or "" when the attribute is absent.
func readLoadMoreTriggerAttribute(ctx context.Context, t *testing.T, name string) string {
	t.Helper()

	var value string

	if err := chromedp.Do(ctx, evalExprInto(
		`document.querySelector('#`+loadMoreRevealRegion+` button').getAttribute(`+strconv.Quote(name)+`) || ''`,
		&value,
	)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: read the %s attribute of the trigger: %v", name, err)
	}

	return value
}

// assertLoadMoreRevealIdle proves the negative half of the contract: with
// the trigger below the fold, nothing may fire for a whole quiet window.
func assertLoadMoreRevealIdle(ctx context.Context, t *testing.T, counter *loadMoreRevealCounter) {
	t.Helper()

	loadMoreRevealWaitQuiet(ctx, t, "with the trigger below the fold")

	if got := counter.hits.Load(); got != 0 {
		dumpLoadMoreRegion(ctx, t, loadMoreRevealRegion)

		t.Fatalf(
			"visualtest[loadmore-reveal]: the trigger fired %d request(s) while it was still below the fold; want 0",
			got,
		)
	}
}

// assertLoadMoreRevealLanded waits for the fragment the trigger fetched and
// pins the state it must leave behind: exactly one request so far, the
// marker inside the region, and the trigger button gone (the response
// replaced it).
func assertLoadMoreRevealLanded(ctx context.Context, t *testing.T, counter *loadMoreRevealCounter) {
	t.Helper()

	if err := chromedp.Do(ctx, pollTrue(
		`document.getElementById('`+loadMoreRevealMarker+`') !== null`,
		chromedp.WithPollingTimeout(demoFlowTimeout),
	)); err != nil {
		dumpLoadMoreRegion(ctx, t, loadMoreRevealRegion)

		t.Fatalf(
			"visualtest[loadmore-reveal]: scrolling the trigger into view never landed the fragment (hits=%d): %v",
			counter.hits.Load(),
			err,
		)
	}

	if got := counter.hits.Load(); got != 1 {
		dumpLoadMoreRegion(ctx, t, loadMoreRevealRegion)

		t.Fatalf("visualtest[loadmore-reveal]: the reveal must fire exactly one request; counted %d", got)
	}

	var (
		buttonsLeft  int
		insideRegion bool
	)

	if err := chromedp.Do(ctx,
		evalExprInto(
			`document.querySelectorAll('#`+loadMoreRevealRegion+` button').length`,
			&buttonsLeft,
		),
		evalExprInto(
			`document.getElementById('`+loadMoreRevealMarker+`').closest('#`+loadMoreRevealRegion+`') !== null`,
			&insideRegion,
		),
	); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: inspect the patched region: %v", err)
	}

	if buttonsLeft != 0 || !insideRegion {
		dumpLoadMoreRegion(ctx, t, loadMoreRevealRegion)

		t.Fatalf(
			"visualtest[loadmore-reveal]: the response must replace the trigger inside #%s; "+
				"%d button(s) left, marker inside the region: %t",
			loadMoreRevealRegion,
			buttonsLeft,
			insideRegion,
		)
	}
}

// assertLoadMoreRevealConsumed proves there is no loop: a whole quiet window
// after the response landed, the counter has not moved.
func assertLoadMoreRevealConsumed(ctx context.Context, t *testing.T, counter *loadMoreRevealCounter) {
	t.Helper()

	loadMoreRevealWaitQuiet(ctx, t, "after the response landed")

	if got := counter.hits.Load(); got != 1 {
		dumpLoadMoreRegion(ctx, t, loadMoreRevealRegion)

		t.Fatalf(
			"visualtest[loadmore-reveal]: the reveal looped: %d request(s) after the response landed; want exactly 1",
			got,
		)
	}
}

// loadMoreRevealWaitQuiet holds still for one quiet window. The wait runs as
// a tab action so a wedged tab fails here instead of blocking blind.
func loadMoreRevealWaitQuiet(ctx context.Context, t *testing.T, moment string) {
	t.Helper()

	if err := chromedp.Do(ctx, chromedp.Sleep(loadMoreRevealQuiet)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: quiet window %s: %v", moment, err)
	}
}

// dumpLoadMoreRegion logs the live markup of the region so a broken reveal
// names its cause (a trigger attribute that never rendered, a response that
// landed elsewhere, a button that survived) instead of a bare timeout.
func dumpLoadMoreRegion(ctx context.Context, t *testing.T, regionID string) {
	t.Helper()

	var region string

	if err := chromedp.Do(ctx, evalExprInto(
		`(function(){var region=document.getElementById('`+regionID+`');`+
			`return region?region.outerHTML:'<missing>';})()`,
		&region,
	)); err != nil {
		t.Logf("visualtest[loadmore-reveal]: dumping #%s failed: %v", regionID, err)

		return
	}

	t.Logf("visualtest[loadmore-reveal]: #%s is now: %s", regionID, region)
}
