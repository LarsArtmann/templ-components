package visualtest

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestTouchTargetAudit (M21/F097): at a 375px mobile viewport, every visible
// interactive element on the demo routes must offer at least a 24×24 CSS-px
// target (WCAG 2.2 AA target-size minimum). The 44×44 AAA/Apple bar is
// logged, never gated — crossing it is a deliberate design release.
// Native checkboxes/radios are logged but exempt: their hit area is the
// user agent's, and the library does not resize them.
func TestTouchTargetAudit(t *testing.T) {
	t.Parallel()

	server := StartDemoServer(t)

	for _, route := range axeSweepRoutes {
		if route.dark {
			continue // target geometry is palette-independent
		}

		t.Run(route.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := newTab(t)
			defer cancel()

			ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
			defer cancelTimeout()

			var raw string

			retried, err := openAuditedPage(ctx, server, route.path, 375, 667)
			if err != nil {
				t.Fatalf("touch target audit %s: %v", route.path, err)
			}

			logStylesheetRetry(t, retried, route.path, 375)

			if err := chromedp.Do(ctx, evalExprInto(touchTargetProbe, &raw)); err != nil {
				t.Fatalf("touch target audit %s: probe %v", route.path, err)
			}

			var findings []touchTargetFinding

			if err := json.Unmarshal([]byte(raw), &findings); err != nil {
				t.Fatalf("touch target audit %s: decode %v (raw %s)", route.path, err, raw)
			}

			for _, f := range findings {
				if f.Exempt {
					t.Logf("%s: sub-24 native control (exempt, logged): %s %dx%d", route.name, f.Sel, f.W, f.H)

					continue
				}

				t.Errorf(
					"%s: %s renders a %dx%d target — below the WCAG 2.2 AA 24px minimum. "+
						"Enlarge the control (padding/size), not the audit.",
					route.name, f.Sel, f.W, f.H,
				)
			}
		})
	}
}

// touchTargetFinding is one interactive element whose smaller dimension is
// under 24 CSS px.
type touchTargetFinding struct {
	Sel    string `json:"sel"`
	W      int    `json:"w"`
	H      int    `json:"h"`
	Exempt bool   `json:"exempt"`
}

// touchTargetProbe lists visible interactive elements under 24×24 CSS px.
// Spec-backed exemptions (WCAG 2.2 target-size exceptions):
//   - sr-only / clip-hidden controls (e.g. the Base skip link): not a
//     visible target until focused, and focused it is fully sized.
//   - inline text links (display:inline, text-height box): the Inline
//     exception — breadcrumbs, in-sentence links, FieldError links.
const touchTargetProbe = `(() => {
  const out = [];
  const els = document.querySelectorAll('button, a[href], input, select, textarea, summary, [role="button"], [role="tab"]');
  for (const el of els) {
    const r = el.getBoundingClientRect();
    const s = getComputedStyle(el);
    if (s.display === 'none' || s.visibility === 'hidden' || r.width < 1 || r.height < 1) continue;
    if (Math.min(r.width, r.height) >= 24) continue;
    if (el.classList.contains('sr-only')) continue;
    const type = (el.getAttribute('type') || '').toLowerCase();
    const nativeControl = el.tagName === 'INPUT' && (type === 'checkbox' || type === 'radio');
    // Text-only anchors at text height are the Inline exception — regardless
    // of computed display (flex items blockify an inline anchor, but the
    // rendered target is still a text-sized link: "Back to demo", table cell
    // links, breadcrumbs). Anchors carrying elements (icons, badges) or real
    // padding do NOT qualify.
    const inlineTextLink = el.tagName === 'A' && el.children.length === 0 && r.height <= 24 && (el.textContent || '').trim() !== '';
    if (nativeControl || inlineTextLink) continue;
    let sel = el.tagName.toLowerCase();
    if (el.id) sel += '#' + el.id;
    const al = el.getAttribute('aria-label');
    if (al) sel += '[aria-label="' + al + '"]';
    const txt = (el.textContent || '').trim().slice(0, 24);
    if (txt && !al) sel += ' "' + txt + '"';
    out.push({sel, w: Math.round(r.width), h: Math.round(r.height), exempt: false});
  }
  return JSON.stringify(out);
})()`

// TestZoomReflowAudit (M21/F099): at 200% and 400% effective zoom (640px and
// 320px CSS-px viewports — the WCAG 1.4.10 reflow condition), no demo route
// may scroll horizontally. The worst offender is reported for triage.
func TestZoomReflowAudit(t *testing.T) {
	t.Parallel()

	server := StartDemoServer(t)

	for _, zoom := range []struct {
		name  string
		width int64
	}{
		{name: "zoom200", width: 640},
		{name: "zoom400", width: 320},
	} {
		for _, route := range axeSweepRoutes {
			if route.dark {
				continue
			}

			t.Run(zoom.name+"/"+route.name, func(t *testing.T) {
				t.Parallel()

				auditRouteZoom(t, server, route.name, route.path, zoom.width)
			})
		}
	}
}

// auditRouteZoom measures one demo route at one zoom viewport and reports a
// horizontal overflow as a WCAG 1.4.10 finding.
func auditRouteZoom(t *testing.T, server *DemoServer, routeName, path string, width int64) {
	t.Helper()

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	defer cancelTimeout()

	retried, err := openAuditedPage(ctx, server, path, width, 900)
	if err != nil {
		t.Fatalf("reflow audit %s: %v", path, err)
	}

	logStylesheetRetry(t, retried, path, width)

	var raw string

	if err := chromedp.Do(ctx, evalExprInto(reflowProbe, &raw)); err != nil {
		t.Fatalf("reflow audit %s: probe %v", path, err)
	}

	var finding reflowFinding

	if err := json.Unmarshal([]byte(raw), &finding); err != nil {
		t.Fatalf("reflow audit %s: decode %v (raw %s)", path, err, raw)
	}

	if finding.Overflow > 1 {
		t.Errorf(
			"%s at %dpx: horizontal overflow of %dpx (worst offender: %s) — WCAG 1.4.10 reflow violation; page: %s",
			routeName,
			width,
			finding.Overflow,
			finding.Worst,
			finding.State,
		)
	}
}

// reflowFinding reports a page's horizontal overflow, its widest element and
// the layout state the measurement ran in, which separates an unstyled page
// from a real layout overflow.
type reflowFinding struct {
	Overflow int    `json:"overflow"`
	Worst    string `json:"worst"`
	State    string `json:"state"`
}

// reflowProbe measures document-level horizontal overflow and names the
// element extending furthest past the viewport.
const reflowProbe = `(() => {
  const de = document.documentElement;
  const over = de.scrollWidth - de.clientWidth;
  const flexEl = document.querySelector('.flex');
  const state = 'inner=' + window.innerWidth + ' client=' + de.clientWidth + ' scroll=' + de.scrollWidth +
    ' css=' + (` + stylesAppliedJS + ` ? 'ok' : 'missing') +
    ' flex=' + (flexEl ? getComputedStyle(flexEl).display : 'none-el');
  if (over <= 1) return JSON.stringify({overflow: 0, worst: '', state: state});
  let worst = null, maxRight = 0;
  for (const el of document.querySelectorAll('body *')) {
    const r = el.getBoundingClientRect();
    if (r.width > 0 && r.right > maxRight) { maxRight = r.right; worst = el; }
  }
  let desc = '?';
  if (worst) {
    desc = worst.tagName.toLowerCase() + (worst.id ? '#' + worst.id : '');
    const cls = (worst.getAttribute('class') || '').split(' ').filter(Boolean).slice(0, 3).join('.');
    if (cls) desc += '.' + cls;
  }
  return JSON.stringify({overflow: Math.round(over), worst: desc, state: state});
})()`

// stylesAppliedJS reports whether every same-origin stylesheet link of the
// page holds readable rules. A link whose request failed keeps a sheet whose
// rules cannot be read, so the try/catch is part of the check.
const stylesAppliedJS = `Array.prototype.every.call(document.querySelectorAll('link[rel="stylesheet"]'), function(l){
  if (l.href.indexOf(location.origin) !== 0) return true;
  try { return !!l.sheet && l.sheet.cssRules.length > 0; } catch (e) { return false; }
})`

// errStylesheetNotApplied reports a loaded page whose same-origin stylesheet
// never arrived. No geometry probe may measure such a page.
var errStylesheetNotApplied = errors.New("the page's stylesheet did not load")

// stylesheetSettleDelay bounds the wait for a stylesheet's rules once the
// load event has fired: by then the sheet is either applied or its request
// is lost.
const stylesheetSettleDelay = 3 * time.Second

// openAuditedPage navigates the tab to a demo route and returns once the
// page is loaded, styled and settled, and whether that took a second load.
// The Google Fonts CDN is blocked first, as in every pixel path, so the
// geometry is the pinned system-face one and no wait depends on the
// network. A load whose stylesheet request was aborted is retried once; a
// second abort is reported.
func openAuditedPage(
	ctx context.Context,
	server *DemoServer,
	path string,
	width, height int64,
) (bool, error) {
	const attempts = 2

	retried := false

	for attempt := 1; ; attempt++ {
		err := chromedp.Do(
			ctx,
			chromedp.EmulateViewport(width, height),
			blockExternalWebFonts(),
			chromedp.Navigate(server.BaseURL()+path),
			chromedp.WaitReady("body"),
			auditPageLoaded(),
		)
		if err == nil {
			return retried, nil
		}

		if attempt == attempts || !errors.Is(err, errStylesheetNotApplied) {
			return retried, err
		}

		retried = true
	}
}

// logStylesheetRetry records that a measured page needed a second load
// because the first one lost its stylesheet request.
func logStylesheetRetry(t *testing.T, retried bool, path string, width int64) {
	t.Helper()

	if retried {
		t.Logf("%s at %dpx: the first load lost its stylesheet request; measured the second", path, width)
	}
}

// auditPageLoaded waits until the document has fired its load event, holds
// its stylesheet and has settled its fonts, then lets the page settle.
// Navigate returns with the RESPONSE of the document, not with its load
// event, so a fixed settle after it measures whatever has arrived by then.
// The load event alone is not enough either: it does not wait for a
// stylesheet whose request failed, and under load Chromium now and then
// aborts the request for the demo stylesheet (net::ERR_ABORTED, 2026-12-18).
// The zoom reflow audit read such pages as 45-415px of overflow on a
// different route in each run.
func auditPageLoaded() chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		if _, err := waitFontsSettled()(ctx, target); err != nil {
			return err
		}

		sheet := pollTrue(stylesAppliedJS, chromedp.WithPollingTimeout(stylesheetSettleDelay))
		if _, err := sheet(ctx, target); err != nil {
			return fmt.Errorf("%w (%w)", errStylesheetNotApplied, err)
		}

		_, err := chromedp.Sleep(settleDelay)(ctx, target)

		return err
	})
}
