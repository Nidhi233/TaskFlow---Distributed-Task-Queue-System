package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// SimpleCronParser parses simple cron expressions
// Supports: @daily, @hourly, @weekly, or "*/5 * * * *" format (minute hour day month weekday)
type SimpleCronParser struct {
	expression string
}

// NewParser creates a new cron parser
func NewParser(expression string) *SimpleCronParser {
	return &SimpleCronParser{expression: strings.TrimSpace(expression)}
}

// NextRun calculates the next run time from given time
func (p *SimpleCronParser) NextRun(from time.Time) (time.Time, error) {
	// Handle predefined schedules
	switch p.expression {
	case "@daily", "@midnight":
		return nextDaily(from), nil
	case "@hourly":
		return nextHourly(from), nil
	case "@weekly":
		return nextWeekly(from), nil
	case "@monthly":
		return nextMonthly(from), nil
	}

	// Handle standard cron format: "minute hour day month weekday"
	// Format: * * * * * (minute hour day month weekday)
	parts := strings.Fields(p.expression)
	if len(parts) == 5 {
		return parseStandardCron(parts, from)
	}

	// Handle interval format: */N (every N minutes)
	if strings.HasPrefix(p.expression, "*/") {
		interval, err := strconv.Atoi(strings.TrimPrefix(p.expression, "*/"))
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid interval format: %w", err)
		}
		return from.Add(time.Duration(interval) * time.Minute), nil
	}

	// Handle simple "every N minutes/hours" format
	if strings.HasPrefix(p.expression, "every ") {
		parts := strings.Fields(p.expression)
		if len(parts) < 3 {
			return time.Time{}, fmt.Errorf("invalid 'every' format, use: every N minutes/hours")
		}

		amount, err := strconv.Atoi(parts[1])
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid amount: %w", err)
		}

		unit := strings.ToLower(parts[2])
		switch unit {
		case "minute", "minutes":
			return from.Add(time.Duration(amount) * time.Minute), nil
		case "hour", "hours":
			return from.Add(time.Duration(amount) * time.Hour), nil
		case "day", "days":
			return from.AddDate(0, 0, amount), nil
		default:
			return time.Time{}, fmt.Errorf("unsupported unit: %s", unit)
		}
	}

	return time.Time{}, fmt.Errorf("unsupported cron expression: %s", p.expression)
}

// Validate checks if the cron expression is valid
func (p *SimpleCronParser) Validate() error {
	_, err := p.NextRun(time.Now())
	return err
}

// Helper functions

func nextDaily(from time.Time) time.Time {
	// Next day at midnight
	next := time.Date(from.Year(), from.Month(), from.Day()+1, 0, 0, 0, 0, from.Location())
	return next
}

func nextHourly(from time.Time) time.Time {
	// Next hour at minute 0
	next := time.Date(from.Year(), from.Month(), from.Day(), from.Hour()+1, 0, 0, 0, from.Location())
	return next
}

func nextWeekly(from time.Time) time.Time {
	// Next Sunday at midnight
	daysUntilSunday := (7 - int(from.Weekday())) % 7
	if daysUntilSunday == 0 {
		daysUntilSunday = 7
	}
	next := time.Date(from.Year(), from.Month(), from.Day()+daysUntilSunday, 0, 0, 0, 0, from.Location())
	return next
}

func nextMonthly(from time.Time) time.Time {
	// First day of next month at midnight
	next := time.Date(from.Year(), from.Month()+1, 1, 0, 0, 0, 0, from.Location())
	return next
}

// parseStandardCron parses standard 5-field cron expressions
// Format: minute hour day month weekday
func parseStandardCron(parts []string, from time.Time) (time.Time, error) {
	minuteExpr := parts[0]
	hourExpr := parts[1]
	dayExpr := parts[2]
	monthExpr := parts[3]
	weekdayExpr := parts[4]

	// For simplicity, we'll handle common cases:
	// * * * * * - every minute
	// */N * * * * - every N minutes
	// * */N * * * - every N hours
	// 0 * * * * - every hour at minute 0
	// 0 0 * * * - every day at midnight

	// Every minute: * * * * *
	if minuteExpr == "*" && hourExpr == "*" && dayExpr == "*" && monthExpr == "*" && weekdayExpr == "*" {
		return from.Add(1 * time.Minute), nil
	}

	// Every N minutes: */N * * * *
	if strings.HasPrefix(minuteExpr, "*/") && hourExpr == "*" && dayExpr == "*" && monthExpr == "*" && weekdayExpr == "*" {
		interval, err := strconv.Atoi(strings.TrimPrefix(minuteExpr, "*/"))
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid minute interval: %w", err)
		}
		// Calculate next run time
		currentMinute := from.Minute()
		nextMinute := ((currentMinute / interval) + 1) * interval
		if nextMinute >= 60 {
			nextMinute = 0
			from = from.Add(1 * time.Hour)
		}
		next := time.Date(from.Year(), from.Month(), from.Day(), from.Hour(), nextMinute, 0, 0, from.Location())
		if next.Before(from) || next.Equal(from) {
			next = next.Add(time.Duration(interval) * time.Minute)
		}
		return next, nil
	}

	// Every N hours: * */N * * *
	if minuteExpr == "*" && strings.HasPrefix(hourExpr, "*/") && dayExpr == "*" && monthExpr == "*" && weekdayExpr == "*" {
		interval, err := strconv.Atoi(strings.TrimPrefix(hourExpr, "*/"))
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid hour interval: %w", err)
		}
		currentHour := from.Hour()
		nextHour := ((currentHour / interval) + 1) * interval
		if nextHour >= 24 {
			nextHour = 0
			from = from.AddDate(0, 0, 1)
		}
		next := time.Date(from.Year(), from.Month(), from.Day(), nextHour, 0, 0, 0, from.Location())
		if next.Before(from) || next.Equal(from) {
			next = next.Add(time.Duration(interval) * time.Hour)
		}
		return next, nil
	}

	// Every hour at minute 0: 0 * * * *
	if minuteExpr == "0" && hourExpr == "*" && dayExpr == "*" && monthExpr == "*" && weekdayExpr == "*" {
		return nextHourly(from), nil
	}

	// Every day at midnight: 0 0 * * *
	if minuteExpr == "0" && hourExpr == "0" && dayExpr == "*" && monthExpr == "*" && weekdayExpr == "*" {
		return nextDaily(from), nil
	}

	// For other patterns, try to parse specific values
	// This is a simplified parser - for full cron support, consider using a library
	return time.Time{}, fmt.Errorf("cron expression pattern not yet supported: %s", strings.Join(parts, " "))
}

// Common cron expressions
const (
	Daily   = "@daily"
	Hourly  = "@hourly"
	Weekly  = "@weekly"
	Monthly = "@monthly"
)
