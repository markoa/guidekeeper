package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("guidekeeper", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "directory to check")
	format := flags.String("format", "text", "output format (text or json)")
	if err := flags.Parse(args); err == flag.ErrHelp {
		return 0
	} else if err != nil {
		return 2
	}
	if flags.NArg() != 0 || (*format != "text" && *format != "json") {
		flags.Usage()
		return 2
	}

	issues, err := scan(*root)
	if err != nil {
		fmt.Fprintln(stderr, "guidekeeper:", err)
		return 2
	}
	if *format == "json" {
		err = json.NewEncoder(stdout).Encode(map[string][]issue{"issues": issues})
	} else {
		err = writeText(stdout, issues)
	}
	if err != nil {
		fmt.Fprintln(stderr, "guidekeeper:", err)
		return 2
	}
	for _, i := range issues {
		if i.Severity != "advisory" {
			return 1
		}
	}
	return 0
}

func writeText(w io.Writer, issues []issue) error {
	for _, i := range issues {
		label := i.Code
		if i.Severity == "advisory" {
			label += " (advisory)"
		}
		if _, err := fmt.Fprintf(w, "%s:%d  %-14s  %s\n", i.Path, i.Line, label, i.Message); err != nil {
			return err
		}
	}
	label := "issues"
	if len(issues) == 1 {
		label = "issue"
	}
	_, err := fmt.Fprintf(w, "%d %s.\n", len(issues), label)
	return err
}
