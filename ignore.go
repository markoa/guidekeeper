package main

import (
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type ignoreRule struct {
	pattern            string
	directory, negated bool
}

func (r *repository) loadIgnores() error {
	var names []string
	for name := range r.files {
		if path.Base(name) == ".gitignore" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		if err := r.loadIgnore(name); err != nil {
			return err
		}
	}
	return nil
}

func (r *repository) loadIgnore(name string) error {
	data, err := r.read(name)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, " \r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		pattern, negated := strings.CutPrefix(line, "!")
		pattern, dir := strings.CutSuffix(pattern, "/")
		if !strings.Contains(pattern, "/") {
			pattern = "**/" + pattern
		}
		pattern = path.Join(path.Dir(name), strings.TrimPrefix(pattern, "/"))
		if doublestar.ValidatePattern(pattern) {
			r.ignores = append(r.ignores, ignoreRule{pattern, dir, negated})
		}
	}
	return nil
}

func (r *repository) ignored(name string, dir bool) bool {
	for name != "." && name != "" && name != "/" {
		for i := len(r.ignores) - 1; i >= 0; i-- {
			rule := r.ignores[i]
			if (dir || !rule.directory) && doublestar.MatchUnvalidated(rule.pattern, name) {
				if !rule.negated {
					return true
				}
				break
			}
		}
		name, dir = path.Dir(name), true
	}
	return false
}
