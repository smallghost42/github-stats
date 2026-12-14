package stats

import (
	"sort"

	"github.com/smallghost42/github-stats/internal/glob"
)

// LanguageStat is one aggregated language, ready for rendering.
type LanguageStat struct {
	Name     string
	Size     uint64
	Color    string
	HasColor bool
}

// Aggregate is the reduced data used to render the SVG cards.
type Aggregate struct {
	Name                string
	Stars               uint64
	Forks               uint64
	LinesChanged        uint64
	Views               uint64
	Repos               uint64
	Followers           uint64
	Contributions       uint64
	CommitContributions uint64
	PRContributions     uint64
	IssueContributions  uint64
	ReviewContributions uint64
	LanguagesTotal      uint64
	Languages           []LanguageStat
}

// AggregateStats sums repositories and languages, applying the exclusion
// filters.
func AggregateStats(stats *Statistics, excludeRepos, excludeLangs []string, excludePrivate bool) Aggregate {
	agg := Aggregate{
		Name:      stats.Name,
		Followers: uint64(stats.Followers),
		Contributions: uint64(stats.RepoContributions) +
			uint64(stats.IssueContributions) +
			uint64(stats.CommitContributions) +
			uint64(stats.PRContributions) +
			uint64(stats.ReviewContributions),
		CommitContributions: uint64(stats.CommitContributions),
		PRContributions:     uint64(stats.PRContributions),
		IssueContributions:  uint64(stats.IssueContributions),
		ReviewContributions: uint64(stats.ReviewContributions),
	}

	sizes := make(map[string]uint64)
	colors := make(map[string]string)
	order := make([]string, 0)

	for _, repository := range stats.Repositories {
		if glob.MatchAny(excludeRepos, repository.Name) || (excludePrivate && repository.Private) {
			continue
		}
		agg.Stars += uint64(repository.Stars)
		agg.Forks += uint64(repository.Forks)
		agg.LinesChanged += uint64(repository.LinesChanged)
		agg.Views += uint64(repository.Views)
		agg.Repos++

		for _, language := range repository.Languages {
			if glob.MatchAny(excludeLangs, language.Name) {
				continue
			}
			name := canonicalLanguageName(language.Name)
			if _, ok := sizes[name]; !ok {
				order = append(order, name)
			}
			if language.Color != nil {
				_, seen := colors[name]
				if name != "C/C++" || language.Name == "C++" || !seen {
					colors[name] = *language.Color
				}
			}
			sizes[name] += uint64(language.Size)
			agg.LanguagesTotal += uint64(language.Size)
		}
	}

	agg.Languages = make([]LanguageStat, 0, len(order))
	for _, name := range order {
		color, ok := colors[name]
		agg.Languages = append(agg.Languages, LanguageStat{
			Name:     name,
			Size:     sizes[name],
			Color:    color,
			HasColor: ok,
		})
	}
	sort.SliceStable(agg.Languages, func(i, j int) bool {
		return agg.Languages[i].Size > agg.Languages[j].Size
	})

	return agg
}

func canonicalLanguageName(name string) string {
	if name == "C" || name == "C++" {
		return "C/C++"
	}
	return name
}
