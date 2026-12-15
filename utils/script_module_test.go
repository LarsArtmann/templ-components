package utils

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// scriptWriters are every exported inline-script writer: a contract that
// holds for one must hold for all of them.
var scriptWriters = map[string]func(string, string, string) templ.Component{
	"classic": ScriptComponent,
	"module":  ModuleScriptComponent,
}

func TestModuleScriptComponent(t *testing.T) {
	t.Parallel()

	const js = "export const ready = true;"

	render := func(t *testing.T, ctx context.Context, nonce string) string {
		t.Helper()

		var buf bytes.Buffer

		if err := ModuleScriptComponent(nonce, js, "test module").Render(ctx, &buf); err != nil {
			t.Fatalf("render: %v", err)
		}

		return buf.String()
	}

	t.Run("module tag wraps the verbatim script", func(t *testing.T) {
		t.Parallel()

		AssertEqual(
			t,
			"module tag",
			render(t, context.Background(), "nonce-1"),
			`<script type="module" nonce="nonce-1">`+"\n"+js+"</script>\n",
		)
	})

	t.Run("empty nonce omits the attribute", func(t *testing.T) {
		t.Parallel()

		got := render(t, context.Background(), "")
		if strings.Contains(got, "nonce=") {
			t.Errorf("empty nonce must render no nonce attribute (omit-empty rule): %s", got)
		}

		if !strings.HasPrefix(got, "<script type=\"module\">\n") {
			t.Errorf("module tag must still render: %s", got)
		}
	})

	t.Run("context fills an empty prop nonce", func(t *testing.T) {
		t.Parallel()

		got := render(t, ContextWithNonce(context.Background(), "ctx-nonce"), "")
		if !strings.HasPrefix(got, `<script type="module" nonce="ctx-nonce">`) {
			t.Errorf("context nonce not rendered on the module tag: %s", got)
		}
	})

	t.Run("classic writer output is unchanged", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		if err := ScriptComponent("nonce-1", js, "test script").Render(t.Context(), &buf); err != nil {
			t.Fatalf("render: %v", err)
		}

		AssertEqual(t, "classic tag", buf.String(), `<script nonce="nonce-1">`+"\n"+js+"</script>\n")
	})
}

// The HTML tokenizer closes a script element on "</script" in any letter
// case, so a refusal that only matched lowercase would let an upper-case tag
// inside a third-party bundle break out of the element unnoticed.
func TestScriptComponentRefusesCloseTagInAnyCase(t *testing.T) {
	t.Parallel()

	for i, hazard := range []string{`var s = "</SCRIPT>";`, `var s = "</ScRiPt>";`, "var s = '</script ';"} {
		for name, writer := range scriptWriters {
			t.Run(fmt.Sprintf("%s/%d", name, i), func(t *testing.T) {
				t.Parallel()

				var buf bytes.Buffer

				err := writer("nonce-1", hazard, "hazard demo").Render(t.Context(), &buf)
				if !errors.Is(err, ErrScriptCloseTag) {
					t.Fatalf(
						"hazard %q must refuse with ErrScriptCloseTag, got err=%v output=%q",
						hazard,
						err,
						buf.String(),
					)
				}
			})
		}
	}
}

// An HTML comment opener moves the HTML tokenizer into an escaped state and a
// following <script tag into its double-escaped one, where the writer's own
// close tag no longer closes the element: the rest of the page would land
// inside the script. Every verdict in this table was replayed through headless
// Chromium 152 on the document exactly as the writer emits it (2026-12-11):
// a refused body leaves the script element open, an accepted one is closed by
// the writer's tag. golang.org/x/net/html (v0.62.0) agrees except on a nested
// comment opener, which its tokenizer treats as a return to plain script data.
func TestScriptWritersRefuseABodyThatHidesTheCloseTag(t *testing.T) {
	t.Parallel()

	refused := []string{
		`var s = "<!-- <script>";`,
		`var s = "<!-- <SCRIPT >";`,
		"var s = '<!-- <script\t';",
		"var s = '<!-- <script\r';",
		"var s = '<!-- <script\f';",
		"// <!--\n// <script>\n",
		`var s = "<!-- <scriptx > <script >";`,
		`var s = "<!-- <script --!>";`,
		`var s = "<!-- a <!-- b <script x";`,
		`var s = "<!-- <script/";`,
	}

	accepted := []string{
		`var s = "<!-- <scr";`,
		`var s = "<!-- <scriptx>";`,
		`var s = "<!-- a --> <script";`,
		`var s = "<!-- <script -->";`,
		`var s = "<!-- <script --> <script";`,
		`var s = "<!-- -->";`,
		`var s = "<!--";`,
		`var s = "<script";`,
		`var s = "<\!-- <script";`,
		`var s = "<!-- <script";`,
		`var s = "<!--<script";`,
		`var s = "<!-- a <!-- b <script";`,
		`var s = "<!-- --!> <script";`,
		`var s = "<!-- x -- y --> <script";`,
		"console.log('<!-- ok -->');",
	}

	for name, writer := range scriptWriters {
		for i, body := range refused {
			t.Run(fmt.Sprintf("%s/refused/%d", name, i), func(t *testing.T) {
				t.Parallel()

				var buf bytes.Buffer

				err := writer("nonce-1", body, "hazard demo").Render(t.Context(), &buf)
				if !errors.Is(err, ErrScriptCommentOpener) {
					t.Fatalf(
						"body %q must refuse with ErrScriptCommentOpener, got err=%v output=%q",
						body,
						err,
						buf.String(),
					)
				}

				if !strings.Contains(err.Error(), "hazard demo") || buf.Len() != 0 {
					t.Errorf("refusal must name the errLabel and write nothing: err=%v bytes=%d", err, buf.Len())
				}
			})
		}

		for i, body := range accepted {
			t.Run(fmt.Sprintf("%s/accepted/%d", name, i), func(t *testing.T) {
				t.Parallel()

				var buf bytes.Buffer

				if err := writer("nonce-1", body, "comment demo").Render(t.Context(), &buf); err != nil {
					t.Fatalf("body %q is safe to inline, got err=%v", body, err)
				}

				out := buf.String()
				if got := strings.Count(out, "</script>"); got != 1 || !strings.HasSuffix(out, "</script>\n") {
					t.Errorf("a safe body must render exactly one close tag, at the tail: %q", out)
				}
			})
		}
	}
}
