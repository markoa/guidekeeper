package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Compare only an explicit, single lower bound. Ranges, pre-releases,
// alternatives and installation examples need more context.
const minimumVersionPattern = `([0-9]{1,6}(?:\.[0-9]{1,6}){0,2})`

var minimum = regexp.MustCompile(`(?i)^(?:[-*] +)?(?:requirements?:\s*)?\**\[?(go|node(?:\.js)?)\]?(?:\(https?://[^)]+\))?\**\s*:?\s*>=\s*v?` + minimumVersionPattern + `\s*$`)
var goMinimum = regexp.MustCompile(`(?m)^go\s+` + minimumVersionPattern + `[ \t]*(?://.*)?\r?$`)
var nodeMinimum = regexp.MustCompile(`^>=\s*v?` + minimumVersionPattern + `$`)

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
	if m == nil {
		return nil
	}
	tool, manifest := "Node", "package.json"
	if strings.EqualFold(m[1], "go") {
		tool, manifest = "Go", "go.mod"
	}
	file := c.repo.nearest(c.doc, manifest)
	if file == "" {
		return nil
	}
	data, err := c.repo.read(file)
	if err != nil {
		return err
	}
	var bound []string
	if tool == "Go" {
		bound = goMinimum.FindStringSubmatch(string(data))
	} else {
		var pkg struct{ Engines struct{ Node string } }
		if json.Unmarshal(data, &pkg) != nil {
			return nil
		}
		bound = nodeMinimum.FindStringSubmatch(strings.TrimSpace(pkg.Engines.Node))
	}
	if bound != nil && slices.Compare(versionParts(m[2]), versionParts(bound[1])) < 0 {
		c.report("version-mismatch", fmt.Sprintf("documented %s minimum is %s, %s requires %s or later", tool, m[2], file, bound[1]))
	}
	return nil
}
