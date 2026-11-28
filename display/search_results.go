// SearchResults: the results half of the search pair (ADR-0051). A Search
// turns free text into ranked hits — forms.SearchInput and forms.SearchBox
// take the text, display.SearchResults shows what came back. A Filter
// narrows by closed-set facets instead (FilterInput, FilterBar, FilterChips);
// a Pick chooses or navigates (Combobox, CommandPalette). See
// docs/recipes/search.md.
package display

import (
	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

// SearchResultsProps configures the results region of a search. The region
// owns the search states (ADR-0051): results with a count line, the empty
// state for a query that matched nothing, an unavailable state, and the
// note that the list is truncated. EmptyState and DataState stay generic;
// this component is their search-specific sibling.
type SearchResultsProps struct {
	utils.BaseProps

	// Query is the current query. It is escaped everywhere it renders: the
	// count line, the empty state ("No results for …"), and the truncated
	// note.
	Query string
	// Count is the total number of matches the search found, including the
	// ones not rendered. Zero with Items rendered means "all of them" (the
	// count line then names the number of items shown via Shown).
	Count int
	// Shown is the number of results rendered in Items. Zero means the
	// items are the complete result set. A Shown below Count renders the
	// truncated note ("showing the first N, refine your search").
	Shown int
	// Items renders the results themselves — the consumer's list, table or
	// result cards. An empty Query renders no items and no empty state:
	// nothing was searched for yet.
	Items templ.Component
	// Unavailable, when non-empty, is the reason the search could not run
	// ("Search is temporarily unavailable"). The region then renders the
	// unavailable state instead of items, the empty state, or the count.
	Unavailable string
	// ClearText labels the empty state's clear action ("Clear search" via
	// DefaultSearchResultsProps). Empty renders no action.
	ClearText string
	// ClearHref makes the clear action a link to this URL (the unfiltered
	// page). Empty renders a button carrying data-tc-search-clear, which
	// clears the search input that controls this region.
	ClearHref string
}

// DefaultSearchResultsProps returns sensible defaults.
func DefaultSearchResultsProps() SearchResultsProps {
	return SearchResultsProps{ //nolint:exhaustruct_v5 // intentionally minimal defaults
		ClearText: "Clear search",
	}
}

// searchResultsState is the state ladder of the results region.
type searchResultsState string

const (
	// searchResultsUnavailable: the search could not run.
	searchResultsUnavailable searchResultsState = "unavailable"
	// searchResultsIdle: no query yet — nothing to say.
	searchResultsIdle searchResultsState = "idle"
	// searchResultsEmpty: a query that matched nothing.
	searchResultsEmpty searchResultsState = "empty"
	// searchResultsHits: results to show.
	searchResultsHits searchResultsState = "hits"
)

// searchResultsStateOf resolves the state ladder: unavailable first (the
// region cannot answer), then idle (no query), empty, then hits.
func searchResultsStateOf(props SearchResultsProps) searchResultsState {
	switch {
	case props.Unavailable != "":
		return searchResultsUnavailable
	case props.Query == "":
		return searchResultsIdle
	case props.Count == 0:
		return searchResultsEmpty
	default:
		return searchResultsHits
	}
}

// searchResultsShown resolves how many results the count line names: Shown
// when set, otherwise Count.
func searchResultsShown(props SearchResultsProps) int {
	if props.Shown > 0 {
		return props.Shown
	}

	return props.Count
}

// searchResultsTruncated reports whether more matches exist than are
// rendered, which renders the note that says so.
func searchResultsTruncated(props SearchResultsProps) bool {
	return props.Count > searchResultsShown(props)
}
