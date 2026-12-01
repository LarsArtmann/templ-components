package wire

import (
	"strings"
	"testing"
)

func TestDefaultDebounceMSMatchesSearchTriggerDefault(t *testing.T) {
	t.Parallel()

	if DefaultDebounceMS != 300 {
		t.Fatalf("DefaultDebounceMS = %d, want 300", DefaultDebounceMS)
	}

	if got, want := SearchTrigger(DefaultDebounceMS), "input changed delay:300ms, search"; got != want {
		t.Fatalf("SearchTrigger(DefaultDebounceMS) = %q, want %q", got, want)
	}
}

func TestSearchTrigger(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		debounce int
		want     string
	}{
		{
			name:     "positive debounce delays the input and adds the search event",
			debounce: 300,
			want:     "input changed delay:300ms, search",
		},
		{name: "custom debounce", debounce: 50, want: "input changed delay:50ms, search"},
		{name: "zero debounce keeps the search event without a delay", debounce: 0, want: "input, search"},
		{name: "negative debounce is the plain input event", debounce: -1, want: "input"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := SearchTrigger(tt.debounce); got != tt.want {
				t.Fatalf("SearchTrigger(%d) = %q, want %q", tt.debounce, got, tt.want)
			}
		})
	}
}

func TestSearchTriggerNeverUsesACSPUnsafeFilter(t *testing.T) {
	t.Parallel()

	for _, debounce := range []int{-1, 0, 1, DefaultDebounceMS} {
		got := SearchTrigger(debounce)
		if strings.Contains(got, "[") || strings.Contains(got, "==") {
			t.Errorf(
				"SearchTrigger(%d) = %q carries a filter expression; htmx compiles those with new Function",
				debounce,
				got,
			)
		}
	}
}

func TestSearchInputAttributes(t *testing.T) {
	t.Parallel()

	base := searchInputProbeAction

	t.Run("htmx renders the search trigger and the replace sync", func(t *testing.T) {
		t.Parallel()

		attrs := SearchInputAttributes(base(TransportUnspecified), 300)
		for key, want := range map[string]string{
			"hx-get":     "/api/search",
			"hx-trigger": "input changed delay:300ms, search",
			"hx-sync":    HxSyncReplace,
			"hx-target":  "#results",
		} {
			if got, _ := attrs[key].(string); got != want {
				t.Errorf("attrs[%q] = %q, want %q", key, got, want)
			}
		}
	})

	t.Run("datastar keeps the debounce modifier and renders no sync", func(t *testing.T) {
		t.Parallel()

		attrs := SearchInputAttributes(base(TransportDatastar), 300)
		if got, _ := attrs["data-on:input__debounce.300ms"].(string); !strings.Contains(
			got,
			"@get('/api/search', {contentType: 'form'})",
		) {
			t.Errorf("data-on:input__debounce.300ms = %q, want the form-encoded get", got)
		}

		for key := range attrs {
			if strings.HasPrefix(key, "hx-") {
				t.Errorf("Datastar dialect rendered htmx attribute %q", key)
			}
		}
	})

	t.Run("datastar output equals the plain form-defaulted action", func(t *testing.T) {
		t.Parallel()

		got := SearchInputAttributes(base(TransportDatastar), 300)
		action := base(TransportDatastar).WithFormDefaults(EventInput)
		action.DebounceMS = 300

		want := action.Attributes()
		if len(got) != len(want) {
			t.Fatalf("Datastar search wiring %v differs from the form-defaulted action %v", got, want)
		}

		for key, value := range want {
			if got[key] != value {
				t.Errorf("attrs[%q] = %v, want %v (no search event or sync under Datastar)", key, got[key], value)
			}
		}
	})
}

func searchInputProbeAction(transport Transport) *Action {
	return &Action{Transport: transport, URL: "/api/search", Target: "#results"}
}

// TestSearchInputAttributesEdgeCases covers the trigger outside its main
// path: no debounce, nothing to wire, the consumer's action left alone, and
// an explicit non-input event.
func TestSearchInputAttributesEdgeCases(t *testing.T) {
	t.Parallel()

	base := searchInputProbeAction

	t.Run("negative debounce is the plain input event under htmx", func(t *testing.T) {
		t.Parallel()

		attrs := SearchInputAttributes(base(TransportUnspecified), -1)
		if got, _ := attrs["hx-trigger"].(string); got != "input" || attrs["hx-sync"] != HxSyncReplace {
			t.Errorf("attrs = %v, want hx-trigger=input plus the sync", attrs)
		}
	})

	t.Run("nil and unwired actions wire nothing", func(t *testing.T) {
		t.Parallel()

		if got := SearchInputAttributes(nil, 300); got != nil {
			t.Errorf("nil action rendered %v", got)
		}

		if got := SearchInputAttributes(&Action{}, 300); got != nil {
			t.Errorf("empty URL rendered %v", got)
		}
	})

	t.Run("consumer action is never mutated", func(t *testing.T) {
		t.Parallel()

		action := Action{URL: "/api/search"}
		SearchInputAttributes(&action, 300)

		if action.DebounceMS != 0 || action.Event != EventUnspecified || action.ContentType != ContentTypeUnspecified {
			t.Errorf("consumer action mutated: %+v", action)
		}
	})

	t.Run("an explicit non-input event keeps its own trigger but still syncs", func(t *testing.T) {
		t.Parallel()

		action := Action{URL: "/api/search", Event: EventChange, ThrottleMS: 10}
		attrs := SearchInputAttributes(&action, 300)

		if got, _ := attrs["hx-trigger"].(string); got != "change changed delay:300ms throttle:10ms" {
			t.Errorf("hx-trigger = %q", got)
		}

		if got, _ := attrs["hx-sync"].(string); got != HxSyncReplace {
			t.Errorf("hx-sync = %q, want %q", got, HxSyncReplace)
		}
	})
}

// TestSearchInputAttributesAreHTMXOnlyForSync pins the dialect split of the
// stale-request guard: every wired htmx search input carries hx-sync, and no
// Datastar markup ever does.
func TestSearchInputAttributesAreHTMXOnlyForSync(t *testing.T) {
	t.Parallel()

	attrs := SearchInputAttributes(&Action{URL: "/api/search"}, 0)
	if got, _ := attrs["hx-sync"].(string); got != HxSyncReplace {
		t.Fatalf("htmx dialect must render hx-sync, got %v", attrs)
	}

	attrs = SearchInputAttributes(&Action{Transport: TransportDatastar, URL: "/api/search"}, 0)
	for key := range attrs {
		if key == "hx-sync" {
			t.Fatalf("Datastar dialect must never render hx-sync, got %v", attrs)
		}
	}
}

// TestSearchInputAttributesPushURL pins the dialect split of the URL update:
// PushURL renders under htmx and never under Datastar.
func TestSearchInputAttributesPushURL(t *testing.T) {
	t.Parallel()

	htmx := &Action{URL: "/api/search", PushURL: true}
	if got, _ := SearchInputAttributes(htmx, 300)["hx-push-url"].(string); got != "true" {
		t.Errorf("htmx hx-push-url = %q, want true", got)
	}

	datastar := &Action{Transport: TransportDatastar, URL: "/api/search", PushURL: true}
	if got, ok := SearchInputAttributes(datastar, 300)["hx-push-url"]; ok {
		t.Errorf("Datastar dialect rendered hx-push-url %q", got)
	}
}
