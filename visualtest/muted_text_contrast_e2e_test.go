package visualtest

import (
	"context"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/layout"
)

// mutedTextContrastPage renders one EmptyState on a light-gray page surface
// (the not-near-white background class reported in issue #93) with the given
// per-part description class.
func mutedTextContrastPage(descriptionClass string) func() templ.Component {
	return func() templ.Component {
		children := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return display.EmptyState(display.EmptyStateProps{
				Title:            "No results",
				Description:      "Nothing matches that filter.",
				DescriptionClass: descriptionClass,
			}).Render(ctx, w)
		})

		props := layout.DefaultPageProps()
		props.Title = "Muted text contrast"
		props.CSSPath = "/app.css"
		props.HTMXSrc = layout.HTMXNone
		props.BodyClass = "bg-gray-200"

		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return layout.Base(props).Render(templ.WithChildren(ctx, children), w)
		})
	}
}

// TestMutedTextContrastOnOffWhiteBackground is the browser proof for the
// per-part muted-text classes (issue #93): on a light surface that is not
// near-white, the default gray-500 description fails WCAG AA and the
// DescriptionClass override clears it. The default case doubles as the
// positive control for the measurement — if axe stops flagging it, the
// override case proves nothing.
func TestMutedTextContrastOnOffWhiteBackground(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name             string
		descriptionClass string
		wantContrastHit  bool
	}{
		{
			name:             "default gray-500 fails AA",
			descriptionClass: "",
			wantContrastHit:  true,
		},
		{
			name:             "DescriptionClass clears AA",
			descriptionClass: "text-gray-700 dark:text-gray-300",
			wantContrastHit:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := e2ePageServer(t, mutedTextContrastPage(tc.descriptionClass), nil)

			ctx, cancel := newTab(t)
			defer cancel()

			// Headless Chromium defaults to prefers-color-scheme: dark; pin
			// the light theme before measuring (the failing case is light-only).
			if err := chromedp.Do(ctx,
				chromedp.Navigate(server.URL),
				chromedp.WaitReady("body"),
				evalVoid(`try { localStorage.setItem('theme', 'light'); } catch (e) {}`),
				chromedp.Reload(),
				chromedp.WaitVisible(chromedp.CSS("[role=status]")),
				evalVoid(`document.documentElement.classList.remove('dark'); `+
					`document.documentElement.style.colorScheme = 'light'; true`),
			); err != nil {
				t.Fatalf("visualtest[display]: load contrast page: %v", err)
			}

			var isDark bool
			if err := chromedp.Do(ctx, evalExprInto(
				`document.documentElement.classList.contains('dark')`, &isDark)); err != nil {
				t.Fatalf("visualtest[display]: read theme: %v", err)
			}

			if isDark {
				t.Fatal("visualtest[display]: page rendered in dark mode — the light-theme pin did not take")
			}

			results, err := RunAxe(ctx)
			if err != nil {
				t.Fatalf("visualtest[display]: axe audit: %v", err)
			}

			blocking := results.BlockingViolations()
			contrastHit := false

			for _, violation := range blocking {
				if violation.ID == "color-contrast" {
					contrastHit = true
				}
			}

			if contrastHit != tc.wantContrastHit {
				t.Errorf(
					"color-contrast violation = %v, want %v; blocking rules: %s",
					contrastHit,
					tc.wantContrastHit,
					describeBlockingRules(blocking),
				)
			}

			if !tc.wantContrastHit && len(blocking) != 0 {
				t.Errorf("override page still has blocking violations: %s", describeBlockingRules(blocking))
			}
		})
	}
}

func describeBlockingRules(violations []AxeViolation) string {
	if len(violations) == 0 {
		return "none"
	}

	parts := make([]string, 0, len(violations))
	for _, violation := range violations {
		parts = append(parts, string(violation.ID)+"("+string(violation.Impact)+", nodes="+
			strconv.Itoa(len(violation.Nodes))+")")
	}

	return strings.Join(parts, " ")
}
