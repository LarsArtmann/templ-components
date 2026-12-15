# Recipe: Search: fields declared once, one call, one pair of components

**Audience:** Consumers building a search page: a text field that turns free
text into ranked hits and the region that shows them.

**Problem:** Every product hand-rolls the same four pieces and gets one of
them wrong each time: the input (debounce, Enter, stale responses overwriting
newer ones), the results chrome (count line, empty state, truncated note),
the matcher (a different scoring rule in every repo), and the highlighting
(some through `templ.Raw`).

**Outcome:** One input, one results region, one matcher, all three sharing a
scoring rule that the Go engine in go-cqrs-lite replays too.

---

## Three words, three jobs

| Word   | Job                                                | Components                                                              |
| ------ | -------------------------------------------------- | ----------------------------------------------------------------------- |
| Search | free text in, ranked hits out                      | `forms.SearchInput`, `forms.SearchBox`, `display.SearchResults`         |
| Filter | narrow by closed-set facets (status, owner, month) | `forms.FilterBar`, `forms.FilterChips`, `FilterDropdown`, `FilterInput` |
| Pick   | choose one item or navigate                        | `forms.Combobox`, `display.CommandPalette`                              |

A page usually has a Filter **and** a Search. They are separate controls:
facets submit on change, the query debounces on input.

## Which input

| Situation                                                 | Use                                        |
| --------------------------------------------------------- | ------------------------------------------ |
| A page whose only job is searching (a search page)        | `forms.SearchBox`: brings its own GET form |
| A search field inside an existing form or a filter bar    | `forms.SearchInput`: renders no `<form>`   |
| A facet that narrows a list, pinned by existing consumers | `forms.FilterInput`: unchanged contract    |

The two search inputs share one debounce rule: zero means the default
(`wire.DefaultDebounceMS`, 300 ms), a negative value means none. `FilterInput`
keeps its documented zero-means-none behaviour.

## Server search (htmx)

```templ
@forms.SearchBox(forms.SearchBoxProps{
	ID:      "users",
	Action:  "/admin/users",
	Label:   "Search users",
	Value:   r.Query,
	Results: "user-results",
	PushURL: true,
})

@display.SearchResults(display.SearchResultsProps{
	ID:         "user-results",
	Query:      r.Query,
	Count:      r.TotalCount,
	Shown:      len(r.Items),
	Unavailable: reason,
	ClearHref:  "/admin/users",
	Items:      list,
})
```

What you get without writing JavaScript:

- requests fire after the debounce and on Enter (`search` event);
- `hx-sync="this:replace"`: a slow first response never overwrites the
  second one;
- `hx-push-url="true"`: the URL carries the query, so the page is shareable;
- the GET form is the no-JS fallback, with a submit button inside `<noscript>`;
- the results region is a named `region` landmark ("Search results", or the
  `AriaLabel` you pass), the count line is a polite live region, the empty
  state carries a clear action, the truncated note says "showing the first N".

The handler renders `display.SearchResults` into the `#user-results` target.
On the server, build the hits with go-cqrs-lite `search/v4` (one `Spec`, one
`Search` call); map its `search.Segment` to `utils.TextSegment` when you want
the server's snippet highlighting rendered.

For Datastar, pass `Wire: &wire.Action{Transport: wire.TransportDatastar,
URL: ...}` and let the handler answer through `wire.Handler`.

## Client-side search over rendered rows

```templ
@forms.SearchInput(forms.SearchInputProps{ID: "q", Name: "q", Rows: "#rows", Debounce: 150})
<table id="rows">
	<tr data-tc-search-item> ... </tr>
</table>
<p><span data-tc-search-count>0</span> shown</p>
```

Rows that do not match every term are hidden; the count element receives the
number of visible rows. Mark the text to match with `data-tc-search-field`
when a row has cells that should not count.

## Client-side search over a static index

```templ
@forms.SearchBox(forms.SearchBoxProps{ID: "docs", Action: "/search", Index: "/search.json", Results: "doc-results"})
<div id="doc-results">
	<template data-tc-search-template>
		<li><a data-tc-search-href="true"><span data-tc-search-highlight data-tc-search-field="title"></span></a></li>
	</template>
</div>
```

The index is `{"fields":[{"name":"title","weight":1}],"docs":[{"id","url","fields":{"title":"..."}}]}`
(what go-cqrs-lite `search.WriteStaticIndex` writes). It is fetched once and
cached. Without a template the matcher renders a plain list of links.

## Highlighting is data

```templ
@utils.MarkedText(utils.MarkText(hit.Title, "inv", "march"))
```

Every run is escaped; a match renders inside one `<mark>`. Never pass user
text through `templ.Raw` to highlight it.

## The one scoring rule

Every term of the query must match somewhere in the document. A field equal
to the term scores 3x its weight, a term that starts a word of the field 2x,
a substring 1x. The document score is the sum of the best per-term field
scores; ties order by id. `utils.TestSearchConformanceCorpus` replays the
shared corpus `utils/testdata/search_conformance.json` against the real
script in node; go-cqrs-lite replays the same file against its Go engine.

## Accessibility and CSP

- `SearchInput` always has an accessible name: its `Label`, or `aria-label`.
- `Results` renders `aria-controls` so the input names its results region.
- The matcher script is CSP-safe (no `eval`, no inline handlers, no
  `innerHTML`) and renders through `utils.ScriptComponent` with your nonce.
- Escape clears the field. Enter during an IME composition is ignored.
