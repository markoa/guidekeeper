package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type issue struct {
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

const guide = "AGENTS.md"

var inlinePath = regexp.MustCompile("`([a-zA-Z0-9_.+/-]+/[a-zA-Z0-9_.+/-]+)`")

func scan(dir string) ([]issue, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	issues := []issue{}
	info, err := root.Lstat(guide)
	if errors.Is(err, os.ErrNotExist) {
		return issues, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 2_000_000 {
		return issues, nil
	}

	data, err := fs.ReadFile(root.FS(), guide)
	if err != nil {
		return nil, err
	}

	for i, line := range bytes.Split(data, []byte("\n")) {
		for _, match := range inlinePath.FindAllStringSubmatch(string(line), -1) {
			target := match[1]
			missing, err := missingPath(root, target)
			if err != nil {
				return nil, err
			}
			if missing {
				issues = append(issues, issue{
					Path: guide, Line: i + 1, Code: "dead-path",
					Message: target + " does not exist", Severity: "error",
				})
			}
		}
	}
	return issues, nil
}

func missingPath(root *os.Root, target string) (bool, error) {
	if !filepath.IsLocal(target) {
		return false, nil
	}
	// Without ./, require a known directory so imports like net/http
	// don't turn into broken paths.
	first, _, _ := strings.Cut(target, "/")
	if first != "." {
		if strings.Contains(first, ".") {
			return false, nil
		}
		info, err := root.Lstat(first)
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		if err != nil || !info.IsDir() {
			return false, err
		}
	}
	_, err := root.Lstat(filepath.FromSlash(target))
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	return false, err
}
