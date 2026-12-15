package utils

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// ErrScriptCloseTag reports a script body carrying a literal `</script` in any
// letter case: the inline-script writers wrap content verbatim, so the close
// tag would break out of the element (the v1.27.0 toast class). Callers
// carrying a close tag inside a JS string write the escape form `<\/script>`
// instead.
var ErrScriptCloseTag = errors.New(
	"script content carries a literal </script> — the verbatim wrap would break out of the element; " +
		"write the escape form <\\/script> instead",
)

// ErrScriptCommentOpener reports a script body whose HTML comment opener
// (`<!--`) is followed by a `<script` tag: from there the HTML tokenizer
// treats the element's own close tag as commented out, so the writer's close
// tag is swallowed together with the rest of the page. Callers write the
// opener as the JS escape form `<\!--` or drop it.
var ErrScriptCommentOpener = errors.New(
	"script content carries an HTML comment opener (<!--) followed by <script — the element's close tag " +
		"would stop closing it; write the opener as the JS escape form <\\!-- or drop it",
)

// ScriptAttrs returns the nonce attribute for an inline <script> (or
// <style>) tag, or nil when nonce is empty.
//
// Rendering `nonce=""` for an unset nonce silently kills the script on any
// strict-CSP page (a nonce attribute with the wrong value never matches the
// CSP header) while non-CSP pages gain nothing from it. Omitting the
// attribute on empty keeps the script working for non-CSP consumers and
// changes nothing for strict-CSP ones — an inline script without a valid
// nonce is blocked there either way. This is the same omit-empty rule the
// theme scripts and the Datastar live-region busy script follow
// (issues #7, #9, #24).
func ScriptAttrs(nonce string) templ.Attributes {
	if nonce == "" {
		return nil
	}

	return templ.Attributes{"nonce": nonce}
}

// InlineNonce resolves the nonce for a script or style element written into
// the page, under the ADR-0047 precedence: an explicit value always wins; a
// request context fills an empty one (both context sources, utils.ContextWithNonce
// and templ's own WithNonce); both empty returns "" and the caller omits the
// attribute. The script writers resolve through it, and so does any element a
// library document shell writes beside them, so a page's scripts and its
// stylesheet never disagree about the nonce.
func InlineNonce(ctx context.Context, explicit string) string {
	if resolved := ResolveNonce(ctx, explicit); resolved != "" {
		return resolved
	}

	return templ.GetNonce(ctx)
}

// ScriptComponent renders a CSP-safe `<script>` tag wrapping the given JS
// verbatim — THE canonical writer for component singleton scripts. New
// script-emitting components MUST use it instead of hand-rolling an
// Fprintf: it owns the omit-empty nonce rule (an empty nonce renders NO
// nonce attribute, never `nonce=""` — the dead-script class behind the
// 2026-10-01 demo outage), HTML-escapes the nonce value, and wraps write
// errors with the caller's errLabel for debugging. A nonce-carrying render
// is byte-identical to `<script nonce="…">\n<js></script>\n`.
//
// The nonce resolves through the ADR-0047 precedence: an explicit props
// nonce always wins; a request context fills an empty prop — BOTH context
// sources, utils.ContextWithNonce middleware AND templ's own templ.WithNonce
// (the mechanism consumers already wire in templ middleware, and the
// fallback feedback.Alert shipped before #493); both empty renders NO nonce
// attribute. Resolution happens per render (inside the ComponentFunc), so
// one component value is safe across requests with different context nonces.
//
// A body the verbatim wrap could not contain is refused at render time with
// ErrScriptCloseTag or ErrScriptCommentOpener.
func ScriptComponent(nonce, script, errLabel string) templ.Component {
	return inlineScriptComponent(false, nonce, script, errLabel)
}

// ModuleScriptComponent is ScriptComponent for an ES module: it renders the
// same CSP-safe tag as `<script type="module">`, so a bundle that relies on
// module semantics (top-level export, strict mode, deferred execution) runs
// in place exactly as it would from a src URL. Same omit-empty nonce rule, same
// nonce precedence, same refusals as ScriptComponent.
func ModuleScriptComponent(nonce, script, errLabel string) templ.Component {
	return inlineScriptComponent(true, nonce, script, errLabel)
}

// inlineScriptComponent renders a CSP-safe <script> tag, as type="module"
// when module is true, wrapping the given JS verbatim.
func inlineScriptComponent(module bool, nonce, script, errLabel string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := checkScriptBody(script); err != nil {
			return fmt.Errorf("%s: %w", errLabel, err)
		}

		resolved := InlineNonce(ctx, nonce)

		nonceAttr := ""
		if resolved != "" {
			nonceAttr = fmt.Sprintf(" nonce=\"%s\"", html.EscapeString(resolved))
		}

		typeAttr := ""
		if module {
			typeAttr = " type=\"module\""
		}

		if _, err := fmt.Fprintf(w, "<script%s%s>\n%s</script>\n", typeAttr, nonceAttr, script); err != nil {
			return fmt.Errorf("write %s: %w", errLabel, err)
		}

		return nil
	})
}

// checkScriptBody refuses a script body the verbatim wrap cannot hold: one
// that breaks out of the element, or one that makes the writer's own close
// tag stop closing it. It returns ErrScriptCloseTag or ErrScriptCommentOpener.
func checkScriptBody(script string) error {
	lower := strings.ToLower(script)

	// The HTML tokenizer closes a script element on "</script" in any
	// letter case, so the refusal has to be case-insensitive too.
	if strings.Contains(lower, "</script") {
		return ErrScriptCloseTag
	}

	if scriptHidesCloseTag(lower) {
		return ErrScriptCommentOpener
	}

	return nil
}

// scriptHidesCloseTag reports whether a script body leaves the HTML tokenizer
// in its "script data double escaped" state. A `<!--` moves the tokenizer into
// an escaped state and a following `<script` tag into the double-escaped one,
// where a `</script>` only returns to the escaped state instead of closing
// the element: the writer's own close tag would be swallowed together with
// the rest of the page. A `-->` returns to the plain script data state (an
// escaped state also leaves it on `--!>`), and in the plain state both
// tokens are inert. lower is the lower-cased body and carries no `</script`,
// which checkScriptBody refuses first.
func scriptHidesCloseTag(lower string) bool {
	const (
		commentOpen  = "<!--"
		commentClose = "-->"
	)

	rest := lower
	for {
		opener := strings.Index(rest, commentOpen)
		if opener < 0 {
			return false
		}

		rest = rest[opener+len(commentOpen):]

		for {
			escapedEnd := indexEscapedEnd(rest)
			nestedOpen := indexScriptOpenTag(rest)

			if nestedOpen >= 0 && (escapedEnd < 0 || nestedOpen < escapedEnd) {
				// Double-escaped: only a later "-->" returns to plain script
				// data before the writer's close tag.
				return !strings.Contains(rest[nestedOpen:], commentClose)
			}

			if escapedEnd < 0 {
				return false
			}

			rest = rest[escapedEnd:]

			break
		}
	}
}

// indexEscapedEnd returns the offset just past the first token that returns
// the HTML tokenizer from its escaped state to plain script data, "-->" or
// "--!>", or -1 when body carries neither.
func indexEscapedEnd(body string) int {
	for offset := 0; ; {
		found := strings.Index(body[offset:], "--")
		if found < 0 {
			return -1
		}

		offset += found

		after := offset + 2
		if after < len(body) && body[after] == '!' {
			after++
		}

		if after < len(body) && body[after] == '>' {
			return after + 1
		}

		offset += 2
	}
}

// indexScriptOpenTag returns the offset of the first `<script` token that the
// HTML tokenizer treats as a tag name, which means a tag name of exactly
// "script": the name ends at whitespace, "/" or ">". A `<script` that runs
// up to the end of body is text, because the writer's "<" of the close tag
// follows it.
func indexScriptOpenTag(body string) int {
	const open = "<script"

	for offset := 0; offset < len(body); {
		found := strings.Index(body[offset:], open)
		if found < 0 {
			return -1
		}

		offset += found

		after := offset + len(open)
		if after < len(body) && strings.ContainsRune(" \t\n\f\r/>", rune(body[after])) {
			return offset
		}

		offset = after
	}

	return -1
}

// NonceAttribute returns the nonce attribute of a raw HTML tag, with its
// leading space, or an empty string when the nonce is empty. Writers that
// build a script or style element as text use it to keep the omit-empty rule
// (an empty nonce="" is rejected by strict CSP policies) in one place.
func NonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}

	return ` nonce="` + html.EscapeString(nonce) + `"`
}
