package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMatchesRecursiveIgnore(t *testing.T) {
	const z = "github.com/rs/zerolog"
	const custom = "example.org/logger"
	for _, tc := range []struct {
		path, ignored string
		want          bool
	}{
		{z, z, true},
		{"p/vendor/" + z, z, true},
		{"p/sub/vendor/" + z, z, true},
		{"outer/vendor/p/vendor/" + z, z, true},
		{"prefix/" + z, z, true},
		{z + "/log", z, true},
		{"p/vendor/" + z + "/log", z, true},
		{"vendor/" + z + "/internal/json", z, true},
		{z + "2", z, false},
		{z + "-extra", z, false},
		{"p/vendor/" + z + "2", z, false},
		{"x" + z, z, false},
		{"prefix/" + z + "/other", z, false},
		{"p/vendor/prefix/" + z + "/other", z, false},
		{"unrelated", z, false},

		{custom, custom, true},
		{"p/vendor/" + custom, custom, true},
		{"outer/vendor/p/vendor/" + custom + "/child", custom, true},
		{custom + "2", custom, false},
		{"prefix/" + custom + "/other", custom, false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			if got := matchesRecursiveIgnore(tc.path, tc.ignored); got != tc.want {
				t.Errorf("matchesRecursiveIgnore(%q, %q) = %t, want %t", tc.path, tc.ignored, got, tc.want)
			}
		})
	}
}

func TestLintVendoredZerolog(t *testing.T) {
	dir := t.TempDir()
	lint := filepath.Join(dir, "lint.exe")
	if out, err := exec.Command("go", "build", "-mod=readonly", "-o", lint, ".").CombinedOutput(); err != nil {
		t.Fatalf("building lint: %v\n%s", err, out)
	}

	gopath := filepath.Join(dir, "gopath")
	writeSource := func(name, source string) string {
		t.Helper()
		path := filepath.Join(gopath, "src", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := ioutil.WriteFile(path, []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	writeSource("p/vendor/github.com/rs/zerolog/event.go", `package zerolog

type Event struct{}
func (e *Event) Field() *Event { return e }
func internal(e *Event) { e.Field() }
`)
	const app = `package p

import _ "github.com/rs/zerolog"
`
	writeSource("p/p.go", app)
	writeSource("p/sub/p.go", app)

	check := func(t *testing.T, pkg string, wantExit int, wantOutput string) {
		t.Helper()
		cmd := exec.Command(lint, pkg)
		cmd.Dir = gopath
		cmd.Env = append(os.Environ(), "GOPATH="+gopath, "GO111MODULE=off", "GOPROXY=off")
		out, err := cmd.CombinedOutput()
		if err != nil {
			if _, ok := err.(*exec.ExitError); !ok {
				t.Fatal(err)
			}
		}
		exit := cmd.ProcessState.ExitCode()
		t.Logf("lint %s exited %d: %s", pkg, exit, out)
		if exit != wantExit || string(out) != wantOutput {
			t.Errorf("want exit %d and output %q", wantExit, wantOutput)
		}
	}
	t.Run("root", func(t *testing.T) {
		check(t, "p", 0, "No violations found\n")
	})
	t.Run("subpackage", func(t *testing.T) {
		check(t, "p/sub", 0, "No violations found\n")
	})
	t.Run("unfinished application call", func(t *testing.T) {
		path := writeSource("p/sub/bad.go", `package p

import "github.com/rs/zerolog"

func unfinished(e *zerolog.Event) { e.Field() }
`)
		check(t, "p/sub", 1, fmt.Sprintf("Error: missing or bad finisher for log chain, last call: \"Field\" at: %s:5\n", path))
	})
}
