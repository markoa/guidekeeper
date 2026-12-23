package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

type semanticConfig struct {
	Provider string `toml:"provider"`
	Model    string `toml:"model"`
	Limit    int    `toml:"max_paragraphs"`
}

type paragraph struct {
	ID    string   `json:"id"`
	Claim string   `json:"claim"`
	Files []string `json:"linked_files"`
}
type evidence struct {
	Paragraphs []paragraph       `json:"paragraphs"`
	Diffs      map[string]string `json:"diffs"`
}
type verdict struct{ ID, Reason string }
type reviewer func(evidence, string, string) ([]verdict, error)

type review struct {
	Checked int            `json:"semantic_checked"`
	Omitted map[string]int `json:"semantic_omitted"`
	Error   *string        `json:"semantic_error"`
	request reviewer
}

func (c *checker) patch(file string) (string, error) {
	if c.delta.untracked[file] {
		data, err := c.repo.read(file)
		if err != nil || data == nil || bytes.IndexByte(data, 0) >= 0 {
			return "", err
		}
		return "New file: " + file + "\n+" + strings.ReplaceAll(string(data), "\n", "\n+"), nil
	}
	args := []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", "--unified=3", c.delta.base}
	if c.delta.head != "" {
		args = append(args, c.delta.head)
	}
	args = append(args, "--", file)
	data, err := git(c.repo.gitDir, args...)
	return string(data), err
}

// Keep whole diffs or omit the paragraph. A truncated patch can reverse
// the meaning of a change.
func (c *checker) prepare(limit int) (evidence, error) {
	payload := evidence{Diffs: map[string]string{}}
	omitted := c.review.Omitted
	for _, b := range c.selected {
		if len(payload.Paragraphs) >= limit {
			omitted["paragraph limit"]++
			continue
		}
		if utf8.RuneCountInString(b.text) > 4000 {
			omitted["oversized paragraph"]++
			continue
		}
		row := paragraph{ID: fmt.Sprintf("%s:%d", b.doc, b.first), Claim: b.text}
		additions := map[string]string{}
		tooLarge := false
		for _, file := range b.paths {
			if _, ok := payload.Diffs[file]; !ok {
				patch, err := c.patch(file)
				if err != nil {
					return payload, err
				}
				if patch == "" {
					continue
				}
				if len(patch) > 20000 {
					tooLarge = true
					break
				}
				additions[file] = patch
			}
			row.Files = append(row.Files, file)
		}
		if tooLarge {
			omitted["oversized diff"]++
			continue
		}
		if len(row.Files) == 0 {
			continue
		}
		for name, diff := range additions {
			payload.Diffs[name] = diff
		}
		payload.Paragraphs = append(payload.Paragraphs, row)
		data, err := json.Marshal(payload)
		if err != nil {
			return payload, err
		}
		if len(data) > 48000 {
			payload.Paragraphs = payload.Paragraphs[:len(payload.Paragraphs)-1]
			for file := range additions {
				delete(payload.Diffs, file)
			}
			omitted["input limit"]++
		}
	}
	return payload, nil
}

func (c *checker) reviewClaims() error {
	cfg := c.cfg.Semantic
	if cfg.Provider != "openai" || cfg.Model == "" || cfg.Limit < 1 || cfg.Limit > 100 {
		return errors.New("semantic settings need provider=openai, a model name and max_paragraphs from 1 to 100")
	}
	payload, err := c.prepare(cfg.Limit)
	if err != nil || len(payload.Paragraphs) == 0 {
		return err
	}
	key := os.Getenv("OPENAI_API_KEY")
	if key == "" {
		return errors.New("--semantic needs OPENAI_API_KEY for the selected paragraphs")
	}
	results, err := c.review.request(payload, cfg.Model, key)
	if err != nil {
		return err
	}
	lookup := map[string]block{}
	for _, b := range c.selected {
		lookup[fmt.Sprintf("%s:%d", b.doc, b.first)] = b.block
	}
	sent := map[string]bool{}
	for _, row := range payload.Paragraphs {
		sent[row.ID] = true
	}
	var extra []issue
	for _, result := range results {
		if !sent[result.ID] || strings.TrimSpace(result.Reason) == "" || utf8.RuneCountInString(result.Reason) > 800 {
			return errors.New("invalid semantic finding or unknown paragraph ID")
		}
		delete(sent, result.ID)
		b := lookup[result.ID]
		extra = append(extra, issue{Path: b.doc, Line: b.first, Code: "stale-rule", Severity: "advisory", Message: strings.Join(strings.Fields(result.Reason), " ")})
	}
	c.review.Checked = len(payload.Paragraphs)
	c.issues = append(c.issues, extra...)
	return nil
}
