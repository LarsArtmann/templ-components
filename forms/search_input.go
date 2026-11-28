// Search components: the free-text half of the filter/search/pick trio
// (ADR-0051). A Filter narrows by closed-set facets (FilterInput, FilterBar,
// FilterChips); a Search turns free text into ranked hits (SearchInput,
// SearchBox, display.SearchResults); a Pick chooses or navigates (Combobox,
// CommandPalette). See docs/recipes/search.md.
package forms

import (
	"maps"
	"strconv"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/wire"
)

// SearchInputProps configures the bare search input: a labelled
// <input type="search"> with its wiring, debounce and request
// cancellation. It renders no <form>, so it sits inside any form (a
// FilterBar, a settings form) without nesting one.
type SearchInputProps struct {
	utils.BaseProps

	// Name is the field name submitted with the request. "q" via
	// DefaultSearchInputProps; empty renders no name attribute.
	Name string
	// Label shows a visible caption above the input. When empty, set
	// AriaLabel so screen readers can still announce the field.
	Label string
	// Value pre-fills the input, so the query survives a re-render.
	Value string
	// Placeholder shows hint text inside the empty input.
	Placeholder string
	// Description shows a small caption below the input, linked through
	// aria-describedby (what the search covers, how results are ranked).
	Description string
	// Results is the id of the region that shows the results. Non-empty
	// renders aria-controls on the input, pointing at that region.
	Results string
	// Debounce is the delay in milliseconds after the last keystroke
	// before a request goes out. Zero means the default
	// (wire.DefaultDebounceMS, 300); a negative value means none (a
	// request on every keystroke).
	Debounce int
	// Wire, when set with a non-empty URL, sends the query as the user
	// types through the configured transport instead of waiting for a
	// form submit. The component applies the input event and form
	// encoding, the search trigger (wire.SearchTrigger) and — under htmx
	// — hx-sync="this:replace", so a stale response never overwrites a
	// newer one. Target renders for htmx only; Datastar targeting is
	// response-driven (wrap the handler in wire.Handler). Nil wires nothing.
	Wire *wire.Action
	// Rows is a CSS selector for a region whose [data-tc-search-item]
	// rows the input filters in the browser as the user types: matching
	// rows stay, the others are hidden, and the first
	// [data-tc-search-count] inside the region receives the number of
	// visible rows. Empty does no client-side filtering.
	Rows string
	// Index is the URL of a static search index for a client-side search
	// with no server round-trip: {"fields":[{"name","weight"}],
	// "docs":[{"id","url","fields":{"name":"text"}}]}. It is fetched once
	// and cached; the top matches (Limit) render into the Results region
	// through its <template data-tc-search-template>, or as a plain list
	// of links when the region has no template. Empty does nothing.
	Index string
	// Limit is the most results a client-side index search renders
	// (0 = 20).
	Limit int
	// PushURL asks htmx to update the browser URL with each as-you-type
	// request, so a search result page is shareable (htmx dialect only; a
	// SearchBox's form already puts the query in the URL on submit).
	PushURL bool
}

// searchInputLimitDefault is the number of results a client-side index
// search renders when Limit is unset.
const searchInputLimitDefault = 20

// DefaultSearchInputProps returns sensible defaults: the conventional "q"
// field name, a placeholder, and the default debounce (the zero value of
// Debounce already means wire.DefaultDebounceMS).
func DefaultSearchInputProps() SearchInputProps {
	return SearchInputProps{ //nolint:exhaustruct_v5 // intentionally minimal defaults
		Name:        "q",
		Placeholder: "Search…",
	}
}

// SearchBoxProps configures the search field with its behaviour: a
// <search> landmark wrapping a GET form around a SearchInput, so the query
// lands in the URL without any JavaScript, plus optional wiring for a
// server search and an optional static index for a client-side one.
type SearchBoxProps struct {
	utils.BaseProps

	// Name is the query parameter the GET form submits. Empty also means
	// "q": a search form without a named field would submit nothing.
	Name string
	// Label shows a visible caption above the input.
	Label string
	// Value pre-fills the input with the current query.
	Value string
	// Placeholder shows hint text inside the empty input.
	Placeholder string
	// Action is the URL the form submits to via GET: the no-JS search. When
	// Wire is nil and Action is set, the input also gets default htmx
	// wiring derived from it (as-you-type requests to the same URL). Empty
	// submits to the current URL.
	Action string
	// Wire, when set with a non-empty URL, owns the as-you-type wiring in
	// both dialects (see SearchInputProps.Wire). Nil falls back to the
	// Action-derived htmx wiring.
	Wire *wire.Action
	// Debounce: zero means the default (wire.DefaultDebounceMS, 300 ms), a
	// negative value means none. The opposite of FilterInput, whose zero
	// means none (that contract is pinned by existing consumers).
	Debounce int
	// Index is the URL of a static search index for a client-side search
	// (see SearchInputProps.Index).
	Index string
	// Results is the id of the results region: it renders aria-controls on
	// the input and names where a client-side index search renders.
	Results string
	// Rows is a CSS selector for a region whose [data-tc-search-item] rows
	// the box filters in the browser (see SearchInputProps.Rows).
	Rows string
	// Limit is the most results a client-side index search renders
	// (0 = 20).
	Limit int
	// PushURL asks htmx to update the browser URL with each request, so a
	// search result page is shareable (htmx dialect only). The zero value
	// leaves the URL alone.
	PushURL bool
	// SubmitText renders a submit button for browsers without JavaScript
	// (inside <noscript>, like FilterBar's Apply). "Search" via
	// DefaultSearchBoxProps; empty renders no button — pressing Enter still
	// submits the form natively.
	SubmitText string
}

// DefaultSearchBoxProps returns sensible defaults.
func DefaultSearchBoxProps() SearchBoxProps {
	return SearchBoxProps{ //nolint:exhaustruct_v5 // intentionally minimal defaults
		Name:        "q",
		Placeholder: "Search…",
		SubmitText:  "Search",
	}
}

// searchInputDebounce resolves a search input's Debounce to the value the
// wiring and the client matcher use: a positive value as given, zero to the
// default, a negative value to none.
func searchInputDebounce(debounce int) int {
	switch {
	case debounce > 0:
		return debounce
	case debounce == 0:
		return wire.DefaultDebounceMS
	default:
		return -1
	}
}

// searchInputClientSide reports whether the input filters in the browser
// (rows or a static index), which is when the matcher script is needed.
func searchInputClientSide(props SearchInputProps) bool {
	return props.Rows != "" || props.Index != ""
}

// searchInputAttributes renders the input's own attributes: the wiring, the
// client matcher's hooks, and the id of the results region.
func searchInputAttributes(props SearchInputProps) templ.Attributes {
	attrs := wire.SearchInputAttributes(props.Wire, searchInputDebounce(props.Debounce))
	if attrs == nil {
		attrs = templ.Attributes{}
	}

	if props.PushURL && props.Wire != nil {
		action := *props.Wire
		action.PushURL = true
		attrs = wire.SearchInputAttributes(&action, searchInputDebounce(props.Debounce))
	}

	if attrs == nil {
		attrs = templ.Attributes{}
	}

	maps.Copy(attrs, props.Attrs)

	if searchInputClientSide(props) {
		debounce := searchInputDebounce(props.Debounce)
		attrs["data-tc-search"] = ""
		attrs["data-tc-search-debounce"] = strconv.Itoa(max(debounce, 0))

		if props.Rows != "" {
			attrs["data-tc-search-rows"] = props.Rows
		}

		if props.Index != "" {
			attrs["data-tc-search-index"] = props.Index
		}

		attrs["data-tc-search-limit"] = strconv.Itoa(
			utils.Ternary(props.Limit > 0, props.Limit, searchInputLimitDefault),
		)
	}

	return attrs
}

// searchBoxWire resolves the effective wiring of a SearchBox: the consumer's
// Wire action when it carries a URL, otherwise default htmx wiring derived
// from Action (GET to the action URL, the results region as target), nil
// when neither is set (a pure no-JS or client-side search).
func searchBoxWire(props SearchBoxProps) *wire.Action {
	if props.Wire != nil && props.Wire.URL != "" {
		return props.Wire
	}

	if props.Action == "" {
		return nil
	}

	return &wire.Action{URL: props.Action, Target: searchBoxTarget(props)} //nolint:exhaustruct_v5 // read-only GET wiring; the other fields are their zero values
}

// searchBoxTarget renders the htmx target selector of a SearchBox: the
// results region when Results names one, else htmx's default.
func searchBoxTarget(props SearchBoxProps) string {
	if props.Results == "" {
		return ""
	}

	return "#" + props.Results
}
