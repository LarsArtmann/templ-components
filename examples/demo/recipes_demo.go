package main

import (
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/forms"
	"github.com/larsartmann/templ-components/layout"
	"github.com/larsartmann/templ-components/recipes"
)

// The recipe demo pages are interactive: login, signup, and settings forms
// POST back to their own routes and re-render with server-side validation
// errors or a success state. These types carry that state between the HTTP
// handlers and the templ templates.

const recipePasswordMinLen = 8

// recipeLoginState is the server-rendered state of the /recipes/login form.
type recipeLoginState struct {
	// Email is echoed back into the email field after a failed submit.
	Email string
	// Success marks a completed (demo) sign-in: renders the success banner.
	Success bool
	// ErrEmail / ErrPassword are per-field error messages.
	ErrEmail    string
	ErrPassword string
}

func (s recipeLoginState) hasErrors() bool {
	return s.ErrEmail != "" || s.ErrPassword != ""
}

func (s recipeLoginState) validationErrors() []forms.ValidationError {
	errs := make([]forms.ValidationError, 0, 2)
	if s.ErrEmail != "" {
		errs = append(errs, forms.ValidationError{Field: "email", Message: s.ErrEmail})
	}

	if s.ErrPassword != "" {
		errs = append(errs, forms.ValidationError{Field: "password", Message: s.ErrPassword})
	}

	return errs
}

// parseRecipeLogin validates a login POST. Any well-formed email plus an
// 8+ character password "succeeds" — the demo persists nothing.
func parseRecipeLogin(r *http.Request) recipeLoginState {
	st := recipeLoginState{Email: strings.TrimSpace(r.PostFormValue("email"))}

	if st.Email == "" {
		st.ErrEmail = "Enter your email address."
	} else if _, err := mail.ParseAddress(st.Email); err != nil {
		st.ErrEmail = "Enter a valid email address, e.g. you@example.com."
	}

	if password := r.PostFormValue("password"); len(password) < recipePasswordMinLen {
		st.ErrPassword = "Your password must be at least " + strconv.Itoa(recipePasswordMinLen) + " characters."
	}

	if !st.hasErrors() {
		st.Success = true
	}

	return st
}

// recipeSignupState is the server-rendered state of the /recipes/auth form.
type recipeSignupState struct {
	Name  string
	Email string
	// Success marks a completed (demo) account creation.
	Success bool
	// ErrName / ErrEmail / ErrPassword / ErrTerms are per-field errors.
	ErrName     string
	ErrEmail    string
	ErrPassword string
	ErrTerms    string
}

func (s recipeSignupState) hasErrors() bool {
	return s.ErrName != "" || s.ErrEmail != "" || s.ErrPassword != "" || s.ErrTerms != ""
}

func (s recipeSignupState) validationErrors() []forms.ValidationError {
	errs := make([]forms.ValidationError, 0, 4)
	if s.ErrName != "" {
		errs = append(errs, forms.ValidationError{Field: "full_name", Message: s.ErrName})
	}

	if s.ErrEmail != "" {
		errs = append(errs, forms.ValidationError{Field: "email", Message: s.ErrEmail})
	}

	if s.ErrPassword != "" {
		errs = append(errs, forms.ValidationError{Field: "password", Message: s.ErrPassword})
	}

	if s.ErrTerms != "" {
		errs = append(errs, forms.ValidationError{Field: "terms", Message: s.ErrTerms})
	}

	return errs
}

func parseRecipeSignup(r *http.Request) recipeSignupState {
	st := recipeSignupState{
		Name:  strings.TrimSpace(r.PostFormValue("full_name")),
		Email: strings.TrimSpace(r.PostFormValue("email")),
	}

	if st.Name == "" {
		st.ErrName = "Enter your name."
	}

	if st.Email == "" {
		st.ErrEmail = "Enter your work email."
	} else if _, err := mail.ParseAddress(st.Email); err != nil {
		st.ErrEmail = "Enter a valid email address, e.g. you@company.com."
	}

	if password := r.PostFormValue("password"); len(password) < recipePasswordMinLen {
		st.ErrPassword = "Your password must be at least " + strconv.Itoa(recipePasswordMinLen) + " characters."
	}

	if r.PostFormValue("terms") == "" {
		st.ErrTerms = "Please accept the terms of service to continue."
	}

	if !st.hasErrors() {
		st.Success = true
	}

	return st
}

// recipeSettingsSections are the known settings sections; the section hidden
// input must carry one of these IDs.
var recipeSettingsSections = map[string]bool{
	"profile":       true,
	"security":      true,
	"notifications": true,
}

// handleRecipeSettingsSave accepts a settings section form POST and redirects
// back to the page with a saved confirmation for the submitted section. The
// form itself persists nothing — the redirect loop exists to demonstrate a
// full POST/redirect/GET round trip against library form components.
func handleRecipeSettingsSave(w http.ResponseWriter, r *http.Request) {
	section := r.PostFormValue("section")
	if !recipeSettingsSections[section] {
		http.Error(w, "unknown settings section", http.StatusBadRequest)

		return
	}

	http.Redirect(w, r, demoURL("/recipes/settings?saved=")+url.QueryEscape(section)+"#"+section, http.StatusSeeOther)
}

// recipeSavedSection resolves the ?saved= query parameter to a known section
// ID, or "" when absent/unknown.
func recipeSavedSection(raw string) string {
	if recipeSettingsSections[raw] {
		return raw
	}

	return ""
}

// renderRecipeSettings serves GET (page, optionally with the saved banner)
// and POST (save redirect) for the settings recipe demo.
func renderRecipeSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		handleRecipeSettingsSave(w, r)

		return
	}

	renderRecipePageState(w, r, "Settings Recipe - templ-components", "Settings recipe demo",
		func(props layout.PageProps) templ.Component {
			return recipesSettingsPageState(props, recipeSavedSection(r.URL.Query().Get("saved")))
		})
}

// renderRecipeLogin serves GET (empty form) and POST (validated form) for
// the login recipe demo.
func renderRecipeLogin(w http.ResponseWriter, r *http.Request) {
	st := recipeLoginState{}
	if r.Method == http.MethodPost {
		st = parseRecipeLogin(r)
	}

	renderRecipePageState(w, r, "Login Recipe - templ-components", "Login card recipe demo",
		func(props layout.PageProps) templ.Component { return recipesLoginPageState(props, st) })
}

// renderRecipeAuth serves GET (empty form) and POST (validated form) for the
// auth layout recipe demo.
func renderRecipeAuth(w http.ResponseWriter, r *http.Request) {
	st := recipeSignupState{}
	if r.Method == http.MethodPost {
		st = parseRecipeSignup(r)
	}

	renderRecipePageState(w, r, "Auth Layout Recipe - templ-components", "Auth layout recipe demo",
		func(props layout.PageProps) templ.Component { return recipesAuthPageState(props, st) })
}

// registerRecipeRoutes mounts the standalone recipe screens. They keep their
// own layout.Base (edge-to-edge, no demo shell) because they demonstrate
// full-screen compositions the way consumers build them; the demo shell
// links to them from the Recipes page and the home page.
func registerRecipeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /recipes/dashboard", func(w http.ResponseWriter, r *http.Request) {
		renderRecipePageState(
			w,
			r,
			"Dashboard Recipe - templ-components",
			"Dashboard recipe demo",
			recipesDashboardPage,
		)
	})
	mux.Handle("/recipes/settings", http.HandlerFunc(renderRecipeSettings))
	mux.Handle("/recipes/login", http.HandlerFunc(renderRecipeLogin))
	mux.Handle("/recipes/auth", http.HandlerFunc(renderRecipeAuth))
	mux.HandleFunc("GET /recipes/imprint", func(w http.ResponseWriter, r *http.Request) {
		renderRecipePageState(
			w,
			r,
			"Imprint Recipe - templ-components",
			"Imprint recipe demo",
			recipesImprintPage,
		)
	})
	mux.HandleFunc("GET /recipes/privacy", func(w http.ResponseWriter, r *http.Request) {
		renderRecipePageState(
			w,
			r,
			"Privacy Policy Recipe - templ-components",
			"Privacy policy recipe demo",
			recipesPrivacyPolicyPage,
		)
	})
}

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
