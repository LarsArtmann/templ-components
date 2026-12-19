package visualtest

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// TestCommandPaletteStaysHonestUnderPatches drives the command palette
// through patches that change it while it is on screen or take parts of it
// away, one browser tab per case. Each case closes one finding of the PR
// #131 review (round 6); its steps are the user's, and the step that pins
// the fix carries the finding's name.
func TestCommandPaletteStaysHonestUnderPatches(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := palettePatchServer(t)
	defer srv.Close()

	for _, tc := range []struct {
		name  string
		steps func(t *testing.T, ctx context.Context)
	}{
		{name: "an option appended inside a hidden group is not selectable", steps: appendedInHiddenGroup},
		{name: "the trigger of a removed palette opens nothing", steps: removedPalette},
		{name: "a replaced input keeps the active descendant", steps: replacedInput},
		{name: "a removal-only patch moves the selection", steps: removedOption},
		{name: "a held Enter does not reopen the palette", steps: heldEnterStaysClosed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := newTab(t)
			defer cancel()

			ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
			defer cancelTimeout()

			paletteStep(t, ctx, "navigate", chromedp.Navigate(srv.URL+"/"))
			paletteStep(t, ctx, "bound", pollTrue(`window.__dsReady === true && window.tcPaletteAttached === true`))
			tc.steps(t, ctx)
		})
	}
}

const (
	paletteAlphaOpen  = `document.getElementById('scope-alpha').open`
	paletteActive     = `(document.querySelector('#scope-alpha [data-tc-palette-active="true"]')||{id:'none'}).id`
	paletteDescendant = `String((document.querySelector('#scope-alpha [data-tc-palette-input]')||` +
		`{getAttribute:function(){return null;}}).getAttribute('aria-activedescendant'))`

	armPaletteClickRecorderJS = `(function(){window.__enterClick='';window.__xSeen=false;` +
		`document.addEventListener('click',function(e){` +
		`if(e.target.closest&&e.target.closest('#scope-alpha [data-tc-palette-item]'))window.__enterClick=e.target.id;` +
		`},true);` +
		`document.addEventListener('keydown',function(e){if(e.key==='x')window.__xSeen=true;},true);return true;})()`

	armPaletteKeyRecorderJS = `(function(){window.__enterPresses=0;window.__repeatSeen=false;` +
		`if(!window.__keyRecorders){window.__keyRecorders=true;` +
		`document.addEventListener('keypress',function(e){if(e.key==='Enter')window.__enterPresses++;},true);` +
		`document.addEventListener('keydown',function(e){if(e.key==='Enter'&&e.repeat)window.__repeatSeen=true;},true);}` +
		`return true;})()`
)

// appendedInHiddenGroup: typing hides the whole group, a patch appends an
// option to that hidden group, and Enter must not click it. The old
// options() read the option's own flag alone, so the invisible option became
// the selection. The key sent after the Enter is the completion signal: the
// page processed a later key, so a click would have been recorded.
func appendedInHiddenGroup(t *testing.T, ctx context.Context) {
	t.Helper()

	openAlpha(t, ctx)
	paletteStep(t, ctx, "type", chromedp.SendKeys("#scope-alpha-input", "zzz"))
	paletteStep(t, ctx, "group-hidden", pollTrue(
		`document.querySelector('#scope-alpha [data-tc-palette-group]').getAttribute('data-tc-palette-hidden')==='true'`,
	))
	paletteStep(t, ctx, "arm-click-recorder", evalVoid(armPaletteClickRecorderJS))
	paletteStep(t, ctx, "append", patchButton("append-hidden"))
	paletteStep(t, ctx, "appended-off-screen", pollTrue(
		`(function(){var o=document.getElementById('scope-alpha-appended');return !!o&&o.getClientRects().length===0;})()`,
	))
	paletteStep(t, ctx, "enter", chromedp.SendKeys("#scope-alpha-input", "\r"))

	// The key after the Enter is the completion signal: the page processed a
	// later key, so a click would have been recorded by then. It goes to
	// whatever has the focus, so it needs no open palette.
	paletteStep(t, ctx, "key-after-enter", chromedp.KeyEvent("x"))
	paletteStep(t, ctx, "enter-clicks-nothing",
		pollTrue(`window.__xSeen===true&&window.__enterClick===''&&`+paletteAlphaOpen+`===true`))
}

// removedPalette: the patch removes the second palette. Its built-in
// trigger stays on the page and must open nothing; the old handler found no
// palette for the trigger's id, fell through to the untargeted broadcast
// and opened every other bound palette.
func removedPalette(t *testing.T, ctx context.Context) {
	t.Helper()

	paletteStep(t, ctx, "remove", patchButton("remove-beta"))
	paletteStep(t, ctx, "palette-gone", pollTrue(`!document.getElementById('scope-beta')`))
	paletteStep(
		t,
		ctx,
		"click-its-trigger",
		chromedp.Click(`[data-tc-palette-open="scope-beta"]`, chromedp.NodeVisible),
	)
	paletteStep(t, ctx, "trigger-opens-nothing", pollTrue(`document.querySelectorAll('dialog[open]').length===0`))
	paletteStep(t, ctx, "trigger-keeps-the-focus", pollTrue(
		`document.activeElement===document.querySelector('[data-tc-palette-open="scope-beta"]')`,
	))
}

// replacedInput: the patch swaps the input of the open palette for a new
// element. The new input must carry the palette's active descendant (the
// old code left it without one until the next arrow key), and the arrows
// must keep moving the selection.
func replacedInput(t *testing.T, ctx context.Context) {
	t.Helper()

	openAlpha(t, ctx)
	paletteStep(
		t,
		ctx,
		"mark-the-old-input",
		evalVoid(
			`(function(){document.getElementById('scope-alpha-input').setAttribute('data-e2e-old','');return true;})()`,
		),
	)
	paletteStep(t, ctx, "replace", patchButton("replace-input"))
	paletteStep(t, ctx, "input-replaced", pollTrue(
		`!document.querySelector('[data-e2e-old]')&&!!document.querySelector('#scope-alpha [data-tc-palette-input]')`,
	))
	paletteStep(t, ctx, "replaced-input-keeps-the-active-descendant",
		pollTrue(paletteDescendant+`==='scope-alpha-item-0'`))
	paletteStep(t, ctx, "arrow-down", evalVoid(dispatchKeyJS("#scope-alpha-input", "ArrowDown", false, false)))
	paletteStep(t, ctx, "arrows-still-move", pollTrue(paletteActive+`==='scope-alpha-item-1'`))
}

// removedOption: the patch removes the selected option and adds nothing,
// so the arrival rebinder never runs for it. The selection must still move
// to an option that is on screen; the old code left the input pointing at
// the option that left.
func removedOption(t *testing.T, ctx context.Context) {
	t.Helper()

	openAlpha(t, ctx)
	paletteStep(t, ctx, "remove", patchButton("remove-selected"))
	paletteStep(t, ctx, "option-gone", pollTrue(`!document.getElementById('scope-alpha-item-0')`))
	paletteStep(t, ctx, "removal-moves-the-selection",
		pollTrue(paletteActive+`==='scope-alpha-item-1'&&`+paletteDescendant+`==='scope-alpha-item-1'`))
}

// heldEnterStaysClosed: Enter on an option closes the palette and gives
// the trigger the focus back; the rest of that key press is swallowed, or
// it would click the trigger. What repeats while the key is held must stay
// swallowed too: the old end listener stopped the swallow on the first
// auto-repeat key down, and the key press after that clicked the trigger.
// Measured in this harness (Chromium, DevTools key events): the palette
// cancels the first key down, and a canceled key down delivers no key
// press; a repeat of the held key delivers a key down, a key press and a
// click on the focused button. The repeat's key press is therefore the
// first one the recorder counts, and it is the one that must stay
// swallowed. A key up of ANOTHER key must not end the swallow either:
// Shift let go after a Shift+Enter, with Enter still down, used to end it.
func heldEnterStaysClosed(t *testing.T, ctx context.Context) {
	t.Helper()

	openAlpha(t, ctx)
	paletteStep(t, ctx, "arm-key-recorders", evalVoid(armPaletteKeyRecorderJS))
	paletteStep(t, ctx, "enter-down", enterKeyEvent(input.DispatchKeyEventTypeKeyDown, false))
	paletteStep(t, ctx, "closed-and-focus-back-on-the-trigger", pollTrue(
		paletteAlphaOpen+`===false&&`+
			`document.activeElement===document.querySelector('[data-tc-palette-open="scope-alpha"]')`,
	))
	paletteStep(t, ctx, "enter-repeat", enterKeyEvent(input.DispatchKeyEventTypeKeyDown, true))
	paletteStep(t, ctx, "repeat-delivered", pollTrue(`window.__repeatSeen===true&&window.__enterPresses===1`))
	paletteStep(t, ctx, "held-enter-keeps-it-closed", pollTrue(paletteAlphaOpen+`===false`))
	paletteStep(t, ctx, "enter-up", enterKeyEvent(input.DispatchKeyEventTypeKeyUp, false))

	openAlpha(t, ctx)
	paletteStep(t, ctx, "arm-key-recorders-again", evalVoid(armPaletteKeyRecorderJS))
	paletteStep(t, ctx, "shift-down", shiftKeyEvent(input.DispatchKeyEventTypeRawKeyDown))
	paletteStep(t, ctx, "shift-enter-down", enterKeyEvent(input.DispatchKeyEventTypeKeyDown, false))
	paletteStep(t, ctx, "closed-by-shift-enter", pollTrue(paletteAlphaOpen+`===false`))
	paletteStep(t, ctx, "shift-up", shiftKeyEvent(input.DispatchKeyEventTypeKeyUp))
	paletteStep(t, ctx, "enter-repeat-after-shift", enterKeyEvent(input.DispatchKeyEventTypeKeyDown, true))
	paletteStep(
		t,
		ctx,
		"repeat-after-shift-delivered",
		pollTrue(`window.__repeatSeen===true&&window.__enterPresses===1`),
	)
	paletteStep(t, ctx, "released-modifier-keeps-it-closed", pollTrue(paletteAlphaOpen+`===false`))
	paletteStep(t, ctx, "enter-up-after-shift", enterKeyEvent(input.DispatchKeyEventTypeKeyUp, false))
}

// openAlpha opens the first palette from its trigger and waits for its
// first option to be the selected one.
func openAlpha(t *testing.T, ctx context.Context) {
	t.Helper()

	paletteStep(
		t,
		ctx,
		"open-from-the-trigger",
		chromedp.Click(`[data-tc-palette-open="scope-alpha"]`, chromedp.NodeVisible),
	)
	paletteStep(t, ctx, "first-option-selected", pollTrue(paletteActive+` === 'scope-alpha-item-0'`))
}

// patchButton fires the Datastar click action of a page button. The open
// palette is a modal dialog, which makes the page's buttons inert to a real
// click; a dispatched event still reaches the button's own listener.
func patchButton(id string) chromedp.Action[chromedp.Void] {
	return evalVoid(`(function(){var b=document.getElementById('` + id + `');` +
		`b.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true}));return true;})()`)
}

// enterKeyEvent is one event of the Enter key as a held key produces it: a
// key down, an auto-repeat of that down, or the key up. Both downs carry
// text, so each delivers a key press with the key down, the way a real key
// does.
func enterKeyEvent(typ input.DispatchKeyEventType, autoRepeat bool) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		params := input.DispatchKeyEventParams{
			Type:                  typ,
			Key:                   "Enter",
			Code:                  "Enter",
			WindowsVirtualKeyCode: 13,
			NativeVirtualKeyCode:  13,
			AutoRepeat:            &autoRepeat,
		}

		if typ != input.DispatchKeyEventTypeKeyUp {
			params.Text, params.UnmodifiedText = "\r", "\r"
		}

		_, err := cdp.Call(ctx, target, input.DispatchKeyEvent, params)

		return err
	})
}

// palettePatchServer serves the two-palette page of the scope tests and
// four buttons: one appends an option to the group of the first palette,
// one replaces that palette's input, one removes its selected option, one
// removes the second palette.
func palettePatchServer(t *testing.T) *httptest.Server {
	t.Helper()

	return newPaletteServer(
		t,
		paletteTestHTML(t, "scope-alpha", "", false, "Alpha command", "Beta command", "Gamma command")+
			paletteTestHTML(t, "scope-beta", "", false, "Zeta command", "Eta command")+
			`<button id="append-hidden" type="button" data-on:click="@get('/api/append')">append</button>`+
			`<button id="replace-input" type="button" data-on:click="@get('/api/replace-input')">replace</button>`+
			`<button id="remove-selected" type="button" data-on:click="@get('/api/remove-selected')">remove</button>`+
			`<button id="remove-beta" type="button" data-on:click="@get('/api/remove-beta')">remove</button>`,
		[]palettePatchRoute{
			{Path: "/api/append", Patch: palettePatch{
				Elements: paletteTestOption(t, "scope-alpha", "scope-alpha-appended"),
				Mode:     "append",
				Selector: "#scope-alpha [data-tc-palette-group]",
			}},
			{Path: "/api/replace-input", Patch: palettePatch{
				Elements: paletteTestInput(t, "scope-alpha"),
				Mode:     "replace",
				Selector: "#scope-alpha [data-tc-palette-input]",
			}},
			{Path: "/api/remove-selected", Patch: palettePatch{
				Elements: "",
				Mode:     "remove",
				Selector: "#scope-alpha-item-0",
			}},
			{Path: "/api/remove-beta", Patch: palettePatch{
				Elements: "",
				Mode:     "remove",
				Selector: "#scope-beta",
			}},
		},
	)
}

// paletteTestOption returns the markup of the first option of a rendered
// test palette, under another id.
func paletteTestOption(t *testing.T, paletteID, optionID string) string {
	t.Helper()

	rendered := paletteTestHTML(t, paletteID, "", false, "Appended command")

	at := strings.Index(rendered, `role="option"`)
	if at < 0 {
		t.Fatalf("palette %s renders no option", paletteID)
	}

	start := strings.LastIndex(rendered[:at], "<")
	tag := rendered[start+1 : start+1+strings.IndexAny(rendered[start+1:], " >")]

	end := strings.Index(rendered[at:], "</"+tag+">")
	if start < 0 || end < 0 {
		t.Fatalf("palette %s renders no whole <%s> option", paletteID, tag)
	}

	option := rendered[start : at+end+len(tag)+3]

	return strings.Replace(option, `id="`+paletteID+`-item-0"`, `id="`+optionID+`"`, 1)
}

// paletteTestInput returns the markup of the input of a rendered test
// palette.
func paletteTestInput(t *testing.T, paletteID string) string {
	t.Helper()

	rendered := paletteTestHTML(t, paletteID, "", false, "Alpha command")

	start := strings.Index(rendered, "<input")
	if start < 0 {
		t.Fatalf("palette %s renders no input", paletteID)
	}

	end := strings.Index(rendered[start:], ">")

	return rendered[start : start+end+1]
}
