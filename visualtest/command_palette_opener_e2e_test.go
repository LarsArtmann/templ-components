package visualtest

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestCommandPaletteEveryOpenerResetsAndSelectsE2E proves in a real browser
// that every way of opening a palette runs the SAME opener. After a filtered
// query was left behind, the trigger button, the Ctrl+K hotkey and a
// consumer's `tc-palette-open` event on the dialog each reopen with an empty
// query and the first option active, so Enter works on the very first opening.
// Before the fix the hotkey called showModal() directly: no active item until
// the user typed, and the previous query still in the input on reopen.
func TestCommandPaletteEveryOpenerResetsAndSelectsE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := commandPaletteE2EServer(t)

	ctx, cancel := newTab(t)
	defer cancel()

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	defer tabCancel()

	// seed opens the palette through its trigger, leaves a filtered query in
	// the input and closes it again.
	seed := func(name string) {
		t.Helper()

		if err := chromedp.Do(tabCtx,
			chromedp.Navigate(srv.URL),
			chromedp.WaitVisible(chromedp.CSS("[data-tc-palette-open]")),
			chromedp.Click(chromedp.CSS("[data-tc-palette-open]")),
			pollTrue(`document.getElementById('e2e-palette').open`, pollFast()...),
			chromedp.SendKeys(chromedp.CSS("#e2e-palette-input"), "target"),
			pollTrue(`document.getElementById('e2e-palette-input').value==='target'`, pollFast()...),
			evalVoid(`document.getElementById('e2e-palette').close()`),
		); err != nil {
			t.Fatalf("%s: seed a filtered query: %v", name, err)
		}
	}

	// assertOpened is the opener contract: shown, query reset, first option active.
	assertOpened := func(name string) {
		t.Helper()

		if err := chromedp.Do(tabCtx,
			pollTrue(
				`document.getElementById('e2e-palette').open && document.getElementById('e2e-palette-input').value===''`+
					` && document.getElementById('e2e-palette-item-0').getAttribute('aria-selected')==='true'`,
				pollFast()...),
		); err != nil {
			t.Fatalf("%s: the opener must reset the query and select the first option: %v", name, err)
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

	seed("event")

	if err := chromedp.Do(
		tabCtx,
		evalVoid(`document.getElementById('e2e-palette').dispatchEvent(new Event('tc-palette-open'))`),
	); err != nil {
		t.Fatalf("event: open: %v", err)
	}

	assertOpened("event")
}
