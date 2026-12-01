# Recipe: The Legal Pages — Imprint and Privacy Policy

**Audience:** Consumers publishing a site that needs an imprint (provider
identification) and a privacy policy, in any language, without hand-rolling
either screen.

**Problem:** Every published site owes its visitors the same two legal pages,
yet each project reinvents them: the party card, the register facts, the
anchored sections, the contents list, the German translation. Hand-rolled
versions drift apart, so the imprint and the privacy policy routinely disagree
about who runs the site.

**Outcome:** You render both screens from one `ResponsibleParty` value, know
the behaviour rules (contents threshold, anchor slugs, label fallbacks), and
understand what the component deliberately does NOT do: it carries no legal
text.

---

## Render both pages from one party

```templ
@recipes.Imprint(recipes.ImprintProps{
    Party: party, // the same value both screens receive
    Facts: []recipes.ImprintFact{
        {Label: "Commercial register", Value: "AG Hamburg, HRB 123456"},
        {Label: "VAT ID", Value: "DE123456789"},
    },
    Sections: []recipes.LegalSection{
        {Heading: "Liability for content", Paragraphs: []string{"..."}},
    },
    Updated: "9 November 2026",
    Related: []recipes.LegalLink{
        {Label: "Privacy Policy", Href: "/privacy"},
    },
})

@recipes.PrivacyPolicy(recipes.PrivacyPolicyProps{
    Party:  party, // identical to the imprint's: one source of truth
    Rights: []string{"Access", "Erasure", "Rectification", "Objection"},
    Sections: sections,
    Related: []recipes.LegalLink{
        {Label: "Imprint", Href: "/imprint"},
    },
})
```

The party block renders name, address lines, a `mailto:` email, and a `tel:`
phone; it disappears entirely when `Party` is zero. Facts render beside the
party identity in a container-aware definition grid; rights render as badges
in the privacy controller card's footer.

## Behaviour rules

| Rule            | Behaviour                                                                                                                                                                                                    |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Contents list   | Renders once the page has **three or more** entries (the party block counts as one); `HideContents: true` removes it. Mobile gets a `<details>` disclosure, desktop a sticky aside; both are `print:hidden`. |
| Section anchors | `Section.ID` wins; otherwise a slug of the heading (Unicode letters/digits, joined by `-`), made unique per page with `-2`, `-3` suffixes. The party block is always `#legal-party`.                         |
| Empty sections  | A section without a heading is skipped, not rendered empty.                                                                                                                                                  |
| Links           | Consumer hrefs pass through templ's URL sanitizer; email/phone become `mailto:`/`tel:` automatically.                                                                                                        |
| Labels          | Every `LegalLabels` field falls back to its English default; the zero value is the English screen.                                                                                                           |

## German (and other) labels

```templ
props.Labels = recipes.GermanLegalLabels() // Impressum, Verantwortlicher, Ihre Rechte, ...
```

For any other language, set the seven `LegalLabels` fields directly; only the
fixed interface strings are translated — your sections carry their own prose.

## What the component does not do

- **No legal text.** Every disclosure, section, and right is consumer-supplied;
  the library ships no jurisdiction-specific wording.
- **No page shell.** The screens render inside your `layout.Base` (see the
  demo's `/recipes/imprint` and `/recipes/privacy` routes).
- **No numbering, scroll-spy, or consent banner.** Those are separate concerns.

## See also

- `recipes.ImprintProps` / `recipes.PrivacyPolicyProps` in
  `references/component-catalogue.md`
- Demo: `examples/demo` routes `/recipes/imprint`, `/recipes/privacy`
