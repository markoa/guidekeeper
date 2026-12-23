package main

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"
)

var packagesIncluded = regexp.MustCompile("(?i)\\b(?:included|listed|declared) in `?package\\.json`?")
var providedScript = regexp.MustCompile(`(?i)\b(?:provided|included|bundled) (?:[\w-]+ )*script\b`)
var nodeScript = regexp.MustCompile(`^\s*(?:\$ )?node (?:\./)?([\w.-]+\.[cm]?js)(?:\s|$)`)

func (c *checker) example(b, intro block) error {
	if b.kind == treeBlock {
		return c.fileTree(b)
	}
	// The previous paragraph must directly introduce this sample.
	if intro.kind != proseBlock || intro.first == 0 || b.first-intro.first-strings.Count(intro.text, "\n") > 3 || hypothetical.MatchString(intro.text) {
		return nil
	}
	if b.kind == jsonBlock && packagesIncluded.MatchString(intro.text) {
		c.line = intro.first
		return c.includedPackages(b.text)
	}
	if b.kind == shellBlock && providedScript.MatchString(intro.text) {
		for i, line := range strings.Split(b.text, "\n") {
			if m := nodeScript.FindStringSubmatch(line); m != nil && !c.hasScript(m[1]) {
				c.line = b.first + i
				if err := c.checkPath(m[1], "inline"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *checker) includedPackages(sample string) error {
	file := c.repo.manifest(c.doc, "npm")
	if file == "" {
		return nil
	}
	var stated struct{ Dependencies map[string]string }
	if json.Unmarshal([]byte(sample), &stated) != nil || len(stated.Dependencies) == 0 {
		return nil
	}
	deps, err := c.repo.packageDependencies(file)
	if err != nil || deps == nil {
		return err
	}
	for name := range deps {
		delete(stated.Dependencies, name)
	}
	if len(stated.Dependencies) > 0 {
		var missing []string
		for name := range stated.Dependencies {
			missing = append(missing, name)
		}
		slices.Sort(missing)
		c.report("missing-dependency", file+" does not declare "+strings.Join(missing, ", "))
	}
	return nil
}

var treeEntry = regexp.MustCompile(`^((?:│   |    )*)[├└]── ([\w.-]+)(/?)\s*$`)

// Only check a tree rooted at the document with a real manifest and
// corroborating entries. Skip unrecognized layouts and missing subtrees.
func (c *checker) fileTree(b block) error {
	lines := strings.Split(b.text, "\n")
	if strings.TrimSpace(lines[0]) != "." {
		return nil
	}
	root := path.Dir(c.doc)
	stack := []string{root}
	matches := 0
	manifest := false
	type entry struct {
		line int
		file string
	}
	var missing []entry
	for i, line := range lines[1:] {
		m := treeEntry.FindStringSubmatch(line)
		if m == nil || m[2] == "." || m[2] == ".." {
			return nil
		}
		depth := len([]rune(m[1])) / 4
		if depth >= len(stack) {
			return nil
		}
		stack = stack[:depth+1]
		file := path.Join(stack[depth], m[2])
		if m[3] == "/" {
			stack = append(stack, file)
		}
		if c.repo.files[file] || c.repo.dirs[file] {
			matches++
			if depth == 0 && (m[2] == "package.json" || m[2] == "go.mod" || m[2] == "pyproject.toml" || m[2] == "Cargo.toml") {
				manifest = true
			}
		} else if m[3] == "" && c.repo.dirs[path.Dir(file)] && localFile(file) {
			missing = append(missing, entry{b.first + i + 1, file})
		}
	}
	if manifest && matches >= 3 && matches*2 > len(lines)-1 {
		for _, e := range missing {
			if !c.repo.ignored(e.file, false) {
				c.line = e.line
				c.report("dead-path", e.file+" does not exist")
				c.missing[c.issues[len(c.issues)-1]] = []string{e.file}
			}
		}
	}
	return nil
}

func (r *repository) packageDependencies(file string) (map[string]bool, error) {
	data, err := r.read(file)
	if err != nil {
		return nil, err
	}
	var actual map[string]json.RawMessage
	if json.Unmarshal(data, &actual) != nil || actual == nil {
		return nil, nil
	}
	names := map[string]bool{}
	for _, key := range []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"} {
		if raw := actual[key]; raw != nil {
			var deps map[string]string
			if json.Unmarshal(raw, &deps) != nil {
				return nil, nil
			}
			for name := range deps {
				names[name] = true
			}
		}
	}
	return names, nil
}
