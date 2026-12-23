package main

import (
	"cmp"
	"slices"
	"strings"
)

type issue struct {
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Hint     string `json:"hint"`
	Severity string `json:"severity"`
}

type checker struct {
	missing     map[issue][]string
	conventions []convention
	repo        *repository
	cfg         config
	issues      []issue
	doc         string
	line        int
	rules       []ruleGlob
	declared    map[string]map[string]bool
	scripts     map[string]map[string]bool
}

func (c *checker) report(code, message string) {
	c.issues = append(c.issues, issue{Path: c.doc, Line: c.line, Code: code, Message: message, Severity: "error"})
}

func scan(dir string) ([]issue, error) {
	var issues []issue
	err := workingTree(dir, func(r *repository) error {
		c := checker{repo: r, issues: []issue{}}
		if err := c.check(); err != nil {
			return err
		}
		issues = c.issues
		r.renameHints(issues, c.missing)
		return nil
	})
	return issues, err
}

func (c *checker) check() error {
	cfg, docs, err := c.repo.documents()
	if err != nil {
		return err
	}
	c.cfg = cfg
	c.missing = make(map[issue][]string)
	c.declared = make(map[string]map[string]bool)
	c.scripts = make(map[string]map[string]bool)
	for _, doc := range docs {
		data, err := c.repo.read(doc)
		if err != nil {
			return err
		}
		blocks, rules := markdown(doc, data)
		c.doc, c.rules = doc, rules
		for _, rule := range rules {
			c.line = rule.line
			if err := c.checkPath(rule.pattern, "glob"); err != nil {
				return err
			}
		}
		for _, b := range blocks {
			for i, line := range strings.Split(b.text, "\n") {
				c.line = b.first + i
				if err := c.checkLine(line, b.shell); err != nil {
					return err
				}
			}
		}
	}
	slices.SortFunc(c.issues, func(a, b issue) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Code, b.Code), cmp.Compare(a.Message, b.Message))
	})
	c.issues = slices.Compact(c.issues)
	return nil
}

func (c *checker) checkLine(line string, shell bool) error {
	if shell {
		if agentGuide(c.doc) {
			return c.command(line)
		}
		return nil
	}
	c.checkConvention(line)
	tokens := inlineCode(line)
	if err := c.declarations(line, tokens); err != nil {
		return err
	}
	if agentGuide(c.doc) {
		for _, t := range tokens {
			if generated.MatchString(t.after) || forbidden.MatchString(t.before) {
				continue
			}
			if err := c.command(t.value); err != nil {
				return err
			}
			if c.repo.explicit(t) {
				if err := c.checkPath(t.value, "inline"); err != nil {
					return err
				}
			}
		}
	}
	for _, m := range link.FindAllStringSubmatch(line, -1) {
		if err := c.checkPath(m[1], "link"); err != nil {
			return err
		}
	}
	for _, m := range markdownImport.FindAllStringSubmatch(line, -1) {
		if err := c.checkPath(m[1], "import"); err != nil {
			return err
		}
	}
	return nil
}
