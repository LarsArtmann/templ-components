package recipes

import (
	"regexp"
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
