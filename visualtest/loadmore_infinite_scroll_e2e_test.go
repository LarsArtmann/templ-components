package visualtest

import (
	"context"
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/navigation"
)

// LoadMore infinite-scroll browser E2E: navigation.LoadMore with
// InfiniteScroll in real runtimes. htmx's hx-trigger="revealed" runs on the
// live demo and a below-the-fold fixture; the typed Datastar trigger
// (data-on-intersect__once) runs behind wire.Handler. A hit counter pins
// each contract: silent below the fold, one request once in view, no loop.
// The inner-scroller pair lives in loadmore_infinite_scroll_inner_scroller_
// e2e_test.go, the shared fixtures in loadmore_infinite_scroll_server_test.go,
// the Datastar fixture in loadmore_infinite_scroll_datastar_server_test.go.
// Visual environment only: nix run .#visual, or CHROMEDP_CHROME_PATH set.

// demoLoadMoreInfiniteRegion is the wrapper id of the live demo's
// "LoadMore (Infinite Scroll)" section. It survives the swap (only the
// button inside it is replaced), so it is safe to address at any time.
const demoLoadMoreInfiniteRegion = "demo-load-more-infinite"

// TestDemoLoadMoreInfiniteScrollAutoLoads drives the LIVE demo section
// "LoadMore (Infinite Scroll)" without a single click: scrolling the section
// into view must make htmx's revealed trigger fetch the last batch by itself.
// Only the end state is asserted. If the section is already inside the
// viewport at load the reveal fires before the scroll, which is equally
// correct. Serial by design (shared Chromium allocator): no t.Parallel.
func TestDemoLoadMoreInfiniteScrollAutoLoads(t *testing.T) {
	server := StartDemoServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	// The demo links Google-hosted webfonts. Blocking them keeps a slow or
	// offline runner from gating layout (scrollIntoView forces it) on a
	// third-party stylesheet; the reveal contract does not involve fonts.
	if err := chromedp.Do(ctx,
		blockExternalWebFonts(),
		chromedp.Navigate(server.BaseURL()+"/navigation"),
		chromedp.WaitReady("body"),
	); err != nil {
		t.Fatalf("visualtest[demo]: load navigation page: %v", err)
	}

	before := measureLoadMoreTrigger(ctx, t, demoLoadMoreInfiniteRegion)

	t.Logf(
		"visualtest[demo]: infinite-scroll trigger before the scroll: present=%t, top=%.0fpx, viewport height=%.0fpx",
		before.ButtonPresent,
		before.Top,
		before.Viewport,
	)

	scrollLoadMoreIntoView(ctx, t, demoLoadMoreInfiniteRegion)

	if err := chromedp.Do(ctx, pollTrue(
		`document.getElementById('`+demoLoadMoreInfiniteRegion+`').textContent.indexOf(`+
			strconv.Quote(endOfListText)+`) >= 0`,
		chromedp.WithPollingTimeout(demoFlowTimeout),
	)); err != nil {
		dumpLoadMoreRegion(ctx, t, demoLoadMoreInfiniteRegion)

		t.Fatalf("visualtest[demo]: the revealed trigger never auto-loaded the last batch: %v", err)
	}

	var cardCount, buttonCount int

	if err := chromedp.Do(ctx,
		evalExprInto(
			`document.querySelectorAll('#`+demoLoadMoreInfiniteRegion+` .rounded-lg').length`,
			&cardCount,
		),
		evalExprInto(
			`document.querySelectorAll('#`+demoLoadMoreInfiniteRegion+` button').length`,
			&buttonCount,
		),
	); err != nil {
		t.Fatalf("visualtest[demo]: inspect the infinite-scroll section: %v", err)
	}

	if cardCount != 4 {
		t.Errorf(
			"visualtest[demo]: want 4 cards after the auto-load (2 server-rendered + 2 auto-loaded), got %d",
			cardCount,
		)
	}

	if buttonCount != 0 {
		t.Errorf(
			"visualtest[demo]: want 0 buttons after the auto-load (the end-of-list marker replaced it), got %d",
			buttonCount,
		)
	}

	server.FailIfServerErrors(t)
}

// TestLoadMoreInfiniteScrollRevealHTMX proves the unwired reveal on a real
// htmx engine: LoadMore with InfiniteScroll and no Wire renders
// hx-trigger="revealed", stays silent while the button is below the fold,
// fires exactly one request once it is scrolled into view, and swaps the
// response in place of the button (which is what consumes the trigger).
// Serial by design (shared Chromium allocator, timed reveal windows): no
// t.Parallel.
func TestLoadMoreInfiniteScrollRevealHTMX(t *testing.T) {
	srv, counter := loadMoreRevealHTMXServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	openLoadMoreHTMXFixture(ctx, t, srv.URL+"/")

	if trigger := readLoadMoreTriggerAttribute(ctx, t, "hx-trigger"); trigger != "revealed" {
		t.Fatalf(
			"visualtest[loadmore-reveal]: unwired infinite-scroll button must carry hx-trigger=\"revealed\", got %q",
			trigger,
		)
	}

	assertLoadMoreTriggerBelowFold(ctx, t)
	assertLoadMoreRevealIdle(ctx, t, counter)
	scrollLoadMoreIntoView(ctx, t, loadMoreRevealRegion)
	assertLoadMoreRevealLanded(ctx, t, counter)
	assertLoadMoreRevealConsumed(ctx, t, counter)
}

// TestLoadMoreInfiniteScrollRevealDatastar proves the typed reveal on the
// pinned Datastar runtime: LoadMore with InfiniteScroll and a Datastar Wire
// renders data-on-intersect__once, stays silent below the fold, fires
// exactly one request once scrolled into view, and the wire.Handler response
// headers land the fragment as the outer replacement of the region.
// Serial by design (shared Chromium allocator, timed reveal windows): no
// t.Parallel.
func TestLoadMoreInfiniteScrollRevealDatastar(t *testing.T) {
	srv, counter := loadMoreRevealDatastarServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	var ready bool

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitReady("body"),
		// Until the engine boots, data-on-* attributes are inert markup and
		// the idle check would prove nothing: gate on the runtime's own
		// datastar-ready event.
		pollBool(`window.__dsReady===true`, &ready, chromedp.WithPollingTimeout(demoFlowTimeout)),
	); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: load the Datastar fixture: %v", err)
	}

	trigger := readLoadMoreTriggerAttribute(ctx, t, "data-on-intersect__once")

	if !strings.Contains(trigger, "@get('"+loadMoreRevealEndpoint+"')") {
		t.Fatalf(
			"visualtest[loadmore-reveal]: wired LoadMore button must carry data-on-intersect__once for %s, got %q",
			loadMoreRevealEndpoint,
			trigger,
		)
	}

	assertLoadMoreTriggerBelowFold(ctx, t)
	assertLoadMoreRevealIdle(ctx, t, counter)
	scrollLoadMoreIntoView(ctx, t, loadMoreRevealRegion)
	assertLoadMoreRevealLanded(ctx, t, counter)
	assertLoadMoreRevealConsumed(ctx, t, counter)

	// The request reached the endpoint as a Datastar fetch, which is what
	// lets wire.Handler target it by response headers.
	if got := counter.marked.Load(); got != 1 {
		t.Errorf(
			"visualtest[loadmore-reveal]: want exactly 1 Datastar-marked request for wire.Handler to target, got %d",
			got,
		)
	}
}

// loadMoreRevealHTMXPage is the unwired fixture: the consumer page shell
// (layout.Base inlines the embedded self-hosted htmx runtime), a spacer
// taller than any viewport, then LoadMore with InfiniteScroll and no Wire.
func loadMoreRevealHTMXPage() templ.Component {
	props := layout.DefaultPageProps()
	props.Title = "LoadMore infinite scroll E2E (htmx)"
	props.CSSPath = ""

	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, loadMoreRevealSpacer); err != nil {
			return err
		}

		return navigation.LoadMore(loadMoreRevealHTMXProps()).Render(ctx, w)
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(props).Render(templ.WithChildren(ctx, body), w)
	})
}

// loadMoreRevealHTMXServer serves the htmx fixture.
func loadMoreRevealHTMXServer(t *testing.T) (*httptest.Server, *loadMoreRevealCounter) {
	t.Helper()

	return loadMoreRevealPageServer(t, loadMoreRevealHTMXPage)
}

// loadMoreTriggerGeometry is where a LoadMore reveal button sits relative to
// the viewport.
type loadMoreTriggerGeometry struct {
	ButtonPresent bool    `json:"buttonPresent"`
	Top           float64 `json:"top"`
	Viewport      float64 `json:"viewport"`
}

// measureLoadMoreTrigger reads where the reveal button of the region sits in
// the current tab. A missing button reports top -1: the reveal already fired
// and the response replaced it.
func measureLoadMoreTrigger(ctx context.Context, t *testing.T, regionID string) loadMoreTriggerGeometry {
	t.Helper()

	var geometry loadMoreTriggerGeometry

	if err := chromedp.Do(ctx, evalExprInto(
		`(function(){`+
			`var button=document.querySelector('#`+regionID+` button');`+
			`return {buttonPresent:button!==null,`+
			`top:button?button.getBoundingClientRect().top:-1,`+
			`viewport:window.innerHeight};})()`,
		&geometry,
	)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: measure the trigger in #%s: %v", regionID, err)
	}

	return geometry
}

// assertLoadMoreTriggerBelowFold proves the premise the idle check relies on:
// before any scroll the fixture's trigger sits entirely outside the viewport.
func assertLoadMoreTriggerBelowFold(ctx context.Context, t *testing.T) {
	t.Helper()

	geometry := measureLoadMoreTrigger(ctx, t, loadMoreRevealRegion)

	if geometry.Top < geometry.Viewport {
		t.Fatalf(
			"visualtest[loadmore-reveal]: fixture premise broken: the trigger is already inside the viewport "+
				"before any scroll (top %.0fpx, viewport height %.0fpx), so an idle check would prove nothing",
			geometry.Top,
			geometry.Viewport,
		)
	}
}

// scrollLoadMoreIntoView scrolls the region's trigger into the viewport with
// an instant jump. Both page shells set scroll-smooth; the contract under
// test is "fires once the trigger is in view", not the animation, and the
// jump raises the same signals a user scroll does (a document scroll event,
// an IntersectionObserver entry). The button is the scroll target when it
// still exists; after a reveal only the wrapper is left to centre.
func scrollLoadMoreIntoView(ctx context.Context, t *testing.T, regionID string) {
	t.Helper()

	if err := chromedp.Do(ctx, evalVoid(
		`(function(){`+
			`var region=document.getElementById('`+regionID+`');`+
			`var button=region.querySelector('button');`+
			`(button||region).scrollIntoView({behavior:'instant',block:'center'});`+
			`})()`,
	)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: scroll the trigger in #%s into view: %v", regionID, err)
	}
}
