package forms

import (
	"testing"

	"github.com/larsartmann/templ-components/utils/wire"
)

// searchNoDebounce is the resolved "no debounce" value.
const searchNoDebounce = -1

func TestSearchInputDebounceContract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		debounce int
		want     int
	}{
		{name: "zero is the default debounce", debounce: 0, want: wire.DefaultDebounceMS},
		{name: "a positive value is kept", debounce: 120, want: 120},
		{name: "a negative value means none", debounce: -1, want: searchNoDebounce},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := searchInputDebounce(tt.debounce); got != tt.want {
				t.Errorf("searchInputDebounce(%d) = %d, want %d", tt.debounce, got, tt.want)
			}
		})
	}

	if searchInputDebounce(DefaultSearchBoxProps().Debounce) != wire.DefaultDebounceMS {
		t.Error("DefaultSearchBoxProps must resolve to the default debounce")
	}
}

// TestFilterInputKeepsZeroMeansNoDebounce pins the deliberate asymmetry of
// the two inputs (ADR-0051): FilterInput's zero means none — eight consumers
// pin it — while SearchInput's and SearchBox's zero means the default.
func TestFilterInputKeepsZeroMeansNoDebounce(t *testing.T) {
	t.Parallel()

	if DefaultFilterInputProps().DebounceMS != wire.DefaultDebounceMS {
		t.Errorf(
			"DefaultFilterInputProps().DebounceMS = %d, want %d",
			DefaultFilterInputProps().DebounceMS,
			wire.DefaultDebounceMS,
		)
	}

	filter := utilsRenderFilterInputWire(t, 0)
	if filter["hx-trigger"] != "input" {
		t.Errorf(
			"FilterInput zero debounce rendered hx-trigger %q, want the undelayed input trigger",
			filter["hx-trigger"],
		)
	}

	box := filterInputWireAttributes(&wire.Action{URL: "/s"}, searchInputDebounce(0))
	if box["hx-trigger"] != "input changed delay:300ms, search" {
		t.Errorf("SearchInput zero debounce rendered hx-trigger %q, want the default delay", box["hx-trigger"])
	}
}

func utilsRenderFilterInputWire(t *testing.T, debounceMS int) map[string]any {
	t.Helper()

	return filterInputWireAttributes(&wire.Action{URL: "/s"}, debounceMS)
}
