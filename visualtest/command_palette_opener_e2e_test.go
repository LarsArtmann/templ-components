package visualtest

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestCommandPaletteEveryOpenerResetsAndSelectsE2E proves in a real browser
// that every way of opening a palette runs the SAME opener. The seed leaves
// a filter behind that only the LAST option matches ("Run job"), so a reopen
// must do two things to look like a fresh opening: empty the input AND re-run
// the filter, which unhides the other two options and moves the selection to
// the first one. A handler that only cleared the input and showed the dialog
// would keep the other options hidden and the selection on "Run job", so the
// assertions require all three options visible and the first one selected.
// The trigger button, the Ctrl+K hotkey and a consumer's `tc-palette-open`
// event on the dialog each take that path. Before the fix the hotkey called
// showModal() directly: no active item until the user typed, and the previous
// query still in the input on reopen. The hotkey on an OPEN palette leaves it
// alone: pressing Cmd/Ctrl+K again while typing must not cost the query.
func TestCommandPaletteEveryOpenerResetsAndSelectsE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := commandPaletteE2EServer(t)

	ctx, cancel := newTab(t)
	defer cancel()

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	defer tabCancel()

	const (
		seededJS = `document.getElementById('e2e-palette').open` +
			` && document.getElementById('e2e-palette-input').value==='Run job'` +
			` && document.getElementById('e2e-palette-item-2').getAttribute('aria-selected')==='true'` +
			` && document.getElementById('e2e-palette-item-0').getAttribute('data-tc-palette-hidden')==='true'`
		// On screen is measured, not read from the flags: an option renders only
		// when it and every group above it are shown (getClientRects is empty
		// for an element inside a hidden ancestor).
		openedJS = `document.getElementById('e2e-palette').open` +
			` && document.getElementById('e2e-palette-input').value===''` +
			` && document.getElementById('e2e-palette-item-0').getAttribute('aria-selected')==='true'` +
			` && [0,1,2].every(function(i){return document.getElementById('e2e-palette-item-'+i).getClientRects().length>0;})` +
			` && Array.prototype.every.call(document.querySelectorAll('#e2e-palette [data-tc-palette-group]'),function(g){return g.getClientRects().length>0;})`
	)

	// seed opens the palette through its trigger, leaves the filter "Run job"
	// behind (only the last option matches and is selected) and closes it.
	seed := func(name string) {
		t.Helper()

		if err := chromedp.Do(tabCtx,
			chromedp.Navigate(srv.URL),
			chromedp.WaitVisible(chromedp.CSS("[data-tc-palette-open]")),
			chromedp.Click(chromedp.CSS("[data-tc-palette-open]")),
			pollTrue(`document.getElementById('e2e-palette').open`, pollFast()...),
			chromedp.SendKeys(chromedp.CSS("#e2e-palette-input"), "Run job"),
			pollTrue(seededJS, pollFast()...),
			evalVoid(`document.getElementById('e2e-palette').close()`),
		); err != nil {
			t.Fatalf("%s: seed a filter that only the last option matches: %v", name, err)
		}
	}

	// assertOpened is the opener contract: shown, query reset, filter re-run
	// (all options visible), first option active.
	assertOpened := func(name string) {
		t.Helper()

		if err := chromedp.Do(tabCtx, pollTrue(openedJS, pollFast()...)); err != nil {
			t.Fatalf(
				"%s: the opener must reset the query, re-run the filter and select the first option: %v",
				name,
				err,
			)
		}
	}

	seed("trigger")

	if err := chromedp.Do(tabCtx, chromedp.Click(chromedp.CSS("[data-tc-palette-open]"))); err != nil {
		t.Fatalf("trigger: open: %v", err)
	}

	assertOpened("trigger")

	seed("hotkey")

	if err := chromedp.Do(tabCtx, chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl))); err != nil {
		t.Fatalf("hotkey: open: %v", err)
	}

	assertOpened("hotkey")

	// The palette is open with an empty query. Typing and pressing the hotkey
	// again must leave the typed query and the selection untouched.
	if err := chromedp.Do(
		tabCtx,
		chromedp.SendKeys(chromedp.CSS("#e2e-palette-input"), "target"),
		pollTrue(
			`document.getElementById('e2e-palette-input').value==='target'`+
				` && document.getElementById('e2e-palette-item-0').getAttribute('aria-selected')==='true'`,
			pollFast()...,
		),
		chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl)),
		pollTrue(
			`document.getElementById('e2e-palette').open`+
				` && document.getElementById('e2e-palette-input').value==='target'`+
				` && document.getElementById('e2e-palette-item-0').getAttribute('aria-selected')==='true'`+
				` && document.getElementById('e2e-palette-item-1').getAttribute('data-tc-palette-hidden')==='true'`,
			pollFast()...,
		),
	); err != nil {
		t.Fatalf("hotkey on an open palette must keep the query: %v", err)
	}

	seed("event")

	if err := chromedp.Do(
		tabCtx,
		evalVoid(`document.getElementById('e2e-palette').dispatchEvent(new Event('tc-palette-open'))`),
	); err != nil {
		t.Fatalf("event: open: %v", err)
	}

	assertOpened("event")
}
