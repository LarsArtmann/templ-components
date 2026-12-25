package visualtest

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The route-level goldens (#163) pin the ASSEMBLED demo pages — the tier that
// would have caught the recipes-dashboard collapse (component goldens were
// all green while the composed page was broken). The demo binary is built and
// served once for the whole suite; each route is captured full-page (the
// multi-page demo keeps every page short enough for a full capture).
//
// Run via `nix run .#visual`; update goldens with -update.

// routeServer is the demo process demoRouteBase started. It lives for the
// rest of the test process, so only TestMain (stopRouteServer) ends it.
var routeServer *exec.Cmd

// demoRouteBase lazily builds and serves the demo binary once per process;
// all route tests share the server.
var demoRouteBase = sync.OnceValue(func() string {
	binDir, err := os.MkdirTemp("", "tc-route-golden-")
	if err != nil {
		return fmt.Sprintf("TMPDIR-FAILED: %v", err)
	}

	defer os.RemoveAll(binDir)

	bin := filepath.Join(binDir, "tc-demo-route")

	build := exec.CommandContext(
		context.Background(),
		"go",
		"build",
		"-o",
		bin,
		"./examples/demo",
	)
	build.Dir = ".."

	build.Env = append(os.Environ(), "GOEXPERIMENT=jsonv2", "GOWORK=off")

	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Sprintf("BUILD-FAILED: %v: %s", err, out)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Sprintf("LISTEN-FAILED: %v", err)
	}

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		_ = listener.Close()

		return "LISTEN-FAILED: address is not TCP"
	}

	port := addr.Port
	_ = listener.Close()

	server := exec.Command(bin)

	server.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port))

	if err := server.Start(); err != nil {
		return fmt.Sprintf("START-FAILED: %v", err)
	}

	routeServer = server

	base := fmt.Sprintf("http://127.0.0.1:%d", port)

	deadline := time.Now().Add(15 * time.Second)

	for time.Now().Before(deadline) {
		req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, base+"/health", nil)
		if reqErr != nil {
			return fmt.Sprintf("HEALTH-REQUEST-FAILED: %v", reqErr)
		}

		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				return base
			}
		}

		time.Sleep(100 * time.Millisecond)
	}

	return "READY-TIMEOUT"
})

// stopRouteServer ends the demo process demoRouteBase started and waits for
// it, so a finished run leaves no tc-demo-route behind (one server per
// completed run stayed orphaned until 2026-12-25). A no-op when the route
// goldens never ran. A run that is killed cannot reach it: such a server
// stays until it is stopped by hand.
func stopRouteServer() {
	server := routeServer
	routeServer = nil

	stopProcess(server)
}

// stopProcess ends a started command and waits for it: the process is gone
// and reaped when the function returns.
func stopProcess(server *exec.Cmd) {
	if server == nil || server.Process == nil {
		return
	}

	_ = server.Process.Kill()
	_ = server.Wait()
}

// captureRouteScreenshot runs the FULL demo-route capture chain (theme pin,
// webfont block, settle waits) on a fresh tab and returns the PNG bytes. It is
// the single place the route-tier capture actions live: assertRouteScreenshot
// compares its output against goldens, TestRouteCaptureIsDeterministic runs it
// twice to prove the chain is byte-stable. Keep the determinism helpers
// (blockExternalWebFonts, waitFontsSettled) in this chain — the guard test
// fails any capture path that loses them.
func captureRouteScreenshot(t *testing.T, url string, dark, rtl bool, viewport Viewport, fullPage bool) []byte {
	t.Helper()

	ctx, cancel := newTab(t)
	defer cancel()

	timeoutCtx, cancelTimeout := context.WithTimeout(ctx, 40*time.Second)
	defer cancelTimeout()

	// Pin the theme via localStorage + reload BEFORE capture. The demo's
	// ThemeScript resolves un-pinned pages from prefers-color-scheme, which
	// headless Chromium does NOT report consistently across environments
	// (some default dark, some light) — the original light goldens were
	// silently captured as dark pages, and every environment with the other
	// default failed them at ~100% pixel mismatch. The reload lets
	// ThemeScript apply the stored theme before first paint (no flash).
	theme := "light"
	if dark {
		theme = "dark"
	}

	tasks := []chromedp.Action[chromedp.Void]{
		chromedp.EmulateViewport(int64(viewport.Width), int64(viewport.Height)),
		blockExternalWebFonts(),
		resetCaptureNeutralState(),
		chromedp.Navigate(url),
		evalVoid(fmt.Sprintf(`try { localStorage.setItem('theme', %q); } catch (e) {}`, theme)),
		chromedp.Reload(),
		chromedp.WaitVisible(chromedp.CSS("body")),
	}

	if dark {
		tasks = append(tasks,
			evalVoid(`document.documentElement.classList.add('dark');`),
			chromedp.Sleep(500*time.Millisecond),
		)
	}

	if rtl {
		tasks = append(tasks,
			evalVoid(`document.documentElement.setAttribute('dir', 'rtl');`),
			chromedp.Sleep(200*time.Millisecond),
		)
	}

	tasks = append(tasks, waitAnimationsSettled(), chromedp.Sleep(settleDelay), waitFontsSettled())
	tasks = append(tasks, neutralCaptureActions()...)

	if err := chromedp.Do(timeoutCtx, tasks...); err != nil {
		t.Fatalf("route capture[%s]: chain: %v", url, err)
	}

	// quality 100 = PNG (any other value yields JPEG — the golden
	// pipeline decodes PNG; the shots tool deliberately uses JPEG).
	var (
		shot []byte
		err  error
	)

	if fullPage {
		shot, err = chromedp.Run(timeoutCtx, chromedp.FullScreenshot(100))
	} else {
		shot, err = chromedp.Run(timeoutCtx, chromedp.CaptureScreenshot())
	}

	if err != nil {
		t.Fatalf("route capture[%s]: screenshot: %v", url, err)
	}

	return shot
}

// assertRouteScreenshot captures the route via captureRouteScreenshot and
// compares against the routes/<name> golden — mirroring AssertScreenshot's
// compare/update flow for server-rendered pages.
func assertRouteScreenshot(t *testing.T, name, url string, dark, rtl bool, viewport Viewport, fullPage bool) {
	t.Helper()

	shot := captureRouteScreenshot(t, url, dark, rtl, viewport, fullPage)

	if updateGoldens() {
		writeGolden(t, "routes/"+name, shot)

		return
	}

	golden, exists := readGolden(t, "routes/"+name)
	if !exists {
		writeGolden(t, "routes/"+name, shot)
		t.Errorf(
			"route golden[%s]: no golden yet — wrote %s (re-run without -update to verify)",
			name,
			goldenPath("routes/"+name),
		)

		return
	}

	actualImg, err := png.Decode(bytes.NewReader(shot))
	if err != nil {
		t.Fatalf("route golden[%s]: decode actual: %v", name, err)
	}

	result, diff := comparePixels(
		golden,
		actualImg,
		defaultOptions(Options{}).Threshold,
		defaultOptions(Options{}).MaxMismatch*percentMultiplier,
	)
	if !result.Match {
		writeFailureArtifacts(t, "routes/"+name, shot, diff)
		t.Errorf("route golden[%s]: visual mismatch — %s (max %.4f%%).\n"+
			"Inspect %s (red-pixel diff; .actual.png beside it), then run `nix run .#visual -- -update -run TestDemoRouteGoldens` if intended.",
			name, result, defaultOptions(Options{}).MaxMismatch*percentMultiplier, failureArtifactPath("routes/"+name))

		return
	}

	cleanFailureArtifacts("routes/" + name)
	t.Logf("route golden[%s]: OK (%.4f%% mismatched)", name, result.MismatchPct)
}

// TestDemoRouteGoldens captures the demo routes end-to-end. Sub-routes are
// full-page; every page of the multi-page demo is short enough for one. Runs sequentially: one shared demo
// server, one capture at a time.
func TestDemoRouteGoldens(t *testing.T) {
	base := demoRouteBase()

	if !strings.HasPrefix(base, "http") {
		t.Fatalf("demo route server did not start: %s", base)
	}

	for _, route := range []struct {
		name     string
		path     string
		dark     bool
		rtl      bool
		viewport Viewport
		fullPage bool
	}{
		// Multi-page demo: one golden pair (light/dark) per section page.
		{"index_light", "/", false, false, ViewportDesktop, true},
		{"index_dark", "/", true, false, ViewportDesktop, true},
		{"index_mobile", "/", false, false, ViewportMobile, false},
		{"layout_light", "/layout", false, false, ViewportDesktop, true},
		{"layout_dark", "/layout", true, false, ViewportDesktop, true},
		{"display_light", "/display", false, false, ViewportDesktop, true},
		{"display_dark", "/display", true, false, ViewportDesktop, true},
		{"feedback_light", "/feedback", false, false, ViewportDesktop, true},
		{"feedback_dark", "/feedback", true, false, ViewportDesktop, true},
		{"navigation_light", "/navigation", false, false, ViewportDesktop, true},
		{"navigation_dark", "/navigation", true, false, ViewportDesktop, true},
		{"icons_light", "/icons", false, false, ViewportDesktop, true},
		{"icons_dark", "/icons", true, false, ViewportDesktop, true},
		{"htmx_light", "/htmx", false, false, ViewportDesktop, true},
		{"htmx_dark", "/htmx", true, false, ViewportDesktop, true},
		{"datastar_light", "/datastar", false, false, ViewportDesktop, true},
		{"datastar_dark", "/datastar", true, false, ViewportDesktop, true},
		{"wire_light", "/wire", false, false, ViewportDesktop, true},
		{"wire_dark", "/wire", true, false, ViewportDesktop, true},
		{"kanban_light", "/kanban", false, false, ViewportDesktop, true},
		{"kanban_dark", "/kanban", true, false, ViewportDesktop, true},
		{"echarts_light", "/echarts", false, false, ViewportDesktop, true},
		{"echarts_dark", "/echarts", true, false, ViewportDesktop, true},
		{"error_pages_light", "/error-pages", false, false, ViewportDesktop, true},
		{"error_pages_dark", "/error-pages", true, false, ViewportDesktop, true},
		{"recipes_light", "/recipes", false, false, ViewportDesktop, true},
		{"recipes_dark", "/recipes", true, false, ViewportDesktop, true},
		{"dashboard_light", "/recipes/dashboard", false, false, ViewportDesktop, true},
		{"dashboard_dark", "/recipes/dashboard", true, false, ViewportDesktop, true},
		{"settings_light", "/recipes/settings", false, false, ViewportDesktop, true},
		{"settings_dark", "/recipes/settings", true, false, ViewportDesktop, true},
		{"login_light", "/recipes/login", false, false, ViewportDesktop, true},
		{"login_dark", "/recipes/login", true, false, ViewportDesktop, true},
		{"login_mobile", "/recipes/login", false, false, ViewportMobile, false},
		{"auth_light", "/recipes/auth", false, false, ViewportDesktop, true},
		{"auth_dark", "/recipes/auth", true, false, ViewportDesktop, true},
		{"auth_mobile", "/recipes/auth", false, false, ViewportMobile, false},
		{"imprint_light", "/recipes/imprint", false, false, ViewportDesktop, true},
		{"imprint_dark", "/recipes/imprint", true, false, ViewportDesktop, true},
		{"privacy_light", "/recipes/privacy", false, false, ViewportDesktop, true},
		{"privacy_dark", "/recipes/privacy", true, false, ViewportDesktop, true},
		{"forms_light", "/forms", false, false, ViewportDesktop, true},
		{"forms_dark", "/forms", true, false, ViewportDesktop, true},
		{"forms_mobile", "/forms", false, false, ViewportMobile, false},
		{"stylable_select_light", "/stylable-select", false, false, ViewportDesktop, true},
		{"stylable_select_dark", "/stylable-select", true, false, ViewportDesktop, true},
		{"users_light", "/users", false, false, ViewportDesktop, true},
		{"users_dark", "/users", true, false, ViewportDesktop, true},
		{"users_mobile", "/users", false, false, ViewportMobile, false},
		{"errors_404_light", "/errors/404", false, false, ViewportDesktop, true},
		{"errors_404_dark", "/errors/404", true, false, ViewportDesktop, true},
		{"errors_full_light", "/errors/full", false, false, ViewportDesktop, true},
		{"errors_full_dark", "/errors/full", true, false, ViewportDesktop, true},
		{"errors_playground_light", "/errors/playground", false, false, ViewportDesktop, true},
		{"errors_playground_dark", "/errors/playground", true, false, ViewportDesktop, true},
		{"dashboard_rtl", "/recipes/dashboard", false, true, ViewportDesktop, true},
		{"forms_rtl", "/forms", false, true, ViewportDesktop, true},
	} {
		assertRouteScreenshot(t, route.name, base+route.path, route.dark, route.rtl, route.viewport, route.fullPage)
	}
}
