package main

import (
	"slices"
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

func TestWeeklyBudgetIsVisibleEvenWhenFinishWeekStaysTheSame(t *testing.T) {
	today := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	steps := []Step{{ID: "python", Minutes: 40}}
	before := planSchedule(studySchedule{WeeklyMinutes: 120}, steps, today)
	after := planSchedule(studySchedule{WeeklyMinutes: 60}, steps, today)
	if before.FinishWeek != 1 || after.FinishWeek != 1 || after.WeeklyMinutes != 60 || !slices.Equal(after.WeeklyLoads, []int{40}) {
		t.Fatalf("expected the new budget and the same finish week, got %+v", after)
	}
	overdue := planSchedule(studySchedule{TargetDate: "2026-12-06", WeeklyMinutes: 15}, steps, today)
	if !overdue.TargetPassed || !overdue.BeyondTarget || !slices.Equal(overdue.WeeklyLoads, []int{15, 15, 10}) {
		t.Fatalf("expected the saved overdue target and recalculated weekly loads, got %+v", overdue)
	}
}

func TestLinkScheduleUsesMostRecentlyEditedField(t *testing.T) {
	today := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	preference := studySchedule{TargetDate: "2026-12-16", WeeklyMinutes: 90}
	dateFirst := linkSchedule(preference, 200, today, "date")
	if dateFirst.TargetDate != "2026-12-16" || dateFirst.WeeklyMinutes != 140 {
		t.Fatalf("the target date should determine the required weekly budget: %+v", dateFirst)
	}
	minutesFirst := linkSchedule(preference, 200, today, "minutes")
	if minutesFirst.TargetDate != "2026-12-22" || minutesFirst.WeeklyMinutes != 90 {
		t.Fatalf("the weekly budget should determine the finish date: %+v", minutesFirst)
	}
	result := planSchedule(minutesFirst, []Step{{ID: "task", Minutes: 200}}, today)
	if result.FinishDate != minutesFirst.TargetDate || result.BeyondTarget || result.FinishWeek != 3 {
		t.Fatalf("the timeline should agree with the linked date: %+v", result)
	}
}

func TestLinkScheduleWithNoRemainingWorkOrUnreachableDate(t *testing.T) {
	today := time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC)
	preference := studySchedule{TargetDate: "2026-12-07", WeeklyMinutes: 150}
	if got := linkSchedule(preference, 0, today, "minutes"); got != preference {
		t.Fatalf("a completed path has no time to redistribute: %+v", got)
	}
	limited := linkSchedule(preference, 400, today, "date")
	if limited.TargetDate != preference.TargetDate || limited.WeeklyMinutes != maxWeeklyMinutes ||
		!planSchedule(limited, []Step{{ID: "task", Minutes: 400}}, today).BeyondTarget {
		t.Fatalf("the maximum budget should still flag an unreachable date: %+v", limited)
	}
}
