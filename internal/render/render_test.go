package render

import (
	"strings"
	"testing"

	"github.com/smallghost42/github-stats/internal/assets"
	"github.com/smallghost42/github-stats/internal/stats"
)

func TestContributions(t *testing.T) {
	agg := stats.Aggregate{
		CommitContributions: 1000,
		PRContributions:     1,
		IssueContributions:  0,
		ReviewContributions: 1,
		Stars:               12345,
		Forks:               42,
		Followers:           7,
		LinesChanged:        2400000,
		Views:               980,
	}
	got, err := Contributions(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`class="big">1,002</text>`,
		`class="stem c-commit"`,
		`class="stem c-pr"`,
		`class="stem c-review"`,
		`class="value c-commit-fill">1,000</text>`,
		`class="value c-issue-fill">0</text>`,
		`class="label">COMMITS · 99.8%</text>`,
		`class="label">PRS · 0.1%</text>`,
		`class="micro-value">12.3k</text>`,
		`class="micro-label">FOLLOWERS</text>`,
		`class="micro-label">REPOS</text>`,
		`class="micro-value">2.4M</text>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestContributionsAllZero(t *testing.T) {
	got, err := Contributions(stats.Aggregate{}, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `class="stem `) {
		t.Fatalf("no contribution segments expected when all counts are zero: %q", got)
	}
	if !strings.Contains(got, `class="big">0</text>`) {
		t.Fatalf("missing zero total: %q", got)
	}
}

func TestContributionsFooterSpacing(t *testing.T) {
	got, err := Contributions(stats.Aggregate{Stars: 1}, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`y1="184.0"`,
		`y="201.0"`,
		`y="213.0"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing footer coordinate %q in %q", want, got)
		}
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
	if !strings.Contains(got, ">75.0%</text>") || !strings.Contains(got, ">25.0%</text>") {
		t.Fatalf("unexpected percentages: %q", got)
	}
	if !strings.Contains(got, `class="lang-name">JavaScript</text>`) {
		t.Fatalf("JavaScript should not be truncated: %q", got)
	}
	if !strings.Contains(got, `class="lang-name">Rust</text>`) {
		t.Fatalf("missing Rust label: %q", got)
	}
	if !strings.Contains(got, `x2="310.0"`) {
		t.Fatalf("unexpected JavaScript bar length: %q", got)
	}
	if !strings.Contains(got, `stroke="#f1e05a"`) {
		t.Fatalf("missing language color: %q", got)
	}
}

func TestLanguageRadarMergesCAndCpp(t *testing.T) {
	cColor, cppColor, goColor := "#555555", "#f34b7d", "#00ADD8"
	agg := stats.AggregateStats(&stats.Statistics{Repositories: []stats.Repository{{
		Languages: []stats.Language{
			{Name: "C", Size: 300, Color: &cColor},
			{Name: "C++", Size: 200, Color: &cppColor},
			{Name: "Go", Size: 100, Color: &goColor},
		},
	}}}, nil, nil, false)
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `class="lang-name">C/C++</text>`) {
		t.Fatalf("missing combined C/C++ row: %q", got)
	}
	if !strings.Contains(got, ">83.3%</text>") {
		t.Fatalf("missing combined C/C++ share: %q", got)
	}
	if strings.Contains(got, `class="lang-name">C</text>`) || strings.Contains(got, `class="lang-name">C++</text>`) {
		t.Fatalf("C and C++ should not have separate rows: %q", got)
	}
}

func TestCombined(t *testing.T) {
	agg := stats.Aggregate{
		CommitContributions: 100,
		PRContributions:     10,
		Stars:               12345,
		LinesChanged:        2400000,
		LanguagesTotal:      600,
		Languages: []stats.LanguageStat{
			{Name: "Go", Size: 450, Color: "#00ADD8", HasColor: true},
			{Name: "Rust", Size: 150},
		},
	}
	got, err := Combined(agg, "{{ combined_body }}")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`class="mono label">CONTRIBUTIONS</text>`,
		`class="mono catalog-tag">EPOCH // ALL-TIME</text>`,
		`class="mono label">LANGUAGES</text>`,
		`class="mono catalog-tag">SPEC // FILE-SIZE</text>`,
		`class="pixel-num val-main" font-size="44">110</text>`,
		`class="mono sub-label">COMMITS · 90.9%</text>`,
		`class="pixel-num val-main" font-size="15">12.3k</text>`,
		`class="mono val-main" font-size="13">Go</text>`,
		`>75.0%</text>`,
		`transform="translate(508, 82)"`,
		`fill="#00ADD8"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
	if !strings.Contains(got, `stroke="#3fb950"`) {
		t.Fatalf("missing contribution stem color: %q", got)
	}
}

func TestCombinedTemplateTexture(t *testing.T) {
	got, err := Combined(stats.Aggregate{}, assets.CombinedTemplate)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="spaceFadeGrad"`,
		`id="spaceMask"`,
		`id="cosmos-bg"`,
		`id="barMatrix"`,
		`id="glow"`,
		`id="gh-dark-mode-only"`,
		`#gh-dark-mode-only:target`,
		`SYS // SOL-I-VIII`,
		`TELEMETRY // 42`,
		`width="880" height="310"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in combined template output", want)
		}
	}
	for _, gone := range []string{"WELCOME TO MY GITHUB", "KUBECTL", "banner"} {
		if strings.Contains(got, gone) {
			t.Fatalf("banner content should be gone (%q): %q", gone, got)
		}
	}
}

func TestCombinedEmptyLanguages(t *testing.T) {
	got, err := Combined(stats.Aggregate{}, "{{ combined_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "No language data") {
		t.Fatalf("missing empty language state: %q", got)
	}
}

func TestCombinedCollapsesToOtherAndEscapes(t *testing.T) {
	agg := stats.Aggregate{LanguagesTotal: 60}
	for i := 0; i < 6; i++ {
		agg.Languages = append(agg.Languages, stats.LanguageStat{
			Name:     `<script>` + string(rune('A'+i)),
			Size:     10,
			Color:    `red" onload="alert(1)`,
			HasColor: true,
		})
	}
	got, err := Combined(agg, "{{ combined_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<script>") || strings.Contains(got, "onload") {
		t.Fatalf("unsafe content leaked into the SVG: %q", got)
	}
	if !strings.Contains(got, `>Other</text>`) {
		t.Fatalf("expected an Other row: %q", got)
	}
	if !strings.Contains(got, `>16.7%</text>`) {
		t.Fatalf("expected the remaining languages in Other: %q", got)
	}
	if !strings.Contains(got, "&lt;script&gt;A") {
		t.Fatalf("expected escaped names: %q", got)
	}
}

func TestLightenColor(t *testing.T) {
	cases := map[string]string{
		"#3178c6": "#8db6e3",
		"#f34b7d": "#f6799e",
		"#427819": "#b1e689",
		"#abc":    "#aabbcc",
	}
	for input, want := range cases {
		got, ok := lightenColor(input)
		if !ok || got != want {
			t.Fatalf("lightenColor(%q) = %q, %v, want %q", input, got, ok, want)
		}
	}
	if _, ok := lightenColor("nope"); ok {
		t.Fatalf("invalid color should fail")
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
	if !strings.Contains(got, "ABCDEFGHIJKLM…") {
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

func TestLanguageRadarCollapsesToOther(t *testing.T) {
	agg := stats.Aggregate{LanguagesTotal: 21}
	for i := 0; i < 7; i++ {
		agg.Languages = append(agg.Languages, stats.LanguageStat{Name: string(rune('A' + i)), Size: 3})
	}
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `class="lang-name">F</text>`) || strings.Contains(got, `class="lang-name">G</text>`) {
		t.Fatalf("languages past the top five should be collapsed: %q", got)
	}
	if !strings.Contains(got, `class="lang-name">Other</text>`) {
		t.Fatalf("expected an Other row: %q", got)
	}
	if !strings.Contains(got, ">28.6%</text>") {
		t.Fatalf("unexpected Other share: %q", got)
	}
}

func TestLanguageRadarRejectsBadColor(t *testing.T) {
	agg := stats.Aggregate{
		LanguagesTotal: 10,
		Languages:      []stats.LanguageStat{{Name: "Evil", Size: 10, Color: `red" onload="alert(1)`, HasColor: true}},
	}
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "onload") {
		t.Fatalf("unsafe color leaked into the SVG: %q", got)
	}
	if !strings.Contains(got, "lang-default") {
		t.Fatalf("expected fallback color class: %q", got)
	}
}

func TestLanguageRadarEscapesName(t *testing.T) {
	agg := stats.Aggregate{
		LanguagesTotal: 10,
		Languages:      []stats.LanguageStat{{Name: `<script>`, Size: 10}},
	}
	got, err := LanguageRadar(agg, "{{ radar_body }}")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<script>") {
		t.Fatalf("unescaped language name leaked into the SVG: %q", got)
	}
	if !strings.Contains(got, "&lt;script&gt;") {
		t.Fatalf("expected escaped language name: %q", got)
	}
}

func TestFmtCompact(t *testing.T) {
	cases := map[uint64]string{
		0:            "0",
		999:          "999",
		1000:         "1k",
		12345:        "12.3k",
		999499:       "999k",
		999500:       "1M",
		2400000:      "2.4M",
		999500000:    "1B",
		999500000000: "1T",
	}
	for input, want := range cases {
		if got := fmtCompact(input); got != want {
			t.Fatalf("fmtCompact(%d) = %q, want %q", input, got, want)
		}
	}
}
