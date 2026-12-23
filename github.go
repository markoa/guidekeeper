package main

import (
	"net/url"
	"regexp"
	"strings"
)

var githubRemote = regexp.MustCompile(`(?i)^(?:https://|ssh://git@|git@)github\.com[:/]([\w.-]+/[\w.-]+)/?$`)
var githubBlob = regexp.MustCompile(`https://github\.com/([\w.-]+/[\w.-]+)/blob/([^\s"'<>()?]+)`)

// Use only local Git metadata. A link to a fork, tag or historical revision
// isn't a claim about the contents of this checkout.
func githubBranch(dir string) string {
	if dir == "" {
		return ""
	}
	origin, err := git(dir, "config", "--local", "--get", "remote.origin.url")
	if err != nil {
		return ""
	}
	m := githubRemote.FindStringSubmatch(strings.TrimSpace(string(origin)))
	if m == nil {
		return ""
	}
	branch, err := git(dir, "symbolic-ref", "-q", "refs/remotes/origin/HEAD")
	prefix := "refs/remotes/origin/"
	if err != nil {
		branch, err = git(dir, "symbolic-ref", "-q", "HEAD")
		prefix = "refs/heads/"
	}
	ref, ok := strings.CutPrefix(strings.TrimSpace(string(branch)), prefix)
	if err != nil || !ok || ref == "" {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(m[1]), ".git") + "/" + ref + "/"
}

func (c *checker) githubLinks(line string) error {
	if !strings.Contains(line, "github.com/") || !strings.Contains(line, "/blob/") {
		return nil
	}
	if c.github == nil {
		prefix := githubBranch(c.repo.gitDir)
		c.github = &prefix
	}
	if *c.github == "" {
		return nil
	}
	for _, m := range githubBlob.FindAllStringSubmatch(line, -1) {
		target, ok := strings.CutPrefix(strings.ToLower(m[1])+"/"+m[2], *c.github)
		if !ok {
			continue
		}
		file, fragment, _ := strings.Cut(strings.TrimSuffix(target, "."), "#")
		file, err := url.PathUnescape(file)
		if err != nil || !localFile(file) || !pathChars.MatchString(file) {
			continue
		}
		if err = c.checkPath(file, "github"); err != nil {
			return err
		}
		if err = c.checkSection(file, fragment); err != nil {
			return err
		}
	}
	return nil
}
