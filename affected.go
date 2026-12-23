package main

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Keep the working-tree behavior of Docdrift separate from --diff's
// comparison of committed snapshots.
type changeSet struct {
	base, head string
	files      map[string]bool
	untracked  map[string]bool
	symbols    map[string][]string
}

func changedFiles(base, head string, diff []change) *changeSet {
	set := &changeSet{base: base, head: head, files: map[string]bool{}, untracked: map[string]bool{}, symbols: map[string][]string{}}
	for _, ch := range diff {
		set.files[ch.name] = true
		if ch.status == "R" {
			set.files[ch.old] = true
		}
	}
	return set
}

func workingChanges(r *repository, ref string) (*changeSet, error) {
	if r.gitDir == "" {
		return nil, errors.New("--affected requires a Git repository")
	}
	base, err := revision(r.gitDir, ref)
	if err != nil {
		return nil, err
	}
	data, err := git(r.gitDir, "diff", "--name-status", "-z", "-M", "--no-ext-diff", "--no-textconv", base, "--")
	if err != nil {
		return nil, err
	}
	set := changedFiles(base, "", changes(data))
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
	return set, nil
}

// Include both sides of a rename or deletion when resolving an old name.
func (s *changeSet) indexChanged(r *repository) error {
	index := func(repo *repository) error {
		for file := range s.files {
			if !repo.files[file] || grammars[path.Ext(file)] == nil {
				continue
			}
			data, err := repo.read(file)
			if err != nil {
				return err
			}
			for name := range symbols(file, data, false) {
				s.symbols[name] = append(s.symbols[name], file)
			}
		}
		return nil
	}
	if err := snapshot(r.gitDir, s.base, index); err != nil {
		return err
	}
	return index(r)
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
	start := len(c.issues)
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
	if c.affected != "" && !c.delta.files[c.doc] && len(c.linked) == 0 {
		kept := slices.DeleteFunc(c.issues[start:], func(i issue) bool { return i.Code != "conflict" })
		c.issues = c.issues[:start+len(kept)]
	}
	delete(c.linked, c.doc)
	if !b.shell && len(c.linked) > 0 {
		c.selected = append(c.selected, passage{b, slices.Sorted(maps.Keys(c.linked))})
	}
	return nil
}
