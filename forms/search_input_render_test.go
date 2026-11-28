package forms

import (
	"strings"
	"testing"

	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
	"github.com/larsartmann/templ-components/utils/wire"
)

func TestDefaultSearchProps(t *testing.T) {
	t.Parallel()

	_ = DefaultSearchInputProps()
	_ = DefaultSearchBoxProps()

	if got := DefaultSearchBoxProps().Name; got != "q" {
		t.Errorf("DefaultSearchBoxProps().Name = %q, want q", got)
	}
}

// TestSearchInputIsBareAndAccessible pins what makes SearchInput usable
// inside another form: no <form>, no <search> wrapper, a label bound to the
// input, aria-controls pointing at the results region, and the search
// trigger with the stale-request guard under htmx only.
func TestSearchInputIsBareAndAccessible(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SearchInput(SearchInputProps{
		ID:          "user-q",
		Name:        "q",
		Label:       "Search users",
		Value:       `a"b`,
		Description: "Name and email",
		Results:     "user-results",
		Wire:        &wire.Action{URL: "/api/users/search", Target: "#user-results"},
	}))
	utils.AssertNotContains(t, output, "<form")
	utils.AssertNotContains(t, output, "<search")
	utils.AssertContains(t, output, `type="search"`)
	utils.AssertContains(
		t,
		output,
		`<label for="user-q" class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">Search users</label>`,
	)
	utils.AssertContains(t, output, `aria-describedby="user-q-description"`)
	utils.AssertContains(t, output, `id="user-q-description"`)
	utils.AssertContains(t, output, `aria-controls="user-results"`)
	utils.AssertContains(t, output, `enterkeyhint="search"`)
	utils.AssertContains(t, output, `value="a&#34;b"`)
	utils.AssertContains(t, output, `hx-trigger="input changed delay:300ms, search"`)
	utils.AssertContains(t, output, `hx-sync="this:replace"`)
	utils.AssertNotContains(t, output, "hx-push-url")

	unlabelled := utils.Render(t, SearchInput(SearchInputProps{Name: "q"}))
	utils.AssertContains(t, unlabelled, `aria-label="Search"`)
	utils.AssertNotContains(t, unlabelled, "<label")

	datastar := utils.Render(t, SearchInput(SearchInputProps{
		Name: "q",
		Wire: &wire.Action{Transport: wire.TransportDatastar, URL: "/s"},
	}))
	utils.AssertNotContains(t, datastar, "hx-sync")
	utils.AssertNotContains(t, datastar, "hx-trigger")
	utils.AssertContains(t, datastar, `data-on:input__debounce.300ms=`)

	pushed := utils.Render(t, SearchInput(SearchInputProps{
		Name:    "q",
		PushURL: true,
		Wire:    &wire.Action{URL: "/s"},
	}))
	utils.AssertContains(t, pushed, `hx-push-url="true"`)
}

// TestSearchInputClientHooks pins the client-matcher contract: the rows and
// index modes add their data attributes and the matcher script, each input
// carries the debounce the driver reads, and an unmixed input carries none
// of it.
func TestSearchInputClientHooks(t *testing.T) {
	t.Parallel()

	rows := utils.Render(t, SearchInput(SearchInputProps{ID: "q", Rows: "#rows", Debounce: 120}))
	utils.AssertContains(t, rows, `data-tc-search-debounce="120"`)
	utils.AssertContains(t, rows, `data-tc-search-rows="#rows"`)
	utils.AssertContains(t, rows, `data-tc-search-limit="20"`)
	utils.AssertContains(t, rows, "window.tcSearch")

	index := utils.Render(t, SearchInput(SearchInputProps{ID: "q", Index: "/search.json", Limit: 5}))
	utils.AssertContains(t, index, `data-tc-search-index="/search.json"`)
	utils.AssertContains(t, index, `data-tc-search-limit="5"`)
	utils.AssertContains(t, index, `data-tc-search-debounce="300"`)

	none := utils.Render(t, SearchInput(SearchInputProps{ID: "q", Debounce: -1}))
	utils.AssertNotContains(t, none, "data-tc-search")
	utils.AssertNotContains(t, none, "tcSearch")

	scripted := utils.Render(t, SearchInput(SearchInputProps{ID: "q", Rows: "#rows", Nonce: "n0nce"}))
	utils.AssertContains(t, scripted, `<script nonce="n0nce">`)
}

// TestSearchBoxWrapsOneGetForm pins the SearchBox shape: one <search>
// landmark, one GET form whose action is the no-JS search, the input inside
// it, and the submit button for browsers without JavaScript.
func TestSearchBoxWrapsOneGetForm(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SearchBox(SearchBoxProps{
		ID:         "users",
		Action:     "/users",
		Label:      "Search users",
		Value:      "inv",
		Results:    "user-results",
		PushURL:    true,
		SubmitText: "Search",
	}))
	if got := strings.Count(output, "<form"); got != 1 {
		t.Errorf("SearchBox rendered %d forms, want exactly one", got)
	}

	if got := strings.Count(output, "<search"); got != 1 {
		t.Errorf("SearchBox rendered %d search landmarks, want exactly one", got)
	}

	utils.AssertContains(t, output, `<form action="/users" method="GET">`)
	utils.AssertContains(
		t,
		output,
		`<label for="users" class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">Search users</label>`,
	)
	utils.AssertContains(t, output, `aria-controls="user-results"`)
	utils.AssertContains(t, output, `value="inv"`)
	utils.AssertContains(t, output, `hx-get="/users"`)
	utils.AssertContains(t, output, `hx-target="#user-results"`)
	utils.AssertContains(t, output, `hx-push-url="true"`)
	utils.AssertContains(t, output, "<noscript><button")
	utils.AssertContains(t, output, "Search</button></noscript>")

	datastar := utils.Render(t, SearchBox(SearchBoxProps{
		Action:  "/users",
		Results: "r",
		Wire:    &wire.Action{Transport: wire.TransportDatastar, URL: "/users"},
	}))
	utils.AssertNotContains(t, datastar, "hx-push-url")
	utils.AssertNotContains(t, datastar, "hx-get")

	plain := utils.Render(t, SearchBox(DefaultSearchBoxProps()))
	utils.AssertContains(t, plain, `<form method="GET">`)
	utils.AssertNotContains(t, plain, "hx-get")
}

func TestGoldenSweepSearchInput(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{Name: "search_input_wired_htmx", HTML: utils.Render(t, SearchInput(SearchInputProps{
			ID: "q", Name: "q", Label: "Search users", Value: "inv", Placeholder: "Search…",
			Results: "results",
			Wire:    &wire.Action{URL: "/api/users/search", Target: "#results"},
		}))},
		{Name: "search_input_wired_datastar", HTML: utils.Render(t, SearchInput(SearchInputProps{
			ID: "q", Name: "q", AriaLabel: "Search users",
			Wire: &wire.Action{Transport: wire.TransportDatastar, URL: "/api/users/search"},
		}))},
		{
			Name: "search_input_unwired",
			HTML: utils.Render(t, SearchInput(SearchInputProps{ID: "q", Name: "q", AriaLabel: "Search"})),
		},
		{Name: "search_box_default", HTML: utils.Render(t, SearchBox(DefaultSearchBoxProps()))},
		{Name: "search_box_wired", HTML: utils.Render(t, SearchBox(SearchBoxProps{
			ID: "users", Action: "/users", Label: "Search users", Value: "inv", Results: "user-results", PushURL: true,
		}))},
	})
}
