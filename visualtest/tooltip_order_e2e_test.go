package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/display"
)

// TestNestedTooltipArrivalKeepsPageLoadOrder proves that the tooltip
// rebinder gives an arrived subtree the descriptions a page load would.
// A tooltip wrapper copies aria-describedby to its FIRST focusable descendant
// and only when that descendant has no description yet, so with nested
// tooltips the processing order decides which wrapper describes a button
// shared by both. At page load the outer wrapper comes first. When the inner
// wrapper arrives later, in front of the outer trigger, the rebinder must
// process the surrounding wrapper before the arrived one, or the button gets
// the inner description where a page load gives it the outer one. The page
// carries the same nesting twice: one pair present at page load as the
// reference, and one whose inner wrapper arrives after the script ran
// (PR #130 review).
func TestNestedTooltipArrivalKeepsPageLoadOrder(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if err := nestedTooltipOrderPage().Render(r.Context(), w); err != nil {
			t.Errorf("render nested tooltip page: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	step := func(label string, actions ...chromedp.Action[chromedp.Void]) {
		t.Helper()

		if err := chromedp.Do(ctx, actions...); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}

	fast := chromedp.WithPollingTimeout(10 * time.Second)

	step("navigate", chromedp.Navigate(srv.URL+"/"))
	step("script-bound", pollTrue(`window.tcTooltipAriaAttached === true`, fast))

	// The reference: the same nesting, present when the script first ran.
	step(
		"page-load-reference",
		pollTrue(
			`document.getElementById('static-save').getAttribute('aria-describedby') === 'static-outer-tip'`,
			fast,
		),
	)
	step(
		"late-outer-trigger-described",
		pollTrue(`document.getElementById('late-cancel').getAttribute('aria-describedby') === 'late-outer-tip'`, fast),
	)

	// The arrival: the inner wrapper lands inside the outer one, in front of
	// the outer trigger.
	step(
		"insert-inner",
		evalVoid(`document.getElementById('late-outer').insertBefore(`+
			`document.getElementById('late-inner-tpl').content.cloneNode(true),`+
			`document.getElementById('late-cancel'))`),
	)
	step(
		"arrived-button-gets-the-outer-description",
		pollTrue(
			`(function(){var b=document.getElementById('late-save');return !!b && b.getAttribute('aria-describedby')==='late-outer-tip';})()`,
			chromedp.WithPollingTimeout(3*time.Second),
		),
	)
}

// nestedTooltipOrderPage writes two nested-tooltip pairs with the library's
// tooltip markup (wrapper, bubble, then the trigger) and one real Tooltip,
// whose script is the singleton under test.
func nestedTooltipOrderPage() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(
			w,
			`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Nested tooltip order</title></head><body>`+
				`<div id="static-outer" data-tc-tooltip aria-describedby="static-outer-tip">`+
				`<div id="static-outer-tip" role="tooltip">Outer</div>`+
				`<div id="static-inner" data-tc-tooltip aria-describedby="static-inner-tip">`+
				`<div id="static-inner-tip" role="tooltip">Inner</div>`+
				`<button type="button" id="static-save">Save</button></div>`+
				`<button type="button" id="static-cancel">Cancel</button></div>`+
				`<div id="late-outer" data-tc-tooltip aria-describedby="late-outer-tip">`+
				`<div id="late-outer-tip" role="tooltip">Outer</div>`+
				`<button type="button" id="late-cancel">Cancel</button></div>`+
				`<template id="late-inner-tpl">`+
				`<div id="late-inner" data-tc-tooltip aria-describedby="late-inner-tip">`+
				`<div id="late-inner-tip" role="tooltip">Inner</div>`+
				`<button type="button" id="late-save">Save</button></div></template>`,
		)
		if err != nil {
			return err
		}

		props := display.DefaultTooltipProps()
		props.ID = "host-tip"
		props.Nonce = "nested-tooltip-nonce"
		props.Text = "Host tip"

		trigger := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, `<button type="button" id="host-tip-trigger">Host</button>`)

			return err
		})

		if err := display.Tooltip(props).Render(templ.WithChildren(ctx, trigger), w); err != nil {
			return err
		}

		_, err = io.WriteString(w, `</body></html>`)

		return err
	})
}
