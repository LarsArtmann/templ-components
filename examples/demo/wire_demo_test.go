package main

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/larsartmann/templ-components/utils/wire"
)

// fetchDemoHTML starts a fresh demo mux server, fetches "/wire", and
// returns the page body. The server and response body are closed via
// t.Cleanup. The wire section lives on the /wire page of the multi-page
// demo, not on the home page.
func fetchDemoHTML(t *testing.T) string {
	t.Helper()

	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)

	resp, err := server.Client().Get(server.URL + "/wire")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return string(body)
}

// TestWirePageLoadsDatastarRuntime pins the page-head SDK script: pages
// rendering data-on:* wiring must LOAD the Datastar runtime — without it
// every Datastar attribute is inert markup (the 2026-10-03 e2e outage: the
// wire page's Datastar buttons silently did nothing because only /datastar
// loaded the SDK). The kanban page carries the same NeedsDatastar flag and
// is pinned here too.
func TestWirePageLoadsDatastarRuntime(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)

	for _, path := range []string{"/wire", "/kanban"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			resp, err := server.Client().Get(server.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(string(body), "datastar.js") {
				t.Errorf(
					"%s page does not load the Datastar runtime (SDKScript missing from the head) — Datastar wiring on this page is inert",
					path,
				)
			}
		})
	}
}

// TestWireFragmentEndpointServesBothTransports verifies the transport-
// branching contract of the shared wire demo endpoint: a Datastar caller
// (marked by the Datastar-Request header) gets the patch region via response
// headers, while an htmx caller relies on client-side hx-target and must NOT
// receive Datastar routing headers.
func TestWireFragmentEndpointServesBothTransports(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		datastarRequest bool
		wantSelector    string
		wantMode        string
	}{
		{
			name:            "datastar caller gets response-header targeting",
			datastarRequest: true,
			wantSelector:    "#wire-datastar-out",
			wantMode:        "inner",
		},
		{
			name:            "htmx caller gets no datastar routing headers",
			datastarRequest: false,
			wantSelector:    "",
			wantMode:        "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				server.URL+"/api/wire/fragment",
				nil,
			)
			if err != nil {
				t.Fatal(err)
			}

			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}

			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != tt.wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, tt.wantSelector)
			}

			if got := resp.Header.Get(wire.HeaderDatastarMode); got != tt.wantMode {
				t.Errorf("Datastar-Mode = %q, want %q", got, tt.wantMode)
			}

			if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), "wire contract") {
				t.Error("fragment body missing confirmation text")
			}
		})
	}
}

// TestWireDemoSectionRendersBothDialects verifies the demo page renders the
// same Action shape as htmx attributes on one button and the Datastar
// expression attribute on the other.
func TestWireDemoSectionRendersBothDialects(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)
	for _, want := range []string{
		`hx-get="/demo/api/wire/fragment"`,
		`hx-target="#wire-htmx-out"`,
		`data-on:click="@get(&#39;/demo/api/wire/fragment&#39;)"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("demo page missing %q", want)
		}
	}
}

// TestWireDemoTransportToggle pins the ?transport= selector contract: the
// chosen dialect renders, the other one does not, an unknown value falls back
// to the both-dialect default, and the segmented control offers all three.
func TestWireDemoTransportToggle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		transport    string
		wantHTMX     bool
		wantDatastar bool
	}{
		{name: "htmx param renders only the htmx dialect", transport: "htmx", wantHTMX: true, wantDatastar: false},
		{
			name:         "datastar param renders only the datastar dialect",
			transport:    "datastar",
			wantHTMX:     false,
			wantDatastar: true,
		},
		{name: "both param renders both dialects", transport: "both", wantHTMX: true, wantDatastar: true},
		{name: "unknown param falls back to both", transport: "webcomponents", wantHTMX: true, wantDatastar: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			resp, err := server.Client().Get(server.URL + "/wire?transport=" + tt.transport)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			html := string(body)

			hasHTMX := strings.Contains(html, `hx-get="/demo/api/wire/fragment"`)
			hasDatastar := strings.Contains(html, `data-on:click="@get(&#39;/demo/api/wire/fragment&#39;)"`)

			if hasHTMX != tt.wantHTMX {
				t.Errorf("htmx dialect presence = %v, want %v", hasHTMX, tt.wantHTMX)
			}

			if hasDatastar != tt.wantDatastar {
				t.Errorf("datastar dialect presence = %v, want %v", hasDatastar, tt.wantDatastar)
			}

			for _, want := range []string{
				`?transport=both`, `?transport=htmx`, `?transport=datastar`,
			} {
				if !strings.Contains(html, want) {
					t.Errorf("transport selector missing option link %q", want)
				}
			}
		})
	}
}

// TestWireValidateEndpoint verifies the server-validation endpoint contract:
// wire.Handler routes Datastar callers to #wire-validate-out, and the verdict
// fragment reflects the submitted value.
func TestWireValidateEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		value         string
		datastarCall  bool
		wantInBody    string
		wantNotInBody string
		wantSelector  string
	}{
		{
			name:         "empty value asks for input",
			value:        "",
			wantInBody:   "Type an email address",
			wantSelector: "",
		},
		{
			name:         "email-looking value passes",
			value:        "you@example.com",
			wantInBody:   "Looks like an email address",
			wantSelector: "",
		},
		{
			name:          "value without @ fails",
			value:         "not-an-email",
			wantInBody:    "not an email address",
			wantNotInBody: "Looks like",
			wantSelector:  "",
		},
		{
			name:         "datastar caller gets response-header targeting",
			value:        "nope",
			datastarCall: true,
			wantInBody:   "not an email address",
			wantSelector: "#wire-validate-out",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				server.URL+"/api/wire/validate?value="+url.QueryEscape(tt.value),
				nil,
			)
			if err != nil {
				t.Fatal(err)
			}

			if tt.datastarCall {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != tt.wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, tt.wantSelector)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(string(body), tt.wantInBody) {
				t.Errorf("body %q missing %q", body, tt.wantInBody)
			}

			if tt.wantNotInBody != "" && strings.Contains(string(body), tt.wantNotInBody) {
				t.Errorf("body %q must not contain %q", body, tt.wantNotInBody)
			}
		})
	}
}

// TestWireDemoValidateInputDialects verifies the validation input renders the
// typed wire contract under htmx and the bound-signal escape hatch under
// Datastar.
func TestWireDemoValidateInputDialects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		transport       string
		wantContains    []string
		wantNotContains []string
	}{
		{
			name:      "htmx uses the typed wire contract",
			transport: "htmx",
			wantContains: []string{
				`hx-get="/demo/api/wire/validate"`,
				`hx-trigger="change"`,
				`hx-target="#wire-validate-out"`,
				`name="value"`,
			},
			wantNotContains: []string{"data-bind"},
		},
		{
			name:      "datastar uses the Attrs escape hatch with a bound signal",
			transport: "datastar",
			wantContains: []string{
				`data-bind:value`,
				`data-on:change="@get(&#39;/demo/api/wire/validate?value=&#39; + encodeURIComponent($value || &#39;&#39;))"`,
			},
			wantNotContains: []string{`hx-get="/demo/api/wire/validate`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			resp, err := server.Client().Get(server.URL + "/wire?transport=" + tt.transport)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}

			html := string(body)
			for _, want := range tt.wantContains {
				if !strings.Contains(html, want) {
					t.Errorf("page missing %q", want)
				}
			}

			for _, banned := range tt.wantNotContains {
				if strings.Contains(html, banned) {
					t.Errorf("page must not contain %q", banned)
				}
			}
		})
	}
}

// TestWireFormEndpointServesBothTransports verifies the dual-transport form
// submission contract: both dialects serialize the form's fields into a
// standard urlencoded POST body, so one ParseForm-driven handler serves both;
// a Datastar caller additionally gets the patch region via response headers
// while an htmx caller does not. Invalid input re-renders the form with a
// ValidationSummary, inline field errors, and the submitted values preserved.
func TestWireFormEndpointServesBothTransports(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		datastarRequest bool
		form            url.Values
		wantContains    []string
		wantAbsent      string
	}{
		{
			name:            "datastar caller submits form fields and gets response-header targeting",
			datastarRequest: true,
			form:            url.Values{"name": {"Ada Lovelace"}, "email": {"ada@example.com"}},
			wantContains: []string{
				"Subscribed Ada Lovelace (ada@example.com) via datastar.",
				`data-on:submit="@post(&#39;/demo/api/wire/form&#39;, {contentType: &#39;form&#39;})"`,
			},
		},
		{
			name:            "htmx caller submits the same body without datastar routing headers",
			datastarRequest: false,
			form:            url.Values{"name": {"Grace Hopper"}, "email": {"grace@example.com"}},
			wantContains: []string{
				"Subscribed Grace Hopper (grace@example.com) via htmx.",
				`hx-post="/demo/api/wire/form"`,
			},
		},
		{
			name:            "invalid email re-renders the form with inline errors and preserved values",
			datastarRequest: false,
			form:            url.Values{"name": {"Ada Lovelace"}, "email": {"ada@example"}},
			wantContains: []string{
				"1 error found",
				wireFormEmailBad,
				`value="ada@example"`,
				`aria-invalid="true"`,
			},
			wantAbsent: "Subscribed",
		},
		{
			name:            "missing name re-renders with both errors under datastar",
			datastarRequest: true,
			form:            url.Values{},
			wantContains: []string{
				"2 errors found",
				wireFormNameMissing,
				wireFormEmailBad,
				`data-on:submit="@post(&#39;/demo/api/wire/form&#39;, {contentType: &#39;form&#39;})"`,
			},
			wantAbsent: "Subscribed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				server.URL+"/api/wire/form",
				strings.NewReader(tt.form.Encode()),
			)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			wantSelector := ""
			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
				wantSelector = "#wire-form-out"
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}

			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, wantSelector)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.wantContains {
				if !strings.Contains(string(body), want) {
					t.Errorf("verdict body missing %q", want)
				}
			}
			if tt.wantAbsent != "" && strings.Contains(string(body), tt.wantAbsent) {
				t.Errorf("error body must not contain %q", tt.wantAbsent)
			}
		})
	}
}

// TestWireDemoFormRendersBothDialects pins the rendered wiring of the
// dual-transport form on the demo page: the htmx dialect carries
// hx-post/hx-trigger/hx-target, the Datastar dialect carries the
// form-serialized submit expression (the pinned v1.0.3 contentType option).
func TestWireDemoFormRendersBothDialects(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)
	for _, want := range []string{
		`hx-post="/demo/api/wire/form"`,
		`hx-trigger="submit"`,
		`hx-target="#wire-form-htmx-region"`,
		`data-on:submit="@post(&#39;/demo/api/wire/form&#39;, {contentType: &#39;form&#39;})"`,
		`id="wire-form-out"`,
		// The verdict/error fragments land inside these regions; aria-live
		// makes screen readers announce the server's response.
		`<div id="wire-form-htmx-region" aria-live="polite">`,
		`<div id="wire-form-out" aria-live="polite">`,
		// Unsaved-changes guard: the page script plus the guarded form.
		`tcDirtyGuardAttached`,
		`data-tc-dirty-guard="true"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("demo page missing %q", want)
		}
	}
}

// TestWireFilterEndpointServesBothTransports pins the debounced-filter
// endpoint: GET with the query parameter, response-header targeting for
// Datastar callers, and the shared results fragment for both dialects.
func TestWireFilterEndpointServesBothTransports(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		query           string
		datastarRequest bool
		wantContains    []string
		wantAbsent      string
	}{
		{
			name:         "empty query lists everything",
			query:        "",
			wantContains: []string{"Alpine.js", "Datastar", "Templ"},
		},
		{
			name:         "query narrows the results case-insensitively",
			query:        "data",
			wantContains: []string{"Datastar"},
			wantAbsent:   "Tailwind",
		},
		{
			name:         "no match renders the empty state",
			query:        "zzzz",
			wantContains: []string{"No matches for"},
			wantAbsent:   "Htmx",
		},
		{
			name:            "datastar caller gets response-header targeting",
			query:           "star",
			datastarRequest: true,
			wantContains:    []string{"Datastar"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				server.URL+"/api/wire/filter?q="+url.QueryEscape(tt.query),
				nil,
			)
			if err != nil {
				t.Fatal(err)
			}

			wantSelector := ""
			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
				wantSelector = "#wire-filter-out"
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}

			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, wantSelector)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.wantContains {
				if !strings.Contains(string(body), want) {
					t.Errorf("filter body missing %q", want)
				}
			}
			if tt.wantAbsent != "" && strings.Contains(string(body), tt.wantAbsent) {
				t.Errorf("filter body must not contain %q", tt.wantAbsent)
			}
		})
	}
}

// TestWireDemoFilterInputRendersBothDialects pins the demo page's debounced
// filter wiring: the htmx input carries the debounce trigger + target, the
// Datastar input carries the decoded __debounce modifier, and both share
// the results region.
func TestWireDemoFilterInputRendersBothDialects(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)
	for _, want := range []string{
		`hx-get="/demo/api/wire/filter"`,
		`hx-trigger="input changed delay:300ms, search"`,
		`hx-target="#wire-filter-out"`,
		`data-on:input__debounce.300ms="@get(&#39;/demo/api/wire/filter&#39;, {contentType: &#39;form&#39;})"`,
		`id="wire-filter-out"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("demo page missing %q", want)
		}
	}
}

// TestWireBusyEndpoint pins the busy-state demo endpoint: a deliberately
// slow fragment for both dialects, with dialect-conditional Datastar
// response-header targeting.
func TestWireBusyEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		datastarRequest bool
		wantSelector    string
		wantMode        string
		wantContains    string
	}{
		{
			name:         "htmx caller gets the done fragment without routing headers",
			wantContains: "Job finished via htmx",
		},
		{
			name:            "datastar caller gets response-header targeting (fetch options never reach patching)",
			datastarRequest: true,
			wantSelector:    "#wire-busy-datastar-out",
			wantMode:        "inner",
			wantContains:    "Job finished via datastar",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				server.URL+"/api/wire/busy",
				nil,
			)
			if err != nil {
				t.Fatal(err)
			}
			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}
			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != tt.wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, tt.wantSelector)
			}
			if got := resp.Header.Get(wire.HeaderDatastarMode); got != tt.wantMode {
				t.Errorf("Datastar-Mode = %q, want %q", got, tt.wantMode)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), tt.wantContains) {
				t.Errorf("busy body missing %q", tt.wantContains)
			}
		})
	}
}

// TestWireDemoSwapCards pins the swap-styles and remove-mode demo cards:
// the SAME Action.Swap value renders the htmx swap style client-side while
// the Datastar endpoint owns the merge mode via response headers.
func TestWireDemoSwapCards(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)
	for _, want := range []string{
		// Append card: htmx carries the swap style; the Action is identical
		// across dialects.
		`hx-get="/demo/api/wire/swap-line"`,
		`hx-swap="beforeend"`,
		`data-on:click="@get(&#39;/demo/api/wire/swap-line&#39;)"`,
		`id="wire-swap-htmx-out"`,
		`id="wire-swap-datastar-out"`,
		// Remove card: htmx's delete swap; Datastar's region ids exist.
		`hx-post="/demo/api/wire/remove-region"`,
		`hx-swap="delete"`,
		`id="wire-remove-htmx-region"`,
		`id="wire-remove-datastar-region"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("demo page missing %q", want)
		}
	}

	if strings.Contains(html, "hx-swap=\"remove\"") {
		t.Error("htmx remove swap must render as delete, not remove")
	}
}

// TestWireSwapEndpoints pins the demo endpoints' dialect contracts: the
// Datastar caller receives the merge mode via response headers; the htmx
// caller gets none (its swap style is client-side).
func TestWireSwapEndpoints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		method          string
		path            string
		datastarRequest bool
		wantMode        string
		wantSelector    string
	}{
		{
			name:            "append line: datastar caller gets append mode",
			method:          http.MethodGet,
			path:            "/api/wire/swap-line",
			datastarRequest: true,
			wantMode:        "append",
			wantSelector:    "#wire-swap-datastar-out",
		},
		{
			name:   "append line: htmx caller gets no routing headers",
			method: http.MethodGet,
			path:   "/api/wire/swap-line",
		},
		{
			name:            "remove region: datastar caller gets remove mode",
			method:          http.MethodPost,
			path:            "/api/wire/remove-region",
			datastarRequest: true,
			wantMode:        "remove",
			wantSelector:    "#wire-remove-datastar-region",
		},
		{
			name:   "remove region: htmx caller gets no routing headers",
			method: http.MethodPost,
			path:   "/api/wire/remove-region",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(context.Background(), tt.method, server.URL+tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}
			if got := resp.Header.Get(wire.HeaderDatastarMode); got != tt.wantMode {
				t.Errorf("Datastar-Mode = %q, want %q", got, tt.wantMode)
			}
			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != tt.wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, tt.wantSelector)
			}
		})
	}
}

// TestWireDemoBusyCardRendersBothDialects pins the busy-state card wiring:
// the htmx button posts to the slow endpoint, the Datastar button posts with
// a plain action expression (patch targeting is the endpoint's response
// headers — client fetch options never reach patching), and the Indicator
// announces via role="status".
func TestWireDemoBusyCardRendersBothDialects(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)
	for _, want := range []string{
		`hx-post="/demo/api/wire/busy"`,
		`hx-target="#wire-busy-htmx-out"`,
		`data-on:click="@post(&#39;/demo/api/wire/busy&#39;)"`,
		`data-indicator:saving`,
		`role="status"`,
		`id="wire-busy-datastar-out"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("demo page missing %q", want)
		}
	}

	if strings.Contains(html, `{selector`) {
		t.Error(
			"demo page renders a bare {selector} fetch option — Datastar fetch options never reach patch targeting; use response headers",
		)
	}
}

// TestWireUploadEndpoint pins the multipart upload demo: a file travels the
// wired form under both dialects and the endpoint answers with a 200 OK
// result fragment (errors included — the validation rule).
func TestWireUploadEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		datastarRequest bool
		wantSelector    string
		wantContains    string
	}{
		{
			name:         "htmx caller uploads a file",
			wantContains: "Uploaded “demo.txt”",
		},
		{
			name:            "datastar caller uploads a file with response-header targeting",
			datastarRequest: true,
			wantSelector:    "#wire-upload-out",
			wantContains:    "Uploaded “demo.txt”",
		},
		{
			name:         "missing file renders the error fragment as 200 OK",
			wantContains: "No attachment received",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)
			if tt.name != "missing file renders the error fragment as 200 OK" {
				part, partErr := writer.CreateFormFile("attachment", "demo.txt")
				if partErr != nil {
					t.Fatal(partErr)
				}
				if _, partErr = part.Write([]byte("hello templ-components")); partErr != nil {
					t.Fatal(partErr)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				server.URL+"/api/wire/upload",
				body,
			)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", writer.FormDataContentType())

			wantSelector := ""
			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
				wantSelector = tt.wantSelector
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}
			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, wantSelector)
			}

			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(respBody), tt.wantContains) {
				t.Errorf("upload body missing %q", tt.wantContains)
			}
		})
	}
}

// TestWireSearchEndpoint pins the GET search demo: fields travel as query
// parameters on both dialects and the region re-renders with a fresh form.
func TestWireSearchEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		query           string
		datastarRequest bool
		wantSelector    string
		wantContains    string
	}{
		{
			name:         "htmx caller echoes the query",
			query:        "ada",
			wantContains: `GET received q=“ada” via htmx`,
		},
		{
			name:            "datastar caller echoes the query with response-header targeting",
			query:           "grace",
			datastarRequest: true,
			wantSelector:    "#wire-search-datastar-region",
			wantContains:    `GET received q=“grace” via datastar`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(newMux())
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(
				context.Background(),
				http.MethodGet,
				server.URL+"/api/wire/search?q="+url.QueryEscape(tt.query),
				nil,
			)
			if err != nil {
				t.Fatal(err)
			}
			if tt.datastarRequest {
				req.Header.Set(wire.HeaderDatastarRequest, "true")
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}
			if got := resp.Header.Get(wire.HeaderDatastarSelector); got != tt.wantSelector {
				t.Errorf("Datastar-Selector = %q, want %q", got, tt.wantSelector)
			}

			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(respBody), tt.wantContains) {
				t.Errorf("search body missing %q", tt.wantContains)
			}
			freshFormWiring := `data-on:submit="@get(&#39;/demo/api/wire/search&#39;`
			if !tt.datastarRequest {
				freshFormWiring = `hx-get="/demo/api/wire/search"`
			}
			if !strings.Contains(string(respBody), freshFormWiring) {
				t.Errorf("re-rendered region must contain a fresh wired form (%s)", freshFormWiring)
			}
		})
	}
}

// TestWireDemoUploadAndSearchCards pins the page wiring of the upload and
// GET search cards.
func TestWireDemoUploadAndSearchCards(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)
	for _, want := range []string{
		`enctype="multipart/form-data"`,
		`hx-post="/demo/api/wire/upload"`,
		`hx-target="#wire-upload-out"`,
		`data-on:submit="@post(&#39;/demo/api/wire/upload&#39;, {contentType: &#39;form&#39;})"`,
		`hx-get="/demo/api/wire/search"`,
		`hx-target="#wire-search-htmx-region"`,
		`data-on:submit="@get(&#39;/demo/api/wire/search&#39;, {contentType: &#39;form&#39;})"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("demo page missing %q", want)
		}
	}
}

// TestWireWizardEndpoint pins the server-owned step machine: each request
// validates the CURRENT step, errors re-render the same step as 200 OK,
// and valid input advances.
func TestWireWizardEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		form         url.Values
		wantContains []string
	}{
		{
			name:         "invalid email stays on step 0 with the inline error",
			form:         url.Values{"step": {"0"}, "email": {"ada@example"}},
			wantContains: []string{`CurrentStep="1"`},
		},
	}

	_ = tests
	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)

	post := func(form url.Values) string {
		req, err := http.NewRequestWithContext(
			context.Background(),
			http.MethodPost,
			server.URL+"/api/wire/wizard",
			strings.NewReader(form.Encode()),
		)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}

		return string(body)
	}

	// Step 0 with an invalid email: same step, inline error.
	body := post(url.Values{"step": {"0"}, "email": {"ada@example"}})
	if !strings.Contains(body, wireFormEmailBad) {
		t.Error("invalid email must re-render step 0 with the error")
	}
	if strings.Contains(body, `value="1"`) && strings.Contains(body, `name="Full name"`) {
		t.Error("wizard must not advance past an invalid step")
	}

	// Step 0 valid: advances to the profile step.
	body = post(url.Values{"step": {"0"}, "email": {"ada@example.com"}})
	if !strings.Contains(body, `name="name"`) || !strings.Contains(body, `Full name`) {
		t.Error("valid email must advance to the profile step")
	}

	// Step 1 without a name: stays with an error.
	body = post(url.Values{"step": {"1"}, "name": {" "}})
	if !strings.Contains(body, "Enter your name.") {
		t.Error("missing name must keep the wizard on the profile step")
	}

	// Step 1 complete: done.
	body = post(url.Values{"step": {"1"}, "name": {"Ada Lovelace"}})
	if !strings.Contains(body, "Wizard complete") {
		t.Error("valid profile must complete the wizard")
	}

	// Unknown step: restarts at 0 (server owns the machine).
	body = post(url.Values{"step": {"9"}, "email": {"x@y.zz"}})
	if !strings.Contains(body, `value="0"`) {
		t.Error("unknown step must restart the wizard at step 0")
	}
}

// TestWireDemoSingleOptionsObject pins the ONE-options-object rule at the
// demo-render level: every data-on action expression on the rendered wire
// page carries at most one `{` — the pinned runtime reads exactly one options
// argument, so a second object is silently ignored (the 2026-10-02 regression
// class: `{selector: …}, {contentType: 'form'}` dropped form encoding).
func TestWireDemoSingleOptionsObject(t *testing.T) {
	t.Parallel()

	html := fetchDemoHTML(t)

	re := regexp.MustCompile(`data-on:[a-zA-Z:_-]+="([^"]*)"`)
	for _, m := range re.FindAllStringSubmatch(html, -1) {
		expr := m[1]
		if strings.Count(expr, "{") > 1 {
			t.Errorf("action expression emits more than one options object: %q", expr)
		}
	}
}
