package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"unicode"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("guidekeeper", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var opts options
	flags.StringVar(&opts.affected, "affected", "", "check working-tree references affected since REF")
	flags.StringVar(&opts.diff, "diff", "", "report new issues from the merge base of REF to HEAD")
	flags.BoolVar(&opts.broad, "broad", false, "also check ambiguous paths, commands and unqualified symbols")
	version := flags.Bool("version", false, "print the build version")
	root := flags.String("root", ".", "directory to check")
	format := flags.String("format", "text", "output format (text or json)")
	if err := flags.Parse(args); err == flag.ErrHelp {
		return 0
	} else if err != nil {
		return 2
	}
	if (opts.affected != "" && opts.diff != "") || flags.NArg() != 0 || (*format != "text" && *format != "json") {
		flags.Usage()
		return 2
	}

	if *version {
		v := "(devel)"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			v = info.Main.Version
		}
		fmt.Fprintln(stdout, "guidekeeper", v)
		return 0
	}
	issues, err := inspect(*root, opts)
	if err != nil {
		fmt.Fprintln(stderr, "guidekeeper:", display(err.Error()))
		return 2
	}
	if *format == "json" {
		err = json.NewEncoder(stdout).Encode(map[string][]issue{"issues": issues})
	} else {
		err = writeText(stdout, issues)
	}
	if err != nil {
		fmt.Fprintln(stderr, "guidekeeper:", display(err.Error()))
		return 2
	}
	for _, i := range issues {
		if i.Severity != "advisory" {
			return 1
		}
	}
	return 0
}

func display(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}

func writeText(w io.Writer, issues []issue) error {
	for _, i := range issues {
		label := i.Code
		if i.Severity == "advisory" {
			label += " (advisory)"
		}
		prefix := fmt.Sprintf("%s:%d  %-14s  ", display(i.Path), i.Line, label)
		if i.Hint != "" {
			if _, err := fmt.Fprintln(w, prefix+display(i.Message)); err != nil {
				return err
			}
			prefix = strings.Repeat(" ", len(prefix))
			i.Message = i.Hint
		}
		if _, err := fmt.Fprintln(w, prefix+display(i.Message)); err != nil {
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
