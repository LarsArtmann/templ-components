package errorpage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

const elidedShellStylesheet = "/* shell stylesheet elided in the golden; pinned by the tests in shell_stylesheet_test.go */"

// elideShellStylesheet replaces the body of a document's shell style element
// with a marker. The two document goldens pin the markup a consumer's server
// emits; carrying the compiled stylesheet in them would add 41 KB per file
// and re-baseline both on every recompile.
func elideShellStylesheet(document string) string {
	open := strings.Index(document, "<style")
	if open < 0 {
		return document
	}

	body := open + strings.Index(document[open:], ">") + 1
	closeTag := strings.Index(document[body:], "</style>")

	if closeTag < 0 {
		return document
	}

	closeTag += body

	return document[:body] + elidedShellStylesheet + document[closeTag:]
}

// TestShellStylesheetIsInlineSafe pins the two tokens that would let the
// stylesheet break out of its style element, and the dark scheme the document
// relies on in place of a theme script.
func TestShellStylesheetIsInlineSafe(t *testing.T) {
	t.Parallel()

	lower := strings.ToLower(shellStylesheet)

	for _, token := range []string{"</style", "<!--"} {
		if strings.Contains(lower, token) {
			t.Errorf("shell stylesheet carries %q: the writer could no longer close the style element", token)
		}
	}

	if !strings.Contains(lower, "prefers-color-scheme:dark") {
		t.Error("shell stylesheet lost the dark scheme media query")
	}
}

// TestShellStylesheetCoversThePages checks the stylesheet for one rule from
// each part of a styled document: the page canvas in both schemes, the icon
// sizing, the 404 numeral gradient, and the color scheme of the controls.
func TestShellStylesheetCoversThePages(t *testing.T) {
	t.Parallel()

	for _, want := range []string{
		".min-h-screen",
		`.dark\:bg-gray-900`,
		"prefers-color-scheme:dark",
		"color-scheme:light dark",
		".h-5",
		".bg-linear-to-br",
	} {
		if !strings.Contains(shellStylesheet, want) {
			t.Errorf("shell stylesheet lacks %s", want)
		}
	}
}

// TestShellStylesheetIsFresh recompiles shell.css with the tailwindcss on
// PATH and compares the output with the embedded bytes. It skips without the
// binary (the plain test jobs have none); the CSS Freshness job runs it where
// the binary exists, and scripts/release.sh recompiles every registered
// target at cut time.
func TestShellStylesheetIsFresh(t *testing.T) {
	t.Parallel()

	tailwind, err := exec.LookPath("tailwindcss")
	if err != nil {
		t.Skipf("tailwindcss not on PATH: %v", err)
	}

	// go test runs in the package directory, which is where shell.css lives.
	output := filepath.Join(t.TempDir(), "shell.css")

	cmd := exec.CommandContext(t.Context(), tailwind,
		"--input", "shell.css",
		"--output", output,
		"--minify",
	)

	if compileOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tailwindcss: %v\n%s", err, compileOut)
	}

	fresh, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read fresh compile: %v", err)
	}

	if string(fresh) != shellStylesheet {
		t.Error("static/shell.css is stale: a fresh compile of shell.css differs from the embedded bytes.\n" +
			"Recompile and commit: tailwindcss -i errorpage/shell.css -o errorpage/static/shell.css --minify")
	}
}

// TestDocumentShellCarriesTheStylesheet covers both standalone document
// paths: the style element sits in the head, carries the nonce only when
// there is one, and holds exactly the embedded stylesheet.
func TestDocumentShellCarriesTheStylesheet(t *testing.T) {
	t.Parallel()

	write404 := func(nonce string) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) {
			WriteNotFound404Document(w, r, DefaultNotFound404Props(), nonce, "en")
		}
	}

	writeShell := func(nonce string) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) {
			ErrorHandler(&testError{msg: "boom"}, ErrorHandlerConfig{HTMLShell: true, Nonce: nonce}).ServeHTTP(w, r)
		}
	}

	tests := []struct {
		name  string
		write func(http.ResponseWriter, *http.Request)
		nonce string
	}{
		{"404 document with a nonce", write404("doc-nonce"), "doc-nonce"},
		{"404 document without a nonce", write404(""), ""},
		{"error document with a nonce", writeShell("doc-nonce"), "doc-nonce"},
		{"error document without a nonce", writeShell(""), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := httptest.NewRecorder()
			tt.write(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/missing", nil))

			body := w.Body.String()

			wantTag := "<style>"
			if tt.nonce != "" {
				wantTag = `<style nonce="` + tt.nonce + `">`
			}

			if !strings.Contains(body, wantTag+shellStylesheet+"</style>") {
				t.Errorf("document lacks its style element %q with the embedded stylesheet", wantTag)
			}

			if strings.Contains(body, `nonce=""`) {
				t.Error("document renders an empty nonce attribute (omit-empty rule)")
			}

			style := strings.Index(body, "<style")
			head := strings.Index(body, "</head>")

			if style < 0 || head < 0 || style > head {
				t.Errorf("style element is not inside the head (style at %d, </head> at %d)", style, head)
			}

			if count := strings.Count(body, "</style>"); count != 1 {
				t.Errorf("document carries %d style elements, want 1", count)
			}
		})
	}
}

// TestDocumentShellNonceFollowsThePageScripts pins the ADR-0047 precedence
// for the shell: a nonce that only the request context carries reaches the
// style element and the page's scripts alike.
func TestDocumentShellNonceFollowsThePageScripts(t *testing.T) {
	t.Parallel()

	ctx := templ.WithNonce(context.Background(), "ctx-nonce")

	w := httptest.NewRecorder()
	WriteNotFound404Document(w, httptest.NewRequestWithContext(ctx, http.MethodGet, "/missing", nil),
		DefaultNotFound404Props(), "", "en")

	body := w.Body.String()

	if !strings.Contains(body, `<style nonce="ctx-nonce">`) {
		t.Error("style element did not take the context nonce")
	}

	if !strings.Contains(body, `<script nonce="ctx-nonce">`) {
		t.Error("go-back script did not take the context nonce")
	}
}

// TestElideShellStylesheet keeps the golden helper honest: only the body of
// the style element changes, and a document without one is returned as is.
func TestElideShellStylesheet(t *testing.T) {
	t.Parallel()

	document := `<head><style nonce="n">BODY</style></head>`
	want := `<head><style nonce="n">` + elidedShellStylesheet + `</style></head>`

	if got := elideShellStylesheet(document); got != want {
		t.Errorf("elideShellStylesheet = %q, want %q", got, want)
	}

	if got := elideShellStylesheet("<head></head>"); got != "<head></head>" {
		t.Errorf("document without a style element was changed: %q", got)
	}
}
