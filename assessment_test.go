package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssessmentUsesSelectedLanguageAndRejectsRepeats(t *testing.T) {
	const firstPrompt = "Which keyword declares a Python function?"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []struct{ Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			len(request.Messages) != 2 || !strings.Contains(request.Messages[1].Content, "Language: Python.") {
			t.Errorf("missing selected language in model request: %+v, %v", request, err)
		}
		content := `{"questions":[
			{"prompt":"` + firstPrompt + `","correct_answer_text":"def","wrong_answer_text_one":"func","wrong_answer_text_two":"let"},
			{"prompt":"What does a Python with block manage?","correct_answer_text":"context","wrong_answer_text_one":"inheritance","wrong_answer_text_two":"imports"},
			{"prompt":"Which method lets a class implement iteration?","correct_answer_text":"__iter__","wrong_answer_text_one":"__str__","wrong_answer_text_two":"__add__"}
		]}`
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"message": map[string]string{"content": content}},
		}})
	}))
	defer server.Close()
	t.Setenv("SKILLBRIDGE_LLM_URL", server.URL)
	t.Setenv("SKILLBRIDGE_LLM_MODEL", "test")
	q, err := generateQuiz(context.Background(), "Python", nil)
	if err != nil || len(q.Questions) != 3 {
		t.Fatalf("expected a three-question quiz, got %+v, %v", q, err)
	}
	if question := q.Questions[0]; question.Options[question.Correct] != "def" {
		t.Fatalf("answer index no longer matches shuffled options: %+v", question)
	}
	if q, err := generateQuiz(context.Background(), "Python", []string{firstPrompt}); err == nil || q != nil {
		t.Fatalf("repeated question accepted: %+v, %v", q, err)
	}
}
