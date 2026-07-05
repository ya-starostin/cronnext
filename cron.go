package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type schedule struct {
	expr    string
	minute  map[int]bool
	hour    map[int]bool
	dom     map[int]bool
	month   map[int]bool
	dow     map[int]bool
	domStar bool
	dowStar bool
}

func parseSchedule(expr string) (*schedule, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}
	minute, err := parseField(fields[0], 0, 59)
	if err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	hour, err := parseField(fields[1], 0, 23)
	if err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	dom, err := parseField(fields[2], 1, 31)
	if err != nil {
		return nil, fmt.Errorf("day of month: %w", err)
	}
	month, err := parseField(fields[3], 1, 12)
	if err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	dow, err := parseField(fields[4], 0, 7)
	if err != nil {
		return nil, fmt.Errorf("day of week: %w", err)
	}
	if dow[7] {
		delete(dow, 7)
		dow[0] = true
	}
	return &schedule{
		expr:    expr,
		minute:  minute,
		hour:    hour,
		dom:     dom,
		month:   month,
		dow:     dow,
		domStar: fields[2] == "*",
		dowStar: fields[4] == "*",
	}, nil
}

func parseField(field string, min, max int) (map[int]bool, error) {
	out := make(map[int]bool)
	if field == "" {
		return nil, fmt.Errorf("empty field")
	}
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("empty list item")
		}
		step := 1
		base := part
		if strings.Contains(part, "/") {
			bits := strings.Split(part, "/")
			if len(bits) != 2 {
				return nil, fmt.Errorf("bad step %q", part)
			}
			base = bits[0]
			n, err := strconv.Atoi(bits[1])
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("bad step %q", part)
			}
			step = n
		}
		lo, hi := min, max
		switch {
		case base == "*":
		case strings.Contains(base, "-"):
			bits := strings.Split(base, "-")
			if len(bits) != 2 {
				return nil, fmt.Errorf("bad range %q", base)
			}
			a, err := strconv.Atoi(bits[0])
			if err != nil {
				return nil, fmt.Errorf("bad range %q", base)
			}
			b, err := strconv.Atoi(bits[1])
			if err != nil {
				return nil, fmt.Errorf("bad range %q", base)
			}
			if a < min || b > max || a > b {
				return nil, fmt.Errorf("range %q outside %d-%d", base, min, max)
			}
			lo, hi = a, b
		default:
			v, err := strconv.Atoi(base)
			if err != nil {
				return nil, fmt.Errorf("bad value %q", base)
			}
			if v < min || v > max {
				return nil, fmt.Errorf("value %d outside %d-%d", v, min, max)
			}
			lo, hi = v, v
		}
		for v := lo; v <= hi; v += step {
			out[v] = true
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("field selects no values")
	}
	return out, nil
}

func (s *schedule) matches(t time.Time) bool {
	if !s.minute[t.Minute()] || !s.hour[t.Hour()] || !s.month[int(t.Month())] {
		return false
	}
	domOK := s.dom[t.Day()]
	dowOK := s.dow[int(t.Weekday())]
	switch {
	case s.domStar && s.dowStar:
		return true
	case s.domStar:
		return dowOK
	case s.dowStar:
		return domOK
	default:
		return domOK || dowOK
	}
}

func (s *schedule) nextRuns(from time.Time, count int) ([]time.Time, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count must be positive")
	}
	t := from.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(10, 0, 0)
	runs := make([]time.Time, 0, count)
	for t.Before(limit) && len(runs) < count {
		if s.matches(t) {
			runs = append(runs, t)
		}
		t = t.Add(time.Minute)
	}
	if len(runs) < count {
		return nil, fmt.Errorf("could not find %d runs within 10 years", count)
	}
	return runs, nil
}
