package navigation

import (
	"testing"

	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/wire"
)

// TestLoadMoreQueryParam pins the QueryParam behaviour: the zero value keeps
// the cursor default, a named param replaces it, existing query parameters of
// Endpoint or Wire.URL are preserved with sorted keys, opaque cursor values
// are escaped, and both wire dialects append the parameter to the wired URL.
func TestLoadMoreQueryParam(t *testing.T) {
	t.Parallel()

	t.Run("zero value keeps the cursor default", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint: "/api/items",
			Cursor:   "next",
		}))
		utils.AssertContains(t, output, `hx-get="/api/items?cursor=next"`)
	})

	t.Run("named param carries the cursor", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint:   "/items",
			Cursor:     "3",
			QueryParam: "page",
		}))
		utils.AssertContains(t, output, `hx-get="/items?page=3"`)
		utils.AssertNotContains(t, output, "cursor=")
	})

	t.Run("existing query parameters are preserved with sorted keys", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint:   "/items?sort=asc",
			Cursor:     "3",
			QueryParam: "page",
		}))
		utils.AssertContains(t, output, `hx-get="/items?page=3&amp;sort=asc"`)
	})

	t.Run("opaque cursor is escaped", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint:   "/items",
			Cursor:     "a b/c",
			QueryParam: "after",
		}))
		utils.AssertContains(t, output, "after=a+b%2Fc")
	})

	t.Run("htmx wire appends the named param to Wire.URL", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Wire:       &wire.Action{URL: "/items"},
			Cursor:     "3",
			QueryParam: "page",
		}))
		utils.AssertContains(t, output, `hx-get="/items?page=3"`)
	})

	t.Run("datastar wire appends the named param to the expression", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Wire:       &wire.Action{Transport: wire.TransportDatastar, URL: "/items"},
			Cursor:     "3",
			QueryParam: "page",
		}))
		utils.AssertContains(t, output, `data-on:click="@get(&#39;/items?page=3&#39;)"`)
	})
}

// TestLoadMoreInfiniteScrollKeepsExplicitReveal pins that InfiniteScroll only
// defaults the typed reveal when Wire.Reveal is unset; an explicit Reveal
// (threshold 50) survives in both dialects, while the unset control still
// gets the default reveal.
func TestLoadMoreInfiniteScrollKeepsExplicitReveal(t *testing.T) {
	t.Parallel()

	t.Run("htmx explicit reveal is kept", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint:       "/items",
			InfiniteScroll: true,
			Wire:           &wire.Action{URL: "/items", Reveal: &wire.Reveal{ThresholdPercent: 50}},
		}))
		utils.AssertContains(t, output, `hx-trigger="intersect once threshold:0.5"`)
		utils.AssertNotContains(t, output, `hx-trigger="revealed"`)
	})

	t.Run("datastar explicit reveal is kept", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint:       "/items",
			InfiniteScroll: true,
			Wire: &wire.Action{
				Transport: wire.TransportDatastar,
				URL:       "/items",
				Reveal:    &wire.Reveal{ThresholdPercent: 50},
			},
		}))
		utils.AssertContains(t, output, "data-on-intersect__once__half=")
		utils.AssertNotContains(t, output, "data-on-intersect__once=\"@get")
	})

	t.Run("unset reveal still defaults under infinite scroll", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, LoadMore(LoadMoreProps{
			Endpoint:       "/items",
			InfiniteScroll: true,
			Wire:           &wire.Action{URL: "/items"},
		}))
		utils.AssertContains(t, output, `hx-trigger="revealed"`)
	})
}
