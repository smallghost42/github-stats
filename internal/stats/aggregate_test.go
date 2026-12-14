package stats

import "testing"

func strPtr(s string) *string { return &s }

func TestAggregateStatsExclusionsAndTotals(t *testing.T) {
	stats := Statistics{
		Name:                "Alice",
		Followers:           9,
		RepoContributions:   1,
		IssueContributions:  2,
		CommitContributions: 3,
		PRContributions:     4,
		ReviewContributions: 5,
		Repositories: []Repository{
			{
				Name:         "alice/alpha",
				Stars:        10,
				Forks:        2,
				LinesChanged: 100,
				Views:        50,
				Languages: []Language{
					{Name: "Go", Size: 300, Color: strPtr("#00ADD8")},
					{Name: "C", Size: 100, Color: strPtr("#555555")},
				},
			},
			{
				Name:         "alice/beta",
				Stars:        5,
				Forks:        1,
				LinesChanged: 20,
				Views:        10,
				Private:      true,
				Languages: []Language{
					{Name: "Go", Size: 200, Color: strPtr("#111111")},
					{Name: "Secret", Size: 50, Color: nil},
				},
			},
			{
				Name:  "alice/vendor/lib",
				Stars: 100,
				Views: 1,
			},
		},
	}

	agg := AggregateStats(&stats, []string{"ALICE/VENDOR*"}, []string{"c"}, false)
	if agg.Stars != 15 || agg.Forks != 3 || agg.LinesChanged != 120 || agg.Views != 60 || agg.Repos != 2 {
		t.Fatalf("unexpected sums: %+v", agg)
	}
	if agg.Contributions != 15 {
		t.Fatalf("contributions = %d, want 15", agg.Contributions)
	}
	if agg.Followers != 9 {
		t.Fatalf("followers = %d, want 9", agg.Followers)
	}
	if agg.CommitContributions != 3 || agg.PRContributions != 4 || agg.IssueContributions != 2 || agg.ReviewContributions != 5 {
		t.Fatalf("unexpected contribution breakdown: %+v", agg)
	}

	if len(agg.Languages) != 2 {
		t.Fatalf("languages = %+v, want Go and Secret", agg.Languages)
	}
	if agg.Languages[0].Name != "Go" || agg.Languages[0].Size != 500 {
		t.Fatalf("first language = %+v", agg.Languages[0])
	}
	if !agg.Languages[0].HasColor || agg.Languages[0].Color != "#111111" {
		t.Fatalf("last color should win: %+v", agg.Languages[0])
	}
	if agg.Languages[1].Name != "Secret" || agg.Languages[1].HasColor {
		t.Fatalf("second language = %+v", agg.Languages[1])
	}
	if agg.LanguagesTotal != 550 {
		t.Fatalf("languages total = %d, want 550", agg.LanguagesTotal)
	}
}

func TestAggregateStatsMergesCAndCpp(t *testing.T) {
	stats := Statistics{Repositories: []Repository{{
		Languages: []Language{
			{Name: "C", Size: 300, Color: strPtr("#555555")},
			{Name: "C++", Size: 200, Color: strPtr("#f34b7d")},
			{Name: "Go", Size: 100, Color: strPtr("#00ADD8")},
		},
	}}}
	agg := AggregateStats(&stats, nil, nil, false)
	if len(agg.Languages) != 2 {
		t.Fatalf("languages = %+v, want C/C++ and Go", agg.Languages)
	}
	if agg.Languages[0].Name != "C/C++" || agg.Languages[0].Size != 500 {
		t.Fatalf("merged language = %+v, want C/C++ with size 500", agg.Languages[0])
	}
	if !agg.Languages[0].HasColor || agg.Languages[0].Color != "#f34b7d" {
		t.Fatalf("merged color = %+v, want the C++ color", agg.Languages[0])
	}
	if agg.LanguagesTotal != 600 {
		t.Fatalf("languages total = %d, want 600", agg.LanguagesTotal)
	}
}

func TestAggregateStatsPrivate(t *testing.T) {
	stats := Statistics{Repositories: []Repository{{Name: "a/private", Private: true}}}
	agg := AggregateStats(&stats, nil, nil, true)
	if agg.Repos != 0 || agg.Languages != nil && len(agg.Languages) != 0 {
		t.Fatalf("private repo should be excluded: %+v", agg)
	}
}

func TestAggregateStatsEmpty(t *testing.T) {
	agg := AggregateStats(&Statistics{}, nil, nil, false)
	if agg.Repos != 0 || len(agg.Languages) != 0 {
		t.Fatalf("unexpected empty aggregate: %+v", agg)
	}
}

func TestAggregateStatsLanguageSortTies(t *testing.T) {
	stats := Statistics{Repositories: []Repository{{
		Languages: []Language{
			{Name: "B", Size: 10, Color: nil},
			{Name: "A", Size: 10, Color: nil},
			{Name: "Z", Size: 20, Color: nil},
		},
	}}}
	agg := AggregateStats(&stats, nil, nil, false)
	got := []string{agg.Languages[0].Name, agg.Languages[1].Name, agg.Languages[2].Name}
	want := []string{"Z", "B", "A"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}
