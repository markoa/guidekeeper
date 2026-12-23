package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewEvidence(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "fixture")
	dir := fixture(t, map[string]string{
		"AGENTS.md": "`setup()` is defined in `./app.py`.\n\nA second claim about `./app.py`.\n\nUnrelated text.",
		"app.py":    "def setup(): pass\n", "other.py": "def setup(): pass\n",
		"guidekeeper.toml": "[semantic]\nmax_paragraphs=1\nmodel='demo'",
	})
	gitTest(t, dir, "init", "-qb", "main")
	base := commit(t, dir)
	writeFile(t, filepath.Join(dir, "app.py"), "def new_name(): pass\n")
	writeFile(t, filepath.Join(dir, "other.py"), "def unrelated(): pass\n")
	commit(t, dir)
	calls := 0
	check := &review{Omitted: map[string]int{}, request: func(p evidence, model, key string) ([]verdict, error) {
		calls++
		if key != "fixture" || model != "demo" || len(p.Diffs) != 1 || !strings.Contains(p.Diffs["app.py"], "+def new_name") || len(p.Paragraphs) != 1 || p.Paragraphs[0].ID != "AGENTS.md:1" {
			t.Fatalf("%+v", p)
		}
		return []verdict{{"AGENTS.md:1", "The function was renamed."}}, nil
	}}
	issues, err := inspect(dir, options{diff: base, review: check})
	if err != nil || check.Error != nil || calls != 1 || check.Checked != 1 || check.Omitted["paragraph limit"] != 1 || len(issues) != 2 || issues[1].Severity != "advisory" {
		t.Fatalf("%v %+v %+v", err, check, issues)
	}
	check.request = func(evidence, string, string) ([]verdict, error) {
		return []verdict{{"AGENTS.md:3", "Not submitted."}}, nil
	}
	issues, err = inspect(dir, options{diff: base, review: check})
	if err != nil || check.Error == nil || len(issues) != 1 {
		t.Fatalf("%v %+v %+v", err, check, issues)
	}
}

func TestBareSymbolLinksToReviewWithoutStaticIssue(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "fixture")
	dir := fixture(t, map[string]string{
		"README.md":  "Call `open_session()` to start.",
		"session.py": "def open_session(): pass\n",
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "session.py"), "def new_session(): pass\n")
	check := &review{Omitted: map[string]int{}, request: func(p evidence, model, key string) ([]verdict, error) {
		if len(p.Diffs) != 1 || !strings.Contains(p.Diffs["session.py"], "-def open_session") {
			t.Fatalf("unexpected evidence: %+v", p)
		}
		return nil, nil
	}}
	got, err := inspect(dir, options{diff: "HEAD", review: check})
	if err != nil || len(got) != 0 || check.Checked != 1 || check.Error != nil {
		t.Fatalf("%v %+v %+v", err, check, got)
	}
}

func TestReviewFailurePreservesStaticIssues(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	dir := fixture(t, map[string]string{"AGENTS.md": "Read `./new.py` and `./missing.py`.\n", "missing.py": "x=1"})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	gitTest(t, dir, "rm", "missing.py")
	writeFile(t, filepath.Join(dir, "new.py"), "x=1")
	var out, stderr bytes.Buffer
	code := run([]string{dir, "--diff", "HEAD", "--semantic", "--format", "json"}, &out, &stderr)
	var result struct {
		Issues []issue
		review
	}
	if code != 2 || json.Unmarshal(out.Bytes(), &result) != nil || result.Error == nil || !strings.Contains(*result.Error, "OPENAI_API_KEY") || len(result.Issues) != 1 {
		t.Fatalf("%d %s %s", code, &out, &stderr)
	}
}

func TestDecodeReview(t *testing.T) {
	input := `{"choices":[{"finish_reason":"stop","message":{"content":"{\"issues\":[]}"}}]}`
	if _, err := decodeReview(strings.NewReader(input)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"{}", strings.Replace(input, "stop", "length", 1), strings.Replace(input, "issues", "missing", 1)} {
		if _, err := decodeReview(strings.NewReader(bad)); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestSemanticDiffUsesWorkingFiles(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "fixture")
	dir := fixture(t, map[string]string{
		"AGENTS.md": "See `./a.py` and `./b.py`.", "a.py": "x=1\n",
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	writeFile(t, filepath.Join(dir, "a.py"), "x=2\n")
	gitTest(t, dir, "add", "a.py")
	writeFile(t, filepath.Join(dir, "a.py"), "x=3\n")
	writeFile(t, filepath.Join(dir, "b.py"), "y=4\n")
	writeFile(t, filepath.Join(dir, "private.py"), "unrelated")
	check := &review{Omitted: map[string]int{}, request: func(p evidence, model, key string) ([]verdict, error) {
		if len(p.Diffs) != 2 || !strings.Contains(p.Diffs["a.py"], "+x=3") || !strings.Contains(p.Diffs["b.py"], "+y=4") {
			t.Fatalf("unexpected evidence: %+v", p)
		}
		return nil, nil
	}}
	got, err := inspect(dir, options{diff: "HEAD", review: check})
	if err != nil || len(got) != 0 || check.Checked != 1 || check.Error != nil {
		t.Fatalf("%v %+v %+v", err, check, got)
	}
}
