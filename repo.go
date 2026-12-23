package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/pelletier/go-toml/v2"
)

const maxFile = 2_000_000

var defaults = []string{"**/AGENTS.md", "**/CLAUDE.md", "**/COPILOT_INSTRUCTIONS.md", "**/.github/copilot-instructions.md", "**/.cursor/rules/**", "README.md", "docs/**/*.md"}

type config struct {
	Semantic      semanticConfig `toml:"semantic"`
	Include       []string       `toml:"include"`
	IgnoreSymbols []string       `toml:"ignore_symbols"`
}

type repository struct {
	files, dirs map[string]bool
	read        func(string) ([]byte, error)
	ignores     []ignoreRule
	gitDir      string
}

func newRepository(read func(string) ([]byte, error)) *repository {
	return &repository{files: map[string]bool{}, dirs: map[string]bool{".": true}, read: read}
}

func (r *repository) add(name string) {
	r.files[name] = true
	for parent := path.Dir(name); !r.dirs[parent]; parent = path.Dir(parent) {
		r.dirs[parent] = true
	}
}

func (r *repository) documents() (config, []string, error) {
	cfg := config{Include: slices.Clone(defaults), Semantic: semanticConfig{Provider: "openai", Model: "gpt-5-mini", Limit: 15}}
	if r.files["guidekeeper.toml"] {
		data, err := r.read("guidekeeper.toml")
		if err != nil {
			return cfg, nil, err
		}
		if data == nil {
			return cfg, nil, errors.New("guidekeeper.toml exceeds file limit")
		}
		if err := toml.Unmarshal(data, &cfg); err != nil {
			return cfg, nil, fmt.Errorf("guidekeeper.toml: %w", err)
		}
	}
	for _, pat := range cfg.Include {
		if !doublestar.ValidatePattern(pat) {
			return cfg, nil, fmt.Errorf("invalid include glob %q", pat)
		}
	}
	var docs []string
	for name := range r.files {
		for _, pat := range cfg.Include {
			if doublestar.MatchUnvalidated(pat, name) {
				docs = append(docs, name)
				break
			}
		}
	}
	slices.Sort(docs)
	return cfg, docs, nil
}

// Use Git's index and exclusions when possible. Ordinary directories and
// installations without Git use the same scanner over a filesystem walk.
func workingTree(dir string, requireGit bool, visit func(*repository) error) error {
	gitDir := ""
	if _, err := exec.LookPath("git"); err == nil {
		if top, err := git(dir, "rev-parse", "--show-toplevel"); err == nil {
			dir = strings.TrimRight(string(top), "\r\n")
			gitDir = dir
		}
	}
	if requireGit && gitDir == "" {
		return errors.New("--diff requires Git and a repository")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	r := newRepository(func(name string) ([]byte, error) {
		f, err := root.Open(filepath.FromSlash(name))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
		if len(data) > maxFile {
			return nil, nil
		}
		return data, err
	})
	r.gitDir = gitDir
	if gitDir != "" {
		if err := r.indexGit(root); err != nil {
			return err
		}
	} else if err := r.walk(root); err != nil {
		return err
	}
	return visit(r)
}

func (r *repository) indexGit(root *os.Root) error {
	data, err := git(r.gitDir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return err
	}
	// A tracked directory can have been replaced with a symlink locally.
	safe := map[string]bool{".": true}
	for _, raw := range bytes.Split(data, []byte{0}) {
		name := string(raw)
		if !fs.ValidPath(name) {
			continue
		}
		parent := "."
		for _, part := range strings.Split(name, "/") {
			if !safe[parent] {
				break
			}
			parent = path.Join(parent, part)
			if _, known := safe[parent]; known {
				continue
			}
			info, err := root.Lstat(filepath.FromSlash(parent))
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			safe[parent] = err == nil && info.IsDir()
			if parent == name && err == nil && info.Mode().IsRegular() {
				r.add(name)
			}
		}
	}
	return r.loadIgnores()
}

func (r *repository) walk(root *os.Root) error {
	return fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name != "." && (d.Name() == ".git" || r.ignored(name, d.IsDir())) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			r.dirs[name] = true
			file := path.Join(name, ".gitignore")
			info, err := root.Lstat(filepath.FromSlash(file))
			if err == nil && info.Mode().IsRegular() {
				return r.loadIgnore(file)
			}
		} else if d.Type().IsRegular() {
			r.add(name)
		}
		return nil
	})
}
