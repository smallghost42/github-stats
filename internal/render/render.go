package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/smallghost42/github-stats/internal/stats"
	"github.com/smallghost42/github-stats/internal/template"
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

func Contributions(agg stats.Aggregate, tmpl string) (string, error) {
	const (
		cx      = 222.0
		cy      = 118.0
		radius  = 62.0
		minFrac = 0.08
	)
	rad := math.Pi / 180.0

	items := []struct {
		label  string
		count  uint64
		color  string
		angle  float64
		lx     float64
		ly     float64
		anchor string
	}{
		{"Commits", agg.CommitContributions, "#3fb950", -90, 222, 48, "middle"},
		{"Pull requests", agg.PRContributions, "#a371f7", 0, 292, 122, "start"},
		{"Issues", agg.IssueContributions, "#f85149", 90, 222, 198, "middle"},
		{"Code reviews", agg.ReviewContributions, "#ffa657", 180, 152, 122, "end"},
	}

	var total, maxCount uint64
	for _, item := range items {
		total += item.count
		if item.count > maxCount {
			maxCount = item.count
		}
	}

	var outer [4][2]float64
	var values [4][2]float64
	for i, item := range items {
		cosine := math.Cos(item.angle * rad)
		sine := math.Sin(item.angle * rad)
		outer[i] = [2]float64{cx + radius*cosine, cy + radius*sine}
		frac := 0.0
		if maxCount != 0 {
			frac = float64(item.count) / float64(maxCount)
		}
		r := 0.0
		if item.count > 0 {
			r = math.Max(frac, minFrac) * radius
		}
		values[i] = [2]float64{cx + r*cosine, cy + r*sine}
	}

	var body strings.Builder
	for _, f := range []float64{0.25, 0.5, 0.75, 1.0} {
		body.WriteString("<polygon class=\"grid\" points=\"")
		for i, item := range items {
			if i > 0 {
				body.WriteByte(' ')
			}
			x := cx + f*radius*math.Cos(item.angle*rad)
			y := cy + f*radius*math.Sin(item.angle*rad)
			body.WriteString(pt(x, y))
		}
		body.WriteString("\"/>\n")
	}

	for _, p := range outer {
		fmt.Fprintf(&body, "<line class=\"axis\" x1=\"%s\" y1=\"%s\" x2=\"%s\" y2=\"%s\"/>\n",
			num(cx), num(cy), num(p[0]), num(p[1]))
	}

	if maxCount > 0 {
		body.WriteString("<polygon fill=\"#3fb950\" fill-opacity=\"0.18\" stroke=\"#3fb950\" stroke-width=\"2\" stroke-linejoin=\"round\" points=\"")
		for i, p := range values {
			if i > 0 {
				body.WriteByte(' ')
			}
			body.WriteString(pt(p[0], p[1]))
		}
		body.WriteString("\"/>\n")
	}

	for i, item := range items {
		p := values[i]
		fmt.Fprintf(&body, "<circle cx=\"%s\" cy=\"%s\" r=\"3\" fill=\"%s\"/>\n",
			num(p[0]), num(p[1]), item.color)
		fmt.Fprintf(&body, "<text x=\"%s\" y=\"%s\" text-anchor=\"%s\"><tspan class=\"name\" fill=\"%s\">%s </tspan><tspan class=\"count\">%s</tspan></text>\n",
			num(item.lx), num(item.ly), item.anchor, item.color, item.label, fmtCount(item.count))
	}

	fmt.Fprintf(&body, "<text x=\"222\" y=\"28\" text-anchor=\"middle\" class=\"total\">Total: %s</text>\n", fmtCount(total))

	return template.Fill(tmpl, map[string]template.Value{
		"radar_body": template.Str(body.String()),
	})
}

func LanguageRadar(agg stats.Aggregate, tmpl string) (string, error) {
	const (
		cx        = 168.0
		cy        = 112.0
		radius    = 64.0
		maxAxes   = 6
		legendGap = 27.0
	)
	rad := math.Pi / 180.0

	n := len(agg.Languages)
	if n > maxAxes {
		n = maxAxes
	}

	var body strings.Builder
	if n == 0 {
		body.WriteString("<text x=\"168\" y=\"116\" text-anchor=\"middle\" class=\"dim\">No language data</text>\n")
		return template.Fill(tmpl, map[string]template.Value{
			"radar_body": template.Str(body.String()),
		})
	}

	languages := agg.Languages[:n]
	totalFrac := float64(agg.LanguagesTotal)
	maxFrac := float64(languages[0].Size)

	for _, f := range []float64{0.25, 0.5, 0.75, 1.0} {
		body.WriteString("<polygon class=\"grid\" points=\"")
		for i := 0; i < n; i++ {
			angle := (-90 + float64(i)*360/float64(n)) * rad
			x := cx + f*radius*math.Cos(angle)
			y := cy + f*radius*math.Sin(angle)
			if i > 0 {
				body.WriteByte(' ')
			}
			body.WriteString(pt(x, y))
		}
		body.WriteString("\"/>\n")
	}

	type item struct {
		ox, oy, x, y, lx, ly float64
		color                string
		percent              float64
	}
	items := make([]item, n)
	var polygon strings.Builder
	for i := 0; i < n; i++ {
		language := languages[i]
		size := float64(language.Size)
		angle := (-90 + float64(i)*360/float64(n)) * rad
		cosine := math.Cos(angle)
		sine := math.Sin(angle)
		frac := 0.0
		if maxFrac != 0 {
			frac = size / maxFrac
		}
		r := frac * radius
		percent := 100 * size / totalFrac
		items[i] = item{
			ox:      cx + radius*cosine,
			oy:      cy + radius*sine,
			x:       cx + r*cosine,
			y:       cy + r*sine,
			lx:      cx + (radius+14)*cosine,
			ly:      cy + (radius+14)*sine,
			color:   colorOr(language),
			percent: percent,
		}
		if i > 0 {
			polygon.WriteByte(' ')
		}
		polygon.WriteString(pt(items[i].x, items[i].y))
	}

	body.WriteString("<polygon fill=\"#58a6ff\" fill-opacity=\"0.18\" stroke=\"#58a6ff\" stroke-width=\"2\" stroke-linejoin=\"round\" points=\"")
	body.WriteString(polygon.String())
	body.WriteString("\"/>\n")

	for _, item := range items {
		fmt.Fprintf(&body, "<line class=\"axis\" x1=\"%s\" y1=\"%s\" x2=\"%s\" y2=\"%s\"/>\n",
			num(cx), num(cy), num(item.ox), num(item.oy))
		fmt.Fprintf(&body, "<circle cx=\"%s\" cy=\"%s\" r=\"3\" fill=\"%s\"/>\n",
			num(item.x), num(item.y), item.color)
		fmt.Fprintf(&body, "<text x=\"%s\" y=\"%s\" text-anchor=\"middle\" class=\"axis-label\" fill=\"%s\"><tspan font-weight=\"600\">%.1f%%</tspan></text>\n",
			num(item.lx), num(item.ly), item.color, item.percent)
	}

	ly0 := cy - float64(n-1)*legendGap/2
	for i := 0; i < n; i++ {
		language := languages[i]
		size := float64(language.Size)
		color := colorOr(language)
		percent := 100 * size / totalFrac
		y := ly0 + float64(i)*legendGap

		fmt.Fprintf(&body, "<circle cx=\"290\" cy=\"%s\" r=\"3\" fill=\"%s\"/>\n", num(y-4), color)

		name := language.Name
		if len(name) > 12 {
			name = name[:11] + "…"
		}
		fmt.Fprintf(&body, "<text x=\"300\" y=\"%s\" class=\"legend-name\">%s</text>\n", num(y), name)
		fmt.Fprintf(&body, "<text x=\"425\" y=\"%s\" text-anchor=\"end\" class=\"legend-percent\">%.1f%%</text>\n", num(y), percent)
	}

	return template.Fill(tmpl, map[string]template.Value{
		"radar_body": template.Str(body.String()),
	})
}

func colorOr(language stats.LanguageStat) string {
	if language.HasColor {
		return language.Color
	}
	return "#000"
}

func num(x float64) string {
	return fmt.Sprintf("%.1f", x)
}

func pt(x, y float64) string {
	return fmt.Sprintf("%.1f,%.1f", x, y)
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
