package recipes

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
)

func TestGoldenSweepLegalPages(t *testing.T) {
	t.Parallel()

	sectionMarker := templ.Raw(`<table data-test="processors"><tbody><tr><td>Acme Hosting</td></tr></tbody></table>`)

	golden.AssertSnapshots(t, []golden.Snapshot{
		{Name: "imprint_full", HTML: utils.Render(t, Imprint(ImprintProps{
			ID:        "imprint",
			Class:     "legal-page",
			Attrs:     templ.Attributes{"data-test-root": "imprint"},
			AriaLabel: "Imprint",
			Party:     legalFixtureParty(),
			Eyebrow:   "Legal",
			Title:     "Imprint",
			Intro:     "Information about the provider of this website.",
			Updated:   "9 November 2026",
			Related: []LegalLink{
				{Label: "Privacy policy", Href: "/privacy"},
				{Label: "Broken", Href: ""},
			},
			Facts: []ImprintFact{
				{Label: "Represented by", Value: "Ada Lovelace (CEO)"},
				{Label: "Commercial register", Value: "HRB 129896, Frankfurt am Main"},
				{Label: "VAT ID", Href: "https://ec.europa.eu/taxation_customs/vies/"},
				{Label: "Skipped", Value: ""},
			},
			Sections: []LegalSection{
				{
					Heading: "Liability for links",
					Paragraphs: []string{
						"Links to external sites are checked once.",
						"The operator keeps no influence over their content.",
					},
				},
				{
					ID:      "copyright",
					Heading: "Copyright",
					Links: []LegalLink{
						{Label: "German Copyright Act", Href: "https://www.gesetze-im-internet.de/urhg/"},
					},
					Body: sectionMarker,
				},
				{Heading: ""},
			},
		}))},
		{Name: "imprint_minimal", HTML: utils.Render(t, Imprint(ImprintProps{
			Party: ResponsibleParty{Name: "Acme GmbH"},
		}))},
		{Name: "imprint_german", HTML: utils.Render(t, Imprint(ImprintProps{
			Party:  legalFixtureParty(),
			Labels: GermanLegalLabels(),
			Facts:  []ImprintFact{{Label: "Umsatzsteuer-ID", Value: "DE123456789"}},
			Sections: []LegalSection{
				{
					Heading:    "Haftung für Inhalte",
					Paragraphs: []string{"Die Inhalte wurden mit größter Sorgfalt erstellt."},
				},
				{
					Heading:    "Urheberrecht",
					Paragraphs: []string{"Die erstellten Inhalte unterliegen dem deutschen Urheberrecht."},
				},
			},
		}))},
		{Name: "imprint_empty", HTML: utils.Render(t, Imprint(ImprintProps{}))},
		{Name: "privacy_policy_full", HTML: utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			ID:        "privacy",
			Class:     "legal-page",
			Attrs:     templ.Attributes{"data-test-root": "privacy"},
			AriaLabel: "Privacy policy",
			Party:     legalFixtureParty(),
			Eyebrow:   "Legal",
			Title:     "Privacy Policy",
			Intro:     "How this website handles personal data.",
			Updated:   "9 November 2026",
			Related: []LegalLink{
				{Label: "Imprint", Href: "/imprint"},
			},
			Rights: []string{"Access", "Rectification", "Erasure"},
			Sections: []LegalSection{
				{Heading: "Privacy at a glance", Paragraphs: []string{"The following notes give an overview."}},
				{
					Heading:    "Hosting",
					Paragraphs: []string{"This website runs on Acme Hosting."},
					Links: []LegalLink{
						{Label: "Acme Hosting privacy policy", Href: "https://acme-hosting.example/privacy"},
					},
				},
				{Heading: "Contact form", Body: sectionMarker},
				{Heading: "Your rights", Paragraphs: []string{"You may object to processing at any time."}},
			},
		}))},
		{Name: "privacy_policy_minimal", HTML: utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			Party: ResponsibleParty{Name: "Acme GmbH", Email: "hi@acme.de"},
		}))},
		{
			Name: "privacy_policy_empty",
			HTML: utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{Rights: []string{"Access"}})),
		},
	})
}
