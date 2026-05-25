// Package stats implements the statistics view for pomo.
package stats

import (
	"errors"
	"fmt"
	"strings"

	"github.com/AmanDhally/pomox/db"
	"github.com/AmanDhally/pomox/ui/colors"
	"github.com/AmanDhally/pomox/ui/stats/components"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	barChartHeight     = 12
	durationRatioWidth = 30
)

var (
	errStyle = lipgloss.NewStyle().
		Foreground(colors.ErrorMessageFg).
		AlignHorizontal(lipgloss.Center)

	activeRangeStyle = lipgloss.NewStyle().
				Foreground(colors.Cream).
				Bold(true)

	inactiveRangeStyle = lipgloss.NewStyle().
				Faint(true)
)

type TimeRange int

const (
	RangeWeek  TimeRange = 7
	RangeMonth TimeRange = 30
	RangeYear  TimeRange = 365
)

type Model struct {
	// components
	durationRatio components.DurationRatio
	barChart      components.BarChart
	countBarChart components.CountBarChart
	stackedChart  components.StackedBarChart
	heatMap       components.HeatMap
	streak        components.Streak

	// error message
	err error

	// stats
	allTimeStats  db.AllTimeStats
	weeklyStats   []db.DailyStat
	weeklyCount   []db.DailyCount
	monthlyStats  []db.DailyStat
	streakStats   db.StreakStats
	stackedCounts []db.DailyTitleCount

	// state
	width, height int
	timeRange     TimeRange
	help          help.Model
	quitting      bool
}

func New() Model {
	return Model{
		durationRatio: components.NewDurationRatio(durationRatioWidth),
		barChart:      components.NewBarChart(barChartHeight),
		countBarChart: components.NewCountBarChart(barChartHeight),
		stackedChart:  components.NewStackedBarChart(barChartHeight),
		heatMap:       components.NewHeatMap(),
		streak:        components.NewStreak(),
		help:          help.New(),
		timeRange:     RangeWeek,
	}
}

type statsMsg struct {
	allTimeStats  db.AllTimeStats
	weeklyStats   []db.DailyStat
	weeklyCount   []db.DailyCount
	monthlyStats  []db.DailyStat
	streakStats   db.StreakStats
	stackedCounts []db.DailyTitleCount
	timeRange     TimeRange
}

type errMsg struct {
	err error
}

func fetchStats() tea.Msg {
	return fetchStatsForRange(RangeWeek)()
}

func fetchStatsForRange(r TimeRange) tea.Cmd {
	return func() tea.Msg {
		database, err := db.Connect()
		if err != nil {
			return errMsg{err: errors.New("failed to connect to the database")}
		}

		repo := db.NewSessionRepo(database)

		stats, err := repo.GetAllTimeStats()
		if err != nil {
			return errMsg{err: errors.New("failed to fetch all-time stats")}
		}

		weeklyStats, err := repo.GetWeeklyStats()
		if err != nil {
			return errMsg{err: errors.New("failed to fetch weekly stats")}
		}

		weeklyCount, err := repo.GetWeeklyPomodoroCounts()
		if err != nil {
			return errMsg{err: errors.New("failed to fetch weekly pomodoro counts")}
		}

		monthlyStats, err := repo.GetLastMonthsStats(components.NumberOfMonths)
		if err != nil {
			return errMsg{err: errors.New("failed to fetch heatmap stats")}
		}

		streakStats, err := repo.GetStreakStats()
		if err != nil {
			return errMsg{err: errors.New("failed to fetch streak stats")}
		}

		stackedCounts, err := repo.GetPomodoroCountsByTitle(int(r))
		if err != nil {
			return errMsg{err: errors.New("failed to fetch stacked counts")}
		}

		return statsMsg{
			allTimeStats:  stats,
			weeklyStats:   weeklyStats,
			weeklyCount:   weeklyCount,
			monthlyStats:  monthlyStats,
			streakStats:   streakStats,
			stackedCounts: stackedCounts,
			timeRange:     r,
		}
	}
}

func (m Model) Init() tea.Cmd {
	return fetchStats
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.err != nil {
		return m.buildErrorMessage()
	}

	title := "Pomodoro statistics"

	durationRatio := m.durationRatio.View(
		m.allTimeStats.TotalWorkDuration,
		m.allTimeStats.TotalBreakDuration,
	)

	streak := m.streak.View(m.streakStats)

	chart := m.barChart.View(m.weeklyStats)
	countChart := m.countBarChart.View(m.weeklyCount)
	hMap := m.heatMap.View(m.monthlyStats)

	labelStyle := lipgloss.NewStyle().Faint(true)
	durationChartWithLabel := lipgloss.JoinVertical(lipgloss.Left,
		labelStyle.Render("Work duration (last 7 days)"), chart)

	rangeSelector := m.buildRangeSelector()
	stackedChartLabel := lipgloss.JoinVertical(lipgloss.Left,
		labelStyle.Render("Pomodoros by task"), rangeSelector)
	stackedView := m.stackedChart.View(m.stackedCounts, int(m.timeRange))
	stackedWithLabel := lipgloss.JoinVertical(lipgloss.Left, stackedChartLabel, stackedView)

	countChartWithLabel := lipgloss.JoinVertical(lipgloss.Left,
		labelStyle.Render("Pomodoros completed (last 7 days)"), countChart)

	charts := lipgloss.JoinHorizontal(lipgloss.Bottom, durationChartWithLabel, "   ", hMap)

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(
			lipgloss.Center,
			title,
			"\n\n",
			durationRatio,
			"",
			streak,
			"\n",
			charts,
			"\n",
			stackedWithLabel,
			"",
			countChartWithLabel,
			"",
			m.help.View(Keys),
		),
	)
}

func (m Model) buildRangeSelector() string {
	ranges := []struct {
		r     TimeRange
		label string
	}{
		{RangeWeek, "7 days"},
		{RangeMonth, "30 days"},
		{RangeYear, "1 year"},
	}

	var parts []string
	for i, rng := range ranges {
		label := fmt.Sprintf("[%d] %s", i+1, rng.label)
		if m.timeRange == rng.r {
			parts = append(parts, activeRangeStyle.Render(label))
		} else {
			parts = append(parts, inactiveRangeStyle.Render(label))
		}
	}

	return strings.Join(parts, "  ")
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case statsMsg:
		m.allTimeStats = msg.allTimeStats
		m.weeklyStats = msg.weeklyStats
		m.weeklyCount = msg.weeklyCount
		m.monthlyStats = msg.monthlyStats
		m.streakStats = msg.streakStats
		m.stackedCounts = msg.stackedCounts
		m.timeRange = msg.timeRange
		return m, nil
	case errMsg:
		m.err = msg.err
		return m, nil
	case tea.KeyMsg:
		return m, handleKeys(msg, m.timeRange)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) buildErrorMessage() string {
	title := "An error occurred while fetching statistics."
	message := m.err.Error()

	h := m.help.View(Keys)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		"",
		message,
		"",
		h,
	)

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		errStyle.Render(content),
	)
}

func handleKeys(msg tea.KeyMsg, current TimeRange) tea.Cmd {
	switch {
	case key.Matches(msg, Keys.Quit):
		return tea.Quit
	case key.Matches(msg, Keys.Range1):
		return fetchStatsForRange(RangeWeek)
	case key.Matches(msg, Keys.Range2):
		return fetchStatsForRange(RangeMonth)
	case key.Matches(msg, Keys.Range3):
		return fetchStatsForRange(RangeYear)
	}
	return nil
}
