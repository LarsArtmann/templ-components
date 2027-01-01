package integration

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/charts/echarts"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/errorpage"
	"github.com/larsartmann/templ-components/feedback"
	"github.com/larsartmann/templ-components/forms"
	"github.com/larsartmann/templ-components/htmx"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils"
)

// TestAllInlineScriptsHaveNonce renders every component that uses inline scripts
// and asserts that every <script> tag contains the nonce attribute. This prevents
// CSP regressions where a new or refactored component forgets the nonce.
// Cross-links: the omit-empty twin is TestNoEmptyNonceAttribute (same
// package); the demo-page sweeps (never `nonce=""`, every nonce =
// demoNonceConst) live in examples/demo/nonce_sweep_test.go.
func TestAllInlineScriptsHaveNonce(t *testing.T) {
	t.Parallel()

	const testNonce = "test-csp-nonce-12345"

	// Each entry renders a component that emits at least one inline <script>.
	renderings := []struct {
		name string
		html string
	}{
		{"DatastarSDKScript", utils.Render(t, datastar.SDKScript(datastar.SDKScriptProps{
			Nonce: testNonce,
		}))},
		{"DatastarSDKScriptSelfHost", utils.Render(t, datastar.SDKScript(datastar.SDKScriptProps{
			Src:   datastar.SelfHost,
			Nonce: testNonce,
		}))},
		{"Accordion", utils.Render(t, display.Accordion(display.AccordionProps{
			Nonce: testNonce,
			Items: []display.AccordionItem{{ID: "a1", Title: "A"}},
		}))},
		{"Modal", utils.Render(t, display.Modal(display.ModalProps{
			ID: "m1", Nonce: testNonce,
			Title: "Test",
		}))},
		{"Drawer", utils.Render(t, display.Drawer(display.DrawerProps{
			ID: "dr1", Nonce: testNonce,
			Title: "Test",
		}))},
		{"Carousel", utils.Render(t, display.Carousel(display.CarouselProps{
			Nonce:  testNonce,
			Slides: []display.CarouselSlide{{Content: templ.Raw("<div>s1</div>")}},
		}))},
		{"Lightbox", utils.Render(t, display.Lightbox(display.LightboxProps{
			Nonce:  testNonce,
			Images: []display.LightboxImage{{Src: "/a.png", Alt: "a"}},
		}))},
		{"Dropdown", utils.Render(t, display.Dropdown(display.DropdownProps{
			ID: "dd", Nonce: testNonce,
			Label: "Menu",
			Items: []display.DropdownItem{{Text: "X", Href: "/x"}},
		}))},
		{"ContextMenu", utils.Render(t, display.ContextMenu(display.ContextMenuProps{
			ID: "cm", Nonce: testNonce,
			Items: []display.ContextMenuItem{{Text: "Edit", Href: "/edit"}},
		}))},
		{"Tabs", utils.Render(t, display.Tabs(display.TabsProps{
			Nonce:      testNonce,
			Tabs:       []display.Tab{{ID: "t1", Label: "Tab1"}},
			ClientSide: true,
		}))},
		{"Alert", utils.Render(t, feedback.Alert(feedback.AlertProps{
			Nonce: testNonce,
			Type:  feedback.FeedbackInfo,
			Title: "Info",
		}))},
		{"Toast", utils.Render(t, feedback.Toast(feedback.ToastProps{
			Nonce:   testNonce,
			Type:    feedback.FeedbackSuccess,
			Message: "OK",
		}))},
		{"Form", utils.Render(t, forms.Form(forms.FormProps{
			Nonce: testNonce,
		}))},
		{"InputOTP", utils.Render(t, forms.InputOTP(forms.InputOTPProps{
			Nonce: testNonce,
			Name:  "code",
		}))},
		{"Slider", utils.Render(t, forms.Slider(forms.SliderProps{
			Nonce: testNonce,
			Name:  "vol",
		}))},
		{"CopyButton", utils.Render(t, display.CopyButton(display.CopyButtonProps{
			Nonce: testNonce,
			Text:  "copy me",
		}))},
		{"CopyButtonScript", utils.Render(t, display.CopyButtonScript(testNonce))},
		{"Lightbox", utils.Render(t, display.Lightbox(display.LightboxProps{
			Nonce:  testNonce,
			Images: []display.LightboxImage{{Src: "/x.jpg", Alt: "X"}},
		}))},
		{"GlobalErrorHandling", utils.Render(t, htmx.GlobalErrorHandling(htmx.ErrorHandlingConfig{
			Nonce: testNonce,
		}))},
		{"DirtyGuard", utils.Render(t, forms.DirtyGuard(forms.DirtyGuardProps{
			Nonce: testNonce,
		}))},
		{"TagsInput", utils.Render(t, forms.TagsInput(forms.TagsInputProps{
			Nonce: testNonce,
			Name:  "tags",
			Label: "Tags",
		}))},
		{"ThemeScript", utils.Render(t, layout.ThemeScript(testNonce))},
		{"ThemeToggle", utils.Render(t, layout.ThemeToggle("Toggle theme", testNonce))},
		{"Script", utils.Render(t, layout.Script(testNonce, "/static/app.js", nil))},
		{"MobileMenu", utils.Render(t, navigation.MobileMenu(nil, "/", testNonce, "mm", false))},
		{"ErrorPage", utils.Render(t, errorpage.ErrorPage(errorpage.ErrorPageProps{
			Nonce: testNonce,
			Title: "Error",
		}))},
		{"NotFound404", utils.Render(t, errorpage.NotFound404(errorpage.NotFound404Props{
			Nonce: testNonce,
		}))},
		{"EChart", utils.Render(t, echarts.EChart(echarts.EChartsProps{
			BaseProps:      utils.BaseProps{Nonce: testNonce},
			Element:        `<div id="ec1"></div>`,
			Script:         `echarts.init(document.getElementById('ec1'));`,
			Nonce:          testNonce,
			DarkModeBridge: true,
		}))},
		{"EChartsSDKScript", utils.Render(t, echarts.SDKScript(echarts.SDKScriptProps{
			BaseProps: utils.BaseProps{Nonce: testNonce},
			Nonce:     testNonce,
		}))},
		{"TableWithRowHref", utils.Render(t, display.Table(display.TableProps{
			Nonce:   testNonce,
			Headers: []string{"Name"},
			Rows: []display.TableRow{
				{Cells: []display.TableCell{{Text: "Alice"}}, Href: "/users/1"},
			},
		}))},
		{"PolledRegionEager", utils.Render(t, htmx.PolledRegion(htmx.PolledRegionProps{
			Nonce: testNonce,
			URL:   "/stats",
			Every: "10s",
			Eager: true,
		}))},
	}

	for _, r := range renderings {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()

			scriptCount := strings.Count(r.html, "<script")
			if scriptCount == 0 {
				t.Skipf("no inline scripts in output")
			}

			nonceCount := strings.Count(r.html, `nonce="`+testNonce+`"`)
			if nonceCount < scriptCount {
				t.Errorf("%s: found %d <script> tags but only %d have nonce=%q\n%s",
					r.name, scriptCount, nonceCount, testNonce, r.html)
			}
		})
	}
}
