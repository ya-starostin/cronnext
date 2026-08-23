package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNextRunsList(t *testing.T) {
	sched, err := parseSchedule("0,15,30,45 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2024, 1, 1, 0, 7, 0, 0, time.UTC)
	runs, err := sched.nextRuns(from, 5)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"00:15", "00:30", "00:45", "01:00", "01:15"}
	for i, w := range want {
		if got := runs[i].Format("15:04"); got != w {
			t.Fatalf("run %d: got %s want %s", i, got, w)
		}
	}
}

func TestDayOfMonthOrDayOfWeek(t *testing.T) {
	sched, err := parseSchedule("0 0 1 * 1")
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2024, 1, 1, 0, 1, 0, 0, time.UTC)
	runs, err := sched.nextRuns(from, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC)
	if !runs[0].Equal(want) {
		t.Fatalf("got %s want %s", runs[0], want)
	}
}

func TestParseRejectsBadField(t *testing.T) {
	if _, err := parseSchedule("61 * * * *"); err == nil {
		t.Fatal("expected error for out-of-range minute")
	}
}

func TestFetchExpression(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "*/5 * * * *\n")
	}))
	defer srv.Close()
	expr, err := fetchExpression(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if expr != "*/5 * * * *" {
		t.Fatalf("got %q", expr)
	}
}
