package main

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/pmezard/go-difflib/difflib"
)

func set(words string) map[string]bool {
	s := map[string]bool{}
	for _, x := range strings.Fields(words) {
		s[x] = true
	}
	return s
}

var decls = set("function_declaration function_signature generator_function_declaration function_definition function_item method_declaration method_definition method_signature abstract_method_signature class_declaration abstract_class_declaration class_definition interface_declaration type_alias_declaration enum_declaration type_spec type_item struct_item enum_item trait_item union_item const_item static_item const_spec var_spec variable_declarator")
var ids = set("identifier type_identifier field_identifier property_identifier constant shorthand_property_identifier_pattern")

// Move 2024 lets a single module run to EOF. The grammar expects braces.
var moveModule = regexp.MustCompile(`(?m)^([ \t]*module[ \t]+\w+::\w+[ \t]*);`)

func symbols(file string, src []byte, strict bool) map[string]bool {
	grammar := languageFor(file, src)
	if grammar == nil || len(src) == 0 || bytes.IndexByte(src, 0) >= 0 {
		return nil
	}
	// Go inserts a semicolon at EOF even without a final newline.
	if grammar.Name == "go" && src[len(src)-1] != '\n' {
		src = append(src, '\n')
	}
	if grammar.Name == "move" && moveModule.Match(src) {
		src = append(moveModule.ReplaceAll(src, []byte("$1{")), '\n', '}', '\n')
	}
	l := grammar.Language()
	tr, err := ts.NewParser(l).ParseStrict(src)
	if tr != nil {
		defer tr.Release()
	}
	if err != nil || tr == nil || tr.RootNode() == nil || (strict && tr.RootNode().HasError()) {
		return nil
	}
	tagger, err := ts.NewTagger(l, definitionQuery(grammar))
	if err != nil {
		return nil
	}
	names := map[string]bool{}
	for _, tag := range tagger.TagTree(tr) {
		if strings.HasPrefix(tag.Kind, "definition.") && tag.Name != "" {
			names[tag.Name] = true
		}
	}
	// Preserve declarations such as arrow functions and Python assignments
	// that the original six parsers recognized beyond the tag queries.
	switch grammar.Name {
	case "go", "javascript", "python", "rust", "typescript", "tsx":
		collectDeclarations(tr.RootNode(), l, src, names)
	}
	return names
}

func collectDeclarations(root *ts.Node, l *ts.Language, src []byte, names map[string]bool) {
	todo := []*ts.Node{root}
	for len(todo) > 0 {
		n := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if n == nil {
			continue
		}
		for i := 0; i < n.NamedChildCount(); i++ {
			todo = append(todo, n.NamedChild(i))
		}
		kind := n.Type(l)
		var name *ts.Node
		if decls[kind] {
			name = n.ChildByFieldName("name", l)
		}
		if kind == "assignment" {
			name = n.ChildByFieldName("left", l)
		}
		if name != nil && ids[name.Type(l)] {
			names[string(src[name.StartByte():name.EndByte()])] = true
		}
	}
}

var symbolName = regexp.MustCompile(`^([A-Za-z_]\w*)(?:\(\))?$`)
var elixirSymbol = regexp.MustCompile(`^(?:[A-Z]\w*\.)*([a-z_]\w*[!?]?)(?:/\d+|\(\))?$`)
var extendedSymbol = regexp.MustCompile(`^([A-Za-z_][\w-]*[!?]?)(?:\(\))?$`)

// Match the local name in the named file. A qualification or Elixir
// arity helps identify a reference but is not checked as a signature.
func documentedName(text, file string) string {
	grammar := languages[path.Ext(file)]
	pattern := symbolName
	if grammar != nil {
		switch grammar.Name {
		case "elixir":
			if m := elixirSymbol.FindStringSubmatch(text); m != nil {
				return m[1]
			}
		case "ruby", "clojure", "commonlisp", "scheme", "powershell", "bash", "fish", "julia":
			pattern = extendedSymbol
		}
	}
	if m := pattern.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

var symbolFirst = regexp.MustCompile(`(?i)^\s*(?:is\s+|are\s+)?(?:defined|declared|exported|implemented)\s+(?:in|by|from)\s*$`)
var fileFirst = regexp.MustCompile(`(?i)^\s*(?:defines|declares|exports|implements)\s+(?:(?:the\s+)?(?:function|class|type|symbol)\s+)?$`)

func (c *checker) declarations(line string, tokens []token) error {
	for i := 1; i < len(tokens); i++ {
		a, b := tokens[i-1], tokens[i]
		between := line[a.end:b.start]
		switch {
		case fileFirst.MatchString(between):
			a, b = b, a
		case symbolFirst.MatchString(between):
		default:
			continue
		}
		name := documentedName(a.value, b.value)
		if name == "" || !sourceFile(b.value) || !pathChars.MatchString(strings.ReplaceAll(b.value, " ", "")) || placeholder.MatchString(b.value) {
			continue
		}
		if c.delta != nil {
			c.scoped[name] = true
		}
		if slices.Contains(c.cfg.IgnoreSymbols, name) {
			continue
		}
		files := candidates(c.doc, b.value, "inline")
		c.linkChanges(files, false)
		files = slices.DeleteFunc(files, func(f string) bool { return !c.repo.files[f] })
		if len(files) != 1 {
			continue
		}
		file := files[0]
		if _, ok := c.declared[file]; !ok {
			data, err := c.repo.read(file)
			if err != nil {
				return err
			}
			c.declared[file] = symbols(file, data, true)
		}
		if names := c.declared[file]; names != nil && !names[name] {
			c.report("dead-symbol", name+" not declared in "+file)
			if suggestion := closestSymbol(name, names, c.cfg.IgnoreSymbols); suggestion != "" {
				c.issues[len(c.issues)-1].Hint = "did you mean " + suggestion + "?"
			}
		}
	}
	return nil
}

// A near tie is ambiguous. For example, test_it and test_it2V2 are
// both plausible replacements for test_it2.
func closestSymbol(name string, names map[string]bool, ignored []string) string {
	const minSimilarity = 0.62
	const minLead = 0.05
	var best string
	var score, second float64
	matcher := difflib.NewMatcher(nil, strings.Split(name, ""))
	for candidate := range names {
		if slices.Contains(ignored, candidate) {
			continue
		}
		matcher.SetSeq1(strings.Split(candidate, ""))
		if matcher.RealQuickRatio() < minSimilarity || matcher.QuickRatio() < minSimilarity {
			continue
		}
		ratio := matcher.Ratio()
		if ratio > score {
			best, score, second = candidate, ratio, score
		} else if ratio > second {
			second = ratio
		}
	}
	if score < minSimilarity || score-second < minLead {
		return ""
	}
	return best
}
