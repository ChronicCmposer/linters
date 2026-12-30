package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
	return path
}

func fixturePath(name string) string {
	srcdir := os.Getenv("TEST_SRCDIR")
	workspace := os.Getenv("TEST_WORKSPACE")
	if srcdir != "" && workspace != "" {
		return filepath.Join(srcdir, workspace, "go", "testdata", name)
	}
	return filepath.Join("testdata", name)
}

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    int
		line    int
		col     int
	}{
		{name: "clean", content: "package main\n\nfunc main() {}\n", want: 0},
		{name: "line-comment", content: "package main\n\n// hi\nfunc main() {}\n", want: 1, line: 3, col: 1},
		{name: "block-comment", content: "package main\n\n/* block */\nfunc main() {}\n", want: 1, line: 3, col: 1},
		{name: "suffix", content: "package main\n\nvar x = 1 // note\n", want: 1, line: 3, col: 11},
		{name: "earliest", content: "package main\n\n// first\nvar x = 1 // second\n", want: 1, line: 3, col: 1},
		{name: "directive", content: "//go:build linux\n\npackage main\n", want: 1, line: 1, col: 1},
		{name: "string-literal", content: "package main\n\nvar s = \"// not a comment /* no */\"\n", want: 0},
		{name: "raw-string-literal", content: "package main\n\nvar s = `// not a comment /* no */`\n", want: 0},
		{name: "invalid", content: "package main\nfunc (\n", want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, "input.go", tt.content)
			var stdout, stderr bytes.Buffer
			got := run([]string{path}, &stdout, &stderr)
			if got != tt.want {
				t.Errorf("run(%q) = %d, want %d (stderr: %q)", tt.content, got, tt.want, stderr.String())
			}
			if tt.want == 1 {
				want := fmt.Sprintf("%s:%d:%d: comments are not allowed\n", path, tt.line, tt.col)
				if stdout.String() != want {
					t.Errorf("run(%q) stdout = %q, want %q", tt.content, stdout.String(), want)
				}
			}
			if tt.want == 0 && stdout.Len() != 0 {
				t.Errorf("run(%q) wrote stdout for a clean file: %q", tt.content, stdout.String())
			}
			if tt.want == 2 && stderr.Len() == 0 {
				t.Errorf("run(%q) returned error code with empty stderr", tt.content)
			}
		})
	}
}

func TestRunArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "zero", args: nil},
		{name: "extra", args: []string{"a", "b"}},
		{name: "unknown-flag", args: []string{"--quiet", "a"}},
		{name: "log-without-exit", args: []string{"--log", "l", "a"}},
		{name: "exit-without-log", args: []string{"--exit-code", "c", "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != 2 {
				t.Errorf("run(%q) = %d, want 2", tt.args, got)
			}
			if stderr.Len() == 0 {
				t.Errorf("run(%q) wrote no usage to stderr", tt.args)
			}
		})
	}
}

func TestRunUnreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.go")
	var stdout, stderr bytes.Buffer
	if got := run([]string{path}, &stdout, &stderr); got != 2 {
		t.Errorf("run(%q) = %d, want 2", path, got)
	}
	if stderr.Len() == 0 {
		t.Error("run on unreadable path wrote no error to stderr")
	}
}

func TestRunDisplayName(t *testing.T) {
	path := writeFile(t, "input.go", "package main\n\n// hi\nfunc main() {}\n")
	var stdout, stderr bytes.Buffer
	got := run([]string{"--name", "tools/lint/x.go", path}, &stdout, &stderr)
	if got != 1 {
		t.Fatalf("run = %d, want 1 (stderr: %q)", got, stderr.String())
	}
	want := "tools/lint/x.go:3:1: comments are not allowed\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunNameMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := run([]string{"--name", "x"}, &stdout, &stderr); got != 2 {
		t.Errorf("run([--name x]) = %d, want 2", got)
	}
}

func TestFixtures(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		display string
		want    int
		wantLog string
	}{
		{name: "clean", fixture: "clean.gofixture", display: "go/testdata/clean.go", want: 0},
		{name: "commented", fixture: "commented.gofixture", display: "go/testdata/commented.go", want: 1, wantLog: "go/testdata/commented.go:3:1: comments are not allowed\n"},
		{name: "invalid", fixture: "invalid.gofixture", display: "go/testdata/invalid.go", want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := fixturePath(tt.fixture)
			var stdout, stderr bytes.Buffer
			got := run([]string{"--name", tt.display, path}, &stdout, &stderr)
			if got != tt.want {
				t.Fatalf("run(%s) = %d, want %d (stdout: %q, stderr: %q)", tt.fixture, got, tt.want, stdout.String(), stderr.String())
			}
			if tt.want == 1 && stdout.String() != tt.wantLog {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantLog)
			}
			if tt.want == 0 && stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
			if tt.want == 2 && stderr.Len() == 0 {
				t.Error("parse error wrote no diagnostic to stderr")
			}
		})
	}
}

func TestRunVerdictMode(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		display  string
		wantLog  string
		wantCode string
	}{
		{name: "clean", content: "package main\n\nfunc main() {}\n", display: "tools/lint/clean.go", wantLog: "", wantCode: "0\n"},
		{name: "comment", content: "package main\n\n// hi\nfunc main() {}\n", display: "tools/lint/dirty.go", wantLog: "tools/lint/dirty.go:3:1: comments are not allowed\n", wantCode: "1\n"},
		{name: "parse-error", content: "package main\nfunc (\n", display: "tools/lint/broken.go", wantLog: "no_comments: ", wantCode: "2\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "input.go")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			logPath := filepath.Join(dir, "verdict.log")
			exitPath := filepath.Join(dir, "verdict.exit_code")
			var stdout, stderr bytes.Buffer
			got := run([]string{"--log", logPath, "--exit-code", exitPath, "--name", tt.display, path}, &stdout, &stderr)
			if got != 0 {
				t.Fatalf("run verdict mode = %d, want 0 (stderr: %q)", got, stderr.String())
			}
			log, err := os.ReadFile(logPath)
			if err != nil {
				t.Fatalf("read log: %v", err)
			}
			if tt.wantLog == "" {
				if len(log) != 0 {
					t.Errorf("log = %q, want empty", string(log))
				}
			} else if want := tt.wantLog; len(string(log)) < len(want) || string(log)[:len(want)] != want {
				t.Errorf("log = %q, want prefix %q", string(log), want)
			}
			code, err := os.ReadFile(exitPath)
			if err != nil {
				t.Fatalf("read exit-code: %v", err)
			}
			if string(code) != tt.wantCode {
				t.Errorf("exit-code = %q, want %q", string(code), tt.wantCode)
			}
		})
	}
}
