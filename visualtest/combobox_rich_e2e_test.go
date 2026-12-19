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
	"github.com/larsartmann/templ-components/icons"
	"github.com/larsartmann/templ-components/layout"
)

// comboboxRichE2EPage renders the rich Combobox: groups, media, descriptions,
// badges and an empty state, exercised by TestComboboxRichE2E.
func comboboxRichE2EPage() templ.Component {
	body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rich := forms.Combobox(forms.ComboboxProps{
			Nonce:       "e2e-nonce",
			ID:          "e2e-rich-combo",
			Name:        "entity",
			Label:       "Entity",
			Placeholder: "Search people or companies...",
			Required:    true,
			EmptyText:   "Nothing matches",
			Value:       "ada",
			Groups: []forms.ComboboxGroup{
				{Label: "People", Options: []forms.ComboboxOption{
					{
						Value:       "ada",
						Label:       "Ada Lovelace",
						Description: "ada@example.com",
						Initials:    "AL",
						Badge:       "person",
					},
					{
						Value:       "grace",
						Label:       "Grace Hopper",
						Description: "grace@example.com",
						Initials:    "GH",
						Badge:       "person",
					},
				}},
				{Label: "Companies", Options: []forms.ComboboxOption{
					{
						Value:       "acme",
						Label:       "Acme GmbH",
						Description: "acme.example",
						Icon:        icons.BuildingOffice2,
						Badge:       "company",
					},
				}},
			},
		})
		if err := rich.Render(ctx, w); err != nil {
			return err
		}

		return forms.Combobox(forms.ComboboxProps{
			Nonce:       "e2e-nonce",
			ID:          "e2e-rich-combo-required",
			Name:        "required_entity",
			Label:       "Required entity",
			Placeholder: "Pick one...",
			Required:    true,
			Options: []forms.ComboboxOption{
				{Value: "ada", Label: "Ada Lovelace"},
			},
		}).Render(ctx, w)
	})

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Base(layout.DefaultPageProps()).Render(templ.WithChildren(ctx, body), w)
	})
}

func comboboxRichE2EServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = comboboxRichE2EPage().Render(r.Context(), w)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

func TestComboboxRichE2E(t *testing.T) {
	if !browserConfigured() {
		t.Skip("no browser (set CHROMEDP_CHROME_PATH)")
	}

	srv := comboboxRichE2EServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		chromedp.WaitReady("body"),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: navigate: %v", err)
	}

	input := `[data-combobox-input="e2e-rich-combo"]`
	list := `[data-combobox-list="e2e-rich-combo"]`
	hidden := `[data-combobox-value="e2e-rich-combo"]`

	if err := chromedp.Do(ctx,
		pollTrue(`window.tcComboboxAttached===true`, pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: script flag: %v", err)
	}

	if err := chromedp.Do(ctx,
		evalVoid(`(function(){var f=document.querySelector('`+input+`');`+
			`f.focus();`+
			`f.dispatchEvent(new FocusEvent('focus'));`+
			`f.dispatchEvent(new FocusEvent('focusin',{bubbles:true}));})()`),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: focus call: %v", err)
	}

	if err := chromedp.Do(ctx,
		pollTrue(`document.activeElement===document.querySelector('`+input+`')`, pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: focus active element: %v", err)
	}

	if err := chromedp.Do(ctx,
		pollTrue(`document.querySelector('`+input+`').getAttribute('aria-expanded')==='true'`, pollFast()...),
		pollTrue(`!document.querySelector('`+list+`').classList.contains('hidden')`, pollFast()...),
		pollTrue(`document.querySelector('`+input+`').value==='Ada Lovelace'`, pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: focus opens with selected label: %v", err)
	}

	// Typing filters across label/description/keywords and hides empty groups.
	if err := chromedp.Do(
		ctx,
		chromedp.SetValue(input, "grace"),
		pollTrue(
			`document.querySelector('`+list+` [data-combobox-option="grace"]').style.display!=='none'`,
			pollFast()...),
		pollTrue(
			`document.querySelector('`+list+` [data-combobox-option="ada"]').style.display==='none'`,
			pollFast()...),
		pollTrue(
			`Array.from(document.querySelectorAll('`+list+` [data-combobox-group]'))[1].style.display==='none'`,
			pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: filter hides non-matches and empty group: %v", err)
	}

	// No match shows the empty state and keeps the list open.
	if err := chromedp.Do(
		ctx,
		chromedp.SetValue(input, "zzz"),
		pollTrue(
			`!document.querySelector('`+list+` [data-combobox-empty]').classList.contains('hidden')`,
			pollFast()...),
		pollTrue(`!document.querySelector('`+list+`').classList.contains('hidden')`, pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: empty state: %v", err)
	}

	// A single visible match is picked by Enter; the visual, check and hidden
	// value update together.
	if err := chromedp.Do(
		ctx,
		chromedp.SetValue(input, "acme"),
		evalVoid(dispatchKeyJS(input, "Enter", false, false)),
		pollTrue(`document.querySelector('`+hidden+`').value==='acme'`, pollFast()...),
		pollTrue(`document.querySelector('`+input+`').value==='Acme GmbH'`, pollFast()...),
		pollTrue(`document.querySelector('`+list+`').classList.contains('hidden')`, pollFast()...),
		pollTrue(
			`!document.querySelector('`+list+` [data-combobox-option="acme"] [data-combobox-check]').classList.contains('hidden')`,
			pollFast()...),
		pollTrue(
			`document.querySelector('[data-combobox-visual="e2e-rich-combo"]').querySelector('svg')!==null`,
			pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: Enter selects single match and updates visuals: %v", err)
	}

	// ArrowDown navigates visible enabled options and Enter commits the active
	// one; Escape restores the committed label after typing.
	if err := chromedp.Do(
		ctx,
		chromedp.SetValue(input, ""),
		evalVoid(dispatchKeyJS(input, "ArrowDown", false, false)),
		pollTrue(`document.querySelector('`+list+` [data-selected="true"]')!==null`, pollFast()...),
		evalVoid(dispatchKeyJS(input, "Enter", false, false)),
		pollTrue(`document.querySelector('`+hidden+`').value==='ada'`, pollFast()...),
		pollTrue(`document.querySelector('`+input+`').value==='Ada Lovelace'`, pollFast()...),
		pollTrue(
			`document.querySelector('[data-combobox-visual="e2e-rich-combo"]').textContent.indexOf('AL')!==-1`,
			pollFast()...),
		chromedp.SetValue(input, "gra"),
		evalVoid(dispatchKeyJS(input, "Escape", false, false)),
		pollTrue(`document.querySelector('`+input+`').value==='Ada Lovelace'`, pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: keyboard selection and Escape restore: %v", err)
	}

	// A typed query without a choice on a required field blocks submission via
	// the input's custom validity message.
	requiredInput := `[data-combobox-input="e2e-rich-combo-required"]`
	if err := chromedp.Do(
		ctx,
		chromedp.SetValue(requiredInput, "nomatch"),
		pollTrue(
			`document.querySelector('`+requiredInput+`').validationMessage==='Choose an option from the list.'`,
			pollFast()...),
	); err != nil {
		t.Fatalf("visualtest[rich-combo]: required validity: %v", err)
	}
}
