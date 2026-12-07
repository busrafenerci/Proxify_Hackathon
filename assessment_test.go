package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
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
			{"a_question":"Which method lets a class implement iteration?","b_correct_answer":"__iter__","c_wrong_answer":"__str__","d_wrong_answer":"__add__"},
			{"a_question":"Which function returns a list length?","b_correct_answer":"len","c_wrong_answer":"sum","d_wrong_answer":"range"}
		]}`
		if len(request.Messages) == 2 {
			_, payload, verifying := strings.Cut(request.Messages[1].Content, "Questions: ")
			if verifying {
				var questions []struct{ Options []string }
				if err := json.Unmarshal([]byte(payload), &questions); err != nil {
					t.Error(err)
				}
				correct := []string{"def", "context", "__iter__", "len"}
				answers := make(map[string]string)
				for i, question := range questions {
					for _, option := range question.Options {
						if option == correct[i] {
							answers[fmt.Sprintf("question_%d", i+1)] = option
						}
					}
				}
				data, _ := json.Marshal(answers)
				content = string(data)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"message": map[string]string{"content": content}},
		}})
	}))
	defer server.Close()
	t.Setenv("SKILLBRIDGE_LLM_URL", server.URL)
	t.Setenv("SKILLBRIDGE_LLM_MODEL", "test")
	q, err := generateQuiz(context.Background(), "Python", nil, 0)
	if err != nil || len(q.Questions) != questionCount {
		t.Fatalf("expected a full adaptive set, got %+v, %v", q, err)
	}
	if question := q.Questions[0]; question.Options[question.Correct] != "def" {
		t.Fatalf("answer index no longer matches shuffled options: %+v", question)
	}
	if q, err := generateQuiz(context.Background(), "Python", []string{firstPrompt}, 1); err == nil || q != nil {
		t.Fatalf("repeated question accepted: %+v, %v", q, err)
	}
}

func TestAdaptiveAssessment(t *testing.T) {
	for _, tc := range []struct {
		name    string
		answers []bool
		stages  []int
		level   string
	}{
		{"both foundation questions missed", []bool{false, false}, []int{0, 3}, "foundations"},
		{"foundation confirmed", []bool{false, true}, []int{0, 3}, "beginner"},
		{"intermediate missed", []bool{true, false}, []int{0, 1}, "beginner"},
		{"advanced missed", []bool{true, true, false}, []int{0, 1, 2}, "intermediate"},
		{"all correct", []bool{true, true, true}, []int{0, 1, 2}, "advanced"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var q quiz
			for i, answer := range tc.answers {
				if q.Stage != tc.stages[i] {
					t.Fatalf("question %d was stage %d, want %d", i+1, q.Stage, tc.stages[i])
				}
				result, done := q.answer(answer)
				if done != (i == len(tc.answers)-1) {
					t.Fatalf("unexpected completion state at question %d", i+1)
				}
				if done && (result.Level != tc.level || result.Answered != len(tc.answers)) {
					t.Fatalf("unexpected result: %+v", result)
				}
			}
		})
	}
}

func TestAssessmentPageRendersOnlyCurrentQuestion(t *testing.T) {
	a := app{
		page: template.Must(template.New("index").Parse(indexHTML)),
		quiz: &quiz{Language: "Python", Stage: confirmBasicQuestion, Answered: 1, Questions: []quizQuestion{
			{Prompt: "First foundations question"},
			{Prompt: "Intermediate question text"},
			{Prompt: "Advanced question text"},
			{Prompt: "Second foundations question"},
		}},
	}
	page := httptest.NewRecorder()
	a.show(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()
	if !strings.Contains(body, "Second foundations question") || strings.Count(body, "<legend>") != 1 {
		t.Fatalf("expected only the active question to render")
	}
	for _, hidden := range a.quiz.Questions[:confirmBasicQuestion] {
		if strings.Contains(body, hidden.Prompt) {
			t.Errorf("inactive prompt rendered: %s", hidden.Prompt)
		}
	}
}
