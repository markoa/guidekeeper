package main

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type blockKind int

const (
	proseBlock blockKind = iota
	shellBlock
	markupBlock
	jsonBlock
	treeBlock
)

type block struct {
	doc        string
	first      int
	text       string
	kind       blockKind
	noncurrent bool
	section    string // nearest preceding heading
}

type ruleGlob struct {
	line    int
	pattern string
}

var globHeader = regexp.MustCompile(`^\s*globs?\s*:\s*`)

func frontMatter(lines []string) (int, []ruleGlob) {
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != "---" {
		return 0, nil
	}
	end := slices.Index(lines[1:], "---") + 1
	if end == 0 {
		return 0, nil
	}
	var rules []ruleGlob
	list := false
	for i, line := range lines[:end] {
		line = strings.TrimSpace(line)
		if globHeader.MatchString(line) {
			line = globHeader.ReplaceAllString(line, "")
			list = line == ""
		} else if list && strings.HasPrefix(line, "- ") {
			line = strings.TrimSpace(line[2:])
		} else {
			list = false
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			line = line[1 : len(line)-1]
		}
		for _, item := range strings.Split(line, ",") {
			if pattern := strings.Trim(strings.TrimSpace(item), "'\""); pattern != "" {
				rules = append(rules, ruleGlob{i + 1, pattern})
			}
		}
	}
	return end + 1, rules
}

// Keep source lines for diagnostics and whole paragraphs for review.
func markdown(doc string, data []byte) ([]block, []ruleGlob) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	offset, rules := frontMatter(lines)
	src := []byte(strings.Join(lines[offset:], "\n"))
	tree := goldmark.DefaultParser().Parse(text.NewReader(src))
	var blocks []block
	contextLevel := 0
	section := ""
	cursor, line := 0, offset+1
	ast.Walk(tree, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		kind := proseBlock
		switch n := node.(type) {
		case *ast.CodeBlock:
			// An indented continuation in an MkDocs admonition can be
			// parsed as code by CommonMark. Only inspect its GitHub links.
			if n.Lines().Len() == 0 || !inAdmonition(src[:n.Lines().At(0).Start]) {
				return ast.WalkSkipChildren, nil
			}
			kind = markupBlock
		case *ast.HTMLBlock:
			if n.HTMLBlockType == ast.HTMLBlockType2 {
				return ast.WalkSkipChildren, nil
			}
			kind = markupBlock
		case *ast.Heading:
			if n.Level <= contextLevel {
				contextLevel = 0
			}
			section = strings.TrimSpace(string(n.Text(src)))
			switch strings.ToLower(section) {
			case "planned", "naming history":
				contextLevel = n.Level
			}
		case *ast.Paragraph, *ast.TextBlock:
		case *ast.FencedCodeBlock:
			switch strings.ToLower(string(n.Language(src))) {
			case "bash", "sh", "shell", "zsh", "console", "shell-session":
				kind = shellBlock
			case "json":
				kind = jsonBlock
			case "", "text", "tree":
				if !bytes.Contains(n.Lines().Value(src), []byte("└── ")) {
					return ast.WalkSkipChildren, nil
				}
				kind = treeBlock
			default:
				return ast.WalkSkipChildren, nil
			}
		default:
			return ast.WalkContinue, nil
		}
		segments := node.Lines()
		if segments.Len() > 0 {
			start := segments.At(0).Start
			line += bytes.Count(src[cursor:start], []byte("\n"))
			cursor = start
			blocks = append(blocks, block{doc, line, strings.TrimSuffix(string(segments.Value(src)), "\n"), kind, contextLevel > 0, section})
		}
		return ast.WalkSkipChildren, nil
	})
	return blocks, rules
}

func agentGuide(doc string) bool {
	switch strings.ToLower(path.Base(doc)) {
	case "agents.md", "claude.md", "copilot_instructions.md", "copilot-instructions.md":
		return true
	}
	return strings.Contains("/"+doc, "/.cursor/rules/")
}

type token struct {
	value, before, after string
	start, end           int
}

func inlineCode(line string) []token {
	var result []token
	for cursor := 0; cursor < len(line); {
		i := strings.IndexByte(line[cursor:], 96)
		if i < 0 {
			break
		}
		start := cursor + i
		cursor = start
		for cursor < len(line) && line[cursor] == 96 {
			cursor++
		}
		ticks := line[start:cursor]
		i = strings.Index(line[cursor:], ticks)
		if i < 0 {
			break
		}
		end := cursor + i + len(ticks)
		result = append(result, token{strings.TrimSpace(line[cursor : cursor+i]), line[:start], line[end:], start, end})
		cursor = end
	}
	return result
}

// Examples of Markdown syntax inside code spans aren't links.
func withoutCode(line string, tokens []token) string {
	if len(tokens) == 0 {
		return line
	}
	b := []byte(line)
	for _, t := range tokens {
		for i := t.start; i < t.end; i++ {
			b[i] = ' '
		}
	}
	return string(b)
}

func inAdmonition(before []byte) bool {
	for len(before) > 0 {
		before = bytes.TrimRight(before, "\r\n")
		i := bytes.LastIndexByte(before, '\n') + 1
		line := before[i:]
		if !bytes.HasPrefix(line, []byte("    ")) && len(bytes.TrimSpace(line)) > 0 {
			return bytes.HasPrefix(line, []byte("!!! ")) || bytes.HasPrefix(line, []byte("??? "))
		}
		before = before[:i]
	}
	return false
}
