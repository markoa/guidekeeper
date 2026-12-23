package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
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

// Read Git objects directly. Checkout filters, hooks, the index and the
// developer's working files have no part in either side of a PR scan.
func snapshot(dir, rev string, visit func(*repository) error) error {
	listing, err := git(dir, "ls-tree", "-rz", rev)
	if err != nil {
		return err
	}
	objects := map[string]string{}
	for row := range bytes.SplitSeq(listing, []byte{0}) {
		meta, name, ok := strings.Cut(string(row), "\t")
		if !ok || !strings.HasPrefix(meta, "100") || !fs.ValidPath(name) {
			continue
		}
		objects[name] = strings.Fields(meta)[2]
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
	for name := range objects {
		r.add(name)
	}
	if err := r.loadIgnores(); err != nil {
		return err
	}
	return visit(r)
}
