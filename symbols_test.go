package main

import "testing"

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
		names := symbols(file, []byte(code), true)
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

func TestBroad(t *testing.T) {
	dir := fixture(t, map[string]string{
		"src/session.ts": "export class SessionExpiredError {}",
		"AGENTS.md":      "Catch `TokenExpiredError`.\nUse `SessionExpiredError`.\nSee [route](start).",
		"README.md":      "Read `other.md`.",
	})
	expectIssues(t, dir)
	got, err := inspect(dir, options{broad: true})
	if err != nil || len(got) != 3 || got[0].Hint != "did you mean SessionExpiredError (src/session.ts)?" {
		t.Fatalf("%+v %v", got, err)
	}
}
