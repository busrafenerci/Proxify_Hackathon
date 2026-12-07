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

type scheduledStep struct {
	Weeks        string
	BeyondTarget bool
}

type roadmapSchedule struct {
	studySchedule
	FinishWeek   int
	WeeklyLoads  []int
	BeyondTarget bool
	TargetPassed bool
	ByStep       map[string]scheduledStep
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
	if preference.WeeklyMinutes < 15 || preference.WeeklyMinutes > 60*40 {
		preference.WeeklyMinutes = 120
	}
	availableWeeks := int(target.Sub(today)/(7*24*time.Hour)) + 1
	result := roadmapSchedule{
		studySchedule: preference,
		TargetPassed:  target.Before(today), ByStep: make(map[string]scheduledStep),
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
		result.ByStep[step.ID] = scheduledStep{label, result.TargetPassed || last > availableWeeks}
		result.FinishWeek = last
	}
	for remaining := elapsed; remaining > 0; remaining -= preference.WeeklyMinutes {
		result.WeeklyLoads = append(result.WeeklyLoads, min(remaining, preference.WeeklyMinutes))
	}
	result.BeyondTarget = result.FinishWeek > 0 && (result.TargetPassed || result.FinishWeek > availableWeeks)
	return result
}

func (a *app) updateSchedule(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	target, dateErr := time.Parse(time.DateOnly, r.PostFormValue("target_date"))
	minutes, durationErr := strconv.Atoi(r.PostFormValue("weekly_minutes"))
	if dateErr != nil || durationErr != nil || minutes < 15 || minutes > 60*40 {
		http.Error(w, "Choose a target date and 15–2400 study minutes per week.", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	profile := a.profile
	profile.Schedule = studySchedule{target.Format(time.DateOnly), minutes}
	a.save(w, r, profile)
}
