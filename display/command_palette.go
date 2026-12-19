// CommandPalette component: a CSP-safe <dialog>-based command palette with
// client-side filtering over server-rendered groups, selection via links or
// wire actions.
package display

import (
	"strconv"
	"strings"

	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/wire"
)

// CommandPaletteSize defines the width of the palette panel.
type CommandPaletteSize string

// Command palette size constants.
const (
	CommandPaletteSizeSM CommandPaletteSize = "sm"
	CommandPaletteSizeMD CommandPaletteSize = "md"
	CommandPaletteSizeLG CommandPaletteSize = "lg"
)

// CommandItem is one selectable row of the palette. Exactly one of Href
// (link navigation) or Wire (HTMX/Datastar action) should be set; with both,
// the link wins and Wire is ignored. Items with neither render as inert rows.
type CommandItem struct {
	Label string
	Hint  string // secondary text rendered under or beside the label
	Href  string // link selection
	Wire  *wire.Action
}

// CommandGroup is a labeled section of palette items. Groups whose items all
// fail the filter are hidden entirely while filtering.
type CommandGroup struct {
	Label string
	Items []CommandItem
}

// CommandPaletteProps configures a command palette.
type CommandPaletteProps struct {
	utils.BaseProps

	Placeholder  string
	Groups       []CommandGroup
	TriggerLabel string // renders an opener button when non-empty
	Hotkey       bool   // register Cmd/Ctrl+K to open
	EmptyMessage string
	Size         CommandPaletteSize
}

// DefaultCommandPaletteProps returns sensible defaults.
func DefaultCommandPaletteProps() CommandPaletteProps {
	return CommandPaletteProps{ //nolint:exhaustruct_v5 // intentionally minimal defaults
		Placeholder:  "Type a command or search…",
		EmptyMessage: "No results found.",
		Size:         CommandPaletteSizeMD,
	}
}

//nolint:gochecknoglobals // Package-level lookup table; Tailwind class strings are intentionally inline
var commandPaletteSizeLookup = map[CommandPaletteSize]string{
	CommandPaletteSizeSM: "max-w-sm",
	CommandPaletteSizeMD: "max-w-lg",
	CommandPaletteSizeLG: "max-w-2xl",
}

func commandPaletteSizeClass(size CommandPaletteSize) string {
	return utils.Lookup(commandPaletteSizeLookup, size, commandPaletteSizeLookup[CommandPaletteSizeMD])
}

// CommandPaletteSizeIsValid reports whether s is one of the defined
// CommandPaletteSize constants.
func CommandPaletteSizeIsValid(s CommandPaletteSize) bool {
	_, ok := commandPaletteSizeLookup[s]

	return ok
}

// commandPaletteJS returns the singleton script BODY of the palette for
// utils.SingletonScriptComponent: open triggers (button + optional
// Cmd/Ctrl+K), client-side filtering with group collapsing and an empty
// state, and arrow-key/Enter navigation over the visible options. Filtering
// is plain substring matching on the item text, or the shared client matcher
// when the page loads it; all highlighting toggles data attributes styled by
// compiled Tailwind variants so no class names are assembled at runtime.
//
// Every way of opening a palette goes through ONE opener, the `open()` of
// its own binding: it resets the query, re-runs the filter (so Enter has an
// active item on the very first opening) and only then shows the dialog. The
// built-in trigger names its palette and calls that palette's opener; the
// hotkey and any consumer script dispatch `tc-palette-open` on the dialog. A
// bare dialog.showModal() skips all of that and is not the palette's
// opener. The hotkey opens a closed palette and leaves an open one alone:
// the opener resets the query, which a user who presses Cmd/Ctrl+K again
// while typing must not lose.
//
// The writer owns the page guard, the nonce rules (an empty nonce OMITS the
// attribute) and the arrival rebinder. tcBindPalettes binds the palettes and
// the open triggers inside the subtree it is handed, so a palette that first
// arrives inside a Datastar patch or an htmx swap opens by trigger and by
// hotkey and navigates like one present at page load. A second instance's
// own script cannot do that: the page guard keeps its body from running, and
// under the demo's nonce-only CSP a fragment script without the nonce never
// runs at all. So the singleton must have run once before: an instance
// rendered with the page, or an arriving instance whose own script the CSP
// lets run. A page whose FIRST palette arrives with a blocked script has no
// binder, and that palette stays inert. Every listener sits on the dialog;
// the input and the options are looked up when an event is handled, so a
// patch that replaces the palette's children in place keeps the palette
// working: a patch that adds content inside an open palette re-selects the
// first visible option when the selected one was replaced, and gives a
// replaced input its active descendant back; a patch that only removes the
// selected option moves the selection to the first visible option, as the
// filter does. Enter and
// the arrow keys check the selection against the current options before
// they use it, so Enter can only activate an option that is on screen: an
// option is selectable only when neither it nor its group is hidden. The
// client filter is not re-run on arrival, because a patch may carry
// server-filtered results that do not match the query as substrings. The
// binding is guarded by a property on the dialog itself, which a morph
// that rewrites attributes cannot strip. The built-in trigger opens its
// own palette and opens nothing when that palette has left the page; a
// consumer's own element carrying data-tc-palette-open without a value
// opens every bound palette. Selecting an option with Enter closes the
// palette for good: closing returns focus to the control that opened it,
// and the keypress that follows that keydown would click a trigger button
// and reopen it, so the rest of that key press is swallowed for as long as
// that key is held: its auto-repeats are ignored, and so is every event of
// another key (Shift let go after a Shift+Enter must not end it). Only the
// key's own key up ends the swallow, or a fresh press of it, for a key up
// that never reached the page. Enter is ignored while an IME composition is
// in progress: it
// commits the composition and must not activate the highlighted result
// (Modern Web Guidance, ime-safe-enter-submit). The writer gives the body
// its function scope: none of its names is a page global.
func commandPaletteJS() string {
	return `	` + dialogBackdropOutsideJS() + `
	function tcBindPalette(d){
	if(d.__tcPaletteOpen)return;
	var active=null;
	function input(){return d.querySelector('[data-tc-palette-input]');}
	function empty(){return d.querySelector('[data-tc-palette-empty]');}
	function options(){return Array.prototype.slice.call(d.querySelectorAll('[data-tc-palette-item]'))
	.filter(function(o){return o.getAttribute('data-tc-palette-hidden')!=='true'&&!o.closest('[data-tc-palette-group][data-tc-palette-hidden="true"]');});}
	function selected(){var o=options();
	if(active&&o.indexOf(active)>=0){var i=input();if(i&&active.id&&i.getAttribute('aria-activedescendant')!==active.id)i.setAttribute('aria-activedescendant',active.id);return active;}
	setActive(o[0]||null);return active;}
	function swallowKey(key){
	var press=function(ev){if(ev.key===key)ev.preventDefault();},
	end=function(ev){if(!(ev.key===key&&(ev.type==='keyup'||!ev.repeat)))return;document.removeEventListener('keypress',press,true);document.removeEventListener('keyup',end,true);document.removeEventListener('keydown',end,true);};
	document.addEventListener('keypress',press,true);
	document.addEventListener('keyup',end,true);
	document.addEventListener('keydown',end,true);
	}
	function groups(){return d.querySelectorAll('[data-tc-palette-group]');}
	function setActive(opt){
	if(active){active.removeAttribute('data-tc-palette-active');active.setAttribute('aria-selected','false');}
	active=opt;
	if(active){active.setAttribute('data-tc-palette-active','true');active.setAttribute('aria-selected','true');
	input().setAttribute('aria-activedescendant',active.id);
	active.scrollIntoView({block:'nearest'});}
	else{var i=input();if(i)i.removeAttribute('aria-activedescendant');}}
	function applyFilter(){
	var i=input();if(!i)return;
	var e=empty(),q=(i.value||'').trim(),M=window.tcSearch,any=false;
	groups().forEach(function(g){
	var gAny=false;
	g.querySelectorAll('[data-tc-palette-item]').forEach(function(o){
	var hit=!q||(M?M.matches(q,[o.textContent]):o.textContent.toLowerCase().indexOf(q.toLowerCase())!==-1);
	o.setAttribute('data-tc-palette-hidden',hit?'false':'true');if(hit)gAny=true;});
	g.setAttribute('data-tc-palette-hidden',gAny?'false':'true');if(gAny)any=true;});
	if(e)e.setAttribute('data-tc-palette-hidden',any?'true':'false');
	setActive(options()[0]||null);}
	function open(){
	var i=input();if(i){i.value='';}applyFilter();if(!d.open)d.showModal();i=input();if(i)i.focus();}
	d.addEventListener('click',function(e){
	var opt=e.target.closest('[data-tc-palette-item]');
	if(opt){d.close();return;}
	if(e.target.closest('[data-tc-close]'))d.close();});
	` + backdropDismissJS("d") + `
	d.addEventListener('input',function(e){if(e.target===input())applyFilter();});
	d.addEventListener('keydown',function(e){
	if(e.target!==input())return;
	if(e.isComposing||e.keyCode===229)return;
	var opts=options();
	if(e.key==='ArrowDown'||e.key==='ArrowUp'){e.preventDefault();
	if(!opts.length)return;var i=opts.indexOf(selected());
	setActive(opts[e.key==='ArrowDown'?(i+1)%opts.length:(i-1+opts.length)%opts.length]);}
	else if(e.key==='Enter'){var a=selected();if(a){e.preventDefault();swallowKey(e.key);a.click();}}});
	d.addEventListener('tc-palette-open',function(){open();});
	d.__tcPaletteOpen=open;
	d.__tcPaletteSync=selected;
	}
` + commandPaletteSubtreeJS + commandPaletteHotkeyJS + `	tcBindPalettes();
	__tcRebindRegister('Palette',tcBindPalettes);
`
}

// commandPaletteSubtreeJS binds what a subtree holds: the open triggers and,
// through tcBindPalette, the palettes. tcBindPalettes is the rebinder the
// script registers; called without a root it covers the whole document. A
// built-in trigger carries its palette's id and opens nothing when no
// element with that id is left on the page; a consumer's own trigger
// without a value opens every bound palette. The removal rebinder runs for
// an element a patch removed inside a palette: a patch that only removes
// the selected option adds nothing, so the arrival rebinder never sees it,
// and the removal rebinder moves the selection of the palette it was
// removed from.
const commandPaletteSubtreeJS = `	function tcBindOpenTrigger(b){
	if(b.__tcPaletteTriggerBound)return;b.__tcPaletteTriggerBound=true;
	b.addEventListener('click',function(){
	var id=b.getAttribute('data-tc-palette-open'),p=id?document.getElementById(id):null;
	if(id){if(p&&p.__tcPaletteOpen)p.__tcPaletteOpen();return;}
	document.querySelectorAll('[data-tc-palette]').forEach(function(d){if(d.__tcPaletteOpen)d.__tcPaletteOpen();});});
	}
	function tcBindPalettes(root){
	var scope=root||document;
	var list=scope.querySelectorAll?Array.prototype.slice.call(scope.querySelectorAll('[data-tc-palette],[data-tc-palette-open]')):[];
	if(scope.matches&&scope.matches('[data-tc-palette],[data-tc-palette-open]')&&list.indexOf(scope)<0)list.unshift(scope);
	list.forEach(function(el){
	if(el.hasAttribute('data-tc-palette'))tcBindPalette(el);
	if(el.hasAttribute('data-tc-palette-open'))tcBindOpenTrigger(el);});
	var own=scope.closest?scope.closest('[data-tc-palette]'):null;
	if(own&&own.open&&own.__tcPaletteSync)own.__tcPaletteSync();
	}
	__tcRebindOnRemove('Palette',function(target){
	var own=target.closest?target.closest('[data-tc-palette]'):null;
	if(own&&own.open&&own.__tcPaletteSync)own.__tcPaletteSync();});
`

// commandPaletteHotkeyJS is the page-level hotkey listener. It runs in the
// capture phase and only dispatches the opener event on a CLOSED palette.
const commandPaletteHotkeyJS = `	document.addEventListener('keydown',function(e){
	if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();
	document.querySelectorAll('[data-tc-palette][data-tc-hotkey]').forEach(function(d){if(!d.open)d.dispatchEvent(new Event('tc-palette-open'));});}},true);
`

// commandPaletteItemID derives a DOM-safe option id for the item at index i.
func commandPaletteItemID(paletteID string, i int) string {
	return paletteID + "-item-" + strconv.Itoa(i)
}

// commandPaletteItemIsLink reports whether the item renders as a link row.
func commandPaletteItemIsLink(item CommandItem) bool {
	return strings.TrimSpace(item.Href) != ""
}
