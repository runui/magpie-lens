package main

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var zoneName = regexp.MustCompile(`^[A-Za-z0-9_+-]+(?:/[A-Za-z0-9_+-]+)*$`)

// Bound the custom ranges accepted from anonymous callers.
func validPeriod(period string) bool {
	switch period {
	case "today", "7d", "30d", "all":
		return true
	}
	if hours, ok := strings.CutPrefix(period, "last:"); ok {
		n, err := strconv.Atoi(strings.TrimSuffix(hours, "h"))
		return err == nil && n >= 1 && n <= 720 && hours == strconv.Itoa(n)+"h"
	}
	from, to, ok := strings.Cut(period, "..")
	if !ok {
		return false
	}
	start, err := parseDay(from)
	if err != nil {
		return false
	}
	end, err := parseDay(to)
	if len(to) == len(time.DateOnly) {
		end = end.AddDate(0, 0, 1)
	}
	return err == nil && start.Before(end) && end.Before(start.AddDate(11, 0, 0))
}

func parseDay(s string) (time.Time, error) {
	if len(s) == len(time.DateOnly) {
		return time.Parse(time.DateOnly, s)
	}
	return time.Parse("2006-01-02T15:04", s)
}

func validUsageQuery(q url.Values) bool {
	for key, values := range q {
		if len(values) != 1 {
			return false
		}
		switch key {
		case "period":
			if !validPeriod(values[0]) {
				return false
			}
		case "tz":
			if len(values[0]) > 80 || !zoneName.MatchString(values[0]) {
				return false
			}
		default:
			return false
		}
	}
	return true
}
