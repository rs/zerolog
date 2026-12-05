package main

import (
	"bufio"
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func logLine(size int) string {
	const prefix, suffix = `{"level":"info","message":"`, `"}`
	return prefix + strings.Repeat("a", size-len(prefix)-len(suffix)) + suffix
}

func TestProcessInputLongLines(t *testing.T) {
	for _, size := range []int{64*1024 + 1, defaultMaxLineSize} {
		line := logLine(size)
		var out bytes.Buffer
		if err := processInput(strings.NewReader(line+"\n"+line+"\n"), zerolog.ConsoleWriter{Out: &out, NoColor: true}, defaultMaxLineSize); err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if got := strings.Count(out.String(), "\n"); got != 2 {
			t.Fatalf("size %d: got %d lines, want 2", size, got)
		}
	}
}

func TestProcessInputLineTooLong(t *testing.T) {
	var out bytes.Buffer
	err := processInput(strings.NewReader(logLine(defaultMaxLineSize+1)+"\n"), zerolog.ConsoleWriter{Out: &out, NoColor: true}, defaultMaxLineSize)
	if !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("got %v, want %v", err, bufio.ErrTooLong)
	}
}
