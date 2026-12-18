package wire

import "net/http"

// PatchMode is the merge mode the Datastar runtime applies when patching a
// non-SSE HTML response into the region named by HeaderDatastarSelector. The
// value set is verified against the pinned v1.0.2 runtime bundle — see
// docs/datastar-runtime-facts.md.
type PatchMode string

const (
	// PatchModeUnspecified is the zero value. Handler resolves it to
	// PatchModeInner — the least destructive mode that still replaces the
	// region's content.
	PatchModeUnspecified PatchMode = ""
	PatchModeInner       PatchMode = "inner"
	PatchModeOuter       PatchMode = "outer"
	PatchModePrepend     PatchMode = "prepend"
	PatchModeAppend      PatchMode = "append"
	PatchModeBefore      PatchMode = "before"
	PatchModeAfter       PatchMode = "after"
	PatchModeReplace     PatchMode = "replace"
	// PatchModeRemove deletes the matched element(s) from the DOM instead of
	// patching content into them — the runtime's eighth mode (the pinned
	// bundle's mode set is ["remove","outer","inner","replace","prepend",
	// "append","before","after"]). Use it to retract a region, e.g. dismissing
	// a card.
	PatchModeRemove PatchMode = "remove"
)

// PatchModeIsValid reports whether m is a merge mode of the pinned Datastar
// runtime (the zero value counts as defined: it means "use the inner
// default").
func PatchModeIsValid(m PatchMode) bool {
	switch m {
	case PatchModeUnspecified, PatchModeInner, PatchModeOuter, PatchModePrepend,
		PatchModeAppend, PatchModeBefore, PatchModeAfter, PatchModeReplace,
		PatchModeRemove:
		return true
	default:
		return false
	}
}

// mode resolves the zero value to the Handler default.
func (m PatchMode) mode() PatchMode {
	if PatchModeIsValid(m) && m != PatchModeUnspecified {
		return m
	}

	return PatchModeInner
}

// PatchTarget describes where a Datastar caller patches a fragment response.
// htmx callers do not need it: hx-target already named the region client-side.
type PatchTarget struct {
	// Selector is the CSS selector of the patch region, e.g. "#out".
	Selector string
	// Mode is the merge mode. Zero value renders as inner.
	Mode PatchMode
	// UseViewTransitions wraps this patch in the browser's View Transitions
	// API (document.startViewTransition) — the animated same-document
	// cross-fade/slide vocabulary. Response-header driven like everything
	// else: Handler stamps HeaderDatastarUseViewTransition and the runtime
	// turns it into the useViewTransition dataline (bundle-decoded from the
	// pinned v0.6.1 bundle: the header name is the kebab-cased dataline name;
	// the value coerces through a boolean check). It is patch-scoped — per
	// request, not per page — which is the deliberate contrast to htmx's
	// global htmx.ViewTransitions config flag.
	UseViewTransitions bool
}

// IsDatastar reports whether the request was issued by the Datastar runtime
// (any fetch action marks itself with HeaderDatastarRequest).
func IsDatastar(r *http.Request) bool {
	return r.Header.Get(HeaderDatastarRequest) != ""
}

// IsHTMX reports whether the request was issued by htmx (every htmx AJAX
// request carries HeaderHXRequest).
func IsHTMX(r *http.Request) bool {
	return r.Header.Get(HeaderHXRequest) != ""
}

// FragmentContentType is the Content-Type Handler presets for a wrapped
// response that carries none. It matches what the runtime requires of a
// non-stream patch response.
const FragmentContentType = "text/html; charset=utf-8"

// Handler wraps next so one endpoint serves every caller of a wired fragment:
//
//   - Datastar callers receive HeaderDatastarSelector/HeaderDatastarMode
//     response headers targeting target — Datastar fetch actions have no
//     client-side target option, so the response owns the targeting.
//   - htmx and plain callers pass through untouched: htmx targets client-side
//     via hx-target, and a plain navigation just renders the fragment.
//
// An empty target.Selector degrades gracefully: no routing headers are set,
// so the Datastar runtime falls back to its default id-matched patching (a
// fragment root whose id equals the caller's element id).
//
// The wrapped handler answers with an HTML fragment, so Handler presets
// Content-Type to text/html when the response carries none; a handler that
// sets its own value still wins (a header is only serialized at the first
// write). Without a Content-Type Go sniffs the body, and a fragment that
// starts with an element outside the HTML sniff list (<span>, <ul>, <form>,
// <section>, <nav>, ...) leaves as text/plain: the pinned Datastar runtime
// applies a non-stream response only when its Content-Type includes
// text/html, so such a patch is dropped without an error (htmx is immune, it
// overrides the MIME type of every response).
//
//	mux.Handle("/api/fragment", wire.Handler(wire.PatchTarget{
//		Selector: "#out",
//	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//		w.Header().Set("Content-Type", "text/html; charset=utf-8")
//		componentOr500(w, r, fragment())
//	})))
func Handler(target PatchTarget, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", FragmentContentType)
		}

		if IsDatastar(r) {
			if target.Selector != "" {
				w.Header().Set(HeaderDatastarSelector, target.Selector)
				w.Header().Set(HeaderDatastarMode, string(target.Mode.mode()))
			}

			if target.UseViewTransitions {
				w.Header().Set(HeaderDatastarUseViewTransition, "true")
			}
		}

		next.ServeHTTP(w, r)
	})
}
