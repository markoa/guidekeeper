package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"path"
	"strings"
)

// A guide can name a Go package tree (internal/...) or a function
// (pkg/fs.Unzip). Require source evidence before dismissing a missing path.
func (c *checker) goReference(options []string) (bool, error) {
	for _, candidate := range options {
		if dir, ok := strings.CutSuffix(candidate, "/..."); ok {
			if c.repo.dirs[dir] {
				for file := range c.repo.files {
					if strings.HasPrefix(file, dir+"/") && strings.HasSuffix(file, ".go") {
						c.linkChanges([]string{dir}, false)
						return true, nil
					}
				}
			}
			continue
		}
		ext := path.Ext(candidate)
		if len(ext) < 2 || !gotoken.IsExported(ext[1:]) || !gotoken.IsIdentifier(ext[1:]) || localFile(candidate) {
			continue
		}
		dir := strings.TrimSuffix(candidate, ext)
		if !c.repo.dirs[dir] {
			continue
		}
		name := ext[1:]
		for file := range c.repo.files {
			if !strings.HasSuffix(file, ".go") || path.Dir(file) != dir {
				continue
			}
			data, err := c.repo.read(file)
			if err != nil {
				return false, err
			}
			if !bytes.Contains(data, []byte(name)) {
				continue
			}
			src, err := parser.ParseFile(gotoken.NewFileSet(), file, data, parser.SkipObjectResolution)
			if err != nil {
				continue
			}
			for _, decl := range src.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
					c.linkChanges([]string{file}, false)
					return true, nil
				}
			}
		}
	}
	return false, nil
}
