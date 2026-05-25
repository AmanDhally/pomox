package db

import (
	"time"

	"github.com/jmoiron/sqlx"
)

const DateFormat = "2006-01-02"

type SessionRepo struct {
	db *sqlx.DB
}

func NewSessionRepo(db *sqlx.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

// CreateSession inserts a new session record into the database.
func (r *SessionRepo) CreateSession(startedAt time.Time, duration time.Duration, sessionType SessionType, title string) error {
	startedAtStr := startedAt.Format(time.RFC3339)

	if _, err := r.db.Exec(
		"insert into sessions (started_at, duration, type, title) values (?, ?, ?, ?);",
		startedAtStr,
		duration,
		sessionType,
		title,
	); err != nil {
		return err
	}

	return nil
}

// GetAllTimeStats retrieves aggregate statistics across all sessions.
func (r *SessionRepo) GetAllTimeStats() (AllTimeStats, error) {
	var totalStats AllTimeStats

	// sqlite treats (type = 'work') as 1 or 0
	if err := r.db.Get(
		&totalStats,
		`
		SELECT
			COUNT(*) AS total_sessions,
			COALESCE(SUM(duration * (type = 'work')), 0)  AS total_work_duration,
			COALESCE(SUM(duration * (type = 'break')), 0) AS total_break_duration
		FROM sessions;
		`,
	); err != nil {
		return AllTimeStats{}, err
	}

	return totalStats, nil
}

// GetWeeklyStats retrieves daily work duration statistics for the past 7 days.
func (r *SessionRepo) GetWeeklyStats() ([]DailyStat, error) {
	return r.GetDailyStats(7)
}

// GetDailyStats retrieves daily work duration statistics for the past `days` days.
func (r *SessionRepo) GetDailyStats(days int) ([]DailyStat, error) {
	today := time.Now()
	firstDay := today.AddDate(0, 0, -(days - 1))

	return r.getDailyStats(firstDay, today)
}

// GetLastMonthsStats retrieves daily work duration statistics for the past specified number of months.
func (r *SessionRepo) GetLastMonthsStats(numberOfMonths int) ([]DailyStat, error) {
	today := time.Now()
	firstDay := today.AddDate(0, -numberOfMonths, -today.Day()+1)

	return r.getDailyStats(firstDay, today)
}

// GetStreakStats calculates the current and best streaks of consecutive work days.
// A streak is consecutive days with at least one 'work' session.
func (r *SessionRepo) GetStreakStats() (StreakStats, error) {
	var dates []string

	if err := r.db.Select(
		&dates,
		`
		SELECT DISTINCT date(started_at) AS day
		FROM sessions
		WHERE type = 'work'
		ORDER BY day DESC;
		`,
	); err != nil {
		return StreakStats{}, err
	}

	return calculateStreak(dates), nil
}

// GetWeeklyPomodoroCounts retrieves the count of completed work sessions per day for the past 7 days.
func (r *SessionRepo) GetWeeklyPomodoroCounts() ([]DailyCount, error) {
	return r.GetPomodoroCounts(7)
}

// GetPomodoroCounts retrieves daily pomo counts for the last `days` days.
func (r *SessionRepo) GetPomodoroCounts(days int) ([]DailyCount, error) {
	today := time.Now()
	firstDay := today.AddDate(0, 0, -(days - 1))
	fromStr := firstDay.Format(DateFormat)
	toStr := today.Format(DateFormat)

	var counts []DailyCount

	if err := r.db.Select(
		&counts,
		`
		SELECT
			date(started_at) AS day,
			COUNT(*) AS count
		FROM sessions
		WHERE type = 'work'
		AND date(started_at) BETWEEN ? AND ?
		GROUP BY day
		ORDER BY day;
		`,
		fromStr, toStr,
	); err != nil {
		return nil, err
	}

	return r.normalizeCounts(firstDay, today, counts), nil
}

// GetPomodoroCountsByTitle retrieves daily pomo counts per title for the last `days` days.
func (r *SessionRepo) GetPomodoroCountsByTitle(days int) ([]DailyTitleCount, error) {
	today := time.Now()
	firstDay := today.AddDate(0, 0, -(days - 1))
	fromStr := firstDay.Format(DateFormat)
	toStr := today.Format(DateFormat)

	var counts []DailyTitleCount

	if err := r.db.Select(
		&counts,
		`
		SELECT
			date(started_at) AS day,
			CASE WHEN title = '' THEN '(untitled)' ELSE title END AS title,
			COUNT(*) AS count
		FROM sessions
		WHERE type = 'work'
		AND date(started_at) BETWEEN ? AND ?
		GROUP BY day, title
		ORDER BY day, count DESC;
		`,
		fromStr, toStr,
	); err != nil {
		return nil, err
	}

	return counts, nil
}

// GetTaskStats retrieves work session counts and total duration grouped by task title.
func (r *SessionRepo) GetTaskStats() ([]TaskStat, error) {
	var stats []TaskStat

	if err := r.db.Select(
		&stats,
		`
		SELECT
			CASE WHEN title = '' THEN '(untitled)' ELSE title END AS title,
			COUNT(*) AS count,
			SUM(duration) AS duration
		FROM sessions
		WHERE type = 'work'
		GROUP BY title
		ORDER BY count DESC;
		`,
	); err != nil {
		return nil, err
	}

	return stats, nil
}

// retrieves daily work duration statistics between the specified dates.
// from and to are inclusive.
// The results are normalized to include all days in the range.
func (r *SessionRepo) getDailyStats(from, to time.Time) ([]DailyStat, error) {
	fromStr := from.Format(DateFormat)
	toStr := to.Format(DateFormat)

	var stats []DailyStat

	if err := r.db.Select(
		&stats,
		`
		SELECT
			date(started_at) AS day,
			COALESCE(SUM(duration * (type = 'work')), 0) AS work_duration
		FROM sessions
		WHERE date(started_at) BETWEEN ? AND ?
		GROUP BY day
		ORDER BY day;
		`,
		fromStr, toStr,
	); err != nil {
		return nil, err
	}

	return r.normalizeStats(from, to, stats), nil
}

// ensures that there is a DailyStat entry for each day
func (r *SessionRepo) normalizeStats(from, to time.Time, stats []DailyStat) []DailyStat {
	m := make(map[string]DailyStat)

	for _, stat := range stats {
		m[stat.Date] = stat
	}

	var normalized []DailyStat
	current := from
	for !current.After(to) {
		day := current.Format(DateFormat)

		normalized = append(normalized, DailyStat{
			Date:         day,
			WorkDuration: m[day].WorkDuration,
		})

		current = current.AddDate(0, 0, 1) // next day
	}

	return normalized
}

// ensures that there is a DailyCount entry for each day
func (r *SessionRepo) normalizeCounts(from, to time.Time, counts []DailyCount) []DailyCount {
	m := make(map[string]int)

	for _, c := range counts {
		m[c.Date] = c.Count
	}

	var normalized []DailyCount
	current := from
	for !current.After(to) {
		day := current.Format(DateFormat)
		normalized = append(normalized, DailyCount{Date: day, Count: m[day]})
		current = current.AddDate(0, 0, 1)
	}

	return normalized
}
