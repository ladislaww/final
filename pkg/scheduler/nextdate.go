package scheduler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// afterNow возвращает true, если date > now
func AfterNow(date, now time.Time) bool {
	return date.After(now)
}

// NextDate вычисляет следующую дату задачи по правилу repeat
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat rule is empty")
	}

	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", fmt.Errorf("cannot parse dstart: %v", err)
	}

	parts := strings.Split(repeat, " ")
	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid format for 'd' rule")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("invalid interval for 'd' rule (1-400)")
		}

		for !AfterNow(date, now) {
			date = date.AddDate(0, 0, interval)
		}

	case "y":
		for !AfterNow(date, now) {
			date = date.AddDate(1, 0, 0)
		}

	default:
		return "", fmt.Errorf("unsupported repeat rule: %s", repeat)
	}

	return date.Format("20060102"), nil
}