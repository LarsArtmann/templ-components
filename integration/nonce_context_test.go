package integration

import (
	"bytes"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/charts/echarts"
	"github.com/larsartmann/templ-components/datastar"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/forms"
	"github.com/larsartmann/templ-components/htmx"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils"
)

// TestDirectScriptEmittersTakeTheContextNonce pins the ADR-0047 precedence for
// the components that write their script element from a templ attribute
// expression: a nonce that only the request context carries reaches the script
// when the prop is empty, and an explicit prop still wins over the context.
// These emitters used to read the prop alone, so a page that stores its nonce
// in the context (the errorpage document shell, a consumer layout) shipped a
// nonce-less script that a nonce CSP rejects. A render without any nonce is
// unchanged: TestNoEmptyNonceAttribute and the package goldens pin it.
func TestDirectScriptEmittersTakeTheContextNonce(t *testing.T) {
	t.Parallel()

	const (
		ctxNonce  = "ctx-nonce"
		propNonce = "prop-nonce"
	)

	links := []navigation.NavLinkProps{{Text: "Home", Href: "/"}}
	options := []forms.ComboboxOption{{Value: "red", Label: "Red"}}
	tabs := []display.Tab{{ID: "t1", Label: "Tab1"}}

	emitters := []struct {
		name   string
		render func(nonce string) templ.Component
	}{
		{"MobileMenu", func(nonce string) templ.Component {
			return navigation.MobileMenu(links, "/", nonce, "mm", false)
		}},
		{"Script", func(nonce string) templ.Component {
			return layout.Script(nonce, "/static/app.js", nil)
		}},
		{"GlobalErrorHandling", func(nonce string) templ.Component {
			return htmx.GlobalErrorHandling(htmx.ErrorHandlingConfig{Nonce: nonce})
		}},
		{"PolledRegionEager", func(nonce string) templ.Component {
			return htmx.PolledRegion(htmx.PolledRegionProps{URL: "/stats", Every: "10s", Eager: true, Nonce: nonce})
		}},
		{"Combobox", func(nonce string) templ.Component {
			return forms.Combobox(forms.ComboboxProps{Name: "color", Options: options, Nonce: nonce})
		}},
		{"Tabs", func(nonce string) templ.Component {
			return display.Tabs(display.TabsProps{Tabs: tabs, ClientSide: true, Nonce: nonce})
		}},
		{"DatastarLiveRegion", func(nonce string) templ.Component {
			return datastar.LiveRegion(datastar.LiveRegionProps{URL: "/api/stream", AutoStart: true, Nonce: nonce})
		}},
		{"SSEErrorHandling", func(nonce string) templ.Component {
			return datastar.SSEErrorHandling(datastar.SSEErrorHandlingConfig{Nonce: nonce})
		}},
		{"EChartsSDKScript", func(nonce string) templ.Component {
			return echarts.SDKScript(echarts.SDKScriptProps{Nonce: nonce})
		}},
	}

	for _, e := range emitters {
		t.Run(e.name, func(t *testing.T) {
			t.Parallel()

			cases := []struct {
				name    string
				prop    string
				want    string
				notWant string
			}{
				{"context nonce fills an empty prop", "", ctxNonce, `nonce=""`},
				{"explicit prop wins over the context", propNonce, propNonce, ctxNonce},
			}

			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					t.Parallel()

					var buf bytes.Buffer

					ctx := utils.ContextWithNonce(t.Context(), ctxNonce)
					if err := e.render(c.prop).Render(ctx, &buf); err != nil {
						t.Fatalf("render %s: %v", e.name, err)
					}

					html := buf.String()

					scripts := strings.Count(html, "<script")
					if scripts == 0 {
						t.Fatalf("%s rendered no script element", e.name)
					}

					if got := strings.Count(html, `nonce="`+c.want+`"`); got != scripts {
						t.Errorf("%s: %d of %d script elements carry nonce=%q\n%s", e.name, got, scripts, c.want, html)
					}

					if strings.Contains(html, c.notWant) {
						t.Errorf("%s: output carries %q\n%s", e.name, c.notWant, html)
					}
				})
			}
		})
	}
}
