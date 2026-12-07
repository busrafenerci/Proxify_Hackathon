package main

import (
	"encoding/json"
	"testing"
)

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
