package utils_test

import (
	"context"
	"errors"
	"io"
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

// TestSingletonScriptSurvivesTrailingLineComment pins the wrapper's closing
// brace on its own line: a body that ends in a line comment would otherwise
// comment the brace out and leave a script that cannot execute (found by the
// PR #129 review, 2026-12-17).
func TestSingletonScriptSurvivesTrailingLineComment(t *testing.T) {
	t.Parallel()

	js := utils.SingletonScriptJS("Setup", "window.ready=true; // setup")

	if !strings.HasSuffix(js, " // setup\n}") {
		t.Errorf("the closing brace must follow the body on a new line, tail: %q", js[max(0, len(js)-24):])
	}
}
