package main

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/pmezard/go-difflib/difflib"
)

var versionNumber = regexp.MustCompile(`^\d+(?:\.\d+)+$`)
var mixedCase = regexp.MustCompile(`[a-z][A-Z]`)
var namedSymbol = regexp.MustCompile(`(?i)\b(?:function|symbol|class|type|error|exception|method)\s*$`)

func looksLikePath(name string) bool {
	return name != "." && name != ".." && pathChars.MatchString(name) && !versionNumber.MatchString(name) &&
		(localFile(name) || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/*?["))
}

func (c *checker) indexSymbols() error {
	c.global = map[string]string{}
	for _, file := range slices.Sorted(maps.Keys(c.repo.files)) {
		if grammars[path.Ext(file)] == nil {
			continue
		}
		data, err := c.repo.read(file)
		if err != nil {
			return err
		}
		for name := range symbols(file, data, false) {
			if c.global[name] == "" {
				c.global[name] = file
			}
		}
	}
	return nil
}

func (c *checker) checkGlobal(t token) {
	match := symbolName.FindStringSubmatch(t.value)
	if match == nil || !(strings.HasSuffix(t.value, "()") || mixedCase.MatchString(t.value) || namedSymbol.MatchString(t.before)) {
		return
	}
	name := match[1]
	if c.scoped[name] || slices.Contains(c.cfg.IgnoreSymbols, name) {
		return
	}
	if c.delta != nil {
		for _, file := range c.delta.symbols[name] {
			c.linked[file] = true
		}
	}
	if !c.broad || c.global[name] != "" {
		return
	}
	c.report("dead-symbol", name+" not found")
	best, score := "", 0.62
	matcher := difflib.NewMatcher(nil, strings.Split(name, ""))
	for candidate := range c.global {
		matcher.SetSeq1(strings.Split(candidate, ""))
		if matcher.RealQuickRatio() < score || matcher.QuickRatio() < score {
			continue
		}
		if ratio := matcher.Ratio(); ratio > score || ratio == score && candidate > best {
			best, score = candidate, ratio
		}
	}
	if best != "" {
		c.issues[len(c.issues)-1].Hint = "did you mean " + best + " (" + c.global[best] + ")?"
	}
}
