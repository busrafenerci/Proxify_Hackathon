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
		content := `{"a_question":"` + firstPrompt + `","b_correct_answer":"def","c_wrong_answer":"func","d_wrong_answer":"let"}`
		if len(request.Messages) == 2 {
			_, payload, verifying := strings.Cut(request.Messages[1].Content, "Question: ")
			if verifying {
				var question struct{ Options []string }
				if err := json.Unmarshal([]byte(payload), &question); err != nil {
					t.Error(err)
				}
				if len(question.Options) != 3 || !strings.Contains(payload, "def") {
					t.Errorf("invalid verification request: %+v", question)
				}
				content = `{"answer":"def"}`
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"message": map[string]string{"content": content}},
		}})
	}))
	defer server.Close()
	t.Setenv("SKILLBRIDGE_LLM_URL", server.URL)
	t.Setenv("SKILLBRIDGE_LLM_MODEL", "test")
	q, err := generateQuestion(context.Background(), quiz{Language: "Python"}, nil)
	if err != nil || q.Options[q.Correct] != "def" {
		t.Fatalf("expected a verified question and shuffled answer, got %+v, %v", q, err)
	}
	if q, err := generateQuestion(context.Background(), quiz{Language: "Python", TopicSet: 1}, []string{firstPrompt}); err == nil {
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
		quiz: &quiz{Language: "Python", Stage: confirmBasicQuestion, Answered: 1,
			Current: quizQuestion{Prompt: "Second foundations question"}},
	}
	page := httptest.NewRecorder()
	a.show(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()
	if !strings.Contains(body, "Second foundations question") || strings.Count(body, "<legend>") != 1 {
		t.Fatalf("expected only the active question to render")
	}
}
