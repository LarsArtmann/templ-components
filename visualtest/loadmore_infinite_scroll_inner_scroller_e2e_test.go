package visualtest

import (
	"context"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils/wire"
)

// The LoadMore inner-scroller browser E2E pair pins htmx's revealed trigger
// in an app-shell layout (the document does not scroll, only a container
// does) and the Wire.Reveal way out of that limit. Shared fixtures and
// helpers live in loadmore_infinite_scroll_server_test.go. Visual
// environment only: nix run .#visual, or CHROMEDP_CHROME_PATH set.

const (
	// loadMoreInnerScrollerID is the scroll container of the inner-scroller
	// fixtures: viewport-high and scrolling on its own, it holds the tall
	// spacer and the LoadMore at its bottom while the document stays put.
	loadMoreInnerScrollerID = "items-scroller"

	// loadMoreRevealAnyVisiblePercent is a reveal threshold of one percent:
	// the smallest share that turns the zero-value "revealed" shorthand
	// into htmx's real IntersectionObserver trigger.
	loadMoreRevealAnyVisiblePercent = 1
)

// loadMoreInnerScrollerStyle pins the shell's boxes on a page that loads no
// stylesheet: zero margins, no skip-link line, and a document that exactly
// fits the viewport, so nothing but the container can scroll.
const loadMoreInnerScrollerStyle = `<style>html,body{margin:0;height:100%;overflow:hidden}` +
	`body>a[href="#main-content"]{display:none}</style>`

// loadMoreInnerScrollerOpen opens the inner scroll container; the tall
// spacer and the LoadMore go inside, closed by loadMoreInnerScrollerClose.
const loadMoreInnerScrollerOpen = `<div id="` + loadMoreInnerScrollerID + `" style="height:100vh;overflow-y:auto">`

// loadMoreInnerScrollerClose closes the inner scroll container.
const loadMoreInnerScrollerClose = `</div>`

// TestLoadMoreInfiniteScrollHTMXRevealIgnoresInnerScroller pins the limit of
// htmx's revealed trigger in an app-shell layout: the list scrolls inside an
// overflow container while the document stays put. In the pinned 2.0.11
// bundle the reveal check rescans only after a window scroll or resize
// event, so scrolling the INNER container down to the trigger leaves the
// button on screen and the endpoint untouched. The control at the end shows
// the trigger was armed all along: a window scroll event alone makes it
// fire. Serial by design (shared Chromium allocator, timed reveal windows):
// no t.Parallel.
func TestLoadMoreInfiniteScrollHTMXRevealIgnoresInnerScroller(t *testing.T) {
	srv, counter := loadMoreInnerScrollerServer(t, loadMoreRevealHTMXProps())

	ctx, cancel := newFlowTab(t)
	defer cancel()

	openLoadMoreHTMXFixture(ctx, t, srv.URL+"/")

	if trigger := readLoadMoreTriggerAttribute(ctx, t, "hx-trigger"); trigger != "revealed" {
		t.Fatalf(
			"visualtest[loadmore-reveal]: unwired infinite-scroll button must carry hx-trigger=\"revealed\", got %q",
			trigger,
		)
	}

	assertLoadMoreInnerScrollerPremise(ctx, t)
	scrollLoadMoreInnerScroller(ctx, t)
	assertLoadMoreSentinelOnScreen(ctx, t)
	loadMoreRevealWaitQuiet(ctx, t, "after the inner scroll")

	got := counter.hits.Load()

	t.Logf("visualtest[loadmore-reveal]: hits after the inner scroll and a quiet window: %d", got)

	if got != 0 {
		dumpLoadMoreRegion(ctx, t, loadMoreRevealRegion)

		t.Fatalf(
			"visualtest[loadmore-reveal]: hx-trigger=\"revealed\" reacted to an INNER container scroll: "+
				"%d request(s); want 0",
			got,
		)
	}

	// Control: the trigger was armed, not inert. The reveal check rescans
	// only after a window scroll or resize event; with the button already
	// on screen, that event alone makes the same trigger fire.
	if err := chromedp.Do(ctx, evalVoid(`window.dispatchEvent(new Event('scroll'))`)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: dispatch a window scroll event: %v", err)
	}

	assertLoadMoreRevealLanded(ctx, t, counter)

	t.Logf("visualtest[loadmore-reveal]: control, hits after one window scroll event: %d", counter.hits.Load())
}

// TestLoadMoreInfiniteScrollHTMXIntersectWorksInInnerScroller is the way out
// of that limit: an explicit Wire.Reveal with a threshold replaces the
// "revealed" shorthand with htmx's intersect trigger, a real
// IntersectionObserver that accounts for the clipping scroll container. The
// inner scroll alone must fire exactly one request.
// Serial by design (shared Chromium allocator, timed reveal windows): no
// t.Parallel.
func TestLoadMoreInfiniteScrollHTMXIntersectWorksInInnerScroller(t *testing.T) {
	loadMore := navigation.LoadMoreProps{
		ID:             loadMoreRevealRegion,
		InfiniteScroll: true,
		Wire: &wire.Action{
			URL:    loadMoreRevealEndpoint,
			Reveal: &wire.Reveal{ThresholdPercent: loadMoreRevealAnyVisiblePercent},
		},
	}

	srv, counter := loadMoreInnerScrollerServer(t, loadMore)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	openLoadMoreHTMXFixture(ctx, t, srv.URL+"/")

	trigger := readLoadMoreTriggerAttribute(ctx, t, "hx-trigger")

	t.Logf("visualtest[loadmore-reveal]: rendered hx-trigger=%q", trigger)

	if trigger != "intersect once threshold:0.01" {
		t.Fatalf(
			"visualtest[loadmore-reveal]: ThresholdPercent 1 must render "+
				"hx-trigger=\"intersect once threshold:0.01\", got %q",
			trigger,
		)
	}

	assertLoadMoreInnerScrollerPremise(ctx, t)
	assertLoadMoreRevealIdle(ctx, t, counter)
	scrollLoadMoreInnerScroller(ctx, t)
	assertLoadMoreRevealLanded(ctx, t, counter)
	assertLoadMoreRevealConsumed(ctx, t, counter)

	t.Logf(
		"visualtest[loadmore-reveal]: hit counter after the inner scroll and a further quiet window: %d "+
			"(asserted: 0 before the scroll, 1 after it)",
		counter.hits.Load(),
	)
}

// loadMoreInnerScrollerPage is the inner-scroller variant of the htmx
// fixture: the document itself cannot scroll. A viewport-high container with
// overflow-y:auto holds the tall spacer and the LoadMore at its bottom, so
// only the CONTAINER scrolls, the way an app-shell pane does.
func loadMoreInnerScrollerPage(loadMore navigation.LoadMoreProps) templ.Component {
	props := layout.DefaultPageProps()
	props.Title = "LoadMore inner scroller E2E (htmx)"
	props.CSSPath = ""
	props.HeadContent = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, loadMoreInnerScrollerStyle)

		return err
	})

	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, loadMoreInnerScrollerOpen+loadMoreRevealSpacer); err != nil {
			return err
		}

		if err := navigation.LoadMore(loadMore).Render(ctx, w); err != nil {
			return err
		}

		_, err := io.WriteString(w, loadMoreInnerScrollerClose)

		return err
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(props).Render(templ.WithChildren(ctx, body), w)
	})
}

// loadMoreInnerScrollerServer serves the inner-scroller fixture with the
// given LoadMore props.
func loadMoreInnerScrollerServer(
	t *testing.T,
	loadMore navigation.LoadMoreProps,
) (*httptest.Server, *loadMoreRevealCounter) {
	t.Helper()

	page := func() templ.Component {
		return loadMoreInnerScrollerPage(loadMore)
	}

	return loadMoreRevealPageServer(t, page)
}

// loadMoreInnerScrollerGeometry is what the inner-scroller fixture looks
// like in the live tab: what can scroll, how far the window and the
// container are scrolled, and where the trigger sits.
type loadMoreInnerScrollerGeometry struct {
	ButtonPresent       bool    `json:"buttonPresent"`
	DocumentHeight      float64 `json:"documentHeight"`
	ViewportHeight      float64 `json:"viewportHeight"`
	WindowScrollY       float64 `json:"windowScrollY"`
	ContainerScrollable bool    `json:"containerScrollable"`
	ContainerScrollTop  float64 `json:"containerScrollTop"`
	ContainerTop        float64 `json:"containerTop"`
	ContainerBottom     float64 `json:"containerBottom"`
	ButtonTop           float64 `json:"buttonTop"`
	ButtonBottom        float64 `json:"buttonBottom"`
}

// measureLoadMoreInnerScroller reads the fixture's geometry in the current
// tab. A missing trigger button (its response already replaced it) reports
// buttonPresent false and its edges as -1.
func measureLoadMoreInnerScroller(ctx context.Context, t *testing.T) loadMoreInnerScrollerGeometry {
	t.Helper()

	var geometry loadMoreInnerScrollerGeometry

	if err := chromedp.Do(ctx, evalExprInto(
		`(function(){`+
			`var scroller=document.getElementById('`+loadMoreInnerScrollerID+`');`+
			`var box=scroller.getBoundingClientRect();`+
			`var button=document.querySelector('#`+loadMoreRevealRegion+` button');`+
			`var rect=button?button.getBoundingClientRect():null;`+
			`return {buttonPresent:button!==null,`+
			`documentHeight:document.scrollingElement.scrollHeight,`+
			`viewportHeight:window.innerHeight,`+
			`windowScrollY:window.scrollY,`+
			`containerScrollable:scroller.scrollHeight>scroller.clientHeight,`+
			`containerScrollTop:scroller.scrollTop,`+
			`containerTop:box.top,containerBottom:box.bottom,`+
			`buttonTop:rect?rect.top:-1,buttonBottom:rect?rect.bottom:-1};})()`,
		&geometry,
	)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: measure the inner scroller: %v", err)
	}

	return geometry
}

// assertLoadMoreInnerScrollerPremise proves the fixture's premise before
// anything scrolls: the document itself cannot scroll, only the container
// can, and the trigger sits below the container's visible area.
func assertLoadMoreInnerScrollerPremise(ctx context.Context, t *testing.T) {
	t.Helper()

	geometry := measureLoadMoreInnerScroller(ctx, t)

	t.Logf(
		"visualtest[loadmore-reveal]: inner-scroller premise: document %.0fpx of content for a %.0fpx viewport, "+
			"container scrollable %t, button top %.0fpx vs container bottom %.0fpx",
		geometry.DocumentHeight,
		geometry.ViewportHeight,
		geometry.ContainerScrollable,
		geometry.ButtonTop,
		geometry.ContainerBottom,
	)

	if geometry.DocumentHeight > geometry.ViewportHeight {
		t.Fatalf(
			"visualtest[loadmore-reveal]: fixture premise broken: the document itself can scroll "+
				"(%.0fpx of content for a %.0fpx viewport)",
			geometry.DocumentHeight,
			geometry.ViewportHeight,
		)
	}

	if !geometry.ContainerScrollable {
		t.Fatalf("visualtest[loadmore-reveal]: fixture premise broken: the inner container has nothing to scroll")
	}

	if !geometry.ButtonPresent || geometry.ButtonTop < geometry.ContainerBottom {
		t.Fatalf(
			"visualtest[loadmore-reveal]: fixture premise broken: the trigger is not below the container's "+
				"visible area (button top %.0fpx, container bottom %.0fpx, button present %t)",
			geometry.ButtonTop,
			geometry.ContainerBottom,
			geometry.ButtonPresent,
		)
	}
}

// scrollLoadMoreInnerScroller scrolls the CONTAINER to its bottom with JS
// and proves that only the container moved: it now has a scroll offset
// while the window is still at zero.
func scrollLoadMoreInnerScroller(ctx context.Context, t *testing.T) {
	t.Helper()

	if err := chromedp.Do(ctx, evalVoid(
		`(function(){var scroller=document.getElementById('`+loadMoreInnerScrollerID+`');`+
			`scroller.scrollTop=scroller.scrollHeight;})()`,
	)); err != nil {
		t.Fatalf("visualtest[loadmore-reveal]: scroll the inner container to its bottom: %v", err)
	}

	geometry := measureLoadMoreInnerScroller(ctx, t)

	if geometry.ContainerScrollTop <= 0 || geometry.WindowScrollY != 0 {
		t.Fatalf(
			"visualtest[loadmore-reveal]: the inner scroll went wrong: container scrollTop %.0fpx, "+
				"window scrollY %.0fpx",
			geometry.ContainerScrollTop,
			geometry.WindowScrollY,
		)
	}
}

// assertLoadMoreSentinelOnScreen proves the trigger is now visible: its top
// edge lies inside the container's visible area, and it passes the pinned
// runtime's own visibility test (top above the viewport height, bottom below
// the viewport top). That is what makes "nothing fired" a verdict about the
// trigger and not about a button that is still hidden.
func assertLoadMoreSentinelOnScreen(ctx context.Context, t *testing.T) {
	t.Helper()

	geometry := measureLoadMoreInnerScroller(ctx, t)

	withinContainer := geometry.ButtonPresent &&
		geometry.ButtonTop >= geometry.ContainerTop &&
		geometry.ButtonTop < geometry.ContainerBottom

	runtimeVisible := geometry.ButtonTop < geometry.ViewportHeight && geometry.ButtonBottom >= 0

	t.Logf(
		"visualtest[loadmore-reveal]: trigger after the inner scroll: button %.0f-%.0fpx, container %.0f-%.0fpx, "+
			"viewport height %.0fpx",
		geometry.ButtonTop,
		geometry.ButtonBottom,
		geometry.ContainerTop,
		geometry.ContainerBottom,
		geometry.ViewportHeight,
	)

	if !withinContainer || !runtimeVisible {
		t.Fatalf(
			"visualtest[loadmore-reveal]: the trigger should be on screen after the inner scroll: "+
				"button %.0f-%.0fpx, container %.0f-%.0fpx, viewport height %.0fpx",
			geometry.ButtonTop,
			geometry.ButtonBottom,
			geometry.ContainerTop,
			geometry.ContainerBottom,
			geometry.ViewportHeight,
		)
	}
}
