package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var assessmentLanguages = []string{"Golang", "Java", "JavaScript", "Kotlin", "Python", "SQL", "TypeScript"}
var exerciseContexts = []string{"a booking app", "an inventory import", "a weather log", "a library catalogue", "a game scoreboard", "a delivery tracker", "an event calendar", "a sensor dashboard"}
var errInvalidQuiz = errors.New("model returned an invalid assessment")

var quizTopics = map[string][3][3]string{
	"Golang": {{"zero values (an uninitialized int is 0)", "slice append (s = append(s, x) keeps the returned slice)", "channel close (sending to a closed channel panics; receiving from a closed drained channel yields zero and false)"},
		{"range indexes (a single slice range variable receives indexes)", "map lookup (v, ok := m[k] distinguishes absent keys)", "pointer receiver method sets (a value of type T does not implement an interface requiring a method declared on *T)"},
		{"type conversion (converting 3.9 stored in a float64 variable to int truncates to 3)", "defer evaluation (deferred call arguments are evaluated when defer executes)", "interface containing a typed nil (an interface containing a nil *T is not itself nil)"}},
	"Java":       {{"integer division", "string equality", "generic wildcards"}, {"array indexing", "exception handling", "overload resolution"}, {"boolean operators", "HashMap keys", "stream laziness"}},
	"JavaScript": {{"strict equality", "array mapping", "promise microtasks"}, {"string interpolation", "closure scope", "async error propagation"}, {"array indexing", "object spread", "prototype lookup"}},
	"Kotlin":     {{"val and var", "safe calls", "coroutine cancellation"}, {"string templates", "data class copy", "sealed types"}, {"range bounds", "collection mapping", "extension resolution"}},
	"Python": {{"list indexing (index -1 reads the last item of a nonempty list)", "mutable defaults (the same default list is reused across calls)", "generator exhaustion (iterating an exhausted generator again produces no items)"},
		{"string slicing (the end index is excluded)", "dictionary lookup (dict.get(key, default) returns the default for a missing key)", "context managers (with calls __exit__ when the block ends)"},
		{"integer division (negative results floor toward negative infinity)", "list comprehensions (the expression before for produces each output item)", "closure late binding (closures over the same loop variable share its final value unless each value is captured separately)"}},
	"SQL":        {{"WHERE", "LEFT JOIN", "ROW_NUMBER"}, {"ORDER BY", "GROUP BY", "NOT IN with NULL"}, {"SELECT DISTINCT", "HAVING", "correlated subqueries"}},
	"TypeScript": {{"type annotations", "union narrowing", "conditional types"}, {"optional properties", "generic functions", "discriminated unions"}, {"literal types", "readonly properties", "mapped types"}},
}

type assessmentResult struct {
	Score int
	Level string
}

type quiz struct {
	ID, Language string
	Questions    []quizQuestion
}

type quizQuestion struct {
	Prompt  string `json:"a_question"`
	Options []string
	Correct int
}

func generateQuiz(ctx context.Context, language string, recent []string, topicSet int) (*quiz, error) {
	ctx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()
	text := map[string]string{"type": "string"}
	item := map[string]any{
		"type": "object", "additionalProperties": false,
		"required":   []string{"a_question", "b_correct_answer", "c_wrong_answer", "d_wrong_answer"},
		"properties": map[string]any{"a_question": text, "b_correct_answer": text, "c_wrong_answer": text, "d_wrong_answer": text},
	}
	body, err := modelBody(map[string]any{
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{"name": "placement_quiz", "strict": true, "schema": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"questions"},
				"properties": map[string]any{"questions": map[string]any{
					"type": "array", "minItems": 3, "maxItems": 3, "items": item,
				}},
			}},
		},
		"messages": []map[string]string{
			{"role": "system", "content": `Write three short programming questions in English for the requested language. Use the supplied facts as ground truth for the correct choices. Write a concrete scenario or snippet that applies each fact. Return the FULL text of each answer choice in its own field. For example: {"a_question":"What does Ruby's puts method do?","b_correct_answer":"Prints text followed by a newline","c_wrong_answer":"Reads the next line of input","d_wrong_answer":"Converts text to a number"}. The app displays the option fields verbatim. Answer choices must be actual text or code, never A, B, C or option numbers. Use only concepts from the requested language.`},
			{"role": "user", "content": fmt.Sprintf("Language: %s. Question 1 must test %s. Question 2 must test %s. Question 3 must test %s. Scenario inspiration: %s.",
				language, quizTopics[language][topicSet][0], quizTopics[language][topicSet][1], quizTopics[language][topicSet][2],
				exerciseContexts[mathrand.IntN(len(exerciseContexts))])},
		},
	})
	if err != nil {
		return nil, err
	}
	var response struct {
		Questions []struct {
			Prompt  string `json:"a_question"`
			Correct string `json:"b_correct_answer"`
			A       string `json:"c_wrong_answer"`
			B       string `json:"d_wrong_answer"`
		}
	}
	if err := requestModel(ctx, body, &response); err != nil {
		return nil, err
	}
	if len(response.Questions) != 3 {
		return nil, fmt.Errorf("%w: expected exactly three questions", errInvalidQuiz)
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, err
	}
	result := &quiz{ID: hex.EncodeToString(id[:]), Language: language}
	seen := make(map[string]bool)
	for _, prompt := range recent {
		seen[goalWords(prompt)] = true
	}
	for _, question := range response.Questions {
		prompt := strings.TrimSpace(question.Prompt)
		if prompt == "" || len([]rune(prompt)) > 500 || seen[goalWords(prompt)] {
			return nil, fmt.Errorf("%w: missing, long or repeated question", errInvalidQuiz)
		}
		seen[goalWords(prompt)] = true
		options := []string{strings.TrimSpace(question.Correct), strings.TrimSpace(question.A), strings.TrimSpace(question.B)}
		unique := make(map[string]bool)
		for _, option := range options {
			if len([]rune(option)) < 2 || len([]rune(option)) > 180 ||
				strings.HasPrefix(key(option), "option ") || strings.HasSuffix(option, "?") ||
				goalWords(option) == goalWords(prompt) || unique[option] {
				return nil, fmt.Errorf("%w: invalid answer options", errInvalidQuiz)
			}
			unique[option] = true
		}
		correct := mathrand.IntN(len(options))
		options[0], options[correct] = options[correct], options[0]
		result.Questions = append(result.Questions, quizQuestion{prompt, options, correct})
	}
	if err := verifyQuiz(ctx, result, quizTopics[language][topicSet]); err != nil {
		return nil, err
	}
	return result, nil
}

func verifyQuiz(ctx context.Context, questions *quiz, facts [3]string) error {
	type unscoredQuestion struct {
		Prompt  string
		Options []string
	}
	input := make([]unscoredQuestion, 0, len(questions.Questions))
	properties := make(map[string]any)
	required := make([]string, 0, len(questions.Questions))
	for index, question := range questions.Questions {
		input = append(input, unscoredQuestion{question.Prompt, question.Options})
		field := fmt.Sprintf("question_%d", index+1)
		options := append([]string{"INVALID_QUESTION"}, question.Options...)
		properties[field] = map[string]any{"type": "string", "enum": options}
		required = append(required, field)
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return err
	}
	body, err := modelBody(map[string]any{
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{"name": "assessment_check", "strict": true, "schema": map[string]any{
				"type": "object", "additionalProperties": false, "required": required,
				"properties": properties,
			}},
		},
		"messages": []map[string]string{
			{"role": "system", "content": "Solve three programming questions independently. For each one copy the full text of the only correct option. Return INVALID_QUESTION when multiple choices are correct, every choice is wrong, or the question is ambiguous."},
			{"role": "user", "content": "Language: " + questions.Language + ". Reference facts: " + strings.Join(facts[:], " | ") + ". Questions: " + string(payload)},
		},
	})
	if err != nil {
		return err
	}
	var checked map[string]string
	if err := requestModel(ctx, body, &checked); err != nil {
		return err
	}
	if len(checked) != len(questions.Questions) {
		return fmt.Errorf("%w: incomplete answer check", errInvalidQuiz)
	}
	for index, question := range questions.Questions {
		if checked[required[index]] != question.Options[question.Correct] {
			return fmt.Errorf("%w: answer check disagreed", errInvalidQuiz)
		}
	}
	return nil
}

func (a *app) startQuiz(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	language := r.FormValue("language")
	valid := false
	for _, supported := range assessmentLanguages {
		if supported == language {
			valid = true
		}
	}
	if !valid {
		http.Error(w, "Select a supported language.", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	if a.generating {
		a.mu.Unlock()
		a.render(w, r, "An assessment is already being generated. Try again shortly.")
		return
	}
	a.generating = true
	recent := append([]string(nil), a.recent[language]...)
	topicSet := a.topicSets[language]
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
	defer cancel()
	next, err := generateQuiz(ctx, language, recent, topicSet)
	if errors.Is(err, errInvalidQuiz) {
		topicSet = (topicSet + 1) % len(quizTopics[language])
		next, err = generateQuiz(ctx, language, recent, topicSet)
	}
	a.mu.Lock()
	a.generating = false
	if a.topicSets == nil {
		a.topicSets = make(map[string]int)
	}
	a.topicSets[language] = (topicSet + 1) % len(quizTopics[language])
	if err == nil {
		a.quiz = next
		for _, question := range next.Questions {
			recent = append(recent, question.Prompt)
		}
		if len(recent) > 9 {
			recent = recent[len(recent)-9:]
		}
		if a.recent == nil {
			a.recent = make(map[string][]string)
		}
		a.recent[language] = recent
	}
	a.mu.Unlock()
	if err != nil {
		switch {
		case errors.Is(err, errModelUnconfigured):
			a.render(w, r, "Connect an AI model before generating questions. See Configure the AI coach in README.md.")
		case errors.Is(err, errInvalidQuiz):
			log.Print(err)
			a.render(w, r, "The generated questions did not pass the answer check. Try a fresh set.")
		case errors.Is(err, context.DeadlineExceeded):
			a.render(w, r, "The AI model took too long to respond. Try a fresh set.")
		default:
			a.render(w, r, "The AI model is unavailable. Check the configured model and try again.")
		}
		return
	}
	http.Redirect(w, r, "/#assessment", http.StatusSeeOther)
}

func (a *app) gradeQuiz(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	quiz := a.quiz
	if quiz == nil || quiz.ID != r.FormValue("quiz") {
		http.Redirect(w, r, "/#assessment", http.StatusSeeOther)
		return
	}
	score := 0
	for index, question := range quiz.Questions {
		answer, err := strconv.Atoi(r.FormValue(fmt.Sprintf("q%d", index)))
		if err != nil || answer < -1 || answer >= len(question.Options) {
			http.Error(w, "Answer each question before submitting.", http.StatusBadRequest)
			return
		}
		if answer == question.Correct {
			score++
		}
	}
	level := []string{"foundations", "beginner", "intermediate", "advanced"}[score]
	profile := a.profile
	profile.Assessments = make(map[string]assessmentResult, len(a.profile.Assessments)+1)
	for language, result := range a.profile.Assessments {
		profile.Assessments[language] = result
	}
	profile.Assessments[key(quiz.Language)] = assessmentResult{score, level}
	profile.Skills = assessedSkills(profile.Assessments)
	if a.save(w, r, profile) {
		a.quiz = nil
	}
}

func assessedSkills(results map[string]assessmentResult) map[string]string {
	skills := make(map[string]string, len(results))
	for language, result := range results {
		skills[language] = result.Level
	}
	return skills
}
