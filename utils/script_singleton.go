package utils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// ErrSingletonName is returned at render time by SingletonScriptComponent
// when the name is not a plain JavaScript identifier: the name is spliced
// into the page-guard flag (`window.tc<name>Attached`), so anything else
// would emit broken or injected script.
var ErrSingletonName = errors.New(
	"singleton script name must be a JavaScript identifier (letters, digits, underscore; not starting with a digit)",
)

// SingletonScriptComponent renders a CSP-safe singleton `<script>` for the
// component scripts that bind behaviour to elements (the `window.tc*Attached`
// family), and owns the two halves a hand-rolled guard always grew wrong:
//
//   - the PAGE guard (render once per page, exactly the old
//     `if(!window.tcXAttached)` flag, named after the `name` argument), and
//   - the ARRIVAL contract: a shared `window.__tcRebind` registry plus ONE
//     MutationObserver per page that replays every registered rebinder over
//     each element subtree added to the document, and every registered
//     removal rebinder over the parent an element was removed from. This is
//     what makes a script-bearing component work when it first arrives
//     inside a transport patch (htmx swaps, Datastar patches and any other
//     innerHTML) instead of only on `htmx:afterSettle` (the ComponentJS
//     review §7.1/§7.4, rows 523/526: an arrived instance's own script is
//     not a reliable binder. Under the demo's nonce-only CSP a fragment
//     script without the nonce never runs, a guarded body skips itself on
//     every later instance, the Datastar morph modes run a fragment script
//     twice, and a Datastar patch fires no htmx event).
//
// The arrival contract needs the singleton's script to have RUN once on the
// page: nothing else registers its rebinder. That is an instance rendered
// with the page, or an arriving instance whose own script the CSP lets run
// (a fragment rendered with the page's nonce). An instance that arrives
// before that, with a script the CSP blocks, is not bound.
//
// The `body` argument is the component's own JS, verbatim, exactly like
// ScriptComponent's — it keeps its own setup code and MUST register its
// rebinder through the injected helper when it wants re-activation:
//
//	__tcRebindRegister("RelativeTime", tcRelativeTimeTick);
//
// A rebinder receives one argument, the added element that is the root of an
// arrived subtree, and must:
//
//   - confine its work to that root, its descendants and (when the root lands
//     INSIDE an existing component) the component wrapper around it. It is
//     called once per added element, so a document-wide rescan per call turns
//     one large patch into added x live-element work; a document-wide pass
//     belongs to a timer or the initial call, never to the rebinder, and
//   - be idempotent per element (guard each element with a dataset flag or
//     use an idempotent operation — formatting a <time> twice is fine,
//     double-binding a listener is not).
//
// Registration is optional: scripts that cannot express a subtree rebinder
// simply do not call the helper and keep today's page-load-only behaviour.
//
// A script that must also react to content LEAVING registers a removal
// rebinder, which receives the element an element was removed from:
//
//	__tcRebindOnRemove("Palette", function(parent) { ... });
//
// It is needed only for state that points at a node: a patch that removes
// the selected option of an open palette adds nothing, so no arrival
// rebinder runs for it.
//
// The body runs inside ONE function scope that the writer emits around it,
// within the page guard's `if` block: nothing the body declares with `var`,
// `let`, `const` or a function declaration is a page global. A name that is
// meant to be public is assigned to `window` explicitly. The registries keep
// the registered functions alive, so registering from anywhere in the body
// is fine.
//
// The observer is installed lazily by the first singleton on the page and
// swallows per-rebinder errors, so one broken rebinder cannot stop the others.
// The nonce, refusal and error-label rules are ScriptComponent's (same
// omit-empty nonce rendering, ErrScriptCloseTag / ErrScriptCommentOpener).
func SingletonScriptComponent(nonce, name, body, errLabel string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !isJSIdentifier(name) {
			return fmt.Errorf("%s: %w", errLabel, ErrSingletonName)
		}

		return ScriptComponent(nonce, singletonScriptJS(name, body), errLabel).Render(ctx, w)
	})
}

// isJSIdentifier reports whether name is a plain ASCII JavaScript identifier
// (a letter or underscore, then letters, digits or underscores). Reserved
// words are not excluded: the name only ever appears inside `tc<name>Attached`.
func isJSIdentifier(name string) bool {
	if name == "" {
		return false
	}

	for i, r := range name {
		isDigit := r >= '0' && r <= '9'

		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case isDigit && i > 0:
		default:
			return false
		}
	}

	return true
}

// SingletonScriptJS returns the wrapped script body SingletonScriptComponent
// renders, for tests and for callers that need the text (goldens, string
// assertions).
func SingletonScriptJS(name, body string) string {
	return singletonScriptJS(name, body)
}

func singletonScriptJS(name, body string) string {
	var b strings.Builder

	b.WriteString("if(!window.tc" + name + "Attached){window.tc" + name + "Attached=true;")
	b.WriteString(singletonsPreamble)
	b.WriteString("(function(){\n")
	b.WriteString(body)
	// Newlines around the body: a body that ends in a line comment
	// (`window.x = true; // setup`) would otherwise comment the closer out
	// and leave a script that cannot execute.
	b.WriteString("\n})();\n}")

	return b.String()
}

// singletonsPreamble installs the shared rebinder registries and the one
// MutationObserver. Kept minified-adjacent: it is inlined into every
// singleton script on the page, and only the FIRST one executes it (the page
// guard wraps the whole block). Both registries exist before the body's
// first statement, so a body may register a removal rebinder before its
// first arrival rebinder (the command palette does); the first registration
// of either kind starts the observer.
const singletonsPreamble = `window.__tcRebindWatch=function(){if(window.__tcObserver)return;` +
	`window.__tcObserver=new MutationObserver(function(muts){` +
	`for(var i=0;i<muts.length;i++){var m=muts[i],a=m.addedNodes;` +
	`for(var j=0;j<a.length;j++){var n=a[j];` +
	`if(n.nodeType!==1)continue;` +
	`for(var k in window.__tcRebind){try{window.__tcRebind[k](n);}catch(e){}}}` +
	`var t=m.target;` +
	`if(m.removedNodes.length&&t&&t.nodeType===1){` +
	`for(var r in window.__tcRebindOnRemoveHooks){try{window.__tcRebindOnRemoveHooks[r](t);}catch(e){}}}}});` +
	`window.__tcObserver.observe(document.documentElement,{childList:true,subtree:true});};` +
	`window.__tcRebindRegister=function(n,f){window.__tcRebind=window.__tcRebind||{};window.__tcRebind[n]=f;window.__tcRebindWatch();};` +
	`window.__tcRebindOnRemove=function(r,f){window.__tcRebindOnRemoveHooks=window.__tcRebindOnRemoveHooks||{};window.__tcRebindOnRemoveHooks[r]=f;window.__tcRebindWatch();};`
