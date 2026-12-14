package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/smallghost42/github-stats/internal/stats"
	"github.com/smallghost42/github-stats/internal/template"
)

const (
	cardWidth = 440.0
	padX      = 28.0
	contentW  = cardWidth - 2*padX
)

func Overview(agg stats.Aggregate, tmpl string) (string, error) {
	return template.Fill(tmpl, map[string]template.Value{
		"name":          template.Str(agg.Name),
		"stars":         template.Int(agg.Stars),
		"forks":         template.Int(agg.Forks),
		"contributions": template.Int(agg.Contributions),
		"lines_changed": template.Int(agg.LinesChanged),
		"views":         template.Int(agg.Views),
		"repos":         template.Int(agg.Repos),
		"followers":     template.Int(agg.Followers),
	})
}

func Languages(agg stats.Aggregate, tmpl string) (string, error) {
	var progress strings.Builder
	var items strings.Builder

	for i, language := range agg.Languages {
		color := colorOr(language)
		percent := 0.0
		if agg.LanguagesTotal != 0 {
			percent = 100 * float64(language.Size) / float64(agg.LanguagesTotal)
		}

		fmt.Fprintf(&progress, "<span style=\"\n  background-color: %s; \n  width: %.3f%%;\n\" class=\"progress-item\"></span>", color, percent)
		fmt.Fprintf(&items, `<li style="animation-delay: %dms;">
  <svg 
      xmlns="http://www.w3.org/2000/svg" 
      class="octicon"
      style="fill: %s;" 
      viewBox="0 0 16 16" 
      version="1.1" 
      width="16" 
      height="16"
  ><path 
      fill-rule="evenodd" 
      d="M8 4a4 4 0 100 8 4 4 0 000-8z"
  ></path></svg>
  <span class="lang">%s</span>
  <span class="percent">%.2f%%</span>
</li>
`, (i+1)*150, color, language.Name, percent)
	}

	return template.Fill(tmpl, map[string]template.Value{
		"progress":  template.Str(progress.String()),
		"lang_list": template.Str(items.String()),
	})
}

type contributionItem struct {
	class string
	label string
	count uint64
}

func Contributions(agg stats.Aggregate, tmpl string) (string, error) {
	items := []contributionItem{
		{"c-commit", "COMMITS", agg.CommitContributions},
		{"c-pr", "PRS", agg.PRContributions},
		{"c-issue", "ISSUES", agg.IssueContributions},
		{"c-review", "REVIEWS", agg.ReviewContributions},
	}

	var total, maxCount uint64
	for _, item := range items {
		total += item.count
		if item.count > maxCount {
			maxCount = item.count
		}
	}

	const (
		baseline = 146.0
		minStem  = 6.0
		maxStem  = 42.0
	)

	var body strings.Builder
	body.WriteString(`<text x="28" y="30" class="eyebrow">CONTRIBUTIONS</text>`)
	body.WriteString(`<text x="412" y="30" text-anchor="end" class="eyebrow">ALL TIME</text>`)
	fmt.Fprintf(&body, `<text x="28" y="82" class="big">%s</text>`, fmtCount(total))
	fmt.Fprintf(&body, `<line x1="28" y1="%.0f" x2="412" y2="%.0f" class="axis"/>`, baseline, baseline)

	const column = contentW / 4
	for i, item := range items {
		cx := padX + column*float64(i) + column/2
		if item.count > 0 && maxCount > 0 {
			height := minStem + maxStem*math.Sqrt(float64(item.count)/float64(maxCount))
			top := baseline - height
			fill := item.class + "-fill"
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="6" class="%s" opacity="0.14"/>`, cx, top, fill)
			fmt.Fprintf(&body, `<line x1="%.2f" y1="%.0f" x2="%.2f" y2="%.2f" class="stem %s"/>`, cx, baseline, cx, top, item.class)
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="2.6" class="%s"/>`, cx, top, fill)
		}
		fmt.Fprintf(&body, `<text x="%.2f" y="164" text-anchor="middle" class="value %s">%s</text>`, cx, item.class+"-fill", fmtCount(item.count))
		fmt.Fprintf(&body, `<text x="%.2f" y="177" text-anchor="middle" class="label">%s · %s</text>`, cx, item.label, fmtShare(item.count, total))
	}

	body.WriteString(`<line x1="28" y1="186" x2="412" y2="186" class="divider"/>`)

	micro := []struct {
		label string
		value uint64
	}{
		{"STARS", agg.Stars},
		{"FORKS", agg.Forks},
		{"FOLLOWERS", agg.Followers},
		{"REPOS", agg.Repos},
		{"LINES", agg.LinesChanged},
		{"VIEWS", agg.Views},
	}
	const microColumn = contentW / 6
	for i, item := range micro {
		cx := padX + microColumn*float64(i) + microColumn/2
		fmt.Fprintf(&body, `<text x="%.2f" y="197" text-anchor="middle" class="micro-value">%s</text>`, cx, fmtCompact(item.value))
		fmt.Fprintf(&body, `<text x="%.2f" y="207" text-anchor="middle" class="micro-label">%s</text>`, cx, item.label)
	}

	return template.Fill(tmpl, map[string]template.Value{
		"radar_body": template.Str(body.String()),
	})
}

func LanguageRadar(agg stats.Aggregate, tmpl string) (string, error) {
	var body strings.Builder
	body.WriteString(`<text x="28" y="30" class="eyebrow">LANGUAGES</text>`)
	body.WriteString(`<text x="412" y="30" text-anchor="end" class="eyebrow">BY FILE SIZE</text>`)

	if len(agg.Languages) == 0 || agg.LanguagesTotal == 0 {
		body.WriteString(`<text x="220" y="112" text-anchor="middle" class="dim">No language data</text>`)
		return template.Fill(tmpl, map[string]template.Value{
			"radar_body": template.Str(body.String()),
		})
	}

	const (
		maxLangs = 6
		rowY     = 64.0
		rowStep  = 24.0
		barX     = 124.0
		barWidth = 248.0
	)

	type languageRow struct {
		name     string
		size     uint64
		color    string
		hasColor bool
		isOther  bool
	}

	rows := make([]languageRow, 0, maxLangs)
	for _, language := range agg.Languages {
		rows = append(rows, languageRow{
			name:     language.Name,
			size:     language.Size,
			color:    language.Color,
			hasColor: language.HasColor,
		})
	}
	if len(rows) > maxLangs {
		other := languageRow{name: "Other", isOther: true}
		for _, language := range rows[maxLangs-1:] {
			other.size += language.size
		}
		rows = append(rows[:maxLangs-1], other)
	}

	for i, language := range rows {
		y := rowY + float64(i)*rowStep
		percent := 100 * float64(language.size) / float64(agg.LanguagesTotal)
		length := barWidth * percent / 100
		if length < 3 {
			length = 3
		}

		barClass, dotClass, colorAttrs := "lang-default", "lang-default-dot", ""
		if language.isOther {
			barClass, dotClass = "lang-other", "lang-other-dot"
		} else if color, ok := safeColor(language.color, language.hasColor); ok {
			barClass, dotClass = "lang-color", "lang-color-dot"
			colorAttrs = fmt.Sprintf(` stroke="%s" fill="%s"`, color, color)
		}

		fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="track"/>`, barX, y, barX+barWidth, y)
		fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="bar %s"%s/>`, barX, y, barX+length, y, barClass, colorAttrs)
		fmt.Fprintf(&body, `<circle cx="%.1f" cy="%.1f" r="2.4" class="dot %s"%s/>`, barX+length, y, dotClass, colorAttrs)
		fmt.Fprintf(&body, `<text x="28" y="%.1f" class="lang-name">%s</text>`, y+4, escape(truncate(language.name, 14)))
		fmt.Fprintf(&body, `<text x="412" y="%.1f" text-anchor="end" class="lang-pct">%.1f%%</text>`, y+4, percent)
	}

	return template.Fill(tmpl, map[string]template.Value{
		"radar_body": template.Str(body.String()),
	})
}

func colorOr(language stats.LanguageStat) string {
	if color, ok := safeColor(language.Color, language.HasColor); ok {
		return color
	}
	return "#000"
}

func safeColor(value string, ok bool) (string, bool) {
	if !ok || (len(value) != 4 && len(value) != 7) || value[0] != '#' {
		return "", false
	}
	for _, c := range value[1:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return "", false
		}
	}
	return value, true
}

func fmtCount(n uint64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + (len(s)-1)/3)
	head := len(s) % 3
	if head == 0 {
		head = 3
	}
	b.WriteString(s[:head])
	for i := head; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func fmtShare(count, total uint64) string {
	if total == 0 || count == 0 {
		return "0%"
	}
	share := 100 * float64(count) / float64(total)
	return strings.TrimSuffix(fmt.Sprintf("%.1f", share), ".0") + "%"
}

func fmtCompact(n uint64) string {
	unit := struct {
		limit float64
		label string
	}{1, ""}
	switch {
	case n >= 999_500_000_000:
		unit.limit, unit.label = 1e12, "T"
	case n >= 999_500_000:
		unit.limit, unit.label = 1e9, "B"
	case n >= 999_500:
		unit.limit, unit.label = 1e6, "M"
	case n >= 1_000:
		unit.limit, unit.label = 1e3, "k"
	default:
		return fmt.Sprintf("%d", n)
	}
	scaled := float64(n) / unit.limit
	if scaled >= 100 {
		return fmt.Sprintf("%.0f%s", scaled, unit.label)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", scaled), ".0") + unit.label
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}

func escape(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return replacer.Replace(s)
}
