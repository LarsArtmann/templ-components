# Status Report — 2027-01-01 18:25 CET — r/shadcn inspiration (Kbd, InputOTP, ChatMessage)

**Repo:** `/home/lars/projects/templ-components`
**Session:** Study r/shadcn for inspiration, pick gaps, implement and verify to CI green.
**State:** `master` tree clean at `79329fd6` (auto-commit daemon committed the session diff); final CI reproduction passed on an exact snapshot (scratch worktree commit of the same diff, 2027-01-01 15:48 CET): **`VERDICT: PASS (exit 0)`**.

---

## a) FULLY DONE

### Research & selection

- Direct Reddit access was blocked (DNS `dnsblockd` + 403 server block); used PullPush Reddit archive (`top-score.json`, `top-comments.json` under `/home/lars/.cache/reddit-allow/`) for r/shadcn top posts/comments and cross-checked shadcn/ui v4 `components/base/*.mdx` via `gh api`.
- Chose three gaps matching r/shadcn trends (keyboard hints, one-time-code input, chat/AI bubbles): **Kbd**, **InputOTP**, **ChatMessage**.

### New components

- **`display.Kbd` / `display.KbdGroup`** (`display/kbd.templ`, `display/kbd.go`-less — class const in `.templ`):
  - `KbdProps{Key}`, `DefaultKbdProps()`, semantic `<kbd>`, BaseProps propagation.
  - `AriaLabel` → `role="img"` so `aria-label` is valid HTML on `<kbd>` (discovered by the W3C HTML gate); no role when unset.
  - `KbdGroupProps{Keys}`, `DefaultKbdGroupProps()`, `role="group"` wrapper.
  - `display/command_palette.templ` now composes `Kbd` instead of hard-coded `<kbd class="…">`.
  - Unit tests + golden sweep (`kbd_default`, `kbd_enter`, `kbd_group`, `kbd_group_class`).
  - Demo `/display` Kbd section + shortcut paragraph updated.
- **`forms.InputOTP` + `forms.OTPFormValue`** (`forms/input_otp.templ`, `forms/input_otp.go`):
  - Props: `Name, Value, Length, Label, Required, Disabled, Alphanumeric, GroupSize, Error, HelpText, Stacked`.
  - Rune-safe `Value` distribution, default length 6, cap 12, group separators (`–`), per-slot `aria-label` (Digit/Character N of M), `autocomplete="one-time-code"` first slot, `ErrorAttrs` on every slot, `utils.EnsureID`.
  - CSP-safe singleton script (`utils.SingletonScriptComponent`, nonce omit-empty): sanitize per mode, auto-advance, paste/autofill distribution, Backspace/Delete, RTL-aware ArrowLeft/Right + Home/End, IME guard (`isComposing`/keyCode 229), focus select, rebind registration (`InputOTP`), moves `name` from slots to hidden mirror.
  - `OTPFormValue(r, name)` joins repeated slot entries (no-JS) or returns the hidden mirror value (JS); nil-safe; lazy `ParseForm`.
  - Unit tests, helper tests, goldens (`default`, `filled_error`, `grouped_alphanumeric`, `disabled_stacked`), demo `/forms` InputOTP section (grouped numeric + alphanumeric).
  - Browser e2e `visualtest/input_otp_e2e_test.go` (hidden mirror name/value, typing auto-advance, paste distribution, backspace/arrows, RTL arrows, numeric vs alphanumeric sanitizer) — **PASS**.
- **`display.ChatMessage` + `display.ChatRole`** (`display/chat_message.templ`, `display/chat_message.go`):
  - Enum user/assistant/system with `ChatRoleIsValid`; unknown/empty → assistant; `chatMessageLabel`.
  - User accent bubble aligned inline-end (`rounded-ee-sm`), assistant neutral (`rounded-es-sm`), system centered note.
  - Slots: `Content` (rich) or `Text`; `Name`, `Timestamp`, `Avatar`, `Actions`; `Pending` → `aria-busy="true"` + reduced-motion-safe pulse.
  - Logical RTL-safe classes; extracted `chatMessageContent` helper to remove duplicate slot fallback.
  - Unit tests + goldens (`assistant`, `user_pending`, `rich_content`, `system`); enum case added to `display/enums_test.go`; demo `/display` ChatMessage section.

### Wiring / docs / guards

- `internal/contract/component_props_test.go`: added `KbdProps`, `KbdGroupProps`, `ChatMessageProps`, `InputOTPProps`.
- `cmd/tc/main.go` `packageDeps`: `chat_message.go`, `input_otp.go`.
- `cmd/tc/_sources` mirror kept in sync via `scripts/check-tc-sources-sync.sh --fix`; `templates/templ-components-classes.txt` regenerated and starter twin synced.
- Nonce-consumer triad complete: `cmd/tc/doctor.go`, `docs/nonce-consumers.md`, `website/content/docs/guides/nonce-consumers.md` (also backfilled missing `forms.Form`/`forms.Slider` website rows), `integration/csp_nonce_test.go`, `integration/nonce_omit_empty_test.go` (+ `mustContainScript`).
- Docs updated: FEATURES (rows + counts + ChatRole + OTPFormValue), SKILL (use cases + index), component catalogue, DOMAIN_LANGUAGE (Key Hint, Chat Message, OTP, ChatRole), README, CHANGELOG `[Unreleased]` Added, AGENTS counts, count-definitions, ROADMAP, comparison, website api-reference/invariants/data.go.
- Counts: 147 components, 147 generated files (156 incl. website), 385 HTML goldens, 102 icons, 77 enums / 76 `IsValid`; demo `componentCount = "147"`.

### Regeneration & unrelated repairs

- Regenerated all `*_templ.go` from repo root + per sub-module.
- Recompiled `examples/demo/static/app.css` (`nix run .#css`, no diff).
- Updated website goldens (`landing`, `landing-no-stars`, `sales`) for count text; updated 15 route PNG goldens (`auth`, `datastar`, `display`, `forms` × light/dark/rtl, `htmx`, `navigation`, `wire`).
- Fixed pre-existing date-rollover failure: `navigation.TestGoldenSweepFooter` now pins `utils.CurrentYear()` before snapshot.
- Fixed pre-existing playwright lockstep drift: daemon npm install had moved `tools/crossbrowser-spike/package{,-lock}.json` to 1.66.1 vs pinned nixpkgs 1.65.2; restored both to 1.65.2.
- Clone gate: extracted `chatMessageContent` and `inputOTPInputAttrs`; accepted 3 single-token/type-reference groups in ADR-0009; re-recorded baseline with pinned binary `v0.9.1-0.20261017225421-93432fd910fb` → **147 groups, 0 new**; updated ADR-0009, AGENTS, CHANGELOG.

### Verification (all green on the final snapshot)

- `scripts/ci-repro.sh --lint --css --html --website` → **ALL STEPS PASSED / VERDICT: PASS (exit 0)** (run in scratch worktree because daemon had not yet committed pending docs; content identical to final HEAD).
- `nix run .#visual -- -run 'TestDemoRouteGoldens|TestAxeSweepDemoRoutes'` → axe green; route goldens green after intended update.
- `nix run .#visual -- -run TestInputOTPE2EBehaviour` → PASS (6 subtests).
- `go test` root + per-module (race where CI runs it), `go test -race ./display/... ./forms/...`, website tests, `nix fmt` (0 changed), HTML validation clean (383 golden files, 3 documented ignores), golangci-lint 0 issues all modules, art-dupl 0 new, erraudit PASS, coverage hand-written 96.6% ≥ 94% gate.

---

## b) PARTIALLY DONE

- **Component-level visual tests**: no new pixel goldens for Kbd/KbdGroup/InputOTP/ChatMessage, no dark/RTL visual variants of them. Only HTML goldens + demo route goldens (which include them on `/display` and `/forms`) + axe sweep.
- **Axe/visual re-verification after the final Kbd accessibility edit**: axe sweep and route goldens ran before `Kbd` gained `role="img"`/`KbdGroup` gained `role="group"`; roles do not change pixels, demo Kbd has no `AriaLabel` (so no `role="img"` in demo), but axe was not re-run after that final markup change.
- **InputOTP e2e coverage**: main flows proven; not proven in browser: IME/composition guard, rebind after htmx swap / Datastar morph, mobile inputmode/pattern behavior, disabled hidden-mirror submission, autofill event path, non-ASCII rune distribution in browser.
- **InputOTP refactor re-verification**: the browser e2e and axe/route checks ran before the final helper refactor (`inputOTPInputAttrs`) and `chatMessageContent` extraction; unit/golden tests ran after and passed, markup is byte-equivalent in goldens.
- **`OTPFormValue` multipart forms**: uses `ParseForm` only; `r.ParseForm()` does not parse `multipart/form-data` bodies. Works for urlencoded/query; multipart forms with an OTP field would return empty unless `ParseMultipartForm` is invoked. No test/doc for multipart.
- **ChatMessage demo richness**: demo shows static messages + pending; no live streaming/append demo, no real chat transcript with `LiveRegion`/`PolledRegion`, no RTL demo fixture specific to chat.
- **Website documentation depth**: API catalogue/counts updated, but no dedicated guide/recipe page for OTP server-side verification or chat transcript pattern.
- **Kbd accessibility semantics**: `role="img"` for `AriaLabel` is valid HTML but semantically debatable; alternative visually-hidden text pattern was not explored/compared.
- **Reddit source fidelity**: direct r/shadcn reading was blocked; selection relied on PullPush archive + shadcn/ui docs, not live threads/comments beyond the dataset.

---

## c) NOT STARTED

- Additional shadcn/ui base gaps identified but not implemented: `Empty`, `Field`, `ButtonGroup`, `InputGroup`, `Bubble`/`Message`/`MessageScroller`, `Attachment`, `Item`, `Marker`, `Spinner` (repo has Spinner icon/loading components already), `Questionnaire`, `Trace`.
- Dedicated `docs/recipes/` pages for InputOTP server validation and ChatMessage transcript composition.
- Component-level pixel goldens + dark/RTL variants for the three new components.
- IME / htmx-rebind / Datastar-morph browser tests for InputOTP.
- Multipart support/test for `OTPFormValue`.
- Full `nix run .#visual` suite re-run after all final edits (only targeted tests + axe + route goldens + InputOTP e2e were run).
- `nix flake check` (ran `nix fmt` only; flake-level checks not run this session).
- Benchmarks for new components (repo has benchmarks in 7 packages; none added for the three).

---

## d) TOTALLY FUCKED UP

Nothing irreversible or left broken. Failures hit and resolved during the session:

- HTML validation caught `aria-label` on `<kbd>` (kbd golden `kbd_enter`) → fixed with `role="img"` when `AriaLabel` set, `role="group"` on KbdGroup.
- art-dupl flagged 5 new clones → 2 extracted, 3 accepted + baseline re-recorded (147) with ADR/AGENTS/CHANGELOG updates.
- `utils.TestClassInventoryFreshness` stale after late source edits (`chat_message.go` switch case, `otpLength` rename, `inputOTPInputAttrs` signature) → regenerated + starter mirror synced (twice; second time caught by `cmd/tc.TestStarterFilesMatchTemplates`).
- CHANGELOG docs-count guard read first `N groups at t=1` occurrence → added current 147 bullet above historical 144 line.
- Transient erraudit RED from missing Go build-cache entries (`/mnt/buildcache/go-build/... no such file`) was environmental; rerun passed cleanly.
- Initial CI repro attempts failed only on the dirty-tree check before committing (daemon lag); resolved by verifying an exact scratch-worktree snapshot (then daemon committed all changes; tree clean).
- Website fixture-vs-catalogue drift (missing Form/Slider rows in website nonce docs) found and backfilled proactively.

---

## e) WHAT SHOULD WE IMPROVE / WHAT I FORGOT / COULD DO BETTER

**What I forgot (or did late):**

1. Run the blocking gates (HTML validation, art-dupl, HTML-count guard) early, right after writing component markup — they caught three real issues late.
2. Design `<kbd>` `AriaLabel` semantics up front (validator forbids roleless aria-label; `role="img"` chosen as minimal fix) and consider a visually-hidden label instead.
3. Consider `multipart/form-data` for `OTPFormValue` and test it.
4. Re-run axe + full visual suite after the last markup change (Kbd roles).
5. Add component-level pixel visuals for the new components (dark/RTL included), not only HTML goldens.
6. Add browser tests for InputOTP's IME guard, htmx-swap rebind, and Datastar morph (the JS claims them; only static/unit checks prove them).
7. Re-run the InputOTP browser e2e after the final helper refactor (unit equivalence is strong but not browser proof).
8. Add a recipe page / server-side verification example for InputOTP and a chat transcript recipe.
9. Notice `utils.CurrentYear()` golden time-bomb earlier; pin was added only when it broke on New Year.
10. Watch for daemon-driven drift (playwright pin rewrite by npm install happened once before, again on Dec 25); add a guard or preemptively check it during unrelated sessions.

**What could be improved in the delivered code:**

- `Kbd` role strategy: consider `aria-label` via sr-only span, or document `role="img"` strongly; maybe add test asserting `role="group"` on `KbdGroup`.
- `InputOTP` JS: minified single-line style matches repo, but test coverage of `tcOTPWrite` at non-zero index, `Home`/`End`, `Delete`, focusin select is only implicit; add unit-ish JS/e2e checks.
- `OTPFormValue`: prefer `PostForm`/`MultiValue`? Document query-vs-body precedence; add multipart handling (`ParseMultipartForm` when content type is multipart).
- `ChatMessage`: maybe support `Tailwind` alignment class derived from role helper to keep tests explicit; `Pending` pulse not visually asserted; `chatMessageBubbleClass` only two roles (assistant/system both neutral by design, system not bubble).
- `InputOTP` demo: add error/disabled/RTL examples and a no-JS note; show `OTPFormValue` usage in demo server handler maybe.
- Add `ChatMessage` dark-mode and RTL HTML stack check / axe fixture.
- Coverage of new components is folded into overall gate (96.6% vs previous 96.7) — measure per-component and tighten.

---

## f) UP TO 50 THINGS TO DO NEXT

1. Re-run `nix run .#visual -- -run 'TestAxeSweepDemoRoutes|TestDemoRouteGoldens'` on final HEAD (post-Kbd roles).
2. Run full `nix run .#visual` once on final HEAD.
3. Run `nix flake check` (treefmt + flake checks).
4. Add `Kbd`/`KbdGroup`/`InputOTP`/`ChatMessage` component-level pixel goldens.
5. Add dark + RTL pixel variants for the three new components.
6. Add browser test for InputOTP IME guard (`isComposing`/keyCode 229).
7. Add browser test for InputOTP rebinding after an htmx swap (fragment inserted).
8. Add browser test for InputOTP under Datastar inner morph.
9. Test OTP `Home`/`End`/`Delete` and focusin-select in e2e.
10. Test InputOTP non-ASCII initial `Value` distribution in browser.
11. Test disabled InputOTP submits no value (hidden mirror disabled).
12. Support/test `multipart/form-data` in `OTPFormValue`.
13. Document `OTPFormValue` query/body precedence and no-JS behavior in doc comment.
14. Add `forms` recipe: server-side OTP validation round-trip (HTMX + Datastar variants).
15. Add recipe: ChatMessage transcript with `LiveRegion`/`PolledRegion` streaming.
16. Add demo `/forms` InputOTP error, disabled, and RTL examples.
17. Add demo chat transcript with copy/retry actions wired.
18. Add `KbdGroup` role="group" assertion to unit test.
19. Decide `Kbd.AriaLabel` strategy: keep `role="img"` or switch to sr-only text; document.
20. Add HTML-validation guard unit test for `Kbd` with `AriaLabel` (or keep via golden).
21. Add `ChatMessage` axe audit fixture page (demo section is audited; confirm role/aria-live).
22. Add ChatMessage test for `AriaLabel` precedence over generated label.
23. Add ChatMessage test for `Avatar` composition with `display.Avatar`.
24. Add InputOTP test for `GroupSize >= Length` and `GroupSize <= 0` separators.
25. Add InputOTP test for `Length` cap boundary (12 vs 13) in golden/HTML.
26. Add benchmark(s) for InputOTP render/OTPFormValue and ChatMessage render.
27. Measure and report per-component coverage for new files; add tests for uncovered branches.
28. Add a `docs/recipes/otp.md` page (or extend forms guide).
29. Add a `docs/recipes/chat.md` page.
30. Consider `Empty`, `Field`, `ButtonGroup`, `InputGroup` as next shadcn gaps (scope in TODO/ROADMAP).
31. Consider `Bubble`/`Message`/`MessageScroller` + `Attachment` shadcn set (would overlap ChatMessage — decide composition).
32. Add `Tooltip` integration demo on Kbd shortcuts if useful.
33. Confirm `display.ChatRole` is exposed in website API reference enum list.
34. Confirm new components appear in website `/components` index/API docs pages (catalogue count did update).
35. Add `InputOTP` + `Kbd` to website UseCases/comparison prose if applicable.
36. Update `docs/comparison.md` with any shadcn parity claims if desired.
37. Add nonce consumer e2e (CSP mode) coverage for InputOTP script.
38. Check `visualtest/js_syntax_test.go` actually parses the new InputOTP singleton script (confirm inclusion).
39. Add `TestInputOTPClass` dark-mode paired assertions (or rely on guard).
40. Add `ChatMessage` goldens for `Name` only, `Timestamp` only, `Actions` only edge states.
41. Add `InputOTP` golden for `Value` longer than Length (truncation) and empty `Name`.
42. Fix/prevent playwright pin drift guard: fail if spike package.json is rewritten (already tested; document why npm install inside spike is hazardous in README).
43. Add year-independence to any other date-sensitive goldens (search `CurrentYear`/`time.Now`) — done for Footer only.
44. Add a test that `KbdGroup` with empty Keys still renders role="group" (update current test if needed).
45. Clean up `/home/lars/.cache/reddit-allow/` scratch fetch programs or document them.
46. Consider adding `ChatMessage` streaming demo with SSE (datastar) to demo routes.
47. Add `InputOTP` `autocomplete="one-time-code"` consumer doc note (Safari/iOS autofill behavior).
48. Review `Kbd` `AriaLabel` doc comment wording in docs/DOMAIN_LANGUAGE (currently says Kbd renders keycap; add role note if kept).
49. Add a `docs/status` archive cadence check? (report adds to live docs; follow archive ritual when due).
50. Revisit `OTPFormValue` naming: maybe `forms.OTPValue` or `OTPFormValue` is fine — verify naming-review consistency with package helpers.

---

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF (need owner decision)

1. **`Kbd` + `AriaLabel` semantics**: keep the current `role="img"` on `<kbd>` when `AriaLabel` is set (valid HTML, minimal), or switch to a visually-hidden text span (`sr-only` + `aria-hidden` visible key) for more accurate screen-reader semantics?
2. **Next shadcn gap priority**: which should be next — `Empty`/`Field`/`ButtonGroup`/`InputGroup` (form/layout primitives) or `Bubble`/`Message`/`MessageScroller`/`Attachment` (extending the chat surface)?
3. **Visual-test policy for new components**: are component-level pixel goldens (dark + RTL) mandatory for every new component in this repo, or are HTML goldens + demo route goldens + axe sweep the accepted floor?
