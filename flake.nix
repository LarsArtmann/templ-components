{
  description = "Reusable UI components for Go web apps — templ + Tailwind CSS v4 + HTMX";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    # NOTE (2026-09-09): `nixpkgs-go` (the separate rolling input that once
    # insulated the Go toolchain from the locked nixpkgs while shipping the
    # GO-2026-5972/6089/6090 fixes) is FOLDED back into `nixpkgs` — both
    # inputs had locked the identical rev, so the split no longer insulated
    # anything. Re-split deliberately if pkgs.templ (v0.3.1020 generate
    # pin, see AGENTS.md) and pkgs.go_1_27 versioning diverge again.
    # Separate nixpkgs pin for Chromium. Visual regression tests are
    # pixel-sensitive: a Chromium major bump can shift font AA, sub-pixel
    # layout, or rendering timings enough to flip goldens. Pinning Chromium
    # to its own nixpkgs revision (updated independently and deliberately)
    # insulates the visual goldens from routine `nix flake update` bumps.
    # To update: change the rev below to a nixpkgs commit with the desired
    # Chromium, run `nix flake lock`, then `nix run .#visual -- -update`.
    nixpkgs-chromium.url = "github:NixOS/nixpkgs/148bab9c1c3c53136ecb44a6ea356a0ed5b39b06";
    # Separate nixpkgs pin for golangci-lint (2026-12-22). The workflows
    # install the pinned upstream release the day it ships, while the
    # toolchain input moves deliberately and lags: a skew between the two
    # blocks every dev-shell commit (scripts/check-lint-config.sh), and
    # moving the whole toolchain input for a linter release also turns over
    # playwright-driver, fontconfig and the rest of the shell. The dev shell
    # takes its linter from the rev below, which must ship the version the
    # workflows pin. To update: point the rev at a nixpkgs commit that ships
    # the new version, run `nix flake lock`, and change both workflow pins in
    # the same commit.
    nixpkgs-golangci.url = "github:NixOS/nixpkgs/23bf3288d87fd6d46b0f2ef6e7050b770839f5d6";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      self,
      flake-parts,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems, Linux-only: the visual tooling (ogshot) needs
      # Chromium, which nixpkgs does not ship for darwin; and nixpkgs 26.11
      # (nixos-unstable) dropped x86_64-darwin entirely, so the former
      # github:nix-systems/default input (which still lists it) made
      # `nix flake check` fail unconditionally.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      # treefmt-nix provides the `treefmt` config module and a `formatter` app
      # automatically (replacing the former bare `formatter = pkgs.nixfmt;`).
      imports = [ inputs.treefmt-nix.flakeModule ];

      perSystem =
        {
          config,
          lib,
          pkgs,
          inputs',
          ...
        }:
        let
          # Go toolchain from nixpkgs (folded from the former nixpkgs-go
          # input, 2026-09-09 — identical locked rev at fold time); the
          # security fixes GO-2026-5972/6089/6090 are in this rev.
          goToolchain = inputs'.nixpkgs.legacyPackages.go_1_27;
          # golangci-lint comes from its own pin (see the input comment). Its
          # version must equal the one the workflows install; scripts/check-
          # lint-config.sh asserts it, so local `nix run .#lint` and CI run
          # the same scanner.
          golangciLint = inputs'.nixpkgs-golangci.legacyPackages.golangci-lint;

          # templ GENERATOR: built from the true upstream v0.3.1118 tag (the
          # latest release; moved here from v0.3.1100 on 2026-12-01 as ONE event
          # with every go.mod pin and the full regeneration). nixpkgs lags at a
          # 0.3.1020-era build whose version string cannot be trusted, and the
          # zero-diff-generate invariant demands the shell generator == every
          # go.mod pin (TODO #335 window, executed 2026-11-04 on v0.3.1100).
          # Both tags ship a STALE vendor/ directory (modules.txt vs go.mod), so
          # buildGoModule must remove it and vendor from go.mod directly.
          templGen = (pkgs.buildGoModule.override { go = goToolchain; }) {
            pname = "templ-gen";
            version = "v0.3.1118";
            src = pkgs.fetchFromGitHub {
              owner = "a-h";
              repo = "templ";
              rev = "v0.3.1118";
              hash = "sha256-4ARBfwLD37FSCC3pgYWomsXRThl8NkHLte8awD0/Ddo=";
            };
            vendorHash = "sha256-SI3Y7eqw+sLvBmRi7r4Oc30ovIKvFRGxdXF8fyKog9g=";
            postPatch = "rm -rf vendor";
            subPackages = [ "cmd/templ" ];
          };
        in
        {
          devShells.default = pkgs.mkShellNoCC {
            packages = with pkgs; [
              goToolchain
              gopls
              golangciLint
              templGen
              tailwindcss_4
              # Same version the #lint app and CI use, so `actionlint` works
              # directly in the dev shell (2026-09-08: it was only inside the
              # lint app's runtimeInputs — `nix shell nixpkgs#actionlint` was
              # needed for ad-hoc workflow checks).
              actionlint
              # govulncheck must run in THIS shell, not `nix run nixpkgs#…`:
              # outside it the scan driver is nixpkgs' default go (1.26),
              # which pulls toolchain go1.27.0 in through GOTOOLCHAIN=auto
              # and emits "package requires newer Go version go1.27"
              # warnings for every repo package instead of scanning
              # (BuildFlow govulncheck findings, 2026-10-08). Here go_1_27
              # is on PATH, so the driver matches the scanned code.
              govulncheck
            ];
            shellHook = ''
              # GOEXPERIMENT=jsonv2: required until Go 1.27 stabilizes it.
              # GOWORK is now ON: go.work lists all 7 modules (root, utils,
              # icons, errorpage, charts/echarts, datastar, htmx) + visualtest.
              # Use GOWORK=off only for per-module isolation testing.
              export GOEXPERIMENT=jsonv2
            '';
          };

          apps = {
            test = {
              type = "app";
              meta.description = "Run all tests with race detector (all modules via go.work)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-tests";
                  runtimeInputs = [ goToolchain ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    go test ./... -count=1 -race
                  '';
                }
              );
            };

            lint = {
              type = "app";
              meta.description = "Run golangci-lint across all modules";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-lint";
                  runtimeInputs = [
                    golangciLint
                    # Same version CI pins (.github/workflows/ci.yaml Actionlint
                    # step) so local `nix run .#lint` and CI agree on workflow
                    # findings.
                    pkgs.actionlint
                  ];
                  text = ''
                    # golangci-lint does not support go.work workspace mode.
                    # Lint each module independently with GOWORK=off.
                    export GOEXPERIMENT=jsonv2
                    echo "==> Linting root module..."
                    GOWORK=off golangci-lint run ./display/... ./feedback/... ./forms/... ./integration/... ./layout/... ./navigation/... ./recipes/... ./internal/... ./cmd/...
                    echo "==> Linting utils module..."
                    (cd utils && GOWORK=off golangci-lint run ./...)
                    echo "==> Linting icons module..."
                    (cd icons && GOWORK=off golangci-lint run ./...)
                    echo "==> Linting errorpage module..."
                    (cd errorpage && GOWORK=off golangci-lint run ./...)
                    echo "==> Linting charts/echarts module..."
                    (cd charts/echarts && GOWORK=off golangci-lint run ./...)
                    echo "==> Linting datastar module..."
                    (cd datastar && GOWORK=off golangci-lint run ./...)
                    echo "==> Linting htmx module..."
                    (cd htmx && GOWORK=off golangci-lint run ./...)
                    echo "==> Actionlint (GitHub Actions workflows)..."
                    actionlint
                  '';
                }
              );
            };

            build = {
              type = "app";
              meta.description = "Regenerate templ + build all packages";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-build";
                  runtimeInputs = [
                    goToolchain
                    templGen
                  ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    find . -name '*_templ.go' -print0 | xargs -0 rm
                    templ generate ./...
                    # Submodules regenerate from INSIDE with GOWORK=off: a
                    # root-only generate writes repo-root-relative FileName
                    # metadata into them (the corruption class
                    # TestGeneratedFileNameRoots guards against).
                    for mod in utils icons errorpage charts/echarts datastar htmx visualtest website; do
                      (cd "$mod" && GOWORK=off templ generate ./...)
                    done
                    go build ./...
                    echo "Build successful."
                  '';
                }
              );
            };

            verify = {
              type = "app";
              meta.description = "Full verification: generate + build + test + lint (all modules)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-verify";
                  runtimeInputs = [
                    goToolchain
                    golangciLint
                    templGen
                  ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    echo "==> Regenerating templ..."
                    find . -name '*_templ.go' -print0 | xargs -0 rm
                    templ generate ./...
                    # Submodules regenerate from INSIDE with GOWORK=off (see
                    # the build app note: root-only generate corrupts their
                    # FileName metadata; TestGeneratedFileNameRoots guards).
                    for mod in utils icons errorpage charts/echarts datastar htmx visualtest website; do
                      (cd "$mod" && GOWORK=off templ generate ./...)
                    done
                    echo "==> Building (workspace)..."
                    go build ./...
                    echo "==> Testing (workspace)..."
                    go test ./... -count=1
                    echo "==> Per-module GOWORK=off isolation tests..."
                    for mod in utils icons errorpage charts/echarts datastar htmx; do
                      echo "  -> $mod"
                      (cd "$mod" && GOWORK=off go test -count=1 ./...)
                    done
                    echo "==> Testing visualtest module..."
                    (cd visualtest && GOWORK=off GOEXPERIMENT=jsonv2 go test -count=1 ./...)
                    echo "==> Linting per-module..."
                    echo "  -> root"
                    GOWORK=off golangci-lint run ./display/... ./feedback/... ./forms/... ./integration/... ./layout/... ./navigation/... ./recipes/... ./internal/... ./cmd/...
                    for mod in utils icons errorpage charts/echarts datastar htmx; do
                      echo "  -> $mod"
                      (cd "$mod" && GOWORK=off golangci-lint run ./...)
                    done
                    echo "==> All checks passed."
                  '';
                }
              );
            };

            coverage = {
              type = "app";
              meta.description = "Run tests with coverage report (all modules)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-coverage";
                  runtimeInputs = [ goToolchain ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    echo "=== Root module ==="
                    go test ./... -count=1 -coverprofile=coverage.out
                    go tool cover -func=coverage.out | tail -1
                    for mod in utils icons errorpage charts/echarts datastar htmx; do
                      echo "=== $mod ==="
                      (cd "$mod" && go test ./... -count=1 -coverprofile=coverage.out && go tool cover -func=coverage.out | tail -1)
                    done
                  '';
                }
              );
            };

            css = {
              type = "app";
              meta.description = "Recompile the demo CSS (examples/demo/static/app.css) via tailwindcss --minify";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-css";
                  runtimeInputs = [ pkgs.tailwindcss_4 ];
                  text = ''
                    tailwindcss \
                      --input examples/demo/demo.css \
                      --output examples/demo/static/app.css \
                      --minify
                    echo "CSS compiled: examples/demo/static/app.css"
                  '';
                }
              );
            };

            visual = {
              type = "app";
              meta.description = "Run pixel-level visual regression tests (headless Chromium via chromedp)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-visual";
                  runtimeInputs = [
                    goToolchain
                    # fc-match for the font diagnostics below.
                    pkgs.fontconfig
                    # Use Chromium from the pinned nixpkgs-chromium input (not the
                    # main nixpkgs) so visual goldens don't shift on routine
                    # `nix flake update`. Update deliberately: see nixpkgs-chromium
                    # input comment in flake.nix.
                    inputs'.nixpkgs-chromium.legacyPackages.chromium
                    # website/dist build for the site-route tests (build.sh needs
                    # the Tailwind v4 CLI; the site SSG runs via go run).
                    pkgs.tailwindcss_4
                    pkgs.bash
                  ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    # visualtest is its own module with a local replace directive;
                    # the parent go.work would shadow it, so disable workspace mode.
                    export GOWORK=off
                    export CHROMEDP_CHROME_PATH="${inputs'.nixpkgs-chromium.legacyPackages.chromium}/bin/chromium"
                    # Build the website dist: the site-route tests (goldens, axe
                    # sweep, touch-target/reflow audits) hard-fail without it —
                    # CI treats skips as failures, so a missing dist must never
                    # degrade into a skip. SITE_SKIP_STARS pins the stars badge
                    # to its fallback so a live GitHub count can't drift
                    # between dist rebuilds and flake the route goldens.
                    SITE_SKIP_STARS=1 bash website/build.sh
                    # Font determinism: the demo CSS declares Inter, JetBrains
                    # Mono, and Space Grotesk (headings). Neither dev machines
                    # nor CI runners reliably have them installed, and host
                    # fontconfig resolves the fallbacks differently in every
                    # environment, which shifted text rendering and flipped
                    # goldens between local and CI.
                    #
                    # Fix: a FULLY PURE fonts.conf. Note: pkgs.makeFontsConf is
                    # unsuitable here — it includes /etc/fonts/conf.d and impure
                    # FHS/profile font dirs by default, reintroducing exactly
                    # the host drift this pin exists to eliminate. This conf
                    # lists only nix store font directories, so rendering is
                    # identical on every machine. Space Grotesk is not in nixpkgs
                    # (headings fall back to Inter, next in the CSS stack) and
                    # the jetbrains-mono derivation is currently broken upstream
                    # (gftools dependency fails; mono text falls back to DejaVu
                    # Sans Mono). DejaVu covers glyphs Inter lacks.
                    #
                    # After changing the font list, regenerate ALL goldens:
                    #   nix run .#visual -- -update
                    export FONTCONFIG_FILE="${pkgs.writeText "tc-visual-fonts.conf" ''
                      <?xml version="1.0"?>
                      <!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
                      <fontconfig>
                        <dir>${pkgs.inter}</dir>
                        <dir>${pkgs.dejavu_fonts}</dir>
                        <cachedir>/tmp/tc-visualtest-fontconfig-cache</cachedir>
                      </fontconfig>
                    ''}"
                    cd visualtest
                    # Font guard: under the pinned FONTCONFIG_FILE every CSS
                    # generic must resolve to Inter (Space Grotesk and JetBrains
                    # Mono are absent, so headings and code fall back to it).
                    # If a generic resolves to anything else, the pure pin is
                    # broken (host fonts leaked in) and goldens WILL shift, so
                    # fail fast with a clear message instead of pixel diffs.
                    for family in sans-serif serif monospace; do
                      result=$(fc-match "$family")
                      echo "font pin: $family -> $result"
                      case "$result" in
                        Inter*) ;;
                        *)
                          echo "ERROR: $family resolves away from Inter ($result)." >&2
                          echo "The pure fontconfig pin is broken; fix fonts.conf before trusting goldens." >&2
                          exit 1
                          ;;
                      esac
                    done
                    # Forward extra args (e.g. -update, -run TestButtons) to go test.
                    go test ./... -count=1 "$@"
                  '';
                }
              );
            };

            visual-update = {
              type = "app";
              meta.description = "Regenerate visual goldens under the pinned font/browser env (implies -update; extra args forward to go test, e.g. -- -run TestErrorPage)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-visual-update";
                  runtimeInputs = [ pkgs.nix ];
                  text = ''
                    exec nix run .#visual -- -update "$@"
                  '';
                }
              );
            };

            shots = {
              type = "app";
              meta.description = "Capture full-page demo screenshots (light + dark) for manual visual inspection";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-shots";
                  runtimeInputs = [
                    goToolchain
                    inputs'.nixpkgs-chromium.legacyPackages.chromium
                  ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    export GOWORK=off
                    export CHROMEDP_CHROME_PATH="${inputs'.nixpkgs-chromium.legacyPackages.chromium}/bin/chromium"
                    # Requires a running demo server (PORT=8901 go run ./examples/demo
                    # from the repo root, or pass -base to point elsewhere).
                    # All args are forwarded to the shots tool (-base/-out/-mode/-width/-page).
                    cd visualtest
                    exec go run ./tools/shots "$@"
                  '';
                }
              );
            };

            ogshot = {
              type = "app";
              meta.description = "Render the /sales social-preview OG card (1200x630 PNG) into website/public/og/";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-ogshot";
                  runtimeInputs = [
                    goToolchain
                    inputs'.nixpkgs-chromium.legacyPackages.chromium
                  ];
                  text = ''
                    export GOEXPERIMENT=jsonv2
                    export GOWORK=off
                    export CHROMEDP_CHROME_PATH="${inputs'.nixpkgs-chromium.legacyPackages.chromium}/bin/chromium"
                    # Requires a built website dist (nix develop -c bash website/build.sh).
                    # All args are forwarded to the ogshot tool (-dist/-out).
                    cd visualtest
                    exec go run ./tools/ogshot "$@"
                  '';
                }
              );
            };

            # M13 diagnostic lane (plan 2026-10-15): 3-engine Playwright
            # screenshots of every demo route. Findings lane — produces
            # artifacts + an error report and NEVER gates CI (guardrail 1:
            # never two pixel suites; adoption gated on ⫱G1).
            crossbrowser = {
              type = "app";
              meta.description = "3-engine (Chromium/Firefox/WebKit) demo screenshot diagnostics via Playwright — findings, never gates (⫱G1)";
              program = pkgs.lib.getExe (
                pkgs.writeShellApplication {
                  name = "run-crossbrowser";
                  runtimeInputs = [
                    goToolchain
                    pkgs.nodejs
                    pkgs.nix
                    pkgs.fontconfig
                  ];
                  text = ''
                    set -e
                    # 1. Version-matched browser binaries from the LOCKED
                    #    nixpkgs. Playwright hardcodes browser revision numbers
                    #    per release — tools/crossbrowser-spike/package.json
                    #    MUST stay pinned to the same playwright version
                    #    (lockstep rule, see that README).
                    export PLAYWRIGHT_BROWSERS_PATH=/tmp/tc-pw-browsers
                    nix build --inputs-from . nixpkgs#playwright-driver.browsers -o "$PLAYWRIGHT_BROWSERS_PATH"
                    export PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS=true
                    # 2. The same pure fontconfig pin as the visual app —
                    #    engine captures must not shift with host fonts
                    #    (determinism pass, plan μ51).
                    export FONTCONFIG_FILE="${pkgs.writeText "tc-crossbrowser-fonts.conf" ''
                      <?xml version="1.0"?>
                      <!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
                      <fontconfig>
                        <dir>${pkgs.inter}</dir>
                        <dir>${pkgs.dejavu_fonts}</dir>
                        <cachedir>/tmp/tc-crossbrowser-fontconfig-cache</cachedir>
                      </fontconfig>
                    ''}"
                    # 3. Demo binary (target the local binary DIRECTLY; the
                    #    spike never runs against a proxied URL) + node deps.
                    export GOEXPERIMENT=jsonv2
                    export GOWORK=off
                    go build -o /tmp/tc-crossbrowser-demo ./examples/demo
                    PORT=8094 /tmp/tc-crossbrowser-demo &
                    DEMO_PID=$!
                    trap 'kill "$DEMO_PID" 2>/dev/null || true' EXIT
                    sleep 1
                    cd tools/crossbrowser-spike
                    npm install --no-save >/dev/null
                    # 4. Shoot every route in all three engines (light theme,
                    #    pinned via localStorage before any page script runs).
                    for engine in chromium firefox webkit; do
                      node screenshot.mjs --engine "$engine" --base http://localhost:8094 --theme light
                    done
                  '';
                }
              );
            };
          };

          # treefmt: format .nix (nixfmt) and .go (gofumpt + goimports).
          # gofumpt (not gofmt) aligns with .golangci.yml's gofumpt linter,
          # preventing a latent conflict where treefmt and golangci-lint
          # disagree on formatting.
          # Generated *_templ.go files are excluded — they are templ output and
          # must not be hand-reformatted (would cause perpetual churn vs the
          # generator). Format enforcement runs via `nix flake check` (see checks
          # below) and `nix fmt`.
          treefmt = {
            settings.excludes = [
              "**/*_templ.go"
              "website/**"
              "examples/demo/static/**"
            ];
            programs = {
              nixfmt.enable = true;
              gofumpt.enable = true;
              goimports.enable = true;
            };
            # goimports (gotools) shells out to `go` at format time. The go
            # treefmt-nix puts on the wrapper's PATH is older than the go.mod
            # floor (bare `go 1.27`), so GOTOOLCHAIN=auto tried to DOWNLOAD
            # go1.27.0 inside the network-free check sandbox (found live
            # 2026-10-08 while re-verifying the BuildFlow nix-build skip).
            # Pin the formatter's go to goToolchain + force offline env, the
            # cqrs-htmx pattern: GOTOOLCHAIN=local satisfies the floor locally
            # or fails fast, and GOPROXY=off makes import resolution fail fast
            # so goimports falls back to stdlib-only fixing.
            settings.formatter.goimports.command = lib.mkForce (
              lib.getExe (
                pkgs.writeShellApplication {
                  name = "goimports-offline";
                  runtimeInputs = [
                    goToolchain
                    inputs'.nixpkgs.legacyPackages.gotools
                  ];
                  text = ''
                    export GOTOOLCHAIN=local
                    export GOPROXY=off
                    exec goimports "$@"
                  '';
                }
              )
            );
          };

          # `nix flake check` runs these. format = treefmt verification (catches
          # unformatted nix/go files before they land). build = hermetic
          # templ-generate + go build (catches compile errors without needing a
          # developer shell).
          checks = {
            format = config.treefmt.build.check self;
          };
        };
    };
}
