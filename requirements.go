package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Compare explicit lower bounds. Skip compound claims in prose.
const minimumVersionPattern = `([0-9]{1,6}(?:\.[0-9]{1,6}){0,2})`

var minimum = regexp.MustCompile(`(?i)^(?:[-*] +)?(?:requirements?:\s*)?\**\[?(go|node(?:\.js)?)\]?(?:\(https?://[^)]+\))?\**\s*:?\s*>=\s*v?` + minimumVersionPattern + `\s*$`)
var goMinimum = regexp.MustCompile(`(?m)^go\s+` + minimumVersionPattern + `[ \t]*(?://.*)?\r?$`)
var proseMinimum = regexp.MustCompile(`(?i)\b(php|node(?:\.js)?)\s*>=\s*v?` + minimumVersionPattern + `(?:\s+(?:with|for|and)\b|$)`)
var simpleBound = regexp.MustCompile(`^(?:>=|\^)\s*v?` + minimumVersionPattern + `$`)

// A version below every arm of a union cannot satisfy the manifest.
// One unfamiliar arm makes the lower bound unknown.
func lowestBound(spec string) string {
	var lowest string
	for arm := range strings.SplitSeq(spec, "||") {
		m := simpleBound.FindStringSubmatch(strings.TrimSpace(arm))
		if m == nil {
			return ""
		}
		if lowest == "" || slices.Compare(versionParts(m[1]), versionParts(lowest)) < 0 {
			lowest = m[1]
		}
	}
	return lowest
}

func versionParts(value string) []int {
	parts := make([]int, 3)
	for i, n := range strings.Split(value, ".") {
		parts[i], _ = strconv.Atoi(n)
	}
	return parts
}

func (c *checker) requirement(line string) error {
	if !strings.Contains(line, ">=") {
		return nil
	}
	m := minimum.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil && !strings.Contains(line, "||") && strings.Count(line, ">=") == 1 {
		m = proseMinimum.FindStringSubmatch(strings.TrimSpace(line))
	}
	if m == nil {
		return nil
	}
	tool, manifest := "Node", "package.json"
	if strings.EqualFold(m[1], "go") {
		tool, manifest = "Go", "go.mod"
	} else if strings.EqualFold(m[1], "php") {
		tool, manifest = "PHP", "composer.json"
	}
	file := c.repo.nearest(c.doc, manifest)
	if file == "" {
		return nil
	}
	data, err := c.repo.read(file)
	if err != nil {
		return err
	}
	var bound string
	switch tool {
	case "Go":
		if match := goMinimum.FindStringSubmatch(string(data)); match != nil {
			bound = match[1]
		}
	case "PHP":
		var pkg struct{ Require struct{ PHP string } }
		if json.Unmarshal(data, &pkg) == nil {
			bound = lowestBound(pkg.Require.PHP)
		}
	case "Node":
		var pkg struct{ Engines struct{ Node string } }
		if json.Unmarshal(data, &pkg) == nil {
			bound = lowestBound(pkg.Engines.Node)
		}
	}
	c.compareMinimum(tool, m[2], file, bound)
	return nil
}

func (c *checker) compareMinimum(tool, claim, file, bound string) {
	if bound != "" && slices.Compare(versionParts(claim), versionParts(bound)) < 0 {
		c.report("version-mismatch", fmt.Sprintf("documented %s minimum is %s, %s requires %s or later", tool, claim, file, bound))
	}
}
