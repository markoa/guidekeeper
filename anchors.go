package main

import (
	"bytes"
	"html"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Site generators can add sections and use different heading IDs. Avoid
// inferring the rendered fragment list from their source Markdown.
func (r *repository) renderedDocs(file string) bool {
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		if r.dirs[dir+"/.vitepress"] || r.files[dir+"/.eleventy.js"] || r.files[dir+"/mkdocs.yml"] || r.files[dir+"/mkdocs.yaml"] || r.files[dir+"/conf.py"] || r.files[dir+"/docusaurus.config.js"] || r.files[dir+"/docusaurus.config.ts"] || r.files[dir+"/astro.config.mjs"] {
			return true
		}
	}
	return strings.HasPrefix(file, "docs/") && (r.files["mkdocs.yml"] || r.files["mkdocs.yaml"])
}

// Only inspect fragments on Markdown files. A code line, browser text
// selection or route in a web app is not a section heading.
func (c *checker) checkSection(file, fragment string) error {
	if fragment == "" || strings.ContainsAny(fragment, "/:?") || !strings.EqualFold(path.Ext(file), ".md") || !c.repo.files[file] || c.repo.renderedDocs(file) {
		return nil
	}
	id, err := url.PathUnescape(string(util.UnescapePunctuations([]byte(fragment))))
	if err != nil {
		return nil
	}
	if c.sections == nil {
		c.sections = make(map[string]map[string]bool)
	}
	ids, ok := c.sections[file]
	if !ok {
		data, err := c.repo.read(file)
		if err != nil {
			return err
		}
		if data != nil && !bytes.Contains(data, []byte{0}) {
			ids = sectionIDs(data)
		}
		c.sections[file] = ids
	}
	if ids != nil && !ids[strings.ToLower(id)] {
		c.report("dead-section", "section #"+fragment+" not found in "+file)
	}
	return nil
}

var htmlID = regexp.MustCompile(`(?i)\s(?:id|name)\s*=\s*["']([^"']+)["']`)
var htmlHeading = regexp.MustCompile(`(?i)<h[1-6](?:\s[^>]*)?>([^<]+)</h[1-6]>`)
var headingID = regexp.MustCompile(`\s*\{#([^} ]+)\}\s*$`)

func sectionIDs(src []byte) map[string]bool {
	ids := map[string]bool{}
	next := map[string]int{}
	tree := goldmark.DefaultParser().Parse(text.NewReader(src))
	ast.Walk(tree, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node.(type) {
		case *ast.RawHTML, *ast.HTMLBlock:
			markup := node.Text(src)
			for _, match := range htmlHeading.FindAllSubmatch(markup, -1) {
				ids[headingSlug(string(match[1]))] = true
			}
			for _, match := range htmlID.FindAllSubmatch(markup, -1) {
				ids[strings.ToLower(string(match[1]))] = true
			}
		case *ast.Heading:
			title := html.UnescapeString(string(node.Text(src)))
			if m := headingID.FindStringSubmatch(title); m != nil {
				ids[strings.ToLower(m[1])] = true
				title = headingID.ReplaceAllString(title, "")
			}
			base := headingSlug(title)
			id := base
			for ids[id] {
				next[base]++
				id = base + "-" + strconv.Itoa(next[base])
			}
			ids[id] = true
		}
		return ast.WalkContinue, nil
	})
	return ids
}

// GitHub keeps hyphens, underscores and one dash per space.
func headingSlug(title string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ' || r == '\n':
			return '-'
		case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '-' || r == '_':
			return unicode.ToLower(r)
		}
		return -1
	}, strings.TrimSpace(title))
}
