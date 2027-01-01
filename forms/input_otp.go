package forms

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const (
	inputOTPDefaultLength = 6
	inputOTPMaxLength     = 12
)

// inputOTPBaseClass is the shared slot style: a centered single-character
// field sized for touch (44px tall). Kept single-line so the dark-mode guard
// sees each light class beside its dark counterpart.
const inputOTPBaseClass = "h-11 w-10 rounded-md border bg-white text-center text-lg font-semibold text-gray-900 caret-blue-600 transition-colors focus:outline-hidden focus:ring-2 motion-reduce:transition-none motion-reduce:duration-0 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-gray-800 dark:text-white dark:caret-blue-400"

// inputOTPClass returns the slot class with the error ring when invalid.
func inputOTPClass(hasError bool) string {
	if hasError {
		return inputOTPBaseClass + " border-red-400 focus:border-red-500 focus:ring-red-500 dark:border-red-600 dark:focus:border-red-500 dark:focus:ring-red-500"
	}

	return inputOTPBaseClass + " border-gray-300 focus:border-blue-600 focus:ring-blue-600 dark:border-gray-600 dark:focus:border-blue-500 dark:focus:ring-blue-400"
}

// otpLength resolves the slot count: unset uses 6; values above the cap
// clamp so a huge Length cannot render thousands of inputs.
func otpLength(count int) int {
	switch {
	case count <= 0:
		return inputOTPDefaultLength
	case count > inputOTPMaxLength:
		return inputOTPMaxLength
	default:
		return count
	}
}

// inputOTPSlotValues distributes an initial code across the slots, rune by
// rune so non-ASCII input never splits a byte sequence.
func inputOTPSlotValues(value string, length int) []string {
	runes := []rune(value)
	//nolint:makezero // fixed-length slot table; index assignment mirrors the rendered slots
	values := make([]string, length)

	for i := 0; i < len(runes) && i < length; i++ {
		values[i] = string(runes[i])
	}

	return values
}

// inputOTPSlotID returns the DOM id of slot i: the base field id for the first
// slot (so the label and error anchor target the first input) and derived ids
// for the rest.
func inputOTPSlotID(baseID string, i int) string {
	if i == 0 {
		return baseID
	}

	return baseID + "-" + strconv.Itoa(i)
}

// inputOTPSeparatorAfter reports whether a visual group separator follows
// slot index: every GroupSize slots, never after the final slot.
func inputOTPSeparatorAfter(index, length, groupSize int) bool {
	if groupSize <= 0 || groupSize >= length {
		return false
	}

	return (index+1)%groupSize == 0 && index+1 < length
}

// inputOTPGroupLabel names the group for assistive technology.
func inputOTPGroupLabel(props InputOTPProps) string {
	if props.AriaLabel != "" {
		return props.AriaLabel
	}

	if props.Label != "" {
		return props.Label
	}

	return "One-time code"
}

// inputOTPInputMode maps the accepted characters to the mobile keyboard.
func inputOTPInputMode(alphanumeric bool) string {
	if alphanumeric {
		return "text"
	}

	return "numeric"
}

// inputOTPPattern is the per-slot validation pattern.
func inputOTPPattern(alphanumeric bool) string {
	if alphanumeric {
		return "[A-Za-z0-9]"
	}

	return "[0-9]"
}

// inputOTPSlotLabel gives each slot its own accessible name ("Digit 2 of 6").
func inputOTPSlotLabel(index, length int, alphanumeric bool) string {
	unit := "Digit"
	if alphanumeric {
		unit = "Character"
	}

	return fmt.Sprintf("%s %d of %d", unit, index+1, length)
}

// OTPFormValue returns the submitted one-time code for a form field.
//
// With JavaScript the component mirrors the joined code into one hidden input
// (one form value). Without JavaScript every slot submits a same-named entry,
// so r.Form[name] carries one part per slot. Joining r.Form[name] covers both
// modes without the silent "first digit only" trap of r.FormValue.
func OTPFormValue(r *http.Request, name string) string {
	if r == nil || name == "" {
		return ""
	}

	if r.Form == nil {
		if err := r.ParseForm(); err != nil {
			return ""
		}
	}

	return strings.Join(r.Form[name], "")
}

// inputOTPJS is the Input OTP singleton script body. The writer owns the page
// guard, the nonce rules and the arrival rebinder; this body owns the slot
// behavior: sanitizing per mode, auto-advance, multi-character paste and
// autofill distribution, Backspace/Arrow/Home/End navigation (RTL-aware), and
// mirroring the joined value into the hidden input. It also strips the
// per-slot name attributes once JS is active so the hidden input becomes the
// single submitted value (no-JS submissions still send one entry per slot).
const inputOTPJS = `
function tcOTPContainer(el){return el&&el.closest?el.closest('[data-tc-otp]'):null;}
function tcOTPSlots(c){return Array.prototype.slice.call(c.querySelectorAll('[data-tc-otp-slot]'));}
function tcOTPSanitize(c,v){
var alpha=c.getAttribute('data-tc-otp-alpha')==='true';
var out='';
for(var i=0;i<v.length;i++){
var ch=v.charAt(i);
if(alpha?/[A-Za-z0-9]/.test(ch):/[0-9]/.test(ch))out+=ch;
}
return out;
}
function tcOTPSync(c){
var slots=tcOTPSlots(c);
var out='';
for(var i=0;i<slots.length;i++)out+=slots[i].value;
var hidden=c.querySelector('[data-tc-otp-value]');
if(hidden)hidden.value=out;
}
function tcOTPFocus(slot){
if(!slot)return;
slot.focus();
if(slot.select)slot.select();
}
function tcOTPWrite(c,idx,chars){
var slots=tcOTPSlots(c);
for(var i=idx;i<slots.length;i++)slots[i].value='';
var last=null;
for(var j=0;j<chars.length&&idx+j<slots.length;j++){
slots[idx+j].value=chars.charAt(j);
last=slots[idx+j];
}
tcOTPSync(c);
tcOTPFocus(last||slots[idx]);
}
function tcOTPDistribute(slot,chars){
var c=tcOTPContainer(slot);
if(!c||!chars)return;
var slots=tcOTPSlots(c);
var idx=slots.indexOf(slot);
if(idx<0)return;
if(chars.length===1){
slot.value=chars;
tcOTPSync(c);
tcOTPFocus(slots[idx+1]);
} else {
tcOTPWrite(c,idx,chars);
}
}
function tcBindOTP(root){
var scope=root||document;
var cs=scope.querySelectorAll?Array.prototype.slice.call(scope.querySelectorAll('[data-tc-otp]')):[];
if(scope.matches&&scope.matches('[data-tc-otp]')&&cs.indexOf(scope)<0)cs.unshift(scope);
cs.forEach(function(c){
if(c.dataset.tcBound)return;
c.dataset.tcBound='1';
var hidden=c.querySelector('[data-tc-otp-value]');
var name=c.getAttribute('data-tc-otp-name')||'';
var slots=tcOTPSlots(c);
for(var i=0;i<slots.length;i++){
if(name&&i===0&&hidden&&!hidden.hasAttribute('name'))hidden.setAttribute('name',name);
slots[i].removeAttribute('name');
}
tcOTPSync(c);
});
}
document.addEventListener('input',function(e){
var slot=e.target&&e.target.closest?e.target.closest('[data-tc-otp-slot]'):null;
if(!slot)return;
var c=tcOTPContainer(slot);
if(!c)return;
var chars=tcOTPSanitize(c,slot.value);
if(!chars){slot.value='';tcOTPSync(c);return;}
tcOTPDistribute(slot,chars);
});
document.addEventListener('keydown',function(e){
var slot=e.target&&e.target.closest?e.target.closest('[data-tc-otp-slot]'):null;
if(!slot)return;
if(e.isComposing||e.keyCode===229)return;
var c=tcOTPContainer(slot);
if(!c)return;
var slots=tcOTPSlots(c);
var idx=slots.indexOf(slot);
if(idx<0)return;
var rtl=(c.closest('[dir]')||document.documentElement).getAttribute('dir')==='rtl';
if(e.key==='ArrowLeft'||e.key==='ArrowRight'){
var forward=(!rtl&&e.key==='ArrowRight')||(rtl&&e.key==='ArrowLeft');
var target=slots[idx+(forward?1:-1)];
if(target){e.preventDefault();tcOTPFocus(target);}
return;
}
if(e.key==='Home'){e.preventDefault();tcOTPFocus(slots[0]);return;}
if(e.key==='End'){e.preventDefault();tcOTPFocus(slots[slots.length-1]);return;}
if(e.key==='Backspace'){
if(slot.value){slot.value='';tcOTPSync(c);e.preventDefault();}
else if(idx>0){e.preventDefault();slots[idx-1].value='';tcOTPFocus(slots[idx-1]);tcOTPSync(c);}
return;
}
if(e.key==='Delete'&&slot.value){slot.value='';tcOTPSync(c);e.preventDefault();}
});
document.addEventListener('paste',function(e){
var slot=e.target&&e.target.closest?e.target.closest('[data-tc-otp-slot]'):null;
if(!slot)return;
var c=tcOTPContainer(slot);
if(!c)return;
var data=(e.clipboardData||window.clipboardData).getData('text')||'';
var chars=tcOTPSanitize(c,data);
if(!chars)return;
e.preventDefault();
var slots=tcOTPSlots(c);
var idx=slots.indexOf(slot);
if(idx<0)return;
tcOTPWrite(c,idx,chars);
});
document.addEventListener('focusin',function(e){
var slot=e.target&&e.target.closest?e.target.closest('[data-tc-otp-slot]'):null;
if(slot&&slot.select)slot.select();
});
tcBindOTP();
__tcRebindRegister('InputOTP',tcBindOTP);
`
