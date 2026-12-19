package visualtest

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The fragment-script E2E test pins what a <script> inside a patch does on the
// pinned runtimes. Measured and source-read on 2026-12-18 (go-datastar/static
// v0.8.0, htmx 2.0.11), recorded in docs/datastar-runtime-facts.md §"Scripts
// inside patches". Datastar executes a fragment script whenever the page's
// CSP allows the element that carries it:
//
//   - without a CSP every mode executes it; the morph modes (inner, outer)
//     execute it twice (the shipped node runs on insertion, then the runtime
//     re-creates it), the other five modes once
//   - under a nonce-only CSP WITHOUT html data-nonce (the demo regime:
//     nonce'd scripts plus 'unsafe-eval') only a nonce'd fragment script runs,
//     once; a nonce-less one never runs and raises one script-src-elem
//     violation per attempt, two in the morph modes
//   - under a nonce-only CSP WITH html data-nonce (the runtime's own CSP mode,
//     no 'unsafe-eval') every fragment script runs at least once, nonce or
//     not: the runtime stamps the page nonce on every script it creates. A
//     nonce-less one raises one violation in the morph modes, where the
//     shipped node is blocked before the re-creation runs
//   - a non-stream response is applied only when its Content-Type includes
//     text/html: Go sniffs a fragment that starts with <span> as text/plain
//     and the runtime drops that patch without an error. wire.Handler presets
//     the Content-Type, so a wrapped handler that sets none is applied
//   - htmx swaps the same text/plain fragment (it overrides the response MIME
//     type) and executes the script in it once
//
// Every cell is read after its request's own completion signal (the
// runtime's finished event for the triggering element, htmx's settle), then
// after a settle delay for the events that follow; the late cell's response
// takes 1.5 s and still reads one run.
//
// The fixture is datastar_fragment_script_server_test.go.
// Run via `nix run .#visual`; the test skips without a browser.

// fragmentScriptSettleDelay follows the request's completion signal: a
// fragment script's execution and the CSP violation it may raise are queued
// as tasks, and the page is read once they had time to land.
const fragmentScriptSettleDelay = 400 * time.Millisecond

// fragmentScriptOutcome is one measured cell: how often the fragment script
// ran, whether the fragment landed, and the CSP violations it caused.
type fragmentScriptOutcome struct {
	runs    int
	applied bool
	viol    []string
}

var fragmentScriptBlocked = []string{"script-src-elem"}

// fragmentScriptWant is the measured truth of every exercised (page, variant,
// cell), keyed "page/variant/cell" in table order. A combination absent from
// the map is not exercised.
var fragmentScriptWant = map[string]fragmentScriptOutcome{
	// Without a CSP every mode executes the script; the morph modes twice.
	"plain/nonce-less/sse-append":      {runs: 1, applied: true},
	"plain/nonce-less/sse-prepend":     {runs: 1, applied: true},
	"plain/nonce-less/sse-before":      {runs: 1, applied: true},
	"plain/nonce-less/sse-after":       {runs: 1, applied: true},
	"plain/nonce-less/sse-replace":     {runs: 1, applied: true},
	"plain/nonce-less/sse-inner":       {runs: 2, applied: true},
	"plain/nonce-less/sse-outer":       {runs: 2, applied: true},
	"plain/nonce-less/html-append":     {runs: 1, applied: true},
	"plain/nonce-less/html-inner":      {runs: 2, applied: true},
	"plain/nonce-less/plain-inner":     {runs: 0, applied: false},
	"plain/nonce-less/handler-inner":   {runs: 2, applied: true},
	"plain/nonce-less/late-sse-append": {runs: 1, applied: true},
	"plain/nonce/sse-append":           {runs: 1, applied: true},
	"plain/nonce/sse-inner":            {runs: 2, applied: true},

	// The demo regime: only a nonce'd fragment script runs.
	"csp-nonce-eval/nonce-less/sse-append":    {applied: true, viol: fragmentScriptBlocked},
	"csp-nonce-eval/nonce-less/sse-inner":     {applied: true, viol: []string{"script-src-elem", "script-src-elem"}},
	"csp-nonce-eval/nonce-less/handler-inner": {applied: true, viol: []string{"script-src-elem", "script-src-elem"}},
	"csp-nonce-eval/nonce-less/plain-inner":   {applied: false},
	"csp-nonce-eval/nonce/sse-append":         {runs: 1, applied: true},
	"csp-nonce-eval/nonce/sse-inner":          {runs: 1, applied: true, viol: fragmentScriptBlocked},

	// The runtime's own CSP mode: the page nonce reaches every fragment script.
	"csp-data-nonce/nonce-less/sse-append":  {runs: 1, applied: true},
	"csp-data-nonce/nonce-less/sse-inner":   {runs: 1, applied: true, viol: fragmentScriptBlocked},
	"csp-data-nonce/nonce-less/html-append": {runs: 1, applied: true},
	"csp-data-nonce/nonce/sse-append":       {runs: 1, applied: true},
	"csp-data-nonce/nonce/sse-inner":        {runs: 2, applied: true},
}

// fragmentScriptCase is one exercised (page, variant, cell) with the id
// prefix of the button that triggers it.
type fragmentScriptCase struct {
	page, variant, cell, prefix string
}

func TestDatastarFragmentScripts(t *testing.T) {
	srv := fragmentScriptServer(t)
	t.Cleanup(srv.Close)

	trigger := func(t *testing.T, page, button string) fragmentScriptOutcome {
		t.Helper()

		tabCtx, cancelTab := newTab(t)
		defer cancelTab()

		ctx, cancelTimeout := context.WithTimeout(tabCtx, 30*time.Second)
		defer cancelTimeout()

		// Each transport's own completion signal: the Datastar runtime reports
		// the finished fetch of the triggering element, htmx settles the swap.
		// A cell is read after its response was processed, never before it
		// arrived: a dropped patch reads 0 runs and "not applied" only once the
		// runtime has actually dropped it.
		ready := `window.__dsReady === true`
		done := `window.__finished.indexOf('` + button + `') >= 0`

		if page == "htmx" {
			ready = `typeof window.htmx !== 'undefined'`
			done = `window.__settled >= 1`
		}

		if err := chromedp.Do(ctx,
			chromedp.Navigate(srv.URL+"/"+page),
			pollTrue(ready),
			chromedp.Click("#"+button, chromedp.NodeVisible),
			pollTrue(done),
			chromedp.Sleep(fragmentScriptSettleDelay),
		); err != nil {
			t.Fatalf("drive %s via #%s: %v", page, button, err)
		}

		var got fragmentScriptOutcome

		if err := chromedp.Do(ctx,
			evalExprInto(`window.__runs`, &got.runs),
			evalExprInto(`document.getElementById('probe')!==null`, &got.applied),
			evalExprInto(`window.__viol`, &got.viol),
		); err != nil {
			t.Fatalf("read %s via #%s: %v", page, button, err)
		}

		return got
	}

	for _, tc := range fragmentScriptCases(fragmentScriptWant) {
		t.Run(tc.page+"/"+tc.variant+"/"+tc.cell, func(t *testing.T) {
			want := fragmentScriptWant[tc.page+"/"+tc.variant+"/"+tc.cell]

			got := trigger(t, tc.page, tc.prefix+tc.cell)
			if got.runs != want.runs || got.applied != want.applied {
				t.Fatalf("runs = %d, applied = %v; want %d, %v", got.runs, got.applied, want.runs, want.applied)
			}

			if strings.Join(got.viol, ",") != strings.Join(want.viol, ",") {
				t.Fatalf("violations = %q; want %q", got.viol, want.viol)
			}
		})
	}

	t.Run("htmx/swaps-a-text-plain-fragment", func(t *testing.T) {
		got := trigger(t, "htmx", "go")
		if !got.applied || got.runs != 1 {
			t.Fatalf(
				"htmx: applied = %v, runs = %d; want the text/plain fragment swapped and its script run once",
				got.applied,
				got.runs,
			)
		}
	})
}

// fragmentScriptCases lists the keys of want in key order.
func fragmentScriptCases(want map[string]fragmentScriptOutcome) []fragmentScriptCase {
	keys := make([]string, 0, len(want))
	for key := range want {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	cases := make([]fragmentScriptCase, 0, len(keys))
	for _, key := range keys {
		page, rest, _ := strings.Cut(key, "/")
		variant, cell, _ := strings.Cut(rest, "/")

		for _, candidate := range fragmentScriptVariants {
			if candidate.name == variant {
				cases = append(
					cases,
					fragmentScriptCase{page: page, variant: variant, cell: cell, prefix: candidate.prefix},
				)
			}
		}
	}

	return cases
}
