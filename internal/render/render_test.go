package render

import (
	"strings"
	"testing"

	"github.com/smallghost42/github-stats/internal/stats"
)

func TestOverview(t *testing.T) {
	agg := stats.Aggregate{
		Name:          "Alice",
		Stars:         1234567,
		Forks:         2,
		Contributions: 3,
		LinesChanged:  4,
		Views:         5,
		Repos:         6,
	}
	got, err := Overview(agg, "{{ name }}|{{ stars }}|{{ forks }}|{{ contributions }}|{{ lines_changed }}|{{ views }}|{{ repos }}")
	if err != nil {
		t.Fatal(err)
	}
	want := "Alice|1,234,567|2|3|4|5|6"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestOverviewUnknownPlaceholder(t *testing.T) {
	if _, err := Overview(stats.Aggregate{}, "{{ nope }}"); err == nil {
		t.Fatal("expected error for unknown placeholder")
	}
}

func TestLanguages(t *testing.T) {
	agg := stats.Aggregate{
		LanguagesTotal: 400,
		Languages: []stats.LanguageStat{
			{Name: "Go", Size: 300, Color: "#00ADD8", HasColor: true},
			{Name: "C", Size: 100},
		},
	}
	got, err := Languages(agg, "{{ progress }}|{{ lang_list }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "background-color: #00ADD8") || !strings.Contains(got, "width: 75.000%") {
		t.Fatalf("missing Go progress: %q", got)
	}
	if !strings.Contains(got, "background-color: #000") || !strings.Contains(got, "width: 25.000%") {
		t.Fatalf("missing default color progress: %q", got)
	}
	if !strings.Contains(got, `<li style="animation-delay: 150ms;">`) || !strings.Contains(got, `<li style="animation-delay: 300ms;">`) {
		t.Fatalf("unexpected animation delays: %q", got)
	}
	if !strings.Contains(got, `<span class="percent">75.00%</span>`) || !strings.Contains(got, `<span class="percent">25.00%</span>`) {
		t.Fatalf("unexpected percentages: %q", got)
	}
}

func TestContributions(t *testing.T) {
	agg := stats.Aggregate{
		CommitContributions: 1000,
		PRContributions:     1,
		IssueContributions:  0,
		ReviewContributions: 1,
	}
	got, err := Contributions(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<polygon class=\"grid\"",
		"<polygon fill=\"#3fb950\"",
		"Total: 1,002",
		`<tspan class="name" fill="#3fb950">Commits </tspan><tspan class="count">1,000</tspan>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
	if !strings.Contains(got, `<tspan class="name" fill="#f85149">Issues </tspan><tspan class="count">0</tspan>`) {
		t.Fatalf("zero issue count should still be rendered: %q", got)
	}
	if strings.Count(got, "<polygon fill=\"#3fb950\"") != 1 {
		t.Fatalf("expected exactly one value polygon: %q", got)
	}
}

func TestContributionsAllZero(t *testing.T) {
	got, err := Contributions(stats.Aggregate{}, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<polygon fill=\"#3fb950\"") {
		t.Fatalf("no value polygon expected when all counts are zero: %q", got)
	}
	if !strings.Contains(got, "Total: 0") {
		t.Fatalf("missing zero total: %q", got)
	}
}

func TestLanguageRadar(t *testing.T) {
	agg := stats.Aggregate{
		LanguagesTotal: 400,
		Languages: []stats.LanguageStat{
			{Name: "JavaScript", Size: 300, Color: "#f1e05a", HasColor: true},
			{Name: "Rust", Size: 100},
		},
	}
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, ">75.0%</tspan>") || !strings.Contains(got, ">25.0%</tspan>") {
		t.Fatalf("unexpected percentages: %q", got)
	}
	if !strings.Contains(got, `class="legend-name">JavaScript</text>`) {
		t.Fatalf("JavaScript should not be truncated: %q", got)
	}
	if !strings.Contains(got, `class="legend-name">Rust</text>`) {
		t.Fatalf("missing Rust legend: %q", got)
	}
	if !strings.Contains(got, `<circle cx="290" cy="94.5"`) {
		t.Fatalf("unexpected legend layout: %q", got)
	}
}

func TestLanguageRadarTruncationAndEmpty(t *testing.T) {
	agg := stats.Aggregate{
		LanguagesTotal: 10,
		Languages:      []stats.LanguageStat{{Name: "AB", Size: 10}},
	}
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "AB") {
		t.Fatalf("unexpected output: %q", got)
	}

	long := stats.Aggregate{
		LanguagesTotal: 10,
		Languages:      []stats.LanguageStat{{Name: "ABCDEFGHIJKLMNOP", Size: 10}},
	}
	got, err = LanguageRadar(long, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "ABCDEFGHIJK…") {
		t.Fatalf("expected ellipsis truncation: %q", got)
	}

	empty, err := LanguageRadar(stats.Aggregate{}, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty, "No language data") {
		t.Fatalf("expected empty state: %q", empty)
	}
}

func TestLanguageRadarMaxAxes(t *testing.T) {
	agg := stats.Aggregate{LanguagesTotal: 21}
	for i := 0; i < 7; i++ {
		agg.Languages = append(agg.Languages, stats.LanguageStat{Name: string(rune('A' + i)), Size: 3})
	}
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, ">G</text>") {
		t.Fatalf("seventh axis should be omitted: %q", got)
	}
}
