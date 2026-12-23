package main

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

type convention struct {
	doc         string
	line        int
	kind, value string
}

var prescription = regexp.MustCompile(`(?i)^\s*(?:[-*+]\s+)?(?:always\s+use\s+|use\s+|(?:required\s+)?(?:package manager|test runner|node(?:\.js)?(?: version)?|python(?: version)?|go version|rust version)\s*:\s*)(.+)$`)
var versionRule = regexp.MustCompile(`\b(node(?:\.js)?|python|go|rust)\s+v?(\d+(?:\.\d+){0,2})(?:$|[^\d.x*])`)
var toolName = regexp.MustCompile(`^(pnpm|npm|yarn|bun|vitest|jest|pytest|unittest)\b`)
var ambiguous = regexp.MustCompile(`\b(?:or|instead of|not|except)\b|^\w+\s+(?:run|install|test|add|exec)\s`)

func conventionIn(line string) (string, string) {
	m := prescription.FindStringSubmatch(line)
	if m == nil {
		return "", ""
	}
	rest := strings.ReplaceAll(strings.ToLower(m[1]), "`", "")
	if version := versionRule.FindStringSubmatch(rest); version != nil {
		return strings.TrimSuffix(version[1], ".js"), version[2]
	}
	tool := toolName.FindString(rest)
	if tool == "" || ambiguous.MatchString(rest) {
		return "", ""
	}
	switch tool {
	case "npm", "pnpm", "yarn", "bun":
		return "package manager", tool
	}
	return "test runner", tool
}

func scope(doc string) string {
	if base, _, ok := strings.Cut("/"+doc, "/.cursor/rules/"); ok {
		return path.Clean(strings.TrimPrefix(base, "/"))
	}
	return path.Dir(doc)
}

func (c *checker) checkConvention(line string) {
	kind, value := conventionIn(line)
	if kind == "" {
		return
	}
	for _, prev := range c.conventions {
		if prev.doc == c.doc || prev.kind != kind || scope(prev.doc) != scope(c.doc) {
			continue
		}
		// A major version and a more specific pin of the same major agree.
		if strings.HasPrefix(value+".", prev.value+".") || strings.HasPrefix(prev.value+".", value+".") {
			continue
		}
		if c.affected != "" && !c.delta.files[c.doc] && !c.delta.files[prev.doc] {
			continue
		}
		message := fmt.Sprintf("%s: %s disagrees with %s at %s:%d", kind, value, prev.value, prev.doc, prev.line)
		c.issues = append(c.issues, issue{Path: c.doc, Line: c.line, Code: "conflict", Severity: "advisory", Message: message})
	}
	c.conventions = append(c.conventions, convention{c.doc, c.line, kind, value})
}
