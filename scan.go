package main

import (
	"bytes"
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
	review *review
	diff   string
}

type checker struct {
	baseDirs map[string]bool
	delta    *changeSet
	selected []passage
	linked   map[string]bool
	options
	scoped          map[string]bool
	missing         map[issue][]string
	conventions     []convention
	repo            *repository
	cfg             config
	issues          []issue
	doc             string
	line            int
	rules           []ruleGlob
	github          *string
	defaults        map[string]fallback
	environment     map[string]string
	projects        map[string]map[string]bool
	sections        map[string]map[string]bool
	declared        map[string]declarationSet
	npmScopes       []npmScope
	excludedDirs    []string
	composeManifest string
	scripts         map[string]map[string]bool
}

func (c *checker) report(code, message string) {
	c.issues = append(c.issues, issue{Path: c.doc, Line: c.line, Code: code, Message: message, Severity: "error"})
}

func scan(dir string) ([]issue, error) {
	return inspect(dir, options{})
}

func inspect(dir string, opts options) ([]issue, error) {
	var issues []issue
	err := workingTree(dir, opts.diff != "", func(r *repository) error {
		c := checker{repo: r, options: opts, issues: []issue{}}
		if opts.diff != "" {
			if err := c.checkDiff(); err != nil {
				return err
			}
		} else if err := c.check(); err != nil {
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
	c.missing = make(map[issue][]string)
	c.declared = make(map[string]declarationSet)
	c.scripts = make(map[string]map[string]bool)
	for _, doc := range docs {
		data, err := c.repo.read(doc)
		if err != nil {
			return err
		}
		blocks, rules := markdown(doc, data)
		c.doc, c.rules = doc, rules
		c.excludedDirs = excludedDirectories(blocks)
		c.npmScopes = c.scriptLocations(blocks)
		c.composeManifest = ""
		if bytes.Contains(data, []byte("compose ")) {
			c.composeManifest = c.repo.composeFile(data)
		}
		for _, rule := range rules {
			c.line = rule.line
			if c.delta != nil {
				c.linked = map[string]bool{}
			}
			if err := c.checkPath(rule.pattern, "glob"); err != nil {
				return err
			}
		}
		for i, b := range blocks {
			var intro block
			if i > 0 {
				intro = blocks[i-1]
			}
			if b.kind == proseBlock && !b.noncurrent {
				if err := c.workflowPin(b); err != nil {
					return err
				}
			}
			if err := c.checkDefault(b, intro); err != nil {
				return err
			}
			if b.kind == treeBlock || b.kind == jsonBlock || b.kind == shellBlock {
				if err := c.example(b, intro); err != nil {
					return err
				}
				if b.kind != shellBlock {
					continue
				}
			}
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

func (c *checker) checkLine(line, previous string, b block) error {
	guide := agentGuide(c.doc)
	if b.kind == shellBlock {
		if err := c.compose(line); err != nil {
			return err
		}
		if err := c.rubyBuild(line); err != nil {
			return err
		}
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "bin/qunit" && c.repo.files[fields[0]] && localFile(fields[1]) && sourcePath.MatchString(fields[1]) {
			return c.checkPath(fields[1], "inline")
		}
		if guide {
			if err := c.playwright(line, nil, true); err != nil {
				return err
			}
			return c.command(line)
		}
		return nil
	}
	c.checkConvention(line)
	if !b.noncurrent {
		if err := c.checkEnvironment(line); err != nil {
			return err
		}
		if err := c.developmentSettings(line, b.section); err != nil {
			return err
		}
	}
	if guide && !b.noncurrent {
		if err := c.workflowClaims(line, b); err != nil {
			return err
		}
		if err := c.gradleVersion(line); err != nil {
			return err
		}
	}
	if err := c.requirement(line); err != nil {
		return err
	}
	tokens := inlineCode(line)
	if guide {
		if err := c.playwright(line, tokens, false); err != nil {
			return err
		}
	}
	if c.delta != nil {
		c.scoped = map[string]bool{}
	}
	if err := c.declarations(line, tokens); err != nil {
		return err
	}
	for _, t := range tokens {
		if c.negativeGlob(t) || generated.MatchString(t.after) || forbidden.MatchString(t.before) {
			continue
		}
		if guide || c.delta != nil {
			if err := c.command(t.value); err != nil {
				return err
			}
		}
		// A code span used as a link label can be an abbreviated path.
		// Check the actual destination below.
		if b.noncurrent || (strings.HasSuffix(t.before, "[") && strings.HasPrefix(t.after, "](")) {
			continue
		}
		if file := c.sourceReference(t, tokens, previous); file != "" {
			if external, err := c.dependencyReference(t); err != nil {
				return err
			} else if external {
				continue
			}
			if err := c.checkPath(file, "inline"); err != nil {
				return err
			}
		} else if c.delta != nil {
			c.linkToken(t)
		}
	}
	prose := withoutCode(line, tokens)
	if err := c.githubLinks(prose); err != nil {
		return err
	}
	for _, m := range link.FindAllStringSubmatch(prose, -1) {
		if b.noncurrent || (strings.HasPrefix(m[1], "mdc:") && strings.HasPrefix(strings.ToLower(strings.TrimSpace(prose)), "example:")) {
			continue
		}
		// A root README that links a dotfile by name is referring to the
		// repository. Other leading slashes can be routes on a docs site.
		if c.doc == "README.md" && rootDotfile.MatchString(m[1]) && strings.Contains(prose, "["+m[1][1:]+"]("+m[1]+")") {
			if err := c.checkPath(m[1][1:], "github"); err != nil {
				return err
			}
			continue
		}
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
