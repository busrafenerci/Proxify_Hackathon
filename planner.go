package main

import (
	"fmt"
	"regexp"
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
	Skills      map[string]string
	Assessments map[string]assessmentResult
	Experience  string
	CVSkills    []string
	Goal        string
	Required    []string
	Done        map[string]bool
}

type Step struct {
	ID, Name string
	Tasks    []string
	Minutes  int
	Done     bool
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
	var add func(string)
	add = func(name string) {
		id := key(name)
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		level := profile.Skills[id]
		if level == "advanced" {
			return
		}
		if skill, found := g.byName[id]; found {
			name = skill.Name
			if parent, found := g.byID[skill.Parent]; found {
				add(parent.Name)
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
		case "api":
			tasks = []string{"Define the request and response.", "Describe how to represent successful imports and invalid rows."}
		case "rest api":
			tasks = []string{"Expose POST /validate.", "Return a JSON summary of valid rows and errors."}
		case "qa":
			tasks = []string{"Describe the expected result for a valid file.", "Add acceptance cases for empty files and malformed rows."}
		case "automation testing":
			tasks = []string{"Turn the acceptance cases into table-driven tests.", "Introduce a deliberate regression and check that a test fails."}
		}
		if level == "beginner" {
			minutes = 25
		} else if level == "intermediate" {
			minutes = 15
			tasks = []string{fmt.Sprintf("Build a small %s example for your goal.", name), "Test one edge case."}
		}
		steps = append(steps, Step{id, name, tasks, minutes, profile.Done[id]})
	}
	for _, name := range profile.Required {
		add(name)
	}
	return steps
}
