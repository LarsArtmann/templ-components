package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils/wire"
)

// The Datastar fixture of the LoadMore infinite-scroll browser E2E: the
// wired page (pinned runtime from the embedded bundle, no htmx) and the
// endpoint behind wire.Handler. Only TestLoadMoreInfiniteScrollRevealDatastar
// in loadmore_infinite_scroll_e2e_test.go uses it.

// loadMoreRevealRegionFragment is the wired answer: the next state of the
// region wrapper itself. wire.Handler targets that element in outer mode,
// so a cursor endpoint echoes the wrapper id back.
const loadMoreRevealRegionFragment = `<div id="` + loadMoreRevealRegion + `" class="flex justify-center py-6">` +
	loadMoreRevealFragment + `</div>`

// loadMoreRevealDatastarPage is the wired fixture: the pinned Datastar
// runtime from /datastar.js (the embedded bundle, never a CDN) and NO htmx,
// so whatever fires below can only be the runtime's on-intersect plugin.
func loadMoreRevealDatastarPage() templ.Component {
	props := layout.DefaultPageProps()
	props.Title = "LoadMore infinite scroll E2E (Datastar)"
	props.CSSPath = ""
	props.HTMXSrc = layout.HTMXNone

	// Registered before the module executes: the runtime dispatches
	// datastar-ready on document once its engine booted, the deterministic
	// signal that data-on-* attributes are live.
	props.HeadContent = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(
			w,
			`<script>window.__dsReady=false;`+
				`document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>`,
		)

		return err
	})

	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := datastar.SDKScript(datastar.SDKScriptProps{
			Nonce: "loadmore-e2e-nonce",
			Src:   "/datastar.js",
		}).Render(ctx, w); err != nil {
			return err
		}

		if _, err := io.WriteString(w, loadMoreRevealSpacer); err != nil {
			return err
		}

		return navigation.LoadMore(navigation.LoadMoreProps{
			ID:             loadMoreRevealRegion,
			InfiniteScroll: true,
			Wire: &wire.Action{
				Transport: wire.TransportDatastar,
				URL:       loadMoreRevealEndpoint,
			},
		}).Render(ctx, w)
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(props).Render(templ.WithChildren(ctx, body), w)
	})
}

// loadMoreRevealDatastarServer serves the wired fixture: the runtime at
// /datastar.js straight from the pinned embedded bundle, and the endpoint
// behind the library's wire.Handler, which answers Datastar requests with
// the Datastar-Selector/Datastar-Mode headers that target the region in
// outer mode.
func loadMoreRevealDatastarServer(t *testing.T) (*httptest.Server, *loadMoreRevealCounter) {
	t.Helper()

	counter := &loadMoreRevealCounter{}

	mux := http.NewServeMux()

	mux.HandleFunc("/datastar.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(static.Bytes())
	})

	fragment := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		counter.hits.Add(1)

		if wire.IsDatastar(r) {
			counter.marked.Add(1)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if _, err := io.WriteString(w, loadMoreRevealRegionFragment); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	mux.Handle("GET "+loadMoreRevealEndpoint, wire.Handler(wire.PatchTarget{
		Selector: "#" + loadMoreRevealRegion,
		Mode:     wire.PatchModeOuter,
	}, fragment))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if err := loadMoreRevealDatastarPage().Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv, counter
}
