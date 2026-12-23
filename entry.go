//go:build grammar_subset && gotreesitter_no_copyleft

// Build with make build or make install. Without both tags the upstream
// registry can embed grammars and scanners outside our selection.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
