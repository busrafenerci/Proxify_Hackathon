package main

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestBuiltInAssessmentsUseFourChoicesAtEachDifficulty(t *testing.T) {
	for _, language := range assessmentLanguages {
		a := app{}
		prompts := make(map[string]bool)
		for answered := range assessmentLength {
			a.showQuestion(quiz{Language: language, Answered: answered, SQLSeed: 7})
			question := a.quiz.Current
			if question.Prompt == "" || prompts[question.Prompt] || len(question.Options) != 4 || question.FromAI {
				t.Fatalf("unexpected question for %s at %d: %+v", language, answered+1, question)
			}
			prompts[question.Prompt] = true
			seen := make(map[string]bool)
			for index, option := range question.Options {
				correct, err := question.grade(strconv.Itoa(index))
				if option == "" || seen[option] || err != nil || correct != (index == question.Correct) {
					t.Fatalf("unexpected option for %s: %q", language, option)
				}
				seen[option] = true
			}
		}
	}
}

func TestCustomAssessmentShowsRetryInsteadOfBuiltInQuestion(t *testing.T) {
	t.Setenv("SKILLBRIDGE_LLM_URL", "")
	a := app{
		page:    template.Must(template.New("index").Parse(indexHTML)),
		profile: Profile{Language: "Ruby", CustomLanguages: []string{"Ruby"}, Required: []string{"Ruby"}},
	}
	page := httptest.NewRecorder()
	a.mu.Lock()
	if a.prepareCustomQuestion(page, httptest.NewRequest(http.MethodPost, "/assessment/start", nil), quiz{Language: "Ruby"}) {
		a.mu.Unlock()
		t.Fatal("an unconfigured model cannot prepare a custom-language question")
	}
	if a.quiz != nil || !strings.Contains(page.Body.String(), "A checked AI question for Ruby is unavailable") {
		t.Fatal("custom assessment should offer a retry without creating a quiz")
	}
}

func TestAssessmentUsesSelectedLanguageAndRejectsRepeats(t *testing.T) {
	const firstPrompt = "What is the last element of [1, 2, 3] in Python?"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []struct{ Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			len(request.Messages) != 2 || !strings.Contains(request.Messages[1].Content, "Language: Python.") {
			t.Errorf("missing selected language in model request: %+v, %v", request, err)
		}
		content := `{"a_question":"` + firstPrompt + `","b_correct_answer":"3","c_wrong_answer":"1","d_wrong_answer":"2","e_wrong_answer":"4"}`
		if len(request.Messages) == 2 {
			_, payload, verifying := strings.Cut(request.Messages[1].Content, "Question: ")
			if verifying {
				var question struct{ Options []string }
				if err := json.Unmarshal([]byte(payload), &question); err != nil {
					t.Error(err)
				}
				if len(question.Options) != 4 || !strings.Contains(payload, `"3"`) {
					t.Errorf("invalid verification request: %+v", question)
				}
				content = `{"answer":"3"}`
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
	if err != nil || q.Options[q.Correct] != "3" {
		t.Fatalf("expected a verified question and shuffled answer, got %+v, %v", q, err)
	}
	if q, err := generateQuestion(context.Background(), quiz{Language: "Python", TopicSet: 1}, []string{firstPrompt}); err == nil {
		t.Fatalf("repeated question accepted: %+v, %v", q, err)
	}
}

func TestPlacementUsesProgressiveDifficultyAndEvidence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		answers [8]bool
		level   string
	}{
		{"one foundation answer", [8]bool{true}, "foundations"},
		{"one lucky advanced pair", [8]bool{false, false, false, false, false, false, true, true}, "foundations"},
		{"two isolated intermediate answers", [8]bool{true, true, true, false, true}, "beginner"},
		{"intermediate with advanced missed", [8]bool{true, true, true, true, false, true, false, false}, "intermediate"},
		{"advanced pair correct", [8]bool{true, true, true, true, false, true, true, true}, "advanced"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var q quiz
			for i, answer := range tc.answers {
				if q.stage() != assessmentStages[i] {
					t.Fatalf("question %d was stage %d, want %d", i+1, q.stage(), assessmentStages[i])
				}
				result, done := q.answer(answer)
				if done != (i == len(tc.answers)-1) || (done && (result.Level != tc.level || result.Answered != len(tc.answers))) {
					t.Fatalf("unexpected result: %+v", result)
				}
			}
		})
	}
}

func TestAssessmentPageRendersOnlyCurrentQuestion(t *testing.T) {
	a := app{
		page: template.Must(template.New("index").Parse(indexHTML)),
		quiz: &quiz{Language: "Python", Answered: 1,
			Current: quizQuestion{Prompt: "Second foundations question"}},
	}
	page := httptest.NewRecorder()
	a.show(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()
	if !strings.Contains(body, "Second foundations question") || strings.Count(body, "<legend>") != 1 ||
		!strings.Contains(body, "Question 2/8") || !strings.Contains(body, "1/8 answered") {
		t.Fatalf("expected only the active question to render")
	}
}

func TestSwitchingFormatsKeepsRecentAssessmentLevels(t *testing.T) {
	skills := assessedSkills(map[string]assessmentResult{
		"sql": {Level: "intermediate", Version: 3}, "golang": {Level: "beginner", Version: 2},
		"python": {Level: "advanced", Version: 1},
	})
	if skills["sql"] != "intermediate" || skills["golang"] != "beginner" || skills["python"] != "" {
		t.Fatalf("unexpected placement migration: %v", skills)
	}
}
