# Cursor-Based Pagination with HTMX

## When to use this

Page-number pagination (`navigation.Pagination`) works for bounded result sets.
**Cursor pagination** is better when:

- The dataset is unbounded or frequently changing (new items insert at the top)
- You need stable ordering under concurrent writes (page numbers shift)
- You're building an infinite-scroll / "load more" UX

## Pattern

```
[item] [item] [item] ... [item]
         [ Load more → ]
```

The `navigation.LoadMore` button issues an `hx-get` to your endpoint with the
cursor. The server responds with the next batch of items **plus a new LoadMore
button** (with the updated cursor). `hx-swap="outerHTML"` replaces the old
button with the new items + button in one round trip.

## Server handler

```go
func itemsHandler(w http.ResponseWriter, r *http.Request) {
    cursor := r.URL.Query().Get("cursor")
    items, nextCursor := fetchItems(cursor, 20)

    // Render items + new LoadMore button
    templ.Handler(itemList(items, nextCursor)).Component().Render(r.Context(), w)
}
```

## Templ template

```templ
templ itemList(items []Item, nextCursor string) {
    for _, item := range items {
        @itemCard(item)
    }
    if nextCursor != "" {
        @navigation.LoadMore(navigation.LoadMoreProps{
            Endpoint: "/api/items",
            Cursor:   nextCursor,
        })
    }
}
```

## How it works

1. First page renders with the initial `LoadMore` button (cursor from first batch)
2. User clicks "Load more" → `hx-get="/api/items?cursor=<cursor>"`
3. Server returns next items + new `LoadMore` button with updated cursor
4. `hx-swap="outerHTML"` replaces old button → new items appear above the new button
5. When `nextCursor == ""` (no more items), no button is rendered — the list ends naturally. To show a visible end marker, render `navigation.EndOfList(navigation.DefaultEndOfListProps())` in place of the button (a subtle, `role="status"` indicator):

```templ
@navigation.EndOfList(navigation.DefaultEndOfListProps())
```

## Cursor design

The cursor is opaque to the client. Common approaches:

| Strategy     | Cursor format       | Use case                           |
| ------------ | ------------------- | ---------------------------------- |
| Offset       | `base64(offset=20)` | Simple, stable data                |
| Timestamp+ID | `base64(ts,id)`     | Time-ordered feeds (no page drift) |
| Token        | server-issued token | Encrypted/signed cursors           |

**Never expose raw database IDs or offsets** — base64-encode or encrypt the cursor.

## Infinite scroll variant

For infinite scroll, don't hand-roll a sentinel: `LoadMore` has a built-in prop.
With `InfiniteScroll: true` the button carries the reveal trigger itself and
auto-fires once on first viewport entry:

```templ
@navigation.LoadMore(navigation.LoadMoreProps{
    Endpoint:       "/api/items",
    Cursor:         nextCursor,
    InfiniteScroll: true,
})
```

The reveal trigger **replaces** htmx's default click trigger, so the button is a
sentinel: it does not load on click anymore. To wire it through Datastar instead,
pass `Wire` with an explicit `ID` (the fragment replaces the region by id-matching):

```templ
@navigation.LoadMore(navigation.LoadMoreProps{
    ID:             "items-load-more",
    Cursor:         nextCursor,
    InfiniteScroll: true,
    Wire:           &wire.Action{Transport: wire.TransportDatastar, URL: "/api/items"},
})
```

This renders `data-on-intersect__once="@get('/api/items?cursor=...')"` (no click
trigger). To keep click loading as a fallback, set an explicit event on the Wire
action (`Wire.Event: wire.EventClick`): htmx then renders `hx-trigger="click,
revealed"`, Datastar renders both `data-on:click` and `data-on-intersect__once`.

### Lists inside their own scroll container

Without `Wire`, `InfiniteScroll: true` renders htmx's `revealed` trigger, which
reacts to the **window** scroll only. A list that scrolls inside its own
`overflow-y: auto` element (a sidebar, a panel) never loads its next page: the
sentinel becomes visible, no window scroll happens, nothing fires. Give such a
layout an explicit threshold, which switches htmx to a real intersection
observer:

```templ
@navigation.LoadMore(navigation.LoadMoreProps{
    ID:             "items-load-more",
    Cursor:         nextCursor,
    InfiniteScroll: true,
    Wire:           &wire.Action{URL: "/api/items", Reveal: &wire.Reveal{ThresholdPercent: 1}},
})
```

This renders `hx-trigger="intersect once threshold:0.01"`, proven in a real
browser for exactly this layout
(`visualtest/loadmore_infinite_scroll_inner_scroller_e2e_test.go`).
The Datastar trigger (`data-on-intersect__once`) has no such limit.

## Combining with `display.Grid`

```templ
@display.Grid(display.GridProps{Cols: display.GridCols3}) {
    for _, item := range items {
        @display.Card(display.CardProps{Title: item.Title}) {
            <p>{ item.Description }</p>
        }
    }
    if nextCursor != "" {
        <div class="col-span-full">
            @navigation.LoadMore(navigation.LoadMoreProps{
                Endpoint: "/api/items",
                Cursor:   nextCursor,
            })
        </div>
    }
}
```

## Error handling

Wire `htmx.GlobalErrorHandling` to show a toast when the load fails. The user
can retry by clicking the button again — the cursor hasn't changed. With
`InfiniteScroll: true`, though, the button is a sentinel and does not react to
clicks, so a failed auto-load is not retryable by clicking unless the
`Wire.Event: wire.EventClick` fallback from the infinite-scroll section is set.
