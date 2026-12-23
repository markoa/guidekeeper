//go:build grammar_subset && gotreesitter_no_copyleft

package main

import (
	"testing"

	"github.com/odvcencio/gotreesitter/grammars"
)

func TestDistributionGrammars(t *testing.T) {
	want := map[string]bool{}
	for _, ex := range examples {
		want[ex.language] = true
	}
	for _, entry := range grammars.AllLanguages() {
		switch entry.Name {
		case "caddy", "disassembly", "jq", "nim":
			t.Errorf("excluded grammar %q is registered", entry.Name)
		}
		if !want[entry.Name] {
			t.Errorf("unexpected grammar %q", entry.Name)
		}
		delete(want, entry.Name)
	}
	for name := range want {
		t.Errorf("missing grammar %q", name)
	}
}
