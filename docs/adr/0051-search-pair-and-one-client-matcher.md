# ADR 0051: A Search Pair, One Client Matcher

## Date

2026-11-28

## Status

Accepted (decision). Additive: ships as three new components, one utility and one shared
script. `FilterInput` keeps its props and its documented behaviour. Part of the search
program recorded in go-cqrs-lite ADR-0169 (the search contract, `search/v4`).

## Context

The 2026-11-27 fleet census (`docs/research/2026-11-27_search-once-fleet-census-and-unification-proposal.html`
in the `docs` repository) counted 845 pieces of search code in 72 repositories. On the
UI side every product writes the same three things by hand:

- a search box: twelve distinct trigger spellings, most of them without request
  cancellation, so a slow first response can overwrite a later one (cqrs-htmx documents the
  resulting e2e flake at `admin-behavior.spec.ts:239-244`);
- results chrome: the count line, the empty state with a clear action, the pager;
- a client matcher: this library alone carries three (the data table rows, the command
  palette, the combobox), each with its own scoring rule.

The library has `FilterInput`, which is a search box in all but name, but it wraps its own
`<form>`, so it cannot sit inside another form, and its zero-value debounce means none.

## Decision

1. **Three words, three components.** A _Filter_ narrows by closed-set facets (`FilterInput`,
   `FilterBar`, `FilterChips`, unchanged). A _Search_ turns free text into ranked hits:
   `forms.SearchInput`, `forms.SearchBox`, `display.SearchResults`. A _Pick_ chooses or
   navigates: `Combobox`, `CommandPalette`.

2. **`SearchInput` is the bare input.** Label, description, wiring, debounce, cancellation.
   It renders no `<form>`, so it works inside any form.

3. **`SearchBox` is the search field with its behaviour.** It wraps `SearchInput` in a
   `<search><form method="GET">`, so the query lands in the URL without wiring, and takes
   optional wiring for a server search and an optional index for a client-side search.
   A debounce of zero means the default (300 ms); a negative value means none. `FilterInput`
   keeps the other contract, zero means none, because eight consumers pin it.

4. **A wired search input cancels stale requests.** Wired inputs emit
   `hx-sync="this:replace"` in the htmx dialect, and the trigger is
   `input changed delay:<debounce>ms, search`. This is the one behavioural change to an
   existing component, it is a bug fix, and the changelog says so.

5. **One client matcher.** One script scores rows, static indexes, the palette and the
   combobox with the same rule: every term must match, a title weighs more than a body,
   exact beats word prefix beats substring. The rule is `search.Score` of
   go-cqrs-lite `search/v4`; a conformance corpus that both runtimes replay pins them to
   each other, so a hand-copied twin can never drift silently.

6. **Highlighting is data.** `utils.TextSegment` and `utils.MarkedText` render marked runs
   escaped, one `<mark>` per run. No component accepts HTML for a result, and none builds a
   result with `innerHTML`.

7. **`SearchResults` owns the search states.** The count line is a polite live region; the
   empty state names the query and offers a clear action; a truncated result says that more
   matches may exist. `EmptyState` and `DataState` stay generic.

## Consequences

- A product that needs a search box writes `SearchBox` plus `SearchResults` and deletes
  its inline matcher. A repo that keeps both is a new split brain.
- `FilterInput` keeps its own markup and shares the one wiring function with
  `SearchInput` (`wire.SearchInputAttributes`: trigger, debounce, stale-request
  guard), so the two inputs cannot drift in behaviour while `FilterInput`'s
  goldens for the debounce stay as they are.
- This library does not import go-cqrs-lite. Each keeps a two-field segment type;
  cqrs-htmx maps one to the other in a single function.
- Client-side search stays lexical in this version. Vectors do not enter the browser.
