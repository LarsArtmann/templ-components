package visualtest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/larsartmann/templ-components/errorpage"
)

const errorDocumentNonce = "doc-nonce"

// errorDocumentServer serves both standalone error documents under a policy
// that allows a style or script only through its nonce: a styled, working
// page proves the embedded stylesheet and the page's scripts carry it.
func errorDocumentServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/404", func(w http.ResponseWriter, r *http.Request) {
		errorpage.WriteNotFound404Document(w, r, errorpage.DefaultNotFound404Props(), errorDocumentNonce, "en")
	})

	mux.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		handler := errorpage.ErrorHandler(errors.New("boom"), errorpage.ErrorHandlerConfig{
			HTMLShell: true,
			Nonce:     errorDocumentNonce,
		})
		handler.ServeHTTP(w, r)
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; style-src 'nonce-"+errorDocumentNonce+"'; script-src 'nonce-"+errorDocumentNonce+"'")
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	return srv
}

// emulateColorScheme pins the scheme the standalone documents take their
// dark: utilities from: headless Chromium reports either scheme by default.
func emulateColorScheme(t *testing.T, ctx context.Context, scheme string) {
	t.Helper()

	emulateMedia(t, ctx, "", &emulation.MediaFeature{Name: "prefers-color-scheme", Value: scheme})
}

// TestErrorDocumentsAreStyledUnderNonceCSP browser-proves the embedded shell
// stylesheet (issue #106): a string test can pin the style element in the
// head, only a browser shows that the policy passes it and the rules apply.
func TestErrorDocumentsAreStyledUnderNonceCSP(t *testing.T) {
	server := errorDocumentServer(t)

	// Computed colors come back as oklch() strings on current Chromium, so the
	// check resolves them through a 1x1 canvas to sRGB.
	const titleSize = `getComputedStyle(document.querySelector('h1')).fontSize`

	const canvasPixel = `(() => {
		const canvas = document.createElement('canvas');
		canvas.width = canvas.height = 1;
		const context = canvas.getContext('2d');
		context.fillStyle = getComputedStyle(document.querySelector('main')).backgroundColor;
		context.fillRect(0, 0, 1, 1);
		const pixel = context.getImageData(0, 0, 1, 1).data;
		return pixel[0] + ',' + pixel[1] + ',' + pixel[2];
	})()`

	// The canvas of NotFound404 is bg-gray-50 in the light scheme and a near-black
	// gray in the dark one (dark:bg-gray-900; canvas rounding moves it a step).
	tests := []struct {
		scheme   string
		wantMain string
	}{
		{"light", "249,250,251"},
		{"dark", "dark"},
	}

	for _, tt := range tests {
		t.Run("404 document "+tt.scheme, func(t *testing.T) {
			ctx, cancel := newFlowTab(t)
			defer cancel()

			emulateColorScheme(t, ctx, tt.scheme)

			if err := chromedp.Do(ctx, chromedp.Navigate(server.URL+"/404"), chromedp.WaitReady("body")); err != nil {
				t.Fatalf("visualtest[error-document]: navigate: %v", err)
			}

			var (
				pixel string
				title string
			)

			if err := chromedp.Do(ctx,
				pollText(canvasPixel, &pixel, chromedp.WithPollingTimeout(5*time.Second)),
				pollText(titleSize, &title, chromedp.WithPollingTimeout(5*time.Second)),
			); err != nil {
				t.Fatalf("visualtest[error-document]: read computed styles: %v", err)
			}

			if tt.scheme == "light" && pixel != tt.wantMain {
				t.Errorf(
					"visualtest[error-document]: main background is srgb(%s) in the light scheme, want srgb(%s)",
					pixel,
					tt.wantMain,
				)
			}

			if tt.scheme == "dark" && !isNearBlack(pixel) {
				t.Errorf(
					"visualtest[error-document]: main background is srgb(%s) in the dark scheme, want a near-black",
					pixel,
				)
			}

			if title != "30px" {
				t.Errorf("visualtest[error-document]: title font size is %q, want 30px (text-3xl)", title)
			}

			// The go-back singleton runs only when its script passed the policy.
			scriptRan := `window.tcGoBackAttached === true`
			if err := chromedp.Do(ctx, pollTrue(scriptRan, chromedp.WithPollingTimeout(5*time.Second))); err != nil {
				t.Errorf("visualtest[error-document]: the go-back script did not run under the nonce policy: %v", err)
			}
		})
	}

	t.Run("error document applies the stylesheet", func(t *testing.T) {
		ctx, cancel := newFlowTab(t)
		defer cancel()

		emulateColorScheme(t, ctx, "light")

		if err := chromedp.Do(ctx, chromedp.Navigate(server.URL+"/error"), chromedp.WaitReady("body")); err != nil {
			t.Fatalf("visualtest[error-document]: navigate: %v", err)
		}

		// color-scheme is set by the stylesheet's base layer only; the policy
		// allows the element through its nonce and nothing else.
		stylesheetApplied := `getComputedStyle(document.documentElement).colorScheme === 'light dark'`
		if err := chromedp.Do(
			ctx,
			pollTrue(stylesheetApplied, chromedp.WithPollingTimeout(5*time.Second)),
		); err != nil {
			t.Fatalf("visualtest[error-document]: the shell stylesheet did not apply under the nonce policy: %v", err)
		}
	})
}

// TestErrorDocumentServerIsHonest keeps the browser fixture honest without a
// browser: both routes answer with the nonce'd style element, so the browser
// proof above cannot pass on a fixture that lost its stylesheet.
func TestErrorDocumentServerIsHonest(t *testing.T) {
	t.Parallel()

	server := errorDocumentServer(t)

	for _, path := range []string{"/404", "/error"} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+path, nil)
		if err != nil {
			t.Fatalf("build GET %s: %v", path, err)
		}

		resp, err := server.Client().Do(request)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("GET %s: read body: %v", path, err)
		}

		if want := `<style nonce="` + errorDocumentNonce + `">`; !strings.Contains(string(body), want) {
			t.Errorf("GET %s: the document lacks its nonce'd style element", path)
		}
	}
}

// isNearBlack reports whether an "r,g,b" string is a dark sRGB color.
func isNearBlack(pixel string) bool {
	for channel := range strings.SplitSeq(pixel, ",") {
		value, err := strconv.Atoi(strings.TrimSpace(channel))
		if err != nil || value > 80 {
			return false
		}
	}

	return true
}
