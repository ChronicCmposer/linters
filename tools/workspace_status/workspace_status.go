package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

const (
	unstampedTag    = "v0.0.0"
	unstampedCommit = "0000000000000000000000000000000000000000"
	usage           = "usage: workspace_status [--stamped]\n"
)

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

func main() {
	os.Exit(run(os.Args[1:], "", os.Stdout, os.Stderr))
}

func run(args []string, cwd string, stdout, stderr io.Writer) int {
	stamped := false
	for _, arg := range args {
		if arg != "--stamped" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		stamped = true
	}
	if !stamped {
		fmt.Fprintf(stdout, "STABLE_GIT_TAG %s\nSTABLE_GIT_COMMIT %s\n", unstampedTag, unstampedCommit)
		return 0
	}
	tag, commit, err := validate(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "workspace_status: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "STABLE_GIT_TAG %s\nSTABLE_GIT_COMMIT %s\n", tag, commit)
	return 0
}

func validate(cwd string) (string, string, error) {
	status, err := git(cwd, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(status) != "" {
		return "", "", fmt.Errorf("working tree is not clean:\n%s", status)
	}
	commit, err := git(cwd, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", "", err
	}
	if !isHexCommit(commit) {
		return "", "", fmt.Errorf("HEAD is not a valid commit id: %q", commit)
	}
	tag, err := annotatedReleaseTag(cwd)
	if err != nil {
		return "", "", err
	}
	peeled, err := git(cwd, "rev-list", "-n", "1", tag)
	if err != nil {
		return "", "", err
	}
	if peeled != commit {
		return "", "", fmt.Errorf("tag %s does not point at HEAD %s", tag, commit)
	}
	return tag, commit, nil
}

func annotatedReleaseTag(cwd string) (string, error) {
	output, err := git(cwd, "for-each-ref", "--points-at", "HEAD", "--format=%(refname:short)%09%(objecttype)", "refs/tags")
	if err != nil {
		return "", err
	}
	var matches []string
	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		name, kind, ok := strings.Cut(line, "\t")
		if !ok || kind != "tag" || !releaseTag.MatchString(name) {
			continue
		}
		matches = append(matches, name)
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no annotated vX.Y.Z tag points at HEAD")
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple annotated release tags point at HEAD: %s", strings.Join(matches, ", "))
	}
	return matches[0], nil
}

func git(cwd string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), message)
	}
	return strings.TrimRight(stdout.String(), "\r\n"), nil
}

func isHexCommit(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	for _, ch := range value {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return false
		}
	}
	return true
}
