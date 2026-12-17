package contract

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/display"
	"github.com/larsartmann/templ-components/utils"
)

// renderPlain renders a component with no nonce so the script tag renders
// without a nonce attribute (the omit-empty rule keeps non-CSP pages working).
func renderPlain(t *testing.T, c templ.Component) string {
	t.Helper()

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatalf("render: %v", err)
	}

	return b.String()
}

// TestSingletonScriptsArriveThroughTheWriter pins the migrated singleton
// scripts to utils.SingletonScriptComponent: the writer owns the page guard,
// the nonce rules AND the arrival rebinder (a MutationObserver replay over
// added subtrees), which is what makes a script-bearing component work when
// it first arrives inside a Datastar patch or an htmx swap — the ComponentJS
// review §7.1/§7.4 and TODO_LIST #523/#526. The migrated set must grow, never
// shrink; each migration DROPS the script's own htmx event subscription.
func TestSingletonScriptsArriveThroughTheWriter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		output   func() string
		guard    string
		rebinder string
	}{
		{
			name: "carousel",
			output: func() string {
				props := display.DefaultCarouselProps()
				props.Nonce = "n"

				return renderPlain(t, display.Carousel(props))
			},
			guard:    "if(!window.tcCarouselAttached){window.tcCarouselAttached=true;",
			rebinder: "__tcRebindRegister('Carousel',",
		},
		{
			name: "relative time",
			output: func() string {
				props := display.DefaultRelativeTimeProps()
				props.Nonce = "n"

				return renderPlain(t, display.RelativeTime(props))
			},
			guard:    "if(!window.tcRelativeTimeAttached){window.tcRelativeTimeAttached=true;",
			rebinder: "__tcRebindRegister('RelativeTime',",
		},
		{
			name: "tooltip aria",
			output: func() string {
				props := display.DefaultTooltipProps()
				props.Nonce = "n"

				return renderPlain(t, display.Tooltip(props))
			},
			guard:    "if(!window.tcTooltipAriaAttached){window.tcTooltipAriaAttached=true;",
			rebinder: "__tcRebindRegister('TooltipAria',",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out := tt.output()

			utils.AssertContains(t, out, tt.guard)
			utils.AssertContains(t, out, tt.rebinder)
			utils.AssertContains(t, out, "new MutationObserver")
			utils.AssertContains(t, out, "observe(document.documentElement,{childList:true,subtree:true})")
			utils.AssertNotContains(t, out, "htmx:afterSettle")
		})
	}
}

// TestHtmxSubscriptionRatchet keeps the library singleton scripts on the
// transport-agnostic arrival contract: no hand-written script under the UI
// packages may subscribe to an htmx event, EXCEPT the files in the baseline
// below. The set may only shrink — every shrink tightens the baseline in the
// same commit.
func TestHtmxSubscriptionRatchet(t *testing.T) {
	t.Parallel()

	baseline := map[string]string{
		filepath.Join("display", "kanban.go"): "kanban's afterSettle re-render hook is part of the ADR-0041 move contract; migrate to the writer rebinder separately",
		filepath.Join("display", "shared.go"): "table row href re-bind + remaining scripts; migrate to the writer rebinder separately",
	}

	haystacks := []string{
		"addEventListener('htmx:",
		`addEventListener("htmx:`,
		"addEventListener(\"htmx:",
	}

	found := map[string]bool{}

	for _, dir := range []string{"display", "forms", "navigation", "feedback"} {
		entries, err := os.ReadDir(filepath.Join("..", "..", dir))
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}

		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
				strings.HasSuffix(name, "_templ.go") {
				continue
			}

			data, err := os.ReadFile(filepath.Join("..", "..", dir, name))
			if err != nil {
				t.Fatalf("read %s/%s: %v", dir, name, err)
			}

			for _, needle := range haystacks {
				if strings.Contains(string(data), needle) {
					found[filepath.Join(dir, name)] = true

					break
				}
			}
		}
	}

	for file := range found {
		if _, ok := baseline[file]; !ok {
			t.Errorf(
				"new htmx event subscription in %s — route it through utils.SingletonScriptComponent's rebinder instead, or extend the baseline with a reason",
				file,
			)
		}
	}

	for file, reason := range baseline {
		if !found[file] {
			t.Logf(
				"baseline entry %s no longer subscribes to htmx events — remove it and its reason (%s)",
				file,
				reason,
			)
		}
	}
}
