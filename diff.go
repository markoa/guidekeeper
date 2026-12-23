package main

import (
	"fmt"
	"slices"
	"strings"
)

func (c *checker) checkDiff() error {
	dir := c.repo.gitDir
	ref, err := revision(dir, c.diff)
	if err != nil {
		return err
	}
	common, err := git(dir, "merge-base", ref, "HEAD")
	if err != nil {
		return fmt.Errorf("cannot find a merge base with %q (check checkout depth): %w", c.diff, err)
	}
	base := strings.TrimSpace(string(common))
	data, err := git(dir, "diff", "--no-ext-diff", "--no-textconv", "--name-status", "-z", "-M", base, "--")
	if err != nil {
		return err
	}
	renamed := map[string]string{}
	diff := changes(data)
	for _, ch := range diff {
		if ch.status == "R" {
			renamed[ch.old] = ch.name
		}
	}
	if c.review != nil {
		c.delta, err = workingChanges(c.repo, base, diff)
		if err != nil {
			return err
		}
	}

	var previous []issue
	err = snapshot(dir, base, func(r *repository) error {
		before := checker{repo: r, options: options{broad: c.broad}}
		if err := before.check(); err != nil {
			return err
		}
		previous = before.issues
		// Keep recognizing paths like src/app.go if the last file in src moved.
		c.baseDirs = r.dirs
		if c.delta != nil {
			return c.delta.indexChanged(r)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("base %s: %w", base, err)
	}
	if err := c.check(); err != nil {
		return err
	}
	c.issues = newIssues(previous, c.issues, renamed)
	return nil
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
