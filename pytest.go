package main

import (
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var pytestRunner = regexp.MustCompile(`^(?:uv\s+run\s+(?:--\s+)?)?(?:python(?:3(?:\.\d+)?)?\s+-m\s+)?pytest(?:\s|$)`)

var pytestFlags = strings.Fields(`
 --collect-only --co --strict-markers --strict-config --disable-warnings
 --no-header --no-summary --failed-first --last-failed --ff --lf --exitfirst
 --setup-show --setup-plan --stepwise --sw --cache-clear --pdb`)
var pytestOptions = strings.Fields(`
 -c -k -m -o -p -W -n --maxfail --tb --capture --color --code-highlight
 --rootdir --confcutdir --basetemp --ignore --ignore-glob --deselect
 --import-mode --junitxml --junit-xml --override-ini --durations --durations-min
 --log-cli-level --log-level --log-file --dist`)
var shortFlag = regexp.MustCompile(`^-(?:[qvxsW]+|[kmopWnc].+)$`)
var testPath = regexp.MustCompile(`^[\w. /+-]+$`)

// Parse just the argument list. Never expand words or run a shell.
func pytestTargets(command string) []string {
	prefix := pytestRunner.FindString(command)
	if prefix == "" {
		return nil
	}
	tree, err := syntax.NewParser().Parse(strings.NewReader("pytest "+command[len(prefix):]), "")
	if err != nil || len(tree.Stmts) == 0 {
		return nil
	}
	stmt := tree.Stmts[0]
	for {
		binary, ok := stmt.Cmd.(*syntax.BinaryCmd)
		if !ok {
			break
		}
		stmt = binary.X
	}
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) == 0 {
		return nil
	}
	args := call.Args[1:]
	var found []string
	positional := false
	for i := 0; i < len(args); i++ {
		arg := literal(args[i].Parts)
		if !positional && strings.HasPrefix(arg, "-") {
			key, _, inline := strings.Cut(arg, "=")
			switch {
			case arg == "--":
				positional = true
			case slices.Contains(pytestOptions, key):
				if !inline {
					i++
					if i == len(args) {
						return nil
					}
				}
			case slices.Contains(pytestFlags, arg) || shortFlag.MatchString(arg):
			default:
				return nil // Plugin options can consume the next path.
			}
			continue
		}
		name, _, _ := strings.Cut(arg, "::")
		name = strings.TrimRight(name, "/")
		if !testPath.MatchString(name) || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "-") {
			continue
		}
		if strings.Contains(name, "/") || strings.HasSuffix(name, ".py") || name == "test" || name == "tests" {
			found = append(found, name)
		}
	}
	return found
}

func literal(parts []syntax.WordPart) string {
	var out strings.Builder
	for _, part := range parts {
		switch p := part.(type) {
		case *syntax.Lit:
			out.WriteString(p.Value)
		case *syntax.SglQuoted:
			out.WriteString(p.Value)
		case *syntax.DblQuoted:
			value := literal(p.Parts)
			if value == "" {
				return ""
			}
			out.WriteString(value)
		default:
			return ""
		}
	}
	return out.String()
}
