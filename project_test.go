package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProjectReviewInfersSkillsBeforeChangingProfile(t *testing.T) {
	const goal = "I want my team to reserve meeting rooms without overlaps."
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Messages) != 2 ||
			!strings.Contains(request.Messages[1].Content, goal) {
			t.Errorf("project request did not include the description: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{
			"content": `{"language":"Python","target_level":"advanced","reason":"Build the booking service.","skills":[{"name":"PostgreSQL","reason":"Store and validate reservations."},{"name":"Unlisted skill","reason":"Invalid"}]}`,
		}}}})
	}))
	defer model.Close()
	t.Setenv("SKILLBRIDGE_LLM_URL", model.URL)
	t.Setenv("SKILLBRIDGE_LLM_MODEL", "test")
	a := app{
		graph:   newGraph([]Skill{{ID: 1, Name: "PostgreSQL"}}),
		page:    template.Must(template.New("index").Parse(indexHTML)),
		profile: Profile{Language: "Golang", Required: []string{"Golang"}},
	}
	req := httptest.NewRequest(http.MethodPost, "/project/suggest", strings.NewReader(url.Values{"goal": {goal}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	page := httptest.NewRecorder()
	a.reviewProject(page, req)
	for _, want := range []string{"Recommended stack", `name="project_language" value="Python"`, `name="target" value="PostgreSQL" checked`, "Store and validate reservations.", `<option selected>advanced</option>`} {
		if !strings.Contains(page.Body.String(), want) {
			t.Errorf("project review missing %q", want)
		}
	}
	if strings.Contains(page.Body.String(), "Unlisted skill") || a.profile.Goal != "" || a.profile.activeLanguage() != "Golang" {
		t.Fatal("the review must filter unknown skills and leave the profile untouched")
	}
}

func TestCustomLanguageKeepsCanonicalNameAndAppearsInRoadmap(t *testing.T) {
	graph := newGraph(nil)
	profile, name := graph.registerLanguage(Profile{Required: []string{"Golang"}}, " Rust ")
	profile = profile.withLanguage(name)
	profile, duplicate := graph.registerLanguage(profile, "rust")
	if name != "Rust" || duplicate != name || len(profile.CustomLanguages) != 1 || profile.activeLanguage() != "Rust" {
		t.Fatalf("unexpected saved language: %+v", profile)
	}
	steps := graph.plan(profile)
	languages := roadmapLanguages(profile, steps)
	if len(steps) != 1 || steps[0].Name != "Rust" || len(languages) != 1 || languages[0] != "Rust" {
		t.Fatalf("custom language missing from roadmap: %+v, %v", steps, languages)
	}
}

func TestProjectLanguageHintRecognizesExplicitPreference(t *testing.T) {
	for _, description := range []string{"I want to build it using Python.", "Python ile bir rezervasyon uygulaması yazacağım."} {
		if got := projectLanguageHint(Profile{}, description); got != "Python" {
			t.Errorf("expected Python for %q, got %q", description, got)
		}
	}
}
