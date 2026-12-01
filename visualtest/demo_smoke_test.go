package visualtest

import (
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// TestDemoSmokeAllRoutes is CI's demo-health signal: every demo route a
// consumer might copy must render its page (unique <title>) and the server
// must log zero 500s while serving them. Runs in the existing Visual
// Regression job — no separate workflow needed.
func TestDemoSmokeAllRoutes(t *testing.T) {
	server := StartDemoServer(t)

	ctx, cancel := newFlowTab(t)
	defer cancel()

	routes := []struct {
		path  string
		title string
	}{
		{"/", "templ-components Demo"},
		{"/layout", "Layout - templ-components Demo"},
		{"/display", "Display - templ-components Demo"},
		{"/feedback", "Feedback - templ-components Demo"},
		{"/forms", "Forms - templ-components Demo"},
		{"/navigation", "Navigation - templ-components Demo"},
		{"/icons", "Icons - templ-components Demo"},
		{"/htmx", "HTMX - templ-components Demo"},
		{"/datastar", "Datastar - templ-components Demo"},
		{"/wire", "Wire (htmx + Datastar) - templ-components Demo"},
		{"/kanban", "Kanban - templ-components Demo"},
		{"/echarts", "ECharts adapter - templ-components Demo"},
		{"/error-pages", "Error pages - templ-components Demo"},
		{"/recipes", "Recipes & full pages - templ-components Demo"},
		{"/users", "Users list - templ-components Demo"},
		{"/recipes/dashboard", "Dashboard Recipe"},
		{"/recipes/settings", "Settings Recipe"},
		{"/recipes/login", "Login Recipe"},
		{"/recipes/auth", "Auth Layout Recipe"},
		{"/recipes/imprint", "Imprint Recipe"},
		{"/recipes/privacy", "Privacy Policy Recipe"},
	}

	for _, route := range routes {
		t.Run(route.path, func(t *testing.T) {
			if err := chromedp.Do(ctx,
				chromedp.Navigate(server.BaseURL()+route.path),
				chromedp.WaitReady("body"),
			); err != nil {
				t.Fatalf("visualtest[demo]: navigate %s: %v", route.path, err)
			}

			var title string

			if err := chromedp.Do(ctx, evalExprInto(`document.title`, &title)); err != nil {
				t.Fatalf("visualtest[demo]: read %s title: %v", route.path, err)
			}

			if !strings.Contains(title, route.title) {
				t.Fatalf("visualtest[demo]: %s rendered title %q, want prefix %q", route.path, title, route.title)
			}
		})
	}

	server.FailIfServerErrors(t)
}
