package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestSwitchingLanguageRetargetsStarterRoadmapAndKeepsProgress(t *testing.T) {
	p := Profile{
		Goal:     starterGoal,
		Required: []string{"Golang", "REST API", "Docker", "JavaScript"},
		Done:     map[string]bool{"golang": true, "api": true},
		Skills:   map[string]string{"python": "beginner"},
	}
	q := p.withLanguage("Python")
	if q.activeLanguage() != "Python" || !reflect.DeepEqual(q.Required, []string{"Python", "REST API", "Docker", "JavaScript"}) ||
		!strings.Contains(q.Goal, "Python") {
		t.Fatalf("unexpected Python profile: %+v", q)
	}
	steps := newGraph([]Skill{{ID: 1, Name: "API"}, {ID: 2, Name: "REST API", Parent: 1}}).plan(q)
	if len(steps) != 5 || steps[0].ID != "python" || steps[0].Minutes != 25 || !steps[1].Done {
		t.Fatalf("switch did not use the saved Python level and common progress: %+v", steps)
	}
	if languages := roadmapLanguages(q, steps); !reflect.DeepEqual(languages, []string{"Python", "JavaScript"}) {
		t.Fatalf("roadmap languages did not list both goals: %v", languages)
	}
	back := q.withLanguage("Golang")
	if !back.Done["golang"] || back.Goal != starterGoal {
		t.Fatalf("Go progress or starter goal was lost: %+v", back)
	}
	q.Goal = "Build an internal analytics service"
	if got := q.withLanguage("Java").Goal; got != q.Goal {
		t.Fatalf("custom goal changed to %q", got)
	}
}

func TestSelectedTargetsKeepOrderAndSharePrerequisites(t *testing.T) {
	graph := newGraph([]Skill{
		{ID: 1, Name: "API"},
		{ID: 2, Name: "REST API", Parent: 1},
		{ID: 3, Name: "GraphQL", Parent: 1},
		{ID: 4, Name: "Docker"},
	})
	targets := graph.selectedTargets([]string{"REST API", "GraphQL", "rest api", "Docker", "Unknown"}, nil)
	if !reflect.DeepEqual(targets, []string{"REST API", "GraphQL", "Docker"}) {
		t.Fatalf("unexpected selected targets: %v", targets)
	}
	steps := graph.plan(Profile{Required: targets, Done: map[string]bool{"api": true}})
	if len(steps) != 4 || steps[0].ID != "api" || !steps[0].Done ||
		!reflect.DeepEqual(steps[0].PrerequisiteFor, []string{"REST API", "GraphQL"}) {
		t.Fatalf("shared prerequisite did not preserve completion and both links: %+v", steps)
	}
}

func TestRoadmapShowsCurrentStepAndBulletTasks(t *testing.T) {
	a := app{
		page: template.Must(template.New("index").Parse(indexHTML)),
		profile: Profile{
			Required: []string{"Golang", "API", "Docker"},
			Done:     map[string]bool{"golang": true},
		},
	}
	page := httptest.NewRecorder()
	a.show(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()
	for _, label := range []string{"1 of 3 complete", "You are here", "Upcoming", "roadmap-tasks", "Define the request and response."} {
		if !strings.Contains(body, label) {
			t.Errorf("roadmap missing %q", label)
		}
	}
	if strings.Count(body, `aria-current="step"`) != 1 ||
		!strings.Contains(strings.SplitN(body, `aria-current="step"`, 2)[1], `name="id" value="api"`) {
		t.Fatal("expected API to be the only current step")
	}
}

func TestOfficialGraphPreservesCommonProgress(t *testing.T) {
	var skills []Skill
	if err := json.Unmarshal(skillsJSON, &skills); err != nil {
		t.Fatal(err)
	}
	graph := newGraph(skills)
	profile := Profile{Required: []string{"Golang", "REST API", "API"}}
	before := graph.plan(profile)
	if len(before) != 3 || before[0].Name != "Golang" || before[1].Name != "API" || before[2].Name != "REST API" {
		t.Fatalf("unexpected initial order: %+v", before)
	}
	profile.Done = map[string]bool{"api": true}
	profile.Required = []string{"REST API", "Automation Testing"}
	after := graph.plan(profile)
	if len(after) != 4 || after[0].ID != "api" || !after[0].Done || after[1].Done {
		t.Fatalf("progress was lost or applied to another step: %+v", after)
	}
}

func TestReassessmentUpdatesPlanAndKeepsProgressByLevel(t *testing.T) {
	graph := newGraph(nil)
	profile := Profile{Required: []string{"Golang", "API"}, Done: map[string]bool{"golang/foundations": true, "api": true}}
	profile = profile.withLevelTarget("Golang", "advanced")
	results := map[string]assessmentResult{"golang": {Level: "foundations", Version: assessmentVersion}, "java": {Level: "advanced"}}
	profile.Skills = assessedSkills(results)
	if profile.Skills["java"] != "" {
		t.Fatal("legacy results should not affect the new roadmap")
	}
	before := graph.plan(profile)
	if goal := profile.levelGoal("Golang"); !reflect.DeepEqual(goal.Milestones, []string{"beginner", "intermediate", "advanced"}) || goal.Reached {
		t.Fatalf("unexpected future milestones: %+v", goal)
	}
	results["golang"] = assessmentResult{Level: "intermediate", Version: assessmentVersion}
	profile.Skills = assessedSkills(results)
	after := graph.plan(profile)
	if !before[0].Done || after[0].Done || !after[1].Done || before[0].Minutes == after[0].Minutes ||
		reflect.DeepEqual(before[0].Tasks, after[0].Tasks) || after[0].Level != "intermediate" {
		t.Fatalf("expected a new language step and preserved API progress, got %+v", after)
	}
	results["golang"] = assessmentResult{Level: "advanced", Version: assessmentVersion}
	profile.Skills = assessedSkills(results)
	if goal := profile.levelGoal("Golang"); !goal.Reached || len(goal.Milestones) != 0 || graph.plan(profile)[0].Level != "advanced" {
		t.Fatalf("advanced target should be reached with advanced practice available: %+v", goal)
	}
}

func TestCompletedRoadmapOffersReassessment(t *testing.T) {
	a := app{page: template.Must(template.New("index").Parse(indexHTML)), profile: Profile{
		Required: []string{"Golang"}, Skills: map[string]string{"golang": "beginner"},
		Done: map[string]bool{"golang/beginner": true},
	}}
	page := httptest.NewRecorder()
	a.show(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()
	if !strings.Contains(body, "Learning path complete") || !strings.Contains(body, "Retake assessment") ||
		strings.Contains(body, "Target reached") {
		t.Fatal("path completion should offer a retake while the higher target is pending")
	}
}
