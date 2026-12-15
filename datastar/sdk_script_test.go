package datastar

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/go-datastar/static"
	"github.com/larsartmann/templ-components/utils"
)

func TestSDKScriptDefault(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(DefaultSDKScriptProps()))

	utils.AssertContains(t, output, `<script type="module"`)
	utils.AssertContains(t, output,
		`src="https://cdn.jsdelivr.net/gh/starfederation/datastar@1.0.4/bundles/datastar.js"`)
}

func TestSDKScriptSelfHosted(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{
		Src: "/static/datastar.js",
	}))

	utils.AssertContains(t, output, `src="/static/datastar.js"`)
	utils.AssertNotContains(t, output, "cdn.jsdelivr.net")
}

// Self-hosting must not emit the CDN preconnect: there is no cross-origin
// connection to warm, and a dangling preconnect to jsdelivr would leak the
// page load to a third party even on fully self-hosted deployments.
func TestSDKScriptSelfHostedOmitsPreconnect(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{
		Src: "/static/datastar.js",
	}))

	utils.AssertNotContains(t, output, "preconnect")
}

func TestSDKScriptPreconnect(t *testing.T) {
	t.Parallel()

	defaultCDN := utils.Render(t, SDKScript(DefaultSDKScriptProps()))
	utils.AssertContains(t, defaultCDN, `<link rel="preconnect" href="https://cdn.jsdelivr.net" crossorigin>`)

	customCDN := utils.Render(t, SDKScript(SDKScriptProps{
		CDN: "https://unpkg.com",
	}))
	utils.AssertContains(t, customCDN, `<link rel="preconnect" href="https://unpkg.com" crossorigin>`)
}

// CDN + nonce must combine: preconnect link first, then the nonced module
// script. Guarded by sdk_script_cdn_nonce.golden for the full document shape.
func TestSDKScriptCDNWithNonce(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{
		Nonce:   "test-nonce-123",
		Version: DatastarVersion1_0_3,
	}))

	utils.AssertContains(t, output, `<link rel="preconnect" href="https://cdn.jsdelivr.net" crossorigin>`)
	utils.AssertContains(t, output, `<script type="module" nonce="test-nonce-123"`)
	utils.AssertContains(
		t,
		output,
		`src="https://cdn.jsdelivr.net/gh/starfederation/datastar@1.0.3/bundles/datastar.js"`,
	)
}

func TestSDKScriptCustomCDN(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{
		CDN:     "https://unpkg.com",
		Version: DatastarVersion1_0_3,
	}))

	utils.AssertContains(t, output, `src="https://unpkg.com/starfederation/datastar@1.0.3/bundles/datastar.js"`)
}

func TestSDKScriptNonce(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{
		Nonce: "abc123",
	}))

	utils.AssertContains(t, output, `nonce="abc123"`)
}

func TestSDKScriptDefaultProps(t *testing.T) {
	t.Parallel()

	props := DefaultSDKScriptProps()

	if props.Version != DatastarVersion1_0_4 {
		t.Errorf("expected Version=%s, got %s", DatastarVersion1_0_4, props.Version)
	}
}

// The inline self-host path is asserted against the pinned bytes rather than
// kept as a golden: TestPinnedRuntimeBundleContract already pins the bundle
// by sha256, and a 33 KB golden would churn on every runtime bump.
func TestSDKScriptSelfHostRendersThePinnedBundleInline(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{Src: SelfHost, Nonce: "nonce-1"}))

	want := `<script type="module" nonce="nonce-1">` + "\n" + string(static.Bytes()) + "</script>"
	if output != want {
		t.Fatalf(
			"not the module tag around the pinned bundle: got %d bytes, want %d; head %.60q",
			len(output),
			len(want),
			output,
		)
	}
}

func TestSDKScriptSelfHostEmptyNonceOmitsTheAttribute(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, SDKScript(SDKScriptProps{Src: SelfHost}))

	want := "<script type=\"module\">\n" + string(static.Bytes()) + "</script>"
	if output != want {
		t.Fatalf(
			"empty nonce must leave a plain module tag around the pinned bundle: got %d bytes, want %d; head %.60q",
			len(output),
			len(want),
			output,
		)
	}
}

func TestSDKScriptSelfHostTakesTheNonceFromTheRequestContext(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	ctx := utils.ContextWithNonce(t.Context(), "ctx-nonce")
	if err := SDKScript(SDKScriptProps{Src: SelfHost}).Render(ctx, &buf); err != nil {
		t.Fatalf("render: %v", err)
	}

	if !strings.HasPrefix(buf.String(), `<script type="module" nonce="ctx-nonce">`) {
		t.Errorf("context nonce not rendered on the inline module tag: %.80q", buf.String())
	}
}

func TestSDKScriptSelfHostAcceptsThePinnedVersionAndRefusesAnother(t *testing.T) {
	t.Parallel()

	pinned := utils.Render(t, SDKScript(SDKScriptProps{Src: SelfHost, Version: DatastarVersion1_0_4}))
	if !strings.HasPrefix(pinned, "<script type=\"module\">\n") {
		t.Errorf("the pinned Version must render the inline bundle: %.80q", pinned)
	}

	var buf bytes.Buffer

	err := SDKScript(SDKScriptProps{Src: SelfHost, Version: DatastarVersion1_0_3}).Render(t.Context(), &buf)
	if err == nil {
		t.Fatalf(
			"another Version must refuse instead of serving a build the consumer did not ask for, got %d bytes",
			buf.Len(),
		)
	}

	if !errors.Is(err, ErrSelfHostVersionMismatch) {
		t.Errorf("refusal must wrap ErrSelfHostVersionMismatch, got: %v", err)
	}

	if !strings.Contains(err.Error(), "1.0.3") || buf.Len() != 0 {
		t.Errorf("refusal must name the requested version and write nothing: err=%v bytes=%d", err, buf.Len())
	}
}

// An inline module ends at the first "</script" in any letter case, and an
// HTML comment opener followed by a <script tag would swallow the close tag,
// so a bundle bump that introduces either would cut the runtime short or leak
// the rest of the page into the script. utils.ModuleScriptComponent refuses
// such a body, which turns that into a loud failure at the first SelfHost
// render. An inline copy also has no src URL, so a runtime that read its own
// script position would behave differently inline. This test names the three
// bundle properties the inline render rests on.
func TestPinnedBundleIsInlineSafe(t *testing.T) {
	t.Parallel()

	bundle := string(static.Bytes())

	if strings.Contains(strings.ToLower(bundle), "</script") {
		t.Error("pinned bundle carries a script close tag: it cannot be rendered inline")
	}

	if strings.Contains(bundle, "<!--") {
		t.Error("pinned bundle carries an HTML comment opener: it cannot be rendered inline")
	}

	for _, positionRead := range []string{"currentScript.src", "import.meta"} {
		if strings.Contains(bundle, positionRead) {
			t.Errorf("pinned bundle reads its own script position (%s): an inline copy has no src URL", positionRead)
		}
	}
}
