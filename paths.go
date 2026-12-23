package main

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bmatcuk/doublestar/v4"
)

var (
	link           = regexp.MustCompile(`\]\(<?([^ )>]+)>?(?: [^)]*)?\)`)
	markdownImport = regexp.MustCompile(`(?:^|[^\w/.@])@((?:\.{1,2}/)?[\w.-]+(?:/[\w.*?\[\]-]+)*\.(?:mdc|md))\b`)
	placeholder    = regexp.MustCompile(`\[(?:[a-z][a-z0-9]*(?:_[a-z0-9]+)+|[A-Z][a-z0-9]+(?:[A-Z][a-z0-9]*)+|name|path|file|filename)\]`)
	generated      = regexp.MustCompile(`(?i)^\s*(?:(?:is|are)\s+)?(?:auto[- ]?)?generated\s+by\b`)
	forbidden      = regexp.MustCompile(`(?i)\b(?:do not|don't|never)\s+(?:create(?:\s+or\s+use)?|use)\s*$`)
	packageName    = regexp.MustCompile(`(?i)\b(?:imports?|importing|package|module|dependency)\s*$`)
	pathChars      = regexp.MustCompile(`^[\w.*/?\[\]@+:-]+$`)
	location       = regexp.MustCompile(`^(.+\.\w+):(\d{1,9})(?:-(\d{1,9})|:(\d{1,9}))?$`)
	extensions     = strings.Fields("md mdc txt ts tsx js jsx gjs gts mjs cjs py go rs yml yaml json toml sh bash sql html css png svg pdf webmanifest ex exs rb java c cpp h kt swift tf env lock mod sum rst mdx")
)

func localFile(p string) bool {
	switch path.Base(p) {
	case "Makefile", "justfile", "Dockerfile", "LICENSE":
		return true
	}
	return sourceFile(p) || slices.Contains(extensions, strings.TrimPrefix(strings.ToLower(path.Ext(p)), "."))
}

func (c *checker) explicit(t token) bool {
	if strings.HasPrefix(t.value, "./") || strings.HasPrefix(t.value, "../") {
		return true
	}
	first, rest, _ := strings.Cut(t.value, "/")
	return rest != "" && (c.repo.dirs[first] || c.baseDirs[first]) && !strings.Contains(strings.TrimLeft(first, "."), ".") && !strings.HasPrefix(first, "@") && !packageName.MatchString(t.before)
}

func candidates(doc, p, source string) []string {
	if source == "github" || source == "workspace" {
		return []string{path.Clean(p)}
	}
	relative := path.Join(path.Dir(doc), p)
	root := path.Clean(p)
	var options []string
	if source != "link" && source != "import" && (!strings.HasPrefix(p, "./") || doc == ".github/copilot-instructions.md") {
		options = append(options, root)
	}
	options = append(options, relative)
	return slices.DeleteFunc(slices.Compact(options), func(s string) bool { return s == ".." || strings.HasPrefix(s, "../") || path.IsAbs(s) })
}

func (r *repository) matches(pattern string) bool {
	for name := range r.files {
		if ok, _ := doublestar.Match(pattern, name); ok {
			return true
		}
	}
	for name := range r.dirs {
		if name == "." {
			continue
		}
		if ok, _ := doublestar.Match(pattern, name); ok {
			return true
		}
	}
	return false
}

func (r *repository) ignoredGlob(pattern string) bool {
	var parts []string
	for part := range strings.SplitSeq(pattern, "/") {
		if strings.ContainsAny(part, "*?[") {
			break
		}
		parts = append(parts, part)
	}
	return len(parts) > 0 && r.ignored(strings.Join(parts, "/"), true)
}

var siteVariable = regexp.MustCompile(`^@[A-Z][A-Z_0-9]*@`)

// A rendered page can have a source extension of its own. Only accept
// alternatives backed by a file at the same path in the docs tree.
func (r *repository) docPage(name string) bool {
	if !strings.HasPrefix(name, "docs/") {
		return false
	}
	if base, ok := strings.CutSuffix(name, ".html"); ok {
		return r.files[base+".rst"] || r.files[base+".fsx"] || r.files[base+".md"]
	}
	return sourceFile(name) && r.files[name+".md"]
}

func (c *checker) checkPath(p, source string) error {
	if source == "link" && strings.HasPrefix(p, "mdc:") && strings.Contains("/"+c.doc, "/.cursor/rules/") {
		p, _, _ = strings.Cut(strings.TrimPrefix(p, "mdc:"), "#")
		if !localFile(p) || strings.HasPrefix(path.Clean(p), "../") {
			return nil
		}
		source = "workspace"
	}
	if source == "link" {
		var fragment string
		p, fragment, _ = strings.Cut(p, "#")
		if p == "" {
			return c.checkSection(c.doc, fragment)
		}
		if fragment != "" && !strings.Contains(p, "://") && !strings.HasPrefix(p, "/") {
			if err := c.checkSection(path.Join(path.Dir(c.doc), p), fragment); err != nil {
				return err
			}
		}
	}
	loc := location.FindStringSubmatch(p)
	if loc != nil {
		p = loc[1]
	}
	if p == "" || p == "." || p == ".." || strings.HasPrefix(p, "/") || strings.Contains(p, "://") || placeholder.MatchString(p) || (source != "pytest" && !pathChars.MatchString(p) && !(source == "inline" && c.quotedFile(p))) {
		return nil
	}
	if source == "link" && (!localFile(p) || siteVariable.MatchString(p)) {
		return nil
	}
	if source == "inline" || source == "link" {
		for _, dir := range c.excludedDirs {
			if strings.HasPrefix(p, dir) {
				return nil
			}
		}
	}
	options := candidates(c.doc, p, source)
	if source == "inline" && len(options) == 0 {
		return nil
	} // Outside the checkout.
	// Nested packages may use package-relative paths in agent guides.
	// Explicit ./ and ../ references are still document-relative.
	if source == "inline" && agentGuide(c.doc) && !strings.HasPrefix(p, ".") {
		for dir := path.Dir(path.Dir(c.doc)); dir != "."; dir = path.Dir(dir) {
			options = append(options, path.Join(dir, p))
		}
	}
	if source == "link" {
		if len(options) == 0 || c.repo.docPage(options[0]) {
			return nil
		}
		if asset := c.repo.hugoImage(c.doc, p); asset != "" {
			options = append(options, asset)
		}
		if c.doc == ".github/copilot-instructions.md" && strings.HasPrefix(p, ".github/") {
			options = append(options, path.Clean(p))
		}
		if strings.HasPrefix(c.doc, "docs/") && c.repo.files["docs/_sidebar.md"] && c.repo.files["docs/index.html"] {
			// Docsify resolves routes from the site root by default.
			options = append(options, path.Join("docs", p))
		}
	}
	glob := source == "glob" || strings.ContainsAny(p, "*?[")
	c.linkChanges(options, glob)
	var files []string
	valid := false
	for _, name := range options {
		if glob {
			if c.repo.matches(name) || c.repo.ignoredGlob(name) {
				return nil
			}
		} else {
			if c.repo.files[name] {
				files = append(files, name)
			}
			if c.repo.links[name] || c.repo.dirs[name] || c.repo.ignored(name, strings.HasSuffix(p, "/") || source == "pytest" && !strings.HasSuffix(p, ".py")) {
				valid = true
			}
		}
	}
	if len(files) == 1 && loc != nil {
		data, err := c.repo.read(files[0])
		if err != nil {
			return err
		}
		if data != nil && !bytes.Contains(data, []byte{0}) && !inBounds(data, loc) {
			c.report("dead-location", "location in "+files[0]+" is outside its line or column bounds")
			c.issues[len(c.issues)-1].location = loc[0]
		}
	}
	if valid || len(files) > 0 {
		return nil
	}
	if source == "inline" && !glob && loc == nil {
		if found, err := c.goReference(options); found || err != nil {
			return err
		}
	}
	if glob {
		if strings.HasPrefix(p, "**/") {
			for _, other := range c.rules {
				if strings.HasSuffix(other.pattern, p[2:]) && c.repo.ignoredGlob(other.pattern) {
					return nil
				}
			}
		}
		c.report("dead-glob", p+" matches no files")
		return nil
	} else if source == "pytest" {
		c.report("dead-test-path", "pytest target "+p+" does not exist")
	} else {
		c.report("dead-path", p+" does not exist")
	}
	c.missing[c.issues[len(c.issues)-1]] = options
	return nil
}

func inBounds(data []byte, m []string) bool {
	start, _ := strconv.Atoi(m[2])
	end := start
	if m[3] != "" {
		end, _ = strconv.Atoi(m[3])
	}
	lines := bytes.Split(data, []byte("\n"))
	if len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	if start < 1 || end < start || end > len(lines) {
		return false
	}
	if m[4] == "" {
		return true
	}
	column, _ := strconv.Atoi(m[4])
	return column >= 1 && column <= utf8.RuneCount(bytes.TrimSuffix(lines[start-1], []byte("\r")))+1
}

// Hugo's default page URL adds a directory for the page name. A relative
// image link there can point into static/ even though the source path
// doesn't exist. Require a site config and the actual asset.
func (r *repository) hugoImage(doc, link string) string {
	switch strings.ToLower(path.Ext(link)) {
	case ".jpg", ".jpeg", ".png", ".svg", ".gif", ".webp":
	default:
		return ""
	}
	config := r.nearest(doc, "hugo.yaml", "hugo.toml", "hugo.json")
	if config == "" {
		return ""
	}
	root := path.Dir(config)
	page, ok := strings.CutPrefix(doc, path.Join(root, "content")+"/")
	if !ok {
		return ""
	}
	page = strings.TrimSuffix(page, ".md")
	if path.Base(page) == "index" || path.Base(page) == "_index" {
		page = path.Dir(page)
	}
	name := path.Join(root, "static", path.Join("/", page, link))
	if r.files[name] {
		return name
	}
	return ""
}
