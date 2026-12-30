package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"strings"
)

const usage = `usage: no_comments <go-file>
       no_comments [--name <display>] <go-file>
       no_comments --log <path> --exit-code <path> [--name <display>] <go-file>
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

type options struct {
	display  string
	file     string
	logPath  string
	exitPath string
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, ok := parseArgs(args)
	if !ok {
		fmt.Fprint(stderr, usage)
		return 2
	}
	code, message := check(opts.file, opts.display)
	if opts.logPath != "" {
		if err := writeVerdict(opts.logPath, opts.exitPath, code, message); err != nil {
			fmt.Fprintf(stderr, "no_comments: %v\n", err)
			return 2
		}
		return 0
	}
	if code == 0 {
		return 0
	}
	if code == 1 {
		fmt.Fprint(stdout, message)
		return 1
	}
	fmt.Fprint(stderr, message)
	return 2
}

func check(file, display string) (int, string) {
	src, err := os.ReadFile(file)
	if err != nil {
		return 2, fmt.Sprintf("no_comments: read %s: %v\n", file, err)
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return 2, fmt.Sprintf("no_comments: %v\n", err)
	}
	for _, group := range parsed.Comments {
		if len(group.List) == 0 {
			continue
		}
		pos := fset.Position(group.List[0].Slash)
		return 1, fmt.Sprintf("%s:%d:%d: comments are not allowed\n", display, pos.Line, pos.Column)
	}
	return 0, ""
}

func writeVerdict(logPath, exitPath string, code int, message string) error {
	if err := os.WriteFile(logPath, []byte(message), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", logPath, err)
	}
	if err := os.WriteFile(exitPath, []byte(fmt.Sprintf("%d\n", code)), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", exitPath, err)
	}
	return nil
}

func parseArgs(args []string) (options, bool) {
	opts := options{}
	var positional []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--log":
			if i+1 >= len(args) || args[i+1] == "" {
				return options{}, false
			}
			opts.logPath = args[i+1]
			i++
		case "--exit-code":
			if i+1 >= len(args) || args[i+1] == "" {
				return options{}, false
			}
			opts.exitPath = args[i+1]
			i++
		case "--name":
			if i+1 >= len(args) {
				return options{}, false
			}
			opts.display = args[i+1]
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				return options{}, false
			}
			positional = append(positional, args[i])
		}
	}
	if len(positional) != 1 {
		return options{}, false
	}
	if (opts.logPath == "") != (opts.exitPath == "") {
		return options{}, false
	}
	opts.file = positional[0]
	if opts.display == "" {
		opts.display = opts.file
	}
	return opts, true
}
