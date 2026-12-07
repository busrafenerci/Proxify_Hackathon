package main

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCoachSuccessAndProviderFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/down" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method %q", r.Method)
		}
		var request struct {
			Format struct {
				Schema struct{ Name string } `json:"json_schema"`
			} `json:"response_format"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		skill := "python"
		if r.URL.Path == "/unknown" {
			skill = "rust"
		}
		content, _ := json.Marshal(CoachAdvice{
			Skill:    skill,
			Exercise: "Port your pytest blank-field case to a Go table-driven test.",
			DoneWhen: "The test checks that the error includes the CSV line number.",
			Example: CoachExample{
				Input:    "CSV row 3: Ada,",
				Approach: "Pass row 3 to the validator and compare the returned error text.",
				Result:   "Line 3: email is required",
			},
		})
		if r.URL.Path == "/missing-example" {
			content = []byte(`{"skill":"python","exercise":"Validate one row","done_when":"Missing fields are rejected"}`)
		}
		if request.Format.Schema.Name == "coach_example_check" {
			content = []byte(`{"verdict":"matches"}`)
			if r.URL.Path == "/unconfirmed" {
				content = []byte(`{"verdict":"unconfirmed"}`)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"message": map[string]string{"content": string(content)}},
		}})
	}))
	defer srv.Close()
	t.Setenv("SKILLBRIDGE_LLM_MODEL", "test")
	t.Setenv("SKILLBRIDGE_LLM_KEY", "")
	t.Setenv("SKILLBRIDGE_LLM_URL", srv.URL)
	profile := Profile{Skills: map[string]string{"python": "advanced"}}
	advice, err := coach(context.Background(), profile, Step{Name: "Golang"})
	if err != nil || advice.Skill != "python" || !strings.Contains(advice.DoneWhen, "line number") {
		t.Fatalf("coach returned %+v, %v", advice, err)
	}
	a := app{
		page:    template.Must(template.New("index").Parse(indexHTML)),
		profile: Profile{Skills: profile.Skills, Required: []string{"Golang"}},
	}
	page := httptest.NewRecorder()
	a.show(page, httptest.NewRequest(http.MethodPost, "/coach", nil))
	for _, label := range []string{"Standard exercise", "Personalized exercise", "pytest blank-field", "Done when",
		`<details class="worked-example">`, "Show worked example", "CSV row 3: Ada,", "Line 3: email is required"} {
		if !strings.Contains(page.Body.String(), label) {
			t.Errorf("coach page missing %q", label)
		}
	}
	for _, path := range []string{"/down", "/unknown", "/missing-example"} {
		t.Setenv("SKILLBRIDGE_LLM_URL", srv.URL+path)
		if advice, err := coach(context.Background(), profile, Step{}); err == nil || advice != nil {
			t.Fatalf("%s returned %+v, %v", path, advice, err)
		}
	}
	t.Setenv("SKILLBRIDGE_LLM_URL", srv.URL+"/unconfirmed")
	advice, err = coach(context.Background(), profile, Step{Name: "Golang"})
	if err != nil || advice == nil || advice.Example.Approach == "" || advice.Example.Result != "" {
		t.Fatalf("expected an example without an unconfirmed result, got %+v, %v", advice, err)
	}
}
