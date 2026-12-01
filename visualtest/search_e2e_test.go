package visualtest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/forms"
	"github.com/larsartmann/templ-components/layout"
)

// searchE2EMembers is the row set of the rows mode: names and roles.
var searchE2EMembers = []struct{ name, role string }{
	{"Alice Smith", "Admin"},
	{"Bob Jones", "User"},
	{"Frank Miller", "Admin"},
	{"Grace Lee", "Editor"},
}

// searchE2EPage is the search test page: a SearchBox that filters rendered
// rows, the empty state with its clear button, and a SearchBox over a static
// index whose results render through a template.
func searchE2EPage() templ.Component {
	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rows := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, `<div id="e2e-rows" class="py-2"><ul class="divide-y">`)
			if err != nil {
				return err
			}

			for _, member := range searchE2EMembers {
				_, err = io.WriteString(w, `<li data-tc-search-item class="py-1"><span data-tc-search-field>`+
					member.name+`</span> <span data-tc-search-field class="text-gray-500">`+member.role+`</span></li>`)
				if err != nil {
					return err
				}
			}

			_, err = io.WriteString(w, `</ul><p><span data-tc-search-count>4</span> shown</p></div>`)

			return err
		})

		searches := []templ.Component{
			forms.SearchBox(forms.SearchBoxProps{
				ID: "rows-box", Nonce: "e2e-nonce",
				Label: "Filter the team", Placeholder: "Type a name or role", Results: "e2e-empty",
				Rows: "#e2e-rows", Debounce: 50,
			}),
			templ.ComponentFunc(rows.Render),
			display.SearchResults(display.SearchResultsProps{
				ID: "e2e-empty", Query: "nothing", ClearText: "Clear search",
			}),
			forms.SearchBox(forms.SearchBoxProps{
				ID: "index-box", Nonce: "e2e-nonce",
				Label: "Search the docs", Placeholder: "Type a title", Results: "e2e-index-results",
				Index: "/search.json", Debounce: 50,
			}),
		}

		for _, search := range searches {
			if err := search.Render(ctx, w); err != nil {
				return err
			}
		}

		_, err := io.WriteString(w, `<div id="e2e-index-results"><template data-tc-search-template>`+
			`<li><a data-tc-search-href="true"><span data-tc-search-highlight data-tc-search-field="title"></span></a></li>`+
			`</template><p data-tc-search-count>idle</p></div>`)

		return err
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(layout.DefaultPageProps()).Render(templ.WithChildren(ctx, body), w)
	})
}

func searchE2EServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = searchE2EPage().Render(r.Context(), w)
	})

	mux.HandleFunc("/search.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"fields":[{"name":"title","weight":1}],"docs":[
			{"id":"sub","url":"/sub","fields":{"title":"reinvented"}},
			{"id":"pre","url":"/pre","fields":{"title":"Invoice March"}},
			{"id":"exact","url":"/exact","fields":{"title":"Inv"}}]}`)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

func openSearchE2EPage(t *testing.T) (context.Context, string) {
	t.Helper()

	srv := searchE2EServer(t)

	ctx, cancel := newTab(t)
	t.Cleanup(cancel)

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	t.Cleanup(tabCancel)

	if err := chromedp.Do(tabCtx, chromedp.Navigate(srv.URL)); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	return tabCtx, srv.URL
}

// visibleRows is the page expression naming the visible rows and the count.
const visibleRows = `JSON.stringify(Array.from(document.querySelectorAll('#e2e-rows [data-tc-search-item]')).filter(function(r){return !r.hidden;}).map(function(r){return r.firstElementChild.textContent;}).concat(document.querySelector('#e2e-rows [data-tc-search-count]').textContent))`

func waitRows(want string) chromedp.Action[chromedp.Void] {
	return pollTrue(visibleRows+`===`+mustJSON(want), pollFast()...)
}

// clearSearchInput empties an input the way a user's select-all + delete
// does: the value goes, one input event tells the page.
func clearSearchInput(id string) chromedp.Action[chromedp.Void] {
	return evalVoid(
		`(function(){var i=document.getElementById('` + id + `');i.value='';i.dispatchEvent(new Event('input',{bubbles:true}));})()`,
	)
}

func mustJSON(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return `""`
	}

	return string(encoded)
}

// TestSearchBoxRowsE2E proves the rows mode in a real browser: every term
// must match, the count follows, Escape clears, and the empty state's clear
// button empties the input it belongs to.
func TestSearchBoxRowsE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	tabCtx, _ := openSearchE2EPage(t)
	input := chromedp.CSS("#rows-box")

	steps := []struct {
		name  string
		keys  string
		state string
	}{
		{"a name keeps one row", "alice", `["Alice Smith","1"]`},
		{"a role keeps two rows", "admin", `["Alice Smith","Frank Miller","2"]`},
		{"every term must match", "admin frank", `["Frank Miller","1"]`},
		{"a word prefix matches", "fra", `["Frank Miller","1"]`},
		{"no match hides every row", "zzz", `["0"]`},
	}

	for _, step := range steps {
		if err := chromedp.Do(
			tabCtx,
			clearSearchInput("rows-box"),
			chromedp.SendKeys(input, step.keys),
			waitRows(step.state),
		); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
	}

	if err := chromedp.Do(
		tabCtx,
		clearSearchInput("rows-box"),
		chromedp.SendKeys(input, "zzz"),
		waitRows(`["0"]`),
		chromedp.Focus(
			input,
		),
		chromedp.KeyEvent(kb.Escape),
		waitRows(`["Alice Smith","Bob Jones","Frank Miller","Grace Lee","4"]`),
		chromedp.SendKeys(input, "grace"),
		waitRows(`["Grace Lee","1"]`),
		chromedp.Click(
			chromedp.CSS("#e2e-empty [data-tc-search-clear]"),
		),
		waitRows(`["Alice Smith","Bob Jones","Frank Miller","Grace Lee","4"]`),
	); err != nil {
		t.Fatalf("escape and clear: %v", err)
	}

	value := ""

	if err := chromedp.Do(
		tabCtx,
		evalExprInto(`document.getElementById('rows-box').value`, &value),
	); err != nil ||
		value != "" {
		t.Fatalf("clear left the input at %q (err %v)", value, err)
	}
}

// TestSearchBoxIndexE2E proves the index mode: the static index is fetched,
// ranked in the shared order and rendered through the template with text
// from the document (never HTML).
func TestSearchBoxIndexE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	tabCtx, _ := openSearchE2EPage(t)
	input := chromedp.CSS("#index-box")
	links := `JSON.stringify(Array.from(document.querySelectorAll('#e2e-index-results [data-tc-search-list] a')).map(function(a){return a.getAttribute('href')+'|'+a.textContent;}))`

	if err := chromedp.Do(tabCtx,
		chromedp.SendKeys(input, "inv"),
		pollTrue(links+`===`+mustJSON(`["/exact|Inv","/pre|Invoice March","/sub|reinvented"]`), pollFast()...),
	); err != nil {
		t.Fatalf("index ranking: %v", err)
	}

	count := ""

	if err := chromedp.Do(
		tabCtx,
		evalExprInto(`document.querySelector('#e2e-index-results [data-tc-search-count]').textContent`, &count),
	); err != nil ||
		count != "3" {
		t.Fatalf("index count = %q (err %v), want 3", count, err)
	}

	if err := chromedp.Do(tabCtx,
		clearSearchInput("index-box"), chromedp.SendKeys(input, "march"),
		pollTrue(links+`===`+mustJSON(`["/pre|Invoice March"]`), pollFast()...),
	); err != nil {
		t.Fatalf("index refinement: %v", err)
	}
}

// TestSearchConformanceBrowserReplay replays the shared conformance corpus
// against the matcher inside a real browser engine and asserts the order the
// Go rule produces (A21.1).
func TestSearchConformanceBrowserReplay(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	raw, err := os.ReadFile("../utils/testdata/search_conformance.json")
	if err != nil {
		t.Fatalf("read corpus: %v", err)
	}

	tabCtx, _ := openSearchE2EPage(t)

	var got string

	expr := `(function(input){return JSON.stringify(input.cases.map(function(c){return window.tcSearch.rank(c.query,c.fields,c.docs).map(function(h){return h.id;});}));})(` +
		strings.TrimRight(
			string(raw),
			"\n",
		) + `)`

	if err := chromedp.Do(tabCtx, evalExprInto(expr, &got)); err != nil {
		t.Fatalf("replay: %v", err)
	}

	var corpus struct {
		Cases []struct {
			Want []string `json:"want"`
		} `json:"cases"`
	}

	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatalf("corpus is not JSON: %v", err)
	}

	want := make([][]string, 0, len(corpus.Cases))

	for _, testCase := range corpus.Cases {
		want = append(want, testCase.Want)
	}

	var order [][]string

	if err := json.Unmarshal([]byte(got), &order); err != nil {
		t.Fatalf("replay result is not JSON: %v (%s)", err, got)
	}

	if len(order) != len(want) {
		t.Fatalf("replayed %d cases, corpus has %d", len(order), len(want))
	}

	for i := range want {
		if !slices.Equal(order[i], want[i]) {
			t.Errorf("case %d: browser order %v, corpus wants %v", i, order[i], want[i])
		}
	}
}
