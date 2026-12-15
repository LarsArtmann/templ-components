package display

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
)

// searchRenderTestItems is a stand-in for the consumer's result list.
var searchRenderTestItems = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
	_, err := io.WriteString(w, "<ul data-tc-search-item><li>Invoice</li></ul>")

	return err
})

// TestSearchResultsRendersEveryState pins the four states of the results
// region and the invariants that hold in each: the count line is a polite
// live region with a count slot, the query is escaped, the empty state
// offers the clear action, and the truncated note names both numbers.
func TestSearchResultsRendersEveryState(t *testing.T) {
	t.Parallel()

	unavailable := utils.Render(t, SearchResults(SearchResultsProps{Query: "x", Unavailable: "Search is down"}))
	utils.AssertContains(t, unavailable, `role="alert"`)
	utils.AssertContains(t, unavailable, "Search is down")
	utils.AssertNotContains(t, unavailable, `aria-live`)

	idle := utils.Render(t, SearchResults(SearchResultsProps{Items: searchRenderTestItems}))
	utils.AssertContains(t, idle, `data-tc-search-state="idle"`)
	utils.AssertContains(t, idle, `aria-live="polite"`)
	utils.AssertNotContains(t, idle, "No results")

	empty := utils.Render(
		t,
		SearchResults(SearchResultsProps{Query: `<script>alert(1)</script>`, ClearText: "Clear search"}),
	)
	utils.AssertNotContains(t, empty, "<script>")
	utils.AssertContains(t, empty, "&lt;script&gt;")
	utils.AssertContains(t, empty, "No results for")
	utils.AssertContains(t, empty, `data-tc-search-clear`)

	link := utils.Render(t, SearchResults(SearchResultsProps{Query: "x", ClearText: "Clear", ClearHref: "/users"}))
	utils.AssertContains(t, link, `href="/users"`)
	utils.AssertNotContains(t, link, `data-tc-search-clear`)

	truncated := utils.Render(
		t,
		SearchResults(SearchResultsProps{Query: "inv", Count: 40, Shown: 3, Items: searchRenderTestItems}),
	)
	utils.AssertContains(t, truncated, `data-tc-search-count-value>3</span>`)
	utils.AssertContains(t, truncated, `>3</span> results for`)
	utils.AssertContains(t, truncated, "Showing the first 3 of 40")
	utils.AssertContains(t, truncated, `<li>Invoice</li>`)
	utils.AssertContains(t, truncated, `<q>inv</q>`)

	complete := utils.Render(t, SearchResults(SearchResultsProps{Query: "inv", Count: 1, Items: searchRenderTestItems}))
	utils.AssertContains(t, complete, `>1</span> result for`)
	utils.AssertNotContains(t, complete, "Showing the first")

	if strings.Contains(complete, "results for") {
		t.Errorf("a single match must read \"result\", got %s", complete)
	}
}

func TestSearchResultsIsANamedRegion(t *testing.T) {
	t.Parallel()

	defaultLabel := utils.Render(t, SearchResults(SearchResultsProps{
		Query: "inv", Count: 2, Items: searchRenderTestItems,
	}))
	utils.AssertContains(t, defaultLabel, `role="region" aria-label="Search results"`)

	customLabel := utils.Render(t, SearchResults(SearchResultsProps{
		Query: "inv", Count: 2, Items: searchRenderTestItems, AriaLabel: "User results",
	}))
	utils.AssertContains(t, customLabel, `role="region" aria-label="User results"`)
	utils.AssertNotContains(t, customLabel, `aria-label="Search results"`)
}

func TestGoldenSweepSearchResults(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{Name: "search_results_hits", HTML: utils.Render(t, SearchResults(SearchResultsProps{
			ID: "results", Query: "inv", Count: 2, Items: searchRenderTestItems,
		}))},
		{Name: "search_results_empty", HTML: utils.Render(t, SearchResults(SearchResultsProps{
			ID: "results", Query: "zzz",
		}))},
		{Name: "search_results_unavailable", HTML: utils.Render(t, SearchResults(SearchResultsProps{
			ID: "results", Query: "zzz", Unavailable: "Search is temporarily unavailable.",
		}))},
		{Name: "search_results_truncated", HTML: utils.Render(t, SearchResults(SearchResultsProps{
			ID: "results", Query: "inv", Count: 40, Shown: 3, Items: searchRenderTestItems,
		}))},
	})
}

func ExampleSearchResults() {
	_ = SearchResults(SearchResultsProps{
		ID:    "user-results",
		Query: "inv",
		Count: 2,
		Items: templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<p>Invoice March</p>")

			return err
		}),
	})
	// Output:
}
