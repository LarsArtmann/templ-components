package main

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/recipes"
)

// demoLegalParty is the fictional company the legal recipe screens describe.
func demoLegalParty() recipes.ResponsibleParty {
	return recipes.ResponsibleParty{
		Name:    "Acme GmbH",
		Address: []string{"Musterstraße 12", "60313 Frankfurt am Main", "Germany"},
		Email:   "legal@acme.dev",
		Phone:   "+49 69 555 0142",
	}
}

// demoImprintProps fills the Imprint recipe: identity, the disclosures a
// German GmbH makes, and the closing liability sections.
func demoImprintProps() recipes.ImprintProps {
	return recipes.ImprintProps{
		Party:   demoLegalParty(),
		Eyebrow: "Legal",
		Intro: "Information about the provider of this website in accordance with § 5 of the German " +
			"Digital Services Act (DDG).",
		Updated: "9 November 2026",
		Related: []recipes.LegalLink{{Label: "Privacy policy", Href: demoURL("/recipes/privacy")}},
		Facts: []recipes.ImprintFact{
			{Label: "Represented by", Value: "Ada Lovelace (CEO)"},
			{Label: "Commercial register", Value: "HRB 123456, Amtsgericht Musterstadt"},
			{Label: "Share capital", Value: "EUR 25,000"},
			{Label: "VAT ID", Value: "DE123456789", Href: "https://ec.europa.eu/taxation_customs/vies/"},
		},
		Sections: []recipes.LegalSection{
			{
				Heading: "Liability for content",
				Paragraphs: []string{
					"The contents of this website were created with the greatest care. We cannot, " +
						"however, guarantee that they are accurate, complete, and up to date.",
				},
			},
			{
				Heading: "Liability for links",
				Paragraphs: []string{
					"Our offer contains links to external third-party websites, on whose content we have " +
						"no influence. The respective provider is always responsible for the content of " +
						"the linked pages.",
				},
			},
			{
				Heading: "Copyright",
				Paragraphs: []string{
					"The content and works created by the site operator on these pages are subject to " +
						"German copyright law.",
				},
			},
		},
	}
}

// demoPrivacyPolicyProps fills the PrivacyPolicy recipe: the controller, the
// visitor's rights, and a policy covering hosting, the contact form, and
// measurement.
func demoPrivacyPolicyProps() recipes.PrivacyPolicyProps {
	return recipes.PrivacyPolicyProps{
		Party:   demoLegalParty(),
		Eyebrow: "Legal",
		Intro: "How this website handles personal data, in accordance with the EU General Data " +
			"Protection Regulation (GDPR).",
		Updated: "9 November 2026",
		Related: []recipes.LegalLink{{Label: "Imprint", Href: demoURL("/recipes/imprint")}},
		Rights:  []string{"Access", "Rectification", "Erasure", "Restriction", "Portability", "Objection"},
		Sections: []recipes.LegalSection{
			{
				Heading: "Privacy at a glance",
				Paragraphs: []string{
					"The following notes give a simple overview of what happens to your personal data " +
						"when you visit this website. Processing is kept to the minimum needed to serve it.",
				},
			},
			{
				Heading: "Hosting and server logs",
				Paragraphs: []string{
					"When you request a page, the hosting provider stores technical log data such as " +
						"your IP address, the time of the request, and the requested URL. Logs are deleted " +
						"after 30 days. The legal basis is Art. 6 (1) (f) GDPR.",
				},
			},
			{
				Heading: "Contact form",
				Paragraphs: []string{
					"If you send us an inquiry through the contact form, we store the details you enter " +
						"to process it. We delete them once the inquiry is settled unless statutory retention " +
						"periods apply.",
				},
			},
			{
				Heading: "Reach measurement",
				Paragraphs: []string{
					"This website measures reach in aggregate, without cookies. A random identifier in " +
						"your browser's local storage cannot identify you by name, and any content blocker " +
						"disables the measurement without breaking the site.",
				},
				Links: []recipes.LegalLink{{Label: "PostHog privacy policy", Href: "https://posthog.com/privacy"}},
			},
			{
				Heading: "Your rights",
				Paragraphs: []string{
					"You may object to processing at any time and may lodge a complaint with a " +
						"supervisory authority. Write to the address in the imprint to exercise a right.",
				},
			},
		},
	}
}

func renderRecipePageState(
	w http.ResponseWriter,
	r *http.Request,
	title, description string,
	page func(layout.PageProps) templ.Component,
) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page(demoPageProps(title, description)).Render(r.Context(), w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
