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

func TestDatastarBehaviourFailStopAtInit(t *testing.T) {
	t.Parallel()

	srv := datastarBehaviourServer(t, false, "abort")

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(srv.URL+"/"),
		chromedp.Sleep(1500*time.Millisecond),
	); err != nil {
		t.Fatalf("drive abort page: %v", err)
	}

	var goodRan, good3Ran, good3Out string
	if err := chromedp.Do(
		ctx,
		evalExprInto(`String(document.getElementById('good').dataset.ran || '')`, &goodRan),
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

	if goodRan != "" {
		t.Errorf("element after a throwing data-init must stay unactivated (ran=%q)", goodRan)
	}

	// The late subtree arrives through plain DOM insertion on a timer.
	// Requiring its presence first is what makes "stayed unactivated" a real
	// assertion: a datastar-ready hook never fires after this init failure, so
	// the earlier version asserted an element that had never arrived.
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
