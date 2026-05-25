package components

import (
	"fmt"
	"strings"

	"github.com/AmanDhally/pomox/db"
	"github.com/AmanDhally/pomox/ui/colors"
	"github.com/charmbracelet/lipgloss"
)

var countLabelStyle = lipgloss.NewStyle().Foreground(colors.Cream).Bold(true)

type CountBarChart struct {
	chartLayout
}

func NewCountBarChart(height int) CountBarChart {
	return CountBarChart{
		chartLayout: chartLayout{
			barHeight: height - 1 - 1, // leave space for x-axis and labels
		},
	}
}

func (b *CountBarChart) calculateLayout(maxCount int) chartLayout {
	longestLabel := len(fmt.Sprintf("%d", maxCount))

	yAxisLabelWidth := longestLabel
	yAxisWidth := yAxisLabelWidth + 1 + 1 // label + space + tick char
	barAreaWidth := spacing + (barThickness+spacing)*daysInWeek

	return chartLayout{
		barHeight:       b.barHeight,
		yAxisLabelWidth: yAxisLabelWidth,
		yAxisWidth:      yAxisWidth,
		barAreaWidth:    barAreaWidth,
		totalWidth:      yAxisWidth + barAreaWidth,
	}
}

func (b *CountBarChart) View(stats []db.DailyCount) string {
	if len(stats) == 0 {
		return ""
	}

	maxCount := getMaxCount(stats)
	if maxCount == 0 {
		maxCount = 8
	}

	scale := calculateCountScale(maxCount, b.barHeight/2)

	b.chartLayout = b.calculateLayout(maxCount)

	yAxis := b.buildYAxis(maxCount, scale)
	bars := b.buildCountBars(stats, maxCount)

	top := lipgloss.JoinHorizontal(lipgloss.Left, yAxis, spacer, bars)
	xAxis := b.buildCountXAxis()
	labels := b.buildCountLabels(stats)

	return lipgloss.JoinVertical(lipgloss.Left, top, xAxis, labels)
}

func (b *CountBarChart) buildCountBars(stats []db.DailyCount, maxCount int) string {
	bars := make([]string, 0, len(stats))

	for _, stat := range stats {
		if stat.Count == 0 {
			bars = append(bars, renderBar(0), spacer)
			continue
		}

		barHeight := int((float64(stat.Count) / float64(maxCount)) * float64(b.barHeight))
		if barHeight == 0 {
			barHeight = 1
		}
		bars = append(bars, renderCountBar(barHeight, stat.Count), spacer)
	}

	return lipgloss.JoinHorizontal(lipgloss.Bottom, bars...)
}

func renderCountBar(height, count int) string {
	if height == 0 {
		return strings.Repeat(paddingChar, barThickness)
	}

	label := fmt.Sprintf("%-*d", barThickness, count)
	bar := strings.Repeat(barChar, barThickness)

	if height == 1 {
		return countLabelStyle.Render(label)
	}

	var sb strings.Builder
	sb.WriteString(countLabelStyle.Render(label))
	for i := 1; i < height; i++ {
		sb.WriteString("\n")
		sb.WriteString(barStyle.Render(bar))
	}

	return sb.String()
}

func (b *CountBarChart) buildYAxis(maxCount, scale int) string {
	builder := strings.Builder{}

	for count := maxCount; count > 0; count -= scale {
		tick := fmt.Sprintf("%-*d %s\n", b.yAxisLabelWidth, count, tickChar)
		builder.WriteString(tick)

		axis := strings.Repeat(paddingChar, b.yAxisLabelWidth) + paddingChar + axisChar
		builder.WriteString(axis)

		if count-scale > 0 {
			builder.WriteString("\n")
		}
	}

	return builder.String()
}

func (b *CountBarChart) buildCountXAxis() string {
	zeroLabel := fmt.Sprintf("%-*d", b.yAxisLabelWidth, 0)
	return zeroLabel + " " + cornerChar + strings.Repeat(lineChar, b.barAreaWidth)
}

func (b *CountBarChart) buildCountLabels(stats []db.DailyCount) string {
	var labels strings.Builder

	for _, stat := range stats {
		day := getDayLabel(stat.Date)
		labels.WriteString(day)
		labels.WriteString(spacer)
	}

	paddingLength := b.yAxisWidth + spacing
	padding := strings.Repeat(paddingChar, paddingLength)

	return padding + labels.String()
}

func getMaxCount(stats []db.DailyCount) int {
	var max int
	for _, stat := range stats {
		if stat.Count > max {
			max = stat.Count
		}
	}
	return max
}

func calculateCountScale(maxCount, targetTicks int) int {
	if targetTicks <= 0 || maxCount <= 0 {
		return 1
	}
	// ceiling division so we don't get too many ticks
	scale := (maxCount + targetTicks - 1) / targetTicks
	if scale == 0 {
		scale = 1
	}
	return scale
}
