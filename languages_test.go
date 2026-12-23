package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the real documentation checker and each parser together.
// Shared extensions have separate examples for each language.
var examples = []struct{ language, file, name, source string }{
	{"apex", "User.cls", "Account", "public class Account {}"},
	{"arduino", "app.ino", "blink", "void blink() {}"},
	{"bash", "start.sh", "launch", "launch() { echo hello; }"},
	{"bitbake", "recipe.bb", "do_build", "do_build() {\n    echo hello\n}"},
	{"c", "lib.c", "greet", "int greet(void) { return 1; }"},
	{"c_sharp", "Lib.cs", "Greet", "class Lib { public void Greet() {} }"},
	{"cairo", "lib.cairo", "greet", "fn greet() -> felt252 { 1 }"},
	{"capnp", "api.capnp", "Account", "@0xb9c6f99ebf805f2c;\nstruct Account { id @0 :UInt32; }"},
	{"circom", "lib.circom", "double", "function double(x) { return x + x; }"},
	{"clojure", "core.clj", "greet", "(defn greet [name] name)"},
	{"cmake", "CMakeLists.txt", "greet", "function(greet)\n  message(hello)\nendfunction()"},
	{"commonlisp", "lib.lisp", "greet", "(defun greet (name) name)"},
	{"cpp", "lib.cpp", "greet", "int greet() { return 1; }"},
	{"crystal", "lib.cr", "Account", "class Account\nend"},
	{"cuda", "lib.cu", "sample", "__global__ void sample() {}"},
	{"d", "lib.d", "greet", "int greet() { return 1; }"},
	{"dart", "lib.dart", "greet", "String greet(String name) => name;"},
	{"elixir", "user.ex", "greet", "defmodule Account do\n  def greet(name), do: name\nend"},
	{"erlang", "user.erl", "greet", "-module(user).\ngreet(Name) -> Name."},
	{"faust", "lib.dsp", "double", "double(x) = x+x;\nprocess = double;"},
	{"fish", "lib.fish", "greet", "function greet\n    echo hello\nend"},
	{"fsharp", "lib.fs", "greet", "module Account\nlet greet name = name"},
	{"gdscript", "app.gd", "greet", "func greet():\n    pass"},
	{"gleam", "lib.gleam", "greet", "pub fn greet() { 1 }"},
	{"glsl", "lib.glsl", "greet", "float greet() { return 1.0; }"},
	{"go", "lib.go", "Greet", "package lib\nfunc Greet() {}"},
	{"graphql", "api.graphql", "Account", "type Account { id: ID! }"},
	{"groovy", "lib.groovy", "Account", "class Account {}"},
	{"hack", "lib.hh", "greet", "<?hh\nfunction greet(): void {}"},
	{"hare", "lib.ha", "greet", "export fn greet() void = void;"},
	{"haxe", "Lib.hx", "Account", "class Account {}"},
	{"hcl", "lib.tf", "region", "variable \"region\" {\n  type = string\n}"},
	{"hlsl", "lib.hlsl", "greet", "float greet() { return 1.0; }"},
	{"java", "Lib.java", "greet", "class Lib { public void greet() {} }"},
	{"javascript", "lib.js", "greet", "export function greet() {}"},
	{"julia", "lib.jl", "Account", "module Account\nend"},
	{"kotlin", "lib.kt", "greet", "fun greet(name: String): String = name"},
	{"lua", "lib.lua", "greet", "function greet(name) return name end"},
	{"luau", "lib.luau", "greet", "function greet(name: string) return name end"},
	{"matlab", "greet.m", "greet", "function greet()\n  disp('Hello')\nend"},
	{"mojo", "lib.mojo", "greet", "fn greet():\n    pass"},
	{"move", "lib.move", "greet", "module 0x1::account { public fun greet() {} }"},
	{"objc", "lib.m", "greet", "#import <Foundation/Foundation.h>\nvoid greet(void) {}"},
	{"ocaml", "lib.ml", "greet", "let greet name = name"},
	{"odin", "lib.odin", "Color", "package lib\nColor :: enum { Red, Blue }"},
	{"php", "lib.php", "greet", "<?php function greet($name) { return $name; }"},
	{"powershell", "lib.ps1", "Greet", "function Greet { Write-Output 'Hello' }"},
	{"prisma", "schema.prisma", "Color", "enum Color {\n  RED\n  BLUE\n}"},
	{"proto", "api.proto", "Account", "syntax = \"proto3\";\nmessage Account { int32 id = 1; }"},
	{"puppet", "lib.pp", "account", "class account {}"},
	{"python", "lib.py", "greet", "def greet(name):\n    return name"},
	{"r", "lib.R", "greet", "greet <- function(name) { name }"},
	{"ruby", "lib.rb", "greet", "def greet(name)\n  name\nend"},
	{"rust", "lib.rs", "greet", "pub fn greet() {}"},
	{"scala", "Lib.scala", "greet", "object Lib { def greet(): Int = 1 }"},
	{"scheme", "lib.scm", "greet", "(define (greet name) name)"},
	{"solidity", "lib.sol", "Account", "contract Account {}"},
	{"sql", "schema.sql", "accounts", "CREATE TABLE accounts (id INTEGER);"},
	{"squirrel", "lib.nut", "greet", "function greet() { return 1; }"},
	{"starlark", "lib.bzl", "greet", "def greet(name):\n    return name"},
	{"swift", "lib.swift", "greet", "func greet(_ name: String) -> String { return name }"},
	{"teal", "lib.tl", "Color", "local enum Color\n  \"red\"\n  \"blue\"\nend"},
	{"templ", "app.templ", "Greet", "package views\n\ntempl Greet() {\n <p>Hello</p>\n}"},
	{"thrift", "api.thrift", "Account", "struct Account { 1: i32 id }"},
	{"tlaplus", "Lib.tla", "Double", "---- MODULE Lib ----\nDouble[x \\in 1..10] == x + x\n===="},
	{"tsx", "lib.tsx", "Greet", "function Greet() { return <p>Hello</p> }"},
	{"typescript", "lib.ts", "Account", "export interface Account { id: number }"},
	{"v", "lib.v", "greet", "module lib\npub fn greet() {}"},
	{"vhdl", "lib.vhd", "Account", "entity Account is\nend entity Account;"},
	{"wgsl", "lib.wgsl", "greet", "fn greet() -> i32 { return 1; }"},
	{"zig", "lib.zig", "greet", "pub fn greet() void {}"},
	{"odin", "lib.odin", "greet", "package lib\ngreet :: proc() {}"},
	{"prisma", "schema.prisma", "User", "model User {\n  id Int @id\n}"},
	{"teal", "lib.tl", "greet", "local function greet(): string\n   return \"hello\"\nend"},
	{"matlab", "lib.m", "greet", "function result = greet(name)\n result = name;\nend"},
	{"julia", "lib.jl", "greet", "function greet(name)\n return name\nend"},
	{"elixir", "lib.ex", "greet", "defmodule User do\n def greet, do: :ok\nend"},
	{"cpp", "lib.h", "greet", "int greet(int i);"},
	{"c", "lib.c", "greet", "char *greet(int i) {return 0;}"},
	{"r", "lib.r", "greet", "greet = function() 1"},
	{"groovy", "lib.groovy", "greet", "def greet(name) {return name}"},
	{"bash", "lib.bash", "greet", "function greet { echo hi; }"},
	{"php", "lib.php", "greet", "<?php class User { public function greet() {} }"},
	{"tlaplus", "lib.tla", "Double", "---- MODULE Lib ----\nDouble(x) == x + x\n===="},
	{"lua", "lib.lua", "greet", "local function greet() end"},
	{"zig", "lib.zig", "greet", "pub fn greet() void {}"},
	{"scala", "lib.scala", "Account", "case class Account(name: String)"},
	{"objc", "lib.m", "Account", "@interface Account : NSObject\n@end"},
}

func TestLanguageCoverage(t *testing.T) {
	t.Setenv("PATH", "")
	tested := map[string]bool{}
	for _, ex := range examples {
		tested[ex.language] = true
		t.Run(ex.language, func(t *testing.T) {
			src := ex.source + "\n"
			entry := languageFor(ex.file, []byte(src))
			if entry == nil || entry.Name != ex.language {
				t.Fatalf("wrong parser for %s", ex.file)
			}
			guide := fmt.Sprintf("`%s` defines `%s`.\n`%s` defines `MissingName`.", ex.file, ex.name, ex.file)
			dir := fixture(t, map[string]string{ex.file: src, "AGENTS.md": guide})
			expectIssues(t, dir, "AGENTS.md:2 dead-symbol")
		})
	}
	for _, tag := range strings.Fields(grammarTags) {
		if name, ok := strings.CutPrefix(tag, "grammar_subset_"); ok && !tested[name] {
			t.Errorf("no fixture for %s", name)
		}
	}
}

func TestLanguageRenames(t *testing.T) {
	// Change the source only. The same guide must be clean at the base
	// revision and identify each renamed declaration in the current tree.
	files := map[string]string{}
	var guide strings.Builder
	var paths []string
	for _, ex := range examples {
		file := fmt.Sprintf("examples/%d/%s", len(paths), ex.file)
		paths = append(paths, file)
		files[file] = ex.source + "\n"
		fmt.Fprintf(&guide, "See `%s` defined in `%s`.\n", ex.name, file)
	}
	files["AGENTS.md"] = guide.String()
	dir := fixture(t, files)
	gitTest(t, dir, "init", "-q")
	commit(t, dir)
	for i, ex := range examples {
		updated := strings.ReplaceAll(files[paths[i]], ex.name, ex.name+"2")
		writeFile(t, filepath.Join(dir, paths[i]), updated)
	}
	got, err := inspect(dir, options{diff: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int]issue{}
	for _, item := range got {
		lines[item.Line] = item
	}
	for i, ex := range examples {
		item := lines[i+1]
		if item.Code != "dead-symbol" || !strings.Contains(item.Message, paths[i]) || item.Hint != "did you mean "+ex.name+"2?" {
			t.Errorf("%s (%s): %+v", ex.language, ex.file, item)
		}
	}
	if len(got) != len(examples) {
		t.Errorf("got %d issues, want %d", len(got), len(examples))
	}
}
