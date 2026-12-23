package main

import (
	"strings"
)

type change struct{ commit, status, old, name string }

// Git's -z output keeps spaces, tabs and newlines in filenames unambiguous.
func changes(data []byte) []change {
	fields := strings.Split(string(data), "\x00")
	var result []change
	commit := ""
	for i := 0; i < len(fields); i++ {
		status := strings.TrimLeft(fields[i], "\n")
		if strings.HasPrefix(status, "@") {
			commit = status[1:]
			continue
		}
		if status == "" || i+1 >= len(fields) {
			continue
		}
		i++
		old, name := fields[i], fields[i]
		if (status[0] == 'R' || status[0] == 'C') && i+1 < len(fields) {
			i++
			name = fields[i]
		}
		result = append(result, change{commit, status[:1], old, name})
	}
	return result
}

func (r *repository) renameHints(issues []issue, missing map[issue][]string) {
	if r.gitDir == "" {
		return
	}
	var moves map[string]change
	dirs := map[string]string{}
	for i, item := range issues {
		if item.Code != "dead-path" && item.Code != "dead-test-path" {
			continue
		}
		if moves == nil {
			moves = map[string]change{}
			data, _ := git(r.gitDir, "log", "-n", "100", "--first-parent", "--diff-merges=first-parent", "--format=%x00@%H%x00", "--name-status", "-z", "-M", "--no-ext-diff", "--no-textconv", "HEAD", "--")
			for _, ch := range changes(data) {
				if ch.status == "R" && moves[ch.old].name == "" {
					moves[ch.old] = ch
				}
			}
		}
		for _, name := range missing[item] {
			first := moves[name]
			dest := first.name
			for n := 0; n < len(moves) && dest != "" && !r.files[dest]; n++ {
				dest = moves[dest].name
			}
			if r.files[dest] && len(first.commit) >= 7 {
				issues[i].Hint = "moved to " + dest + " in " + first.commit[:7]
				break
			}
			if item.Code == "dead-test-path" && !strings.HasSuffix(name, ".py") {
				if _, ok := dirs[name]; !ok && len(dirs) < 20 {
					dirs[name] = r.movedDirectory(name)
				}
				if dirs[name] != "" {
					issues[i].Hint = dirs[name]
					break
				}
			}
		}
	}
}

// Suggest a directory only when every removed file kept its relative
// name under a single destination that still exists.
func (r *repository) movedDirectory(name string) string {
	prefix := name + "/"
	data, err := git(r.gitDir, "log", "--first-parent", "-1", "--format=%H", "--diff-filter=D", "--no-renames", "HEAD", "--", prefix)
	rev := strings.TrimSpace(string(data))
	if err != nil || len(rev) < 8 {
		return ""
	}
	diff, err := git(r.gitDir, "diff-tree", "-r", "--no-commit-id", "--name-status", "-z", "-M", rev+"^", rev)
	if err != nil {
		return ""
	}
	dest := ""
	for _, ch := range changes(diff) {
		suffix, ok := strings.CutPrefix(ch.old, prefix)
		if !ok {
			continue
		}
		next, ok := strings.CutSuffix(ch.name, "/"+suffix)
		if ch.status != "R" || !ok || dest != "" && dest != next {
			return ""
		}
		dest = next
	}
	if !r.dirs[dest] {
		return ""
	}
	return "moved to " + dest + " in " + rev[:8]
}
