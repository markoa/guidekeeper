package main

import (
	"path"
	"regexp"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

var projectList = regexp.MustCompile(`(?i)\bplaywright projects(?: are| include|:)\s*`)
var projectItem = regexp.MustCompile("^\\s*(?:,?\\s*(?:and )?)?`([\\w.-]+)`(?:\\s*\\([^)]*\\))?")
var playwrightTest = regexp.MustCompile(`^(?:\$ )?(?:(?:npx|pnpm(?: exec)?|yarn|bunx) )?playwright test\s+(.+)$`)
var projectFlag = regexp.MustCompile(`(?:^|\s)--project(?:=|\s+)([\w.-]+)(?:\s|$)`)
var specFile = regexp.MustCompile(`^(?:\./)?[\w.-]+/(?:[\w.-]+/)*[\w.-]+[.-](?:test|spec)\.[jt]sx?$`)

func (c *checker) playwright(line string, tokens []token, shell bool) error {
	if !strings.Contains(strings.ToLower(line), "playwright") {
		return nil
	}
	var names, files []string
	if shell {
		tokens = []token{{value: strings.TrimSpace(line)}}
	} else if pos := projectList.FindStringIndex(line); pos != nil {
		for rest := line[pos[1]:]; rest != ""; {
			m := projectItem.FindStringSubmatch(rest)
			if m == nil {
				break
			}
			names = append(names, m[1])
			rest = rest[len(m[0]):]
		}
	}
	for _, t := range tokens {
		m := playwrightTest.FindStringSubmatch(t.value)
		if m == nil || strings.Contains(m[1], "--config") || strings.HasPrefix(m[1], "-c ") || strings.Contains(m[1], " -c ") {
			continue
		}
		if flag := projectFlag.FindStringSubmatch(m[1]); flag != nil {
			names = append(names, flag[1])
		}
		for _, arg := range strings.Fields(m[1]) {
			if specFile.MatchString(arg) && !strings.Contains(arg, "..") {
				files = append(files, arg)
			}
		}
	}
	if len(names)+len(files) == 0 {
		return nil
	}
	config := c.repo.nearest(c.doc, "playwright.config.ts", "playwright.config.js", "playwright.config.mjs", "playwright.config.cjs")
	if config == "" {
		return nil
	}
	if c.projects == nil {
		c.projects = map[string]map[string]bool{}
	}
	projects, ok := c.projects[config]
	if !ok {
		data, err := c.repo.read(config)
		if err != nil {
			return err
		}
		projects = playwrightProjects(config, data)
		c.projects[config] = projects
	}
	for _, name := range names {
		if projects != nil && !projects[name] {
			c.report("dead-project", "Playwright project "+name+" not found in "+config)
		}
	}
	for _, file := range files {
		// Playwright treats positional arguments as filters. A suffix may
		// identify a spec below the test directory.
		target := path.Join(path.Dir(config), file)
		if c.repo.files[target] || c.repo.ignored(target, false) {
			continue
		}
		found := false
		for f := range c.repo.files {
			if strings.HasSuffix(f, "/"+path.Clean(file)) {
				found = true
				break
			}
		}
		if !found {
			c.report("dead-test-path", "Playwright spec "+file+" does not exist")
			c.missing[c.issues[len(c.issues)-1]] = []string{target}
		}
	}
	return nil
}

// Require a single literal array. A spread or computed name could supply
// any project, so it cannot establish that a project is missing.
func playwrightProjects(file string, src []byte) map[string]bool {
	if len(src) == 0 {
		return nil
	}
	lang := languages[path.Ext(file)].Language()
	tr, err := ts.NewParser(lang).Parse(src)
	if err != nil || tr == nil {
		return nil
	}
	defer tr.Release()
	if tr.RootNode().HasError() {
		return nil
	}
	var array *ts.Node
	todo := []*ts.Node{tr.RootNode()}
	for len(todo) > 0 {
		n := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if n.Type(lang) == "pair" && n.ChildByFieldName("key", lang).Text(src) == "projects" {
			if array != nil {
				return nil
			}
			array = n.ChildByFieldName("value", lang)
		}
		for i := 0; i < n.NamedChildCount(); i++ {
			todo = append(todo, n.NamedChild(i))
		}
	}
	if array == nil || array.Type(lang) != "array" {
		return nil
	}
	names := map[string]bool{}
	for i := 0; i < array.NamedChildCount(); i++ {
		obj := array.NamedChild(i)
		if obj.Type(lang) == "comment" {
			continue
		}
		if obj.Type(lang) != "object" {
			return nil
		}
		name := ""
		for j := 0; j < obj.NamedChildCount(); j++ {
			pair := obj.NamedChild(j)
			if pair.Type(lang) == "comment" {
				continue
			}
			if pair.Type(lang) != "pair" {
				return nil
			}
			key := pair.ChildByFieldName("key", lang)
			if key.Type(lang) == "computed_property_name" {
				return nil
			}
			if strings.Trim(key.Text(src), "'\"") == "name" {
				value := pair.ChildByFieldName("value", lang)
				if value.Type(lang) != "string" || strings.Contains(value.Text(src), "\\") {
					return nil
				}
				name = strings.Trim(value.Text(src), "'\"")
			}
		}
		if name == "" {
			return nil
		}
		names[name] = true
	}
	return names
}
