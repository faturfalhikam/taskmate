package timeutil

import (
	"fmt"
	"time"
)

// TodayRange returns the start and end of today in the given timezone.
func TodayRange(loc *time.Location) (time.Time, time.Time) {
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	end := start.Add(24 * time.Hour)
	return start, end
}

// WeekRange returns the start and end of the current week (Mon–Sun) in the given timezone.
func WeekRange(loc *time.Location) (time.Time, time.Time) {
	now := time.Now().In(loc)
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday = 7
	}
	start := time.Date(now.Year(), now.Month(), now.Day()-weekday+1, 0, 0, 0, 0, loc)
	end := start.Add(7 * 24 * time.Hour)
	return start, end
}

// ParseTimeOfDay parses a "HH:MM" string into a time.Time for today in the given timezone.
func ParseTimeOfDay(hhmm string, loc *time.Location) (time.Time, error) {
	now := time.Now().In(loc)
	t, err := time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", now.Format("2006-01-02"), hhmm), loc)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

// FormatDueAt formats a due time for display in messages.
func FormatDueAt(t *time.Time, loc *time.Location) string {
	if t == nil {
		return "No deadline"
	}
	local := t.In(loc)
	return local.Format("02 Jan 2006 15:04")
}

// IsToday checks if a time is today in the given timezone.
func IsToday(t time.Time, loc *time.Location) bool {
	now := time.Now().In(loc)
	t = t.In(loc)
	return t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day()
}

// IsOverdue checks if a time is in the past.
func IsOverdue(t *time.Time) bool {
	if t == nil {
		return false
	}
	return time.Now().After(*t)
}
