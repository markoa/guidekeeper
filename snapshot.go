package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"time"
)

func revision(dir, ref string) (string, error) {
	data, err := git(dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("cannot resolve %q: %w", ref, err)
	}
	return strings.TrimSpace(string(data)), nil
}

// Read the merge base directly from Git without checking out its files.
func snapshot(dir, rev string, visit func(*repository) error) error {
	listing, err := git(dir, "ls-tree", "-rz", rev)
	if err != nil {
		return err
	}
	objects := map[string]string{}
	links := map[string]string{}
	var modules []string
	for row := range bytes.SplitSeq(listing, []byte{0}) {
		meta, name, ok := strings.Cut(string(row), "\t")
		if !ok || !fs.ValidPath(name) {
			continue
		}
		switch {
		case strings.HasPrefix(meta, "160000 "):
			modules = append(modules, name)
		case strings.HasPrefix(meta, "120000 "):
			links[name] = ""
			objects[name] = strings.Fields(meta)[2]
		case strings.HasPrefix(meta, "100"):
			objects[name] = strings.Fields(meta)[2]
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := gitCommand(ctx, dir, "cat-file", "--batch")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() { in.Close(); cancel(); cmd.Wait() }()
	reader := bufio.NewReader(out)
	r := newRepository(func(file string) ([]byte, error) {
		id := objects[file]
		if id == "" {
			return nil, fs.ErrNotExist
		}
		if _, err := fmt.Fprintln(in, id); err != nil {
			return nil, err
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		size, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, id+" blob ")), 10, 64)
		if err != nil || size < 0 {
			return nil, fmt.Errorf("cannot read blob %s", id)
		}
		if size > maxFile {
			_, err := io.CopyN(io.Discard, reader, size+1)
			return nil, err
		}
		data := make([]byte, size+1)
		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, err
		}
		if data[size] != '\n' {
			return nil, errors.New("invalid git cat-file response")
		}
		return data[:size], nil
	})
	r.gitDir = dir
	for _, name := range modules {
		r.addDir(name)
	}
	for name := range links {
		data, err := r.read(name)
		if err != nil {
			return err
		}
		delete(objects, name)
		if len(data) > 0 && !path.IsAbs(string(data)) {
			links[name] = path.Join(path.Dir(name), string(data))
		}
	}
	for name := range objects {
		r.add(name)
	}
	// Resolve against this Git tree, never against today's checkout.
	for name, target := range links {
		for hops := 0; target != "" && hops < 40; hops++ {
			if r.files[target] || r.dirs[target] {
				r.links[name] = true
				break
			}
			target = links[target]
		}
	}
	if err := r.loadIgnores(); err != nil {
		return err
	}
	return visit(r)
}
