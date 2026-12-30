package app

import (
	"strings"
	"testing"
	"time"
)

func reportTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestCompletedReportPeriods(t *testing.T) {
	after := reportTime(t, "2027-01-31T23:59:00+03:00")
	now := reportTime(t, "2027-02-01T00:00:00+03:00")
	periods := completedReportPeriods(after, now)
	if len(periods) != 2 || periods[0].kind != "week" || periods[1].kind != "month" {
		t.Fatalf("got %+v", periods)
	}
	if periods[0].start.Format("2006-01-02") != "2027-01-25" || periods[1].start.Format("2006-01-02") != "2027-01-01" {
		t.Fatalf("wrong ranges: %+v", periods)
	}
	if len(completedReportPeriods(now, now.Add(time.Minute))) != 0 {
		t.Fatal("boundary scheduled twice")
	}
	// An outage must recover every finished period, including year boundaries.
	periods = completedReportPeriods(reportTime(t, "2026-12-27T23:59:00+03:00"), reportTime(t, "2027-02-01T00:01:00+03:00"))
	weeks, months := 0, 0
	for _, p := range periods {
		if p.kind == "week" {
			weeks++
		} else {
			months++
		}
	}
	if weeks != 6 || months != 2 {
		t.Fatalf("catch-up weeks=%d months=%d", weeks, months)
	}
}

func TestStatisticsReportClipsWeeksAndCountsLate(t *testing.T) {
	period := reportPeriod{"month", reportTime(t, "2026-12-01T00:00:00+03:00"), reportTime(t, "2027-01-01T00:00:00+03:00")}
	items := []reportCompletion{
		{reportTime(t, "2026-12-06T23:59:00+03:00"), true},
		{reportTime(t, "2026-12-07T00:00:00+03:00"), false},
		{reportTime(t, "2026-12-31T23:59:59+03:00"), true},
	}
	got := formatStatisticsReport(period, items, "ru")
	for _, want := range []string{"Выполнено задач: 3", "В срок: 2", "С опозданием: 1", "01.12–06.12: 1", "07.12–13.12: 1", "14.12–20.12: 0", "21.12–27.12: 0", "28.12–31.12: 1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestEmptyWeeklyReport(t *testing.T) {
	p := reportPeriod{"week", reportTime(t, "2026-11-30T00:00:00+03:00"), reportTime(t, "2026-12-07T00:00:00+03:00")}
	got := formatStatisticsReport(p, nil, "en")
	if !strings.Contains(got, "Tasks completed: 0") || !strings.Contains(got, "Completed late: 0") || strings.Contains(got, "Completed by week") {
		t.Fatal(got)
	}
}
