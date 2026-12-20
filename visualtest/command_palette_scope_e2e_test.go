package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/display"
)

// Browser facts about a command palette that a string test cannot see.
//
//   - its trigger button opens its own palette: on a page with two palettes
//     each built-in trigger names its dialog, and only a consumer's own
//     element carrying data-tc-palette-open without a value opens every
//     bound palette;
//   - Enter activates an option that is on screen after a patch replaced the
//     options of an open palette: the selected option is checked against the
//     current options, so a replaced one cannot swallow the keystroke;
//   - selecting an option with Enter closes the palette for good: closing
//     returns focus to the trigger button, and the keypress that follows the
//     Enter keydown used to click that button and reopen the palette.
//
// Run via `nix run .#visual`; the tests skip without a browser.
func TestCommandPaletteTriggerOpensItsOwnPalette(t *testing.T) {
	srv := paletteScopeServer(t)
	defer srv.Close()

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	defer cancelTimeout()

	paletteStep(t, ctx, "navigate", chromedp.Navigate(srv.URL+"/"))
	paletteStep(t, ctx, "bound", pollTrue(`window.__dsReady === true && window.tcPaletteAttached === true`))

	alphaOpen := `document.getElementById('scope-alpha').open === true`
	betaOpen := `document.getElementById('scope-beta').open === true`

	const (
		alphaTrigger = `[data-tc-palette-open="scope-alpha"]`
		betaTrigger  = `[data-tc-palette-open="scope-beta"]`
	)

	paletteStep(t, ctx, "alpha-trigger", chromedp.Click(alphaTrigger, chromedp.NodeVisible))
	paletteStep(t, ctx, "alpha-trigger-opens-alpha", pollTrue(alphaOpen))
	paletteStep(
		t,
		ctx,
		"alpha-trigger-leaves-beta-closed",
		pollTrue(`document.getElementById('scope-beta').open === false`),
	)
	paletteStep(t, ctx, "close-alpha", evalVoid(`document.getElementById('scope-alpha').close()`))

	paletteStep(t, ctx, "beta-trigger", chromedp.Click(betaTrigger, chromedp.NodeVisible))
	paletteStep(t, ctx, "beta-trigger-opens-beta", pollTrue(betaOpen))
	paletteStep(
		t,
		ctx,
		"beta-trigger-leaves-alpha-closed",
		pollTrue(`document.getElementById('scope-alpha').open === false`),
	)
	paletteStep(t, ctx, "close-beta", evalVoid(`document.getElementById('scope-beta').close()`))

	// The documented behaviour of a consumer's own, untargeted trigger.
	paletteStep(t, ctx, "untargeted-trigger", chromedp.Click("#open-any", chromedp.NodeVisible))
	paletteStep(t, ctx, "untargeted-trigger-opens-both", pollTrue(alphaOpen+` && `+betaOpen))
}

func TestCommandPaletteEnterAfterOptionsReplaced(t *testing.T) {
	srv := paletteScopeServer(t)
	defer srv.Close()

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	defer cancelTimeout()

	// A capture-phase recorder on the document sees the click Enter
	// triggers only when it lands on an option that is still in the page.
	paletteStep(t, ctx, "navigate", chromedp.Navigate(srv.URL+"/"))
	paletteStep(t, ctx, "bound", pollTrue(`window.__dsReady === true && window.tcPaletteAttached === true`))
	paletteStep(
		t,
		ctx,
		"arm-recorder",
		evalVoid(`(function(){window.__clicked='';`+
			`document.addEventListener('click',function(e){`+
			`var o=e.target.closest?e.target.closest('[data-tc-palette-item]'):null;`+
			`if(o&&o.isConnected)window.__clicked=o.textContent.trim();},true);return true;})()`),
	)

	const selected = `(document.querySelector('#scope-alpha [data-tc-palette-active="true"]')||{textContent:'none'}).textContent.trim()`

	paletteStep(t, ctx, "open", chromedp.Click(`[data-tc-palette-open="scope-alpha"]`, chromedp.NodeVisible))
	paletteStep(t, ctx, "first-option-selected", pollTrue(selected+` === 'Alpha command'`))

	// The patch replaces the whole list of the open palette, so the selected
	// option node leaves the page with it. It is started from script, as a
	// stream push would arrive: the page around an open modal dialog is
	// inert to clicks.
	paletteStep(t, ctx, "replace", evalVoid(`document.getElementById('replace').click()`))
	paletteStep(t, ctx, "list-replaced", pollTrue(
		`document.querySelector('#scope-alpha [data-tc-palette-item]').textContent.trim() === 'Delta command'`,
	))
	paletteStep(t, ctx, "selection-follows-the-new-list", pollTrue(selected+` === 'Delta command'`))

	paletteStep(t, ctx, "enter", chromedp.SendKeys("#scope-alpha-input", "\r"))
	paletteStep(t, ctx, "enter-activates-the-option-on-screen", pollTrue(`window.__clicked === 'Delta command'`))
	paletteStep(t, ctx, "closed-after-activation", pollTrue(`document.getElementById('scope-alpha').open === false`))
}

// paletteStep runs one browser step and names it in the failure.
func paletteStep(t *testing.T, ctx context.Context, label string, actions ...chromedp.Action[chromedp.Void]) {
	t.Helper()

	if err := chromedp.Do(ctx, actions...); err != nil {
		t.Fatalf("%s: %v; diag=%s", label, err, paletteDiag(ctx, palettePageDiag))
	}
}

func TestCommandPaletteEnterClosesAPaletteOpenedFromItsTrigger(t *testing.T) {
	srv := paletteScopeServer(t)
	defer srv.Close()

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	defer cancelTimeout()

	const (
		alphaTrigger = `[data-tc-palette-open="scope-alpha"]`
		selected     = `(document.querySelector('#scope-alpha [data-tc-palette-active="true"]')||{textContent:'none'}).textContent.trim()`
	)

	paletteStep(t, ctx, "navigate", chromedp.Navigate(srv.URL+"/"))
	paletteStep(t, ctx, "bound", pollTrue(`window.__dsReady === true && window.tcPaletteAttached === true`))
	paletteStep(t, ctx, "open-from-the-trigger", chromedp.Click(alphaTrigger, chromedp.NodeVisible))
	paletteStep(t, ctx, "first-option-selected", pollTrue(selected+` === 'Alpha command'`))

	paletteStep(t, ctx, "enter", chromedp.SendKeys("#scope-alpha-input", "\r"))
	paletteStep(t, ctx, "closed", pollTrue(`document.getElementById('scope-alpha').open === false`))
	paletteStep(
		t,
		ctx,
		"focus-back-on-the-trigger",
		pollTrue(`document.activeElement === document.querySelector('`+alphaTrigger+`')`),
	)

	// Only that one key press is swallowed: the next Enter is the button's
	// own and opens the palette again.
	paletteStep(t, ctx, "enter-on-the-trigger", chromedp.SendKeys(alphaTrigger, "\r"))
	paletteStep(t, ctx, "opens-again", pollTrue(`document.getElementById('scope-alpha').open === true`))
}

// paletteTestHTML renders a command palette for the browser tests: the item
// labels as one group, a trigger button, and the singleton script with
// scriptNonce (empty renders no nonce attribute).
func paletteTestHTML(t *testing.T, id, scriptNonce string, hotkey bool, items ...string) string {
	t.Helper()

	group := display.CommandGroup{Label: "Commands"}
	for _, label := range items {
		group.Items = append(group.Items, display.CommandItem{Label: label})
	}

	props := display.DefaultCommandPaletteProps()
	props.ID = id
	props.Nonce = scriptNonce
	props.Hotkey = hotkey
	props.TriggerLabel = "Commands"
	props.Groups = []display.CommandGroup{group}

	var rendered strings.Builder
	if err := display.CommandPalette(props).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render palette %s: %v", id, err)
	}

	return rendered.String()
}

// paletteTestListbox is the list element of a rendered paletteTestHTML: what
// a patch that replaces a palette's options carries.
func paletteTestListbox(t *testing.T, id string, items ...string) string {
	t.Helper()

	rendered := paletteTestHTML(t, id, "", false, items...)

	start := strings.Index(rendered, `role="listbox"`)
	if start < 0 {
		t.Fatalf("palette %s renders no listbox", id)
	}

	start = strings.LastIndex(rendered[:start], "<div")

	end := strings.Index(rendered, "</dialog>")
	if start < 0 || end < 0 {
		t.Fatalf("palette %s renders no listbox inside its dialog", id)
	}

	return strings.TrimSpace(rendered[start:end])
}

// palettePageDiag is the page state a failed palette step prints.
const palettePageDiag = `JSON.stringify({` +
	`palettes:Array.prototype.map.call(document.querySelectorAll('[data-tc-palette]'),function(d){` +
	`return d.id+':'+String(d.open)+'/'+String((d.querySelector('[data-tc-palette-active="true"]')||{id:'none'}).id);}),` +
	`input:(function(){var i=document.querySelector('[data-tc-palette-input]');` +
	`return i?i.value+'|'+String(i.getAttribute('aria-activedescendant')):'none';})(),` +
	`focus:document.activeElement?document.activeElement.tagName+'#'+document.activeElement.id:'none',` +
	`keys:String(window.__repeatSeen)+'/'+String(window.__enterPresses)+'/'+String(window.__enterClick)})`

// paletteDiag reads the page state a failed palette step is diagnosed by.
// It does not run on the step's own context: that one is usually what
// expired, and a read on an expired context returns nothing.
func paletteDiag(ctx context.Context, expression string) string {
	diagCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()

	var diag string

	if err := chromedp.Do(diagCtx, evalExprInto(expression, &diag)); err != nil {
		return "unreadable (" + err.Error() + ")"
	}

	return diag
}

// palettePatch is the SSE response of a patch route: elements, in mode, for
// the selector.
type palettePatch struct {
	Elements string
	Mode     string
	Selector string
}

// palettePatchRoute serves one patch at a path.
type palettePatchRoute struct {
	Path  string
	Patch palettePatch
}

// newPaletteServer serves a page whose body is body, with the Datastar
// runtime, the compiled CSS, and one SSE endpoint per route.
func newPaletteServer(t *testing.T, body string, routes []palettePatchRoute) *httptest.Server {
	t.Helper()

	css, err := loadCSS()
	if err != nil {
		t.Fatalf("load compiled CSS: %v", err)
	}

	page := `<!doctype html><html lang="en"><head><meta charset="utf-8">` +
		`<script>window.__dsReady=false;` +
		`document.addEventListener('datastar-ready',function(){window.__dsReady=true;},{once:true});</script>` +
		`<link rel="stylesheet" href="/app.css">` +
		`<script type="module" src="/datastar.js"></script></head><body>` + body + `</body></html>`

	mux := http.NewServeMux()

	mux.HandleFunc("/datastar.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(static.Bytes())
	})

	mux.HandleFunc("/app.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write(css)
	})

	for _, route := range routes {
		mux.HandleFunc(route.Path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")

			writeSSEPatch(w, route.Patch.Selector, route.Patch.Mode, route.Patch.Elements)

			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, page)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

// paletteScopeServer serves a page with two palettes, a consumer's own
// untargeted trigger, and a button whose patch replaces the list of the
// first palette while it is open.
func paletteScopeServer(t *testing.T) *httptest.Server {
	t.Helper()

	return newPaletteServer(
		t,
		paletteTestHTML(t, "scope-alpha", "", false, "Alpha command", "Beta command", "Gamma command")+
			paletteTestHTML(t, "scope-beta", "", false, "Zeta command", "Eta command")+
			`<button id="open-any" type="button" data-tc-palette-open>any</button>`+
			`<button id="replace" type="button" data-on:click="@get('/api/replace')">replace</button>`,
		// "replace" swaps the element without morphing it: every option node
		// of the open palette leaves the page.
		[]palettePatchRoute{{Path: "/api/replace", Patch: palettePatch{
			Elements: paletteTestListbox(t, "scope-alpha", "Delta command", "Epsilon command"),
			Mode:     "replace",
			Selector: "#scope-alpha [role=listbox]",
		}}},
	)
}
