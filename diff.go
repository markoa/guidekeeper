package main

import (
	"fmt"
	"slices"
	"strings"
)

func compare(dir string, opts options) ([]issue, error) {
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("--diff requires Git and a repository: %w", err)
	}
	dir = strings.TrimRight(string(root), "\r\n")
	ref, err := revision(dir, opts.diff)
	if err != nil {
		return nil, err
	}
	head, err := revision(dir, "HEAD")
	if err != nil {
		return nil, err
	}
	common, err := git(dir, "merge-base", ref, head)
	if err != nil {
		return nil, fmt.Errorf("cannot find a merge base with %q (check checkout depth): %w", opts.diff, err)
	}
	base := strings.TrimSpace(string(common))
	data, err := git(dir, "diff", "--no-ext-diff", "--no-textconv", "--name-status", "-z", "-M", base, head, "--")
	if err != nil {
		return nil, err
	}
	renamed := map[string]string{}
	diff := changes(data)
	for _, ch := range diff {
		if ch.status == "R" {
			renamed[ch.old] = ch.name
		}
	}

	var previous []issue
	var baseDirs map[string]bool
	err = snapshot(dir, base, func(r *repository) error {
		c := checker{repo: r, options: opts}
		c.review = nil
		if err := c.check(); err != nil {
			return err
		}
		previous = c.issues
		baseDirs = r.dirs
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("base %s: %w", base, err)
	}
	result := []issue{}
	err = snapshot(dir, head, func(r *repository) error {
		// Removing the last file in a directory must not make a reference
		// like src/app.go look like a package import.
		c := checker{repo: r, options: opts, issues: []issue{}, baseDirs: baseDirs}
		if opts.review != nil {
			c.delta = changedFiles(base, head, diff)
		}
		if err := c.check(); err != nil {
			return err
		}
		c.issues = newIssues(previous, c.issues, renamed)
		c.finishReview()
		result = c.issues
		r.renameHints(result, c.missing)
		return nil
	})
	return result, err
}

// Compare counts so moving a paragraph stays quiet but adding another
// broken reference to the same file still gets reported.
func newIssues(previous, current []issue, renamed map[string]string) []issue {
	key := func(i issue) issue {
		i.Line = 0
		i.Hint = ""
		return i
	}
	counts := map[issue]int{}
	for _, i := range previous {
		if dest, ok := renamed[i.Path]; ok {
			i.Path = dest
		}
		counts[key(i)]++
	}
	return slices.DeleteFunc(current, func(i issue) bool {
		if i.Severity == "advisory" {
			return true
		}
		k := key(i)
		if counts[k] == 0 {
			return false
		}
		counts[k]--
		return true
	})
}
