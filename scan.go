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
	location string // Distinguish invalid ranges on the same target in PR comparisons.
}

type options struct {
	review   *review
	affected string
	broad    bool
	diff     string
}
type checker struct {
	baseDirs map[string]bool
	delta    *changeSet
	selected []passage
	linked   map[string]bool
	options
	global      map[string]string
	scoped      map[string]bool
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
	return inspect(dir, options{})
}

func inspect(dir string, opts options) ([]issue, error) {
	if opts.diff != "" {
		return compare(dir, opts)
	}
	var issues []issue
	err := workingTree(dir, func(r *repository) error {
		c := checker{repo: r, options: opts, issues: []issue{}}
		if opts.affected != "" {
			delta, err := workingChanges(r, opts.affected)
			if err != nil {
				return err
			}
			c.delta = delta
		}
		if err := c.check(); err != nil {
			return err
		}
		c.finishReview()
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
	if (c.broad || c.review != nil) && c.delta != nil {
		if err := c.delta.indexChanged(c.repo); err != nil {
			return err
		}
	}
	if c.broad {
		if err := c.indexSymbols(); err != nil {
			return err
		}
	}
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
			if c.delta != nil {
				c.linked = map[string]bool{}
			}
			start := len(c.issues)
			if err := c.checkPath(rule.pattern, "glob"); err != nil {
				return err
			}
			if c.affected != "" && !c.delta.files[c.doc] && len(c.linked) == 0 {
				c.issues = c.issues[:start]
			}
		}
		for _, b := range blocks {
			if err := c.checkBlock(b); err != nil {
				return err
			}
		}
	}
	c.sortIssues()
	return nil
}

func (c *checker) finishReview() {
	if c.review == nil {
		return
	}
	if err := c.reviewClaims(); err != nil {
		message := err.Error()
		c.review.Error = &message
	}
	c.sortIssues()
}

func (c *checker) sortIssues() {
	slices.SortFunc(c.issues, func(a, b issue) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Code, b.Code), cmp.Compare(a.Message, b.Message))
	})
	c.issues = slices.Compact(c.issues)
}

func (c *checker) checkLine(line string, shell bool) error {
	if shell {
		if agentGuide(c.doc) || c.broad {
			return c.command(line)
		}
		return nil
	}
	c.checkConvention(line)
	tokens := inlineCode(line)
	c.scoped = map[string]bool{}
	if err := c.declarations(line, tokens); err != nil {
		return err
	}
	strict := agentGuide(c.doc) || c.broad
	if strict || c.review != nil {
		for _, t := range tokens {
			if generated.MatchString(t.after) || forbidden.MatchString(t.before) {
				continue
			}
			if err := c.command(t.value); err != nil {
				return err
			}
			if c.broad || c.review != nil {
				c.checkGlobal(t)
			}
			if strict && (c.explicit(t) || c.broad && looksLikePath(t.value)) {
				if err := c.checkPath(strings.TrimPrefix(t.value, "@"), "inline"); err != nil {
					return err
				}
			} else if c.review != nil && looksLikePath(t.value) {
				names := candidates(c.doc, t.value, "inline")
				for _, file := range names {
					if c.explicit(t) || c.repo.files[file] {
						c.linkChanges([]string{file}, strings.ContainsAny(file, "*?["))
					}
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
