package components

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/AmanDhally/pomox/db"
	"github.com/AmanDhally/pomox/ui/colors"
	"github.com/charmbracelet/lipgloss"
)

type StackedBarChart struct {
	barHeight int
}

type stackSegment struct {
	title string
	count int
}

type stackBar struct {
	label    string
	total    int
	segments []stackSegment // ordered: largest first (bottom of bar)
}

func NewStackedBarChart(height int) StackedBarChart {
	return StackedBarChart{barHeight: height - 1 - 1}
}

// View renders the stacked bar chart.
// days controls the time range: 7 = weekly, 30 = monthly (daily bars), 365 = yearly (monthly bars).
func (b *StackedBarChart) View(data []db.DailyTitleCount, days int) string {
	thickness := stackThickness(days)
	sp := strings.Repeat(paddingChar, spacing)

	colorMap := buildColorMap(data)

	var bars []stackBar
	if days >= 365 {
		bars = aggregateMonthly(data)
	} else {
		bars = aggregateDaily(data, days)
	}

	maxTotal := 0
	for _, bar := range bars {
		if bar.total > maxTotal {
			maxTotal = bar.total
		}
	}
	if maxTotal == 0 {
		maxTotal = 8
	}

	scale := calculateCountScale(maxTotal, b.barHeight/2)

	yAxisLabelWidth := len(fmt.Sprintf("%d", maxTotal))
	yAxisWidth := yAxisLabelWidth + 1 + 1

	yAxis := buildStackYAxis(maxTotal, scale, yAxisLabelWidth)
	renderedBars := b.renderBars(bars, maxTotal, thickness, colorMap, sp)
	xAxis := buildStackXAxis(yAxisLabelWidth, len(bars), thickness)
	labels := buildStackLabels(bars, thickness, yAxisWidth)
	legend := buildLegend(colorMap)

	top := lipgloss.JoinHorizontal(lipgloss.Left, yAxis, sp, renderedBars)

	return lipgloss.JoinVertical(lipgloss.Left, top, xAxis, labels, "", legend)
}

func (b *StackedBarChart) renderBars(bars []stackBar, maxTotal, thickness int, colorMap map[string]lipgloss.Style, sp string) string {
	rendered := make([]string, 0, len(bars)*2)

	for _, bar := range bars {
		barH := int(float64(bar.total) / float64(maxTotal) * float64(b.barHeight))
		if bar.total > 0 && barH == 0 {
			barH = 1
		}
		rendered = append(rendered, renderStackedBar(bar, barH, thickness, colorMap), sp)
	}

	return lipgloss.JoinHorizontal(lipgloss.Bottom, rendered...)
}

func renderStackedBar(bar stackBar, totalHeight, thickness int, colorMap map[string]lipgloss.Style) string {
	if bar.total == 0 {
		return strings.Repeat(paddingChar, thickness)
	}

	barStr := strings.Repeat(barChar, thickness)
	var lines []string

	// distribute heights proportionally, top segment first for rendering
	heights := distributeHeights(bar.segments, bar.total, totalHeight)

	// render top-to-bottom: last segment (smallest, top) first
	for i := len(bar.segments) - 1; i >= 0; i-- {
		style, ok := colorMap[bar.segments[i].title]
		if !ok {
			style = barStyle
		}
		for j := 0; j < heights[i]; j++ {
			lines = append(lines, style.Render(barStr))
		}
	}

	// add count label at the very top
	label := fmt.Sprintf("%-*d", thickness, bar.total)
	lines = append([]string{countLabelStyle.Render(label)}, lines...)

	return strings.Join(lines, "\n")
}

func distributeHeights(segs []stackSegment, total, totalH int) []int {
	heights := make([]int, len(segs))
	assigned := 0

	for i := 0; i < len(segs)-1; i++ {
		h := int(float64(segs[i].count) / float64(total) * float64(totalH))
		heights[i] = h
		assigned += h
	}

	if len(segs) > 0 {
		heights[len(segs)-1] = totalH - assigned
		if heights[len(segs)-1] < 0 {
			heights[len(segs)-1] = 0
		}
	}

	return heights
}

func buildStackYAxis(maxCount, scale, labelWidth int) string {
	var sb strings.Builder

	for count := maxCount; count > 0; count -= scale {
		tick := fmt.Sprintf("%-*d %s\n", labelWidth, count, tickChar)
		sb.WriteString(tick)

		axis := strings.Repeat(paddingChar, labelWidth) + paddingChar + axisChar
		sb.WriteString(axis)

		if count-scale > 0 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func buildStackXAxis(labelWidth, numBars, thickness int) string {
	zeroLabel := fmt.Sprintf("%-*d", labelWidth, 0)
	barAreaWidth := spacing + (thickness+spacing)*numBars
	return zeroLabel + " " + cornerChar + strings.Repeat(lineChar, barAreaWidth)
}

func buildStackLabels(bars []stackBar, thickness, yAxisWidth int) string {
	var sb strings.Builder

	for _, bar := range bars {
		label := bar.label
		if len(label) > thickness {
			label = label[:thickness]
		} else {
			label = fmt.Sprintf("%-*s", thickness, label)
		}
		sb.WriteString(label)
		sb.WriteString(strings.Repeat(paddingChar, spacing))
	}

	padding := strings.Repeat(paddingChar, yAxisWidth+spacing)

	return padding + sb.String()
}

func buildLegend(colorMap map[string]lipgloss.Style) string {
	// stable order: sort titles alphabetically
	titles := make([]string, 0, len(colorMap))
	for t := range colorMap {
		titles = append(titles, t)
	}
	sort.Strings(titles)

	var parts []string
	for _, t := range titles {
		style := colorMap[t]
		swatch := style.Render("■")
		parts = append(parts, swatch+" "+t)
	}

	return strings.Join(parts, "  ")
}

// buildColorMap assigns a stable color to each unique title.
func buildColorMap(data []db.DailyTitleCount) map[string]lipgloss.Style {
	seen := make(map[string]bool)
	var titles []string
	for _, d := range data {
		if !seen[d.Title] {
			seen[d.Title] = true
			titles = append(titles, d.Title)
		}
	}
	sort.Strings(titles)

	colorMap := make(map[string]lipgloss.Style, len(titles))
	palette := colors.TaskPalette
	for i, t := range titles {
		color := palette[i%len(palette)]
		colorMap[t] = lipgloss.NewStyle().Foreground(color)
	}

	return colorMap
}

// aggregateDaily groups DailyTitleCount by date into stackBars.
func aggregateDaily(data []db.DailyTitleCount, days int) []stackBar {
	byDate := make(map[string][]stackSegment)
	for _, d := range data {
		byDate[d.Date] = append(byDate[d.Date], stackSegment{title: d.Title, count: d.Count})
	}

	today := time.Now()
	firstDay := today.AddDate(0, 0, -(days - 1))

	var bars []stackBar
	for cur := firstDay; !cur.After(today); cur = cur.AddDate(0, 0, 1) {
		dateStr := cur.Format(db.DateFormat)
		segs := byDate[dateStr]

		total := 0
		for _, s := range segs {
			total += s.count
		}
		sort.Slice(segs, func(i, j int) bool { return segs[i].count > segs[j].count })

		bars = append(bars, stackBar{
			label:    stackDayLabel(dateStr, days),
			total:    total,
			segments: segs,
		})
	}

	return bars
}

// aggregateMonthly groups DailyTitleCount by calendar month into stackBars (12 bars for year view).
func aggregateMonthly(data []db.DailyTitleCount) []stackBar {
	type monthKey = string // "2006-01"

	type titleCount = map[string]int
	byMonth := make(map[monthKey]titleCount)

	for _, d := range data {
		t, err := time.Parse(db.DateFormat, d.Date)
		if err != nil {
			continue
		}
		mk := t.Format("2006-01")
		if byMonth[mk] == nil {
			byMonth[mk] = make(titleCount)
		}
		byMonth[mk][d.Title] += d.Count
	}

	// generate 12 months ending at current month
	today := time.Now()
	var bars []stackBar

	for i := 11; i >= 0; i-- {
		mt := today.AddDate(0, -i, 0)
		mk := mt.Format("2006-01")
		tc := byMonth[mk]

		var segs []stackSegment
		total := 0
		for title, count := range tc {
			segs = append(segs, stackSegment{title: title, count: count})
			total += count
		}
		sort.Slice(segs, func(i, j int) bool { return segs[i].count > segs[j].count })

		bars = append(bars, stackBar{
			label:    mt.Month().String()[:3],
			total:    total,
			segments: segs,
		})
	}

	return bars
}

func stackDayLabel(dateStr string, days int) string {
	t, err := time.Parse(db.DateFormat, dateStr)
	if err != nil {
		return " "
	}

	if days <= 7 {
		return t.Weekday().String()[:3]
	}
	// for 30-day: show day number as 2 chars
	return fmt.Sprintf("%02d", t.Day())
}

func stackThickness(days int) int {
	if days <= 7 {
		return 3
	}
	if days <= 30 {
		return 2
	}
	return 3 // year view uses monthly bars (12 total), 3-char thick fits well
}
