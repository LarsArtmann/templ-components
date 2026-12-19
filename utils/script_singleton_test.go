package utils_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

func renderNonce(t *testing.T, c templ.Component, nonce string) string {
	t.Helper()

	ctx := context.Background()
	if nonce != "" {
		ctx = templ.WithNonce(ctx, nonce)
	}

	var b strings.Builder
	if err := c.Render(ctx, &b); err != nil {
		t.Fatalf("render: %v", err)
	}

	return b.String()
}

func TestSingletonScriptWrapsGuardAndRegistry(t *testing.T) {
	t.Parallel()

	out := renderNonce(
		t,
		utils.SingletonScriptComponent(
			"",
			"RelativeTime",
			"SETUP();__tcRebindRegister(\"RelativeTime\",tick);",
			"test",
		),
		"",
	)

	for _, want := range []string{
		"if(!window.tcRelativeTimeAttached){window.tcRelativeTimeAttached=true;",
		"window.__tcRebindRegister=function(n,f)",
		"new MutationObserver",
		"observe(document.documentElement,{childList:true,subtree:true})",
		"SETUP();__tcRebindRegister(\"RelativeTime\",tick);",
		"<script>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered singleton script misses %q\n%s", want, out)
		}
	}
}

func TestSingletonScriptNonceOmitEmpty(t *testing.T) {
	t.Parallel()

	withNonce := renderNonce(t, utils.SingletonScriptComponent("", "X", "A;", "t"), "n1")
	if !strings.Contains(withNonce, `nonce="n1"`) {
		t.Errorf("explicit nonce must render: %s", withNonce)
	}

	without := renderNonce(t, utils.SingletonScriptComponent("", "X", "A;", "t"), "")
	if strings.Contains(without, "nonce=") {
		t.Errorf("empty nonce must OMIT the attribute entirely: %s", without)
	}
}

func TestSingletonScriptRefusesCloseTag(t *testing.T) {
	t.Parallel()

	c := utils.SingletonScriptComponent("", "X", "var a='</script>';", "t")

	err := c.Render(context.Background(), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "</script>") {
		t.Errorf("close-tag body must be refused, got: %v", err)
	}
}

func TestSingletonScriptDistinctGuards(t *testing.T) {
	t.Parallel()

	a := utils.SingletonScriptJS("Alpha", "A;")
	b := utils.SingletonScriptJS("Beta", "B;")

	if !strings.Contains(a, "tcAlphaAttached") || !strings.Contains(b, "tcBetaAttached") {
		t.Errorf("guard flags must derive from the name:\n%s\n%s", a, b)
	}
}

func TestSingletonScriptRefusesBadName(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "1abc", "Car ousel", `Car"ousel`, "a;b", "Car-ousel", "Ünicode"} {
		err := utils.SingletonScriptComponent("", name, "SETUP();", "test script").
			Render(context.Background(), io.Discard)
		if !errors.Is(err, utils.ErrSingletonName) {
			t.Errorf("name %q: want ErrSingletonName, got %v", name, err)
		}
	}

	for _, name := range []string{"Carousel", "_private", "A1_b2"} {
		if err := utils.SingletonScriptComponent("", name, "SETUP();", "test script").
			Render(context.Background(), io.Discard); err != nil {
			t.Errorf("name %q: unexpected error %v", name, err)
		}
	}
}

// TestSingletonScriptSurvivesTrailingLineComment pins the wrapper's closer on
// its own line: a body that ends in a line comment would otherwise comment
// the closer out and leave a script that cannot execute (found by the PR
// #129 review, 2026-12-17).
func TestSingletonScriptSurvivesTrailingLineComment(t *testing.T) {
	t.Parallel()

	js := utils.SingletonScriptJS("Setup", "window.ready=true; // setup")

	if !strings.HasSuffix(js, " // setup\n})();\n}") {
		t.Errorf("the closer must follow the body on a new line, tail: %q", js[max(0, len(js)-24):])
	}
}

// TestSingletonScriptBodyRunsInOneFunctionScope pins the wrapper the writer
// emits: the whole body sits between one opener and one closer, so no
// component has to remember a function scope of its own.
func TestSingletonScriptBodyRunsInOneFunctionScope(t *testing.T) {
	t.Parallel()

	for _, body := range []string{"var leaked=1;", "(function(){})();var leaked=1;(function(){})();"} {
		js := utils.SingletonScriptJS("Setup", body)

		if !strings.HasSuffix(js, "(function(){\n"+body+"\n})();\n}") {
			t.Errorf("body %q must sit inside the writer's one function scope:\n%s", body, js)
		}
	}
}

// singletonGlobalsRunner is a node program: it runs the script it reads on
// stdin in a fresh context with a document stub and prints, sorted and as
// JSON, the names that script added to that context.
const singletonGlobalsRunner = `const fs=require("fs"),vm=require("vm");` + "\n" +
	`const ctx={};ctx.window=ctx;` + "\n" +
	`ctx.document={addEventListener(){},querySelectorAll(){return[];},documentElement:{}};` + "\n" +
	`ctx.MutationObserver=function(){this.observe=function(){}};` + "\n" +
	`vm.createContext(ctx);` + "\n" +
	`const before=new Set(Object.getOwnPropertyNames(ctx));` + "\n" +
	`vm.runInContext(fs.readFileSync(0,"utf8"),ctx);` + "\n" +
	`process.stdout.write(JSON.stringify(Object.getOwnPropertyNames(ctx).filter(n=>!before.has(n)).sort()));` + "\n"

// TestSingletonScriptLeaksNoPageGlobal runs what the writer renders in node
// and requires that the only names it adds to the page are the writer's
// own: what a body declares stays inside the function the writer puts
// around it, whether the body is one setup function or two (the carousel
// regression of 2026-12-17, and the two-function shape the next review
// proposed). The control at the end proves the runner sees a declaration
// that is not inside that function.
//
// Skips, loudly, when node is not on PATH: the skip is a missing verdict,
// not a pass. Read the output before claiming the check ran.
func TestSingletonScriptLeaksNoPageGlobal(t *testing.T) {
	t.Parallel()

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH: the page-global check did NOT run; run it where node exists (nix run .#verify)")
	}

	const register = "__tcRebindRegister('Setup',function(){});__tcRebindOnRemove('Setup',function(){});"

	for _, body := range []string{
		"var leaked=1;",
		"function setup(){}",
		"let hidden=1;const fixed=2;class Kind{}",
		"(function(){})();var leaked=1;(function(){})();",
		register + "var leaked=1;",
	} {
		for _, name := range pageGlobalsAddedBy(t, node, utils.SingletonScriptJS("Setup", body)) {
			if !strings.HasPrefix(name, "__tc") && name != "tcSetupAttached" {
				t.Errorf("body %q adds the page global %q: the writer's function scope must hold it", body, name)
			}
		}
	}

	// Control: the same script without the writer's function scope leaks.
	unwrapped := strings.Replace(utils.SingletonScriptJS("Setup", "var leaked=1;"), "(function(){\n", "", 1)
	unwrapped = strings.Replace(unwrapped, "\n})();\n}", "\n}", 1)

	leaked := false

	for _, name := range pageGlobalsAddedBy(t, node, unwrapped) {
		leaked = leaked || name == "leaked"
	}

	if !leaked {
		t.Fatalf("the control script must leak `leaked`; the runner cannot see a page global")
	}
}

// TestSingletonScriptRegistersARemovalRebinderFirst pins that a body can
// register a removal rebinder before its first arrival rebinder: both
// registries exist before the body's first statement. The command palette
// body registers in that order, and while the removal registry was defined
// by the first arrival registration that body threw there and bound
// nothing: every palette on the page stayed closed (caught by the browser
// suite of PR #131).
//
// Skips, loudly, when node is not on PATH: the skip is a missing verdict,
// not a pass.
func TestSingletonScriptRegistersARemovalRebinderFirst(t *testing.T) {
	t.Parallel()

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip(
			"node not on PATH: the registration-order check did NOT run; run it where node exists (nix run .#verify)",
		)
	}

	added := pageGlobalsAddedBy(
		t,
		node,
		utils.SingletonScriptJS(
			"Setup",
			"__tcRebindOnRemove('Setup',function(){});__tcRebindRegister('Setup',function(){});",
		),
	)

	for _, name := range []string{"__tcRebind", "__tcRebindOnRemoveHooks", "__tcObserver"} {
		if !slices.Contains(added, name) {
			t.Errorf("a removal rebinder registered first must take effect: %q is missing from %v", name, added)
		}
	}
}

// pageGlobalsAddedBy runs script in node and returns the names it added to
// the page.
func pageGlobalsAddedBy(t *testing.T, node, script string) []string {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), node, "-e", singletonGlobalsRunner)
	cmd.Stdin = strings.NewReader(script)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run the page-global runner: %v\n%s", err, out)
	}

	var added []string

	if err := json.Unmarshal(out, &added); err != nil {
		t.Fatalf("decode the runner's answer %q: %v", out, err)
	}

	return added
}
