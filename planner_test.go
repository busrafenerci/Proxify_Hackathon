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
