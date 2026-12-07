package main

import (
	"testing"
	"time"
)

func TestScheduleDistributesRemainingWorkAndFlagsDeadline(t *testing.T) {
	today := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	steps := []Step{
		{ID: "done", Minutes: 40, Done: true},
		{ID: "first", Minutes: 40},
		{ID: "second", Minutes: 40},
		{ID: "third", Minutes: 40},
	}
	legacy := planSchedule(studySchedule{}, steps, today)
	if legacy.TargetDate != "2027-02-07" || legacy.WeeklyMinutes != 120 || legacy.FinishWeek != 1 || legacy.BeyondTarget {
		t.Fatalf("unexpected default schedule: %+v", legacy)
	}
	preference := studySchedule{TargetDate: "2026-12-13", WeeklyMinutes: 60}
	schedule := planSchedule(preference, steps, today)
	if schedule.FinishWeek != 2 || !schedule.BeyondTarget || schedule.ByStep["first"].BeyondTarget {
		t.Fatalf("expected remaining work to exceed the target: %+v", schedule)
	}
	if schedule.ByStep["second"].Weeks != "Weeks 1–2" || !schedule.ByStep["second"].BeyondTarget ||
		schedule.ByStep["third"].Weeks != "Week 2" || schedule.ByStep["done"].Weeks != "" {
		t.Fatalf("unexpected week assignments: %+v", schedule.ByStep)
	}
	steps[1].Done = true
	steps[2].Done = true
	updated := planSchedule(preference, steps, today)
	if updated.FinishWeek != 1 || updated.BeyondTarget || updated.ByStep["third"].Weeks != "Week 1" {
		t.Fatalf("completing steps should free weekly capacity: %+v", updated)
	}
}
