package visualtest

import (
	"context"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The Datastar behaviour tests: the runtime facts the probe pages showed,
// held against the pinned bundle in a real browser.

// arrivalSettleDelay is the pause between inserting a late subtree and
// clicking inside it, and before its state is read: the runtime activates
// an arrival from a MutationObserver after the inserting task, and
// TestDatastarBehaviourLateArrivalControl proves on every run that a healthy
// runtime has activated by then.
const arrivalSettleDelay = 250 * time.Millisecond

// patchSequenceDelay covers the patch page's own script: it fires the
// failing patch 200 ms after the runtime is ready and the clean patch 250 ms
// later.
const patchSequenceDelay = 1500 * time.Millisecond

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
// insertion and the click run in separate tasks (lateArrival), so the click
// reaches a runtime that had every chance to activate the arrival, and the
// click is proven to have been dispatched by a document-level listener that
// runs after every listener the runtime attached. "The output did not
// change" is therefore a verdict about the runtime:
// TestDatastarBehaviourLateArrivalControl runs the same sequence on a
// healthy runtime and activates.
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

	ran, out := lateArrival(t, ctx)

	// Requiring the subtree's presence is what makes "stayed unactivated" a
	// real assertion: the first version of this test asserted an element that
	// had never arrived, and the second inserted it before the failure.
	if ran == "absent" || out == "absent" {
		t.Fatalf(
			"the late subtree never arrived (good3=%q, output=%q) — the unactivated assertion would be vacuous",
			ran, out,
		)
	}

	if ran == "y" || out == "clicked" {
		t.Errorf(
			"a subtree that arrives after a load-time throwing init must stay unactivated (init ran=%q, action output=%q)",
			ran,
			out,
		)
	}
}

// TestDatastarBehaviourLateArrivalControl is the control arm of
// TestDatastarBehaviourFailStopAtInit: on a healthy runtime the SAME
// insertion and the same later-task click DO activate the subtree. Without
// this arm, "the output did not change" could be a property of the sequence
// (a click that always lands before the activation) rather than a verdict
// about the failed runtime.
func TestDatastarBehaviourLateArrivalControl(t *testing.T) {
	t.Parallel()

	srv := datastarBehaviourServer(t, false, "clean")

	ctx, cancel := newTab(t)
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	if err := chromedp.Do(
		ctx,
		chromedp.Navigate(srv.URL+"/"),
		pollTrue(`window.__dsReady === true`, chromedp.WithPollingTimeout(20*time.Second)),
	); err != nil {
		t.Fatalf("drive clean page: %v", err)
	}

	ran, out := lateArrival(t, ctx)

	if ran != "y" || out != "clicked" {
		t.Errorf(
			"a healthy runtime must activate the late subtree on the sequence the fail-stop test uses (init ran=%q, action output=%q)",
			ran,
			out,
		)
	}
}

// lateArrival inserts the page's late subtree and clicks its button in a
// LATER task. Two steps on purpose: the runtime activates an arrival from its
// MutationObserver, which runs only after the task that inserted the subtree
// has ended, so a click in that same task reaches no handler even on a
// healthy runtime. The click recorder is a bubbling listener on document
// registered after the runtime's own listeners, so it runs last in the
// dispatch and proves the click was dispatched. The state is read after
// another settle, so an activation that lands only after the click still
// shows in the init marker. Both values are "absent" when the subtree never
// arrived.
func lateArrival(t *testing.T, ctx context.Context) (string, string) {
	t.Helper()

	if err := chromedp.Do(
		ctx,
		evalVoid(
			`(function(){document.body.appendChild(document.getElementById('late-tpl').content.cloneNode(true));return true;})()`,
		),
		chromedp.Sleep(arrivalSettleDelay),
	); err != nil {
		t.Fatalf("insert the late subtree: %v", err)
	}

	if err := chromedp.Do(
		ctx,
		evalVoid(`(function(){`+
			`document.addEventListener('click',function(e){if(e.target&&e.target.id==='good3btn')window.__good3Clicked='y';});`+
			`document.getElementById('good3btn').click();`+
			`return true;})()`),
		pollTrue(`window.__good3Clicked === 'y'`, chromedp.WithPollingTimeout(5*time.Second)),
		chromedp.Sleep(arrivalSettleDelay),
	); err != nil {
		t.Fatalf("the click on the late button was never dispatched: %v", err)
	}

	var ran, out string

	if err := chromedp.Do(
		ctx,
		evalExprInto(
			`String(document.getElementById('good3') ? (document.getElementById('good3').dataset.ran || '') : 'absent')`,
			&ran,
		),
		evalExprInto(
			`String(document.getElementById('good3out') ? (document.getElementById('good3out').textContent || '') : 'absent')`,
			&out,
		),
	); err != nil {
		t.Fatalf("collect the late subtree state: %v", err)
	}

	return ran, out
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
		chromedp.Sleep(patchSequenceDelay),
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
