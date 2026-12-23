package main

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type workflowInput struct {
	Type    string
	Options []string
}
type workflow struct {
	Jobs map[string]struct{ Name string }
	On   yaml.Node
}

var pinnedVariable = regexp.MustCompile("(?i:pinned as) `([A-Z][A-Z_0-9]+)` in \\[[^]]*\\]\\((\\.github/workflows/[\\w.-]+\\.ya?ml)\\)")
var choiceInput = regexp.MustCompile("`([\\w-]+)` choice input \\((`[\\w.-]+`(?: *\\| *`[\\w.-]+`)+)\\)")
var jobReference = regexp.MustCompile("`([\\w-]+)` job\\b")

// Pin claims can span a soft line break. Check only the linked workflow
// and point at the line containing the identifier.
func (c *checker) workflowPin(b block) error {
	if !strings.Contains(b.text, ".github/workflows/") {
		return nil
	}
	for _, match := range pinnedVariable.FindAllStringSubmatchIndex(b.text, -1) {
		key, file := b.text[match[2]:match[3]], b.text[match[4]:match[5]]
		if !c.repo.files[file] {
			continue
		}
		data, err := c.repo.read(file)
		if err != nil {
			return err
		}
		if data != nil && !bytes.Contains(data, []byte(key)) {
			c.line = b.first + strings.Count(b.text[:match[2]], "\n")
			c.report("dead-workflow-name", key+" is not present in "+file)
		}
	}
	return nil
}

// Check an input only when one workflow declares it. A job may be
// named by its display name or by its identifier.
func (c *checker) workflowClaims(line string, b block) error {
	if !c.repo.dirs[".github/workflows"] || !strings.Contains(line, "`") {
		return nil
	}
	choice := choiceInput.FindStringSubmatch(line)
	job := jobReference.FindStringSubmatch(line)
	if job != nil {
		context := strings.ToLower(b.section + " " + b.text)
		if !strings.Contains(context, "workflow") && !strings.Contains(context, "github actions") && !strings.Contains(context, "choice input") {
			job = nil
		}
	}
	if choice == nil && job == nil {
		return nil
	}
	var options []string
	var file string
	jobFound, hasJobs := false, false
	for name := range c.repo.files {
		if path.Dir(name) != ".github/workflows" || (path.Ext(name) != ".yml" && path.Ext(name) != ".yaml") {
			continue
		}
		data, err := c.repo.read(name)
		if err != nil {
			return err
		}
		var w workflow
		if yaml.Unmarshal(data, &w) != nil || len(w.Jobs) == 0 {
			return nil
		}
		hasJobs = true
		if job != nil {
			for id, j := range w.Jobs {
				if id == job[1] || j.Name == job[1] {
					jobFound = true
				}
			}
		}
		if choice != nil && w.On.Kind == yaml.MappingNode {
			var triggers struct {
				Dispatch struct{ Inputs map[string]workflowInput } `yaml:"workflow_dispatch"`
			}
			if w.On.Decode(&triggers) != nil {
				return nil
			}
			if input, ok := triggers.Dispatch.Inputs[choice[1]]; ok {
				if file != "" || input.Type != "choice" {
					return nil
				}
				options, file = input.Options, name
			}
		}
	}
	if job != nil && hasJobs && !jobFound {
		c.report("dead-job", job[1]+" is not a job in .github/workflows")
	}
	if choice != nil && len(options) > 0 {
		listed := strings.Fields(strings.NewReplacer("`", "", "|", " ").Replace(choice[2]))
		for _, opt := range options {
			if !slices.Contains(listed, opt) {
				c.report("workflow-choices", choice[1]+" also accepts "+opt+" in "+file)
				break
			}
		}
	}
	return nil
}
