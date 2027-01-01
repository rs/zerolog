package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIsInputFromPipeClosedStdin(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	_ = r.Close()

	origStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = origStdin }()

	if isInputFromPipe() {
		t.Fatal("expected isInputFromPipe() to return false for closed stdin")
	}
}

func TestFileArgTakesPrecedenceOverPipedStdin(t *testing.T) {
	dir := t.TempDir()
	logFile := filepath.Join(dir, "app.jsonl")
	if err := os.WriteFile(logFile, []byte(`{"level":"info","message":"from-file"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "prettylog")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, logFile)
	cmd.Stdin = strings.NewReader(`{"level":"info","message":"from-stdin"}` + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("prettylog failed: %v\n%s", err, out)
	}
	got := string(out)
	if !strings.Contains(got, "from-file") {
		t.Fatalf("expected output to contain log from file argument, got %q", got)
	}
	if strings.Contains(got, "from-stdin") {
		t.Fatalf("expected file argument to take precedence over piped stdin, got %q", got)
	}
}
