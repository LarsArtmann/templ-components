package utils_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

func TestMarkText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		text  string
		terms []string
		want  []utils.TextSegment
	}{
		{
			name:  "a word prefix is marked and the rest kept",
			text:  "Invoice March",
			terms: []string{"inv"},
			want:  []utils.TextSegment{{Text: "Inv", Marked: true}, {Text: "oice March"}},
		},
		{
			name:  "matching ignores case in the text and the term",
			text:  "Über invoice",
			terms: []string{"ÜBER", "Invoice"},
			want:  []utils.TextSegment{{Text: "Über", Marked: true}, {Text: " "}, {Text: "invoice", Marked: true}},
		},
		{
			name:  "every term marks, overlapping occurrences all count",
			text:  "aaa",
			terms: []string{"aa"},
			want:  []utils.TextSegment{{Text: "aaa", Marked: true}},
		},
		{
			name:  "no occurrence is one unmarked segment",
			text:  "nothing here",
			terms: []string{"zzz"},
			want:  []utils.TextSegment{{Text: "nothing here"}},
		},
		{
			name:  "empty terms are ignored",
			text:  "plain",
			terms: []string{"", "plain"},
			want:  []utils.TextSegment{{Text: "plain", Marked: true}},
		},
		{
			name:  "no terms at all",
			text:  "plain",
			terms: nil,
			want:  []utils.TextSegment{{Text: "plain"}},
		},
		{
			name:  "a term longer than the text does not mark",
			text:  "ab",
			terms: []string{"abc"},
			want:  []utils.TextSegment{{Text: "ab"}},
		},
		{
			name:  "adjacent marked runs merge into one mark",
			text:  "abcd",
			terms: []string{"ab", "cd"},
			want:  []utils.TextSegment{{Text: "abcd", Marked: true}},
		},
		{
			name:  "multi-byte characters keep their boundaries",
			text:  "\u65E5\u672C\u8A9E\u0020\u306E\u0020\u30C6\u30AD\u30B9\u30C8",
			terms: []string{"\u30C6\u30AD\u30B9\u30C8"},
			want: []utils.TextSegment{
				{Text: "\u65E5\u672C\u8A9E\u0020\u306E\u0020"},
				{Text: "\u30C6\u30AD\u30B9\u30C8", Marked: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := utils.MarkText(tt.text, tt.terms...)

			if len(got) != len(tt.want) {
				t.Fatalf("MarkText(%q, %v) = %+v, want %+v", tt.text, tt.terms, got, tt.want)
			}

			var rebuilt strings.Builder

			for i, segment := range got {
				if segment != tt.want[i] {
					t.Errorf("segment %d = %+v, want %+v", i, segment, tt.want[i])
				}

				rebuilt.WriteString(segment.Text)
			}

			if rebuilt.String() != tt.text {
				t.Errorf("segments rebuild %q, want the original %q", rebuilt.String(), tt.text)
			}
		})
	}
}

func TestMarkedTextEscapesEveryRun(t *testing.T) {
	t.Parallel()

	const hostile = `<img src=x onerror="alert(1)"><script>alert(2)</script>&"'`

	got := render(t, utils.MarkedText(utils.MarkText(hostile, "script")))

	for _, want := range []string{
		`&lt;img src=x onerror=&#34;alert(1)&#34;&gt;`,
		`&lt;<mark>script</mark>&gt;`,
		`&lt;/<mark>script</mark>&gt;`,
		`&amp;&#34;&#39;`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("MarkedText output lacks %q:\n%s", want, got)
		}
	}

	for _, banned := range []string{"<img", "<script", `onerror="alert`} {
		if strings.Contains(got, banned) {
			t.Errorf("MarkedText output carries raw %q:\n%s", banned, got)
		}
	}

	if !strings.Contains(got, "<mark>script</mark>") {
		t.Errorf("the matched term is not inside exactly one mark:\n%s", got)
	}
}

func TestMarkedTextOneMarkPerMarkedRun(t *testing.T) {
	t.Parallel()

	segments := []utils.TextSegment{
		{Text: "a "},
		{Text: "b", Marked: true},
		{Text: " c "},
		{Text: "d", Marked: true},
		{Text: " e"},
	}

	got := render(t, utils.MarkedText(segments))

	if got != "a <mark>b</mark> c <mark>d</mark> e" {
		t.Fatalf("MarkedText = %q", got)
	}

	if n := strings.Count(got, "<mark>"); n != 2 {
		t.Errorf("%d marks for 2 marked runs", n)
	}
}

func TestMarkedTextEmptyAndNil(t *testing.T) {
	t.Parallel()

	if got := render(t, utils.MarkedText(nil)); got != "" {
		t.Errorf("nil segments rendered %q", got)
	}

	if got := render(t, utils.MarkedText([]utils.TextSegment{})); got != "" {
		t.Errorf("empty segments rendered %q", got)
	}
}

// render is the package-external render helper (utils_test cannot reach the
// in-package test helpers).
func render(t *testing.T, component templ.Component) string {
	t.Helper()

	var buf strings.Builder

	if err := component.Render(t.Context(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}

	return buf.String()
}

func ExampleMarkText() {
	segments := utils.MarkText("Invoice March", "inv")
	fmt.Println(segments[0])
	// Output: {Inv true}
}
