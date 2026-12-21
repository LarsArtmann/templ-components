> **Live remainder:** archived 2026-12-21 by the cadence ritual (routing pass, nothing re-verified).
> Every unstruck table row and numbered item of this report carries a routed arrow to TODO_LIST.md
> row 578 ("Harvested 2026-12-21", the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row); done and context tables
> are struck as recorded in this report. Triage that row once, then strike it.

# Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:51)

**Session scope:** One analysis pass — "which frontend components could be extracted from
DiscordSync, mr-sync, nsfw-classifier, dnsblockd into templ-components?" No code was written,
no library files were changed. This report reviews that analysis run honestly.

---

## a) FULLY DONE

1. **templ-components skill loaded** (Part 1 consumer catalogue) before acting.
2. **All four projects inventoried** via four parallel explorer agents — stack, `.templ` files,
   templates, CSS, HTMX usage, UI helpers. Key discovery: 3 of 4 (DiscordSync, nsfw-classifier,
   dnsblockd) are ALREADY library consumers (v1.19.4 / v1.21.0), so their hand-rolled remnants
   are real demand evidence. mr-sync is templ + custom semantic CSS (no Tailwind, no HTMX).
3. **Library overlap verified by grep** — FilterBar, SegmentedControl, Lightbox, Dropzone,
   JSONTree, CodeBlock, formatBytes, StatusDot: none exist in the library today.
4. **Demand gates cross-checked** — TODO #217 (M24/M25 gate), #328 (CodeBlock blocked on a
   second demand signal), #156 (22-repo adoption survey) were read before concluding.
5. **Delivered the analysis** with a convergence table:
   - `forms.FilterBar` + `forms.FilterChips` (strongest: filter UI hand-rolled in all 4)
   - `utils/format` helpers (`formatBytes` ×3 projects, `formatDuration` ×2, `stringOrDash` ×2)
   - `display.CodeBlock` — **TODO #328's gate FLIPS**: mr-sync's `commandLine` (code + copy
     button) is the second demand signal the entry was waiting for (first: go-cqrs-lite docserver)
   - `display.StatusDot`/LivePill (3 projects), `display.DataState` ladder (dnsblockd 6×),
     `display.SegmentBar` (2), `forms.SegmentedControl` (2), `display.Lightbox` (2)
   - Single-consumer/gated: JSONTree, Dropzone (#217 HOLD), `Table.StickyHeader`, Image
     ThumbHash blur-up, `layout.MetaRefresh`, StatusBadge injectable mapper
6. **Architectural finding surfaced:** all three Tailwind consumers override the library palette
   via CSS hacks (DiscordSync attribute-selector blue→purple remap; nsfw-classifier +
   dnsblockd "color bridge" CSS remapping Tailwind scales). The `@theme { --color-blue-600 }`
   theming model forces global palette redefinition — a `--tc-*` semantic token layer would
   delete three consumer bridges. Recommended an ADR.
7. **"Don't extract — adopt instead" list**: DiscordSync charts → library Heatmap/BarChart/
   LineChart; dnsblockd `dashboardSidebar` → `navigation.SidebarNav`; mr-sync primitives →
   library equivalents (needs Tailwind adoption first); dnsblockd 1200-line SSE JS stays app-local.

## b) PARTIALLY DONE

1. **Skill read** — only the first 200 lines (Part 1). Part 2 (authoring) unread; likely fine for **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   an analysis task, but unverified — there could be a proposal/gate procedure section I skipped.
2. **Demand evidence quality** — convergence counts are my synthesis over agent reports, not **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   source-verified: the "4/4 FilterBar" claim is really **2 strong** (DiscordSync `filterForm`
   sticky HTMX bar, dnsblockd query-log/download filters) + **2 variants** (mr-sync is
   client-side-JS filtering, not HTMX auto-submit; nsfw-classifier is link chips). The table
   overstated this nuance.
3. **Prior-art docs** — DiscordSync's own `docs/integration/templ-components-cross-project-analysis.md` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   - `templ-components-migration-guide.md` were cited secondhand via the agent; never read directly.

## c) NOT STARTED

1. **TODO_LIST.md updates** — the session's most valuable outputs (CodeBlock gate flip evidence, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   FilterBar/StatusDot/Lightbox convergence evidence for #217) are NOT recorded in TODO_LIST.
   Session-only knowledge; this report is currently the only record.
2. **`docs/recipes/horizontal-filter-bar.md`** — never read; the FilterBar proposal was made **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   without checking what the existing recipe already prescribes.
3. **Per-project adoption mapping table** (hand-rolled X → library Y per project) — summarized **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   in prose, never tabulated.
4. **Spot-verification** of headline claims at source (dnsblockd DataState 6× duplication, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   mr-sync `commandLine`, DiscordSync vendor-override CSS).
5. **ROADMAP.md check for extraction-relevant entries** (only TODO_LIST was grepped with hits). **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
6. **Competitor cross-check** (shadcn-templ registry) for FilterBar/SegmentedControl/Lightbox — **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   done for CommandPalette in the 2026-10-08 re-check, not for this new candidate set.

## d) TOTALLY FUCKED UP

Nothing destructive — no code changed, nothing committed, no regressions possible. The honest
failures are judgment-level:

1. **Trusted four agent reports wholesale.** Decision-grade conclusions (gate flips!) were drawn
   from unverified sub-agent output. If an agent hallucinated `commandLine`'s structure, the
   "CodeBlock gate flips" recommendation is built on sand.
2. **Didn't record findings where they live.** AGENTS.md's own anti-pattern: "I'll remember →
   You won't." The #328 second-signal discovery should have been written into TODO_LIST.md the
   moment it was confirmed, not left to a report the daemon may or may not preserve.
3. **Missed a whole architectural finding in the delivered answer:** consumers maintain
   **CSS-scan mirrors** of library `.templ` sources (nsfw-classifier's
   `third_party/_css-scan/` + sync script per its ADR 0006; dnsblockd's `library-classes.txt`
   - regen script) because their Tailwind builds must see the library's class literals. Every
     extracted component deepens this friction — the delivery layer (shipped class inventory or
     pre-compiled component CSS) belongs in the same conversation as new components. The agents
     reported it; I dropped it.

## e) WHAT WE SHOULD IMPROVE

1. **Verify-before-concluding for gate decisions:** any claim that flips a demand gate (#217,
   #328) must be source-verified (read the actual `.templ` file) before it's recorded — same
   discipline as verify-before-filing, applied internally.
2. **Write findings to their owning doc in-session** (TODO_LIST entries, ROADMAP), not only to
   a status report.
3. **Read cited prior art before synthesizing** — DiscordSync's cross-project analysis doc is
   essentially prior art for this exact question and predates this session.
4. **Distinguish interaction models before counting convergence** — client-side-JS filtering,
   link-chip filtering, and HTMX auto-submit bars are three different components sharing a name.

## f) NEXT UP TO 50 (grounded in this session, priority order)

**Record & verify (do first, ~1h):**

1. Source-verify mr-sync `commandLine` + DiscordSync `copyIDRow` structure (CodeBlock gate evidence) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
2. Source-verify dnsblockd DataState 6× duplication + DiscordSync vendor CSS override **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
3. Write #328 gate-flip evidence into TODO_LIST.md **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
4. Write #217 re-check note: FilterBar/StatusDot/Lightbox/SegmentBar convergence evidence **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
5. Read DiscordSync `docs/integration/templ-components-cross-project-analysis.md` + migration guide **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
6. Read `docs/recipes/horizontal-filter-bar.md`; scope FilterBar component vs. recipe **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
7. Check ROADMAP.md for overlapping planned items **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
8. Cross-check shadcn-templ registry for FilterBar/SegmentedControl/Lightbox/JSONTree **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
9. Distill this session into `docs/integration/` analysis (or hand to each consumer repo) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**

**Architecture (owner-gated):**
10. ADR: semantic `--tc-*` theming tokens (deletes 3 consumer color-bridge hacks) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
11. ADR/investigation: CSS delivery for consumers (kill `third_party/_css-scan` mirrors + **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
`library-classes.txt` regen scripts; ship class inventory or compiled component CSS)
12. Decide library stance on zero-JS filter pattern (chips/links) vs HTMX-only FilterBar **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**

**Component builds (each = full ladder: spec → props/enum/IsValid → goldens → a11y → e2e →
docs-count bumps → `tc` mirror → CHANGELOG):**
13. `forms.FilterBar` (sticky auto-submit composition; Reset; noscript fallback) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
14. `forms.FilterChips` (link/query-param chips, zero JS) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
15. `utils/format` — `FormatBytes`, `FormatDuration`, `FormatPercent`, `StringOrDash`, **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
`FormatCompactCount` (table-driven; NO go-humanize dep — budget closed)
16. `display.CodeBlock` (per #328: label + integrated CopyButton; compact ID variant) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
17. `display.StatusDot` / LivePill (pulse, latency/uptime sub, dark-mode compliant) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
18. `display.DataState` (disabled → unavailable → empty → data ladder) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
19. `display.SegmentBar` (stacked proportion bar + legend + deterministic key→color) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
20. `forms.SegmentedControl` (single-select button group: links or submit values) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
21. `display.Lightbox` (native `<dialog>`; zoom/rotate optional; from DiscordSync + nsfw) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
22. `Table.StickyHeader` bool (+ golden) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
23. `ImageProps` ThumbHash/blur-up field **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
24. `layout.MetaRefresh` helper (zero-JS retry/stale-session) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
25. `StatusBadge` injectable mapper (`StatusBadgeWith(map[string]BadgeType], status)`) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
26. `display.JSONTree` (gated — one consumer; recursive `<details>` viewer) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
27. `forms.Dropzone` (gated — #217 HOLD unless second consumer appears) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**

**Consumer-side (in the four repos, not this one):**
28. dnsblockd: bump v1.19.4 → current; replace `dashboardSidebar` with `navigation.SidebarNav` **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
29. dnsblockd: replace 6× DataState ladders once #18 ships **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
30. DiscordSync: migrate hand-rolled charts to library Heatmap/BarChart/LineChart/Sparkline **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
31. DiscordSync: adopt existing `ExternalLink`/`CollapsibleSection` (its analysis doc lists them) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
32. nsfw-classifier: check whether current library `Nav` ID determinism unblocks `SurfaceNav` adoption **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
33. nsfw-classifier: adopt library `Lightbox` once #21 ships (replaces `indexLightbox`) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
34. mr-sync: owner decision — Tailwind adoption + library migration vs. keep custom CSS **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
35. DiscordSync: delete vendor color-override CSS once theming tokens ship **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
36. nsfw-classifier + dnsblockd: delete color bridges once theming tokens ship **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
37. nsfw-classifier: delete `third_party/_css-scan` sync script once CSS delivery lands **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**

**Hardening of this analysis:**
38. Tabulate per-project adoption map (hand-rolled → library component) into the integration doc **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
39. Add "second consumer found" tracking convention to #217 so future sessions record evidence **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
40. Consider a `docs/consumers/` page listing known consumers + their pinned versions **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
(v1.19.4 ×2, v1.21.0 ×1 discovered this session — stale pins visible)

## g) QUESTIONS ONLY YOU CAN ANSWER

1. **Record now vs. review first:** May I write the gate-flip evidence into TODO_LIST.md (#328) **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   and the #217 re-check notes now, or do you want to verify the report's claims first?
2. **Priority call:** the semantic-theming-token ADR (deletes 3 consumer CSS bridges) vs. **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   FilterBar component (strongest component demand) — which leads? They're independent; both
   will land eventually, but sequencing affects whether extracted components ship with tokens
   from day one.
3. **mr-sync's fate:** should mr-sync migrate to Tailwind + templ-components (its whole **→ routed to TODO_LIST Harvested 2026-12-21 section, the "2026-10-10 05-51 Status Report: 4-Project Component-Extraction Analysis (2026-10-10 05:" row**
   dashboard re-skins), or stay custom-CSS deliberately (like PapDashboard in survey #156)?
   This decides whether its `SegmentBar`/`commandLine` patterns get consumed by or rewritten in.
