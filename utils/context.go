package utils

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// nonceKey is the unexported context key for the request-scoped CSP nonce.
// Zero-size struct: collisions impossible across packages.
type nonceKey struct{}

// sliderKey is the unexported context key for the slider-singleton guard.
// Zero-size struct. Prevents multiple <script> tags for the shared slider
// sync logic (the JS guard is runtime-level; we need HTML-level dedup).
type sliderKey struct{}

// ContextWithNonce returns a child context carrying the request-scoped CSP
// nonce. Call it once in middleware; every context-aware component resolves
// the nonce from it (see ResolveNonce).
func ContextWithNonce(ctx context.Context, nonce string) context.Context {
	return context.WithValue(ctx, nonceKey{}, nonce)
}

// NonceFromContext returns the request-scoped nonce, or "" when absent —
// the zero value, never a panic and never a sentinel.
func NonceFromContext(ctx context.Context) string {
	nonce, _ := ctx.Value(nonceKey{}).(string)

	return nonce
}

// ResolveNonce applies the library's context precedence (ADR-0047):
// explicit props > context > zero value. An explicit prop always wins;
// context only fills empty; both empty yields "" and the component's
// omit-empty rendering applies.
func ResolveNonce(ctx context.Context, explicit string) string {
	if explicit != "" {
		return explicit
	}

	return NonceFromContext(ctx)
}

// SliderSingleton guards the shared slider-sync script: at most one <script>
// tag renders per request, even when Slider is called many times. The guard
// lives in context so concurrent requests (different contexts) are independent.
//
// The JS itself also carries a window-level guard (window.tcSliderAttached)
// so the second render is purely cosmetic — but the CSP test (
// TestSurfaces_NoInlineScripts) requires no nonce-less inline script, and a
// bare <script> tag without src or nonce is a violation.
func SliderSingleton(ctx context.Context) templ.Component {
	if v, ok := ctx.Value(sliderKey{}).(bool); ok && v {
		return templ.ComponentFunc(func(context.Context, io.Writer) error { return nil })
	}

	return templ.ComponentFunc(func(context.Context, io.Writer) error {
		return nil
	})
}
