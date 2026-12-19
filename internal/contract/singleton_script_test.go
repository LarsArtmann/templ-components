package contract

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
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

// migratedSingletonScripts is the ratchet for the set of scripts migrated onto
// utils.SingletonScriptComponent. A migration adds its name here AND its case
// to the table in TestSingletonScriptsArriveThroughTheWriter; the test fails
// when the two disagree, so the set can grow but a deleted case cannot shrink
// it silently.
var migratedSingletonScripts = []string{"carousel", "command palette", "relative time", "tooltip aria"}

// TestSingletonScriptsArriveThroughTheWriter pins the migrated singleton
// scripts to utils.SingletonScriptComponent: the writer owns the page guard,
// the nonce rules AND the arrival rebinder (a MutationObserver replay over
// added subtrees), which is what makes a script-bearing component work when
// it first arrives inside a Datastar patch or an htmx swap — the ComponentJS
// review §7.1/§7.4 and TODO_LIST #523/#526. Each migration DROPS the script's
// own htmx event subscription and keeps its names inside a function scope.
func TestSingletonScriptsArriveThroughTheWriter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		script string
		output func() string
	}{
		{
			name:   "carousel",
			script: "Carousel",
			output: func() string {
				props := display.DefaultCarouselProps()
				props.Nonce = "n"

				return renderPlain(t, display.Carousel(props))
			},
		},
		{
			name:   "command palette",
			script: "Palette",
			output: func() string {
				props := display.DefaultCommandPaletteProps()
				props.Nonce = "n"

				return renderPlain(t, display.CommandPalette(props))
			},
		},
		{
			name:   "relative time",
			script: "RelativeTime",
			output: func() string {
				props := display.DefaultRelativeTimeProps()
				props.Nonce = "n"

				return renderPlain(t, display.RelativeTime(props))
			},
		},
		{
			name:   "tooltip aria",
			script: "TooltipAria",
			output: func() string {
				props := display.DefaultTooltipProps()
				props.Nonce = "n"

				return renderPlain(t, display.Tooltip(props))
			},
		},
	}

	cases := make([]string, 0, len(tests))
	for _, tt := range tests {
		cases = append(cases, tt.name)
	}

	sort.Strings(cases)

	baseline := append([]string(nil), migratedSingletonScripts...)
	sort.Strings(baseline)

	if strings.Join(cases, "|") != strings.Join(baseline, "|") {
		t.Fatalf(
			"the migrated singleton scripts (%d: %s) and the asserted cases (%d: %s) disagree — a migration adds both, a removed case is a regression",
			len(baseline),
			strings.Join(baseline, ", "),
			len(cases),
			strings.Join(cases, ", "),
		)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out := tt.output()
			guard := "if(!window.tc" + tt.script + "Attached){window.tc" + tt.script + "Attached=true;"

			utils.AssertContains(t, out, guard)
			utils.AssertContains(t, out, "__tcRebindRegister('"+tt.script+"',")
			utils.AssertContains(t, out, "new MutationObserver")
			utils.AssertContains(t, out, "observe(document.documentElement,{childList:true,subtree:true})")
			utils.AssertNotContains(t, out, "htmx:afterSettle")
			// The writer puts one function scope around the body, so nothing the
			// body declares is a page global (the carousel regression of
			// 2026-12-17); utils.TestSingletonScriptLeaksNoPageGlobal proves that
			// by running it, this pins that the rendered script carries it.
			assertSingletonBodyIsWrapped(t, out, tt.script)
		})
	}
}

// assertSingletonBodyIsWrapped fails when a rendered singleton script does
// not carry the writer's function scope around its body: the text after the
// page guard and the shared preamble must open that scope, and its closer
// must be the last thing before the closing script tag. Whatever the body
// declares then stays inside it.
func assertSingletonBodyIsWrapped(t *testing.T, out, script string) {
	t.Helper()

	const (
		opening = "(function(){\n"
		closing = "\n})();\n}"
	)

	wrapped := utils.SingletonScriptJS(script, "")

	open, ok := strings.CutSuffix(wrapped, opening+closing)
	if !ok {
		t.Fatalf("the %s writer does not put a function scope around the body", script)
	}

	if !strings.Contains(out, open) {
		t.Fatalf("the %s script does not open with the singleton writer's wrapper", script)
	}

	_, after, closed := strings.CutLast(out, closing)
	if !closed || !strings.HasPrefix(after, "</script>") {
		t.Fatalf("the %s script body does not end inside the writer's function scope", script)
	}
}

// htmxSubscriptionBaseline is every htmx event subscription the UI packages
// still hold: file, then event name and how often the file subscribes to it.
// The set may only shrink; a shrink lowers the number here in the same commit.
var htmxSubscriptionBaseline = map[string]map[string]int{
	filepath.Join("display", "kanban.go"): {"afterRequest": 1, "sendError": 1, "responseError": 1},
	filepath.Join("display", "shared.go"): {"afterSettle": 1},
}

// htmxSubscriptionReasons says why a baseline file is not on the writer yet.
var htmxSubscriptionReasons = map[string]string{
	filepath.Join("display", "kanban.go"): "the board re-renders after a move request and surfaces send/response errors (ADR-0041 move contract); migrate to the writer rebinder plus the transport's error events",
	filepath.Join("display", "shared.go"): "the table row href script re-binds on settle; migrate it to the writer rebinder, then remove the file from the baseline",
}

var htmxSubscriptionPattern = regexp.MustCompile(
	`addEventListener\(\\?['"` + "`" + `]htmx:([A-Za-z:]+)\\?['"` + "`" + `]`,
)

// TestHtmxSubscriptionPatternReadsBothStringForms pins the scanner on the
// ways a Go source spells a subscription: inside a raw string, and inside
// an interpreted one, where each quote is escaped in the source text.
func TestHtmxSubscriptionPatternReadsBothStringForms(t *testing.T) {
	t.Parallel()

	for _, src := range []string{
		"document.addEventListener('htmx:afterSwap',f)",
		`document.addEventListener("htmx:afterSwap",f)`,
		`document.addEventListener(\"htmx:afterSwap\",f)`,
		"document.addEventListener(`htmx:afterSwap`,f)",
	} {
		m := htmxSubscriptionPattern.FindStringSubmatch(src)
		if m == nil || m[1] != "afterSwap" {
			t.Errorf("the pattern must read the subscription in %q", src)
		}
	}
}

// TestHtmxSubscriptionRatchet keeps the library singleton scripts on the
// transport-agnostic arrival contract: no script under the UI packages may
// subscribe to an htmx event beyond the per-event baseline above. It reads
// the Go sources, the templ sources AND the generated templ Go files, because
// a subscription can be written in any of the three; a file-wide exemption
// would let a second listener appear beside a baselined one unnoticed.
// htmxSubscription is one listener site: the file and the htmx event.
type htmxSubscription struct {
	file  string
	event string
}

func TestHtmxSubscriptionRatchet(t *testing.T) {
	t.Parallel()

	counts := scanHtmxSubscriptions(t)

	for sub, n := range counts {
		if allowed := htmxSubscriptionBaseline[sub.file][sub.event]; n > allowed {
			t.Errorf(
				"%s subscribes %d times to htmx:%s, baseline allows %d — route the arrival work through utils.SingletonScriptComponent's rebinder instead",
				sub.file,
				n,
				sub.event,
				allowed,
			)
		}
	}

	for file, events := range htmxSubscriptionBaseline {
		for event, allowed := range events {
			if n := counts[htmxSubscription{file: file, event: event}]; n < allowed {
				t.Errorf(
					"%s now subscribes %d times to htmx:%s, baseline says %d — lower the baseline (%s)",
					file, n, event, allowed, htmxSubscriptionReasons[file],
				)
			}
		}
	}
}

// scanHtmxSubscriptions counts every htmx event subscription under the UI
// packages, per file and event.
func scanHtmxSubscriptions(t *testing.T) map[htmxSubscription]int {
	t.Helper()

	counts := map[htmxSubscription]int{}

	for _, dir := range []string{"display", "forms", "navigation", "feedback"} {
		for name, src := range uiPackageSources(t, dir) {
			for _, m := range htmxSubscriptionPattern.FindAllStringSubmatch(src, -1) {
				counts[htmxSubscription{file: filepath.Join(dir, name), event: m[1]}]++
			}
		}
	}

	return counts
}

// uiPackageSources reads the script-bearing sources of one UI package: Go
// and templ files, the generated templ Go included, tests excluded.
func uiPackageSources(t *testing.T, dir string) map[string]string {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join("..", "..", dir))
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	sources := map[string]string{}

	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasSuffix(name, "_test.go") {
			continue
		}

		isSource := strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".templ")
		if !isSource {
			continue
		}

		data, err := os.ReadFile(filepath.Join("..", "..", dir, name))
		if err != nil {
			t.Fatalf("read %s/%s: %v", dir, name, err)
		}

		sources[name] = string(data)
	}

	return sources
}
