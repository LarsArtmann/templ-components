# Agent Context History

Long-form incident narratives moved out of `AGENTS.md` during the 2026-10-06 size diet
(preflight gate: AGENTS.md ≤ 377 lines). Every entry keeps its operative rule in AGENTS.md;
this file keeps the story: what happened, when, and how it was diagnosed. Anchors match the
`docs/agent-context-history.md#...` pointers used in AGENTS.md.

## Tagging policy <a id="tagging-policy"></a>

**Why pseudo-version sibling pins are rejected (decided 2026-09-25, M18).** Pseudo-version
pins reference SHAs that may not exist on the origin at tag time (unresolvable for consumers
fetching the tag), break the release bump loop's determinism, and leak workspace-local state
into the module proxy. The release script's bump loop instead moves `visualtest`/`website`
`require` lines to the new release version and strips their `replace` directives from the
TAGGED go.mod files (tagged source must be consumer-clean).

**v1.20.0 break (issue #27): zero-commit pseudo-version pins failed the cut.** A surviving
family replace kept a `v…-00010101000000-000000000000` placeholder through tidy; the tag was
unconsumable — every consumer bump failed with `unknown revision`. `assert_release_tree`
(release step 8b, pre-tag) now rejects that shape; the bare `v0.0.0-00010101000000`
placeholder (visualtest's internal-only shape) is exempt; fixture cases in
`scripts/test-release-assertions.sh` pin all three shapes.

## Tag tree <a id="tag-tree"></a>

**v1.19.3 shipped a daemon-committed `visualtest/result` symlink** (nix build output), which
poisoned every downstream `mkPreparedSource` fetch of that tag — DiscordSync/SystemNix could
not build from it. Fixed in `08253ce4` (bare `result` gitignored). Rule that came out of it:
if `git status` shows any `result*` path at release time, STOP — remove/trash it and
re-verify a clean tree before the bump loop runs; do not let the auto-commit daemon race
the tag.

## templ version <a id="templ-version"></a>

**v0.3.1036 era (pre-1020-pin).** The system `templ` binary was a local Nix build of
unreleased upstream master reporting v0.3.1036 while go.mod pinned v0.3.1020. That mismatch
caused a cosmetic import-block style diff across all 51 `*_templ.go` files on every regen
(1020 emits `import "github.com/a-h/templ"` on its own line plus a separate project-import
block; 1036 collapses both into one). Semantically identical, cosmetically fatal for diffs —
the reason the dev shell pins `pkgs.templ` to the go.mod version.

**2026-10-05 sweep: v0.3.1070 is on the proxy but stays unpinned.** The sweep bumped all
9 modules to v0.3.1070 and regenerated. That release (upstream ADR 0001, fix #693)
intentionally changes generator OUTPUT, not just imports: a self-closing `@icon()` adjacent
to a text expression now emits a separating space (`</svg> Edit`), which flipped the HTML
goldens (dropdown, sidebar_nav, pagination) and alters rendered HTML at every icon+label
site next to their `me-3` margins. Since nixpkgs (locked rev AND unstable as of
2026-10-05) still ships `pkgs.templ v0.3.1020`, the zero-diff invariant cannot hold at
0.3.1070 — the bump was rolled back the same day (goldens and generated code verified
byte-stable again). Migration is TODO_LIST #335: it needs a templ source pin in the flake
(or nixpkgs catching up), a deliberate golden + pixel-visual re-baseline, and a source-trim
review of icon+label sites.

**The daemon re-applies the bump.** 2026-10-05 evening: BuildFlow's go-auto-upgrade
re-bumped all 9 go.mods to v0.3.1070 + nudged flake.lock within hours of the rollback; both
reapplications were reverted (go.mod/go.sum ×9 + flake.lock). 2026-10-06: a third
reapplication landed as daemon commit `1e130c1a` while no guard existed; reverted via
`go mod edit` + `go mod tidy` per module, and `utils.TestTemplVersionPin` now pins every
module's go.mod templ version to `cmd/tc/doctor.go`'s `templGeneratedWith` constant (fires
on partial bumps in either direction). Upstream-watch issue #26 was closed as
planned-deferred. Expect this war to continue until TODO_LIST #335 lands.

## Go directives <a id="go-directives"></a>

**2026-09-17 skew war (TODO_LIST #231).** A daemon run bumped root `go.mod` to `go 1.27.1`
(+ a `flake.lock` nixpkgs nudge) while go.work/toolchain stayed 1.26.7 — every MANUAL commit
then failed the pre-commit hook (`go-tool-run`: "module . requires go 1.27.1 but go.work has
go 1.26.7") while the daemon bypassed the hook. Fixed by reverting to 1.26.7;
`utils.TestGoDirectiveSkew` now pins module-directive <= go.work for every `use` entry. The
guard runs wherever `go.work` exists (local dev/dev-shell); CI checkouts have NO go.work
since it is gitignored, so the guard SKIPS there and the per-module build fails on its own —
in workspace mode the toolchain error preempts `go test` entirely.

**Second wave, same evening (18:13–18:16).** After the nixpkgs nudge delivered Go 1.27.1,
BuildFlow's `go-structure-linter` go-version rule AUTO-REPAIRED go.mod back to 1.27.1 DURING
the pre-commit hook ("✅ Applied fix file=go.mod rule=go-version"), re-creating the skew on
every manual commit — a self-fighting loop where reverting was undone mid-hook. Fixed by
skipping `go-structure-linter` in `.buildflow.yml` (its findings are informational;
`TestGoDirectiveSkew` + CI are the enforcement). `go-version-auto-configure` was skipped for
the mirror-image reason: it normalizes directives to the bare minor while `go mod tidy -diff`
can demand the patch-suffixed form. Re-enable either only with a deliberate lockstep bump.

**The `1.26` vs `1.26.0` ordering trap (2026-10-02/03).** The toolchain ORDERS `1.26` BELOW
`1.26.0`. Two consequences bit: (a) in workspace mode `go.work` must be >= every module's
directive, so one module at `.0` next to `go.work` at bare `1.26` killed EVERY workspace
build ("module X listed in go.work file requires go >= 1.26.0"); (b) `go mod tidy -diff` in
some module graphs (visualtest's) demanded exactly the `.0` form, so a bare `1.26` there
failed the cross-module demo-binary build ("updates to go.mod needed"). The 2026-10-03
normalization folded everything onto `.0` (the "canonical go 1.26.0" canon). Session 1's
guards compare major.minor-NORMALIZED directives (`TestGoWorkDirectiveMatchesRootGoMod`,
`TestGoDirectivesAlignAcrossWorkspace`), so both spellings pass those guards — the failure
mode was the TOOLCHAIN, not the guards. A 12:43 "re-normalization" daemon commit folding
directives back DOWN to bare `1.26` broke the e2e harness the same day; only a jump across
the minor boundary (1.26 → 1.27) is a real skew.

**2026-10-05 sweep: bare `go 1.27` workspace-wide.** The json/v2-stable floor move swept
go.work + all 9 modules to bare `1.27` in lockstep (verified in the same commit). The
current canon is therefore: every directive the SAME spelling, whatever it is; bump
go.work + all modules + the `nixpkgs-go` flake pin + the golangci-lint pin in ONE commit
(golangci-lint ≤ v2.13.2 panics under Go 1.27; the pin moved to ≥ v2.14.0 in the same
sweep, 2026-10-06).

## Tailwind v4 audit execution <a id="tailwind-v4-audit"></a>

**Recount rule (2026-10-08, wave-1 execution).** The deep-dive report claimed "a dozen
hardcoded palette literals" in custom.css; the execution pass found ~45 (19 multiedits
across dialog backdrops, accent-color, validation borders, tc-select, sidebar tokens,
reduced-transparency, ds-brand, kanban states). Hand-counted numbers in reports are
starting points, not facts — re-grep at execution time before believing any count
(same family as the 2026-09-22 truncated-pipe lesson, opposite cause: there the capture
was cut, here the estimate was never a count).

**Template-class-vs-guide verification (2026-10-08).** Two audit claims needed probe-level
verification before edits, with opposite outcomes: (1) the audit's `--alpha(var(--color-blue-500),
30%)` comma syntax is a hard build error — only the slash form (`--alpha(X / 30%)`) compiles;
that claim was corrected BEFORE shipping. (2) The execution layer (AGENTS bullet, skill doc,
guard comment) briefly recorded the audit's "start-_/end-_ compile to physical left/right"
framing — a pinned-binary probe DISPROVED it: `start-0`/`end-full` compile to
`inset-inline-start/end`, i.e. they are deprecated LOGICAL ALIASES of `inset-s-*`/`inset-e-*`
with identical output. The 11-site migration therefore shipped as deprecation hygiene
(canonical forms survive v5 alias removal), not an RTL bug fix — the ONE real RTL bug fixed
that day was the Toggle thumb MOTION (`translate-x` is genuinely physical and pushed the
checked thumb off-track in RTL; fixed with logical `inset-s-N` motion + the inset
transition). Rule: every claim about what a class/function compiles to gets a probe through
the PINNED binary (`nix develop -c tailwindcss -i … -o …` from repo root) — names, docs, AND
audit reports have each been wrong at least once.

**Heredoc/sed relapse ledger (2026-10-08).** Clean session except one near-miss: a probe
CSS needed `@source "path"` (quoted) — the heredoc + `source(none)` variant fought back
twice before `@source inline("…")` settled it. Docs count bumps (270→272) used `sed -i`
with a per-file phrasing check; one file (ROADMAP) phrased the count differently and
needed a second targeted sed — mechanical doc-count edits only, never code.

## AGENTS.md demotion archive — 2026-10-12 <a id="agents-md-size"></a>

AGENTS.md was demoted from 374 to the BuildFlow `agents-md-size` budget (max 220 lines).
The gate is binary-side (not repo config) and failed every manual commit/amend repo-wide,
forcing `--no-verify` twice on 2026-10-12 — the demotion ends that. What stays in AGENTS.md:
prescriptive rules, commands, and the three guard-tested count claims. What lives HERE:
incident narratives, rationale stories, per-component deep dives, and this verbatim
snapshot of the pre-demotion sections. AGENTS.md is authoritative for rules; when a rule
changes, update AGENTS.md and APPEND the story below (never rewrite).

### Verbatim pre-demotion sections (from AGENTS.md @ 1f2497ca, 2026-10-12)

## CRITICAL: Generated `*_templ.go` Files MUST Be Committed

This is a **templ library**, not an application: the Go module proxy serves tagged source as-is
and never runs `templ generate` — without committed `*_templ.go` files, consumers get `undefined`
errors on every component function. Therefore: `.gitignore` carries `!*_templ.go`; after editing
any `.templ` file, run `templ generate ./...` and commit the generated file; never re-ignore
`*_templ.go`; 135 generated files across all packages.

- **BuildFlow gotcha:** the pre-commit `templ-generate` step re-appends `*_templ.go` to `.gitignore` every run (the last pattern wins), hiding NEW components' generated files until `git add -f` — after each commit, check `git status` for a re-added ignore line and remove it.
- **BuildFlow daemon commit messages (identified 2026-07-28, T13):** The auto-commit daemon commits with generic, hallucinated messages (e.g., `"chore: update project configuration and documentation"`) authored as `"Unknown Author <unknown@example.com>"`. These commits are invisible to `git log --grep` for specific features. 5+ sessions have documented this. The daemon also has a 60s budget and does NOT run `go test ./...`, meaning the `TestGolangciDisabledLinters` guard only fires in CI. Root cause: the daemon generates messages from a template, not from `git diff --stat`. Fix requires modifying BuildFlow (`larsartmann/buildflow`). The `.golangci.yml` regression root cause (T1) is directly related — the daemon commits a stale working tree without running tests. **2026-10-05/06 incident pair (6th class):** the daemon (a) committed `integration/nonce_omit_empty_test.go` WITHOUT it ever compiling (`NavLinkProps.Label` field error — proof there is no build gate on daemon commits; a broken test file silently disabled the whole integration package), and (b) reverted session edits (a restored test entry, all TODO_LIST strikes, the warm CHANGELOG `[Unreleased]`) back to pre-session state while a parallel session ran — `git log -1 -- <file>` moving BACKWARD mid-session is the signature. After any daemon commit: re-check the files you just edited still contain your edits, and re-verify `[Unreleased]` is warm before a release. **7th class (2026-10-06):** the daemon committed STAGED MERGE RESOLUTIONS as a single-parent NON-merge commit (MERGE_HEAD consumed, the second parent silently lost — tree right, ancestry wrong) — verify `git cat-file -p HEAD | grep -c parent` after concluding any merge during daemon activity, and repair ancestry with an empty `git merge master`.
- **BuildFlow aborts in-progress rebases in the watched worktree (identified 2026-09-05):** mid-rebase reflog showed `rebase (abort): returning to refs/heads/...` from an external actor while merging PR #8 — the daemon's tree snapshot logic fights rebase state. Do branch surgery in a detached temp worktree instead: `git worktree add --detach /tmp/tc-rebase-wt <tip>`, rebase/resolve there, land with `git push --force-with-lease=<branch>:<old-tip> origin HEAD:refs/heads/<branch>` (the lease rejects the push if the daemon moved the remote branch meanwhile). Daemon commits on feature branches are raw working-tree snapshots: when rebasing them, expect conflicts in files master fixed later, skip superseded intermediate daemon commits (`git rebase --skip`) when a later polished commit carries the content, drop pure-snapshot tips via `GIT_SEQUENCE_EDITOR` + `git rebase -i --autosquash`/drop, and verify the final tree with `git diff origin/master --stat` — it must show ONLY semantic content before pushing. Conclude branch-surgery MERGE commits with `--no-verify` (found 2026-10-06, PR #32): the tracked hook runs BuildFlow against the temp worktree, where its tool resolution is unhealthy and golangci-lint false-fails on content CI passed minutes earlier (direct `golangci-lint run` in the same tree: 0 issues) — the pushed branch's CI is the gate, and `git commit | tail -1` masks the hook's failure via the pipe's exit status.

## templ Version Pin: go.mod v0.3.1020 = dev-shell generator, in lockstep

`go.mod` pins `github.com/a-h/templ v0.3.1020`; the dev shell (`nix develop`) provides the matching
generator. ALWAYS run `templ generate ./...` from the REPO ROOT inside `nix develop` — a binary at
any other version produces non-zero diffs (the v0.3.1036-era system binary emitted cosmetic
import-block changes across all 51 `*_templ.go` files; full history:
`docs/agent-context-history.md#templ-version`).

- **v0.3.1070 is on the proxy but stays unpinned (TODO_LIST #335):** it changes generator OUTPUT (icon+label spacing flips goldens and rendered HTML at every icon+label site). Migration needs a flake-level generator pin, a golden + pixel-visual re-baseline, and a source-trim review — do NOT "just bump".
  **The bump keeps being re-applied (daemon: twice 2026-10-05, again 2026-10-06; BuildFlow's `go-mod-update` repair step: 2026-10-08; now caught by `utils.TestTemplVersionPin`)** — if ANY go.mod shows templ ≠ v0.3.1020, restore before anything else.
- **Never import `"github.com/a-h/templ"` explicitly in a `.templ` file** — the generator auto-injects
  it; an explicit import is a `templ redeclared in this block` build error in the generated file.
- The templ LSP reports stale cross-module diagnostics long after edits — `nix run .#build` + a fresh source read are ground truth; restart the LSP when diagnostics actively mislead; never hunt for code at a cited line number (QF100x/gopls hints kept citing lines that no longer existed, 2026-09-19).
- **Toolchain input split (2026-09-02):** the Go toolchain comes from a dedicated `nixpkgs-go` flake
  input while `templ`/`golangci-lint` stay on the locked `nixpkgs` — a wholesale input bump would
  drift `pkgs.templ` past the go.mod pin and break the zero-diff invariant.
- **Tailwind lane pin checklist (F-20, 2026-10-08):** the demo CSS compiles through THREE lanes that must move in LOCKSTEP — the nix dev shell (`pkgs.tailwindcss_4`), the demo Dockerfile (`pnpm add tailwindcss@X @tailwindcss/cli@X`), and `website.yml` (`npm install --no-save …@X`). All three currently pin **4.3.3** (verified identical output via the pinned binary).
  When bumping Tailwind: bump all three in one commit, recompile `examples/demo/static/app.css` (`nix run .#css`), re-run the visual suite (compiled CSS shifts pixels), and re-probe any `--alpha()`/new-utility assumptions with the NEW binary before shipping (`verify-at-source`; the comma-form `--alpha(a, b)` is a hard build error — slash form only).

## Architecture

- **Module:** `github.com/larsartmann/templ-components`
- **Go:** 1.27 floor (all directives bare `go 1.27`, lockstep), **templ:** v0.3.1020 generator pin
- **No framework deps** — pure Go + templ + Tailwind v4 class strings
- **CSS standard:** Tailwind CSS v4+ (latest) for ALL LarsArtmann projects. CSS-first config, no Node.js runtime, no DaisyUI. Small custom CSS only where Tailwind doesn't cover something. See `docs/adr-001-tailwind-v4-standard.md` and `docs/tailwind-v4-adoption-guide.md`.
- **CSS setup:** Consumers vendor the library and copy `templates/app.css` + `templates/custom.css` as a starter entry point, then compile with `tailwindcss`. `app.css` imports `custom.css` via `@import "./custom.css"`. BuildFlow's `tailwind-build` provider automates this in its DAG. See `docs/tailwind-v4-adoption-guide.md` for details.
- **JavaScript patterns:** see `docs/javascript-guide.md` for the complete decision ladder (native HTML → HTMX → singleton-guard → Alpine → Datastar → islands), CSP compliance, and templ's built-in JS features. See ADR 0005 for the singleton-guard pattern used by all interactive components in this repo.
- **Accepted code duplication:** see `docs/adr/0009-accepted-clones.md` for the clone groups that art-dupl flags but are intentional (idiomatic UI layout, required by templ DSL, or demo content). New dedup passes should not force extraction beyond what's documented in that ADR — but no pass may declare the "deduplication budget exhausted" (that claim was disproven the same day: the evening pass found five clean extractions). The canonical gate is `art-dupl check -c .art-dupl.json -t 1 --type-aware` — it reports ONLY clones not in the committed hash baseline `.art-dupl-baseline.json` (124 accepted groups at the 2026-09-25 re-recording with the fork detector: the 09-23 121 + 5 new test-tooling groups - 2 stale hashes; see ADR-0009); regenerate the baseline ONLY after documenting newly accepted clones in the ADR. **Baseline hashes are BINARY-PINNED: a baseline recorded by one art-dupl build can match nothing under another (the 39-entry morning baseline matched 0 hashes under both the installed 0.7.0 and the fork — its "105 new groups" verdict was a false alarm, not a duplication regression). After an art-dupl update: triage new groups, update the ADR, re-record with the same binary the CI lane will use, and log the binary version beside the verdict. Build the fork: `cd ~/projects/art-dupl && GOTOOLCHAIN=auto go build -o /tmp/art-dupl-fork ./cmd/art-dupl` (needs go 1.27.1). GOTCHA: `art-dupl check`'s "Found total N clone groups" counts groups NOT IN THE BASELINE — not the scan total; a plain `art-dupl -t 1` scan reports ~850 raw / ~122 actionable groups in the same tree. `.art-dupl.json` excludes `cmd/tc/_sources/**` (byte-identical `//go:embed` copies of component sources shipped by the `tc add` scaffolder — same class as vendored code; art-dupl has no config auto-discovery, so scans without `-c` re-report them).
- **Theming:** Components emit standard Tailwind classes (`bg-blue-600`). Consumers override via `@theme { --color-blue-600: #custom; }` in their CSS. No Go code changes needed. See `templ-components-theme.css` for semantic alias examples.
- **ComponentProps interface:** `utils.ComponentProps` with `GetBaseProps()`/`SetBaseProps()` on `*BaseProps` (pointer receivers for `recvcheck`). All props structs auto-satisfy via method promotion.
- **Accessibility — motion-reduce:** `motion-reduce:transition-none motion-reduce:duration-0` on all transitions, `motion-reduce:animate-none` on all animations (spinner, skeletons, toast enter/exit, modal, accordion)
- **Dark mode colors:** All components use `gray-*` exclusively (no mixed `slate-*`/`gray-*`). Dark mode via class strategy: `@custom-variant dark (&:where(.dark, .dark *))` toggled by `layout.ThemeScript()` + `layout.ThemeToggle()`. `color-scheme: light` on `:root`, `color-scheme: dark` on `.dark` (native form control rendering).
- **Dark mode color convention:** Light mode uses `-600` shade for backgrounds (`bg-blue-600`), dark mode uses `-500` (`dark:bg-blue-500`). Light mode uses `-600` for text (`text-blue-600`), dark mode uses `-400` (`dark:text-blue-400`). Neutral text: `text-gray-500` → `dark:text-gray-400`, `text-gray-400` → `dark:text-gray-500`. Every neutral and semantic color class MUST have a `dark:` variant — enforced by `utils.TestDarkModeCompliance` + `utils.TestDarkModeSemanticColors` (both now pass). Exceptions: Toggle thumb (`bg-white` both modes), avatar silhouette icon (`text-blue-200` decorative). SidebarNav is NOT an exception anymore: its chrome is theme-adaptive via `--tc-sidebar-*` tokens in `templates/custom.css` (white sidebar + gray-200 end border in light mode, near-black in dark; permanently-dark admin chrome is a pure-CSS opt-out documented in that file) — the old "permanently dark sidebar" darkmode-test exemption is removed.
- **Dark mode compliance tests:** `utils.TestDarkModeCompliance` scans all `.templ`/`.go` source files for neutral colors (`text-gray-*`, `bg-white`, `bg-gray-*`, `border-gray-*`, `ring-gray-*`) without `dark:` variants. `utils.TestDarkModeSemanticColors` scans for semantic colors (`bg-blue-600`, `text-red-600`, etc.) without `dark:` variants. Both now pass. Run via `go test ./utils/... -run TestDarkMode`. For the full dark mode strategy analysis (Tailwind v4 default is `prefers-color-scheme`, three consumer paths, `@theme` palette override pattern), see `docs/dark-mode-research.md`.
- **Website:** `website/` is a Go SSG (`cmd/site`) + Tailwind v4 (`site.css`); the old Astro/Starlight/pnpm site was fully removed 2026-09-13. Docs content lives in `website/content/docs/**/*.md`; CI builds it in `website.yml` (setup-go + `@tailwindcss/cli`, no Node build for the site itself). `website.yml` path filters MUST include `examples/demo/**` — the deploy job redeploys the demo image too (this filter was lost in the Astro rewrite and restored same-day).
- **Website CSP (hash-based, not nonce-based):** the SSG hashes every inline `<script>` body (nonce attributes change per build, bodies don't) into a `script-src 'self' 'sha256-…'` header written into `website/firebase.json`. Every build CHECKS the committed header against the rendered pages and fails with `go run ./cmd/site --update-csp` as the fix — the same freshness-guard pattern as TestCSSFreshness. JSON-LD is hashed too (browsers exempt data blocks; cheap belt-and-suspenders). The site has NO inline `style=` attributes, so `style-src 'self'` needs no `unsafe-inline`. Do not add inline scripts or style attributes to site templates without re-running `--update-csp`.
- **Website docs search:** build emits `dist/search-index.json` (title/heading anchors/plain-text bodies via `build.PlainText`); `assets/js/search.js` is a dependency-free CSP-safe combobox (role=listbox, arrow/Enter/Escape, `<mark>` snippets, section anchors), one instance in the header that also serves the mobile menu panel. Browser-proven by `visualtest/tools/siteshots`' search smoke check.
- **Website test suite:** `website/internal/build` (CountStats fixture test, PlainText, CSP hash/sync/check, link+anchor checker `build.CheckLinks`), `website/internal/pages` goldens (landing ±stars, 404, docs layout; `golden -update` to refresh), and `cmd/site.TestSiteBuildIntegrity` (renders the WHOLE site to a temp dir: page count, zero broken internal links/anchors, script-nonce policy — JSON-LD exempt as a non-executable data block — search-index validity, sitemap completeness). Run: `cd website && GOWORK=off GOEXPERIMENT=jsonv2 go test ./...`. Landing counts are DERIVED from `build.CountStats` (hero metrics + the comparison matrix's enum cell via `pages.ComparisonMatrix(stats)`) — never re-add hand-typed counts to site data (the hand-typed "58 enums" matrix cell drifted from reality and shipped to production; found 2026-09-17).
- **Website gotchas (2026-09-13 hardening session):** (1) headless Chromium reports `prefers-color-scheme: dark` BY DEFAULT — screenshot tools must pin the theme via localStorage `theme` + reload, or every capture silently shows dark mode. (2) templ v0.3.1020 does NOT support bare `continue`/`break` inside a template loop: it leaks the word as TEXT and falls through the if-chain (found via the docs sidebar rendering a literal "continue" plus a broken `href="/"` pkg.go.dev link) — use `if / else if / else`. (3) `[data-animate]` scroll-reveal must be gated on an `html.js` class (set by the deferred animations.js) — hiding content by default makes the whole landing invisible without JS; the visual pass catches this as blank below-fold captures unless the tool scrolls through the page first (`siteshots` does). (4) `visualtest/tools/siteshots` captures light/dark × desktop/mobile of the built `dist/` — run it from `visualtest/` with `CHROMEDP_CHROME_PATH` pointed at the pinned chromium. (5) `templ generate` encodes the invocation CWD into `templ.Error` FileName paths — always regenerate from the REPO ROOT (`nix develop -c templ generate ./...`); generating from `website/` silently drifts the FileName paths of every untouched generated file in the package (found 2026-09-17, caught by diff review).
- **CI:** `.github/workflows/ci.yaml` — lint (golangci-lint), build+test with `templ generate`, coverage artifact. Pre-commit (2026-09-13 unification): tracked `.githooks/pre-commit` (fast guards + BuildFlow), activated via `git config core.hooksPath .githooks` — run `scripts/setup-hooks.sh` once per clone. `scripts/pre-commit.sh` is the separate FULL pre-push verify (all 7 modules); it is intentionally NOT wired into the hook. Re-running `buildflow precommit install` writes to the dead `.git/hooks/` location — see the header comment in `.githooks/pre-commit`.
- **Import graph:** `utils` (leaf module with `utils/svg`, `utils/cdn`, `utils/golden`); `icons` → utils; `errorpage` → utils, icons; `charts/echarts` → utils; `htmx` → utils; `datastar` → utils, go-datastar/static; root module (display, feedback, forms, layout, navigation, recipes) → utils, icons, errorpage, charts/echarts, htmx, datastar. All 7 modules form a strict DAG. Production deps: `icons → utils/svg`, `display → icons,utils,htmx`, `feedback → icons,utils`, `forms → icons,utils`, `layout → icons,utils`, `navigation → icons,utils`, `htmx → utils` (separate module), `datastar → utils, go-datastar/static` (separate module, zero transitive deps), `errorpage → icons,utils`, `charts/echarts → utils`, `recipes → display,icons,layout,utils`. The root module requires all sub-modules for backward compatibility (old import paths resolve to the sub-modules automatically).
- **No circular imports** allowed
- **AriaLabel propagation:** All components with `BaseProps` propagate `AriaLabel` to root element. Components with hardcoded aria-labels (Nav, Pagination, Breadcrumbs, StepIndicator) allow AriaLabel override via `utils.Ternary`
- **SVG paths:** Shared constants in `utils/svg` (PathChevronDown, PathChevronSmall, PathXMark, PathArrowUp/Down/Left/Right, PathAvatarFill) — single source of truth. Components NEVER inline `d="M..."` path literals: render glyphs via `icons.Icon`/`icons.IconWithStrokeWidth` (markup) or `icons.IconPathData(name)[n]` (JS injection); for cross-module needs (utils is a leaf and cannot import icons) reference the `utils/svg` constant — `icons.X`/`icons.Close` themselves resolve to `svg.PathXMark`, and `utils.DismissButton` sources it directly. Enforced by `utils.TestInlineIconPathCompliance` (+ regex self-check); exemptions are the canonical `icons/icon_paths.go` table and `utils/svg`. GOTCHA: because `utils` now imports `utils/svg`, `utils/svg/svg_test.go` must stay an EXTERNAL test package (`package svg_test`) — an in-package test importing `utils` is an import cycle ("import cycle not allowed in test"). Also: the icon-count drift guard's regex counts path-map entries whose value is a quoted literal OR `svg.Path*` reference — a new shared-constant entry does not change the "102 icons" docs count

## Code Conventions

- All component props embed `utils.BaseProps` (exception: `layout.PageProps`) — all auto-satisfy `utils.ComponentProps` interface
- All root elements propagate `props.Class`, `props.Attrs`, `props.ID`, and `props.AriaLabel` from BaseProps (26/26 components, including NavLink/MobileNavLink)
- Class attributes use `utils.Class()` for Tailwind conflict resolution (exception: `templ.KV` conditionals where comma-join is required)
- **RTL/i18n: use logical CSS properties exclusively.** Never use `ml-`/`mr-`/`pl-`/`pr-`/`left-`/`right-`/`text-left`/`border-l-`/`border-r-`, and never use the bare `start-`/`end-` inset utilities — they are v4.2-DEPRECATED aliases of `inset-s-*`/`inset-e-*` (probe-verified 2026-10-08: identical LOGICAL output today, but a future major can drop the aliases; stay on the canonical forms). Use `ms-`/`me-`/`ps-`/`pe-`/`inset-s-*`/`inset-e-*`/`text-start`/`border-s-`/`border-e-` instead — these are CSS logical properties that automatically mirror in RTL (`dir="rtl"`). Enforced by `utils.TestRTLLogicalProperties` (bans both classes; `inset-s-`/`text-start`/`items-start`/`col-start-` forms are safe; HTML comments are stripped before scanning, so prose never trips the regexes). Exception: `left-1/2 -translate-x-1/2` for centering (not directional). **Motion on logical insets:** a physical `translate-x` never mirrors — the Toggle thumb moves via `peer-checked:*:inset-s-N` + `transition-[inset-inline-start]`; the old `translate-x` form pushed the checked thumb off-track in RTL (fixed 2026-10-08 — the wave's one real RTL bug).
- **Motion: use shared transition constants.** Use `transitionFast` (150ms), `transitionNormal` (200ms), `transitionColors`, `transitionTransform` from `display/shared.go` instead of inline timing strings. All include `motion-reduce:*` fallbacks. Wire into CopyButton, Accordion, Modal, Drawer — do NOT leave inline `transition-colors motion-reduce:...` strings when a constant matches.
- **Container queries: use `@container` for context-responsive components (ADR-0018).** 8 components have a `ContainerAware` bool flag. When true, the component emits a `<div class="@container">` wrapper (or adds `@container` to its root for Pagination) and swaps viewport breakpoints (`sm:`/`md:`/`lg:`) for container variants (`@sm:`/`@md:`/`@lg:`) via parallel lookup maps. **The "v2 default flip" (v1.8.2) changed the DEFAULT CONSTRUCTORS only — `DefaultGridProps()`/`DefaultSplitProps()` return `ContainerAware: true`; the struct-literal zero value has ALWAYS been `false` (viewport).** Docs claiming "opt-out"/"omit it entirely" (migration doc, Grid's struct comment, FEATURES) were corrected 2026-10-01 after a consumer audit (go-cqrs-lite docserver deep-dive) hit the documented-default-vs-zero-value class. **`Card` was tried at `true` and reverted to `false`** (post-v1.8.2, bugfix) — the `@container` wrapper's `container-type: inline-size` containment suppresses intrinsic width, collapsing cards to zero width inside shrink-to-fit parents (flex rows, inline-block, auto grid columns; proven by `visualtest/testdata/card/*`). `Nav`, `DefinitionGrid`, `Form`, `Pagination`, and `SkeletonCardGrid` are opt-in (default `false`). Container-aware components: `Grid.ContainerAware`, `Card.ContainerAware`, `Nav.ContainerAware`, `Split.ContainerAware`, `DefinitionGrid.ContainerAware`, `Form.ContainerAware`, `Pagination.ContainerAware`, `SkeletonCardGrid.ContainerAware`. **Fluid typography** via container query units (`cqi`): six `.tc-fluid-*` utility classes in `templates/custom.css` size text with `clamp(min, Ncqi + base, max)` — see `docs/recipes/fluid-typography.md`. **Do NOT expand `ContainerAware` to marginal candidates** (`Container`, `Breadcrumbs`, `EmptyState`, `NotFound404`, `Footer`) — evaluated and rejected in `docs/container-query-strategy.md`; none meet all three ADR-0018 criteria. **Web Components / Shadow DOM are permanently rejected** (ADR-0033) — Shadow DOM breaks the Tailwind theming model; the library achieves "use the platform" via native APIs instead. **CRITICAL: after adding `@md:` or other container variant classes to `.templ` files, the demo CSS must be recompiled** — Tailwind v4 scans `.templ` files at CSS compile time; the committed `examples/demo/static/app.css` will be stale until recompiled via `nix run .#build` or the Dockerfile pipeline.
- Style lookups use maps/structs, not switches (e.g., `badgeStyleMap`, `badgeSizeLookup`, `cardPaddingLookup`, `iconPathData`, `alertIconMap`, `toastIconMap`, `spinnerSizeLookup`, `progressHeightLookup`, `avatarSizeLookup`, `avatarDotSizeLookup`)
- **Lookup maps MUST use typed enum keys** (never `map[string]X`). If a typed enum exists, its lookup map uses it as the key type — `badgeSizeLookup[BadgeSizeMD]`, not `badgeSizeLookup[string(v)]`. All map lookups go through `utils.Lookup(m, key, fallback)` (generic, no per-call `if ok` boilerplate). `ButtonHTMLType` uses `map[ButtonHTMLType]string` + `utils.Lookup` (not `map[X]bool`).
- **Every closed-set enum MUST ship an `IsValid()` method + a test in the same commit.** 64 enums have IsValid (e.g., `SortDirectionIsValid`, `ButtonHTMLTypeIsValid`, `TableCellPaddingIsValid`; count enforced by the drift guard, see README's "with IsValid()" line). Test in the package's enum test files (e.g. `enums_test.go`, `wire_test.go`). No IsValid without a test — this prevents the dead-code ghost system. FEATURES.md's enum tables are machine-guarded by `utils.TestFeaturesEnumTableExhaustive` (every IsValid-shipping type must be named in a table) and `utils.TestFeaturesEnumValuesExhaustive` (every documented value must exist as an exported constant).
- **Drift-guard tests:** `utils.TestVersionMatchesChangelog` (CHANGELOG heading == `utils.Version`) and `utils.TestVersionMatchesFeatures` (FEATURES.md `**Version:**` == `utils.Version`). Bump version, CHANGELOG heading, and FEATURES.md version together at release time.
- String enums: `type XxxType string` + `const XxxDefault XxxType = "default"`
- Size constants: uppercase suffix pattern `[Component]Size[SM|MD|LG]` (e.g., `AvatarSizeSM`, `BadgeSizeSM`, `SpinnerSM`)
- Default constructors: `DefaultXxxProps()` for every component with non-zero defaults
- Private helpers: `xxxClass()` for Tailwind class mapping
- CSP nonce: **omit-empty rule** (issues #7/#9/#24) — an inline-script emitter NEVER renders `nonce=""` (strict-CSP browsers reject it, silently killing the feature); an empty Nonce omits the attribute entirely. Canonical helpers: `utils.ScriptAttrs` (attribute set for templ-attribute sites) and `utils.ScriptComponent` (the raw-JS writer; display, charts, forms, and htmx render through it — the only deliberate exception is layout's embedded htmx runtime injection). Theme scripts are the documented whole-tag-omission exception. Regression guards: `integration.TestNoEmptyNonceAttribute` (renders EVERY script-emitting component with empty Nonce, fails on any `nonce=""`) + `TestEmptyNonceStillRendersScripts` (dropping the attribute must not drop the script) — new script emitters MUST join that render table.
- Sub-templates: extract shared rendering to private `templ` functions
- Feedback styles: shared `feedbackStyleSet` struct + `lookupFeedbackStyle[T]()` generic + `feedbackIconName()` + `dismissScript()` in `feedback/styles.go`
- FeedbackType: canonical `FeedbackType` enum (`FeedbackSuccess/Error/Warning/Info`). **Removed per the v1-to-v2 migration (docs/migration/v1-to-v2.md)** the `AlertType`/`ToastType` aliases and `AlertSuccess`/`ToastSuccess`/etc. constants — use `FeedbackType`/`FeedbackSuccess`/etc. directly. See ADR-0022.
- Icons: `iconPathData` map with `|` separator for multi-path icons. `iconPaths()` validates no empty segments (panics on stray `|`). `allIconNames()` auto-generated from `iconPathData` + Spinner — no manual list to maintain.
- Form errors: `ErrorAttrs(id, errMsg, helpTextID)` helper returns `templ.Attributes` for aria-invalid/aria-describedby
- Shared constants: `cardShellClass`, `mutedTextClass` (in `display/shared.go`) — use for consistent card styling and secondary-text pattern.
- **Transport-agnostic wiring (`utils/wire`, ADR-0036): one `wire.Action` spec, two dialects.** `Action{Transport, Method, URL, Event, Target}.Attributes()` renders `hx-*` attributes (htmx, the default for the zero-value Transport per ADR-0030) or `data-on:<event>="@<method>('url')"` (Datastar). It composes with EVERY component via `BaseProps.Attrs`; `display.Button` additionally has a `Wire *wire.Action` field. Empty URL renders nil (inert). **Runtime TARGETING model (corrected 2026-10-02, bundle-decoded + browser-proven — supersedes the earlier "client-side selector option" claim): Datastar patch target AND mode come EXCLUSIVELY from the `Datastar-Selector`/`Datastar-Mode` response headers (or SSE datalines); client fetch options never reach patching (`Target` renders only for htmx; a header-less response whose fragment root carries the region id still patches by id-match, outer default).** Handlers branch on `wire.HeaderDatastarRequest` / `wire.HeaderHXRequest` and echo `wire.HeaderDatastarSelector` + `wire.HeaderDatastarMode` back (all four constants in the wire package; facts in `docs/datastar-runtime-facts.md`). **`wire.Handler(PatchTarget, next)` packages that recipe as middleware** — Datastar callers get response-header targeting (typed `PatchMode` enum, 8 modes verified against the pinned bundle; empty Selector degrades to id-matched patching), `IsDatastar`/`IsHTMX` are the branch predicates; the demo endpoint delegates to it. **`Action.Swap` (`PatchMode`) is transport-asymmetric like `Target`**: `hx-swap` (htmx client-side) ↔ renders NOTHING under Datastar (`PatchTarget.Mode` owns the server mode); zero value renders nothing so both default to inner; `replace` degrades to htmx `outerHTML`, `remove` ↔ htmx `delete`. `Action.Selector` renders only under `ContentTypeForm` (form lookup — the option's single runtime read site; never targets patches). **All Datastar fetch options merge into ONE object literal** (verified 2026-10-02: the runtime's action dispatcher reads exactly one options argument, so the earlier multi-object shape silently dropped form encoding whenever a `Selector` was set). Browser-proof: `visualtest/wire_e2e_test.go` drives real Chromium (htmx inline via `layout.Base`, Datastar bundle served locally + `datastar-ready` readiness gate) — `TestWireE2ESwapModes` pins the corrected targeting model (htmx outer swap, header-driven outer patch, header-mode-wins, id-match, selector-inert); `wire/dual_transport_*` visual goldens pin the section. **Typed trigger language (ADR-0043): `Action.Interval`/`Reveal`/`ThrottleMS`/`PreventDefault`** render in BOTH dialects (bundle-decoded; m/h intervals normalized to seconds — both runtimes misparse them as ms; interval/reveal-only Actions stay pure pollers). **Constructors/builders: `wire.Get/Post/Put/Patch/Delete(url)` + value-receiver `With*` chainers + `WithFormDefaults(event)`** — never mutate a consumer's `*Action` (pinned). **Per-patch View Transitions: `PatchTarget.UseViewTransitions`** stamps `Datastar-Use-View-Transition: true` (the kebab-cased `useViewTransition` dataline; confirmed NO Datastar twin for confirm dialogs — zero confirm machinery in the bundle). **Wired components: `display.Button`, `navigation.LoadMore` (typed `Swap`+`Reveal`; infinite scroll now WORKS under Datastar), `forms.Form`, `display.Tabs` (`{tab}` URL placeholder, htmx settle-swap self-replacement, `ClientSide` ignored when wired). Polling/reveal/OOB stay transport-specific. Consumer-side light-DOM Web Components are a documented recipe, NOT a library surface (ADR-0033 stands). See `docs/transport-wiring.md`.
- **HTMX-off option (`layout.HTMXNone`, backlog #282):** `PageProps.HTMXSrc = layout.HTMXNone` renders Base with NO htmx runtime (no script, no preconnect, no SRI) for pages with no wired components or pure-Datastar wiring; components degrade gracefully without the runtime. Pinned by `layout.TestBaseHTMXNoneProvesHTMXOff`.
- **HTMX loading (self-host default since the v1-to-v2 behavior set; docs/migration/v1-to-v2.md).** `DefaultPageProps()` sets `HTMXSrc: HTMXSelfHost`, which embeds HTMX 2.0.10 inline via `//go:embed` (`layout/embed.go`) and renders it as `<script nonce="...">`. No external CDN request. Consumers who prefer CDN loading set `HTMXSrc: ""` and provide `HTMXVersion` to use the jsDelivr CDN path. `PageProps.HTMXCDN` overrides the CDN base URL (defaults to `https://cdn.jsdelivr.net/npm`).
- Modal/Drawer: native `<dialog>` element provides focus trapping, Escape-to-close, focus restore, top-layer rendering, and `::backdrop` — zero JS for those behaviors. CSS `@starting-style` + `allow-discrete` handle open/close animations (defined in `templates/custom.css` under `.tc-modal` / `.tc-drawer`). `tcOpenModal(id)` / `tcCloseModal(id)` are thin wrappers around `dialog.showModal()` / `dialog.close()` for backward compat. Backdrop click detection: `e.target === dialog` (the backdrop is a pseudo-element of dialog, so clicks register on the dialog itself).
- NavLink/MobileNavLink: both render through the shared `navLinkAnchor` sub-template; each supplies an active/inactive base-class builder (`navLinkClasses`, `mobileNavLinkClass`) and `navLinkAnchor` merges `props.Class` via `utils.Class()` so consumer Tailwind overrides resolve correctly. Do NOT assert ordered class substrings in tests — `utils.Class`/tailwind-merge reorders classes; use `utils.AssertContainsAll` for multi-token checks.
- InputType: validates via `inputType()` with `validInputTypes` map; panics on unknown, defaults empty to `"text"`
- Structural variants (TabsVariant, DropdownPosition, TrendDirection): use `if`-branch for DOM structure, not map lookup — map pattern is for pure class lookups only
- `forms.SanitizeID`: exported utility for library consumers; also used internally by `forms.RadioGroup` to derive per-option IDs from option values
- Enum validation: 0 panic-on-unknown, 15 map+fallback (InputType, ButtonHTMLType, FormMethod, TableCellPadding now included), structural variants use if-branch. InputType falls back to "text", ButtonHTMLType/FormMethod fall back to HTML-spec defaults ("button"/"GET"), icons.Name falls back to Question icon. Only remaining panic: icon path data integrity check (stray `|` separators).
- AvatarStatus: only `online`/`offline` render a colored status dot; unknown values render no dot (graceful degradation, no invisible element).
- ID auto-generation: `utils.EnsureID(prefix, id)` generates unique IDs via crypto/rand when consumer omits props.ID. Used by Modal, Drawer, Dropdown, Accordion, Combobox.
- SwapOOB: invalid swap styles fall back to `outerHTML` instead of panicking.
- Zero runtime panics in component code (only 1 developer data integrity check in icons package).
- Combobox JS: global singleton `tcComboboxAttached` handler for input filtering, click-to-select, focus/blur dropdown management, Escape key dismissal. CSP-safe with `nonce={ props.Nonce }`.
- CopyButton JS: global singleton `tcCopyAttached` handler — click delegation on `[data-tc-copy]`, clipboard write via `navigator.clipboard.writeText`, temporary label swap via `[data-tc-copy-label]` for 2s.
- Image fallback JS: global singleton `tcImageFallbackAttached` handler — error event capture (true) on `[data-tc-img-fallback]`, swaps src to fallback and removes attribute. Uses capture phase because error events don't bubble.
- CountBadge: zero count hides badge (aria-hidden decorative), overflow shows "N+" (default max 99). `formatInt` helper is shared with CountBadge.
- RelativeTime: pure Go formatting (`formatRelativeTime`), no JS. `<time datetime>` for a11y/SEO, `title` for absolute time on hover.
- LoadMore: cursor appended as `?cursor=` query param (detects existing `?` for `&`). `hx-swap="outerHTML"` + `hx-target="this"` for self-replacement. `InfiniteScroll: true` adds `hx-trigger="revealed"`.
- EndOfList: `navigation.EndOfList(EndOfListProps)` — "You've reached the end" indicator for the bottom of a list. Companion to LoadMore/Pagination. `role="status"`, `text-gray-500 dark:text-gray-400`. Customizable `Message`.
- Card corners sharp by default (2026-09-17): the shared `cardShellClass` carries no `rounded-*` class — `Card`, `SimpleCard`, and `StatCard` render square corners. Restore via `props.Class: "rounded-lg"` (consumer classes merge last, tailwind-merge resolves), or opt into iOS-style continuous corners with `Class: "rounded-lg tc-squircle"` — `.tc-squircle` in `templates/custom.css` sets CSS `corner-shape: squircle` (superellipse curve over the existing border-radius; NO effect at radius 0). Verified support: Chrome/Edge 139+, Opera 123+, Samsung Internet 30; Firefox/Safari degrade to plain rounded. See docs/migration/v1-to-v2.md section 5.
- Card/Table composition: `CardPaddingNone` + `Table.Flush` together enable table-in-card (no double border). `Card.Body`/`Card.Header`/`Table.Body` are `templ.Component` slots that override default rendering when set.
- Table: row cells auto-padded/truncated to match header count. `TypedHeaders []TableHeader` takes precedence over `Headers []string` for sortable columns: each `TableHeader` has `Sortable bool`, `SortDirection` (`SortNone`/`SortAsc`/`SortDesc`), and `Href` for server-side sort links. Renders `aria-sort="ascending/descending/none"` + ↑/↓ indicators. `ariaSortValue()` maps the enum; `tableHeaderCount()` aligns cell padding to whichever header type is used. `TableRow.Href` makes rows clickable: sets `data-tc-row-href` + `tabindex="0"` + `cursor-pointer` + a focus-visible outline (no `role`: ARIA in HTML forbids role on a `<tr>` inside a real table). A CSP-safe singleton script (`tableRowHrefJS` in `shared.go`) handles click + keyboard navigation. Clicks on interactive child elements (links, buttons) are not hijacked.
- **Error handler:** `errorpage/handler.go` provides `ErrorHandler(err, cfg)` returning `http.Handler`, `FromError(err)` for type-safe conversion from go-error-family errors, 6 pre-built constructors (`NotFound`, `Forbidden`, `BadRequest`, `Conflict`, `ServiceUnavailable`, `InternalError`), `WriteError`/`WriteErrorPage` convenience wrappers, `HTMLShell` mode for valid HTML documents, `JSON` mode for API/HTMX responses. Uses `errors.AsType[errorfamily.Classified]()` for go-error-family integration.
- **Error families:** `errorpage` package integrates with go-error-family via `FromErrorFamily()` converter + `ParseFamily()` for string-based lookup. `FromError()` extracts Why/Fix defaults from go-error-family's `Family.DefaultWhy()`/`DefaultFix()` methods. (`FamilyFromErrorFamily` is a deprecated alias, will be removed in v1.0.)
- **Error components:** `ErrorPage` (full-page), `NotFound404` (dedicated 404 with hero numeral + search + links), `ErrorDetail` (inline card), `ErrorAlert` (family-aware alert) in `errorpage/`. Errorpage-parity surface (v1.18.1, the M01–M25 plan): `FamilyDefaultTitle` fallback when a family has no title; `FromError` sets `StatusCode` from `FamilyStatusCode`; `ErrorDetailVariant` (`ErrorDetailNeutral`); `SecondaryWayOut`/`SecondaryWayOutHref` ghost-button slot; `WayOutAction{Text, Href}` typed way-out bundle + `ErrorMaxWidth`; `CopyCode` clipboard button on the code chip; `applyRetrySuggestion` auto-fills a Retry way-out when `IsRetryable`; `WriteNotFound404` convenience handler; demo `/errors/*` routes + stateless `/errors/playground` GET form (HTTP-contract-tested by `TestErrorRoutesServeStatusAndBody`).
- **NotFound404:** `errorpage.NotFound404(props NotFound404Props)` — dedicated 404 page with large gradient numeral (`text-[8rem]`), optional search form (`SearchAction`), quick-links card grid (`[]NotFoundLink`), and "Go home" / "Go back" buttons. Unlike `ErrorPage` (family-colored error card), NotFound404 is a welcoming navigation aid using neutral blue/indigo palette. `DefaultNotFound404Props()` returns full defaults. `DefaultNotFoundLinks()` returns starter links (Home, Documentation). Types and constructors live in `notfound404_types.go`. All string constants (titles, messages, labels) defined as package-private `notFound404*` constants for goconst compliance. Shares the `tcGoBackAttached` singleton with `ErrorPage`.
- **Drawer:** `display.Drawer` — accessible side panel rendered as a native `<dialog>` with `data-side="left"`/`"right"`. CSS positions the dialog via `margin-inline-*` (auto-mirrors in RTL) and animates via `translateX`. Side positioning is in `templates/custom.css` under `dialog.tc-drawer[data-side=...]`.
- **ValidationSummary:** `forms.ValidationSummary` — accessible error summary with icon, error count, linked field errors, `role="alert"`.
- **Snapshot testing strategy (three tiers):**
  1. **HTML golden tests** (`utils/golden`) — fast, deterministic, the backbone. 320 golden files across all packages. Two normalizations: (a) CSS class tokens sorted alphabetically inside `class="..."`, (b) auto-generated EnsureID values (`tc-<prefix>-<16hex>`) replaced with `tc-<prefix>-NORMALIZED` so EnsureID-using components (Accordion, Tabs, Dropdown, Tooltip, Carousel, ContextMenu, Combobox, Nav) are safe for golden testing without explicit IDs. LCS-based diff with line numbers. Update with `-update` flag.
  2. **Substring assertions** (`utils.AssertContains`/`AssertNotContains`/`AssertContainsAll`) — lightweight checks for individual attributes/structure. Use for targeted invariant checks (e.g., "must contain `aria-label`"), not as a substitute for golden tests.
  3. **Visual regression** (`visualtest.AssertScreenshot`) — pixel-level PNG comparison in headless Chromium. Catches what string tests cannot: layout shifts, color regressions, RTL mirroring. Separate module. Run via `nix run .#visual`.
- **Table-driven golden tests:** Use `golden.AssertSnapshots(t, []golden.Snapshot{{name, html}, ...})` to batch multiple snapshots as parallel subtests. Eliminates `t.Run` + `golden.Assert` boilerplate. Pattern: `golden_sweep_test.go` files in each package cover all component variants.
- **Adding a new component's golden test:** Create a `TestGoldenSweepXxx` function in the package's `golden_sweep_test.go`, render with `utils.Render(t, Component(props))`, assert via `golden.AssertSnapshots`. Run `go test ./pkg/... -update` to generate golden files. **GOTCHA (go1.26.7, found 2026-10-01): `go test -update ./pkg/...` is BROKEN — the go command's own `-update` flag now consumes the following argument as its value, so the package pattern never resolves ("no Go files in <root>", `FAIL . [setup failed]`) and the run silently targets the root package. Always put `-update` AFTER the package list.** No need to pass explicit IDs — normalization handles EnsureID automatically.
- **Visual regression testing:** `visualtest.AssertScreenshot(t, name, component, opts...)` — renders a component in headless Chromium (chromedp) and diffs pixels against a committed PNG in `visualtest/testdata/`. Catches what HTML-string golden tests cannot: layout shifts, dark-mode color regressions, RTL mirroring. Supports `Dark`, `RTL`, `Viewport`, `MaxMismatch` (default 0.1%), and `-update`. Run via `nix run .#visual` (Nix provides Chromium; tests skip if no browser). Lives in a **separate Go module** (`visualtest/go.mod` with a local replace) so chromedp never pollutes the library's consumer dependency graph. See `docs/visual-testing.md`.
- **chromedp v0.20 generic-API migration (2026-10-08, visualtest on v0.20.1 + cdproto v0.157.9):** `Action[T] = func(ctx, *Target) (T, error)`; `chromedp.Run` takes ONE action returning T — void chains use `chromedp.Do(ctx, steps ...Action[Void])`; byte captures split into `Do(voids...)` + `png, err := chromedp.Run(ctx, chromedp.FullScreenshot(100))` (quality 100 = PNG, any other value = JPEG). `Evaluate[T](expr, opts...)` is typed — `Evaluate[Void]` never errors on undefined (fire-and-forget); in-package adapters `evalVoid(expr)` / `evalExprInto(expr, &dst)` / `evalInto(action, &dst)` replace the old out-param form. Selectors: plain strings mean Search (old BySearch default preserved); `chromedp.CSS(sel)`/`ID(sel)` are the typed forms, `NodeVisible` etc. stay bare option values. Raw CDP (emulation, input events, browser permissions) goes through `cdp.Call(ctx, t, Command, Params)` inside `chromedp.Func(func(ctx, t *chromedp.Target) error)`; browser-domain needs `chromedp.CallBrowser`. Navigation status: `RunResponse` instead of `ListenTarget` + `network.Enable`. `Events[E]` (iter.Seq2) replaces ListenTarget. **Migration gotchas:** (1) `gofmt -r` SILENTLY no-ops on qualified-name patterns with wildcards (`chromedp.Run(c, a1, a2)` never matches — verify each rule's first application); (2) gopls/LSP diagnostics stay stale across the migration (~300 phantom errors) — `go build`/`go vet` are ground truth; (3) the auto-commit daemon can split a verification binary from its templates (binary built 19:23, templates committed 19:26, CSS recompiled 19:28 → phantom golden diffs) — re-run after the tree settles before diagnosing; (4) the `go test -update` flag-order gotcha (line above) applies here too.
- **Accessibility gate (axe-core, default-fail — M05/F030 decided 2026-09-14):** `visualtest/axe_sweep_test.go` audits every live demo route with the vendored axe-core runtime as part of `nix run .#visual` + the CI Visual Regression job. Policy (`docs/testing/a11y-gate-policy.md`): default-FAIL on any critical/serious violation not in the `visualtest/testdata/axe_baseline.json` ledger (moderate/minor log only); ledger entries are documented a11y debt with justification, budgets preferred over `-1`, and entries are DELETED when they stop matching findings. The sweep proved itself on its first full read (2026-09-14): caught the Calendar MonthNav roleless `aria-label` arrows that all string/golden tests passed. New demo routes are audited automatically — fix forward, don't weaken the sweep. **The sweep's theme pin self-verifies (2026-09-17):** a pin that silently lost the race under machine load produced bogus `color-contrast` findings (dark `bg-blue-500` values reported on light-pinned routes); the pin now re-applies once and FAILS LOUDLY if the class still mismatches — never audit a silently-wrong render. Related prune rule: delete a ledger entry ONLY after a green re-read of the exact finding set (a 17:57 prune that dropped `recipes_*` while their dark-island findings still matched left the suite red).
- **AI vision review of goldens (2026-09-13):** `scripts/vision-review-goldens.sh` runs the vision-review-agent (`github:LarsArtmann/vision-review-agent`) as a first-pass QA over the flagged golden PNGs (TODO #80/#150/#162 set: overlays, datastar, eyebrow, scrollback, statcard, outline, progressbar, wire; `--all` for every PNG). Needs one provider API key (OPENAI/ANTHROPIC/GEMINI/OPENROUTER/XAI); writes `docs/reviews/vision-golden-review-<date>.md` with CLEAN/SUSPECT verdicts; a human confirms SUSPECT findings. `VISION_BIN` overrides the CLI invocation for local development (e.g. pointing at a checkout).
- **Error sub-templates:** 6 shared private sub-templates in `errorpage/shared.templ` (familyIcon, fixCard, causeList, contextTable, timestampFooter, familyBadge)
- HTMX retry: per-element `data-tc-retry` attribute (no shared counter)
- HTMX error handling: family-aware — when server returns structured JSON with `family` field, toast type is mapped. `ErrorHandlerConfig{JSON: true}` produces the JSON format that HTMX consumes.
- GlobalErrorHandling: configurable via `ErrorHandlingConfig` struct (MaxErrorHistory, MaxRetries, RetryDelayMS). Includes `tc-error-announcer` div with `aria-live="polite"` for screen reader announcements.

- Thread safety: `utils.Class()` uses `sync.Mutex` to protect tailwind-merge-go's shared LRU cache from concurrent access. Required even though the LRU has internal mutexes — they don't protect the full Merge() call sequence.
- CSP nonce test: `integration/csp_nonce_test.go` renders every inline-script component and asserts every `<script>` tag has `nonce=`. Prevents CSP regressions.
- `layout.Script(nonce, src, attrs)` / `layout.Stylesheet(href, attrs)` — CSP-safe external resource helpers that auto-inject nonce.
- `OverlayKind` typed enum (`OverlayModal`/`OverlayDrawer`) replaces untyped strings on overlay internals.
- Icons: 102 total (101 path icons + Spinner). `icons.IconPathData` exported for consumers needing raw SVG paths (icons-only adoption without Tailwind).
- **Animated Icons:** `icons.AnimatedIcon(name, class)` and `icons.AnimatedIconWithAnimation(name, anim, class)` render any icon with a hover-triggered CSS animation, inspired by [heroicons-animated.com](https://www.heroicons-animated.com/). Pure CSS (zero JavaScript), respects `prefers-reduced-motion`, triggers on both `:hover` and `:focus-within`. 11 animation presets (`AnimPulse`, `AnimBeat`, `AnimBounce`, `AnimWiggle`, `AnimSpin`, `AnimJump`, `AnimNod`, `AnimShake`, `AnimBlink`, `AnimWobble`, `AnimDraw`). Every icon has an explicit default animation via `DefaultAnimation(name)` — no silent `AnimPulse` fallback; aliases (ArrowPath, Bars3, MapPin, HandThumbUp) resolve to their canonical icon's animation; Spinner defaults to `AnimNone` (has its own built-in spin). Per-path animations: `AnimBlink` (Eye) targets `svg path:nth-child(N)` via CSS and requires 2-path icons; `AnimDraw` (Bolt) renders paths with `pathLength="1"` and animates `stroke-dashoffset` for a self-draw effect; `AnimWobble` (Beaker) combines `scale: 0.9` + rotation oscillation. CSS lives in `templates/custom.css` under `.tc-anim-*` classes. `AnimatedIcon` wraps the SVG in `<span class="tc-anim tc-anim-{type} inline-flex">`; `AnimNone` renders plain `Icon()` without a wrapper; `AnimDraw` renders via a specialized `drawIcon` template that adds `pathLength="1"` to each `<path>`.
- **Tailwind variant-prefix classes MUST be complete literals AND live on a sibling of the `.peer`.** Never dynamically concatenate variant prefixes (`"peer-checked:" + translateClass`) — Tailwind's content scanner cannot find the resulting token and the CSS is never generated. Store complete literals in lookup maps. SEPARATELY (found 2026-10-08, Toggle thumb): `peer-checked:` compiles to `:is(:where(.peer):checked ~ *)` — a SIBLING selector, so a peer-checked class on an element NESTED inside a sibling (the Toggle thumb span inside the track span) NEVER matches, even as a complete literal (the circle never slid; the track color still changed, masking it; all goldens had captured the broken state). Same failure class as Rating's documented nested-SVG trap. Fix pattern: put the variant on the sibling and reach the nested target with the child variant — `peer-checked:*:inset-s-N` on the track (probe-compiled to `sibling-of-checked-peer > *`; motion is logical `inset-inline-start`, not physical `translate-x`, so the slide mirrors in RTL). `forms.Toggle` follows both rules; `TestToggleEmitsCompletePeerCheckedClasses` bans the bare `peer-checked:translate-` form AND any `translate-x-` on the thumb.
- **`<dialog>` migration eliminated overlay JS complexity.** Modal and Drawer now use the native `<dialog>` element. Previously ~200 lines of JS per overlay instance handled focus trapping, Tab cycling, Escape, aria-hidden/inert toggling, focus save/restore, and animation class toggling. Now: `dialog.showModal()` / `dialog.close()` handles all of that natively. The JS (`overlayDialogJS` in `display/shared.go`) is ~15 lines: singleton guard + thin `tcOpen`/`tcClose` wrappers + per-instance IIFE for auto-open and click delegation. CSS `@starting-style` + `allow-discrete` replace the JS class toggling for animations.
- **`normalizeSelectOptions` returns a defensive copy.** Never mutate a caller's slice in a normalize function — Go slices share backing arrays, so in-place modification corrupts the caller's data across re-renders. Always `make` + `copy` first.
- **Combobox hidden input mirrors disabled state.** When `Disabled: true`, BOTH the visible text input and the hidden submission input must get `disabled` — otherwise the disabled field's value is still submitted (HTML spec violation).
- **Combobox `input` event clears hidden value.** When the user types without selecting an option, the hidden value must be cleared so a stale server-provided value isn't silently submitted.
- **Combobox Enter does NOT preventDefault unless an option is highlighted.** Unconditional `preventDefault()` on Enter blocks form submission when no option is active. Enter should fall through to let the form submit naturally.
- **Checkbox without ID renders `<span>` not `<label for="">`.** An empty `for=""` is invalid HTML and breaks label-input association. Guard like the Radio component.
- **Toast auto-generates ID via `EnsureID`** so `Duration > 0` always works (the auto-dismiss `setTimeout` references the toast by ID). `DefaultToastProps()` sets Duration: 5000 but previously omitted ID, silently disabling auto-dismiss.
- **ProgressBar clamps `aria-valuenow` to `[0, Total]`** matching the visual width clamp. Raw `props.Current` can be negative or exceed Total, violating the ARIA spec.
- **Dropdown RTL keys computed as variables** (`var nextKey = isRtl ? 'ArrowLeft' : 'ArrowRight'`), never inside string-literal comparisons. The Tabs component already does this correctly — Dropdown was fixed to match.
- **CopyButton calls `e.preventDefault()`** in the click handler so the `<a>` variant doesn't navigate away before the "Copied!" label swap fires.
- **Tabs `ensureTabIDs` + `resolveActiveTabID`**: auto-generate IDs for tabs that omit them (prevents `id="-tab"` invalid HTML + JS `querySelector('#')` crash), and default `ActiveTabID` to the first tab so exactly one tab has `tabindex="0"` (WAI-ARIA requirement).
- **Tooltip is pure CSS (no JS).** The `:hover` / `:focus-within` classes show/hide the tooltip. Consumers must set `aria-describedby` directly on the focusable trigger element — the wrapper `<div>`'s `aria-describedby` is no longer auto-propagated to inner focusable children by JS. Touch devices do not toggle on tap (tooltips are progressive enhancement). See ADR-0017 for the migration rationale.
- **Accordion uses native `<details>`/`<summary>`**: zero JavaScript, native keyboard support, built-in accessibility (implicit aria-expanded, role=group). Chevron rotation via CSS `details[open] [data-tc-chevron]` in `templates/custom.css`. The old JS toggle with grid-rows animation has been removed — `<details>` provides native open/close behavior.
- **LoadingButton hides default text via Tailwind arbitrary variant**: `[.htmx-request_&]:hidden` compiles to `.htmx-request .element { display: none }`. Never use fictional CSS classes like `htmx-hide-during-request` — it was never defined by HTMX or any CSS file, so the default text never hid during loading.
- **InlineLoadingOverlay uses `role="status"` not `aria-hidden="true"`**: HTMX indicators show/hide via CSS opacity, not DOM insertion. A static `aria-hidden="true"` is never toggled, so screen readers never announce the loading state. Use `role="status"` + `aria-live="polite"` instead.
- **HTMX retry counter: set and clear on the same element**: `data-tc-retry` is set on `event.detail.elt` (triggering element) but was cleared on `event.detail.target` (swap target) — different DOM nodes when `hx-target` points elsewhere. Always use `event.detail.elt` in both the set and clear paths.
- **ErrorPageProps.StatusCode overrides family-derived status**: The family-to-status-code map is too coarse (FamilyRejection → 400 for 400/403/404). Constructors that need a specific code set `StatusCode` explicitly; the handler checks `props.StatusCode` first, falling back to `FamilyStatusCode()` when unset (0).
- **ThemeToggle uses `querySelectorAll`**: `querySelector` only initializes the first toggle. Multiple `ThemeToggle` instances on a page need `querySelectorAll` for init + click handler must sync all instances' `aria-checked`.
- **localStorage wrapped in try/catch**: `setItem`/`getItem` throw `QuotaExceededError` in Safari private mode. ThemeScript and ThemeToggle both guard with try/catch.
- **ThemeScript before HTMX CDN scripts**: The FOUC-prevention script must run before the page paints. Placing it after synchronous CDN `<script>` tags delays first paint if the CDN is slow.
- **RadioGroup Required propagates to individual radios**: `aria-required` on `<fieldset>` is an incomplete substitute — browsers ignore it for constraint validation. Per HTML spec, `required` on any one radio in a group makes the group required.
- **FieldError has `role="alert"`**: bare `<p>` errors are invisible to aria-live. Add `role="alert"` so screen readers announce dynamic errors immediately. Guard against empty message to prevent rendering an empty red paragraph.
- **InputGroup both addons get `pointer-events-none`**: the right addon div was missing this class, intercepting clicks over the right ~40px of the input. Interactive addons (buttons) can override with `pointer-events-auto`.
- **ConfirmDelete `hx-confirm` is conditional**: render `hx-confirm` only when `Confirm != ""` — an empty `hx-confirm=""` shows a browser confirmation dialog with no text, confusing UX.
- **SwapOOB empty Selector omits colon**: `hx-swap-oob` format is `style:selector`. Empty selector was producing `outerHTML:` (trailing colon). HTMX resolves the element's own ID when no selector is given — omit the colon entirely.
- **Breadcrumb URL resolver uses `net/url.Parse`**: `strings.Contains(href, "://")` misses protocol-relative URLs (`//cdn.example.com`). Use `url.Parse` + `IsAbs()` + `strings.HasPrefix(href, "//")`.
- **Carousel uses CSS scroll-snap + keyboard navigation**: native touch/drag support via `snap-x snap-mandatory scroll-smooth` on the track. Slides use `snap-center`. JS simplified to `scrollBy`/`scrollTo` for prev/next/dot navigation + `scrollend` for dot sync (with scroll+debounce fallback). Replaced the old `translateX` + manual transform approach. The carousel region is focusable (`tabindex="0"`) and responds to ArrowLeft/ArrowRight (prev/next), Home (first), End (last). RTL-aware via `document.documentElement.getAttribute('dir')`. The region shows a visible `focus-visible:ring-2` outline so keyboard users see where focus landed.
- **ViewTransitions API**: `htmx.ViewTransitions(ViewTransitionsProps{Global: true})` enables native View Transitions for HTMX swaps via `htmx.config.globalViewTransitions = true` (HTMX 2.0 built-in). Renders default cross-fade CSS with `prefers-reduced-motion` support. Graceful degradation — browsers without View Transitions do instant swaps.
- **Modern browser capabilities**: see `docs/research/modern-browser-capabilities.md` for the comprehensive analysis of native APIs (`<dialog>`, Popover API, `@starting-style`, `<details>`, scroll-snap, View Transitions, `content-visibility`, `:has()`) and the phased migration roadmap. CSS foundation for these APIs is in `templates/custom.css`.
- **Modal/Drawer use native `<dialog>`**: `showModal()`/`close()` replace ~200 lines of custom focus-trap JS. Browser handles focus trap, Tab cycling, Escape, focus restore, top-layer, backdrop, inert. CSS `.tc-overlay`/`.tc-modal`/`.tc-drawer` classes handle animations via `@starting-style` + `allow-discrete`. JS wrappers `tcOpenOverlay(id)`/`tcCloseOverlay(id)` kept for HTMX compat. Backdrop click detection: `e.target === dialog` (the `::backdrop` pseudo-element registers as the dialog).
- **Dropdown/Popover/ContextMenu use native Popover API (ADR-0017)**: `popover="auto"` + declarative `popovertarget` on the trigger button replaces the old show/hide/state singleton JS. Native light-dismiss (click-outside + Escape), top-layer rendering, focus restore. **Top-layer positioning:** the UA stylesheet forces `position: fixed; inset: 0` on `[popover]`, detaching the panel from its trigger's DOM subtree, so CSS classes like `top-full` resolve against the viewport, not the trigger. A shared singleton `popoverPositionJS` (in `display/shared.go`) reads `getBoundingClientRect()` on `toggle` open and sets `style.left/top` with viewport clamping. Mirrors the proven ContextMenu cursor-positioning pattern. `Dropdown` and `ContextMenu` share a single `menuKeyboardNavScriptComponent` (in `display/shared.go`, singleton `tcMenuKeyNavAttached`) for WAI-ARIA menu keyboard nav: ArrowUp/Down (with RTL-aware Left/Right), Home, End, PageUp/PageDown, first-menuitem focus on `toggle` open, skipping both `[disabled]` and `[aria-disabled="true"]` items. Enter/Space activation is intentionally left to native browser behavior so HTMX-powered links/buttons work correctly — never use `window.location.href` in a custom handler (regression guard: `TestDropdownKeyboardEnhancements` asserts its absence). `ContextMenu` is fully keyboard-operable: Shift+F10 and the dedicated ContextMenu key open it (positioned at the trigger via `getBoundingClientRect()`), then the shared menu nav takes over; the `contextmenu` mouse event still positions at the cursor. `Tooltip` uses pure CSS for show/hide and a small singleton (`tooltipAriaJS`) to propagate `aria-describedby` to the focusable trigger. Escape dismisses an active tooltip via `data-tc-tooltip-dismissed` attribute + CSS rule (keeps focus on trigger, preserving tab position). Hover or re-focus clears the dismissed state. `[popover]::backdrop { background-color: transparent; }` in `templates/custom.css` ensures popovers don't dim the page (menus aren't modals).
- **Stylable Select (`appearance: base-select`)**: `SelectProps.Stylable: true` opts into the customizable `<select>` API. Emits `<button><selectedcontent></selectedcontent></button>` inside the select. CSS `.tc-select` in `templates/custom.css` styles button, picker (`::picker(select)`), options, arrow (`::picker-icon`), checkmark. Progressive enhancement — non-supporting browsers (Firefox, iOS Safari) ignore the structure and render native `<select>`.
- **Textarea AutoGrow**: `TextareaProps.AutoGrow` (default `true`) uses CSS `field-sizing: content` via `.tc-auto-grow` class. No JavaScript. `field-sizing` is Baseline 2024.
- **EnterKeyHint (unified API)**: Both `InputProps.EnterKeyHint` and `TextareaProps.EnterKeyHint` use the same typed `EnterKeyHintType` enum. Constants: `EnterKeyHintSend`, `EnterKeyHintDone`, `EnterKeyHintGo`, `EnterKeyHintNext`, `EnterKeyHintPrevious`, `EnterKeyHintSearch`, `EnterKeyHintEnter`. `EnterKeyHintTypeIsValid` included. Input also auto-derives a smart default from `InputType` (email→next, search→search, etc.) via `enterKeyHintValue()`; explicit `EnterKeyHint` overrides the auto-derived value.
- **Input search semantic landmark**: `Input` with `Type: InputSearch` auto-wraps in `<search>` element (Baseline 2023). Screen readers announce it as a search landmark. No API change — auto-detected from the InputType.
- **Form hx-validate**: `FormProps.Validate: true` emits `hx-validate="true"` for HTML5 constraint validation before HTMX submit. Pair with native `required`, `pattern`, `type="email"` etc. for client-side validation.
- **Image responsive delivery**: `ImageProps.SrcSet` and `Sizes` are typed string fields — no more `Attrs` workaround. Example: `SrcSet: "/img-480w.jpg 480w, /img-800w.jpg 800w", Sizes: "(max-width: 600px) 480px, 800px"`.
- **Table content-visibility**: `TableProps.LazyRows: true` applies `content-visibility: auto` to body rows via `.tc-content-auto` class (48px intrinsic height). When `CellPadding: TableCellPaddingCompact`, uses `.tc-content-auto-compact` (40px intrinsic height) to avoid scrollbar jitter. Browser skips rendering off-screen rows. Recommended for tables with 100+ rows.
- **MobileMenu keyboard support**: Escape closes the menu and returns focus to the toggle button. Opening moves focus to the first focusable child. Shared `tcMobileMenuSet(menu, btn, open)` helper handles visibility, icon swap, `aria-expanded`, and focus management for both click and keyboard paths.
- **Global accent-color CSS**: `templates/custom.css` sets `accent-color: blue-600` (light) / `blue-400` (dark) on checkboxes, radios, range inputs, and progress bars. Consumers override via `@theme { --color-blue-600: #custom; }`. No Go code changes needed — same theming model as all other components.

## Demo Infrastructure

- **CSS artifact inventory (audited 2026-09-13; guarded by `utils.TestCompiledCSSInventory`).** Every CSS file is either a hand-written SOURCE or a compiled ARTIFACT. Sources (10): `templates/app.css` (consumer entry), `templates/custom.css` (`.tc-*` classes, single source of truth), `templates/templ-components-theme.css` (ADR-0008 semantic tokens), `templates/presets/{default,minimal,glass,emerald}.css` (theme presets, consumer imports the SOURCE), root `templ-components-theme.css` (README-linked `@theme`/dark-mode example — a DIFFERENT file from the templates one despite the name), `examples/demo/demo.css`, `website/src/styles/{global,starlight}.css`, `cmd/tc/_sources/starter/{app,custom,templ-components-theme}.css` (the starter is a byte-mirror of templates/ — TestStarterCSSMatchesTemplates; tc init scaffolds all three — 2026-10-06 correction: the earlier "theme starter copy is a zombie" call was a misdiagnosis, the import needs the file). Compiled artifacts (exactly 3, all with real consumers): `examples/demo/static/app.css` (go:embed'ed, served by the demo), `templates/styles.css` + `templates/templ-components-theme.out.css` (pre-built consumer artifacts refreshed by `scripts/release.sh`). Ten dead `.out.css` artifacts (preset/starter/demo.out/global.out/root theme.out — committed for a preset-scaffolder command (`tc new`) that never shipped — the shipped commands are `tc init`/`tc add`, plus byte-identical duplicates) were deleted 2026-09-13; the guard then caught the daemon resurrecting six of them within hours (`504856b8` after `43f1522f`), so `.gitignore` now ignores `*.out.css` repo-wide except the tracked one, and the guard asserts the GIT-TRACKED set (`git ls-files`), reporting untracked worktree litter informationally — daemon tailwind-build cycles can no longer re-stage zombies or false-fail the guard. If a tracked stray ever appears, delete it and fix BuildFlow. Do not re-add compiled artifacts without an in-repo consumer or a release.sh compile line.
- **Demo CSS**: `examples/demo/demo.css` compiles Tailwind CSS scanning ALL `.templ` files in the repo (`@source "../../**/*.templ"`). Path is relative to the CSS file location (`examples/demo/`), so `../../` reaches the repo root. The compiled CSS is embedded via `//go:embed static/app.css` and served at `/css/app.css`.
- **@source path gotcha**: Tailwind v4's `@source` directive resolves relative to the CSS file, not the CWD. Using `@source "./**/*.templ"` from `examples/demo/demo.css` only scans `examples/demo/*.templ` — missing ALL component classes from `display/`, `forms/`, `feedback/`, etc. Must use `@source "../../**/*.templ"` to scan the entire repo.
- **Custom CSS**: Component-specific CSS (dialog animations, stylable select, auto-grow textarea, scroll-snap, accordion chevron, accent-color, squircle corners via `.tc-squircle`) lives in `templates/custom.css`. Both `templates/app.css` (consumer template) and `examples/demo/demo.css` (demo) import it via `@import "./custom.css"` / `@import "../../templates/custom.css"`. Single source of truth.
- **Dockerfile 3-stage pipeline**: CSS (Node 22, compiles Tailwind) → Go binary (templ generate + go build, overwrites committed CSS with fresh compile from Stage 1) → Distroless runtime. CSS is always freshly compiled during Docker build — the committed `static/app.css` is never stale because it's overwritten. `.dockerignore` excludes `.git/`, `website/`, `docs/` from Docker context (~653MB → ~15MB).
- **Demo endpoints**: `/health` returns `{"status":"ok"}` for Cloud Run health checks. `/css/app.css` serves embedded CSS with `Cache-Control: public, max-age=31536000, immutable`. Mock HTMX endpoints under `/api/*` serve the interactive demo components.
- **Demo is a MULTI-PAGE APP (2026-10-01) served at `https://templcomponents.lars.software/demo`.** One page per package behind a shared shell that dogfoods `layout.AppShell` + `navigation.SidebarNav` + `MobileMenu` + `display.PageHeader` (`examples/demo/shell.templ`). `examples/demo/pages.go` is the SINGLE SOURCE OF TRUTH: adding a page = one `demoPageMeta` entry (it drives the routes in `newMux`, the sidebar items, the home-page cards, the mobile menu, AND the prerender page list — `TestPrerenderMatchesLiveServer` derives its route table from it). The old single-page showcase (13 stacked sections, ~29k px) is gone; `demoSection` blocks now live on their own pages. **Base-path dual-mount:** every URL EMITTED by demo templates goes through `demoURL(path)` (`basepath.go`, canonical prefix `/demo`), while `withBasePath` rewrites incoming `/demo/...` requests back to the root-relative mux — routes answer at BOTH `/display` and `/demo/display`, so the raw run.app origin, the visualtest harness, and the Firebase proxy all hit the same handlers. Bare `/demo` serves home directly (NO redirect — Firebase's trailingSlash normalization could loop a redirect). Recipe screens (`/recipes/*`) and error routes (`/errors/*`) keep standalone `layout.Base` shells on purpose. **Firebase integration:** `website/firebase.json` rewrites `/demo/**` + `/demo` to the `templcomponents-demo` Cloud Run service (us-central1); Cloud Run receives the ORIGINAL `/demo/...` path (no prefix stripping at the edge). **Demo CSP:** `withSecurityHeaders` stamps a nonce-based CSP on every response (jsDelivr for the ECharts/Datastar SDK scripts, Google Fonts, ui-avatars.com, `style-src 'unsafe-inline'` because library components emit `style=` attributes) — the SAME value is pinned as a `/demo/**` header override in firebase.json (later header blocks win per key; if Firebase also applied the site-wide CSP to proxied responses, the browser would intersect the two, so the override keeps them equal). Demo-wide nonce constant: `demoNonceConst` ("demo-nonce"). **Nonce-passing convention (2026-10-01, found via a live CSP outage):** `scriptComponent` blindly renders `nonce="<prop>"` — an empty prop becomes `nonce=""`, which the demo CSP REJECTS, silently killing that component's JS. The MPA rewrite dropped the explicit `demoNonceConst` pass at 13 call sites and shipped every CopyButton/Kanban/Tooltip/Popover/menu-nav/Image-fallback/DirtyGuard/GEH/Alert-dismiss script DEAD on the live site for hours. Rule: EVERY nonce-consuming component built in demo content gets `BaseProps: utils.BaseProps{Nonce: demoNonceConst}` (nested — promoted fields are not literal-settable). The library's `integration/csp_nonce_test.go` only asserts the attribute is present (empty passes!); a demo-level zero-empty-nonce page sweep is the real guard. **SSE does NOT stream through the Hosting rewrite (verified live 2026-10-01):** Firebase Hosting buffers the entire response of a rewrite (Firebase team confirmation + production reports; `X-Accel-Buffering: no`, which the demo's SSE handler already emits, is ignored) — the raw run.app URL streams `datastar-patch-elements` at ~2.2s while `/demo/api/datastar/stream` delivers nothing. Consequence: the Datastar page's LiveRegion hangs on the canonical URL until the SSE route bypasses Hosting (direct Cloud Run domain, or App Hosting). HTMX request/response flows (incl. PolledRegion polling) are unaffected. **Datastar runtime loading + 'unsafe-eval' (2026-10-03, found by the busy-card e2e):** only `/datastar` loaded `datastar.SDKScript` — `/wire` and `/kanban` rendered `data-on:*` wiring as INERT MARKUP (every Datastar button dead on the live demo; string tests and HTTP-contract tests cannot see it). Fix: `demoPageMeta.NeedsDatastar` (`pages.go`) loads SDKScript in the shared shell head (`shell.templ demoHead`) for pages that declare it; string pins: `TestWirePageLoadsDatastarRuntime`. SEPARATELY, the demo CSP lacked `'unsafe-eval'` in script-src — the pinned Datastar runtime compiles action expressions via string eval (`GenerateExpression` → eval, documented in docs/datastar-runtime-facts.md), so every fetch action died with EvalError even with the runtime loaded; the trusted-vs-synthetic click discrepancy in chromedp was the visible symptom. Fix: `'unsafe-eval'` added to `demoCSP` (`basepath.go`) + the firebase.json `/demo/**` override (keep the two equal). Browser proof: `TestDemoWireBusyCardBothTransports` (both dialects, real Chromium).
- **Visual demo inspection**: `nix run .#shots` (`visualtest/tools/shots`) captures full-page light+dark screenshots of every demo route to a directory for manual review. It starts a fresh Chromium PER PAGE on purpose: a long-lived shared chromedp browser degrades across very tall full-page captures and can hang for minutes mid-run. The demo binary embeds `static/app.css` via `go:embed` — after ANY `templates/custom.css` change, recompile the CSS AND rebuild/restart the binary, or captures (and the demo) silently serve stale styles.
- **Brand imagery generation (2026-10-01): `visualtest/tools/ogshot` is the sanctioned brand-card generator** (self-contained HTML card + dist webfonts, evergreen text by design — "Derived counts are avoided on purpose"). **`website/public/og/home.png` was regenerated ogshot-style 2026-10-09** (the Astro-era baked "94 components" text is gone): the evergreen sales-card composition now serves BOTH the landing OG image and the README hero banner (`<img>` right under the tagline) — one asset, two consumers; regenerate on brand changes only. The templ docs banner (a-h/templ PR #1447, `docs/static/img/ecosystem/templ-components.png`) was generated by a throwaway ogshot clone at 1200×500 @2x (`EmulateViewport` + `chromedp.EmulateScale(2)`), evergreen text, verified by tesseract OCR. GOTCHA: `chromedp.FullScreenshot(res, quality)` only emits PNG when `quality == 100` — any other value (ogshot's 95 included) silently switches the capture to JPEG.
- **Route goldens render just BELOW the `xl:` breakpoint (found 2026-10-08).** `ViewportDesktop` is 1280×800, but headless Chromium's scrollbar shrinks the CSS viewport to ~1265px — `xl:`-gated classes NEVER apply in route goldens. The kanban demo's old `xl:grid-cols-2` (side-by-side transport boards, the user-visible bug) was invisible to the golden suite: re-baselining after removing it produced byte-identical captures. Any layout change gated on `xl:`/`2xl:` needs a custom-viewport probe (throwaway visualtest test: `newTab` + `EmulateViewport(1920, 1080)` + `FullScreenshot(100)`, then delete) before you conclude "no pixel change". Related sticky-footer fact: the demo footer MUST ride the AppShell `Footer` slot (mt-auto in the content column) — nesting it in the Content slot leaves it mid-screen on short pages; AppShell is a `flex flex-col min-h-dvh` shell with a `flex-1` content column at every breakpoint so the slot pins at mobile too (grid only above the hamburger breakpoint, where flex properties are inert on grid items).

## CI & Tooling Gotchas

- **HTML validation gate (M17, 2026-09-13).** `scripts/check-html-valid.sh` validates all goldens with the W3C Nu Html Checker — local: `nix shell nixpkgs#html5validator -c scripts/check-html-valid.sh`; CI: `html-validation` job in ci.yaml downloads vnu.jar (VNU_JAR env; the script supports both invocation paths because html5validator 0.4.2's `--ignore` is SUBSTRING matching, not regex — filtering happens in the script). 14 documented ignore classes (16 as of 2026-10-01: + `Element style not allowed as child of body`, + vnu's body-style selector-scope rule vs `::view-transition-*` pseudos, which are not DOM nodes and cannot "match before the parent" — fixed forward where real, ignored where the checker disagrees with the spec) cover vnu snapshot staleness (Popover API, `<search>`, customizable `<select>`, `fetchpriority`, `enterkeyhint`, CSS Color 4 rgb, `@view-transition`) and the htmx/Datastar attribute dialects. First run found two real bugs (Form `action=""`, Toggle div-in-label → spans). When a nixpkgs vnu update lands, prune the ignore list. **2026-09-14 hardening:** vnu's message quoting changed (straight `"` → curly `“”`) and CI downloads the jar at RUNTIME while local html5validator bundles an older checker — ignore regexes now match BOTH quote styles (`["“]…["”]`), one list serves both snapshots. The newer vnu also added two real rules, fixed forward in components (not ignored): `aria-expanded` is PROHIBITED next to `popovertarget` (the Popover API exposes expansion state natively — Dropdown/Popover triggers dropped it), and `aria-label` on roleless generic elements (span/div) is invalid (KanbanBoard count moved to the `<ul>`, Scrollback labeled mode got `role="log"`, Carousel track got `role="group"`, and the v1.20.0 Datastar PolledRegion custom-label golden — masked by the toolchain red until 2026-10-06 — got `role="region"`). **2026-10-06 phrasing drift:** the same vnu update reports the body-style view-transition class as `Style rule … not allowed outside an @scope rule in a style element in body` (+ matching `@keyframes` wording); the ignore class now matches BOTH phrasings.
- **`.gitignore`'s generic `build/` rule once swallowed a Go SOURCE package (found 2026-09-14).** `website/internal/build/` (CSP/link/search site builders) sat UNTRACKED for days — committed `main.go` imported it, so the Website workflow failed with "no required module provides package" while local builds passed (untracked files compile fine locally). A blanket `build/` gitignore rule is fine for JS output but MUST carry the `!website/internal/build/` negation (now in .gitignore). Symptom: CI fails on a package your tree has; `git status` shows nothing — check `git status --ignored`.
- **Sub-module go.mod replace directives vanish at release.** The release script strips replaces for the tagged commit and re-adds them after (step 10); a daemon race during the v1.17.0 cut left all 5 dependent sub-modules (icons, errorpage, charts/echarts, htmx, datastar) WITHOUT their replace blocks — `go test` per-module then fails with "missing go.sum entry". Fix: `go mod edit -replace github.com/larsartmann/templ-components/utils=../utils` per dependency (charts/echarts needs `../../utils` — it's nested one level deeper!), then `go mod tidy` per module. **Machine-guarded since 2026-09-14: `scripts/check-replace-directives.sh` pins the exact replace set per module (root self+6 at `./`, utils-leaf none, layer-1 utils, errorpage utils+icons, charts/echarts `../../utils`, visualtest/website root+6 at `../`) and runs in pre-commit (Guard 5b, before BuildFlow) + CI — a vanished re-add now fails in <50 ms instead of surfacing as mystery lint breakage. `TestPreCommitHookInstallsGuard` asserts the wiring. GOTCHA found 2026-09-17: the guard existed only in the dead `.git/hooks` copy, NOT in the tracked, ACTIVE `.githooks/pre-commit` — the wiring test now asserts the tracked hook directly, so a guard that exists only where hooksPath points AWAY from fails the test.**
- **`cmd/tc/_sources` is a SELF-HEALING bidirectional mirror (2026-09-22).** The pre-commit guard (`scripts/check-tc-sources-sync.sh`, Guard 8) no longer just detects drift: it mirrors in BOTH directions (drifted copies re-copied, newly added components embedded, orphans whose library twin was deleted removed), STAGES the fixes, and lets the commit proceed — if a commit suddenly contains `cmd/tc/_sources/**` changes you did not hand-edit, that is the guard syncing the mirror, and the `synced N file(s)` line names them. Direction 2 exists because newly added components are invisible to a one-way guard: the 2026-09-22 pass found 22 never-embedded files (kanban, charts, eyebrow, scrollback, filter_input, dirty_guard, auth_layout + nine `*_types.go`) that `tc add` silently rejected. Go-side parity: `TestSourcesMatchPackageFiles` (direction 1) + `TestSourcesShipEveryMirrorableFile` (direction 2) — keep `MIRRORED_PKGS` in the script and `mirroredPackages` in `cmd/tc/main_test.go` in sync when adding a package (charts/ and utils/ are intentionally unmirrored). **Generated-stray ban (2026-10-10 war, TODO #401 — upstream FIXED same-day):** BuildFlow's `templ-generate` step regenerated the mirror's `.templ` copies IN PLACE (its ownership walk had no `_`-prefix skip, so the root go.mod "owned" `cmd/tc/_sources/**/*.templ` — the only actor bypassing templ's own `internal/skipdir`, which skips `_`-dirs), and the daemon committed the resulting `*_templ.go` strays with mirror-path FileNames — three add/remove war cycles in one day (c4fde801 added → 51d1694e removed → 990ddde0 re-added 112 files), breaking every `cmd/tc` test (`go:embed all:_sources` embeds the strays EVEN when gitignored). BuildFlow `ShouldSkipDir` now prunes `_`-prefixed dirs (BuildFlow GOTCHAS #236) — requires the REINSTALLED binary; a stale one keeps regenerating the strays and the guard cleans them at the next commit. Triple local defense (belt-and-braces, keep all three): `.gitignore` `cmd/tc/_sources/**/*_templ.go` (stops daemon staging), guard Direction-1 GENERATED-STRAY rule (`--fix` removes; self-test scenario 8), `cmd/tc.TestSourcesMirrorExcludesGenerated` (CI gate). NEVER re-copy package `*_templ.go` into the mirror to "fix" the drift test — generated files ship NOWHERE; consumers run `templ generate` after `tc add`.
- **Never trust a piped/tee'd CLI capture whose final summary line is missing (2026-09-22 lesson).** An `art-dupl ... | tee file` capture silently truncated at 20 of 39 clone groups (no `Found total` line) — a whole classification was built on half the data, and the user's contradicting number was dismissed before a re-run caught it. Rule: a report is only "read" when its final summary line is present; otherwise re-run before concluding anything. (Upstream truncation bug tracked as TODO #292.)
- **Generator/lint drift guards went repo-wide (2026-09-17, M01).** `scripts/check-templ-sync.sh` + `utils.TestTemplGeneratedInSync` now walk EVERY module (incl. `website/`, `examples/demo/`) and check import equality in BOTH directions (source ⊆ generated AND generated ⊆ source, excluding `github.com/a-h/templ*` runtime imports); the 16:28 `base_templ.go` flip class now fails in <2s at commit time. Shell gotcha learned here: defining a bash function AFTER its call site silently yields empty output (false-green guard) — keep helpers before use. `scripts/check-lint-modules.sh` (pre-commit Guard 7 + CI Lint job + ci-repro/pre-commit.sh) pins that `ci.yaml`, `ci-repro.sh`, and `pre-commit.sh` lint the SAME module + root-package sets — the golangci-lint module list is hand-copied in 3 files (no go.work support), and the 2026-09-17 lint-lane drift passed locally 3 runs for exactly this reason. The CI `golangci-lint` step now lints ALL modules with a PASS/FAIL summary instead of `set -e` stopping at the first failure. `go test` caching does NOT track files read via `os.ReadFile` — when proving a file-reading guard fires/restores, ALWAYS pass `-count=1` (cached "ok" after an edit means the test never re-ran).
- **pnpm 11 build-script approval is load-bearing in the demo Dockerfile.** pnpm 11 hard-fails (`ERR_PNPM_IGNORED_BUILDS`) any install whose dependency ships a build script that was not explicitly approved. Approvals live in `pnpm-workspace.yaml` under `allowBuilds: <pkg>: true`; the site repo has no pnpm files left since the Astro removal (2026-09-13) — the demo Dockerfile CSS stage writes them inline (`@parcel/watcher`, via `printf` before `pnpm add`). `pnpm init` auto-writes `devEngines.packageManager: "^11.x"`, so pnpm self-resolves to the latest 11.x at run time. `pnpm dlx` inherits the same policy.
- **Never `pnpm add -g` on GitHub runners.** It fails preflight ("configured global bin directory ... is not in PATH") because runners do not set `PNPM_HOME` and corepack does not either (verified by container replication on node:24 + corepack pnpm@11.20.0). Use `npm install -g <cli>` for one-off global tools — the deploy job does this for firebase-tools. npm global installs also do NOT resolve their own peer deps or the CWD's `node_modules` — the 2026-09-17 website.yml fix needed `npm install --no-save tailwindcss @tailwindcss/cli` + `PATH="$PWD/node_modules/.bin:$PATH"` (a bare `npm i -g @tailwindcss/cli` fails twice over; proven locally with a real node before pushing).
- **Local `pnpm` fails with "No such built-in module: node:sqlite / Bun v1.3.13" when `~/.local/bin/node` is a bun shim.** pnpm 11 needs real node for its subprocesses; prepend a real node to PATH (e.g. the nix nodejs-slim bin dir) and `pnpm install --frozen-lockfile` passes in `website/` (validated 2026-09-02 — also proves the lockfile is in sync; no manifest/lockfile splits remain post-`423ea1b`). Durable fix: remove the bun shim.
- **Docker builder + `replace` directives:** root `go.mod` replaces all 6 sub-modules with local paths, so `go mod download` needs every sub-module's `go.mod` copied into the stage BEFORE it runs (see `examples/demo/Dockerfile`). Copying only root manifests fails with `reading charts/echarts/go.mod: no such file or directory`.
- **Visual tests need the pure fontconfig pin.** `makeFontsConf` is impure by design (includes `/etc/fonts/conf.d`, `/usr/share/fonts`, profile fonts) — never use it for cross-machine determinism. The `#visual` flake app uses a hand-written `fonts.conf` (`pkgs.writeText`) with ONLY `<dir>` entries for `pkgs.inter` + `pkgs.dejavu_fonts` and a tmp cachedir. If goldens flake: `rm -rf /tmp/tc-visualtest-fontconfig-cache` (the cache goes stale) and read the fc-match diagnostics the app echoes at startup. Regenerate goldens ONLY via `nix run .#visual -- -update`: a bare `go test -update` inside `visualtest/` silently SKIPS without the nix browser env — a sub-second `ok` is "skipped", not "passing" (burned 2026-09-17).
- **Load-sensitive visual tests flake on a busy shared machine (2026-09-23).** The suite's JS-timing class — `TestWaitAnimationsSettled`'s elapsed band, the site-route scroll-reveal captures (sections frozen mid-reveal → ~100% pixel mismatch), and poll-less e2e assertions — fails when machine load (other tenants on this 32-core box) starves Chromium's animation/IO pipeline. Signature: light AND dark site goldens fail at ~100% while demo route goldens pass. Remedies: rerun via `nix run .#visual -- -parallel 4` (caps concurrent tabs; wrapper forwards go-test flags), or wait for load < ~40. Never `-update` goldens because of this class — the committed captures are correct; the render was interrupted. A bare `go test` in visualtest/ SKIPS (no browser env) — "ok 0.024s" = skipped, not green.
- **Route goldens MUST pin the theme — unpinned "light" captures silently render DARK on some Chromium defaults (fixed 2026-09-14).** `route_golden_test.go` now sets `localStorage.theme` + reloads before every capture; before that, the committed `routes/*_light.png` goldens were actually DARK pages (generated on a dark-defaulting browser) and every light-defaulting environment — including CI — failed them at ~99% pixel mismatch while dark passed. Symptom signature: light goldens fail ~100%, dark pass → theme, not fonts (fonts pinned ⇒ dark would fail too).
- **upload-artifact v4 hides dotfiles by default.** Visual-regression failure screenshots live under `testdata/.fail/` — without `include-hidden-files: true` the artifact uploads empty and the failure evidence is lost.
- **BuildFlow `eslint-fix` / `nix-build` are UNSKIPPED.** `eslint-fix` (unskipped 2026-10-07): BuildFlow now auto-defers eslint when the repo has no eslint config, which is by design here. `nix-build` (unskipped 2026-10-08): its blocker was the treefmt `goimports` formatter resolving `go` via GOTOOLCHAIN=auto and trying to DOWNLOAD go1.27.0 inside the network-free check sandbox — flake.nix now wraps it in a `goimports-offline` shell wrapper (goToolchain first on PATH + `GOTOOLCHAIN=local` + `GOPROXY=off`, the cqrs-htmx pattern) and `checks.x86_64-linux.format` is green (`buildflow -s nix-build`: 1 success, 2 checks on x86_64-linux). GOTCHA for any future treefmt formatter that shells out to `go`: it MUST go through the offline wrapper or the step hard-fails again. The flake defines no `packages.*.default` — the step builds the checks, which is the intended target.
- **BuildFlow preflight `workspace/pseudo-version-hygiene` is a KNOWN FALSE POSITIVE here (first surfaced 2026-10-08).** The gate wants every intra-repo require that carries a `replace` at the zero pseudo-version (`v0.0.0-00010101000000-000000000000`), but this repo deliberately pins sibling requires to the CURRENT RELEASE VERSION (tagging policy 2026-09-25: zero-commit placeholders broke v1.20.0, issue #27); the daemon's `go mod tidy` refreshed them to v1.20.1 after that release and that is CORRECT. The preflight prints FAIL but is advisory — runs continue (the 2026-10-08 `nix-build` verification passed 1/1 with it present). Do NOT "fix" go.mod to zero pseudo-versions.
- **Never patch Go/test code via python heredocs.** A 2026-09-07 session logged ~5 self-inflicted failures from escaping: backslash-n sequences becoming literal newlines inside Go strings, `\(` escape warnings, dropped match tails (a splice that forgot the suffix), and even a self-mangled 101k-line file. The `edit`/`multiedit` tools handle Go strings, backticks, and escapes correctly and show diffs — use them for ALL code edits; reserve shell/python one-liners for docs tables and mechanical count updates (and even then, verify with `git diff`). This very bullet was mangled by a heredoc on first insert and repaired with `edit`. Sibling tool-misuse trap (hit 3+ sessions): `rg -rn PATTERN` is NOT 'recursive + line numbers' — `-r` is `--replace`, silently mangling every match; line numbers are just `-n`, and `-R` is the recursive flag `rg` doesn't need by default.
- **Daemon commits can regress same-day fixes.** During the v1.9.0 cut, daemon auto-commits prettier-un-minified `examples/demo/static/app.css` (+4780 lines → CSS Freshness CI failure) and flipped `website/package.json` typescript back to `^7.0.2` (astro check crashes on TS 7 — needs 6.x until `astro check` supports the native compiler). After any daemon commit lands, re-check: `nix run .#css` byte-stability and CI status (the website typescript-pin check is obsolete since the 2026-09-13 Astro removal — no package.json exists). The daemon also pushes master (and once, the release tags) without being asked — always `git fetch` before assuming local-only state. **Binary-golden blind spot (TODO #364c):** the daemon's snapshot commits are text-diff-driven and do NOT pick up PNG churn — commit visual-golden PNG changes manually or they silently never land.
- **`encoding/json/v2` does NOT sort map keys — v1 did (found 2026-09-14).** A daemon commit flipped the GENERATED `website/internal/pages/base_templ.go` import to `encoding/json/v2` while its `base.templ` source still said v1; v2 marshals `map[string]any` in (randomized) map iteration order, so the site's JSON-LD `<script>` became non-deterministic and the pages golden failed on key ORDER alone. Two rules: (1) `templ generate` copies imports from the `.templ` source — a generated file whose import differs from source is DRIFT; regenerate from repo root with the pinned binary; (2) deterministic JSON from maps under json/v2 requires sorting the keys yourself (or use a struct).
- **Compiled binaries must never be tracked.** `visualtest/shots` (10MB, built by `nix run .#shots`) sat in git for months until go-structure-linter flagged it; binaries are gitignored — they exist only on disk and are rebuildable from source.
- **Go directives: workspace-wide LOCKSTEP, currently bare `go 1.27` in go.work + all 9 modules (2026-10-05 sweep).** Keep every directive the SAME spelling — the toolchain orders `1.26` below `1.26.0`, so mixed spellings kill workspace builds ("module X requires go >= 1.26.0") and `go mod tidy -diff` can demand the `.0` form. Bump go.work + all modules + the `nixpkgs-go` pin + the golangci-lint pin in ONE commit — **and CI's `go-version` + the demo Dockerfile's `golang:` image (the Dockerfile was missed in the 2026-10-05 floor move; the Website deploy job's demo build failed `go mod download` with "requires go >= 1.27 (running go 1.26.9; GOTOOLCHAIN=local)" until fixed 2026-10-08 — every `FROM golang:` moves with the floor too)**. Guards: `utils.TestGoDirectiveSkew` (module ≤ go.work; SKIPS on CI checkouts — no go.work there), `utils.TestGoWorkDirectiveMatchesRootGoMod`, `utils.TestGoDirectivesAlignAcrossWorkspace`. **The daemon bumps directives and BuildFlow's auto-configure tools re-normalize spelling MID-HOOK — the skew guards above are the contract, not the skip list: `go-structure-linter` (re-enabled with the deliberate 2026-10-05 lockstep bump) and `go-version-auto-configure` (unskipped 2026-10-07 via `respect_patch_floor: true` in `.buildflow.yml` `tool_options`) are NOT skipped anymore, while `go-auto-upgrade` + `go-mod-update` stay skipped (templ v0.3.1070 pin, TODO #335).** Incident history (2026-09-17 skew war + auto-repair loop, 2026-10-03 `.0` canon, 2026-10-05 floor move): `docs/agent-context-history.md#go-directives`.
- **CI red-cascade evening (2026-10-14): three compounding failures, one shared blind spot.** (1) A stale handover claimed the Pareto plan file needed committing; the daemon had already committed AND pushed it — the session's first act was re-deriving ground truth instead of trusting the summary. Rule: open EVERY session with `git fetch; git status -sb; git log --oneline -5; gh run list --limit 5` before acting on any handover claim. (2) The unblock work (FileName drift gate, MetaRefresh goldens as head documents, website golangci-lint pin to v2.14.0, class inventory same-edit, actionlint SC2016/SC2086) exposed that LOCAL actionlint silently skips its embedded shellcheck pass when no shellcheck binary is on PATH — CI-parity check: `nix shell nixpkgs#actionlint nixpkgs#shellcheck -c actionlint`. The two vnu snapshots (nixpkgs html5validator vs CI's runtime-downloaded vnu.jar) disagree in BOTH directions: local caught a real `;url=` MetaRefresh separator that CI's checker never flags; local-only flagged a dynamic `aria-controls` the CI checker does not emit (documented ignore #18). (3) Hours later a CONCURRENT session's errorpage search button added three utility classes (`my-auto`, `ps-4`, `pe-14`); the demo CSS `@source`-scans every `.templ` file, so `examples/demo/static/app.css` went stale — and BOTH sessions' pre-push rituals ran `ci-repro.sh --lint --website` WITHOUT `--css`, the one lane that checks that invariant, so CI's always-on CSS Freshness job was the only gate watching it (run 38636586906 red; the failing diff "2c2" is one line because the minified CSS body IS line 2). Full stories: the three 2026-10-14 status reports (22:32, 22:54, 23:35). Fixes: canonical ritual command now includes `--css` (AGENTS.md), the CSS regeneration rule covers `.templ` class changes (not just `custom.css`), and the ci-repro WATCH comment records the occurrence (NOT the #120 inverse — the lane was never run at all).

## Release Convention: One-Commit Release

Each version is cut with a **single release commit** at the tip of `master`; its message is the
canonical user-facing description. **`[Unreleased]` must be warm at all times** — every
feature/fix commit adds its CHANGELOG entry immediately (`release.sh` refuses an empty one).

The script automates the version triple-bump (`utils/version.go` + CHANGELOG heading + FEATURES.md
`**Version:**`, guarded by `TestVersionMatches*`), full verify while local `replace` directives are
still present, replace-strip + one commit, and annotated SSH-signed tags for root + every published
sub-module in lockstep (`scripts/check-release-tags.sh` guards the set — a root-only release breaks
every consumer). It does NOT push — review `git show v<version>`, then push manually; never retag
(the proxy caches tags permanently). **Read `docs/release-checklist.md` BEFORE cutting or
refactoring the script** — every hardening step maps to the incident that caused it.

**golangci-lint pin and the go.mod floor move in LOCKSTEP (2026-10-06):** golangci-lint ≤ v2.13.2
PANICS under Go 1.27 (exhaustruct v5.0.3 `makeslice: cap out of range`); ≥ v2.14.0 is pinned in
ci.yaml (verified `0 issues` on every module). Bump it with any go-directive floor move.

## Lint Command

```bash
# Multi-module: golangci-lint does not support go.work workspace mode — lint per module.
# Root module (examples/ excluded via .golangci.yml paths exclusion):
golangci-lint run ./display/... ./feedback/... ./forms/... ./integration/... ./internal/... ./layout/... ./navigation/... ./recipes/... ./cmd/...
# Sub-modules:
for mod in utils icons errorpage charts/echarts htmx datastar; do (cd "$mod" && golangci-lint run ./...); done
```

**Line-splitting policy (golines):** `.golangci.yml` formatters enable `golines` with `max-len: 120` — that IS the policy. Do not hand-wrap long lines differently; run the local autofix instead: `golangci-lint fmt` (root module) or per sub-module `(cd <mod> && golangci-lint fmt)`. `nix fmt` (treefmt: gofumpt + goimports) does NOT split long lines — after it, a `golines` finding means run `golangci-lint fmt`, not hand-edit.

**Disabled linters (do NOT re-enable — fundamentally incompatible with this codebase):**

- `ireturn` — every component returns `templ.Component` (an interface) by design; the linter's premise is antithetical to templ.
- `godoclint` — demands exactly one `// Package` godoc per package, but the repo intentionally documents per-file.
- `testableexamples` — `Example*` funcs render HTML that is verbose and version-dependent; output isn't asserted.

**Historical lint-config lessons** (v0.18.1 reconciliation, per-file linting, guard-skip root cause, `.golangci.yml` regression post-mortem): moved to `docs/lint-config-history.md` — consult it before re-enabling a linter.

## `encoding/json/v2` Adoption

This library uses `encoding/json/v2` + `encoding/json/jsontext` — stable on the Go 1.27 floor
(verified 2026-10-05: no flag needed on go1.27.1; still flag-gated on 1.26.x). `GOEXPERIMENT=jsonv2`
is exported repo-wide for older toolchains: pre-commit hook (`scripts/pre-commit.sh`), `.golangci.yml`
build tag, flake devShell shellHook, `.envrc` (direnv). `go.work` is active by default; use `GOWORK=off`
for per-module isolation testing. GOTCHA (2026-10-05): direnv exports contaminate ad-hoc probes —
prefix behavior-sensitive probes with `env -u GOEXPERIMENT`.

**Consumers** on the Go 1.27 floor need NO flag; `errorpage` + `navigation/breadcrumbs` use `json.MarshalEncode`/`jsontext.NewEncoder`, remaining packages (tests) still use v1 — both coexist.

## Conventions

- **Plan authoring:** `docs/plan-authoring-checklist.md` — goldens-cover-this · wired⇒e2e (or waiver) · same-edit count bumps · demo smoke is a gate.
- **Research reports never get CHANGELOG entries (policy, 2026-10-15).** The CHANGELOG records shipped library surface; `docs/research/**` artifacts are point-in-time snapshots indexed by `docs/research/README.md` instead. Discovery path: README index → report → Pareto plan → CHANGELOG (only when a finding ships). Corrections to a report are annotated in place with the verifying command and date, never silently rewritten.
- **Branch/PR flow:** work on `fix/*`/`feat/*` branches off master, open a PR, wait for ALL checks green (CI + Website), then merge with `gh pr merge <n> --rebase --delete-branch` (rebase keeps the linear history; master-only release commits). After merging: verify referenced issues actually auto-closed (a parenthetical "(#3, #4)" does NOT trigger GitHub autoclose — the commit/PR text needs `Fixes #N` with the keyword immediately before the number), and warm CHANGELOG `[Unreleased]` if the branch didn't.
- **Naming hygiene:** `forms/radio_go.go` renamed to `forms/radio.go` (the `_go.go` suffix falsely implied generated code). `icons.Close` added as alias for `icons.X` (prefer `Close` in new code — `X` is a single-letter identifier with poor discoverability). `errMsg` → `errorMessage` (no abbreviations). `cleanMessage` → `sanitizeErrorMessage` (precise verb). `htmxMainSRIDefault` → `sriHTMXMainDefault` (consistent word order with `sriHTMXMainByVersion`).
- **RTL keyboard mapping:** `display.Tabs`, the shared menu-keyboard nav (`display.Dropdown` + `display.ContextMenu`), and `display.Carousel` JS handlers resolve direction per subtree — `(container.closest('[dir]') || document.documentElement).getAttribute('dir') === 'rtl'`, where container is the component root the handler already resolved — and swap ArrowLeft/Right mappings per WAI-ARIA APG, so RTL widgets inside LTR pages (and the inverse) map correctly. Never read `documentElement` unconditionally (regression guard: `display.TestRTLDirectionReadsAreSubtreeScoped`). In LTR: ArrowRight=next, ArrowLeft=prev. In RTL: ArrowLeft=next, ArrowRight=prev.
- **Rating DOM order must stay forward (1→N):** the interactive `forms.Rating` renders radio inputs in forward DOM order (value 1 first) so radiogroup arrow keys (ArrowDown/Right) increase the value per WAI-ARIA. The container uses `flex-row-reverse` (interactive branch only — read-only uses normal flow) so the `peer-checked` `~` fill still renders the correct ★★★☆☆ visual. Critically, the fill/color/hover/focus classes live on the `<label>` (a sibling of the hidden `.peer` radio), NOT the nested `<svg>` — Tailwind's `peer-checked` `~` combinator only matches siblings, so classes on the nested SVG never resolve. The SVG inherits color via `currentColor`. Never revert to reverse DOM order (it breaks arrow-key direction) or move fill classes back to the SVG (it silently breaks the fill).
- **Sub-template extraction pattern (ADR 0010):** Extract when 2+ callers, 5+ lines, clear domain name. Do NOT extract for single caller, demo code, no clean name, 8+ parameters, or same-file callers. See `docs/adr/0010-sub-template-extraction-pattern.md`.
- **Motion-reduce compliance test:** `utils.TestMotionReduceCompliance` scans all `.templ` files for `transition-*`/`animate-*` classes without `motion-reduce:` fallback (HTML comments stripped first, so comment prose cannot false-positive). Run via `go test ./utils/... -run TestMotionReduce`.
- **Coarse-pointer compliance test (2026-09-09):** `utils.TestCoarsePointerCompliance` scans all `.templ` files for hover-revealed functionality (`opacity-0`/`hidden` + `group-hover:`/`peer-hover:`) without a touch fallback. The compliant pattern: the element carries a `tc-*` hook class covered by an `@media (pointer: coarse)` rule in `templates/custom.css` (see `.tc-kanban-buttons`); tooltips/hover cards are the documented exemptions (ADR-0017 progressive enhancement). Run via `go test ./utils/... -run TestCoarsePointer`.
- **A11y guard family (M21, 2026-09-14):** `utils.TestAriaLivePoliteness` bans `aria-live="assertive"` in library `.templ` sources — urgency goes through `role="alert"` only (policy: `docs/aria-live-politeness.md`). Browser audits in visualtest (run with the visual suite): `TestTouchTargetAudit` (all interactive elements ≥ 24×24 CSS px at 375px; spec exemptions: sr-only, native checkbox/radio, text-only inline links) and `TestZoomReflowAudit` (zero horizontal overflow at 640/320px viewports, WCAG 1.4.10). Icon-only/small controls follow the hit-box pattern: `p-1.5 -m-1.5` (hit box grows, layout does not) or a size-wrapped inner visual (Carousel dots); interactive inputs carry real height (`h-6`+). `templates/custom.css` owns the forced-colors focus-outline restore (rings are box-shadow → invisible under forced-colors) and the prefers-contrast border remap.
- **Docs-count drift-guard (2026-09-13 hardening):** `utils.TestDocsCountDrift` (docs_count_test.go) verifies every prose count claim against reality — components (total + per-package), icons, `IsValid()` methods, generated `*_templ.go` files, HTML golden baselines (279), and visual goldens — across README, FEATURES, ROADMAP, AGENTS, skill/SKILL.md, and the website's hand-written docs prose (`api-reference.md` "N typed string enums", `guides/invariants.md` "`IsValid` function — N today"; added 2026-09-17 after the 58-vs-60 drift shipped). The site's RENDERED counts need no guard (derived from `build.CountStats` at build time). When you add/remove a component, icon, or golden, update the doc numbers in the same commit or this test fails CI. (Supersedes the deleted informational `TestSkillComponentCount` ghost guard.) **Count definitions + competitor-facts ownership (2026-10-09):** what each sold number MEANS and where it is computed lives in `docs/count-definitions.md`; competitor facts (stars, claims) live ONLY in `docs/comparison.md` + the website matrix (`data.go`/`sections.templ` caption) — new surfaces link, never restate.
- **Fuzz tests:** `forms.FuzzInputType`, `forms.FuzzFormMethod`, `display.FuzzButtonHTMLType` verify enum validation never panics on arbitrary input. Run via `go test -fuzz=. -run=Fuzz ./...`.
- **Benchmark suites:** Now in 7 packages (display, feedback, navigation, forms, layout, htmx, icons, utils). Run via `go test -bench=. -benchmem ./...`.
- **goconst zero issues:** all repeated string literals are named constants — keep it that way.
- **No samber/lo or similar combinator libraries.** BuildFlow's `go-auto-upgrade` keeps suggesting `lo.Map`/`lo.Filter`/`lo.SliceToMap` over manual range loops — rejected: the dependency budget is closed (templ + tailwind-merge-go + go-error-family), manual loops are idiomatic Go, ADR-0009 protects accepted duplication, and some flagged sites are generated `*_templ.go` files.
- **CSRFTokenName:** `forms.FormProps` has a `CSRFTokenName` field (defaults to `"csrf_token"`) for framework compatibility.
- **ErrorPage/NotFound404 landmark:** Both use `<main>` (not `<div role="region">`) for WCAG 2.4.1 Bypass Blocks compliance.
- **FromError fallback:** Unknown errors return `FamilyCorruption` (→500), not `FamilyInfrastructure` (→503). An unrecognized error is a bug, not a transient outage.
- **Native SVG Charts (Tier 1):** `display.LineChart`, `display.AreaChart`, `display.PieChart` — pure server-side SVG, zero JavaScript. All compose shared geometry primitives from `chart_geometry.go`: `ScalePoints`, `BuildPolylinePath`, `BuildSmoothPath` (Catmull-Rom spline), `BuildAreaPath`, `ComputeNiceTicks`, `FormatTickValue`. The shared chart color palette constants (`chartColorBlue`, `chartColorEmerald`, etc.) live in `chart_geometry.go` — all chart types use the same palette. LineChart and AreaChart share the `LineChartSeries` type and `LineChartStyle` enum; AreaChart adds `FillOpacity` and a filled area path. PieChart uses SVG arc paths (`computeArcPath`) — not stroke-dasharray — so it supports donut holes, label positioning, and non-integer totals. Dark mode via Tailwind `text-*`/`stroke-*`/`fill-*` classes with `dark:` variants on SVG elements; `currentColor` inheritance means a single `text-blue-600 dark:text-blue-400` class controls both stroke and fill. Accessibility: `role="img"` + consumer-provided `AriaLabel`; without a label, `aria-hidden="true"` (decorative). When adding a new chart type, compose the geometry helpers — don't reimplement math.
- **ECharts Adapter (Tier 2):** `charts/echarts` package — opt-in wrapper for interactive charts. Follows the `datastar` precedent: does NOT import go-echarts. Consumer builds their chart with go-echarts, calls `RenderSnippet()`, and passes `Element` + `Script` strings to `EChartsProps`. The `EChart` component wraps output in a CSP-safe `<div>` + inline `<script nonce>`. The `SDKScript` component loads the ECharts runtime from CDN (configurable version + host, self-hostable via `Src`). Dark mode bridge (`darkModeBridgeJS`) uses a `MutationObserver` on `document.documentElement.class` to sync ECharts theme with the Tailwind `.dark` class — singleton guard `window.tcEChartsDarkBridge`. The bridge does a shallow `setOption({...}, {merge: true})` — consumer custom axis styling may be partially overridden (documented limitation). The `chartScriptComponent` helper writes raw JS directly to the buffer via `templ.ComponentFunc` — required because templ's `<script>` context sanitizes `{ }` interpolation. See ADR-0031 for the two-tier decision.
- **Promoted BaseProps fields in struct literals are gated on the `go` DIRECTIVE 1.27 (2026-10-06, probe-proven).** With directive `go 1.27` `TagsInputProps{Nonce: "x"}` compiles; the SAME toolchain with directive `go 1.26.0` rejects it ("unknown field Nonce") — the gate is the module's language version, not the toolchain binary. Go 1.27 accepts promoted fields in composite literals, and the `modernize` embedlit analyzer actively simplifies nested `BaseProps: utils.BaseProps{...}` literals. Consumers whose go.mod is still `< 1.27` must nest; library code (directives at 1.27) may use the direct form. Do not mass-rewrite existing literals without a deliberate pass.
- **The struct-literal zero value MUST equal the documented default (2026-10-01, consumer-audit lesson).** Consumers routinely build `XxxProps{...}` literals (not `DefaultXxxProps()`); any bool whose documented default is `true` but whose zero value is `false` is a silent-behavior trap. `ContainerProps.Pad` was exactly this (docs said "default true", literals lost the page gutter — the go-cqrs-lite docserver deep-dive burned its debugging budget on it) and was INVERTED to `NoPad bool` (zero = gutter; breaking rename, migration doc updated). `Grid`/`Split` `ContainerAware` is the mirror case resolved the other way: the migration doc once claimed the literal default flipped to `true` in v2 — it never did (only the constructors); docs were corrected, literals stay opt-in. Rule for new props: prefer inverted flags (`NoPad`, `NoValidate`) when the common case is "on", and never document a constructor-only default as if literals got it too.
- **Dual-transport e2e suite (`visualtest/wire_forms_pack_e2e_test.go`, v1.14.0):** browser-level proof for FilterInput debounce, FilterDropdown.Wire, the wizard, multipart upload, GET search, DirtyGuard, and Enter-key degradation — both dialects against ONE `wire.Handler`-wrapped endpoint set. Hard-won chromedp lessons baked into its helpers: (a) NEVER call `action.Do(ctx)` on a tab context — "invalid context" flakiness; always `chromedp.Run(ctx, action)`; (b) a click issued before the runtime re-attaches to a swapped-in form either no-ops or native-submits (kills the tab) — use the retry-until-needle helpers (`packSubmitUntil`/`packFireUntil`) plus a page-guard script that preventDefaults any wired submit fallthrough; (c) the pack tests run SERIALLY (no `t.Parallel`) — ~20 parallel tabs on the shared allocator flake; the paralleltest/contextcheck/wrapcheck waivers live in `.golangci.yml` exclusions. New wired components should get an e2e task IN THE SAME plan as the component (string-proven ≠ browser-proven). Proven 2026-09-09 (N3, CDP-trace verified): (d) native `confirm()` PAUSES the renderer and chromedp's dialog-accept (goroutine `page.HandleJavaScriptDialog(true).Do(ctx)`) is NEVER sent once the target is paused — stub instead via `chromedp.Evaluate("window.confirm = function(){return true;}", nil)` before the click; (e) `chromedp.Poll(boolPredicate, &stringVar)` ALWAYS errors (bool→string unmarshal) and callers retry forever — use the `pollBool`/`pollTrue`/`pollText` helpers in `visualtest/poll.go` (new code MUST use them; ~48 legacy raw-Poll sites pending migration, TODO_LIST #240); (f) bound every flow tab with `context.WithTimeout(tabCtx, 120s)` (`newFlowTab` pattern in `demo_flows_e2e_test.go`) so wedges fail instead of hanging the go-test binary its full 10m (which kills the binary WITHOUT cleanup and orphans Chromium + demo servers).
- **`display.KanbanBoard` (2026-09-09): dual-transport kanban board.** One hidden move form (`card`/`column`/`index`, CSRF optional) carries the Wire attributes; drag-and-drop AND the per-card keyboard move buttons both fill it and `requestSubmit()` — one markup serves htmx (`hx-post` + `hx-target="#<boardID>" hx-swap="outerHTML"`) and Datastar (`@post(..., {contentType: 'form'})` + `wire.Handler` outer targeting). Component applies form defaults (POST/submit/form-encoding) on a COPY of the consumer's action (non-mutation pinned by test). Server contract: `display.ParseKanbanMove(r)` → apply → re-render the SAME board id. Cards/columns without stable consumer IDs render but don't participate in moves; unwired board = read-only, no script. Drag script adjusts the insertion index for the dragged card's own removal and skips no-op drops; `CSS.escape` guards consumer IDs. e2e (`visualtest/kanban_e2e_test.go`): `NodeVisible` NEVER resolves for opacity-0-until-hover move buttons (click coordinates without it); synthetic HTML5 DnD via `new DataTransfer()` + `DragEvent` dispatches proves the index computation. **2026-09-16 Action/Tone:** `KanbanColumn.Action` = consumer-owned header affordance (nil omits it; zero-value boards visually identical — count/empty hooks add bytes but no pixels; consumer owns keyboard accessibility); `KanbanColumn.Tone KanbanTone` = 6-color header dot (zero AND unknown values render NO dot — unlike StatTone's blue fallback). `TestKanbanE2EAddAndResetBothTransports` proved a bodyless hx-post button needs `Target` + `hx-swap="outerHTML"` (else the board swaps INTO the button); `TestDemoKanbanHTTPContracts` pins the demo security surface (CSRF via `KanbanBoardProps.CSRFToken`, same-origin add/reset, unknown-column 404, reset). `wire.Action.Method` godoc: unspecified Method renders GET in BOTH dialects — mutations MUST set `MethodPost`. Pixel coverage: `TestKanbanSection`; enum tables guarded by `TestFeaturesEnumTableExhaustive`, enum VALUES by `TestFeaturesEnumValuesExhaustive`. **2026-09-17 optimistic move + pending register (ADR-0041):** `tcKbSubmit` now places the card in the DOM BEFORE `requestSubmit()` (index semantics match the server: same-column drops pre-adjust for self-removal — capture origin parent/nextSibling BEFORE placing or revert restores wrong position, pinned by `TestKanbanJSOptimisticPending`), hides the target's `data-tc-kanban-empty` placeholder, syncs `data-tc-kanban-count` badges + column `aria-label` values, and marks the card `tc-kanban-pending` + `aria-busy` (CSS spinner ring in custom.css, reduced-motion → static ring). Success clears via THREE independent signals (htmx `afterRequest` `successful===true` — verified in vendored htmx 2.0.10: fires from onload for 2xx/4xx/5xx AND network errors with `successful` undefined-never-true on the latter; Datastar `datastar-fetch` `finished` — pinned-bundle fact: `error` fires before `finished` on ≥400 so the clear is a no-op; and the announce poll, re-budgeted 5s→30s). Failure (htmx `afterRequest` not-successful + responseError/sendError belt-and-braces; Datastar `error` immediate, `retries-failed` after the runtime's ~2min retry backoff) reverts to the exact origin, recomputes counts from DOM, flashes `tc-kanban-move-failed` 4s, and writes a new sr-only `role="alert"` region (`data-tc-kanban-alert`; urgency policy = role=alert, never aria-live=assertive). Every listener filters `data-tc-kanban-form` so add/reset buttons can't trigger reverts. Demo move endpoints sleep 800ms (`kanbanDemoMoveDelay`) so the register is perceivable. Browser proof: `TestKanbanE2EPendingStateBothTransports` (flaky boards: e-slow stalls 1.2s — poll the pending state with a 500ms `WithPollingTimeout` so passing PROVES it preceded the response; e-fail always 500s → revert + alert + flash self-clear). **Concurrency pins (`TestKanbanJSConcurrentMoves`, JS-string level — no flaky browser double-move test):** the pending registry is a plain array (moves stack, no dedup), revert is board-scoped and EXHAUSTIVE (loop reverts every entry for the board, preserves other boards'), success clears the whole board, failure-after-success is a guarded no-op (`!tcKbPendingFor(b.id)` guard ordered BEFORE the revert call). Runtime fact verified in vendored htmx 2.0.10 source: with no `hx-sync`, a submit while a same-element request is in flight QUEUES as `"last"` and fires after completion — in-flight requests are never aborted; Datastar runs actions concurrently (documented in ADR-0041 "Concurrency timings"). Pixel evidence: `TestKanbanPendingRegisterVisualStates` (internal `visualtest/kanban_pending_visual_test.go`, own stateless stall server) pins `kanban/pending_state.png` (dimmed card + frozen blue spinner ring, counts 1/1) and `kanban/failed_state.png` (card back in origin column, red border, counts 2/0, "No cards" placeholder); determinism via frozen spinner (style override — `waitAnimationsSettled` SKIPS infinite animations) + localStorage light-theme pin (headless Chromium defaults DARK).
- **Upstream PRs to a-h/templ (2026-10-01): jj-colocated fork clone at `~/projects/templ`** (origin = `LarsArtmann/templ` fork, `upstream` = a-h/templ; PR #1447 branch `docs/add-templ-components-to-component-libraries`). jj 0.45.1 pins commits with REMOTE bookmarks as immutable — `jj edit` on the pushed PR commit fails even after overriding `revsets-alias."immutable_heads()"` / `revsets.immutable_heads`, and a local bookmark on the commit makes it immutable too. Working update flow: `jj new <pr-change-id>` → edit → `jj describe` → `jj bookmark track <branch>@origin` (once, after a fresh clone) → `jj bookmark set <branch> -r @` → `jj git push -b <branch>` (fast-forward, no force). templ docs = Docusaurus (`docs/docs/**.md`, static assets at `docs/static/**` served from site root — `/img/ecosystem/x.png` maps to `docs/static/img/ecosystem/x.png`); upstream main moves SLOWLY (July tip in October), so rebases are rarely needed.
- **Never run `scripts/ci-repro.sh` concurrently with `nix run .#visual` (2026-10-03):** both drive nix, and concurrent nix processes fight over the eval-cache SQLite database ("SQLite database is busy" errors) — the ci-repro lanes then fail with corrupted tool invocations (a govulncheck run reported a go.work skew that did not exist, a golangci-lint lane failed after printing "0 issues."). Sequence long lanes; the cache lock clears the moment the other process exits.
- **license-check needs the machine-local `~/.local/bin/go-licenses` wrapper (2026-10-06, TODO #351/#352):** go-licenses v1.6.0 classifies stdlib by the GOROOT baked into its own binary; under `GOTOOLCHAIN=auto` the active toolchain's stdlib lives elsewhere, every stdlib package became "no module info", and the pre-commit step failed on ALL 10 modules — NOT because of missing sub-module LICENSEs (those were added anyway: the proxy serves module subdirs without the parent LICENSE, so the 6 published sub-modules showed Unknown on pkg.go.dev). The wrapper re-exports `go env GOROOT` before exec; a BuildFlow reinstall of the raw binary re-breaks the gate. Symptom signature: fatal `some errors occurred when loading direct and transitive dependency packages` with one `Failed to find license ... cannot find a known open source license` per sub-module package.

## 2026-10-31 — C19–C27 wave: chromedp/CSS anchor findings + the restore-thrash lesson (§c27wave)

- **Chrome rejects ANCESTOR anchors for `position-anchor`/`position-area`** (verified Chrome 151): the anchored element must be a SIBLING-or-later of the anchor, never a descendant — a wrapper-anchored bubble silently stays at its static position while `getComputedStyle().positionAnchor` still reports the name (looks applied, isn't). Probe shape: minimal ancestor-vs-sibling pair, compare rects.
- **Duplicate `anchor-name` values resolve to the LAST anchor in tree order**, not the nearest preceding one — a shared anchor name across component instances positions every bubble over the page's last trigger. Per-instance names need inline style attrs (CSP-hostile) or per-instance `<style>` tags; filed as the #487 design decision.
- **The implicit anchor works without any names**: a `popover` panel shown via `popovertarget`/`interestfor` resolves its INVOKER as the anchor, so `position-area` + `margin: 8px` + `position-try-fallbacks` alone replace the JS positioning (shipped in custom.css `@supports (anchor-name: --x)`; the JS singleton skips on `CSS.supports("anchor-name: --x")`).
- **Headless Chrome reports `(hover: none)`** — Tailwind's `@media (hover: hover)` gate never opens, so group-hover CSS is untestable there; CDP `SetEmulatedMedia` does NOT apply the `hover` feature (silently ignored). Workaround: force the bubble visible via a fixture `<style>` and assert geometry instead.
- **`element.focus()` does not fire `focusin` in headless Chrome** (activeElement moves, zero events); a TRUSTED CDP click (or real Tab) does. Any e2e asserting a focusin-driven path must click, not focus.
- **`element.click()` (JS) does not move focus either** — only trusted CDP mouse input focuses buttons.
- **Restore-thrash lesson (burned ~6×)**: this repo's auto-commit daemon captures file snapshots continuously; ANY broad `git status | grep -v keep | xargs git restore` reverts my newest edits back to the daemon's OLDER committed state. Never pattern-restore — enumerate exact paths, and re-verify file content (grep the marker) after any restore chain. The daemon also re-committed REVERTED test files hours later, resurrecting old lint failures.
- **vnu (html5validator) predates `interestfor` and `popovertargetaction`** — both added to the documented ignore classes (2026-10-31, 21 classes).
- **`--suggest-generics` EXISTS at art-dupl fork HEAD `308d8d75`** — the #446 closure's "flags don't exist" premise was false (row corrected); verify-before-filing caught it before a bogus upstream request shipped.

## 2026-11-02 — go-error-family pin skew SHIPPED: workspace MVS masks direct-pin drift (§pinskew)

- **What shipped:** `errorpage/go.mod` required `go-error-family v0.11.0` while root,
  visualtest, and website (the indirect consumers) sat at `v0.12.0`. Found by the
  2026-11-01 modularization audit (FM#10) — a version skew that was legal under the
  workspace's MVS resolution, invisible to every workspace build and test, and
  consumer-facing: any standalone (`GOWORK=off`) fetch of errorpage got the older
  family. Fixed by source-verifying v0.11.0 → v0.12.0 (sole delta: a nil-receiver-safe
  `(*Error).Unwrap`, zero exported API change) and bumping errorpage's direct pin.
- **Why every guard missed it:** `TestVersionMatches*` guards the templ-components
  version triple, `check-version-sync.sh` guards SIBLING pins — neither class watches
  third-party pins. `go mod tidy` is happy with divergent requires; only a standalone
  build of the direct consumer would surface the older selection.
- **The guard (2026-11-02):** `utils/version_train_test.go` (`TestGoErrorFamilyPinAlignment`,
  `TestTailwindMergePinAlignment`) asserts per dependency BOTH the pin SURFACE (exactly
  the known set of go.mods may mention it) and the pin TRAIN (every mention equals the
  direct module's version). Negative-tested against the exact shipped-skew shape.
  templ stays on its stronger constant anchor (`TestTemplVersionPin`).
- **Class rule:** when a dependency is added to a module, update the pin-train spec in
  the same commit — a fourth go.mod mentioning go-error-family is a surface drift and
  fails <50ms in CI now.

## 2026-11-02 — daemon doc-eating race: planning docs deleted-then-restored (§docrace)

- **The race (noticed 2026-11-02, unresolved):** inside `13af2e67..45da26d6` the
  auto-commit daemon deleted and restored planning/status docs mid-session — a
  session writing a report can lose it to a daemon commit that captured an
  intermediate (empty/partial) state. Mitigations that work: write report files
  ATOMICALLY (write to a temp name, `git mv` in), never leave a doc half-written
  across a 60s daemon window, and re-read the file after any daemon commit
  lands (`git log` trailers identify daemon commits).
- **Standing rule:** after ANY daemon commit, `git status` + a grep for your
  latest marker before continuing to edit.

## 2026-11-02 — dprint markdown tables EAT unescaped pipes (§dprintpipe)

- **The incident:** a working-tree pass left `docs/testing/tooling-evaluation.md`
  with the erraudit `--max` evidence row truncated mid-sentence: the cell
  contained a literal unescaped pipe (`nolint:erraudit|nolint:legacyerrors`
  inside backticks), the table formatter split the row there, and everything
  after the pipe was dropped. The same mechanism had already scrambled task
  4.13 in the 2026-06-01 theming plan (``Validate `|` separator in SVG paths``
  became a split row with the annotation shuffled inside the code span).
- **The formatter is BuildFlow's `dprint-format` pre-commit step**, which runs
  on STAGED markdown and — when dprint is absent from the devShell — falls back
  to an UNPINNED `nix run nixpkgs#dprint` (version floats with the lock).
- **The rule:** a literal pipe inside ANY markdown table cell must be written
  `\|` (the repo already used this in docs/release-checklist.md and
  docs/testing/html-validation-ritual.md — it is the convention, not a
  workaround). Escaped pipes survive dprint intact (verified 2026-11-02: the
  repaired row re-formatted cleanly through the hook).
- **Scanner (one-liner hygiene check):** flag table rows whose raw-pipe count
  differs from their block's header — the awk lives in this repo's history;
  hits are either unescaped pipes (fix) or already-escaped rows (safe).

## 2026-11-06 — PR #77/#80 merge session: history-surgery and artifact lessons (§merge77)

The design-token-axes branch (22 commits incl. daemon noise) landed as ONE squash (`6082430e`) on top of #80 (`41321644`); ten fixed issues closed with grep-verified evidence comments. Lessons that generalize:

- **GIT_SEQUENCE_EDITOR scripting can SILENTLY NO-OP.** A sed-based fixup editor ran (proven via logging editor + isolated `printf | sed` verification) yet never modified the real rebase todo — twice. Do not debug interactively mid-task: the deterministic replacement is `git branch backup/<x> <tip> && git reset --soft origin/master && git commit` (byte-verify with `git diff <tip> HEAD`), fold stragglers with `--amend`.
- **The BuildFlow daemon follows worktrees.** It committed in-progress doc edits inside a persistent worktree mid-rebase (`chore: auto-commit … on <branch>`). Expect daemon commits anywhere; fold deliberately (soft-reset + amend) instead of fighting them.
- **Rebase/merge can silently DROP sections.** One replay lost master's six `[Unreleased] → ### Fixed` bullets; the branch diff had deleted ADR-0009's DONE paragraph outright. Post-rebase ritual: diff CHANGELOG/ADR/AGENTS/FEATURES vs the base and require additivity.
- **Resolve artifact conflicts by REGENERATING at the tip**, never by picking the upstream side — a hand-picked `sales.golden` kept stale `blue-*`/137 content and was caught only by ci-repro (regen produced `accent-*`/138).
- **`git status` M can be a stat-cache false alarm** (byte-identical minified app.css). Confirm with `cmp <file> <(git show HEAD:<path>)` before acting.
- **ci-repro as the pre-push gate is non-negotiable:** "mergeable" API state and a prior session's "verified" claim both missed the stale golden; only `scripts/ci-repro.sh --lint --css --website` caught it. Push within minutes of `VERDICT: PASS` (the daemon races commits onto master).
- **/tmp is volatile:** the pinned art-dupl binary vanished between sessions and had to be rebuilt at the pinned rev via `scripts/pinned-art-dupl.sh`. Candidate improvement: a persistent cache path or nix derivation (TODO row).
- **Branch-content verification before deletion:** squash merges make branches read "unmerged" — use tree-diff (`git diff <branch>^{tree} <master-tip>^{tree}`) or `git cherry` (patch-id) to prove content is in master; the backup trees differed from master ONLY by the four documented reconciliation files (stale content safe to lose). `revert/templ-pin-1020` stays: unmerged by design.

## 2026-11-07 — the "unreproducible" CSS drift was a Go-comment scanner candidate (§csscomment)

The §merge77-era `git status M on app.css` churn got its root cause: demo.css
scans `@source "../../**/*.go"` TOO (not just .templ), so ANY .go file —
including _test.go doc comments — feeds Tailwind candidates. The color-token
guard's doc comment contained the literal example `bg-accent-600/40`; CI's
compile of that tree correctly emitted `.bg-accent-600\/40` (blob 75c402b6)
while branches without the test compiled to e7b06370 — two "valid" outputs
for different trees, reading as nondeterminism until the blobs were
set-diffed (ONE inserted rule, alphabetically placed). The daemon then
committed+pushed its (correct!) compile to the PR branch, so the rebase
merge carried it to master. ci-repro's line-15-17 "never root-caused" note
about local-green/CI-red CSS is the same mechanism: grep the compile inputs
(.templ AND .go) for the delta rule's class name before suspecting the
toolchain. Fixed by rewording the comment (no full utility token in prose);
rule of thumb: **never write a complete class token in a comment of any
scanned file type** — prose should break the token (call it "the accent-600
bar tint"), exactly like the rendered-HTML comment rule in AGENTS.md.

## 2026-11-07 — daemon MERGE commits + a dev-binary dupl verdict (§duplpin)

Two new daemon/tooling failure classes, found while resuming the bar-chart
branch. (1) The daemon's 60s budget hit while the tree had unstaged churn, and
instead of a plain commit it created a MERGE commit of master into the branch
and committed app.css WITH literal `<<<<<<< HEAD` markers (277,587 bytes —
both sides concatenated), then in a follow-up pass stripped the go.mod sibling
require pins to `v0.0.0-00010101000000-000000000000` — the exact state
`check-replace-directives.sh` and the M18 tagging policy reject. Recovery
recipe (worked first try): mixed reset onto the master tip, `git restore
go.mod`, regenerate BOTH generated artifacts at the tip (`nix run .#css` +
`scripts/gen-class-inventory.sh` — the working tree's "resolved" app.css
turned out to be byte-identical to the fresh regen), then soft-fold the
daemon commits into one real commit. (2) The previous session's VERDICT PASS
had carried `[dupl: art-dupl version dev]`: /tmp was cleaned between runs,
the pinned binary vanished, and the lane's PATH fallback silently used a dev
build whose hashes match nothing in the baseline — its "0 new clones" was
noise. Fix: the lane now IGNORES any candidate whose version lacks the pinned
rev (stderr note), auto-builds via `scripts/pinned-art-dupl.sh`, and on build
failure reports an explicit `dupl: dupl-skip` — a wrong-binary result can
never ride a PASS again. Rule: treat ANY daemon commit touching generated
artifacts, go.mod, or tooling as untrusted until tree-verified; the daemon
committed the hardening edit itself within seconds of it leaving the editor.

## 2026-12-01 — a mixed tree swept into one trap commit (§mixed-tree-sweep)

The main checkout carried three buckets at once: the finished legal-page
recipes, pre-v1.28.0 residue (every `go.mod` with the replace directives
re-added, `utils/version.go` back at 1.27.2, two script self-tests undone),
and five uncommitted status reports from three sessions. At 05:03 one commit
(`ce967782`, "feat: add Imprint and PrivacyPolicy legal-page recipes") landed
all 102 files on `wip/legal-pages` and pushed it. The message described the
first bucket only; merging the branch would have reverted the published
v1.28.0 release. The hook would have rejected two oversized files, so it was
bypassed. Author process unknown: daemon or sibling session, both write as
the same identity.

Repair: a fresh branch off `master` with the commit applied but NOT
committed, every residue path restored to `master`, the mixed count-bearing
docs re-edited by hand, and all artifacts regenerated from `master`'s
toolchain. The oversized files were split (tests into render/structure/
resolve files, demo props into `legal_demo.go`) instead of baselined. Rules:
(1) rule (6) of the single-writer protocol above; (2) a commit message that
names one feature on a branch with a dirty multi-owner tree is a claim to
VERIFY against `git show --stat`, never to trust; (3) "regenerated
artifacts" in a mixed commit are unverified by definition — regenerate, do
not merge.

## 2026-12-15 and 2026-12-16: merge-and-release session (PRs #114 to #123, v1.30.0 cut locally)

- **PR #115 merged while its Lint lane was red.** The merge command ran in a background
  shell after `gh pr checks --watch` without testing the watch's exit status, so a failing
  lane was indistinguishable from a passing one (fixed by PR #116). Rule: every
  `gh pr merge` must be gated on the exit status of `gh pr checks <n> --watch` (or
  `mergeStateStatus`), never on a timer.
- **The local clone gate was advisory while CI's copy is blocking.** `scripts/ci-repro.sh`
  printed `VERDICT: PASS` beside `art-dupl: ADVISORY-FAIL`, so PR #114 and PR #118 went red
  on CI after a local pass. PR #122 fixed it (the lane fails the run now). Rule: a local
  lane that mirrors a blocking CI job must block locally too.
- **The pre-commit hook stalled under load and its repair steps rewrote committed
  artifacts.** The BuildFlow hook died several times with load average 120 to 330 on 32
  cores ("test-compile was killed", "lost to starvation"); twice the repair corrupted
  content: the tailwind-build step un-minified the staged
  `errorpage/static/shell.css` (the TODO #125 recurrence) and the mirror repair wrote a
  stale copy over `cmd/tc/_sources/display/search_results.templ`. Rule: after any commit
  that stages a compiled CSS or a mirror file, read the committed bytes
  (`git show HEAD:<file> | wc -l`) before pushing; a hook that fails for load reasons may
  be bypassed with `--no-verify` only after the identical tree passed the same guards in a
  previous run, and the bypass must be named in the report.
- **The release cut raced the auto-commit daemon.** `scripts/release.sh` refuses to run
  without a `.tq/daemon-pause` lease file because the daemon sweeps in-flight version
  bumps. Rule: `touch .tq/daemon-pause` before the cut, remove the file after, and never
  run the cut while other work is merging into master.
- **The release was cut three times in one session.** Cuts came from `ea10bac4`, then a
  rebased variant, then again from `2d150cfc` after PRs #116 to #120 landed, because PRs
  kept merging after each cut; local tags had to be deleted and recreated each time, safe
  only because nothing was pushed. Rule: cut the release LAST, after the final merge, and
  push right after the cut; do not merge between cut and push.
- **TODO 521 was written on an inverted premise.** It claimed the nixpkgs `html5validator`
  was newer than CI's vnu.jar and demanded `aria-checked` on the Toggle; a subagent
  stopped, downloaded CI's exact jar and showed the opposite (html5validator 0.4.2 bundles
  vnu 20.6.30 from 2020; CI's jar rejects `aria-checked` on a checkbox). Fixed by PR #119
  (one pinned jar, version in `scripts/vnu-version.txt`) and PR #120 (ignore list pruned
  from 21 classes to 3). Rule: before changing markup to satisfy a validator, run BOTH
  validators on the same corpus and compare.
- **Toolchain skew between the dev shell and CI hit the cut.** The dev shell's `go_1_27`
  was 1.27.4 while CI's vuln gate ran 1.27.5 (TODO 522 tracks the nixpkgs move). Rule: cut
  with `GOTOOLCHAIN=go1.27.5` (release checklist step 7a2).
- **Subagents on z.ai hit the 5-hour usage limit twice mid-task.** `agent_send` to the same
  subagent resumed it with its context intact; the worktree was either untouched or held
  partial edits. Rule: the resume message must state the current `git status --short` of
  the worktree.
- **Count claims are guarded by tests, and new ones must be too.** `TestDocsCountDrift`
  holds AGENTS.md's "N accepted groups", the ADR-0009 "currently N" phrase and exactly ONE
  `N groups at t=1` match in CHANGELOG.md to the parsed `.art-dupl-baseline.json`; a
  re-record that moves an accepted pair's hash keeps the count (144 after PR #118). The
  HTML ignore class count is guarded since PR #123
  (`TestHTMLIgnoreClassCountMatchesDocs`). Rule: any count quoted in docs needs a guard
  test pinned to its source of truth.
- **Verified facts about the tool shell that bit this session.** `xargs` and `rm -f` are
  blocked (use `trash`), `PIPESTATUS` is unavailable (a piped `tail` masks exit codes),
  `/tmp` is wiped, and a commit that only stages files without `git add` commits nothing
  (the PR step then fails with "no pull requests found"). Rule: do not build shell logic on
  blocked tools, masked exit codes, `/tmp` persistence, or staging without `git add`.

## 2026-12-21 — the routing pass: four red docs gates to green, and the emptied bundle rows (§routingpass)

- **A merged archive PR left twenty bundle rows empty.** PR #133 renumbered its rows by
  script, and the commit that landed on master carried `| 538 |` to `| 558 |` as empty
  cells: 26 archived reports pointed at rows that named nothing, and no gate noticed
  (`audit-all` only counted their arrows as loose). Restored from the head of the closed
  PR #132. Rule: after any scripted edit of a `TODO_LIST.md` table, count the rows that
  still carry text before and after (`grep -cE '^\| [0-9]{3} +\| \*\*'`).
- **The exact-arrow grammar has three traps.** The quoted row title is the LAST quoted
  span from the arrow to the END of the item, so a hard-wrapped item needs its arrow after
  the last line. A title cannot contain `*` (the parser strips `**` as bold markers, so a
  title holding `` `/demo/**` `` can never match) nor `"`. A table row whose id cell holds
  the arrow is not a row start for the gate: it merges into the row above, and the merged
  item takes the last quoted span of the whole run.
- **The audit set moves with the living docs.** An item that matches a living line by
  token coincidence stops matching once the living docs grow. This pass took five
  audit-route rounds to reach zero, each driven from `docs-gates freshness --audit-all`
  output, never from a hand-rolled scan of the reports.
- **Bullets are prose for the writer and items for honesty.** `annotate.go repair`
  annotates numbered lines, checkboxes and table rows only. Reports whose open work is
  written as bullets (four of the 98 moved files had no annotation at all after the
  writer pass) needed the arrow appended after each bullet block, or the archive would
  have moved files nothing had touched.
- **The pre-commit hook runs without `nix develop`.** With another session building (74
  nix-daemon workers, `db.sqlite is busy`) the dev shell hung for the whole 880 s timeout
  and no commit was made; prefixing the pinned golangci-lint 2.15.0 store path to `PATH`
  ran the same BuildFlow hook in 52 s. Outside that path the host lint is 2.16.0 and the
  hook stops at the version-skew guard.

- **A struck TODO row keeps its strike in the Task cell, and it is purged before it is
  committed.** 203 rows carried the strike in the id cell, in several cells, or across a pipe
  (dprint re-wraps a whole-line strike into per-cell partials); `docs-gates cadence` names
  each one, and it counts an escaped `\|` as a cell boundary, so such a row needs wording or
  `&#124;`. The purge pre-flight then refused the entry while 90 open report items were held
  only by a token coincidence with the struck rows: route them first (to the weekly residue row
  or to the report's own row), apply, and re-run `freshness --audit-all`, which found 61 more
  once the rows were gone.
- **Format before the first commit, and never format everything.** The hook's
  `dprint-format:detect` refused a 103-file change with `exit status 20`. Run `dprint check`
  on the changed files first. `dprint fmt` with an EMPTY file list formats the whole
  repository (106 files here, 3 outside the change set), so assert the list is non-empty, and
  give it relative paths: absolute ones answer "No files found".
- **dprint deletes everything after a table row's closing pipe.** An arrow appended as
  `| Low | S | Cleanup | **→ routed … row**` survived no format pass: 38 arrows vanished that
  way and the audit noticed only some of them. A table-row arrow goes inside a cell (the last
  cell is also safe next to a quoted title); re-run the audit after every format pass.
- **A purge entry can shadow a count a guard reads first.** `TestDocsCountDrift` takes the
  first `N groups at t=1` in `CHANGELOG.md`; a purged row's sentence with an old count sat
  above the current baseline line and failed the guard. The purge lead entry names the one
  reworded sentence.

## 2026-12-22 — annotate gate to zero without a pin, and the rows a split leaves behind (§annotategreen)

- **The annotate gate was red with 255 findings.** By rule: 152 struck items without a
  verdict marker, 68 spacing faults, 29 uniformity findings, 4 path claims, 2 commit shas
  that no longer resolve. The ratchet (`annotate_max`) exists and was not used: every
  finding was repaired at its source, and `docs-gates run .` passes all ten gates.
- **A verdict suffix must not claim work.** 149 struck list items and rows carry
  `(struck as recorded, not re-verified 2026-12-22)` appended to the author's note: the gate
  only asks for a marker word, and "struck" is one, so the suffix is true by construction.
  Two kanban items whose author had left the strike open ("untouched = still open") were
  unstruck and given the arrow to row 676 instead.
- **The uniformity check splits cells at an escaped pipe.** `crossCellFindings` of the
  gate treats `\|` inside a code span as a cell boundary, so a correct row reads as a row
  whose strike crosses cells. The §dprintpipe rule ("write `\|`") therefore holds for the
  formatter but not for this gate: 18 such rows were reworded to carry no pipe at all
  (for example `` `go tool cover -func=coverage.out` piped to `grep total` ``). The fix
  belongs in docs-gates: mask `\|` before splitting, as the `rows` gate already does.
- **A strike that wraps the item number merges two items.** `itemStartRe` needs `12.` or
  a bullet at the line start; `~~12. text~~` is not an item start, so the item became part
  of the previous item's block and took that item's path claims along (all four path
  findings). In a list the number or bullet stays outside the strike: `12. ~~text~~`.
- **A split row leaves a cell with an odd backtick count.** §dprintpipe was written on
  2026-11-02 and rows kept splitting: 26 rows were rebuilt on 2026-12-22, among them TODO
  row 552, the `SignalsFilter` row of `docs/transport-wiring.md` and the kanban move
  button row of `docs/visual-testing.md`. Where history still held the intact row the text
  came from there; the other rows say which cell was cut. dprint drops the cells PAST the
  header count, so the last cells are the ones lost. The scan is a parity check per cell,
  now a guard: `utils.TestMarkdownTableCodeSpansBalanced`.
- **dprint strips the spaces around backticks when pairing is off.** On a line whose block
  holds a stray or escaped backtick, every reformat removes the spaces beside the spans and
  undoes a space-adding edit; fix the stray backtick first. Three archived lines had the
  verdict inserted INSIDE a struck code span, and `skill/SKILL.md` held an escaped backtick
  inside a single-backtick span (now a double-backtick span).
- **The default `rows` gate is debt, not a battery gate.** It asks every table of the 433
  report and plan files to be complete; 6 files still hold 99 unstruck rows inside struck
  tables and 34 partly struck rows. Recorded as TODO row 688; `--bare --strict` is the
  archive-time form.
- **One new living line can orphan an archived item.** The `audit-all` quorum is two of an
  item's tokens on ONE living line, one of them on fewer than 8 living lines. The sentence
  "The lessons live in ..." of this changelog entry made `lessons` generic (document
  frequency 7 to 8), and item 36 of the 2026-09-17 audit report lost its only quorum line;
  the sentence was reworded. Re-run the battery after the LAST wording change of an entry,
  and read an UNHARVESTED line with `docs-freshness . --explain-item '<words of the item>'`.

## 2026-12-22 — a Stylable select rendered as a two-row control (§stylable-select)

A consumer (the CRM) reported a select twice the height of the inputs beside it, its arrow
on a second row, a white popup in dark mode and a second focus ring. All four were in
`templates/custom.css`, and the library's own evidence had shown them without naming them:
the `/stylable-select` route golden held the 62px control as the expected picture, and the
M07 cross-engine probe (2026-10-15) measured Chromium at 384×62 against Firefox at 384×29
and filed the pair as a fact.

- **An unlayered component stylesheet outranks the utility classes the same component
  emits.** The `.tc-select` block restyled the closed select (padding, border, radius,
  colors, focus), and every declaration landed on top of the shared input classes: a
  border under the inset ring, another radius and padding, a second focus halo, and a look
  the native path never had. A rule there may say only what utilities cannot.
  `utils/stylable_select_css_test.go` refuses the rest by property name.
- **The one property the block did not write was the one that broke the layout.** The
  shared class carries `block`; the UA stylesheet lays the selected option and
  `::picker-icon` out in a flex row; a block box made the icon a second row. The fix
  writes the row down (`display: flex`, the block-level form of the UA's `inline-flex`, so
  the component's `block` intent holds on every path).
- **`@variant dark` inside a `::picker(select)` or `::picker-icon` rule is dead CSS.** It
  compiles to `::picker(select):where(.dark *)`; a picker pseudo-element is not an element
  inside `.dark`, so the selector never matches and the dark picker opened white. Nest it
  the other way round: on the select, with `&::picker(select)` inside. A dark hover that
  ties the light rule on specificity wins only by order, so the dark cluster sits last.
- **A source guard cannot see a variant's expansion.** Tailwind decides the selector while
  it compiles, so the second guard reads the tracked artifact
  (`TestDistributionStylesheetLaysOutStylableSelect`, `templates/styles.css`). Both guards
  ran against the previous stylesheet before they were trusted, and every finding named a
  real defect.
- **A golden can pin a defect.** The route golden was re-recorded from the fixed
  stylesheet, but the lesson is the review step: a golden accepted without reading its
  picture keeps whatever the first capture held.

## 2026-12-23 — golangci-lint 2.16.0 in CI and the dev shell: a third nixpkgs pin (§gclpin)

- **Why a separate pin.** The lockstep guard blocks every dev-shell commit while the
  workflows' `go install` pin and the dev shell's linter differ, and the dev shell took
  its linter from the toolchain input. Upstream released 2.16.0 on 2026-12-15; the
  toolchain input (nixpkgs of 2026-12-06) still shipped 2.15.0, and moving it to a
  revision with 2.16.0 would also have moved playwright-driver (1.64.1 to 1.65.2, pinned
  to the npm playwright-core pin), fontconfig and govulncheck. PR #124 therefore sat as
  a draft for a week. The dev shell now takes its linter from `nixpkgs-golangci`, as the
  visual suite takes Chromium from `nixpkgs-chromium`.
- **How a linter release lands now.** Point the `nixpkgs-golangci` rev at a nixpkgs
  commit that ships the version, run `nix flake lock`, change both workflow pins, run
  `nix run .#lint` and `scripts/check-lint-config.sh`, all in ONE commit. The toolchain
  input stays put; its bump remains a deliberate event.
- **Fold it back when it stops insulating.** Once the toolchain input's revision ships
  the same linter, the pin can return to it (the `nixpkgs-go` fold of 2026-09-09 is the
  model).

## 2026-12-24 — master red for nine hours: a half-done lockstep and a stylesheet prettier expanded (§masterred1224)

- **What happened.** At 20:52 on 2026-12-23 the auto-commit daemon swept four files of
  the main checkout into master: the toolchain input moved to a nixpkgs revision that
  ships playwright-driver 1.65.2, an `npm install` in the cross-browser spike pinned
  `playwright-core` 1.66.1 (the npm latest, not the nix side), and
  `errorpage/static/shell.css` stood rewritten from 1 line into 2,049. Two CI jobs
  went red (`TestCrossbrowserLockstep`, the CSS freshness job) and stayed red until
  `f1a50f37`; every pull request opened meanwhile inherited both failures through its
  merge commit.
- **A compiled stylesheet goes into `.prettierignore` the day it is born.** The ignore
  file documents the mechanism for `examples/demo/static/app.css` (2026-09-13) and
  protected three of the four outputs; `errorpage/static/shell.css` was added on
  2026-12-15 without it, and prettier's format step expanded it the first time a
  commit hook ran over the tree. TODO #689 is the guard: every output of
  `scripts/compiled-css-targets.txt` must be listed.
- **The lockstep version comes from the lock, never from npm.** The test's own comment
  names the remedy: `nix eval --inputs-from . nixpkgs#playwright-driver.version`, then
  the constant, `package.json` and the lockfile in one commit. `npm install
  playwright-core@<that version> --save-exact` keeps the lockfile consistent; a bare
  install takes npm's latest and breaks the step.
- **A pull request's checks read its merge commit.** A red base turns every open pull
  request red on the same jobs, `gh run rerun` keeps the old merge ref, and the repair
  is `gh pr update-branch` (a merge commit on the branch, no force push).
- **A commit's pre-commit format step can undo a staged fix.** The first repair commit
  staged the recompiled stylesheet; the hook expanded it again, the commit carried
  nothing of it, and only `git show --stat HEAD` showed the truth. Read the commit,
  not the working tree, before the message claims a file.
- **The guard exists (#146, `eb410b42`).** `TestCompiledCSSOutputsArePrettierIgnored`
  reads the targets list and fails naming an output `.prettierignore` does not
  list; red on a dropped ignore line and on an unlisted new target. TODO #689 is
  closed; #690 (the site golden flake under load) stays open.

## 2026-12-24 — a status report is published in the run that writes it (§statuspublish)

- **What went wrong.** The 06:35 report was finished at 12:50 CET and sat in a side
  worktree until 17:39 CET. Two rules say wait: the harness (never commit or push
  without a word) and the status-report skill's Crush branch (skip the commit, the
  daemon picks the file up). The daemon watches the main checkout only, and that was
  on another session's branch. It took "merge things" to move the report.
- **The loop that works, about 40 minutes for a documentation change.** Worktree off
  `origin/master`; write the report; pre-flight the new living lines in a clean
  extraction of the tree (`docs-gates freshness . --pre-flight` on stdin); add the
  rows and the arrows; strike what is done in the earlier report; `docs-gates run .`,
  `docs-gates rows`, the `utils` guards and `dprint check`; one commit; push; pull
  request; `gh pr checks --watch`; `gh pr merge --rebase --delete-branch`; compare the
  two trees; remove the worktree. Two rounds of CI are nine minutes.
- **A finding with a three-command fix is done, not rowed.** The main checkout sat on
  a feature branch and a four-day-old worktree held `master`, so `git switch master`
  failed for the owner (`fatal: 'master' is already used by worktree`). The fix:
  `git -C <stale worktree> switch --detach` (it changes no file), `git switch master`,
  `git merge --ff-only origin/master`.
  - **The main checkout reads `master`; a session that edits works on a branch or in a worktree.** The
    switch above let the owner onto `master` in that checkout, and so pointed the daemon's next sweep at
    `master`. The section on the red master (`§masterred1224`) tells that night; TODO row 712 carries
    the rule.
- **Read what a foreign worktree holds before calling it foreign.** Its one untracked
  file was a status report nobody committed (2026-12-19 21-14): no gate saw it and its
  next steps were never harvested.
- **Assert before write.** A reflow script corrupted a paragraph and the content check
  ran after the write; the copy taken before the run restored it. A replace script
  asserts the old text first, writes second, and greps the result.
- **A rebase merge needs a linear branch.** `gh pr update-branch` adds a merge commit,
  and GitHub's rebase merge then answers "Pull Request has merge conflicts" (PR #147,
  2026-12-24) although the tree merges cleanly. When the base moved, cherry-pick the
  commits onto a new branch at the tip and open a new pull request (#148); no force
  push is needed.
- **A pipeline hides the exit code of the step before a push.**
  `git cherry-pick … | tail -2 && git push` pushed a branch that held nothing but
  `master`: the conflicted cherry-pick reported through `tail`, and the chain went on.
  Read `git log -1` and `git status` in their own command before every push.
- **A strike closes after the item text, never inside a code span.** Item 20 of the
  archived 2026-10-02 12-43 report carried its verdict inside an open code span since
  2026-10-03. dprint 0.64.3, the formatter of the 2026-12-16 toolchain input, rewrote
  the line and stripped the spaces around two code spans; `docs-annotate` fails on that
  form (`F/spacing`), and a line restored by hand is undone by the next format run. The
  repair closes the strike after the item text; formatter and gate both pass.
- **A status report is finished and merged in one sitting.** The 20-08 report was
  written across five interruptions and reconciled five times with a `master` that
  moved by twelve commits and a release (PR #144, #147, #148). Verify counts and the
  state line right before the commit, and merge while the tip is the one the report
  read.
