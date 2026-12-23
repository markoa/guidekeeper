package main

import (
	"bytes"
	_ "embed"
	"path"
	"strings"

	"github.com/odvcencio/gotreesitter/grammars"
)

// Use the same list in development tests and packaged binaries. The full
// upstream registry also includes grammars without definition queries.
//
//go:embed grammar.tags
var grammarTags string

var languages = loadLanguages()

func loadLanguages() map[string]*grammars.LangEntry {
	byExt := map[string]*grammars.LangEntry{}
	for _, tag := range strings.Fields(grammarTags) {
		name, ok := strings.CutPrefix(tag, "grammar_subset_")
		if !ok {
			continue
		}
		entry := grammars.DetectLanguageByName(name)
		if entry == nil {
			continue
		}
		for _, ext := range entry.Extensions {
			byExt[ext] = entry
		}
	}
	for alias, ext := range map[string]string{".jsx": ".js", ".mts": ".ts", ".cts": ".ts", ".bash": ".sh"} {
		byExt[alias] = byExt[ext]
	}
	// A header can contain C++ even in a C project. The C++ grammar
	// recognizes ordinary C declarations too.
	byExt[".hh"] = byExt[".hpp"]
	byExt[".h"] = byExt[".hpp"]
	return byExt
}

func languageFor(file string, src []byte) *grammars.LangEntry {
	if path.Base(file) == "CMakeLists.txt" {
		return languages[".cmake"]
	}
	ext := path.Ext(file)
	switch ext {
	case ".hh":
		if bytes.HasPrefix(bytes.TrimSpace(src), []byte("<?hh")) {
			return languages[".hack"]
		}
	case ".m":
		// Objective-C and MATLAB share .m. Only choose a parser with
		// positive evidence. An ambiguous file cannot prove a name absent.
		for line := range bytes.SplitSeq(src, []byte("\n")) {
			line = bytes.TrimSpace(line)
			if bytes.HasPrefix(line, []byte("function ")) || bytes.HasPrefix(line, []byte("classdef ")) {
				return grammars.DetectLanguageByName("matlab")
			}
			for _, prefix := range []string{"#import ", "@interface ", "@implementation ", "@protocol "} {
				if bytes.HasPrefix(line, []byte(prefix)) {
					return grammars.DetectLanguageByName("objc")
				}
			}
		}
		return nil
	}
	return languages[ext]
}

func sourceFile(file string) bool {
	return languages[path.Ext(file)] != nil || path.Base(file) == "CMakeLists.txt"
}

// Some inferred tags omit common declarations or capture the wrong
// identifier. Only match definitions, never calls or parameter names.
func definitionQuery(entry *grammars.LangEntry) string {
	q := grammars.ResolveTagsQuery(*entry)
	switch entry.Name {
	case "kotlin":
		// A class with a primary constructor may have no class body.
		q += "\n" + `(class_declaration "class" (type_identifier) @name) @definition.class`
	case "commonlisp":
		q += "\n" + `(defun_header function_name: (sym_lit) @name) @definition.function`
	case "r":
		// In R the name belongs to the assignment, outside the function.
		return `(binary_operator (identifier) @name ["<-" "=" "<<-"] (function_definition)) @definition.function`
	case "templ":
		q += "\n" + `(component_declaration (component_identifier) @name) @definition.function`
	case "elixir":
		q += "\n" + `(call (identifier) @_head (arguments . (identifier) @name) (#any-of? @_head "def" "defp" "defmacro")) @definition.function`
	case "odin":
		q += "\n" + `(procedure_declaration (identifier) @name) @definition.function`
	case "prisma":
		q += "\n" + `(model_declaration (identifier) @name) @definition.type`
	case "teal":
		q += "\n" + `(function_statement (identifier) @name) @definition.function`
	case "tlaplus":
		q += "\n" + `(operator_definition . (identifier) @name) @definition.function`
	case "objc":
		q += "\n" + `(class_interface . (identifier) @name) @definition.class`
	case "c", "cpp":
		q += "\n" + `(declaration (function_declarator (identifier) @name)) @definition.function
(function_definition (pointer_declarator (function_declarator (identifier) @name))) @definition.function`
	}
	return q
}
