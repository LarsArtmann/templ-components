package errorpage

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

// ErrorHandlerConfig controls how ErrorHandler renders errors.
type ErrorHandlerConfig struct {
	// Nonce is used for CSP-compliant inline scripts.
	Nonce string

	// Override allows per-error customization of the ErrorPageProps
	// before rendering. When the returned pointer is non-nil, its values
	// replace the derived props. When nil, the original derived props are used.
	Override func(err error, props ErrorPageProps) *ErrorPageProps

	// HTMLShell wraps the error page in a standalone HTML document with
	// DOCTYPE, html, head, title, and body tags, styled by the module's own
	// embedded stylesheet. Use when the error page is served as a standalone
	// HTTP response (not embedded in an existing layout).
	HTMLShell bool

	// JSON renders a JSON error response instead of HTML.
	// The response includes family, code, message, title, why, and fix fields.
	// Use for API endpoints or HTMX error handling.
	JSON bool

	// Lang sets the <html lang="..."> attribute when HTMLShell is true.
	// Defaults to "en" when empty.
	Lang string
}

// ErrorHandler returns an http.Handler that renders a go-error-family
// aware error page. Use it in your HTTP error handling:
//
//	http.HandleFunc("/api/...", func(w http.ResponseWriter, r *http.Request) {
//	    if err := doSomething(); err != nil {
//	        errorpage.ErrorHandler(err, errorpage.ErrorHandlerConfig{Nonce: nonce}).ServeHTTP(w, r)
//	        return
//	    }
//	    w.WriteHeader(http.StatusOK)
//	})
//
// applyRetrySuggestion fills an empty way out with a same-path Retry link
// when the error reports itself retryable (go-error-family promotes
// IsRetryable from oops). Explicit caller way outs always win.
func applyRetrySuggestion(props *ErrorPageProps, err error, path string) {
	if props.WayOut != "" || props.WayOutHref != "" || props.WayOutAction.Text != "" || props.SecondaryWayOut != "" {
		return
	}

	if retryable, ok := err.(interface{ IsRetryable() bool }); ok && retryable.IsRetryable() {
		props.WayOut = "Retry"
		props.WayOutHref = path
	}
}

func ErrorHandler(err error, cfg ErrorHandlerConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		props := FromError(err)
		props.ShowTimestamp = true

		// Retry suggestion: a retryable error with no caller-provided way
		// out gets one — a link back to the same path, so "Retry" truly
		// re-fires the request. An Override always wins (the suggestion is
		// applied BEFORE it).
		if !cfg.JSON {
			applyRetrySuggestion(&props, err, r.URL.Path)
		}

		if cfg.Override != nil {
			if overridden := cfg.Override(err, props); overridden != nil {
				props = *overridden
			}
		}

		if cfg.Nonce != "" {
			props.Nonce = cfg.Nonce
		}

		statusCode := props.StatusCode
		if statusCode == 0 {
			statusCode = FamilyStatusCode(props.Family)
		}

		if cfg.JSON {
			writeJSONError(w, statusCode, props)

			return
		}

		setNoIndexHeader(w)

		if cfg.HTMLShell {
			writeHTMLShell(w, r.Context(), statusCode, props, cfg.Lang, err)

			return
		}

		buf, renderErr := renderToBuffer(r.Context(), ErrorPage(props)) //nolint:contextcheck // intentional passthrough
		if renderErr != nil {
			slog.Error("error page render failed", "error", renderErr, "original_error", err)
			writeFallbackError(w, statusCode)

			return
		}

		writeBody(w, statusCode, buf)
	})
}

// writeHTMLShell renders the props inside the minimal HTML document shell
// and writes it; on render failure it writes the minimal fallback error —
// the response is always handled.
func writeHTMLShell(
	w http.ResponseWriter,
	ctx context.Context,
	statusCode int,
	props ErrorPageProps,
	lang string,
	originalErr error,
) {
	title := props.Title
	if title == "" {
		title = fmt.Sprintf("Error %d", statusCode)
	}

	if lang == "" {
		lang = "en"
	}

	html, renderErr := renderShellToBuffer(ctx, title, lang, props)
	if renderErr != nil {
		slog.Error("error page render failed", "error", renderErr, "original_error", originalErr)
		writeFallbackError(w, statusCode)

		return
	}

	writeBody(w, statusCode, html)
}

// WriteError writes an error page to an http.ResponseWriter.
// Convenience wrapper around ErrorHandler for simpler usage.
func WriteError(w http.ResponseWriter, r *http.Request, err error, nonce string) {
	ErrorHandler(err, ErrorHandlerConfig{Nonce: nonce}).ServeHTTP(w, r) //nolint:exhaustruct_v5 // minimal config
}

// WriteErrorPage writes a pre-configured error page with the given HTTP status code.
// If statusCode is 0, the status code is derived from props.Family via FamilyStatusCode.
// Use with the pre-built constructors:
//
//	errorpage.WriteErrorPage(w, r, 0, errorpage.NotFound(), "")
func WriteErrorPage(w http.ResponseWriter, r *http.Request, statusCode int, props ErrorPageProps, nonce string) {
	if statusCode == 0 {
		statusCode = FamilyStatusCode(props.Family)
	}

	if nonce != "" {
		props.Nonce = nonce
	}

	setNoIndexHeader(w)

	buf, renderErr := renderToBuffer(r.Context(), ErrorPage(props)) //nolint:contextcheck // intentional passthrough
	if renderErr != nil {
		slog.Error("error page render failed", "error", renderErr, "status_code", statusCode)
		writeFallbackError(w, statusCode)

		return
	}

	writeBody(w, statusCode, buf)
}

// WriteNotFound404 writes a NotFound404 page to an http.ResponseWriter with a
// 404 status code. Convenience wrapper for common 404 handler usage.
//
//	func main() {
//	    mux := http.NewServeMux()
//	    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//	        errorpage.WriteNotFound404(w, r, errorpage.DefaultNotFound404Props(), "")
//	    })
//	}
//
// The response carries X-Robots-Tag: noindex. Use WriteNotFound404Document
// when the page is served standalone (no layout component embedding it).
func WriteNotFound404(w http.ResponseWriter, r *http.Request, props NotFound404Props, nonce string) {
	if nonce != "" {
		props.Nonce = nonce
	}

	setNoIndexHeader(w)

	buf, renderErr := renderToBuffer(r.Context(), NotFound404(props)) //nolint:contextcheck // intentional passthrough
	if renderErr != nil {
		slog.Error("not found 404 page render failed", "error", renderErr)
		writeFallbackError(w, http.StatusNotFound)

		return
	}

	writeBody(w, http.StatusNotFound, buf)
}

// WriteNotFound404Document writes the NotFound404 page wrapped in a standalone
// HTML document (DOCTYPE, html lang, head with title and a noindex robots meta)
// with a 404 status code. Use it when nothing else renders the surrounding
// document — the ErrorHandler HTMLShell equivalent for the dedicated 404 page.
// Consumers with a layout component keep using WriteNotFound404 and render the
// fragment inside their own shell.
//
// The document carries its own stylesheet (the default palette, light or dark
// by the OS color scheme), so it renders styled without a consumer CSS build.
// nonce, when set, is written on that style element as well as on the page's
// scripts, so a nonce-based style-src policy passes it.
//
// lang sets the <html lang="..."> attribute and defaults to "en" when empty.
// The response carries X-Robots-Tag: noindex.
func WriteNotFound404Document(w http.ResponseWriter, r *http.Request, props NotFound404Props, nonce, lang string) {
	if nonce != "" {
		props.Nonce = nonce
	}

	if lang == "" {
		lang = "en"
	}

	title := props.Title
	if title == "" {
		title = notFound404DefaultTitle
	}

	setNoIndexHeader(w)

	buf, renderErr := renderDocumentShell(
		r.Context(),
		title,
		lang,
		props.Nonce,
		NotFound404(props), //nolint:contextcheck // templ render chain, intentional passthrough
	)
	if renderErr != nil {
		slog.Error("not found 404 document render failed", "error", renderErr)
		writeFallbackError(w, http.StatusNotFound)

		return
	}

	writeBody(w, http.StatusNotFound, buf)
}

func writeJSONError(w http.ResponseWriter, statusCode int, props ErrorPageProps) {
	resp := errorResponse{ //nolint:exhaustruct_v5 // Context set conditionally below
		Family:  string(props.Family),
		Code:    string(props.Code),
		Message: props.Message,
		Title:   props.Title,
		Why:     props.Why,
		Fix:     props.Fix,
		Trace:   props.Trace,
	}
	if len(props.Context) > 0 {
		ctx := make(map[string]string, len(props.Context))
		for _, p := range props.Context {
			ctx[p.Key] = p.Value
		}

		resp.Context = ctx
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	enc := jsontext.NewEncoder(w)
	if err := json.MarshalEncode(enc, resp); err != nil {
		slog.Error("JSON error response encode failed", "error", err)
	}
}

// renderToBuffer renders a templ component to a byte slice.
// This ensures the full document renders successfully before writing
// any bytes to the http.ResponseWriter, preventing truncated HTML
// at the wrong status code if rendering fails mid-stream.
func renderToBuffer(ctx context.Context, comp templ.Component) ([]byte, error) {
	var buf bytes.Buffer
	if err := comp.Render(ctx, &buf); err != nil {
		return nil, fmt.Errorf("render component: %w", err)
	}

	return buf.Bytes(), nil
}

// renderShellToBuffer renders the error page wrapped in a minimal HTML
// document to a byte slice, ensuring the full document renders before
// writing to the ResponseWriter.
func renderShellToBuffer(ctx context.Context, title, lang string, props ErrorPageProps) ([]byte, error) {
	buf, err := renderDocumentShell(
		ctx, title, lang, props.Nonce,
		ErrorPage(props), //nolint:contextcheck // templ render chain, intentional passthrough
	)
	if err != nil {
		return nil, fmt.Errorf("render error page shell (title=%q): %w", title, err)
	}

	return buf, nil
}

// renderDocumentShell wraps content in a standalone HTML document (DOCTYPE,
// html lang, head with charset/viewport/title, the shell stylesheet, body) and
// renders it fully to a byte slice. Every document this module serves is an
// error or 404 response, so the noindex robots meta is unconditional — an
// indexable error page is an impossible-want (defense against soft-404
// misconfigurations that serve error markup under a 2xx status).
//
// nonce is the document's explicit nonce; it is resolved under the ADR-0047
// precedence (a request context fills an empty one) so the style element and
// the page's scripts carry the same value.
func renderDocumentShell(ctx context.Context, title, lang, nonce string, content templ.Component) ([]byte, error) {
	style := shellStyleTag(utils.InlineNonce(ctx, nonce))

	shell := templ.ComponentFunc(func(_ context.Context, bw io.Writer) error {
		prologue := fmt.Sprintf(
			`<!DOCTYPE html><html lang="%s"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><meta name="robots" content="noindex"><title>%s</title>%s</head><body>`,
			html.EscapeString(lang),
			html.EscapeString(title),
			style,
		)
		if _, err := io.WriteString(bw, prologue); err != nil {
			return fmt.Errorf("write document shell prologue: %w", err)
		}

		renderErr := content.Render(ctx, bw)
		if renderErr != nil {
			return fmt.Errorf("render document content: %w", renderErr)
		}

		if _, err := io.WriteString(bw, `</body></html>`); err != nil {
			return fmt.Errorf("write document shell epilogue: %w", err)
		}

		return nil
	})

	var buf bytes.Buffer
	if err := shell.Render(ctx, &buf); err != nil {
		return nil, fmt.Errorf("render document shell (title=%q): %w", title, err)
	}

	return buf.Bytes(), nil
}

// shellStyleTag returns the style element that carries the shell stylesheet.
// The nonce attribute follows the omit-empty rule: it is written only when
// there is a nonce, because an empty value is rejected by strict CSP policies
// and its absence leaves 'unsafe-inline' style policies working.
func shellStyleTag(nonce string) string {
	attr := ""
	if nonce != "" {
		attr = fmt.Sprintf(` nonce="%s"`, html.EscapeString(nonce))
	}

	return fmt.Sprintf("<style%s>%s</style>", attr, shellStylesheet)
}

// setNoIndexHeader marks the response as non-indexable. Every HTML response
// this module writes is an error or 404 page: search engines must never
// index it, even when a misconfiguration serves error markup under a 2xx
// status (soft 404). Pairs with the unconditional noindex robots meta in
// renderDocumentShell.
func setNoIndexHeader(w http.ResponseWriter) {
	w.Header().Set("X-Robots-Tag", "noindex")
}

// writeBody writes a rendered error page with the correct status code and
// content type. Write failures are logged, not propagated: the headers are
// already sent, so the only recovery is the server log (a failed client
// disconnects on its own).
func writeBody(w http.ResponseWriter, statusCode int, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	if _, err := w.Write(body); err != nil {
		slog.Warn("error page write failed", "error", err)
	}
}

// writeFallbackError writes a minimal plain-text error response when
// the templ error page itself fails to render. This ensures the client
// always receives a response with the correct status code.
func writeFallbackError(w http.ResponseWriter, statusCode int) {
	setNoIndexHeader(w)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// If headers haven't been written yet, WriteHeader will succeed.
	// If they have (e.g. superedge case), this is a no-op.
	w.WriteHeader(statusCode)

	if _, err := fmt.Fprintf(w, "Error %d\n", statusCode); err != nil {
		slog.Warn("fallback error write failed", "error", err)
	}
}

// Verify interface compliance.
var _ http.Handler = ErrorHandler(nil, ErrorHandlerConfig{}) //nolint:exhaustruct_v5 // type check only
