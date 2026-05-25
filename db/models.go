package db

import (
	"time"

	"github.com/AmanDhally/pomox/config"
)

var schema = `
CREATE TABLE IF NOT EXISTS sessions(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	type TEXT NOT NULL,
	duration INTEGER NOT NULL,
	started_at TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT ''
);
`

type Session struct {
	ID        int           `db:"id"`
	Type      string        `db:"type"`
	Duration  time.Duration `db:"duration"`
	StartedAt time.Time     `db:"started_at"`
	Title     string        `db:"title"`
}

type DailyCount struct {
	Date  string `db:"day"`
	Count int    `db:"count"`
}

type DailyTitleCount struct {
	Date  string `db:"day"`
	Title string `db:"title"`
	Count int    `db:"count"`
}

type TaskStat struct {
	Title    string        `db:"title"`
	Count    int           `db:"count"`
	Duration time.Duration `db:"duration"`
}

type AllTimeStats struct {
	TotalSessions      int           `db:"total_sessions"`
	TotalWorkDuration  time.Duration `db:"total_work_duration"`
	TotalBreakDuration time.Duration `db:"total_break_duration"`
}

type DailyStat struct {
	Date         string        `db:"day"`
	WorkDuration time.Duration `db:"work_duration"`
}

type StreakStats struct {
	Current int
	Best    int
}

type SessionType string

const (
	WorkSession  SessionType = "work"
	BreakSession SessionType = "break"
)

func GetSessionType(taskType config.TaskType) SessionType {
	if taskType == config.WorkTask {
		return WorkSession
	}
	return BreakSession
}
