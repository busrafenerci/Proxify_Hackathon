package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type Skill struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Parent int    `json:"parent_id"`
}

type Graph struct {
	byName map[string]Skill
	byID   map[int]Skill
}

type Profile struct {
	Skills          map[string]string
	Assessments     map[string]assessmentResult
	Experience      string
	CVSkills        []string
	Goal            string
	Language        string
	CustomLanguages []string
	LevelTargets    map[string]string
	Schedule        studySchedule
	Required        []string
	Done            map[string]bool
}

var placementLevels = []string{"foundations", "beginner", "intermediate", "advanced"}

type learningLevelGoal struct {
	Current, Target string
	Milestones      []string
	Reached         bool
}

func (p Profile) levelGoal(language string) learningLevelGoal {
	current := p.Skills[key(language)]
	currentIndex := slices.Index(placementLevels, current)
	targetIndex := slices.Index(placementLevels, p.LevelTargets[key(language)])
	if targetIndex < 1 {
		targetIndex = min(max(currentIndex+1, 1), len(placementLevels)-1)
	}
	goal := learningLevelGoal{Current: current, Target: placementLevels[targetIndex], Reached: currentIndex >= targetIndex}
	if !goal.Reached {
		goal.Milestones = placementLevels[max(currentIndex+1, 1) : targetIndex+1]
	}
	return goal
}

func (p Profile) withLevelTarget(language, level string) Profile {
	p.LevelTargets = maps.Clone(p.LevelTargets)
	if p.LevelTargets == nil {
		p.LevelTargets = make(map[string]string)
	}
	p.LevelTargets[key(language)] = level
	return p
}

const starterGoal = "Build a Go service that validates CSV data and reports invalid rows."

func starterGoalFor(language string) string {
	switch language {
	case "Golang":
		return starterGoal
	case "SQL":
		return "Use SQL to validate imported data and report invalid rows."
	default:
		return "Build a " + language + " service that validates CSV data and reports invalid rows."
	}
}

func (p Profile) activeLanguage() string {
	if name := p.languageName(p.Language); name != "" {
		return name
	}
	for _, target := range p.Required {
		if name := p.languageName(target); name != "" {
			return name
		}
	}
	return "Golang"
}

var languagePattern = regexp.MustCompile(`^[\p{L}][\p{L}\p{N} +.#-]{0,27}$`)

func (p Profile) languages() []string {
	return append(append([]string(nil), assessmentLanguages...), p.CustomLanguages...)
}

func (p Profile) languageName(name string) string {
	if key(name) == "go" {
		return "Golang"
	}
	for _, language := range p.languages() {
		if key(language) == key(name) {
			return language
		}
	}
	return ""
}

func (g Graph) registerLanguage(p Profile, name string) (Profile, string) {
	name = strings.Join(strings.Fields(name), " ")
	if existing := p.languageName(name); existing != "" {
		return p, existing
	}
	if !languagePattern.MatchString(name) || len(p.CustomLanguages) >= 20 {
		return p, ""
	}
	if skill, ok := g.byName[key(name)]; ok {
		name = skill.Name
	}
	p.CustomLanguages = append(append([]string(nil), p.CustomLanguages...), name)
	return p, name
}

func roadmapLanguages(profile Profile, steps []Step) []string {
	var languages []string
	seen := make(map[string]bool)
	add := func(name string) {
		id := key(name)
		isLanguage := profile.languageName(name) != ""
		switch id {
		case "golang", "java", "javascript", "kotlin", "python", "sql", "typescript", "php", "c#", "c++", "dart", "bash":
			isLanguage = true
		}
		if isLanguage && !seen[id] {
			languages = append(languages, name)
			seen[id] = true
		}
	}
	primary := profile.activeLanguage()
	if hasTarget(profile.Required, primary) {
		add(primary)
	}
	for _, target := range profile.Required {
		add(target)
	}
	for _, step := range steps {
		add(step.Name)
	}
	return languages
}

func (p Profile) withLanguage(language string) Profile {
	previous := p.activeLanguage()
	targets := []string{language}
	for _, target := range p.Required {
		if key(target) != key(previous) && key(target) != key(language) {
			targets = append(targets, target)
		}
	}
	if p.Goal == starterGoalFor(previous) {
		p.Goal = starterGoalFor(language)
	}
	p.Language = language
	p.Required = targets
	return p
}

type Step struct {
	ID, Name           string
	Level, ProgressKey string
	Tasks              []string
	PrerequisiteFor    []string
	Minutes            int
	Done               bool
}

type targetOption struct {
	Name     string
	Selected bool
}

func (g Graph) targetOptions(selected []string) []targetOption {
	options := make([]targetOption, 0, len(g.byName)+len(selected))
	seen := make(map[string]bool)
	for _, name := range selected {
		id := key(name)
		if id == "" || seen[id] {
			continue
		}
		if skill, ok := g.byName[id]; ok {
			name = skill.Name
		}
		options = append(options, targetOption{name, true})
		seen[id] = true
	}
	var available []string
	for id, skill := range g.byName {
		if !seen[id] {
			available = append(available, skill.Name)
		}
	}
	sort.Strings(available)
	for _, name := range available {
		options = append(options, targetOption{name, false})
	}
	return options
}

func (g Graph) selectedTargets(requested, previous []string) []string {
	known := make(map[string]string, len(g.byName)+len(previous))
	for _, option := range g.targetOptions(previous) {
		known[key(option.Name)] = option.Name
	}
	seen := make(map[string]bool)
	var targets []string
	for _, item := range requested {
		id := key(item)
		if name, ok := known[id]; ok && !seen[id] {
			targets = append(targets, name)
			seen[id] = true
		}
	}
	return targets
}

func key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func newGraph(skills []Skill) Graph {
	graph := Graph{make(map[string]Skill), make(map[int]Skill)}
	for _, skill := range skills {
		graph.byName[key(skill.Name)] = skill
		graph.byID[skill.ID] = skill
	}
	return graph
}

var goalToken = regexp.MustCompile(`[\p{L}\p{N}+#.]+`)

func goalWords(text string) string {
	return " " + strings.Join(goalToken.FindAllString(strings.ToLower(text), -1), " ") + " "
}

func (g Graph) suggest(goal string) []string {
	words := goalWords(goal)
	var names []string
	goProject := strings.Contains(words, " in go ") || strings.Contains(words, " with go ") ||
		strings.Contains(words, " go service ") || strings.Contains(words, " go api ")
	for _, skill := range g.byID {
		if strings.Contains(words, goalWords(skill.Name)) ||
			(skill.Name == "Golang" && goProject) {
			names = append(names, skill.Name)
		}
	}
	sort.Strings(names)
	return names
}

func (g Graph) plan(profile Profile) []Step {
	var steps []Step
	seen := make(map[string]bool)
	positions := make(map[string]int)
	var add func(string)
	add = func(name string) {
		id := key(name)
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		level := profile.Skills[id]
		isLanguage := profile.languageName(name) != ""
		if level == "advanced" && !isLanguage {
			return
		}
		if skill, found := g.byName[id]; found {
			name = skill.Name
			if parent, found := g.byID[skill.Parent]; found {
				add(parent.Name)
				if index, included := positions[key(parent.Name)]; included {
					steps[index].PrerequisiteFor = append(steps[index].PrerequisiteFor, name)
				}
			}
		}
		tasks := []string{
			fmt.Sprintf("Build a small example using %s for your goal.", name),
			"Write down how you verified the result.",
		}
		minutes := 40
		switch id {
		case "golang":
			tasks = []string{"Read CSV rows into Go structs.", "Report missing fields with the CSV line number."}
		case "python":
			tasks = []string{"Read a small input with Python and normalize each record.", "Test how the validator handles a missing value."}
		case "java":
			tasks = []string{"Represent the input as Java records and validate each record.", "Add a test for an invalid input."}
		case "kotlin":
			tasks = []string{"Model the input with a Kotlin data class and nullable fields.", "Test how the validator handles a missing value."}
		case "javascript":
			tasks = []string{"Parse the input into JavaScript objects and validate their fields.", "Test one successful case and one malformed input."}
		case "typescript":
			tasks = []string{"Define a TypeScript type for valid input.", "Add a runtime check for input with missing or invalid fields."}
		case "sql":
			tasks = []string{"Write a SQL query that finds rows with missing or invalid values.", "Compare the counts of valid and rejected rows."}
		case "api":
			tasks = []string{"Define the request and response.", "Describe how to represent successful imports and invalid rows."}
		case "rest api":
			tasks = []string{"Expose POST /validate.", "Return a JSON summary of valid rows and errors."}
		case "qa":
			tasks = []string{"Describe the expected result for a valid file.", "Add acceptance cases for empty files and malformed rows."}
		case "automation testing":
			tasks = []string{"Turn the acceptance cases into table-driven tests.", "Introduce a deliberate regression and check that a test fails."}
		case "docker":
			tasks = []string{"Package the project in an image using a Dockerfile.", "Run the container and verify that the project still works."}
		}
		if profile.Goal != "" && profile.Goal != starterGoalFor(profile.activeLanguage()) {
			tasks = []string{fmt.Sprintf("Use %s to build one small part of your project.", name), "Try a realistic input and record the expected and actual results."}
		}
		progressKey := id
		if isLanguage && level != "" {
			progressKey = id + "/" + level
		}
		switch level {
		case "foundations":
			tasks = []string{
				fmt.Sprintf("Write a first %s program that reads a small example from your project.", name),
				"Predict its output, then run it and check your prediction.",
			}
		case "beginner":
			minutes = 25
			tasks = []string{
				fmt.Sprintf("Extract one project rule into a small %s function.", name),
				"Add tests for one valid input and one invalid input.",
			}
		case "intermediate":
			minutes = 35
			tasks = []string{
				fmt.Sprintf("Implement one complete project feature in %s and handle its error cases.", name),
				"Write table-driven or parameterized tests for boundary inputs and explain your design choice.",
			}
		case "advanced":
			minutes = 45
			tasks = []string{
				fmt.Sprintf("Measure a bottleneck in the %s project, then refactor it.", name),
				"Compare before-and-after measurements and add a regression test for the chosen trade-off.",
			}
		}
		if id == "golang" {
			switch level {
			case "foundations":
				tasks = []string{"Represent a few project records with a struct and a slice.", "Use a map to find a record and handle a missing key with the comma-ok form."}
			case "beginner":
				tasks = []string{"Write a Go function that validates one project record and returns an error.", "Use go test to check one valid record and one missing field."}
			case "intermediate":
				tasks = []string{"Separate project processing from I/O with a small Go interface.", "Add table-driven tests and check how callers handle wrapped errors with errors.Is."}
			case "advanced":
				tasks = []string{"Build a Go processing pipeline with bounded concurrency and context cancellation.", "Use benchmarks and go test -race to check throughput and shared state."}
			}
		}
		positions[id] = len(steps)
		steps = append(steps, Step{ID: id, Name: name, Level: level, ProgressKey: progressKey, Tasks: tasks, Minutes: minutes, Done: profile.Done[progressKey]})
	}
	for _, name := range profile.Required {
		add(name)
	}
	return steps
}
