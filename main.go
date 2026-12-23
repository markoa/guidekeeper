package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"time"
	"unicode"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("guidekeeper", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: guidekeeper [flags] [directory]")
		flags.PrintDefaults()
	}
	var opts options
	semantic := flags.Bool("semantic", false, "send linked paragraphs and diffs to OpenAI (requires --diff or --affected)")
	flags.StringVar(&opts.affected, "affected", "", "check working-tree references affected since REF")
	flags.StringVar(&opts.diff, "diff", "", "report new issues from the merge base of REF to HEAD")
	flags.BoolVar(&opts.broad, "broad", false, "also check ambiguous paths, commands and unqualified symbols")
	version := flags.Bool("version", false, "print the build version")
	format := flags.String("format", "text", "output format (text or json)")

	// Go's flag parser stops at the first positional argument. Also allow
	// the directory before the flags, as in guidekeeper ../app --format json.
	dir := "."
	dirFirst := len(args) > 0 && !strings.HasPrefix(args[0], "-")
	if dirFirst {
		dir, args = args[0], args[1:]
	}
	if err := flags.Parse(args); err == flag.ErrHelp {
		return 0
	} else if err != nil {
		return 2
	}
	if flags.NArg() > 1 || (dirFirst && flags.NArg() > 0) {
		fmt.Fprintln(stderr, "guidekeeper: expected at most one directory")
		flags.Usage()
		return 2
	}
	if flags.NArg() == 1 {
		dir = flags.Arg(0)
	}
	if (opts.affected != "" && opts.diff != "") || (*format != "text" && *format != "json") {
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
	result := review{Omitted: map[string]int{}}
	if *semantic {
		if opts.diff == "" && opts.affected == "" {
			fmt.Fprintln(stderr, "guidekeeper: --semantic requires --diff or --affected")
			return 2
		}
		result.request = requestReview
		opts.review = &result
	}
	start := time.Now()
	issues, err := inspect(dir, opts)
	if err != nil {
		fmt.Fprintln(stderr, "guidekeeper:", display(err.Error()))
		return 2
	}
	if *format == "json" {
		err = json.NewEncoder(stdout).Encode(struct {
			Issues  []issue `json:"issues"`
			Elapsed int64   `json:"elapsed_ms"`
			review
		}{issues, time.Since(start).Milliseconds(), result})
	} else {
		err = writeText(stdout, issues)
		if *semantic {
			fmt.Fprintf(stderr, "guidekeeper: checked %d paragraphs\n", result.Checked)
			for _, reason := range slices.Sorted(maps.Keys(result.Omitted)) {
				fmt.Fprintf(stderr, "guidekeeper: skipped %d (%s)\n", result.Omitted[reason], reason)
			}
			if result.Error != nil {
				fmt.Fprintln(stderr, "guidekeeper:", display(*result.Error))
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "guidekeeper:", display(err.Error()))
		return 2
	}
	if result.Error != nil {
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
