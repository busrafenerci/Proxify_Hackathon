package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed skills.json
var skillsJSON []byte

//go:embed index.html
var indexHTML string

const profileFile = "profile.json"

var experienceOptions = []string{
	"No hands-on experience yet",
	"Coursework or guided practice",
	"Personal or open-source projects",
	"Professional projects",
}

type app struct {
	graph            Graph
	page             *template.Template
	mu               sync.Mutex
	profile          Profile
	quiz             *quiz
	recent           map[string][]string
	topicSets        map[string]int
	warmModelMu      sync.Mutex
	readyQuestions   map[questionSlot]quizQuestion
	warmingQuestions map[questionSlot]bool
}

func main() {
	var skills []Skill
	if err := json.Unmarshal(skillsJSON, &skills); err != nil {
		log.Fatal(err)
	}
	a := app{graph: newGraph(skills), page: template.Must(template.New("index").Parse(indexHTML))}
	a.profile = Profile{
		Goal:     starterGoal,
		Required: []string{"Golang", "REST API", "Automation Testing"},
		Done:     make(map[string]bool),
	}
	data, err := os.ReadFile(profileFile)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &a.profile); err != nil {
			log.Fatal(err)
		}
	case !errors.Is(err, os.ErrNotExist):
		log.Fatal(err)
	}
	if a.profile.Done == nil {
		a.profile.Done = make(map[string]bool)
	}
	a.profile.Skills = assessedSkills(a.profile.Assessments)
	a.mu.Lock()
	a.warmQuestions(quiz{Language: a.profile.activeLanguage()}, basicQuestion)
	a.mu.Unlock()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.show)
	mux.HandleFunc("POST /profile", a.update)
	mux.HandleFunc("POST /profile/cv", a.importCV)
	mux.HandleFunc("POST /profile/language", a.switchLanguage)
	mux.HandleFunc("POST /profile/language/custom", a.addLanguage)
	mux.HandleFunc("POST /project/suggest", a.reviewProject)
	mux.HandleFunc("POST /project/apply", a.applyProject)
	mux.HandleFunc("POST /profile/schedule", a.updateSchedule)
	mux.HandleFunc("POST /profile/level-goal", a.updateLevelGoal)
	mux.HandleFunc("POST /complete", a.complete)
	mux.HandleFunc("POST /coach", a.show)
	mux.HandleFunc("POST /assessment/start", a.startQuiz)
	mux.HandleFunc("POST /assessment/grade", a.gradeQuiz)
	address := os.Getenv("SKILLBRIDGE_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("SkillBridge is running at http://%s", address)
	log.Fatal(server.ListenAndServe())
}

func (a *app) show(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "")
}

func (a *app) render(w http.ResponseWriter, r *http.Request, assessmentStatus string) {
	a.renderPage(w, r, assessmentStatus, nil)
}

func (a *app) renderPage(w http.ResponseWriter, r *http.Request, assessmentStatus string, project *projectReview) {
	a.mu.Lock()
	profile := a.profile
	activeQuiz := a.quiz
	steps := a.graph.plan(profile)
	a.mu.Unlock()
	language := profile.activeLanguage()
	description := profile.Goal
	if project != nil {
		description = project.Description
	} else if description == starterGoalFor(language) {
		description = ""
	}
	targets := a.graph.targetOptions(append(append([]string(nil), profile.Required...), profile.CustomLanguages...))
	for i := range targets {
		targets[i].Selected = hasTarget(profile.Required, targets[i].Name)
	}
	targets = slices.DeleteFunc(targets, func(option targetOption) bool { return key(option.Name) == key(language) })
	view := struct {
		Profile                            Profile
		Status, AssessmentStatus, CVStatus string
		Language, ProjectDescription       string
		Results, Languages, PathLanguages  []string
		ExperienceOptions                  []string
		Schedule                           roadmapSchedule
		TargetOptions                      []targetOption
		Quiz                               *quiz
		Advice                             *CoachAdvice
		Project                            *projectReview
		Steps                              []Step
		Next                               *Step
		Completed, TargetCount             int
		UpdatedLevel                       string
		QuestionCount                      int
		LevelGoal                          learningLevelGoal
		LevelOptions                       []string
		ScheduleUpdated                    bool
	}{Profile: profile, Steps: steps,
		Quiz: activeQuiz, Language: language, Languages: profile.languages(), AssessmentStatus: assessmentStatus,
		TargetOptions: targets, PathLanguages: roadmapLanguages(profile, steps), Project: project, ProjectDescription: description,
		ExperienceOptions: experienceOptions, Schedule: planSchedule(profile.Schedule, steps, time.Now()),
		QuestionCount: assessmentLength, LevelGoal: profile.levelGoal(language), LevelOptions: placementLevels[1:],
		ScheduleUpdated: r.URL.Query().Get("schedule") == "updated"}
	for _, option := range targets {
		if option.Selected {
			view.TargetCount++
		}
	}
	if r.URL.Path == "/profile/cv" {
		view.CVStatus, view.AssessmentStatus = view.AssessmentStatus, ""
	}
	if r.URL.Query().Get("assessment") == "updated" {
		view.UpdatedLevel = profile.Skills[key(language)]
	}
	for name, result := range profile.Assessments {
		if skill, ok := a.graph.byName[name]; ok {
			name = skill.Name
		} else if language := profile.languageName(name); language != "" {
			name = language
		}
		if !usableAssessment(name, result) {
			view.Results = append(view.Results, name+" · Retake the updated assessment")
			continue
		}
		answered := result.Answered
		if answered == 0 {
			answered = 3
		}
		view.Results = append(view.Results, fmt.Sprintf("%s · %s · %d/%d", name, result.Level, result.Score, answered))
	}
	sort.Strings(view.Results)
	for i := range steps {
		if steps[i].Done {
			view.Completed++
			continue
		}
		if view.Next == nil {
			view.Next = &steps[i]
		}
	}
	if r.URL.Path == "/coach" && r.Method == http.MethodPost && view.Next != nil {
		advice, err := coach(r.Context(), profile, *view.Next)
		if err != nil {
			view.Status = "The coach is unavailable. You can continue with the standard exercise."
		} else {
			if skill, ok := a.graph.byName[advice.Skill]; ok {
				advice.Skill = skill.Name
			}
			view.Advice = advice
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := a.page.Execute(w, view); err != nil {
		log.Print(err)
	}
}

func readForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form.", http.StatusBadRequest)
		return false
	}
	return true
}

func (a *app) update(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	goal := strings.TrimSpace(r.PostFormValue("goal"))
	if r.PostForm.Has("goal") && goal == "" {
		http.Error(w, "Enter a learning goal.", http.StatusBadRequest)
		return
	}
	experience := r.PostFormValue("experience")
	if experience != "" && !slices.Contains(experienceOptions, experience) {
		http.Error(w, "Select an experience option from the list.", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	profile := a.profile
	if r.PostForm.Has("targets_present") {
		requested := append([]string{profile.activeLanguage()}, r.PostForm["target"]...)
		if r.PostFormValue("action") == "suggest" {
			requested = append(requested, a.graph.suggest(goal)...)
		}
		knownTargets := append(append([]string{profile.activeLanguage()}, profile.Required...), profile.CustomLanguages...)
		profile.Required = a.graph.selectedTargets(requested, knownTargets)
	} else if goal != "" && profile.Goal != goal {
		profile.Required = a.graph.suggest(goal)
	}
	if goal != "" {
		profile.Goal = goal
	}
	if r.PostForm.Has("experience") {
		profile.Experience = experience
	}
	if !hasTarget(profile.Required, profile.Language) {
		profile.Language = ""
	}
	if a.save(w, r, profile) && a.quiz != nil && a.quiz.Language != profile.activeLanguage() {
		a.quiz = nil
	}
}

func hasTarget(targets []string, name string) bool {
	for _, target := range targets {
		if key(target) == key(name) {
			return true
		}
	}
	return false
}

// changeLanguage requires the app mutex.
func (a *app) changeLanguage(language string) error {
	if a.profile.activeLanguage() == language && hasTarget(a.profile.Required, language) {
		return nil
	}
	profile := a.profile.withLanguage(language)
	if err := persist(profile); err != nil {
		return err
	}
	a.profile = profile
	if a.quiz != nil && a.quiz.Language != language {
		a.quiz = nil
	}
	return nil
}

func (a *app) switchLanguage(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	a.mu.Lock()
	language := a.profile.languageName(r.PostFormValue("language"))
	if language == "" {
		a.mu.Unlock()
		http.Error(w, "Select a supported language.", http.StatusBadRequest)
		return
	}
	err := a.changeLanguage(language)
	if err == nil {
		a.warmQuestions(quiz{Language: language, TopicSet: a.topicSets[language]}, basicQuestion)
	}
	a.mu.Unlock()
	if err != nil {
		log.Print(err)
		http.Error(w, "Could not save the selected language.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/#learning-context", http.StatusSeeOther)
}

func (a *app) addLanguage(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	profile, name := a.graph.registerLanguage(a.profile, r.PostFormValue("language"))
	if name == "" {
		http.Error(w, "Enter a language name up to 28 characters. You can add up to 20 custom languages.", http.StatusBadRequest)
		return
	}
	if a.save(w, r, profile.withLanguage(name)) {
		if a.quiz != nil && a.quiz.Language != name {
			a.quiz = nil
		}
		a.warmQuestions(quiz{Language: name, TopicSet: a.topicSets[name]}, basicQuestion)
	}
}

func (a *app) complete(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	id := r.PostFormValue("id")
	undo := r.PostFormValue("completed") == "false"
	for _, step := range a.graph.plan(a.profile) {
		if step.Done != undo {
			continue
		}
		if step.ProgressKey != id {
			if undo {
				continue
			}
			break
		}
		profile := a.profile
		profile.Done = make(map[string]bool, len(a.profile.Done)+1)
		for key, done := range a.profile.Done {
			profile.Done[key] = done
		}
		if undo {
			delete(profile.Done, id)
		} else {
			profile.Done[id] = true
		}
		a.save(w, r, profile)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) updateLevelGoal(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	level := r.PostFormValue("level")
	if !slices.Contains(placementLevels[1:], level) {
		http.Error(w, "Select a target level from the list.", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	language := a.profile.activeLanguage()
	if r.PostFormValue("language") != language {
		http.Redirect(w, r, "/#path-title", http.StatusSeeOther)
		return
	}
	a.save(w, r, a.profile.withLevelTarget(language, level))
}

func (a *app) save(w http.ResponseWriter, r *http.Request, profile Profile) bool {
	if err := persist(profile); err != nil {
		log.Print(err)
		http.Error(w, "Could not save the profile.", http.StatusInternalServerError)
		return false
	}
	a.profile = profile
	target := "/"
	if r.URL.Path == "/complete" {
		target = "/#current-step"
		if !slices.ContainsFunc(a.graph.plan(profile), func(step Step) bool { return !step.Done }) {
			target = "/#path-complete"
		}
	} else if r.URL.Path == "/profile/schedule" {
		target = "/?schedule=updated#study-schedule"
	} else if r.URL.Path == "/profile/level-goal" {
		target = "/#path-title"
	} else if r.URL.Path == "/profile/language/custom" {
		target = "/#learning-context"
	} else if r.URL.Path == "/project/apply" {
		target = "/#path-title"
	} else if r.URL.Path == "/assessment/grade" {
		target = "/?assessment=updated#path-title"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
	return true
}

func persist(profile Profile) error {
	file, err := os.CreateTemp(".", ".skillbridge-profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := json.NewEncoder(file).Encode(profile); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), profileFile)
}
