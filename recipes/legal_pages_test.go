package recipes

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

var (
	legalElementIDRe  = regexp.MustCompile(`\sid="([^"]+)"`)
	legalFragmentRe   = regexp.MustCompile(`href="#([^"]+)"`)
	legalCardFooterRe = regexp.MustCompile(`bg-gray-50 dark:bg-gray-900/50 border-t`)
)

// legalFixtureParty is a fully populated provider used across the legal
// screen tests.
func legalFixtureParty() ResponsibleParty {
	return ResponsibleParty{
		Name:    "Acme GmbH",
		Address: []string{"Musterstraße 12", "60313 Frankfurt am Main"},
		Email:   "hi@acme.de",
		Phone:   "+49 69 1234 5678",
	}
}

// legalFixtureSections returns count titled sections, named so each slug is
// distinct.
func legalFixtureSections(count int) []LegalSection {
	sections := make([]LegalSection, 0, count)

	for index := range count {
		sections = append(sections, LegalSection{
			Heading:    "Section " + string(rune('A'+index)),
			Paragraphs: []string{"Body of section " + string(rune('A'+index)) + "."},
		})
	}

	return sections
}

func TestLegalUniqueAnchor(t *testing.T) {
	t.Parallel()

	used := make(map[string]bool)
	anchors := []string{
		legalUniqueAnchor("controller", used),
		legalUniqueAnchor("controller", used),
		legalUniqueAnchor("controller", used),
		legalUniqueAnchor("rights", used),
	}

	want := []string{"controller", "controller-2", "controller-3", "rights"}

	for index := range want {
		if anchors[index] != want[index] {
			t.Errorf("anchor %d = %q, want %q", index, anchors[index], want[index])
		}
	}
}

// legalMatches returns the first capture group of every match of pattern in
// output, so tests can compare anchor targets without parsing HTML.
func legalMatches(pattern *regexp.Regexp, output string) []string {
	matches := pattern.FindAllStringSubmatch(output, -1)
	captured := make([]string, 0, len(matches))

	for _, match := range matches {
		captured = append(captured, match[1])
	}

	return captured
}

func TestImprintRender(t *testing.T) {
	t.Parallel()

	t.Run("identifies the provider with address and contact channels", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{Party: legalFixtureParty()}))

		utils.AssertContainsAll(t, output,
			"Imprint", legalLabelProvider, "Acme GmbH", "Musterstraße 12", "60313 Frankfurt am Main",
			`href="mailto:hi@acme.de"`, `href="tel:+496912345678"`, "<address", "not-italic", "scroll-mt-24")
	})

	t.Run("lists facts as a definition list and links them", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{
			Party: legalFixtureParty(),
			Facts: []ImprintFact{
				{Label: "VAT ID", Value: "DE123456789"},
				{Label: "Register", Href: "https://register.example/acme"},
				{Label: "No value"},
				{Value: "No label"},
			},
		}))

		utils.AssertContainsAll(
			t,
			output,
			"<dl",
			"<dt",
			"VAT ID",
			"DE123456789",
			`href="https://register.example/acme"`,
			">https://register.example/acme<",
		)
		utils.AssertNotContains(t, output, "No value")
		utils.AssertNotContains(t, output, "No label")
	})

	t.Run("escapes headings and paragraphs", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{
			Sections: []LegalSection{{
				Heading:    "<b>Bold</b>",
				Paragraphs: []string{"<script>alert(1)</script>"},
			}},
		}))

		utils.AssertContainsAll(t, output, "&lt;b&gt;Bold&lt;/b&gt;", "&lt;script&gt;")
		utils.AssertNotContains(t, output, "<script>")
		utils.AssertNotContains(t, output, "<b>")
	})

	t.Run("renders a body slot after the prose", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{
			Sections: []LegalSection{{
				Heading: "Sources",
				Body:    templ.Raw(`<ul data-test="sources"><li>Photo: Acme</li></ul>`),
			}},
		}))

		utils.AssertContains(t, output, `data-test="sources"`)
		utils.AssertContains(t, output, "Photo: Acme")
	})

	t.Run("meta row shows the date and the related documents", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{
			Party:   legalFixtureParty(),
			Updated: "9 November 2026",
			Related: []LegalLink{
				{Label: "Privacy policy", Href: "/privacy"},
				{Label: "Broken", Href: ""},
			},
		}))

		utils.AssertContainsAll(
			t,
			output,
			legalLabelUpdated+":",
			"9 November 2026",
			`href="/privacy"`,
			"Privacy policy",
		)
		utils.AssertNotContains(t, output, "Broken")
	})

	t.Run("custom title and eyebrow replace the defaults", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{Title: "Legal notice", Eyebrow: "Company"}))

		utils.AssertContainsAll(t, output, "Legal notice", "Company")
		utils.AssertNotContains(t, output, ">Impressum<")
	})

	t.Run("an empty page renders its title only", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(DefaultImprintProps()))

		utils.AssertContains(t, output, "Imprint")
		utils.AssertNotContains(t, output, "<h2")
		utils.AssertNotContains(t, output, "<dl")
	})
}

func TestPrivacyPolicyRender(t *testing.T) {
	t.Parallel()

	t.Run("names the controller and highlights the rights", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			Party:  legalFixtureParty(),
			Rights: []string{"Access", "Erasure"},
		}))

		utils.AssertContainsAll(t, output,
			"Privacy Policy", legalLabelController, "Acme GmbH", legalLabelRights+":", "Access", "Erasure")
		utils.AssertContains(t, output, legalCardFooterRe.String())
	})

	t.Run("no rights, no footer strip", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{Party: legalFixtureParty()}))

		utils.AssertNotContains(t, output, legalLabelRights)
		utils.AssertNotContains(t, output, legalCardFooterRe.String())
	})

	t.Run("links the imprint as a related document", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			Related: []LegalLink{{Label: "Imprint", Href: "/imprint"}},
		}))

		utils.AssertContainsAll(t, output, `href="/imprint"`, ">Imprint</span><")
		utils.AssertNotContains(t, output, "Responsible controller")
	})

	t.Run("German labels translate every fixed string", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			Party:  legalFixtureParty(),
			Rights: []string{"Auskunft"},
			Labels: GermanLegalLabels(),
		}))

		utils.AssertContainsAll(t, output,
			legalLabelGermanPrivacyPolicy, legalLabelGermanController, legalLabelGermanRights+":", "Auskunft")
		utils.AssertNotContains(t, output, "Privacy Policy")
	})

	t.Run("no controller, no controller block", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{Sections: legalFixtureSections(1)}))

		utils.AssertContains(t, output, ">Section A</h2>")
		utils.AssertNotContains(t, output, `id="legal-party"`)
		utils.AssertNotContains(t, output, legalLabelController)
	})
}

// TestLegalContentsRender pins the contents list: every link lands on a
// heading, the list appears only on long pages, and it names itself.
func TestLegalContentsRender(t *testing.T) {
	t.Parallel()

	screens := map[string]func() string{
		"imprint": func() string {
			return utils.Render(t, Imprint(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(3)}))
		},
		"privacy policy": func() string {
			return utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
				Party:    legalFixtureParty(),
				Sections: legalFixtureSections(3),
			}))
		},
	}

	for name, render := range screens {
		t.Run(name+" contents links resolve to headings", func(t *testing.T) {
			t.Parallel()

			output := render()
			ids := map[string]bool{}

			for _, id := range legalMatches(legalElementIDRe, output) {
				ids[id] = true
			}

			links := legalMatches(legalFragmentRe, output)

			if len(links) != 8 {
				t.Fatalf("found %d contents links, want 8 (two lists of four): %v", len(links), links)
			}

			linked := map[string]bool{}

			for _, target := range links {
				if !ids[target] {
					t.Errorf("contents link #%s has no element to land on", target)
				}

				linked[target] = true
			}

			for _, want := range []string{legalPartyAnchor, "section-a", "section-b", "section-c"} {
				if !linked[want] {
					t.Errorf("contents never links to #%s", want)
				}
			}
		})
	}

	t.Run("short pages render no contents list", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(1)}))

		utils.AssertNotContains(t, output, "<details")
		utils.AssertNotContains(t, output, "<nav")
	})

	t.Run("the list is named after its label and hidden from print", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			Party:    legalFixtureParty(),
			Sections: legalFixtureSections(3),
			Labels:   LegalLabels{Contents: "Inhaltsverzeichnis"},
		}))

		if got := strings.Count(output, `aria-label="Inhaltsverzeichnis"`); got != 2 {
			t.Errorf("found %d named contents landmarks, want 2 (disclosure and sidebar)", got)
		}

		if got := strings.Count(output, "print:hidden"); got != 2 {
			t.Errorf("found %d print-hidden contents wrappers, want 2", got)
		}
	})
}

// TestLegalPagesStructure pins the document outline and the root contract
// both screens share.
func TestLegalPagesStructure(t *testing.T) {
	t.Parallel()

	screens := map[string]func(utils.BaseProps) string{
		"imprint": func(root utils.BaseProps) string {
			return utils.Render(t, Imprint(ImprintProps{
				BaseProps: root,
				Party:     legalFixtureParty(),
				Sections:  legalFixtureSections(2),
			}))
		},
		"privacy policy": func(root utils.BaseProps) string {
			return utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
				BaseProps: root,
				Party:     legalFixtureParty(),
				Sections:  legalFixtureSections(2),
			}))
		},
	}

	for name, render := range screens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			output := render(utils.BaseProps{
				ID:        "legal-screen",
				Class:     "custom-legal",
				Attrs:     templ.Attributes{"data-test-root": "legal"},
				AriaLabel: "Legal information",
			})

			utils.AssertContainsAll(t, output,
				`id="legal-screen"`, `data-test-root="legal"`, `aria-label="Legal information"`, "custom-legal")

			if got := strings.Count(output, "<h1"); got != 1 {
				t.Errorf("found %d h1 headings, want exactly 1", got)
			}

			if got := strings.Count(output, "<h2"); got != 3 {
				t.Errorf("found %d h2 headings, want 3 (party block and two sections)", got)
			}

			utils.AssertNotContains(t, output, "<h3")
			utils.AssertContains(t, output, "tc-prose")
			utils.AssertContains(t, output, "break-after-avoid")
		})
	}

	t.Run("default props are the documented defaults", func(t *testing.T) {
		t.Parallel()

		if got := DefaultImprintProps(); !reflect.DeepEqual(got, ImprintProps{}) {
			t.Errorf("DefaultImprintProps() = %+v, want the zero value", got)
		}

		if got := DefaultPrivacyPolicyProps(); !reflect.DeepEqual(got, PrivacyPolicyProps{}) {
			t.Errorf("DefaultPrivacyPolicyProps() = %+v, want the zero value", got)
		}
	})
}

func TestLegalLabelsWithDefaults(t *testing.T) {
	t.Parallel()

	t.Run("zero labels are the English screen", func(t *testing.T) {
		t.Parallel()

		if got := legalLabelsWithDefaults(LegalLabels{}); got != EnglishLegalLabels() {
			t.Errorf("zero labels resolved to %+v, want %+v", got, EnglishLegalLabels())
		}
	})

	t.Run("a translation overrides only what it sets", func(t *testing.T) {
		t.Parallel()

		got := legalLabelsWithDefaults(LegalLabels{Contents: "Auf dieser Seite"})
		english := EnglishLegalLabels()

		if got.Contents != "Auf dieser Seite" {
			t.Errorf("Contents = %q, want the translation", got.Contents)
		}

		if got.Provider != english.Provider || got.Updated != english.Updated {
			t.Errorf("unset labels changed: %+v", got)
		}
	})

	t.Run("complete labels pass through", func(t *testing.T) {
		t.Parallel()

		german := GermanLegalLabels()

		if got := legalLabelsWithDefaults(german); got != german {
			t.Errorf("German labels resolved to %+v", got)
		}
	})

	t.Run("the constructors differ on every field", func(t *testing.T) {
		t.Parallel()

		english := EnglishLegalLabels()
		german := GermanLegalLabels()

		if english.Imprint == german.Imprint || english.PrivacyPolicy == german.PrivacyPolicy ||
			english.Provider == german.Provider || english.Controller == german.Controller ||
			english.Rights == german.Rights || english.Updated == german.Updated ||
			english.Contents == german.Contents {
			t.Error("GermanLegalLabels repeats an English default")
		}
	})
}

func TestLegalLinksDropUnusable(t *testing.T) {
	t.Parallel()

	links := []LegalLink{
		{Label: "Imprint", Href: "/imprint"},
		{Label: "Missing target"},
		{Href: "/privacy"},
		{},
	}

	got := legalLinks(links)

	if len(got) != 1 || got[0].Label != "Imprint" || got[0].Href != "/imprint" {
		t.Errorf("legalLinks() = %+v, want only the usable link", got)
	}
}

func TestSectionsWithHeadings(t *testing.T) {
	t.Parallel()

	sections := []LegalSection{
		{Heading: "Hosting"},
		{Paragraphs: []string{"No heading"}},
		{Heading: "Contact"},
	}

	got := sectionsWithHeadings(sections)

	if len(got) != 2 || got[0].Heading != "Hosting" || got[1].Heading != "Contact" {
		t.Errorf("sectionsWithHeadings() = %+v, want the two titled sections", got)
	}

	if cap(got) > len(sections) {
		t.Errorf("sectionsWithHeadings() over-allocated: cap %d", cap(got))
	}
}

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
