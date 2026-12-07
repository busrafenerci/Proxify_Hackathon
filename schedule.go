package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type studySchedule struct {
	TargetDate    string
	WeeklyMinutes int
}

const (
	minWeeklyMinutes = 15
	maxWeeklyMinutes = 60 * 40
	daysPerWeek      = 7
)

type scheduledStep struct {
	Weeks        string
	BeyondTarget bool
}

type roadmapSchedule struct {
	studySchedule
	Today            string
	FinishDate       string
	FinishWeek       int
	RemainingMinutes int
	WeeklyLoads      []int
	BeyondTarget     bool
	TargetPassed     bool
	ByStep           map[string]scheduledStep
}

func divideUp(total, capacity int) int {
	return (total + capacity - 1) / capacity
}

func studyDays(minutes, weeklyMinutes int) int {
	return divideUp(minutes*daysPerWeek, weeklyMinutes)
}

func linkSchedule(preference studySchedule, remaining int, today time.Time, basis string) studySchedule {
	if remaining == 0 {
		return preference
	}
	switch basis {
	case "date":
		target, err := time.Parse(time.DateOnly, preference.TargetDate)
		if err == nil {
			days := max(1, int(target.Sub(today)/(24*time.Hour))+1)
			preference.WeeklyMinutes = min(maxWeeklyMinutes, max(minWeeklyMinutes, divideUp(remaining*daysPerWeek, days)))
		}
	case "minutes":
		preference.TargetDate = today.AddDate(0, 0, studyDays(remaining, preference.WeeklyMinutes)-1).Format(time.DateOnly)
	}
	return preference
}

func calendarDate(now time.Time) time.Time {
	year, month, day := now.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func planSchedule(preference studySchedule, steps []Step, now time.Time) roadmapSchedule {
	today := calendarDate(now)
	target, err := time.Parse(time.DateOnly, preference.TargetDate)
	if err != nil {
		target = today.AddDate(0, 2, 0)
		preference.TargetDate = target.Format(time.DateOnly)
	}
	if preference.WeeklyMinutes < minWeeklyMinutes || preference.WeeklyMinutes > maxWeeklyMinutes {
		preference.WeeklyMinutes = 120
	}
	result := roadmapSchedule{
		studySchedule: preference, Today: today.Format(time.DateOnly),
		TargetPassed: target.Before(today), ByStep: make(map[string]scheduledStep),
	}
	elapsed := 0
	for _, step := range steps {
		if step.Done || step.Minutes <= 0 {
			continue
		}
		first := elapsed/preference.WeeklyMinutes + 1
		elapsed += step.Minutes
		last := (elapsed-1)/preference.WeeklyMinutes + 1
		label := fmt.Sprintf("Week %d", first)
		if last != first {
			label = fmt.Sprintf("Weeks %d–%d", first, last)
		}
		finish := today.AddDate(0, 0, studyDays(elapsed, preference.WeeklyMinutes)-1)
		result.ByStep[step.ID] = scheduledStep{label, finish.After(target)}
		result.FinishWeek = last
		result.FinishDate = finish.Format(time.DateOnly)
		result.BeyondTarget = finish.After(target)
	}
	for remaining := elapsed; remaining > 0; remaining -= preference.WeeklyMinutes {
		result.WeeklyLoads = append(result.WeeklyLoads, min(remaining, preference.WeeklyMinutes))
	}
	result.RemainingMinutes = elapsed
	return result
}

func (a *app) updateSchedule(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	target, dateErr := time.Parse(time.DateOnly, r.PostFormValue("target_date"))
	minutes, durationErr := strconv.Atoi(r.PostFormValue("weekly_minutes"))
	if dateErr != nil || durationErr != nil || minutes < minWeeklyMinutes || minutes > maxWeeklyMinutes {
		http.Error(w, "Choose a target date and 15–2400 study minutes per week.", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	profile := a.profile
	preference := studySchedule{target.Format(time.DateOnly), minutes}
	now := time.Now()
	previous := planSchedule(profile.Schedule, a.graph.plan(profile), now)
	basis := r.PostFormValue("schedule_basis")
	if basis == "" {
		if preference.TargetDate != previous.TargetDate {
			basis = "date"
		} else if preference.WeeklyMinutes != previous.WeeklyMinutes {
			basis = "minutes"
		}
	}
	profile.Schedule = linkSchedule(preference, previous.RemainingMinutes, calendarDate(now), basis)
	a.save(w, r, profile)
}
