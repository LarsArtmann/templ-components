package layout

import (
	"crypto/sha512"
	"encoding/base64"
	"testing"
)

// TestPinnedSRIMatchesCDN fetches each pinned CDN script and verifies that
// the live bytes match the hardcoded SRI hash. This catches version bumps
// that forget to update the hash, and supply-chain drift on the CDN.
//
// Skipped under -short and on network errors (offline, CDN down, etc.) so
// it never causes spurious CI failures — it is a safety net, not a gate.
func TestPinnedSRIMatchesCDN(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		url  string
		want string // full SRI string, e.g. "sha384-..."
	}{
		{
			name: "htmx main " + string(defaultHTMXVersion),
			url:  htmxScriptURL(defaultHTMXVersion, ""),
			want: sriHTMXMainDefault,
		},
		{
			name: "htmx main " + string(HTMXVersion2_0_10),
			url:  htmxScriptURL(HTMXVersion2_0_10, ""),
			want: sriHTMXMain2_0_10,
		},
		{
			name: "response-targets " + responseTargetsVersion,
			url:  responseTargetsURL(""),
			want: sriResponseTargets,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			body := fetchCDNScript(t, tc.url)
			if body == nil {
				return
			}

			// SRI uses sha384 (part of sha512 family in Go's crypto).
			hash := sha512.Sum384(body)
			got := "sha384-" + base64.StdEncoding.EncodeToString(hash[:])

			if got != tc.want {
				t.Errorf("SRI mismatch for %s\n  URL:  %s\n  want: %s\n  got:  %s", tc.name, tc.url, tc.want, got)
			}
		})
	}
}
