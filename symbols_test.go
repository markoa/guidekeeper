package main

import (
	"path/filepath"
	"testing"
)

func TestGrammars(t *testing.T) {
	for file, code := range map[string]string{
		"a.ts":   "type User = {}; export class Client {}",
		"a.d.ts": "export function Client(): Promise<true>;",
		"a.tsx":  "function Client() { return <div/>; }",
		"a.js":   "export const Client = () => null;",
		"a.py":   "class Client(Exception):\n    pass",
		"a.go":   "package main\nfunc Client() {}\ntype Token struct{}",
		"a.rs":   "pub enum Client { Expired }",
	} {
		names := symbols(file, []byte(code)).names
		if !names["Client"] || names["Missing"] {
			t.Errorf("%s: %v", file, names)
		}
	}
}

func TestScopedSymbols(t *testing.T) {
	dir := fixture(t, map[string]string{
		"src/main.ts": "export function different() {}", "src/other.ts": "export function runCheck() {}",
		"docs/src/main.ts": "const x = true;", "src/broken.ts": "function {",
		"docs/guide.md": "`runCheck()` is defined in `src/main.ts`.",
		"AGENTS.md": "`runCheck()` is defined in `./src/main.ts`.\n`./src/other.ts` defines `runCheck()`.\nA casual `missing()`.\n" +
			"`./src/broken.ts` defines `missing()`.\n`./src/main.ts` declares `Generated`.",
		"guidekeeper.toml": `ignore_symbols=["Generated"]`,
	})
	expectIssues(t, dir, "AGENTS.md:1 dead-symbol")
}

func TestBareReferencesStayQuiet(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md":    "Catch `TokenExpiredError`.\nCall `openSession()`.\nSee [route](start).",
		"README.md":    "Read `other.md`. Run `pytest tests/example.py`.\n\n~~~sh\nnpm run missing\n~~~",
		"package.json": "{}",
	})
	expectIssues(t, dir)
}

func TestRenameSuggestionUsesOnlyTheNamedFile(t *testing.T) {
	dir := fixture(t, map[string]string{
		"src/session.ts": "export class TokenExpiredError {}",
		"src/other.ts":   "export class TokenExpiredError {} export class TokenExpiredErr {}",
		"AGENTS.md":      "`TokenExpiredError` is defined in `./src/session.ts`.",
	})
	gitTest(t, dir, "init", "-qb", "main")
	commit(t, dir)
	expectIssues(t, dir)
	writeFile(t, filepath.Join(dir, "src/session.ts"), "export class SessionExpiredError {}")
	for _, opts := range []options{{}, {diff: "HEAD"}} {
		got, err := inspect(dir, opts)
		if err != nil || len(got) != 1 || got[0].Code != "dead-symbol" || got[0].Hint != "did you mean SessionExpiredError?" {
			t.Fatalf("%+v %v", got, err)
		}
	}
}

func TestNoSpeculativeRenameHints(t *testing.T) {
	dir := fixture(t, map[string]string{
		"app.py": "def unrelated(): pass\ndef readUser(): pass\ndef readUses(): pass\n" +
			"def buildClient(): pass\ndef test_it(): pass\ndef test_it2V2(): pass\n",
		"guidekeeper.toml": `ignore_symbols=["buildClient"]`,
		"AGENTS.md": "`./app.py` defines `open()`.\n`./app.py` defines `readUse()`.\n" +
			"`./app.py` defines `buildClients()`.\n`./app.py` defines `test_it2()`.",
	})
	got, err := scan(dir)
	if err != nil || len(got) != 4 {
		t.Fatalf("%+v %v", got, err)
	}
	for _, i := range got {
		if i.Code != "dead-symbol" || i.Hint != "" {
			t.Errorf("unexpected issue: %+v", i)
		}
	}
}

func TestLanguageSpecificNames(t *testing.T) {
	dir := fixture(t, map[string]string{
		"lib.ex":  "defmodule Accounts do\n  def create_user(name), do: name\nend\n",
		"lib.rb":  "def ready?\n  true\nend\n",
		"lib.ps1": "function New-Account { Write-Output 'OK' }\n",
		"AGENTS.md": "`Accounts.create_user/1` is defined in `lib.ex`.\n" +
			"`Accounts.update_user/1` is defined in `lib.ex`.\n" +
			"`lib.rb` defines `ready?`.\n`lib.rb` defines `absent?`.\n" +
			"`lib.ps1` defines `New-Account`.\n`lib.ps1` defines `New-Session`.",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-symbol", "AGENTS.md:4 dead-symbol", "AGENTS.md:6 dead-symbol")
}

func TestUnsupportedAndAmbiguousSymbols(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md": "`file.nim` defines `old`.\n`file.jq` defines `old`.\n`file.m` defines `old`.\n`bad.rb` defines `old`.\n`file.rb` defines `old`.",
		"file.nim":  "proc newName() = discard", "file.jq": "def current: .;", "file.m": "a = 1;", "bad.rb": "def current(", "file.rb": "def current\n  old()\nend\n",
	})
	expectIssues(t, dir, "AGENTS.md:5 dead-symbol")
}

func TestDeclarationsInProjectSources(t *testing.T) {
	dir := fixture(t, map[string]string{
		"force-app/Schema Recipes/Data.cls": "public with sharing class CsvData {}\n",
		"Error.kt":                          "package example\npublic class JsonException(message: String?) : Exception(message)\n",
		"oracle.move":                       "module oracle::data;\npublic fun read_value(): u64 { 1 }\n",
		"AGENTS.md": "`force-app/Schema Recipes/Data.cls` defines `CsvData`.\n" +
			"`Error.kt` defines `JsonException`.\n`oracle.move` defines `read_value`.\n" +
			"`force-app/Schema Recipes/Data.cls` defines `OldData`.\n" +
			"`Error.kt` defines `OldException`.\n`oracle.move` defines `old_name`.\n",
	})
	expectIssues(t, dir, "AGENTS.md:4 dead-symbol", "AGENTS.md:5 dead-symbol", "AGENTS.md:6 dead-symbol")
}

func TestRenamesWithPartialSyntax(t *testing.T) {
	// SQLite accepts AUTOINCREMENT. The SQL grammar does not.
	dir := fixture(t, map[string]string{
		"db.sql": "CREATE TABLE customers (id INTEGER PRIMARY KEY AUTOINCREMENT);\n",
		"AGENTS.md": "`db.sql` defines `customers`.\n`db.sql` defines `customer`.\n`db.sql` defines `orders`.\n" +
			"`other.sql` defines `customer`.\n",
		"other.sql": "CREATE TABLE customers (customer INTEGER PRIMARY KEY AUTOINCREMENT);\n",
	})
	expectIssues(t, dir, "AGENTS.md:2 dead-symbol")
}
