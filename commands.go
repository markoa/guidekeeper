package main

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

var manifests = map[string]string{
	"npm": "package.json", "pnpm": "package.json", "yarn": "package.json", "bun": "package.json",
	"make": "Makefile", "just": "justfile", "cargo": "Cargo.toml", "python-script": "pyproject.toml",
}

var commandPattern = regexp.MustCompile(`^(?:(npm|pnpm|yarn|bun)\s+run(?:-script)?|(make|just)|cargo\s+run\s+--bin|(uv)\s+run)\s+([\w][\w.:/-]*)(?:\s|$|[;&|])`)
var pythonExecutable = regexp.MustCompile(`^python(?:3(?:\.\d+)?)?$`)
var requirementName = regexp.MustCompile(`^\s*([A-Za-z0-9][A-Za-z0-9._-]*)(?:\s|\[|[=~<>!;@]|$)`)
var makeTarget = regexp.MustCompile(`^([\w][\w. -]*?)\s*:(?:[^=]|$)`)
var makeInclude = regexp.MustCompile(`(?m)^\s*(?:-?include|sinclude)\s`)
var recipe = regexp.MustCompile(`^([\w][\w.-]*)(?:\s+[^:\n]+)?\s*:`)
var cargoBinary = regexp.MustCompile(`^([^/]+?)(?:\.rs|/main\.rs)$`)

func (r *repository) manifest(doc, runner string) string {
	return r.nearest(doc, manifests[runner])
}
func (r *repository) nearest(doc string, names ...string) string {
	for dir := path.Dir(doc); ; dir = path.Dir(dir) {
		for _, base := range names {
			name := path.Join(dir, base)
			if r.files[name] {
				return name
			}
		}
		if dir == "." {
			return ""
		}
	}
}

func (c *checker) command(value string) error {
	value = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(value), "$ "))
	strict := agentGuide(c.doc)
	if strict {
		for _, target := range pytestTargets(value) {
			if err := c.checkPath(target, "pytest"); err != nil {
				return err
			}
		}
	}
	m := commandPattern.FindStringSubmatch(value)
	if m == nil {
		return nil
	}
	runner, target := m[1], m[4]
	switch {
	case m[2] != "":
		runner = m[2]
	case m[3] != "":
		if pythonExecutable.MatchString(target) {
			return nil
		}
		runner = "python-script"
	case runner == "":
		runner = "cargo"
	}
	file := c.repo.manifest(c.doc, runner)
	if file == "" {
		if c.delta != nil {
			for dir := path.Dir(c.doc); ; dir = path.Dir(dir) {
				c.linkChanges([]string{path.Join(dir, manifests[runner])}, false)
				if dir == "." {
					break
				}
			}
		}
		return nil
	}
	c.linkChanges([]string{file}, false)
	if !strict {
		return nil
	}
	if _, ok := c.scripts[file]; !ok {
		data, err := c.repo.read(file)
		if err != nil {
			return err
		}
		c.scripts[file] = c.repo.targets(file, data)
	}
	if names := c.scripts[file]; names != nil && !names[target] {
		c.report("dead-command", fmt.Sprintf("%s target/script '%s' not found in %s", runner, target, file))
	}
	return nil
}

// A nil set means the manifest can't establish that a target is absent.
func (r *repository) targets(file string, data []byte) map[string]bool {
	if data == nil {
		return nil
	}
	names := map[string]bool{}
	switch path.Base(file) {
	case "Makefile", "justfile":
		makefile := path.Base(file) == "Makefile"
		if makefile && makeInclude.Match(data) {
			return nil
		}
		pattern := recipe
		if makefile {
			pattern = makeTarget
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if m := pattern.FindStringSubmatch(line); m != nil {
				for _, name := range strings.Fields(m[1]) {
					names[name] = true
				}
			}
		}
	case "package.json":
		var pkg struct{ Scripts map[string]json.RawMessage }
		if json.Unmarshal(data, &pkg) != nil {
			return nil
		}
		for name := range pkg.Scripts {
			names[name] = true
		}
	case "pyproject.toml":
		type scripts struct{ Scripts map[string]any }
		var cfg struct {
			Project struct {
				Scripts      map[string]any
				Dependencies []string
				Optional     map[string][]string `toml:"optional-dependencies"`
			}
			Groups map[string][]any `toml:"dependency-groups"`
			Tool   struct{ Poetry scripts }
		}
		if toml.Unmarshal(data, &cfg) != nil {
			return nil
		}
		for name := range cfg.Project.Scripts {
			names[name] = true
		}
		for name := range cfg.Tool.Poetry.Scripts {
			names[name] = true
		}
		// uv can also launch tools provided by dependencies. An exact
		// package name makes the missing-script diagnosis inconclusive.
		include := func(dep string) {
			if m := requirementName.FindStringSubmatch(dep); m != nil {
				names[strings.ToLower(m[1])] = true
			}
		}
		for _, dep := range cfg.Project.Dependencies {
			include(dep)
		}
		for _, group := range cfg.Project.Optional {
			for _, dep := range group {
				include(dep)
			}
		}
		for _, group := range cfg.Groups {
			for _, entry := range group {
				if dep, ok := entry.(string); ok {
					include(dep)
				}
			}
		}
	case "Cargo.toml":
		var cargo struct {
			Package struct {
				Name     string
				Autobins *bool
			}
			Bin []struct{ Name string }
		}
		if toml.Unmarshal(data, &cargo) != nil {
			return nil
		}
		for _, bin := range cargo.Bin {
			names[bin.Name] = true
		}
		if cargo.Package.Autobins == nil || *cargo.Package.Autobins {
			src := path.Join(path.Dir(file), "src") + "/"
			if r.files[src+"main.rs"] {
				names[cargo.Package.Name] = true
			}
			for name := range r.files {
				if tail, ok := strings.CutPrefix(name, src+"bin/"); ok {
					if m := cargoBinary.FindStringSubmatch(tail); m != nil {
						names[m[1]] = true
					}
				}
			}
		}
	}
	return names
}
