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
	ID, Name, Task string
	Minutes        int
	Done           bool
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
		task := fmt.Sprintf("Build a small example using %s for your goal. Write down how you verified the result.", name)
		minutes := 40
		switch id {
		case "golang":
			task = "Read CSV rows into Go structs. Return a descriptive error for a missing field, with its line number."
		case "api":
			task = "Define the request and response, including how a successful import and an invalid row are represented."
		case "rest api":
			task = "Expose POST /validate and return a JSON summary of valid rows and errors."
		case "qa":
			task = "List acceptance cases for a valid file, an empty file and malformed rows."
		case "automation testing":
			task = "Turn the acceptance cases into table-driven tests and verify that one deliberate regression fails."
		}
		if level == "beginner" {
			minutes = 25
		} else if level == "intermediate" {
			minutes = 15
			task = fmt.Sprintf("Build a small %s example for your goal and test one edge case.", name)
		}
		steps = append(steps, Step{id, name, task, minutes, profile.Done[id]})
	}
	for _, name := range profile.Required {
		add(name)
	}
	return steps
}
