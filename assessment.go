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

type assessmentResult struct {
	Score, Answered int
	Level           string
	Version         int
}

const (
	basicQuestion = iota
	intermediateQuestion
	advancedQuestion
)

const assessmentLength = 8
const assessmentVersion = 4

func usableAssessment(language string, result assessmentResult) bool {
	if result.Version == assessmentVersion {
		return true
	}
	if key(language) == "sql" {
		return result.Version == 3
	}
	return result.Version == 2
}

var assessmentStages = [assessmentLength]int{basicQuestion, basicQuestion, intermediateQuestion, intermediateQuestion, intermediateQuestion, intermediateQuestion, advancedQuestion, advancedQuestion}

type quiz struct {
	ID, Language                            string
	Current                                 quizQuestion
	TopicSet                                int
	Score, Answered                         int
	FoundationsCorrect, IntermediateCorrect int
	AdvancedCorrect                         int
	SQLSeed                                 uint64
}

func (q quiz) Number() int { return q.Answered + 1 }
func (q quiz) Total() int  { return assessmentLength }

func (q quiz) stage() int {
	return assessmentStages[min(q.Answered, assessmentLength-1)]
}

func (q quiz) StageLabel() string {
	return [3]string{"Foundations", "Intermediate", "Advanced"}[q.stage()]
}

func (q *quiz) answer(correct bool) (assessmentResult, bool) {
	if correct {
		q.Score++
		switch q.stage() {
		case basicQuestion:
			q.FoundationsCorrect++
		case intermediateQuestion:
			q.IntermediateCorrect++
		case advancedQuestion:
			q.AdvancedCorrect++
		}
	}
	q.Answered++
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
	return assessmentResult{Score: q.Score, Answered: q.Answered, Level: level, Version: assessmentVersion}, true
}

type quizQuestion struct {
	Prompt  string `json:"a_question"`
	Options []string
	Correct int
	FromAI  bool
	SQL     bool
}

func (q quizQuestion) grade(formAnswer string) (bool, error) {
	answer, err := strconv.Atoi(formAnswer)
	if err != nil || answer < -1 || answer >= len(q.Options) {
		return false, errors.New("select an answer before continuing")
	}
	return answer == q.Correct, nil
}

func generateQuestion(ctx context.Context, current quiz, recent []string) (quizQuestion, error) {
	text := map[string]string{"type": "string"}
	reference := ""
	if _, ok := languageQuestions[current.Language]; ok {
		item := bankExample(current)
		reference = " Create a different example testing the same concept as this reference. " + item.prompt + " Answer: " + item.choices[0]
	} else if current.Language == "Golang" {
		item := goPlacementExample(current, 7)
		reference = " Create a different example testing the same concept as this reference. " + item.Prompt + " Answer: " + item.Options[item.Correct]
	}
	body, err := modelBody(map[string]any{
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{"name": "placement_question", "strict": true, "schema": map[string]any{
				"type": "object", "additionalProperties": false,
				"required":   []string{"a_question", "b_correct_answer", "c_wrong_answer", "d_wrong_answer", "e_wrong_answer"},
				"properties": map[string]any{"a_question": text, "b_correct_answer": text, "c_wrong_answer": text, "d_wrong_answer": text, "e_wrong_answer": text},
			}},
		},
		"messages": []map[string]string{
			{"role": "system", "content": `Write one short English multiple-choice question about the given programming language and difficulty. Foundations tests basic language syntax or types. Intermediate tests practical behavior of language features such as error handling or mutability. Advanced tests a subtle interaction of two language features such as generics, concurrency, or runtime semantics. Provide one correct choice and three plausible misconceptions. Avoid arithmetic, trivia, and repeating the answer in the prompt.`},
			{"role": "user", "content": fmt.Sprintf("Language: %s. Level: %s. Position: %d of 8. Scenario: %s.%s",
				current.Language, current.StageLabel(), current.Number(), exerciseContexts[mathrand.IntN(len(exerciseContexts))], reference)},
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
		C       string `json:"e_wrong_answer"`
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
	options := []string{strings.TrimSpace(response.Correct), strings.TrimSpace(response.A), strings.TrimSpace(response.B), strings.TrimSpace(response.C)}
	unique := make(map[string]bool)
	for _, option := range options {
		if option == "" || option == "A" || option == "B" || option == "C" || len([]rune(option)) > 180 ||
			strings.HasPrefix(key(option), "option ") || strings.HasSuffix(option, "?") ||
			goalWords(option) == goalWords(prompt) || unique[option] {
			return quizQuestion{}, fmt.Errorf("%w: invalid answer options", errInvalidQuiz)
		}
		unique[option] = true
	}
	question := multipleChoice(prompt, options...)
	question.FromAI = true
	if err := verifyQuestion(ctx, current.Language, current.StageLabel(), question); err != nil {
		return quizQuestion{}, err
	}
	return question, nil
}

func verifyQuestion(ctx context.Context, language, level string, question quizQuestion) error {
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
			{"role": "system", "content": "Copy the only fully correct option into answer. Use INVALID_QUESTION if no option is correct, multiple options are correct, the question is ambiguous, or the difficulty clearly does not fit the requested level."},
			{"role": "user", "content": "Language: " + language + ". Level: " + level + ". Question: " + string(payload)},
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
	index    int
}

// The caller holds the mutex. A false result writes the response and releases it.
func (a *app) prepareCustomQuestion(w http.ResponseWriter, r *http.Request, next quiz) bool {
	if supportedLanguage(next.Language) {
		return true
	}
	slot := questionSlot{next.Language, next.Answered}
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
	slot := questionSlot{next.Language, next.Answered}
	recent := a.recent[next.Language]
	question, prepared := a.readyQuestions[slot]
	delete(a.readyQuestions, slot)
	for _, previous := range recent {
		if prepared && goalWords(previous) == goalWords(question.Prompt) {
			prepared = false
			break
		}
	}
	if supportedLanguage(next.Language) && (!prepared || !mayGenerateQuestion(next.Language, next.Answered)) {
		switch next.Language {
		case "SQL":
			question = sqlTask(next.Answered, next.SQLSeed).question()
		case "Golang":
			question = goPlacementExample(next, mathrand.IntN(30)+2)
		default:
			question = bankQuestion(next)
		}
	}
	if next.Answered == 0 && supportedLanguage(next.Language) {
		if a.topicSets == nil {
			a.topicSets = make(map[string]int)
		}
		a.topicSets[next.Language]++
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
	if next.Number() < assessmentLength {
		a.warmQuestions(next, next.Answered+1)
	}
}

func mayGenerateQuestion(language string, index int) bool {
	return language != "SQL" && (language != "Golang" || index < 2)
}

// warmQuestions requires the app mutex and never waits for the model.
func (a *app) warmQuestions(base quiz, indexes ...int) {
	if os.Getenv("SKILLBRIDGE_LLM_URL") == "" || os.Getenv("SKILLBRIDGE_LLM_MODEL") == "" {
		return
	}
	if a.readyQuestions == nil {
		a.readyQuestions = make(map[questionSlot]quizQuestion)
	}
	if a.warmingQuestions == nil {
		a.warmingQuestions = make(map[questionSlot]bool)
	}
	var pending []int
	for _, index := range indexes {
		if !mayGenerateQuestion(base.Language, index) {
			continue
		}
		slot := questionSlot{base.Language, index}
		if _, ready := a.readyQuestions[slot]; ready || a.warmingQuestions[slot] {
			continue
		}
		a.warmingQuestions[slot] = true
		pending = append(pending, index)
	}
	if len(pending) == 0 {
		return
	}
	go func() {
		for _, index := range pending {
			slot := questionSlot{base.Language, index}
			a.warmModelMu.Lock()
			a.mu.Lock()
			recent := append([]string(nil), a.recent[base.Language]...)
			a.mu.Unlock()
			base.Answered = index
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
	correct, err := quiz.Current.grade(r.PostFormValue("answer"))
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
		if usableAssessment(language, result) {
			skills[language] = result.Level
		}
	}
	return skills
}
