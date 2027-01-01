package visualtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/forms"
	"github.com/larsartmann/templ-components/layout"
)

// inputOTPE2EPage renders a grouped numeric code input and an alphanumeric
// recovery-code input on one page, so the singleton script, auto-advance,
// paste distribution, navigation and the hidden value mirror are all proven
// in a real browser session.
func inputOTPE2EPage() templ.Component {
	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		code := forms.InputOTPProps{
			Nonce: "e2e-nonce", ID: "e2e-otp", Name: "code",
			Label: "Verification code", Length: 6, GroupSize: 3, Value: "12",
		}
		if err := forms.InputOTP(code).Render(ctx, w); err != nil {
			return err
		}

		recovery := forms.InputOTPProps{
			Nonce: "e2e-nonce", ID: "e2e-otp-alpha", Name: "recovery",
			Label: "Recovery code", Length: 4, Alphanumeric: true,
		}

		return forms.InputOTP(recovery).Render(ctx, w)
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(layout.DefaultPageProps()).Render(templ.WithChildren(ctx, body), w)
	})
}

func inputOTPE2EServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = inputOTPE2EPage().Render(r.Context(), w)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

func dispatchInputOTPKey(selector, key string) string {
	return "(function(){" +
		"var e=new KeyboardEvent('keydown',{key:'" + key + "',bubbles:true,cancelable:true});" +
		"document.querySelector('" + selector + "').dispatchEvent(e);})()"
}

// TestInputOTPE2EBehaviour proves the InputOTP client contract in a real
// browser: the script moves the field name onto the hidden mirror and drops
// it from the slots, typing auto-advances, a paste distributes across slots,
// Backspace clears backwards, arrows follow the subtree's direction, and the
// sanitizer enforces numeric vs alphanumeric mode. Serial — shared browser
// allocator.
func TestInputOTPE2EBehaviour(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := inputOTPE2EServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitReady("body"),
		pollTrue(
			`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-value]').hasAttribute('name')`,
			pollFast()...,
		),
	); err != nil {
		t.Fatalf("visualtest[otp]: navigate + bind: %v", err)
	}

	t.Run("hidden mirror owns the field name", func(t *testing.T) {
		var state struct {
			HiddenName  string `json:"hiddenName"`
			HiddenValue string `json:"hiddenValue"`
			SlotNames   int    `json:"slotNames"`
		}

		expr := `(function(){` +
			`var c=document.querySelector('[data-tc-otp="e2e-otp"]');` +
			`var h=c.querySelector('[data-tc-otp-value]');` +
			`return {hiddenName:h.getAttribute('name')||'',hiddenValue:h.value,` +
			`slotNames:c.querySelectorAll('[data-tc-otp-slot][name]').length};})()`

		if err := chromedp.Do(ctx, evalExprInto(expr, &state)); err != nil {
			t.Fatalf("visualtest[otp]: read mirror state: %v", err)
		}

		if state.HiddenName != "code" || state.HiddenValue != "12" || state.SlotNames != 0 {
			t.Fatalf(
				"visualtest[otp]: mirror state %+v, want name=code value=12 and zero named slots",
				state,
			)
		}
	})

	t.Run("typing auto-advances and mirrors", func(t *testing.T) {
		if err := chromedp.Do(ctx,
			chromedp.SendKeys("#e2e-otp-2", "3456"),
			pollTrue(
				`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-value]').value==='123456'`,
				pollFast()...,
			),
		); err != nil {
			t.Fatalf("visualtest[otp]: typing auto-advance: %v", err)
		}
	})

	t.Run("paste distributes across slots", func(t *testing.T) {
		paste := `(function(){` +
			`var dt=new DataTransfer();dt.setData('text/plain','987654');` +
			`var e=new ClipboardEvent('paste',{bubbles:true,cancelable:true,clipboardData:dt});` +
			`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-slot="0"]').dispatchEvent(e);})()`

		if err := chromedp.Do(ctx,
			evalVoid(paste),
			pollTrue(
				`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-value]').value==='987654'`,
				pollFast()...,
			),
		); err != nil {
			t.Fatalf("visualtest[otp]: paste distribution: %v", err)
		}
	})

	t.Run("backspace clears backwards and arrows navigate", func(t *testing.T) {
		last := `[data-tc-otp="e2e-otp"] [data-tc-otp-slot="5"]`

		if err := chromedp.Do(ctx,
			evalVoid(dispatchInputOTPKey(last, "Backspace")),
			pollTrue(
				`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-value]').value==='98765'`,
				pollFast()...,
			),
			evalVoid(dispatchInputOTPKey(last, "Backspace")),
			pollTrue(
				`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-value]').value==='9876'`,
				pollFast()...,
			),
			pollTrue(
				`document.activeElement.id==='e2e-otp-4'`,
				pollFast()...,
			),
			evalVoid(dispatchInputOTPKey("#e2e-otp-4", "ArrowLeft")),
			pollTrue(`document.activeElement.id==='e2e-otp-3'`, pollFast()...),
		); err != nil {
			t.Fatalf("visualtest[otp]: backspace + arrows: %v", err)
		}
	})

	t.Run("arrows follow the subtree direction", func(t *testing.T) {
		if err := chromedp.Do(ctx,
			evalVoid(`document.querySelector('[data-tc-otp="e2e-otp"]').setAttribute('dir','rtl');`),
			evalVoid(dispatchInputOTPKey("#e2e-otp-3", "ArrowLeft")),
			pollTrue(`document.activeElement.id==='e2e-otp-4'`, pollFast()...),
			evalVoid(dispatchInputOTPKey("#e2e-otp-4", "ArrowRight")),
			pollTrue(`document.activeElement.id==='e2e-otp-3'`, pollFast()...),
		); err != nil {
			t.Fatalf("visualtest[otp]: RTL arrows: %v", err)
		}
	})

	t.Run("sanitizer enforces numeric and alphanumeric modes", func(t *testing.T) {
		numeric := `(function(){` +
			`var s=document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-slot="0"]');` +
			`s.value='x7';s.dispatchEvent(new Event('input',{bubbles:true}));})()`
		alpha := `(function(){` +
			`var s=document.querySelector('[data-tc-otp="e2e-otp-alpha"] [data-tc-otp-slot="0"]');` +
			`s.value='a!';s.dispatchEvent(new Event('input',{bubbles:true}));})()`

		if err := chromedp.Do(ctx,
			evalVoid(numeric),
			pollTrue(
				`document.querySelector('[data-tc-otp="e2e-otp"] [data-tc-otp-value]').value==='7876'`,
				pollFast()...,
			),
			evalVoid(alpha),
			pollTrue(
				`document.querySelector('[data-tc-otp="e2e-otp-alpha"] [data-tc-otp-value]').value==='a'`,
				pollFast()...,
			),
		); err != nil {
			t.Fatalf("visualtest[otp]: sanitizer modes: %v", err)
		}
	})
}
