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
			{"a_question":"` + firstPrompt + `","b_correct_answer":"def","c_wrong_answer":"func","d_wrong_answer":"let"},
			{"a_question":"What does a Python with block manage?","b_correct_answer":"context","c_wrong_answer":"inheritance","d_wrong_answer":"imports"},
			{"a_question":"Which method lets a class implement iteration?","b_correct_answer":"__iter__","c_wrong_answer":"__str__","d_wrong_answer":"__add__"}
		]}`
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"message": map[string]string{"content": content}},
		}})
	}))
	defer server.Close()
	t.Setenv("SKILLBRIDGE_LLM_URL", server.URL)
	t.Setenv("SKILLBRIDGE_LLM_MODEL", "test")
	q, err := generateQuiz(context.Background(), "Python", nil, 0)
	if err != nil || len(q.Questions) != 3 {
		t.Fatalf("expected a three-question quiz, got %+v, %v", q, err)
	}
	if question := q.Questions[0]; question.Options[question.Correct] != "def" {
		t.Fatalf("answer index no longer matches shuffled options: %+v", question)
	}
	if q, err := generateQuiz(context.Background(), "Python", []string{firstPrompt}, 1); err == nil || q != nil {
		t.Fatalf("repeated question accepted: %+v, %v", q, err)
	}
}
