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

func TestPracticeQuestionsCoverEveryLanguageAndStage(t *testing.T) {
	for _, language := range assessmentLanguages {
		if language == "Golang" || language == "SQL" {
			continue
		}
		for stage := 0; stage < questionCount; stage++ {
			first := practiceQuestion(language, stage, nil)
			second := practiceQuestion(language, stage, []string{first.Prompt})
			if len(first.Options) != 3 || first.Prompt == second.Prompt || first.FromAI {
				t.Fatalf("unexpected practice question for %s, stage %d: %+v", language, stage, first)
			}
			if _, err := strconv.Atoi(first.Options[first.Correct]); err != nil {
				t.Fatalf("invalid practice answer for %s, stage %d: %v", language, stage, err)
			}
		}
	}
}

func TestQuestionCanShowImmediatelyWithoutAI(t *testing.T) {
	t.Setenv("SKILLBRIDGE_LLM_URL", "")
	a := app{}
	q := quiz{Language: "Golang"}
	a.showQuestion(q)
	if a.quiz == nil || a.quiz.Current.Prompt == "" || a.quiz.Current.FromAI {
		t.Fatalf("expected immediate verified practice question: %+v", a.quiz)
	}
	a.readyQuestions = map[questionSlot]quizQuestion{
		{q.Language, q.Stage}: {Prompt: "Prepared question", FromAI: true},
	}
	a.showQuestion(q)
	if !a.quiz.Current.FromAI || a.quiz.Current.Prompt != "Prepared question" {
		t.Fatalf("ready AI question was not used: %+v", a.quiz.Current)
	}
}

func TestGoPlacementUsesDistinctWrittenQuestionsForHigherLevels(t *testing.T) {
	a := app{readyQuestions: map[questionSlot]quizQuestion{
		{"Golang", intermediateQuestion}: {Prompt: "A multiple choice question", FromAI: true},
	}}
	for _, stage := range []int{intermediateQuestion, advancedQuestion} {
		previous := ""
		for answered := 0; answered < 4; answered++ {
			a.showQuestion(quiz{Language: "Golang", Stage: stage, Answered: answered})
			question := a.quiz.Current
			if len(question.Options) != 0 || question.WrittenAnswer == "" || question.Prompt == previous {
				t.Fatalf("expected a fresh written question, got %+v", question)
			}
			previous = question.Prompt
			if correct, err := question.grade(question.WrittenAnswer); err != nil || !correct {
				t.Fatalf("expected to accept the verified answer, got %t, %v", correct, err)
			}
			if correct, _ := question.grade(""); correct {
				t.Fatal("blank written answer scored as correct")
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
		content := `{"a_question":"` + firstPrompt + `","b_correct_answer":"3","c_wrong_answer":"1","d_wrong_answer":"2"}`
		if len(request.Messages) == 2 {
			_, payload, verifying := strings.Cut(request.Messages[1].Content, "Question: ")
			if verifying {
				var question struct{ Options []string }
				if err := json.Unmarshal([]byte(payload), &question); err != nil {
					t.Error(err)
				}
				if len(question.Options) != 3 || !strings.Contains(payload, `"3"`) {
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

func TestAdaptiveAssessment(t *testing.T) {
	for _, tc := range []struct {
		name    string
		answers []bool
		stages  []int
		level   string
	}{
		{"one foundation answer is insufficient", []bool{false, false, false, false, false, false, true, false}, []int{0, 0, 3, 3, 3, 3, 3, 3}, "foundations"},
		{"foundation score mixed", []bool{false, true, false, true, true, false, false, true}, []int{0, 0, 3, 3, 3, 3, 3, 3}, "beginner"},
		{"foundation review passes", []bool{false, true, true, true, true, true, true, false}, []int{0, 0, 3, 3, 1, 1, 1, 1}, "intermediate"},
		{"intermediate pair missed", []bool{true, true, true, false, false, true, true, false}, []int{0, 0, 1, 1, 1, 1, 1, 1}, "beginner"},
		{"one intermediate pair alone is insufficient", []bool{true, true, true, true, false, false, false, false}, []int{0, 0, 1, 1, 1, 1, 1, 1}, "beginner"},
		{"advanced missed", []bool{true, true, true, true, false, true, false, false}, []int{0, 0, 1, 1, 1, 1, 2, 2}, "intermediate"},
		{"all correct", []bool{true, true, true, true, true, true, true, true}, []int{0, 0, 1, 1, 1, 1, 2, 2}, "advanced"},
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
	if !strings.Contains(body, "Second foundations question") || strings.Count(body, "<legend>") != 1 ||
		!strings.Contains(body, "Question 2/8") || !strings.Contains(body, "1/8 answered") {
		t.Fatalf("expected only the active question to render")
	}
}
