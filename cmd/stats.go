package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/AmanDhally/pomox/db"
	"github.com/AmanDhally/pomox/ui/stats"
	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var showTasks bool

var statsCmd = &cobra.Command{
	Use:   "stats",
	Args:  cobra.MaximumNArgs(0),
	Short: "Display Pomodoro statistics and productivity metrics",
	Run: func(cmd *cobra.Command, args []string) {
		if showTasks {
			runTaskStats()
			return
		}

		m := stats.New()
		p := tea.NewProgram(m, tea.WithAltScreen())

		_, err := p.Run()
		if err != nil {
			die(err)
		}
	},
}

func init() {
	statsCmd.Flags().BoolVarP(&showTasks, "tasks", "t", false, "Show Pomodoro counts grouped by task title")
	rootCmd.AddCommand(statsCmd)
}

func runTaskStats() {
	database, err := db.Connect()
	if err != nil {
		die(fmt.Errorf("failed to connect to database: %w", err))
	}

	repo := db.NewSessionRepo(database)

	taskStats, err := repo.GetTaskStats()
	if err != nil {
		die(fmt.Errorf("failed to fetch task stats: %w", err))
	}

	fmt.Println(renderTaskStats(taskStats))
}

func renderTaskStats(stats []db.TaskStat) string {
	titleStyle := lipgloss.NewStyle().Bold(true)
	headerStyle := lipgloss.NewStyle().Faint(true)
	divider := strings.Repeat("─", 52)

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("Task breakdown") + "\n")
	sb.WriteString(divider + "\n")
	sb.WriteString(fmt.Sprintf(
		"%s\n",
		headerStyle.Render(fmt.Sprintf("%-30s  %5s  %s", "Task", "Count", "Duration")),
	))
	sb.WriteString(divider + "\n")

	if len(stats) == 0 {
		sb.WriteString("No work sessions recorded yet.\n")
		sb.WriteString(divider + "\n")
		return sb.String()
	}

	var totalCount int
	var totalDuration time.Duration

	for _, s := range stats {
		sb.WriteString(fmt.Sprintf("%-30s  %5d  %s\n",
			truncate(s.Title, 30),
			s.Count,
			formatTaskDuration(s.Duration),
		))
		totalCount += s.Count
		totalDuration += s.Duration
	}

	sb.WriteString(divider + "\n")
	totalStyle := lipgloss.NewStyle().Bold(true)
	sb.WriteString(totalStyle.Render(fmt.Sprintf("%-30s  %5d  %s", "Total", totalCount, formatTaskDuration(totalDuration))) + "\n")

	return sb.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

func formatTaskDuration(d time.Duration) string {
	minutes := int(d.Minutes())
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	hours := minutes / 60
	mins := minutes % 60
	if mins == 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}
