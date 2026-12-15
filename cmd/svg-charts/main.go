// Command svg-charts renders SVG figures from a JSON chart spec.
//
// Usage:
//
//	go run ./cmd/svg-charts content/blog/data/housing-valuation-2026-q2/figures.json
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type spec struct {
	Figures []figure `json:"figures"`
}

type figure struct {
	Type      string           `json:"type"`
	Output    string           `json:"output"`
	Title     string           `json:"title"`
	Subtitle  string           `json:"subtitle"`
	Source    string           `json:"source"`
	Data      string           `json:"data"`
	Start     string           `json:"start"`
	Quartiles bool             `json:"quartiles"`
	Panels    []panel          `json:"panels"`
	Shades    []shade          `json:"shades"`
	Labels    map[string]label `json:"labels"`
}

type panel struct {
	Title     string   `json:"title"`
	Field     string   `json:"field"`
	Format    string   `json:"format"`
	Threshold string   `json:"threshold"`
	Stress    string   `json:"stress"`
	Log       bool     `json:"log"`
	Masks     []string `json:"masks"`
	Markers   []marker `json:"markers"`
}

type shade struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type marker struct {
	Field string `json:"field"`
	Class string `json:"class"`
}

type markerPoint struct {
	t time.Time
	v float64
}

type label struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Accent bool   `json:"accent"`
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: svg-charts <spec.json>")
	}
	specPath := os.Args[1]
	body, err := os.ReadFile(specPath)
	if err != nil {
		log.Fatal(err)
	}
	var s spec
	if err := json.Unmarshal(body, &s); err != nil {
		log.Fatal(err)
	}

	baseDir := filepath.Dir(specPath)
	for _, fig := range s.Figures {
		var svg string
		switch fig.Type {
		case "series":
			svg, err = seriesSVG(fig, baseDir)
		case "lollipop":
			svg, err = lollipopSVG(fig, baseDir)
		default:
			log.Fatalf("unknown figure type %q", fig.Type)
		}
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(fig.Output, []byte(svg), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", fig.Output)
	}
}

// formatValue applies the panel format and groups thousands for large values,
// so a price axis reads 1,049,255 rather than 1049255.
func formatValue(format string, v float64) string {
	s := fmt.Sprintf(format, v)
	if math.Abs(v) < 1000 {
		return s
	}
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	intPart, rest := s, ""
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart, rest = s[:dot], s[dot:]
	}
	var b strings.Builder
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	out := b.String() + rest
	if neg {
		return "-" + out
	}
	return out
}

func seriesSVG(fig figure, baseDir string) (string, error) {
	rows, err := readCSV(filepath.Join(baseDir, fig.Data))
	if err != nil {
		return "", err
	}

	const (
		width       = 900
		left        = 78
		right       = 132
		bottom      = 100
		panelHeight = 186
		panelGap    = 86
	)
	subtitleLines := wrapText(fig.Subtitle, (width-left-42)/7)
	top := 118 + (len(subtitleLines)-1)*subheadLineHeight
	plotWidth := width - left - right
	height := top + len(fig.Panels)*panelHeight + (len(fig.Panels)-1)*panelGap + bottom

	startTime := time.Time{}
	if fig.Start != "" {
		var err error
		startTime, err = time.Parse("2006-01-02", fig.Start)
		if err != nil {
			return "", fmt.Errorf("parse start %q: %w", fig.Start, err)
		}
	}

	// The horizontal range covers the data actually plotted, across every
	// panel, so a series that starts late does not reserve empty years.
	minTime, maxTime := time.Time{}, time.Time{}
	for _, row := range rows {
		t, err := time.Parse("2006-01-02", row["date"])
		if err != nil {
			return "", fmt.Errorf("parse date %q: %w", row["date"], err)
		}
		if !startTime.IsZero() && t.Before(startTime) {
			continue
		}
		for _, p := range fig.Panels {
			if row[p.Field] == "" {
				continue
			}
			masked := false
			for _, m := range p.Masks {
				if row[m] == "1" {
					masked = true
					break
				}
			}
			if masked {
				continue
			}
			if minTime.IsZero() || t.Before(minTime) {
				minTime = t
			}
			if maxTime.IsZero() || t.After(maxTime) {
				maxTime = t
			}
		}
	}
	if minTime.IsZero() {
		return "", fmt.Errorf("no plotted data")
	}
	span := maxTime.Sub(minTime).Hours()
	x := func(t time.Time) float64 {
		return float64(left) + (t.Sub(minTime).Hours()/span)*float64(plotWidth)
	}

	startYear, endYear := minTime.Year(), maxTime.Year()
	var yearTicks []int
	for year := int(math.Ceil(float64(startYear)/5) * 5); year <= endYear; year += 5 {
		yearTicks = append(yearTicks, year)
	}
	// Keep every boundary year. Crowded labels drop to a second row when drawn.
	const minGapYears = 5
	if len(yearTicks) == 0 || yearTicks[0] != startYear {
		yearTicks = append([]int{startYear}, yearTicks...)
	}
	if yearTicks[len(yearTicks)-1] != endYear {
		yearTicks = append(yearTicks, endYear)
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">
  <title id="title">%s</title>
  <desc id="desc">%s</desc>
  <style>%s</style>

  <rect width="%d" height="%d" class="bg"/>
  <text x="%d" y="38" class="heading">%s</text>
`, width, height, width, height, escape(fig.Title), escape(fig.Subtitle), styleBlock, width, height, left, escape(fig.Title))
	for i, line := range subtitleLines {
		fmt.Fprintf(&b, `  <text x="%d" y="%d" class="subhead">%s</text>
`, left, 62+i*subheadLineHeight, escape(line))
	}

	for i, p := range fig.Panels {
		topY := top + i*(panelHeight+panelGap)
		bottomY := topY + panelHeight

		var points []time.Time
		var values []float64
		markerPts := make([][]markerPoint, len(p.Markers))
		var thresholds []float64
		var stressed []bool
		var breaks []bool
		pendingBreak := false
		for _, row := range rows {
			masked := false
			for _, m := range p.Masks {
				if row[m] == "1" {
					masked = true
					break
				}
			}
			raw := row[p.Field]
			if masked || raw == "" {
				pendingBreak = len(points) > 0
				continue
			}
			t, err := time.Parse("2006-01-02", row["date"])
			if err != nil {
				return "", err
			}
			if !startTime.IsZero() && t.Before(startTime) {
				continue
			}
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return "", fmt.Errorf("parse %s %q: %w", p.Field, raw, err)
			}
			points = append(points, t)
			values = append(values, v)
			breaks = append(breaks, pendingBreak)
			pendingBreak = false

			if p.Threshold != "" {
				tv, err := strconv.ParseFloat(row[p.Threshold], 64)
				if err != nil {
					tv = math.NaN()
				}
				thresholds = append(thresholds, tv)
			}
			stressed = append(stressed, p.Stress != "" && row[p.Stress] == "1")

			for mi, mk := range p.Markers {
				rawMarker := row[mk.Field]
				if rawMarker == "" {
					continue
				}
				mv, err := strconv.ParseFloat(rawMarker, 64)
				if err != nil {
					continue
				}
				markerPts[mi] = append(markerPts[mi], markerPoint{t: t, v: mv})
			}
		}
		if len(values) == 0 {
			return "", fmt.Errorf("panel %q has no data", p.Title)
		}
		lastRaw := values[len(values)-1]
		if p.Log {
			for i := range values {
				values[i] = math.Log10(values[i])
			}
			for i := range thresholds {
				if !math.IsNaN(thresholds[i]) {
					thresholds[i] = math.Log10(thresholds[i])
				}
			}
			for i := range markerPts {
				for j := range markerPts[i] {
					markerPts[i][j].v = math.Log10(markerPts[i][j].v)
				}
			}
		}

		minimum, maximum := values[0], values[0]
		for _, v := range values {
			if v < minimum {
				minimum = v
			}
			if v > maximum {
				maximum = v
			}
		}
		for _, v := range thresholds {
			if math.IsNaN(v) {
				continue
			}
			if v < minimum {
				minimum = v
			}
			if v > maximum {
				maximum = v
			}
		}
		for _, pts := range markerPts {
			for _, mp := range pts {
				if mp.v < minimum {
					minimum = mp.v
				}
				if mp.v > maximum {
					maximum = mp.v
				}
			}
		}
		if maximum == minimum {
			maximum += 0.5
			minimum -= 0.5
		}
		pad := (maximum - minimum) * 0.08
		minimum -= pad
		maximum += pad
		y := func(v float64) float64 {
			return float64(bottomY) - ((v-minimum)/(maximum-minimum))*panelHeight
		}

		var path strings.Builder
		for j, v := range values {
			cmd := "L"
			if j == 0 || breaks[j] {
				cmd = "M"
			}
			fmt.Fprintf(&path, "%s%.1f,%.1f ", cmd, x(points[j]), y(v))
		}

		var thresholdPath strings.Builder
		if len(thresholds) > 0 {
			started := false
			for j, tv := range thresholds {
				if math.IsNaN(tv) {
					started = false
					continue
				}
				cmd := "L"
				if !started {
					cmd = "M"
					started = true
				}
				fmt.Fprintf(&thresholdPath, "%s%.1f,%.1f ", cmd, x(points[j]), y(tv))
			}
		}

		// Stressed runs are redrawn over the base line in the accent colour.
		var accentPaths []string
		if p.Stress != "" {
			var run strings.Builder
			inRun := false
			for j := range values {
				if stressed[j] && !breaks[j] {
					cmd := "L"
					if !inRun {
						cmd = "M"
						inRun = true
					}
					fmt.Fprintf(&run, "%s%.1f,%.1f ", cmd, x(points[j]), y(values[j]))
					continue
				}
				if inRun {
					accentPaths = append(accentPaths, run.String())
					run.Reset()
					inRun = false
				}
			}
			if inRun {
				accentPaths = append(accentPaths, run.String())
			}
		}

		fmt.Fprintf(&b, `<g>
    <text x="%d" y="%d" class="panel-title">%s</text>
    <text x="%d" y="%d" class="latest" text-anchor="end">%s</text>

    <rect x="%d" y="%d" width="%d" height="%d" class="plot"/>
`, left, topY-30, escape(p.Title), left+plotWidth, topY-30, formatValue(p.Format, lastRaw), left, topY, plotWidth, panelHeight)

		for _, sh := range fig.Shades {
			from, err := time.Parse("2006-01-02", sh.From)
			if err != nil {
				return "", fmt.Errorf("parse shade from %q: %w", sh.From, err)
			}
			to, err := time.Parse("2006-01-02", sh.To)
			if err != nil {
				return "", fmt.Errorf("parse shade to %q: %w", sh.To, err)
			}
			x1, x2 := x(from), x(to)
			fmt.Fprintf(&b, `    <rect x="%.1f" y="%d" width="%.1f" height="%d" class="shade"/>
`, x1, topY, x2-x1, panelHeight)
			if sh.Label != "" {
				fmt.Fprintf(&b, `    <text x="%.1f" y="%d" class="shade-label">%s</text>
`, x1+4, topY+13, escape(sh.Label))
			}
		}

		for _, fraction := range []float64{0, 0.5, 1} {
			value := minimum + (maximum-minimum)*fraction
			py := y(value)
			label := value
			if p.Log {
				label = math.Pow(10, value)
			}
			fmt.Fprintf(&b, `    <line x1="%d" y1="%.1f" x2="%d" y2="%.1f" class="grid"/>
    <text x="%d" y="%.1f" class="tick" text-anchor="end">%s</text>
`, left, py, left+plotWidth, py, left-10, py+4, formatValue(p.Format, label))
		}
		// A mark for every year, a label only where it will not collide. When
		// the end year crowds a decade mark, the decade keeps its mark and
		// loses its label.
		for _, year := range yearTicks {
			tickTime := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
			fmt.Fprintf(&b, `    <line x1="%.1f" y1="%d" x2="%.1f" y2="%d" class="tick-mark"/>
`, x(tickTime), bottomY, x(tickTime), bottomY+5)
		}
		var labelYears []int
		for _, y := range yearTicks {
			if len(labelYears) == 0 || y-labelYears[len(labelYears)-1] >= minGapYears {
				labelYears = append(labelYears, y)
			}
		}
		if len(labelYears) > 0 && labelYears[len(labelYears)-1] != endYear {
			for len(labelYears) > 1 && endYear-labelYears[len(labelYears)-2] < minGapYears {
				labelYears = labelYears[:len(labelYears)-1]
			}
			if len(labelYears) > 0 {
				labelYears[len(labelYears)-1] = endYear
			}
		}
		for _, year := range labelYears {
			tickTime := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
			px := x(tickTime)
			py := bottomY + 16
			fmt.Fprintf(&b, `    <text x="%.1f" y="%d" class="tick" text-anchor="end" transform="rotate(-45 %.1f %d)">%d</text>
`, px, py, px, py, year)
		}

		if fig.Quartiles {
			q1 := quantile(values, 0.25)
			q3 := quantile(values, 0.75)
			fmt.Fprintf(&b, `    <line x1="%d" y1="%.1f" x2="%d" y2="%.1f" class="quartile q3"/>
    <line x1="%d" y1="%.1f" x2="%d" y2="%.1f" class="quartile q1"/>
    <text x="%d" y="%.1f" class="quartile-label q3">75th</text>
    <text x="%d" y="%.1f" class="quartile-label q1">25th</text>
`, left, y(q3), left+plotWidth, y(q3), left, y(q1), left+plotWidth, y(q1), left+plotWidth+10, y(q3)+4, left+plotWidth+10, y(q1)+4)
		}

		if thresholdPath.Len() > 0 {
			fmt.Fprintf(&b, `    <path d="%s" class="threshold"/>
`, thresholdPath.String())
		}

		fmt.Fprintf(&b, `    <path d="%s" class="line"/>
`, path.String())

		for _, d := range accentPaths {
			fmt.Fprintf(&b, `    <path d="%s" class="line accent"/>
`, d)
		}
		for mi, pts := range markerPts {
			for _, mp := range pts {
				fmt.Fprintf(&b, `    <circle cx="%.1f" cy="%.1f" r="3.2" class="marker %s"/>
`, x(mp.t), y(mp.v), p.Markers[mi].Class)
			}
		}
		if p.Stress != "" {
			for j := range values {
				if !stressed[j] || breaks[j] {
					continue
				}
				leftOn := j > 0 && stressed[j-1] && !breaks[j]
				rightOn := j < len(values)-1 && stressed[j+1] && !breaks[j+1]
				if leftOn || rightOn {
					continue
				}
				fmt.Fprintf(&b, `    <circle cx="%.1f" cy="%.1f" r="2.5" class="dot accent"/>
`, x(points[j]), y(values[j]))
			}
		}

		fmt.Fprintf(&b, `  </g>
`)
	}

	fmt.Fprintf(&b, `
  <text x="%d" y="%d" class="foot">%s</text>
</svg>
`, left, height-22, escape(fig.Source))
	return b.String(), nil
}

func lollipopSVG(fig figure, baseDir string) (string, error) {
	rows, err := readCSV(filepath.Join(baseDir, fig.Data))
	if err != nil {
		return "", err
	}

	type bar struct {
		label  string
		detail string
		move   float64
		accent bool
	}
	bars := make([]bar, 0, len(rows))
	for _, row := range rows {
		value, err := strconv.ParseFloat(row["value"], 64)
		if err != nil {
			return "", fmt.Errorf("parse value %q: %w", row["value"], err)
		}
		move, err := strconv.ParseFloat(row["move_required_pct"], 64)
		if err != nil {
			return "", fmt.Errorf("parse move %q: %w", row["move_required_pct"], err)
		}
		l, ok := fig.Labels[row["measure"]+"|"+row["destination"]]
		if !ok {
			l = fig.Labels[row["measure"]]
		}
		detail := l.Detail
		if detail == "" {
			detail = row["destination"]
		} else {
			detail = fmt.Sprintf(detail, value)
		}
		bars = append(bars, bar{label: l.Label, detail: detail, move: move / 100, accent: l.Accent})
	}
	sort.SliceStable(bars, func(i, j int) bool { return bars[i].move > bars[j].move })

	const (
		width  = 900
		left   = 258
		right  = 112
		rowH   = 56
		bottom = 70
	)
	subtitleLines := wrapText(fig.Subtitle, (width-42-42)/7)
	sourceLines := wrapText(fig.Source, (width-42-42)/7)
	top := 116 + (len(subtitleLines)-1)*subheadLineHeight
	plotW := width - left - right
	height := top + len(bars)*rowH + bottom + (len(sourceLines)-1)*subheadLineHeight
	maxFall := 0.0
	for _, b := range bars {
		if b.move > maxFall {
			maxFall = b.move
		}
	}
	axisMax := math.Ceil(maxFall*10)/10 + 0.05
	x := func(move float64) float64 {
		return float64(left) + (move/axisMax)*float64(plotW)
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">
  <title id="title">%s</title>
  <desc id="desc">%s</desc>
  <style>%s</style>

  <rect width="%d" height="%d" class="bg"/>
  <text x="42" y="40" class="heading">%s</text>
`, width, height, width, height, escape(fig.Title), escape(fig.Subtitle), styleBlock, width, height, escape(fig.Title))
	for i, line := range subtitleLines {
		fmt.Fprintf(&b, `  <text x="42" y="%d" class="subhead">%s</text>
`, 66+i*subheadLineHeight, escape(line))
	}

	for tick := 0.0; tick <= axisMax; tick += 0.1 {
		fmt.Fprintf(&b, `  <line x1="%.1f" y1="%d" x2="%.1f" y2="%d" class="grid"/>
  <text x="%.1f" y="%d" class="tick" text-anchor="middle">%d%%</text>
`, x(tick), top-10, x(tick), top+len(bars)*rowH+2, x(tick), top+len(bars)*rowH+26, int(math.Round(tick*100)))
	}

	for i, row := range bars {
		y := top + i*rowH + rowH/2
		end := x(row.move)
		accentClass := ""
		if row.accent {
			accentClass = " accent"
		}
		fmt.Fprintf(&b, `  <text x="%d" y="%d" class="row-label" text-anchor="end">%s</text>
  <text x="%d" y="%d" class="row-detail" text-anchor="end">%s</text>
  <line x1="%.1f" y1="%d" x2="%.1f" y2="%d" class="stem%s"/>
  <circle cx="%.1f" cy="%d" r="6" class="dot%s"/>
  <text x="%.1f" y="%d" class="fall">%d%%</text>
`, left-18, y-2, escape(row.label), left-18, y+18, escape(row.detail), x(0), y, end, y, accentClass, end, y, accentClass, end+14, y+4, int(math.Round(row.move*100)))
	}

	fmt.Fprintf(&b, "\n")
	for i, line := range sourceLines {
		fmt.Fprintf(&b, `  <text x="42" y="%d" class="subhead">%s</text>
`, height-18-(len(sourceLines)-1-i)*subheadLineHeight, escape(line))
	}
	fmt.Fprintf(&b, "</svg>\n")
	return b.String(), nil
}

func readCSV(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	out := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		record := make(map[string]string, len(rows[0]))
		for i, key := range rows[0] {
			if i < len(row) {
				record[key] = row[i]
			}
		}
		out = append(out, record)
	}
	return out, nil
}

func quantile(values []float64, p float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	index := p * float64(len(sorted)-1)
	lo := int(math.Floor(index))
	hi := int(math.Ceil(index))
	return sorted[lo]*(1-(index-float64(lo))) + sorted[hi]*(index-float64(lo))
}

const subheadLineHeight = 18

// wrapText breaks text into lines of at most maxChars characters on word
// boundaries. SVG has no font metrics, so callers estimate maxChars from the
// available width and the 13px system font.
func wrapText(text string, maxChars int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}
	lines := make([]string, 0, len(words)/8+1)
	line := words[0]
	lineLen := utf8.RuneCountInString(line)
	for _, word := range words[1:] {
		wordLen := utf8.RuneCountInString(word)
		if lineLen+1+wordLen <= maxChars {
			line += " " + word
			lineLen += 1 + wordLen
			continue
		}
		lines = append(lines, line)
		line, lineLen = word, wordLen
	}
	return append(lines, line)
}

func escape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return replacer.Replace(value)
}

const styleBlock = `text { font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif; }
    .bg { fill: #f5f2ed; }
    .heading { fill: #3a3432; font-size: 14px; letter-spacing: 0.08em; text-transform: uppercase; }
    .subhead { fill: #6b7280; font-size: 13px; }
    .panel-title { fill: #3a3432; font-size: 15px; font-weight: 600; }
    .latest { fill: #3a3432; font-size: 15px; font-weight: 600; font-variant-numeric: tabular-nums; }
    .plot { fill: none; stroke: rgba(75, 85, 99, 0.18); }
    .grid { stroke: rgba(75, 85, 99, 0.15); stroke-width: 1; }
    .tick { fill: #6b7280; font-size: 12px; font-variant-numeric: tabular-nums; }
    .tick-mark { stroke: rgba(75, 85, 99, 0.35); stroke-width: 1; }
    .line { fill: none; stroke: #3b82f6; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
    .line.accent { stroke: #b86e3b; }
    .threshold { fill: none; stroke: #6b7280; stroke-width: 1.5; stroke-dasharray: 4 4; }
    .shade { fill: rgba(120, 113, 108, 0.14); }
    .shade-label { fill: #6b7280; font-size: 11px; }
    .marker { fill: #f5f2ed; stroke-width: 1.6; }
    .marker.peak { stroke: #b86e3b; }
    .marker.trough { stroke: #3b82f6; }
    .quartile { stroke-width: 1; stroke-dasharray: 5 5; }
    .quartile.q1 { stroke: #c86464; }
    .quartile.q3 { stroke: #64a864; }
    .quartile-label { font-size: 12px; }
    .quartile-label.q1 { fill: #c86464; }
    .quartile-label.q3 { fill: #64a864; }
    .row-label { fill: #3a3432; font-size: 14px; font-weight: 600; }
    .row-detail { fill: #6b7280; font-size: 12px; }
    .stem { stroke: #9aa6b8; stroke-width: 2; }
    .stem.accent { stroke: #b86e3b; }
    .dot { fill: #3b82f6; }
    .dot.accent { fill: #b86e3b; }
    .fall { fill: #3a3432; font-size: 13px; font-weight: 600; font-variant-numeric: tabular-nums; }
    .foot { fill: #6b7280; font-size: 12px; }

    @media (prefers-color-scheme: dark) {
      .bg { fill: #1a1b1e; }
      .heading, .panel-title, .latest, .row-label, .fall { fill: #e5dfd7; }
      .subhead, .tick, .row-detail, .foot { fill: #9ca3af; }
      .tick-mark { stroke: rgba(209, 213, 219, 0.35); }
      .plot { stroke: rgba(209, 213, 219, 0.2); }
      .grid { stroke: rgba(209, 213, 219, 0.15); }
      .quartile.q1 { stroke: #f87171; }
      .quartile.q3 { stroke: #4ade80; }
      .quartile-label.q1 { fill: #f87171; }
      .quartile-label.q3 { fill: #4ade80; }
      .stem { stroke: #6b7280; }
      .stem.accent { stroke: #cc8850; }
      .dot.accent { fill: #cc8850; }
      .line.accent { stroke: #cc8850; }
      .threshold { stroke: #9ca3af; }
      .marker { fill: #1a1b1e; }
      .shade { fill: rgba(156, 163, 175, 0.14); }
      .shade-label { fill: #9ca3af; }
    }`
