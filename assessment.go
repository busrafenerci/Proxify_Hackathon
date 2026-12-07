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
	"os"
	"strconv"
	"strings"
	"time"
)

var assessmentLanguages = []string{"Golang", "Java", "JavaScript", "Kotlin", "Python", "SQL", "TypeScript"}

func supportedLanguage(name string) bool {
	for _, language := range assessmentLanguages {
		if name == language {
			return true
		}
	}
	return false
}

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
	"TypeScript": {{"type annotations", "union narrowing", "conditional types"}, {"optional properties", "generic functions", "discriminated unions"}, {"literal types", "readonly properties", "mapped types"}},
}

type assessmentResult struct {
	Score, Answered int
	Level           string
	Version         int
}

const (
	basicQuestion = iota
	intermediateQuestion
	advancedQuestion
	confirmBasicQuestion
	questionCount
)

const assessmentLength = 8
const assessmentVersion = 2

func assessmentVersionFor(language string) int {
	if key(language) == "sql" {
		return 3
	}
	return assessmentVersion
}

type quiz struct {
	ID, Language                              string
	Current                                   quizQuestion
	TopicSet                                  int
	Stage, Score, Answered                    int
	PairCorrect, FoundationsCorrect, Level    int
	IntermediateAnswered, IntermediateCorrect int
	AdvancedCorrect                           int
	SQLSeed                                   uint64
}

func (q quiz) Number() int { return q.Answered + 1 }
func (q quiz) Total() int  { return assessmentLength }

func (q quiz) StageLabel() string {
	return [questionCount]string{"Foundations", "Intermediate", "Advanced", "Foundations check"}[q.Stage]
}

func (q *quiz) answer(correct bool) (assessmentResult, bool) {
	if q.Language == "SQL" {
		return q.answerSQL(correct)
	}
	q.Answered++
	if q.Stage == intermediateQuestion {
		q.IntermediateAnswered++
		if correct {
			q.IntermediateCorrect++
		}
	}
	if correct {
		q.Score++
		q.PairCorrect++
		if q.Stage == basicQuestion || q.Stage == confirmBasicQuestion {
			q.FoundationsCorrect++
			if q.FoundationsCorrect >= 2 {
				q.Level = 1
			}
		}
	}
	if q.Answered%2 == 0 {
		switch q.Stage {
		case basicQuestion, confirmBasicQuestion:
			if q.PairCorrect == 2 {
				q.Stage = intermediateQuestion
			} else {
				q.Stage = confirmBasicQuestion
			}
		case intermediateQuestion:
			if q.IntermediateAnswered >= 4 && q.IntermediateCorrect*4 >= q.IntermediateAnswered*3 {
				q.Level = 2
				q.Stage = advancedQuestion
			}
		case advancedQuestion:
			if q.PairCorrect == 2 {
				q.Level = 3
			}
		}
		q.PairCorrect = 0
	}
	if q.Answered < assessmentLength {
		return assessmentResult{}, false
	}
	return assessmentResult{Score: q.Score, Answered: q.Answered,
		Level: placementLevels[q.Level], Version: assessmentVersion}, true
}

func (q *quiz) answerSQL(correct bool) (assessmentResult, bool) {
	q.Answered++
	if correct {
		q.Score++
		switch q.Stage {
		case basicQuestion:
			q.FoundationsCorrect++
		case intermediateQuestion:
			q.IntermediateCorrect++
		case advancedQuestion:
			q.AdvancedCorrect++
		}
	}
	if q.Answered < assessmentLength {
		return assessmentResult{}, false
	}
	level := "foundations"
	if q.FoundationsCorrect == 2 || (q.FoundationsCorrect == 1 && q.IntermediateCorrect >= 2) {
		level = "beginner"
	}
	if q.FoundationsCorrect == 2 && q.IntermediateCorrect >= 3 {
		level = "intermediate"
		if q.AdvancedCorrect == 2 {
			level = "advanced"
		}
	}
	return assessmentResult{Score: q.Score, Answered: q.Answered, Level: level, Version: assessmentVersionFor(q.Language)}, true
}

type quizQuestion struct {
	Prompt        string `json:"a_question"`
	Options       []string
	Correct       int
	FromAI        bool
	WrittenAnswer string
	SQL           *sqlPlacementTask
}

func (q quizQuestion) grade(formAnswer string) (bool, error) {
	if q.WrittenAnswer != "" {
		answer := strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(formAnswer, ",", " ")), " "))
		return answer == q.WrittenAnswer, nil
	}
	answer, err := strconv.Atoi(formAnswer)
	if err != nil || answer < -1 || answer >= len(q.Options) {
		return false, errors.New("select an answer before continuing")
	}
	return answer == q.Correct, nil
}

func generateQuestion(ctx context.Context, current quiz, recent []string) (quizQuestion, error) {
	text := map[string]string{"type": "string"}
	topics := quizTopics[current.Language]
	fact := topics[(current.TopicSet+1)%len(topics)][basicQuestion]
	if current.Stage != confirmBasicQuestion {
		fact = topics[current.TopicSet][current.Stage]
	}
	if fact == "" {
		fact = "Use a stable, documented language feature. State any assumptions needed to determine the result."
	}
	body, err := modelBody(map[string]any{
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{"name": "placement_question", "strict": true, "schema": map[string]any{
				"type": "object", "additionalProperties": false,
				"required":   []string{"a_question", "b_correct_answer", "c_wrong_answer", "d_wrong_answer"},
				"properties": map[string]any{"a_question": text, "b_correct_answer": text, "c_wrong_answer": text, "d_wrong_answer": text},
			}},
		},
		"messages": []map[string]string{
			{"role": "system", "content": `Write one short English programming question using the reference fact. Example: {"a_question":"What does Ruby puts do?","b_correct_answer":"Prints text with a newline","c_wrong_answer":"Reads a line","d_wrong_answer":"Counts words"}. Return actual answer text, code or values. Keep the question under 30 words and choices under 10 words each.`},
			{"role": "user", "content": fmt.Sprintf("Language: %s. Level: %s. Reference: %s. Scenario: %s.",
				current.Language, current.StageLabel(), fact, exerciseContexts[mathrand.IntN(len(exerciseContexts))])},
		},
	})
	if err != nil {
		return quizQuestion{}, err
	}
	var response struct {
		Prompt  string `json:"a_question"`
		Correct string `json:"b_correct_answer"`
		A       string `json:"c_wrong_answer"`
		B       string `json:"d_wrong_answer"`
	}
	if err := requestModel(ctx, body, &response); err != nil {
		return quizQuestion{}, err
	}
	prompt := strings.TrimSpace(response.Prompt)
	if prompt == "" || len([]rune(prompt)) > 500 {
		return quizQuestion{}, fmt.Errorf("%w: missing or long question", errInvalidQuiz)
	}
	for _, previous := range recent {
		if goalWords(prompt) == goalWords(previous) {
			return quizQuestion{}, fmt.Errorf("%w: repeated question", errInvalidQuiz)
		}
	}
	options := []string{strings.TrimSpace(response.Correct), strings.TrimSpace(response.A), strings.TrimSpace(response.B)}
	unique := make(map[string]bool)
	for _, option := range options {
		if option == "" || option == "A" || option == "B" || option == "C" || len([]rune(option)) > 180 ||
			strings.HasPrefix(key(option), "option ") || strings.HasSuffix(option, "?") ||
			goalWords(option) == goalWords(prompt) || unique[option] {
			return quizQuestion{}, fmt.Errorf("%w: invalid answer options", errInvalidQuiz)
		}
		unique[option] = true
	}
	correct := mathrand.IntN(len(options))
	options[0], options[correct] = options[correct], options[0]
	question := quizQuestion{Prompt: prompt, Options: options, Correct: correct, FromAI: true}
	if err := verifyQuestion(ctx, current.Language, fact, question); err != nil {
		return quizQuestion{}, err
	}
	return question, nil
}

func verifyQuestion(ctx context.Context, language, fact string, question quizQuestion) error {
	payload, err := json.Marshal(struct {
		Prompt  string
		Options []string
	}{question.Prompt, question.Options})
	if err != nil {
		return err
	}
	body, err := modelBody(map[string]any{
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{"name": "assessment_check", "strict": true, "schema": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"answer"},
				"properties": map[string]any{"answer": map[string]any{
					"type": "string", "enum": append([]string{"INVALID_QUESTION"}, question.Options...),
				}},
			}},
		},
		"messages": []map[string]string{
			{"role": "system", "content": "Copy the only fully correct option into answer. Use INVALID_QUESTION if no option is correct, multiple options are correct, or the question is ambiguous."},
			{"role": "user", "content": "Language: " + language + ". Reference fact: " + fact + ". Question: " + string(payload)},
		},
	})
	if err != nil {
		return err
	}
	var checked struct{ Answer string }
	if err := requestModel(ctx, body, &checked); err != nil {
		return err
	}
	if checked.Answer != question.Options[question.Correct] {
		return fmt.Errorf("%w: answer check disagreed", errInvalidQuiz)
	}
	return nil
}
func (a *app) startQuiz(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		http.Error(w, "Could not start the assessment.", http.StatusInternalServerError)
		return
	}
	a.mu.Lock()
	language := a.profile.languageName(r.PostFormValue("language"))
	if language == "" || language != a.profile.activeLanguage() {
		a.mu.Unlock()
		http.Redirect(w, r, "/#learning-context", http.StatusSeeOther)
		return
	}
	if err := a.changeLanguage(language); err != nil {
		a.mu.Unlock()
		log.Print(err)
		http.Error(w, "Could not save the selected language.", http.StatusInternalServerError)
		return
	}
	next := quiz{ID: hex.EncodeToString(id[:]), Language: language, TopicSet: a.topicSets[language]}
	if language == "SQL" {
		next.SQLSeed = mathrand.Uint64()
	}
	if !a.prepareCustomQuestion(w, r, next) {
		return
	}
	a.showQuestion(next)
	a.mu.Unlock()
	http.Redirect(w, r, "/#question", http.StatusSeeOther)
}

type questionSlot struct {
	language string
	stage    int
}

// The caller holds the mutex. A false result writes the response and releases it.
func (a *app) prepareCustomQuestion(w http.ResponseWriter, r *http.Request, next quiz) bool {
	if supportedLanguage(next.Language) {
		return true
	}
	slot := questionSlot{next.Language, next.Stage}
	recent := append([]string(nil), a.recent[next.Language]...)
	if ready, ok := a.readyQuestions[slot]; ok {
		fresh := true
		for _, previous := range recent {
			fresh = fresh && goalWords(previous) != goalWords(ready.Prompt)
		}
		if fresh {
			return true
		}
	}
	previous := a.quiz
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 16*time.Second)
	defer cancel()
	question, err := generateQuestion(ctx, next, recent)
	a.mu.Lock()
	if a.quiz != previous || a.profile.activeLanguage() != next.Language {
		a.mu.Unlock()
		http.Redirect(w, r, "/#assessment", http.StatusSeeOther)
		return false
	}
	if err != nil {
		a.mu.Unlock()
		a.render(w, r, "A checked AI question for "+next.Language+" is unavailable. Try again shortly or select another language for the assessment.")
		return false
	}
	if a.readyQuestions == nil {
		a.readyQuestions = make(map[questionSlot]quizQuestion)
	}
	a.readyQuestions[slot] = question
	return true
}

// showQuestion requires the app mutex.
func (a *app) showQuestion(next quiz) {
	if next.Language == "SQL" {
		next.Stage = sqlStages[next.Answered]
		task := sqlTask(next.Answered, next.SQLSeed)
		next.Current = quizQuestion{Prompt: task.Prompt, SQL: &task}
		a.quiz = &next
		return
	}
	slot := questionSlot{next.Language, next.Stage}
	recent := a.recent[next.Language]
	question, usable := a.readyQuestions[slot]
	delete(a.readyQuestions, slot)
	for _, previous := range recent {
		if usable && goalWords(previous) == goalWords(question.Prompt) {
			usable = false
			break
		}
	}
	if next.Language == "Golang" && (next.Stage == intermediateQuestion || next.Stage == advancedQuestion || !usable) {
		question = goPlacementQuestion(next, recent)
	} else if !usable {
		question = practiceQuestion(next.Language, next.Stage, recent)
	}
	next.Current = question
	a.quiz = &next
	recent = append(recent, question.Prompt)
	if len(recent) > 9 {
		recent = recent[len(recent)-9:]
	}
	if a.recent == nil {
		a.recent = make(map[string][]string)
	}
	a.recent[next.Language] = recent
	if next.Answered == 0 {
		if a.topicSets == nil {
			a.topicSets = make(map[string]int)
		}
		a.topicSets[next.Language] = (next.TopicSet + 1) % len(quizTopics[next.Language])
	}
	if next.Number() < assessmentLength {
		a.warmQuestions(next, next.Stage)
		if next.Number()%2 == 0 {
			switch next.Stage {
			case basicQuestion, confirmBasicQuestion:
				a.warmQuestions(next, intermediateQuestion)
			case intermediateQuestion:
				a.warmQuestions(next, advancedQuestion)
			}
		}
	}
}

// warmQuestions requires the app mutex and never waits for the model.
func (a *app) warmQuestions(base quiz, stages ...int) {
	if base.Language == "SQL" || os.Getenv("SKILLBRIDGE_LLM_URL") == "" || os.Getenv("SKILLBRIDGE_LLM_MODEL") == "" {
		return
	}
	if a.readyQuestions == nil {
		a.readyQuestions = make(map[questionSlot]quizQuestion)
	}
	if a.warmingQuestions == nil {
		a.warmingQuestions = make(map[questionSlot]bool)
	}
	var pending []int
	for _, stage := range stages {
		if base.Language == "Golang" && (stage == intermediateQuestion || stage == advancedQuestion) {
			continue
		}
		slot := questionSlot{base.Language, stage}
		if _, ready := a.readyQuestions[slot]; ready || a.warmingQuestions[slot] {
			continue
		}
		a.warmingQuestions[slot] = true
		pending = append(pending, stage)
	}
	if len(pending) == 0 {
		return
	}
	go func() {
		for _, stage := range pending {
			slot := questionSlot{base.Language, stage}
			a.warmModelMu.Lock()
			a.mu.Lock()
			recent := append([]string(nil), a.recent[base.Language]...)
			a.mu.Unlock()
			base.Stage = stage
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			question, err := generateQuestion(ctx, base, recent)
			cancel()
			a.warmModelMu.Unlock()
			a.mu.Lock()
			if err == nil {
				a.readyQuestions[slot] = question
			}
			delete(a.warmingQuestions, slot)
			a.mu.Unlock()
		}
	}()
}
func (a *app) gradeQuiz(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	a.mu.Lock()
	quiz := a.quiz
	if quiz == nil || quiz.ID != r.FormValue("quiz") || strconv.Itoa(quiz.Number()) != r.FormValue("question") {
		a.mu.Unlock()
		http.Redirect(w, r, "/#assessment", http.StatusSeeOther)
		return
	}
	question := quiz.Current
	answer := r.PostFormValue("answer")
	if question.WrittenAnswer != "" {
		answer = r.PostFormValue("written_answer")
	}
	var correct bool
	var err error
	if question.SQL != nil {
		a.mu.Unlock()
		correct = question.SQL.grade(r.Context(), r.PostFormValue("sql_answer"))
		a.mu.Lock()
		if a.quiz != quiz {
			a.mu.Unlock()
			http.Redirect(w, r, "/#assessment", http.StatusSeeOther)
			return
		}
	} else {
		correct, err = question.grade(answer)
	}
	if err != nil {
		a.mu.Unlock()
		http.Error(w, "Select an answer before continuing.", http.StatusBadRequest)
		return
	}
	next := *quiz
	result, finished := next.answer(correct)
	if !finished {
		if !a.prepareCustomQuestion(w, r, next) {
			return
		}
		a.showQuestion(next)
		a.mu.Unlock()
		http.Redirect(w, r, "/#question", http.StatusSeeOther)
		return
	}
	defer a.mu.Unlock()
	profile := a.profile
	profile.Assessments = make(map[string]assessmentResult, len(a.profile.Assessments)+1)
	for language, result := range a.profile.Assessments {
		profile.Assessments[language] = result
	}
	profile.Assessments[key(quiz.Language)] = result
	profile.Skills = assessedSkills(profile.Assessments)
	if profile.LevelTargets[key(quiz.Language)] == "" {
		profile = profile.withLevelTarget(quiz.Language, profile.levelGoal(quiz.Language).Target)
	}
	if a.save(w, r, profile) {
		a.quiz = nil
		a.warmQuestions(*quiz, basicQuestion)
	}
}

func assessedSkills(results map[string]assessmentResult) map[string]string {
	skills := make(map[string]string, len(results))
	for language, result := range results {
		if result.Version == assessmentVersionFor(language) {
			skills[language] = result.Level
		}
	}
	return skills
}
