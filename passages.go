package main

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Track changed files and declarations for optional semantic review.
type changeSet struct {
	base      string
	files     map[string]bool
	untracked map[string]bool
	symbols   map[string][]string
}

func workingChanges(r *repository, base string, diff []change) (*changeSet, error) {
	set := &changeSet{base: base, files: map[string]bool{}, untracked: map[string]bool{}, symbols: map[string][]string{}}
	for _, ch := range diff {
		set.files[ch.name] = true
		if ch.status == "R" {
			set.files[ch.old] = true
		}
	}
	others, err := git(r.gitDir, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	for name := range strings.SplitSeq(string(others), "\x00") {
		if r.files[name] {
			set.untracked[name] = true
			set.files[name] = true
		}
	}
	return set, set.indexChanged(r)
}

// Include both sides of a rename or deletion when resolving an old name.
func (s *changeSet) indexChanged(r *repository) error {
	for file := range s.files {
		if !r.files[file] || grammars[path.Ext(file)] == nil {
			continue
		}
		data, err := r.read(file)
		if err != nil {
			return err
		}
		for name := range symbols(file, data, false) {
			s.symbols[name] = append(s.symbols[name], file)
		}
	}
	return nil
}

type passage struct {
	block
	paths []string
}

func (c *checker) linkChanges(options []string, glob bool) {
	if c.delta == nil {
		return
	}
	for _, name := range options {
		for file := range c.delta.files {
			match := file == name || strings.HasPrefix(file, name+"/")
			if glob {
				match, _ = doublestar.Match(name, file)
			}
			if match {
				c.linked[file] = true
			}
		}
	}
}

func (c *checker) checkBlock(b block) error {
	if c.delta != nil {
		c.linked = map[string]bool{}
	}
	for i, line := range strings.Split(b.text, "\n") {
		c.line = b.first + i
		if err := c.checkLine(line, b.shell); err != nil {
			return err
		}
	}
	if c.delta == nil {
		return nil
	}
	delete(c.linked, c.doc)
	if !b.shell && len(c.linked) > 0 {
		c.selected = append(c.selected, passage{b, slices.Sorted(maps.Keys(c.linked))})
	}
	return nil
}
