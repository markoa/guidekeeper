package main

import (
	"path"
	"regexp"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

var sourcePath = regexp.MustCompile(`^[\w-]+/(?:[\w.-]+/)*[\w.+-]+$`)
var sourceDir = regexp.MustCompile(`^[\w-]+/src/(?:[\w-]+/)+[\w-]+/?$`)
var scriptName = regexp.MustCompile(`^[\w.-]+\.(?:sh|js|mjs|cjs|py)$`)
var scriptLabel = regexp.MustCompile(`(?i)\bruns? [\w -]*script\W*$`)
var directoryPlaceholder = regexp.MustCompile(`(?:^|/)\[[a-z][a-z0-9]+(?:-[a-z][a-z0-9]+)+\](?:/|$)`)
var buildOutput = regexp.MustCompile(`(?i)^\s*[-–—:]\s*(?:build|built|generated) (?:output|artifact)s?\b`)
var historicalReference = regexp.MustCompile(`(?i)\b(?:now[- ]deleted|previously removed|since deleted)\s+$`)
var guideReference = regexp.MustCompile(`(?i)\b(?:instructions|guide|documentation) (?:in |at )?$`)
var exampleDirectory = regexp.MustCompile(`(?:^|/)Your[A-Z]\w*(?:/|$)`)
var fromRoot = regexp.MustCompile(`(?i)^[^.!?]*\bfrom (?:the )?(?:[\w-]+ )*(?:repo|repository|project) root\b`)
var negativeInstruction = regexp.MustCompile(`(?i)\b(?:do not|don't|never) (?:attempt to )?(?:create|write) [^.!?]*\b(?:in|under) (?:the )?$`)
var rootDotfile = regexp.MustCompile(`^/\.[\w.-]+$`)

// Proposals, historical records and example paths often name files
// that aren't meant to exist in the working tree.
var historicalDoc = regexp.MustCompile(`(?i)(?:changelog|release[-_ ]?notes|\b20\d\d-\d\d-\d\d\b)`)
var hypothetical = regexp.MustCompile(`(?i)\b(?:example|deleted|removed|renamed|split|scaffold|proposed)\b|(?:^|\s)create[d]?\b|\(new\)`)

var newOrOutputPath = regexp.MustCompile(`(?i)\b(?:a new|writes? [^.\x60]*\bfiles? [^.\x60]*\b(?:under|to|in))\s+$`)

func (c *checker) sourceReference(t token, tokens []token, previous string) string {
	p := t.value
	if templateName.MatchString(p) || (!agentGuide(c.doc) && versionedPlan.MatchString(c.doc)) {
		return ""
	}
	if agentGuide(c.doc) {
		if ignoredOutput.MatchString(t.after) || nonSource.MatchString(previous+" "+t.before) || c.relativeToDirectory(t, tokens) {
			return ""
		}
		if strings.HasSuffix(strings.TrimSpace(t.before), "→") && strings.Contains(strings.ToLower(t.before), "decode") {
			return ""
		}
		// Scope exceptions to the individual reference. Adjacent paths
		// on the same line can still be current instructions.
		if newOrOutputPath.MatchString(previous + " " + t.before) {
			return ""
		}
		if exampleDirectory.MatchString(p) || negativeInstruction.MatchString(t.before) {
			return ""
		}
		if strings.HasSuffix(p, "/...") && strings.HasSuffix(t.before, "no ") && strings.HasPrefix(t.after, " prefix") {
			return ""
		}
		if strings.HasPrefix(p, "./") && fromRoot.MatchString(t.after) {
			return strings.TrimPrefix(p, "./")
		}
		if directoryPlaceholder.MatchString(p) || buildOutput.MatchString(t.after) || historicalReference.MatchString(t.before) {
			return ""
		}
		if strings.HasSuffix(p, ".md") && strings.Contains(p, "/") && guideReference.MatchString(t.before) {
			return p
		}
		if c.explicit(t) {
			return p
		}
		if rootDotfile.MatchString(p) {
			for _, other := range tokens {
				if rootDotfile.MatchString(other.value) && c.repo.files[other.value[1:]] {
					return p[1:]
				}
			}
		}
		return ""
	}
	if historicalDoc.MatchString(c.doc) || hypothetical.MatchString(t.before) || hypothetical.MatchString(t.after) {
		return ""
	}
	if scriptName.MatchString(p) && scriptLabel.MatchString(t.before) && !c.hasScript(p) {
		return p
	}
	if c.quotedFile(p) && localFile(p) && c.explicit(t) {
		return p
	}
	if !c.explicit(t) || strings.Contains(p, "..") {
		return ""
	}
	if sourceFile(p) && sourcePath.MatchString(p) && c.repo.dirs[path.Dir(p)] && (strings.Count(p, "/") >= 2 || strings.HasSuffix(t.before, "** (")) {
		return p
	}
	root, _, _ := strings.Cut(p, "/")
	if sourceDir.MatchString(p) && c.repo.dirs[root+"/src"] {
		return p
	}
	return ""
}

func (c *checker) hasScript(name string) bool {
	for file := range c.repo.files {
		if path.Base(file) == name {
			return true
		}
	}
	return false
}

var dependencyAttribution = regexp.MustCompile("^\\s+in `?((?:@[a-z0-9_-]+/)?[a-z0-9_-]+(?:\\.[a-z0-9_-]+)*)`?\\.?\\s*$")

// "See `doc/api.md` in other-package." A dependency name alone is
// insufficient. It must immediately qualify this path.
func (c *checker) dependencyReference(t token) (bool, error) {
	if strings.HasPrefix(t.value, ".") || !localFile(t.value) {
		return false, nil
	}
	m := dependencyAttribution.FindStringSubmatch(t.after)
	if m == nil || c.repo.dirs[m[1]] {
		return false, nil
	}
	manifest := c.repo.manifest(c.doc, "npm")
	if manifest == "" {
		return false, nil
	}
	deps, err := c.repo.packageDependencies(manifest)
	return deps[m[1]], err
}

// Some contributors work from a public export of a larger repository.
// Only use an explicit exclusion in the same guide.
var excludedDirectory = regexp.MustCompile("(?i)`([\\w./-]+/)` +\\(excluded from [^)]*\\b(?:export|mirror|distribution)\\b")

func excludedDirectories(blocks []block) []string {
	var dirs []string
	for _, b := range blocks {
		if b.kind == proseBlock && agentGuide(b.doc) {
			for _, m := range excludedDirectory.FindAllStringSubmatch(b.text, -1) {
				dirs = append(dirs, m[1])
			}
		}
	}
	return dirs
}

// Inline names in versioned plans describe intermediate states. Markdown
// links are still destinations that a reader should be able to follow.
var versionedPlan = regexp.MustCompile(`(?i)(?:^|/)plans/v?\d+\.\d+[-.]`)
var templateName = regexp.MustCompile(`(?:^|/)[A-Z][A-Z0-9_]*_(?:NAME|TYPE|ID)\.[a-z]+$`)
var nonSource = regexp.MustCompile("(?i)\\b(?:no longer (?:registered|defined|located) in|there is no|and no|clones? of(?: `[^`]+` and)?)\\s*$")
var ignoredOutput = regexp.MustCompile(`(?i)^\s+(?:is|are) (?:gitignored|ignored by git)\b`)
var spacedPath = regexp.MustCompile(`^[\w.-]+/(?:[\w.-]+(?: [\w.-]+)*/)*[\w.-]+(?: [\w.-]+)*\.\w+$`)
var noCommittedFiles = regexp.MustCompile(`(?i)\bno (?:committed|tracked)\s+$`)

func (c *checker) negativeGlob(t token) bool {
	if c.repo.gitDir == "" || !strings.Contains(t.value, "*") || !noCommittedFiles.MatchString(t.before) || !strings.HasPrefix(strings.TrimSpace(t.after), "files") {
		return false
	}
	pattern := t.value
	if !strings.Contains(pattern, "/") {
		pattern = "**/" + pattern
	}
	for file := range c.repo.files {
		if c.repo.untracked[file] {
			continue
		}
		if ok, _ := doublestar.Match(pattern, file); ok {
			c.report("unexpected-glob", t.value+" matches files in the checkout")
			break
		}
	}
	return true
}

// A guide can name a directory and then abbreviate paths under it.
func (c *checker) relativeToDirectory(t token, tokens []token) bool {
	first, _, ok := strings.Cut(t.value, "/")
	if !ok || first == "." || first == ".." {
		return false
	}
	for _, dir := range tokens {
		if dir.start >= t.start {
			break
		}
		if strings.HasSuffix(dir.value, "/"+first+"/") && c.repo.files[path.Join(path.Dir(strings.TrimSuffix(dir.value, "/")), t.value)] {
			return true
		}
	}
	return false
}

// A command like bin/lint path/to/file.js is not a quoted path.
// Require a space inside a directory name, below a known root.
func (c *checker) quotedFile(p string) bool {
	cmd, _, space := strings.Cut(p, " ")
	if !space || strings.HasPrefix(p, "./") || c.repo.files[cmd] || c.repo.links[cmd] {
		return false
	}
	return strings.Contains(path.Dir(p), " ") && spacedPath.MatchString(p)
}
