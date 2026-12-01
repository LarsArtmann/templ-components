package layout

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

// pinnedHTMXBundleSHA256 is the SHA-256 of layout/static/htmx.min.js: the
// unmodified dist/htmx.min.js of htmx.org 2.0.11 as served by jsDelivr
// (52182 bytes). The same bytes stand behind the CDN URL DefaultPageProps
// emits and behind sriHTMXMainDefault, so a page gets one htmx build whether
// it self-hosts through the embed or loads the CDN script. Re-audited
// 2026-12-01 on the 2.0.10 → 2.0.11 bump: the responseHandling defaults, the
// afterRequest/afterOnLoad event pair, the queue-last default for a submit
// while a request is in flight, the [autofocus] focus pass and the
// indicator/request class names are unchanged; 2.0.11 adds <hx-partial>
// template handling, an allowScriptTags guard in script normalization,
// Object.assign for merging, hasHeader()-based response-header lookups and
// the hx-push-url="false" fix. The 2.0.10 embed was a beautified copy of the
// minified build under a .min.js name; it matched no upstream artifact.
const pinnedHTMXBundleSHA256 = "d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717"

// TestPinnedHTMXBundleContract pins the runtime surface this library
// integrates against, as verified byte-for-byte in the embedded bundle
// (parity with datastar.TestPinnedRuntimeBundleContract). Every wired
// component, the kanban pending register, LoadMore focus handling and the
// htmx loading indicators read behavior out of this file; an htmx bump that
// renames or removes any pinned token fails here and forces a re-audit
// (docs/transport-wiring.md) instead of a silent breakage.
func TestPinnedHTMXBundleContract(t *testing.T) {
	t.Parallel()

	bundle := htmxSource

	for _, token := range []string{
		// The version marker is the only version signal in the bundle.
		`version:"` + string(HTMXVersion2_0_11) + `"`,
		// Response-status ladder every wired exchange relies on: 2xx/3xx
		// swap, 204 and 4xx/5xx do not (docs/transport-wiring.md).
		`responseHandling:[{code:"204",swap:false},{code:"[23]..",swap:true},{` +
			`code:"[45]..",swap:false,error:true}]`,
		// Events with registered listeners in this library: the kanban
		// pending register, the retry counter and the busy cues
		// (htmx:afterRequest fires from onload for 2xx/4xx/5xx and from
		// onerror/ontimeout/onabort).
		`"htmx:afterRequest"`,
		`"htmx:afterOnLoad"`,
		`"htmx:xhr:"`,
		`"htmx:responseError"`,
		`"htmx:sendError"`,
		`"htmx:beforeSwap"`,
		`"htmx:afterSettle"`,
		`"htmx:oobBeforeSwap"`,
		// LoadMoreProps.FocusOnSwap: the runtime focuses the swapped-in
		// [autofocus] element.
		`[autofocus]`,
		// Loading state class names the components style
		// (LoadingButton, LoadingIndicator, PolledRegion).
		`indicatorClass:"htmx-indicator"`,
		`requestClass:"htmx-request"`,
		// Class merging across swaps settles these attributes.
		`attributesToSettle:["class","style","width","height"]`,
	} {
		if !strings.Contains(bundle, token) {
			t.Errorf("pinned htmx bundle no longer contains %q — re-audit the integration", token)
		}
	}

	structure := []struct {
		name    string
		pattern string
		fact    string
	}{
		{
			name:    "request outcome flags",
			pattern: `\w+\.failed=\w+;\w+\.successful=!\w+`,
			fact:    "afterRequest handlers branch on detail.successful (true only for swapping responses)",
		},
		{
			name:    "queue-last default",
			pattern: `queuedRequests=\[\];\w+\.queuedRequests\.push\(`,
			fact:    "a submit while the same element's request is in flight queues as last instead of aborting",
		},
	}
	for _, tc := range structure {
		if !regexp.MustCompile(tc.pattern).MatchString(bundle) {
			t.Errorf("pinned htmx bundle no longer matches %s (%s)", tc.pattern, tc.fact)
		}
	}

	if strings.Contains(strings.ToLower(bundle), "</script") {
		t.Error("pinned htmx bundle contains a closing script tag, the raw inline embed would break out of the element")
	}

	if got := bundleSHA256(); got != pinnedHTMXBundleSHA256 {
		t.Errorf(
			"embedded htmx bundle sha256 changed: got %s, want %s — re-audit per docs/transport-wiring.md",
			got,
			pinnedHTMXBundleSHA256,
		)
	}
}

// TestPinnedHTMXVersionAlignment ties the three version surfaces together:
// the embedded bytes, the CDN default and the SRI table.
func TestPinnedHTMXVersionAlignment(t *testing.T) {
	t.Parallel()

	if defaultHTMXVersion != HTMXVersion2_0_11 {
		t.Errorf("defaultHTMXVersion = %q, want HTMXVersion2_0_11", defaultHTMXVersion)
	}

	if !strings.Contains(htmxSource, `version:"`+string(defaultHTMXVersion)+`"`) {
		t.Errorf("embedded htmx bundle is not version %s", defaultHTMXVersion)
	}

	if got := htmxMainSRI(defaultHTMXVersion); got != sriHTMXMainDefault {
		t.Errorf("htmxMainSRI(%s) = %q, want sriHTMXMainDefault", defaultHTMXVersion, got)
	}

	if got := DefaultPageProps().HTMXVersion; got != defaultHTMXVersion {
		t.Errorf("DefaultPageProps().HTMXVersion = %q, want %q", got, defaultHTMXVersion)
	}
}

// TestEmbeddedHTMXMatchesCDNBytes fetches the CDN script DefaultPageProps
// emits and verifies it is byte-identical to the embedded copy, so the
// self-hosted and the CDN path ship the same build. Skipped under -short and
// on network errors, like TestPinnedSRIMatchesCDN.
func TestEmbeddedHTMXMatchesCDNBytes(t *testing.T) {
	t.Parallel()

	body := fetchCDNScript(t, htmxScriptURL(defaultHTMXVersion, ""))
	if body == nil {
		return
	}

	if got := bundleSHA256Bytes(body); got != pinnedHTMXBundleSHA256 {
		t.Errorf(
			"CDN bytes of %s differ from the embedded bundle: got sha256 %s, want %s",
			htmxScriptURL(defaultHTMXVersion, ""),
			got,
			pinnedHTMXBundleSHA256,
		)
	}
}

func bundleSHA256() string {
	return bundleSHA256Bytes([]byte(htmxSource))
}

func bundleSHA256Bytes(body []byte) string {
	sum := sha256.Sum256(body)

	return hex.EncodeToString(sum[:])
}

// fetchCDNScript returns the CDN body, or nil after skipping when the
// network is unavailable (these checks are safety nets, not gates).
func fetchCDNScript(t *testing.T, url string) []byte {
	t.Helper()

	if testing.Short() {
		t.Skip("skipping CDN verification in -short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Skipf("error building request for %s: %v", url, err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Skipf("network error fetching %s: %v", url, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("non-200 status (%d) fetching %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Skipf("error reading body from %s: %v", url, err)
	}

	return body
}
