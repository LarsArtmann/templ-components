package recipes_test

import (
	"github.com/larsartmann/templ-components/recipes"
)

func ExampleAuthLayout() {
	_ = recipes.AuthLayout(recipes.DefaultAuthLayoutProps())
	// Output:
}

func ExampleDashboard() {
	_ = recipes.Dashboard(recipes.DefaultDashboardProps())
	// Output:
}

func ExampleLoginCard() {
	_ = recipes.LoginCard(recipes.DefaultLoginCardProps())
	// Output:
}

func ExampleSettingsLayout() {
	_ = recipes.SettingsLayout(recipes.DefaultSettingsLayoutProps())
	// Output:
}

func ExampleImprint() {
	party := recipes.ResponsibleParty{
		Name:    "Acme GmbH",
		Address: []string{"Musterstraße 12", "60313 Frankfurt am Main"},
		Email:   "hi@acme.de",
	}

	_ = recipes.Imprint(recipes.ImprintProps{
		Party:  party,
		Labels: recipes.GermanLegalLabels(),
		Facts: []recipes.ImprintFact{
			{Label: "Vertreten durch", Value: "Ada Lovelace (Geschäftsführerin)"},
			{Label: "Umsatzsteuer-ID", Value: "DE123456789"},
		},
		Sections: []recipes.LegalSection{
			{Heading: "Haftung für Inhalte", Paragraphs: []string{"Die Inhalte wurden mit größter Sorgfalt erstellt."}},
			{Heading: "Urheberrecht", Paragraphs: []string{"Die erstellten Inhalte unterliegen dem Urheberrecht."}},
		},
	})
	// Output:
}

func ExamplePrivacyPolicy() {
	_ = recipes.PrivacyPolicy(recipes.PrivacyPolicyProps{
		Party: recipes.ResponsibleParty{
			Name:  "Acme GmbH",
			Email: "hi@acme.de",
		},
		Updated: "9 November 2026",
		Related: []recipes.LegalLink{{Label: "Imprint", Href: "/imprint"}},
		Rights:  []string{"Access", "Rectification", "Erasure"},
		Sections: []recipes.LegalSection{
			{Heading: "Hosting", Paragraphs: []string{"This website runs on Acme Hosting."}},
			{
				Heading: "Contact form",
				Links: []recipes.LegalLink{
					{Label: "Acme Hosting privacy policy", Href: "https://acme-hosting.example/privacy"},
				},
			},
		},
	})
	// Output:
}
