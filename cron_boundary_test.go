package main

import (
	"testing"
	"time"
)

func TestNextRunsExcludesFromMinute(t *testing.T) {
	sched, err := parseSchedule("15 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2024, 1, 1, 0, 15, 0, 0, time.UTC)
	runs, err := sched.nextRuns(from, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2024, 1, 1, 1, 15, 0, 0, time.UTC)
	if !runs[0].Equal(want) {
		t.Fatalf("got %s want %s", runs[0], want)
	}
}
