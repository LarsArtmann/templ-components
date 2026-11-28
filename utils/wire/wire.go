package wire

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/a-h/templ"
)

// Headers that let one HTTP handler serve both transports. A datastar fetch
// marks itself with HeaderDatastarRequest; its non-SSE HTML response is
// patched into the region named by HeaderDatastarSelector using the merge
// mode in HeaderDatastarMode (verified against the pinned v1.0.2 runtime —
// see docs/datastar-runtime-facts.md). htmx marks its requests with
// HeaderHXRequest and targets client-side via hx-target.
const (
	HeaderDatastarRequest           = "Datastar-Request"
	HeaderDatastarSelector          = "Datastar-Selector"
	HeaderDatastarMode              = "Datastar-Mode"
	HeaderDatastarUseViewTransition = "Datastar-Use-View-Transition"
	HeaderHXRequest                 = "Hx-Request"
)

// Transport selects the client-side runtime that executes an Action.
type Transport string

const (
	// TransportUnspecified is the zero value. It resolves to TransportHTMX —
	// the library default (ADR-0030) — so plain Action literals stay ergonomic.
	TransportUnspecified Transport = ""
	// TransportHTMX wires via hx-* attributes (htmx 2.x trigger engine).
	TransportHTMX Transport = "htmx"
	// TransportDatastar wires via data-on:* attributes (@get/@post expressions).
	TransportDatastar Transport = "datastar"
)

// TransportIsValid reports whether t is a defined transport (the zero value
// counts as defined: it means "use the library default").
func TransportIsValid(t Transport) bool {
	switch t {
	case TransportUnspecified, TransportHTMX, TransportDatastar:
		return true
	default:
		return false
	}
}

// Method is the HTTP method of the wired exchange.
type Method string

const (
	// MethodUnspecified is the zero value. It resolves to MethodGet, the
	// safe default in both dialects.
	MethodUnspecified Method = ""
	MethodGet         Method = "get"
	MethodPost        Method = "post"
	MethodPut         Method = "put"
	MethodPatch       Method = "patch"
	MethodDelete      Method = "delete"
)

// MethodIsValid reports whether m is a defined method (the zero value counts
// as defined: it means "use the GET default").
func MethodIsValid(m Method) bool {
	switch m {
	case MethodUnspecified, MethodGet, MethodPost, MethodPut, MethodPatch, MethodDelete:
		return true
	default:
		return false
	}
}

// Event is the DOM event that triggers the wired exchange.
type Event string

const (
	// EventUnspecified is the zero value. Under htmx it is omitted so the
	// trigger engine applies its element defaults (click on buttons, submit
	// on forms, change on inputs). Under Datastar it resolves to click,
	// because data-on: requires an explicit event key.
	EventUnspecified Event = ""
	EventClick       Event = "click"
	EventSubmit      Event = "submit"
	EventChange      Event = "change"
	EventInput       Event = "input"
	EventKeyDown     Event = "keydown"
	EventKeyUp       Event = "keyup"
	EventFocus       Event = "focus"
	EventBlur        Event = "blur"
)

// EventIsValid reports whether e is a defined event (the zero value counts
// as defined: it means "use the dialect default").
func EventIsValid(e Event) bool {
	switch e {
	case EventUnspecified, EventClick, EventSubmit, EventChange, EventInput,
		EventKeyDown, EventKeyUp, EventFocus, EventBlur:
		return true
	default:
		return false
	}
}

// ContentType selects how field values travel to the server. It mirrors the
// Datastar fetch action's contentType option (verified against the pinned
// v1.0.3 bundle — see docs/datastar-runtime-facts.md); htmx ignores it
// because hx-* requests serialize the enclosing form natively.
type ContentType string

const (
	// ContentTypeUnspecified is the zero value. It resolves to ContentTypeJSON
	// (the Datastar runtime default: all signals as a JSON body).
	ContentTypeUnspecified ContentType = ""
	// ContentTypeJSON sends the Datastar signals object as a JSON body — the
	// runtime default.
	ContentTypeJSON ContentType = "json"
	// ContentTypeForm serializes the enclosing <form>'s fields: HTML5
	// constraint validation gates the request, the submitter button's
	// name/value is appended, enctype="multipart/form-data" sends a FormData
	// body (file uploads), anything else sends application/x-www-form-
	// urlencoded, and GET requests carry the fields as query parameters.
	// This is the Datastar twin of htmx's native form serialization — the
	// piece that makes whole-form submission transport-symmetric.
	ContentTypeForm ContentType = "form"
)

// ContentTypeIsValid reports whether c is a defined content type (the zero
// value counts as defined: it means "use the runtime default").
func ContentTypeIsValid(c ContentType) bool {
	switch c {
	case ContentTypeUnspecified, ContentTypeJSON, ContentTypeForm:
		return true
	default:
		return false
	}
}

// Action describes one client-initiated hypermedia exchange in transport
// dialects' common subset: a method on a URL, triggered by a DOM event,
// patching a target region.
type Action struct {
	// Transport selects the attribute dialect. Zero value renders as htmx.
	Transport Transport
	// Method is the HTTP verb. Zero value renders as GET in BOTH dialects
	// (hx-get / @get): an Action literal that omits Method silently turns a
	// write into a read. Set Method explicitly on every mutating action
	// (usually MethodPost); rely on the default only for reads (filters,
	// searches, fragment loads).
	Method Method
	// URL is the exchange endpoint. An empty URL wires nothing (Attributes
	// returns nil) — a component rendered without a backend endpoint must
	// stay inert, not emit a broken binding.
	URL string
	// Event is the triggering DOM event. Zero value uses the dialect default.
	Event Event
	// Target is the region to patch. Under htmx it renders as hx-target.
	// Under Datastar it is intentionally NOT rendered: Datastar v1.0.2 fetch
	// actions accept no target option — targeting is response-driven (see
	// HeaderDatastarSelector) or id-matched (a fragment root whose id equals
	// the target id patches it in the default outer mode). Handlers honor it
	// by echoing the selector back on HeaderDatastarSelector.
	Target string
	// ContentType selects how field values travel to the server. Under
	// Datastar, ContentTypeForm renders {contentType: 'form'} so the action
	// serializes the enclosing form's fields (validation gate, submitter
	// name/value, enctype-aware body); the zero value and ContentTypeJSON use
	// the runtime default (signals as JSON). htmx ignores this field — hx-*
	// requests serialize the enclosing form natively either way.
	ContentType ContentType
	// Selector selects which form serializes under Datastar ContentTypeForm:
	// rendered as the fetch option {selector: '<sel>'}, the runtime resolves
	// the enclosing form via that selector instead of the action element's
	// closest form (bundle-decoded: the option is read ONLY in the
	// form-encoding branch). It does NOT target patches — the pinned runtime
	// reads patch targeting exclusively from the datastar-selector response
	// header (browser-proven 2026-10-02: a client {selector} left a
	// header-less patch inert; see docs/datastar-runtime-facts.md) or from the
	// fragment root's id (outer/replace default). Use wire.Handler(PatchTarget)
	// server-side instead. Empty renders nothing (closest form).
	Selector string
	// Swap is the region-merge style for the exchange — how the response is
	// inserted relative to the target. It reuses the server-side PatchMode
	// vocabulary (the SAME enum as PatchTarget.Mode). Like Target, its effect
	// is transport-asymmetric (ADR-0036): under htmx it renders hx-swap
	// (innerHTML/outerHTML/afterbegin/…) client-side; under Datastar the
	// runtime reads the merge mode EXCLUSIVELY from the datastar-mode response
	// header (browser-proven 2026-10-02: a client {mode} option is ignored —
	// earlier bundles' contrary claim was a string-level misread, corrected in
	// docs/datastar-runtime-facts.md), so Swap renders nothing there and the
	// wire.Handler(PatchTarget.Mode) owns the mode. The zero value renders
	// nothing: htmx's default swap and the wire.Handler default mode are both
	// "inner", so an unspecified Swap behaves identically under both runtimes.
	//
	// Six modes map 1:1 (inner, outer, before, append, prepend, after, and
	// remove ↔ htmx delete); PatchModeReplace (Datastar-only) degrades to the
	// closest htmx style (outerHTML). Unknown values render nothing.
	Swap PatchMode
	// DebounceMS delays the wired exchange until the event has stopped
	// firing for this many milliseconds — the auto-submit filter-input
	// pattern. htmx renders it as the delay:<n>ms trigger modifier (plus
	// `changed` on value events — input, change, keyup — so an unchanged
	// value never re-requests); Datastar renders it as the __debounce.<n>ms
	// event modifier (spelling decoded from the pinned v1.0.3 bundle — see
	// docs/datastar-runtime-facts.md). Zero (the default) emits no debounce.
	// The modifier requires an explicit Event in BOTH dialects: with no
	// event trigger it is dropped (htmx cannot hang a delay on its implicit
	// default trigger; Datastar matches so the modifier never silently
	// re-targets the defaulted click).
	DebounceMS int
	// ThrottleMS bounds the wired exchange to at most one per this many
	// milliseconds — the rate-limit sibling of DebounceMS (throttle fires
	// immediately and then at most once per window; debounce waits for quiet).
	// htmx renders it as the throttle:<n>ms trigger modifier; Datastar as the
	// __throttle.<n>ms attribute-name modifier (bundle-decoded from the pinned
	// v0.6.1 bundle: duration parsing identical to debounce; the runtime's
	// noleading/trailing sub-modifiers are not modeled — the htmx-compatible
	// leading+trailing default is kept). Requires an explicit Event in both
	// dialects, like DebounceMS — an orphan modifier is dropped. htmx
	// documents delay and throttle as mutually
	// exclusive; setting both renders both (Datastar pipelines them
	// delay-then-throttle) — prefer one.
	ThrottleMS int
	// PushURL asks htmx to update the browser URL with each request
	// (hx-push-url="true"), so a search result page is shareable and Reload
	// repeats it. Datastar has no equivalent and ignores the field.
	PushURL bool
	// PreventDefault suppresses the triggering event's native default action
	// in the Datastar dialect (the __prevent event modifier). The runtime
	// auto-preventDefaults ONLY form+submit — decoded from the pinned v1.0.3
	// bundle — so a wired <a href> would otherwise BOTH patch and navigate,
	// and a wired submit button would double-submit. Set it on actions wired
	// onto anchors whose href is the no-JS fallback (NavLink, Calendar
	// MonthNav): it is the semantic twin of htmx's automatic interception of
	// hx-* clicks, which is why htmx ignores this field. Do NOT set it on
	// checkbox/radio/change wirings: preventDefault there would cancel the
	// native toggle/commit that htmx keeps.
	PreventDefault bool
	// Interval polls the endpoint on a repeating duration ("10s", "500ms",
	// "2m", "1h") — the polling pattern. NormalizedInterval converts m/h to
	// seconds (both runtimes would misparse them as milliseconds) and an
	// empty Interval means no polling. htmx renders it as the "every <n>"
	// hx-trigger token; Datastar as the data-on-interval__duration.<n>
	// attribute (bundle-decoded grammar). When Interval or Reveal is set and
	// Event is not, no event trigger is rendered — an interval-only Action
	// stays a pure poller instead of also firing on click.
	Interval string
	// Reveal fires the exchange when the element scrolls into view (the
	// lazy-load pattern). Nil (the zero value) means no reveal trigger.
	// htmx renders "revealed" (the zero Reveal) or explicit intersect
	// modifiers; Datastar renders data-on-intersect with its modifier set
	// (bundle-decoded). Reveal.Exit is Datastar-only — htmx degrades to the
	// entry trigger.
	Reveal *Reveal
	// Headers adds request headers to the exchange — auth tokens, CSRF
	// headers, correlation IDs. Both dialects: htmx renders hx-headers (a
	// JSON object, key-sorted for deterministic output); Datastar merges the
	// object into the fetch call via the ONE options object's headers key
	// (bundle-verified: Object.assign into the outgoing headers).
	Headers map[string]string
	// Payload overrides the request body. The STRING is rendered verbatim
	// and the two runtimes interpret it DIFFERENTLY (documented asymmetry):
	// htmx renders hx-vals, whose value is a JSON OBJECT of form params
	// ({"id": 3}); Datastar renders the payload option, whose value is the
	// RAW request body ('…'). Consumers must author the string for their
	// dialect or set it only on actions they know are single-dialect.
	Payload string
	// SignalsFilter narrows which signals ride a Datastar request body:
	// rendered as the fetch option filterSignals {include: /…/} — one
	// regex alternation of the escaped patterns. Datastar-only (htmx has no
	// signal tree to filter — the ignore row documents that); nil/empty
	// keeps the runtime default (include everything, exclude _-local
	// signals — see runtime-facts "verified present, unmodeled").
	SignalsFilter []string
	// OpenWhenHidden continues the exchange while the tab is hidden.
	// Datastar-only (htmx keeps polling via its own trigger machinery — the
	// ignore row documents that). Rendered ONLY when it differs from the
	// runtime default: @get defaults to false (emit true to opt in), every
	// write method defaults to true (emit false to opt out).
	OpenWhenHidden bool
}

// Attributes renders the action as templ attributes in the transport's
// dialect. It returns nil when the URL is empty (no wiring) so the result
// can always be spread into templ attribute position.
func (a Action) Attributes() templ.Attributes {
	if a.URL == "" {
		return nil
	}

	if a.transport() == TransportDatastar {
		return a.datastarAttributes()
	}

	return a.htmxAttributes()
}

// transport resolves the zero value to the library default.
func (a Action) transport() Transport {
	if a.Transport == TransportDatastar {
		return TransportDatastar
	}

	return TransportHTMX
}

// htmxAttributes renders hx-get/hx-post/..., optional hx-trigger, hx-target.
func (a Action) htmxAttributes() templ.Attributes {
	method := htmxMethod(a.Method)

	attrs := templ.Attributes{
		"hx-" + method: a.URL,
	}

	if trigger := a.htmxTrigger(); trigger != "" {
		attrs["hx-trigger"] = trigger
	}

	if a.Target != "" {
		attrs["hx-target"] = a.Target
	}

	if a.PushURL {
		attrs["hx-push-url"] = "true"
	}

	if style := htmxSwapStyle(a.Swap); style != "" {
		attrs["hx-swap"] = style
	}

	if len(a.Headers) > 0 {
		attrs["hx-headers"] = sortedJSON(a.Headers)
	}

	if a.Payload != "" {
		attrs["hx-vals"] = a.Payload
	}

	return attrs
}

// datastarAttributes renders data-on:<event>="@<method>('<url>', <opts>)"
// plus one attribute per configured trigger source (interval, reveal).
func (a Action) datastarAttributes() templ.Attributes {
	attrs := templ.Attributes{}

	// An interval/reveal-only Action (Event left at its zero value) must not
	// also fire on click: the event attribute renders only when the action
	// actually declares an event trigger.
	hasEventTrigger := a.Event != EventUnspecified && EventIsValid(a.Event)

	if a.Event != EventUnspecified || (a.Interval == "" && a.Reveal == nil) {
		event := string(a.Event)
		if !hasEventTrigger {
			event = string(EventClick)
		}

		key := "data-on:" + event
		if a.PreventDefault {
			key += "__prevent"
		}

		// Debounce/throttle are event-trigger modifiers: they attach only to
		// an EXPLICIT, valid event trigger. An orphan modifier (no event, no
		// interval/reveal) is dropped — matching htmx, where hx-trigger needs
		// the event name to hang modifiers on — so the dialects never
		// disagree about whether the modifier applies (pinned by
		// TestTriggerModifiersRequireAnEventTrigger).
		if hasEventTrigger && a.DebounceMS > 0 {
			key += fmt.Sprintf("__debounce.%dms", a.DebounceMS)
		}

		if hasEventTrigger && a.ThrottleMS > 0 {
			key += fmt.Sprintf("__throttle.%dms", a.ThrottleMS)
		}

		attrs[key] = datastarActionExpr(a)
	}

	maps.Copy(attrs, a.datastarTriggerAttrs())

	if len(attrs) == 0 {
		return nil
	}

	return attrs
}

// method resolves the zero value (and, defensively, unknown values) to GET.
func (a Action) method() Method {
	if MethodIsValid(a.Method) && a.Method != MethodUnspecified {
		return a.Method
	}

	return MethodGet
}

// htmxMethod maps to the hx-<method> suffix, falling back to get.
func htmxMethod(m Method) string {
	if MethodIsValid(m) && m != MethodUnspecified {
		return string(m)
	}

	return string(MethodGet)
}

// datastarActionExpr builds a @<method>('<url>') expression, appending a single
// options object ({selector, contentType}) when the action selects them — the
// only non-default options the runtime actually reads (contentType is read on
// every request; selector ONLY in the form-encoding branch, where it picks
// which form serializes). Patch mode and target are response-header driven
// (Datastar-Mode / Datastar-Selector) and never appear here — the pinned
// runtime ignores client options for both (browser-proven 2026-10-02; see
// docs/datastar-runtime-facts.md). JSON is the runtime default and is
// omitted; unknown values degrade to the default.
//
// All options travel in ONE object literal, never several: the pinned bundle's
// action dispatcher invokes apply(ctx, url, opts) with spread arguments, so a
// SECOND object argument is silently ignored (the runtime reads exactly one
// options object). Emitting separate objects — the earlier shape — dropped form
// encoding whenever a Selector was also set.
//
// Single quotes are escaped so a URL, selector, or mode cannot inject into the
// expression (mirrors the datastar package's actionExpr).
func datastarActionExpr(a Action) string {
	var opts []string

	if a.Selector != "" && a.ContentType == ContentTypeForm {
		opts = append(opts, fmt.Sprintf("selector: '%s'", escapeSingleQuotes(a.Selector)))
	}

	if a.ContentType == ContentTypeForm {
		opts = append(opts, "contentType: 'form'")
	}

	if len(a.Headers) > 0 {
		opts = append(opts, "headers: "+sortedJSON(a.Headers))
	}

	if a.Payload != "" {
		opts = append(opts, fmt.Sprintf("payload: '%s'", escapeSingleQuotes(a.Payload)))
	}

	if len(a.SignalsFilter) > 0 {
		opts = append(opts, fmt.Sprintf("filterSignals: {include: /%s/}", signalsFilterRegex(a.SignalsFilter)))
	}

	// OPT-IN ONLY: emit openWhenHidden: true; the zero value keeps the
	// runtime's per-method default (false for @get, true for writes —
	// bundle decode, runtime-facts fetch-options destructure) and renders
	// nothing, keeping every existing expression byte-identical.
	if a.OpenWhenHidden {
		opts = append(opts, "openWhenHidden: true")
	}

	base := fmt.Sprintf("@%s('%s')", a.method(), escapeSingleQuotes(a.URL))
	if len(opts) == 0 {
		return base
	}

	return fmt.Sprintf("@%s('%s', {%s})", a.method(), escapeSingleQuotes(a.URL), strings.Join(opts, ", "))
}

// sortedJSON marshals a string map with SORTED keys: encoding/json/v2 does
// not sort map keys, and both rendered outputs (hx-headers, the datastar
// headers option) are pinned byte-for-byte by tests — map iteration order
// would make those pins flaky.
func sortedJSON(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, fmt.Sprintf("%q:%q", key, m[key]))
	}

	return "{" + strings.Join(pairs, ",") + "}"
}

// signalsFilterRegex builds ONE regex-literal alternation from the patterns,
// escaping regex metacharacters and the literal's own delimiter (/) so a
// pattern cannot terminate the regex or inject flags. Datastar's default
// include is /.*/ — a filter here REPLACES it, so patterns are the full
// include list.
func signalsFilterRegex(patterns []string) string {
	escaped := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		pattern = strings.ReplaceAll(pattern, `\`, `\\`)
		pattern = strings.ReplaceAll(pattern, `/`, `\/`)
		escaped = append(escaped, pattern)
	}

	return strings.Join(escaped, "|")
}

// escapeSingleQuotes makes a value safe inside a single-quoted JS string
// literal embedded in a data-on expression.
func escapeSingleQuotes(value string) string {
	return strings.ReplaceAll(value, `'`, `\'`)
}

// htmxSwapStyles maps the shared PatchMode vocabulary onto htmx hx-swap styles.
// PatchModeReplace is Datastar-only (a morphing replaceWith) and degrades to
// htmx's closest style, outerHTML.
//
//nolint:gochecknoglobals // immutable lookup table
var htmxSwapStyles = map[PatchMode]string{
	PatchModeInner:   "innerHTML",
	PatchModeOuter:   "outerHTML",
	PatchModeBefore:  "beforebegin",
	PatchModePrepend: "afterbegin",
	PatchModeAppend:  "beforeend",
	PatchModeAfter:   "afterend",
	PatchModeRemove:  "delete",
	PatchModeReplace: "outerHTML",
}

// htmxSwapStyle resolves Swap to an htmx hx-swap style, or "" when unset or
// unknown (render no hx-swap, use htmx's innerHTML default).
func htmxSwapStyle(swap PatchMode) string {
	if !PatchModeIsValid(swap) || swap == PatchModeUnspecified {
		return ""
	}

	return htmxSwapStyles[swap]
}
