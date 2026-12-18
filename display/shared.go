package display

import (
	"strconv"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

// MutedTextClass is the shared Tailwind class string for secondary/muted text
// (Card subtitle, PageHeader subtitle, SectionHeading subtitle, EmptyState
// description). On a light page background that is not near-white, gray-500
// drops below WCAG AA; the components expose a per-part class for that case
// (CardProps.SubtitleClass, PageHeaderProps.SubtitleClass,
// SectionHeadingProps.SubTitleClass, EmptyStateProps.DescriptionClass), and
// custom text composes the constant directly:
//
//	utils.Class(display.MutedTextClass, "text-gray-700 dark:text-gray-300")
//
// Consumer classes are merged LAST so they win via tailwind-merge.
const MutedTextClass = "text-sm text-gray-500 dark:text-gray-400"

// mutedTextClass is the package-local name of MutedTextClass.
const mutedTextClass = MutedTextClass

// Motion class constants — re-exported from utils for backward compatibility.
// Use utils.TransitionFast, utils.TransitionNormal, etc. directly in new code.
const (
	transitionFast      = utils.TransitionFast
	transitionNormal    = utils.TransitionNormal
	transitionColors    = utils.TransitionColors
	transitionTransform = utils.TransitionTransform
)

// OverlayKind identifies whether an overlay is a Modal or a Drawer.
type OverlayKind string

const (
	// OverlayModal is the kind for Modal overlays.
	OverlayModal OverlayKind = "modal"
	// OverlayDrawer is the kind for Drawer overlays.
	OverlayDrawer OverlayKind = "drawer"
)

// componentName returns the capitalized name used in generated JS function names
// (tcOpenModal, tcCloseDrawer, etc.). Unknown kinds fall back to "Overlay".
func (k OverlayKind) componentName() string {
	switch k {
	case OverlayModal:
		return "Modal"
	case OverlayDrawer:
		return "Drawer"
	default:
		return "Overlay"
	}
}

// overlayShellProps parameterizes the shared <dialog>-based shell used by
// Modal and Drawer. The native <dialog> element provides focus trapping,
// Escape-to-close, focus restore, top-layer rendering, and ::backdrop —
// so the shell is minimal: just the dialog element, its visual classes,
// and a tiny script for auto-open and click delegation.
type overlayShellProps struct {
	id          string
	open        bool
	title       string
	ariaLabel   string
	kind        OverlayKind
	nonce       string
	dialogClass string           // Tailwind classes for the <dialog> element (visual panel)
	side        DrawerSide       // only for Drawer; zero value for Modal
	attrs       templ.Attributes // consumer extra HTML attributes from BaseProps.Attrs
}

// overlayDialogJS generates the minimal JavaScript for a <dialog>-based overlay.
// The native <dialog> API provides focus trapping, Escape-to-close, focus
// restore, and top-layer rendering — so the JS is just:
//   - tcOpen{Name}(id) / tcClose{Name}(id): thin wrappers for backward compat
//   - Document-level click delegation for [data-tc-overlay-trigger] buttons:
//     a CSP-safe declarative open trigger (no inline onclick) that opens the
//     dialog whose ID the attribute carries. Registered once per page via a
//     singleton guard, so Modal + Drawer on the same page add one listener.
//   - Per-instance IIFE: auto-open if data-tc-open is set, click delegation
//     for [data-tc-close] buttons and pointer-based backdrop-click-to-close
//
// Backdrop dismissal is detected by POINTER POSITION, never by event.target:
// the ::backdrop is a pseudo-element of the dialog, so backdrop clicks do
// target the dialog — but so do clicks on the dialog's own padding and on the
// gaps between its children. A target check therefore closes the dialog when
// the user clicks inside it (Modern Web Guidance, `dialog`). Press and release
// must both land outside, so a text-selection drag ending on the backdrop does
// not dismiss.
//
// closedby="any" on the element is the declarative equivalent (progressive
// enhancement: Safari lacks it, and the pointer path above covers every
// browser), so the two can coexist — close() on a closed dialog is a no-op.
func overlayDialogJS(id, componentName string) string {
	guard := "window.tcOverlay" + componentName + "Attached"
	escapedID := strconv.Quote(id)

	return "if(!" + guard + "){" + guard + "=true;" +
		"window.tcOpen" + componentName + "=function(id){" +
		"var d=document.getElementById(id);" +
		"if(d&&typeof d.showModal==='function')d.showModal();" +
		"};" +
		"window.tcClose" + componentName + "=function(id){" +
		"var d=document.getElementById(id);if(d)d.close();" +
		"};" +
		"}" +
		"if(!window.tcOverlayTriggerAttached){window.tcOverlayTriggerAttached=true;" +
		"document.addEventListener('click',function(e){" +
		"var b=e.target.closest('[data-tc-overlay-trigger]');if(!b)return;" +
		"var d=document.getElementById(b.getAttribute('data-tc-overlay-trigger'));" +
		"if(d&&!d.open&&typeof d.showModal==='function')d.showModal();" +
		"});}" +
		"(function(id){" +
		"var d=document.getElementById(id);if(!d)return;" +
		"if(d.hasAttribute('data-tc-open')&&!d.open)d.showModal();" +
		dialogBackdropOutsideJS() +
		"d.addEventListener('click',function(e){" +
		"if(e.target.closest('[data-tc-close]'))d.close();" +
		"});" +
		backdropDismissJS("d") +
		"})(" + escapedID + ");\n"
}

// dialogBackdropOutsideJS declares tcOutside(e, dlg), the shared predicate
// behind every <dialog> backdrop dismissal in this package (Modal, Drawer,
// CommandPalette, Lightbox).
//
// It tests the POINTER POSITION, not event.target. The ::backdrop is a
// pseudo-element of the dialog, so backdrop presses do target the dialog — but
// so do presses on the dialog's own padding and on the gaps between its
// children, which made a target check close overlays when the user clicked
// inside them (Modern Web Guidance, `dialog`).
func dialogBackdropOutsideJS() string {
	return "function tcOutside(e,dlg){var r=dlg.getBoundingClientRect();" +
		"return e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom;}"
}

// backdropDismissJS wires press-and-release-outside dismissal for one dialog
// held in the JS variable ref. The IIFE wrapper gives every dialog its own
// press flag (two overlays on one page must not share it), and requiring BOTH
// the press and the release to land outside means a text-selection drag that
// happens to end on the backdrop does not dismiss the overlay. Callers must
// emit dialogBackdropOutsideJS once before using this (same scope).
func backdropDismissJS(ref string) string {
	return "(function(dlg){var pressed=false;" +
		"dlg.addEventListener('pointerdown',function(e){pressed=tcOutside(e,dlg);});" +
		"dlg.addEventListener('pointerup',function(e){" +
		"if(pressed&&tcOutside(e,dlg))dlg.close();});" +
		"})(" + ref + ");"
}

// overlayScriptComponent renders a <script nonce="..."> tag containing the
// overlay JS. It writes directly to the output buffer to bypass templ's
// script-context sanitization (which would JSON-encode the JS string).
// The nonce is HTML-attribute-escaped to prevent attribute-boundary breakage
// from a caller-supplied value containing quotes or angle brackets.

// overlayScriptComponent renders the overlay (modal/drawer) JS in a CSP-safe
// <script nonce> tag.
func overlayScriptComponent(nonce, id, componentName string) templ.Component {
	return utils.ScriptComponent(nonce, overlayDialogJS(id, componentName), "overlay script")
}

// copyButtonJS returns the singleton JavaScript for clipboard copy via event
// delegation. Listens for clicks on [data-tc-copy] buttons, copies the text
// via navigator.clipboard.writeText (with a document.execCommand fallback for
// non-secure HTTP contexts or older browsers), temporarily swaps the visible
// label, and announces the copy through the sibling [data-tc-copy-status]
// live region — live semantics must stay OUTSIDE the interactive element
// (achecker aria_descendant_valid).
func copyButtonJS() string {
	return `if(!window.tcCopyAttached){window.tcCopyAttached=true;` +
		`function tcSwapLabel(el,label,original){` +
		`if(el)el.textContent=label;` +
		`setTimeout(function(){if(el)el.textContent=original;},2000);}` +
		`function tcAnnounceCopy(btn,label){` +
		`var st=btn.nextElementSibling;st=st&&st.hasAttribute('data-tc-copy-status')?st:null;` +
		`if(st){st.textContent=label;setTimeout(function(){st.textContent='';},2000);}}` +
		`function tcFallbackCopy(text,done){` +
		`var ta=document.createElement('textarea');ta.value=text;` +
		`ta.style.cssText='position:fixed;top:-9999px;left:-9999px';` +
		`document.body.appendChild(ta);ta.focus();ta.select();` +
		`try{document.execCommand('copy');done();}catch(e){}` +
		`document.body.removeChild(ta);}` +
		`document.addEventListener('click',function(e){` +
		`var btn=e.target.closest('[data-tc-copy]');if(!btn)return;` +
		`e.preventDefault();` +
		`var text=btn.getAttribute('data-tc-copy');` +
		`var label=btn.getAttribute('data-tc-copy-label')||'Copied!';` +
		`var labelEl=btn.querySelector('[data-tc-copy-text]');` +
		`var original=labelEl?labelEl.textContent:'';` +
		`var done=function(){tcSwapLabel(labelEl,label,original);tcAnnounceCopy(btn,label);};` +
		`if(navigator.clipboard&&navigator.clipboard.writeText){` +
		`navigator.clipboard.writeText(text).then(done).catch(function(){tcFallbackCopy(text,done);});}` +
		`else{tcFallbackCopy(text,done);}` +
		`});}` +
		"\n"
}

// copyButtonScriptComponent renders a <script nonce="..."> tag containing the
// clipboard copy JS. Singleton — only the first CopyButton on the page injects
// executable code; subsequent instances skip via the window.tcCopyAttached guard.
func copyButtonScriptComponent(nonce string) templ.Component {
	return utils.ScriptComponent(nonce, copyButtonJS(), "copy button script")
}

// CopyButtonScript mounts the clipboard-copy delegation script ONCE from the
// page shell. A fragment is not a dependable script carrier: whether a script
// inside swapped or patched HTML runs depends on the transport and on the
// page's CSP (under a nonce-only CSP one without the nonce is blocked), so a
// CopyButton that arrives in a fragment must not depend on its own script.
// The shell mounts this script once; it delegates at document level, so it
// covers every button, present or future. Pair it with CopyButtonProps.NoScript
// on the buttons. Empty nonce omits the attribute (strict-CSP safe).
func CopyButtonScript(nonce string) templ.Component {
	return copyButtonScriptComponent(nonce)
}

// imageFallbackJS returns the singleton JavaScript for image fallback source
// swapping. Uses event capture (true) because the error event does not bubble.
// When an img with data-tc-img-fallback fails to load, the src is swapped to
// the fallback and the attribute is removed to prevent infinite loops.
func imageFallbackJS() string {
	return `if(!window.tcImageFallbackAttached){window.tcImageFallbackAttached=true;` +
		`document.addEventListener('error',function(e){` +
		`var img=e.target;` +
		`if(img&&img.dataset&&img.dataset.tcImgFallback){` +
		`img.onerror=null;` +
		`img.src=img.dataset.tcImgFallback;` +
		`delete img.dataset.tcImgFallback;` +
		`}` +
		`},true);}` +
		"\n"
}

// imageFallbackScriptComponent renders a <script nonce="..."> tag containing
// the image fallback JS. Singleton — only injected when at least one Image
// with FallbackSrc is rendered on the page.
func imageFallbackScriptComponent(nonce string) templ.Component {
	return utils.ScriptComponent(nonce, imageFallbackJS(), "image fallback script")
}

// relativeTimeJS returns the singleton JavaScript body for live-updating
// relative timestamps, for utils.SingletonScriptComponent. Uses the native
// Intl.RelativeTimeFormat API for localization. Runs every 30 seconds via
// setInterval (one document-wide pass per tick, one formatter per language);
// newly-arrived <time> elements are formatted through the writer's rebinder
// registry, which hands the rebinder the arrived subtree root so an arrival
// costs only that subtree, never a document scan per arrived element (the
// MutationObserver covers htmx swaps AND Datastar patches — the former
// htmx:afterSettle listener only covered htmx). The body keeps its own
// function scope: none of its names is a page global.
func relativeTimeJS() string {
	return `(function(){` +
		`var tcRTFLang=null,tcRTF=null;` +
		`function tcRelativeTimeFormatter(){var lang=document.documentElement.lang||'en';if(lang!==tcRTFLang){tcRTFLang=lang;tcRTF=new Intl.RelativeTimeFormat(lang,{numeric:'auto'});}return tcRTF;}` +
		`function tcRelativeTimeFormat(el){` +
		`var diff=(new Date(el.getAttribute('datetime'))-Date.now())/1000;` +
		`var abs=Math.abs(diff),val,unit;` +
		`if(abs<60){val=0;unit='second'}` +
		`else if(abs<3600){val=Math.round(diff/60);unit='minute'}` +
		`else if(abs<86400){val=Math.round(diff/3600);unit='hour'}` +
		`else if(abs<604800){val=Math.round(diff/86400);unit='day'}` +
		`else if(abs<2592000){val=Math.round(diff/604800);unit='week'}` +
		`else{el.textContent=new Date(el.getAttribute('datetime')).toLocaleDateString();return}` +
		`el.textContent=tcRelativeTimeFormatter().format(val,unit);` +
		`}` +
		`function tcRelativeTimeTick(root){` +
		`var scope=root||document;` +
		`var times=scope.querySelectorAll?[].slice.call(scope.querySelectorAll('time[data-tc-relative]')):[];` +
		`if(scope.matches&&scope.matches('time[data-tc-relative]')&&times.indexOf(scope)<0)times.unshift(scope);` +
		`times.forEach(tcRelativeTimeFormat);` +
		`}` +
		`tcRelativeTimeTick();` +
		`setInterval(tcRelativeTimeTick,30000);` +
		`__tcRebindRegister('RelativeTime',tcRelativeTimeTick);` +
		`})();` +
		"\n"
}

// relativeTimeScriptComponent renders the relative-time auto-refresh JS.
// Singleton via utils.SingletonScriptComponent: the writer owns the page
// guard, the nonce rules and the arrival rebinder (a <time> that first
// arrives inside a Datastar patch or an htmx swap is formatted by the
// observer replay, not only at page load).
func relativeTimeScriptComponent(nonce string) templ.Component {
	return utils.SingletonScriptComponent(nonce, "RelativeTime", relativeTimeJS(), "relative time script")
}

// tableRowHrefJS returns the singleton JavaScript for clickable table rows.
// When any <tr> has data-tc-row-href, clicking it (or pressing Enter/Space when
// focused) navigates to the URL. Clicks on interactive elements inside the row
// (links, buttons, inputs) are NOT hijacked so they work normally.
func tableRowHrefJS() string {
	return `if(!window.tcTableRowHrefAttached){window.tcTableRowHrefAttached=true;` +
		`document.addEventListener('click',function(e){` +
		`var row=e.target.closest('tr[data-tc-row-href]');` +
		`if(!row)return;` +
		`if(e.target.closest('a[href],button:not([disabled]),input,select,textarea,[contenteditable]'))return;` +
		`window.location.href=row.dataset.tcRowHref;` +
		`});` +
		`document.addEventListener('keydown',function(e){` +
		`var row=e.target.closest('tr[data-tc-row-href]');` +
		`if(!row)return;` +
		`if(e.key==='Enter'||e.key===' '){` +
		`if(e.target.closest('a[href],button:not([disabled]),input,select,textarea,[contenteditable]'))return;` +
		`e.preventDefault();` +
		`window.location.href=row.dataset.tcRowHref;` +
		`}` +
		`});` +
		`document.body.addEventListener('htmx:afterSettle',function(){` +
		`document.querySelectorAll('tr[data-tc-row-href]').forEach(function(r){` +
		`if(!r.hasAttribute('tabindex'))r.setAttribute('tabindex','0');` +
		`});` +
		`});` +
		`}` +
		"\n"
}

// tableRowHrefScriptComponent renders the clickable-row JS. Only injected when
// at least one TableRow has Href set.
func tableRowHrefScriptComponent(nonce string) templ.Component {
	return utils.ScriptComponent(nonce, tableRowHrefJS(), "table row href script")
}

// htmxTileActivateJS returns the singleton JavaScript that makes a click-only
// htmx tile keyboard-operable. htmx triggers on click, so a role="button" div
// with hx-get would otherwise be unreachable by keyboard: Enter/Space on the
// focused tile re-dispatch a click. Only elements marked data-tc-hx-activate
// react, and only when the key event targets the tile itself, so nested links
// and buttons keep their own activation.
func htmxTileActivateJS() string {
	return `if(!window.tcHxTileActivateAttached){window.tcHxTileActivateAttached=true;` +
		`document.addEventListener('keydown',function(e){` +
		`var el=e.target.closest('[data-tc-hx-activate]');` +
		`if(!el||e.target!==el)return;` +
		`if(e.key==='Enter'||e.key===' '){e.preventDefault();el.click();}` +
		`});` +
		`}` +
		"\n"
}

// popoverPositionJS returns the singleton JavaScript that positions a
// [popover] panel relative to its trigger element. The native Popover API
// promotes the panel to the top layer with position:fixed (UA stylesheet),
// which detaches it from the trigger DOM subtree, so CSS classes like
// top-full/left-1/2 resolve against the viewport, not the trigger. This
// script reads the trigger getBoundingClientRect() on every open and sets
// style.left/top (with viewport clamping). Used by Popover and Dropdown.
// See ADR-0017.
func popoverPositionJS() string {
	return `if(!window.tcPopoverPositionAttached){window.tcPopoverPositionAttached=true;` +
		// CSS Anchor Positioning layer: on engines that support it,
		// custom.css positions every [popover][data-tc-anchor] panel
		// declaratively (anchor + position-area + position-try fallbacks,
		// live across scroll/resize). This script stays the fallback for
		// engines without anchor positioning and exits on the rest.
		`if(!(window.CSS&&CSS.supports&&CSS.supports("anchor-name: --x"))){` +
		`function tcPositionPopover(p){` +
		`var aid=p.getAttribute("data-tc-anchor");` +
		`var t=aid?document.getElementById(aid):null;` +
		`if(!t)return;` +
		`var pos=p.getAttribute("data-tc-position")||"bottom";` +
		`var align=p.getAttribute("data-tc-align")||"center";` +
		`var gap=8;` +
		`var r=t.getBoundingClientRect();` +
		`var w=p.offsetWidth,h=p.offsetHeight;` +
		`var vw=window.innerWidth,vh=window.innerHeight;` +
		`var left,top;` +
		// Resolve logical start/end placements to physical left/right using
		// the anchor's computed direction, then reuse the physical math
		// (including the viewport flip) below. start = the inline-start side
		// of the trigger: left in LTR, right in RTL.
		`if(pos==="start"||pos==="end"){var rtl=getComputedStyle(t).direction==="rtl";` +
		`pos=(pos==="start")?(rtl?"right":"left"):(rtl?"left":"right")}` +
		`if(align==="start"){left=r.left}` +
		`else if(align==="end"){left=r.right-w}` +
		`else{left=r.left+r.width/2-w/2}` +
		`if(pos==="top"){top=r.top-h-gap}` +
		`else if(pos==="left"){top=r.top+r.height/2-h/2;left=r.left-w-gap}` +
		`else if(pos==="right"){top=r.top+r.height/2-h/2;left=r.right+gap}` +
		`else{top=r.bottom+gap}` +
		// Flip to the opposite side when the preferred side clips the viewport
		// and there is room on the opposite side. This mirrors the behaviour
		// users expect from native select/dropdown elements: if "bottom" clips,
		// open upward; if "right" clips, open leftward.
		`if(pos==="bottom"&&top+h>vh-gap&&r.top-gap-h>=gap){top=r.top-h-gap}` +
		`else if(pos==="top"&&top<gap&&r.bottom+gap+h<=vh-gap){top=r.bottom+gap}` +
		`else if(pos==="right"&&left+w>vw-gap&&r.left-gap-w>=gap){left=r.left-w-gap}` +
		`else if(pos==="left"&&left<gap&&r.right+gap+w<=vw-gap){left=r.right+gap}` +
		`left=Math.max(gap,Math.min(left,vw-w-gap));` +
		`top=Math.max(gap,Math.min(top,vh-h-gap));` +
		`p.style.inset="auto";p.style.left=left+"px";p.style.top=top+"px";p.style.margin="0";` +
		`}` +
		// Self-heal: position any anchored popover that is ALREADY open when
		// this script executes. The toggle listener below only covers future
		// opens — a panel opened before the script ran (fast automation clicks,
		// HTMX-swapped content re-injecting the script after an open panel)
		// would otherwise stay parked at the viewport corner forever.
		`document.querySelectorAll("[popover]:popover-open[data-tc-anchor]").forEach(tcPositionPopover);` +
		// Capture phase is REQUIRED: the Popover API's "toggle" event does not
		// bubble (composed but non-bubbling), so a bubble-phase listener on
		// document never fires and panels position at the viewport corner
		// (0,0). Verified empirically in adminui (cqrs-htmx) 2026-09-20.
		`document.addEventListener("toggle",function(e){` +
		`var el=e.target;` +
		`if(el&&el.hasAttribute&&el.hasAttribute("popover")&&el.getAttribute("data-tc-anchor")&&e.newState==="open"){` +
		`tcPositionPopover(el);` +
		`}` +
		`},true);` +
		`window.addEventListener("resize",function(){` +
		`document.querySelectorAll("[popover]:popover-open[data-tc-anchor]").forEach(tcPositionPopover);` +
		`});` +
		`document.addEventListener("scroll",function(){` +
		`document.querySelectorAll("[popover]:popover-open[data-tc-anchor]").forEach(tcPositionPopover);` +
		`},true);` +
		`}` +
		`}` +
		"\n"
}

// popoverPositionScriptComponent renders the popover-positioning JS in a
// CSP-safe <script nonce> tag. Singleton, shared by Popover and Dropdown.
func popoverPositionScriptComponent(nonce string) templ.Component {
	return utils.ScriptComponent(nonce, popoverPositionJS(), "popover position script")
}

// tooltipAriaJS returns the singleton JavaScript body (for
// utils.SingletonScriptComponent) that propagates aria-describedby from a
// [data-tc-tooltip] wrapper to its first focusable descendant and allows
// Escape to dismiss an active tooltip while focus stays on the trigger. A
// <div> is not focusable, so screen readers ignore aria-describedby set on
// the wrapper; copying it to the focusable trigger (button, link, input)
// restores the association. Runs on load; newly-arrived wrappers are handled
// through the writer's rebinder registry, which hands the rebinder the
// arrived subtree root plus the tooltip wrappers around it, so an arrival
// costs only that subtree (the MutationObserver covers htmx swaps AND
// Datastar patches — the former htmx:afterSettle listener only covered
// htmx). The wrappers around the root are processed first, outermost first:
// a wrapper describes only a focusable that has no description yet, so that
// order gives a button shared by nested tooltips the same description a
// page load would (e2e: TestNestedTooltipArrivalKeepsPageLoadOrder). The
// propagation is idempotent (hasAttribute guard). The body keeps its own
// function scope: none of its names is a page global.
func tooltipAriaJS() string {
	return `(function(){` +
		`function tcTooltipAriaSync(root){` +
		`var scope=root||document;` +
		`var wraps=scope.querySelectorAll?[].slice.call(scope.querySelectorAll("[data-tc-tooltip]")):[];` +
		`if(scope.matches&&scope.matches("[data-tc-tooltip]")&&wraps.indexOf(scope)<0)wraps.unshift(scope);` +
		// The wrappers around the arrived root go FIRST, outermost first: a
		// wrapper claims its first focusable descendant only when that
		// descendant has no description yet, so the order decides which
		// wrapper wins a button shared by nested tooltips. Document order
		// (ancestors before descendants) is the order a page load produces.
		`for(var a=root&&root.parentElement?root.parentElement.closest("[data-tc-tooltip]"):null;a;a=a.parentElement?a.parentElement.closest("[data-tc-tooltip]"):null){` +
		`if(wraps.indexOf(a)<0)wraps.unshift(a);}` +
		`wraps.forEach(function(wrap){` +
		`var desc=wrap.getAttribute("aria-describedby");` +
		`if(!desc)return;` +
		`var focusable=wrap.querySelector('button,a[href],input,select,textarea,[tabindex]:not([tabindex="-1"])');` +
		`if(focusable&&!focusable.hasAttribute("aria-describedby")){` +
		`focusable.setAttribute("aria-describedby",desc);` +
		`}` +
		`});` +
		`}` +
		`tcTooltipAriaSync();` +
		`__tcRebindRegister('TooltipAria',tcTooltipAriaSync);` +
		// Viewport clamp: a bubble wider than the space on its preferred side
		// overflows the viewport (pure CSS has no flip). Shift the bubble
		// back inside with a runtime margin-left nudge — the same class of
		// runtime inline value as the progress bar width. The CSS Anchor
		// Positioning layer is the declarative long-term fix; this keeps
		// every engine inside the viewport today.
		`function tcTooltipWrap(e){` +
		`if(!e||!e.target||!e.target.closest)return null;` +
		`return e.target.closest("[data-tc-tooltip]");` +
		`}` +
		`function tcTooltipClamp(wrap){` +
		`var bubble=wrap.querySelector("[role=tooltip]");` +
		`if(!bubble)return;` +
		`bubble.style.marginLeft="";` +
		`var r=bubble.getBoundingClientRect();` +
		`if(r.width===0)return;` +
		`var vw=document.documentElement.clientWidth;` +
		`var gap=8;` +
		`var shift=0;` +
		`if(r.left<gap)shift=gap-r.left;` +
		`else if(r.right>vw-gap)shift=(vw-gap)-r.right;` +
		`if(shift)bubble.style.marginLeft=shift+"px";` +
		`}` +
		`function tcTooltipShow(e){` +
		`var wrap=tcTooltipWrap(e);` +
		`if(!wrap)return;` +
		`wrap.removeAttribute("data-tc-tooltip-dismissed");` +
		`requestAnimationFrame(function(){tcTooltipClamp(wrap);requestAnimationFrame(function(){tcTooltipClamp(wrap);});});` +
		`}` +
		`document.addEventListener("keydown",function(e){` +
		`if(e.key!=="Escape")return;` +
		`var wrap=tcTooltipWrap(e);` +
		`if(!wrap)return;` +
		`wrap.setAttribute("data-tc-tooltip-dismissed","true");` +
		`});` +
		`document.addEventListener("mouseenter",function(e){` +
		`if(!e||!e.target||!e.target.closest)return;` +
		`if(e.target.closest("[data-tc-tooltip]"))tcTooltipShow(e);` +
		`},true);` +
		`document.addEventListener("focusin",function(e){` +
		`tcTooltipShow(e);` +
		`});` +
		`})();` +
		"\n"
}

// tooltipAriaScriptComponent renders the tooltip aria-describedby
// propagation JS. Singleton via utils.SingletonScriptComponent (page guard,
// nonce rules, arrival rebinder).
func tooltipAriaScriptComponent(nonce string) templ.Component {
	return utils.SingletonScriptComponent(nonce, "TooltipAria", tooltipAriaJS(), "tooltip aria script")
}

// menuKeyboardNavJS returns the singleton JavaScript implementing the WAI-ARIA
// menu keyboard interaction shared by Dropdown and ContextMenu. On toggle-open
// it moves focus to the first enabled menuitem; the keydown handler drives
// ArrowUp/Down (with RTL-aware ArrowLeft/Right), Home, End, and PageUp/PageDown
// across [role="menuitem"] elements, skipping disabled and aria-disabled items.
// Activation (Enter/Space) is intentionally left to the browser so HTMX-powered
// links and buttons fire correctly — never use window.location here.
func menuKeyboardNavJS() string {
	return `if(!window.tcMenuKeyNavAttached){window.tcMenuKeyNavAttached=true;` +
		`document.addEventListener('toggle',function(e){` +
		`var m=e.target;` +
		`if(!m||m.tagName!=='DIV'||m.getAttribute('role')!=='menu'||e.newState!=='open')return;` +
		`var first=m.querySelector('[role="menuitem"]:not([disabled]):not([aria-disabled="true"])');` +
		`if(first)first.focus();` +
		`});` +
		`document.addEventListener('keydown',function(e){` +
		`var menu=e.target.closest('[role="menu"]');` +
		`if(!menu)return;` +
		`var items=Array.from(menu.querySelectorAll('[role="menuitem"]:not([disabled]):not([aria-disabled="true"])'));` +
		`if(items.length===0)return;` +
		`var idx=items.indexOf(document.activeElement);` +
		`var isRtl=(menu.closest('[dir]')||document.documentElement).getAttribute('dir')==='rtl';` +
		`var nextKey=isRtl?'ArrowLeft':'ArrowRight';` +
		`var prevKey=isRtl?'ArrowRight':'ArrowLeft';` +
		`var pageSize=Math.max(1,Math.floor(items.length/4));` +
		`var next=-1;` +
		`if(e.key==='ArrowDown'||e.key===nextKey){next=(idx+1)%items.length;}` +
		`else if(e.key==='ArrowUp'||e.key===prevKey){next=(idx-1+items.length)%items.length;}` +
		`else if(e.key==='Home'){next=0;}` +
		`else if(e.key==='End'){next=items.length-1;}` +
		`else if(e.key==='PageDown'){next=Math.min(items.length-1,idx+pageSize);}` +
		`else if(e.key==='PageUp'){next=Math.max(0,idx-pageSize);}` +
		`if(next>=0){e.preventDefault();items[next].focus();}` +
		`});` +
		`}` +
		"\n"
}

// menuKeyboardNavScriptComponent renders the shared menu keyboard-nav JS in a
// CSP-safe <script nonce> tag. Singleton, shared by Dropdown and ContextMenu.
func menuKeyboardNavScriptComponent(nonce string) templ.Component {
	return utils.ScriptComponent(nonce, menuKeyboardNavJS(), "menu keyboard nav script")
}
