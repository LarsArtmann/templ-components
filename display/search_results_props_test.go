package display

import "testing"

func TestSearchResultsStateLadder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		props SearchResultsProps
		want  searchResultsState
	}{
		{name: "zero value is idle", props: SearchResultsProps{}, want: searchResultsIdle},
		{
			name:  "unavailable wins over everything",
			props: SearchResultsProps{Query: "a", Count: 5, Unavailable: "down"},
			want:  searchResultsUnavailable,
		},
		{name: "a query with no hits is empty", props: SearchResultsProps{Query: "zzz"}, want: searchResultsEmpty},
		{name: "a query with hits", props: SearchResultsProps{Query: "a", Count: 3}, want: searchResultsHits},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := searchResultsStateOf(tt.props); got != tt.want {
				t.Errorf("state = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSearchResultsTruncation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		props     SearchResultsProps
		shown     int
		truncated bool
	}{
		{name: "no shown means everything is shown", props: SearchResultsProps{Count: 4}, shown: 4, truncated: false},
		{
			name:      "shown below count is truncated",
			props:     SearchResultsProps{Count: 40, Shown: 10},
			shown:     10,
			truncated: true,
		},
		{
			name:      "shown equal to count is complete",
			props:     SearchResultsProps{Count: 10, Shown: 10},
			shown:     10,
			truncated: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := searchResultsShown(tt.props); got != tt.shown {
				t.Errorf("shown = %d, want %d", got, tt.shown)
			}

			if got := searchResultsTruncated(tt.props); got != tt.truncated {
				t.Errorf("truncated = %t, want %t", got, tt.truncated)
			}
		})
	}
}
