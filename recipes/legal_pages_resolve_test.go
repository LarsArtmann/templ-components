package recipes

import (
	"testing"
)

// TestResolveLegalPageContents pins the contents rule: the list appears once
// the page has three entries, lists the party first, and drops on request.
func TestResolveLegalPageContents(t *testing.T) {
	t.Parallel()

	t.Run("short page stays single column", func(t *testing.T) {
		t.Parallel()

		page := legalImprintView(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(1)})

		if len(page.contents) != 0 {
			t.Errorf("contents = %+v, want none for two entries", page.contents)
		}
	})

	t.Run("three entries are enough for the list", func(t *testing.T) {
		t.Parallel()

		page := legalImprintView(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(2)})

		if len(page.contents) != 3 {
			t.Errorf("contents = %+v, want three entries", page.contents)
		}
	})

	t.Run("long page lists the party first", func(t *testing.T) {
		t.Parallel()

		page := legalImprintView(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(3)})

		if len(page.contents) != 4 {
			t.Fatalf("contents has %d entries, want 4: %+v", len(page.contents), page.contents)
		}

		if page.contents[0].ID != legalPartyAnchor || page.contents[0].Label != legalLabelProvider {
			t.Errorf("first contents entry = %+v, want the provider block", page.contents[0])
		}

		if page.contents[1].ID != "section-a" || page.contents[1].Label != "Section A" {
			t.Errorf("second contents entry = %+v, want the slug of its heading", page.contents[1])
		}
	})

	t.Run("HideContents wins on a long page", func(t *testing.T) {
		t.Parallel()

		page := legalPrivacyPolicyView(PrivacyPolicyProps{
			Party:        legalFixtureParty(),
			Sections:     legalFixtureSections(5),
			HideContents: true,
		})

		if len(page.contents) != 0 {
			t.Errorf("contents = %+v, want none when hidden", page.contents)
		}
	})

	t.Run("sections alone fill a page without a party", func(t *testing.T) {
		t.Parallel()

		page := legalPrivacyPolicyView(PrivacyPolicyProps{Sections: legalFixtureSections(3)})

		if page.partyID != "" || len(page.contents) != 3 {
			t.Errorf("partyID = %q, contents = %+v; want no party and three entries", page.partyID, page.contents)
		}
	})
}

// TestResolveLegalPageAnchors pins the anchor rule: explicit IDs win, slugs
// derive from headings, and nothing on a page shares an anchor.
func TestResolveLegalPageAnchors(t *testing.T) {
	t.Parallel()

	page := legalImprintView(ImprintProps{
		Party: legalFixtureParty(),
		Sections: []LegalSection{
			{Heading: "Copyright"},
			{Heading: "Copyright"},
			{ID: "copyright-2", Heading: "Named like a suffix"},
			{Heading: "Copyright"},
			{ID: "legal-party", Heading: "Collides with the party block"},
			{Heading: "!!!"},
		},
	})

	want := []string{"copyright", "copyright-2", "copyright-2-2", "copyright-3", "legal-party-2", legalSectionAnchor}

	if len(page.anchored) != len(want) {
		t.Fatalf("anchored %d sections, want %d", len(page.anchored), len(want))
	}

	for index, section := range page.anchored {
		if section.ID != want[index] {
			t.Errorf("section %d id = %q, want %q", index, section.ID, want[index])
		}
	}

	if page.partyID != legalPartyAnchor {
		t.Errorf("partyID = %q, want %q", page.partyID, legalPartyAnchor)
	}
}

// TestLegalPageTitlesFallBackToLabels pins the title rule: a custom title
// wins, otherwise the label of the screen names it.
func TestLegalPageTitlesFallBackToLabels(t *testing.T) {
	t.Parallel()

	t.Run("custom title wins", func(t *testing.T) {
		t.Parallel()

		if got := legalImprintView(ImprintProps{Title: "Legal notice"}).title; got != "Legal notice" {
			t.Errorf("title = %q, want the custom title", got)
		}
	})

	t.Run("default titles come from the labels", func(t *testing.T) {
		t.Parallel()

		if got := legalImprintView(ImprintProps{}).title; got != legalLabelImprint {
			t.Errorf("imprint title = %q, want %q", got, legalLabelImprint)
		}

		if got := legalPrivacyPolicyView(PrivacyPolicyProps{}).title; got != legalLabelPrivacyPolicy {
			t.Errorf("policy title = %q, want %q", got, legalLabelPrivacyPolicy)
		}
	})

	t.Run("German labels name the page and the party block in German", func(t *testing.T) {
		t.Parallel()

		policy := legalPrivacyPolicyView(PrivacyPolicyProps{Labels: GermanLegalLabels()})

		if policy.title != legalLabelGermanPrivacyPolicy || policy.partyHeading != legalLabelGermanController {
			t.Errorf("German policy title = %q, heading = %q", policy.title, policy.partyHeading)
		}
	})
}

func TestLegalAnchorID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		heading string
		want    string
	}{
		{name: "lowercases and joins words", heading: "Privacy at a Glance", want: "privacy-at-a-glance"},
		{
			name:    "collapses runs of separators",
			heading: "Responsible   controller — details",
			want:    "responsible-controller-details",
		},
		{name: "drops leading and trailing separators", heading: " § 18 Abs. 2 MStV ", want: "18-abs-2-mstv"},
		{
			name:    "keeps letters outside ASCII",
			heading: "Datenschutz auf einen Blick",
			want:    "datenschutz-auf-einen-blick",
		},
		{name: "keeps accented letters", heading: "Café & Bar", want: "café-bar"},
		{name: "keeps digits next to letters", heading: "GDPR Art13", want: "gdpr-art13"},
		{name: "empty heading", heading: "", want: ""},
		{name: "symbols only", heading: "!!! ???", want: ""},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := legalAnchorID(testCase.heading)
			if got != testCase.want {
				t.Errorf("legalAnchorID(%q) = %q, want %q", testCase.heading, got, testCase.want)
			}
		})
	}
}

func TestLegalTelHref(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		phone string
		want  string
	}{
		{name: "keeps country prefix and digits", phone: "+49 69 1234-5678", want: "tel:+496912345678"},
		{name: "drops parentheses", phone: "(030) 555 019", want: "tel:030555019"},
		{name: "empty number", phone: "", want: "tel:"},
		{name: "no digits at all", phone: "on request", want: "tel:"},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := legalTelHref(testCase.phone)
			if got != testCase.want {
				t.Errorf("legalTelHref(%q) = %q, want %q", testCase.phone, got, testCase.want)
			}
		})
	}
}
