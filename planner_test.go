package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
