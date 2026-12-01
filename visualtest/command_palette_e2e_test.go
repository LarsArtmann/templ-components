package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/utils/wire"
)

// commandPaletteE2EPage is the palette test page: trigger button + ⌘K hotkey,
// two link groups, and one wire item whose action outer-patches #output.
func commandPaletteE2EPage() templ.Component {
	wired := wire.Post("/api/run").WithTarget("#output")
	action := &wired

	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		palette := display.CommandPaletteProps{
			ID: "e2e-palette", Nonce: "e2e-nonce",
			TriggerLabel: "Commands",
			Hotkey:       true,
			Groups: []display.CommandGroup{
				{Label: "Navigation", Items: []display.CommandItem{
					{Label: "Open target page", Href: "/target", Hint: "link flow"},
					{Label: "External docs", Href: "https://example.com"},
				}},
				{Label: "Actions", Items: []display.CommandItem{
					{Label: "Run job", Hint: "action flow", Wire: action},
				}},
			},
		}
		if err := display.CommandPalette(palette).Render(ctx, w); err != nil {
			return err
		}

		_, err := io.WriteString(w, `<div id="output" class="p-4">idle</div>`)

		return err
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(layout.DefaultPageProps()).Render(templ.WithChildren(ctx, body), w)
	})
}

// pollFast bounds every in-page poll in this file so a failing predicate
// fails the test in seconds instead of hanging the tab for the full timeout.
func pollFast() []chromedp.PollOption {
	return []chromedp.PollOption{
		chromedp.WithPollingTimeout(10 * time.Second),
		chromedp.WithPollingInterval(100 * time.Millisecond),
	}
}

func commandPaletteE2EServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = commandPaletteE2EPage().Render(r.Context(), w)
	})

	mux.HandleFunc("/target", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><h1 id='target-marker'>Target reached</h1></body></html>"))
	})

	mux.Handle("POST /api/run", wire.Handler(wire.PatchTarget{
		Selector: "#output",
		Mode:     wire.PatchModeOuter,
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<div id=\"output\">job ran</div>"))
	})))

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

// TestCommandPaletteE2E proves the palette in a real browser: open via
// trigger, filter client-side (non-matching rows hide), navigate via Enter on
// a link row. Serial — shared browser allocator.
func TestCommandPaletteE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := commandPaletteE2EServer(t)

	ctx, cancel := newTab(t)
	defer cancel()

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	defer tabCancel()

	if err := chromedp.Do(tabCtx, chromedp.Navigate(srv.URL)); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	// Open via the trigger button.
	if err := chromedp.Do(tabCtx,
		chromedp.WaitVisible(chromedp.CSS("[data-tc-palette-open]")),
		chromedp.Click(chromedp.CSS("[data-tc-palette-open]")),
		pollTrue(`document.getElementById('e2e-palette').open`, pollFast()...),
	); err != nil {
		t.Fatalf("open palette: %v", err)
	}

	// Filter: "target" keeps the link row visible and hides the others.
	if err := chromedp.Do(
		tabCtx,
		chromedp.SendKeys(chromedp.CSS("#e2e-palette-input"), "target"),
		pollTrue(
			`document.getElementById('e2e-palette-item-1').getAttribute('data-tc-palette-hidden')==='true'`,
			pollFast()...),
		pollTrue(
			`document.getElementById('e2e-palette-item-0').getAttribute('data-tc-palette-hidden')==='false'`,
			pollFast()...),
	); err != nil {
		t.Fatalf("filter: %v", err)
	}

	// Enter on the highlighted (first visible) link row navigates. The
	// navigation destroys the tab's execution context mid-action, so the
	// Enter itself may fail with "Cannot find context" — that transient is
	// EXPECTED; the verdict is the target page's marker in the fresh
	// document (same failure shape as the pack submit helpers).
	enterErr := chromedp.Do(tabCtx, chromedp.SendKeys(chromedp.CSS("#e2e-palette-input"), "\r"))
	if enterErr != nil && !strings.Contains(enterErr.Error(), "Cannot find context") {
		t.Fatalf("enter: %v", enterErr)
	}

	if err := chromedp.Do(tabCtx,
		chromedp.WaitVisible(chromedp.CSS("#target-marker")),
	); err != nil {
		t.Fatalf("enter navigate: %v (enter err: %v)", err, enterErr)
	}
}

// TestCommandPaletteWireE2E proves the wire flow: the ⌘K/Ctrl+K hotkey opens
// the palette, selecting a wire item closes it, and the htmx response patches
// the target region.
func TestCommandPaletteWireE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := commandPaletteE2EServer(t)

	ctx, cancel := newTab(t)
	defer cancel()

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	defer tabCancel()

	if err := chromedp.Do(tabCtx, chromedp.Navigate(srv.URL)); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	// Open via the hotkey (synthetic keydown — the JS listens on document).
	if err := chromedp.Do(tabCtx,
		chromedp.KeyEvent("k", chromedp.KeyModifiers(chromedp.ModifierCtrl)),
		pollTrue(`document.getElementById('e2e-palette').open`, pollFast()...),
	); err != nil {
		t.Fatalf("hotkey open: %v", err)
	}

	// Click the wire row: palette closes, outer patch lands.
	if err := chromedp.Do(tabCtx,
		chromedp.Click(chromedp.CSS("#e2e-palette-item-2")),
		pollTrue(`!document.getElementById('e2e-palette').open`, pollFast()...),
		pollTrue(`document.getElementById('output').textContent.trim()==='job ran'`, pollFast()...),
	); err != nil {
		t.Fatalf("wire select: %v", err)
	}
}

// TestCommandPaletteActiveOptionIsAriaSelectedE2E proves in a real browser
// that the palette announces its active option: exactly the active row
// carries aria-selected="true" and every other option "false", both for the
// first match and after an ArrowDown move. Before the fix setActive only
// set data-tc-palette-active, so a screen reader never heard which row
// Enter would activate.
func TestCommandPaletteActiveOptionIsAriaSelectedE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := commandPaletteE2EServer(t)

	ctx, cancel := newTab(t)
	defer cancel()

	tabCtx, tabCancel := context.WithTimeout(ctx, 120*time.Second)
	defer tabCancel()

	if err := chromedp.Do(tabCtx,
		chromedp.Navigate(srv.URL),
		chromedp.WaitVisible(chromedp.CSS("[data-tc-palette-open]")),
		chromedp.Click(chromedp.CSS("[data-tc-palette-open]")),
		pollTrue(`document.getElementById('e2e-palette').open`, pollFast()...),
	); err != nil {
		t.Fatalf("open palette: %v", err)
	}

	// "e" matches the two link rows (Open target page, External docs) and
	// hides "Run job": the first visible row becomes the active one.
	if err := chromedp.Do(
		tabCtx,
		chromedp.SendKeys(chromedp.CSS("#e2e-palette-input"), "e"),
		pollTrue(
			`document.getElementById('e2e-palette-item-2').getAttribute('data-tc-palette-hidden')==='true'`,
			pollFast()...),
		pollTrue(ariaSelectedJS("e2e-palette-item-0", "e2e-palette-item-1"), pollFast()...),
	); err != nil {
		t.Fatalf(
			"first active option is not aria-selected: %v\noptions [id, hidden, aria-selected, active, input]: %s",
			err,
			paletteOptionState(tabCtx),
		)
	}

	// ArrowDown moves the active option to the next visible row; the
	// previous one must fall back to aria-selected="false".
	if err := chromedp.Do(tabCtx,
		evalVoid(dispatchKeyJS("#e2e-palette-input", "ArrowDown", false, false)),
		pollTrue(ariaSelectedJS("e2e-palette-item-1", "e2e-palette-item-0"), pollFast()...),
	); err != nil {
		t.Fatalf(
			"ArrowDown did not move aria-selected: %v\noptions [id, hidden, aria-selected, active, input]: %s",
			err,
			paletteOptionState(tabCtx),
		)
	}
}

// paletteOptionState returns the palette's option attributes as JSON so a
// failed assertion names the state the browser was actually in.
func paletteOptionState(ctx context.Context) string {
	var snapshot string

	err := chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, tgt *chromedp.Target) error {
		value, err := chromedp.Evaluate[string](
			`JSON.stringify(Array.from(document.querySelectorAll('[data-tc-palette-item]')).map(function(o){return [o.id,o.getAttribute('data-tc-palette-hidden'),o.getAttribute('aria-selected'),o.hasAttribute('data-tc-palette-active')]}).concat([['input',document.getElementById('e2e-palette-input').value]]))`,
		)(
			ctx,
			tgt,
		)
		snapshot = value

		return err
	}))
	if err != nil {
		return "unavailable: " + err.Error() + " " + snapshot
	}

	return snapshot
}

// ariaSelectedJS is the in-page predicate "active is selected, other is not".
func ariaSelectedJS(active, other string) string {
	return "document.getElementById('" + active + "').getAttribute('aria-selected')==='true'" +
		"&&document.getElementById('" + other + "').getAttribute('aria-selected')==='false'"
}
