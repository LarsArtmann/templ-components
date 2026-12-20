package visualtest

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// The axe sweep audits the LIVE demo routes — the library's shop window and
// the composition patterns consumers copy — with the vendored axe-core
// runtime. The guard fails on any critical/serious violation that is not
// explicitly accepted in testdata/axe_baseline.json; moderate/minor findings
// are logged but never gate. The gate policy itself (default-fail decision,
// severity line, ledger semantics, pruning rule) is decided and documented
// in docs/testing/a11y-gate-policy.md.
//
// Baseline format: {"<route>": {"<rule>|<impact>": <accepted-node-budget>, ...}}
// A positive budget caps the accepted node count; -1 accepts the rule
// unconditionally (used for live pages where polled regions make node counts
// fluctuate). Every accepted entry must carry a justification here or in the
// commit history — an accepted violation is documented a11y debt, not a pass.
//
// Accepted today (palette-convention debt, tracked for owner review as the
// backlog item #175 follow-up):
//
//	index/index_dark/forms/forms_dark color-contrast — muted gray-400 caption
//	text, white-on-blue-500 dark buttons (4.46 vs 4.5, the -600/-500 shade
//	convention; the forms LIGHT route contains a dark-demo island whose
//	buttons render the same node class), CopyButton status text on dark code
//	blocks, and the amber focus-ring outline. Fixing these means re-shading
//	the library-wide neutral and semantic palettes — a deliberate visual
//	release, not a drive-by.
//
//	recipes_login/recipes_auth color-contrast — same debt class: the demo
//	themes the blue palette to indigo (demo.css maps --color-blue-500 to
//	#6366f1), and white on it is 4.46:1. The library default palette passes
//	(blue-600 #2563eb is 6.2:1); this is the demo brand override, accepted
//	with the rest of the shade-convention debt (2026-09-14, surfaced by the
//	first full-suite sweep read in full).
//
//	stylable_select_dark color-contrast (budget 2 nodes) — the ACTIVE sidebar
//	item's white-on-indigo (same #6366f1, 4.46:1) — the identical demo brand
//	override; this dark-audited route simply surfaces the sidebar node the
//	two-pass routes ledger under their page-content entries (2026-10-15,
//	new /stylable-select route audit). Budget raised from 1 to 2 on
//	2026-12-20: the rich option rows added a second node of the identical
//	class, the XS initials avatar (`display.Avatar` on dark:bg-accent-500,
//	white 12px initials, 4.46:1). It leaves the ledger with the same
//	palette re-shading release.
//
//	site_sales_dark color-contrast — the WEBSITE'S dark render of the
//	library install CTA: white on dark:bg-blue-500 is 3.76:1. This is the
//	library-wide -600(light)/-500(dark) shade convention itself, not a site
//	defect — the same debt class as the demo entries above (budget 1 node,
//	accepted 2026-09-19 by the first site sweep read; fixing it means
//	re-shading the library palette). The FAQ evidence links were FIXED, not
//	ledgered: they now switch to --color-accent-light in dark mode.

// axeBaselinePath points at the accepted-violations ledger.
const axeBaselinePath = "testdata/axe_baseline.json"

// axeMaxReportedNodes caps the per-violation node report so one widespread
// rule failure cannot flood the test output.
const axeMaxReportedNodes = 5

// axeSweepRoutes enumerates the demo pages under audit — one entry per page
// of the multi-page demo (new pages land here in the same commit). index and
// forms get light + dark passes (the dark palette is where contrast
// regressions hide); the standalone recipe screens keep their own entries.
var axeSweepRoutes = []struct {
	name string
	path string
	dark bool
}{
	{name: "index", path: "/", dark: false},
	{name: "index_dark", path: "/", dark: true},
	{name: "layout", path: "/layout", dark: false},
	{name: "display", path: "/display", dark: false},
	{name: "feedback", path: "/feedback", dark: false},
	{name: "forms", path: "/forms", dark: false},
	{name: "forms_dark", path: "/forms", dark: true},
	{name: "stylable_select", path: "/stylable-select", dark: false},
	{name: "stylable_select_dark", path: "/stylable-select", dark: true},
	{name: "navigation", path: "/navigation", dark: false},
	{name: "icons", path: "/icons", dark: false},
	{name: "htmx", path: "/htmx", dark: false},
	{name: "datastar", path: "/datastar", dark: false},
	{name: "wire", path: "/wire", dark: false},
	{name: "kanban", path: "/kanban", dark: false},
	{name: "echarts", path: "/echarts", dark: false},
	{name: "error_pages", path: "/error-pages", dark: false},
	{name: "recipes", path: "/recipes", dark: false},
	{name: "users", path: "/users", dark: false},
	{name: "recipes_dashboard", path: "/recipes/dashboard", dark: false},
	{name: "recipes_settings", path: "/recipes/settings", dark: false},
	{name: "recipes_login", path: "/recipes/login", dark: false},
	{name: "recipes_auth", path: "/recipes/auth", dark: false},
	{name: "recipes_imprint", path: "/recipes/imprint", dark: false},
	{name: "recipes_privacy", path: "/recipes/privacy", dark: false},
	{name: "users", path: "/users", dark: false},
	{name: "errors_full", path: "/errors/full", dark: false},
	{name: "errors_404_page", path: "/errors/404-page", dark: false},
	{name: "errors_playground", path: "/errors/playground", dark: false},
}

func TestAxeSweepDemoRoutes(t *testing.T) {
	t.Parallel()

	baseline := readAxeBaseline(t)
	server := StartDemoServer(t)

	for _, route := range axeSweepRoutes {
		t.Run(route.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := newTab(t)
			defer cancel()

			results := axeAuditRoute(t, ctx, server.BaseURL(), route.path, route.dark)

			blocking := results.BlockingViolations()
			t.Logf("axe[%s]: %d rule(s) total, %d blocking", route.name, len(results.Violations), len(blocking))
			assertNoUnacceptedViolations(t, route.name, baseline, results)
		})
	}
}

// TestAxeHarnessDetectsViolations is the sweep's positive control: a page with
// a textbook violation (image without alt text = critical "image-alt") must
// be caught, proving the harness can fail — a guard that cannot fail guards
// nothing.
func TestAxeHarnessDetectsViolations(t *testing.T) {
	t.Parallel()

	const badPage = `<!DOCTYPE html><html><head><title>axe positive control</title></head>` +
		`<body><img src="x.png"><a href="#"></a></body></html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, badPage)
	}))
	defer srv.Close()

	ctx, cancel := newTab(t)
	defer cancel()

	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL), chromedp.WaitReady("body")); err != nil {
		t.Fatalf("visualtest[axe]: load control page: %v", err)
	}

	results, err := RunAxe(ctx)
	if err != nil {
		t.Fatalf("visualtest[axe]: control audit: %v", err)
	}

	blocking := results.BlockingViolations()
	if len(blocking) == 0 {
		t.Fatal(
			"visualtest[axe]: positive control FAILED — axe reported no critical/serious violations on a page with an unlabeled image and an empty link; the sweep harness is broken",
		)
	}

	found := map[AxeRuleID]bool{}
	for _, violation := range blocking {
		found[violation.ID] = true
	}

	if !found["image-alt"] {
		t.Errorf("visualtest[axe]: expected image-alt among blocking rules, got %v", found)
	}
}

// axeAuditRoute loads one demo page (optionally forced to dark mode) and runs
// the axe audit against it.
//
// The theme is pinned EXPLICITLY for both modes: headless Chromium defaults to
// prefers-color-scheme: dark, so ThemeScript adds the .dark class on load and
// an unpinned "light" audit silently audits the dark render (the same bug the
// route goldens hit — see route_golden_test.go).
func axeAuditRoute(t *testing.T, ctx context.Context, baseURL, path string, dark bool) AxeResults {
	t.Helper()

	theme := "light"
	if dark {
		theme = "dark"
	}

	actions := []chromedp.Action[chromedp.Void]{
		chromedp.Navigate(baseURL + path),
		chromedp.WaitReady("body"),
		evalVoid(fmt.Sprintf(
			`localStorage.setItem('theme', %q); document.documentElement.classList.toggle('dark', %t); document.documentElement.style.colorScheme = %q; true`,
			theme,
			dark,
			theme,
		)),

		chromedp.Sleep(settleDelay),
		// Audit the SETTLED page, not a mid-entrance frame: staggered finite
		// animations (e.g. Scrollback's entrance) composite translucent text
		// that produces bogus color-contrast findings. Same invariant as the
		// screenshot path — wait until every finite animation reports finished.
		waitAnimationsSettled(),
		// Verify the pin actually stuck before auditing. An audit that runs
		// against the wrong theme produces bogus contrast findings (the same
		// unpinned-audit bug the pin exists to prevent), so re-pin once and
		// fail loudly rather than audit a silently-wrong render.
		chromedp.Func(func(ctx context.Context, _ *chromedp.Target) error {
			for range 2 {
				var got bool
				if err := chromedp.Do(ctx, evalExprInto(
					`document.documentElement.classList.contains('dark')`, &got)); err != nil {
					return err
				}

				if got == dark {
					return nil
				}

				if err := chromedp.Do(ctx, evalVoid(fmt.Sprintf(
					`localStorage.setItem('theme', %q); document.documentElement.classList.toggle('dark', %t); document.documentElement.style.colorScheme = %q; true`,
					theme,
					dark,
					theme,
				))); err != nil {
					return err
				}

				if err := chromedp.Do(ctx, chromedp.Sleep(settleDelay)); err != nil {
					return err
				}
			}

			return fmt.Errorf("visualtest[axe]: theme pin did not stick on %s%s (wanted dark=%t)", baseURL, path, dark)
		}),
	}

	if err := chromedp.Do(ctx, actions...); err != nil {
		t.Fatalf("visualtest[axe]: load %s%s: %v", baseURL, path, err)
	}

	results, err := RunAxe(ctx)
	if err != nil {
		t.Fatalf("visualtest[axe]: audit %s%s: %v", baseURL, path, err)
	}

	return results
}

// assertNoUnacceptedViolations fails the test for every blocking violation
// that the baseline does not explicitly accept (same rule + impact, node
// count within the accepted budget).
func assertNoUnacceptedViolations(t *testing.T, route string, baseline map[string]map[string]int, results AxeResults) {
	t.Helper()

	blocking := results.BlockingViolations()
	if len(blocking) == 0 {
		return
	}

	accepted := baseline[route]

	failures := make([]string, 0, len(blocking))

	for _, violation := range blocking {
		key := AxeViolationKey(violation)

		if budget, ok := accepted[key]; ok && (budget < 0 || len(violation.Nodes) <= budget) {
			t.Logf("accepted violation %s on %s (%d nodes): %s", key, route, len(violation.Nodes), violation.Help)

			continue
		}

		failures = append(failures, describeAxeViolation(route, violation))
	}

	if len(failures) == 0 {
		return
	}

	for _, failure := range failures {
		t.Error(failure)
	}

	t.Errorf("axe sweep found %d unaccepted critical/serious violation(s) on %s. "+
		"Fix the markup, or extend testdata/axe_baseline.json with a justification if the finding is a false positive.",
		len(failures), route)
}

// describeAxeViolation renders one violation as a self-contained failure line:
// rule, impact, and every offending selector with axe's failure explanation.
func describeAxeViolation(route string, violation AxeViolation) string {
	var report strings.Builder

	fmt.Fprintf(&report, "axe[%s/%s]: %s (%s)\n  docs: %s",
		route, violation.ID, violation.Help, violation.Impact, violation.HelpURL)

	for i, node := range violation.Nodes {
		if i >= axeMaxReportedNodes {
			fmt.Fprintf(&report, "\n  ... and %d more nodes", len(violation.Nodes)-axeMaxReportedNodes)

			break
		}

		fmt.Fprintf(&report, "\n  target %v\n    %s", node.Target, node.FailureSummary)
	}

	return report.String()
}

// readAxeBaseline loads the accepted-violations ledger. A missing file is the
// strictest possible baseline (nothing accepted); a malformed one is a setup
// defect and fails loud.
func readAxeBaseline(t *testing.T) map[string]map[string]int {
	t.Helper()

	raw, err := os.ReadFile(filepath.FromSlash(axeBaselinePath))
	if os.IsNotExist(err) {
		return map[string]map[string]int{}
	}

	if err != nil {
		t.Fatalf("visualtest[axe]: read baseline: %v", err)
	}

	var baseline map[string]map[string]int
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("visualtest[axe]: decode baseline %s: %v", axeBaselinePath, err)
	}

	return baseline
}
