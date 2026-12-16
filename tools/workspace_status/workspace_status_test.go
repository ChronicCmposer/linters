package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	return dir
}

func TestUnstampedDefault(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, t.TempDir(), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	want := "STABLE_GIT_TAG v0.0.0\nSTABLE_GIT_COMMIT 0000000000000000000000000000000000000000\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestStampedAnnotatedTag(t *testing.T) {
	dir := newRepo(t)
	if err := exec.Command("sh", "-c", "cd '"+dir+"' && printf 'hello\\n' > file.txt && git add file.txt && git commit -qm init && git tag -a v1.2.3 -m release").Run(); err != nil {
		t.Fatal(err)
	}
	head := runGit(t, dir, "rev-parse", "HEAD")
	var stdout, stderr bytes.Buffer
	code := run([]string{"--stamped"}, dir, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	want := "STABLE_GIT_TAG v1.2.3\nSTABLE_GIT_COMMIT " + head + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestStampedRejectsDirtyTree(t *testing.T) {
	dir := newRepo(t)
	if err := exec.Command("sh", "-c", "cd '"+dir+"' && printf 'hello\\n' > file.txt && git add file.txt && git commit -qm init && git tag -a v1.0.0 -m release && printf 'dirty\\n' > untracked.txt").Run(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--stamped"}, dir, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("run = 0, want nonzero (stdout=%q)", stdout.String())
	}
	if strings.Contains(stdout.String(), "STABLE_") {
		t.Fatalf("stdout = %q, must not contain STABLE_ on failure", stdout.String())
	}
	if !strings.Contains(stderr.String(), "working tree is not clean") {
		t.Fatalf("stderr = %q, want cleanliness failure", stderr.String())
	}
}

func TestStampedRejectsMissingTag(t *testing.T) {
	dir := newRepo(t)
	if err := exec.Command("sh", "-c", "cd '"+dir+"' && printf 'hello\\n' > file.txt && git add file.txt && git commit -qm init").Run(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"--stamped"}, dir, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("run = 0, want nonzero")
	}
	if strings.Contains(stdout.String(), "STABLE_") {
		t.Fatalf("stdout = %q, must not contain STABLE_ on failure", stdout.String())
	}
	if !strings.Contains(stderr.String(), "annotated vX.Y.Z tag") {
		t.Fatalf("stderr = %q, want tag failure", stderr.String())
	}
}

func TestStampedRejectsLightweightTag(t *testing.T) {
	dir := newRepo(t)
	if err := exec.Command("sh", "-c", "cd '"+dir+"' && printf 'hello\\n' > file.txt && git add file.txt && git commit -qm init && git tag v1.0.0").Run(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--stamped"}, dir, &stdout, &stderr); code == 0 {
		t.Fatalf("run = 0, want nonzero")
	}
	if strings.Contains(stdout.String(), "STABLE_") {
		t.Fatalf("stdout = %q, must not contain STABLE_ on failure", stdout.String())
	}
}

func TestStampedRejectsMalformedTag(t *testing.T) {
	dir := newRepo(t)
	if err := exec.Command("sh", "-c", "cd '"+dir+"' && printf 'hello\\n' > file.txt && git add file.txt && git commit -qm init && git tag -a v1.2 -m release").Run(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--stamped"}, dir, &stdout, &stderr); code == 0 {
		t.Fatalf("run = 0, want nonzero")
	}
}

func TestInvalidFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--bogus"}, t.TempDir(), &stdout, &stderr)
	if code == 0 {
		t.Fatalf("run = 0, want nonzero")
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "usage") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}
