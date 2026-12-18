package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/smallghost42/github-stats/internal/stats"
	"github.com/smallghost42/github-stats/internal/template"
)

type contributionItem struct {
	class string
	label string
	count uint64
}

type contributionLayout struct {
	x0, x1      float64
	titleY      float64
	heroY       float64
	baselineY   float64
	valueY      float64
	labelY      float64
	dividerY    float64
	microValueY float64
	microLabelY float64
}

type languageLayout struct {
	x0, x1   float64
	headerY  float64
	rowY     float64
	rowStep  float64
	barX     float64
	barWidth float64
	nameMax  int
	pctX     float64
}

func Contributions(agg stats.Aggregate, tmpl string) (string, error) {
	body := contributionBody(agg, contributionLayout{
		x0: 28, x1: 412,
		titleY: 30, heroY: 82, baselineY: 146,
		valueY: 164, labelY: 177,
		dividerY:    184,
		microValueY: 201, microLabelY: 213,
	})
	return template.Fill(tmpl, map[string]template.Value{
		"radar_body": template.Str(body),
	})
}

func contributionBody(agg stats.Aggregate, l contributionLayout) string {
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
		minStem = 6.0
		maxStem = 42.0
	)

	var body strings.Builder
	fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" class="eyebrow">CONTRIBUTIONS</text>`, l.x0, l.titleY)
	fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" text-anchor="end" class="eyebrow">ALL TIME</text>`, l.x1, l.titleY)
	fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" class="big">%s</text>`, l.x0, l.heroY, fmtCount(total))
	fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="axis"/>`, l.x0, l.baselineY, l.x1, l.baselineY)

	column := (l.x1 - l.x0) / 4
	for i, item := range items {
		cx := l.x0 + column*float64(i) + column/2
		if item.count > 0 && maxCount > 0 {
			height := minStem + maxStem*math.Sqrt(float64(item.count)/float64(maxCount))
			top := l.baselineY - height
			fill := item.class + "-fill"
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="6" class="%s" opacity="0.14"/>`, cx, top, fill)
			fmt.Fprintf(&body, `<line x1="%.2f" y1="%.1f" x2="%.2f" y2="%.2f" class="stem %s"/>`, cx, l.baselineY, cx, top, item.class)
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="2.6" class="%s"/>`, cx, top, fill)
		}
		fmt.Fprintf(&body, `<text x="%.2f" y="%.1f" text-anchor="middle" class="value %s">%s</text>`, cx, l.valueY, item.class+"-fill", fmtCount(item.count))
		fmt.Fprintf(&body, `<text x="%.2f" y="%.1f" text-anchor="middle" class="label">%s · %s</text>`, cx, l.labelY, item.label, fmtShare(item.count, total))
	}

	fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="divider"/>`, l.x0, l.dividerY, l.x1, l.dividerY)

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
	microColumn := (l.x1 - l.x0) / 6
	for i, item := range micro {
		cx := l.x0 + microColumn*float64(i) + microColumn/2
		fmt.Fprintf(&body, `<text x="%.2f" y="%.1f" text-anchor="middle" class="micro-value">%s</text>`, cx, l.microValueY, fmtCompact(item.value))
		fmt.Fprintf(&body, `<text x="%.2f" y="%.1f" text-anchor="middle" class="micro-label">%s</text>`, cx, l.microLabelY, item.label)
	}

	return body.String()
}

func LanguageRadar(agg stats.Aggregate, tmpl string) (string, error) {
	body := languageBody(agg, languageLayout{
		x0: 28, x1: 412, headerY: 30,
		rowY: 66, rowStep: 26,
		barX: 124, barWidth: 248,
		nameMax: 14, pctX: 412,
	})
	return template.Fill(tmpl, map[string]template.Value{
		"radar_body": template.Str(body),
	})
}

func languageBody(agg stats.Aggregate, l languageLayout) string {
	var body strings.Builder
	fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" class="eyebrow">LANGUAGES</text>`, l.x0, l.headerY)
	fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" text-anchor="end" class="eyebrow">BY FILE SIZE</text>`, l.x1, l.headerY)

	if len(agg.Languages) == 0 || agg.LanguagesTotal == 0 {
		fmt.Fprintf(&body, `<text x="%.1f" y="112" text-anchor="middle" class="dim">No language data</text>`, (l.x0+l.x1)/2)
		return body.String()
	}

	const maxNamed = 5

	type languageRow struct {
		name     string
		size     uint64
		color    string
		hasColor bool
		isOther  bool
	}

	rows := make([]languageRow, 0, maxNamed+1)
	for _, language := range agg.Languages {
		rows = append(rows, languageRow{
			name:     language.Name,
			size:     language.Size,
			color:    language.Color,
			hasColor: language.HasColor,
		})
	}
	if len(rows) > maxNamed {
		other := languageRow{name: "Other", isOther: true}
		for _, language := range rows[maxNamed:] {
			other.size += language.size
		}
		rows = append(rows[:maxNamed], other)
	}

	for i, language := range rows {
		y := l.rowY + float64(i)*l.rowStep
		percent := 100 * float64(language.size) / float64(agg.LanguagesTotal)
		length := l.barWidth * percent / 100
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

		fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="track"/>`, l.barX, y, l.barX+l.barWidth, y)
		fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="bar %s"%s/>`, l.barX, y, l.barX+length, y, barClass, colorAttrs)
		fmt.Fprintf(&body, `<circle cx="%.1f" cy="%.1f" r="2.4" class="dot %s"%s/>`, l.barX+length, y, dotClass, colorAttrs)
		fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" class="lang-name">%s</text>`, l.x0, y+4, escape(truncate(language.name, l.nameMax)))
		fmt.Fprintf(&body, `<text x="%.1f" y="%.1f" text-anchor="end" class="lang-pct">%.1f%%</text>`, l.pctX, y+4, percent)
	}

	return body.String()
}

func Combined(agg stats.Aggregate, tmpl string) (string, error) {
	body := combinedContributions(agg) + combinedLanguages(agg)
	return template.Fill(tmpl, map[string]template.Value{
		"combined_body": template.Str(body),
	})
}

func combinedContributions(agg stats.Aggregate) string {
	items := []struct {
		label string
		count uint64
		color string
		x     float64
		dash  string
	}{
		{"COMMITS", agg.CommitContributions, "#3fb950", 52, "6 2"},
		{"PRS", agg.PRContributions, "#a371f7", 158, "5 2"},
		{"ISSUES", agg.IssueContributions, "#f85149", 262, "4 2"},
		{"REVIEWS", agg.ReviewContributions, "#f0883e", 362, "4 2"},
	}

	var total, maxCount uint64
	for _, item := range items {
		total += item.count
		if item.count > maxCount {
			maxCount = item.count
		}
	}

	const (
		minStem = 6.0
		maxStem = 60.0
	)

	var body strings.Builder
	body.WriteString(`<g transform="translate(40, 82)">`)
	body.WriteString(`<text x="0" y="0" class="mono label">CONTRIBUTIONS</text>`)
	body.WriteString(`<line x1="0" y1="6" x2="108" y2="6" class="divider" stroke-width="1" stroke-dasharray="2 2"/>`)
	body.WriteString(`<text x="415" y="0" text-anchor="end" class="mono catalog-tag">EPOCH // ALL-TIME</text>`)
	fmt.Fprintf(&body, `<text x="0" y="48" class="pixel-num val-main" font-size="44">%s</text>`, fmtCount(total))
	body.WriteString(`<rect x="0" y="55" width="128" height="3" fill="url(#barMatrix)"/>`)
	body.WriteString(`<line x1="0" y1="128" x2="415" y2="128" class="divider" stroke-width="1.5"/>`)
	body.WriteString(`<line x1="0" y1="125" x2="0" y2="131" class="tick" stroke-width="1"/>`)
	body.WriteString(`<line x1="415" y1="125" x2="415" y2="131" class="tick" stroke-width="1"/>`)

	for _, item := range items {
		if item.count > 0 && maxCount > 0 {
			height := minStem + (maxStem-minStem)*math.Sqrt(float64(item.count)/float64(maxCount))
			top := 128 - height
			fmt.Fprintf(&body, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="128" stroke="%s" stroke-width="3" stroke-dasharray="%s"/>`, item.x, top, item.x, item.color, item.dash)
			fmt.Fprintf(&body, `<rect x="%.1f" y="%.1f" width="10" height="10" fill="none" stroke="%s" stroke-width="1.2"/>`, item.x-5, top-5, item.color)
			fmt.Fprintf(&body, `<rect x="%.1f" y="%.1f" width="6" height="6" fill="%s" filter="url(#glow)"/>`, item.x-3, top-3, item.color)
		}
		fmt.Fprintf(&body, `<text x="%.1f" y="150" text-anchor="middle" class="pixel-num" font-size="16" fill="%s">%s</text>`, item.x, item.color, fmtCount(item.count))
		fmt.Fprintf(&body, `<text x="%.1f" y="164" text-anchor="middle" class="mono sub-label">%s · %s</text>`, item.x, item.label, fmtShare(item.count, total))
	}

	body.WriteString(`<line x1="0" y1="176" x2="415" y2="176" class="divider" stroke-width="1" stroke-dasharray="2 2"/>`)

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
	centers := [6]float64{30, 98, 172, 246, 316, 384}
	separators := [5]float64{65, 132, 212, 280, 352}
	for i, item := range micro {
		fmt.Fprintf(&body, `<g transform="translate(%.1f, 196)">`, centers[i])
		fmt.Fprintf(&body, `<text x="0" y="0" text-anchor="middle" class="pixel-num val-main" font-size="15">%s</text>`, fmtCompact(item.value))
		fmt.Fprintf(&body, `<text x="0" y="14" text-anchor="middle" class="mono sub-label">%s</text>`, item.label)
		body.WriteString(`</g>`)
	}
	for _, x := range separators {
		fmt.Fprintf(&body, `<line x1="%.1f" y1="186" x2="%.1f" y2="210" class="divider" stroke-width="1" stroke-dasharray="2 2"/>`, x, x)
	}

	body.WriteString(`</g>`)
	return body.String()
}

func combinedLanguages(agg stats.Aggregate) string {
	var body strings.Builder
	body.WriteString(`<g transform="translate(508, 82)">`)
	body.WriteString(`<text x="0" y="0" class="mono label">LANGUAGES</text>`)
	body.WriteString(`<line x1="0" y1="6" x2="82" y2="6" class="divider" stroke-width="1" stroke-dasharray="2 2"/>`)
	body.WriteString(`<text x="332" y="0" text-anchor="end" class="mono catalog-tag">SPEC // FILE-SIZE</text>`)

	if len(agg.Languages) == 0 || agg.LanguagesTotal == 0 {
		body.WriteString(`<text x="0" y="54" class="mono dim">No language data</text>`)
		body.WriteString(`</g>`)
		return body.String()
	}

	const maxNamed = 5

	type languageRow struct {
		name     string
		size     uint64
		color    string
		hasColor bool
		isOther  bool
	}

	rows := make([]languageRow, 0, maxNamed+1)
	for i, language := range agg.Languages {
		if i >= maxNamed {
			break
		}
		rows = append(rows, languageRow{
			name:     language.Name,
			size:     language.Size,
			color:    language.Color,
			hasColor: language.HasColor,
		})
	}
	if len(agg.Languages) > maxNamed {
		other := languageRow{name: "Other", isOther: true}
		for _, language := range agg.Languages[maxNamed:] {
			other.size += language.Size
		}
		rows = append(rows, other)
	}

	for i, language := range rows {
		y := 34 + float64(i)*34
		percent := 100 * float64(language.size) / float64(agg.LanguagesTotal)
		width := 175 * percent / 100
		if language.size > 0 && width < 6 {
			width = 6
		}
		if width > 175 {
			width = 175
		}

		fillColor, markerColor := "#8b949e", "#d0d7de"
		if !language.isOther {
			if color, ok := safeColor(language.color, language.hasColor); ok {
				fillColor = color
				if light, ok := lightenColor(color); ok {
					markerColor = light
				}
			}
		}
		end := 98 + width

		fmt.Fprintf(&body, `<g transform="translate(0, %.1f)">`, y)
		fmt.Fprintf(&body, `<text x="0" y="4" class="mono val-main" font-size="13">%s</text>`, escape(truncate(language.name, 11)))
		body.WriteString(`<rect x="98" y="-5" width="175" height="10" fill="url(#barMatrix)" class="track" stroke-width="1.2"/>`)
		fmt.Fprintf(&body, `<rect x="98" y="-4" width="%.1f" height="8" fill="%s"/>`, width, fillColor)
		fmt.Fprintf(&body, `<rect x="%.1f" y="-6" width="6" height="12" fill="none" stroke="%s" stroke-width="1.2"/>`, end-3, markerColor)
		fmt.Fprintf(&body, `<text x="332" y="4" text-anchor="end" class="mono val-main" font-size="12.5">%.1f%%</text>`, percent)
		body.WriteString(`</g>`)
	}

	body.WriteString(`</g>`)
	return body.String()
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

func lightenColor(value string) (string, bool) {
	r, g, b, ok := parseHex(value)
	if !ok {
		return "", false
	}

	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255
	maxC := math.Max(rf, math.Max(gf, bf))
	minC := math.Min(rf, math.Min(gf, bf))
	l := (maxC + minC) / 2

	var h, s float64
	if maxC != minC {
		d := maxC - minC
		if l > 0.5 {
			s = d / (2 - maxC - minC)
		} else {
			s = d / (maxC + minC)
		}
		switch maxC {
		case rf:
			h = (gf - bf) / d
			if gf < bf {
				h += 6
			}
		case gf:
			h = (bf-rf)/d + 2
		default:
			h = (rf-gf)/d + 4
		}
		h /= 6
	}
	if l < 0.72 {
		l = 0.72
	}

	var r2, g2, b2 float64
	if s == 0 {
		r2, g2, b2 = l, l, l
	} else {
		var q float64
		if l < 0.5 {
			q = l * (1 + s)
		} else {
			q = l + s - l*s
		}
		p := 2*l - q
		r2 = hueToRGB(p, q, h+1.0/3)
		g2 = hueToRGB(p, q, h)
		b2 = hueToRGB(p, q, h-1.0/3)
	}

	return fmt.Sprintf("#%02x%02x%02x",
		int(math.Round(r2*255)),
		int(math.Round(g2*255)),
		int(math.Round(b2*255)),
	), true
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 1.0/2:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}

func parseHex(value string) (int, int, int, bool) {
	if len(value) == 4 && value[0] == '#' {
		value = "#" + string([]byte{value[1], value[1], value[2], value[2], value[3], value[3]})
	}
	if len(value) != 7 || value[0] != '#' {
		return 0, 0, 0, false
	}
	r, ok := parseHexByte(value[1], value[2])
	if !ok {
		return 0, 0, 0, false
	}
	g, ok := parseHexByte(value[3], value[4])
	if !ok {
		return 0, 0, 0, false
	}
	b, ok := parseHexByte(value[5], value[6])
	if !ok {
		return 0, 0, 0, false
	}
	return r, g, b, true
}

func parseHexByte(hi, lo byte) (int, bool) {
	h, ok := parseHexNibble(hi)
	if !ok {
		return 0, false
	}
	l, ok := parseHexNibble(lo)
	if !ok {
		return 0, false
	}
	return h*16 + l, true
}

func parseHexNibble(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10, true
	}
	return 0, false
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
