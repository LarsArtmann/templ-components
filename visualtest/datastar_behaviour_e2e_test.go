package visualtest

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The Datastar behaviour tests: the runtime facts the probe pages showed,
// held against the pinned bundle in a real browser.

func TestDatastarBehaviourAttributesDefault(t *testing.T) {
	t.Parallel()

	assertBehaviourClean(t, datastarBehaviourServer(t, false, "clean"))
}

func TestDatastarBehaviourAttributesCSP(t *testing.T) {
	t.Parallel()

	assertBehaviourClean(t, datastarBehaviourServer(t, true, "clean"))
}

// TestDatastarBehaviourFailStopAtInit pins the fail-stop fact for an arrival
// AFTER the failure: once a data-init throws during the runtime's initial
// walk, a subtree inserted later is never activated. The order is enforced
// by signals, not by delays: the page's `__boom()` marks the document before
// it throws, and the subtree is inserted only after that mark is read. The
// click is proven to have been dispatched by a document-level listener that
// runs after every listener the runtime attached, so "the output did not
// change" is a verdict about the runtime, not about a click that never
// happened. The healthy runtime's opposite result (the same insertion and
// click DO activate) is the control arm of the "clean" page.
func TestDatastarBehaviourFailStopAtInit(t *testing.T) {
	t.Parallel()

	srv := datastarBehaviourServer(t, false, "abort")

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/")); err != nil {
		t.Fatalf("drive abort page: %v", err)
	}

	// The runtime loaded and its initial walk threw at #boom.
	if err := chromedp.Do(
		ctx,
		pollTrue(`document.documentElement.dataset.boom === 'y'`, chromedp.WithPollingTimeout(20*time.Second)),
	); err != nil {
		t.Fatalf("the throwing data-init never ran (its mark is missing): %v", err)
	}

	var goodRan string
	if err := chromedp.Do(
		ctx,
		evalExprInto(`String(document.getElementById('good').dataset.ran || '')`, &goodRan),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if goodRan != "" {
		t.Errorf("element after a throwing data-init must stay unactivated (ran=%q)", goodRan)
	}

	// Insert the late subtree, arm the click recorder and click. The recorder
	// is a bubbling listener on document registered AFTER the runtime's own
	// listeners, so it runs last in the dispatch.
	if err := chromedp.Do(
		ctx,
		evalVoid(`(function(){`+
			`document.body.appendChild(document.getElementById('late-tpl').content.cloneNode(true));`+
			`document.addEventListener('click',function(e){if(e.target&&e.target.id==='good3btn')window.__good3Clicked='y';});`+
			`document.getElementById('good3btn').click();`+
			`return true;})()`),
		pollTrue(`window.__good3Clicked === 'y'`, chromedp.WithPollingTimeout(5*time.Second)),
	); err != nil {
		t.Fatalf("the click on the late button was never dispatched: %v", err)
	}

	var good3Ran, good3Out string
	if err := chromedp.Do(
		ctx,
		evalExprInto(
			`String(document.getElementById('good3') ? (document.getElementById('good3').dataset.ran || '') : 'absent')`,
			&good3Ran,
		),
		evalExprInto(
			`String(document.getElementById('good3out') ? document.getElementById('good3out').textContent : 'absent')`,
			&good3Out,
		),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	// Requiring the subtree's presence is what makes "stayed unactivated" a
	// real assertion: the first version of this test asserted an element that
	// had never arrived, and the second inserted it before the failure.
	if good3Ran == "absent" || good3Out == "absent" {
		t.Fatalf(
			"the late subtree never arrived (good3=%q, output=%q) — the unactivated assertion would be vacuous",
			good3Ran, good3Out,
		)
	}

	if good3Ran == "y" || good3Out == "clicked" {
		t.Errorf(
			"a subtree that arrives after a load-time throwing init must stay unactivated (init ran=%q, action output=%q)",
			good3Ran,
			good3Out,
		)
	}
}

func TestDatastarBehaviourFailStopContainedInPatch(t *testing.T) {
	t.Parallel()

	srv := datastarBehaviourServer(t, false, "patchabort")

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		chromedp.Sleep(1500*time.Millisecond),
	); err != nil {
		t.Fatalf("drive patchabort page: %v", err)
	}

	var good2Ran, good4Ran string
	if err := chromedp.Do(
		ctx,
		evalExprInto(
			`String(document.getElementById('good2') ? (document.getElementById('good2').dataset.ran || '') : 'absent')`,
			&good2Ran,
		),
		evalExprInto(
			`String(document.getElementById('good4') ? (document.getElementById('good4').dataset.ran || '') : 'absent')`,
			&good4Ran,
		),
	); err != nil {
		t.Fatalf("collect: %v", err)
	}

	if good2Ran != "" {
		t.Errorf("sibling of a throwing init inside the same patch must stay unactivated (ran=%q)", good2Ran)
	}

	if good4Ran != "y" {
		t.Errorf("a later separate patch must still activate (good4 ran=%q)", good4Ran)
	}
}
